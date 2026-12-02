package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9trx_sys_t14history_existsEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	v4 = int32(0)
	goto L1
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(18654440))), 0, 4)))
	if v9 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return base.B2i32(v9 != int32(0))
L3:
	;
	if v4 != int32(16256) {
		v4 = v4 + int32(128)
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	goto L2
L6:
	;
	goto L5
}
func F__ZN9trx_sys_t15history_exceedsEm(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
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
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v108 int32
	_ = v108
	v12 = int32(18654440)
	v14 = int32(1)
	v17 = int32(0)
	goto L1
L1:
	;
	goto L3
L2:
	;
	v64 = v59 << (uint(int32(7)) % 32)
	goto L23
L3:
	;
	v19 = v12 - int32(36)
	goto L9
L4:
	;
	if v40 != 0 {
		goto L13
	} else {
		goto L14
	}
L6:
	;
	goto L4
L7:
	;
	v40 = v38
	goto L6
L8:
	;
	v38 = int32(10)
	goto L7
L9:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	switch v26&int32(2147483647) - int32(2147483646) {
	case 0:
		v38 = int32(6)
		goto L7
	case 1:
		goto L8
	default:
		goto L11
	}
L10:
	;
	v40 = int32(0)
	goto L6
L11:
	;
	v34 = base.AtomicRmwCmpxchg32(m, v19, int32(0), v26, v26+int32(1))
	if v34 != v26 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v19)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v49 = v48 + v17
	v50 = base.B2i32(base.Ui32(l0) < base.Ui32(v49))
	if base.Ui32(l0) < base.Ui32(v49) {
		goto L19
	} else {
		goto L20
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
	v59 = v14
	goto L18
L20:
	;
	goto L21
L21:
	;
	v51 = int32(128)
	v55 = v14 + int32(1)
	if v55 != int32(129) {
		v12 = v12 + v51
		v14 = v55
		v17 = v49
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v59 = v51
	goto L18
L23:
	;
	goto L25
L24:
	;
	return v50
L25:
	;
	v71 = v64 + int32(18654276)
	goto L29
L26:
	;
	v108 = v64 - int32(128)
	if v108 != 0 {
		v64 = v108
		goto L23
	} else {
		goto L41
	}
L28:
	;
	goto L26
L29:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v83 = int32(1)
	v87 = v82 & int32(2147483647)
	if v87 != v83 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v94 != 0 {
		goto L38
	} else {
		goto L39
	}
L31:
	;
	v90 = v82 - v83
	goto L33
L32:
	;
	v90 = int32(0)
	goto L33
L33:
	;
	if v87 != int32(2147483647) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v94 = v90
	goto L36
L35:
	;
	v94 = int32(0)
	goto L36
L36:
	;
	v96 = base.AtomicRmwCmpxchg32(m, v71, int32(0), v82, v94)
	if v96 != v82 {
		goto L29
	} else {
		goto L37
	}
L37:
	;
	goto L30
L38:
	;
	goto L28
L39:
	;
	v98 = int32(0)
	if base.B2i32(v81 == v98)&base.B2i32(v98 <= v82) != 0 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	F___wasilibc_futex_wake_wasix(m, v71, v87)
	mBase = m.M
	goto L38
L41:
	;
	goto L24
}
