package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN26Create_func_json_key_value12create_2_argEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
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
	var v49 int32
	_ = v49
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v78 int32
	_ = v78
	v5, v5__h = 0x0, 0x0
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v7 + int32(1)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v13 = F_alloc_root(m, v11, int32(664))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v13 != 0 {
			v23 = F__ZN4ItemC2EP3THD(m, v13, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 96, 4))) = int32(2)
			v26 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 80, 4))) = v26
			v28 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 112, 1))) = uint8(v28)
			v30 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 104, 8))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 92, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 120, 8))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 84, 4))) = v23 + int32(88)
			v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 2))))
			v43 = v41 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 2))) = uint16(v43)
			v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v47 = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 244, 4))) = v47
			v49 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 2))) = uint16(v49)
			v51, v51__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v23, int32(248), v51, v51__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 264, 2))) = uint16(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 268, 4))) = v47
			base.Simd_p_v128_store(m, v23, int32(272), v5, v5__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 288, 2))) = uint16(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 396, 4))) = v47
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 128, 4))) = int32(16743756)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(16742860)
			base.Simd_p_v128_store(m, v23, int32(400), v5, v5__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 416, 2))) = uint16(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 420, 4))) = v47
			base.Simd_p_v128_store(m, v23, int32(424), v5, v5__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 440, 2))) = uint16(v26)
			v78 = v46 | v45
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 70, 2))) = uint16(v78)
		} else {
		}
		return v13
	}
}
func F__ZN26Create_func_replace_oracle12create_3_argEP3THDP4ItemS3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v69 int32
	_ = v69
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	v8, v8__h = 0x0, 0x0
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v12 = F_alloc_root(m, v10, int32(200))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v12 != 0 {
			v22 = F__ZN4ItemC2EP3THD(m, v12, l1)
			mBase = m.M
			v23 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16279172)
			v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 2))))
			v31 = v29 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 2))) = uint16(v31)
			v34 = F_thd_alloc(m, l1, int32(12))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				v36 = int32(m.ExcTag)
				v37 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v40 = F__ZN16Item_basic_valueD2Ev(m, v22)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
				} else {
					{
						m.ExcTag = uint32(v36)
						m.ExcVals[0] = uint64(v37)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4))) = v34
				if v34 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4))) = int32(3)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = l2
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = l3
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = l4
				} else {
				}
				v51 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 1))) = uint8(v51)
				v53 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 104, 8))) = v53
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 8))) = v53
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16362360)
				v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 70, 2))))
				v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
				v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				v62 = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 128, 4))) = v62
				v64 = int32(39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 2))) = uint16(v64)
				v66, v66__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v22, int32(132), v66, v66__h)
				v69 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 148, 2))) = uint16(v69)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 152, 4))) = v62
				base.Simd_p_v128_store(m, v22, int32(156), v8, v8__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 172, 2))) = uint16(v69)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 176, 4))) = v62
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16349540)
				base.Simd_p_v128_store(m, v22, int32(180), v8, v8__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 196, 2))) = uint16(v69)
				v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 70, 2))))
				v88 = v85 | (v59 | (v61 | v60))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 70, 2))) = uint16(v88)
				return v12
			}
		} else {
			return v12
		}
	}
}
