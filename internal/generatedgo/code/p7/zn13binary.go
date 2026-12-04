package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Binary_string10c_ptr_safeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if base.Ui32(v4) < base.Ui32(v6) {
			v15 = v5
			v17 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v15)), 0, 1))) = uint8(v17)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			return v20
		} else {
			v10 = F__ZN13Binary_string11realloc_rawEm(m, l0, v4+int32(1))
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				if v10 != 0 {
				} else {
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v15 = v14
					v17 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v15)), 0, 1))) = uint8(v17)
				}
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				return v20
			}
		}
	} else {
		v10 = F__ZN13Binary_string11realloc_rawEm(m, l0, v4+int32(1))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v10 != 0 {
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v15 = v14
				v17 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v15)), 0, 1))) = uint8(v17)
			}
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			return v20
		}
	}
}
func F__ZN13Binary_string7reserveEmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v11+l1) <= base.Ui32(v10) {
		return int32(0)
	} else {
		if base.Ui32(l2) < base.Ui32(l1) {
			v17 = l1
		} else {
			v17 = l2
		}
		v18 = v10 + v17
		if base.Ui32(v18) <= base.Ui32(v10) {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v72 = v20
			v79 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v72-int32(1))), 0, 1))) = uint8(v79)
			v86 = v79
			return v86
		} else {
			v24 = v18&int32(-8) + int32(8)
			if base.Ui32(v24) <= base.Ui32(v18) {
				return int32(1)
			} else {
				v28 = int32(1)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
				if v31 == v28 {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
					v36 = int32(16)
					v40 = F_my_realloc(m, v34, v24, v35<<(uint(v36)%32)|v36)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						return int32(0)
					} else {
						if v40 != 0 {
							v64 = v40
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v24
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v64
							v72 = v64
							v79 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v72-int32(1))), 0, 1))) = uint8(v79)
							v86 = v79
						} else {
							v86 = v28
						}
						return v86
					}
				} else {
					v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
					v45 = int32(16)
					v49 = F_my_malloc(m, v24, v44<<(uint(v45)%32)|v45)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						if v49 == int32(0) {
							v86 = v28
						} else {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v54 != 0 {
								if v54 != 0 {
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									base.MemoryCopy(m, v49, v55, v54)
								} else {
								}
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v58 = v57
							} else {
								v58 = int32(0)
							}
							v60 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v49)), 0, 1))) = uint8(v60)
							v62 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v62)
							v64 = v49
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v24
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v64
							v72 = v64
							v79 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v72-int32(1))), 0, 1))) = uint8(v79)
							v86 = v79
						}
						return v86
					}
				}
			}
		}
	}
}
func F__ZN13Binary_string9qs_appendEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v6 = l2 + int32(1)
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		base.MemoryCopy(m, v7+v8, l1, v6)
	} else {
	}
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v11 + l2
	return
}
