package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Sys_var_timestamp20session_save_defaultEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
	return
}
func F__ZN17Sys_var_vers_asof13global_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		v7 = v5 + int32(27400680)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(1)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v10
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v12
	} else {
	}
	return int32(0)
}
func F__ZN17sys_var_pluginvar13global_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if v7&int32(256) != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400684, 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
		v15 = v11 + v12
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
		v15 = v14
	}
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v16 != 0 {
		v58 = l2 + int32(16)
	} else {
		v20 = v7 & int32(383)
		switch v20 - int32(1) {
		case 0:
			v58 = v6 + int32(24)
		case 1:
			v58 = v6 + int32(24)
		case 2:
			v58 = v6 + int32(24)
		case 3:
			v58 = v6 + int32(24)
		case 4:
			v58 = v6 + int32(24)
		case 5:
			v58 = v6 + int32(24)
		case 6:
			v58 = v6 + int32(24)
		case 7:
			v58 = v6 + int32(24)
		default:
			switch v20 - int32(257) {
			case 0:
				v58 = v6 + int32(24)
			case 1:
				v58 = v6 + int32(24)
			case 2:
				v58 = v6 + int32(24)
			case 3:
				v58 = v6 + int32(24)
			case 4:
				v58 = v6 + int32(24)
			case 5:
				v58 = v6 + int32(24)
			case 6:
				v58 = v6 + int32(24)
			case 7:
				v58 = v6 + int32(24)
			default:
				v58 = int32(0)
			}
		}
	}
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	m.T0[v60].(func(*base.Module, int32, int32, int32, int32))(m, l1, v6, v15, v58)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}
