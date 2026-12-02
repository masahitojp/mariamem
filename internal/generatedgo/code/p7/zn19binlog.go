package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN19binlog_chunk_reader14data_availableEv(m *base.Module, l0 int32) int32 {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int64
	_ = v11
	var v16 int64
	_ = v16
	var v19 int64
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 1))))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	goto L3
L3:
	;
	v11 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	if v11 != int64(-1) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v16 = v11
	goto L7
L5:
	;
	v51 = int32(0)
	goto L6
L6:
	;
	return v51
L7:
	;
	__spinGuard++
	if __spinGuard&16383 == 0 {
		base.SpinRelax()
	}
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(v19+int64(1)) < base.Ui64(v16) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4)))
	v51 = base.B2i32(base.Ui64(base.I64_extend_i32_u(v38|v39<<(uint(v41)%32))) < base.Ui64(v33))
	goto L6
L9:
	;
	return int32(1)
L10:
	;
	goto L11
L11:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v27 = int32(3)
	v32 = int32(0)
	v33 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v25+base.I32_wrap_i64(v19)&v27<<(uint(v27)%32), int32(0), 8)))))
	v36 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	if v36 != v16 {
		v16 = v36
		goto L7
	} else {
		goto L12
	}
L12:
	;
	goto L8
}
