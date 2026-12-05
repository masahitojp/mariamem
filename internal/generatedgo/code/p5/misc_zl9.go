package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL9log_flushy(m *base.Module, l0 int64) int64 {
	mBase := m.M
	_ = mBase
	var v1 int64
	_ = v1
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int64
	_ = v98
	var v99 int32
	_ = v99
	var v113 int32
	_ = v113
	v1 = l0
	v7 = m.G0
	goto L1
L1:
	;
	goto L6
L2:
	;
	return v98
L3:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L37
	} else {
		goto L38
	}
L4:
	;
	v98 = F__ZN17group_commit_lock7releaseEy(m, int32(27746048), v1)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L3
	} else {
		goto L36
	}
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8875803), int32(8704660), int32(1141))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L3
	} else {
		goto L35
	}
L6:
	;
	F__ZN17group_commit_lock11set_pendingEy(m, int32(27746048), v1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L3
	} else {
		goto L34
	}
L9:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746409, 0, 1))))
	if v12 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746356, 0, 4)))
	v17 = F__Z18os_file_flush_funci(m, v16)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L8
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v22 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8))), uint64(v1))
	v26 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746688), int32(0), 4)))))
	if v26 != 0 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	if v17 == int32(0) {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	goto L4
L16:
	;
	v73 = F___pthread_mutex_unlock(m, int32(27746696))
	mBase = m.M
	goto L15
L17:
	;
	v28 = F___pthread_mutex_lock(m, int32(27746696))
	mBase = m.M
	v30 = int32(0)
	v31 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746688), int32(0), 4)))))
	if v31 == v30 {
		goto L16
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	goto L15
L20:
	;
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 8)))
	if base.Ui64(v1) < base.Ui64(v34) {
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v38 = v31
	goto L23
L22:
	;
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746688), int32(0), 4))), uint32(v42))
	v52 = F___pthread_mutex_unlock(m, int32(27746696))
	mBase = m.M
	v54 = v31
	goto L29
L23:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v42 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746692, 0, 4))) = int32(0)
	goto L22
L25:
	;
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 8)))
	if base.Ui64(v43) <= base.Ui64(v1) {
		v38 = v42
		goto L23
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	goto L22
L29:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	F__Z27commit_checkpoint_notify_haPv(m, v60)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L8
	} else {
		goto L31
	}
L30:
	;
	goto L19
L31:
	;
	F_my_free(m, v54)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L8
	} else {
		goto L32
	}
L32:
	;
	if v54 != v38 {
		v54 = v59
		goto L29
	} else {
		goto L33
	}
L33:
	;
	goto L30
L34:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L36:
	;
	goto L2
L37:
	;
	return int64(0)
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
