package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10SyncFileIO7executeERK9IORequest(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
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
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	v3 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v7) <= base.Ui32(int32(2147479552)) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v72
L2:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v56&int32(2) != 0 {
		goto L18
	} else {
		goto L19
	}
L3:
	;
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v51 = v11
	v52 = v7
	v53 = v10
	v54 = v3
	goto L2
L4:
	;
	goto L5
L5:
	;
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = v13
	v18 = v12
	v19 = v3
	goto L6
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v21&int32(2) != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v51 = v45
	v52 = v41
	v53 = v37
	v54 = v31
	goto L2
L8:
	;
	if v28 < int32(0) {
		v72 = v28
		goto L1
	} else {
		goto L12
	}
L9:
	;
	v25 = F___wrap_pread(m, v20, v16, int32(2147479552), v18)
	mBase = m.M
	v28 = v25
	goto L8
L10:
	;
	goto L11
L11:
	;
	v27 = F___wrap_pwrite(m, v20, v16, int32(2147479552), v18)
	mBase = m.M
	v28 = v27
	goto L8
L12:
	;
	v31 = v28 + v19
	if v28 != int32(2147479552) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return v31
L14:
	;
	goto L15
L15:
	;
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v37 = v35 + int64(2147479552)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v37
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v40 = int32(2147479552)
	v41 = v39 - v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v45 = v43 + v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v45
	if base.Ui32(v40) < base.Ui32(v41) {
		v16 = v45
		v18 = v37
		v19 = v31
		goto L6
	} else {
		goto L16
	}
L16:
	;
	goto L7
L17:
	;
	if v61 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v59 = F___wrap_pread(m, v55, v51, v52, v53)
	mBase = m.M
	v61 = v59
	goto L17
L19:
	;
	goto L20
L20:
	;
	v60 = F___wrap_pwrite(m, v55, v51, v52, v53)
	mBase = m.M
	v61 = v60
	goto L17
L21:
	;
	return v54
L22:
	;
	goto L23
L23:
	;
	v65 = int32(0)
	if v65 <= v61 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v68 = v54
	goto L26
L25:
	;
	v68 = v65
	goto L26
L26:
	;
	v72 = v68 + v61
	goto L1
}
func F__ZN10TablespaceD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int64
	_ = v48
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int64
	_ = v64
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16858824)
	goto L1
L1:
	;
	F__ZN10Tablespace8shutdownEv(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v16 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v16 != v17 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	if l0 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L10:
	;
	v22 = v17 - int32(208)
	goto L13
L11:
	;
	v34 = v16
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v16
	if v34 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v22)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L5
	} else {
		goto L15
	}
L14:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v34 = v32
	goto L12
L15:
	;
	if v22 != v16 {
		v22 = v22 - int32(208)
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	goto L9
L18:
	;
	F_dlfree(m, v34)
	mBase = m.M
	goto L17
L19:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v41 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v45 = F_malloc_usable_size(m, v34)
	mBase = m.M
	v48 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v45))
	goto L18
L21:
	;
	return
L22:
	;
	F_dlfree(m, l0)
	mBase = m.M
	goto L21
L23:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v57 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v61 = F_malloc_usable_size(m, l0)
	mBase = m.M
	v64 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v61))
	goto L22
}
func F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var __phi26 int32
	_ = __phi26
	var v29 int32
	_ = v29
	var __phi29 int32
	_ = __phi29
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v80 int32
	_ = v80
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int64
	_ = v105
	if base.Ui32(l0) < base.Ui32(int32(18890384)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l0 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L2:
	;
	if base.Ui32(int32(18890896)) <= base.Ui32(l0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = F___pthread_mutex_lock(m, int32(18890348))
	mBase = m.M
	v17 = l0 - int32(4)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890372, 0, 4)))
	if v19 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L20
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890372, 0, 4))) = v17
	v80 = int32(base.Ui32(v19-int32(18890384)) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v80)
	goto L4
L6:
	;
	if v19 == int32(18890896) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v25 = l0 - int32(2)
	__phi26 = v19
	__phi29 = int32(0)
	v26 = __phi26
	v29 = __phi29
	goto L8
L8:
	;
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 2))))
	if v17 == v26+v34<<(uint(int32(2))%32) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L5
L10:
	;
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
	v40 = v39 + v34
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 2))) = uint16(v40)
	goto L4
L11:
	;
	goto L12
L12:
	;
	v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
	if v26 == v17+v42<<(uint(int32(2))%32) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v47 = v34 + v42
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))) = uint16(v47)
	if v29 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
	if v60 != int32(128) {
		__phi26 = v60<<(uint(int32(2))%32) + int32(18890384)
		__phi29 = v26
		v26 = __phi26
		v29 = __phi29
		goto L8
	} else {
		goto L19
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890372, 0, 4))) = v17
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v53)
	goto L4
L17:
	;
	goto L18
L18:
	;
	v58 = int32(base.Ui32(v17-int32(18890384)) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 2))) = uint16(v58)
	goto L4
L19:
	;
	goto L9
L20:
	;
	v91 = F___pthread_mutex_unlock(m, int32(18890348))
	mBase = m.M
	goto L21
L21:
	;
	return
L23:
	;
	return
L24:
	;
	F_dlfree(m, l0)
	mBase = m.M
	goto L23
L25:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v98 == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v102 = F_malloc_usable_size(m, l0)
	mBase = m.M
	v105 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v102))
	goto L24
}
func F__ZN10__cxxabiv130__aligned_malloc_with_fallbackEm(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var __phi51 int32
	_ = __phi51
	var v54 int32
	_ = v54
	var __phi54 int32
	_ = __phi54
	var v59 int32
	_ = v59
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int64
	_ = v112
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v170 int32
	_ = v170
	v2 = int32(0)
	v10 = int32(1)
	if base.Ui32(l0) <= base.Ui32(v10) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = v10
	goto L3
L2:
	;
	v13 = l0
	goto L3
L3:
	;
	v17 = (v13 + int32(15)) & int32(-16)
	if base.Ui32(v17) < base.Ui32(v13) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v19 = v13
	goto L6
L5:
	;
	v19 = v17
	goto L6
L6:
	;
	v20 = F_aligned_alloc(m, int32(16), v19)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	if v20 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v170 = v20
	goto L11
L10:
	;
	v24 = m.G0
	v26 = v24 - int32(32)
	m.G0 = v26
	v29 = F___pthread_mutex_lock(m, int32(18890348))
	mBase = m.M
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890372, 0, 4)))
	if v31 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L11:
	;
	return v170
L12:
	;
	v170 = v145
	goto L11
L13:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L14:
	;
	goto L47
L15:
	;
	v47 = int32(base.Ui32(v13+int32(3)) >> (uint(int32(2)) % 32))
	v49 = v47 + int32(1)
	__phi51 = v43
	__phi54 = v2
	v51 = __phi51
	v54 = __phi54
	goto L20
L16:
	;
	v34 = int32(18890396)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890396, 0, 4))) = int32(8192128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890372, 0, 4))) = v34
	v43 = v34
	goto L15
L17:
	;
	goto L18
L18:
	;
	if v31 == int32(18890896) {
		v145 = v2
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v43 = v31
	goto L15
L20:
	;
	goto L23
L21:
	;
	v145 = int32(0)
	goto L14
L22:
	;
	if base.Ui32(v47) < base.Ui32(v73) {
		goto L39
	} else {
		goto L40
	}
L23:
	;
	v59 = v51 + int32(4)
	if v59&int32(15) != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v111 = int32(m.ExcTag)
	v112 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	goto L36
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4))) = int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = int32(146)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = int32(8538828)
	F___abort_message(m, int32(8516888), v26+int32(16))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))))
	if base.Ui32(v49) < base.Ui32(v73) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L13
L30:
	;
	v79 = (v73 - v49) & int32(3)
	goto L32
L31:
	;
	v79 = int32(0)
	goto L32
L32:
	;
	v80 = v79 + v49
	if base.Ui32(v73) <= base.Ui32(v80) {
		goto L22
	} else {
		goto L33
	}
L33:
	;
	v82 = v73 - v80
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))) = uint16(v82)
	v88 = v51 + v82&int32(65535)<<(uint(int32(2))%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2, 2))) = uint16(v80)
	v90 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 2))) = uint16(v90)
	v93 = v88 + int32(4)
	if v93&int32(15) == v90 {
		v145 = v93
		goto L14
	} else {
		goto L34
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = int32(167)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(8538828)
	F___abort_message(m, int32(8516888), v26)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L25
	} else {
		goto L35
	}
L35:
	;
	goto L13
L36:
	;
	v116 = F___pthread_mutex_unlock(m, int32(18890348))
	mBase = m.M
	goto L37
L37:
	;
	{
		m.ExcTag = uint32(v111)
		m.ExcVals[0] = uint64(v112)
		m.ExcPending = 1
	}
	goto L7
L39:
	;
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	if v54 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	goto L41
L41:
	;
	v134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	if v134 != int32(128) {
		__phi51 = v134<<(uint(int32(2))%32) + int32(18890384)
		__phi54 = v51
		v51 = __phi51
		v54 = __phi54
		goto L20
	} else {
		goto L46
	}
L42:
	;
	v132 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v132)
	v145 = v59
	goto L14
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890372, 0, 4))) = v122<<(uint(int32(2))%32) + int32(18890384)
	goto L42
L44:
	;
	goto L45
L45:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))) = uint16(v122)
	goto L42
L46:
	;
	goto L21
L47:
	;
	v151 = F___pthread_mutex_unlock(m, int32(18890348))
	mBase = m.M
	goto L48
L48:
	;
	m.G0 = v26 + int32(32)
	goto L12
}
