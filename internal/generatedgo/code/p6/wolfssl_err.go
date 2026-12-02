package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ERR_error_string_n(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	v5 = m.G0
	v6 = int32(80)
	v7 = v5 - v6
	m.G0 = v7
	if base.Ui32(v6) <= base.Ui32(l2) {
		if l1 != 0 {
			v12 = l1
		} else {
			v12 = int32(18995712)
		}
		v13 = F_wolfSSL_ERR_reason_error_string(m, l0)
		mBase = m.M
		v15 = F_strncpy(m, v12, v13, int32(80))
		mBase = m.M
		v16 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 79, 1))) = uint8(v16)
	} else {
		if l2 == int32(0) {
		} else {
			v20 = F_wolfSSL_ERR_reason_error_string(m, l0)
			mBase = m.M
			v22 = F_strncpy(m, v7, v20, int32(80))
			mBase = m.M
			v23 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 79, 1))) = uint8(v23)
			v26 = l2 - int32(1)
			if v26 != 0 {
				base.MemoryCopy(m, l1, v7, v26)
			} else {
			}
			v29 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v26)), 0, 1))) = uint8(v29)
		}
	}
	m.G0 = v7 + int32(80)
	return
}
func F_wolfSSL_ERR_lib_error_string(m *base.Module, l0 int32) int32 {
	var v6 int32
	_ = v6
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v6 = l0 & int32(16777215)
	switch v6 - int32(507) {
	case 0, 1, 2, 3:
		v18 = int32(9)
	case 4:
		v18 = int32(12)
	case 5, 6, 7, 8:
		v18 = int32(11)
	default:
		if v6 == int32(306) {
			v18 = int32(20)
		} else {
			if v6 != int32(162) {
				v18 = int32(0)
			} else {
				v18 = int32(9)
			}
		}
	}
	if v18 == int32(11) {
		v21 = int32(8487621)
	} else {
		v21 = int32(8951523)
	}
	if v18 == int32(9) {
		v24 = int32(8487769)
	} else {
		v24 = v21
	}
	return v24
}
