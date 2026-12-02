package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK12Type_handler20charset_for_protocolEPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(18519724)
}
func F__ZNK12Type_handler34make_num_distinct_aggregator_fieldEP11st_mem_rootPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34, v34__h uint64
	_, _ = v34, v34__h
	var v43 int64
	_ = v43
	var v64 int32
	_ = v64
	var v87 int32
	_ = v87
	v4 = m.G0
	v6 = F_alloc_root(m, l1, int32(144))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16 = int32(0)
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
			v22 = v20 & int32(1)
			if v22 != 0 {
				v23 = int32(8951523)
			} else {
				v23 = v16
			}
			v24 = int32(0)
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
			v30 = base.B2i32(base.Ui32(int32(30)) < base.Ui32(v28))
			if base.Ui32(int32(30)) < base.Ui32(v28) {
				v31 = int32(39)
			} else {
				v31 = v28
			}
			v32 = int32(0)
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
			v34, v34__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v32
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16038456)
			v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(52))), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 8))) = v43
			base.Simd_p_v128_store(m, v6, int32(40), v34, v34__h)
			base.Simd_p_v128_store(m, v6, int32(56), v34, v34__h)
			base.Simd_p_v128_store(m, v6, int32(72), v34, v34__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 103, 1))) = uint8(v32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 102, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 92, 4))) = v17
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 89, 1))) = uint8(v32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 88, 1))) = uint8(v24)
			base.Simd_p_v128_store(m, v6, int32(116), v34, v34__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 132, 4))) = v32
			v64 = base.B2i32(v23 == v32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = v64
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 4))) = v32
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 100, 2))) = uint16(v32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(8951523)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 139, 1))) = uint8(v33)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 138, 1))) = uint8(v32)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 136, 2))) = uint16(v31)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16037864)
			if v32|v33 != 0 {
				if v33 != 0 {
					v87 = v64 | int32(32)
				} else {
					v87 = v64
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = v87
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16045920)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 140, 1))) = uint8(v30)
		} else {
		}
		return v6
	}
}
