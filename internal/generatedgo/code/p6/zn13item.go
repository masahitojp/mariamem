package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Item_cond_and15neg_transformerEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v47 int64
	_ = v47
	var v52 int64
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	v6 = m.G0
	F__ZN9Item_cond13neg_argumentsEP3THD(m, l0, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v13 = F_alloc_root(m, v11, int32(152))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			m.ExcPending = 0
			m.G0 = v6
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
			if v13 != 0 {
				v21 = F__ZN4ItemC2EP3THD(m, v13, l1)
				mBase = m.M
				v22 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 8))) = v22
				v24 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v24)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18522012)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16363304)
				v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
				v34 = v32 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v34)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v22
				v38 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v38)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v24
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(16217100)
				v47 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16216200)
				v52 = v47 * int64(21)
				if base.I32_wrap_i64(int64(base.Ui64(v52)>>(uint(int64(32))%64))) != 0 {
					v57 = int32(-1)
				} else {
					v57 = base.I32_wrap_i64(v52)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v57
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4))) = v59
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4))) = v61
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(16253456)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16252556)
				if v59 != 0 {
					v70 = v63
				} else {
					v70 = v21 + int32(132)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4))) = v70
			} else {
			}
			return v13
		}
	}
}
func F__ZN13Item_datefunc7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int64
	_ = v56
	v5 = m.G0
	v7 = v5 - int32(80)
	m.G0 = v7
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1880, 4)))
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(44), v14, l0, v15&int32(58720256)|int32(32))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int64(0)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
		if v24 == int32(1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4))) = int32(0)
			v29, v29__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(56), v29, v29__h)
		} else {
		}
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v32
		base.Simd_p_fx128(m, v7)
		if v32 == int32(0) {
			v45 = v7 + int32(8)
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
			v56 = base.I64_extend_i32_u(v46 + (v47*int32(100) + v50*int32(10000)))
		} else {
			v56 = int64(0)
		}
		m.G0 = v7 + int32(80)
		return v56
	}
}
func F__ZN13Item_datefunc7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	v5 = m.G0
	v7 = v5 - int32(80)
	m.G0 = v7
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1880, 4)))
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(44), v14, l0, v15&int32(58720256)|int32(32))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
		if v24 == int32(1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4))) = int32(0)
			v29, v29__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(56), v29, v29__h)
		} else {
		}
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v32
		base.Simd_p_fx128(m, v7)
		v42 = int32(0)
		if v32 == v42 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if base.Ui32(v47) <= base.Ui32(int32(29)) {
				v53 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(30))
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return int32(0)
				} else {
					if v53 != 0 {
					} else {
						v56 = v7 + int32(8)
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v58 = int32(0)
						v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
						v61 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 1))) = uint8(v61)
						v63 = int32(100)
						v64 = base.I32_div_u_s(v60, v63)
						v67 = int32(1)
						v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64&int32(255)<<(uint(v67)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))) = uint16(v69)
						v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v60-v64*v63)&int32(65535)<<(uint(v67)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 2, 2))) = uint16(v78)
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 7, 1))) = uint8(v61)
						v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80<<(uint(v67)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 5, 2))) = uint16(v85)
						v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 10, 1))) = uint8(v58)
						v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87<<(uint(v67)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 2))) = uint16(v92)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(10)
					}
					v96 = l1
					m.G0 = v7 + int32(80)
					return v96
				}
			} else {
				v56 = v7 + int32(8)
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v58 = int32(0)
				v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
				v61 = int32(45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 1))) = uint8(v61)
				v63 = int32(100)
				v64 = base.I32_div_u_s(v60, v63)
				v67 = int32(1)
				v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64&int32(255)<<(uint(v67)%32))), 16019760, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))) = uint16(v69)
				v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v60-v64*v63)&int32(65535)<<(uint(v67)%32))), 16019760, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 2, 2))) = uint16(v78)
				v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 7, 1))) = uint8(v61)
				v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80<<(uint(v67)%32))), 16019760, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 5, 2))) = uint16(v85)
				v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 10, 1))) = uint8(v58)
				v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87<<(uint(v67)%32))), 16019760, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 2))) = uint16(v92)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(10)
				v96 = l1
				m.G0 = v7 + int32(80)
				return v96
			}
		} else {
			v96 = v42
			m.G0 = v7 + int32(80)
			return v96
		}
	}
}
func F__ZN13Item_datetime8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v13 int32
	_ = v13
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v5
	v13 = int32(0)
	base.Simd_p_fx814(m, l0, l2)
	return v13
}
func F__ZN13Item_func_chr18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(4)
	return int32(0)
}
func F__ZN13Item_func_div10decimal_opEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129, v129__h uint64
	_, _ = v129, v129__h
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v158 int32
	_ = v158
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	v6, v6__h = 0x0, 0x0
	v8 = m.G0
	v10 = v8 - int32(128)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v17 = F__ZN4VDecC2EP4Item(m, v10+int32(8), v16)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v21, v21__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v17, int32(76), v21, v21__h)
		base.Simd_p_v128_store(m, v17, int32(60), v6, v6__h)
		v26 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 116, 4))) = v26
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 108, 8))) = int64(0)
		base.Simd_p_v128_store(m, v17, int32(92), v6, v6__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = v17 + int32(84)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 4))) = int32(9)
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		if v37 == v26 {
			v40 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v40)
			v295 = int32(0)
			m.G0 = v10 + int32(128)
			return v295
		} else {
			F__ZN4VDec3setEP4Item(m, v17+int32(60), v13)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v47 = int32(0)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
				v52 = base.B2i32(v46 == v47) | base.B2i32(v49 == v47)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v52)
				if v52 != 0 {
					v295 = int32(0)
					m.G0 = v10 + int32(128)
					return v295
				} else {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					v56 = F_do_div_mod(m, v46, v49, l1, int32(0), v54)
					mBase = m.M
					if v56&int32(24) != 0 {
						v61 = F__Z25decimal_operation_resultsiPKcS0_(m, v56, int32(8953159), int32(8763149))
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							if v56&int32(2) != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
								v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
								v69 = int32(65)
								v70 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v70)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v85 = int32(9)
								v86 = base.I32_div_u_s(v69, v85)
								v89 = v69 - v86*v85
								if v89&int32(65535) != 0 {
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v96 - int32(1)
									v102 = v80 + int32(4)
								} else {
									v102 = v80
								}
								v108 = v86 - int32(1)
								if base.Ui32(v108) < base.Ui32(int32(3)) {
									v137 = v102
									v141 = v86
									v145 = v137
									v149 = v141
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = int32(999999999)
										v158 = v149 - int32(1)
										if v158&int32(65535) != 0 {
											v145 = v145 + int32(4)
											v149 = v158
											continue
										} else {
											break
										}
										break
									}
								} else {
									v114 = v108&int32(65535) + int32(1)
									v116 = v114 & int32(131068)
									v124 = v102
									v126 = v116
									for {
										v129, v129__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
										base.Simd_p_v128_store(m, v124, int32(0), v129, v129__h)
										v135 = v126 - int32(4)
										if v135 != 0 {
											v124 = v124 + int32(16)
											v126 = v135
											continue
										} else {
											break
										}
										break
									}
									if v116 == v114 {
									} else {
										v137 = v102 + v116<<(uint(int32(2))%32)
										v141 = v86 - v116
										v145 = v137
										v149 = v141
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = int32(999999999)
											v158 = v149 - int32(1)
											if v158&int32(65535) != 0 {
												v145 = v145 + int32(4)
												v149 = v158
												continue
											} else {
												break
											}
											break
										}
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v70
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v68 != int32(0)))
							} else {
							}
							if v56 == int32(2) {
								F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8763149))
								mBase = m.M
								v267 = m.ExcPending
								if v267 != 0 {
									return int32(0)
								} else {
									v295 = l1
									m.G0 = v10 + int32(128)
									return v295
								}
							} else {
								if v56 < int32(4) {
									v295 = l1
									m.G0 = v10 + int32(128)
									return v295
								} else {
									if v56 != int32(4) {
										v289 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v289)
										v295 = int32(0)
										m.G0 = v10 + int32(128)
										return v295
									} else {
										v272 = m.G1
										v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(372))), 0, 4)))
										v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 1883, 1))))
										if v276&int32(4) == int32(0) {
											v289 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v289)
											v295 = int32(0)
											m.G0 = v10 + int32(128)
											return v295
										} else {
											v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 2516, 4)))
											v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
											v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 1460, 4)))
											F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v275, int32(1), int32(1365), v285)
											mBase = m.M
											v287 = m.ExcPending
											if v287 != 0 {
												return int32(0)
											} else {
												v289 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v289)
												v295 = int32(0)
												m.G0 = v10 + int32(128)
												return v295
											}
										}
									}
								}
							}
						}
					} else {
						if v56&int32(2) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
							v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
							v69 = int32(65)
							v70 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v70)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v85 = int32(9)
							v86 = base.I32_div_u_s(v69, v85)
							v89 = v69 - v86*v85
							if v89&int32(65535) != 0 {
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v96 - int32(1)
								v102 = v80 + int32(4)
							} else {
								v102 = v80
							}
							v108 = v86 - int32(1)
							if base.Ui32(v108) < base.Ui32(int32(3)) {
								v137 = v102
								v141 = v86
								v145 = v137
								v149 = v141
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = int32(999999999)
									v158 = v149 - int32(1)
									if v158&int32(65535) != 0 {
										v145 = v145 + int32(4)
										v149 = v158
										continue
									} else {
										break
									}
									break
								}
							} else {
								v114 = v108&int32(65535) + int32(1)
								v116 = v114 & int32(131068)
								v124 = v102
								v126 = v116
								for {
									v129, v129__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
									base.Simd_p_v128_store(m, v124, int32(0), v129, v129__h)
									v135 = v126 - int32(4)
									if v135 != 0 {
										v124 = v124 + int32(16)
										v126 = v135
										continue
									} else {
										break
									}
									break
								}
								if v116 == v114 {
								} else {
									v137 = v102 + v116<<(uint(int32(2))%32)
									v141 = v86 - v116
									v145 = v137
									v149 = v141
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = int32(999999999)
										v158 = v149 - int32(1)
										if v158&int32(65535) != 0 {
											v145 = v145 + int32(4)
											v149 = v158
											continue
										} else {
											break
										}
										break
									}
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v70
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v68 != int32(0)))
						} else {
						}
						if v56 == int32(2) {
							F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8763149))
							mBase = m.M
							v267 = m.ExcPending
							if v267 != 0 {
								return int32(0)
							} else {
								v295 = l1
								m.G0 = v10 + int32(128)
								return v295
							}
						} else {
							if v56 < int32(4) {
								v295 = l1
								m.G0 = v10 + int32(128)
								return v295
							} else {
								if v56 != int32(4) {
									v289 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v289)
									v295 = int32(0)
									m.G0 = v10 + int32(128)
									return v295
								} else {
									v272 = m.G1
									v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(372))), 0, 4)))
									v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 1883, 1))))
									if v276&int32(4) == int32(0) {
										v289 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v289)
										v295 = int32(0)
										m.G0 = v10 + int32(128)
										return v295
									} else {
										v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 2516, 4)))
										v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
										v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 1460, 4)))
										F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v275, int32(1), int32(1365), v285)
										mBase = m.M
										v287 = m.ExcPending
										if v287 != 0 {
											return int32(0)
										} else {
											v289 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v289)
											v295 = int32(0)
											m.G0 = v10 + int32(128)
											return v295
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN13Item_func_div18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v10
	v12 = int32(1)
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v15 = v13 | v12
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v15)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751408, 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 100, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v24)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 136, 4)))
		v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v27)
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return int32(0)
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 100, 4)))
			v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, v36)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 136, 4)))
				v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v39)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					v45 = F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_(m, l0+int32(128), v20+int32(160), v33, v43)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						if v45 != 0 {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 860, 4)))
							m.T0[v52].(func(*base.Module, int32, int32))(m, v8+int32(24), l0)
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v48
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v47
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v57
								F_my_error(m, int32(4078), int32(0), v8)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return int32(0)
								} else {
									v68 = v12
									m.G0 = v8 + int32(32)
									return v68
								}
							}
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 748, 4)))
							v66 = m.T0[v65].(func(*base.Module, int32, int32) int32)(m, v63, l0)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								v68 = v66
								m.G0 = v8 + int32(32)
								return v68
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN13Item_func_log8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 float64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 float64
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 float64
	_ = v79
	var v80 float64
	_ = v80
	var v83 float64
	_ = v83
	var v86 float64
	_ = v86
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) float64)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return float64(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v16)
		if v16 != 0 {
			v86 = float64(0)
			return v86
		} else {
			if base.F64_le(v10, float64(0)) != 0 {
				v21 = m.G1
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(372))), 0, 4)))
				v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1883, 1))))
				if v25&int32(4) != 0 {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2516, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1460, 4)))
					F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v24, int32(1), int32(1365), v32)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return float64(0)
					} else {
						v35 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v35)
						return float64(0)
					}
				} else {
					v35 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v35)
					return float64(0)
				}
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
				if v39 == int32(2) {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 128, 4)))
					v45 = m.T0[v44].(func(*base.Module, int32) float64)(m, v42)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return float64(0)
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
						v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 74, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v49)
						if v49 != 0 {
							v86 = float64(0)
							return v86
						} else {
							v54 = int32(0)
							if base.B2i32(base.F64_le(v45, float64(0)) == v54)&base.F64_ne(v10, float64(1)) == v54 {
								v61 = m.G1
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
								v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 1883, 1))))
								if v65&int32(4) != 0 {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2516, 4)))
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1460, 4)))
									F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v64, int32(1), int32(1365), v72)
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										return float64(0)
									} else {
										v75 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v75)
										return float64(0)
									}
								} else {
									v75 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v75)
									return float64(0)
								}
							} else {
								v79 = F_log(m, v45)
								mBase = m.M
								v80 = F_log(m, v10)
								mBase = m.M
								return base.F64_div(v79, v80)
							}
						}
					}
				} else {
					v83 = F_log(m, v10)
					mBase = m.M
					v86 = v83
					return v86
				}
			}
		}
	}
}
func F__ZN13Item_func_md518fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
	v4 = m.G1
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(372))), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2500, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v8
	if base.Ui32(int32(134217727)) < base.Ui32(v9) {
		v16 = int32(-1)
	} else {
		v16 = v9 << (uint(int32(5)) % 32)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v16
	return int32(0)
}
func F__ZN13Item_func_mod7real_opEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 float64
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 float64
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int64
	_ = v52
	var v54 int64
	_ = v54
	var v58 int64
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 float64
	_ = v68
	var v71 int64
	_ = v71
	var v76 float64
	_ = v76
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int64
	_ = v86
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v98 int32
	_ = v98
	var v100 int64
	_ = v100
	var v104 int32
	_ = v104
	var v120 int32
	_ = v120
	var v127 int64
	_ = v127
	var v130 int32
	_ = v130
	var v132 int64
	_ = v132
	var v135 int32
	_ = v135
	var v138 int64
	_ = v138
	var v144 int32
	_ = v144
	var v146 int64
	_ = v146
	var v149 int32
	_ = v149
	var v165 int32
	_ = v165
	var v173 int64
	_ = v173
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v183 int64
	_ = v183
	var v190 int64
	_ = v190
	var v192 int64
	_ = v192
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int64
	_ = v198
	var v204 int64
	_ = v204
	var v211 int64
	_ = v211
	var v215 int32
	_ = v215
	var v216 int64
	_ = v216
	var v223 int32
	_ = v223
	var v227 int64
	_ = v227
	var v229 int32
	_ = v229
	var v231 int64
	_ = v231
	var v248 int64
	_ = v248
	var v261 float64
	_ = v261
	var v270 float64
	_ = v270
	var v272 int32
	_ = v272
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) float64)(m, v10)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return float64(0)
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 128, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32) float64)(m, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 74, 1))))
	if v25 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v29)
	if v29 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v272 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v272)
	return float64(0)
L7:
	;
	v270 = float64(0)
	goto L9
L8:
	;
	if base.F64_eq(v21, float64(0)) != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	return v270
L10:
	;
	v34 = m.G1
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(372))), 0, 4)))
	goto L13
L11:
	;
	goto L12
L12:
	;
	v52 = base.I64_reinterpret_f64(v21)
	v54 = v52 << (uint(int64(1)) % 64)
	if v54 == int64(0) {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1883, 1))))
	if v38&int32(4) != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2516, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1460, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v37, int32(1), int32(1365), v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L1
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v48 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v48)
	return float64(0)
L17:
	;
	goto L16
L18:
	;
	v270 = v261
	goto L9
L19:
	;
	v71 = v58 << (uint(int64(1)) % 64)
	if base.Ui64(v71) <= base.Ui64(v54) {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	v68 = base.F64_mul(v13, v21)
	v261 = base.F64_div(v68, v68)
	goto L18
L21:
	;
	if base.F64_ne(v21, v21) != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v58 = base.I64_reinterpret_f64(v13)
	v62 = int32(2047)
	v63 = base.I32_wrap_i64(int64(base.Ui64(v58)>>(uint(int64(52))%64))) & v62
	if v63 != v62 {
		goto L19
	} else {
		goto L23
	}
L23:
	;
	goto L20
L24:
	;
	if v54 == v71 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v81 = base.I32_wrap_i64(int64(base.Ui64(v52)>>(uint(int64(52))%64))) & int32(2047)
	if v63 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	v76 = base.F64_mul(v13, float64(0))
	goto L29
L28:
	;
	v76 = v13
	goto L29
L29:
	;
	v261 = v76
	goto L18
L30:
	;
	if v81 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L31:
	;
	v84 = int32(0)
	v86 = v58 << (uint(int64(12)) % 64)
	if int64(0) <= v86 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v120 = v63
	v127 = v58&int64(4503599627370495) | int64(4503599627370496)
	goto L30
L34:
	;
	v90 = v84
	v91 = v86
	goto L37
L35:
	;
	v104 = v84
	goto L36
L36:
	;
	v120 = v104
	v127 = v58 << (uint(base.I64_extend_i32_u(int32(1)-v104)) % 64)
	goto L30
L37:
	;
	v98 = v90 - int32(1)
	v100 = v91 << (uint(int64(1)) % 64)
	if int64(0) <= v100 {
		v90 = v98
		v91 = v100
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v104 = v98
	goto L36
L39:
	;
	goto L38
L40:
	;
	if v165 < v120 {
		goto L50
	} else {
		goto L51
	}
L41:
	;
	v130 = int32(0)
	v132 = v52 << (uint(int64(12)) % 64)
	if int64(0) <= v132 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	v165 = v81
	v173 = v52&int64(4503599627370495) | int64(4503599627370496)
	goto L40
L44:
	;
	v135 = v130
	v138 = v132
	goto L47
L45:
	;
	v149 = v130
	goto L46
L46:
	;
	v165 = v149
	v173 = v52 << (uint(base.I64_extend_i32_u(int32(1)-v149)) % 64)
	goto L40
L47:
	;
	v144 = v135 - int32(1)
	v146 = v138 << (uint(int64(1)) % 64)
	if int64(0) <= v146 {
		v135 = v144
		v138 = v146
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v149 = v144
	goto L46
L49:
	;
	goto L48
L50:
	;
	v176 = v120
	v177 = v127
	goto L53
L51:
	;
	v197 = v120
	v198 = v127
	goto L52
L52:
	;
	v204 = v198 - v173
	if v204 < int64(0) {
		v211 = v198
		goto L59
	} else {
		goto L60
	}
L53:
	;
	v183 = v177 - v173
	if v183 < int64(0) {
		v190 = v177
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v197 = v165
	v198 = v192
	goto L52
L55:
	;
	v192 = v190 << (uint(int64(1)) % 64)
	v194 = v176 - int32(1)
	if v165 < v194 {
		v176 = v194
		v177 = v192
		goto L53
	} else {
		goto L58
	}
L56:
	;
	if v183 != int64(0) {
		v190 = v183
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v261 = base.F64_mul(v13, float64(0))
	goto L18
L58:
	;
	goto L54
L59:
	;
	if base.Ui64(int64(4503599627370495)) < base.Ui64(v211) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	if v204 != int64(0) {
		v211 = v204
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v261 = base.F64_mul(v13, float64(0))
	goto L18
L62:
	;
	if int32(0) < v229 {
		goto L69
	} else {
		goto L70
	}
L63:
	;
	v229 = v197
	v231 = v211
	goto L62
L64:
	;
	goto L65
L65:
	;
	v215 = v197
	v216 = v211
	goto L66
L66:
	;
	v223 = v215 - int32(1)
	v227 = v216 << (uint(int64(1)) % 64)
	if base.Ui64(v216) < base.Ui64(int64(2251799813685248)) {
		v215 = v223
		v216 = v227
		goto L66
	} else {
		goto L68
	}
L67:
	;
	v229 = v223
	v231 = v227
	goto L62
L68:
	;
	goto L67
L69:
	;
	v248 = v231 - int64(4503599627370496) | base.I64_extend_i32_u(v229)<<(uint(int64(52))%64)
	goto L71
L70:
	;
	v248 = int64(base.Ui64(v231) >> (uint(base.I64_extend_i32_u(int32(1)-v229)) % 64))
	goto L71
L71:
	;
	v261 = base.F64_reinterpret_i64(v248 | v58&int64(-9223372036854775807-1))
	goto L18
}
func F__ZN13Item_func_modC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v7 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = int32(0)
	v12 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 1))) = uint8(v12)
	v14 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 8))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 120, 8))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4))) = v7 + int32(88)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))))
	v27 = v25 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))) = uint16(v27)
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	v31 = v29 | v30
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 70, 2))) = uint16(v31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(128))), 0, 4))) = int32(18769848)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(18522012)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16375676)
	return v7
}
func F__ZN13Item_func_neg10decimal_opEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	v4 = m.G0
	v6 = v4 + int32(-64)
	m.G0 = v6
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = F__ZN4VDecC2EP4Item(m, v4+int32(-60), v11)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v18 = base.B2i32(v16 == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v18)
	if v16 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v6 - int32(-64)
	return v100
L4:
	;
	v100 = int32(0)
	goto L3
L5:
	;
	goto L6
L6:
	;
	if v16 != l1 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v24
	v26 = int32(0)
	base.Simd_p_fx0(m, v16, l1)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v32
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v34
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v36
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v38
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v40
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = v42
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v44
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))) = v46
	goto L9
L8:
	;
	goto L9
L9:
	;
	v52 = int32(0)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v52 < v58 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v93 != 0 {
		goto L23
	} else {
		goto L24
	}
L11:
	;
	v61 = int32(8)
	goto L13
L12:
	;
	v61 = v52
	goto L13
L13:
	;
	v64 = base.I32_div_s(v61+v58, int32(9))
	v69 = int32(0)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v69 < v70 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v73 = int32(8)
	goto L16
L15:
	;
	v73 = v69
	goto L16
L16:
	;
	v76 = base.I32_div_s(v73+v70, int32(9))
	v81 = v55
	goto L17
L17:
	;
	if base.Ui32(v55+v64<<(uint(int32(2))%32)+v76<<(uint(int32(2))%32)) <= base.Ui32(v81) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v93 = int32(0)
	goto L10
L19:
	;
	v93 = int32(1)
	goto L10
L20:
	;
	goto L21
L21:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	if v85 == int32(0) {
		v81 = v81 + int32(4)
		goto L17
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	v97 = v52
	goto L25
L24:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	v97 = v94 ^ int32(1)
	goto L25
L25:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v97)
	v100 = l1
	goto L3
}
func F__ZN13Item_str_func10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	v4 = F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1882, 1))))
		if v8&int32(96) != 0 {
			v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v13 = v11 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v13)
		} else {
		}
		return v4
	}
}
func F__ZN13Item_sum_rank17setup_window_funcEP3THDP11Window_spec(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	v8 = m.G0
	v10 = F__Znwm(m, int32(16))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v18 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v23 = v18
	goto L6
L4:
	;
	goto L5
L5:
	;
	v86 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v86)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v10
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 896, 4)))
	m.T0[v90].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L1
	} else {
		goto L27
	}
L6:
	;
	goto L8
L7:
	;
	goto L5
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v29 = F__Z15new_Cached_itemP3THDP4Itemb(m, l1, v27, int32(1))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L16
L10:
	;
	v31 = int32(m.ExcTag)
	v32 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	if v10 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L9
L12:
	;
	{
		m.ExcTag = uint32(v31)
		m.ExcVals[0] = uint64(v32)
		m.ExcPending = 1
	}
	goto L1
L13:
	;
	F_dlfree(m, v10)
	mBase = m.M
	goto L12
L14:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v38 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v42 = F_malloc_usable_size(m, v10)
	mBase = m.M
	v45 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v42))
	goto L13
L16:
	;
	v48 = m.G1
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
	goto L19
L17:
	;
	if v53 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L1
	} else {
		goto L21
	}
L19:
	;
	v53 = F_thd_alloc(m, v51, int32(8))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L22:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v78 != 0 {
		v23 = v78
		goto L6
	} else {
		goto L26
	}
L23:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(0)
	goto L22
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(18586424)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v53
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v72
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v74 + int32(1)
	goto L22
L26:
	;
	goto L7
L27:
	;
	return
}
