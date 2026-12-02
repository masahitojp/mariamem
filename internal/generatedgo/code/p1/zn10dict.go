package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10dict_sys_t16prevent_evictionEP12dict_table_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v70 int32
	_ = v70
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))))
	if v5&int32(1024) != 0 {
		v9 = v5 & int32(64511)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))) = uint16(v9)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739724, 0, 4)))
		if v12 == int32(0) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
			mBase = m.M
			v70 = m.ExcPending
			if v70 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739736, 0, 4)))
			v17 = l0 + v16
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
			if v18 != 0 {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v16)), 0, 4))) = v20
				v25 = v20
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739732, 0, 4))) = v23
				v25 = v23
			}
			if v25 != 0 {
				v28 = v25 + v16
			} else {
				v28 = int32(18739724)
			}
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v29
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = int64(0)
			v33 = int32(18739724)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739724, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739724, 0, 4))) = v35 - int32(1)
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739752, 0, 4)))
			v41 = l0 + v40
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = int32(0)
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739748, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v45
			if v45 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v40)), 4, 4))) = l0
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739748, 0, 4))) = l0
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739744, 0, 4)))
			if v52 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739744, 0, 4))) = l0
			} else {
			}
			v57 = int32(18739740)
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739740, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739740, 0, 4))) = v59 + int32(1)
			return
		}
	} else {
		return
	}
}
