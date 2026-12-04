package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Create_func_arg311create_funcEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	if l3 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if v14 == int32(3) {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v27
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
			if v27 == int32(18586424) {
				v48 = int32(0)
				v50 = v5
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v35
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
				if v35 == int32(18586424) {
					v48 = v39
					v50 = v5
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v42
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
					v48 = v39
					v50 = v47
				}
			}
			v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 68, 1))))
			if v51&int32(8) != 0 {
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v62
				v64 = int32(0)
				F_my_error(m, int32(1583), v64, v12+int32(16))
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return int32(0)
				} else {
					v75 = v64
					m.G0 = v12 + int32(32)
					return v75
				}
			} else {
				v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 68, 1))))
				if v54&int32(8) != 0 {
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v62
					v64 = int32(0)
					F_my_error(m, int32(1583), v64, v12+int32(16))
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						return int32(0)
					} else {
						v75 = v64
						m.G0 = v12 + int32(32)
						return v75
					}
				} else {
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 68, 1))))
					if v57&int32(8) == int32(0) {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4)))
						v73 = m.T0[v72].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, v31, v48, v50)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							v75 = v73
							m.G0 = v12 + int32(32)
							return v75
						}
					} else {
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v62
						v64 = int32(0)
						F_my_error(m, int32(1583), v64, v12+int32(16))
						mBase = m.M
						v70 = m.ExcPending
						if v70 != 0 {
							return int32(0)
						} else {
							v75 = v64
							m.G0 = v12 + int32(32)
							return v75
						}
					}
				}
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v17
			v19 = int32(0)
			F_my_error(m, int32(1582), v19, v12)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				v75 = v19
				m.G0 = v12 + int32(32)
				return v75
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v17
		v19 = int32(0)
		F_my_error(m, int32(1582), v19, v12)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			v75 = v19
			m.G0 = v12 + int32(32)
			return v75
		}
	}
}
