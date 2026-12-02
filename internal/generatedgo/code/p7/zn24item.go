package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN24Item_bool_rowready_func214add_key_fieldsEP4JOINPP9KEY_FIELDPjyPP14SARGABLE_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) {
	var v9 int32
	_ = v9
	F__ZN15Item_bool_func226add_key_fields_optimize_opEP4JOINPP9KEY_FIELDPjyPP14SARGABLE_PARAMb(m, l0, l1, l2, l3, l4, l5, int32(0))
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		return
	}
}
func F__ZN24Item_func_get_system_var5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v12 int32
	_ = v12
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v9 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		v11 = F__ZN6String6appendEPKcm(m, l1, v10, v9)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			m.G0 = v7 + int32(16)
			return
		}
	} else {
		v15 = F__ZN6String6appendEPKcm(m, l1, int32(8799993), int32(2))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
			if v17 != 0 {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
				v19 = F__ZN6String6appendEPKcm(m, l1, v18, v17)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return
				} else {
					v21 = int32(46)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v21)
					v26 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return
					} else {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
						v44 = F__ZN6String6appendEPKcm(m, l1, v42, v43)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return
						} else {
							m.G0 = v7 + int32(16)
							return
						}
					}
				}
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				if v28 != int32(2) {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
					v44 = F__ZN6String6appendEPKcm(m, l1, v42, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return
					} else {
						m.G0 = v7 + int32(16)
						return
					}
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
					v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 104, 2))))
					if v32&int32(1023) == int32(0) {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
						v44 = F__ZN6String6appendEPKcm(m, l1, v42, v43)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return
						} else {
							m.G0 = v7 + int32(16)
							return
						}
					} else {
						v39 = F__ZN6String6appendEPKcm(m, l1, int32(8842485), int32(7))
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return
						} else {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
							v44 = F__ZN6String6appendEPKcm(m, l1, v42, v43)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return
							} else {
								m.G0 = v7 + int32(16)
								return
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN24Item_func_json_objectaggC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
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
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = v5
	v15 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 1))) = uint8(v15)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 144, 1))) = uint8(v15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16610892)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 148, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4))) = v10 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4))) = v10 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 152, 4))) = v10 + int32(148)
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 2))))
	v40 = v38 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 2))) = uint16(v40)
	v42 = int32(0)
	v43 = F__current_thd(m)
	mBase = m.M
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 48, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2320, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 596, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 596, 4))) = v46 + int32(1)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 496, 4)))
	v51 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 496, 4))) = v50 | v51
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 1))) = uint8(v42)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 122, 1))) = uint8(v42)
	v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 70, 2))))
	v62 = v58&int32(65523) | v51
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 70, 2))) = uint16(v62)
	v67 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 4))) = v67
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 120, 2))) = uint16(v67)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4))) = int32(18519724)
	v73, v73__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v10, int32(176), v73, v73__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 192, 2))) = uint16(v67)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 144, 1))) = uint8(v67)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16713132)
	v82 = int32(123)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v82)
	v85 = v10 + int32(172)
	v89 = F__ZN6String6appendEPKcm(m, v85, v8+int32(15), int32(1))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		v91 = int32(m.ExcTag)
		v92 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		F__ZN6StringD2Ev(m, v85)
		mBase = m.M
		v98 = m.ExcPending
		if v98 != 0 {
		} else {
			v99 = F__ZN16Item_basic_valueD2Ev(m, v10)
			mBase = m.M
			v100 = m.ExcPending
			if v100 != 0 {
			} else {
				{
					m.ExcTag = uint32(v91)
					m.ExcVals[0] = uint64(v92)
					m.ExcPending = 1
				}
			}
		}
		return int32(0)
	} else {
		m.G0 = v8 + int32(16)
		return v10
	}
}
func F__ZN24Item_func_months_between8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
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
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int64
	_ = v97
	var v100 int64
	_ = v100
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
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int64
	_ = v226
	var v227 int64
	_ = v227
	var v228 int64
	_ = v228
	var v230 int64
	_ = v230
	var v231 int64
	_ = v231
	var v235 int64
	_ = v235
	var v238 float64
	_ = v238
	var v239 float64
	_ = v239
	var v240 int64
	_ = v240
	var v241 int64
	_ = v241
	var v244 int64
	_ = v244
	var v253 float64
	_ = v253
	var v269 int32
	_ = v269
	var v270 float64
	_ = v270
	var v301 float64
	_ = v301
	v22 = m.G0
	v24 = v22 - int32(128)
	m.G0 = v24
	v26 = m.G1
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(372))), 0, 4)))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1884, 1))))
	if v32&int32(4) != 0 {
		v35 = int32(64)
	} else {
		v35 = int32(32)
	}
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v41 = v35 | int32(25165824)
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v24+int32(44), v29, v39, v41)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		return float64(0)
	} else {
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 76, 4)))
		switch v46 + int32(2) {
		case 0:
			v75 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v75)
			v301 = float64(0)
			m.G0 = v24 + int32(128)
			return v301
		default:
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 124, 4))) = v51
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 120, 4))) = v53
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 116, 4))) = v55
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 112, 4))) = v57
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 60, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 108, 4))) = v59
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 104, 4))) = v61
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
			F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v24+int32(8), v29, v66, v41)
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
				return float64(0)
			} else {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4)))
				switch v69 + int32(2) {
				case 0:
					v75 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v75)
					v301 = float64(0)
				default:
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 100, 4))) = v80
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 4))) = v82
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4))) = v84
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 4))) = v86
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = v88
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 4))) = v90
					v92 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v92)
					v97 = int64(366)
					v100 = int64(31)
					if base.Ui64(base.I64_extend_i32_u(v84)+(base.I64_extend_i32_u(v82)+base.I64_extend_i32_u(v80)*v97)*v100) <= base.Ui64(base.I64_extend_i32_u(v55)+(base.I64_extend_i32_u(v53)+base.I64_extend_i32_u(v51)*v97)*v100) {
						v155 = v82
						v156 = v51
						v157 = v80
						v158 = v53
						v159 = v24 + int32(116)
						v160 = v24 + int32(92)
						v161 = v24 + int32(104)
						v162 = v24 + int32(108)
						v163 = v24 + int32(112)
						v164 = v24 + int32(100)
						v165 = v24 + int32(80)
						v166 = v24 + int32(84)
						v167 = v24 + int32(88)
						v168 = v24 + int32(96)
						v169 = int32(1)
					} else {
						v155 = v53
						v156 = v80
						v157 = v51
						v158 = v82
						v159 = v24 + int32(92)
						v160 = v24 + int32(116)
						v161 = v24 + int32(80)
						v162 = v24 + int32(84)
						v163 = v24 + int32(88)
						v164 = v24 + int32(124)
						v165 = v24 + int32(104)
						v166 = v24 + int32(108)
						v167 = v24 + int32(112)
						v168 = v24 + int32(120)
						v169 = int32(-1)
					}
					v174 = v158 - v155 + (v156-v157)*int32(12)
					if v55 == v84 {
						v301 = base.F64_convert_i32_s(v174 * v169)
					} else {
						v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(18548351))), 0, 1))))
						if v158 != int32(2) {
							v195 = v179
						} else {
							if v156&int32(3) != 0 {
								v195 = v179
							} else {
								v185 = base.I32_rem_u_s(v156, int32(100))
								if v185 == int32(0) {
									v189 = base.I32_rem_u_s(v156, int32(400))
									if v156 == int32(0) {
										v195 = v179
									} else {
										if v189 != 0 {
											v195 = v179
										} else {
											v195 = int32(29)
										}
									}
								} else {
									v195 = int32(29)
								}
							}
						}
						v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
						if v195 != v196 {
							v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
							v224 = v198
							v225 = v196
							v226 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4))))
							v227 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))))
							v228 = int64(60)
							v230 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))))
							v231 = int64(3600)
							v235 = int64(1000)
							v238 = float64(8.64e+07)
							v239 = base.F64_div(base.F64_convert_i64_u((v226+(v227*v228+v230*v231))*v235), v238)
							v240 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))))
							v241 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))))
							v244 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))))
							v253 = base.F64_div(base.F64_convert_i64_u((v240+(v241*v228+v244*v231))*v235), v238)
							if base.Ui32(v224) < base.Ui32(v225) {
								v269 = v174
								v270 = base.F64_sub(base.F64_sub(base.F64_add(v253, base.F64_convert_i32_u(v225)), base.F64_convert_i32_u(v224)), v239)
							} else {
								v269 = v174 - int32(1)
								v270 = base.F64_add(v253, base.F64_add(base.F64_sub(base.F64_convert_i32_u(int32(31)-v224), v239), base.F64_convert_i32_u(v225)))
							}
							v301 = base.F64_mul(base.F64_add(base.F64_div(v270, float64(31)), base.F64_convert_i32_s(v269)), base.F64_convert_i32_s(v169))
						} else {
							v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
							v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
							v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(18548351))), 0, 1))))
							if v200 != int32(2) {
								v220 = v204
							} else {
								if v199&int32(3) != 0 {
									v220 = v204
								} else {
									v210 = base.I32_rem_u_s(v199, int32(100))
									if v210 == int32(0) {
										v214 = base.I32_rem_u_s(v199, int32(400))
										if v199 == int32(0) {
											v220 = v204
										} else {
											if v214 != 0 {
												v220 = v204
											} else {
												v220 = int32(29)
											}
										}
									} else {
										v220 = int32(29)
									}
								}
							}
							v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
							if v220 == v221 {
								v301 = base.F64_convert_i32_s(v174 * v169)
							} else {
								v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
								v224 = v221
								v225 = v223
								v226 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4))))
								v227 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))))
								v228 = int64(60)
								v230 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))))
								v231 = int64(3600)
								v235 = int64(1000)
								v238 = float64(8.64e+07)
								v239 = base.F64_div(base.F64_convert_i64_u((v226+(v227*v228+v230*v231))*v235), v238)
								v240 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))))
								v241 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))))
								v244 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))))
								v253 = base.F64_div(base.F64_convert_i64_u((v240+(v241*v228+v244*v231))*v235), v238)
								if base.Ui32(v224) < base.Ui32(v225) {
									v269 = v174
									v270 = base.F64_sub(base.F64_sub(base.F64_add(v253, base.F64_convert_i32_u(v225)), base.F64_convert_i32_u(v224)), v239)
								} else {
									v269 = v174 - int32(1)
									v270 = base.F64_add(v253, base.F64_add(base.F64_sub(base.F64_convert_i32_u(int32(31)-v224), v239), base.F64_convert_i32_u(v225)))
								}
								v301 = base.F64_mul(base.F64_add(base.F64_div(v270, float64(31)), base.F64_convert_i32_s(v269)), base.F64_convert_i32_s(v169))
							}
						}
					}
				case 2:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4))) = int32(1)
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 100, 4))) = v80
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 4))) = v82
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4))) = v84
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 4))) = v86
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = v88
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 4))) = v90
					v92 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v92)
					v97 = int64(366)
					v100 = int64(31)
					if base.Ui64(base.I64_extend_i32_u(v84)+(base.I64_extend_i32_u(v82)+base.I64_extend_i32_u(v80)*v97)*v100) <= base.Ui64(base.I64_extend_i32_u(v55)+(base.I64_extend_i32_u(v53)+base.I64_extend_i32_u(v51)*v97)*v100) {
						v155 = v82
						v156 = v51
						v157 = v80
						v158 = v53
						v159 = v24 + int32(116)
						v160 = v24 + int32(92)
						v161 = v24 + int32(104)
						v162 = v24 + int32(108)
						v163 = v24 + int32(112)
						v164 = v24 + int32(100)
						v165 = v24 + int32(80)
						v166 = v24 + int32(84)
						v167 = v24 + int32(88)
						v168 = v24 + int32(96)
						v169 = int32(1)
					} else {
						v155 = v53
						v156 = v80
						v157 = v51
						v158 = v82
						v159 = v24 + int32(92)
						v160 = v24 + int32(116)
						v161 = v24 + int32(80)
						v162 = v24 + int32(84)
						v163 = v24 + int32(88)
						v164 = v24 + int32(124)
						v165 = v24 + int32(104)
						v166 = v24 + int32(108)
						v167 = v24 + int32(112)
						v168 = v24 + int32(120)
						v169 = int32(-1)
					}
					v174 = v158 - v155 + (v156-v157)*int32(12)
					if v55 == v84 {
						v301 = base.F64_convert_i32_s(v174 * v169)
					} else {
						v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(18548351))), 0, 1))))
						if v158 != int32(2) {
							v195 = v179
						} else {
							if v156&int32(3) != 0 {
								v195 = v179
							} else {
								v185 = base.I32_rem_u_s(v156, int32(100))
								if v185 == int32(0) {
									v189 = base.I32_rem_u_s(v156, int32(400))
									if v156 == int32(0) {
										v195 = v179
									} else {
										if v189 != 0 {
											v195 = v179
										} else {
											v195 = int32(29)
										}
									}
								} else {
									v195 = int32(29)
								}
							}
						}
						v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
						if v195 != v196 {
							v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
							v224 = v198
							v225 = v196
							v226 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4))))
							v227 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))))
							v228 = int64(60)
							v230 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))))
							v231 = int64(3600)
							v235 = int64(1000)
							v238 = float64(8.64e+07)
							v239 = base.F64_div(base.F64_convert_i64_u((v226+(v227*v228+v230*v231))*v235), v238)
							v240 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))))
							v241 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))))
							v244 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))))
							v253 = base.F64_div(base.F64_convert_i64_u((v240+(v241*v228+v244*v231))*v235), v238)
							if base.Ui32(v224) < base.Ui32(v225) {
								v269 = v174
								v270 = base.F64_sub(base.F64_sub(base.F64_add(v253, base.F64_convert_i32_u(v225)), base.F64_convert_i32_u(v224)), v239)
							} else {
								v269 = v174 - int32(1)
								v270 = base.F64_add(v253, base.F64_add(base.F64_sub(base.F64_convert_i32_u(int32(31)-v224), v239), base.F64_convert_i32_u(v225)))
							}
							v301 = base.F64_mul(base.F64_add(base.F64_div(v270, float64(31)), base.F64_convert_i32_s(v269)), base.F64_convert_i32_s(v169))
						} else {
							v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
							v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
							v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(18548351))), 0, 1))))
							if v200 != int32(2) {
								v220 = v204
							} else {
								if v199&int32(3) != 0 {
									v220 = v204
								} else {
									v210 = base.I32_rem_u_s(v199, int32(100))
									if v210 == int32(0) {
										v214 = base.I32_rem_u_s(v199, int32(400))
										if v199 == int32(0) {
											v220 = v204
										} else {
											if v214 != 0 {
												v220 = v204
											} else {
												v220 = int32(29)
											}
										}
									} else {
										v220 = int32(29)
									}
								}
							}
							v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
							if v220 == v221 {
								v301 = base.F64_convert_i32_s(v174 * v169)
							} else {
								v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
								v224 = v221
								v225 = v223
								v226 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4))))
								v227 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))))
								v228 = int64(60)
								v230 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))))
								v231 = int64(3600)
								v235 = int64(1000)
								v238 = float64(8.64e+07)
								v239 = base.F64_div(base.F64_convert_i64_u((v226+(v227*v228+v230*v231))*v235), v238)
								v240 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))))
								v241 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))))
								v244 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))))
								v253 = base.F64_div(base.F64_convert_i64_u((v240+(v241*v228+v244*v231))*v235), v238)
								if base.Ui32(v224) < base.Ui32(v225) {
									v269 = v174
									v270 = base.F64_sub(base.F64_sub(base.F64_add(v253, base.F64_convert_i32_u(v225)), base.F64_convert_i32_u(v224)), v239)
								} else {
									v269 = v174 - int32(1)
									v270 = base.F64_add(v253, base.F64_add(base.F64_sub(base.F64_convert_i32_u(int32(31)-v224), v239), base.F64_convert_i32_u(v225)))
								}
								v301 = base.F64_mul(base.F64_add(base.F64_div(v270, float64(31)), base.F64_convert_i32_s(v269)), base.F64_convert_i32_s(v169))
							}
						}
					}
				}
				m.G0 = v24 + int32(128)
				return v301
			}
		case 2:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 76, 4))) = int32(1)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 124, 4))) = v51
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 120, 4))) = v53
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 116, 4))) = v55
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 112, 4))) = v57
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 60, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 108, 4))) = v59
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 104, 4))) = v61
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
			F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v24+int32(8), v29, v66, v41)
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
				return float64(0)
			} else {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4)))
				switch v69 + int32(2) {
				case 0:
					v75 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v75)
					v301 = float64(0)
				default:
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 100, 4))) = v80
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 4))) = v82
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4))) = v84
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 4))) = v86
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = v88
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 4))) = v90
					v92 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v92)
					v97 = int64(366)
					v100 = int64(31)
					if base.Ui64(base.I64_extend_i32_u(v84)+(base.I64_extend_i32_u(v82)+base.I64_extend_i32_u(v80)*v97)*v100) <= base.Ui64(base.I64_extend_i32_u(v55)+(base.I64_extend_i32_u(v53)+base.I64_extend_i32_u(v51)*v97)*v100) {
						v155 = v82
						v156 = v51
						v157 = v80
						v158 = v53
						v159 = v24 + int32(116)
						v160 = v24 + int32(92)
						v161 = v24 + int32(104)
						v162 = v24 + int32(108)
						v163 = v24 + int32(112)
						v164 = v24 + int32(100)
						v165 = v24 + int32(80)
						v166 = v24 + int32(84)
						v167 = v24 + int32(88)
						v168 = v24 + int32(96)
						v169 = int32(1)
					} else {
						v155 = v53
						v156 = v80
						v157 = v51
						v158 = v82
						v159 = v24 + int32(92)
						v160 = v24 + int32(116)
						v161 = v24 + int32(80)
						v162 = v24 + int32(84)
						v163 = v24 + int32(88)
						v164 = v24 + int32(124)
						v165 = v24 + int32(104)
						v166 = v24 + int32(108)
						v167 = v24 + int32(112)
						v168 = v24 + int32(120)
						v169 = int32(-1)
					}
					v174 = v158 - v155 + (v156-v157)*int32(12)
					if v55 == v84 {
						v301 = base.F64_convert_i32_s(v174 * v169)
					} else {
						v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(18548351))), 0, 1))))
						if v158 != int32(2) {
							v195 = v179
						} else {
							if v156&int32(3) != 0 {
								v195 = v179
							} else {
								v185 = base.I32_rem_u_s(v156, int32(100))
								if v185 == int32(0) {
									v189 = base.I32_rem_u_s(v156, int32(400))
									if v156 == int32(0) {
										v195 = v179
									} else {
										if v189 != 0 {
											v195 = v179
										} else {
											v195 = int32(29)
										}
									}
								} else {
									v195 = int32(29)
								}
							}
						}
						v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
						if v195 != v196 {
							v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
							v224 = v198
							v225 = v196
							v226 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4))))
							v227 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))))
							v228 = int64(60)
							v230 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))))
							v231 = int64(3600)
							v235 = int64(1000)
							v238 = float64(8.64e+07)
							v239 = base.F64_div(base.F64_convert_i64_u((v226+(v227*v228+v230*v231))*v235), v238)
							v240 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))))
							v241 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))))
							v244 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))))
							v253 = base.F64_div(base.F64_convert_i64_u((v240+(v241*v228+v244*v231))*v235), v238)
							if base.Ui32(v224) < base.Ui32(v225) {
								v269 = v174
								v270 = base.F64_sub(base.F64_sub(base.F64_add(v253, base.F64_convert_i32_u(v225)), base.F64_convert_i32_u(v224)), v239)
							} else {
								v269 = v174 - int32(1)
								v270 = base.F64_add(v253, base.F64_add(base.F64_sub(base.F64_convert_i32_u(int32(31)-v224), v239), base.F64_convert_i32_u(v225)))
							}
							v301 = base.F64_mul(base.F64_add(base.F64_div(v270, float64(31)), base.F64_convert_i32_s(v269)), base.F64_convert_i32_s(v169))
						} else {
							v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
							v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
							v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(18548351))), 0, 1))))
							if v200 != int32(2) {
								v220 = v204
							} else {
								if v199&int32(3) != 0 {
									v220 = v204
								} else {
									v210 = base.I32_rem_u_s(v199, int32(100))
									if v210 == int32(0) {
										v214 = base.I32_rem_u_s(v199, int32(400))
										if v199 == int32(0) {
											v220 = v204
										} else {
											if v214 != 0 {
												v220 = v204
											} else {
												v220 = int32(29)
											}
										}
									} else {
										v220 = int32(29)
									}
								}
							}
							v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
							if v220 == v221 {
								v301 = base.F64_convert_i32_s(v174 * v169)
							} else {
								v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
								v224 = v221
								v225 = v223
								v226 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4))))
								v227 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))))
								v228 = int64(60)
								v230 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))))
								v231 = int64(3600)
								v235 = int64(1000)
								v238 = float64(8.64e+07)
								v239 = base.F64_div(base.F64_convert_i64_u((v226+(v227*v228+v230*v231))*v235), v238)
								v240 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))))
								v241 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))))
								v244 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))))
								v253 = base.F64_div(base.F64_convert_i64_u((v240+(v241*v228+v244*v231))*v235), v238)
								if base.Ui32(v224) < base.Ui32(v225) {
									v269 = v174
									v270 = base.F64_sub(base.F64_sub(base.F64_add(v253, base.F64_convert_i32_u(v225)), base.F64_convert_i32_u(v224)), v239)
								} else {
									v269 = v174 - int32(1)
									v270 = base.F64_add(v253, base.F64_add(base.F64_sub(base.F64_convert_i32_u(int32(31)-v224), v239), base.F64_convert_i32_u(v225)))
								}
								v301 = base.F64_mul(base.F64_add(base.F64_div(v270, float64(31)), base.F64_convert_i32_s(v269)), base.F64_convert_i32_s(v169))
							}
						}
					}
				case 2:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4))) = int32(1)
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 100, 4))) = v80
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 4))) = v82
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4))) = v84
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 4))) = v86
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = v88
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 4))) = v90
					v92 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v92)
					v97 = int64(366)
					v100 = int64(31)
					if base.Ui64(base.I64_extend_i32_u(v84)+(base.I64_extend_i32_u(v82)+base.I64_extend_i32_u(v80)*v97)*v100) <= base.Ui64(base.I64_extend_i32_u(v55)+(base.I64_extend_i32_u(v53)+base.I64_extend_i32_u(v51)*v97)*v100) {
						v155 = v82
						v156 = v51
						v157 = v80
						v158 = v53
						v159 = v24 + int32(116)
						v160 = v24 + int32(92)
						v161 = v24 + int32(104)
						v162 = v24 + int32(108)
						v163 = v24 + int32(112)
						v164 = v24 + int32(100)
						v165 = v24 + int32(80)
						v166 = v24 + int32(84)
						v167 = v24 + int32(88)
						v168 = v24 + int32(96)
						v169 = int32(1)
					} else {
						v155 = v53
						v156 = v80
						v157 = v51
						v158 = v82
						v159 = v24 + int32(92)
						v160 = v24 + int32(116)
						v161 = v24 + int32(80)
						v162 = v24 + int32(84)
						v163 = v24 + int32(88)
						v164 = v24 + int32(124)
						v165 = v24 + int32(104)
						v166 = v24 + int32(108)
						v167 = v24 + int32(112)
						v168 = v24 + int32(120)
						v169 = int32(-1)
					}
					v174 = v158 - v155 + (v156-v157)*int32(12)
					if v55 == v84 {
						v301 = base.F64_convert_i32_s(v174 * v169)
					} else {
						v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(18548351))), 0, 1))))
						if v158 != int32(2) {
							v195 = v179
						} else {
							if v156&int32(3) != 0 {
								v195 = v179
							} else {
								v185 = base.I32_rem_u_s(v156, int32(100))
								if v185 == int32(0) {
									v189 = base.I32_rem_u_s(v156, int32(400))
									if v156 == int32(0) {
										v195 = v179
									} else {
										if v189 != 0 {
											v195 = v179
										} else {
											v195 = int32(29)
										}
									}
								} else {
									v195 = int32(29)
								}
							}
						}
						v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
						if v195 != v196 {
							v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
							v224 = v198
							v225 = v196
							v226 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4))))
							v227 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))))
							v228 = int64(60)
							v230 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))))
							v231 = int64(3600)
							v235 = int64(1000)
							v238 = float64(8.64e+07)
							v239 = base.F64_div(base.F64_convert_i64_u((v226+(v227*v228+v230*v231))*v235), v238)
							v240 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))))
							v241 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))))
							v244 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))))
							v253 = base.F64_div(base.F64_convert_i64_u((v240+(v241*v228+v244*v231))*v235), v238)
							if base.Ui32(v224) < base.Ui32(v225) {
								v269 = v174
								v270 = base.F64_sub(base.F64_sub(base.F64_add(v253, base.F64_convert_i32_u(v225)), base.F64_convert_i32_u(v224)), v239)
							} else {
								v269 = v174 - int32(1)
								v270 = base.F64_add(v253, base.F64_add(base.F64_sub(base.F64_convert_i32_u(int32(31)-v224), v239), base.F64_convert_i32_u(v225)))
							}
							v301 = base.F64_mul(base.F64_add(base.F64_div(v270, float64(31)), base.F64_convert_i32_s(v269)), base.F64_convert_i32_s(v169))
						} else {
							v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
							v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
							v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(18548351))), 0, 1))))
							if v200 != int32(2) {
								v220 = v204
							} else {
								if v199&int32(3) != 0 {
									v220 = v204
								} else {
									v210 = base.I32_rem_u_s(v199, int32(100))
									if v210 == int32(0) {
										v214 = base.I32_rem_u_s(v199, int32(400))
										if v199 == int32(0) {
											v220 = v204
										} else {
											if v214 != 0 {
												v220 = v204
											} else {
												v220 = int32(29)
											}
										}
									} else {
										v220 = int32(29)
									}
								}
							}
							v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
							if v220 == v221 {
								v301 = base.F64_convert_i32_s(v174 * v169)
							} else {
								v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
								v224 = v221
								v225 = v223
								v226 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4))))
								v227 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))))
								v228 = int64(60)
								v230 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))))
								v231 = int64(3600)
								v235 = int64(1000)
								v238 = float64(8.64e+07)
								v239 = base.F64_div(base.F64_convert_i64_u((v226+(v227*v228+v230*v231))*v235), v238)
								v240 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))))
								v241 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))))
								v244 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))))
								v253 = base.F64_div(base.F64_convert_i64_u((v240+(v241*v228+v244*v231))*v235), v238)
								if base.Ui32(v224) < base.Ui32(v225) {
									v269 = v174
									v270 = base.F64_sub(base.F64_sub(base.F64_add(v253, base.F64_convert_i32_u(v225)), base.F64_convert_i32_u(v224)), v239)
								} else {
									v269 = v174 - int32(1)
									v270 = base.F64_add(v253, base.F64_add(base.F64_sub(base.F64_convert_i32_u(int32(31)-v224), v239), base.F64_convert_i32_u(v225)))
								}
								v301 = base.F64_mul(base.F64_add(base.F64_div(v270, float64(31)), base.F64_convert_i32_s(v269)), base.F64_convert_i32_s(v169))
							}
						}
					}
				}
				m.G0 = v24 + int32(128)
				return v301
			}
		}
	}
}
func F__ZN24Item_func_regexp_replace18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 860, 4)))
	m.T0[v17].(func(*base.Module, int32, int32))(m, v11+int32(8), l0)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v22 = int32(1)
		v26 = l0 + int32(12)
		v32 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v26, v11+int32(8), v13, int32(3), int32(15), v22)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			if v32 != 0 {
				v55 = v22
				m.G0 = v11 + int32(16)
				return v55
			} else {
				v39 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v26, v11+int32(8), v13, int32(3), int32(1), int32(0))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					if v39 != 0 {
						v55 = v22
						m.G0 = v11 + int32(16)
						return v55
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16777216)
						v44 = l0 + int32(128)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						F__ZN21Regexp_processor_pcre4initEPK15charset_info_sti(m, v44, v45)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
							F__ZN21Regexp_processor_pcre9fix_ownerEP9Item_funcP4ItemS3_(m, v44, l0, v49, v50)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v55 = int32(0)
								m.G0 = v11 + int32(16)
								return v55
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN24Item_func_regexp_replaceD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16542344)
	F__ZN21Regexp_processor_pcreD2Ev(m, l0+int32(128))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v14 == int32(1) {
			v17 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v17)
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v19)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN24Item_func_unix_timestamp25check_vcol_func_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v9 == v3 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 860, 4)))
		m.T0[v15].(func(*base.Module, int32, int32))(m, v7+int32(8), l0)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
			v23 = F__Z25mark_unsupported_functionPKcS0_Pvj(m, v20, int32(8894286), l1, int32(8))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v25 = v23
				m.G0 = v7 + int32(16)
				return v25
			}
		}
	} else {
		v25 = v3
		m.G0 = v7 + int32(16)
		return v25
	}
}
func F__ZN24Item_singlerow_subselect10check_colsEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != l1 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = l1
			F_my_error(m, int32(1241), int32(0), v6)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				m.G0 = v6 + int32(16)
				return base.B2i32(v11 != l1)
			}
		} else {
			m.G0 = v6 + int32(16)
			return base.B2i32(v11 != l1)
		}
	}
}
func F__ZN24Item_singlerow_subselect10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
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
	var v33 int32
	_ = v33
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	if v5 == int32(1) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32, int32, int32) int32)(m, v8, l1, l2)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			return v11
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 872, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v18 != 0 {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 864, 4)))
				m.T0[v31].(func(*base.Module, int32))(m, l0)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					return int32(1)
				}
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
				v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 74, 1))))
				if v21 != 0 {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 864, 4)))
					m.T0[v31].(func(*base.Module, int32))(m, l0)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						return int32(1)
					}
				} else {
					v22 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v22)
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 4)))
					v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, v20, l1, l2)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						return v26
					}
				}
			}
		}
	}
}
func F__ZN24Item_singlerow_subselect26type_extra_attributes_addrEv(m *base.Module, l0 int32) int32 {
	return l0 + int32(216)
}
