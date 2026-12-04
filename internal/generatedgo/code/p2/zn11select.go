package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11select_send9send_dataER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1212, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 56, 4)))
	m.T0[v7].(func(*base.Module, int32))(m, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = F__ZN8Protocol19send_result_set_rowEP4ListI4ItemE(m, v5, l1)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v12 != 0 {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 116, 4)))
				m.T0[v15].(func(*base.Module, int32))(m, v5)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					return int32(1)
				}
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v21 = int32(10080)
				base.Simd_p_fx439(m, v20, 0x1, 0x1)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 4)))
				v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v5)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					return v29
				}
			}
		}
	}
}
func F__ZN11select_unitC2EP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int64
	_ = v7
	var v30 int32
	_ = v30
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v55 int32
	_ = v55
	var v59, v59__h uint64
	_, _ = v59, v59__h
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v3)
	v7 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 8))) = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 159, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16843020)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = l0 + int32(52)
	v30 = l0 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 72, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 8))) = v7
	v35, v35__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v30, int32(80), v35, v35__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 104, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 96, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 113, 2))) = uint16(v3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 109, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4))) = int32(8642672)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8))) = int64(0)
	v52, v52__h = 0x0, 0x1ffffffff
	base.Simd_p_v128_store(m, l0, int32(28), v52, v52__h)
	v55 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 72, 4))) = v55
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 8))) = int64(0)
	v59, v59__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v30, int32(80), v59, v59__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 104, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 96, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 113, 2))) = uint16(v55)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 109, 2))) = uint16(v55)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4))) = int32(8642672)
	return l0
}
