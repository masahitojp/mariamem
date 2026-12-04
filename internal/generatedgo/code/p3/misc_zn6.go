package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int64
	_ = v7
	var v9 int64
	_ = v9
	var v12 int64
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v36 int64
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int64
	_ = v55
	var v57 int64
	_ = v57
	var v60 int64
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18769636, 0, 8)))
	v9 = int64(32)
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 108, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v5, base.I32_wrap_i64(v7), base.I32_wrap_i64(int64(base.Ui64(v7)>>(uint(v9)%64))), base.I32_wrap_i64(v12), base.I32_wrap_i64(int64(base.Ui64(v12)>>(uint(v9)%64))), int32(0))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		if v20 == int32(0) {
			return int32(18769632)
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
			v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18769648, 0, 8)))
			v33 = int64(32)
			v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 108, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
			v44 = m.T0[v43].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v29, base.I32_wrap_i64(v31), base.I32_wrap_i64(int64(base.Ui64(v31)>>(uint(v33)%64))), base.I32_wrap_i64(v36), base.I32_wrap_i64(int64(base.Ui64(v36)>>(uint(v33)%64))), int32(0))
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				if v44 == int32(0) {
					return int32(18769644)
				} else {
					v50 = int32(0)
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
					v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18769660, 0, 8)))
					v57 = int64(32)
					v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 108, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
					v68 = m.T0[v67].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v53, base.I32_wrap_i64(v55), base.I32_wrap_i64(int64(base.Ui64(v55)>>(uint(v57)%64))), base.I32_wrap_i64(v60), base.I32_wrap_i64(int64(base.Ui64(v60)>>(uint(v57)%64))), v50)
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						if v68 != 0 {
							v70 = v50
						} else {
							v70 = int32(18769656)
						}
						return v70
					}
				}
			}
		}
	}
}
func F__ZN6Schema12find_impliedEP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	if v5&int64(4096) == int64(0) {
		v10 = int32(18769632)
	} else {
		v10 = int32(18769656)
	}
	if v5&int64(512) == int64(0) {
		v16 = v10
	} else {
		v16 = int32(18769644)
	}
	return v16
}
func F__ZN6String6appendERKS_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v6 == int32(0) {
		return
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v11 = v10 + v6
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if base.Ui32(v11) < base.Ui32(v12) {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v33 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v11)), 0, 1))) = uint8(v33)
			if v6 != 0 {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				base.MemoryCopy(m, v35+v36, v9, v6)
			} else {
			}
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v39 + v6
			return
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if base.Ui32(v14) <= base.Ui32(int32(4095)) {
				v20 = v14<<(uint(int32(1))%32) + int32(128)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v20
				v22 = v20
			} else {
				v22 = v14
			}
			v26 = F__ZN13Binary_string11realloc_rawEm(m, l0+int32(4), v11+v22)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				if v26 == int32(0) {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v33 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v11)), 0, 1))) = uint8(v33)
					if v6 != 0 {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						base.MemoryCopy(m, v35+v36, v9, v6)
					} else {
					}
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v39 + v6
					return
				} else {
					return
				}
			}
		}
	}
}
