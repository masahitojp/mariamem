package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN22Item_datetime_typecastC2EP3THDP4Itemt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v11 int64
	_ = v11
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v4 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v5 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 96, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 112, 1))) = uint8(v5)
	v11 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 104, 8))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 120, 8))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 84, 4))) = v4 + int32(88)
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 68, 2))))
	v23 = v21 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 68, 2))) = uint16(v23)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	v26 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 2))) = uint16(v26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(16675576)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 70, 2))) = uint16(v25)
	return v4
}
func F__ZN22Item_field_assoc_array19element_addr_by_keyEP3THDPP4ItemP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 900, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 612, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32, int32, int32) int32)(m, v7, l1, l3)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			return v13
		}
	}
}
func F__ZN22Item_func_conv_charset18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int64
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
	var v14 int64
	_ = v14
	var v19 int32
	_ = v19
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v6 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4))))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4)))
	v12 = base.I32_div_u_s(v9, v11)
	v14 = v6 * base.I64_extend_i32_u(v12)
	if base.I32_wrap_i64(int64(base.Ui64(v14)>>(uint(int64(32))%64))) != 0 {
		v19 = int32(-1)
	} else {
		v19 = base.I32_wrap_i64(v14)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v19
	return int32(0)
}
func F__ZN22Item_func_conv_charset7val_intEv(m *base.Module, l0 int32) int64 {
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
	var v18 int64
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
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 92, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int64(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v8)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int64(0)
		} else {
			if v14 == int32(0) {
				v18 = F__ZN13Item_str_func7val_intEv(m, l0)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int64(0)
				} else {
					return v18
				}
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 132, 4)))
				v25 = m.T0[v24].(func(*base.Module, int32) int64)(m, v22)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int64(0)
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 74, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v29)
					if v29 != 0 {
						v32 = int64(0)
					} else {
						v32 = v25
					}
					return v32
				}
			}
		}
	}
}
func F__ZN22Item_func_conv_charsetC2EP3THDP4ItemPK15charset_info_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int64
	_ = v71
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130, v130__h uint64
	_, _ = v130, v130__h
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	v5 = int32(0)
	v9 = m.G0
	v10 = int32(32)
	v11 = v9 - v10
	m.G0 = v11
	v13 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v13
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v5)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v5
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v13
	v29, v29__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, v10, v29, v29__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(-72057594037927932)
	v36 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v36)
	if v22&int32(4096) != 0 {
		v42 = int32(223)
	} else {
		v42 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v42
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v45
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v45
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l0
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2320, 4)))
	if v52 == int32(0) {
	} else {
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 560, 4)))
		v56 = int32(1)
		if base.Ui32(v56) < base.Ui32(v55-v56) {
		} else {
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 512, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 512, 4))) = v60 + int32(1)
		}
	}
	v64 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v64
	v67 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v67
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v64)
	v71 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = l0 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16362360)
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v83 = v81 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v83)
	v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	v86 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v86)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v85)
	v89 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16585300)
	v93, v93__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(136), v93, v93__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 2))) = uint16(v67)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if l3 == v89 {
		v103 = int32(2)
	} else {
		v103 = int32(4)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l3
	if v98&int32(4096) != 0 {
		v110 = int32(223)
	} else {
		v110 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v110
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 284, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		v175 = int32(m.ExcTag)
		v176 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v11
		F__ZN6StringD2Ev(m, l0+int32(132))
		mBase = m.M
		v182 = m.ExcPending
		if v182 != 0 {
		} else {
			v183 = F__ZN16Item_basic_valueD2Ev(m, l0)
			mBase = m.M
			v184 = m.ExcPending
			if v184 != 0 {
			} else {
				{
					m.ExcTag = uint32(v175)
					m.ExcVals[0] = uint64(v176)
					m.ExcPending = 1
				}
			}
		}
		return int32(0)
	} else {
		if v116 == int32(0) {
			v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v214 = v120
			v216 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v216)
			if l3 == int32(18521900) {
				v241 = v64
			} else {
				v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
				v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 12, 4)))
				if v221 == int32(18521900) {
					v241 = v64
				} else {
					v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
					if v224&int32(128) != 0 {
						v241 = v64
					} else {
						v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 20, 4)))
						if v228&int32(-224) != 0 {
							v241 = int32(0)
						} else {
							v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 4)))
							v241 = base.B2i32(v224&int32(8192) == int32(0)) | base.B2i32(base.Ui32(int32(1)) < base.Ui32(v235))
						}
					}
				}
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v241)
			m.G0 = v11 + int32(32)
			return l0
		} else {
			v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 800, 4)))
			v123 = m.T0[v122].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v124 = m.ExcPending
			if v124 != 0 {
				v175 = int32(m.ExcTag)
				v176 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				F__ZN6StringD2Ev(m, l0+int32(132))
				mBase = m.M
				v182 = m.ExcPending
				if v182 != 0 {
				} else {
					v183 = F__ZN16Item_basic_valueD2Ev(m, l0)
					mBase = m.M
					v184 = m.ExcPending
					if v184 != 0 {
					} else {
						{
							m.ExcTag = uint32(v175)
							m.ExcVals[0] = uint64(v176)
							m.ExcPending = 1
						}
					}
				}
				return int32(0)
			} else {
				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				if v123 != 0 {
					v214 = v125
					v216 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v216)
					if l3 == int32(18521900) {
						v241 = v64
					} else {
						v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
						v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 12, 4)))
						if v221 == int32(18521900) {
							v241 = v64
						} else {
							v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
							if v224&int32(128) != 0 {
								v241 = v64
							} else {
								v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 20, 4)))
								if v228&int32(-224) != 0 {
									v241 = int32(0)
								} else {
									v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 4)))
									v241 = base.B2i32(v224&int32(8192) == int32(0)) | base.B2i32(base.Ui32(int32(1)) < base.Ui32(v235))
								}
							}
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v241)
					m.G0 = v11 + int32(32)
					return l0
				} else {
					v126 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v126
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(18521900)
					v130, v130__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v11, int32(8), v130, v130__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 2))) = uint16(v126)
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 148, 4)))
					v140 = m.T0[v139].(func(*base.Module, int32, int32) int32)(m, v135, v11+int32(4))
					mBase = m.M
					v141 = m.ExcPending
					if v141 != 0 {
						v154 = int32(m.ExcTag)
						v155 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
						if v158 == int32(1) {
							v161 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v161)
							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							F_my_free(m, v163)
							mBase = m.M
							v165 = m.ExcPending
							if v165 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v171 = m.ExcPending
								if v171 != 0 {
									v175 = int32(m.ExcTag)
									v176 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									F__ZN6StringD2Ev(m, l0+int32(132))
									mBase = m.M
									v182 = m.ExcPending
									if v182 != 0 {
									} else {
										v183 = F__ZN16Item_basic_valueD2Ev(m, l0)
										mBase = m.M
										v184 = m.ExcPending
										if v184 != 0 {
										} else {
											{
												m.ExcTag = uint32(v175)
												m.ExcVals[0] = uint64(v176)
												m.ExcPending = 1
											}
										}
									}
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v154)
									m.ExcVals[0] = uint64(v155)
									m.ExcPending = 1
								}
								v175 = int32(m.ExcTag)
								v176 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								F__ZN6StringD2Ev(m, l0+int32(132))
								mBase = m.M
								v182 = m.ExcPending
								if v182 != 0 {
								} else {
									v183 = F__ZN16Item_basic_valueD2Ev(m, l0)
									mBase = m.M
									v184 = m.ExcPending
									if v184 != 0 {
									} else {
										{
											m.ExcTag = uint32(v175)
											m.ExcVals[0] = uint64(v176)
											m.ExcPending = 1
										}
									}
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v154)
								m.ExcVals[0] = uint64(v155)
								m.ExcPending = 1
							}
							v175 = int32(m.ExcTag)
							v176 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							F__ZN6StringD2Ev(m, l0+int32(132))
							mBase = m.M
							v182 = m.ExcPending
							if v182 != 0 {
							} else {
								v183 = F__ZN16Item_basic_valueD2Ev(m, l0)
								mBase = m.M
								v184 = m.ExcPending
								if v184 != 0 {
								} else {
									{
										m.ExcTag = uint32(v175)
										m.ExcVals[0] = uint64(v176)
										m.ExcPending = 1
									}
								}
							}
							return int32(0)
						}
					} else {
						if v140 == int32(0) {
							v189 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v189)
							v192 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v192
							v194 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v194)
							v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(base.B2i32(v196 == v192))
							v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
							if v200 != v194 {
								m.G0 = v11 + int32(32)
								return l0
							} else {
								v203 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v203)
								v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								F_my_free(m, v205)
								mBase = m.M
								v207 = m.ExcPending
								if v207 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v213 = m.ExcPending
									if v213 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v11 + int32(32)
									return l0
								}
							}
						} else {
							v144 = int32(28)
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
							v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 8, 4)))
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
							v151 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, l0+v144, v146, v147, v148, l3, v11+v144)
							mBase = m.M
							v152 = m.ExcPending
							if v152 != 0 {
								v154 = int32(m.ExcTag)
								v155 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
								if v158 == int32(1) {
									v161 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v161)
									v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									F_my_free(m, v163)
									mBase = m.M
									v165 = m.ExcPending
									if v165 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v171 = m.ExcPending
										if v171 != 0 {
											v175 = int32(m.ExcTag)
											v176 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v11
											F__ZN6StringD2Ev(m, l0+int32(132))
											mBase = m.M
											v182 = m.ExcPending
											if v182 != 0 {
											} else {
												v183 = F__ZN16Item_basic_valueD2Ev(m, l0)
												mBase = m.M
												v184 = m.ExcPending
												if v184 != 0 {
												} else {
													{
														m.ExcTag = uint32(v175)
														m.ExcVals[0] = uint64(v176)
														m.ExcPending = 1
													}
												}
											}
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v154)
											m.ExcVals[0] = uint64(v155)
											m.ExcPending = 1
										}
										v175 = int32(m.ExcTag)
										v176 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										F__ZN6StringD2Ev(m, l0+int32(132))
										mBase = m.M
										v182 = m.ExcPending
										if v182 != 0 {
										} else {
											v183 = F__ZN16Item_basic_valueD2Ev(m, l0)
											mBase = m.M
											v184 = m.ExcPending
											if v184 != 0 {
											} else {
												{
													m.ExcTag = uint32(v175)
													m.ExcVals[0] = uint64(v176)
													m.ExcPending = 1
												}
											}
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v154)
										m.ExcVals[0] = uint64(v155)
										m.ExcPending = 1
									}
									v175 = int32(m.ExcTag)
									v176 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									F__ZN6StringD2Ev(m, l0+int32(132))
									mBase = m.M
									v182 = m.ExcPending
									if v182 != 0 {
									} else {
										v183 = F__ZN16Item_basic_valueD2Ev(m, l0)
										mBase = m.M
										v184 = m.ExcPending
										if v184 != 0 {
										} else {
											{
												m.ExcTag = uint32(v175)
												m.ExcVals[0] = uint64(v176)
												m.ExcPending = 1
											}
										}
									}
									return int32(0)
								}
							} else {
								if v151 == int32(0) {
								} else {
									v189 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v189)
								}
								v192 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v192
								v194 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v194)
								v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(base.B2i32(v196 == v192))
								v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
								if v200 != v194 {
									m.G0 = v11 + int32(32)
									return l0
								} else {
									v203 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v203)
									v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									F_my_free(m, v205)
									mBase = m.M
									v207 = m.ExcPending
									if v207 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v213 = m.ExcPending
										if v213 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v11 + int32(32)
										return l0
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
func F__ZN22Item_func_current_path18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(32767)
	return int32(0)
}
func F__ZN22Item_func_current_user25check_vcol_func_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 884, 4)))
	m.T0[v13].(func(*base.Module, int32, int32))(m, v6+int32(8), l0)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
		v19 = int32(4)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v21 | v19
		if base.Ui32(v21) < base.Ui32(v19) {
			if v18 != 0 {
				v26 = v18
			} else {
				v26 = int32(8953159)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v26
		} else {
		}
		m.G0 = v6 + int32(16)
		return int32(0)
	}
}
func F__ZN22Item_func_current_userC2EP3THDP23Name_resolution_context(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int64
	_ = v10
	var v12 int32
	_ = v12
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	v4 = int32(0)
	v6 = m.G0
	v7 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16563056)
	v10 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 120, 8))) = v10
	v12 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 1))) = uint8(v12)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 8))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 8))) = v10
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 70, 2))) = uint16(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(3)
	v24 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 2))) = uint16(v24)
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))))
	v28 = v26 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))) = uint16(v28)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406108, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16565848)
	if v33&int32(4096) != 0 {
		v40 = int32(223)
	} else {
		v40 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v40
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 1))))
	if v42 == int32(1) {
		v45 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 1))) = uint8(v45)
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
		F_my_free(m, v47)
		mBase = m.M
		v49 = m.ExcPending
		if v49 != 0 {
			v50 = int32(m.ExcTag)
			v51 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			v54 = F__ZN16Item_basic_valueD2Ev(m, v7)
			mBase = m.M
			v57 = m.ExcPending
			if v57 != 0 {
			} else {
				{
					m.ExcTag = uint32(v50)
					m.ExcVals[0] = uint64(v51)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = int32(8953159)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16566776)
			return v7
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = int32(8953159)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = v31
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16566776)
		return v7
	}
}
func F__ZN22Item_func_dyncol_check8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int64
	_ = v54
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v216 int32
	_ = v216
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int64
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v345 int64
	_ = v345
	var v350 int32
	_ = v350
	var v361 int64
	_ = v361
	var v362 int64
	_ = v362
	var v363 int64
	_ = v363
	var v365 int32
	_ = v365
	var v370 int64
	_ = v370
	var v374 int32
	_ = v374
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v510 int32
	_ = v510
	var v517 int32
	_ = v517
	var v524 int32
	_ = v524
	var v527, v527__h uint64
	_, _ = v527, v527__h
	var v528 int32
	_ = v528
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v691 int32
	_ = v691
	var v711 int32
	_ = v711
	var v729 int32
	_ = v729
	var v730 int64
	_ = v730
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v771 int32
	_ = v771
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v805 int32
	_ = v805
	v2 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(128)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 8))) = int64(343597383760)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 2))) = uint16(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v20 + int32(48)
	goto L4
L1:
	;
	v792 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 1))))
	if v792 == int32(1) {
		goto L155
	} else {
		goto L156
	}
L2:
	;
	v771 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v771)
	v791 = int32(0)
	goto L1
L3:
	;
	v750 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v750)
	v791 = base.B2i32(v691 == v750)
	goto L1
L4:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 148, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32, int32) int32)(m, v34, v20+int32(24))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v729 = int32(m.ExcTag)
	v730 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	v733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 1))))
	if v733 == int32(1) {
		goto L146
	} else {
		goto L147
	}
L7:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 74, 1))))
	if v43 != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v44
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v46
	v48 = m.G0
	v50 = v48 - int32(192)
	m.G0 = v50
	v52 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 112, 4))) = v52
	v54 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 104, 8))) = v54
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 96, 8))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 92, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 88, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 76, 4))) = v52
	v65 = v20 + int32(8)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	if v66 == v52 {
		v691 = v2
		goto L9
	} else {
		goto L10
	}
L9:
	;
	m.G0 = v50 + int32(192)
	if int32(-2) < v691 {
		goto L3
	} else {
		goto L144
	}
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 176, 8))) = int64(0)
	v71, v71__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v50, int32(160), v71, v71__h)
	base.Simd_p_v128_store(m, v50, int32(144), v71, v71__h)
	base.Simd_p_v128_store(m, v50, int32(128), v71, v71__h)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if base.Ui32(int32(7)) < base.Ui32(v81) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v691 = int32(-1)
	goto L9
L12:
	;
	goto L13
L13:
	;
	v86 = base.B2i32(base.Ui32(int32(3)) < base.Ui32(v81))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 152, 4))) = v86
	v89 = v86 * int32(48)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16215600, 4)))
	if base.Ui32(v66) < base.Ui32(v90) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v691 = int32(-1)
	goto L9
L15:
	;
	goto L16
L16:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	v96 = v93&int32(3) + v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 132, 4))) = v96 + int32(1)
	v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 1, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 156, 4))) = v100
	if base.Ui32(int32(4)) <= base.Ui32(v81) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 3, 2))))
	v105 = v104
	goto L19
L18:
	;
	v105 = v2
	goto L19
L19:
	;
	v107 = v96 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 136, 4))) = v107
	v109 = v107 * v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 140, 4))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 144, 4))) = v105
	v113 = v90 + v109 + v105
	if base.Ui32(v66) < base.Ui32(v113) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v691 = int32(-1)
	goto L9
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 148, 4))) = v66 - v113
	v118 = v80 + v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 116, 4))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 160, 4))) = v118
	v126 = base.B2i32(base.Ui32(int32(3)) < base.Ui32(v81))
	if base.Ui32(int32(3)) < base.Ui32(v81) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v127 = v50 + int32(104)
	goto L25
L24:
	;
	v127 = v50 + int32(92)
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 84, 4))) = v127
	if base.Ui32(int32(3)) < base.Ui32(v81) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v133 = v50 + int32(96)
	goto L28
L27:
	;
	v133 = v50 + int32(88)
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 80, 4))) = v133
	v135 = v118 + v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 120, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 124, 4))) = v135 + v105
	if v100 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v691 = int32(0)
	goto L9
L30:
	;
	goto L31
L31:
	;
	v143 = v89 + int32(16215600)
	v144 = int32(0)
	v151 = v118
	v152 = v144
	v154 = v107
	v155 = v144
	v156 = v144
	v158 = v144
	goto L32
L32:
	;
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 2))))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 152, 4)))
	if v166 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 160, 4))) = v251
	if v249 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L34:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 132, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 44, 4)))
	v200 = m.T0[v199].(func(*base.Module, int32, int32, int32, int32) int32)(m, v50+int32(76), v50+int32(112), v151+int32(2), v198)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L6
	} else {
		goto L49
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 92, 4))) = v165
	v189 = v156
	goto L34
L36:
	;
	goto L37
L37:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 144, 4)))
	if base.Ui32(v170) < base.Ui32(v165) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v691 = int32(-1)
	goto L9
L39:
	;
	goto L40
L40:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 104, 4))) = v173 + v165
	v176 = v151 + v154
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 116, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 140, 4)))
	if v176 == v177+v178 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 108, 4))) = v186 - v165
	v189 = v165
	goto L34
L42:
	;
	v186 = v170
	goto L41
L43:
	;
	goto L44
L44:
	;
	v181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 2))))
	if base.Ui32(v181) < base.Ui32(v165) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v691 = int32(-1)
	goto L9
L46:
	;
	goto L47
L47:
	;
	if base.Ui32(v181) <= base.Ui32(v170) {
		v186 = v181
		goto L41
	} else {
		goto L48
	}
L48:
	;
	v691 = int32(-1)
	goto L9
L49:
	;
	if v200 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v691 = int32(-1)
	goto L9
L51:
	;
	goto L52
L52:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 112, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 148, 4)))
	if base.Ui32(v204) < base.Ui32(v203) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v691 = int32(-1)
	goto L9
L54:
	;
	goto L55
L55:
	;
	if v152 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	if base.Ui32(v203) < base.Ui32(v155) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	v237 = v203
	goto L58
L58:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 88, 4))) = v238
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 96, 8))) = v240
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 136, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 160, 4)))
	v244 = v242 + v243
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 160, 4))) = v244
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 76, 4)))
	v248 = v158 + int32(1)
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 156, 4)))
	if base.Ui32(v248) < base.Ui32(v249) {
		v151 = v244
		v152 = v246
		v154 = v242
		v155 = v237
		v156 = v189
		v158 = v248
		goto L32
	} else {
		goto L76
	}
L59:
	;
	v691 = int32(-1)
	goto L9
L60:
	;
	goto L61
L61:
	;
	if int32(1)<<(uint(v152)%32)&int32(38) != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 20, 4)))
	v231 = m.T0[v230].(func(*base.Module, int32, int32) int32)(m, v50+int32(80), v50+int32(84))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L6
	} else {
		goto L74
	}
L63:
	;
	v216 = base.B2i32(base.Ui32(v152) <= base.Ui32(int32(5)))
	goto L65
L64:
	;
	v216 = int32(0)
	goto L65
L65:
	;
	if v216 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	if v203 == v155 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	if base.Ui32(v156) <= base.Ui32(v189) {
		goto L62
	} else {
		goto L73
	}
L69:
	;
	v691 = int32(-1)
	goto L9
L70:
	;
	goto L71
L71:
	;
	if base.Ui32(v156) <= base.Ui32(v189) {
		goto L62
	} else {
		goto L72
	}
L72:
	;
	v691 = int32(-1)
	goto L9
L73:
	;
	v691 = int32(-1)
	goto L9
L74:
	;
	if int32(0) <= v231 {
		v691 = int32(-1)
		goto L9
	} else {
		goto L75
	}
L75:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 112, 4)))
	v237 = v235
	goto L58
L76:
	;
	goto L33
L77:
	;
	v691 = int32(0)
	goto L9
L78:
	;
	goto L79
L79:
	;
	v257 = v50 + int32(28)
	v259 = v50 + int32(172)
	v261 = v50 + int32(180)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 44, 4)))
	v268 = v251
	v274 = int32(0)
	goto L80
L80:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 132, 4)))
	v284 = m.T0[v262].(func(*base.Module, int32, int32, int32, int32) int32)(m, v261, v259, v268+int32(2), v283)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L6
	} else {
		goto L82
	}
L81:
	;
	v691 = int32(0)
	goto L9
L82:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 136, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 160, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 132, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 152, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291*int32(48))), 16215644, 4)))
	v295 = m.T0[v294].(func(*base.Module, int32, int32, int32, int32) int32)(m, v261, v259, v287+int32(2), v290)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L6
	} else {
		goto L83
	}
L83:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 172, 4)))
	if v295 != 0 {
		v327 = v297
		v329 = int32(-1)
		goto L84
	} else {
		goto L85
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 176, 4))) = v329
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 124, 4)))
	v332 = v331 + v327
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 164, 4))) = v332
	v334 = int32(-1)
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 180, 4)))
	switch v335 - int32(1) {
	case 0:
		goto L96
	case 1:
		goto L104
	case 2:
		goto L103
	case 3:
		goto L102
	case 4:
		goto L97
	case 5:
		goto L101
	case 6:
		goto L100
	case 7:
		goto L99
	case 8:
		goto L98
	default:
		v691 = v334
		goto L9
	}
L85:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 148, 4)))
	if base.Ui32(v300) < base.Ui32(v297) {
		v327 = v297
		v329 = int32(-1)
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v303 = v286 + v287
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 116, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 140, 4)))
	if v303 == v304+v305 {
		v327 = v297
		v329 = v300 - v297
		goto L84
	} else {
		goto L87
	}
L87:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 132, 4)))
	v315 = m.T0[v294].(func(*base.Module, int32, int32, int32, int32) int32)(m, v50+int32(184), v50+int32(188), v303+int32(2), v314)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L6
	} else {
		goto L88
	}
L88:
	;
	if v315 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 172, 4)))
	v327 = v317
	v329 = int32(-1)
	goto L84
L90:
	;
	goto L91
L91:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 188, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 172, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 148, 4)))
	if base.Ui32(v323) < base.Ui32(v320) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v325 = int32(-1)
	goto L94
L93:
	;
	v325 = v320 - v321
	goto L94
L94:
	;
	v327 = v321
	v329 = v325
	goto L84
L95:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 160, 4)))
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 136, 4)))
	v681 = v679 + v680
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 160, 4))) = v681
	v685 = v274 + int32(1)
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 156, 4)))
	if base.Ui32(v685) < base.Ui32(v686) {
		v268 = v681
		v274 = v685
		goto L80
	} else {
		goto L143
	}
L96:
	;
	if base.Ui32(int32(8)) < base.Ui32(v329) {
		v691 = v334
		goto L9
	} else {
		goto L142
	}
L97:
	;
	v656 = F_dynamic_column_decimal_read(m, v50+int32(8), v332, v329)
	mBase = m.M
	v657 = m.ExcPending
	if v657 != 0 {
		goto L6
	} else {
		goto L140
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4))) = v329
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 4))) = int32(18521900)
	goto L95
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 48, 4))) = int32(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 8))) = int64(0)
	switch v329 - int32(3) {
	case 0:
		goto L134
	default:
		v691 = v334
		goto L9
	case 3:
		goto L135
	}
L100:
	;
	v527, v527__h = 0x0, 0x0
	v528 = int32(0)
	base.Simd_p_v128_store(m, v257, v528, v527, v527__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 16, 1))) = uint8(v528)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 48, 4))) = v528
	if v329 != int32(3) {
		v691 = v334
		goto L9
	} else {
		goto L130
	}
L101:
	;
	switch v329 - int32(6) {
	case 0, 3:
		goto L116
	default:
		v691 = v334
		goto L9
	}
L102:
	;
	if v329 == int32(0) {
		v691 = v334
		goto L9
	} else {
		goto L107
	}
L103:
	;
	if v329 == int32(8) {
		goto L95
	} else {
		goto L106
	}
L104:
	;
	if base.Ui32(v329) <= base.Ui32(int32(8)) {
		goto L95
	} else {
		goto L105
	}
L105:
	;
	v691 = v334
	goto L9
L106:
	;
	v691 = v334
	goto L9
L107:
	;
	v345 = int64(0)
	v350 = v332
	v361 = v345
	v362 = v345
	v363 = v345
	goto L108
L108:
	;
	v365 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))))
	v370 = base.I64_extend_i32_u(v365&int32(127))<<(uint(v362)%64) + v363
	if int32(0) <= v365 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v386 = F_get_charset(m, base.I32_wrap_i64(v370), int32(16))
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L6
	} else {
		goto L114
	}
L110:
	;
	goto L109
L111:
	;
	v374 = v350 + int32(1)
	if base.Ui32(v332+v329) <= base.Ui32(v374) {
		v691 = v334
		goto L9
	} else {
		goto L112
	}
L112:
	;
	if base.B2i32(base.Ui64(int64(8)) < base.Ui64(v361)) == int32(0) {
		v350 = v374
		v361 = v361 + int64(1)
		v362 = v362 + int64(7)
		v363 = v370
		goto L108
	} else {
		goto L113
	}
L113:
	;
	v691 = v334
	goto L9
L114:
	;
	if v386 != 0 {
		goto L95
	} else {
		goto L115
	}
L115:
	;
	v691 = int32(-5)
	goto L9
L116:
	;
	v391 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 48, 4))) = v391
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 4))) = v393 & int32(31)
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 1, 1))))
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
	v405 = v397<<(uint(int32(3))%32)&int32(8) | int32(base.Ui32(v402)>>(uint(int32(5))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4))) = v405
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 2, 1))))
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 1, 1))))
	v413 = v407<<(uint(int32(7))%32) | int32(base.Ui32(v410)>>(uint(v391)%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4))) = v413
	if base.Ui32(int32(12)) < base.Ui32(v405) {
		v691 = v334
		goto L9
	} else {
		goto L117
	}
L117:
	;
	if base.Ui32(int32(9999)) < base.Ui32(v413) {
		v691 = v334
		goto L9
	} else {
		goto L118
	}
L118:
	;
	v420 = v50 + int32(8)
	v421 = int32(3)
	v422 = v332 + v421
	switch v329 - v421 - v421 {
	case 0:
		goto L123
	default:
		goto L121
	case 3:
		goto L124
	}
L119:
	;
	if v524 == int32(0) {
		goto L95
	} else {
		goto L129
	}
L120:
	;
	goto L119
L121:
	;
	v517 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 40, 4))) = v517
	v524 = v517
	goto L120
L122:
	;
	if base.Ui32(int32(59)) < base.Ui32(v499) {
		goto L121
	} else {
		goto L125
	}
L123:
	;
	v468 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 32, 4))) = v468
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))))
	v471 = int32(63)
	v472 = v470 & v471
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 28, 4))) = v472
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 1, 1))))
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))))
	v482 = v474<<(uint(int32(2))%32)&int32(60) | int32(base.Ui32(v479)>>(uint(int32(6))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 24, 4))) = v482
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2, 1))))
	v487 = int32(4)
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 1, 1))))
	v492 = v484&v471<<(uint(v487)%32) | int32(base.Ui32(v489)>>(uint(v487)%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 20, 4))) = v492
	v494 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2, 1))))
	v496 = int32(base.Ui32(v494) >> (uint(int32(7)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 36, 1))) = uint8(v496)
	v499 = v472
	v501 = v482
	v502 = v492
	v503 = v468
	goto L122
L124:
	;
	v430 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 2))))
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2, 1))))
	v436 = v430 | v431&int32(15)<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 32, 4))) = v436
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 3, 1))))
	v439 = int32(4)
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 2, 1))))
	v446 = v438<<(uint(v439)%32)&int32(48) | int32(base.Ui32(v443)>>(uint(v439)%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 28, 4))) = v446
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 3, 1))))
	v449 = int32(2)
	v450 = int32(base.Ui32(v448) >> (uint(v449) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 24, 4))) = v450
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 4, 1))))
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 5, 1))))
	v458 = v452 | v453&int32(3)<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 20, 4))) = v458
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 5, 1))))
	v464 = int32(base.Ui32(v460)>>(uint(v449)%32)) & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 36, 1))) = uint8(v464)
	v499 = v446
	v501 = v450
	v502 = v458
	v503 = base.B2i32(base.Ui32(int32(999999)) < base.Ui32(v436))
	goto L122
L125:
	;
	if base.Ui32(int32(59)) < base.Ui32(v501) {
		goto L121
	} else {
		goto L126
	}
L126:
	;
	if base.Ui32(int32(838)) < base.Ui32(v502) {
		goto L121
	} else {
		goto L127
	}
L127:
	;
	v510 = int32(0)
	if v503 == v510 {
		v524 = v510
		goto L120
	} else {
		goto L128
	}
L128:
	;
	goto L121
L129:
	;
	v691 = v334
	goto L9
L130:
	;
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 4))) = v536 & int32(31)
	v540 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 1, 1))))
	v545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
	v548 = v540<<(uint(int32(3))%32)&int32(8) | int32(base.Ui32(v545)>>(uint(int32(5))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4))) = v548
	if base.Ui32(int32(12)) < base.Ui32(v548) {
		v691 = v334
		goto L9
	} else {
		goto L131
	}
L131:
	;
	v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 2, 1))))
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 1, 1))))
	if base.Ui32(v552<<(uint(int32(7))%32)|int32(base.Ui32(v555)>>(uint(int32(1))%32))) <= base.Ui32(int32(9999)) {
		goto L95
	} else {
		goto L132
	}
L132:
	;
	v691 = v334
	goto L9
L133:
	;
	if base.Ui32(int32(59)) < base.Ui32(v638) {
		v691 = v334
		goto L9
	} else {
		goto L136
	}
L134:
	;
	v607 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 4))) = v607
	v609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
	v610 = int32(63)
	v611 = v609 & v610
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 36, 4))) = v611
	v613 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 1, 1))))
	v618 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
	v621 = v613<<(uint(int32(2))%32)&int32(60) | int32(base.Ui32(v618)>>(uint(int32(6))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4))) = v621
	v623 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 2, 1))))
	v626 = int32(4)
	v628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 1, 1))))
	v631 = v623&v610<<(uint(v626)%32) | int32(base.Ui32(v628)>>(uint(v626)%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 4))) = v631
	v633 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 2, 1))))
	v635 = int32(base.Ui32(v633) >> (uint(int32(7)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 44, 1))) = uint8(v635)
	v638 = v611
	v639 = v621
	v640 = v631
	v642 = v607
	goto L133
L135:
	;
	v569 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 2))))
	v570 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 2, 1))))
	v575 = v569 | v570&int32(15)<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 4))) = v575
	v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 3, 1))))
	v578 = int32(4)
	v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 2, 1))))
	v585 = v577<<(uint(v578)%32)&int32(48) | int32(base.Ui32(v582)>>(uint(v578)%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 36, 4))) = v585
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 3, 1))))
	v588 = int32(2)
	v589 = int32(base.Ui32(v587) >> (uint(v588) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4))) = v589
	v591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 4, 1))))
	v592 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 5, 1))))
	v597 = v591 | v592&int32(3)<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 4))) = v597
	v599 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 5, 1))))
	v603 = int32(base.Ui32(v599)>>(uint(v588)%32)) & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 44, 1))) = uint8(v603)
	v638 = v585
	v639 = v589
	v640 = v597
	v642 = base.B2i32(base.Ui32(int32(999999)) < base.Ui32(v575))
	goto L133
L136:
	;
	if base.Ui32(int32(59)) < base.Ui32(v639) {
		v691 = v334
		goto L9
	} else {
		goto L137
	}
L137:
	;
	if base.Ui32(int32(838)) < base.Ui32(v640) {
		v691 = v334
		goto L9
	} else {
		goto L138
	}
L138:
	;
	if v642 == int32(0) {
		goto L95
	} else {
		goto L139
	}
L139:
	;
	v691 = v334
	goto L9
L140:
	;
	if v656 == int32(0) {
		goto L95
	} else {
		goto L141
	}
L141:
	;
	v691 = v656
	goto L9
L142:
	;
	goto L95
L143:
	;
	goto L81
L144:
	;
	F__Z28dynamic_column_error_message23enum_dyncol_func_result(m, v691)
	mBase = m.M
	v711 = m.ExcPending
	if v711 != 0 {
		goto L6
	} else {
		goto L145
	}
L145:
	;
	goto L2
L146:
	;
	v736 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 1))) = uint8(v736)
	goto L149
L147:
	;
	goto L148
L148:
	;
	{
		m.ExcTag = uint32(v729)
		m.ExcVals[0] = uint64(v730)
		m.ExcPending = 1
	}
	goto L153
L149:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	F_my_free(m, v738)
	mBase = m.M
	v740 = m.ExcPending
	if v740 != 0 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	goto L148
L151:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v748 = m.ExcPending
	if v748 != 0 {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	goto L150
L153:
	;
	return int32(0)
L154:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L155:
	;
	v795 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 1))) = uint8(v795)
	goto L158
L156:
	;
	goto L157
L157:
	;
	m.G0 = v20 + int32(128)
	return v791
L158:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	F_my_free(m, v797)
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	goto L157
L160:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v805 = m.ExcPending
	if v805 != 0 {
		goto L153
	} else {
		goto L162
	}
L161:
	;
	goto L159
L162:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN22Item_func_format_bytes13val_str_asciiEP6String(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v15 int32
	_ = v15
	var v16 float64
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 float64
	_ = v27
	var v33 float64
	_ = v33
	var v36 float64
	_ = v36
	var v40 float64
	_ = v40
	var v44 float64
	_ = v44
	var v48 float64
	_ = v48
	var v52 float64
	_ = v52
	var v58 float64
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 float64
	_ = v62
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 128, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) float64)(m, v13)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v22)
		v24 = int32(0)
		if v22 == v24 {
			v27 = float64(1.152921504606847e+18)
			v33 = base.F64_mul(base.F64_div(base.F64_abs(v16), float64(1023.995)), float64(1024))
			if base.F64_ge(v33, v27) != 0 {
				v58 = v27
				v59 = int32(8796984)
				v61 = l0 + int32(152)
				v62 = base.F64_div(v16, v58)
				if base.F64_ge(base.F64_abs(v62), float64(100000)) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v59
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v62
					v72 = F_snprintf(m, v61, int32(14), int32(8511671), v10+int32(32))
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						v96 = v72
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v96
						v100 = l0 + int32(168)
						m.G0 = v10 + int32(48)
						return v100
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v59
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v62
					v80 = F_snprintf(m, v61, int32(14), int32(8510287), v10+int32(16))
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						return int32(0)
					} else {
						v96 = v80
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v96
						v100 = l0 + int32(168)
						m.G0 = v10 + int32(48)
						return v100
					}
				}
			} else {
				v36 = float64(1.125899906842624e+15)
				if base.F64_ge(v33, v36) != 0 {
					v58 = v36
					v59 = int32(8796655)
					v61 = l0 + int32(152)
					v62 = base.F64_div(v16, v58)
					if base.F64_ge(base.F64_abs(v62), float64(100000)) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v59
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v62
						v72 = F_snprintf(m, v61, int32(14), int32(8511671), v10+int32(32))
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							return int32(0)
						} else {
							v96 = v72
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v96
							v100 = l0 + int32(168)
							m.G0 = v10 + int32(48)
							return v100
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v59
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v62
						v80 = F_snprintf(m, v61, int32(14), int32(8510287), v10+int32(16))
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							return int32(0)
						} else {
							v96 = v80
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v96
							v100 = l0 + int32(168)
							m.G0 = v10 + int32(48)
							return v100
						}
					}
				} else {
					v40 = float64(1.099511627776e+12)
					if base.F64_ge(v33, v40) != 0 {
						v58 = v40
						v59 = int32(8796651)
						v61 = l0 + int32(152)
						v62 = base.F64_div(v16, v58)
						if base.F64_ge(base.F64_abs(v62), float64(100000)) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v59
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v62
							v72 = F_snprintf(m, v61, int32(14), int32(8511671), v10+int32(32))
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								return int32(0)
							} else {
								v96 = v72
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v96
								v100 = l0 + int32(168)
								m.G0 = v10 + int32(48)
								return v100
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v59
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v62
							v80 = F_snprintf(m, v61, int32(14), int32(8510287), v10+int32(16))
							mBase = m.M
							v81 = m.ExcPending
							if v81 != 0 {
								return int32(0)
							} else {
								v96 = v80
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v96
								v100 = l0 + int32(168)
								m.G0 = v10 + int32(48)
								return v100
							}
						}
					} else {
						v44 = float64(1.073741824e+09)
						if base.F64_ge(v33, v44) != 0 {
							v58 = v44
							v59 = int32(8796980)
							v61 = l0 + int32(152)
							v62 = base.F64_div(v16, v58)
							if base.F64_ge(base.F64_abs(v62), float64(100000)) != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v59
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v62
								v72 = F_snprintf(m, v61, int32(14), int32(8511671), v10+int32(32))
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
									return int32(0)
								} else {
									v96 = v72
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v96
									v100 = l0 + int32(168)
									m.G0 = v10 + int32(48)
									return v100
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v59
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v62
								v80 = F_snprintf(m, v61, int32(14), int32(8510287), v10+int32(16))
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									return int32(0)
								} else {
									v96 = v80
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v96
									v100 = l0 + int32(168)
									m.G0 = v10 + int32(48)
									return v100
								}
							}
						} else {
							v48 = float64(1.048576e+06)
							if base.F64_ge(v33, v48) != 0 {
								v58 = v48
								v59 = int32(8796860)
								v61 = l0 + int32(152)
								v62 = base.F64_div(v16, v58)
								if base.F64_ge(base.F64_abs(v62), float64(100000)) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v59
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v62
									v72 = F_snprintf(m, v61, int32(14), int32(8511671), v10+int32(32))
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return int32(0)
									} else {
										v96 = v72
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v96
										v100 = l0 + int32(168)
										m.G0 = v10 + int32(48)
										return v100
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v59
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v62
									v80 = F_snprintf(m, v61, int32(14), int32(8510287), v10+int32(16))
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
										return int32(0)
									} else {
										v96 = v80
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v96
										v100 = l0 + int32(168)
										m.G0 = v10 + int32(48)
										return v100
									}
								}
							} else {
								v52 = float64(1024)
								if base.F64_ge(v33, v52) == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(8485048)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = base.I32_trunc_sat_f64_s(v16)
									v90 = F_snprintf(m, l0+int32(152), int32(14), int32(8511945), v10)
									mBase = m.M
									v91 = m.ExcPending
									if v91 != 0 {
										return int32(0)
									} else {
										v96 = v90
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v96
										v100 = l0 + int32(168)
										m.G0 = v10 + int32(48)
										return v100
									}
								} else {
									v58 = v52
									v59 = int32(8796976)
									v61 = l0 + int32(152)
									v62 = base.F64_div(v16, v58)
									if base.F64_ge(base.F64_abs(v62), float64(100000)) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v59
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v62
										v72 = F_snprintf(m, v61, int32(14), int32(8511671), v10+int32(32))
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											return int32(0)
										} else {
											v96 = v72
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v96
											v100 = l0 + int32(168)
											m.G0 = v10 + int32(48)
											return v100
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v59
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v62
										v80 = F_snprintf(m, v61, int32(14), int32(8510287), v10+int32(16))
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
											return int32(0)
										} else {
											v96 = v80
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v96
											v100 = l0 + int32(168)
											m.G0 = v10 + int32(48)
											return v100
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v100 = v24
			m.G0 = v10 + int32(48)
			return v100
		}
	}
}
func F__ZN22Item_func_get_user_var18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v77 int64
	_ = v77
	var v78 int64
	_ = v78
	var v80 int32
	_ = v80
	var v83 int64
	_ = v83
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v140 int64
	_ = v140
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v163 int32
	_ = v163
	var v167 int64
	_ = v167
	var v169 int64
	_ = v169
	var v177, v177__h uint64
	_, _ = v177, v177__h
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int64
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v296 int64
	_ = v296
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v348 int64
	_ = v348
	var v350 int64
	_ = v350
	var v355 int32
	_ = v355
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v370 int64
	_ = v370
	var v371 int32
	_ = v371
	var v375 int64
	_ = v375
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v430 int64
	_ = v430
	var v431 int32
	_ = v431
	var v435 int64
	_ = v435
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v475 int32
	_ = v475
	v12 = m.G0
	v14 = v12 - int32(4816)
	m.G0 = v14
	v16 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16777216)
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v22 = v20 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v22)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v27 = l1 + int32(1664)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v30 = F_my_hash_search(m, v27, v28, v29)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L10
L3:
	;
	m.G0 = v14 + int32(4816)
	return int32(0)
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18770124)
	v465 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v465)
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16777216)
	if v468&int32(4096) != 0 {
		goto L132
	} else {
		goto L133
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v442
	goto L4
L6:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 16, 4)))
	v317 = m.T0[v316].(func(*base.Module, int32) int32)(m, v314)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L1
	} else {
		goto L100
	}
L7:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10396, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 20, 4)))
	v270 = F_alloc_root(m, v266, v267+int32(24))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L1
	} else {
		goto L91
	}
L8:
	;
	v257 = F__ZN3LEXD2Ev(m, v58)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L1
	} else {
		goto L90
	}
L9:
	;
	v254 = F__ZN3LEXD2Ev(m, v58)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L1
	} else {
		goto L89
	}
L10:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397790, 0, 1))))
	if v35 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	if v238 != 0 {
		goto L8
	} else {
		goto L88
	}
L12:
	;
	v246 = int32(m.ExcTag)
	v247 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v250 = F__ZN3LEXD2Ev(m, v243)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L1
	} else {
		goto L87
	}
L13:
	;
	if v65 != 0 {
		goto L48
	} else {
		goto L49
	}
L14:
	;
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 8)))
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10192, 8)))
	if v77 != v78 {
		goto L37
	} else {
		goto L38
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v30
	if v30 == int32(0) {
		goto L4
	} else {
		goto L36
	}
L16:
	;
	goto L17
L17:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25<<(uint(int32(2))%32))), 27475920, 4)))
	v42 = v40 & int32(1)
	goto L20
L18:
	;
	if v42 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L18
L21:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v45 == int32(0) {
		goto L15
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if v30 != 0 {
		goto L14
	} else {
		goto L25
	}
L24:
	;
	goto L23
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4800, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4808, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4804, 4))) = v14 + int32(4800)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	goto L26
L26:
	;
	v58 = F__ZN3LEXC2Ev(m, v14+int32(8))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v58
	F__Z9lex_startP3THD(m, l1)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		v243 = v58
		goto L12
	} else {
		goto L30
	}
L28:
	;
	v243 = v42
	goto L12
L29:
	;
	goto L27
L30:
	;
	goto L31
L31:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v65 = F_alloc_root(m, v63, int32(8))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		v243 = v58
		goto L12
	} else {
		goto L35
	}
L34:
	;
	goto L13
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L36:
	;
	v306 = v30
	goto L6
L37:
	;
	goto L40
L38:
	;
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v30
	v306 = v30
	goto L6
L40:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10544, 1))))
	if v80 == int32(1) {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	if v86 == int32(0) {
		v259 = v30
		goto L7
	} else {
		goto L47
	}
L43:
	;
	goto L41
L44:
	;
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10552, 8)))
	v86 = base.B2i32(v83 <= v77)
	goto L46
L45:
	;
	v86 = int32(0)
	goto L46
L46:
	;
	goto L43
L47:
	;
	goto L39
L48:
	;
	goto L51
L49:
	;
	goto L50
L50:
	;
	goto L71
L51:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v93 = F_alloc_root(m, v91, int32(256))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if v93 != 0 {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		v243 = v58
		goto L12
	} else {
		goto L55
	}
L54:
	;
	goto L52
L55:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L56:
	;
	goto L59
L57:
	;
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = int32(16765680)
	goto L50
L59:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v103 = F_alloc_root(m, v101, int32(84))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	if v103 != 0 {
		goto L64
	} else {
		goto L65
	}
L61:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		v243 = v58
		goto L12
	} else {
		goto L63
	}
L62:
	;
	goto L60
L63:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L64:
	;
	v111 = F__ZN4ItemC2EP3THD(m, v103, l1)
	mBase = m.M
	v112 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 74, 1))) = uint8(v112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 56, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 52, 4))) = int32(8761110)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 8))) = int64(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 80, 4))) = int32(16281048)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = int32(16280172)
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 68, 2))))
	v130 = v128 | v112
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 68, 2))) = uint16(v130)
	goto L66
L65:
	;
	goto L66
L66:
	;
	v133 = F__ZN4ItemC2EP3THD(m, v93, l1)
	mBase = m.M
	v134 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 96, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 112, 1))) = uint8(v134)
	v140 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 104, 8))) = v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 88, 4))) = v103
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 120, 8))) = v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 84, 4))) = v133 + int32(88)
	v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 68, 2))))
	v152 = v150 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 68, 2))) = uint16(v152)
	v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 70, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 70, 2))) = uint16(v154)
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+int32(128))), 0, 4))) = int32(18769848)
	goto L70
L68:
	;
	v163 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 140, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16417492)
	v167 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 132, 8))) = v167
	v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 160, 4))) = int32(18521900)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 152, 8))) = v167
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16418416)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 144, 8))) = v169
	v177, v177__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v133, int32(164), v177, v177__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 180, 2))) = uint16(v163)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 200, 4))) = v133 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 192, 4))) = int32(9)
	goto L58
L70:
	;
	goto L68
L71:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v199 = F_alloc_root(m, v197, int32(8))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	if v199 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L73:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		v243 = v58
		goto L12
	} else {
		goto L75
	}
L74:
	;
	goto L72
L75:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L76:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10448, 1))))
	if v224 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L77:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = int32(0)
	goto L76
L78:
	;
	goto L79
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 4, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4))) = int32(18586424)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4))) = v199
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4804, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4804, 4))) = v218
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4808, 4))) = v220 + int32(1)
	goto L76
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v55
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v238 = F_my_hash_search(m, v27, v236, v237)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		v243 = v58
		goto L12
	} else {
		goto L86
	}
L81:
	;
	v230 = F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb(m, l1, v14+int32(4800), int32(0))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		v243 = v58
		goto L12
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v55
	goto L9
L84:
	;
	if v230 == int32(0) {
		goto L80
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	goto L11
L87:
	;
	{
		m.ExcTag = uint32(v246)
		m.ExcVals[0] = uint64(v247)
		m.ExcPending = 1
	}
	goto L1
L88:
	;
	goto L9
L89:
	;
	v442 = int32(0)
	goto L5
L90:
	;
	v259 = v238
	goto L7
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4812, 4))) = v270
	if v270 == int32(0) {
		v442 = v259
		goto L5
	} else {
		goto L92
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = v259
	v277 = v270 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 4, 4))) = v277
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 12, 4))) = v279
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 16, 4))) = v282
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 16, 4)))
	if v284 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 32, 8))) = v296
	v302 = F_insert_dynamic(m, l1+int32(10368), v14+int32(4812))
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L1
	} else {
		goto L98
	}
L94:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 4, 8))) = int64(0)
	goto L93
L95:
	;
	goto L96
L96:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 8, 4))) = v289
	if v289 == int32(0) {
		goto L93
	} else {
		goto L97
	}
L97:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 16, 4)))
	base.MemoryCopy(m, v277, v293, v289)
	goto L93
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v259
	if v302 != 0 {
		goto L4
	} else {
		goto L99
	}
L99:
	;
	v306 = v259
	goto L6
L100:
	;
	v322 = int32(base.Ui32(v317)>>(uint(int32(5))%32)) & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v322)
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v325
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 52, 4)))
	v330 = m.T0[v329].(func(*base.Module, int32) int32)(m, v327)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L1
	} else {
		goto L105
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522024, 0, 4)))
	if v422&int32(4096) != 0 {
		goto L126
	} else {
		goto L127
	}
L102:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v390
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16777215)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18770124)
	if v394&int32(4096) != 0 {
		goto L121
	} else {
		goto L122
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522024, 0, 4)))
	if v364&int32(4096) != 0 {
		goto L112
	} else {
		goto L113
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(7)
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522024, 0, 4)))
	if v339&int32(4096) != 0 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	switch v330 {
	case 0:
		goto L102
	case 1:
		goto L104
	case 2:
		goto L103
	default:
		goto L3
	case 4:
		goto L101
	}
L106:
	;
	v342 = int32(223)
	goto L108
L107:
	;
	v342 = int32(255)
	goto L108
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v342
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769848)
	v348 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	v350 = v348 * int64(23)
	if base.I32_wrap_i64(int64(base.Ui64(v350)>>(uint(int64(32))%64))) != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v355 = int32(-1)
	goto L111
L110:
	;
	v355 = base.I32_wrap_i64(v350)
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v355
	goto L3
L112:
	;
	v367 = int32(223)
	goto L114
L113:
	;
	v367 = int32(255)
	goto L114
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v367
	v370 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	v371 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v371)
	v375 = v370 * int64(20)
	if base.I32_wrap_i64(int64(base.Ui64(v375)>>(uint(int64(32))%64))) != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v380 = int32(-1)
	goto L117
L116:
	;
	v380 = base.I32_wrap_i64(v375)
	goto L117
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v380
	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
	if v382 == int32(1) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769812)
	goto L3
L119:
	;
	goto L120
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769752)
	goto L3
L121:
	;
	v403 = int32(223)
	goto L123
L122:
	;
	v403 = int32(255)
	goto L123
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v403
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 28, 4)))
	v408 = m.T0[v407].(func(*base.Module, int32) int32)(m, v405)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L1
	} else {
		goto L124
	}
L124:
	;
	if v408 != int32(255) {
		goto L3
	} else {
		goto L125
	}
L125:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v413
	goto L3
L126:
	;
	v425 = int32(223)
	goto L128
L127:
	;
	v425 = int32(255)
	goto L128
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v425
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769884)
	v430 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	v431 = int32(38)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v431)
	v435 = v430 * int64(83)
	if base.I32_wrap_i64(int64(base.Ui64(v435)>>(uint(int64(32))%64))) != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v440 = int32(-1)
	goto L131
L130:
	;
	v440 = base.I32_wrap_i64(v435)
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v440
	goto L3
L132:
	;
	v475 = int32(223)
	goto L134
L133:
	;
	v475 = int32(255)
	goto L134
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v475
	goto L3
}
func F__ZN22Item_func_get_user_var7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v4 == int32(0) {
		return int32(0)
	} else {
		v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
		v12 = F__ZNK14user_var_entry7val_strEPbP6Stringj(m, v4, l0+int32(74), l1, v11)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			return v12
		}
	}
}
func F__ZN22Item_func_get_user_var9set_valueEP3THDP11sp_rcontextPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v34 int64
	_ = v34
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 float64
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	v7 = m.G0
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(256))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v7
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
			return int32(1)
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v26 = int32(1)
			v27 = F__ZN4ItemC2EP3THD(m, v11, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 112, 1))) = uint8(v26)
			v34 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 8))) = v34
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 4))) = v25
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 120, 8))) = v34
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4))) = v27 + int32(88)
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 2))))
			v46 = v44 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 2))) = uint16(v46)
			v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 70, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))) = uint16(v48)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(128))), 0, 4))) = int32(18769848)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 144, 8))) = v8
			v58 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 140, 4))) = v58
			v60 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 132, 8))) = v60
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 160, 4))) = int32(18521900)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 152, 8))) = v60
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(16418416)
			v68, v68__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v27, int32(164), v68, v68__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 180, 2))) = uint16(v58)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 192, 4))) = int32(9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 200, 4))) = v27 + int32(204)
			v78 = F__ZN22Item_func_set_user_var10fix_fieldsEP3THDPP4Item(m, v27, l1, v27)
			mBase = m.M
			v79 = m.ExcPending
			if v79 != 0 {
				return int32(0)
			} else {
				if v78 != 0 {
					v128 = v26
					return v128
				} else {
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 92, 4)))
					v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, v27)
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						return int32(0)
					} else {
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 52, 4)))
						v86 = m.T0[v85].(func(*base.Module, int32) int32)(m, v82)
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							return int32(0)
						} else {
							switch v86 {
							case 0:
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 148, 4)))
								v112 = m.T0[v111].(func(*base.Module, int32, int32) int32)(m, v107, v27+int32(160))
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 248, 4))) = v112
									v125 = F__ZN22Item_func_set_user_var6updateEv(m, v27)
									mBase = m.M
									v126 = m.ExcPending
									if v126 != 0 {
										return int32(0)
									} else {
										v128 = v125
										return v128
									}
								}
							case 1:
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 128, 4)))
								v92 = m.T0[v91].(func(*base.Module, int32) float64)(m, v89)
								mBase = m.M
								v93 = m.ExcPending
								if v93 != 0 {
									return int32(0)
								} else {
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 248, 8))) = v92
									v125 = F__ZN22Item_func_set_user_var6updateEv(m, v27)
									mBase = m.M
									v126 = m.ExcPending
									if v126 != 0 {
										return int32(0)
									} else {
										v128 = v125
										return v128
									}
								}
							case 2:
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 132, 4)))
								v99 = m.T0[v98].(func(*base.Module, int32) int64)(m, v96)
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									return int32(0)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 248, 8))) = v99
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
									v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 10, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 10, 1))) = uint8(v104)
									v125 = F__ZN22Item_func_set_user_var6updateEv(m, v27)
									mBase = m.M
									v126 = m.ExcPending
									if v126 != 0 {
										return int32(0)
									} else {
										v128 = v125
										return v128
									}
								}
							default:
								v125 = F__ZN22Item_func_set_user_var6updateEv(m, v27)
								mBase = m.M
								v126 = m.ExcPending
								if v126 != 0 {
									return int32(0)
								} else {
									v128 = v125
									return v128
								}
							case 4:
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 168, 4)))
								v121 = m.T0[v120].(func(*base.Module, int32, int32) int32)(m, v116, v27+int32(184))
								mBase = m.M
								v122 = m.ExcPending
								if v122 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 248, 4))) = v121
									v125 = F__ZN22Item_func_set_user_var6updateEv(m, v27)
									mBase = m.M
									v126 = m.ExcPending
									if v126 != 0 {
										return int32(0)
									} else {
										v128 = v125
										return v128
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
func F__ZN22Item_func_group_concat3addEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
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
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int64
	_ = v194
	var v195 int64
	_ = v195
	var v197 int64
	_ = v197
	var v199 int64
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v310 int32
	_ = v310
	var v311 int64
	_ = v311
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	v2 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 936, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v18 = m.G0
	v20 = v18 - int32(800)
	m.G0 = v20
	if v14 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v20 + int32(800)
	return v352
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	F__Z11copy_fieldsP15TMP_TABLE_PARAM(m, v29)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 586, 1))))
	if v24&int32(1) == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v352 = v2
	goto L3
L7:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4)))
	v36 = F__Z10copy_funcsPP4ItemPK3THD(m, v33, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if v36 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v352 = int32(1)
	goto L3
L10:
	;
	goto L11
L11:
	;
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 2))) = uint16(v39)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 8))) = int64(3289944948736)
	v48 = v20 + int32(34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v48
	goto L13
L12:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 1))))
	if v336 != int32(1) {
		v352 = v330
		goto L3
	} else {
		goto L109
	}
L13:
	;
	v52 = v2
	v56 = v2
	goto L16
L14:
	;
	v330 = v286
	goto L12
L15:
	;
	v310 = int32(m.ExcTag)
	v311 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 1))))
	if v314 == int32(1) {
		goto L101
	} else {
		goto L102
	}
L16:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	if base.Ui32(v52) < base.Ui32(v61) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v127 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v127)
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 1))))
	if v129 != int32(1) {
		goto L37
	} else {
		goto L38
	}
L18:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v52<<(uint(int32(2))%32))), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 284, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32) int32)(m, v67)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L15
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	goto L17
L21:
	;
	v52 = v52 + int32(1)
	v56 = v123
	goto L16
L22:
	;
	if v70 != 0 {
		v123 = v56
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 196, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v67)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L15
	} else {
		goto L24
	}
L24:
	;
	if v74 == int32(0) {
		v123 = v56
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 36, 4)))
	if base.Ui32(v78) < base.Ui32(v80) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 1))))
	if v96 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	if base.Ui32(v82) < base.Ui32(v78) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	if v14 == int32(0) {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 102, 1))))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 36, 4)))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+(v78-v80))), 0, 1))))
	if v86&v91 == int32(0) {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v330 = int32(0)
	goto L12
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = int32(766)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v48
	goto L33
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(18521900)
	v104 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v104
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	if v106 == v104 {
		v123 = v56
		goto L21
	} else {
		goto L34
	}
L34:
	;
	v110 = v20 + int32(12)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 132, 4)))
	v115 = m.T0[v114].(func(*base.Module, int32, int32, int32) int32)(m, v74, v110, v110)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L15
	} else {
		goto L35
	}
L35:
	;
	if v115 == int32(0) {
		v123 = v56
		goto L21
	} else {
		goto L36
	}
L36:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	v123 = v119 + v56
	goto L21
L37:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	if v167 != 0 {
		goto L51
	} else {
		goto L52
	}
L38:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 464, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 936, 4)))
	v136 = m.T0[v135].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L15
	} else {
		goto L39
	}
L39:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 36, 4)))
	if v136 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 576, 4)))
	v143 = v139 + v141
	goto L42
L41:
	;
	v143 = v139
	goto L42
L42:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 536, 1))))
	if v144&int32(2) != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 464, 4)))
	if v133 != v159 {
		goto L37
	} else {
		goto L50
	}
L44:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 484, 4)))
	v156 = F_tree_insert(m, v132+int32(200), v143, int32(0), v155)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L15
	} else {
		goto L49
	}
L45:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 464, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 28, 4)))
	if base.Ui32(v147) < base.Ui32(v148) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v150 = F__ZN6Unique5flushEv(m, v132)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L15
	} else {
		goto L47
	}
L47:
	;
	if v150 != 0 {
		goto L43
	} else {
		goto L48
	}
L48:
	;
	goto L44
L49:
	;
	goto L43
L50:
	;
	v330 = int32(0)
	goto L12
L51:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 32, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 116, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 72, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32, int64, int32) int32)(m, v171, base.I64_extend_i32_u(v56), int32(0))
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L15
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v286 = int32(0)
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 585, 1))))
	if v287 != 0 {
		v330 = v286
		goto L12
	} else {
		goto L93
	}
L54:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 2404, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 2136, 4)))
	if base.Ui32(v182) < base.Ui32(v183) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 936, 4)))
	v261 = m.T0[v260].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L15
	} else {
		goto L85
	}
L56:
	;
	v185 = v182
	goto L58
L57:
	;
	v185 = v183
	goto L58
L58:
	;
	if base.Ui32(int32(base.Ui32(v179)>>(uint(int32(10))%32))) <= base.Ui32(v185) {
		v253 = v178
		goto L55
	} else {
		goto L59
	}
L59:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 264, 4)))
	if base.Ui32(v187) < base.Ui32(int32(2)) {
		v253 = v178
		goto L55
	} else {
		goto L60
	}
L60:
	;
	v190 = m.G0
	v192 = v190 - int32(352)
	m.G0 = v192
	v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1816, 8)))
	v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1976, 8)))
	v197 = int64(base.Ui64(v195) >> (uint(int64(4)) % 64))
	if base.Ui64(v194) < base.Ui64(v197) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v199 = v194
	goto L63
L62:
	;
	v199 = v197
	goto L63
L63:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 268, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 260, 4)))
	if v206 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v207 = v203
	goto L66
L65:
	;
	v207 = v203 - int32(4)
	goto L66
L66:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 936, 4)))
	v212 = m.T0[v211].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L15
	} else {
		goto L67
	}
L67:
	;
	if v212 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v214 = int32(7958)
	goto L70
L69:
	;
	v214 = int32(7959)
	goto L70
L70:
	;
	F_init_tree(m, v192, base.I32_wrap_i64(v199), int32(0), v207, v214, int32(0), l0, int32(65536))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L15
	} else {
		goto L71
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 344, 4))) = int32(0)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 340, 4))) = v221
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 2404, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 2136, 4)))
	if base.Ui32(v223) < base.Ui32(v224) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v226 = v223
	goto L74
L73:
	;
	v226 = v224
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 348, 4))) = v226
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v230 = F_tree_walk(m, v228, int32(7960), v192)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L15
	} else {
		goto L75
	}
L75:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 344, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 348, 4)))
	if base.Ui32(v232) <= base.Ui32(v233) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	m.G0 = v192 + int32(352)
	if base.Ui32(v232) <= base.Ui32(v233) {
		goto L82
	} else {
		goto L83
	}
L77:
	;
	v236 = F_delete_tree(m, v192, int32(0))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L15
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v240 = F_delete_tree(m, v238, int32(0))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L15
	} else {
		goto L81
	}
L80:
	;
	goto L76
L81:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	base.MemoryCopy(m, v242, v192, int32(340))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 344, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4))) = v245
	goto L76
L82:
	;
	v330 = int32(1)
	goto L12
L83:
	;
	goto L84
L84:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v253 = v252
	goto L55
L85:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 36, 4)))
	if v261 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 576, 4)))
	v268 = v264 + v266
	goto L88
L87:
	;
	v268 = v264
	goto L88
L88:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 284, 4)))
	v272 = F_tree_insert(m, v253, v268, int32(0), v271)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L15
	} else {
		goto L89
	}
L89:
	;
	if v272 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v330 = int32(1)
	goto L12
L91:
	;
	goto L92
L92:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4))) = v277 + v56
	goto L53
L93:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	if v288 != 0 {
		v330 = v286
		goto L12
	} else {
		goto L94
	}
L94:
	;
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 1))))
	if v289 != 0 {
		v330 = v286
		goto L12
	} else {
		goto L95
	}
L95:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 936, 4)))
	v292 = m.T0[v291].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L15
	} else {
		goto L96
	}
L96:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 36, 4)))
	if v292 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 576, 4)))
	v299 = v295 + v297
	goto L99
L98:
	;
	v299 = v295
	goto L99
L99:
	;
	v301 = F_dump_leaf_key(m, v299, int32(0), l0)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L15
	} else {
		goto L100
	}
L100:
	;
	goto L14
L101:
	;
	v317 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 1))) = uint8(v317)
	goto L104
L102:
	;
	goto L103
L103:
	;
	{
		m.ExcTag = uint32(v310)
		m.ExcVals[0] = uint64(v311)
		m.ExcPending = 1
	}
	goto L1
L104:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	F_my_free(m, v319)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	goto L103
L106:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L1
	} else {
		goto L108
	}
L107:
	;
	goto L105
L108:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L109:
	;
	v339 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 1))) = uint8(v339)
	goto L110
L110:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	F_my_free(m, v341)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	v352 = v330
	goto L3
L112:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L1
	} else {
		goto L114
	}
L113:
	;
	goto L111
L114:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN22Item_func_group_concat5setupEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v52 int64
	_ = v52
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int64
	_ = v197
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v281 int64
	_ = v281
	var v282 int64
	_ = v282
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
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
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v345 int64
	_ = v345
	var v346 int64
	_ = v346
	var v348 int64
	_ = v348
	var v350 int64
	_ = v350
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int64
	_ = v410
	var v411 int64
	_ = v411
	var v413 int64
	_ = v413
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v481 int32
	_ = v481
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(48)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v3
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v15 + int32(36)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	if v26 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(48)
	return v481
L2:
	;
	v481 = v3
	goto L1
L3:
	;
	goto L4
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	if v27 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v481 = v3
	goto L1
L6:
	;
	goto L7
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2320, 4)))
	goto L8
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v32 = F_alloc_root(m, v30, int32(120))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v32 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	return int32(0)
L13:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L14:
	;
	v481 = int32(1)
	goto L1
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = int32(0)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v46 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4))) = v46
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100, 1))) = uint8(v46)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4))) = v46
	v52 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 84, 8))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = int32(18586424)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 8))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 111, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = v32 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 4))) = v46
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 64, 8))) = v52
	v67, v67__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v32, int32(80), v67, v67__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 96, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 113, 2))) = uint16(v46)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 109, 2))) = uint16(v46)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4))) = int32(8642672)
	goto L18
L18:
	;
	v80 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 586, 1))) = uint8(v80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v32
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	if v83 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v89 = v3
	v90 = v3
	goto L22
L20:
	;
	goto L21
L21:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v165
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v167
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	if v165 != 0 {
		goto L40
	} else {
		goto L41
	}
L22:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v89)), 0, 4)))
	goto L24
L23:
	;
	goto L21
L24:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v101 = F_alloc_root(m, v99, int32(8))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v101 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L12
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L29:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = int32(0)
	goto L14
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(18586424)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v101
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v120
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v122 + int32(1)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 284, 4)))
	v128 = m.T0[v127].(func(*base.Module, int32) int32)(m, v98)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L12
	} else {
		goto L33
	}
L32:
	;
	v150 = v90 + int32(1)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	if base.Ui32(v150) < base.Ui32(v151) {
		v89 = v89 + int32(4)
		v90 = v150
		goto L22
	} else {
		goto L39
	}
L33:
	;
	if v128 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 348, 4)))
	v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, v98)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L12
	} else {
		goto L35
	}
L35:
	;
	if v134 == int32(0) {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 936, 4)))
	v140 = m.T0[v139].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L12
	} else {
		goto L37
	}
L37:
	;
	if v140 == int32(0) {
		goto L32
	} else {
		goto L38
	}
L38:
	;
	v144 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 586, 1))) = uint8(v144)
	v481 = int32(0)
	goto L1
L39:
	;
	goto L23
L40:
	;
	v172 = v169
	goto L42
L41:
	;
	v172 = v15 + int32(24)
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v172
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	if v174 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v176 = v165 + v174
	v179 = F_alloc_root(m, v175, v176<<(uint(int32(2))%32))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L12
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	F__Z17count_field_typesP13st_select_lexP15TMP_TABLE_PARAMR4ListI4ItemEb(m, v29, v248, v15+int32(24), int32(0))
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L12
	} else {
		goto L64
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v179
	v182 = int32(1)
	if v179 == int32(0) {
		v481 = v182
		goto L1
	} else {
		goto L47
	}
L47:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v187 = v185 << (uint(int32(2)) % 32)
	if v187 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	base.MemoryCopy(m, v179, v188, v187)
	goto L50
L49:
	;
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v176
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v191
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v197
	v206 = F__Z11setup_orderP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTR4ListIS2_ES9_P8st_orderb(m, l1, v15+int32(8), v194, v15+int32(36), v15+int32(24), v196, int32(0))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L12
	} else {
		goto L51
	}
L51:
	;
	if v206 != 0 {
		v481 = v182
		goto L1
	} else {
		goto L52
	}
L52:
	;
	goto L53
L53:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v210 = F_alloc_root(m, v208, int32(96))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v210 == int32(0) {
		v481 = v182
		goto L1
	} else {
		goto L58
	}
L55:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L12
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2136, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2404, 4)))
	v222 = F__ZN4ItemC2EP3THD(m, v210, l1)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 12, 4))) = int32(18522012)
	v227 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 10, 1))) = uint8(v227)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 4, 4))) = int32(10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 80, 4))) = int32(16268648)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = int32(16267772)
	if base.Ui32(v221) < base.Ui32(v220) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v236 = v221
	goto L61
L60:
	;
	v236 = v220
	goto L61
L61:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 88, 8))) = base.I64_extend_i32_u(v236)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v242 = F__ZN4ListI4ItemE10push_frontEPKS0_P11st_mem_root(m, v15+int32(24), v222, v241)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L12
	} else {
		goto L62
	}
L62:
	;
	if v242 != 0 {
		v481 = v182
		goto L1
	} else {
		goto L63
	}
L63:
	;
	goto L45
L64:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 587, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 112, 1))) = uint8(v255)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	v259 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 80, 4))) = base.B2i32(v258 != v259)
	v262 = int32(1)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 111, 1))) = uint8(v262)
	v268 = base.B2i32(v21 != v259) | v22
	if v268&v262 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	F__ZL43store_bit_fields_as_bigint_in_tempory_tableP4ListI4ItemE(m, v15+int32(24))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L12
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v278 = int32(0)
	v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
	v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 8)))
	v288 = F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb(m, l1, v275, v15+int32(24), v278, v278, int32(1), v281|v282, int64(-1), int32(16786528), v278, v278)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L12
	} else {
		goto L69
	}
L68:
	;
	goto L67
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = v288
	if v288 == int32(0) {
		v481 = v262
		goto L1
	} else {
		goto L70
	}
L70:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 4, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 340, 4)))
	v297 = m.T0[v296].(func(*base.Module, int32, int32) int32)(m, v293, int32(23))
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L12
	} else {
		goto L71
	}
L71:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v300 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 515, 1))) = uint8(v300)
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v303 = int32(0)
	if v268&v300 == v303 {
		v332 = v303
		v333 = v302
		goto L72
	} else {
		goto L73
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 596, 4))) = v332
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 424, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 576, 4)))
	v339 = v337 - v338
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	if v340 != 0 {
		goto L84
	} else {
		goto L85
	}
L73:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 608, 4)))
	if v309 == int32(0) {
		v332 = v303
		v333 = v302
		goto L72
	} else {
		goto L74
	}
L74:
	;
	goto L75
L75:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v314 = F_alloc_root(m, v312, int32(40))
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	if v314 != 0 {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L12
	} else {
		goto L79
	}
L78:
	;
	goto L76
L79:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L80:
	;
	v322 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 36, 1))) = uint8(v322)
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414796, 0, 4)))
	F_init_alloc_root(m, v325, v314, int32(65532), v322, v322)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L12
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v332 = v314
	v333 = v331
	goto L72
L83:
	;
	goto L82
L84:
	;
	v342 = l0 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v342
	v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1816, 8)))
	v346 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1976, 8)))
	v348 = int64(base.Ui64(v346) >> (uint(int64(4)) % 64))
	if base.Ui64(v345) < base.Ui64(v348) {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	goto L86
L86:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 1))))
	if v379 == int32(1) {
		goto L99
	} else {
		goto L100
	}
L87:
	;
	v350 = v345
	goto L89
L88:
	;
	v350 = v348
	goto L89
L89:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 936, 4)))
	v355 = m.T0[v354].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L12
	} else {
		goto L90
	}
L90:
	;
	if v355 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v360 = int32(0)
	goto L93
L92:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 576, 4)))
	v360 = v359
	goto L93
L93:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 936, 4)))
	v366 = m.T0[v365].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L12
	} else {
		goto L94
	}
L94:
	;
	if v366 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v368 = int32(7958)
	goto L97
L96:
	;
	v368 = int32(7959)
	goto L97
L97:
	;
	F_init_tree(m, v342, base.I32_wrap_i64(v350), int32(0), v360+v339, v368, int32(0), l0, int32(65536))
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L12
	} else {
		goto L98
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4))) = int32(0)
	goto L86
L99:
	;
	goto L102
L100:
	;
	goto L101
L101:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	if v433 != 0 {
		goto L126
	} else {
		goto L127
	}
L102:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v384 = F_alloc_root(m, v382, int32(816))
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	if v384 != 0 {
		goto L107
	} else {
		goto L108
	}
L104:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L12
	} else {
		goto L106
	}
L105:
	;
	goto L103
L106:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L107:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 936, 4)))
	v396 = m.T0[v395].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L12
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v384
	goto L101
L110:
	;
	if v396 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v398 = int32(7961)
	goto L113
L112:
	;
	v398 = int32(7962)
	goto L113
L113:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 936, 4)))
	v402 = m.T0[v401].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L12
	} else {
		goto L114
	}
L114:
	;
	if v402 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v407 = int32(0)
	goto L117
L116:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 576, 4)))
	v407 = v406
	goto L117
L117:
	;
	v410 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1824, 8)))
	v411 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1816, 8)))
	if base.Ui64(v410) < base.Ui64(v411) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v413 = v410
	goto L120
L119:
	;
	v413 = v411
	goto L120
L120:
	;
	if v413&int64(4294966272) == int64(0) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v419 = int32(1024)
	goto L123
L122:
	;
	v419 = base.I32_wrap_i64(v413)
	goto L123
L123:
	;
	v421 = F__ZN6UniqueC2EPFiPvPKvS2_ES0_jmj(m, v384, v398, l0, v407+v339, v419, int32(0))
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L12
	} else {
		goto L124
	}
L124:
	;
	goto L109
L125:
	;
	v462 = int32(0)
	F_my_error(m, int32(4107), v462, v462)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L12
	} else {
		goto L136
	}
L126:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 92, 4)))
	v436 = m.T0[v435].(func(*base.Module, int32) int32)(m, v433)
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L12
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v445 = int32(0)
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	if v446 == v445 {
		v481 = v445
		goto L1
	} else {
		goto L132
	}
L129:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 56, 4)))
	v440 = m.T0[v439].(func(*base.Module, int32) int32)(m, v436)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L12
	} else {
		goto L130
	}
L130:
	;
	if v440 != int32(2) {
		goto L125
	} else {
		goto L131
	}
L131:
	;
	goto L128
L132:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 92, 4)))
	v451 = m.T0[v450].(func(*base.Module, int32) int32)(m, v446)
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L12
	} else {
		goto L133
	}
L133:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 56, 4)))
	v455 = m.T0[v454].(func(*base.Module, int32) int32)(m, v451)
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L12
	} else {
		goto L134
	}
L134:
	;
	if v455 == int32(2) {
		v481 = v445
		goto L1
	} else {
		goto L135
	}
L135:
	;
	goto L125
L136:
	;
	goto L14
}
func F__ZN22Item_func_json_extract8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	v2 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	v15 = F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi(m, l0, v2, v6+int32(28), v6+int32(24), v6+int32(20))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 == int32(0) {
			v40 = v2
			m.G0 = v6 + int32(32)
			return v40
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
			switch v22 - int32(3) {
			case 0, 1:
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 104, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 64, 4)))
				v35 = m.T0[v34].(func(*base.Module, int32, int32, int32, int32, int32, int32) int64)(m, v25, v26, v27, int32(10), v6+int32(16), v6+int32(12))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v40 = base.B2i32(v35 != int64(0))
					m.G0 = v6 + int32(32)
					return v40
				}
			case 2:
				v40 = int32(1)
				m.G0 = v6 + int32(32)
				return v40
			default:
				v40 = int32(0)
				m.G0 = v6 + int32(32)
				return v40
			}
		}
	}
}
func F__ZN22Item_func_json_unquoteD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16722084)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN22Item_func_ltrim_oracle18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v3 = F__ZN14Item_func_trim18fix_length_and_decEP3THD(m, l0, l1)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
		v9 = v7 | int32(1)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v9)
		return v3
	}
}
func F__ZN22Item_func_regexp_instr7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int64
	_ = v44
	v3 = int64(0)
	v6 = l0 + int32(128)
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 137, 1))))
	if v7 == int32(1) {
		v10 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v10)
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
		v28 = F__ZN21Regexp_processor_pcre4execEP4Itemij(m, v6, v26, int32(1))
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int64(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
			if v28 != 0 {
				v44 = v3
				return v44
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
				if v31 < int32(0) {
					v44 = v3
					return v44
				} else {
					if v31 == int32(0) {
						return int64(1)
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						v44 = base.I64_extend_i32_u(v39 + int32(1))
						return v44
					}
				}
			}
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
		v15 = F__ZN21Regexp_processor_pcre7compileEP4Itemb(m, v6, v13, int32(0))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int64(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v15)
			if v15 == int32(0) {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
				v28 = F__ZN21Regexp_processor_pcre4execEP4Itemij(m, v6, v26, int32(1))
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int64(0)
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
					if v28 != 0 {
						v44 = v3
						return v44
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
						if v31 < int32(0) {
							v44 = v3
							return v44
						} else {
							if v31 == int32(0) {
								return int64(1)
							} else {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
								v44 = base.I64_extend_i32_u(v39 + int32(1))
								return v44
							}
						}
					}
				}
			} else {
				return int64(0)
			}
		}
	}
}
func F__ZN22Item_func_session_userC2EP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	var v11 int32
	_ = v11
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	v3 = int32(0)
	v5 = m.G0
	v6 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16563056)
	v9 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 120, 8))) = v9
	v11 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 1))) = uint8(v11)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 8))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 80, 8))) = v9
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 70, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = int32(3)
	v23 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 2))) = uint16(v23)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))))
	v27 = v25 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))) = uint16(v27)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406108, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16565848)
	if v32&int32(4096) != 0 {
		v39 = int32(223)
	} else {
		v39 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v39
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 1))))
	if v41 == int32(1) {
		v44 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 1))) = uint8(v44)
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
		F_my_free(m, v46)
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
			v49 = int32(m.ExcTag)
			v50 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v5
			v53 = F__ZN16Item_basic_valueD2Ev(m, v6)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
			} else {
				{
					m.ExcTag = uint32(v49)
					m.ExcVals[0] = uint64(v50)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(8953159)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16568648)
			return v6
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(8953159)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4))) = v30
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16568648)
		return v6
	}
}
func F__ZN22Item_func_set_user_var10val_resultEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 float64
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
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
	var v28 int32
	_ = v28
	var v29 float64
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 float64
	_ = v38
	var v39 int32
	_ = v39
	var v40 float64
	_ = v40
	var v41 int32
	_ = v41
	var v43 float64
	_ = v43
	v3 = float64(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v10 = F__ZN22Item_func_set_user_var5checkEb(m, l0, int32(1))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return float64(0)
	} else {
		v14 = F__ZN22Item_func_set_user_var6updateEv(m, l0)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return float64(0)
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
			v19 = base.B2i32(v17 == int32(0))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v19)
			if v17 == int32(0) {
				v43 = v3
				m.G0 = v7 + int32(16)
				return v43
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4)))
				v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v23)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return float64(0)
				} else {
					switch v26 {
					case 0:
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
						v40 = F_my_atof(m, v39)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return float64(0)
						} else {
							v43 = v40
							m.G0 = v7 + int32(16)
							return v43
						}
					case 1:
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
						v29 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
						v43 = v29
						m.G0 = v7 + int32(16)
						return v43
					case 2:
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
						v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
						v43 = base.F64_convert_i64_s(v31)
						m.G0 = v7 + int32(16)
						return v43
					default:
						v43 = v3
						m.G0 = v7 + int32(16)
						return v43
					case 4:
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
						v36 = F_decimal2double(m, v33, v7+int32(8))
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return float64(0)
						} else {
							v38 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
							v43 = v38
							m.G0 = v7 + int32(16)
							return v43
						}
					}
				}
			}
		}
	}
}
func F__ZN22Item_func_set_user_var15val_bool_resultEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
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
	var v28 int32
	_ = v28
	var v29 float64
	_ = v29
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v229 int32
	_ = v229
	var v240 int32
	_ = v240
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v362 int64
	_ = v362
	var v365 int64
	_ = v365
	var v371 int64
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v405 int32
	_ = v405
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v447 int64
	_ = v447
	var v455 int64
	_ = v455
	var v461 int64
	_ = v461
	var v474 int64
	_ = v474
	var v483 int64
	_ = v483
	var v495 int64
	_ = v495
	var v497 int32
	_ = v497
	var v530 int64
	_ = v530
	var v532 int64
	_ = v532
	v2 = int64(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v10 = F__ZN22Item_func_set_user_var5checkEb(m, l0, int32(1))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v14 = F__ZN22Item_func_set_user_var6updateEv(m, l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v19 = base.B2i32(v17 == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v19)
	if v17 == int32(0) {
		v532 = v2
		goto L4
	} else {
		goto L5
	}
L4:
	;
	m.G0 = v7 + int32(16)
	return base.B2i32(v532 != int64(0))
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L10
	}
L6:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v40 = v7 + int32(12)
	v53 = m.G0
	v55 = v53 - int32(16)
	goto L16
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v35 = F__ZNK10my_decimal11to_longlongEb(m, v33, int32(0))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L1
	} else {
		goto L11
	}
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
	v532 = v32
	goto L4
L9:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v29 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	v532 = base.I64_trunc_sat_f64_s(v29)
	goto L4
L10:
	;
	switch v26 {
	case 0:
		goto L6
	case 1:
		goto L9
	case 2:
		goto L8
	default:
		v532 = v2
		goto L4
	case 4:
		goto L7
	}
L11:
	;
	v532 = v35
	goto L4
L12:
	;
	v532 = v530
	goto L4
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4))) = v37
	v530 = int64(0)
	goto L12
L14:
	;
	if v77&int32(255) == int32(45) {
		goto L33
	} else {
		goto L34
	}
L15:
	;
	v146 = v55 + int32(12)
	v148 = v72 + int32(65535)
	goto L14
L16:
	;
	v59 = v55 + int32(12)
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v60 == int32(0) {
		v497 = v59
		goto L13
	} else {
		goto L19
	}
L19:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v72 = v37
	v74 = v37 + int32(65535)
	v77 = v60
	goto L20
L20:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(1)+v77&int32(255))), 0, 1))))
	if v87&int32(8) == int32(0) {
		goto L15
	} else {
		goto L22
	}
L21:
	;
	v497 = v59
	goto L13
L22:
	;
	v92 = int32(1)
	v95 = v72 + v92
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	if v96 != 0 {
		v72 = v95
		v74 = v74 + v92
		v77 = v96
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L31:
	;
	if v198&int32(255) == int32(48) {
		goto L46
	} else {
		goto L47
	}
L32:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v197 = v191
	v198 = v196
	v199 = v193
	v200 = v195
	v201 = v194
	goto L31
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(-1)
	v172 = v72 + int32(1)
	if v172 == v148 {
		v497 = v146
		goto L13
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(0)
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if v179 != int32(43) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v191 = v172
	v193 = int32(368547758)
	v194 = int32(8)
	v195 = int32(92233720)
	goto L32
L37:
	;
	v197 = v72
	v198 = v179
	v199 = int32(737095516)
	v200 = int32(184467440)
	v201 = int32(15)
	goto L31
L38:
	;
	goto L39
L39:
	;
	v186 = v72 + int32(1)
	if v186 == v148 {
		v497 = v146
		goto L13
	} else {
		goto L40
	}
L40:
	;
	v191 = v186
	v193 = int32(737095516)
	v194 = int32(15)
	v195 = int32(184467440)
	goto L32
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(34)
	if v77&int32(255) == int32(45) {
		goto L107
	} else {
		goto L108
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v381
	v474 = base.I64_extend_i32_u(v345)*int64(10) + base.I64_extend_i32_u(v302)*int64(10000000000) + base.I64_extend_i32_u(v374)&int64(255)
	if v77&int32(255) == int32(45) {
		goto L103
	} else {
		goto L104
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v348
	v455 = base.I64_extend_i32_u(v345) + base.I64_extend_i32_u(v302)*int64(1000000000)
	if v77&int32(255) == int32(45) {
		goto L100
	} else {
		goto L101
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v428
	if v77&int32(255) == int32(45) {
		goto L97
	} else {
		goto L98
	}
L45:
	;
	if base.Ui32(v148) < base.Ui32(v251) {
		goto L57
	} else {
		goto L58
	}
L46:
	;
	v206 = int32(0)
	if v197+int32(1) == v148 {
		v427 = v206
		v428 = v74
		goto L44
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v240 = v198 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v240&int32(255)) {
		v497 = v146
		goto L13
	} else {
		goto L56
	}
L49:
	;
	v212 = v197 + int32(10)
	goto L50
L50:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212-int32(9))), 0, 1))))
	if v229 == int32(48) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v251 = v212
	v255 = v206
	v266 = v212 - int32(9)
	goto L45
L52:
	;
	if v212-int32(8) != v148 {
		v212 = v212 + int32(1)
		goto L50
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	goto L51
L55:
	;
	v427 = v206
	v428 = v74
	goto L44
L56:
	;
	v251 = v197 + int32(9)
	v255 = v240 & int32(255)
	v266 = v197 + int32(1)
	goto L45
L57:
	;
	v268 = v148
	goto L59
L58:
	;
	v268 = v251
	goto L59
L59:
	;
	if v266 != v268 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v274 = v255
	v275 = v266
	goto L63
L61:
	;
	v302 = v255
	v303 = v266
	goto L62
L62:
	;
	if v303 == v148 {
		v427 = v302
		v428 = v303
		goto L44
	} else {
		goto L67
	}
L63:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))))
	v289 = (v285 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v289) {
		v427 = v274
		v428 = v275
		goto L44
	} else {
		goto L65
	}
L64:
	;
	v302 = v294
	v303 = v296
	goto L62
L65:
	;
	v294 = v274*int32(10) + v289
	v296 = v275 + int32(1)
	if v296 != v268 {
		v274 = v294
		v275 = v296
		goto L63
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	v315 = v303 + int32(9)
	if base.Ui32(v148) < base.Ui32(v315) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v317 = v148
	goto L70
L69:
	;
	v317 = v315
	goto L70
L70:
	;
	v318 = int32(0)
	v323 = v318
	v327 = v318
	goto L73
L71:
	;
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))))
	v374 = v372 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v374&int32(255)) {
		goto L43
	} else {
		goto L82
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v353
	v362 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v353-v303)<<(uint(int32(2))%32))), 8966064, 4))))
	v365 = base.I64_extend_i32_u(v355) + v362*base.I64_extend_i32_u(v302)
	if v77&int32(255) == int32(45) {
		goto L79
	} else {
		goto L80
	}
L73:
	;
	v335 = v323 + v303
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 1))))
	v340 = (v336 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v340) {
		v353 = v335
		v355 = v327
		goto L72
	} else {
		goto L75
	}
L74:
	;
	if v148 != v317 {
		goto L71
	} else {
		goto L77
	}
L75:
	;
	v345 = v327*int32(10) + v340
	v347 = v323 + int32(1)
	v348 = v303 + v347
	if v348 != v317 {
		v323 = v347
		v327 = v345
		goto L73
	} else {
		goto L76
	}
L76:
	;
	goto L74
L77:
	;
	if v347 == int32(9) {
		goto L43
	} else {
		goto L78
	}
L78:
	;
	v353 = v348
	v355 = v345
	goto L72
L79:
	;
	v371 = int64(0) - v365
	goto L81
L80:
	;
	v371 = v365
	goto L81
L81:
	;
	v530 = v371
	goto L12
L82:
	;
	v379 = v347 + v303
	v381 = v379 + int32(1)
	if v381 == v148 {
		goto L42
	} else {
		goto L83
	}
L83:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))))
	v385 = v383 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v385&int32(255)) {
		goto L42
	} else {
		goto L84
	}
L84:
	;
	v391 = v379 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v391
	if v391 != v148 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v405 = v385 + v374*int32(10)
	if v302 != v200 {
		goto L92
	} else {
		goto L93
	}
L86:
	;
	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))))
	if base.Ui32((v394-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L41
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	if base.Ui32(v200) < base.Ui32(v302) {
		goto L41
	} else {
		goto L91
	}
L89:
	;
	if base.Ui32(v302) <= base.Ui32(v200) {
		goto L85
	} else {
		goto L90
	}
L90:
	;
	goto L41
L91:
	;
	goto L85
L92:
	;
	v530 = base.I64_extend_i32_u(v345)*int64(100) + base.I64_extend_i32_u(v302)*int64(100000000000) + base.I64_extend_i32_u(v405)&int64(255)
	goto L12
L93:
	;
	if base.Ui32(v199) < base.Ui32(v345) {
		goto L41
	} else {
		goto L94
	}
L94:
	;
	if v345 != v199 {
		goto L92
	} else {
		goto L95
	}
L95:
	;
	if base.Ui32(v201) < base.Ui32(v405&int32(255)) {
		goto L41
	} else {
		goto L96
	}
L96:
	;
	goto L92
L97:
	;
	v447 = base.I64_extend_i32_s(int32(0) - v427)
	goto L99
L98:
	;
	v447 = base.I64_extend_i32_u(v427)
	goto L99
L99:
	;
	v530 = v447
	goto L12
L100:
	;
	v461 = int64(0) - v455
	goto L102
L101:
	;
	v461 = v455
	goto L102
L102:
	;
	v530 = v461
	goto L12
L103:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v474) {
		goto L41
	} else {
		goto L106
	}
L104:
	;
	v483 = v474
	goto L105
L105:
	;
	v530 = v483
	goto L12
L106:
	;
	v483 = int64(0) - v474
	goto L105
L107:
	;
	v495 = int64(-9223372036854775807 - 1)
	goto L109
L108:
	;
	v495 = int64(-1)
	goto L109
L109:
	;
	v530 = v495
	goto L12
}
func F__ZN22Item_func_set_user_var8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 float64
	_ = v3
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 float64
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 float64
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 float64
	_ = v80
	var v81 int32
	_ = v81
	var v82 float64
	_ = v82
	var v83 int32
	_ = v83
	var v85 float64
	_ = v85
	v3 = float64(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return float64(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return float64(0)
		} else {
			switch v17 {
			case 0:
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 148, 4)))
				v43 = m.T0[v42].(func(*base.Module, int32, int32) int32)(m, v38, l0+int32(160))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return float64(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v43
					v56 = F__ZN22Item_func_set_user_var6updateEv(m, l0)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return float64(0)
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
						v61 = base.B2i32(v59 == int32(0))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v61)
						if v59 == int32(0) {
							v85 = v3
							m.G0 = v7 + int32(16)
							return v85
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 52, 4)))
							v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v65)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return float64(0)
							} else {
								switch v68 {
								case 0:
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v82 = F_my_atof(m, v81)
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return float64(0)
									} else {
										v85 = v82
										m.G0 = v7 + int32(16)
										return v85
									}
								case 1:
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v71 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
									v85 = v71
									m.G0 = v7 + int32(16)
									return v85
								case 2:
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
									v85 = base.F64_convert_i64_s(v73)
									m.G0 = v7 + int32(16)
									return v85
								default:
									v85 = v3
									m.G0 = v7 + int32(16)
									return v85
								case 4:
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v78 = F_decimal2double(m, v75, v7+int32(8))
									mBase = m.M
									v79 = m.ExcPending
									if v79 != 0 {
										return float64(0)
									} else {
										v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
										v85 = v80
										m.G0 = v7 + int32(16)
										return v85
									}
								}
							}
						}
					}
				}
			case 1:
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4)))
				v23 = m.T0[v22].(func(*base.Module, int32) float64)(m, v20)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return float64(0)
				} else {
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 8))) = v23
					v56 = F__ZN22Item_func_set_user_var6updateEv(m, l0)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return float64(0)
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
						v61 = base.B2i32(v59 == int32(0))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v61)
						if v59 == int32(0) {
							v85 = v3
							m.G0 = v7 + int32(16)
							return v85
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 52, 4)))
							v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v65)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return float64(0)
							} else {
								switch v68 {
								case 0:
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v82 = F_my_atof(m, v81)
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return float64(0)
									} else {
										v85 = v82
										m.G0 = v7 + int32(16)
										return v85
									}
								case 1:
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v71 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
									v85 = v71
									m.G0 = v7 + int32(16)
									return v85
								case 2:
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
									v85 = base.F64_convert_i64_s(v73)
									m.G0 = v7 + int32(16)
									return v85
								default:
									v85 = v3
									m.G0 = v7 + int32(16)
									return v85
								case 4:
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v78 = F_decimal2double(m, v75, v7+int32(8))
									mBase = m.M
									v79 = m.ExcPending
									if v79 != 0 {
										return float64(0)
									} else {
										v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
										v85 = v80
										m.G0 = v7 + int32(16)
										return v85
									}
								}
							}
						}
					}
				}
			case 2:
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 132, 4)))
				v30 = m.T0[v29].(func(*base.Module, int32) int64)(m, v27)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return float64(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 8))) = v30
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v35)
					v56 = F__ZN22Item_func_set_user_var6updateEv(m, l0)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return float64(0)
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
						v61 = base.B2i32(v59 == int32(0))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v61)
						if v59 == int32(0) {
							v85 = v3
							m.G0 = v7 + int32(16)
							return v85
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 52, 4)))
							v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v65)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return float64(0)
							} else {
								switch v68 {
								case 0:
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v82 = F_my_atof(m, v81)
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return float64(0)
									} else {
										v85 = v82
										m.G0 = v7 + int32(16)
										return v85
									}
								case 1:
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v71 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
									v85 = v71
									m.G0 = v7 + int32(16)
									return v85
								case 2:
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
									v85 = base.F64_convert_i64_s(v73)
									m.G0 = v7 + int32(16)
									return v85
								default:
									v85 = v3
									m.G0 = v7 + int32(16)
									return v85
								case 4:
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v78 = F_decimal2double(m, v75, v7+int32(8))
									mBase = m.M
									v79 = m.ExcPending
									if v79 != 0 {
										return float64(0)
									} else {
										v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
										v85 = v80
										m.G0 = v7 + int32(16)
										return v85
									}
								}
							}
						}
					}
				}
			default:
				v56 = F__ZN22Item_func_set_user_var6updateEv(m, l0)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					return float64(0)
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
					v61 = base.B2i32(v59 == int32(0))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v61)
					if v59 == int32(0) {
						v85 = v3
						m.G0 = v7 + int32(16)
						return v85
					} else {
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 52, 4)))
						v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v65)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return float64(0)
						} else {
							switch v68 {
							case 0:
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
								v82 = F_my_atof(m, v81)
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									return float64(0)
								} else {
									v85 = v82
									m.G0 = v7 + int32(16)
									return v85
								}
							case 1:
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
								v71 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
								v85 = v71
								m.G0 = v7 + int32(16)
								return v85
							case 2:
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
								v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
								v85 = base.F64_convert_i64_s(v73)
								m.G0 = v7 + int32(16)
								return v85
							default:
								v85 = v3
								m.G0 = v7 + int32(16)
								return v85
							case 4:
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
								v78 = F_decimal2double(m, v75, v7+int32(8))
								mBase = m.M
								v79 = m.ExcPending
								if v79 != 0 {
									return float64(0)
								} else {
									v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
									v85 = v80
									m.G0 = v7 + int32(16)
									return v85
								}
							}
						}
					}
				}
			case 4:
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 168, 4)))
				v52 = m.T0[v51].(func(*base.Module, int32, int32) int32)(m, v47, l0+int32(184))
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					return float64(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v52
					v56 = F__ZN22Item_func_set_user_var6updateEv(m, l0)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return float64(0)
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
						v61 = base.B2i32(v59 == int32(0))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v61)
						if v59 == int32(0) {
							v85 = v3
							m.G0 = v7 + int32(16)
							return v85
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 52, 4)))
							v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v65)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return float64(0)
							} else {
								switch v68 {
								case 0:
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v82 = F_my_atof(m, v81)
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return float64(0)
									} else {
										v85 = v82
										m.G0 = v7 + int32(16)
										return v85
									}
								case 1:
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v71 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
									v85 = v71
									m.G0 = v7 + int32(16)
									return v85
								case 2:
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
									v85 = base.F64_convert_i64_s(v73)
									m.G0 = v7 + int32(16)
									return v85
								default:
									v85 = v3
									m.G0 = v7 + int32(16)
									return v85
								case 4:
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
									v78 = F_decimal2double(m, v75, v7+int32(8))
									mBase = m.M
									v79 = m.ExcPending
									if v79 != 0 {
										return float64(0)
									} else {
										v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
										v85 = v80
										m.G0 = v7 + int32(16)
										return v85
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
func F__ZN22Item_func_vec_distance8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 float64
	_ = v42
	var v43 int32
	_ = v43
	var v44 float64
	_ = v44
	var v47 int32
	_ = v47
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 148, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32, int32) int32)(m, v7, v7+int32(28))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return float64(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 148, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v17, v17+int32(28))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return float64(0)
		} else {
			if v12 == int32(0) {
				v47 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v47)
				return float64(0)
			} else {
				if v22 == int32(0) {
					v47 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v47)
					return float64(0)
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
					if v28 != v29 {
						v47 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v47)
						return float64(0)
					} else {
						v32 = v28 & int32(3)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v32 != int32(0)))
						if v32 != 0 {
							v44 = float64(0)
							return v44
						} else {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
							v42 = m.T0[v41].(func(*base.Module, int32, int32, int32) float64)(m, v36, v37, int32(base.Ui32(v38)>>(uint(int32(2))%32)))
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								return float64(0)
							} else {
								v44 = v42
								return v44
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN22Item_func_vec_distanceC2EP3THDP4ItemS3_NS_13distance_kindE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	v6 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 80, 4))) = int32(0)
	v11 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 1))) = uint8(v11)
	v13 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 8))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 120, 8))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 84, 4))) = v6 + int32(88)
	v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))))
	v26 = v24 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))) = uint16(v26)
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 132, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16839908)
	v37 = v29 | v28
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 70, 2))) = uint16(v37)
	return
}
func F__ZN22Item_func_vec_fromtextD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16841688)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN22Item_sum_hybrid_simple11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	v3 = int32(0)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v4 == v3 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32, int32) int32)(m, v7, l1)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v15)
			v17 = v10
			return v17
		}
	} else {
		v17 = v3
		return v17
	}
}
func F__ZN22Item_timestamp_literal8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int64
	_ = v47
	var v52 int64
	_ = v52
	var v57 int64
	_ = v57
	var v64 int64
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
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
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v117 float64
	_ = v117
	var v119 float64
	_ = v119
	var v122 float64
	_ = v122
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))))
	if v15 == int32(1) {
		v20 = base.AtomicLoad32_8u(m, int32(27460216), int32(0))
		if v20&int32(1) != 0 {
			v39 = int32(-2)
			v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))))
			v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8)))
			if base.B2i32(v41&int32(1) == int32(0))&base.B2i32(v47 < int64(0)) != 0 {
				v70 = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
				v80 = v70
			} else {
				v52 = v47 >> (uint(int64(63)) % 64)
				if v41&int32(1) != 0 {
					v57 = v47
				} else {
					v57 = v47 ^ v52 - v52
				}
				v64 = F_number_to_datetime_or_date(m, v57, int32(0), v9+int32(8), int64(0), v9+int32(44))
				mBase = m.M
				if v64 == int64(-1) {
					v70 = v39
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
					v80 = v70
				} else {
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
					if v68 != 0 {
						v80 = v68
					} else {
						v70 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
						v80 = v70
					}
				}
			}
			if v80 == int32(1) {
				v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 1))))
				v88 = v9 + int32(8)
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 20, 4)))
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 4)))
				v91 = int32(100)
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4)))
				v94 = int32(10000)
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
				v117 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v112), float64(1e+06)), base.F64_convert_i64_u(base.I64_extend_i32_u(v89+(v90*v91+v93*v94))+base.I64_extend_i32_u(v99+(v100*v91+v103*v94))*int64(1000000)))
				if v86 != 0 {
					v119 = base.F64_neg(v117)
				} else {
					v119 = v117
				}
				v122 = v119
			} else {
				v122 = float64(0)
			}
			m.G0 = v9 + int32(48)
			return v122
		} else {
			v24 = F___cxa_guard_acquire(m, int32(27460216))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return float64(0)
			} else {
				if v24 == int32(0) {
					v39 = int32(-2)
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))))
					v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8)))
					if base.B2i32(v41&int32(1) == int32(0))&base.B2i32(v47 < int64(0)) != 0 {
						v70 = v39
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
						v80 = v70
					} else {
						v52 = v47 >> (uint(int64(63)) % 64)
						if v41&int32(1) != 0 {
							v57 = v47
						} else {
							v57 = v47 ^ v52 - v52
						}
						v64 = F_number_to_datetime_or_date(m, v57, int32(0), v9+int32(8), int64(0), v9+int32(44))
						mBase = m.M
						if v64 == int64(-1) {
							v70 = v39
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
							v80 = v70
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
							if v68 != 0 {
								v80 = v68
							} else {
								v70 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
								v80 = v70
							}
						}
					}
					if v80 == int32(1) {
						v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 1))))
						v88 = v9 + int32(8)
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 20, 4)))
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 4)))
						v91 = int32(100)
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4)))
						v94 = int32(10000)
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
						v117 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v112), float64(1e+06)), base.F64_convert_i64_u(base.I64_extend_i32_u(v89+(v90*v91+v93*v94))+base.I64_extend_i32_u(v99+(v100*v91+v103*v94))*int64(1000000)))
						if v86 != 0 {
							v119 = base.F64_neg(v117)
						} else {
							v119 = v117
						}
						v122 = v119
					} else {
						v122 = float64(0)
					}
					m.G0 = v9 + int32(48)
					return v122
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8))) = int64(0)
					v34 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))) = uint8(v34)
					F___cxa_guard_release(m, int32(27460216))
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return float64(0)
					} else {
						v39 = int32(-2)
						v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))))
						v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8)))
						if base.B2i32(v41&int32(1) == int32(0))&base.B2i32(v47 < int64(0)) != 0 {
							v70 = v39
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
							v80 = v70
						} else {
							v52 = v47 >> (uint(int64(63)) % 64)
							if v41&int32(1) != 0 {
								v57 = v47
							} else {
								v57 = v47 ^ v52 - v52
							}
							v64 = F_number_to_datetime_or_date(m, v57, int32(0), v9+int32(8), int64(0), v9+int32(44))
							mBase = m.M
							if v64 == int64(-1) {
								v70 = v39
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
								v80 = v70
							} else {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
								if v68 != 0 {
									v80 = v68
								} else {
									v70 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v70
									v80 = v70
								}
							}
						}
						if v80 == int32(1) {
							v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 1))))
							v88 = v9 + int32(8)
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 20, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 4)))
							v91 = int32(100)
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4)))
							v94 = int32(10000)
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
							v117 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v112), float64(1e+06)), base.F64_convert_i64_u(base.I64_extend_i32_u(v89+(v90*v91+v93*v94))+base.I64_extend_i32_u(v99+(v100*v91+v103*v94))*int64(1000000)))
							if v86 != 0 {
								v119 = base.F64_neg(v117)
							} else {
								v119 = v117
							}
							v122 = v119
						} else {
							v122 = float64(0)
						}
						m.G0 = v9 + int32(48)
						return v122
					}
				}
			}
		}
	} else {
		v77 = F__ZN8DatetimeC2EP3THDRK10my_timeval(m, v9+int32(8), v14, l0+int32(88))
		mBase = m.M
		v78 = m.ExcPending
		if v78 != 0 {
			return float64(0)
		} else {
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 32, 4)))
			v80 = v79
			if v80 == int32(1) {
				v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 1))))
				v88 = v9 + int32(8)
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 20, 4)))
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 4)))
				v91 = int32(100)
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4)))
				v94 = int32(10000)
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
				v117 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v112), float64(1e+06)), base.F64_convert_i64_u(base.I64_extend_i32_u(v89+(v90*v91+v93*v94))+base.I64_extend_i32_u(v99+(v100*v91+v103*v94))*int64(1000000)))
				if v86 != 0 {
					v119 = base.F64_neg(v117)
				} else {
					v119 = v117
				}
				v122 = v119
			} else {
				v122 = float64(0)
			}
			m.G0 = v9 + int32(48)
			return v122
		}
	}
}
