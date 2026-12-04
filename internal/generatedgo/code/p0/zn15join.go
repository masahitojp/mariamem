package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15JOIN_CACHE_BKAH4initEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 672, 4)))
	if v9 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
		v12 = v10 & int32(4)
		v14 = int32(base.Ui32(v12) >> (uint(int32(2)) % 32))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 1))) = uint8(v14)
		if v12 != 0 {
			v18 = int32(0)
		} else {
			v18 = int32(14987)
		}
		v44 = v18
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4)))
		if v19 == int32(0) {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 1))))
			v26 = int32(base.Ui32(v22)>>(uint(int32(2))%32)) & int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 1))) = uint8(v26)
			v44 = int32(0)
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 557, 1))))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
			v33 = v31 & int32(4)
			v35 = int32(base.Ui32(v33) >> (uint(int32(2)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 1))) = uint8(v35)
			if v33 != 0 {
				v39 = int32(0)
			} else {
				v39 = int32(14987)
			}
			if v30 != 0 {
				v41 = v39
			} else {
				v41 = int32(0)
			}
			v44 = v41
		}
	}
	v45 = m.G1
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(372))), 0, 4)))
	v50 = F_thd_alloc(m, v48, int32(60))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v59 = m.ExcPending
		if v59 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v50 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = int32(0)
			return int32(1)
		} else {
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4))) = v68
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(16944516)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4))) = v67
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 648, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 44, 4))) = v66
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 36, 4))) = int32(14988)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4))) = v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 4))) = int32(14989)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 4))) = int32(14990)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4))) = int32(14986)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(16944932)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4))) = v73
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v50
			v88 = F__ZN17JOIN_CACHE_HASHED4initEb(m, l0, l1)
			mBase = m.M
			v89 = m.ExcPending
			if v89 != 0 {
				return int32(0)
			} else {
				return v88
			}
		}
	}
}
