package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___abort_message(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	v14 = F_fwrite(m, int32(8929148), int32(11), int32(1), v13)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l1
		v17 = F_vfprintf(m, v13, l0, l1)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			F_fputc(m, int32(10), v13)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				F_abort(m)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
func F_atoi(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	v6 = l0
	for {
		v11 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
		v15 = v6 + int32(1)
		v17 = v11 & int32(255)
		if v17 == int32(32) {
			v6 = v15
			continue
		} else {
		}
		if base.Ui32(int32(-6)) < base.Ui32(v11-int32(14)) {
			v6 = v15
			continue
		} else {
			break
		}
		break
	}
	v22 = int32(1)
	switch v17 - int32(43) {
	case 0:
		v28 = v22
		v29 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
		v30 = v15
		v31 = v29
		v32 = v28
	default:
		v30 = v15 - int32(1)
		v31 = v11
		v32 = v22
	case 2:
		v28 = int32(0)
		v29 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
		v30 = v15
		v31 = v29
		v32 = v28
	}
	v33 = int32(0)
	v35 = v31 - int32(48)
	if base.Ui32(v35) <= base.Ui32(int32(9)) {
		v40 = v30 + int32(1)
		v41 = v35
		v42 = v33
		for {
			v45 = int32(10)
			v47 = v42*v45 - v41
			v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
			v52 = v48 - int32(48)
			if base.Ui32(v52) < base.Ui32(v45) {
				v40 = v40 + int32(1)
				v41 = v52
				v42 = v47
				continue
			} else {
				break
			}
			break
		}
		v57 = v47
	} else {
		v57 = v33
	}
	if v32 != 0 {
		v62 = int32(0) - v57
	} else {
		v62 = v57
	}
	return v62
}
