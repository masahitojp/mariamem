package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10Gcalc_heap4Info20calc_intersection_xyEPdS1_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 float64
	_ = v4
	var v13 int32
	_ = v13
	var v14 float64
	_ = v14
	var v15 int32
	_ = v15
	var v16 float64
	_ = v16
	var v18 int32
	_ = v18
	var v19 float64
	_ = v19
	var v20 float64
	_ = v20
	var v21 float64
	_ = v21
	var v23 float64
	_ = v23
	var v25 float64
	_ = v25
	var v26 float64
	_ = v26
	var v29 int32
	_ = v29
	var v30 float64
	_ = v30
	var v31 float64
	_ = v31
	var v33 float64
	_ = v33
	var v34 float64
	_ = v34
	var v37 float64
	_ = v37
	var v45 float64
	_ = v45
	var v50 int32
	_ = v50
	var v51 float64
	_ = v51
	v4 = float64(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v14 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v16 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v19 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 8)))
	v20 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8)))
	v21 = base.F64_sub(v19, v20)
	v23 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 8)))
	v25 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8)))
	v26 = base.F64_sub(v25, v14)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v30 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 8)))
	v31 = base.F64_sub(v30, v16)
	v33 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 8)))
	v34 = base.F64_sub(v33, v23)
	v37 = base.F64_div(base.F64_sub(base.F64_mul(base.F64_sub(v14, v16), v21), base.F64_mul(base.F64_sub(v20, v23), v26)), base.F64_sub(base.F64_mul(v31, v21), base.F64_mul(v34, v26)))
	if base.F64_lt(v37, v4) != 0 {
		v45 = v4
	} else {
		if base.F64_gt(v37, float64(1)) == int32(0) {
			v45 = v37
		} else {
			v45 = float64(1)
		}
	}
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = base.F64_add(base.F64_mul(v31, v45), v16)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v51 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = base.F64_add(base.F64_mul(v34, v45), v51)
	return
}
func F__ZNK10Ge_creator6symbolEb(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	if l1 != 0 {
		v5 = int32(8802247)
	} else {
		v5 = int32(8802207)
	}
	return v5
}
func F__ZNK10Gt_creator6createEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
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
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v102, v102__h uint64
	_, _ = v102, v102__h
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(440))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v8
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = int32(2)
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v24
			v26 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v26)
			v28 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16360184)
			v37 = v21 + int32(88)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v37
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v41 = v39 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v41)
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18519836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16361128)
			v51 = v44 | v43
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v51)
			v53 = int64(80)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 200, 8))) = v53
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 4))) = v21 + int32(210)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4))) = v24
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 1))) = uint8(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4))) = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4))) = int32(18767492)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4))) = v21 + int32(92)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4))) = v37
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 208, 2))) = uint16(v24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 300, 8))) = v53
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 309, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4))) = v21 + int32(310)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 4))) = v24
			v85 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
			v87 = v85 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v87)>>(uint(int64(32))%64))) != 0 {
				v92 = int32(-1)
			} else {
				v92 = base.I32_wrap_i64(v87)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v92
			v94 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 308, 1))) = uint8(v94)
			v96 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 4))) = v96
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 296, 4))) = v94
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 412, 2))) = uint16(v94)
			v102, v102__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v21, int32(396), v102, v102__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 416, 4))) = v96
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 436, 2))) = uint16(v94)
			base.Simd_p_v128_store(m, v21, int32(420), v7, v7__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(16231224)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16230312)
		} else {
		}
		return v11
	}
}
func F__ZNK10Gt_creator6symbolEb(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	if l1 != 0 {
		v5 = int32(8802210)
	} else {
		v5 = int32(8801098)
	}
	return v5
}
func F__ZNK10Le_creator6symbolEb(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	if l1 != 0 {
		v5 = int32(8801098)
	} else {
		v5 = int32(8802210)
	}
	return v5
}
func F__ZNK10Ne_creator6createEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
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
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v102, v102__h uint64
	_, _ = v102, v102__h
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(440))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v8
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = int32(2)
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v24
			v26 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v26)
			v28 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16360184)
			v37 = v21 + int32(88)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v37
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v41 = v39 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v41)
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18519836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16361128)
			v51 = v44 | v43
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v51)
			v53 = int64(80)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 200, 8))) = v53
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 4))) = v21 + int32(210)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4))) = v24
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 1))) = uint8(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4))) = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4))) = int32(18767492)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4))) = v21 + int32(92)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4))) = v37
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 208, 2))) = uint16(v24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 300, 8))) = v53
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 309, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4))) = v21 + int32(310)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 4))) = v24
			v85 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
			v87 = v85 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v87)>>(uint(int64(32))%64))) != 0 {
				v92 = int32(-1)
			} else {
				v92 = base.I32_wrap_i64(v87)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v92
			v94 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 308, 1))) = uint8(v94)
			v96 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 4))) = v96
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 296, 4))) = v94
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 412, 2))) = uint16(v94)
			v102, v102__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v21, int32(396), v102, v102__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 416, 4))) = v96
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 436, 2))) = uint16(v94)
			base.Simd_p_v128_store(m, v21, int32(420), v7, v7__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(16758596)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16757684)
		} else {
		}
		return v11
	}
}
func F__ZNK10StringPack6unpackEPhPKhS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	if l4 != 0 {
		v10 = int32(768)
		v18 = int32(base.Ui32(l4)>>(uint(int32(4))%32))&v10 | l4&int32(255) ^ v10
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v18 = v17
	}
	if base.Ui32(int32(256)) <= base.Ui32(v18) {
		v22 = l2 + int32(2)
		if base.Ui32(l3) < base.Ui32(v22) {
			return int32(0)
		} else {
			v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
			v33 = v22
			v34 = v26
			v35 = int32(0)
			v36 = v34 + v33
			if base.Ui32(l3) < base.Ui32(v36) {
				v52 = v35
				return v52
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if base.Ui32(v38) < base.Ui32(v34) {
					v52 = v35
					return v52
				} else {
					if v34 != 0 {
						base.MemoryCopy(m, l1, v33, v34)
					} else {
					}
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 100, 1))))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 52, 4)))
					m.T0[v47].(func(*base.Module, int32, int32, int32, int32))(m, v41, l1+v34, v43-v34, v45)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						v52 = v36
						return v52
					}
				}
			}
		}
	} else {
		v28 = l2 + int32(1)
		if base.Ui32(l3) < base.Ui32(v28) {
			return int32(0)
		} else {
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
			v33 = v28
			v34 = v32
			v35 = int32(0)
			v36 = v34 + v33
			if base.Ui32(l3) < base.Ui32(v36) {
				v52 = v35
				return v52
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if base.Ui32(v38) < base.Ui32(v34) {
					v52 = v35
					return v52
				} else {
					if v34 != 0 {
						base.MemoryCopy(m, l1, v33, v34)
					} else {
					}
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 100, 1))))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 52, 4)))
					m.T0[v47].(func(*base.Module, int32, int32, int32, int32))(m, v41, l1+v34, v43-v34, v45)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						v52 = v36
						return v52
					}
				}
			}
		}
	}
}
func F__ZNK10Sys_var_tz16global_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(27400680))), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
		return v14
	}
}
func F__ZNK10dict_sys_t10find_tableERKN3st_4spanIKcEE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int64
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v41 int64
	_ = v41
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v64 int64
	_ = v64
	var v65 int64
	_ = v65
	var v69 int32
	_ = v69
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v74 int64
	_ = v74
	var v79 int64
	_ = v79
	var v86 int64
	_ = v86
	var v87 int64
	_ = v87
	var v92 int64
	_ = v92
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v105 int64
	_ = v105
	var v112 int64
	_ = v112
	var v113 int64
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v250 int64
	_ = v250
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v325 int64
	_ = v325
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v337 int64
	_ = v337
	var v338 int32
	_ = v338
	var v340 int64
	_ = v340
	var v347 int64
	_ = v347
	var v350 int64
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int64
	_ = v358
	var v364 int32
	_ = v364
	var v367 int64
	_ = v367
	var v370 int64
	_ = v370
	var v371 int64
	_ = v371
	var v375 int32
	_ = v375
	var v377 int64
	_ = v377
	var v378 int64
	_ = v378
	var v380 int64
	_ = v380
	var v385 int64
	_ = v385
	var v392 int64
	_ = v392
	var v393 int64
	_ = v393
	var v398 int64
	_ = v398
	var v405 int64
	_ = v405
	var v406 int64
	_ = v406
	var v411 int64
	_ = v411
	var v418 int64
	_ = v418
	var v419 int64
	_ = v419
	var v421 int32
	_ = v421
	var v426 int64
	_ = v426
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v474 int32
	_ = v474
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	goto L1
L1:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = base.I64_extend_i32_u(int32(-1))
	v15 = v7 + v8
	v19 = (v7 + int32(15)) & int32(-16)
	if base.Ui32(v15) < base.Ui32(v19) {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739684, 0, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739680, 0, 4)))
	v439 = base.I32_rem_u_s(base.I32_wrap_i64(v426)^int32(-1), v438)
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+v439<<(uint(int32(2))%32))), 0, 4)))
	if v443 != 0 {
		goto L48
	} else {
		goto L49
	}
L4:
	;
	goto L2
L5:
	;
	v123 = v15 - v119
	if int32(16) <= v123 {
		goto L23
	} else {
		goto L24
	}
L6:
	;
	v119 = v7
	v120 = v14
	goto L5
L7:
	;
	goto L8
L8:
	;
	if v7 == v19 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v119 = v7
	v120 = v14
	goto L5
L10:
	;
	goto L11
L11:
	;
	v22 = int32(0)
	v25 = (v22 - v7) & int32(3)
	if v25 == v22 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v7-v19) {
		v119 = v19
		v120 = v52
		goto L5
	} else {
		goto L19
	}
L13:
	;
	v49 = v7
	v52 = v14
	goto L12
L14:
	;
	goto L15
L15:
	;
	v28 = v7
	v31 = v14
	v32 = v25
	goto L16
L16:
	;
	v34 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	v41 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v34^v31&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v44 = v41 ^ int64(base.Ui64(v31)>>(uint(int64(8))%64))
	v45 = int32(1)
	v46 = v28 + v45
	v48 = v32 - v45
	if v48 != 0 {
		v28 = v46
		v31 = v44
		v32 = v48
		goto L16
	} else {
		goto L18
	}
L17:
	;
	v49 = v46
	v52 = v44
	goto L12
L18:
	;
	goto L17
L19:
	;
	v58 = v49
	v61 = v52
	goto L20
L20:
	;
	v64 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	v65 = int64(255)
	v69 = int32(2)
	v71 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v64^v61&v65)<<(uint(v69)%32))), 16320896, 4))))
	v72 = int64(8)
	v74 = v71 ^ int64(base.Ui64(v61)>>(uint(v72)%64))
	v79 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(1))), 0, 1))))
	v86 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v79^v74&v65)<<(uint(v69)%32))), 16320896, 4))))
	v87 = int64(base.Ui64(v74)>>(uint(v72)%64)) ^ v86
	v92 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v69)), 0, 1))))
	v99 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v92^v87&v65)<<(uint(v69)%32))), 16320896, 4))))
	v100 = int64(base.Ui64(v87)>>(uint(v72)%64)) ^ v99
	v105 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(3))), 0, 1))))
	v112 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v105^v100&v65)<<(uint(v69)%32))), 16320896, 4))))
	v113 = int64(base.Ui64(v100)>>(uint(v72)%64)) ^ v112
	v115 = v58 + int32(4)
	if v115 != v19 {
		v58 = v115
		v61 = v113
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v119 = v19
	v120 = v113
	goto L5
L22:
	;
	goto L21
L23:
	;
	v128 = base.I32_wrap_i64(v120)
	v130 = v119
	v132 = v15 - v119
	goto L26
L24:
	;
	v249 = v119
	v250 = v120
	v251 = v123
	goto L25
L25:
	;
	if int32(8) <= v251 {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(12))), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(8))), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(4))), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v144 = v143 ^ v128
	v145 = int32(6)
	v147 = int32(1020)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v144)>>(uint(v145)%32))&v147)), 16322944, 4)))
	v150 = int32(255)
	v152 = int32(2)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144&v150<<(uint(v152)%32))), 16321920, 4)))
	v156 = int32(14)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v144)>>(uint(v156)%32))&v147)), 16323968, 4)))
	v162 = int32(22)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v144)>>(uint(v162)%32))&v147)), 16320896, 4)))
	v168 = v142 ^ (v149 ^ v154 ^ v160 ^ v166)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v168)>>(uint(v145)%32))&v147)), 16322944, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168&v150<<(uint(v152)%32))), 16321920, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v168)>>(uint(v156)%32))&v147)), 16323968, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v168)>>(uint(v162)%32))&v147)), 16320896, 4)))
	v192 = v139 ^ (v173 ^ v178 ^ v184 ^ v190)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v192)>>(uint(v145)%32))&v147)), 16322944, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192&v150<<(uint(v152)%32))), 16321920, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v192)>>(uint(v156)%32))&v147)), 16323968, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v192)>>(uint(v162)%32))&v147)), 16320896, 4)))
	v216 = v136 ^ (v197 ^ v202 ^ v208 ^ v214)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v216)>>(uint(v145)%32))&v147)), 16322944, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216&v150<<(uint(v152)%32))), 16321920, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v216)>>(uint(v156)%32))&v147)), 16323968, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v216)>>(uint(v162)%32))&v147)), 16320896, 4)))
	v239 = v221 ^ v226 ^ v232 ^ v238
	v240 = int32(16)
	v241 = v130 + v240
	v243 = v132 - v240
	if int32(15) < v243 {
		v128 = v239
		v130 = v241
		v132 = v243
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v249 = v241
	v250 = base.I64_extend_i32_u(v239)
	v251 = v243
	goto L25
L28:
	;
	goto L27
L29:
	;
	v257 = base.I32_wrap_i64(v250)
	v259 = v249
	v261 = v15 - v249
	goto L32
L30:
	;
	v324 = v249
	v325 = v250
	goto L31
L31:
	;
	if v324 == v15 {
		v426 = v325
		goto L35
	} else {
		goto L36
	}
L32:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(4))), 0, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
	v267 = v266 ^ v257
	v268 = int32(6)
	v270 = int32(1020)
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v267)>>(uint(v268)%32))&v270)), 16322944, 4)))
	v273 = int32(255)
	v275 = int32(2)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267&v273<<(uint(v275)%32))), 16321920, 4)))
	v279 = int32(14)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v267)>>(uint(v279)%32))&v270)), 16323968, 4)))
	v285 = int32(22)
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v267)>>(uint(v285)%32))&v270)), 16320896, 4)))
	v291 = v265 ^ (v272 ^ v277 ^ v283 ^ v289)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v291)>>(uint(v268)%32))&v270)), 16322944, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291&v273<<(uint(v275)%32))), 16321920, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v291)>>(uint(v279)%32))&v270)), 16323968, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v291)>>(uint(v285)%32))&v270)), 16320896, 4)))
	v314 = v296 ^ v301 ^ v307 ^ v313
	v315 = int32(8)
	v316 = v259 + v315
	v318 = v261 - v315
	if int32(7) < v318 {
		v257 = v314
		v259 = v316
		v261 = v318
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v324 = v316
	v325 = base.I64_extend_i32_u(v314)
	goto L31
L34:
	;
	goto L33
L35:
	;
	goto L4
L36:
	;
	v331 = (v15 - v324) & int32(3)
	if v331 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v324-v15) {
		v426 = v358
		goto L35
	} else {
		goto L44
	}
L38:
	;
	v355 = v324
	v358 = v325
	goto L37
L39:
	;
	goto L40
L40:
	;
	v334 = v324
	v337 = v325
	v338 = v331
	goto L41
L41:
	;
	v340 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 1))))
	v347 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v340^v337&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v350 = v347 ^ int64(base.Ui64(v337)>>(uint(int64(8))%64))
	v351 = int32(1)
	v352 = v334 + v351
	v354 = v338 - v351
	if v354 != 0 {
		v334 = v352
		v337 = v350
		v338 = v354
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v355 = v352
	v358 = v350
	goto L37
L43:
	;
	goto L42
L44:
	;
	v364 = v355
	v367 = v358
	goto L45
L45:
	;
	v370 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))))
	v371 = int64(255)
	v375 = int32(2)
	v377 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v370^v367&v371)<<(uint(v375)%32))), 16320896, 4))))
	v378 = int64(8)
	v380 = v377 ^ int64(base.Ui64(v367)>>(uint(v378)%64))
	v385 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+int32(1))), 0, 1))))
	v392 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v385^v380&v371)<<(uint(v375)%32))), 16320896, 4))))
	v393 = int64(base.Ui64(v380)>>(uint(v378)%64)) ^ v392
	v398 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+v375)), 0, 1))))
	v405 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v398^v393&v371)<<(uint(v375)%32))), 16320896, 4))))
	v406 = int64(base.Ui64(v393)>>(uint(v378)%64)) ^ v405
	v411 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+int32(3))), 0, 1))))
	v418 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v411^v406&v371)<<(uint(v375)%32))), 16320896, 4))))
	v419 = int64(base.Ui64(v406)>>(uint(v378)%64)) ^ v418
	v421 = v364 + int32(4)
	if v421 != v15 {
		v364 = v421
		v367 = v419
		goto L45
	} else {
		goto L47
	}
L46:
	;
	v426 = v419
	goto L35
L47:
	;
	goto L46
L48:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v448 = v443
	goto L51
L49:
	;
	goto L50
L50:
	;
	return int32(0)
L51:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+int32(12))), 0, 4)))
	v453 = F_strlen(m, v452)
	mBase = m.M
	if v453 != v444 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	goto L50
L53:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 16, 4)))
	if v483 != 0 {
		v448 = v483
		goto L51
	} else {
		goto L65
	}
L54:
	;
	v455 = int32(0)
	if v444 == v455 {
		v479 = v455
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v479 != 0 {
		goto L53
	} else {
		goto L64
	}
L56:
	;
	goto L55
L57:
	;
	v460 = v452
	v461 = v445
	v462 = v444
	goto L58
L58:
	;
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 1))))
	v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))))
	if v466 == v467 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v479 = v466 - v467
	goto L56
L60:
	;
	v469 = int32(1)
	v474 = v462 - v469
	if v474 != 0 {
		v460 = v460 + v469
		v461 = v461 + v469
		v462 = v474
		goto L58
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	goto L59
L63:
	;
	v479 = v455
	goto L56
L64:
	;
	return v448
L65:
	;
	goto L52
}
func F__ZNK10my_decimal9to_binaryEPhitj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v391 int32
	_ = v391
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v551 int32
	_ = v551
	var v557 int32
	_ = v557
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v597 int32
	_ = v597
	var v602 int32
	_ = v602
	var v607 int32
	_ = v607
	var v622 int32
	_ = v622
	var v633 int32
	_ = v633
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v644 int32
	_ = v644
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v669 int32
	_ = v669
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v690 int32
	_ = v690
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v751 int32
	_ = v751
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v766 int32
	_ = v766
	var v771 int32
	_ = v771
	var v776 int32
	_ = v776
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v828 int32
	_ = v828
	var v830 int32
	_ = v830
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v882 int32
	_ = v882
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v896 int32
	_ = v896
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v920 int32
	_ = v920
	var v924 int32
	_ = v924
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	var v958 int32
	_ = v958
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v963 int32
	_ = v963
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v1004 int32
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1009 int32
	_ = v1009
	var v1012 int32
	_ = v1012
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1042 int32
	_ = v1042
	var v1047 int32
	_ = v1047
	var v1052 int32
	_ = v1052
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1111 int32
	_ = v1111
	var v1114 int32
	_ = v1114
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1127 int32
	_ = v1127
	var v1128 int32
	_ = v1128
	var v1131 int32
	_ = v1131
	var v1134 int32
	_ = v1134
	var v1141 int32
	_ = v1141
	var v1144 int32
	_ = v1144
	var v1147 int32
	_ = v1147
	var v1150 int32
	_ = v1150
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1157 int32
	_ = v1157
	var v1160 int32
	_ = v1160
	var v1162 int32
	_ = v1162
	var v1166 int32
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1180 int32
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1188 int32
	_ = v1188
	var v1189 int32
	_ = v1189
	var v1191 int32
	_ = v1191
	var v1194 int32
	_ = v1194
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1199 int32
	_ = v1199
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1219 int32
	_ = v1219
	var v1233 int32
	_ = v1233
	var v1235 int32
	_ = v1235
	var v1240 int32
	_ = v1240
	var v1247 int32
	_ = v1247
	var v1249 int32
	_ = v1249
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1261 int32
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1271 int32
	_ = v1271
	var v1274 int32
	_ = v1274
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1282, v1282__h uint64
	_, _ = v1282, v1282__h
	var v1285 int32
	_ = v1285
	var v1287 int32
	_ = v1287
	var v1290 int32
	_ = v1290
	var v1313 int32
	_ = v1313
	var v1314, v1314__h uint64
	_, _ = v1314, v1314__h
	var v1315, v1315__h uint64
	_, _ = v1315, v1315__h
	var v1318 int32
	_ = v1318
	var v1323, v1323__h uint64
	_, _ = v1323, v1323__h
	var v1326 int32
	_ = v1326
	var v1330 int32
	_ = v1330
	var v1332 int32
	_ = v1332
	var v1355, v1355__h uint64
	_, _ = v1355, v1355__h
	var v1363 int32
	_ = v1363
	var v1367 int32
	_ = v1367
	var v1370 int32
	_ = v1370
	var v1397 int32
	_ = v1397
	var v1400 int32
	_ = v1400
	var v1427 int32
	_ = v1427
	var v1428 int32
	_ = v1428
	var v1429 int32
	_ = v1429
	var v1435 int32
	_ = v1435
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1444 int32
	_ = v1444
	var v1446 int32
	_ = v1446
	var v1449 int32
	_ = v1449
	var v1479 int32
	_ = v1479
	var v1480 int32
	_ = v1480
	var v1483 int32
	_ = v1483
	var v1487 int32
	_ = v1487
	var v1491 int32
	_ = v1491
	var v1515 int32
	_ = v1515
	var v1520 int32
	_ = v1520
	var v1528 int32
	_ = v1528
	var v1553 int32
	_ = v1553
	var v1554 int32
	_ = v1554
	var v1555 int32
	_ = v1555
	var v1562 int32
	_ = v1562
	var v1563 int32
	_ = v1563
	var v1564 int32
	_ = v1564
	var v1572 int32
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1583 int32
	_ = v1583
	var v1598 int32
	_ = v1598
	var v1627 int32
	_ = v1627
	var v1633 int32
	_ = v1633
	var v1635 int32
	_ = v1635
	var v1639 int32
	_ = v1639
	var v1641 int32
	_ = v1641
	var v1643 int32
	_ = v1643
	var v1656 int32
	_ = v1656
	var v1660, v1660__h uint64
	_, _ = v1660, v1660__h
	var v1664 int32
	_ = v1664
	var v1665 int32
	_ = v1665
	var v1691 int32
	_ = v1691
	var v1694 int32
	_ = v1694
	var v1697 int32
	_ = v1697
	var v1699 int32
	_ = v1699
	var v1715 int32
	_ = v1715
	var v1731 int32
	_ = v1731
	var v1734 int32
	_ = v1734
	var v1761 int32
	_ = v1761
	var v1764 int32
	_ = v1764
	var v1767 int32
	_ = v1767
	var v1799 int32
	_ = v1799
	var v1801 int32
	_ = v1801
	var v1803 int32
	_ = v1803
	var v1807 int32
	_ = v1807
	var v1810 int32
	_ = v1810
	v6 = int32(0)
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	base.Simd_p_fx431(m, l0, v15)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v13 + int32(-36)
	v35 = v13 + int32(-56)
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 2))))
	if v36 == v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v189 = v182 & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v189
	if base.Ui32(l3) < base.Ui32(v189) {
		goto L23
	} else {
		goto L24
	}
L2:
	;
	v182 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v45 = base.I32_rem_u_s((v36-int32(1))&int32(65535), int32(9))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
	v48 = int32(0)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	if v48 < v49 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v52 = int32(8)
	goto L7
L6:
	;
	v52 = v48
	goto L7
L7:
	;
	v54 = int32(9)
	v55 = base.I32_div_s(v52+v49, v54)
	v56 = int32(2)
	v62 = base.I32_div_u_s(v36+int32(8), v54)
	v65 = v46 + v55<<(uint(v56)%32) + v62<<(uint(v56)%32)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65-int32(4))), 0, 4)))
	if v68 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v73 = v45 ^ int32(-1) + v36
	v75 = v73 & int32(65535)
	if v75 == int32(0) {
		v182 = v73
		goto L1
	} else {
		goto L11
	}
L9:
	;
	v138 = v36
	v139 = v45
	v140 = v68
	goto L10
L10:
	;
	v145 = int32(9) - v139
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
	v151 = base.I32_rem_s(v140, v150)
	if v151 != 0 {
		v182 = v138
		goto L1
	} else {
		goto L19
	}
L11:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65-int32(8))), 0, 4)))
	if v80 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v83 = int32(2)
	v91 = v55<<(uint(v83)%32) + v62<<(uint(v83)%32) + v46 - int32(12)
	v98 = v75
	goto L15
L13:
	;
	v120 = v73
	v122 = v80
	goto L14
L14:
	;
	v131 = base.I32_rem_u_s((v120-int32(1))&int32(65535), int32(9))
	v138 = v120
	v139 = v131
	v140 = v122
	goto L10
L15:
	;
	v104 = v98 - int32(9)
	v106 = v104 & int32(65535)
	if v106 == int32(0) {
		v182 = v104
		goto L1
	} else {
		goto L17
	}
L16:
	;
	v120 = v104
	v122 = v109
	goto L14
L17:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	if v109 == int32(0) {
		v91 = v91 - int32(4)
		v98 = v106
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v152 = v145
	v158 = v138
	goto L20
L20:
	;
	v164 = int32(1)
	v165 = v158 - v164
	v167 = v152 + v164
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
	v173 = base.I32_rem_s(v140, v172)
	if v173 == int32(0) {
		v152 = v167
		v158 = v165
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v182 = v165
	goto L1
L22:
	;
	goto L21
L23:
	;
	v194 = v13 + int32(-56)
	if int32(0) < l3 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v828 = int32(0)
	goto L25
L25:
	;
	v830 = v13 + int32(-56)
	v859 = m.G0
	v861 = v859 - int32(16)
	v864 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 12, 1))))
	if v864 != 0 {
		goto L167
	} else {
		goto L168
	}
L26:
	;
	v828 = int32(1)
	goto L25
L27:
	;
	v214 = base.I32_div_u_s(l3+int32(8), int32(9))
	v221 = v214
	goto L29
L28:
	;
	v215 = int32(0)
	v219 = base.I32_div_u_s(v215-l3, int32(9))
	v221 = v215 - v219
	goto L29
L29:
	;
	v223 = int32(0)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	if v223 < v224 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v227 = int32(8)
	goto L32
L31:
	;
	v227 = v223
	goto L32
L32:
	;
	v230 = base.I32_div_s(v227+v224, int32(9))
	v232 = int32(0)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
	if v232 < v233 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v236 = int32(8)
	goto L35
L34:
	;
	v236 = v232
	goto L35
L35:
	;
	v239 = base.I32_div_s(v236+v233, int32(9))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 8, 4)))
	switch int32(2) {
	case 0:
		goto L37
	default:
		v251 = int32(5)
		goto L36
	case 3:
		goto L39
	case 4:
		goto L38
	}
L36:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 16, 4)))
	v253 = v221 + v230
	if v240 < v253 {
		goto L46
	} else {
		goto L47
	}
L37:
	;
	v251 = int32(10)
	goto L36
L38:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 12, 1))))
	if v248 != 0 {
		goto L43
	} else {
		goto L44
	}
L39:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 12, 1))))
	if v244 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v245 = int32(10)
	goto L42
L41:
	;
	v245 = int32(0)
	goto L42
L42:
	;
	v251 = v245
	goto L36
L43:
	;
	v249 = int32(0)
	goto L45
L44:
	;
	v249 = int32(10)
	goto L45
L45:
	;
	v251 = v249
	goto L36
L46:
	;
	v256 = v240 - v230
	v259 = v256 * int32(9)
	v260 = v256
	goto L48
L47:
	;
	v259 = l3
	v260 = v221
	goto L48
L48:
	;
	if v259+v224 < int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v265 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = v265
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 12, 1))) = uint8(v265)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 8))) = int64(1)
	goto L26
L50:
	;
	goto L51
L51:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 16, 4)))
	if v194 != v194 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	if v260 < v239 {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	v340 = v252
	v341 = v272
	goto L54
L54:
	;
	if v239 < v260 {
		goto L70
	} else {
		goto L71
	}
L55:
	;
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 12, 1))) = uint8(v328)
	if v230 < v240 {
		goto L65
	} else {
		goto L66
	}
L56:
	;
	v275 = v239
	goto L58
L57:
	;
	v275 = v260
	goto L58
L58:
	;
	v278 = (v230 + v275) << (uint(int32(2)) % 32)
	if v278 <= int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v318 = v252
	v319 = v252
	goto L55
L60:
	;
	goto L61
L61:
	;
	v281 = int32(2)
	v294 = v230<<(uint(v281)%32) + v275<<(uint(v281)%32) + v252 - int32(4)
	v295 = v272 + v278
	goto L62
L62:
	;
	v305 = int32(4)
	v306 = v295 - v305
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4))) = v307
	if base.Ui32(v272) < base.Ui32(v306) {
		v294 = v294 - v305
		v295 = v306
		goto L62
	} else {
		goto L64
	}
L63:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 16, 4)))
	v318 = v312
	v319 = v312
	goto L55
L64:
	;
	goto L63
L65:
	;
	v331 = v230
	goto L67
L66:
	;
	v331 = v240
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = v331 * int32(9)
	v340 = v318
	v341 = v319
	goto L54
L68:
	;
	goto L26
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4))) = v782
	goto L68
L70:
	;
	if v240 < v253 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L72
L72:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
	if v367 <= v259 {
		v782 = v259
		goto L69
	} else {
		goto L77
	}
L73:
	;
	v352 = v240
	goto L75
L74:
	;
	v352 = v253
	goto L75
L75:
	;
	v356 = (v352 - (v230 + v239)) << (uint(int32(2)) % 32)
	if v356 == int32(0) {
		v782 = v259
		goto L69
	} else {
		goto L76
	}
L76:
	;
	v359 = int32(2)
	base.MemoryFill(m, v340+v230<<(uint(v359)%32)+v239<<(uint(v359)%32), int32(0), v356)
	v782 = v259
	goto L69
L77:
	;
	v369 = v260 + v230
	v373 = v369<<(uint(int32(2))%32) - int32(4)
	v374 = v340 + v373
	v376 = v260 * int32(9)
	if v376 == v259 {
		goto L81
	} else {
		goto L82
	}
L78:
	;
	if v539 <= int32(999999999) {
		goto L109
	} else {
		goto L110
	}
L79:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4))) = v529 + int32(1)
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	v538 = v374
	v539 = v533
	goto L78
L80:
	;
	if int32(0) < v369 {
		goto L79
	} else {
		goto L107
	}
L81:
	;
	v378 = v373 + v341
	switch v251 {
	case 0:
		goto L88
	default:
		goto L86
	case 5:
		goto L87
	}
L82:
	;
	goto L83
L83:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	v459 = int32(2)
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376<<(uint(v459)%32)+(v259^int32(-1))<<(uint(v459)%32)+int32(16035024))), 0, 4)))
	v469 = base.I32_div_s(v458, v468)
	v470 = int32(10)
	v471 = base.I32_div_s(v469, v470)
	v474 = v469 - v471*v470
	if v251 < v474 {
		goto L101
	} else {
		goto L102
	}
L84:
	;
	v451 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4))) = v451
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 12, 1))) = uint8(v451)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 8))) = int64(1)
	goto L26
L85:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	v538 = v374
	v539 = v450
	goto L78
L86:
	;
	if v369 == int32(0) {
		goto L84
	} else {
		goto L99
	}
L87:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 4, 4)))
	if int32(599999999) < v404 {
		goto L80
	} else {
		goto L94
	}
L88:
	;
	v379 = v239 - v260
	if v379 <= int32(0) {
		goto L86
	} else {
		goto L89
	}
L89:
	;
	v391 = v378 + v379<<(uint(int32(2))%32)
	goto L90
L90:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 4)))
	if v400 != 0 {
		goto L80
	} else {
		goto L92
	}
L91:
	;
	goto L86
L92:
	;
	v402 = v391 - int32(4)
	if base.Ui32(v378) < base.Ui32(v402) {
		v391 = v402
		goto L90
	} else {
		goto L93
	}
L93:
	;
	goto L91
L94:
	;
	if v404 < int32(500000000) {
		goto L86
	} else {
		goto L95
	}
L95:
	;
	goto L80
L99:
	;
	goto L85
L100:
	;
	v490 = (v488 - v474) * v468
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4))) = v490
	v538 = v374
	v539 = v490
	goto L78
L101:
	;
	v488 = v469 + int32(10)
	goto L100
L102:
	;
	if v251 != int32(5) {
		v488 = v469
		goto L100
	} else {
		goto L103
	}
L103:
	;
	if v474 != int32(5) {
		v488 = v469
		goto L100
	} else {
		goto L104
	}
L104:
	;
	goto L101
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 4, 4))) = int32(1000000000)
	v512 = v374 + int32(4)
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4)))
	v538 = v512
	v539 = v513
	goto L78
L108:
	;
	if v239 <= v719 {
		goto L150
	} else {
		goto L151
	}
L109:
	;
	v551 = int32(2)
	v557 = int32(8)
	v563 = int32(-5) - v538
	v567 = v538
	v568 = v538 + v369<<(uint(v551)%32) - v230<<(uint(v551)%32) + v557
	v569 = v538 + v557
	goto L112
L110:
	;
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 0, 4))) = v539 - int32(1000000000)
	v622 = v538 - int32(4)
	goto L125
L112:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 0, 4)))
	if v578 != 0 {
		v714 = v259
		v716 = v567
		v719 = v260
		v720 = v230
		goto L108
	} else {
		goto L114
	}
L113:
	;
	v589 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 12, 1))) = uint8(v589)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = int32(1)
	if v589 < v259 {
		goto L116
	} else {
		goto L117
	}
L114:
	;
	v579 = int32(4)
	v580 = v563 + v579
	v582 = v569 - v579
	v584 = v568 - v579
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 16, 4)))
	if v567 != v585 {
		v563 = v580
		v567 = v567 - v579
		v568 = v584
		v569 = v582
		goto L112
	} else {
		goto L115
	}
L115:
	;
	goto L113
L116:
	;
	v597 = v259
	goto L118
L117:
	;
	v597 = v589
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4))) = v597
	if v260 < int32(0) {
		goto L68
	} else {
		goto L119
	}
L119:
	;
	if base.Ui32(v582) < base.Ui32(v584) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v602 = v584
	goto L122
L121:
	;
	v602 = v582
	goto L122
L122:
	;
	v607 = (v602+v580)&int32(-4) + int32(4)
	if v607 == int32(0) {
		goto L68
	} else {
		goto L123
	}
L123:
	;
	base.MemoryFill(m, v585, int32(0), v607)
	goto L26
L124:
	;
	v650 = v260 - int32(1)
	v651 = base.B2i32(v369 < v240)
	if v369 < v240 {
		goto L132
	} else {
		goto L133
	}
L125:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 16, 4)))
	if base.Ui32(v622) < base.Ui32(v633) {
		goto L124
	} else {
		goto L127
	}
L126:
	;
	v714 = v259
	v716 = v644 + int32(4)
	v719 = v260
	v720 = v230
	goto L108
L127:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4)))
	v639 = base.B2i32(v637 < int32(999999999))
	if v637 < int32(999999999) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v640 = int32(1)
	goto L130
L129:
	;
	v640 = int32(-999999999)
	goto L130
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4))) = v640 + v637
	v644 = v622 - int32(4)
	if v639 == int32(0) {
		v622 = v644
		goto L125
	} else {
		goto L131
	}
L131:
	;
	goto L126
L132:
	;
	v652 = v260
	goto L134
L133:
	;
	v652 = v650
	goto L134
L134:
	;
	v653 = int32(0)
	if v653 < v652 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v656 = v652
	goto L137
L136:
	;
	v656 = v653
	goto L137
L137:
	;
	v657 = v230 + v656
	v660 = v633 + v657<<(uint(int32(2))%32)
	if int32(0) < v657 {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v669 = v660
	goto L141
L139:
	;
	v690 = v660
	goto L140
L140:
	;
	if v369 < v240 {
		goto L144
	} else {
		goto L145
	}
L141:
	;
	v681 = v669 - int32(4)
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 4))) = v682
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 16, 4)))
	if base.Ui32(v684) < base.Ui32(v681) {
		v669 = v681
		goto L141
	} else {
		goto L143
	}
L142:
	;
	v690 = v681
	goto L140
L143:
	;
	goto L142
L144:
	;
	v701 = v259
	goto L146
L145:
	;
	v701 = v650 * int32(9)
	goto L146
L146:
	;
	goto L147
L147:
	;
	goto L149
L149:
	;
	v704 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4))) = v704
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = v706 + v704
	v714 = v701
	v716 = v690
	v719 = v652
	v720 = v230 + v704
	goto L108
L150:
	;
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	v763 = base.I32_rem_s(v761, int32(9))
	if v763 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L151:
	;
	if v714|v720 != 0 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v731 = v719 + v720
	goto L154
L153:
	;
	v731 = int32(1)
	goto L154
L154:
	;
	if v240 <= v731 {
		goto L150
	} else {
		goto L155
	}
L155:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 16, 4)))
	v734 = int32(2)
	v735 = v731 << (uint(v734) % 32)
	v736 = v733 + v735
	v738 = v736 + int32(4)
	v741 = v240<<(uint(v734)%32) + v733
	if base.Ui32(v741) < base.Ui32(v738) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v743 = v738
	goto L158
L157:
	;
	v743 = v741
	goto L158
L158:
	;
	v751 = (v743+(v733^int32(-1))-v735)&int32(-4) + int32(4)
	if v751 == int32(0) {
		goto L150
	} else {
		goto L159
	}
L159:
	;
	base.MemoryFill(m, v736, int32(0), v751)
	goto L150
L160:
	;
	v776 = int32(0)
	if v776 < v714 {
		goto L163
	} else {
		goto L164
	}
L161:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 0, 4)))
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763<<(uint(int32(2))%32)+int32(16035024))), 0, 4)))
	if v766 < v771 {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = v761 + int32(1)
	goto L160
L163:
	;
	v779 = v714
	goto L165
L164:
	;
	v779 = v776
	goto L165
L165:
	;
	v782 = v779
	goto L69
L166:
	;
	if v1186 != 0 {
		goto L285
	} else {
		goto L286
	}
L167:
	;
	v865 = int32(-1)
	goto L169
L168:
	;
	v865 = int32(0)
	goto L169
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 12, 4))) = v865
	v867 = int32(9)
	v868 = base.I32_div_u_s(l3, v867)
	v869 = int32(-9)
	v871 = v868*v869 + l3
	v872 = int32(2)
	v874 = int32(16035104)
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871<<(uint(v872)%32)+v874)), 0, 4)))
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 4, 4)))
	v879 = base.I32_div_s(v877, v867)
	v882 = v879*v869 + v877
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882<<(uint(v872)%32)+v874)), 0, 4)))
	v889 = v879 << (uint(v872) % 32)
	v890 = v887 + v889
	v891 = l2&int32(65535) - l3
	v893 = base.I32_div_s(v891, v867)
	v896 = v893*v869 + v891
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896<<(uint(v872)%32)+v874)), 0, 4)))
	v902 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 0, 2))))
	v906 = base.I32_rem_s(v902-int32(1), v867)
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(-40))), 0, 4)))
	if v902 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	v1111 = v1082 & int32(65535)
	if int32(0)-v1111 == v890 {
		goto L195
	} else {
		goto L196
	}
L171:
	;
	v1081 = v909
	v1082 = int32(0)
	goto L170
L172:
	;
	goto L173
L173:
	;
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 0, 4)))
	if v913 != 0 {
		goto L175
	} else {
		goto L176
	}
L174:
	;
	v1004 = base.I32_rem_u_s((v972-int32(1))&int32(65535), int32(9))
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004<<(uint(int32(2))%32))), 16035024, 4)))
	if v973 < v1007 {
		goto L189
	} else {
		goto L190
	}
L175:
	;
	v972 = v902
	v973 = v913
	v974 = v909
	goto L174
L176:
	;
	goto L177
L177:
	;
	v915 = v909 + int32(4)
	v918 = v902 + (v906 ^ int32(-1))
	v920 = v918 & int32(65535)
	if v920 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v1081 = v915
	v1082 = int32(0)
	goto L170
L179:
	;
	goto L180
L180:
	;
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 0, 4)))
	if v924 != 0 {
		v972 = v918
		v973 = v924
		v974 = v915
		goto L174
	} else {
		goto L181
	}
L181:
	;
	v927 = v920
	v929 = v909 + int32(8)
	goto L183
L182:
	;
	v972 = v958
	v973 = v961
	v974 = v963 - int32(4)
	goto L174
L183:
	;
	v958 = v927 - int32(9)
	v960 = v958 & int32(65535)
	if v960 != 0 {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	v1081 = v929
	v1082 = int32(0)
	goto L170
L185:
	;
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929)), 0, 4)))
	v963 = v929 + int32(4)
	if v961 == int32(0) {
		v927 = v960
		v929 = v963
		goto L183
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	goto L184
L188:
	;
	goto L182
L189:
	;
	v1009 = v1004
	v1012 = v972
	goto L192
L190:
	;
	v1052 = v972
	goto L191
L191:
	;
	v1081 = v974
	v1082 = v1052
	goto L170
L192:
	;
	v1039 = int32(1)
	v1040 = v1012 - v1039
	v1042 = v1009 - v1039
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
	if v973 < v1047 {
		v1009 = v1042
		v1012 = v1040
		goto L192
	} else {
		goto L194
	}
L193:
	;
	v1052 = v1040
	goto L191
L194:
	;
	goto L193
L195:
	;
	v1114 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 12, 4))) = v1114
	v1120 = v861 + int32(12)
	v1121 = int32(1)
	v1122 = v1114
	goto L197
L196:
	;
	v1120 = v1081
	v1121 = v891
	v1122 = v865
	goto L197
L197:
	;
	v1123 = int32(2)
	v1124 = v868 << (uint(v1123) % 32)
	v1125 = v1124 + v876
	v1127 = v893 << (uint(v1123) % 32)
	v1128 = v1127 + v901
	v1131 = base.I32_div_u_s(v1111, int32(9))
	v1134 = v1131*int32(-9) + v1111
	if v1121 < v1111 {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	if v890 <= v1125 {
		goto L212
	} else {
		goto L213
	}
L199:
	;
	v1141 = int32(0)
	if v1141 < v1134 {
		goto L202
	} else {
		goto L203
	}
L200:
	;
	goto L201
L201:
	;
	v1152 = int32(0)
	v1153 = int32(2)
	v1157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134<<(uint(v1153)%32)+int32(16035104))), 0, 4)))
	v1160 = v1157 + v1131<<(uint(v1153)%32)
	if v1128 <= v1160 {
		v1166 = v1120
		v1167 = v1134
		v1168 = v1131
		v1169 = v1152
		v1170 = l1
		goto L198
	} else {
		goto L208
	}
L202:
	;
	v1144 = int32(4)
	goto L204
L203:
	;
	v1144 = v1141
	goto L204
L204:
	;
	v1147 = int32(0)
	if v1147 < v896 {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v1150 = int32(-4)
	goto L207
L206:
	;
	v1150 = v1147
	goto L207
L207:
	;
	v1166 = v1120 + (v1131-v893)<<(uint(int32(2))%32) + v1144 + v1150
	v1167 = v896
	v1168 = v893
	v1169 = v1123
	v1170 = l1
	goto L198
L208:
	;
	v1162 = v1128 - v1160
	if v1162 != 0 {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	base.MemoryFill(m, l1, v1122, v1162)
	goto L211
L210:
	;
	goto L211
L211:
	;
	v1166 = v1120
	v1167 = v1134
	v1168 = v1131
	v1169 = v1152
	v1170 = v1162 + l1
	goto L198
L212:
	;
	if v882 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L213:
	;
	v1183 = v871
	v1184 = v868
	v1185 = v1125
	v1186 = int32(1)
	goto L214
L214:
	;
	if v1167 != 0 {
		goto L220
	} else {
		goto L221
	}
L215:
	;
	v1183 = v1180
	v1184 = v1181
	v1185 = v1182
	v1186 = v1169
	goto L214
L216:
	;
	v1180 = v882
	v1181 = v879
	v1182 = v1125
	goto L215
L217:
	;
	if v1125 <= v890 {
		goto L216
	} else {
		goto L218
	}
L218:
	;
	if v879 == v868 {
		v1180 = v871
		v1181 = v868
		v1182 = v890
		goto L215
	} else {
		goto L219
	}
L219:
	;
	v1180 = int32(0)
	v1181 = v879 + int32(1)
	v1182 = v1125
	goto L215
L220:
	;
	v1188 = int32(8)
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1166)), 0, 4)))
	v1191 = v1167 << (uint(int32(2)) % 32)
	v1194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191+int32(16035024))), 0, 4)))
	v1195 = base.I32_rem_s(v1189, v1194)
	v1196 = v1122 ^ v1195
	v1199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191+int32(16035104))), 0, 4)))
	switch v1199 - int32(1) {
	case 0:
		v1219 = v1196
		goto L224
	case 1:
		v1212 = v1188
		v1213 = v1196
		goto L225
	case 2:
		v1207 = v1188
		v1208 = int32(16)
		v1209 = v1196
		goto L226
	case 3:
		goto L227
	default:
		goto L223
	}
L221:
	;
	v1233 = v1166
	v1235 = v1170
	goto L222
L222:
	;
	v1240 = v1168 + v1184
	if v1240 <= int32(0) {
		goto L229
	} else {
		goto L230
	}
L223:
	;
	v1233 = v1166 + int32(4)
	v1235 = v1170 + v1199
	goto L222
L224:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 0, 1))) = uint8(v1219)
	goto L223
L225:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 1, 1))) = uint8(v1213)
	v1219 = int32(base.Ui32(v1196) >> (uint(v1212) % 32))
	goto L224
L226:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 2, 1))) = uint8(v1209)
	v1212 = v1208
	v1213 = int32(base.Ui32(v1196) >> (uint(v1207) % 32))
	goto L225
L227:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 3, 1))) = uint8(v1196)
	v1207 = int32(16)
	v1208 = int32(24)
	v1209 = int32(base.Ui32(v1196) >> (uint(int32(8)) % 32))
	goto L226
L228:
	;
	if v1183 != 0 {
		goto L247
	} else {
		goto L248
	}
L229:
	;
	v1446 = v1233
	v1449 = v1235
	goto L228
L230:
	;
	goto L231
L231:
	;
	v1247 = v1233 + v1240<<(uint(int32(2))%32)
	v1249 = v1233 + int32(4)
	if base.Ui32(v1249) < base.Ui32(v1247) {
		goto L234
	} else {
		goto L235
	}
L232:
	;
	v1397 = v1367
	v1400 = v1370
	goto L244
L233:
	;
	v1367 = v1233
	v1370 = v1235
	goto L232
L234:
	;
	v1251 = v1247
	goto L236
L235:
	;
	v1251 = v1249
	goto L236
L236:
	;
	v1252 = v1233 ^ int32(-1) + v1251
	if base.Ui32(v1252) < base.Ui32(int32(60)) {
		goto L233
	} else {
		goto L237
	}
L237:
	;
	v1261 = v1252&int32(-4) + int32(4)
	v1262 = v1235 + v1261
	if base.B2i32(base.Ui32(v1235) < base.Ui32(v861+int32(16)))&base.B2i32(base.Ui32(v861+int32(12)) < base.Ui32(v1262)) != 0 {
		goto L233
	} else {
		goto L238
	}
L238:
	;
	if base.B2i32(base.Ui32(v1233) < base.Ui32(v1262))&base.B2i32(base.Ui32(v1235) < base.Ui32(v1261+v1233)) != 0 {
		goto L233
	} else {
		goto L239
	}
L239:
	;
	v1271 = int32(2)
	v1274 = int32(base.Ui32(v1252)>>(uint(v1271)%32)) + int32(1)
	v1276 = v1274 & int32(2147483644)
	v1278 = v1276 << (uint(v1271) % 32)
	v1279 = v1233 + v1278
	v1280 = v1278 + v1235
	v1282, v1282__h = base.Simd_p_v128_load32_splat(m, v861, int32(12))
	v1285 = v1233
	v1287 = v1235
	v1290 = v1276
	goto L240
L240:
	;
	v1313 = int32(0)
	v1318 = int32(16)
	v1315, v1315__h, v1323, v1323__h = base.Simd_p_fx110(m, v1285, v1282, v1282__h)
	v1326 = int32(2)
	v1330 = int32(3)
	v1332 = int32(1)
	__sv8, __sv8__h = base.Simd_p_fx111(m, v1315, v1315__h)
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, v1326, base.Simd_p_i32x4_extract_lane(v1323, v1323__h, v1313))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, v1330, base.Simd_p_i32x4_extract_lane(v1315, v1315__h, v1313))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(6), base.Simd_p_i32x4_extract_lane(v1323, v1323__h, v1332))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(7), base.Simd_p_i32x4_extract_lane(v1315, v1315__h, v1332))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(10), base.Simd_p_i32x4_extract_lane(v1323, v1323__h, v1326))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(11), base.Simd_p_i32x4_extract_lane(v1315, v1315__h, v1326))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(14), base.Simd_p_i32x4_extract_lane(v1323, v1323__h, v1330))
	v1355, v1355__h = base.Simd_p_i8x16_replace_lane(__sv1, __sv1__h, int32(15), base.Simd_p_i32x4_extract_lane(v1315, v1315__h, v1330))
	base.Simd_p_v128_store(m, v1287, v1313, v1355, v1355__h)
	v1363 = v1290 - int32(4)
	if v1363 != 0 {
		v1285 = v1285 + v1318
		v1287 = v1287 + v1318
		v1290 = v1363
		goto L240
	} else {
		goto L242
	}
L241:
	;
	if v1276 == v1274 {
		v1446 = v1279
		v1449 = v1280
		goto L228
	} else {
		goto L243
	}
L242:
	;
	goto L241
L243:
	;
	v1367 = v1279
	v1370 = v1280
	goto L232
L244:
	;
	v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 12, 4)))
	v1428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 0, 4)))
	v1429 = v1427 ^ v1428
	v1435 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1400)), 0, 4))) = int32(base.Ui32((v1429^base.I32_rotr(v1429, int32(16)))&int32(-16711936))>>(uint(v1435)%32)) ^ base.I32_rotr(v1429, v1435)
	v1441 = int32(4)
	v1442 = v1400 + v1441
	v1444 = v1397 + v1441
	if base.Ui32(v1444) < base.Ui32(v1247) {
		v1397 = v1444
		v1400 = v1442
		goto L244
	} else {
		goto L246
	}
L245:
	;
	v1446 = v1444
	v1449 = v1442
	goto L228
L246:
	;
	goto L245
L247:
	;
	v1479 = v1183<<(uint(int32(2))%32) + int32(16035104)
	v1480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 0, 4)))
	if v1184 < v868 {
		goto L251
	} else {
		goto L252
	}
L248:
	;
	v1598 = v1449
	goto L249
L249:
	;
	if v1185 <= v890 {
		goto L264
	} else {
		goto L265
	}
L250:
	;
	v1553 = int32(8)
	v1554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 12, 4)))
	v1555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1446)), 0, 4)))
	v1562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(0)-v1528)<<(uint(int32(2))%32)+int32(16035060))), 0, 4)))
	v1563 = base.I32_div_s(v1555, v1562)
	v1564 = v1554 ^ v1563
	switch v1480 - int32(1) {
	case 0:
		v1583 = v1564
		goto L260
	case 1:
		v1577 = v1553
		v1578 = v1564
		goto L261
	case 2:
		v1572 = v1553
		v1573 = v1564
		v1574 = int32(16)
		goto L262
	case 3:
		goto L263
	default:
		goto L259
	}
L251:
	;
	v1483 = int32(9)
	goto L253
L252:
	;
	v1483 = v871
	goto L253
L253:
	;
	if v1483 <= v1183 {
		v1528 = v1183
		goto L250
	} else {
		goto L254
	}
L254:
	;
	v1487 = v1479
	v1491 = v1183
	goto L255
L255:
	;
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1487)), 0, 4)))
	if v1515 != v1480 {
		v1528 = v1491
		goto L250
	} else {
		goto L257
	}
L256:
	;
	v1528 = v1483
	goto L250
L257:
	;
	v1520 = v1491 + int32(1)
	if v1483 != v1520 {
		v1487 = v1487 + int32(4)
		v1491 = v1520
		goto L255
	} else {
		goto L258
	}
L258:
	;
	goto L256
L259:
	;
	v1598 = v1449 + v1480
	goto L249
L260:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1449)), 0, 1))) = uint8(v1583)
	goto L259
L261:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1449)), 1, 1))) = uint8(v1578)
	v1583 = int32(base.Ui32(v1564) >> (uint(v1577) % 32))
	goto L260
L262:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1449)), 2, 1))) = uint8(v1573)
	v1577 = v1574
	v1578 = int32(base.Ui32(v1564) >> (uint(v1572) % 32))
	goto L261
L263:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1449)), 3, 1))) = uint8(v1564)
	v1572 = int32(16)
	v1573 = int32(base.Ui32(v1564) >> (uint(int32(8)) % 32))
	v1574 = int32(24)
	goto L262
L264:
	;
	v1799 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v1801 = v1799 ^ int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v1801)
	goto L166
L265:
	;
	v1627 = l1 + v1125 + v1128
	if base.Ui32(v1627) <= base.Ui32(v1598) {
		goto L264
	} else {
		goto L266
	}
L266:
	;
	v1633 = int32(-1)
	v1635 = v876 + v901 + l1 + v1127 + v1124 + (v1598 ^ v1633)
	v1639 = v1185 + (v887 ^ v1633) - v889
	if base.Ui32(v1635) < base.Ui32(v1639) {
		goto L268
	} else {
		goto L269
	}
L267:
	;
	v1731 = v1699
	v1734 = v1715 - int32(1)
	goto L281
L268:
	;
	v1641 = v1635
	goto L270
L269:
	;
	v1641 = v1639
	goto L270
L270:
	;
	v1643 = v1641 + int32(1)
	if base.Ui32(v1643) < base.Ui32(int32(20)) {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1699 = v1598
	v1715 = v1185
	goto L267
L272:
	;
	goto L273
L273:
	;
	if base.Ui32(v861+int32(16)) <= base.Ui32(v1598) {
		goto L274
	} else {
		goto L275
	}
L274:
	;
	v1656 = v1643 & int32(-4)
	v1660, v1660__h = base.Simd_p_v128_load8_splat(m, v861, int32(12))
	v1664 = v1598
	v1665 = v1656
	goto L277
L275:
	;
	if base.Ui32(v1641+v1598+int32(1)) <= base.Ui32(v861+int32(12)) {
		goto L274
	} else {
		goto L276
	}
L276:
	;
	v1699 = v1598
	v1715 = v1185
	goto L267
L277:
	;
	v1691 = int32(0)
	base.Simd_p_v128_store32_lane(m, v1664, v1691, v1691, v1660, v1660__h)
	v1694 = int32(4)
	v1697 = v1665 - v1694
	if v1697 != 0 {
		v1664 = v1664 + v1694
		v1665 = v1697
		goto L277
	} else {
		goto L279
	}
L278:
	;
	if v1643 == v1656 {
		goto L264
	} else {
		goto L280
	}
L279:
	;
	goto L278
L280:
	;
	v1699 = v1598 + v1656
	v1715 = v1185 - v1656
	goto L267
L281:
	;
	v1761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1731)), 0, 1))) = uint8(v1761)
	if v1734 <= v890 {
		goto L264
	} else {
		goto L283
	}
L282:
	;
	goto L264
L283:
	;
	v1764 = int32(1)
	v1767 = v1731 + v1764
	if base.Ui32(v1767) < base.Ui32(v1627) {
		v1731 = v1767
		v1734 = v1734 - v1764
		goto L281
	} else {
		goto L284
	}
L284:
	;
	goto L282
L285:
	;
	v1803 = v1186
	goto L287
L286:
	;
	v1803 = v828
	goto L287
L287:
	;
	if v1803&l4 != 0 {
		goto L288
	} else {
		goto L289
	}
L288:
	;
	v1807 = F__Z25decimal_operation_resultsiPKcS0_(m, v1803, int32(8951523), int32(8762854))
	mBase = m.M
	v1810 = m.ExcPending
	if v1810 != 0 {
		goto L291
	} else {
		goto L292
	}
L289:
	;
	goto L290
L290:
	;
	m.G0 = v15 - int32(-64)
	return v1803
L291:
	;
	return int32(0)
L292:
	;
	goto L290
}
func F__ZNK11Query_arena6strcatERK25st_mysql_const_lex_stringS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v12 = F_alloc_root(m, v6, v7+v8+int32(1))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		if v12 == int32(0) {
			v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v17
			return
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			if v19 != 0 {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				base.MemoryCopy(m, v12, v20, v19)
			} else {
			}
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			if v22 != 0 {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				base.MemoryCopy(m, v12+v23, v25, v22)
			} else {
			}
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v31 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+(v12+v28))), 0, 1))) = uint8(v31)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v12
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v34 + v35
			return
		}
	}
}
func F__ZNK11in_longlong12type_handlerEv(m *base.Module, l0 int32) int32 {
	return int32(18767576)
}
func F__ZNK12Time_zone_db15gmt_sec_to_TIMEEP13st_mysql_timel(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int64
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v107 int64
	_ = v107
	var v111 int32
	_ = v111
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v155 int64
	_ = v155
	var v156 int64
	_ = v156
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	v4 = int32(0)
	v13 = base.I64_extend_i32_s(l2)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v15 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v80 = int32(0)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v81 <= v80 {
		goto L20
	} else {
		goto L21
	}
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	if v15 != int32(1) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	if v17 <= v13 {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4)))
	v79 = v20
	goto L1
L6:
	;
	goto L5
L7:
	;
	v25 = v15
	v29 = v4
	goto L10
L8:
	;
	v54 = v4
	goto L9
L9:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v21)), 0, 1))))
	v79 = v22 + v63*int32(12)
	goto L1
L10:
	;
	v39 = int32(base.Ui32(v25+v29) >> (uint(int32(1)) % 32))
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v39<<(uint(int32(3))%32))), 0, 8)))
	v44 = base.B2i32(v13 < v43)
	if v13 < v43 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v54 = v46
	goto L9
L12:
	;
	v45 = v39
	goto L14
L13:
	;
	v45 = v25
	goto L14
L14:
	;
	if v13 < v43 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v46 = v29
	goto L17
L16:
	;
	v46 = v39
	goto L17
L17:
	;
	if base.Ui32(int32(1)) < base.Ui32(v45-v46) {
		v25 = v45
		v29 = v46
		goto L10
	} else {
		goto L18
	}
L18:
	;
	goto L11
L19:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v193 = int32(86400)
	v194 = base.I32_div_s(l2, v193)
	v198 = l2 - v194*v193 + (v189 - v182)
	if v198 < int32(0) {
		goto L48
	} else {
		goto L49
	}
L20:
	;
	v182 = int32(0)
	v183 = v80
	goto L19
L21:
	;
	goto L22
L22:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	v93 = v87 + v81<<(uint(int32(4))%32) - int32(32)
	v97 = v81 - int32(1)
	goto L24
L23:
	;
	if v13 != v107 {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(16))), 0, 8)))
	if v107 <= v13 {
		goto L23
	} else {
		goto L26
	}
L25:
	;
	v182 = int32(0)
	v183 = v80
	goto L19
L26:
	;
	v111 = int32(1)
	if int32(2) <= v97+v111 {
		v93 = v93 - int32(16)
		v97 = v97 - v111
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(24))), 0, 4)))
	v182 = v121
	v183 = v80
	goto L19
L29:
	;
	goto L30
L30:
	;
	v123 = int32(0)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(24))), 0, 4)))
	if base.B2i32(v97 == v123)&base.B2i32(v123 < v127) != 0 {
		v182 = v127
		v183 = int32(1)
		goto L19
	} else {
		goto L31
	}
L31:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(8))), 0, 4)))
	v134 = base.B2i32(v133 < v127)
	if v97 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v182 = v127
	v183 = v134
	goto L19
L33:
	;
	goto L34
L34:
	;
	if v127 <= v133 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v182 = v127
	v183 = v134
	goto L19
L36:
	;
	goto L37
L37:
	;
	v141 = v93
	v144 = v134
	v149 = v97 + int32(1)
	goto L38
L38:
	;
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(16))), 0, 8)))
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 8)))
	if v155 != v156+int64(1) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v182 = v127
	v183 = v134 + v97
	goto L19
L40:
	;
	v182 = v127
	v183 = v144
	goto L19
L41:
	;
	goto L42
L42:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(24))), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(8))), 0, 4)))
	if v162 != v165+int32(1) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v182 = v127
	v183 = v144
	goto L19
L44:
	;
	goto L45
L45:
	;
	v171 = int32(1)
	v174 = v149 - v171
	if v171 < v174 {
		v141 = v141 - int32(16)
		v144 = v144 + v171
		v149 = v174
		goto L38
	} else {
		goto L46
	}
L46:
	;
	goto L39
L47:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v358 = v357 + v183
	if v358&int32(-2) == int32(60) {
		goto L80
	} else {
		goto L81
	}
L48:
	;
	v201 = int32(-86400)
	if base.Ui32(v198) <= base.Ui32(v201) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	v220 = v198
	v222 = v194
	goto L50
L50:
	;
	if base.Ui32(int32(86400)) <= base.Ui32(v220) {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	v204 = v201
	goto L53
L52:
	;
	v204 = v198
	goto L53
L53:
	;
	v206 = base.B2i32(base.Ui32(v198) < base.Ui32(int32(-86400)))
	v209 = int32(86400)
	v210 = base.I32_div_u_s(v204-(v198+v206), v209)
	v211 = v210 + v206
	v220 = v198 + v211*v209 + v209
	v222 = v194 + (v211 ^ int32(-1))
	goto L50
L54:
	;
	v225 = int32(172799)
	if v225 <= v220 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	v242 = v220
	v244 = v222
	goto L56
L56:
	;
	v245 = int32(3600)
	v246 = base.I32_div_u_s(v242, v245)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v246
	v250 = v242 - v246*v245
	v251 = int32(65535)
	v253 = int32(60)
	v254 = base.I32_div_u_s(v250&v251, v253)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = (v250 - v254*v253) & v251
	v264 = int32(1970)
	v266 = v244
	goto L60
L57:
	;
	v228 = v225
	goto L59
L58:
	;
	v228 = v220
	goto L59
L59:
	;
	v232 = int32(86400)
	v233 = base.I32_div_u_s(v220-v228+int32(86399), v232)
	v242 = v220 + v233*int32(-86400) - v232
	v244 = v222 + v233 + int32(1)
	goto L56
L60:
	;
	if int32(0) <= v266 {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v264
	v322 = v282 * int32(48)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 16843152, 4)))
	if v266 < v323 {
		goto L74
	} else {
		goto L75
	}
L62:
	;
	goto L61
L63:
	;
	if v264&int32(3) != 0 {
		v282 = int32(0)
		goto L66
	} else {
		goto L67
	}
L64:
	;
	goto L65
L65:
	;
	v288 = int32(1)
	v289 = v264 - v288
	v291 = base.I32_div_s(v289, int32(4))
	v294 = base.I32_div_s(v289, int32(-100))
	v297 = base.I32_div_s(v289, int32(400))
	v300 = base.I32_div_s(v266, int32(365))
	v303 = v266 >> (uint(int32(31)) % 32)
	v304 = v300 + v264 + v303
	v306 = v304 - v288
	v308 = base.I32_div_s(v306, int32(-4))
	v311 = base.I32_div_s(v306, int32(100))
	v314 = base.I32_div_s(v306, int32(-400))
	v264 = v304
	v266 = v291 + v266 + v294 + v297 + v308 + v311 + v314 + (v303+v300)*int32(-365)
	goto L60
L66:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282<<(uint(int32(2))%32))), 16843136, 4)))
	if v266 < v285 {
		goto L62
	} else {
		goto L72
	}
L67:
	;
	v275 = base.I32_rem_s(v264, int32(100))
	if v275 != 0 {
		v282 = int32(1)
		goto L66
	} else {
		goto L68
	}
L68:
	;
	if v264 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v277 = base.I32_rem_s(v264, int32(400))
	v279 = v277
	goto L71
L70:
	;
	v279 = int32(1)
	goto L71
L71:
	;
	v282 = base.B2i32(v279 == int32(0))
	goto L66
L72:
	;
	goto L65
L73:
	;
	v346 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))) = uint8(v346)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v345
	v349 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v349
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v346
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v344 + v349
	goto L47
L74:
	;
	v344 = v266
	v345 = int32(1)
	goto L73
L75:
	;
	goto L76
L76:
	;
	v330 = v323
	v331 = v322 + int32(16843156)
	v332 = v266
	v333 = int32(1)
	goto L77
L77:
	;
	v335 = v333 + int32(1)
	v336 = v332 - v330
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	if v337 <= v336 {
		v330 = v337
		v331 = v331 + int32(4)
		v332 = v336
		v333 = v335
		goto L77
	} else {
		goto L79
	}
L78:
	;
	v344 = v336
	v345 = v335
	goto L73
L79:
	;
	goto L78
L80:
	;
	v363 = int32(59)
	goto L82
L81:
	;
	v363 = v358
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v363
	return
}
func F__ZNK12cmp_item_row7compareEPK8cmp_item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v3 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v6 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v13 = v3
	v15 = v3
	goto L5
L4:
	;
	return v24
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v13)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v13)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, v18, v21)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	return int32(0)
L7:
	;
	return int32(0)
L8:
	;
	if v24 != 0 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v31 = v15 + int32(1)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v31) < base.Ui32(v32) {
		v13 = v13 + int32(4)
		v15 = v31
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
}
func F__ZNK12dict_index_t22contains_col_or_prefixEmb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	if v6&int32(64) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return l2 ^ int32(1)
L2:
	;
	goto L3
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if l2 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v24 = v22 & int32(1023)
	if v24 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4)))
	v21 = v13 + l1<<(uint(int32(5))%32)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
	v21 = v17 + l1*int32(20)
	goto L4
L8:
	;
	return int32(0)
L9:
	;
	goto L10
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v32 = v31
	v33 = v24 - int32(1)
	goto L11
L11:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v38 = base.B2i32(v21 == v37)
	if v21 == v37 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	return v38
L13:
	;
	goto L12
L14:
	;
	if v33 != 0 {
		v32 = v32 + int32(12)
		v33 = v33 - int32(1)
		goto L11
	} else {
		goto L15
	}
L15:
	;
	goto L13
}
func F__ZNK12dict_table_t10parse_nameILb0EEEbRA193_cS2_PmS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v307 int32
	_ = v307
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v374 int32
	_ = v374
	v10 = m.G0
	v12 = v10 - int32(672)
	m.G0 = v12
	goto L1
L1:
	;
	v14 = int32(18739648)
	v17 = F___pthread_rwlock_tryrdlock(m, v14)
	mBase = m.M
	if v17 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v90 = int32(47)
	v91 = F___strchrnul(m, v89, v90)
	mBase = m.M
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
	if v93 == v90 {
		goto L30
	} else {
		goto L31
	}
L4:
	;
	goto L2
L5:
	;
	goto L4
L6:
	;
	v22 = int32(-100)
	goto L7
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v24 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v37 = F___pthread_rwlock_tryrdlock(m, v14)
	mBase = m.M
	if v37 != int32(10) {
		goto L5
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v27 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v28 = base.AtomicFence(m)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v29 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v32 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v33 = base.AtomicFence(m)
	v35 = v22 + int32(2)
	if v35 != 0 {
		v22 = v35
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	goto L16
L16:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v44 = int32(2147483647)
	if v43&v44 != v44 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v79 = F___pthread_rwlock_tryrdlock(m, v14)
	mBase = m.M
	if v79 == int32(10) {
		goto L16
	} else {
		goto L28
	}
L19:
	;
	goto L20
L20:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v55 = base.AtomicRmwCmpxchg32(m, v14, int32(4), v51, v51+int32(1))
	if v51 != v55 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v57 = int32(-1)
	v59 = base.AtomicRmwCmpxchg32(m, v14, int32(0), v43, v57)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 8, 4)))
	v62 = F___timedwait(m, v14, v57)
	mBase = m.M
	goto L23
L22:
	;
	goto L21
L23:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v70 = base.AtomicRmwCmpxchg32(m, v14, int32(4), v66, v66-int32(1))
	if v66 != v70 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	if v62 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	if v62 != int32(27) {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	goto L17
L29:
	;
	if v97 != 0 {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v97 = v91
	goto L32
L31:
	;
	v97 = int32(0)
	goto L32
L32:
	;
	goto L29
L33:
	;
	v100 = v97 - v89
	goto L35
L34:
	;
	v100 = int32(0)
	goto L35
L35:
	;
	if v100 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	base.MemoryCopy(m, v12+int32(336), v88, v100)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v107 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(336)+v100)), 0, 1))) = uint8(v107)
	v110 = F_strstr(m, v88, int32(8573954))
	mBase = m.M
	if v110 == v107 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	m.G0 = v12 + int32(672)
	return base.B2i32(v110 == int32(0))
L40:
	;
	v356 = F__Z21filename_to_tablenamePKcPcmb(m, v12+int32(336), l1, int32(193), int32(1))
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L116
	} else {
		goto L118
	}
L41:
	;
	v113 = v100 + v88
	v115 = v113 + int32(1)
	v117 = F_strlen(m, v115)
	mBase = m.M
	v118 = int32(0)
	if v115&int32(3) == v118 {
		goto L48
	} else {
		goto L49
	}
L42:
	;
	goto L43
L43:
	;
	goto L100
L44:
	;
	if v264 != 0 {
		goto L78
	} else {
		goto L79
	}
L45:
	;
	v264 = int32(0)
	goto L44
L46:
	;
	v242 = v234
	v243 = v235
	goto L72
L47:
	;
	if v189 == int32(0) {
		goto L45
	} else {
		goto L63
	}
L48:
	;
	v187 = v115
	v188 = v117
	v189 = base.B2i32(v117 != v118)
	goto L47
L49:
	;
	if v117 == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	if v129 == int32(35) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v234 = v115
	v235 = v117
	goto L46
L52:
	;
	goto L53
L53:
	;
	v134 = v117 - int32(1)
	v135 = int32(0)
	v136 = base.B2i32(v134 != v135)
	v138 = v113 + int32(2)
	if v138&int32(3) == v135 {
		v187 = v138
		v188 = v134
		v189 = v136
		goto L47
	} else {
		goto L54
	}
L54:
	;
	if v134 == int32(0) {
		v187 = v138
		v188 = v134
		v189 = v136
		goto L47
	} else {
		goto L55
	}
L55:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
	if v145 == int32(35) {
		v234 = v138
		v235 = v134
		goto L46
	} else {
		goto L56
	}
L56:
	;
	v150 = v117 - int32(2)
	v151 = int32(0)
	v152 = base.B2i32(v150 != v151)
	v374 = int32(3)
	v154 = v113 + v374
	if v154&v374 == v151 {
		v187 = v154
		v188 = v150
		v189 = v152
		goto L47
	} else {
		goto L57
	}
L57:
	;
	if v150 == int32(0) {
		v187 = v154
		v188 = v150
		v189 = v152
		goto L47
	} else {
		goto L58
	}
L58:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	if v161 == int32(35) {
		v234 = v154
		v235 = v150
		goto L46
	} else {
		goto L59
	}
L59:
	;
	v165 = int32(3)
	v166 = v117 - v165
	v167 = int32(0)
	v168 = base.B2i32(v166 != v167)
	v170 = v113 + int32(4)
	if v170&v165 == v167 {
		v187 = v170
		v188 = v166
		v189 = v168
		goto L47
	} else {
		goto L60
	}
L60:
	;
	if v166 == int32(0) {
		v187 = v170
		v188 = v166
		v189 = v168
		goto L47
	} else {
		goto L61
	}
L61:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))))
	if v177 == int32(35) {
		v234 = v170
		v235 = v166
		goto L46
	} else {
		goto L62
	}
L62:
	;
	v184 = v117 - int32(4)
	v187 = v113 + int32(5)
	v188 = v184
	v189 = base.B2i32(v184 != int32(0))
	goto L47
L63:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	if v192 == int32(35) {
		v226 = v187
		v227 = v188
		goto L64
	} else {
		goto L65
	}
L64:
	;
	if v227 == int32(0) {
		goto L45
	} else {
		goto L71
	}
L65:
	;
	if base.Ui32(v188) < base.Ui32(int32(4)) {
		v226 = v187
		v227 = v188
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v205 = v187
	v206 = v188
	goto L67
L67:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v210 = v209 ^ int32(589505315)
	v213 = int32(-2139062144)
	if (int32(16843008)-v210|v210)&v213 != v213 {
		v234 = v205
		v235 = v206
		goto L46
	} else {
		goto L69
	}
L68:
	;
	v226 = v218
	v227 = v220
	goto L64
L69:
	;
	v217 = int32(4)
	v218 = v205 + v217
	v220 = v206 - v217
	if base.Ui32(int32(3)) < base.Ui32(v220) {
		v205 = v218
		v206 = v220
		goto L67
	} else {
		goto L70
	}
L70:
	;
	goto L68
L71:
	;
	v234 = v226
	v235 = v227
	goto L46
L72:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))))
	if int32(35) == v245 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L45
L74:
	;
	v264 = v242
	goto L44
L75:
	;
	goto L76
L76:
	;
	v247 = int32(1)
	v250 = v243 - v247
	if v250 != 0 {
		v242 = v242 + v247
		v243 = v250
		goto L72
	} else {
		goto L77
	}
L77:
	;
	goto L73
L78:
	;
	v266 = v264 - v115
	goto L80
L79:
	;
	v266 = v117
	goto L80
L80:
	;
	if v266 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	base.MemoryCopy(m, v12, v115, v266)
	goto L83
L82:
	;
	goto L83
L83:
	;
	v269 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v266)), 0, 1))) = uint8(v269)
	goto L84
L84:
	;
	v271 = int32(18739648)
	goto L88
L87:
	;
	goto L40
L88:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v283 = int32(1)
	v287 = v282 & int32(2147483647)
	if v287 != v283 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	if v294 != 0 {
		goto L97
	} else {
		goto L98
	}
L90:
	;
	v290 = v282 - v283
	goto L92
L91:
	;
	v290 = int32(0)
	goto L92
L92:
	;
	if v287 != int32(2147483647) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v294 = v290
	goto L95
L94:
	;
	v294 = int32(0)
	goto L95
L95:
	;
	v296 = base.AtomicRmwCmpxchg32(m, v271, int32(0), v282, v294)
	if v296 != v282 {
		goto L88
	} else {
		goto L96
	}
L96:
	;
	goto L89
L97:
	;
	goto L87
L98:
	;
	v298 = int32(0)
	if base.B2i32(v281 == v298)&base.B2i32(v298 <= v282) != 0 {
		goto L97
	} else {
		goto L99
	}
L99:
	;
	F___wasilibc_futex_wake_wasix(m, v271, v287)
	mBase = m.M
	goto L97
L100:
	;
	v307 = int32(18739648)
	goto L104
L101:
	;
	v347 = F__Z21filename_to_tablenamePKcPcmb(m, v12+int32(336), l1, int32(193), int32(1))
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L116
	} else {
		goto L117
	}
L103:
	;
	goto L101
L104:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v319 = int32(1)
	v323 = v318 & int32(2147483647)
	if v323 != v319 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	if v330 != 0 {
		goto L113
	} else {
		goto L114
	}
L106:
	;
	v326 = v318 - v319
	goto L108
L107:
	;
	v326 = int32(0)
	goto L108
L108:
	;
	if v323 != int32(2147483647) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v330 = v326
	goto L111
L110:
	;
	v330 = int32(0)
	goto L111
L111:
	;
	v332 = base.AtomicRmwCmpxchg32(m, v307, int32(0), v318, v330)
	if v332 != v318 {
		goto L104
	} else {
		goto L112
	}
L112:
	;
	goto L105
L113:
	;
	goto L103
L114:
	;
	v334 = int32(0)
	if base.B2i32(v317 == v334)&base.B2i32(v334 <= v318) != 0 {
		goto L113
	} else {
		goto L115
	}
L115:
	;
	F___wasilibc_futex_wake_wasix(m, v307, v323)
	mBase = m.M
	goto L113
L116:
	;
	return int32(0)
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v347
	goto L39
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v356
	v361 = F__Z21filename_to_tablenamePKcPcmb(m, v12, l2, int32(193), int32(1))
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L116
	} else {
		goto L119
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v361
	goto L39
}
func F__ZNK13ErrConvString11lex_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v5 = l1 + int32(4)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 516, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 520, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 524, 4)))
	v10 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v5, int32(512), v7, v8, v9)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v10
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v5
		return
	}
}
func F__ZNK13Schema_oracle19make_item_func_trimEP3THDRK11Lex_trim_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZNK11Lex_trim_st26make_item_func_trim_oracleEP3THD(m, l2, l1)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZNK14Sys_var_struct17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v4+int32(1800))), 0, 4)))
	if v8 == int32(0) {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+v13)), 0, 4)))
		return v15
	}
}
func F__ZNK15TRP_INDEX_MERGE16trace_basic_infoEP5PARAMP18Json_writer_object(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = F__ZN11Json_writer10add_memberEPKc(m, v14, int32(8631775))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10300, 4)))
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	return
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v18, int32(8651826))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	goto L3
L7:
	;
	v51 = v11 + int32(4)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v55 = v52
	goto L16
L8:
	;
	v33 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(16762568)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v37
	if v37 == v33 {
		v49 = v33
		goto L7
	} else {
		goto L13
	}
L9:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4)))
	if v23 == int32(0) {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v26 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v26)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(16762568)
	v49 = v26
	goto L7
L12:
	;
	goto L11
L13:
	;
	v44 = F__ZN11Json_writer10add_memberEPKc(m, v37, int32(8609165))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L14
	}
L14:
	;
	F__ZN11Json_writer11start_arrayEv(m, v37)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v49 = v37
	goto L7
L16:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v61 == v55 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	m.G0 = v11 + int32(32)
	return
L18:
	;
	goto L17
L19:
	;
	if v49 == int32(0) {
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	goto L28
L22:
	;
	goto L23
L23:
	;
	F__ZN11Json_writer9end_arrayEv(m, v49)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L4
	} else {
		goto L27
	}
L26:
	;
	goto L18
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10300, 4)))
	if v73 != 0 {
		goto L33
	} else {
		goto L34
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16257352)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v119 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L30:
	;
	v108 = int32(m.ExcTag)
	v109 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v114 = F__ZN17Json_writer_arrayD2Ev(m, v11+int32(16))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L4
	} else {
		goto L44
	}
L31:
	;
	goto L39
L32:
	;
	v83 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))) = uint8(v83)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16257352)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v87
	if v87 == v83 {
		goto L31
	} else {
		goto L37
	}
L33:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 36, 4)))
	if v74 == int32(0) {
		goto L32
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 1))) = uint8(v77)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16257352)
	goto L31
L36:
	;
	goto L35
L37:
	;
	F__ZN11Json_writer12start_objectEv(m, v87)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L30
	} else {
		goto L38
	}
L38:
	;
	goto L31
L39:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
	m.T0[v97].(func(*base.Module, int32, int32, int32))(m, v95, l1, v11)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L29
L41:
	;
	v100 = int32(m.ExcTag)
	v101 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v104 = F__ZN18Json_writer_objectD2Ev(m, v11)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L30
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	{
		m.ExcTag = uint32(v100)
		m.ExcVals[0] = uint64(v101)
		m.ExcPending = 1
	}
	goto L30
L44:
	;
	{
		m.ExcTag = uint32(v108)
		m.ExcVals[0] = uint64(v109)
		m.ExcPending = 1
	}
	goto L4
L45:
	;
	v55 = v55 + int32(4)
	goto L16
L46:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))))
	if v122&int32(1) != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	goto L48
L48:
	;
	F__ZN11Json_writer10end_objectEv(m, v119)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L45
L50:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L4
	} else {
		goto L52
	}
L51:
	;
	goto L49
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK16cmp_item_decimal7compareEPK8cmp_item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v3 = int32(12)
	v4 = l0 + v3
	v6 = l1 + v3
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 1))))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 1))))
	if v9 == v10 {
		v13 = F_do_sub(m, v4, v6, int32(0))
		mBase = m.M
		v20 = v13
	} else {
		if base.I32_extend8_s(v10) < base.I32_extend8_s(v9) {
			v19 = int32(-1)
		} else {
			v19 = int32(1)
		}
		v20 = v19
	}
	return v20
}
func F__ZNK18Sp_handler_trigger11sqlcom_dropEv(m *base.Module, l0 int32) int32 {
	return int32(102)
}
func F__ZNK18Sp_handler_trigger13sqlcom_createEv(m *base.Module, l0 int32) int32 {
	return int32(101)
}
func F__ZNK20Field_datetime_hires11pack_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(2))%32))), 18768048, 4)))
	return v5
}
func F__ZNK20Trigger_creation_ctx17create_backup_ctxEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	v4 = m.G0
	v5 = m.G1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(372))), 0, 4)))
	v10 = F_thd_alloc(m, v8, int32(16))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v10 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16841940)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v22
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2500, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16767036)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2496, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16840692)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v28
		} else {
		}
		return v10
	}
}
func F__ZNK21Optimizer_hint_parser16Index_level_hint11append_argsEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v12 == int32(18584248) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(32)
	return
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	if base.Ui32(v17) < base.Ui32(int32(2)) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 29, 1))) = uint8(v32)
	v34 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v31
	v42 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v10+int32(12), l1, v10+int32(20))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	v30 = v17
	v31 = v16
	v32 = int32(0)
	goto L3
L5:
	;
	goto L6
L6:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if v20 == int32(96) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v30 = v17 - int32(2)
	v31 = v16 + int32(1)
	v32 = v20
	goto L3
L8:
	;
	if v20 == int32(34) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v30 = v17
	v31 = v16
	v32 = int32(0)
	goto L3
L10:
	;
	v54 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v53, v52)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L11
	} else {
		goto L16
	}
L11:
	;
	return
L12:
	;
	if v42 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v52 = v46
	v53 = v47
	goto L10
L14:
	;
	goto L15
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 8))) = int64(0)
	v50 = int32(0)
	v52 = v50
	v53 = v50
	goto L10
L16:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v56 == int32(18584248) {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v64 = v56
	goto L18
L18:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	v69 = F__ZN6String6appendEPKcm(m, l2, int32(8863027), int32(1))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L11
	} else {
		goto L20
	}
L19:
	;
	goto L1
L20:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	if base.Ui32(v72) < base.Ui32(int32(2)) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 29, 1))) = uint8(v88)
	v90 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v90)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v86
	v98 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v10+int32(12), l1, v10+int32(20))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L11
	} else {
		goto L29
	}
L22:
	;
	v86 = v71
	v87 = v72
	v88 = int32(0)
	goto L21
L23:
	;
	goto L24
L24:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
	if v76 == int32(96) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v86 = v71 + int32(1)
	v87 = v72 - int32(2)
	v88 = v76
	goto L21
L26:
	;
	if v76 == int32(34) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v86 = v71
	v87 = v72
	v88 = int32(0)
	goto L21
L28:
	;
	v110 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v108, v109)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L11
	} else {
		goto L33
	}
L29:
	;
	if v98 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	v108 = v102
	v109 = v103
	goto L28
L31:
	;
	goto L32
L32:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 8))) = int64(0)
	v106 = int32(0)
	v108 = v106
	v109 = v106
	goto L28
L33:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v112 != int32(18584248) {
		v64 = v112
		goto L18
	} else {
		goto L34
	}
L34:
	;
	goto L19
}
func F__ZNK21sp_instr_copen_by_ref14get_expr_queryEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int64
	_ = v131
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	v5 = int32(8925606)
	goto L3
L1:
	;
	if v49-v51 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L3:
	;
	goto L4
L4:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
	if v12 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v49 = F_tolower(m, v47)
	mBase = m.M
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	v51 = F_tolower(m, v50)
	mBase = m.M
	goto L1
L6:
	;
	v17 = v4 + int32(1)
	v18 = v5
	v19 = int32(3)
	v20 = v12
	goto L9
L7:
	;
	v39 = v5
	goto L8
L8:
	;
	v45 = v39
	v47 = int32(0)
	goto L5
L9:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v22 == int32(0) {
		v45 = v18
		v47 = v20
		goto L5
	} else {
		goto L11
	}
L10:
	;
	v39 = v34
	goto L8
L11:
	;
	if v19 == int32(0) {
		v45 = v18
		v47 = v20
		goto L5
	} else {
		goto L12
	}
L12:
	;
	if v20 != v22 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v28 = F_tolower(m, v20)
	mBase = m.M
	v29 = F_tolower(m, v22)
	mBase = m.M
	if v28 != v29 {
		v45 = v18
		v47 = v20
		goto L5
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v31 = int32(1)
	v34 = v18 + v31
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v35 != 0 {
		v17 = v17 + v31
		v18 = v34
		v19 = v19 - v31
		v20 = v35
		goto L9
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	goto L10
L18:
	;
	v61 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4 + v61
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v64 - v61
	return
L19:
	;
	goto L20
L20:
	;
	v68 = int32(8925555)
	goto L23
L21:
	;
	if v112-v114 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L23:
	;
	goto L24
L24:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
	if v75 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v112 = F_tolower(m, v110)
	mBase = m.M
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	v114 = F_tolower(m, v113)
	mBase = m.M
	goto L21
L26:
	;
	v80 = v4 + int32(1)
	v81 = v68
	v82 = int32(2)
	v83 = v75
	goto L29
L27:
	;
	v102 = v68
	goto L28
L28:
	;
	v108 = v102
	v110 = int32(0)
	goto L25
L29:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	if v85 == int32(0) {
		v108 = v81
		v110 = v83
		goto L25
	} else {
		goto L31
	}
L30:
	;
	v102 = v97
	goto L28
L31:
	;
	if v82 == int32(0) {
		v108 = v81
		v110 = v83
		goto L25
	} else {
		goto L32
	}
L32:
	;
	if v83 != v85 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v91 = F_tolower(m, v83)
	mBase = m.M
	v92 = F_tolower(m, v85)
	mBase = m.M
	if v91 != v92 {
		v108 = v81
		v110 = v83
		goto L25
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v94 = int32(1)
	v97 = v81 + v94
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v98 != 0 {
		v80 = v80 + v94
		v81 = v97
		v82 = v82 - v94
		v83 = v98
		goto L29
	} else {
		goto L37
	}
L36:
	;
	goto L35
L37:
	;
	goto L30
L38:
	;
	v124 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4 + v124
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v127 - v124
	return
L39:
	;
	goto L40
L40:
	;
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v131
	return
}
func F__ZNK23Sys_var_session_special17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int64)(m, l1)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10536, 8))) = v5
		return l1 + int32(10536)
	}
}
func F__ZNK25Type_handler_multipolygon21make_constructor_itemEP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	v4 = int32(0)
	v5 = m.G0
	if l2 == v4 {
		v31 = v4
		return v31
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v11 = F_alloc_root(m, v9, int32(136))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			m.ExcPending = 0
			m.G0 = v5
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
			if v11 == int32(0) {
				v31 = v4
				return v31
			} else {
				v23 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, v11, l1, l2)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 128, 8))) = int64(12884901894)
					v27 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 2))) = uint16(v27)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(17004948)
					v31 = v23
					return v31
				}
			}
		}
	}
}
func F__ZNK26sp_instr_set_trigger_field10is_invalidEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	return base.B2i32(v2 == int32(0))
}
func F__ZNK27sp_instr_set_ps_placeholder10is_invalidEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	return base.B2i32(v2 == int32(0))
}
func F__ZNK28Format_description_log_event8is_validEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 1))))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 121, 1))))
	if v4|v5 != 0 {
		v10 = int32(1)
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 122, 1))))
		v10 = base.B2i32(v7 != int32(0))
	}
	return v10
}
func F__ZNK29Func_handler_str_to_date_time8get_dateEP3THDP17Item_handled_funcP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 880, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, l1, l3, l4, int32(2))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 != 0 {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
			if v13 == int32(0) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v18 + v13*int32(24)
			}
		}
		return v9
	}
}
func F__ZNK29Sp_rcontext_handler_statement10get_cursorEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 268, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+l2<<(uint(int32(2))%32))), 0, 4)))
	return v8
}
func F__ZNK30subselect_single_select_engine22always_returns_one_rowEv(m *base.Module, l0 int32) int32 {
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
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1432, 4)))
	if v6 != 0 {
		v9 = v6
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1436, 4)))
		if v7 != 0 {
			v9 = v7
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
			v9 = v8
		}
	}
	v10 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 == int32(0) {
			v27 = v10
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 436, 4)))
			if v19 != 0 {
				v27 = v10
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 440, 4)))
				if v20 != 0 {
					v27 = v10
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
					if v22 != 0 {
						v27 = v10
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
						v27 = base.B2i32(v23 == int32(0))
					}
				}
			}
		}
		return v27
	}
}
func F__ZNK32Item_nodeset_func_elementbyindex17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8419415)
	return
}
func F__ZNK3Key5cloneEP11st_mem_root(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	v8 = m.G0
	goto L1
L1:
	;
	v10 = F_alloc_root(m, l1, int32(84))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v10 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	return v10
L8:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16779840)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v22
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v26
	v28 = int32(12)
	v32 = int32(28)
	base.Simd_p_fx440(m, l0, v10)
	v36 = int32(44)
	v40 = F__ZN9base_list4copyEPKS_P11st_mem_root(m, v10+v36, l0+v36, l1)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 8))) = v42
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4))) = v44
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	v47 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 69, 1))) = uint8(v47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 1))) = uint8(v46)
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 70, 1))) = uint8(v50)
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 71, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 71, 1))) = uint8(v52)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4))) = v54
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 8))) = v56
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	if v59 == v47 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v67 = v58
	v69 = v59
	v70 = v58 + int32(4)
	goto L11
L11:
	;
	goto L13
L12:
	;
	goto L7
L13:
	;
	v72 = F_alloc_root(m, l1, int32(16))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v72 != 0 {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L5
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	v80 = int32(0)
	base.Simd_p_fx0(m, v69, v72)
	goto L20
L19:
	;
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v72
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v88 != 0 {
		v67 = v85
		v69 = v88
		v70 = v85 + int32(4)
		goto L11
	} else {
		goto L21
	}
L21:
	;
	goto L12
}
func F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	v5 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	if v8 == v5 {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
		if v21 == int32(0) {
			v50 = int32(0)
			v52 = v50
			v54 = v50
			v55 = v5
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v55
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
			return v54
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
			if v24 == int32(0) {
				v50 = int32(0)
				v52 = v50
				v54 = v50
				v55 = v5
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v55
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
				return v54
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2328, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 228, 4)))
				if v28 == int32(0) {
					v50 = int32(0)
					v52 = v50
					v54 = v50
					v55 = v5
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v55
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
					return v54
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 224, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					if v32 == int32(0) {
						v50 = int32(0)
						v52 = v50
						v54 = v50
						v55 = v5
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v55
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
						return v54
					} else {
						v36 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v32, l1, int32(1))
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return int32(0)
						} else {
							if v36 == int32(0) {
								v50 = int32(0)
								v52 = v50
								v54 = v50
								v55 = v5
							} else {
								v40 = int32(18559332)
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2328, 4)))
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 228, 4)))
								if v42 == int32(0) {
									v52 = v40
									v54 = v36
									v55 = v5
								} else {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 224, 4)))
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
									v52 = v40
									v54 = v36
									v55 = v46
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v55
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
							return v54
						}
					}
				}
			}
		}
	} else {
		v12 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v8, l1, int32(0))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 == int32(0) {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
				if v21 == int32(0) {
					v50 = int32(0)
					v52 = v50
					v54 = v50
					v55 = v5
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v55
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
					return v54
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
					if v24 == int32(0) {
						v50 = int32(0)
						v52 = v50
						v54 = v50
						v55 = v5
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v55
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
						return v54
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2328, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 228, 4)))
						if v28 == int32(0) {
							v50 = int32(0)
							v52 = v50
							v54 = v50
							v55 = v5
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v55
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
							return v54
						} else {
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 224, 4)))
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
							if v32 == int32(0) {
								v50 = int32(0)
								v52 = v50
								v54 = v50
								v55 = v5
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v55
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
								return v54
							} else {
								v36 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v32, l1, int32(1))
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									return int32(0)
								} else {
									if v36 == int32(0) {
										v50 = int32(0)
										v52 = v50
										v54 = v50
										v55 = v5
									} else {
										v40 = int32(18559332)
										v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2328, 4)))
										v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 228, 4)))
										if v42 == int32(0) {
											v52 = v40
											v54 = v36
											v55 = v5
										} else {
											v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 224, 4)))
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
											v52 = v40
											v54 = v36
											v55 = v46
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v55
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
									return v54
								}
							}
						}
					}
				}
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
				v52 = int32(18559328)
				v54 = v12
				v55 = v18
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v55
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
				return v54
			}
		}
	}
}
func F__ZNK45Lex_exact_charset_extended_collation_attrs_st25resolved_to_character_setEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v15 {
	case 0:
		v90 = l3
		goto L1
	case 1:
		goto L5
	case 2, 3:
		goto L4
	case 4:
		goto L3
	default:
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v90
L2:
	;
	v90 = int32(0)
	goto L1
L3:
	;
	v70 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))) = uint8(v70)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l3
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v73
	v79 = F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m, v13+int32(8), l1, l2, v13+int32(4))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L20
	} else {
		goto L21
	}
L4:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v90 = v69
	goto L1
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
	if int32(0) < v17 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v64 | int32(16)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v90 = v68
	goto L1
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v23 = v17 - int32(1)
	v28 = int32(0)
	goto L10
L8:
	;
	goto L9
L9:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v60 | int32(16)
	v90 = v16
	goto L1
L10:
	;
	v35 = int32(base.Ui32(v23+v28) >> (uint(int32(1)) % 32))
	v38 = l2 + v35<<(uint(int32(3))%32)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v40 == v20 {
		goto L6
	} else {
		goto L12
	}
L11:
	;
	goto L9
L12:
	;
	v44 = base.B2i32(base.Ui32(v40) < base.Ui32(v20))
	if base.Ui32(v40) < base.Ui32(v20) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v45 = v35 + int32(1)
	goto L15
L14:
	;
	v45 = v28
	goto L15
L15:
	;
	if base.Ui32(v40) < base.Ui32(v20) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v48 = v23
	goto L18
L17:
	;
	v48 = v35 - int32(1)
	goto L18
L18:
	;
	if v45 <= v48 {
		v23 = v48
		v28 = v45
		goto L10
	} else {
		goto L19
	}
L19:
	;
	goto L11
L20:
	;
	return int32(0)
L21:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	if v79 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v85 = int32(0)
	goto L24
L23:
	;
	v85 = v84
	goto L24
L24:
	;
	v90 = v85
	goto L1
}
func F__ZNK4Item17check_type_scalarERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 192, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, v9)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v15 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(1)
				F_my_error(m, int32(1241), int32(0), v5)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					m.G0 = v5 + int32(16)
					return v15 ^ int32(1)
				}
			} else {
				m.G0 = v5 + int32(16)
				return v15 ^ int32(1)
			}
		}
	}
}
func F__ZNK4Item22check_assignability_toEPK5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 92, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = F__ZNK5Field24check_assignability_fromEPK12Type_handlerb(m, l1, v6, l2)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return v10
		}
	}
}
func F__ZNK4Item22const_during_executionEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int64
	_ = v4
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 236, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return base.B2i32(v4&int64(-2305843009213693953) == int64(0))
	}
}
func F__ZNK4Item25value_depends_on_sql_modeEv(m *base.Module, l0 int32, l1 int32) {
	var v3, v3__h uint64
	_, _ = v3, v3__h
	v3, v3__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(0), v3, v3__h)
	return
}
func F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v17 == int32(0) {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v21
				F_my_error(m, int32(4079), int32(0), v7)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(16)
					return v17 ^ int32(1)
				}
			} else {
				m.G0 = v7 + int32(16)
				return v17 ^ int32(1)
			}
		}
	}
}
func F__ZNK4Item29check_type_can_return_decimalERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v17 == int32(0) {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v21
				F_my_error(m, int32(4079), int32(0), v7)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(16)
					return v17 ^ int32(1)
				}
			} else {
				m.G0 = v7 + int32(16)
				return v17 ^ int32(1)
			}
		}
	}
}
func F__ZNK4Sec621convert_to_mysql_timeEP3THDPiP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v15 int32
	_ = v15
	var v17 int64
	_ = v17
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v44 int64
	_ = v44
	var v47 int64
	_ = v47
	var v48 int32
	_ = v48
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v92 int64
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int64
	_ = v102
	var v103 int32
	_ = v103
	var v107 int64
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v128 int64
	_ = v128
	var v129 int64
	_ = v129
	var v131 int64
	_ = v131
	var v134 int64
	_ = v134
	var v135 int32
	_ = v135
	var v139 int64
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	if l3&int32(24) != 0 {
		v9 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		if base.Ui64(int64(98991231239999)) < base.Ui64(v10-int64(999999995960)) {
			if base.Ui64(int64(876494160000)) <= base.Ui64(v10) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(2)
				v167 = int32(1)
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v26 = int32(87649415)
				v27 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(2)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v9)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v25
				v41 = int64(100)
				v42 = base.I64_div_u_s(v10, v41)
				v44 = base.I64_rem_u_s(v42, v41)
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = uint32(v44)
				v47 = base.I64_div_u_s(v10, int64(10000))
				v48 = base.I32_wrap_i64(v47)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v48
				v52 = v10 - v42*v41
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = uint32(v52)
				v54 = int32(-1)
				v55 = int32(1)
				if base.Ui64(int64(59)) < base.Ui64(v44) {
					v70 = v54
					v71 = v55
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v71
					v73 = v70
				} else {
					if base.Ui64(int64(59)) < base.Ui64(v52) {
						v70 = v54
						v71 = v55
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v71
						v73 = v70
					} else {
						if base.Ui32(int32(999998)) < base.Ui32(v25) {
							v70 = v54
							v71 = v55
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v71
							v73 = v70
						} else {
							v62 = int32(0)
							if base.Ui32(v48) <= base.Ui32(v26) {
								v73 = v62
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = int32(999999)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = int64(253403070523)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v26
								v70 = v62
								v71 = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v71
								v73 = v70
							}
						}
					}
				}
				v167 = base.B2i32(v73 != int32(0))
			}
		} else {
			if v9 != 0 {
				if base.Ui64(int64(876494160000)) <= base.Ui64(v10) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(2)
					v167 = int32(1)
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v26 = int32(87649415)
					v27 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(2)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v9)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v25
					v41 = int64(100)
					v42 = base.I64_div_u_s(v10, v41)
					v44 = base.I64_rem_u_s(v42, v41)
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = uint32(v44)
					v47 = base.I64_div_u_s(v10, int64(10000))
					v48 = base.I32_wrap_i64(v47)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v48
					v52 = v10 - v42*v41
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = uint32(v52)
					v54 = int32(-1)
					v55 = int32(1)
					if base.Ui64(int64(59)) < base.Ui64(v44) {
						v70 = v54
						v71 = v55
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v71
						v73 = v70
					} else {
						if base.Ui64(int64(59)) < base.Ui64(v52) {
							v70 = v54
							v71 = v55
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v71
							v73 = v70
						} else {
							if base.Ui32(int32(999998)) < base.Ui32(v25) {
								v70 = v54
								v71 = v55
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v71
								v73 = v70
							} else {
								v62 = int32(0)
								if base.Ui32(v48) <= base.Ui32(v26) {
									v73 = v62
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = int32(999999)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = int64(253403070523)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v26
									v70 = v62
									v71 = int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v71
									v73 = v70
								}
							}
						}
					}
					v167 = base.B2i32(v73 != int32(0))
				}
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v17 = F_number_to_datetime_or_date(m, v10, v15, l2, int64(33554432), l1)
				mBase = m.M
				v167 = base.B2i32(v17 == int64(-1))
			}
		}
	} else {
		if l3&int32(4) != 0 {
			v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			if base.Ui64(v79) <= base.Ui64(int64(9999999)) {
				v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
				v110 = v82
				v111 = base.I32_extend8_s(v110)
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v113 = int32(838)
				v114 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v114
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v114
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(2)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v111)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v112
				v128 = int64(100)
				v129 = base.I64_div_u_s(v79, v128)
				v131 = base.I64_rem_u_s(v129, v128)
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = uint32(v131)
				v134 = base.I64_div_u_s(v79, int64(10000))
				v135 = base.I32_wrap_i64(v134)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v135
				v139 = v79 - v129*v128
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = uint32(v139)
				v141 = int32(-1)
				v142 = int32(1)
				if base.Ui64(int64(59)) < base.Ui64(v131) {
					v157 = v141
					v158 = v142
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v158
					v160 = v157
				} else {
					if base.Ui64(int64(59)) < base.Ui64(v139) {
						v157 = v141
						v158 = v142
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v158
						v160 = v157
					} else {
						if base.Ui32(int32(999998)) < base.Ui32(v112) {
							v157 = v141
							v158 = v142
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v158
							v160 = v157
						} else {
							v149 = int32(0)
							if base.Ui32(v135) <= base.Ui32(v113) {
								v160 = v149
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = int32(999999)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = int64(253403070523)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v113
								v157 = v149
								v158 = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v158
								v160 = v157
							}
						}
					}
				}
				v163 = v160
			} else {
				v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
				if base.Ui64(int64(99991231235959)) < base.Ui64(v79) {
					v110 = v83
					v111 = base.I32_extend8_s(v110)
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v113 = int32(838)
					v114 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v114
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v114
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(2)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v111)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v112
					v128 = int64(100)
					v129 = base.I64_div_u_s(v79, v128)
					v131 = base.I64_rem_u_s(v129, v128)
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = uint32(v131)
					v134 = base.I64_div_u_s(v79, int64(10000))
					v135 = base.I32_wrap_i64(v134)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v135
					v139 = v79 - v129*v128
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = uint32(v139)
					v141 = int32(-1)
					v142 = int32(1)
					if base.Ui64(int64(59)) < base.Ui64(v131) {
						v157 = v141
						v158 = v142
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v158
						v160 = v157
					} else {
						if base.Ui64(int64(59)) < base.Ui64(v139) {
							v157 = v141
							v158 = v142
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v158
							v160 = v157
						} else {
							if base.Ui32(int32(999998)) < base.Ui32(v112) {
								v157 = v141
								v158 = v142
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v158
								v160 = v157
							} else {
								v149 = int32(0)
								if base.Ui32(v135) <= base.Ui32(v113) {
									v160 = v149
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = int32(999999)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = int64(253403070523)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v113
									v157 = v149
									v158 = int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v158
									v160 = v157
								}
							}
						}
					}
					v163 = v160
				} else {
					if v83&int32(1) != 0 {
						v110 = v83
						v111 = base.I32_extend8_s(v110)
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v113 = int32(838)
						v114 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v114
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v114
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(2)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v111)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v112
						v128 = int64(100)
						v129 = base.I64_div_u_s(v79, v128)
						v131 = base.I64_rem_u_s(v129, v128)
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = uint32(v131)
						v134 = base.I64_div_u_s(v79, int64(10000))
						v135 = base.I32_wrap_i64(v134)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v135
						v139 = v79 - v129*v128
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = uint32(v139)
						v141 = int32(-1)
						v142 = int32(1)
						if base.Ui64(int64(59)) < base.Ui64(v131) {
							v157 = v141
							v158 = v142
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v158
							v160 = v157
						} else {
							if base.Ui64(int64(59)) < base.Ui64(v139) {
								v157 = v141
								v158 = v142
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v158
								v160 = v157
							} else {
								if base.Ui32(int32(999998)) < base.Ui32(v112) {
									v157 = v141
									v158 = v142
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v158
									v160 = v157
								} else {
									v149 = int32(0)
									if base.Ui32(v135) <= base.Ui32(v113) {
										v160 = v149
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = int32(999999)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = int64(253403070523)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v113
										v157 = v149
										v158 = int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v158
										v160 = v157
									}
								}
							}
						}
						v163 = v160
					} else {
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v92 = F_number_to_datetime_or_date(m, v79, v88, l2, base.I64_extend_i32_u(l3&int32(58720256)), l1)
						mBase = m.M
						v163 = base.I32_wrap_i64(int64(base.Ui64(v92) >> (uint(int64(63)) % 64)))
					}
				}
			}
			v167 = base.B2i32(v163 != int32(0))
		} else {
			v96 = int32(1)
			v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
			if v97 == v96 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(2)
				v167 = v96
			} else {
				v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v107 = F_number_to_datetime_or_date(m, v102, v103, l2, base.I64_extend_i32_u(l3&int32(58720256)), l1)
				mBase = m.M
				v167 = base.B2i32(v107 == int64(-1))
			}
		}
	}
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
	if v169 == int32(1) {
		v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v172 | int32(1)
	} else {
	}
	return v167
}
func F__ZNK5Field10cmp_binaryEPKhS1_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 152, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v11 = int32(0)
	if v7 == v11 {
		v35 = v11
		goto L4
	} else {
		goto L5
	}
L3:
	;
	return v35
L4:
	;
	goto L3
L5:
	;
	v16 = l1
	v17 = l2
	v18 = v7
	goto L6
L6:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v22 == v23 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v35 = v22 - v23
	goto L4
L8:
	;
	v25 = int32(1)
	v30 = v18 - v25
	if v30 != 0 {
		v16 = v16 + v25
		v17 = v17 + v25
		v18 = v30
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	v35 = v11
	goto L4
}
func F__ZNK5Field10cmp_prefixEPKhS1_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 268, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNK5Field11char_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 444, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4)))
		v10 = base.I32_div_u_s(v2, v9)
		return v10
	}
}
func F__ZNK5Field16binlog_type_infoEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 236, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v5)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			v11 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v11)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))) = uint8(v9)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))) = uint8(v11)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v11)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(8589934592)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
			return
		}
	}
}
func F__ZNK5Field18can_optimize_rangeEPK14Item_bool_funcPK4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 92, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v7)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v13 == int32(5))
		}
	}
}
func F__ZNK5Field21compatible_field_sizeEjPK14Relay_log_infotPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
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
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 164, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 168, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = base.B2i32(base.Ui32(v14) < base.Ui32(v8)) - base.B2i32(base.Ui32(v8) < base.Ui32(v14))
			return int32(1)
		}
	}
}
func F__ZNK5Field23get_identical_copy_funcEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 152, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v11 = v6 - int32(1)
		if base.Ui32(v11) <= base.Ui32(int32(7)) {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11<<(uint(int32(2))%32))), 16061032, 4)))
			v17 = v16
		} else {
			v17 = int32(2972)
		}
		return v17
	}
}
func F__ZNK5Field9get_imageEPhjPKhPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	if l2 != 0 {
		base.MemoryCopy(m, l1, l3, l2)
	} else {
	}
	return
}
func F__ZNK6Parser19raise_bad_format_atEP3THDN21Sql_state_errno_level18enum_warning_levelEPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(560)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v20 = v13 + int32(36)
	base.MemoryFill(m, v20, v5, int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4))) = v18
	if v17 != 0 {
		v26 = v16
	} else {
		v26 = v5
	}
	if l3 != 0 {
		v27 = l3
	} else {
		v27 = v15
	}
	v28 = v26 - v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 552, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = int32(16058220)
	if l2 == int32(2) {
		v36 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v20, int32(512), v27, v28, v18)
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8800324)
			F_my_error(m, int32(1411), int32(0), v13)
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return
			} else {
				m.G0 = v13 + int32(560)
				return
			}
		}
	} else {
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1644, 4)))
		v51 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v20, int32(512), v27, v28, v18)
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			return
		} else {
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v53
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(8800324)
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, l2, int32(1411), v49, v13+int32(16))
			mBase = m.M
			v62 = m.ExcPending
			if v62 != 0 {
				return
			} else {
				m.G0 = v13 + int32(560)
				return
			}
		}
	}
}
func F__ZNK7Charset30encoding_allows_reinterpret_asEPK15charset_info_st(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	v4 = int32(1)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = int32(16)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+v6)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v6)), 0, 4)))
	if v8 == v11 {
		v78 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v78
L2:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8813590, 0, 1))))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
	if v17 == int32(0) {
		v40 = v16
		v41 = v17
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v41-v40 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	goto L3
L5:
	;
	if v16 != v17 {
		v40 = v16
		v41 = v17
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v25 = v8 + int32(1)
	v26 = int32(8813591)
	goto L7
L7:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v30 == int32(0) {
		v40 = v29
		v41 = v30
		goto L4
	} else {
		goto L9
	}
L8:
	;
	v40 = v29
	v41 = v30
	goto L4
L9:
	;
	v33 = int32(1)
	if v29 == v30 {
		v25 = v25 + v33
		v26 = v26 + v33
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8812189, 0, 1))))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	if v49 == int32(0) {
		v72 = v48
		v73 = v49
		goto L15
	} else {
		goto L16
	}
L12:
	;
	goto L13
L13:
	;
	v78 = int32(0)
	goto L1
L14:
	;
	if v73-v72 == int32(0) {
		v78 = v4
		goto L1
	} else {
		goto L22
	}
L15:
	;
	goto L14
L16:
	;
	if v48 != v49 {
		v72 = v48
		v73 = v49
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v57 = v11 + int32(1)
	v58 = int32(8812190)
	goto L18
L18:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v62 == int32(0) {
		v72 = v61
		v73 = v62
		goto L15
	} else {
		goto L20
	}
L19:
	;
	v72 = v61
	v73 = v62
	goto L15
L20:
	;
	v65 = int32(1)
	if v61 == v62 {
		v57 = v57 + v65
		v58 = v58 + v65
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	goto L13
}
func F__ZNK7SEL_ARG16get_max_key_partEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v6 == int32(0) {
		return v5
	} else {
		v10 = l0
		for {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
			if v14 != int32(18558896) {
				v10 = v14
				continue
			} else {
				break
			}
			break
		}
		v19 = v10
		v20 = v5
		for {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4)))
			if v21 != 0 {
				v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3, 1))))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
				if v26 == int32(0) {
					v51 = v25
				} else {
					v29 = v21
					for {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4)))
						if v33 != int32(18558896) {
							v29 = v33
							continue
						} else {
							break
						}
						break
					}
					v38 = v29
					v39 = v25
					for {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
						if v40 != 0 {
							v41 = F__ZNK7SEL_ARG16get_max_key_partEv(m, v40)
							mBase = m.M
							if base.Ui32(v25) < base.Ui32(v41) {
								v43 = v41
							} else {
								v43 = v25
							}
							v45 = v43
						} else {
							v45 = v39
						}
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
						if v46 != 0 {
							v38 = v46
							v39 = v45
							continue
						} else {
							break
						}
						break
					}
					v51 = v45
				}
				if base.Ui32(v5) < base.Ui32(v51) {
					v53 = v51
				} else {
					v53 = v5
				}
				v55 = v53
			} else {
				v55 = v20
			}
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4)))
			if v56 != 0 {
				v19 = v56
				v20 = v55
				continue
			} else {
				break
			}
			break
		}
		return v55
	}
}
func F__ZNK7handler12partition_htEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	return v2
}
func F__ZNK7handler13table_versionEv(m *base.Module, l0 int32) int64 {
	return int64(0)
}
func F__ZNK7sp_head16sp_cache_versionEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v3 = l0
	for {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 72, 4)))
		if v5 != 0 {
			v3 = v5
			continue
		} else {
			break
		}
		break
	}
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 452, 4)))
	return v6
}
func F__ZNK8Protocol21character_set_resultsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 2488, 4)))
	return v3
}
func F__ZNK8ha_maria11index_flagsEjjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 260, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+l1*int32(120))), 64, 4)))
	v13 = v11 - int32(2)
	if base.Ui32(v13) <= base.Ui32(int32(4)) {
		v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13<<(uint(int32(1))%32))), 16004800, 2))))
		v19 = v18
	} else {
		v19 = int32(1359)
	}
	return v19
}
func F__ZNK9Opt_hints12charset_infoEv(m *base.Module, l0 int32) int32 {
	return int32(18483136)
}
func F__ZNK9XID_STATE14get_state_codeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v2 == int32(0) {
		return int32(4)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 8, 4)))
		return v7
	}
}
func F__ZNK9ha_myisam10is_crashedEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 200, 1))))
	if v5&int32(2) != 0 {
		v16 = int32(1)
	} else {
		v8 = int32(0)
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18893356, 0, 1))))
		if v10 == v8 {
			v16 = v8
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 196, 4)))
			v16 = base.B2i32(v13 != int32(0))
		}
	}
	return v16
}
func F__ZNK9sp_cursor14check_for_openEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v9 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1300, 4)))
		F_my_message(m, int32(1325), v13, int32(0))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v33 = int32(1)
			m.G0 = v7 + int32(16)
			return v33
		}
	} else {
		v19 = int32(0)
		if l2 == v19 {
			v33 = v19
			m.G0 = v7 + int32(16)
			return v33
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2436, 4)))
			if base.Ui32(v22) < base.Ui32(v23) {
				v33 = v19
				m.G0 = v7 + int32(16)
				return v33
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v23
				F_my_error(m, int32(4210), int32(0), v7)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					v33 = int32(1)
					m.G0 = v7 + int32(16)
					return v33
				}
			}
		}
	}
}
func F__ZNKSt13bad_exception4whatEv(m *base.Module, l0 int32) int32 {
	return int32(8547990)
}
