package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9MHNSW_Trx7releaseEbP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	v4 = int32(1)
	v6 = base.AtomicRmwSub32(m, l0, int32(256), v4)
	if v6 != v4 {
		return
	} else {
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27547696, 0, 8)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
		v13 = int32(base.Ui32(v11) >> (uint(int32(2)) % 32))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
		v16 = int32(1)
		if base.Ui64(base.I64_extend_i32_u(v13*v14*(v13+v16)<<(uint(v16)%32))) <= base.Ui64(v10) {
			return
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
			m.T0[v25].(func(*base.Module, int32, int32))(m, l0, int32(0))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				return
			}
		}
	}
}
