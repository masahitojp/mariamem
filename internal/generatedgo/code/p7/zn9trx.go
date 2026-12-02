package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9trx_sys_t12history_sizeEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v99 int32
	_ = v99
	v1 = int32(0)
	v8 = v1
	v10 = v1
	goto L1
L1:
	;
	goto L3
L2:
	;
	v55 = int32(0)
	goto L19
L3:
	;
	v17 = v8 + int32(18654404)
	goto L9
L4:
	;
	if v38 != 0 {
		goto L13
	} else {
		goto L14
	}
L6:
	;
	goto L4
L7:
	;
	v38 = v36
	goto L6
L8:
	;
	v36 = int32(10)
	goto L7
L9:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	switch v24&int32(2147483647) - int32(2147483646) {
	case 0:
		v36 = int32(6)
		goto L7
	case 1:
		goto L8
	default:
		goto L11
	}
L10:
	;
	v38 = int32(0)
	goto L6
L11:
	;
	v32 = base.AtomicRmwCmpxchg32(m, v17, int32(0), v24, v24+int32(1))
	if v32 != v24 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v17)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18654440))), 0, 4)))
	v49 = v48 + v10
	v51 = v8 + int32(128)
	if v51 != int32(16384) {
		v8 = v51
		v10 = v49
		goto L1
	} else {
		goto L18
	}
L16:
	;
	return int32(0)
L17:
	;
	goto L15
L18:
	;
	goto L2
L19:
	;
	goto L21
L20:
	;
	return v49
L21:
	;
	v62 = v55 + int32(18654404)
	goto L25
L22:
	;
	v99 = v55 + int32(128)
	if v99 != int32(16384) {
		v55 = v99
		goto L19
	} else {
		goto L37
	}
L24:
	;
	goto L22
L25:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v74 = int32(1)
	v78 = v73 & int32(2147483647)
	if v78 != v74 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v85 != 0 {
		goto L34
	} else {
		goto L35
	}
L27:
	;
	v81 = v73 - v74
	goto L29
L28:
	;
	v81 = int32(0)
	goto L29
L29:
	;
	if v78 != int32(2147483647) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v85 = v81
	goto L32
L31:
	;
	v85 = int32(0)
	goto L32
L32:
	;
	v87 = base.AtomicRmwCmpxchg32(m, v62, int32(0), v73, v85)
	if v87 != v73 {
		goto L25
	} else {
		goto L33
	}
L33:
	;
	goto L26
L34:
	;
	goto L24
L35:
	;
	v89 = int32(0)
	if base.B2i32(v72 == v89)&base.B2i32(v89 <= v73) != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	F___wasilibc_futex_wake_wasix(m, v62, v78)
	mBase = m.M
	goto L34
L37:
	;
	goto L20
}
