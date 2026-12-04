package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNKSt3__210moneypunctIcLb0EE11do_groupingEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4))) = int32(0)
	return
}
func F__ZNKSt3__210moneypunctIwLb0EE16do_negative_signEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(45)
	v5 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v5)
	return
}
func F__ZNKSt3__212bad_weak_ptr4whatEv(m *base.Module, l0 int32) int32 {
	return int32(8519416)
}
func F__ZNKSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE5rfindEcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v9 = base.B2i32(v7 < int32(0))
	if v7 < int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = v6
	goto L3
L2:
	;
	v10 = v7
	goto L3
L3:
	;
	if v10 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(-1)
L5:
	;
	goto L6
L6:
	;
	if base.Ui32(l2) < base.Ui32(v10) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v18 = l2 + int32(1)
	goto L9
L8:
	;
	v18 = v10
	goto L9
L9:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v7 < int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v20 = v19
	goto L12
L11:
	;
	v20 = l0
	goto L12
L12:
	;
	v27 = v18
	goto L13
L13:
	;
	if v27 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	return v36
L15:
	;
	return int32(-1)
L16:
	;
	goto L17
L17:
	;
	v36 = v27 - int32(1)
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+(v20-int32(1)))), 0, 1))))
	if v37 != l1&int32(255) {
		v27 = v36
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L14
}
func F__ZNKSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE16find_last_not_ofEPKwmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v12 = base.B2i32(v10 < int32(0))
	if v10 < int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = v9
	goto L3
L2:
	;
	v13 = v10
	goto L3
L3:
	;
	if base.Ui32(l2) < base.Ui32(v13) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v15 = l2 + int32(1)
	goto L6
L5:
	;
	v15 = v13
	goto L6
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v10 < int32(0) {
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
	v24 = v15<<(uint(int32(2))%32) - int32(4)
	goto L10
L10:
	;
	if v24 == int32(-4) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	return v24 >> (uint(int32(2)) % 32)
L12:
	;
	return int32(-1)
L13:
	;
	goto L14
L14:
	;
	if l3 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v21)), 0, 4)))
	if l3 != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L17
L17:
	;
	goto L11
L18:
	;
	if v52 != 0 {
		v24 = v24 - int32(4)
		goto L10
	} else {
		goto L28
	}
L19:
	;
	v36 = l1
	v38 = l3
	goto L22
L20:
	;
	goto L21
L21:
	;
	v52 = int32(0)
	goto L18
L22:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v35 == v39 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L21
L24:
	;
	v52 = v36
	goto L18
L25:
	;
	goto L26
L26:
	;
	v44 = v38 - int32(1)
	if v44 != 0 {
		v36 = v36 + int32(4)
		v38 = v44
		goto L22
	} else {
		goto L27
	}
L27:
	;
	goto L23
L28:
	;
	goto L17
}
func F__ZNKSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE7compareEmmRKS5_mm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v14 = base.B2i32(v12 < int32(0))
	if v12 < int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, int32(8519366))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L45
	} else {
		goto L47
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
	F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, int32(8519366))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L45
	} else {
		goto L46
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
	v23 = v21 - l4
	if base.Ui32(v23) < base.Ui32(l5) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	return v75
L13:
	;
	v25 = v23
	goto L15
L14:
	;
	v25 = l5
	goto L15
L15:
	;
	v26 = v15 - l1
	if base.Ui32(v26) < base.Ui32(l2) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v28 = v26
	goto L18
L17:
	;
	v28 = l2
	goto L18
L18:
	;
	if base.Ui32(v25) < base.Ui32(v28) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v30 = v25
	goto L21
L20:
	;
	v30 = v28
	goto L21
L21:
	;
	if v30 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v12 < int32(0) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	if v28 == v25 {
		v75 = int32(0)
		goto L12
	} else {
		goto L41
	}
L25:
	;
	v34 = v33
	goto L27
L26:
	;
	v34 = l0
	goto L27
L27:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v18 < int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v39 = v38
	goto L30
L29:
	;
	v39 = l3
	goto L30
L30:
	;
	v41 = int32(0)
	if v30 == v41 {
		v65 = v41
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v65 != 0 {
		v75 = v65
		goto L12
	} else {
		goto L40
	}
L32:
	;
	goto L31
L33:
	;
	v46 = l1<<(uint(int32(2))%32) + v34
	v47 = l4<<(uint(int32(2))%32) + v39
	v48 = v30
	goto L34
L34:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v52 == v53 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v65 = v52 - v53
	goto L32
L36:
	;
	v55 = int32(4)
	v60 = v48 - int32(1)
	if v60 != 0 {
		v46 = v46 + v55
		v47 = v47 + v55
		v48 = v60
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	goto L35
L39:
	;
	v65 = v41
	goto L32
L40:
	;
	goto L24
L41:
	;
	if base.Ui32(v28) < base.Ui32(v25) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v74 = int32(-1)
	goto L44
L43:
	;
	v74 = int32(1)
	goto L44
L44:
	;
	v75 = v74
	goto L12
L45:
	;
	return int32(0)
L46:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNKSt3__212ctype_bynameIwE10do_tolowerEPwPKw(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	if l1 != l2 {
		v8 = l1
		for {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v15 = F_casemap(m, v12, int32(0))
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v15
			v18 = v8 + int32(4)
			if v18 != l2 {
				v8 = v18
				continue
			} else {
				break
			}
			break
		}
		v21 = v18
	} else {
		v21 = l1
	}
	return v21
}
func F__ZNKSt3__212ctype_bynameIwE10do_toupperEPwPKw(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	if l1 != l2 {
		v8 = l1
		for {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v15 = F_casemap(m, v12, int32(1))
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v15
			v18 = v8 + int32(4)
			if v18 != l2 {
				v8 = v18
				continue
			} else {
				break
			}
			break
		}
		v21 = v18
	} else {
		v21 = l1
	}
	return v21
}
func F__ZNKSt3__212ctype_bynameIwE11do_scan_notEmPKwS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v48 int32
	_ = v48
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v209 int32
	_ = v209
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	if l2 == l3 {
		v232 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v232
L2:
	;
	v48 = l2
	goto L3
L3:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if l1&int32(1) != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v232 = v228
	goto L1
L5:
	;
	v228 = v48 + int32(4)
	if v228 != l3 {
		v48 = v228
		goto L3
	} else {
		goto L70
	}
L6:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v70 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	if l1&int32(2) != 0 {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	if v78 != 0 {
		goto L5
	} else {
		goto L13
	}
L10:
	;
	v78 = int32(0)
	goto L9
L11:
	;
	goto L12
L12:
	;
	v75 = F_wcschr(m, v70)
	mBase = m.M
	v78 = base.B2i32(v75 != int32(0))
	goto L9
L13:
	;
	goto L8
L14:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v70) <= base.Ui32(int32(254)) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	goto L16
L16:
	;
	if l1&int32(4) != 0 {
		goto L26
	} else {
		goto L27
	}
L17:
	;
	if v112 != 0 {
		goto L5
	} else {
		goto L25
	}
L18:
	;
	v112 = base.B2i32(base.Ui32(int32(32)) < base.Ui32((v70+int32(1))&int32(127)))
	goto L17
L19:
	;
	goto L20
L20:
	;
	v90 = int32(1)
	if base.Ui32(v70-int32(57344)) < base.Ui32(int32(8185)) {
		v110 = v90
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v112 = v110
	goto L17
L22:
	;
	if base.Ui32(v70) < base.Ui32(int32(8232)) {
		v110 = v90
		goto L21
	} else {
		goto L23
	}
L23:
	;
	if base.Ui32(v70-int32(8234)) < base.Ui32(int32(47062)) {
		v110 = v90
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v101 = int32(65534)
	v110 = base.B2i32(v70&v101 != v101) & base.B2i32(base.Ui32(v70-int32(65532)) < base.Ui32(int32(1048580)))
	goto L21
L25:
	;
	goto L16
L26:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L29
L27:
	;
	goto L28
L28:
	;
	if l1&int32(8) != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	if base.B2i32(base.Ui32(v70) < base.Ui32(int32(32)))|base.B2i32(base.Ui32(v70-int32(127)) < base.Ui32(int32(33)))|base.B2i32(v70&int32(-2) == int32(8232))|base.B2i32(base.Ui32(v70-int32(65529)) < base.Ui32(int32(3))) != 0 {
		goto L5
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v135 = F_casemap(m, v70, int32(0))
	mBase = m.M
	goto L34
L32:
	;
	goto L33
L33:
	;
	if l1&int32(16) != 0 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	if v135 != v70 {
		goto L5
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v140 = F_casemap(m, v70, int32(1))
	mBase = m.M
	goto L39
L37:
	;
	goto L38
L38:
	;
	if l1&int32(32) != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	if v140 != v70 {
		goto L5
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v70) <= base.Ui32(int32(131071)) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	goto L43
L43:
	;
	if l1&int32(64) != 0 {
		goto L49
	} else {
		goto L50
	}
L44:
	;
	if v164 != 0 {
		goto L5
	} else {
		goto L48
	}
L45:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v70)>>(uint(int32(8))%32)))), 16493872, 1))))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v70)>>(uint(int32(3))%32))&int32(31)|v152<<(uint(int32(5))%32))), 16493872, 1))))
	v164 = int32(base.Ui32(v156)>>(uint(v70&int32(7))%32)) & int32(1)
	goto L44
L46:
	;
	goto L47
L47:
	;
	v164 = base.B2i32(base.Ui32(v70) < base.Ui32(int32(196606)))
	goto L44
L48:
	;
	goto L43
L49:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L52
L50:
	;
	goto L51
L51:
	;
	if l1&int32(128) != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	if base.Ui32(v70-int32(48)) < base.Ui32(int32(10)) {
		goto L5
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v70) <= base.Ui32(int32(131071)) {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	goto L56
L56:
	;
	if l1&int32(256) != 0 {
		goto L62
	} else {
		goto L63
	}
L57:
	;
	if v192 != 0 {
		goto L5
	} else {
		goto L61
	}
L58:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v70)>>(uint(int32(8))%32)))), 16497776, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v70)>>(uint(int32(3))%32))&int32(31)|v181<<(uint(int32(5))%32))), 16497776, 1))))
	v192 = int32(base.Ui32(v185)>>(uint(v70&int32(7))%32)) & int32(1)
	goto L60
L59:
	;
	v192 = int32(0)
	goto L60
L60:
	;
	goto L57
L61:
	;
	goto L56
L62:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L65
L63:
	;
	goto L64
L64:
	;
	if l1&int32(512) == int32(0) {
		v232 = v48
		goto L1
	} else {
		goto L67
	}
L65:
	;
	if base.B2i32(base.Ui32(v70-int32(48)) < base.Ui32(int32(10)))|base.B2i32(base.Ui32(v70|int32(32)-int32(97)) < base.Ui32(int32(6))) != 0 {
		goto L5
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L68
L68:
	;
	if base.B2i32(v70 == int32(32))|base.B2i32(v70 == int32(9)) == int32(0) {
		v232 = v48
		goto L1
	} else {
		goto L69
	}
L69:
	;
	goto L5
L70:
	;
	goto L4
}
func F__ZNKSt3__212ctype_bynameIwE5do_isEPKwS3_Pm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v224 int32
	_ = v224
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	if l1 != l2 {
		v18 = l1
		v20 = l3
		for {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			if base.Ui32(v32) <= base.Ui32(int32(127)) {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32<<(uint(int32(2))%32))), 16502304, 4)))
				v224 = v37
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v224
			} else {
				v38 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v38
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v32 == v38 {
					v47 = int32(0)
				} else {
					v44 = F_wcschr(m, v32)
					mBase = m.M
					v47 = base.B2i32(v44 != int32(0))
				}
				if v47 != 0 {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v48 | int32(1)
				} else {
				}
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if base.Ui32(v32) <= base.Ui32(int32(254)) {
					v84 = base.B2i32(base.Ui32(int32(32)) < base.Ui32((v32+int32(1))&int32(127)))
				} else {
					v62 = int32(1)
					if base.Ui32(v32-int32(57344)) < base.Ui32(int32(8185)) {
						v82 = v62
					} else {
						if base.Ui32(v32) < base.Ui32(int32(8232)) {
							v82 = v62
						} else {
							if base.Ui32(v32-int32(8234)) < base.Ui32(int32(47062)) {
								v82 = v62
							} else {
								v73 = int32(65534)
								v82 = base.B2i32(v32&v73 != v73) & base.B2i32(base.Ui32(v32-int32(65532)) < base.Ui32(int32(1048580)))
							}
						}
					}
					v84 = v82
				}
				if v84 != 0 {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v85 | int32(2)
				} else {
				}
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if base.B2i32(base.Ui32(v32) < base.Ui32(int32(32)))|base.B2i32(base.Ui32(v32-int32(127)) < base.Ui32(int32(33)))|base.B2i32(v32&int32(-2) == int32(8232))|base.B2i32(base.Ui32(v32-int32(65529)) < base.Ui32(int32(3))) != 0 {
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v107 | int32(4)
				} else {
				}
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v113 = F_casemap(m, v32, int32(0))
				mBase = m.M
				if v113 != v32 {
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v115 | int32(8)
				} else {
				}
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v121 = F_casemap(m, v32, int32(1))
				mBase = m.M
				if v121 != v32 {
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v123 | int32(16)
				} else {
				}
				v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if base.Ui32(v32) <= base.Ui32(int32(131071)) {
					v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v32)>>(uint(int32(8))%32)))), 16493872, 1))))
					v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v32)>>(uint(int32(3))%32))&int32(31)|v136<<(uint(int32(5))%32))), 16493872, 1))))
					v148 = int32(base.Ui32(v140)>>(uint(v32&int32(7))%32)) & int32(1)
				} else {
					v148 = base.B2i32(base.Ui32(v32) < base.Ui32(int32(196606)))
				}
				if v148 != 0 {
					v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v149 | int32(32)
				} else {
				}
				v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if base.Ui32(v32-int32(48)) < base.Ui32(int32(10)) {
					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v158 | int32(64)
				} else {
				}
				v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if base.Ui32(v32) <= base.Ui32(int32(131071)) {
					v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v32)>>(uint(int32(8))%32)))), 16497776, 1))))
					v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v32)>>(uint(int32(3))%32))&int32(31)|v171<<(uint(int32(5))%32))), 16497776, 1))))
					v182 = int32(base.Ui32(v175)>>(uint(v32&int32(7))%32)) & int32(1)
				} else {
					v182 = int32(0)
				}
				if v182 != 0 {
					v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v183 | int32(128)
				} else {
				}
				v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if base.B2i32(base.Ui32(v32-int32(48)) < base.Ui32(int32(10)))|base.B2i32(base.Ui32(v32|int32(32)-int32(97)) < base.Ui32(int32(6))) != 0 {
					v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v199 | int32(256)
				} else {
				}
				v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if base.B2i32(v32 == int32(32))|base.B2i32(v32 == int32(9)) == int32(0) {
				} else {
					v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					v224 = v211 | int32(512)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v224
				}
			}
			v236 = int32(4)
			v239 = v18 + v236
			if v239 != l2 {
				v18 = v239
				v20 = v20 + v236
				continue
			} else {
				break
			}
			break
		}
		v242 = v239
	} else {
		v242 = l1
	}
	return v242
}
func F__ZNKSt3__214__codecvt_utf8IDsE9do_lengthER11__mbstate_tPKcS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v61 int32
	_ = v61
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v97 int32
	_ = v97
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	if l3-l2 < int32(3) {
		v31 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l4 == int32(0) {
		v120 = v31
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v13&int32(4) == int32(0) {
		v31 = l2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v18 != int32(239) {
		v31 = l2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v21 != int32(187) {
		v31 = l2
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if v26 == int32(191) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v29 = int32(3)
	goto L8
L7:
	;
	v29 = int32(0)
	goto L8
L8:
	;
	v31 = l2 + v29
	goto L1
L9:
	;
	return v120 - l2
L10:
	;
	if base.Ui32(l3) <= base.Ui32(v31) {
		v120 = v31
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v38 = v31
	v44 = int32(1)
	goto L12
L12:
	;
	v46 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	v48 = v46 & int32(255)
	if int32(0) <= v46 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v120 = v114
	goto L9
L14:
	;
	if base.Ui32(l3) <= base.Ui32(v114) {
		v120 = v114
		goto L9
	} else {
		goto L37
	}
L15:
	;
	if base.Ui32(v35) < base.Ui32(v48) {
		v120 = v38
		goto L9
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if base.Ui32(v46) < base.Ui32(int32(-62)) {
		v120 = v38
		goto L9
	} else {
		goto L19
	}
L18:
	;
	v114 = v38 + int32(1)
	goto L14
L19:
	;
	if base.Ui32(v46) <= base.Ui32(int32(-33)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if l3-v38 < int32(2) {
		v120 = v38
		goto L9
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v46) {
		v120 = v38
		goto L9
	} else {
		goto L26
	}
L23:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	if v61&int32(192) != int32(128) {
		v120 = v38
		goto L9
	} else {
		goto L24
	}
L24:
	;
	if base.Ui32(v35) < base.Ui32(v61&int32(63)|v48<<(uint(int32(6))%32)&int32(1984)) {
		v120 = v38
		goto L9
	} else {
		goto L25
	}
L25:
	;
	v114 = v38 + int32(2)
	goto L14
L26:
	;
	if l3-v38 < int32(3) {
		v120 = v38
		goto L9
	} else {
		goto L27
	}
L27:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))))
	v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	switch v48 - int32(224) {
	case 0:
		goto L31
	default:
		goto L29
	case 13:
		goto L30
	}
L28:
	;
	if v81&int32(192) != int32(128) {
		v120 = v38
		goto L9
	} else {
		goto L35
	}
L29:
	;
	if int32(-65) < v82 {
		v120 = v38
		goto L9
	} else {
		goto L34
	}
L30:
	;
	if v82 < int32(-96) {
		goto L28
	} else {
		goto L33
	}
L31:
	;
	if v82&int32(-32) == int32(-96) {
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v120 = v38
	goto L9
L33:
	;
	v120 = v38
	goto L9
L34:
	;
	goto L28
L35:
	;
	v97 = int32(63)
	if base.Ui32(v35) < base.Ui32(v81&v97|(v48<<(uint(int32(12))%32)&int32(61440)|v82&v97<<(uint(int32(6))%32))) {
		v120 = v38
		goto L9
	} else {
		goto L36
	}
L36:
	;
	v114 = v38 + int32(3)
	goto L14
L37:
	;
	if base.Ui32(v44) < base.Ui32(l4) {
		v38 = v114
		v44 = v44 + int32(1)
		goto L12
	} else {
		goto L38
	}
L38:
	;
	goto L13
}
func F__ZNKSt3__214collate_bynameIcE10do_compareEPKcS3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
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
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int64
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v161 int64
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int64
	_ = v178
	var v183 int32
	_ = v183
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = l2 - l1
	if base.Ui32(v14) < base.Ui32(int32(2147483640)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 19, 1))))
	if v146 < int32(0) {
		goto L54
	} else {
		goto L55
	}
L2:
	;
	if base.Ui32(v14) <= base.Ui32(int32(10)) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L9
	} else {
		goto L53
	}
L5:
	;
	if l1 == l2 {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 31, 1))) = uint8(v14)
	v35 = v12 + int32(20)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v23 = v14 | int32(7)
	v26 = F__Znwm(m, v23+int32(1))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v23 - int32(2147483647)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v14
	v35 = v26
	goto L5
L11:
	;
	v42 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v35)), 0, 1))) = uint8(v42)
	goto L14
L12:
	;
	if v14 == int32(0) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	base.MemoryCopy(m, v35, l1, v14)
	goto L11
L14:
	;
	v44 = l4 - l3
	if base.Ui32(int32(2147483640)) <= base.Ui32(v44) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v122 = int32(m.ExcTag)
	v123 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v126 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 31, 1))))
	if v126 < int32(0) {
		goto L46
	} else {
		goto L47
	}
L17:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L16
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if base.Ui32(v44) <= base.Ui32(int32(10)) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	if l3 == l4 {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 19, 1))) = uint8(v44)
	v65 = v12 + int32(8)
	goto L21
L23:
	;
	goto L24
L24:
	;
	v57 = v44 | int32(7) + int32(1)
	v58 = F__Znwm(m, v57)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v57 | int32(-2147483648)
	v65 = v58
	goto L21
L26:
	;
	v72 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v44)), 0, 1))) = uint8(v72)
	goto L29
L27:
	;
	if v44 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	base.MemoryCopy(m, v65, l3, v44)
	goto L26
L29:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	v78 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 31, 1))))
	if v78 < int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v81 = v75
	goto L34
L33:
	;
	v81 = v12 + int32(20)
	goto L34
L34:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v85 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 19, 1))))
	if v85 < int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v88 = v82
	goto L37
L36:
	;
	v88 = v12 + int32(8)
	goto L37
L37:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	if v92 == int32(0) {
		v115 = v91
		v116 = v92
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L1
L39:
	;
	v117 = v116 - v115
	goto L38
L40:
	;
	if v91 != v92 {
		v115 = v91
		v116 = v92
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v96 = int32(1)
	v100 = v81 + v96
	v101 = v88 + v96
	goto L42
L42:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	if v105 == int32(0) {
		v115 = v104
		v116 = v105
		goto L39
	} else {
		goto L44
	}
L43:
	;
	v115 = v104
	v116 = v105
	goto L39
L44:
	;
	v108 = int32(1)
	if v104 == v105 {
		v100 = v100 + v108
		v101 = v101 + v108
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if v130 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	goto L48
L48:
	;
	{
		m.ExcTag = uint32(v122)
		m.ExcVals[0] = uint64(v123)
		m.ExcPending = 1
	}
	goto L9
L49:
	;
	goto L48
L50:
	;
	F_dlfree(m, v130)
	mBase = m.M
	goto L49
L51:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v134 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v138 = F_malloc_usable_size(m, v130)
	mBase = m.M
	v141 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v138))
	goto L50
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if v150 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	goto L56
L56:
	;
	v163 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 31, 1))))
	if v163 < int32(0) {
		goto L61
	} else {
		goto L62
	}
L57:
	;
	goto L56
L58:
	;
	F_dlfree(m, v150)
	mBase = m.M
	goto L57
L59:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v154 == int32(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v158 = F_malloc_usable_size(m, v150)
	mBase = m.M
	v161 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v158))
	goto L58
L61:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if v167 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	goto L63
L63:
	;
	m.G0 = v12 + int32(32)
	v183 = int32(0)
	return base.B2i32(v183 < v117) - base.B2i32(v117 < v183)
L64:
	;
	goto L63
L65:
	;
	F_dlfree(m, v167)
	mBase = m.M
	goto L64
L66:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v171 == int32(0) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v175 = F_malloc_usable_size(m, v167)
	mBase = m.M
	v178 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v175))
	goto L65
}
func F__ZNKSt3__215__codecvt_utf16IDiLb0EE9do_lengthER11__mbstate_tPKcS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v94 int32
	_ = v94
	var v105 int32
	_ = v105
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if l3-l2 < int32(2) {
		v30 = l2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v105 - l2
L2:
	;
	v32 = l3 - int32(1)
	if base.Ui32(v32) <= base.Ui32(v30) {
		v105 = v30
		goto L9
	} else {
		goto L10
	}
L3:
	;
	if v7&int32(4) == int32(0) {
		v30 = l2
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v20 != int32(254) {
		v30 = l2
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v25 == int32(255) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v28 = int32(2)
	goto L8
L7:
	;
	v28 = int32(0)
	goto L8
L8:
	;
	v30 = l2 + v28
	goto L2
L9:
	;
	goto L1
L10:
	;
	if l4 == int32(0) {
		v105 = v30
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v41 = int32(1)
	v42 = v30
	goto L12
L12:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v49 = v47 << (uint(int32(8)) % 32)
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	v51 = v49 | v50
	v53 = v49 & int32(64512)
	if v53 != int32(55296) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v105 = v94
	goto L9
L14:
	;
	if base.Ui32(v32) <= base.Ui32(v94) {
		v105 = v94
		goto L9
	} else {
		goto L26
	}
L15:
	;
	if v53 == int32(56320) {
		v105 = v42
		goto L9
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if l3-v42 < int32(4) {
		v105 = v42
		goto L9
	} else {
		goto L23
	}
L18:
	;
	v60 = base.B2i32(base.Ui32(v6) < base.Ui32(v51))
	if base.Ui32(v6) < base.Ui32(v51) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v61 = int32(0)
	goto L21
L20:
	;
	v61 = int32(2)
	goto L21
L21:
	;
	v62 = v42 + v61
	if v60 == int32(0) {
		v94 = v62
		goto L14
	} else {
		goto L22
	}
L22:
	;
	v105 = v62
	goto L9
L23:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))))
	if v68&int32(252) != int32(220) {
		v105 = v42
		goto L9
	} else {
		goto L24
	}
L24:
	;
	v73 = int32(10)
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 3, 1))))
	if base.Ui32(v6) < base.Ui32(v51<<(uint(v73)%32)&int32(983040)|v50<<(uint(v73)%32)&int32(64512)|(v82|v68<<(uint(int32(8))%32)&int32(768))+int32(65536)) {
		v105 = v42
		goto L9
	} else {
		goto L25
	}
L25:
	;
	v94 = v42 + int32(4)
	goto L14
L26:
	;
	if base.Ui32(v41) < base.Ui32(l4) {
		v41 = v41 + int32(1)
		v42 = v94
		goto L12
	} else {
		goto L27
	}
L27:
	;
	goto L13
}
func F__ZNKSt3__215__codecvt_utf16IDsLb0EE13do_max_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v2 = int32(4)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v4&v2 != 0 {
		v7 = v2
	} else {
		v7 = int32(2)
	}
	return v7
}
func F__ZNKSt3__215__codecvt_utf16IwLb1EE6do_outER11__mbstate_tPKwS5_RS5_PcS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v13&int32(2) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v96
	return v95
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
		v95 = v25
		v96 = l2
		v99 = v24
		goto L1
	} else {
		goto L8
	}
L5:
	;
	v95 = int32(1)
	v96 = l2
	v99 = l5
	goto L1
L6:
	;
	goto L7
L7:
	;
	v20 = int32(65279)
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
	v95 = v25
	v96 = v92
	v99 = v90
	goto L1
L11:
	;
	v95 = int32(2)
	v96 = v29
	v99 = v32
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
	v95 = int32(2)
	v96 = v29
	v99 = v32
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
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))) = uint8(v87)
	v90 = v84 + int32(1)
	v92 = v29 + int32(4)
	if base.Ui32(v92) < base.Ui32(l3) {
		v29 = v92
		v32 = v90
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
	v95 = int32(1)
	v96 = v29
	v99 = v32
	goto L1
L22:
	;
	goto L23
L23:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v38)
	v84 = v32 + int32(1)
	v87 = int32(base.Ui32(v38) >> (uint(int32(8)) % 32))
	goto L17
L24:
	;
	v95 = int32(1)
	v96 = v29
	v99 = v32
	goto L1
L25:
	;
	goto L26
L26:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2, 1))) = uint8(v38)
	v62 = int32(base.Ui32(v38) >> (uint(int32(10)) % 32))
	v66 = v62&int32(1984) + int32(16320)
	v69 = v66 | v62&int32(63)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v69)
	v71 = int32(8)
	v74 = int32(base.Ui32(v66)>>(uint(v71)%32)) | int32(216)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))) = uint8(v74)
	v76 = int32(3)
	v84 = v32 + v76
	v87 = int32(base.Ui32(v38)>>(uint(v71)%32))&v76 | int32(-36)
	goto L17
L27:
	;
	goto L10
}
func F__ZNKSt3__215time_get_bynameIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3__xEv(m *base.Module, l0 int32) int32 {
	return l0 + int32(520)
}
func F__ZNKSt3__215time_get_bynameIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE13do_date_orderEv(m *base.Module, l0 int32) int32 {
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v407 int32
	_ = v407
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
	return v407
L2:
	;
	if v14 < v4 {
		goto L26
	} else {
		goto L27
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
		v56 = v4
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
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v23 == int32(37) {
		v56 = v4
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v26 = int32(1)
	if v17 == v26 {
		v56 = v26
		goto L2
	} else {
		goto L11
	}
L11:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v29 == int32(37) {
		v56 = v26
		goto L2
	} else {
		goto L12
	}
L12:
	;
	v32 = int32(2)
	if v17 == v32 {
		v56 = v32
		goto L2
	} else {
		goto L13
	}
L13:
	;
	if v14 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v37 = v12
	goto L16
L15:
	;
	v37 = v11
	goto L16
L16:
	;
	v41 = v32
	v43 = v37 + int32(8)
	goto L17
L17:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v47 == int32(37) {
		v56 = v41
		goto L2
	} else {
		goto L19
	}
L18:
	;
	v56 = v17
	goto L2
L19:
	;
	v53 = v41 + int32(1)
	if v17 != v53 {
		v41 = v53
		v43 = v43 + int32(4)
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	goto L1
L22:
	;
	v407 = int32(0)
	goto L21
L23:
	;
	v306 = v56 + int32(2)
	if base.Ui32(v17) <= base.Ui32(v306) {
		v333 = v306
		goto L101
	} else {
		goto L102
	}
L24:
	;
	v209 = v56 + int32(2)
	if base.Ui32(v17) <= base.Ui32(v209) {
		v236 = v209
		goto L72
	} else {
		goto L73
	}
L25:
	;
	v72 = v56 + int32(2)
	if base.Ui32(v17) <= base.Ui32(v72) {
		v99 = v72
		goto L29
	} else {
		goto L30
	}
L26:
	;
	v64 = v12
	goto L28
L27:
	;
	v64 = v11
	goto L28
L28:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56<<(uint(int32(2))%32)+v64+int32(4))), 0, 4)))
	switch v68 - int32(89) {
	case 0, 32:
		goto L25
	default:
		goto L22
	case 11:
		goto L23
	case 20:
		goto L24
	}
L29:
	;
	if v17 == v99 {
		goto L22
	} else {
		goto L38
	}
L30:
	;
	if v14 < int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v78 = v12
	goto L33
L32:
	;
	v78 = v11
	goto L33
L33:
	;
	v83 = v56<<(uint(int32(2))%32) + v78 + int32(8)
	v84 = v72
	goto L34
L34:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	if v89 == int32(37) {
		v99 = v84
		goto L29
	} else {
		goto L36
	}
L35:
	;
	goto L22
L36:
	;
	v95 = v84 + int32(1)
	if v17 != v95 {
		v83 = v83 + int32(4)
		v84 = v95
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	if v14 < int32(0) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v163 = v99 + int32(2)
	if base.Ui32(v17) <= base.Ui32(v163) {
		v191 = v163
		goto L58
	} else {
		goto L59
	}
L40:
	;
	v117 = v99 + int32(2)
	if base.Ui32(v17) <= base.Ui32(v117) {
		v145 = v117
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v109 = v12
	goto L43
L42:
	;
	v109 = v11
	goto L43
L43:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99<<(uint(int32(2))%32)+v109+int32(4))), 0, 4)))
	switch v113 - int32(100) {
	case 0:
		goto L39
	default:
		goto L22
	case 9:
		goto L40
	}
L44:
	;
	if v17 == v145 {
		goto L22
	} else {
		goto L53
	}
L45:
	;
	if v14 < int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v123 = v12
	goto L48
L47:
	;
	v123 = v11
	goto L48
L48:
	;
	v128 = v99<<(uint(int32(2))%32) + v123 + int32(8)
	v130 = v117
	goto L49
L49:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	if v134 == int32(37) {
		v145 = v130
		goto L44
	} else {
		goto L51
	}
L50:
	;
	goto L22
L51:
	;
	v140 = v130 + int32(1)
	if v17 != v140 {
		v128 = v128 + int32(4)
		v130 = v140
		goto L49
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	if v14 < int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v155 = v12
	goto L56
L55:
	;
	v155 = v11
	goto L56
L56:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145<<(uint(int32(2))%32)+v155+int32(4))), 0, 4)))
	if v159 != int32(100) {
		goto L22
	} else {
		goto L57
	}
L57:
	;
	v407 = int32(3)
	goto L21
L58:
	;
	if v17 == v191 {
		goto L22
	} else {
		goto L67
	}
L59:
	;
	if v14 < int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v169 = v12
	goto L62
L61:
	;
	v169 = v11
	goto L62
L62:
	;
	v174 = v99<<(uint(int32(2))%32) + v169 + int32(8)
	v176 = v163
	goto L63
L63:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	if v180 == int32(37) {
		v191 = v176
		goto L58
	} else {
		goto L65
	}
L64:
	;
	goto L22
L65:
	;
	v186 = v176 + int32(1)
	if v17 != v186 {
		v174 = v174 + int32(4)
		v176 = v186
		goto L63
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	if v14 < int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v201 = v12
	goto L70
L69:
	;
	v201 = v11
	goto L70
L70:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191<<(uint(int32(2))%32)+v201+int32(4))), 0, 4)))
	if v205 != int32(109) {
		goto L22
	} else {
		goto L71
	}
L71:
	;
	v407 = int32(4)
	goto L21
L72:
	;
	if v17 == v236 {
		goto L22
	} else {
		goto L81
	}
L73:
	;
	if v14 < int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v215 = v12
	goto L76
L75:
	;
	v215 = v11
	goto L76
L76:
	;
	v220 = v56<<(uint(int32(2))%32) + v215 + int32(8)
	v221 = v209
	goto L77
L77:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	if v226 == int32(37) {
		v236 = v221
		goto L72
	} else {
		goto L79
	}
L78:
	;
	goto L22
L79:
	;
	v232 = v221 + int32(1)
	if v17 != v232 {
		v220 = v220 + int32(4)
		v221 = v232
		goto L77
	} else {
		goto L80
	}
L80:
	;
	goto L78
L81:
	;
	if v14 < int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v246 = v12
	goto L84
L83:
	;
	v246 = v11
	goto L84
L84:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236<<(uint(int32(2))%32)+v246+int32(4))), 0, 4)))
	if v250 != int32(100) {
		goto L22
	} else {
		goto L85
	}
L85:
	;
	v254 = v236 + int32(2)
	if base.Ui32(v17) <= base.Ui32(v254) {
		v282 = v254
		goto L86
	} else {
		goto L87
	}
L86:
	;
	if v17 == v282 {
		goto L22
	} else {
		goto L95
	}
L87:
	;
	if v14 < int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v260 = v12
	goto L90
L89:
	;
	v260 = v11
	goto L90
L90:
	;
	v265 = v236<<(uint(int32(2))%32) + v260 + int32(8)
	v267 = v254
	goto L91
L91:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	if v271 == int32(37) {
		v282 = v267
		goto L86
	} else {
		goto L93
	}
L92:
	;
	goto L22
L93:
	;
	v277 = v267 + int32(1)
	if v17 != v277 {
		v265 = v265 + int32(4)
		v267 = v277
		goto L91
	} else {
		goto L94
	}
L94:
	;
	goto L92
L95:
	;
	v287 = int32(2)
	if v14 < int32(0) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v290 = v12
	goto L98
L97:
	;
	v290 = v11
	goto L98
L98:
	;
	v292 = v282 + int32(1)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+v292<<(uint(int32(2))%32))), 0, 4)))
	if v296 == int32(121) {
		v407 = v287
		goto L21
	} else {
		goto L99
	}
L99:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+v292<<(uint(int32(2))%32))), 0, 4)))
	if v302 != int32(89) {
		goto L22
	} else {
		goto L100
	}
L100:
	;
	v407 = v287
	goto L21
L101:
	;
	if v17 == v333 {
		goto L22
	} else {
		goto L110
	}
L102:
	;
	if v14 < int32(0) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v312 = v12
	goto L105
L104:
	;
	v312 = v11
	goto L105
L105:
	;
	v317 = v56<<(uint(int32(2))%32) + v312 + int32(8)
	v318 = v306
	goto L106
L106:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4)))
	if v323 == int32(37) {
		v333 = v318
		goto L101
	} else {
		goto L108
	}
L107:
	;
	goto L22
L108:
	;
	v329 = v318 + int32(1)
	if v17 != v329 {
		v317 = v317 + int32(4)
		v318 = v329
		goto L106
	} else {
		goto L109
	}
L109:
	;
	goto L107
L110:
	;
	if v14 < int32(0) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v343 = v12
	goto L113
L112:
	;
	v343 = v11
	goto L113
L113:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333<<(uint(int32(2))%32)+v343+int32(4))), 0, 4)))
	if v347 != int32(109) {
		goto L22
	} else {
		goto L114
	}
L114:
	;
	v351 = v333 + int32(2)
	if base.Ui32(v17) <= base.Ui32(v351) {
		v379 = v351
		goto L115
	} else {
		goto L116
	}
L115:
	;
	if v17 == v379 {
		goto L22
	} else {
		goto L124
	}
L116:
	;
	if v14 < int32(0) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v357 = v12
	goto L119
L118:
	;
	v357 = v11
	goto L119
L119:
	;
	v362 = v333<<(uint(int32(2))%32) + v357 + int32(8)
	v364 = v351
	goto L120
L120:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	if v368 == int32(37) {
		v379 = v364
		goto L115
	} else {
		goto L122
	}
L121:
	;
	goto L22
L122:
	;
	v374 = v364 + int32(1)
	if v17 != v374 {
		v362 = v362 + int32(4)
		v364 = v374
		goto L120
	} else {
		goto L123
	}
L123:
	;
	goto L121
L124:
	;
	v384 = int32(1)
	if v14 < int32(0) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v391 = v12
	goto L127
L126:
	;
	v391 = v11
	goto L127
L127:
	;
	v392 = (v379+v384)<<(uint(int32(2))%32) + v391
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4)))
	if v393 == int32(121) {
		v407 = v384
		goto L21
	} else {
		goto L128
	}
L128:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4)))
	if v396 == int32(89) {
		v407 = v384
		goto L21
	} else {
		goto L129
	}
L129:
	;
	goto L22
}
func F__ZNKSt3__220__time_get_c_storageIwE3__xEv(m *base.Module, l0 int32) int32 {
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
	v5 = base.AtomicLoad32_8u(m, int32(27464848), int32(0))
	if v5&int32(1) != 0 {
		return int32(27464836)
	} else {
		v9 = F___cxa_guard_acquire(m, int32(27464848))
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				return int32(27464836)
			} else {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEC2B8ne200100ILi0EEEPKw(m, int32(27464836), int32(16503700))
				v18 = m.ExcPending
				if v18 != 0 {
					v19 = int32(m.ExcTag)
					v20 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v2
					F___cxa_guard_abort(m, int32(27464848))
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
					F___cxa_atexit(m, int32(6977))
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						F___cxa_guard_release(m, int32(27464848))
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							return int32(27464836)
						}
					}
				}
			}
		}
	}
}
func F__ZNKSt3__25ctypeIwE10do_toupperEw(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	if base.Ui32(l1) <= base.Ui32(int32(127)) {
		v6 = m.G0
		v9 = base.AtomicLoad32_8u(m, int32(27464524), int32(0))
		if v9&int32(1) != 0 {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
			v41 = F_casemap(m, l1, int32(1))
			mBase = m.M
			if v41 != l1 {
				v43 = l1 - int32(32)
			} else {
				v43 = l1
			}
			v46 = v43
			return v46
		} else {
			v13 = F___cxa_guard_acquire(m, int32(27464524))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v13 == int32(0) {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
					v41 = F_casemap(m, l1, int32(1))
					mBase = m.M
					if v41 != l1 {
						v43 = l1 - int32(32)
					} else {
						v43 = l1
					}
					v46 = v43
					return v46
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
							v41 = F_casemap(m, l1, int32(1))
							mBase = m.M
							if v41 != l1 {
								v43 = l1 - int32(32)
							} else {
								v43 = l1
							}
							v46 = v43
							return v46
						}
					}
				}
			}
		}
	} else {
		v46 = l1
		return v46
	}
}
func F__ZNKSt3__25ctypeIwE11do_scan_notEmPKwS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if l2 == l3 {
		v24 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v24
L2:
	;
	v8 = l2
	goto L3
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if base.Ui32(int32(127)) < base.Ui32(v10) {
		v24 = v8
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v24 = v20
	goto L1
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10<<(uint(int32(2))%32))), 16502304, 4)))
	if v15&l1 == int32(0) {
		v24 = v8
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v20 = v8 + int32(4)
	if v20 != l3 {
		v8 = v20
		goto L3
	} else {
		goto L7
	}
L7:
	;
	goto L4
}
func F__ZNKSt3__25ctypeIwE5do_isEmw(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	if base.Ui32(l2) <= base.Ui32(int32(127)) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2<<(uint(int32(2))%32))), 16502304, 4)))
		v13 = base.B2i32(v9&l1 != int32(0))
	} else {
		v13 = int32(0)
	}
	return v13
}
func F__ZNKSt3__25ctypeIwE8do_widenEPKcS3_Pw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	if l1 == l2 {
		return l1
	} else {
		v10 = (l2 - l1) & int32(7)
		if v10 == int32(0) {
			v26 = l1
			v29 = l3
		} else {
			v13 = l1
			v16 = l3
			v17 = v10
			for {
				v18 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v18
				v21 = v16 + int32(4)
				v22 = int32(1)
				v23 = v13 + v22
				v25 = v17 - v22
				if v25 != 0 {
					v13 = v23
					v16 = v21
					v17 = v25
					continue
				} else {
					break
				}
				break
			}
			v26 = v23
			v29 = v21
		}
		if base.Ui32(l1-l2) <= base.Ui32(int32(-8)) {
			v34 = v26
			v37 = v29
			for {
				v39 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v39
				v41 = int32(4)
				v45 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(1))), 0, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v41)), 0, 4))) = v45
				v47 = int32(8)
				v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(2))), 0, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v47)), 0, 4))) = v51
				v57 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(3))), 0, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(12))), 0, 4))) = v57
				v63 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v41)), 0, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(16))), 0, 4))) = v63
				v69 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(5))), 0, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(20))), 0, 4))) = v69
				v75 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(6))), 0, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(24))), 0, 4))) = v75
				v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(7))), 0, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(28))), 0, 4))) = v81
				v86 = v34 + v47
				if v86 != l2 {
					v34 = v86
					v37 = v37 + int32(32)
					continue
				} else {
					break
				}
				break
			}
			v88 = v86
		} else {
			v88 = v26
		}
		return v88
	}
}
func F__ZNKSt3__25ctypeIwE9do_narrowEPKwS3_cPc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	if l1 != l2 {
		v8 = l1
		v11 = l4
		for {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			if base.Ui32(v12) < base.Ui32(int32(128)) {
				v15 = v12
			} else {
				v15 = l3
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v15)
			v20 = v8 + int32(4)
			if v20 != l2 {
				v8 = v20
				v11 = v11 + int32(1)
				continue
			} else {
				break
			}
			break
		}
		v23 = v20
	} else {
		v23 = l1
	}
	return v23
}
func F__ZNKSt3__27codecvtIcc11__mbstate_tE6do_outERS1_PKcS5_RS5_PcS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = l5
	return int32(3)
}
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_getES4_S4_RNS_8ios_baseERjRPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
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
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v411 int32
	_ = v411
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int64
	_ = v481
	var v486 int32
	_ = v486
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v548 int32
	_ = v548
	var v549 int64
	_ = v549
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v567 int64
	_ = v567
	var v574 int32
	_ = v574
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v594 int64
	_ = v594
	v12 = m.G0
	v14 = v12 + int32(-64)
	m.G0 = v14
	v20 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(-36), l3+int32(28))
	mBase = m.M
	goto L1
L1:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4))) = int32(27464712)
	goto L2
L2:
	;
	v26 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27464712), int32(0), 4)))))
	if v26 != int32(-1) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v81 = F__ZNSt3__26localeD1Ev(m, v12+int32(-36))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L16
	} else {
		goto L18
	}
L4:
	;
	v68 = int32(m.ExcTag)
	v69 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v74 = F__ZNSt3__26localeD1Ev(m, v12+int32(-36))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L16
	} else {
		goto L17
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v12 + int32(-4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v12 + int32(-32)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464712), v12+int32(-48), int32(6967))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464716, 0, 4)))
	v44 = v42 - int32(1)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if base.Ui32(v44) < base.Ui32((v45-v46)>>(uint(int32(2))%32)) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L7
L9:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 32, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32) int32)(m, v54, int32(16501840), int32(16501866), v12+int32(-32))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L4
	} else {
		goto L15
	}
L10:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v44<<(uint(int32(2))%32))), 0, 4)))
	if v54 != 0 {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L4
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	goto L3
L16:
	;
	return int32(0)
L17:
	;
	{
		m.ExcTag = uint32(v68)
		m.ExcVals[0] = uint64(v69)
		m.ExcPending = 1
	}
	goto L16
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(-40))), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = int64(0)
	goto L21
L19:
	;
	v579 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	if v579 < int32(0) {
		goto L204
	} else {
		goto L205
	}
L20:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v574 | int32(2)
	goto L19
L21:
	;
	v93 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v12+int32(-48), int32(10), int32(0))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v525^base.B2i32(v535 == int32(-1)) != 0 {
		goto L19
	} else {
		goto L203
	}
L23:
	;
	v548 = int32(m.ExcTag)
	v549 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v552 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	if v552 < int32(0) {
		goto L196
	} else {
		goto L197
	}
L24:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v100 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	if v100 < int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v103 = v97
	goto L27
L26:
	;
	v103 = v12 + int32(-48)
	goto L27
L27:
	;
	v105 = l1
	v106 = l2
	v107 = v103
	v111 = v103
	goto L28
L28:
	;
	if v105 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v439 = v434 - v436
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v441 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	if v441 < int32(0) {
		goto L148
	} else {
		goto L149
	}
L30:
	;
	if v106 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L31:
	;
	v131 = int32(0)
	v132 = int32(1)
	goto L30
L32:
	;
	goto L33
L33:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4)))
	if v119 != v120 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v131 = v105
	v132 = int32(0)
	goto L30
L35:
	;
	goto L36
L36:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 36, 4)))
	v126 = m.T0[v125].(func(*base.Module, int32) int32)(m, v105)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L23
	} else {
		goto L37
	}
L37:
	;
	v129 = base.B2i32(v126 == int32(-1))
	if v126 == int32(-1) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v130 = int32(0)
	goto L40
L39:
	;
	v130 = v105
	goto L40
L40:
	;
	v131 = v130
	v132 = v129
	goto L30
L41:
	;
	goto L29
L42:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v155 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	if v155 < int32(0) {
		goto L56
	} else {
		goto L57
	}
L43:
	;
	v135 = int32(0)
	if v132 == v135 {
		v152 = v135
		goto L42
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 12, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16, 4)))
	if v138 != v139 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v433 = v135
	v434 = v107
	v436 = v111
	goto L41
L47:
	;
	if v132 == int32(0) {
		v433 = v106
		v434 = v107
		v436 = v111
		goto L41
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 36, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32) int32)(m, v106)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L23
	} else {
		goto L51
	}
L50:
	;
	v152 = v106
	goto L42
L51:
	;
	v149 = base.B2i32(v146 == int32(-1))
	if v146 == int32(-1) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v150 = int32(0)
	goto L54
L53:
	;
	v150 = v106
	goto L54
L54:
	;
	if v132 == v149 {
		v433 = v150
		v434 = v107
		v436 = v111
		goto L41
	} else {
		goto L55
	}
L55:
	;
	v152 = v150
	goto L42
L56:
	;
	v158 = v154
	goto L58
L57:
	;
	v158 = v155
	goto L58
L58:
	;
	if v111+v158 == v107 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	if int32(0) < v158 {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	v223 = v107
	v225 = v111
	goto L61
L61:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 12, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 16, 4)))
	if v227 == v228 {
		goto L90
	} else {
		goto L91
	}
L62:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v188 = v184&int32(2147483647) - int32(1)
	v190 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	v192 = base.B2i32(v190 < int32(0))
	if v190 < int32(0) {
		goto L72
	} else {
		goto L73
	}
L63:
	;
	v166 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v12+int32(-48), v158, int32(0))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L23
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v169 = v158 << (uint(int32(1)) % 32)
	if v155 < int32(0) {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L62
L67:
	;
	v181 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v179)), 0, 1))) = uint8(v181)
	goto L62
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v169
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v179 = v173
	goto L67
L69:
	;
	goto L70
L70:
	;
	v175 = v169 & int32(126)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))) = uint8(v175)
	v179 = v12 + int32(-48)
	goto L67
L71:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v218 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	if v218 < int32(0) {
		goto L86
	} else {
		goto L87
	}
L72:
	;
	v193 = v188
	goto L74
L73:
	;
	v193 = int32(10)
	goto L74
L74:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	if v190 < int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v195 = v194
	goto L77
L76:
	;
	v195 = v190
	goto L77
L77:
	;
	if base.Ui32(v195) < base.Ui32(v193) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v201 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v12+int32(-48), v193-v195, int32(0))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L23
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	if v190 < int32(0) {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	goto L71
L82:
	;
	v213 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v193)), 0, 1))) = uint8(v213)
	goto L71
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v188
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v211 = v206
	goto L82
L84:
	;
	goto L85
L85:
	;
	v207 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))) = uint8(v207)
	v211 = v12 + int32(-48)
	goto L82
L86:
	;
	v221 = v215
	goto L88
L87:
	;
	v221 = v12 + int32(-48)
	goto L88
L88:
	;
	v223 = v221 + v158
	v225 = v221
	goto L61
L89:
	;
	if v223 != v225 {
		goto L95
	} else {
		goto L96
	}
L90:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 36, 4)))
	v232 = m.T0[v231].(func(*base.Module, int32) int32)(m, v131)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L23
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 1))))
	v235 = v234
	goto L89
L93:
	;
	v235 = v232
	goto L89
L94:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))) = uint8(v419)
	v422 = v223 + int32(1)
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 12, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 16, 4)))
	if v423 == v424 {
		goto L143
	} else {
		goto L144
	}
L95:
	;
	v247 = v12 + int32(-32)
	v248 = base.I32_extend8_s(v235)
	v249 = int32(26)
	if v247&int32(3) == int32(0) {
		goto L103
	} else {
		goto L104
	}
L96:
	;
	v239 = v235 & int32(255)
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 1))))
	if v239 == v240 {
		v419 = int32(43)
		goto L94
	} else {
		goto L97
	}
L97:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 57, 1))))
	if v239 != v242 {
		goto L95
	} else {
		goto L98
	}
L98:
	;
	v419 = int32(45)
	goto L94
L99:
	;
	if v396 != 0 {
		goto L133
	} else {
		goto L134
	}
L100:
	;
	v396 = int32(0)
	goto L99
L101:
	;
	v374 = v366
	v375 = v367
	goto L127
L102:
	;
	if v321 == int32(0) {
		goto L100
	} else {
		goto L118
	}
L103:
	;
	v319 = v247
	v320 = v249
	v321 = int32(1)
	goto L102
L104:
	;
	goto L105
L105:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))))
	if v261 == v248&int32(255) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v366 = v247
	v367 = v249
	goto L101
L107:
	;
	goto L108
L108:
	;
	v266 = int32(25)
	v270 = v12 + int32(-31)
	if v270&int32(3) == int32(0) {
		v319 = v270
		v320 = v266
		v321 = int32(1)
		goto L102
	} else {
		goto L109
	}
L109:
	;
	goto L110
L110:
	;
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
	if v277 == v248&int32(255) {
		v366 = v270
		v367 = v266
		goto L101
	} else {
		goto L111
	}
L111:
	;
	v282 = int32(24)
	v286 = v12 + int32(-30)
	if v286&int32(3) == int32(0) {
		v319 = v286
		v320 = v282
		v321 = int32(1)
		goto L102
	} else {
		goto L112
	}
L112:
	;
	goto L113
L113:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 1))))
	if v293 == v248&int32(255) {
		v366 = v286
		v367 = v282
		goto L101
	} else {
		goto L114
	}
L114:
	;
	v298 = int32(23)
	v302 = v12 + int32(-29)
	if v302&int32(3) == int32(0) {
		v319 = v302
		v320 = v298
		v321 = int32(1)
		goto L102
	} else {
		goto L115
	}
L115:
	;
	goto L116
L116:
	;
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 1))))
	if v309 == v248&int32(255) {
		v366 = v302
		v367 = v298
		goto L101
	} else {
		goto L117
	}
L117:
	;
	v319 = v12 + int32(-28)
	v320 = int32(22)
	v321 = int32(1)
	goto L102
L118:
	;
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))))
	if v324 == v248&int32(255) {
		v358 = v319
		v359 = v320
		goto L119
	} else {
		goto L120
	}
L119:
	;
	if v359 == int32(0) {
		goto L100
	} else {
		goto L126
	}
L120:
	;
	if base.Ui32(v320) < base.Ui32(int32(4)) {
		v358 = v319
		v359 = v320
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v337 = v319
	v338 = v320
	goto L122
L122:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
	v342 = v341 ^ v248&int32(255)*int32(16843009)
	v345 = int32(-2139062144)
	if (int32(16843008)-v342|v342)&v345 != v345 {
		v366 = v337
		v367 = v338
		goto L101
	} else {
		goto L124
	}
L123:
	;
	v358 = v350
	v359 = v352
	goto L119
L124:
	;
	v349 = int32(4)
	v350 = v337 + v349
	v352 = v338 - v349
	if base.Ui32(int32(3)) < base.Ui32(v352) {
		v337 = v350
		v338 = v352
		goto L122
	} else {
		goto L125
	}
L125:
	;
	goto L123
L126:
	;
	v366 = v358
	v367 = v359
	goto L101
L127:
	;
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 1))))
	if v248&int32(255) == v377 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	goto L100
L129:
	;
	v396 = v374
	goto L99
L130:
	;
	goto L131
L131:
	;
	v379 = int32(1)
	v382 = v375 - v379
	if v382 != 0 {
		v374 = v374 + v379
		v375 = v382
		goto L127
	} else {
		goto L132
	}
L132:
	;
	goto L128
L133:
	;
	v397 = v396
	goto L135
L134:
	;
	v397 = v12 + int32(-6)
	goto L135
L135:
	;
	v400 = v397 - (v12 + int32(-32))
	if int32(23) < v400 {
		v433 = v152
		v434 = v223
		v436 = v225
		goto L41
	} else {
		goto L136
	}
L136:
	;
	if int32(22) <= v400 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	if v223 == v225 {
		v433 = v152
		v434 = v223
		v436 = v225
		goto L41
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400+int32(16501840))), 0, 1))))
	v419 = v416
	goto L94
L140:
	;
	if int32(2) < v223-v225 {
		v433 = v152
		v434 = v223
		v436 = v225
		goto L41
	} else {
		goto L141
	}
L141:
	;
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223-int32(1))), 0, 1))))
	if v411 != int32(48) {
		v433 = v152
		v434 = v223
		v436 = v225
		goto L41
	} else {
		goto L142
	}
L142:
	;
	goto L139
L143:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 40, 4)))
	v428 = m.T0[v427].(func(*base.Module, int32) int32)(m, v131)
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L23
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 12, 4))) = v423 + int32(1)
	v105 = v131
	v106 = v152
	v107 = v422
	v111 = v225
	goto L28
L146:
	;
	v105 = v131
	v106 = v152
	v107 = v422
	v111 = v225
	goto L28
L147:
	;
	v465 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v469 = base.AtomicLoad32_8u(m, int32(27464524), int32(0))
	if v469&int32(1) != 0 {
		goto L159
	} else {
		goto L160
	}
L148:
	;
	v444 = v440
	goto L150
L149:
	;
	v444 = v441
	goto L150
L150:
	;
	if base.Ui32(v444) < base.Ui32(v439) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v450 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v12+int32(-48), v439-v444, int32(0))
	mBase = m.M
	v451 = m.ExcPending
	if v451 != 0 {
		goto L23
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	if v441 < int32(0) {
		goto L156
	} else {
		goto L157
	}
L154:
	;
	goto L147
L155:
	;
	v463 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461+v439)), 0, 1))) = uint8(v463)
	goto L147
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v439
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v461 = v455
	goto L155
L157:
	;
	goto L158
L158:
	;
	v457 = v439 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))) = uint8(v457)
	v461 = v12 + int32(-48)
	goto L155
L159:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l5
	if v465 < int32(0) {
		goto L169
	} else {
		goto L170
	}
L160:
	;
	v473 = F___cxa_guard_acquire(m, int32(27464524))
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L23
	} else {
		goto L161
	}
L161:
	;
	if v473 == int32(0) {
		goto L159
	} else {
		goto L162
	}
L162:
	;
	goto L163
L163:
	;
	v478 = F___newlocale(m, int32(8796641))
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v478
	F___cxa_guard_release(m, int32(27464524))
	mBase = m.M
	v492 = m.ExcPending
	if v492 != 0 {
		goto L23
	} else {
		goto L168
	}
L165:
	;
	v480 = int32(m.ExcTag)
	v481 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F___cxa_guard_abort(m, int32(27464524))
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L23
	} else {
		goto L167
	}
L166:
	;
	goto L164
L167:
	;
	{
		m.ExcTag = uint32(v480)
		m.ExcVals[0] = uint64(v481)
		m.ExcPending = 1
	}
	goto L23
L168:
	;
	goto L159
L169:
	;
	v501 = v466
	goto L171
L170:
	;
	v501 = v12 + int32(-48)
	goto L171
L171:
	;
	v502 = F__ZNSt3__217__libcpp_sscanf_lEPKcP15__locale_structS1_z(m, v501, v495, v14)
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L23
	} else {
		goto L172
	}
L172:
	;
	v504 = int32(1)
	if v502 != v504 {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
	goto L175
L174:
	;
	goto L175
L175:
	;
	if v131 == int32(0) {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	if v433 == int32(0) {
		goto L187
	} else {
		goto L188
	}
L177:
	;
	v524 = int32(0)
	v525 = v504
	goto L176
L178:
	;
	goto L179
L179:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 12, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 16, 4)))
	if v512 != v513 {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v524 = v131
	v525 = int32(0)
	goto L176
L181:
	;
	goto L182
L182:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 36, 4)))
	v519 = m.T0[v518].(func(*base.Module, int32) int32)(m, v131)
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L23
	} else {
		goto L183
	}
L183:
	;
	v522 = base.B2i32(v519 == int32(-1))
	if v519 == int32(-1) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v523 = int32(0)
	goto L186
L185:
	;
	v523 = v131
	goto L186
L186:
	;
	v524 = v523
	v525 = v522
	goto L176
L187:
	;
	if v525 != 0 {
		goto L20
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 12, 4)))
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 16, 4)))
	if v528 != v529 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	goto L19
L191:
	;
	if v525 == int32(0) {
		goto L20
	} else {
		goto L194
	}
L192:
	;
	goto L193
L193:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 36, 4)))
	v535 = m.T0[v534].(func(*base.Module, int32) int32)(m, v433)
	mBase = m.M
	v536 = m.ExcPending
	if v536 != 0 {
		goto L23
	} else {
		goto L195
	}
L194:
	;
	goto L19
L195:
	;
	goto L22
L196:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if v556 == int32(0) {
		goto L200
	} else {
		goto L201
	}
L197:
	;
	goto L198
L198:
	;
	{
		m.ExcTag = uint32(v548)
		m.ExcVals[0] = uint64(v549)
		m.ExcPending = 1
	}
	goto L16
L199:
	;
	goto L198
L200:
	;
	F_dlfree(m, v556)
	mBase = m.M
	goto L199
L201:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v560 == int32(0) {
		goto L200
	} else {
		goto L202
	}
L202:
	;
	v564 = F_malloc_usable_size(m, v556)
	mBase = m.M
	v567 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v564))
	goto L200
L203:
	;
	goto L20
L204:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if v583 == int32(0) {
		goto L208
	} else {
		goto L209
	}
L205:
	;
	goto L206
L206:
	;
	m.G0 = v14 - int32(-64)
	return v524
L207:
	;
	goto L206
L208:
	;
	F_dlfree(m, v583)
	mBase = m.M
	goto L207
L209:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v587 == int32(0) {
		goto L208
	} else {
		goto L210
	}
L210:
	;
	v591 = F_malloc_usable_size(m, v583)
	mBase = m.M
	v594 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v591))
	goto L208
}
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_getES4_S4_RNS_8ios_baseERjRd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_get_floating_pointIdEES4_S4_S4_RNS_8ios_baseERjRT_(m, l0, l1, l2, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_getES4_S4_RNS_8ios_baseERjS8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_get_unsignedIjEES4_S4_S4_RNS_8ios_baseERjRT_(m, l0, l1, l2, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_getES4_S4_RNS_8ios_baseERjS8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_get_unsignedIjEES4_S4_S4_RNS_8ios_baseERjRT_(m, l0, l1, l2, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_putES4_RNS_8ios_baseEcl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_put_integralB8ne200100IlEES4_S4_RNS_8ios_baseEcT_PKc(m, l0, l1, l2, l3, l4, int32(8578869))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__28numpunctIcE12do_falsenameEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	v3 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v3)
	v5 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))) = uint8(v5)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8625645, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v8
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8625649, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 1))) = uint8(v13)
	return
}
func F__ZNKSt3__28numpunctIwE11do_truenameEv(m *base.Module, l0 int32, l1 int32) {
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
	v4 = F__Znwm(m, int32(24))
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(-9223372011084972028)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4))) = int32(0)
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16503576, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8))) = v12
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16503584, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(8))), 0, 8))) = v17
		return
	}
}
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE10__get_hourERiRS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
		if int32(23) < v8 {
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
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE11__get_monthERiRS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(2))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		v12 = v8 - int32(1)
		if base.Ui32(int32(11)) < base.Ui32(v12) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v10 | int32(4)
			return
		} else {
			if v10&int32(4) != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v10 | int32(4)
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v12
				return
			}
		}
	}
}
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE11do_get_timeES4_S4_RNS_8ios_baseERjP2tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int64
	_ = v15
	var v20 int64
	_ = v20
	var v23 int64
	_ = v23
	var v26 int64
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	v8 = m.G0
	v9 = int32(32)
	v10 = v8 - v9
	m.G0 = v10
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16502072, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(24))), 0, 8))) = v15
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16502064, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 8))) = v20
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16502056, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v23
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16502048, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v26
	v30 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, l1, l2, l3, l4, l5, v10, v10+v9)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		return int32(0)
	} else {
		m.G0 = v10 + int32(32)
		return v30
	}
}
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE12__get_minuteERiRS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(2))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		if int32(59) < v8 {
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
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE12__get_secondERiRS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(2))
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
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE13__get_percentERS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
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
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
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
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	v8 = int32(1)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v9 == int32(0) {
		v28 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l2 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	if v12 == v13 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v20 != int32(-1) {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v9)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v20 = v19
	goto L3
L7:
	;
	return
L8:
	;
	v20 = v17
	goto L3
L9:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v28 = base.B2i32(v23 == int32(0))
	goto L1
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v28 = v8
	goto L1
L12:
	;
	return
L13:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v128 | v129
	goto L12
L14:
	;
	v128 = int32(6)
	goto L13
L15:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
	if v54 == v55 {
		goto L30
	} else {
		goto L31
	}
L16:
	;
	v32 = int32(0)
	if v28 == v32 {
		v51 = v32
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v36 == v37 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v128 = int32(6)
	goto L13
L20:
	;
	v46 = base.B2i32(v44 == int32(-1))
	if v28 == v46 {
		goto L14
	} else {
		goto L25
	}
L21:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 36, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L7
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v44 = v43
	goto L20
L24:
	;
	v44 = v41
	goto L20
L25:
	;
	if v44 == int32(-1) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v49 = int32(0)
	goto L28
L27:
	;
	v49 = l2
	goto L28
L28:
	;
	v51 = v49
	goto L15
L29:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 52, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32, int32, int32) int32)(m, l4, v62, int32(0))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L7
	} else {
		goto L34
	}
L30:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 36, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32) int32)(m, v53)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L7
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v62 = v61
	goto L29
L33:
	;
	v62 = v59
	goto L29
L34:
	;
	if v66 != int32(37) {
		v128 = int32(4)
		goto L13
	} else {
		goto L35
	}
L35:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if v71 != v72 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	if v51 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L37:
	;
	v106 = int32(1)
	goto L36
L38:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 4)))
	if v85 == v86 {
		goto L45
	} else {
		goto L46
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4))) = v71 + int32(4)
	v84 = v70
	goto L38
L40:
	;
	goto L41
L41:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 40, 4)))
	v79 = m.T0[v78].(func(*base.Module, int32) int32)(m, v70)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L7
	} else {
		goto L42
	}
L42:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v81 == int32(0) {
		goto L37
	} else {
		goto L43
	}
L43:
	;
	v84 = v81
	goto L38
L44:
	;
	if v93 != int32(-1) {
		goto L49
	} else {
		goto L50
	}
L45:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 36, 4)))
	v90 = m.T0[v89].(func(*base.Module, int32) int32)(m, v84)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L7
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v93 = v92
	goto L44
L48:
	;
	v93 = v90
	goto L44
L49:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v106 = base.B2i32(v96 == int32(0))
	goto L36
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	goto L37
L52:
	;
	v128 = int32(2)
	goto L13
L53:
	;
	if v106 != 0 {
		goto L52
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4)))
	if v109 == v110 {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L12
L57:
	;
	if v106^base.B2i32(v117 == int32(-1)) != 0 {
		goto L12
	} else {
		goto L62
	}
L58:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 36, 4)))
	v114 = m.T0[v113].(func(*base.Module, int32) int32)(m, v51)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L7
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v117 = v116
	goto L57
L61:
	;
	v117 = v114
	goto L57
L62:
	;
	goto L52
}
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE13__get_weekdayERiRS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(1))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		if int32(6) < v8 {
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
func F__ZNKSt3__28time_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE3putES4_RNS_8ios_baseEwPK2tmPKwSC_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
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
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v21 = F__ZNSt3__26localeC1ERKS0_(m, v17, l2+int32(28))
	mBase = m.M
	goto L1
L1:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = int32(27464704)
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
	v27 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27464704), int32(0), 4)))))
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
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464704), v17+int32(8), int32(6967))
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
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464708, 0, 4)))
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
		v211 = l1
		goto L19
	} else {
		goto L20
	}
L19:
	;
	m.G0 = v17 + int32(16)
	return v211
L20:
	;
	v74 = l1
	v78 = l5
	goto L21
L21:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 52, 4)))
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
	v211 = v202
	goto L19
L23:
	;
	v208 = v203 + int32(4)
	if v208 != l6 {
		v74 = v202
		v78 = v208
		goto L21
	} else {
		goto L76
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
	v96 = v78 + int32(4)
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
	if v74 != 0 {
		goto L65
	} else {
		goto L66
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
	v118 = int32(0)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 52, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32, int32, int32) int32)(m, v55, v119, v118)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L16
	} else {
		goto L42
	}
L31:
	;
	v211 = int32(0)
	goto L19
L32:
	;
	goto L33
L33:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 28, 4)))
	if v102 == v103 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v113 != int32(-1) {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 52, 4)))
	v107 = m.T0[v106].(func(*base.Module, int32, int32) int32)(m, v74, v101)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L16
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4))) = v102 + int32(4)
	v113 = v101
	goto L34
L38:
	;
	v113 = v107
	goto L34
L39:
	;
	v117 = v74
	goto L41
L40:
	;
	v117 = int32(0)
	goto L41
L41:
	;
	v211 = v117
	goto L19
L42:
	;
	switch v123&int32(255) - int32(69) {
	case 0, 10:
		goto L44
	default:
		v173 = v96
		v174 = v118
		v175 = v123
		goto L43
	}
L43:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4)))
	v179 = m.T0[v178].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, v74, l2, l3, l4, v175, v174)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L16
	} else {
		goto L64
	}
L44:
	;
	v130 = v78 + int32(8)
	if l6 == v130 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v132 = int32(0)
	if v74 == v132 {
		v211 = v132
		goto L19
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 52, 4)))
	v171 = m.T0[v170].(func(*base.Module, int32, int32, int32) int32)(m, v55, v167, int32(0))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L16
	} else {
		goto L63
	}
L48:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 28, 4)))
	if v136 == v137 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v147 == int32(-1) {
		v211 = v132
		goto L19
	} else {
		goto L54
	}
L50:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 52, 4)))
	v141 = m.T0[v140].(func(*base.Module, int32, int32) int32)(m, v74, v135)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L16
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4))) = v136 + int32(4)
	v147 = v135
	goto L49
L53:
	;
	v147 = v141
	goto L49
L54:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 28, 4)))
	if v151 == v152 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v162 != int32(-1) {
		goto L60
	} else {
		goto L61
	}
L56:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 52, 4)))
	v156 = m.T0[v155].(func(*base.Module, int32, int32) int32)(m, v74, v150)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L16
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4))) = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4))) = v151 + int32(4)
	v162 = v150
	goto L55
L59:
	;
	v162 = v156
	goto L55
L60:
	;
	v166 = v74
	goto L62
L61:
	;
	v166 = int32(0)
	goto L62
L62:
	;
	v211 = v166
	goto L19
L63:
	;
	v173 = v130
	v174 = v123
	v175 = v171
	goto L43
L64:
	;
	v202 = v179
	v203 = v173
	goto L23
L65:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 28, 4)))
	if v182 == v183 {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v201 = int32(0)
	goto L67
L67:
	;
	v202 = v201
	v203 = v78
	goto L23
L68:
	;
	if v193 != int32(-1) {
		goto L73
	} else {
		goto L74
	}
L69:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 52, 4)))
	v187 = m.T0[v186].(func(*base.Module, int32, int32) int32)(m, v74, v181)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L16
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4))) = v182 + int32(4)
	v193 = v181
	goto L68
L72:
	;
	v193 = v187
	goto L68
L73:
	;
	v197 = v74
	goto L75
L74:
	;
	v197 = int32(0)
	goto L75
L75:
	;
	v201 = v197
	goto L67
L76:
	;
	goto L22
}
func F__ZNKSt3__29money_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_getES4_S4_bRNS_8ios_baseERjRe(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int64
	_ = v87
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int64
	_ = v331
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v344 int64
	_ = v344
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v359 int64
	_ = v359
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v411 int32
	_ = v411
	var v412 int64
	_ = v412
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int64
	_ = v423
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	v8 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(272)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 268, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 4))) = int32(6968)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 152, 4))) = v12 + int32(160)
	goto L4
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 268, 4)))
	v452 = F__ZNSt3__26localeD1Ev(m, v12+int32(144))
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L122
	} else {
		goto L125
	}
L3:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v444 | int32(2)
	goto L2
L4:
	;
	v26 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(144), l4+int32(28))
	mBase = m.M
	goto L7
L5:
	;
	if v390^base.B2i32(v400 == int32(-1)) != 0 {
		goto L2
	} else {
		goto L124
	}
L6:
	;
	v422 = int32(m.ExcTag)
	v423 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 152, 4))) = int32(0)
	if v421 != 0 {
		goto L115
	} else {
		goto L116
	}
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 4))) = int32(27464712)
	goto L8
L8:
	;
	v32 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27464712), int32(0), 4)))))
	if v32 != int32(-1) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L5
L10:
	;
	v411 = int32(m.ExcTag)
	v412 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	goto L111
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v12 + int32(116)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = v12 + int32(16)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464712), v12+int32(128), int32(6967))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		v403 = v27
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464716, 0, 4)))
	v50 = v48 - int32(1)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if base.Ui32(v50) < base.Ui32((v51-v52)>>(uint(int32(2))%32)) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L13
L15:
	;
	v64 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 143, 1))) = uint8(v64)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v79 = F__ZNSt3__29money_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIcEERNS_10unique_ptrIcPFvPvEEERPcSM_(m, v12+int32(268), l2, l3, v12+int32(144), v70, l5, v12+int32(143), v60, v12+int32(152), v12+int32(148), v12+int32(260))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		v403 = v60
		goto L10
	} else {
		goto L22
	}
L16:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v50<<(uint(int32(2))%32))), 0, 4)))
	if v60 != 0 {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	v61 = v52
	goto L18
L18:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		v403 = v61
		goto L10
	} else {
		goto L20
	}
L19:
	;
	v61 = v60
	goto L18
L20:
	;
	goto L1
L21:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 268, 4)))
	if v371 == int32(0) {
		v390 = int32(1)
		goto L95
	} else {
		goto L96
	}
L22:
	;
	if v79 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8809555, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 135, 4))) = v84
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8809548, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 8))) = v87
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 32, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32, int32, int32, int32) int32)(m, v60, v12+int32(128), v12+int32(138), v12+int32(116))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		v403 = v60
		goto L10
	} else {
		goto L24
	}
L24:
	;
	goto L26
L25:
	;
	if v114 == int32(0) {
		goto L21
	} else {
		goto L90
	}
L26:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 152, 4)))
	v103 = v101 - v102
	if v103 < int32(99) {
		v113 = v12 + int32(16)
		v114 = v8
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v330 = int32(m.ExcTag)
	v331 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	if v328 != 0 {
		goto L83
	} else {
		goto L84
	}
L29:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 143, 1))))
	if v115 == int32(1) {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	v108 = F___wrap_malloc(m, v103+int32(2))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		v322 = v102
		v328 = v8
		goto L28
	} else {
		goto L31
	}
L31:
	;
	if v108 != 0 {
		v113 = v108
		v114 = v108
		goto L29
	} else {
		goto L32
	}
L32:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		v322 = v102
		v328 = int32(0)
		goto L28
	} else {
		goto L33
	}
L33:
	;
	goto L1
L34:
	;
	v118 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v118)
	v122 = v113 + int32(1)
	goto L36
L35:
	;
	v122 = v113
	goto L36
L36:
	;
	if base.Ui32(v102) < base.Ui32(v101) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v127 = v102
	v130 = v122
	goto L40
L38:
	;
	v300 = v102
	v303 = v122
	goto L39
L39:
	;
	v308 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))) = uint8(v308)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l6
	v314 = F_sscanf(m, v12+int32(16), int32(8610068), v12)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		v322 = v300
		v328 = v114
		goto L28
	} else {
		goto L80
	}
L40:
	;
	v136 = v12 + int32(116)
	v137 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	v138 = int32(10)
	if v136&int32(3) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L41:
	;
	v300 = v296
	v303 = v294
	goto L39
L42:
	;
	if v285 != 0 {
		goto L76
	} else {
		goto L77
	}
L43:
	;
	v285 = int32(0)
	goto L42
L44:
	;
	v263 = v255
	v264 = v256
	goto L70
L45:
	;
	if v210 == int32(0) {
		goto L43
	} else {
		goto L61
	}
L46:
	;
	v208 = v136
	v209 = v138
	v210 = int32(1)
	goto L45
L47:
	;
	goto L48
L48:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	if v150 == v137&int32(255) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v255 = v136
	v256 = v138
	goto L44
L50:
	;
	goto L51
L51:
	;
	v155 = int32(9)
	v159 = v12 + int32(117)
	if v159&int32(3) == int32(0) {
		v208 = v159
		v209 = v155
		v210 = int32(1)
		goto L45
	} else {
		goto L52
	}
L52:
	;
	goto L53
L53:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	if v166 == v137&int32(255) {
		v255 = v159
		v256 = v155
		goto L44
	} else {
		goto L54
	}
L54:
	;
	v171 = int32(8)
	v175 = v12 + int32(118)
	if v175&int32(3) == int32(0) {
		v208 = v175
		v209 = v171
		v210 = int32(1)
		goto L45
	} else {
		goto L55
	}
L55:
	;
	goto L56
L56:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	if v182 == v137&int32(255) {
		v255 = v175
		v256 = v171
		goto L44
	} else {
		goto L57
	}
L57:
	;
	v187 = int32(7)
	v191 = v12 + int32(119)
	if v191&int32(3) == int32(0) {
		v208 = v191
		v209 = v187
		v210 = int32(1)
		goto L45
	} else {
		goto L58
	}
L58:
	;
	goto L59
L59:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	if v198 == v137&int32(255) {
		v255 = v191
		v256 = v187
		goto L44
	} else {
		goto L60
	}
L60:
	;
	v208 = v12 + int32(120)
	v209 = int32(6)
	v210 = int32(1)
	goto L45
L61:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))))
	if v213 == v137&int32(255) {
		v247 = v208
		v248 = v209
		goto L62
	} else {
		goto L63
	}
L62:
	;
	if v248 == int32(0) {
		goto L43
	} else {
		goto L69
	}
L63:
	;
	if base.Ui32(v209) < base.Ui32(int32(4)) {
		v247 = v208
		v248 = v209
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v226 = v208
	v227 = v209
	goto L65
L65:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
	v231 = v230 ^ v137&int32(255)*int32(16843009)
	v234 = int32(-2139062144)
	if (int32(16843008)-v231|v231)&v234 != v234 {
		v255 = v226
		v256 = v227
		goto L44
	} else {
		goto L67
	}
L66:
	;
	v247 = v239
	v248 = v241
	goto L62
L67:
	;
	v238 = int32(4)
	v239 = v226 + v238
	v241 = v227 - v238
	if base.Ui32(int32(3)) < base.Ui32(v241) {
		v226 = v239
		v227 = v241
		goto L65
	} else {
		goto L68
	}
L68:
	;
	goto L66
L69:
	;
	v255 = v247
	v256 = v248
	goto L44
L70:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
	if v137&int32(255) == v266 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	goto L43
L72:
	;
	v285 = v263
	goto L42
L73:
	;
	goto L74
L74:
	;
	v268 = int32(1)
	v271 = v264 - v268
	if v271 != 0 {
		v263 = v263 + v268
		v264 = v271
		goto L70
	} else {
		goto L75
	}
L75:
	;
	goto L71
L76:
	;
	v286 = v285
	goto L78
L77:
	;
	v286 = v12 + int32(126)
	goto L78
L78:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286-v12+v12+int32(12))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))) = uint8(v291)
	v293 = int32(1)
	v294 = v130 + v293
	v296 = v127 + v293
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4)))
	if base.Ui32(v296) < base.Ui32(v297) {
		v127 = v296
		v130 = v294
		goto L40
	} else {
		goto L79
	}
L79:
	;
	goto L41
L80:
	;
	if v314 == int32(1) {
		goto L25
	} else {
		goto L81
	}
L81:
	;
	F__ZNSt3__221__throw_runtime_errorEPKc(m, int32(8520874))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		v322 = v300
		v328 = v114
		goto L28
	} else {
		goto L82
	}
L82:
	;
	goto L1
L83:
	;
	if v328 == int32(0) {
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
		m.ExcTag = uint32(v330)
		m.ExcVals[0] = uint64(v331)
		m.ExcPending = 1
	}
	v403 = v322
	goto L10
L86:
	;
	goto L85
L87:
	;
	F_dlfree(m, v328)
	mBase = m.M
	goto L86
L88:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v337 == int32(0) {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v341 = F_malloc_usable_size(m, v328)
	mBase = m.M
	v344 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v341))
	goto L87
L90:
	;
	if v114 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	goto L21
L92:
	;
	F_dlfree(m, v114)
	mBase = m.M
	goto L91
L93:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v352 == int32(0) {
		goto L92
	} else {
		goto L94
	}
L94:
	;
	v356 = F_malloc_usable_size(m, v114)
	mBase = m.M
	v359 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v356))
	goto L92
L95:
	;
	if l2 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L96:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 12, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 16, 4)))
	if v375 != v376 {
		v390 = int32(0)
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 36, 4)))
	v380 = m.T0[v379].(func(*base.Module, int32) int32)(m, v371)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		v403 = v371
		goto L10
	} else {
		goto L98
	}
L98:
	;
	if v380 != int32(-1) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 268, 4)))
	v390 = base.B2i32(v384 == int32(0))
	goto L95
L100:
	;
	goto L101
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 268, 4))) = int32(0)
	v390 = int32(1)
	goto L95
L102:
	;
	if v390 != 0 {
		goto L3
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v393 != v394 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	goto L2
L106:
	;
	if v390 == int32(0) {
		goto L3
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 36, 4)))
	v400 = m.T0[v399].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		v403 = v371
		goto L10
	} else {
		goto L110
	}
L109:
	;
	goto L2
L110:
	;
	goto L9
L111:
	;
	v417 = F__ZNSt3__26localeD1Ev(m, v12+int32(144))
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 152, 4)))
	{
		m.ExcTag = uint32(v411)
		m.ExcVals[0] = uint64(v412)
		m.ExcPending = 1
	}
	v421 = v419
	goto L6
L113:
	;
	v421 = v403
	goto L6
L114:
	;
	goto L112
L115:
	;
	goto L118
L116:
	;
	goto L117
L117:
	;
	{
		m.ExcTag = uint32(v422)
		m.ExcVals[0] = uint64(v423)
		m.ExcPending = 1
	}
	goto L122
L118:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 4)))
	m.T0[v428].(func(*base.Module, int32))(m, v421)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	goto L117
L120:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	goto L119
L122:
	;
	return int32(0)
L123:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L124:
	;
	goto L3
L125:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 152, 4))) = int32(0)
	if v454 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	goto L129
L127:
	;
	goto L128
L128:
	;
	m.G0 = v12 + int32(272)
	return v449
L129:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 4)))
	m.T0[v457].(func(*base.Module, int32))(m, v454)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	goto L128
L131:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L122
	} else {
		goto L133
	}
L132:
	;
	goto L130
L133:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNKSt3__29money_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_putES4_bRNS_8ios_baseEcRKNS_12basic_stringIcS3_NS_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int64
	_ = v84
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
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
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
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
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int64
	_ = v199
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v212 int64
	_ = v212
	var v222 int32
	_ = v222
	var v223 int64
	_ = v223
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v241 int64
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v258 int64
	_ = v258
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v275 int64
	_ = v275
	var v287 int32
	_ = v287
	var v288 int64
	_ = v288
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v308 int64
	_ = v308
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v325 int64
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v342 int64
	_ = v342
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v359 int64
	_ = v359
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	v14 = m.G0
	v16 = v14 - int32(176)
	m.G0 = v16
	v22 = F__ZNSt3__26localeC1ERKS0_(m, v16+int32(172), l3+int32(28))
	mBase = m.M
	goto L1
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 172, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 136, 4))) = int32(27464712)
	goto L3
L2:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L3:
	;
	v28 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27464712), int32(0), 4)))))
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
	v287 = int32(m.ExcTag)
	v288 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v293 = F__ZNSt3__26localeD1Ev(m, v16+int32(172))
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L90
	} else {
		goto L91
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v16 + int32(136)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 152, 4))) = v16 + int32(16)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464712), v16+int32(152), int32(6967))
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
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464716, 0, 4)))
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
	v79 = v60
	goto L21
L21:
	;
	v82 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(160))), 0, 4))) = v82
	v84 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 152, 8))) = v84
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(144))), 0, 4))) = v82
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 136, 8))) = v84
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(128))), 0, 4))) = v82
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 120, 8))) = v84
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
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4)))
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
	v79 = base.B2i32(v70 == v74&int32(255))
	goto L21
L26:
	;
	F__ZNSt3__211__money_putIcE13__gather_infoEbbRKNS_6localeERNS_10money_base7patternERcS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEESF_SF_Ri(m, l2, v79, v16+int32(172), v16+int32(168), v16+int32(167), v16+int32(166), v16+int32(152), v16+int32(136), v16+int32(120), v16+int32(116))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L4
L28:
	;
	v222 = int32(m.ExcTag)
	v223 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 131, 1))))
	if v226 < int32(0) {
		goto L69
	} else {
		goto L70
	}
L29:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v117 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 11, 1))))
	if v117 < int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v159 = int32(0)
	goto L49
L31:
	;
	v120 = v116
	goto L33
L32:
	;
	v120 = v117
	goto L33
L33:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4)))
	if v121 < v120 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 124, 4)))
	v128 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 131, 1))))
	if v128 < int32(0) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 124, 4)))
	v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 131, 1))))
	if v142 < int32(0) {
		goto L43
	} else {
		goto L44
	}
L37:
	;
	v131 = v127
	goto L39
L38:
	;
	v131 = v128
	goto L39
L39:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 140, 4)))
	v134 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 147, 1))))
	if v134 < int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v137 = v133
	goto L42
L41:
	;
	v137 = v134
	goto L42
L42:
	;
	v156 = v121 + (v120-v121)<<(uint(int32(1))%32) + v131 + v137 + int32(1)
	goto L30
L43:
	;
	v145 = v141
	goto L45
L44:
	;
	v145 = v142
	goto L45
L45:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 140, 4)))
	v148 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 147, 1))))
	if v148 < int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v151 = v147
	goto L48
L47:
	;
	v151 = v148
	goto L48
L48:
	;
	v156 = v121 + v145 + v151 + int32(2)
	goto L30
L49:
	;
	if base.Ui32(v156) < base.Ui32(int32(101)) {
		v167 = v159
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
	v198 = int32(m.ExcTag)
	v199 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	if v196 != 0 {
		goto L62
	} else {
		goto L63
	}
L52:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v117 < int32(0) {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	v162 = F___wrap_malloc(m, v156)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		v196 = v159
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
		v196 = int32(0)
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
	v181 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 167, 1))))
	v182 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 166, 1))))
	F__ZNSt3__211__money_putIcE8__formatEPcRS2_S3_jPKcS5_RKNS_5ctypeIcEEbRKNS_10money_base7patternEccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEESL_SL_i(m, v168, v16+int32(12), v16+int32(8), v173, v177, v177+v120, v56, v79, v16+int32(168), v181, v182, v16+int32(152), v16+int32(136), v16+int32(120), v121)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		v196 = v167
		goto L51
	} else {
		goto L60
	}
L60:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v193 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v168, v191, v192, l3, l4)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		v196 = v167
		goto L51
	} else {
		goto L61
	}
L61:
	;
	goto L50
L62:
	;
	if v196 == int32(0) {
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
		m.ExcTag = uint32(v198)
		m.ExcVals[0] = uint64(v199)
		m.ExcPending = 1
	}
	goto L28
L65:
	;
	goto L64
L66:
	;
	F_dlfree(m, v196)
	mBase = m.M
	goto L65
L67:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v205 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v209 = F_malloc_usable_size(m, v196)
	mBase = m.M
	v212 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v209))
	goto L66
L69:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 120, 4)))
	if v230 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	goto L71
L71:
	;
	v243 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 147, 1))))
	if v243 < int32(0) {
		goto L76
	} else {
		goto L77
	}
L72:
	;
	goto L71
L73:
	;
	F_dlfree(m, v230)
	mBase = m.M
	goto L72
L74:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v234 == int32(0) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v238 = F_malloc_usable_size(m, v230)
	mBase = m.M
	v241 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v238))
	goto L73
L76:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 144, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 136, 4)))
	if v247 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	goto L78
L78:
	;
	v260 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 163, 1))))
	if v260 < int32(0) {
		goto L83
	} else {
		goto L84
	}
L79:
	;
	goto L78
L80:
	;
	F_dlfree(m, v247)
	mBase = m.M
	goto L79
L81:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v251 == int32(0) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v255 = F_malloc_usable_size(m, v247)
	mBase = m.M
	v258 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v255))
	goto L80
L83:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 160, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 152, 4)))
	if v264 == int32(0) {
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
		m.ExcTag = uint32(v222)
		m.ExcVals[0] = uint64(v223)
		m.ExcPending = 1
	}
	goto L5
L86:
	;
	goto L85
L87:
	;
	F_dlfree(m, v264)
	mBase = m.M
	goto L86
L88:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v268 == int32(0) {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v272 = F_malloc_usable_size(m, v264)
	mBase = m.M
	v275 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v272))
	goto L87
L90:
	;
	return int32(0)
L91:
	;
	{
		m.ExcTag = uint32(v287)
		m.ExcVals[0] = uint64(v288)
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
	v310 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 131, 1))))
	if v310 < int32(0) {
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
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v301 == int32(0) {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v305 = F_malloc_usable_size(m, v167)
	mBase = m.M
	v308 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v305))
	goto L96
L99:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 120, 4)))
	if v314 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L100:
	;
	goto L101
L101:
	;
	v327 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 147, 1))))
	if v327 < int32(0) {
		goto L106
	} else {
		goto L107
	}
L102:
	;
	goto L101
L103:
	;
	F_dlfree(m, v314)
	mBase = m.M
	goto L102
L104:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v318 == int32(0) {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v322 = F_malloc_usable_size(m, v314)
	mBase = m.M
	v325 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v322))
	goto L103
L106:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 144, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 136, 4)))
	if v331 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L107:
	;
	goto L108
L108:
	;
	v344 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 163, 1))))
	if v344 < int32(0) {
		goto L113
	} else {
		goto L114
	}
L109:
	;
	goto L108
L110:
	;
	F_dlfree(m, v331)
	mBase = m.M
	goto L109
L111:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v335 == int32(0) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v339 = F_malloc_usable_size(m, v331)
	mBase = m.M
	v342 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v339))
	goto L110
L113:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 160, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 152, 4)))
	if v348 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L114:
	;
	goto L115
L115:
	;
	v363 = F__ZNSt3__26localeD1Ev(m, v16+int32(172))
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L90
	} else {
		goto L120
	}
L116:
	;
	goto L115
L117:
	;
	F_dlfree(m, v348)
	mBase = m.M
	goto L116
L118:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v352 == int32(0) {
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v356 = F_malloc_usable_size(m, v348)
	mBase = m.M
	v359 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v356))
	goto L117
L120:
	;
	m.G0 = v16 + int32(176)
	return v193
}
func F__ZNKSt3__29money_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_putES4_bRNS_8ios_baseEwe(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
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
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int64
	_ = v148
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int64
	_ = v257
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v270 int64
	_ = v270
	var v276 int32
	_ = v276
	var v277 int64
	_ = v277
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v295 int64
	_ = v295
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v312 int64
	_ = v312
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v329 int64
	_ = v329
	var v337 int32
	_ = v337
	var v338 int64
	_ = v338
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v356 int64
	_ = v356
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v369 int64
	_ = v369
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v381 int64
	_ = v381
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v396 int64
	_ = v396
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v413 int64
	_ = v413
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v430 int64
	_ = v430
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v447 int64
	_ = v447
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v463 int64
	_ = v463
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v475 int64
	_ = v475
	v8 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(1056)
	m.G0 = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = l5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 940, 4))) = v18 + int32(944)
	goto L2
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	v31 = F_snprintf(m, v18+int32(944), int32(100), int32(8610062), v18+int32(16))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		v352 = v8
		v353 = v8
		goto L4
	} else {
		goto L6
	}
L3:
	;
	if v228 != 0 {
		goto L127
	} else {
		goto L128
	}
L4:
	;
	v355 = int32(m.ExcTag)
	v356 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	if v353 != 0 {
		goto L112
	} else {
		goto L113
	}
L5:
	;
	v92 = F__ZNSt3__26localeC1ERKS0_(m, v18+int32(524), l3+int32(28))
	mBase = m.M
	goto L30
L6:
	;
	if base.Ui32(v31) < base.Ui32(int32(100)) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v84 = v18 + int32(528)
	v85 = v31
	v86 = v8
	v87 = v8
	goto L5
L8:
	;
	goto L9
L9:
	;
	v39 = base.AtomicLoad32_8u(m, int32(27464524), int32(0))
	if v39&int32(1) != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8))) = l6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8))) = l5
	v71 = F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz(m, v18+int32(940), v65, int32(8610062), v18)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		v352 = v8
		v353 = v8
		goto L4
	} else {
		goto L20
	}
L11:
	;
	v43 = F___cxa_guard_acquire(m, int32(27464524))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		v352 = v8
		v353 = v8
		goto L4
	} else {
		goto L12
	}
L12:
	;
	if v43 == int32(0) {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L14
L14:
	;
	v48 = F___newlocale(m, int32(8796641))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v48
	F___cxa_guard_release(m, int32(27464524))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		v352 = v8
		v353 = v8
		goto L4
	} else {
		goto L19
	}
L16:
	;
	v50 = int32(m.ExcTag)
	v51 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	F___cxa_guard_abort(m, int32(27464524))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		v352 = v8
		v353 = v8
		goto L4
	} else {
		goto L18
	}
L17:
	;
	goto L15
L18:
	;
	{
		m.ExcTag = uint32(v50)
		m.ExcVals[0] = uint64(v51)
		m.ExcPending = 1
	}
	v352 = v8
	v353 = v8
	goto L4
L19:
	;
	goto L10
L20:
	;
	if v71 == int32(-1) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		v352 = v8
		v353 = v8
		goto L4
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 940, 4)))
	v80 = F___wrap_malloc(m, v71<<(uint(int32(2))%32))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		v352 = v77
		v353 = v8
		goto L4
	} else {
		goto L25
	}
L24:
	;
	goto L1
L25:
	;
	if v80 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v84 = v80
	v85 = v71
	v86 = v77
	v87 = v80
	goto L5
L27:
	;
	goto L28
L28:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		v352 = v77
		v353 = v8
		goto L4
	} else {
		goto L29
	}
L29:
	;
	goto L1
L30:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 524, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 480, 4))) = int32(27464704)
	goto L31
L31:
	;
	v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27464704), int32(0), 4)))))
	if v98 != int32(-1) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L3
L33:
	;
	v337 = int32(m.ExcTag)
	v338 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	goto L108
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4))) = v18 + int32(480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 496, 4))) = v18 + int32(48)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464704), v18+int32(496), int32(6967))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L33
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464708, 0, 4)))
	v116 = v114 - int32(1)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4)))
	if base.Ui32(v116) < base.Ui32((v117-v118)>>(uint(int32(2))%32)) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L36
L38:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 940, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 48, 4)))
	v134 = m.T0[v133].(func(*base.Module, int32, int32, int32, int32) int32)(m, v126, v130, v85+v130, v84)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L33
	} else {
		goto L44
	}
L39:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v116<<(uint(int32(2))%32))), 0, 4)))
	if v126 != 0 {
		goto L38
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L33
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	goto L1
L44:
	;
	v136 = int32(0)
	if v136 < v85 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 940, 4)))
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	v143 = base.B2i32(v140 == int32(45))
	goto L47
L46:
	;
	v143 = v136
	goto L47
L47:
	;
	v146 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(504))), 0, 4))) = v146
	v148 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 496, 8))) = v148
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(488))), 0, 4))) = v146
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 480, 8))) = v148
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(472))), 0, 4))) = v146
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 464, 8))) = v148
	goto L48
L48:
	;
	F__ZNSt3__211__money_putIwE13__gather_infoEbbRKNS_6localeERNS_10money_base7patternERwS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERNS9_IwNSA_IwEENSC_IwEEEESJ_Ri(m, l2, v143, v18+int32(524), v18+int32(520), v18+int32(516), v18+int32(512), v18+int32(496), v18+int32(480), v18+int32(464), v18+int32(460))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L32
L50:
	;
	v276 = int32(m.ExcTag)
	v277 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v280 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 475, 1))))
	if v280 < int32(0) {
		goto L87
	} else {
		goto L88
	}
L51:
	;
	goto L52
L52:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 460, 4)))
	if v180 < v85 {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	goto L49
L54:
	;
	v256 = int32(m.ExcTag)
	v257 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	if v254 != 0 {
		goto L80
	} else {
		goto L81
	}
L55:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 516, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 512, 4)))
	F__ZNSt3__211__money_putIwE8__formatEPwRS2_S3_jPKwS5_RKNS_5ctypeIwEEbRKNS_10money_base7patternEwwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERKNSE_IwNSF_IwEENSH_IwEEEESQ_i(m, v229, v18+int32(44), v18+int32(40), v234, v84, v84+v85<<(uint(int32(2))%32), v126, v143, v18+int32(520), v240, v241, v18+int32(496), v18+int32(480), v18+int32(464), v180)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		v254 = v228
		goto L54
	} else {
		goto L78
	}
L56:
	;
	if base.Ui32(v215) < base.Ui32(int32(101)) {
		goto L72
	} else {
		goto L73
	}
L57:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 468, 4)))
	v187 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 475, 1))))
	if v187 < int32(0) {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	goto L59
L59:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 468, 4)))
	v201 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 475, 1))))
	if v201 < int32(0) {
		goto L66
	} else {
		goto L67
	}
L60:
	;
	v190 = v186
	goto L62
L61:
	;
	v190 = v187
	goto L62
L62:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 484, 4)))
	v193 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 491, 1))))
	if v193 < int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v196 = v192
	goto L65
L64:
	;
	v196 = v193
	goto L65
L65:
	;
	v215 = v180 + (v85-v180)<<(uint(int32(1))%32) + v190 + v196 + int32(1)
	goto L56
L66:
	;
	v204 = v200
	goto L68
L67:
	;
	v204 = v201
	goto L68
L68:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 484, 4)))
	v207 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 491, 1))))
	if v207 < int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v210 = v206
	goto L71
L70:
	;
	v210 = v207
	goto L71
L71:
	;
	v215 = v180 + v204 + v210 + int32(2)
	goto L56
L72:
	;
	v228 = int32(0)
	v229 = v18 + int32(48)
	goto L55
L73:
	;
	goto L74
L74:
	;
	v223 = F___wrap_malloc(m, v215<<(uint(int32(2))%32))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		v254 = v215
		goto L54
	} else {
		goto L75
	}
L75:
	;
	if v223 != 0 {
		v228 = v223
		v229 = v223
		goto L55
	} else {
		goto L76
	}
L76:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		v254 = int32(0)
		goto L54
	} else {
		goto L77
	}
L77:
	;
	goto L1
L78:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4)))
	v252 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v229, v250, v251, l3, l4)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		v254 = v228
		goto L54
	} else {
		goto L79
	}
L79:
	;
	goto L53
L80:
	;
	if v254 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L81:
	;
	goto L82
L82:
	;
	{
		m.ExcTag = uint32(v256)
		m.ExcVals[0] = uint64(v257)
		m.ExcPending = 1
	}
	goto L50
L83:
	;
	goto L82
L84:
	;
	F_dlfree(m, v254)
	mBase = m.M
	goto L83
L85:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v263 == int32(0) {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v267 = F_malloc_usable_size(m, v254)
	mBase = m.M
	v270 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v267))
	goto L84
L87:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 472, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 464, 4)))
	if v284 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L88:
	;
	goto L89
L89:
	;
	v297 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 491, 1))))
	if v297 < int32(0) {
		goto L94
	} else {
		goto L95
	}
L90:
	;
	goto L89
L91:
	;
	F_dlfree(m, v284)
	mBase = m.M
	goto L90
L92:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v288 == int32(0) {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v292 = F_malloc_usable_size(m, v284)
	mBase = m.M
	v295 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v292))
	goto L91
L94:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 488, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 480, 4)))
	if v301 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L95:
	;
	goto L96
L96:
	;
	v314 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 507, 1))))
	if v314 < int32(0) {
		goto L101
	} else {
		goto L102
	}
L97:
	;
	goto L96
L98:
	;
	F_dlfree(m, v301)
	mBase = m.M
	goto L97
L99:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v305 == int32(0) {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v309 = F_malloc_usable_size(m, v301)
	mBase = m.M
	v312 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v309))
	goto L98
L101:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 504, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 496, 4)))
	if v318 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L102:
	;
	goto L103
L103:
	;
	{
		m.ExcTag = uint32(v276)
		m.ExcVals[0] = uint64(v277)
		m.ExcPending = 1
	}
	goto L33
L104:
	;
	goto L103
L105:
	;
	F_dlfree(m, v318)
	mBase = m.M
	goto L104
L106:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v322 == int32(0) {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v326 = F_malloc_usable_size(m, v318)
	mBase = m.M
	v329 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v326))
	goto L105
L108:
	;
	v343 = F__ZNSt3__26localeD1Ev(m, v18+int32(524))
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	{
		m.ExcTag = uint32(v337)
		m.ExcVals[0] = uint64(v338)
		m.ExcPending = 1
	}
	v352 = v86
	v353 = v87
	goto L4
L110:
	;
	v352 = v86
	v353 = v87
	goto L4
L111:
	;
	goto L109
L112:
	;
	if v353 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L113:
	;
	goto L114
L114:
	;
	if v352 != 0 {
		goto L119
	} else {
		goto L120
	}
L115:
	;
	goto L114
L116:
	;
	F_dlfree(m, v353)
	mBase = m.M
	goto L115
L117:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v362 == int32(0) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v366 = F_malloc_usable_size(m, v353)
	mBase = m.M
	v369 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v366))
	goto L116
L119:
	;
	if v352 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	goto L121
L121:
	;
	{
		m.ExcTag = uint32(v355)
		m.ExcVals[0] = uint64(v356)
		m.ExcPending = 1
	}
	goto L126
L122:
	;
	goto L121
L123:
	;
	F_dlfree(m, v352)
	mBase = m.M
	goto L122
L124:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v374 == int32(0) {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v378 = F_malloc_usable_size(m, v352)
	mBase = m.M
	v381 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v378))
	goto L123
L126:
	;
	return int32(0)
L127:
	;
	if v228 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L128:
	;
	goto L129
L129:
	;
	v398 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 475, 1))))
	if v398 < int32(0) {
		goto L134
	} else {
		goto L135
	}
L130:
	;
	goto L129
L131:
	;
	F_dlfree(m, v228)
	mBase = m.M
	goto L130
L132:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v389 == int32(0) {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v393 = F_malloc_usable_size(m, v228)
	mBase = m.M
	v396 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v393))
	goto L131
L134:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 472, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 464, 4)))
	if v402 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L135:
	;
	goto L136
L136:
	;
	v415 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 491, 1))))
	if v415 < int32(0) {
		goto L141
	} else {
		goto L142
	}
L137:
	;
	goto L136
L138:
	;
	F_dlfree(m, v402)
	mBase = m.M
	goto L137
L139:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v406 == int32(0) {
		goto L138
	} else {
		goto L140
	}
L140:
	;
	v410 = F_malloc_usable_size(m, v402)
	mBase = m.M
	v413 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v410))
	goto L138
L141:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 488, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 480, 4)))
	if v419 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L142:
	;
	goto L143
L143:
	;
	v432 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 507, 1))))
	if v432 < int32(0) {
		goto L148
	} else {
		goto L149
	}
L144:
	;
	goto L143
L145:
	;
	F_dlfree(m, v419)
	mBase = m.M
	goto L144
L146:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v423 == int32(0) {
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v427 = F_malloc_usable_size(m, v419)
	mBase = m.M
	v430 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v427))
	goto L145
L148:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 504, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 496, 4)))
	if v436 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L149:
	;
	goto L150
L150:
	;
	v451 = F__ZNSt3__26localeD1Ev(m, v18+int32(524))
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L126
	} else {
		goto L155
	}
L151:
	;
	goto L150
L152:
	;
	F_dlfree(m, v436)
	mBase = m.M
	goto L151
L153:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v440 == int32(0) {
		goto L152
	} else {
		goto L154
	}
L154:
	;
	v444 = F_malloc_usable_size(m, v436)
	mBase = m.M
	v447 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v444))
	goto L152
L155:
	;
	if v87 != 0 {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	if v87 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L157:
	;
	goto L158
L158:
	;
	if v86 != 0 {
		goto L163
	} else {
		goto L164
	}
L159:
	;
	goto L158
L160:
	;
	F_dlfree(m, v87)
	mBase = m.M
	goto L159
L161:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v456 == int32(0) {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v460 = F_malloc_usable_size(m, v87)
	mBase = m.M
	v463 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v460))
	goto L160
L163:
	;
	if v86 == int32(0) {
		goto L167
	} else {
		goto L168
	}
L164:
	;
	goto L165
L165:
	;
	m.G0 = v18 + int32(1056)
	return v252
L166:
	;
	goto L165
L167:
	;
	F_dlfree(m, v86)
	mBase = m.M
	goto L166
L168:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v468 == int32(0) {
		goto L167
	} else {
		goto L169
	}
L169:
	;
	v472 = F_malloc_usable_size(m, v86)
	mBase = m.M
	v475 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v472))
	goto L167
}
