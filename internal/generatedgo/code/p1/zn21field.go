package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN21Field_blob_compressed13new_key_fieldEP11st_mem_rootP5TABLEPhjS4_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	return int32(0)
}
func F__ZN21Field_blob_compressed7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v33 int64
	_ = v33
	var v34 int64
	_ = v34
	var v37 int64
	_ = v37
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int64
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v115 int64
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v12 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
		v18 = v13
	} else {
		v14 = m.G1
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(372))), 0, 4)))
		v18 = v17
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = int32(18521900)
	v21, v21__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v10, int32(40), v21, v21__h)
	v24 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 2))) = uint16(v24)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v27)), 0, 4)))
	switch v27 - int32(1) {
	case 0:
		v32 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
		v43 = v32
	case 1:
		v33 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
		v43 = v33
	case 2:
		v34 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
		v37 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(2))), 0, 1))))
		v43 = v34 | v37<<(uint(int64(16))%64)
	case 3:
		v41 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))))
		v43 = v41
	default:
		v43 = int64(0)
	case 7:
		v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8)))
		v43 = v42
	}
	v45 = v8 + int32(-28)
	v49 = F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj(m, l0, v45, v45, v29, base.I32_wrap_i64(v43))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		v94 = int32(m.ExcTag)
		v95 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v10
		v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 1))))
		if v98 == int32(1) {
			v101 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 1))) = uint8(v101)
			v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
			F_my_free(m, v103)
			mBase = m.M
			v105 = m.ExcPending
			if v105 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v113 = m.ExcPending
				if v113 != 0 {
					return int64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v94)
					m.ExcVals[0] = uint64(v95)
					m.ExcPending = 1
				}
				return int64(0)
			}
		} else {
			{
				m.ExcTag = uint32(v94)
				m.ExcVals[0] = uint64(v95)
				m.ExcPending = 1
			}
			return int64(0)
		}
	} else {
		v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10447, 1))))
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
		v57 = v8 + int32(-56)
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 104, 4)))
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 64, 4)))
		v64 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32, int32, int32) int64)(m, v52, v53, v54, int32(10), v57, v57|int32(4))
		mBase = m.M
		v65 = m.ExcPending
		if v65 != 0 {
			v94 = int32(m.ExcTag)
			v95 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 1))))
			if v98 == int32(1) {
				v101 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 1))) = uint8(v101)
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
				F_my_free(m, v103)
				mBase = m.M
				v105 = m.ExcPending
				if v105 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v113 = m.ExcPending
					if v113 != 0 {
						return int64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v94)
						m.ExcVals[0] = uint64(v95)
						m.ExcPending = 1
					}
					return int64(0)
				}
			} else {
				{
					m.ExcTag = uint32(v94)
					m.ExcVals[0] = uint64(v95)
					m.ExcPending = 1
				}
				return int64(0)
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8))) = v64
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			v72 = base.B2i32(v53 == v67) | base.B2i32(v69 != int32(0))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 1))) = uint8(v72)
			v79 = (v51 ^ int32(1)) & int32(255) * int32(257)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 62, 2))) = uint16(v79)
			v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 62, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 2))) = uint16(v81)
			F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v8+int32(-56), v18, v8+int32(-58), int32(8744448), v52, v53, v54)
			mBase = m.M
			v89 = m.ExcPending
			if v89 != 0 {
				v94 = int32(m.ExcTag)
				v95 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 1))))
				if v98 == int32(1) {
					v101 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 1))) = uint8(v101)
					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
					F_my_free(m, v103)
					mBase = m.M
					v105 = m.ExcPending
					if v105 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v113 = m.ExcPending
						if v113 != 0 {
							return int64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v94)
							m.ExcVals[0] = uint64(v95)
							m.ExcPending = 1
						}
						return int64(0)
					}
				} else {
					{
						m.ExcTag = uint32(v94)
						m.ExcVals[0] = uint64(v95)
						m.ExcPending = 1
					}
					return int64(0)
				}
			} else {
				v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
				v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 1))))
				if v116 == int32(1) {
					v119 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 1))) = uint8(v119)
					v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
					F_my_free(m, v121)
					mBase = m.M
					v123 = m.ExcPending
					if v123 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v129 = m.ExcPending
						if v129 != 0 {
							return int64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v10 - int32(-64)
						return v115
					}
				} else {
					m.G0 = v10 - int32(-64)
					return v115
				}
			}
		}
	}
}
