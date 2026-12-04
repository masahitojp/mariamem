package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN9trx_sys_t11register_rwEP5trx_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v50 int64
	_ = v50
	var v51 int32
	_ = v51
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	goto L1
L1:
	;
	v6 = int32(18639936)
	goto L7
L2:
	;
	if v27 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	goto L2
L5:
	;
	v27 = v25
	goto L4
L6:
	;
	v25 = int32(10)
	goto L5
L7:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639936, 0, 4)))
	switch v13&int32(2147483647) - int32(2147483646) {
	case 0:
		v25 = int32(6)
		goto L5
	case 1:
		goto L6
	default:
		goto L9
	}
L8:
	;
	v27 = int32(0)
	goto L4
L9:
	;
	v21 = base.AtomicRmwCmpxchg32(m, v6, int32(0), v13, v13+int32(1))
	if v21 != v13 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(18639936))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v34 = int32(18639744)
	v35 = int64(1)
	v36 = int32(0)
	v37 = base.AtomicRmwAdd64(m, v34, v36, v35)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v37
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639872, 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v40+v41<<(uint(int32(4))%32), int32(0), 8))), uint64(v37))
	v50 = base.AtomicRmwAdd64(m, v34, int32(64), v35)
	goto L16
L14:
	;
	return
L15:
	;
	goto L13
L16:
	;
	v51 = int32(18639936)
	goto L20
L17:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1772, 4)))
	if v87 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L19:
	;
	goto L17
L20:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639936, 4, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639936, 0, 4)))
	v63 = int32(1)
	v67 = v62 & int32(2147483647)
	if v67 != v63 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v74 != 0 {
		goto L29
	} else {
		goto L30
	}
L22:
	;
	v70 = v62 - v63
	goto L24
L23:
	;
	v70 = int32(0)
	goto L24
L24:
	;
	if v67 != int32(2147483647) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v74 = v70
	goto L27
L26:
	;
	v74 = int32(0)
	goto L27
L27:
	;
	v76 = base.AtomicRmwCmpxchg32(m, v51, int32(0), v62, v74)
	if v76 != v62 {
		goto L20
	} else {
		goto L28
	}
L28:
	;
	goto L21
L29:
	;
	goto L19
L30:
	;
	v78 = int32(0)
	if base.B2i32(v61 == v78)&base.B2i32(v78 <= v62) != 0 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	F___wasilibc_futex_wake_wasix(m, v51, v67)
	mBase = m.M
	goto L29
L32:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8825038), int32(8594914), int32(665))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L14
	} else {
		goto L42
	}
L33:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8477196), int32(8594914), int32(456))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L14
	} else {
		goto L41
	}
L34:
	;
	v91 = F_lf_pinbox_get_pins(m, int32(18672980))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L14
	} else {
		goto L37
	}
L35:
	;
	v96 = v87
	goto L36
L36:
	;
	v98 = F_lf_hash_insert(m, int32(18672960), v96, l0)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L14
	} else {
		goto L39
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1772, 4))) = v91
	if v91 == int32(0) {
		goto L33
	} else {
		goto L38
	}
L38:
	;
	v96 = v91
	goto L36
L39:
	;
	if v98 != 0 {
		goto L32
	} else {
		goto L40
	}
L40:
	;
	return
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
