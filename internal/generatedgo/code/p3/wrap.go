package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___wrap_ftruncate(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v42 int32
	_ = v42
	v6 = m.G1
	if l1 < int64(0) {
		v14 = int32(28)
		v15 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v14
		v19 = int32(-1)
	} else {
		v10 = m.Wasi_snapshot_preview1.Fd_filestat_set_size(m, l0, l1)
		mBase = m.M
		v12 = v10 & int32(65535)
		if v12 != 0 {
			v14 = v12
			v15 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v14
			v19 = int32(-1)
		} else {
			v19 = int32(0)
		}
	}
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v22 == int32(0) {
	} else {
		if v19 != 0 {
		} else {
			v26 = F___pthread_mutex_lock(m, int32(18774108))
			mBase = m.M
			if base.Ui32(int32(4095)) < base.Ui32(l0) {
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 18873792, 4)))
				if v31 < int32(0) {
				} else {
					v35 = v31 * int32(440)
					v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 18831984, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 18831984, 8))) = v36 + int64(1)
				}
			}
			v42 = F___pthread_mutex_unlock(m, int32(18774108))
			mBase = m.M
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v20
	return v19
}
