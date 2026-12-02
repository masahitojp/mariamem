package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11fil_space_t16prepare_acquiredEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	goto L5
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	m.G0 = v9 + int32(16)
	return v109
L3:
	;
	v104 = base.AtomicRmwAnd32(m, l0, int32(92), int32(-536870913))
	v109 = v22
	goto L2
L4:
	;
	v88 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(88), 4)))))
	if base.Ui32(v88) < base.Ui32(v26) {
		goto L32
	} else {
		goto L33
	}
L5:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v12 != int32(-1) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L30
	} else {
		goto L31
	}
L8:
	;
	v22 = int32(1)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))))
	if v23&int32(32) != 0 {
		v109 = v22
		goto L2
	} else {
		goto L12
	}
L9:
	;
	v15 = int32(0)
	v17 = F__ZL18fil_node_open_fileP10fil_node_tPKhb(m, v11, v15, v15)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if v17 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v21 = base.AtomicRmwSub32(m, l0, int32(92), int32(1))
	v109 = int32(0)
	goto L2
L12:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v26 == int32(0) {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v29 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	goto L18
L15:
	;
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739296, 0, 8)))
	if v31 == int64(0) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 4)))
	if base.Ui32(v37) < base.Ui32(v36) {
		goto L3
	} else {
		goto L17
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739304, 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739296, 0, 8))) = int64(0)
	goto L14
L18:
	;
	v54 = F__ZL27fil_space_extend_must_retryP11fil_space_tP10fil_node_tjPb(m, l0, v11, v26, v9+int32(15))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L7
	} else {
		goto L20
	}
L19:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))))
	if v58 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	if v54 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v57 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	goto L18
L22:
	;
	goto L23
L23:
	;
	goto L19
L24:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8465871), int32(8704066), int32(712))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L7
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(v26) <= base.Ui32(v66) {
		goto L4
	} else {
		goto L28
	}
L27:
	;
	goto L1
L28:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8612353), int32(8704066), int32(714))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	goto L1
L30:
	;
	return int32(0)
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(88), 4))), uint32(v26))
	goto L34
L33:
	;
	goto L34
L34:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v26 != v92 {
		v109 = v22
		goto L2
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
	goto L3
}
