package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Sys_var_double14session_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 float64
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v8 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v4+int32(1800))), 0, 8))) = v8
	return int32(0)
}
func F__ZN14Sys_var_plugin19global_save_defaultEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if v10 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v10
		v12 = F_strlen(m, v10)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v12
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		if v14 == int32(1) {
			v20 = F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb(m, l1, v7+int32(8), int32(0))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				v26 = v20
				v27 = F__Z11plugin_lockP3THDP13st_plugin_int(m, l1, v26)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return
				} else {
					v31 = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v31
					m.G0 = v7 + int32(16)
					return
				}
			}
		} else {
			v24 = F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m, l1, v7+int32(8), v14)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				v26 = v24
				v27 = F__Z11plugin_lockP3THDP13st_plugin_int(m, l1, v26)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return
				} else {
					v31 = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v31
					m.G0 = v7 + int32(16)
					return
				}
			}
		}
	} else {
		v31 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v31
		m.G0 = v7 + int32(16)
		return
	}
}
func F__ZN14Sys_var_struct13global_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(27402856))), 0, 4))) = v7
	return int32(0)
}
