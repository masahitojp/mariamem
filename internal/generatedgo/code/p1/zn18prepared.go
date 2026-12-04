package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN18Prepared_statementC2EP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v43 int32
	_ = v43
	var v51 int64
	_ = v51
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int64
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	v3 = int32(0)
	v7 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(16828728)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16828700)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10208, 4)))
	v14 = v12 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10208, 4))) = v14
	v18 = l0 + int32(824)
	v22 = F__ZN9StatementC2EP3LEXP11st_mem_rootN11Query_arena10enum_stateEm(m, l0, v3, v18, v3, v14&int32(2147483647))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(16828728)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16828700)
		v30 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 216, 1))) = uint8(v30)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 208, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 196, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 184, 4))) = v30
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 180, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 220, 4))) = int32(16009828)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 192, 4))) = int32(16828600)
		v43 = v22 + int32(220)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4))) = l1 + int32(1752)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = l1 + int32(1728)
		v51 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 264, 8))) = v51
		v53, v53__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v22, int32(272), v53, v53__h)
		v56 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 804, 4))) = v56
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 288, 4))) = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 220, 4))) = int32(16765096)
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 180, 4)))
		v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1880, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 880, 8))) = v51
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 864, 8))) = v63
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 888, 1))) = uint8(v56)
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414852, 0, 4)))
		v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2288, 4)))
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2292, 4)))
		F__Z14init_sql_allocjP11st_mem_rootjjm(m, v70, v18, v71, v72, int32(65536))
		mBase = m.M
		v75 = m.ExcPending
		if v75 != 0 {
			v76 = int32(m.ExcTag)
			v77 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v80 = F__ZN9StatementD2Ev(m, v22)
			mBase = m.M
			v81 = m.ExcPending
			if v81 != 0 {
			} else {
				{
					m.ExcTag = uint32(v76)
					m.ExcVals[0] = uint64(v77)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v83 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 292, 1))) = uint8(v83)
			return v22
		}
	}
}
