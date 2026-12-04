package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11purge_sys_t17undo_truncate_tryEjj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v145 int32
	_ = v145
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = F__Z13fil_space_getj(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8820621), int32(8705287), int32(559))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L3
	} else {
		goto L53
	}
L2:
	;
	m.G0 = v9 + int32(16)
	return v135
L3:
	;
	return int32(0)
L4:
	;
	if v11 == int32(0) {
		v135 = v3
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4)))
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v31 = v17
	goto L8
L7:
	;
	goto L9
L8:
	;
	if base.Ui32(v31) <= base.Ui32(l1) {
		v135 = v3
		goto L2
	} else {
		goto L14
	}
L9:
	;
	v19 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	F__ZN11fil_space_t10read_page0EPKhb(m, v11)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4)))
	v31 = v30
	goto L8
L11:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L3
	} else {
		goto L13
	}
L12:
	;
	v23 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	goto L10
L13:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L14:
	;
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587328), int32(0), 4))), uint32(v11))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
	if v36 != int32(1) {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v40
	F__Z21sql_print_informationPKcz(m, int32(8510356), v9)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v49 = v3
	goto L17
L17:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(18656576))), 0, 4)))
	if v11 == v55 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v135 = v11
	goto L2
L19:
	;
	goto L22
L20:
	;
	goto L21
L21:
	;
	v128 = v49 + int32(128)
	if v128 != int32(16384) {
		v49 = v128
		goto L17
	} else {
		goto L52
	}
L22:
	;
	v58 = v49 + int32(18656580)
	goto L28
L23:
	;
	if v79 != 0 {
		goto L32
	} else {
		goto L33
	}
L25:
	;
	goto L23
L26:
	;
	v79 = v77
	goto L25
L27:
	;
	v77 = int32(10)
	goto L26
L28:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	switch v65&int32(2147483647) - int32(2147483646) {
	case 0:
		v77 = int32(6)
		goto L26
	case 1:
		goto L27
	default:
		goto L30
	}
L29:
	;
	v79 = int32(0)
	goto L25
L30:
	;
	v73 = base.AtomicRmwCmpxchg32(m, v58, int32(0), v65, v65+int32(1))
	if v73 != v65 {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v58)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L3
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v89 = base.AtomicRmwOr32(m, v49+int32(18656632), int32(0), int32(1))
	goto L36
L35:
	;
	goto L34
L36:
	;
	goto L40
L37:
	;
	goto L21
L39:
	;
	goto L37
L40:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v101 = int32(1)
	v105 = v100 & int32(2147483647)
	if v105 != v101 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v112 != 0 {
		goto L49
	} else {
		goto L50
	}
L42:
	;
	v108 = v100 - v101
	goto L44
L43:
	;
	v108 = int32(0)
	goto L44
L44:
	;
	if v105 != int32(2147483647) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v112 = v108
	goto L47
L46:
	;
	v112 = int32(0)
	goto L47
L47:
	;
	v114 = base.AtomicRmwCmpxchg32(m, v58, int32(0), v100, v112)
	if v114 != v100 {
		goto L40
	} else {
		goto L48
	}
L48:
	;
	goto L41
L49:
	;
	goto L39
L50:
	;
	v116 = int32(0)
	if base.B2i32(v99 == v116)&base.B2i32(v116 <= v100) != 0 {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	F___wasilibc_futex_wake_wasix(m, v58, v105)
	mBase = m.M
	goto L49
L52:
	;
	goto L18
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
