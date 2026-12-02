package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_sk_ACCESS_DESCRIPTION_value(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	v3 = int32(0)
	if l0 == v3 {
		v54 = v3
		return v54
	} else {
		if l1 < int32(0) {
			v54 = v3
			return v54
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v8 < l1 {
				return int32(0)
			} else {
				if l1 != 0 {
					v13 = l1 & int32(7)
					if base.Ui32(int32(8)) <= base.Ui32(l1) {
						v18 = l0
						v19 = l1 & int32(2147483640)
						for {
							v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
							v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
							v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4)))
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
							v30 = v19 - int32(8)
							if v30 != 0 {
								v18 = v28
								v19 = v30
								continue
							} else {
								break
							}
							break
						}
						if v13 == int32(0) {
							v42 = v28
						} else {
							v33 = v28
							v36 = v33
							v38 = v13
							for {
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
								v41 = v38 - int32(1)
								if v41 != 0 {
									v36 = v39
									v38 = v41
									continue
								} else {
									break
								}
								break
							}
							v42 = v39
						}
					} else {
						v33 = l0
						v36 = v33
						v38 = v13
						for {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
							v41 = v38 - int32(1)
							if v41 != 0 {
								v36 = v39
								v38 = v41
								continue
							} else {
								break
							}
							break
						}
						v42 = v39
					}
					v45 = int32(0)
					if v42 == v45 {
						v54 = v45
					} else {
						v48 = v42
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
						v54 = v51
					}
				} else {
					v48 = l0
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
					v54 = v51
				}
				return v54
			}
		}
	}
}
