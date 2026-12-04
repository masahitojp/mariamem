package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_mysql_fetch_lengths(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v3 == int32(0) {
		return int32(0)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v8 != 0 {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
			m.T0[v12].(func(*base.Module, int32, int32, int32))(m, v9, v3, v10)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				return v17
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			return v17
		}
	}
}
func F_mysql_init(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	v2 = int32(0)
	v6 = F_mysql_server_init(m, v2, v2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 == int32(0) {
			if l0 == int32(0) {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459656, 0, 4)))
				v18 = F_my_malloc(m, int32(968), int32(48))
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					if v18 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459120, 0, 4))) = int32(2008)
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550592, 0, 4)))
						v28 = F___stpcpy(m, int32(27459136), v27)
						mBase = m.M
						return int32(0)
					} else {
						v31 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 900, 1))) = uint8(v31)
						v36 = v18
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 760, 4))) = int32(0)
						v40 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 852, 1))) = uint8(v40)
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550832, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 656, 4))) = v43
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550824, 0, 4)))
						v49 = F___stpcpy(m, v36+int32(607), v48)
						mBase = m.M
						v50 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 923, 1))) = uint8(v50)
						v52 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 901, 1))) = uint8(v52)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 869, 1))) = uint8(v50)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 860, 4))) = int32(16)
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 780, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 780, 4))) = v58 | int32(128)
						v62 = v36
						return v62
					}
				}
			} else {
				base.MemoryFill(m, l0, int32(0), int32(968))
				v36 = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 760, 4))) = int32(0)
				v40 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 852, 1))) = uint8(v40)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550832, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 656, 4))) = v43
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550824, 0, 4)))
				v49 = F___stpcpy(m, v36+int32(607), v48)
				mBase = m.M
				v50 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 923, 1))) = uint8(v50)
				v52 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 901, 1))) = uint8(v52)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 869, 1))) = uint8(v50)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 860, 4))) = int32(16)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 780, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 780, 4))) = v58 | int32(128)
				v62 = v36
				return v62
			}
		} else {
			v62 = v2
			return v62
		}
	}
}
func F_mysql_query(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = F_strlen(m, l1)
	v4 = F_mysql_real_query(m, l0, l1, v3)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F_mysql_sqlstate(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550828, 0, 4)))
	if l0 != 0 {
		v6 = l0 + int32(607)
	} else {
		v6 = v5
	}
	return v6
}
func F_set_mysql_error(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = l1
		if base.Ui32(int32(62)) <= base.Ui32(l1-int32(2000)) {
			v16 = int32(18550560)
		} else {
			v16 = l1<<(uint(int32(2))%32) + int32(18542560)
		}
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		v18 = F___stpcpy(m, l0+int32(95), v17)
		mBase = m.M
		v21 = F___stpcpy(m, l0+int32(607), l2)
		mBase = m.M
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459120, 0, 4))) = l1
		if base.Ui32(int32(62)) <= base.Ui32(l1-int32(2000)) {
			v34 = int32(18550560)
		} else {
			v34 = l1<<(uint(int32(2))%32) + int32(18542560)
		}
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
		v36 = F___stpcpy(m, int32(27459136), v35)
		mBase = m.M
		return
	}
}
