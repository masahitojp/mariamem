package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11ha_innobase11index_flagsEjjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 260, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+l1*int32(120))), 64, 4)))
	switch v11 - int32(2) {
	case 0:
		return int32(205)
	default:
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 684, 4)))
		if l1 == v18 {
			v20 = int32(783)
		} else {
			v20 = int32(1359)
		}
		v21 = v20
		return v21
	case 2:
		v21 = int32(0)
		return v21
	}
}
func F__ZNK11ha_innobase25referenced_by_foreign_keyEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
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
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	goto L1
L1:
	;
	v5 = int32(18741824)
	v8 = F___pthread_rwlock_tryrdlock(m, v5)
	mBase = m.M
	if v8 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 200, 4)))
	goto L29
L4:
	;
	goto L2
L5:
	;
	goto L4
L6:
	;
	v13 = int32(-100)
	goto L7
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v15 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v28 = F___pthread_rwlock_tryrdlock(m, v5)
	mBase = m.M
	if v28 != int32(10) {
		goto L5
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v18 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v19 = base.AtomicFence(m)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v20 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v23 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v24 = base.AtomicFence(m)
	v26 = v13 + int32(2)
	if v26 != 0 {
		v13 = v26
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	goto L16
L16:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v35 = int32(2147483647)
	if v34&v35 != v35 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v70 = F___pthread_rwlock_tryrdlock(m, v5)
	mBase = m.M
	if v70 == int32(10) {
		goto L16
	} else {
		goto L28
	}
L19:
	;
	goto L20
L20:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v46 = base.AtomicRmwCmpxchg32(m, v5, int32(4), v42, v42+int32(1))
	if v42 != v46 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v48 = int32(-1)
	v50 = base.AtomicRmwCmpxchg32(m, v5, int32(0), v34, v48)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 8, 4)))
	v53 = F___timedwait(m, v5, v48)
	mBase = m.M
	goto L23
L22:
	;
	goto L21
L23:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v61 = base.AtomicRmwCmpxchg32(m, v5, int32(4), v57, v57-int32(1))
	if v57 != v61 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	if v53 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	if v53 != int32(27) {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	goto L17
L29:
	;
	goto L33
L30:
	;
	return base.B2i32(v81 != int32(0))
L32:
	;
	goto L30
L33:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v93 = int32(1)
	v97 = v92 & int32(2147483647)
	if v97 != v93 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v104 != 0 {
		goto L42
	} else {
		goto L43
	}
L35:
	;
	v100 = v92 - v93
	goto L37
L36:
	;
	v100 = int32(0)
	goto L37
L37:
	;
	if v97 != int32(2147483647) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v104 = v100
	goto L40
L39:
	;
	v104 = int32(0)
	goto L40
L40:
	;
	v106 = base.AtomicRmwCmpxchg32(m, v5, int32(0), v92, v104)
	if v106 != v92 {
		goto L33
	} else {
		goto L41
	}
L41:
	;
	goto L34
L42:
	;
	goto L32
L43:
	;
	v108 = int32(0)
	if base.B2i32(v91 == v108)&base.B2i32(v108 <= v92) != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	F___wasilibc_futex_wake_wasix(m, v5, v97)
	mBase = m.M
	goto L42
}
func F__ZNK11ha_sequence10table_typeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 440, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, v2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK11ha_sequence11index_flagsEjjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v11 int32
	_ = v11
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 468, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32, int32, int32) int32)(m, v5, l1, l2, l3)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
