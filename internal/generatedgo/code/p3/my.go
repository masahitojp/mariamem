package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SetMyVersion(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	v1 = l0
	if l1 == int32(0) {
		return int32(-173)
	} else {
		if l2 != 0 {
			v8 = int32(928)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v8)
			v12 = int32(2)
		} else {
			v12 = int32(0)
		}
		v13 = v12 + l1
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2, 1))) = uint8(v1)
		v15 = int32(258)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))) = uint16(v15)
		return v12 + int32(3)
	}
}
func F_my_TIME_to_str(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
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
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int64
	_ = v72
	var v77 int64
	_ = v77
	var v78 int64
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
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
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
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
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int64
	_ = v177
	var v182 int64
	_ = v182
	var v183 int64
	_ = v183
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	switch v5 + int32(2) {
	case 0, 1:
		v195 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v195)
		return int32(0)
	case 2:
		v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
		v91 = int32(45)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v91)
		v93 = int32(100)
		v94 = base.I32_div_u_s(v90, v93)
		v97 = int32(1)
		v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94&int32(255)<<(uint(v97)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v99)
		v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v90-v94*v93)&int32(65535)<<(uint(v97)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))) = uint16(v108)
		v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))) = uint8(v91)
		v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110<<(uint(v97)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 2))) = uint16(v115)
		v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
		v118 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v118)
		v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117<<(uint(v97)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v122)
		return int32(10)
	case 3:
		v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
		v11 = int32(45)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v11)
		v13 = int32(100)
		v14 = base.I32_div_u_s(v10, v13)
		v17 = int32(1)
		v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14&int32(255)<<(uint(v17)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v19)
		v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v10-v14*v13)&int32(65535)<<(uint(v17)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))) = uint16(v28)
		v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))) = uint8(v11)
		v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30<<(uint(v17)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 2))) = uint16(v35)
		v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
		v38 = int32(32)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v38)
		v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37<<(uint(v17)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v42)
		v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		v45 = int32(58)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 13, 1))) = uint8(v45)
		v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44<<(uint(v17)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 2))) = uint16(v49)
		if l2 == int32(39) {
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			if v55 != 0 {
				v56 = int32(6)
			} else {
				v56 = int32(0)
			}
			v57 = v56
		} else {
			v57 = l2
		}
		v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
		v59 = int32(58)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v59)
		v61 = int32(1)
		v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58<<(uint(v61)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))) = uint16(v63)
		v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
		v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65<<(uint(v61)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 17, 2))) = uint16(v68)
		if v57 != 0 {
			v70 = int32(46)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 19, 1))) = uint8(v70)
			v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
			v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v57)<<(uint(int32(3))%32))), 18548192, 8)))
			v78 = base.I64_div_s(v72, v77)
			v82 = F_fmt_usec(m, base.I32_wrap_i64(v78), l1+int32(20), v57)
			mBase = m.M
			v85 = v82
		} else {
			v85 = l1 + int32(19)
		}
		v86 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))) = uint8(v86)
		return v85 - l1
	case 4:
		v126 = int32(0)
		v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v128 != 0 {
			v133 = v126
		} else {
			v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v129 != 0 {
				v133 = v126
			} else {
				v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v133 = v130 * int32(24)
			}
		}
		v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v135 = v134 + v133
		v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
		if v136 != 0 {
			v137 = int32(45)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v137)
			v141 = l1 + int32(1)
		} else {
			v141 = l1
		}
		if base.Ui32(int32(100)) <= base.Ui32(v135) {
			v146 = F_longlong10_to_str(m, base.I64_extend_i32_u(v135), v141, int32(10))
			mBase = m.M
			v153 = v146
		} else {
			v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135<<(uint(int32(1))%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 2))) = uint16(v149)
			v153 = v141 + int32(2)
		}
		v154 = int32(58)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))) = uint8(v154)
		if l2 == int32(39) {
			v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			if v160 != 0 {
				v161 = int32(6)
			} else {
				v161 = int32(0)
			}
			v162 = v161
		} else {
			v162 = l2
		}
		v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
		v164 = int32(58)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 3, 1))) = uint8(v164)
		v166 = int32(1)
		v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163<<(uint(v166)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 1, 2))) = uint16(v168)
		v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
		v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170<<(uint(v166)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 2))) = uint16(v173)
		if v162 != 0 {
			v175 = int32(46)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 6, 1))) = uint8(v175)
			v177 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
			v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v162)<<(uint(int32(3))%32))), 18548192, 8)))
			v183 = base.I64_div_s(v177, v182)
			v187 = F_fmt_usec(m, base.I32_wrap_i64(v183), v153+int32(7), v162)
			mBase = m.M
			v190 = v187
		} else {
			v190 = v153 + int32(6)
		}
		v191 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))) = uint8(v191)
		return v190 - l1
	default:
		return int32(0)
	}
}
func F_my_atof(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v15 float64
	_ = v15
	var v18 int32
	_ = v18
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = l0 + int32(65535)
	v15 = F_my_strtod(m, l0, v6+int32(8), v6+int32(12))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return float64(0)
	} else {
		m.G0 = v6 + int32(16)
		return v15
	}
}
func F_my_base64_encode_max_arg_length(m *base.Module) int32 {
	return int32(1589695686)
}
func F_my_basename(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	v4 = int32(8861934)
	if l0 == int32(0) {
		v32 = v4
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
		if v7 == int32(0) {
			v32 = v4
		} else {
			if v7 == int32(47) {
				v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
				if v12 == int32(0) {
					v28 = l0
				} else {
					v17 = l0
					v18 = l0 + int32(1)
					v19 = v7
					for {
						if v19 == int32(47) {
							v24 = v18
							v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
							v17 = v24
							v18 = v18 + int32(1)
							v19 = v25
							continue
						} else {
						}
						if v19 == int32(92) {
							v24 = v18
							v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
							v17 = v24
							v18 = v18 + int32(1)
							v19 = v25
							continue
						} else {
						}
						if v19 != 0 {
							v24 = v17
							v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
							v17 = v24
							v18 = v18 + int32(1)
							v19 = v25
							continue
						} else {
							break
						}
						break
					}
					v28 = v17
				}
			} else {
				v17 = l0
				v18 = l0 + int32(1)
				v19 = v7
				for {
					if v19 == int32(47) {
						v24 = v18
						v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
						v17 = v24
						v18 = v18 + int32(1)
						v19 = v25
						continue
					} else {
					}
					if v19 == int32(92) {
						v24 = v18
						v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
						v17 = v24
						v18 = v18 + int32(1)
						v19 = v25
						continue
					} else {
					}
					if v19 != 0 {
						v24 = v17
						v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
						v17 = v24
						v18 = v18 + int32(1)
						v19 = v25
						continue
					} else {
						break
					}
					break
				}
				v28 = v17
			}
			v32 = v28
		}
	}
	return v32
}
func F_my_copy_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	if base.Ui32(l4) < base.Ui32(l2) {
		v9 = l4
	} else {
		v9 = l2
	}
	if base.Ui32(v9) < base.Ui32(l5) {
		v11 = v9
	} else {
		v11 = l5
	}
	if v11 == int32(0) {
	} else {
		if v11 == int32(0) {
		} else {
			base.MemoryCopy(m, l1, l3, v11)
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v11 + l3
	return v11
}
func F_my_create_backup_name(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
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
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v10)
	F_get_date(m, v8|int32(1), int32(17), int32(6), l2)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return
	} else {
		v18 = F_strlen(m, v8)
		mBase = m.M
		v19 = v18 + v8
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8764299, 0, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 1))) = uint8(v21)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8764295, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v24
		if (l0^l1)&int32(3) != 0 {
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
			v109 = l0
			v110 = l1
			v111 = v31
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v111)
			if v111&int32(255) == int32(0) {
				v138 = v109
			} else {
				v122 = v110 + int32(1)
				v123 = v109
				for {
					v124 = int32(1)
					v125 = v123 + v124
					v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
					if v126 != 0 {
						v122 = v122 + v124
						v123 = v125
						continue
					} else {
						break
					}
					break
				}
				v133 = v125
				v138 = v133
			}
		} else {
			if l1&int32(3) == int32(0) {
				v80 = l0
				v81 = l1
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
				v88 = int32(-2139062144)
				if (int32(16843008)-v85|v85)&v88 != v88 {
					v109 = v80
					v110 = v81
					v111 = v85
				} else {
					v92 = v80
					v93 = v81
					v94 = v85
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v94
						v97 = int32(4)
						v98 = v92 + v97
						v101 = v93 + v97
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
						v105 = int32(-2139062144)
						if (int32(16843008)-v102|v102)&v105 == v105 {
							v92 = v98
							v93 = v101
							v94 = v102
							continue
						} else {
							break
						}
						break
					}
					v109 = v98
					v110 = v101
					v111 = v102
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v111)
				if v111&int32(255) == int32(0) {
					v138 = v109
				} else {
					v122 = v110 + int32(1)
					v123 = v109
					for {
						v124 = int32(1)
						v125 = v123 + v124
						v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
						if v126 != 0 {
							v122 = v122 + v124
							v123 = v125
							continue
						} else {
							break
						}
						break
					}
					v133 = v125
					v138 = v133
				}
			} else {
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v36)
				if v36 == int32(0) {
					v138 = l0
				} else {
					v40 = int32(1)
					v41 = l0 + v40
					v43 = l1 + v40
					if v43&int32(3) == int32(0) {
						v80 = v41
						v81 = v43
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
						v88 = int32(-2139062144)
						if (int32(16843008)-v85|v85)&v88 != v88 {
							v109 = v80
							v110 = v81
							v111 = v85
						} else {
							v92 = v80
							v93 = v81
							v94 = v85
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v94
								v97 = int32(4)
								v98 = v92 + v97
								v101 = v93 + v97
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
								v105 = int32(-2139062144)
								if (int32(16843008)-v102|v102)&v105 == v105 {
									v92 = v98
									v93 = v101
									v94 = v102
									continue
								} else {
									break
								}
								break
							}
							v109 = v98
							v110 = v101
							v111 = v102
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v111)
						if v111&int32(255) == int32(0) {
							v138 = v109
						} else {
							v122 = v110 + int32(1)
							v123 = v109
							for {
								v124 = int32(1)
								v125 = v123 + v124
								v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
								if v126 != 0 {
									v122 = v122 + v124
									v123 = v125
									continue
								} else {
									break
								}
								break
							}
							v133 = v125
							v138 = v133
						}
					} else {
						v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v48)
						if v48 == int32(0) {
							v133 = v41
							v138 = v133
						} else {
							v52 = int32(2)
							v53 = l0 + v52
							v55 = l1 + v52
							if v55&int32(3) == int32(0) {
								v80 = v53
								v81 = v55
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
								v88 = int32(-2139062144)
								if (int32(16843008)-v85|v85)&v88 != v88 {
									v109 = v80
									v110 = v81
									v111 = v85
								} else {
									v92 = v80
									v93 = v81
									v94 = v85
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v94
										v97 = int32(4)
										v98 = v92 + v97
										v101 = v93 + v97
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
										v105 = int32(-2139062144)
										if (int32(16843008)-v102|v102)&v105 == v105 {
											v92 = v98
											v93 = v101
											v94 = v102
											continue
										} else {
											break
										}
										break
									}
									v109 = v98
									v110 = v101
									v111 = v102
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v111)
								if v111&int32(255) == int32(0) {
									v138 = v109
								} else {
									v122 = v110 + int32(1)
									v123 = v109
									for {
										v124 = int32(1)
										v125 = v123 + v124
										v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
										if v126 != 0 {
											v122 = v122 + v124
											v123 = v125
											continue
										} else {
											break
										}
										break
									}
									v133 = v125
									v138 = v133
								}
							} else {
								v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v60)
								if v60 == int32(0) {
									v133 = v53
									v138 = v133
								} else {
									v64 = int32(3)
									v65 = l0 + v64
									v67 = l1 + v64
									if v67&v64 == int32(0) {
										v80 = v65
										v81 = v67
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
										v88 = int32(-2139062144)
										if (int32(16843008)-v85|v85)&v88 != v88 {
											v109 = v80
											v110 = v81
											v111 = v85
										} else {
											v92 = v80
											v93 = v81
											v94 = v85
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v94
												v97 = int32(4)
												v98 = v92 + v97
												v101 = v93 + v97
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
												v105 = int32(-2139062144)
												if (int32(16843008)-v102|v102)&v105 == v105 {
													v92 = v98
													v93 = v101
													v94 = v102
													continue
												} else {
													break
												}
												break
											}
											v109 = v98
											v110 = v101
											v111 = v102
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v111)
										if v111&int32(255) == int32(0) {
											v138 = v109
										} else {
											v122 = v110 + int32(1)
											v123 = v109
											for {
												v124 = int32(1)
												v125 = v123 + v124
												v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
												if v126 != 0 {
													v122 = v122 + v124
													v123 = v125
													continue
												} else {
													break
												}
												break
											}
											v133 = v125
											v138 = v133
										}
									} else {
										v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v72)
										if v72 == int32(0) {
											v133 = v65
											v138 = v133
										} else {
											v76 = int32(4)
											v80 = l0 + v76
											v81 = l1 + v76
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
											v88 = int32(-2139062144)
											if (int32(16843008)-v85|v85)&v88 != v88 {
												v109 = v80
												v110 = v81
												v111 = v85
											} else {
												v92 = v80
												v93 = v81
												v94 = v85
												for {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v94
													v97 = int32(4)
													v98 = v92 + v97
													v101 = v93 + v97
													v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
													v105 = int32(-2139062144)
													if (int32(16843008)-v102|v102)&v105 == v105 {
														v92 = v98
														v93 = v101
														v94 = v102
														continue
													} else {
														break
													}
													break
												}
												v109 = v98
												v110 = v101
												v111 = v102
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v111)
											if v111&int32(255) == int32(0) {
												v138 = v109
											} else {
												v122 = v110 + int32(1)
												v123 = v109
												for {
													v124 = int32(1)
													v125 = v123 + v124
													v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
													if v126 != 0 {
														v122 = v122 + v124
														v123 = v125
														continue
													} else {
														break
													}
													break
												}
												v133 = v125
												v138 = v133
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
		v139 = F___stpcpy(m, v138, v8)
		mBase = m.M
		m.G0 = v8 + int32(32)
		return
	}
}
func F_my_create_with_symlink(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(544)
	m.G0 = v10
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18893360, 0, 1))))
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v59 = l3 & int32(256)
	if v59 != 0 {
		goto L21
	} else {
		goto L22
	}
L2:
	;
	if l0 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if l0 == int32(0) {
		v56 = l1
		v57 = v5
		goto L1
	} else {
		goto L8
	}
L5:
	;
	v14 = l0
	goto L7
L6:
	;
	v14 = l1
	goto L7
L7:
	;
	v56 = v14
	v57 = v5
	goto L1
L8:
	;
	v19 = F_my_realpath(m, v10+int32(32), l0)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(32))), 0, 1))))
	if v28 == int32(0) {
		v51 = v27
		v52 = v28
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v56 = l1
	v57 = base.B2i32(v52-v51 != int32(0))
	goto L1
L12:
	;
	goto L11
L13:
	;
	if v27 != v28 {
		v51 = v27
		v52 = v28
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v36 = v10 + int32(33)
	v37 = l1 + int32(1)
	goto L15
L15:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	if v41 == int32(0) {
		v51 = v40
		v52 = v41
		goto L12
	} else {
		goto L17
	}
L16:
	;
	v51 = v40
	v52 = v41
	goto L12
L17:
	;
	v44 = int32(1)
	if v40 == v41 {
		v36 = v36 + v44
		v37 = v37 + v44
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	m.G0 = v10 + int32(544)
	return v138
L20:
	;
	v138 = int32(-1)
	goto L19
L21:
	;
	v105 = F_my_create(m, v56, int32(0), l2, l3)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L9
	} else {
		goto L34
	}
L22:
	;
	v61 = F_access(m, v56, int32(0))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L9
	} else {
		goto L23
	}
L23:
	;
	if v61 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v65 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = int32(20)
	v68 = m.G1
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(368))), 0, 4)))
	goto L27
L25:
	;
	goto L26
L26:
	;
	if v57 == int32(0) {
		goto L21
	} else {
		goto L29
	}
L27:
	;
	v72 = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v72
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v72
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v56
	F_my_error(m, int32(1), int32(0), v10)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L9
	} else {
		goto L28
	}
L28:
	;
	goto L20
L29:
	;
	v84 = F_access(m, l0, int32(0))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L9
	} else {
		goto L30
	}
L30:
	;
	if v84 != 0 {
		goto L21
	} else {
		goto L31
	}
L31:
	;
	v86 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = int32(20)
	v89 = m.G1
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(368))), 0, 4)))
	goto L32
L32:
	;
	v93 = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = l0
	F_my_error(m, int32(1), int32(0), v10+int32(16))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L9
	} else {
		goto L33
	}
L33:
	;
	goto L20
L34:
	;
	if v105 < int32(0) {
		v138 = v105
		goto L19
	} else {
		goto L35
	}
L35:
	;
	if v57 == int32(0) {
		v138 = v105
		goto L19
	} else {
		goto L36
	}
L36:
	;
	if v59 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v112 = F_my_delete(m, l0, int32(0))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L9
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v114 = F_my_symlink(m, v56, l0, l3)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L9
	} else {
		goto L41
	}
L40:
	;
	goto L39
L41:
	;
	if v114 == int32(0) {
		v138 = v105
		goto L19
	} else {
		goto L42
	}
L42:
	;
	v118 = m.G1
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(368))), 0, 4)))
	goto L43
L43:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v124 = F_my_close(m, v105, int32(0))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L9
	} else {
		goto L44
	}
L44:
	;
	v127 = F_my_delete(m, v56, int32(0))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L9
	} else {
		goto L45
	}
L45:
	;
	v129 = m.G1
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(368))), 0, 4)))
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v122
	goto L20
}
func F_my_datetime_to_str(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int64
	_ = v68
	var v73 int64
	_ = v73
	var v74 int64
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v7 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v7)
	v9 = int32(100)
	v10 = base.I32_div_u_s(v6, v9)
	v13 = int32(1)
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10&int32(255)<<(uint(v13)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v15)
	v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v6-v10*v9)&int32(65535)<<(uint(v13)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))) = uint16(v24)
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))) = uint8(v7)
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26<<(uint(v13)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 2))) = uint16(v31)
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	v34 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v34)
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33<<(uint(v13)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v38)
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v41 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 13, 1))) = uint8(v41)
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40<<(uint(v13)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 2))) = uint16(v45)
	if l2 == int32(39) {
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v51 != 0 {
			v52 = int32(6)
		} else {
			v52 = int32(0)
		}
		v53 = v52
	} else {
		v53 = l2
	}
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	v55 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v55)
	v57 = int32(1)
	v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54<<(uint(v57)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))) = uint16(v59)
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61<<(uint(v57)%32))), 16017632, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 17, 2))) = uint16(v64)
	if v53 != 0 {
		v66 = int32(46)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 19, 1))) = uint8(v66)
		v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
		v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v53)<<(uint(int32(3))%32))), 18548192, 8)))
		v74 = base.I64_div_s(v68, v73)
		v75 = base.I32_wrap_i64(v74)
		v77 = l1 + int32(20)
		switch v53 - int32(1) {
		case 0:
			v81 = base.I32_rem_u_s(v75, int32(10))
			v83 = v81 | int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v83)
			v194 = l1 + int32(21)
		case 1:
			v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75&int32(255)<<(uint(int32(1))%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))) = uint16(v91)
			v194 = l1 + int32(22)
		case 2:
			v95 = int32(100)
			v96 = base.I32_div_u_s(v75, v95)
			v98 = base.I32_rem_u_s(v96, int32(10))
			v100 = v98 | int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v100)
			v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v75-v96*v95)<<(uint(int32(1))%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 2))) = uint16(v107)
			v194 = l1 + int32(23)
		case 3:
			v111 = int32(65535)
			v113 = int32(100)
			v114 = base.I32_div_u_s(v75&v111, v113)
			v117 = int32(1)
			v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114&int32(255)<<(uint(v117)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))) = uint16(v119)
			v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v75-v114*v113)&v111<<(uint(v117)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2, 2))) = uint16(v128)
			v194 = l1 + int32(24)
		case 4:
			v132 = int32(10000)
			v133 = base.I32_div_u_s(v75, v132)
			v135 = base.I32_rem_u_s(v133, int32(10))
			v137 = v135 | int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v137)
			v140 = base.I32_rem_u_s(v75, v132)
			v141 = int32(100)
			v142 = base.I32_div_u_s(v140, v141)
			v143 = int32(1)
			v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142<<(uint(v143)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 2))) = uint16(v145)
			v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v140-v142*v141)&int32(65535)<<(uint(v143)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 3, 2))) = uint16(v154)
			v194 = l1 + int32(25)
		case 5:
			v158 = int32(10000)
			v159 = base.I32_div_u_s(v75, v158)
			v162 = int32(1)
			v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159&int32(255)<<(uint(v162)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))) = uint16(v164)
			v168 = v75 - v159*v158
			v169 = int32(65535)
			v171 = int32(100)
			v172 = base.I32_div_u_s(v168&v169, v171)
			v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172<<(uint(v162)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2, 2))) = uint16(v175)
			v184 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v168-v172*v171)&v169<<(uint(v162)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 2))) = uint16(v184)
			v189 = l1 + int32(26)
			v194 = v189
		default:
			v189 = v77
			v194 = v189
		}
		v197 = v194
	} else {
		v197 = l1 + int32(19)
	}
	v198 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))) = uint8(v198)
	return v197 - l1
}
func F_my_error_register(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893428, 0, 4)))
	v10 = int32(16)
	v12 = F_my_malloc(m, v10, v10)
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
	if v12 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l0
	v23 = int32(18491696)
	goto L7
L4:
	;
	v46 = int32(1)
	goto L5
L5:
	;
	return v46
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v12
	v46 = int32(0)
	goto L5
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v26 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	if base.Ui32(l2) < base.Ui32(v31) {
		goto L6
	} else {
		goto L11
	}
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	if base.Ui32(v29) <= base.Ui32(l1) {
		v23 = v26
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	F_my_free(m, v12)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	return int32(1)
}
func F_my_error_unregister(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var __phi12 int32
	_ = __phi12
	var v13 int32
	_ = v13
	var __phi13 int32
	_ = __phi13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18491696, 0, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	__phi12 = v6
	__phi13 = int32(18491696)
	v12 = __phi12
	v13 = __phi13
	goto L3
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if l0 == v14 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v19
	F_my_free(m, v12)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	goto L4
L6:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v16 == l1 {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v18 != 0 {
		__phi12 = v18
		__phi13 = v12
		v12 = __phi12
		v13 = __phi13
		goto L3
	} else {
		goto L10
	}
L9:
	;
	goto L8
L10:
	;
	goto L1
L11:
	;
	return
L12:
	;
	goto L1
}
func F_my_fclose(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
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
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v13 < v3 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		v22 = v16
	} else {
		v17 = F___lockfile(m, l0)
		mBase = m.M
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		if v17 == int32(0) {
			v22 = v18
		} else {
			F___unlockfile(m, l0)
			mBase = m.M
			v22 = v18
		}
	}
	if v22 < int32(0) {
		v26 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(8)
		v30 = int32(-1)
	} else {
		v30 = v22
	}
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126864, 0, 4)))
	if base.Ui32(v32) <= base.Ui32(v30) {
		v52 = v3
	} else {
		v35 = v30 << (uint(int32(3)) % 32)
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126868, 0, 4)))
		v38 = v35 + v37
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
		if v39 == int32(0) {
			v52 = v3
		} else {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
			v43 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v43
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126868, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v35)), 4, 4))) = v43
			v52 = v42
		}
	}
	v53 = F_fclose(m, l0)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		return
	} else {
		if v53 < int32(0) {
			v57 = m.G1
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
			v59 = m.G1
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v58
			if l1&int32(24) == int32(0) {
				if v52 != 0 {
					F_my_free(m, v52)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return
					} else {
						m.G0 = v9 + int32(16)
						return
					}
				} else {
					m.G0 = v9 + int32(16)
					return
				}
			} else {
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v68
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v52
				v71 = int32(4)
				F_my_error(m, v71, v71, v9)
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
					return
				} else {
					if v52 != 0 {
						F_my_free(m, v52)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							m.G0 = v9 + int32(16)
							return
						}
					} else {
						m.G0 = v9 + int32(16)
						return
					}
				}
			}
		} else {
			v75 = int32(18892800)
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892800, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892800, 0, 4))) = v77 - int32(1)
			if v52 != 0 {
				F_my_free(m, v52)
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					return
				} else {
					m.G0 = v9 + int32(16)
					return
				}
			} else {
				m.G0 = v9 + int32(16)
				return
			}
		}
	}
}
func F_my_fcvt(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int64
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v281 int64
	_ = v281
	var v297 int32
	_ = v297
	v14 = m.G0
	v16 = v14 - int32(1856)
	m.G0 = v16
	v25 = F_dtoa(m, l0, int32(5), l1, v16+int32(1852), v16+int32(1848), v16+int32(1844), v16)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return int32(0)
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1852, 4)))
		if v29 == int32(9999) {
			if base.B2i32(base.Ui32(v25) < base.Ui32(v16+int32(1840)))&base.B2i32(base.Ui32(v16) <= base.Ui32(v25)) == int32(0) {
				if v25 == int32(0) {
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v42 == int32(0) {
					} else {
						v46 = F_malloc_usable_size(m, v25)
						mBase = m.M
						v49 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v46))
					}
				}
				F_dlfree(m, v25)
				mBase = m.M
			} else {
			}
			v51 = int32(48)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v51)
			v297 = int32(1)
		} else {
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1844, 4)))
			if base.F64_eq(l0, float64(0)) != 0 {
				v64 = l2
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1848, 4)))
				if v57 == int32(0) {
					v64 = l2
				} else {
					v60 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v60)
					v64 = l2 + int32(1)
				}
			}
			v65 = v54 - v25
			if int32(0) < v29 {
				v81 = v64
			} else {
				v68 = int32(11824)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))) = uint16(v68)
				v71 = v64 + int32(2)
				if int32(0) <= v29 {
					v81 = v71
				} else {
					v75 = int32(0) - v29
					if v75 != 0 {
						base.MemoryFill(m, v71, int32(48), v75)
					} else {
					}
					v81 = v64 - v29 + int32(2)
				}
			}
			v84 = int32(1)
			if v65 <= int32(0) {
				v192 = v81
				v194 = v29
				v195 = v84
			} else {
				if v25 == v54-int32(1) {
					v150 = v81
					v154 = v84
					v160 = v25
					v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v161)
					v164 = v150 + int32(1)
					v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1852, 4)))
					if v154 != v165 {
						v176 = v164
					} else {
						if v65 <= v154 {
							v176 = v164
						} else {
							v168 = int32(46)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 1, 1))) = uint8(v168)
							v176 = v150 + int32(2)
						}
					}
				} else {
					v98 = v81
					v101 = int32(0)
					for {
						v108 = v101 + v25
						v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))) = uint8(v109)
						v111 = int32(1)
						v112 = v98 + v111
						v114 = v101 + v111
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1852, 4)))
						if v114 != v115 {
							v122 = v112
						} else {
							if v65 <= v114 {
								v122 = v112
							} else {
								v118 = int32(46)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1, 1))) = uint8(v118)
								v122 = v98 + int32(2)
							}
						}
						v123 = int32(1)
						v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v123)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v125)
						v128 = v122 + v123
						v130 = v101 + int32(2)
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1852, 4)))
						if v130 != v131 {
							v138 = v128
						} else {
							if v65 <= v130 {
								v138 = v128
							} else {
								v134 = int32(46)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 1, 1))) = uint8(v134)
								v138 = v122 + int32(2)
							}
						}
						v140 = v101 + int32(2)
						if v130 != v65&int32(2147483646) {
							v98 = v138
							v101 = v140
							continue
						} else {
							break
						}
						break
					}
					if v65&int32(1) == int32(0) {
						v176 = v138
					} else {
						v150 = v138
						v154 = v101 + int32(3)
						v160 = v140 + v25
						v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v161)
						v164 = v150 + int32(1)
						v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1852, 4)))
						if v154 != v165 {
							v176 = v164
						} else {
							if v65 <= v154 {
								v176 = v164
							} else {
								v168 = int32(46)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 1, 1))) = uint8(v168)
								v176 = v150 + int32(2)
							}
						}
					}
				}
				v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1852, 4)))
				v192 = v176
				v194 = v187
				v195 = v65 + int32(1)
			}
			if v195 <= v194 {
				v207 = v195 - int32(1)
				v208 = v192
				for {
					v217 = int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v217)
					v219 = int32(1)
					v220 = v208 + v219
					v222 = v207 + v219
					v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1852, 4)))
					if v222 < v223 {
						v207 = v222
						v208 = v220
						continue
					} else {
						break
					}
					break
				}
				v229 = v220
				v231 = v223
			} else {
				v229 = v192
				v231 = v194
			}
			if l1 <= int32(0) {
				v260 = v229
			} else {
				if v65 <= v231 {
					v241 = int32(46)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))) = uint8(v241)
					v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1852, 4)))
					v246 = v229 + int32(1)
					v247 = v243
				} else {
					v246 = v229
					v247 = v231
				}
				v248 = v65 - v247
				v249 = int32(0)
				if v249 < v248 {
					v252 = v248
				} else {
					v252 = v249
				}
				v253 = l1 - v252
				if v253 <= int32(0) {
					v260 = v246
				} else {
					if v253 != 0 {
						base.MemoryFill(m, v246, int32(48), v253)
					} else {
					}
					v260 = v253 + v246
				}
			}
			v262 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 1))) = uint8(v262)
			if base.B2i32(base.Ui32(v25) < base.Ui32(v16+int32(1840)))&base.B2i32(base.Ui32(v16) <= base.Ui32(v25)) == v262 {
				if v25 == int32(0) {
				} else {
					v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v274 == int32(0) {
					} else {
						v278 = F_malloc_usable_size(m, v25)
						mBase = m.M
						v281 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v278))
					}
				}
				F_dlfree(m, v25)
				mBase = m.M
			} else {
			}
			v297 = v260 - l2
		}
		m.G0 = v16 + int32(1856)
		return v297
	}
}
func F_my_fill_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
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
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l3 <= int32(127) {
		if l2 != 0 {
			base.MemoryFill(m, l1, l3, l2)
		} else {
		}
		m.G0 = v9 + int32(16)
		return
	} else {
		v14 = l1 + l2
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, v9+int32(6), v9+int32(16))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			v23 = base.I32_extend8_s(v21)
			if v23 <= l2 {
				v29 = int32(0)
				for {
					if v23 != 0 {
						base.MemoryCopy(m, l1+v29, v9+int32(6), v23)
					} else {
					}
					v37 = v29 + v23
					if base.Ui32(l1+v23+v37) <= base.Ui32(v14) {
						v29 = v37
						continue
					} else {
						break
					}
					break
				}
				v42 = l1 + v37
			} else {
				v42 = l1
			}
			if base.Ui32(v14) <= base.Ui32(v42) {
			} else {
				v48 = v14 - v42
				if v48 == int32(0) {
				} else {
					base.MemoryFill(m, v42, int32(32), v48)
				}
			}
			m.G0 = v9 + int32(16)
			return
		}
	}
}
func F_my_like_range_simple(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v116 int32
	_ = v116
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v347 int32
	_ = v347
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	v23 = l6 + l7
	if l2 == int32(0) {
		v347 = l8
		v361 = l7
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return int32(0)
L2:
	;
	v362 = v361 - l7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4))) = v362
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v362
	if v361 == v23 {
		goto L1
	} else {
		goto L46
	}
L3:
	;
	if l6 == int32(0) {
		v347 = l8
		v361 = l7
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if base.Ui32(l6) < base.Ui32(v28) {
		v347 = l8
		v361 = l7
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v30 = l1 + l2
	v32 = l0 + int32(96)
	v35 = base.I32_div_u_s(l6, v28)
	v36 = int32(255)
	v44 = l1
	v45 = int32(0)
	v57 = v35
	v58 = l6
	goto L6
L6:
	;
	v65 = v45 + l7
	v66 = v45 + l8
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	if v67 != l3&v36 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v335 = int32(1)
	v347 = v66 + v335
	v361 = v65 + v335
	goto L2
L8:
	;
	v323 = v321 + int32(1)
	if v323 == v30 {
		goto L42
	} else {
		goto L43
	}
L9:
	;
	if v67 == l4&v36 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v70 = v44 + int32(1)
	if v70 == v30 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v72)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v72)
	v321 = v70
	goto L8
L12:
	;
	v321 = v44
	goto L8
L13:
	;
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v77)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v79)
	goto L12
L14:
	;
	goto L15
L15:
	;
	if v67 == l5&v36 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v82&int32(131088) != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v67)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v67)
	goto L12
L19:
	;
	v85 = v45
	goto L21
L20:
	;
	v85 = l6
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4))) = l6
	v88 = l6 - v45
	if base.Ui32(v88) < base.Ui32(int32(20)) {
		v152 = v66
		v158 = v65
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v171 = (v23 - v158) & int32(7)
	if v171 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L23:
	;
	v92 = l6 + l8
	if base.B2i32(base.Ui32(v66) < base.Ui32(v23))&base.B2i32(base.Ui32(v65) < base.Ui32(v92)) != 0 {
		v152 = v66
		v158 = v65
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v96 = l0 + int32(100)
	if base.B2i32(base.Ui32(v65) < base.Ui32(v96))&base.B2i32(base.Ui32(v32) < base.Ui32(v23)) != 0 {
		v152 = v66
		v158 = v65
		goto L22
	} else {
		goto L25
	}
L25:
	;
	if base.B2i32(base.Ui32(v66) < base.Ui32(v96))&base.B2i32(base.Ui32(v32) < base.Ui32(v92)) != 0 {
		v152 = v66
		v158 = v65
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v103 = v45 + l7
	v104 = int32(-4)
	v105 = v58 & v104
	v107 = v45 + l8
	v110 = v88 & v104
	v111 = int32(0)
	v112, v112__h = base.Simd_p_v128_load8_splat(m, v32, v111)
	v116 = v111
	goto L27
L27:
	;
	v137 = int32(0)
	base.Simd_p_v128_store32_lane(m, v116+v107, v137, v137, v112, v112__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v103)), 0, 4))) = v137
	v144 = v116 + int32(4)
	if v110 != v144 {
		v116 = v144
		goto L27
	} else {
		goto L29
	}
L28:
	;
	if v110 == v88 {
		goto L1
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	v152 = v107 + v105
	v158 = v103 + v105
	goto L22
L31:
	;
	if base.Ui32(int32(-8)) < base.Ui32(v158-v23) {
		goto L1
	} else {
		goto L38
	}
L32:
	;
	v208 = v158
	v211 = v152
	goto L31
L33:
	;
	goto L34
L34:
	;
	v175 = v171
	v176 = v158
	v179 = v152
	goto L35
L35:
	;
	v196 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v196)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v198)
	v200 = int32(1)
	v201 = v179 + v200
	v203 = v176 + v200
	v205 = v175 - v200
	if v205 != 0 {
		v175 = v205
		v176 = v203
		v179 = v201
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v208 = v203
	v211 = v201
	goto L31
L37:
	;
	goto L36
L38:
	;
	v233 = v208
	v236 = v211
	goto L39
L39:
	;
	v253 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v253)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v255)
	v257 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v257)), 0, 1))) = uint8(v253)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v257)), 0, 1))) = uint8(v263)
	v265 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v265)), 0, 1))) = uint8(v253)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v265)), 0, 1))) = uint8(v271)
	v273 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v273)), 0, 1))) = uint8(v253)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v273)), 0, 1))) = uint8(v279)
	v281 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v281)), 0, 1))) = uint8(v253)
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v281)), 0, 1))) = uint8(v287)
	v289 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v289)), 0, 1))) = uint8(v253)
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v289)), 0, 1))) = uint8(v295)
	v297 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v297)), 0, 1))) = uint8(v253)
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v297)), 0, 1))) = uint8(v303)
	v305 = int32(7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v305)), 0, 1))) = uint8(v253)
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v305)), 0, 1))) = uint8(v311)
	v313 = int32(8)
	v316 = v233 + v313
	if v316 != v23 {
		v233 = v316
		v236 = v236 + v313
		goto L39
	} else {
		goto L41
	}
L40:
	;
	goto L1
L41:
	;
	goto L40
L42:
	;
	goto L7
L43:
	;
	if v45 == l6-int32(1) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v326 = int32(1)
	v331 = v57 - v326
	if v331 != 0 {
		v44 = v323
		v45 = v45 + v326
		v57 = v331
		v58 = v58 - v326
		goto L6
	} else {
		goto L45
	}
L45:
	;
	goto L42
L46:
	;
	v366 = v23 - v361
	v367 = int32(0)
	v368 = base.B2i32(v366 == v367)
	if v368 == v367 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	base.MemoryFill(m, v347, int32(32), v366)
	goto L49
L48:
	;
	goto L49
L49:
	;
	if v366 == v367 {
		goto L1
	} else {
		goto L50
	}
L50:
	;
	base.MemoryFill(m, v361, int32(32), v366)
	goto L1
}
func F_my_md5_result(m *base.Module, l0 int32, l1 int32) {
	var v3 int32
	_ = v3
	v3 = F_wc_Md5Final(m, l0, l1)
	return
}
func F_my_memdup(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_my_malloc(m, l1, l2)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 == int32(0) {
		} else {
			if l1 == int32(0) {
			} else {
				base.MemoryCopy(m, v4, l0, l1)
			}
		}
		return v4
	}
}
func F_my_multi_malloc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = l1 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v15 != 0 {
		v18 = v13
		v20 = v3
		for {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v28 = (v23+int32(7))&int32(-8) + v20
			v32 = v18 + int32(8)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(4))), 0, 4)))
			if v33 != 0 {
				v18 = v32
				v20 = v28
				continue
			} else {
				break
			}
			break
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v32
		v39 = v28
	} else {
		v39 = v3
	}
	v42 = F_my_malloc(m, v39, l0)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		return int32(0)
	} else {
		if v42 == int32(0) {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l1 + int32(4)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v51 == int32(0) {
			} else {
				v56 = v51
				v58 = v42
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v58
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v62 + int32(4)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v62 + int32(8)
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
					if v75 != 0 {
						v56 = v75
						v58 = v58 + (v66+int32(7))&int32(-8)
						continue
					} else {
						break
					}
					break
				}
			}
		}
		m.G0 = v10 + int32(16)
		return v42
	}
}
func F_my_multi_malloc_large(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int64
	_ = v21
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v36 int64
	_ = v36
	var v37 int32
	_ = v37
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = l1 + int32(4)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v16 != 0 {
		v17 = l1
		v21 = int64(0)
		for {
			v28 = (v17 + int32(11)) & int32(-8)
			v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
			v36 = (v31+int64(7))&int64(4294967288) + v21
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
			if v37 != 0 {
				v17 = v28 + int32(8)
				v21 = v36
				continue
			} else {
				break
			}
			break
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v28 + int32(12)
		v51 = base.I32_wrap_i64(v36)
	} else {
		v51 = int32(0)
	}
	v53 = F_my_malloc(m, v51, int32(32))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		return int32(0)
	} else {
		if v53 == int32(0) {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = l1 + int32(4)
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v62 == int32(0) {
			} else {
				v65 = v62
				v67 = v53
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v67
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
					v75 = int32(7)
					v77 = int32(-8)
					v78 = (v74 + v75) & v77
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v78 + int32(12)
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4)))
					if v88 != 0 {
						v65 = v88
						v67 = v67 + (v82+v75)&v77
						continue
					} else {
						break
					}
					break
				}
			}
		}
		m.G0 = v11 + int32(16)
		return v53
	}
}
func F_my_net_set_write_timeout(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v3 == l1 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = l1
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v6 == int32(0) {
			return
		} else {
			F_vio_timeout(m, v6, int32(1), l1)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F_my_numchars_8bit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return l2 - l1
}
func F_my_propagate_simple(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return int32(1)
}
func F_my_register_filename(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if int32(0) <= l0 {
		v17 = base.AtomicRmwAdd32(m, int32(0), int32(18892820), int32(1))
		if l4&int32(8196) != 0 {
			v79 = l0
			m.G0 = v10 + int32(16)
			return v79
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126864, 0, 4)))
			if base.Ui32(v21) <= base.Ui32(l0) {
				v79 = l0
				m.G0 = v10 + int32(16)
				return v79
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893432, 0, 4)))
				v25 = F_my_strdup(m, l1, l4)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					v30 = l0 << (uint(int32(3)) % 32)
					v31 = int32(18126868)
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126868, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v32)), 0, 4))) = v25
					v35 = int32(18892808)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892808, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892808, 0, 4))) = v37 + int32(1)
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126868, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v30)), 4, 4))) = l2
					v79 = l0
					m.G0 = v10 + int32(16)
					return v79
				}
			}
		}
	} else {
		v45 = m.G1
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
		v47 = m.G1
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(368))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v46
		v52 = int32(-1)
		if l4&int32(25) == int32(0) {
			v79 = v52
			m.G0 = v10 + int32(16)
			return v79
		} else {
			v57 = m.G1
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(368))), 0, 4)))
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
			v62 = m.G1
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(368))), 0, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v66
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l1
			if v61 == int32(33) {
				v72 = int32(23)
			} else {
				v72 = l3
			}
			F_my_error(m, v72, l4&int32(1088)|int32(4), v10)
			mBase = m.M
			v78 = m.ExcPending
			if v78 != 0 {
				return int32(0)
			} else {
				v79 = v52
				m.G0 = v10 + int32(16)
				return v79
			}
		}
	}
}
func F_my_rmtree(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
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
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	v10 = m.G0
	v12 = v10 - int32(528)
	m.G0 = v12
	v14 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v14)
	v17 = F_my_dir(m, l0, int32(16384))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(528)
	return v142
L2:
	;
	return int32(0)
L3:
	;
	if v17 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v142 = int32(1)
	goto L1
L5:
	;
	goto L6
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v24 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	F_my_dirend(m, v17)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L2
	} else {
		goto L43
	}
L8:
	;
	v31 = int32(4)
	v32 = v24
	v33 = int32(0)
	goto L11
L9:
	;
	goto L10
L10:
	;
	F_my_dirend(m, v17)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L2
	} else {
		goto L41
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v36 = v35 + v31
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36-int32(4))), 0, 4)))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	if v40 != int32(46) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L10
L13:
	;
	v122 = v33 + int32(1)
	if base.Ui32(v122) < base.Ui32(v118) {
		v31 = v31 + int32(8)
		v32 = v118
		v33 = v122
		goto L11
	} else {
		goto L40
	}
L14:
	;
	v52 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v12 + int32(14)
	v58 = int32(16)
	v59 = v12 + v58
	v62 = m.G0
	v64 = v62 - v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = v12
	if l0 == v52 {
		v94 = v59
		goto L20
	} else {
		goto L21
	}
L15:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
	if v43 == int32(0) {
		v118 = v32
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
	if v46 != int32(46) {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))))
	if v49 == int32(0) {
		v118 = v32
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L14
L19:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4)))
	if v102&int32(57344) != int32(16384) {
		goto L34
	} else {
		goto L35
	}
L20:
	;
	v99 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))) = uint8(v99)
	goto L19
L21:
	;
	v68 = v12 + int32(528)
	v69 = v59
	v71 = l0
	goto L22
L22:
	;
	if v69 == v68 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v94 = v75
	goto L20
L24:
	;
	v94 = v68
	goto L20
L25:
	;
	goto L26
L26:
	;
	v75 = v69
	v77 = v71
	goto L28
L27:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = v89 + int32(4)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	if v93 != 0 {
		v69 = v75
		v71 = v93
		goto L22
	} else {
		goto L32
	}
L28:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v80)
	if v80 == int32(0) {
		goto L27
	} else {
		goto L30
	}
L29:
	;
	v94 = v68
	goto L20
L30:
	;
	v84 = int32(1)
	v87 = v75 + v84
	if v87 != v68 {
		v75 = v87
		v77 = v77 + v84
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	goto L23
L33:
	;
	if v115 != 0 {
		goto L7
	} else {
		goto L39
	}
L34:
	;
	v109 = F_my_delete(m, v12+int32(16), l1)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L2
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v113 = F_my_rmtree(m, v12+int32(16), l1)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L2
	} else {
		goto L38
	}
L37:
	;
	v115 = v109
	goto L33
L38:
	;
	v115 = v113
	goto L33
L39:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v118 = v116
	goto L13
L40:
	;
	goto L12
L41:
	;
	v135 = F_rmdir(m, l0)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L2
	} else {
		goto L42
	}
L42:
	;
	v142 = v135
	goto L1
L43:
	;
	v142 = v115
	goto L1
}
func F_my_sha224_init(m *base.Module, l0 int32) {
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v11, v11__h uint64
	_, _ = v11, v11__h
	if l0 == int32(0) {
	} else {
		v5, v5__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
		base.Simd_p_v128_store(m, l0, int32(16), v5, v5__h)
		v8, v8__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
		base.Simd_p_v128_store(m, l0, int32(0), v8, v8__h)
		v11, v11__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(96), v11, v11__h)
	}
	return
}
func F_my_sha256_input(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v4 int32
	_ = v4
	v4 = F_wc_Sha256Update(m, l0, l1, l2)
	return
}
func F_my_sha512_multi(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v37 int32
	_ = v37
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v75 int32
	_ = v75
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v79 int32
	_ = v79
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v83 int32
	_ = v83
	var v84, v84__h uint64
	_, _ = v84, v84__h
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v102, v102__h uint64
	_, _ = v102, v102__h
	v5 = m.G0
	v7 = v5 - int32(240)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4))) = l1
	v11 = v7 + int32(8)
	if v11 == int32(0) {
	} else {
		v17 = int32(0)
		base.MemoryFill(m, v11-int32(-64), v17, int32(160))
		v20, v20__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
		base.Simd_p_v128_store(m, v11, int32(48), v20, v20__h)
		v23, v23__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
		base.Simd_p_v128_store(m, v11, int32(32), v23, v23__h)
		v26, v26__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
		base.Simd_p_v128_store(m, v11, int32(16), v26, v26__h)
		v29, v29__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
		base.Simd_p_v128_store(m, v11, v17, v29, v29__h)
		v32, v32__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v11, int32(200), v32, v32__h)
	}
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4))) = v37 + int32(4)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v41 != 0 {
		v43 = v37
		v45 = v41
		for {
			v46 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4))) = v43 + v46
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
			v52 = F_wc_Sha512Update(m, v7+v46, v45, v51)
			mBase = m.M
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4))) = v53 + int32(4)
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
			if v57 != 0 {
				v43 = v53
				v45 = v57
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v63 = v7 + int32(8)
	if v63 == int32(0) {
	} else {
		if l0 == int32(0) {
		} else {
			v70 = F_Sha512Final(m, v63)
			mBase = m.M
			if v70 != 0 {
			} else {
				v71 = int32(48)
				v75 = int32(32)
				v79 = int32(16)
				v83 = int32(0)
				v87, v87__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
				v90, v90__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
				v93, v93__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
				v96, v96__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
				base.Simd_p_fx122(m, v63, l0, v87, v87__h, v90, v90__h, v93, v93__h, v96, v96__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 192, 4))) = v83
				v102, v102__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v63, int32(200), v102, v102__h)
			}
		}
	}
	m.G0 = v7 + int32(240)
	return
}
func F_my_string_repertoire(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v13 != int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v136
L2:
	;
	if l2 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L3:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
	if v16&int32(32) != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if l1 == int32(0) {
		v136 = v4
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l2 == int32(0) {
		v136 = v4
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v26 = l1
	v27 = int32(0)
	goto L7
L7:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v35 = base.I32_extend8_s(v34)
	if v35 < int32(0) {
		v67 = int32(32)
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v136 = v69
	goto L1
L9:
	;
	v68 = int32(255)
	v69 = v67 | v27
	if v69 == v68 {
		v136 = v68
		goto L1
	} else {
		goto L19
	}
L10:
	;
	if base.Ui32((v35-int32(65))&int32(255)) < base.Ui32(int32(26)) {
		v67 = int32(2)
		goto L9
	} else {
		goto L11
	}
L11:
	;
	if base.Ui32((v35-int32(97))&int32(255)) < base.Ui32(int32(26)) {
		v67 = int32(4)
		goto L9
	} else {
		goto L12
	}
L12:
	;
	if base.Ui32((v35-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v67 = int32(1)
		goto L9
	} else {
		goto L13
	}
L13:
	;
	switch v34 - int32(45) {
	case 0:
		goto L15
	case 1:
		goto L16
	default:
		goto L17
	}
L14:
	;
	v67 = int32(16)
	goto L9
L15:
	;
	v67 = int32(128)
	goto L9
L16:
	;
	v67 = int32(64)
	goto L9
L17:
	;
	if v34 != int32(95) {
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v67 = int32(8)
	goto L9
L19:
	;
	v73 = v26 + int32(1)
	if base.Ui32(v73) < base.Ui32(l1+l2) {
		v26 = v73
		v27 = v69
		goto L7
	} else {
		goto L20
	}
L20:
	;
	goto L8
L21:
	;
	v136 = v4
	goto L1
L22:
	;
	goto L23
L23:
	;
	v77 = l1 + l2
	v80 = l1
	v81 = int32(0)
	goto L24
L24:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 20, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v11+int32(12), v80, v77)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v136 = v128
	goto L1
L26:
	;
	return int32(0)
L27:
	;
	if v91 <= int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v136 = v81 | int32(32)
	goto L1
L29:
	;
	goto L30
L30:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if base.Ui32(int32(127)) < base.Ui32(v100) {
		v126 = int32(32)
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v127 = int32(255)
	v128 = v81 | v126
	if v128 == v127 {
		v136 = v127
		goto L1
	} else {
		goto L41
	}
L32:
	;
	if base.Ui32(v100-int32(65)) < base.Ui32(int32(26)) {
		v126 = int32(2)
		goto L31
	} else {
		goto L33
	}
L33:
	;
	if base.Ui32(v100-int32(97)) < base.Ui32(int32(26)) {
		v126 = int32(4)
		goto L31
	} else {
		goto L34
	}
L34:
	;
	if base.Ui32(v100-int32(48)) < base.Ui32(int32(10)) {
		v126 = int32(1)
		goto L31
	} else {
		goto L35
	}
L35:
	;
	switch v100 - int32(45) {
	case 0:
		goto L37
	case 1:
		goto L38
	default:
		goto L39
	}
L36:
	;
	v126 = int32(16)
	goto L31
L37:
	;
	v126 = int32(128)
	goto L31
L38:
	;
	v126 = int32(64)
	goto L31
L39:
	;
	if v100 != int32(95) {
		goto L36
	} else {
		goto L40
	}
L40:
	;
	v126 = int32(8)
	goto L31
L41:
	;
	v131 = v80 + v91
	if base.Ui32(v131) < base.Ui32(v77) {
		v80 = v131
		v81 = v128
		goto L24
	} else {
		goto L42
	}
L42:
	;
	goto L25
}
func F_my_strndup(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v6 = F_my_malloc(m, l1+int32(1), l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			if l1 != 0 {
				base.MemoryCopy(m, v6, l0, l1)
			} else {
			}
			v12 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v6)), 0, 1))) = uint8(v12)
		} else {
		}
		return v6
	}
}
func F_my_strntol_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	v7 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v7
	v19 = l1 + l2
	if l2 == v7 {
		v57 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v57 == v19 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v31 = l1
	goto L3
L3:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(1)+v41)), 0, 1))))
	if v43&int32(8) == int32(0) {
		v57 = v31
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v57 = v49
	goto L1
L5:
	;
	v49 = v31 + int32(1)
	if base.Ui32(v49) < base.Ui32(v19) {
		v31 = v49
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(18)
	if l4 != 0 {
		goto L58
	} else {
		goto L59
	}
L8:
	;
	v69 = base.I32_div_u_s(int32(-1), l3)
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v76 = v57 + (base.B2i32(v70 == int32(45)) | base.B2i32(v70 == int32(43)))
	if v19 == v76 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v151 == v76 {
		goto L7
	} else {
		goto L36
	}
L10:
	;
	v150 = int32(0)
	v151 = v19
	v153 = v7
	goto L9
L11:
	;
	goto L12
L12:
	;
	if int32(36) < l3 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v86 = int32(-61)
	goto L15
L14:
	;
	v86 = int32(-87)
	goto L15
L15:
	;
	v91 = v76
	v93 = int32(0)
	v99 = v7
	goto L16
L16:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
	v109 = v107 - int32(48)
	if base.Ui32(v109&int32(255)) < base.Ui32(int32(10)) {
		v129 = v109
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v150 = v140
	v151 = v57 + (l1 + l2 - v57)
	v153 = v139
	goto L9
L18:
	;
	v131 = v129 & int32(255)
	if l3 <= v131 {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	if base.Ui32((v107-int32(65))&int32(255)) <= base.Ui32(int32(25)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v129 = v107 - int32(55)
	goto L18
L21:
	;
	goto L22
L22:
	;
	if base.Ui32(int32(25)) < base.Ui32((v107-int32(97))&int32(255)) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v150 = v99
	v151 = v91
	v153 = v93
	goto L9
L24:
	;
	goto L25
L25:
	;
	v129 = v107 + v86
	goto L18
L26:
	;
	v150 = v99
	v151 = v91
	v153 = v93
	goto L9
L27:
	;
	goto L28
L28:
	;
	v133 = int32(1)
	if base.Ui32(v69) < base.Ui32(v99) {
		v139 = v133
		v140 = v99
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v142 = v91 + int32(1)
	if v142 != v19 {
		v91 = v142
		v93 = v139
		v99 = v140
		goto L16
	} else {
		goto L35
	}
L30:
	;
	if v99 == v69 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if base.Ui32(l3*v69^int32(-1)) < base.Ui32(v131) {
		v139 = v133
		v140 = v69
		goto L29
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v139 = v93
	v140 = l3*v99 + v131
	goto L29
L34:
	;
	goto L33
L35:
	;
	goto L17
L36:
	;
	if l4 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v151
	goto L39
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(int32(-2147483648)) < base.Ui32(v150) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v165 = int32(1)
	goto L42
L41:
	;
	v165 = v153
	goto L42
L42:
	;
	if v150 < int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v169 = int32(1)
	goto L45
L44:
	;
	v169 = v153
	goto L45
L45:
	;
	v171 = base.B2i32(v70 == int32(45))
	if v70 == int32(45) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v172 = v165
	goto L48
L47:
	;
	v172 = v169
	goto L48
L48:
	;
	if v172 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(68)
	if v70 == int32(45) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L51
L51:
	;
	if v70 == int32(45) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	v177 = int32(-2147483648)
	goto L54
L53:
	;
	v177 = int32(2147483647)
	goto L54
L54:
	;
	return v177
L55:
	;
	v181 = int32(0) - v150
	goto L57
L56:
	;
	v181 = v150
	goto L57
L57:
	;
	return v181
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l1
	goto L60
L59:
	;
	goto L60
L60:
	;
	return int32(0)
}
func F_my_strntoul_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v182 int32
	_ = v182
	v7 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v7
	v19 = l1 + l2
	if l2 == v7 {
		v57 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v57 == v19 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v31 = l1
	goto L3
L3:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(1)+v41)), 0, 1))))
	if v43&int32(8) == int32(0) {
		v57 = v31
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v57 = v49
	goto L1
L5:
	;
	v49 = v31 + int32(1)
	if base.Ui32(v49) < base.Ui32(v19) {
		v31 = v49
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(18)
	if l4 != 0 {
		goto L43
	} else {
		goto L44
	}
L8:
	;
	v69 = base.I32_div_u_s(int32(-1), l3)
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v76 = v57 + (base.B2i32(v70 == int32(45)) | base.B2i32(v70 == int32(43)))
	if v19 == v76 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v161 == v76 {
		goto L7
	} else {
		goto L33
	}
L10:
	;
	v159 = int32(0)
	v161 = v19
	v169 = int32(1)
	goto L9
L11:
	;
	goto L12
L12:
	;
	if int32(36) < l3 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v87 = int32(-61)
	goto L15
L14:
	;
	v87 = int32(-87)
	goto L15
L15:
	;
	v92 = v76
	v94 = int32(0)
	v99 = v7
	goto L17
L16:
	;
	v159 = v147
	v161 = v150
	v169 = base.B2i32(v149 == int32(0))
	goto L9
L17:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	v110 = v108 - int32(48)
	if base.Ui32(v110&int32(255)) < base.Ui32(int32(10)) {
		v130 = v110
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v147 = v141
	v149 = v140
	v150 = v57 + (l1 + l2 - v57)
	goto L16
L19:
	;
	v132 = v130 & int32(255)
	if l3 <= v132 {
		v147 = v99
		v149 = v94
		v150 = v92
		goto L16
	} else {
		goto L25
	}
L20:
	;
	if base.Ui32((v108-int32(65))&int32(255)) <= base.Ui32(int32(25)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v130 = v108 - int32(55)
	goto L19
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(int32(25)) < base.Ui32((v108-int32(97))&int32(255)) {
		v147 = v99
		v149 = v94
		v150 = v92
		goto L16
	} else {
		goto L24
	}
L24:
	;
	v130 = v108 + v87
	goto L19
L25:
	;
	v134 = int32(1)
	if base.Ui32(v69) < base.Ui32(v99) {
		v140 = v134
		v141 = v99
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v143 = v92 + int32(1)
	if v143 != v19 {
		v92 = v143
		v94 = v140
		v99 = v141
		goto L17
	} else {
		goto L32
	}
L27:
	;
	if v99 == v69 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	if base.Ui32(l3*v69^int32(-1)) < base.Ui32(v132) {
		v140 = v134
		v141 = v69
		goto L26
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v140 = v94
	v141 = l3*v99 + v132
	goto L26
L31:
	;
	goto L30
L32:
	;
	goto L18
L33:
	;
	if l4 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v161
	goto L36
L35:
	;
	goto L36
L36:
	;
	if v169 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(68)
	return int32(-1)
L38:
	;
	goto L39
L39:
	;
	if v70 == int32(45) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v182 = int32(0) - v159
	goto L42
L41:
	;
	v182 = v159
	goto L42
L42:
	;
	return v182
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l1
	goto L45
L44:
	;
	goto L45
L45:
	;
	return int32(0)
}
func F_my_strntoull10rnd_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v156 int64
	_ = v156
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v198 int64
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v214 int32
	_ = v214
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v236 int32
	_ = v236
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v266 int32
	_ = v266
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v299 int32
	_ = v299
	var v307 int32
	_ = v307
	var v316 int64
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int64
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v341 int64
	_ = v341
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v463 int32
	_ = v463
	var v474 int32
	_ = v474
	var v482 int32
	_ = v482
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v505 int32
	_ = v505
	var v534 int64
	_ = v534
	var v535 int64
	_ = v535
	var v554 int64
	_ = v554
	var v555 int32
	_ = v555
	var v569 int64
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v577 int32
	_ = v577
	var v584 int64
	_ = v584
	var v636 int32
	_ = v636
	var v660 int32
	_ = v660
	var v687 int64
	_ = v687
	var v688 int64
	_ = v688
	var v698 int32
	_ = v698
	v7 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v7
	if l2 == v7 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v698
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(33)
	return int64(0)
L2:
	;
	v698 = l1
	goto L1
L3:
	;
	goto L4
L4:
	;
	v24 = l1 + l2
	v25 = int32(1)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v37 = l2 - v25
	v39 = l1
	goto L5
L5:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v25+v50)), 0, 1))))
	if v52&int32(8) != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	switch v50 - int32(43) {
	case 0, 2:
		goto L12
	default:
		v66 = v39
		goto L11
	}
L7:
	;
	v55 = int32(1)
	v58 = v39 + v55
	if base.Ui32(v58) < base.Ui32(v24) {
		v37 = v37 - v55
		v39 = v58
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	goto L6
L10:
	;
	v698 = v58
	goto L1
L11:
	;
	v67 = int32(0)
	v69 = v66 + int32(9)
	if base.Ui32(v24) < base.Ui32(v69) {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	if v37 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v698 = v24
	goto L1
L14:
	;
	goto L15
L15:
	;
	v66 = v39 + int32(1)
	goto L11
L16:
	;
	if base.Ui32(v24) <= base.Ui32(v111) {
		goto L25
	} else {
		goto L26
	}
L17:
	;
	v71 = v24
	goto L19
L18:
	;
	v71 = v69
	goto L19
L19:
	;
	if base.Ui32(v71) <= base.Ui32(v66) {
		v105 = v67
		v111 = v66
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v73 = v67
	v79 = v66
	goto L21
L21:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	v96 = (v92 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v96) {
		v105 = v73
		v111 = v79
		goto L16
	} else {
		goto L23
	}
L22:
	;
	v105 = v101
	v111 = v103
	goto L16
L23:
	;
	v101 = v73*int32(10) + v96
	v103 = v79 + int32(1)
	if base.Ui32(v103) < base.Ui32(v71) {
		v73 = v101
		v79 = v103
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v111
	if v50 == int32(45) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v145 = l1 + l2
	v146 = v145 - v111
	v149 = int32(0)
	v156 = base.I64_extend_i32_u(v105)
	v161 = v7
	v164 = v111 - v66
	goto L40
L28:
	;
	if l3 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	return base.I64_extend_i32_u(v105)
L31:
	;
	if v105 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v134 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v134
	return base.I64_extend_i32_s(v134 - v105)
L34:
	;
	v130 = int32(34)
	goto L36
L35:
	;
	v130 = int32(0)
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v130
	return int64(0)
L37:
	;
	if v349 == int32(0) {
		v698 = v66
		goto L1
	} else {
		goto L81
	}
L38:
	;
	v332 = int32(0)
	v335 = v149 + v111
	v340 = v332
	v341 = v156
	v344 = v332
	v349 = v164
	goto L37
L39:
	;
	v327 = int32(0)
	if v325 != 0 {
		goto L78
	} else {
		goto L79
	}
L40:
	;
	v168 = v149 + v111
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	v171 = v169 - int32(48)
	v173 = v171 & int32(255)
	if base.Ui32(v173) <= base.Ui32(int32(9)) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v323 = v145
	v324 = v316
	v325 = v317
	v326 = v318
	goto L39
L42:
	;
	v320 = v149 + int32(1)
	if v146 != v320 {
		v149 = v320
		v156 = v316
		v161 = v317
		v164 = v318
		goto L40
	} else {
		goto L77
	}
L43:
	;
	if base.Ui64(int64(1844674407370955161)) <= base.Ui64(v156) {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	goto L45
L45:
	;
	if v169&int32(255) != int32(46) {
		v323 = v168
		v324 = v156
		v325 = v161
		v326 = v164
		goto L39
	} else {
		goto L75
	}
L46:
	;
	v191 = base.B2i32(v156 == int64(1844674407370955161))
	v196 = v191 | base.B2i32(base.Ui32(int32(52)) < base.Ui32(v169&int32(255)))
	if v156 == int64(1844674407370955161) {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	if v156 != int64(1844674407370955161) {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v316 = v156*int64(10) + base.I64_extend_i32_u(v171)&int64(255)
	v317 = v161
	v318 = v164 + int32(1)
	goto L42
L50:
	;
	if base.Ui32(int32(5)) < base.Ui32(v173) {
		goto L46
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	v198 = int64(-1)
	goto L54
L53:
	;
	v198 = v156
	goto L54
L54:
	;
	v199 = v111 + v191
	v200 = v199 + v149
	if v161 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v203 = int32(0)
	if base.Ui32(v24) <= base.Ui32(v200) {
		v335 = v200
		v340 = v203
		v341 = v198
		v344 = v196
		v349 = v164
		goto L37
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v278 = v161 - v191 - v111 - v149
	if base.Ui32(v24) <= base.Ui32(v200) {
		v335 = v200
		v340 = v278
		v341 = v198
		v344 = v196
		v349 = v164
		goto L37
	} else {
		goto L70
	}
L58:
	;
	v205 = v149 + v199
	v214 = v203
	goto L60
L59:
	;
	if v228&int32(255) != int32(46) {
		v335 = v227
		v340 = v214
		v341 = v198
		v344 = v196
		v349 = v164
		goto L37
	} else {
		goto L64
	}
L60:
	;
	v227 = v205 + v214
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v228-int32(48))&int32(255)) {
		goto L59
	} else {
		goto L62
	}
L61:
	;
	v335 = v145
	v340 = v146 - v191 - v149
	v341 = v198
	v344 = v196
	v349 = v164
	goto L37
L62:
	;
	v236 = v214 + int32(1)
	if base.Ui32(v236+v205) < base.Ui32(v24) {
		v214 = v236
		goto L60
	} else {
		goto L63
	}
L63:
	;
	goto L61
L64:
	;
	v245 = v205 + v214 + int32(1)
	if base.Ui32(v24) <= base.Ui32(v245) {
		v335 = v245
		v340 = v214
		v341 = v198
		v344 = v196
		v349 = v164
		goto L37
	} else {
		goto L65
	}
L65:
	;
	v248 = v245
	goto L66
L66:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))))
	if base.Ui32(int32(10)) <= base.Ui32((v266-int32(48))&int32(255)) {
		v335 = v248
		v340 = v214
		v341 = v198
		v344 = v196
		v349 = v164
		goto L37
	} else {
		goto L68
	}
L67:
	;
	v335 = v274
	v340 = v214
	v341 = v198
	v344 = v196
	v349 = v164
	goto L37
L68:
	;
	v274 = v248 + int32(1)
	if base.Ui32(v274) < base.Ui32(v24) {
		v248 = v274
		goto L66
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	v281 = v200
	goto L71
L71:
	;
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v299-int32(48))&int32(255)) {
		v335 = v281
		v340 = v278
		v341 = v198
		v344 = v196
		v349 = v164
		goto L37
	} else {
		goto L73
	}
L72:
	;
	v335 = v145
	v340 = v278
	v341 = v198
	v344 = v196
	v349 = v164
	goto L37
L73:
	;
	v307 = v281 + int32(1)
	if base.Ui32(v307) < base.Ui32(v24) {
		v281 = v307
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	if v161 != 0 {
		goto L38
	} else {
		goto L76
	}
L76:
	;
	v316 = v156
	v317 = v149 + v111 + int32(1)
	v318 = v164
	goto L42
L77:
	;
	goto L41
L78:
	;
	v330 = v325 - v323
	goto L80
L79:
	;
	v330 = v327
	goto L80
L80:
	;
	v335 = v323
	v340 = v330
	v341 = v324
	v344 = v327
	v349 = v326
	goto L37
L81:
	;
	if base.Ui32(v24) <= base.Ui32(v335) {
		goto L86
	} else {
		goto L87
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v660
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(34)
	if v50 == int32(45) {
		goto L155
	} else {
		goto L156
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v636
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	return int64(0)
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v577
	if l3 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L85:
	;
	if v505 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L86:
	;
	v499 = v335
	v505 = v340
	goto L85
L87:
	;
	goto L88
L88:
	;
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 1))))
	if v356|int32(32) != int32(101) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v499 = v335
	v505 = v340
	goto L85
L90:
	;
	goto L91
L91:
	;
	v362 = v335 + int32(1)
	if base.Ui32(v24) <= base.Ui32(v362) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v499 = v335
	v505 = v340
	goto L85
L93:
	;
	goto L94
L94:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
	switch v364 - int32(43) {
	case 0, 2:
		goto L96
	default:
		v370 = v362
		goto L95
	}
L95:
	;
	if base.B2i32(v364 != int32(45))&base.B2i32(int32(0) < v340) != 0 {
		v660 = v370
		goto L82
	} else {
		goto L98
	}
L96:
	;
	v368 = v335 + int32(2)
	if v368 != v24 {
		v370 = v368
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v577 = v335
	v584 = v341
	goto L84
L98:
	;
	if base.Ui32(v24) <= base.Ui32(v370) {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	if v364 == int32(45) {
		goto L117
	} else {
		goto L118
	}
L100:
	;
	v474 = v370
	v482 = int32(0)
	goto L99
L101:
	;
	goto L102
L102:
	;
	v378 = v145 - v370
	if v364 != int32(45) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v474 = v145
	v482 = v463
	goto L99
L104:
	;
	v382 = v370
	v390 = int32(0)
	v391 = v378
	goto L107
L105:
	;
	goto L106
L106:
	;
	v419 = v370
	v427 = int32(0)
	v428 = v378
	goto L112
L107:
	;
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 1))))
	v405 = (v401 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v405) {
		v474 = v382
		v482 = v390
		goto L99
	} else {
		goto L109
	}
L108:
	;
	v463 = v415
	goto L103
L109:
	;
	if int32(20) < v340+v390 {
		v660 = v382
		goto L82
	} else {
		goto L110
	}
L110:
	;
	v411 = int32(1)
	v415 = v390*int32(10) + v405
	v417 = v391 - v411
	if v417 != 0 {
		v382 = v382 + v411
		v390 = v415
		v391 = v417
		goto L107
	} else {
		goto L111
	}
L111:
	;
	goto L108
L112:
	;
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))))
	v442 = (v438 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v442) {
		v474 = v419
		v482 = v427
		goto L99
	} else {
		goto L114
	}
L113:
	;
	v463 = v452
	goto L103
L114:
	;
	if int32(20) < v427-v340 {
		v636 = v419
		goto L83
	} else {
		goto L115
	}
L115:
	;
	v448 = int32(1)
	v452 = v427*int32(10) + v442
	v454 = v428 - v448
	if v454 != 0 {
		v419 = v419 + v448
		v427 = v452
		v428 = v454
		goto L112
	} else {
		goto L116
	}
L116:
	;
	goto L113
L117:
	;
	v497 = int32(0) - v482
	goto L119
L118:
	;
	v497 = v482
	goto L119
L119:
	;
	v499 = v474
	v505 = v497 + v340
	goto L85
L120:
	;
	if v344 == int32(0) {
		v577 = v499
		v584 = v341
		goto L84
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	if v505 < int32(0) {
		goto L125
	} else {
		goto L126
	}
L123:
	;
	if v341 == int64(-1) {
		v660 = v499
		goto L82
	} else {
		goto L124
	}
L124:
	;
	v577 = v499
	v584 = v341 + int64(1)
	goto L84
L125:
	;
	if base.Ui32(v505) < base.Ui32(int32(-19)) {
		v636 = v499
		goto L83
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	if base.Ui32(v505) <= base.Ui32(int32(20)) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v534 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(8963984)-v505<<(uint(int32(3))%32))), 0, 8)))
	v535 = base.I64_div_u_s(v341, v534)
	v577 = v499
	v584 = v535 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v534) <= base.Ui64((v341-v534*v535)<<(uint(int64(1))%64))))
	goto L84
L129:
	;
	v554 = v341
	v555 = v505 + int32(1)
	goto L132
L130:
	;
	goto L131
L131:
	;
	if v341 != int64(0) {
		v660 = v499
		goto L82
	} else {
		goto L136
	}
L132:
	;
	if base.Ui64(int64(1844674407370955161)) < base.Ui64(v554) {
		v660 = v499
		goto L82
	} else {
		goto L134
	}
L133:
	;
	v577 = v499
	v584 = v569
	goto L84
L134:
	;
	v569 = v554 * int64(10)
	v570 = int32(1)
	v571 = v555 - v570
	if v570 < v571 {
		v554 = v569
		v555 = v571
		goto L132
	} else {
		goto L135
	}
L135:
	;
	goto L133
L136:
	;
	v577 = v499
	v584 = int64(0)
	goto L84
L137:
	;
	if v50 == int32(45) {
		goto L140
	} else {
		goto L141
	}
L138:
	;
	goto L139
L139:
	;
	if v50 != int32(45) {
		goto L152
	} else {
		goto L153
	}
L140:
	;
	if v584 < int64(0) {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	goto L142
L142:
	;
	if v584 < int64(0) {
		goto L149
	} else {
		goto L150
	}
L143:
	;
	if v584 == int64(-9223372036854775807-1) {
		goto L146
	} else {
		goto L147
	}
L144:
	;
	goto L145
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	return int64(0) - v584
L146:
	;
	return int64(-9223372036854775807 - 1)
L147:
	;
	goto L148
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(34)
	return int64(-9223372036854775807 - 1)
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(34)
	return int64(9223372036854775807)
L150:
	;
	goto L151
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	return v584
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	return v584
L153:
	;
	if v584 == int64(0) {
		goto L152
	} else {
		goto L154
	}
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(34)
	return int64(0)
L155:
	;
	v687 = int64(-9223372036854775807 - 1)
	goto L157
L156:
	;
	v687 = int64(9223372036854775807)
	goto L157
L157:
	;
	if l3 != 0 {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v688 = int64(-1)
	goto L160
L159:
	;
	v688 = v687
	goto L160
L160:
	;
	return v688
}
func F_my_strntoull_mb2_or_mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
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
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v85 int32
	_ = v85
	var v89 int64
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v143 int64
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v183 int64
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v196 int64
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v211 int32
	_ = v211
	var v215 int64
	_ = v215
	var v221 int32
	_ = v221
	var v242 int64
	_ = v242
	var v243 int64
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v264 int32
	_ = v264
	var v284 int64
	_ = v284
	v8 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v8
	v28 = l1 + l2
	v29 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v20+int32(12), l1, v28)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v20 + int32(16)
	return v284
L2:
	;
	if l4 != 0 {
		goto L75
	} else {
		goto L76
	}
L3:
	;
	return int64(0)
L4:
	;
	if v29 <= int32(0) {
		v245 = l1
		v246 = v29
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v36 = l1
	v37 = v29
	v49 = v8
	goto L6
L6:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	switch v52 - int32(9) {
	case 0, 23, 34:
		v57 = v49
		goto L9
	default:
		goto L8
	case 36:
		goto L10
	}
L7:
	;
	v66 = base.I64_extend_i32_u(l3)
	v67 = base.I64_div_u_s(int64(-1), v66)
	v70 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v20+int32(12), v36, v28)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L3
	} else {
		goto L17
	}
L8:
	;
	goto L7
L9:
	;
	v60 = v36 + v37
	v61 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v20+int32(12), v60, v28)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L3
	} else {
		goto L11
	}
L10:
	;
	v57 = base.B2i32(v49 == int32(0))
	goto L9
L11:
	;
	if int32(0) < v61 {
		v36 = v60
		v37 = v61
		v49 = v57
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v245 = v60
	v246 = v61
	goto L2
L13:
	;
	if v221 != 0 {
		goto L66
	} else {
		goto L67
	}
L14:
	;
	if l4 != 0 {
		goto L63
	} else {
		goto L64
	}
L15:
	;
	if l4 != 0 {
		goto L59
	} else {
		goto L60
	}
L16:
	;
	if v197 == int32(0) {
		goto L14
	} else {
		goto L58
	}
L17:
	;
	if v70 <= int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v192 = v36
	v196 = int64(0)
	v197 = v70
	v198 = v8
	goto L16
L19:
	;
	goto L20
L20:
	;
	v78 = base.I32_wrap_i64(v66*v67) ^ int32(-1)
	v79 = base.I64_extend_i32_s(l3)
	if l3 <= int32(36) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v85 = v36
	v89 = int64(0)
	v90 = v70
	v91 = v8
	goto L24
L22:
	;
	goto L23
L23:
	;
	v139 = v36
	v143 = int64(0)
	v144 = v70
	v145 = v8
	goto L41
L24:
	;
	v100 = v85 + v90
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v103 = v101 - int32(48)
	if base.Ui32(v103) < base.Ui32(int32(10)) {
		v118 = v103
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v192 = v100
	v196 = v129
	v197 = v132
	v198 = v128
	goto L16
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v118
	if l3 <= v118 {
		v211 = v100
		v215 = v89
		v221 = v91
		goto L15
	} else {
		goto L32
	}
L27:
	;
	if base.Ui32(v101-int32(65)) <= base.Ui32(int32(25)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v118 = v101 - int32(55)
	goto L26
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(int32(25)) < base.Ui32(v101-int32(97)) {
		v211 = v100
		v215 = v89
		v221 = v91
		goto L15
	} else {
		goto L31
	}
L31:
	;
	v118 = v101 - int32(87)
	goto L26
L32:
	;
	v121 = int32(1)
	if base.Ui64(v67) < base.Ui64(v89) {
		v128 = v121
		v129 = v89
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v132 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v20+int32(12), v100, v28)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L3
	} else {
		goto L39
	}
L34:
	;
	if v89 == v67 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	if base.Ui32(v78) < base.Ui32(v118) {
		v128 = v121
		v129 = v67
		goto L33
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v128 = v91
	v129 = base.I64_extend_i32_u(v118) + v89*v79
	goto L33
L38:
	;
	goto L37
L39:
	;
	if int32(0) < v132 {
		v85 = v100
		v89 = v129
		v90 = v132
		v91 = v128
		goto L24
	} else {
		goto L40
	}
L40:
	;
	goto L25
L41:
	;
	v154 = v139 + v144
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v157 = v155 - int32(48)
	if base.Ui32(v157) < base.Ui32(int32(10)) {
		v172 = v157
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v192 = v154
	v196 = v183
	v197 = v186
	v198 = v182
	goto L16
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v172
	if base.Ui32(l3) <= base.Ui32(v172) {
		v211 = v154
		v215 = v143
		v221 = v145
		goto L15
	} else {
		goto L49
	}
L44:
	;
	if base.Ui32(int32(26)) <= base.Ui32(v155-int32(65)) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	if base.Ui32(int32(25)) < base.Ui32(v155-int32(97)) {
		v211 = v154
		v215 = v143
		v221 = v145
		goto L15
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v172 = v155 - int32(55)
	goto L43
L48:
	;
	v172 = v155 - int32(61)
	goto L43
L49:
	;
	v175 = int32(1)
	if base.Ui64(v67) < base.Ui64(v143) {
		v182 = v175
		v183 = v143
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v186 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v20+int32(12), v154, v28)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L3
	} else {
		goto L56
	}
L51:
	;
	if v143 == v67 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	if base.Ui32(v78) < base.Ui32(v172) {
		v182 = v175
		v183 = v67
		goto L50
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v182 = v145
	v183 = base.I64_extend_i32_u(v172) + v143*v79
	goto L50
L55:
	;
	goto L54
L56:
	;
	if int32(0) < v186 {
		v139 = v154
		v143 = v183
		v144 = v186
		v145 = v182
		goto L41
	} else {
		goto L57
	}
L57:
	;
	goto L42
L58:
	;
	v211 = v192
	v215 = v196
	v221 = v198
	goto L15
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v211
	goto L61
L60:
	;
	goto L61
L61:
	;
	if v36 != v211 {
		goto L13
	} else {
		goto L62
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(18)
	v284 = int64(0)
	goto L1
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v192
	goto L65
L64:
	;
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(25)
	v284 = int64(0)
	goto L1
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(68)
	v284 = int64(-1)
	goto L1
L67:
	;
	goto L68
L68:
	;
	if v215 != int64(-9223372036854775807-1) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v242 = int64(0) - v215
	goto L71
L70:
	;
	v242 = v215
	goto L71
L71:
	;
	if v49 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v243 = v242
	goto L74
L73:
	;
	v243 = v215
	goto L74
L74:
	;
	v284 = v243
	goto L1
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v245
	goto L77
L76:
	;
	goto L77
L77:
	;
	if v246 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v264 = int32(18)
	goto L80
L79:
	;
	v264 = int32(25)
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v264
	v284 = int64(0)
	goto L1
}
func F_my_strnxfrmlen_any_uca_multilevel(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v8 = int32(1)
	v10 = base.I32_div_u_s(l1+v6-v8, v6)
	return base.I32_popcnt(v3) * (v5 * v10) << (uint(v8) % 32)
}
func F_my_strnxfrmlen_czech(m *base.Module, l0 int32, l1 int32) int32 {
	return l1<<(uint(int32(2))%32) + int32(4)
}
func F_my_symlink(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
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
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	v4 = int32(0)
	v10 = m.G0
	v11 = int32(16)
	v12 = v10 - v11
	m.G0 = v12
	v14 = m.G0
	v16 = v14 - v11
	m.G0 = v16
	v21 = m.G1
	v23 = v21 + int32(328)
	v26 = F___wasilibc_find_relpath_alloc(m, l1, v16+int32(12), v23, v21+int32(332))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		if v26 == int32(-1) {
			v32 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(44)
			v48 = int32(-1)
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			v36 = int32(0)
			v37 = F_strlen(m, l0)
			mBase = m.M
			v38 = F_strlen(m, v35)
			mBase = m.M
			v39 = m.Wasi_snapshot_preview1.Path_symlink(m, l0, v37, v26, v35, v38)
			mBase = m.M
			v41 = v39 & int32(65535)
			if v41 == v36 {
				v47 = v36
			} else {
				v44 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v41
				v47 = int32(-1)
			}
			v48 = v47
		}
		m.G0 = v16 + int32(16)
		if v48 != 0 {
			v52 = m.G1
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
			v54 = m.G1
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v53
			v59 = int32(-1)
			if l2&int32(16) == int32(0) {
				v77 = v59
				m.G0 = v12 + int32(16)
				return v77
			} else {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v64
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l1
				F_my_error(m, int32(25), int32(0), v12)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					v77 = v59
					m.G0 = v12 + int32(16)
					return v77
				}
			}
		} else {
			if l2&int32(32768) == int32(0) {
				v77 = v4
			} else {
				v77 = v4
			}
			m.G0 = v12 + int32(16)
			return v77
		}
	}
}
func F_my_tell(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	v7 = m.G0
	v8 = int32(16)
	v9 = v7 - v8
	m.G0 = v9
	v11 = m.G0
	v13 = v11 - v8
	m.G0 = v13
	v17 = m.Wasi_snapshot_preview1.Fd_tell(m, l0, v13+int32(8))
	mBase = m.M
	v19 = v17 & int32(65535)
	if v19 != 0 {
		v20 = m.G1
		if v19 == int32(76) {
			v24 = int32(70)
		} else {
			v24 = v19
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v24
		v28 = int64(-1)
	} else {
		v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
		v28 = v27
	}
	m.G0 = v13 + int32(16)
	if v28 != int64(-1) {
		m.G0 = v9 + int32(16)
		return v28
	} else {
		v34 = m.G1
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
		v36 = m.G1
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(368))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v35
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
		v42 = m.G1
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(368))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v41
		if l1&int32(16) == int32(0) {
			m.G0 = v9 + int32(16)
			return v28
		} else {
			v54 = int32(8749509)
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126864, 0, 4)))
			if base.Ui32(v56) <= base.Ui32(l0) {
				v71 = v54
			} else {
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126868, 0, 4)))
				v62 = v59 + l0<<(uint(int32(3))%32)
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
				if v63 == int32(0) {
					v71 = v54
				} else {
					if int32(0) <= l0 {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
						if v68 != 0 {
							v71 = v63
						} else {
							v71 = int32(8792933)
						}
					} else {
						v71 = int32(8792933)
					}
				}
			}
			v74 = m.G1
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(368))), 0, 4)))
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v78
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v71
			F_my_error(m, int32(33), int32(0), v9)
			mBase = m.M
			v86 = m.ExcPending
			if v86 != 0 {
				return int64(0)
			} else {
				m.G0 = v9 + int32(16)
				return v28
			}
		}
	}
}
