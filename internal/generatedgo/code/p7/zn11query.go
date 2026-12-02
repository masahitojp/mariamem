package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11Query_cache5abortEP3THDP15Query_cache_tls(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405328, 0, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v10 = F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE(m, l0, int32(0))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	if v10 != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v12 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547824, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v14, int64(32))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	v23 = v12 + v18<<(uint(int32(4))%32) + int32(40)
	v26 = F___pthread_rwlock_trywrlock(m, v23)
	mBase = m.M
	if v26 != int32(10) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L9
L9:
	;
	v101 = F___pthread_mutex_lock(m, int32(27405332))
	mBase = m.M
	v103 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405324, 0, 4))) = v103
	v105 = int32(27405268)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405268, 0, 4)))
	if v107 == v103 {
		goto L38
	} else {
		goto L39
	}
L10:
	;
	v93 = F_my_hash_delete(m, int32(27405388), v12)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L4
	} else {
		goto L35
	}
L11:
	;
	goto L10
L12:
	;
	v31 = int32(-100)
	goto L13
L13:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v33 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v46 = F___pthread_rwlock_trywrlock(m, v23)
	mBase = m.M
	if v46 != int32(10) {
		goto L11
	} else {
		goto L21
	}
L15:
	;
	goto L14
L16:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v36 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v37 = base.AtomicFence(m)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v38 == int32(0) {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v41 != 0 {
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v42 = base.AtomicFence(m)
	v44 = v31 + int32(2)
	if v44 != 0 {
		v31 = v44
		goto L13
	} else {
		goto L20
	}
L20:
	;
	goto L15
L21:
	;
	goto L22
L22:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v52 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L11
L24:
	;
	v86 = F___pthread_rwlock_trywrlock(m, v23)
	mBase = m.M
	if v86 == int32(10) {
		goto L22
	} else {
		goto L34
	}
L25:
	;
	goto L26
L26:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v62 = base.AtomicRmwCmpxchg32(m, v23, int32(4), v58, v58+int32(1))
	if v58 != v62 {
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v65 = v52 | int32(-2147483648)
	v67 = base.AtomicRmwCmpxchg32(m, v23, int32(0), v52, v65)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v69 = F___timedwait(m, v23, v65)
	mBase = m.M
	goto L29
L28:
	;
	goto L27
L29:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v77 = base.AtomicRmwCmpxchg32(m, v23, int32(4), v73, v73-int32(1))
	if v73 != v77 {
		goto L29
	} else {
		goto L31
	}
L30:
	;
	if v69 == int32(0) {
		goto L24
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	if v69 != int32(27) {
		goto L11
	} else {
		goto L33
	}
L33:
	;
	goto L24
L34:
	;
	goto L23
L35:
	;
	F__ZN11Query_cache19free_query_internalEP17Query_cache_block(m, int32(27405228), v12)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	goto L9
L37:
	;
	v131 = int32(27405320)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405320, 0, 4)))
	v135 = v133 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405320, 0, 4))) = v135
	if v135 != 0 {
		goto L47
	} else {
		goto L48
	}
L38:
	;
	v111 = F___private_cond_signal(m, v105, int32(1))
	mBase = m.M
	goto L37
L39:
	;
	goto L40
L40:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405268, 12, 4)))
	if v112 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v114 = int32(27405276)
	goto L44
L42:
	;
	goto L43
L43:
	;
	goto L37
L44:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405276, 0, 4)))
	v121 = base.AtomicRmwCmpxchg32(m, v114, int32(0), v117, v117+int32(1))
	if v117 != v121 {
		goto L44
	} else {
		goto L46
	}
L45:
	;
	F___wasilibc_futex_wake_wasix(m, v114, int32(1))
	mBase = m.M
	goto L43
L46:
	;
	goto L45
L47:
	;
	v147 = F___pthread_mutex_unlock(m, int32(27405332))
	mBase = m.M
	goto L1
L48:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405328, 0, 4)))
	if v138 != int32(1) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	F__ZN11Query_cache10free_cacheEv(m)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L4
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405328, 0, 4))) = int32(2)
	goto L47
}
