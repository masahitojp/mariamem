package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11MHNSW_Share7releaseEbP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v39 int64
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	if l1 != 0 {
		v5 = l0 + int32(424)
		for {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v17 = int32(1)
			v21 = v16 & int32(2147483647)
			if v21 != v17 {
				v24 = v16 - v17
			} else {
				v24 = int32(0)
			}
			if v21 != int32(2147483647) {
				v28 = v24
			} else {
				v28 = int32(0)
			}
			v30 = base.AtomicRmwCmpxchg32(m, v5, int32(0), v16, v28)
			if v30 != v16 {
				continue
			} else {
				break
			}
			break
		}
		if v28 != 0 {
		} else {
			v32 = int32(0)
			if base.B2i32(v15 == v32)&base.B2i32(v32 <= v16) != 0 {
			} else {
				F___wasilibc_futex_wake_wasix(m, v5, v21)
				mBase = m.M
			}
		}
	} else {
	}
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27549872, 0, 8)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v42 = int32(base.Ui32(v40) >> (uint(int32(2)) % 32))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	v45 = int32(1)
	if base.Ui64(v39) < base.Ui64(base.I64_extend_i32_u(v42*v43*(v42+v45)<<(uint(v45)%32))) {
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
		m.T0[v53].(func(*base.Module, int32, int32))(m, l0, l2)
		mBase = m.M
		v55 = m.ExcPending
		if v55 != 0 {
			return
		} else {
			v56 = int32(1)
			v58 = base.AtomicRmwSub32(m, l0, int32(256), v56)
			if v58 == v56 {
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
				v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		v56 = int32(1)
		v58 = base.AtomicRmwSub32(m, l0, int32(256), v56)
		if v58 == v56 {
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
			v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				return
			} else {
				return
			}
		} else {
			return
		}
	}
}
