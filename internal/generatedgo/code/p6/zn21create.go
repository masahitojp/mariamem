package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN21Create_func_dimension12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int64
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v55 int64
	_ = v55
	var v60 int64
	_ = v60
	var v65 int32
	_ = v65
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(152))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			v19 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v19
			v21 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v21
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 1))) = uint8(v19)
			v25 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v18 + int32(88)
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v37 = v35 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v37)
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(18522012)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16363304)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v39)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 4))) = int32(18521900)
			v49, v49__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v18, int32(132), v49, v49__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 148, 2))) = uint16(v21)
			v55 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16467068)
			v60 = v55 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v60)>>(uint(int64(32))%64))) != 0 {
				v65 = int32(-1)
			} else {
				v65 = base.I32_wrap_i64(v60)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v65
		} else {
		}
		return v8
	}
}
func F__ZN21Create_func_json_type12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int64
	_ = v28
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50, v50__h uint64
	_, _ = v50, v50__h
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v5 + int32(1)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(256))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			v21 = F__ZN4ItemC2EP3THD(m, v11, l1)
			mBase = m.M
			v22 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v22
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v24
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v22)
			v28 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v21 + int32(88)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v40 = v38 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v40)
			v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v43 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 2))) = uint16(v43)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v42)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16734316)
			v50, v50__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v21, int32(132), v50, v50__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 2))) = uint16(v24)
		} else {
		}
		return v11
	}
}
func F__ZN21Create_func_to_base6412create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int64
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45, v45__h uint64
	_, _ = v45, v45__h
	v4, v4__h = 0x0, 0x0
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(176))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			v19 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v19
			v21 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v21
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 1))) = uint8(v19)
			v25 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v18 + int32(88)
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v37 = v35 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v37)
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v40 = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 4))) = v40
			v42 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 2))) = uint16(v42)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v39)
			v45, v45__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v18, int32(132), v45, v45__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 148, 2))) = uint16(v21)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 152, 4))) = v40
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16531476)
			base.Simd_p_v128_store(m, v18, int32(156), v4, v4__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 172, 2))) = uint16(v21)
		} else {
		}
		return v8
	}
}
