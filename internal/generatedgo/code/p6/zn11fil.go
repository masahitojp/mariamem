package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11fil_space_t9flush_lowEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	v8 = int32(1)
	goto L2
L1:
	;
	return
L2:
	;
	v14 = base.AtomicRmwCmpxchg32(m, l0, int32(92), v8, v8|int32(268435456))
	if v8 != v14 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18741616, 0, 1))))
	if v24 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	if v14&int32(1073741824) != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	goto L3
L7:
	;
	if v14&int32(268435456) == int32(0) {
		v8 = v14
		goto L2
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v30 = base.AtomicRmwAdd32(m, int32(0), int32(27618852), int32(1))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v31 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v83 = base.AtomicRmwAnd32(m, l0, int32(92), int32(-268435457))
	goto L1
L12:
	;
	v33 = v31
	goto L15
L13:
	;
	goto L14
L14:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))))
	if v46 != 0 {
		goto L23
	} else {
		goto L24
	}
L15:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if v36 != int32(-1) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v39 = F__Z18os_file_flush_funci(m, v36)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
	if v41 != 0 {
		v33 = v41
		goto L15
	} else {
		goto L22
	}
L20:
	;
	return
L21:
	;
	goto L19
L22:
	;
	goto L16
L23:
	;
	goto L26
L24:
	;
	goto L25
L25:
	;
	v76 = base.AtomicRmwSub32(m, int32(0), int32(27618852), int32(1))
	goto L11
L26:
	;
	v48 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))))
	if v49 == int32(1) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L25
L29:
	;
	v52 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))) = uint8(v52)
	v54 = int32(18741628)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741628, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741628, 0, 4))) = v56 - int32(1)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = v60
	goto L31
L30:
	;
	goto L31
L31:
	;
	v67 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	goto L27
}
