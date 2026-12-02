package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__my_b_cache_write_r(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int64
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v10 = F__my_b_cache_write(m, l0, l1, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v10
L2:
	;
	return int32(0)
L3:
	;
	if v10 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v16 = base.I32_wrap_i64(v14 - v9)
	if v16 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v21 = l1
	v24 = v16
	goto L6
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v33 = F___pthread_mutex_lock(m, v32)
	mBase = m.M
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 156, 4)))
	v36 = v34 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 156, 4))) = v36
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 144, 4)))
	if v38 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	goto L1
L8:
	;
	if base.Ui32(v24) < base.Ui32(v28) {
		goto L44
	} else {
		goto L45
	}
L9:
	;
	goto L8
L10:
	;
	v101 = F___pthread_mutex_unlock(m, v32)
	mBase = m.M
	goto L9
L11:
	;
	if l0 == v38 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	if v36 == int32(0) {
		goto L9
	} else {
		goto L34
	}
L14:
	;
	if v36 == int32(0) {
		goto L9
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	if v36 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	goto L18
L18:
	;
	v50 = F_pthread_cond_wait(m, v32+int32(80), v32)
	mBase = m.M
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 156, 4)))
	if v51 != 0 {
		goto L18
	} else {
		goto L20
	}
L19:
	;
	goto L9
L20:
	;
	goto L19
L21:
	;
	v56 = F_pthread_cond_signal(m, v32+int32(80))
	mBase = m.M
	goto L23
L22:
	;
	goto L23
L23:
	;
	goto L24
L24:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 152, 4)))
	if v64 != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v75 = F_pthread_cond_wait(m, v32+int32(28), v32)
	mBase = m.M
	goto L24
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 164, 4))) = int32(0)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 152, 4))) = v73
	goto L10
L28:
	;
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 136, 8)))
	if base.Ui64(v9) <= base.Ui64(v65) {
		goto L10
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 144, 4)))
	if v70 != 0 {
		goto L26
	} else {
		goto L33
	}
L31:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 144, 4)))
	if v67 == int32(0) {
		goto L27
	} else {
		goto L32
	}
L32:
	;
	goto L26
L33:
	;
	goto L27
L34:
	;
	goto L35
L35:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 152, 4)))
	if v86 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v95 = F_pthread_cond_wait(m, v32+int32(28), v32)
	mBase = m.M
	goto L35
L38:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 136, 8)))
	if base.Ui64(v9) <= base.Ui64(v87) {
		goto L10
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 156, 4)))
	if v92 == int32(0) {
		goto L9
	} else {
		goto L43
	}
L41:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 156, 4)))
	if v89 == int32(0) {
		goto L9
	} else {
		goto L42
	}
L42:
	;
	goto L37
L43:
	;
	goto L37
L44:
	;
	v109 = v24
	goto L46
L45:
	;
	v109 = v28
	goto L46
L46:
	;
	if v109 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 148, 4)))
	base.MemoryCopy(m, v110, v21, v109)
	goto L49
L48:
	;
	goto L49
L49:
	;
	v112 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 164, 4))) = v112
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 136, 8))) = v9
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 152, 4))) = v115 + v109
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 156, 4))) = v119
	v122 = v118 + int32(28)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	if v124 == v112 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v148 = F___pthread_mutex_unlock(m, v118)
	mBase = m.M
	v150 = v24 - v109
	if v150 != 0 {
		v21 = v21 + v109
		v24 = v150
		goto L6
	} else {
		goto L60
	}
L51:
	;
	v128 = F___private_cond_signal(m, v122, int32(-1))
	mBase = m.M
	goto L50
L52:
	;
	goto L53
L53:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4)))
	if v129 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v131 = v118 + int32(36)
	goto L57
L55:
	;
	goto L56
L56:
	;
	goto L50
L57:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v138 = base.AtomicRmwCmpxchg32(m, v131, int32(0), v134, v134+int32(1))
	if v134 != v138 {
		goto L57
	} else {
		goto L59
	}
L58:
	;
	F___wasilibc_futex_wake_wasix(m, v131, int32(2147483647))
	mBase = m.M
	goto L56
L59:
	;
	goto L58
L60:
	;
	goto L7
}
