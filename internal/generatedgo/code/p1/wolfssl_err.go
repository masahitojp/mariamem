package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ERR_error_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	if l1 != 0 {
		v4 = l1
	} else {
		v4 = int32(18997888)
	}
	v5 = F_wolfSSL_ERR_reason_error_string(m, l0)
	mBase = m.M
	v7 = F_strncpy(m, v4, v5, int32(80))
	mBase = m.M
	v8 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 79, 1))) = uint8(v8)
	return v4
}
func F_wolfSSL_ERR_get_error(m *base.Module) int32 {
	var v1 int32
	_ = v1
	var v4 int32
	_ = v4
	v1 = F_wc_GetErrorNodeErr(m)
	v4 = m.ExcPending
	if v4 != 0 {
		return int32(0)
	} else {
		return v1
	}
}
func F_wolfSSL_ERR_peek_last_error_line(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v29 int32
	_ = v29
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	v8 = F_wc_LockMutex(m, int32(18998096))
	mBase = m.M
	if v8 == int32(0) {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4)))
		if v29 == int32(0) {
			v52 = int32(-192)
		} else {
			if l0 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v29 + int32(92)
			} else {
			}
			if l1 != 0 {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 176, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v44
			} else {
			}
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 172, 4)))
			v52 = v46
		}
		v54 = F_wc_UnLockMutex(m, int32(18998096))
		mBase = m.M
		v59 = v52
	} else {
		v59 = int32(-106)
	}
	v60 = int32(0)
	if v60 < v59 {
		v63 = v59
	} else {
		v63 = v60
	}
	return v63
}
