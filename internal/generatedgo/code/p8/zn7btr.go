package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN7btr_sea7disableEv(m *base.Module) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v2 = F__ZN7btr_sea16disable_and_lockEv(m)
	v5 = m.ExcPending
	if v5 != 0 {
		return int32(0)
	} else {
		F__ZN7btr_sea6unlockEv(m)
		v7 = m.ExcPending
		if v7 != 0 {
			return int32(0)
		} else {
			return v2
		}
	}
}
func F__ZN7btr_sea9partition6insertEjPKh(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v150 int32
	_ = v150
	v4 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v14 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(32), 4)))))
	v15 = base.I32_rem_u_s(l1, v14)
	v16 = int32(2)
	v20 = base.I32_div_u_s(v15, int32(15))
	v25 = v12 + v15<<(uint(v16)%32) + v20<<(uint(v16)%32) + int32(4)
	v27 = v25 & int32(-64)
	v31 = base.AtomicRmwCmpxchg32(m, v27, v4, v4, int32(-2147483648))
	if v31 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__ZN15page_hash_latch15write_lock_waitEv(m, v27)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v34 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	return
L5:
	;
	goto L3
L6:
	;
	v150 = base.AtomicRmwSub32(m, v27, int32(0), int32(-2147483648))
	return
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	if l1 == v35 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v69 = v25
	goto L9
L9:
	;
	goto L19
L10:
	;
	v69 = v40 + int32(4)
	goto L9
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = l2
	goto L6
L12:
	;
	v56 = v34
	goto L11
L13:
	;
	goto L14
L14:
	;
	v40 = v34
	goto L15
L15:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	if v47 == int32(0) {
		goto L10
	} else {
		goto L17
	}
L16:
	;
	v56 = v47
	goto L11
L17:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v50 != l1 {
		v40 = v47
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v76 = l0 + int32(40)
	v77 = F___pthread_mutex_lock(m, v76)
	mBase = m.M
	goto L20
L20:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v81 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4))) = l2
	goto L38
L23:
	;
	v96 = int32(0)
	v98 = base.AtomicRmwXchg32(m, l0, int32(80), v96)
	if v98 == v96 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 10, 2))))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if base.Ui32(v86-int32(12)) <= base.Ui32(v84) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v91 = v84 + int32(12)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 10, 2))) = uint16(v91)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 168, 4)))
	v128 = v93 + v84
	goto L22
L26:
	;
	goto L29
L27:
	;
	goto L28
L28:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v106 = v98 + v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4))) = int32(0)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v109
	if v109 != 0 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	v101 = F___pthread_mutex_unlock(m, v76)
	mBase = m.M
	goto L6
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v105)), 4, 4))) = v98
	goto L34
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v98
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v114 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v98
	goto L37
L36:
	;
	goto L37
L37:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v118 + int32(1)
	v122 = int32(12)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 10, 2))) = uint16(v122)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 168, 4)))
	v128 = v124
	goto L22
L38:
	;
	v133 = F___pthread_mutex_unlock(m, v76)
	mBase = m.M
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v128
	goto L6
}
