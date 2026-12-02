package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_StoreKeys(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	v9 = l0 + int32(516)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v10 == int32(0) {
		v20 = v9
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
		if v13 != int32(1) {
			v20 = v9
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(2)
			v20 = v10 + int32(56)
		}
	}
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
	if v21 == int32(2) {
		v44 = l2 & int32(1)
		v45 = int32(0)
	} else {
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
		v30 = l2 & int32(1)
		if v30 != 0 {
			if v27 != 0 {
				base.MemoryCopy(m, v20, l1, v27)
			} else {
			}
			v32 = v27
		} else {
			v32 = int32(0)
		}
		if l2&int32(2) == int32(0) {
			v44 = v30
			v45 = v32
		} else {
			if v27 != 0 {
				base.MemoryCopy(m, v20-int32(-64), l1+v32, v27)
			} else {
			}
			v44 = v30
			v45 = v32 + v27
		}
	}
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
	if v44 != 0 {
		if v46 != 0 {
			base.MemoryCopy(m, v20+int32(128), l1+v45, v46)
		} else {
		}
		v52 = v45 + v46
	} else {
		v52 = v45
	}
	v54 = l2 & int32(2)
	if v54 != 0 {
		if v46 != 0 {
			base.MemoryCopy(m, v20+int32(160), l1+v52, v46)
		} else {
		}
		v60 = v52 + v46
	} else {
		v60 = v52
	}
	v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
	if v44 != 0 {
		if v61 != 0 {
			base.MemoryCopy(m, v20+int32(192), l1+v60, v61)
		} else {
		}
		v67 = v60 + v61
	} else {
		v67 = v60
	}
	if v54 == int32(0) {
	} else {
		if v61 == int32(0) {
		} else {
			base.MemoryCopy(m, v20+int32(208), l1+v67, v61)
		}
	}
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
	if v76 == int32(2) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 224, 8))) = int64(0)
	} else {
	}
	return int32(0)
}
