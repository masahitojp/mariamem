package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v36 int64
	_ = v36
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v13 = int32(8)
	base.Simd_p_fx149(m, l2, v9)
	v20 = F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPP8sp_label(m, l0, l1, v9+v13, v9+int32(28))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		if v20 != 0 {
			v56 = int32(1)
			m.G0 = v9 + int32(32)
			return v56
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if v24 == int32(0) {
				v56 = int32(0)
				m.G0 = v9 + int32(32)
				return v56
			} else {
				v28 = int32(0)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
				v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
				v33 = int64(32)
				v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
				v45 = m.T0[v44].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v31), base.I32_wrap_i64(int64(base.Ui64(v31)>>(uint(v33)%64))), base.I32_wrap_i64(v36), base.I32_wrap_i64(int64(base.Ui64(v36)>>(uint(v33)%64))), v28)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					if v45 == int32(0) {
						v56 = v28
						m.G0 = v9 + int32(32)
						return v56
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v49
						F_my_error(m, int32(1310), int32(0), v9)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							v56 = int32(1)
							m.G0 = v9 + int32(32)
							return v56
						}
					}
				}
			}
		}
	}
}
