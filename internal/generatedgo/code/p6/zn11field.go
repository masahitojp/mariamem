package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11Field_float8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 float32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	return base.F64_promote_f32(v3)
}
func F__ZN11Field_short5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v15 = F__ZN9Field_num7get_intEPK15charset_info_stPKcmPxyxx(m, l0, l3, l1, l2, v8+int32(8), int64(65535), int64(-32768), int64(32767))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8)))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))) = uint16(v20)
		m.G0 = v8 + int32(16)
		return v15
	}
}
func F__ZN11Field_short5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 float64
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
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
	var v26 int32
	_ = v26
	var v30 int64
	_ = v30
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
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int64
	_ = v64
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
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int64
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int64
	_ = v133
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
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = base.F64_nearest(l1)
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
	if v13 == int32(1) {
		if base.F64_lt(v12, float64(0)) != 0 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v18 != 0 {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
				v24 = v19
			} else {
				v20 = m.G1
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
				v24 = v23
			}
			v25 = int32(0)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10364, 4)))
			if v26 < int32(2) {
				v156 = int32(1)
				v157 = v25
				v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))) = uint16(v157)
				m.G0 = v10 - int32(-64)
				return v156
			} else {
				v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10072, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10072, 8))) = v30 + int64(1)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2516, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 1056, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16248, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 688, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 64, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v37
				v43 = int32(1)
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v24, v43, int32(1264), v36, v10)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return int32(0)
				} else {
					v156 = v43
					v157 = v25
					v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))) = uint16(v157)
					m.G0 = v10 - int32(-64)
					return v156
				}
			}
		} else {
			if base.F64_gt(v12, float64(65535)) != 0 {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v52 != 0 {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
					v58 = v53
				} else {
					v54 = m.G1
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(372))), 0, 4)))
					v58 = v57
				}
				v59 = int32(65535)
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 10364, 4)))
				if v60 < int32(2) {
					v156 = int32(1)
					v157 = v59
					v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))) = uint16(v157)
					m.G0 = v10 - int32(-64)
					return v156
				} else {
					v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 10072, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 10072, 8))) = v64 + int64(1)
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 2516, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 1056, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16248, 4)))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 688, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v74
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v71
					v77 = int32(1)
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v58, v77, int32(1264), v70, v8+int32(-48))
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						return int32(0)
					} else {
						v156 = v77
						v157 = v59
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))) = uint16(v157)
						m.G0 = v10 - int32(-64)
						return v156
					}
				}
			} else {
				v154 = base.I32_trunc_sat_f64_u(v12)
				v156 = int32(0)
				v157 = v154
				v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))) = uint16(v157)
				m.G0 = v10 - int32(-64)
				return v156
			}
		}
	} else {
		if base.F64_lt(v12, float64(-32768)) != 0 {
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v87 != 0 {
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 32, 4)))
				v93 = v88
			} else {
				v89 = m.G1
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(372))), 0, 4)))
				v93 = v92
			}
			v94 = int32(32768)
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 10364, 4)))
			if v95 < int32(2) {
				v156 = int32(1)
				v157 = v94
				v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))) = uint16(v157)
				m.G0 = v10 - int32(-64)
				return v156
			} else {
				v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 10072, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 10072, 8))) = v99 + int64(1)
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 2516, 4)))
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 1056, 4)))
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16248, 4)))
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 688, 4)))
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 64, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v109
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v106
				v112 = int32(1)
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v93, v112, int32(1264), v105, v8+int32(-32))
				mBase = m.M
				v118 = m.ExcPending
				if v118 != 0 {
					return int32(0)
				} else {
					v156 = v112
					v157 = v94
					v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))) = uint16(v157)
					m.G0 = v10 - int32(-64)
					return v156
				}
			}
		} else {
			if base.F64_gt(v12, float64(32767)) != 0 {
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v121 != 0 {
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 32, 4)))
					v127 = v122
				} else {
					v123 = m.G1
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(372))), 0, 4)))
					v127 = v126
				}
				v128 = int32(32767)
				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 10364, 4)))
				if v129 < int32(2) {
					v156 = int32(1)
					v157 = v128
					v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))) = uint16(v157)
					m.G0 = v10 - int32(-64)
					return v156
				} else {
					v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 10072, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 10072, 8))) = v133 + int64(1)
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 2516, 4)))
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 1056, 4)))
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 16248, 4)))
					v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 688, 4)))
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = v143
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v140
					v146 = int32(1)
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v127, v146, int32(1264), v139, v8+int32(-16))
					mBase = m.M
					v152 = m.ExcPending
					if v152 != 0 {
						return int32(0)
					} else {
						v156 = v146
						v157 = v128
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))) = uint16(v157)
						m.G0 = v10 - int32(-64)
						return v156
					}
				}
			} else {
				v154 = base.I32_trunc_sat_f64_s(v12)
				v156 = int32(0)
				v157 = v154
				v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))) = uint16(v157)
				m.G0 = v10 - int32(-64)
				return v156
			}
		}
	}
}
func F__ZN11Field_short6unpackEPhPKhS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	v8 = l2 + int32(2)
	if base.Ui32(v8) <= base.Ui32(l3) {
		v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v10)
		v12 = v8
	} else {
		v12 = int32(0)
	}
	return v12
}
