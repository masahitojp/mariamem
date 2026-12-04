package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ERR_peek_last_error(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v31 int32
	_ = v31
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	v10 = F_wc_LockMutex(m, int32(18998096))
	mBase = m.M
	if v10 == int32(0) {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4)))
		if v31 == int32(0) {
			v54 = int32(-192)
		} else {
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 172, 4)))
			v54 = v48
		}
		v56 = F_wc_UnLockMutex(m, int32(18998096))
		mBase = m.M
		v61 = v54
	} else {
		v61 = int32(-106)
	}
	if v61 == int32(162) {
		v64 = int32(150995451)
	} else {
		v64 = v61
	}
	v65 = int32(0)
	if v65 <= v61 {
		v68 = v64
	} else {
		v68 = v65
	}
	return v68
}
