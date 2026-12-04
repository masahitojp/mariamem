package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7btr_sea6enableEb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	if l0 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	goto L5
L3:
	;
	goto L4
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4)))
	if v25 != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v8 = int32(18742272)
	v9 = F___pthread_mutex_lock(m, v8)
	mBase = m.M
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742756, 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742032, 0, 4)))
	v15 = F___pthread_mutex_unlock(m, v8)
	mBase = m.M
	goto L6
L6:
	;
	if v11 != int32(0)-v13 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L4
L9:
	;
	v28 = int32(18673728)
	v29 = int32(0)
	goto L12
L10:
	;
	goto L11
L11:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673764, 0, 4)))
	if v56 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L12:
	;
	goto L14
L13:
	;
	goto L11
L14:
	;
	v33 = int32(0)
	v37 = base.AtomicRmwCmpxchg32(m, v28, v33, v33, int32(2147483647))
	goto L18
L15:
	;
	if v37 != 0 {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	goto L15
L18:
	;
	goto L20
L20:
	;
	goto L17
L21:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v28)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	v47 = v29 + int32(1)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4)))
	if base.Ui32(v47) < base.Ui32(v49) {
		v28 = v28 + int32(128)
		v29 = v47
		goto L12
	} else {
		goto L26
	}
L24:
	;
	return
L25:
	;
	goto L23
L26:
	;
	goto L13
L27:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673668, 0, 4)))
	v62 = F__ZN7btr_sea5allocEm(m, v61)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L24
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	F__ZN7btr_sea6unlockEv(m)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L24
	} else {
		goto L31
	}
L30:
	;
	base.AtomicStore32_8(m, int32(18673664), int32(0), v62)
	goto L29
L31:
	;
	goto L1
}
func F__ZN7btr_sea9partition15rollback_insertEv(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = base.AtomicRmwXchg32(m, l0, int32(80), int32(0))
	if v4 != 0 {
		F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v4)
		v6 = m.ExcPending
		if v6 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
