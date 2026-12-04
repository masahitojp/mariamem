package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9Field_bit13store_numericEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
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
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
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
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int64
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	v9 = m.G0
	v11 = v9 - int32(576)
	m.G0 = v11
	v13 = int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32, int32, int32) int64)(m, l3, l1, l2, v13, v11+int32(572), v11+int32(568))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 4)))
		v28 = m.T0[v27].(func(*base.Module, int32, int64, int32) int32)(m, l0, v21, int32(1))
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 568, 4)))
			switch v30 - int32(33) {
			case 0:
				v40 = v11 + int32(44)
				v42 = int32(512)
				base.MemoryFill(m, v40, int32(0), v42)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 564, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 560, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = int32(16060348)
				v50 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v40, v42, l1, l2, l3)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return int32(0)
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v52 == int32(0) {
						v55 = m.G1
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(372))), 0, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v59 != 0 {
							v63 = v59
							v64 = v58
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 352, 4)))
							if v66 != 0 {
								v68 = v66
							} else {
								v68 = int32(8953159)
							}
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 344, 4)))
							if v69 != 0 {
								v71 = v69
							} else {
								v71 = int32(8953159)
							}
							v73 = v68
							v74 = v64
							v75 = v71
						} else {
							v60 = int32(8953159)
							v73 = v60
							v74 = v58
							v75 = v60
						}
					} else {
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
						v63 = v52
						v64 = v62
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 352, 4)))
						if v66 != 0 {
							v68 = v66
						} else {
							v68 = int32(8953159)
						}
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 344, 4)))
						if v69 != 0 {
							v71 = v69
						} else {
							v71 = int32(8953159)
						}
						v73 = v68
						v74 = v64
						v75 = v71
					}
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2516, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1464, 4)))
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16248, 4)))
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 688, 4)))
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(20))), 0, 4))) = v84
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(16))), 0, 4))) = v79
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v73
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v75
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v40
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8533696)
					v94 = int32(1)
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v74, v94, int32(1366), v78, v11)
					mBase = m.M
					v98 = m.ExcPending
					if v98 != 0 {
						return int32(0)
					} else {
						v144 = v94
						m.G0 = v11 + int32(576)
						return v144
					}
				}
			case 1:
				if v28 != 0 {
					v144 = v13
					m.G0 = v11 + int32(576)
					return v144
				} else {
					F__ZNK5Field11set_warningEji(m, l0, int32(1264))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						v144 = v13
						m.G0 = v11 + int32(576)
						return v144
					}
				}
			default:
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4)))
				if l1 != v36 {
					v99 = l1 + l2
					if l3 != int32(18521900) {
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 84, 4)))
						v105 = m.T0[v104].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, v36, v99, int32(2))
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							v108 = v105 + v36
							if base.Ui32(v99) <= base.Ui32(v108) {
								v144 = v28
								m.G0 = v11 + int32(576)
								return v144
							} else {
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if v110 != 0 {
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 32, 4)))
									v116 = v111
								} else {
									v112 = m.G1
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
									v116 = v115
								}
								v117 = int32(1)
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 10364, 4)))
								if v118 < int32(2) {
									v144 = v117
									m.G0 = v11 + int32(576)
									return v144
								} else {
									v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 10072, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 10072, 8))) = v121 + int64(1)
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 2516, 4)))
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 1060, 4)))
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16248, 4)))
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 688, 4)))
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 64, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v131
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v128
									F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v116, int32(1), int32(1265), v127, v11+int32(32))
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
										return int32(0)
									} else {
										v144 = v117
										m.G0 = v11 + int32(576)
										return v144
									}
								}
							}
						}
					} else {
						v108 = v36
						if base.Ui32(v99) <= base.Ui32(v108) {
							v144 = v28
							m.G0 = v11 + int32(576)
							return v144
						} else {
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v110 != 0 {
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 32, 4)))
								v116 = v111
							} else {
								v112 = m.G1
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
								v116 = v115
							}
							v117 = int32(1)
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 10364, 4)))
							if v118 < int32(2) {
								v144 = v117
								m.G0 = v11 + int32(576)
								return v144
							} else {
								v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 10072, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 10072, 8))) = v121 + int64(1)
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 2516, 4)))
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 1060, 4)))
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16248, 4)))
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 688, 4)))
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 64, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v131
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v128
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v116, int32(1), int32(1265), v127, v11+int32(32))
								mBase = m.M
								v139 = m.ExcPending
								if v139 != 0 {
									return int32(0)
								} else {
									v144 = v117
									m.G0 = v11 + int32(576)
									return v144
								}
							}
						}
					}
				} else {
					v40 = v11 + int32(44)
					v42 = int32(512)
					base.MemoryFill(m, v40, int32(0), v42)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 564, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 560, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = int32(16060348)
					v50 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v40, v42, l1, l2, l3)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v52 == int32(0) {
							v55 = m.G1
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(372))), 0, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v59 != 0 {
								v63 = v59
								v64 = v58
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 352, 4)))
								if v66 != 0 {
									v68 = v66
								} else {
									v68 = int32(8953159)
								}
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 344, 4)))
								if v69 != 0 {
									v71 = v69
								} else {
									v71 = int32(8953159)
								}
								v73 = v68
								v74 = v64
								v75 = v71
							} else {
								v60 = int32(8953159)
								v73 = v60
								v74 = v58
								v75 = v60
							}
						} else {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
							v63 = v52
							v64 = v62
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 352, 4)))
							if v66 != 0 {
								v68 = v66
							} else {
								v68 = int32(8953159)
							}
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 344, 4)))
							if v69 != 0 {
								v71 = v69
							} else {
								v71 = int32(8953159)
							}
							v73 = v68
							v74 = v64
							v75 = v71
						}
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2516, 4)))
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1464, 4)))
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16248, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 688, 4)))
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 64, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(20))), 0, 4))) = v84
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(16))), 0, 4))) = v79
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v73
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v75
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v40
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8533696)
						v94 = int32(1)
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v74, v94, int32(1366), v78, v11)
						mBase = m.M
						v98 = m.ExcPending
						if v98 != 0 {
							return int32(0)
						} else {
							v144 = v94
							m.G0 = v11 + int32(576)
							return v144
						}
					}
				}
			}
		}
	}
}
func F__ZN9Field_bit15print_key_valueEP6Stringj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 116, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		if base.Ui32(v9) <= base.Ui32(int32(20)) {
			v15 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(21))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return
			} else {
				if v15 != 0 {
					return
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522004, 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4)))
					v24 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32, int64) int32)(m, int32(18521900), v18, int32(21), int32(10), v7)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v24
						return
					}
				}
			}
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522004, 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4)))
			v24 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32, int64) int32)(m, int32(18521900), v18, int32(21), int32(10), v7)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v24
				return
			}
		}
	}
}
func F__ZN9Field_bit6unpackEPhPKhS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	v6 = int32(0)
	v11 = m.G0
	if l4 == v6 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
		v26 = v14
		v27 = v15
		if base.Ui32(l3) < base.Ui32(l2+v27+base.B2i32(v26 != int32(0))) {
			v138 = v6
			m.G0 = v11
			return v138
		} else {
			if v26 != 0 {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v36 = v33 + (l1 - v34)
				v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
				v38 = int32(-1)
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
				v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
				v49 = v37&((v38<<(uint(v26)%32)^v38)<<(uint(v42)%32)^v38) | v47<<(uint(v42)%32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v49)
				v51 = v26 + v42
				if base.Ui32(int32(9)) <= base.Ui32(v51) {
					v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
					v56 = int32(8)
					v63 = v54&(int32(-1)<<(uint(v51-v56)%32)) | int32(base.Ui32(v47)>>(uint(v56-v42)%32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))) = uint8(v63)
				} else {
				}
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
				v68 = l2 + int32(1)
				v71 = v65
			} else {
				v68 = l2
				v71 = v27
			}
			if v71 != 0 {
				base.MemoryCopy(m, l1, v68, v71)
			} else {
			}
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			m.G0 = v11
			return v74 + v68
		}
	} else {
		v18 = int32(255)
		v19 = int32(base.Ui32(l4)>>(uint(int32(8))%32)) & v18
		v21 = l4 & v18
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		if v21 != v22 {
			v80 = v19 + base.B2i32(v21 != int32(0))
			v81 = l2 + v80
			if base.Ui32(l3) < base.Ui32(v81) {
				v138 = v6
				m.G0 = v11
				return v138
			} else {
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				v87 = int32(base.Ui32(v83+int32(7)) >> (uint(int32(3)) % 32))
				if base.Ui32(v87) < base.Ui32(v80) {
					v138 = v6
					m.G0 = v11
					return v138
				} else {
					v93 = v11 - (v87+int32(15))&int32(1073741808)
					m.G0 = v93
					if v87 != 0 {
						base.MemoryFill(m, v93, int32(0), v87)
					} else {
					}
					v98 = v93 + (v87 - v80)
					if v80 != 0 {
						base.MemoryCopy(m, v98, l2, v80)
					} else {
					}
					if v21 == int32(0) {
					} else {
						if v19 == int32(0) {
						} else {
							v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
							v105 = int32(-1)
							v109 = v104 & (v105<<(uint(v21)%32) ^ v105)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))) = uint8(v109)
						}
					}
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 340, 4)))
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
					v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
					v119 = v113 + int32(base.Ui32(v114)>>(uint(int32(3))%32))&int32(8184)
					v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 8))) = v120 | int64(1)<<(uint(base.I64_extend_i32_u(v114))%64)
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 48, 4)))
					v130 = m.T0[v129].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v93, v87, v127)
					mBase = m.M
					v133 = m.ExcPending
					if v133 != 0 {
						return int32(0)
					} else {
						v138 = v81
						m.G0 = v11
						return v138
					}
				}
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			if v19 != v24 {
				v80 = v19 + base.B2i32(v21 != int32(0))
				v81 = l2 + v80
				if base.Ui32(l3) < base.Ui32(v81) {
					v138 = v6
					m.G0 = v11
					return v138
				} else {
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
					v87 = int32(base.Ui32(v83+int32(7)) >> (uint(int32(3)) % 32))
					if base.Ui32(v87) < base.Ui32(v80) {
						v138 = v6
						m.G0 = v11
						return v138
					} else {
						v93 = v11 - (v87+int32(15))&int32(1073741808)
						m.G0 = v93
						if v87 != 0 {
							base.MemoryFill(m, v93, int32(0), v87)
						} else {
						}
						v98 = v93 + (v87 - v80)
						if v80 != 0 {
							base.MemoryCopy(m, v98, l2, v80)
						} else {
						}
						if v21 == int32(0) {
						} else {
							if v19 == int32(0) {
							} else {
								v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
								v105 = int32(-1)
								v109 = v104 & (v105<<(uint(v21)%32) ^ v105)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))) = uint8(v109)
							}
						}
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 340, 4)))
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
						v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
						v119 = v113 + int32(base.Ui32(v114)>>(uint(int32(3))%32))&int32(8184)
						v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 8))) = v120 | int64(1)<<(uint(base.I64_extend_i32_u(v114))%64)
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
						v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 48, 4)))
						v130 = m.T0[v129].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v93, v87, v127)
						mBase = m.M
						v133 = m.ExcPending
						if v133 != 0 {
							return int32(0)
						} else {
							v138 = v81
							m.G0 = v11
							return v138
						}
					}
				}
			} else {
				v26 = v21
				v27 = v19
				if base.Ui32(l3) < base.Ui32(l2+v27+base.B2i32(v26 != int32(0))) {
					v138 = v6
					m.G0 = v11
					return v138
				} else {
					if v26 != 0 {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v36 = v33 + (l1 - v34)
						v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
						v38 = int32(-1)
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
						v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
						v49 = v37&((v38<<(uint(v26)%32)^v38)<<(uint(v42)%32)^v38) | v47<<(uint(v42)%32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v49)
						v51 = v26 + v42
						if base.Ui32(int32(9)) <= base.Ui32(v51) {
							v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
							v56 = int32(8)
							v63 = v54&(int32(-1)<<(uint(v51-v56)%32)) | int32(base.Ui32(v47)>>(uint(v56-v42)%32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))) = uint8(v63)
						} else {
						}
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						v68 = l2 + int32(1)
						v71 = v65
					} else {
						v68 = l2
						v71 = v27
					}
					if v71 != 0 {
						base.MemoryCopy(m, l1, v68, v71)
					} else {
					}
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					m.G0 = v11
					return v74 + v68
				}
			}
		}
	}
}
func F__ZN9Field_set7val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v17 int64
	_ = v17
	var v20 int64
	_ = v20
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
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
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v111 int64
	_ = v111
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	switch v12 - int32(1) {
	case 0:
		goto L6
	case 1:
		goto L5
	case 2:
		goto L4
	case 3:
		goto L3
	default:
		v26 = int64(0)
		goto L1
	case 7:
		goto L2
	}
L1:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v27
	v30 = l1 + int32(4)
	v33 = F__ZN13Binary_string4copyEPKcm(m, v30, int32(8953159), int32(0))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
	v26 = v25
	goto L1
L3:
	;
	v24 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))))
	v26 = v24
	goto L1
L4:
	;
	v17 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
	v20 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(2))), 0, 1))))
	v26 = v17 | v20<<(uint(int64(16))%64)
	goto L1
L5:
	;
	v16 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
	v26 = v16
	goto L1
L6:
	;
	v15 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	v26 = v15
	goto L1
L7:
	;
	return int32(0)
L8:
	;
	if v26 == int64(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return l1
L10:
	;
	v43 = int32(0)
	v44 = v26
	v48 = int32(-1)
	goto L11
L11:
	;
	v52 = v48 + int32(1)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if base.Ui32(v54) <= base.Ui32(v52) {
		goto L9
	} else {
		goto L13
	}
L12:
	;
	goto L9
L13:
	;
	if v44&int64(1) == int64(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v111 = int64(base.Ui64(v44) >> (uint(int64(1)) % 64))
	if v111 != int64(0) {
		v43 = v43 + int32(4)
		v44 = v111
		v48 = v52
		goto L11
	} else {
		goto L32
	}
L15:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v60 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v64 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(16042360), int32(1), int32(18522012))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L7
	} else {
		goto L19
	}
L17:
	;
	v67 = v53
	goto L18
L18:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v43)), 0, 4)))
	if v70 == int32(0) {
		goto L14
	} else {
		goto L20
	}
L19:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v67 = v66
	goto L18
L20:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v43)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v77 = v76 + v70
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v78) <= base.Ui32(v77) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v80) <= base.Ui32(int32(4095)) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v95 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v77)), 0, 1))) = uint8(v95)
	if v70 != 0 {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	v86 = v80<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v86
	v88 = v86
	goto L26
L25:
	;
	v88 = v80
	goto L26
L26:
	;
	v90 = F__ZN13Binary_string11realloc_rawEm(m, v30, v77+v88)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L7
	} else {
		goto L27
	}
L27:
	;
	if v90 != 0 {
		goto L14
	} else {
		goto L28
	}
L28:
	;
	goto L23
L29:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	base.MemoryCopy(m, v97+v98, v75, v70)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v101 + v70
	goto L14
L32:
	;
	goto L12
}
func F__ZN9Field_str11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v18 int64
	_ = v18
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v57 int32
	_ = v57
	var v60 int64
	_ = v60
	var v61 int32
	_ = v61
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v70 int64
	_ = v70
	var v71 int64
	_ = v71
	var v77 int64
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v89 int64
	_ = v89
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v103 int64
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v112 int64
	_ = v112
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v136 int64
	_ = v136
	var v143 int32
	_ = v143
	var v147 int64
	_ = v147
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int64
	_ = v170
	var v173 int64
	_ = v173
	var v177 int32
	_ = v177
	var v178 int64
	_ = v178
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v189 int64
	_ = v189
	var v190 int32
	_ = v190
	var v195 int64
	_ = v195
	var v197 int64
	_ = v197
	var v198 int64
	_ = v198
	var v200 int64
	_ = v200
	var v206 int64
	_ = v206
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v221 int64
	_ = v221
	var v228 int64
	_ = v228
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v237 int64
	_ = v237
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v261 int64
	_ = v261
	var v268 int32
	_ = v268
	var v272 int64
	_ = v272
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v297 int64
	_ = v297
	var v300 int64
	_ = v300
	var v304 int32
	_ = v304
	var v305 int64
	_ = v305
	var v306 int32
	_ = v306
	var v313 int32
	_ = v313
	var v315 int64
	_ = v315
	var v317 int32
	_ = v317
	var v322 int64
	_ = v322
	var v324 int64
	_ = v324
	var v325 int64
	_ = v325
	var v327 int64
	_ = v327
	var v333 int64
	_ = v333
	var v338 int32
	_ = v338
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v359 int32
	_ = v359
	var v362 int64
	_ = v362
	var v370 int64
	_ = v370
	var v373 int64
	_ = v373
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 116, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = int32(0)
		v18 = int64(base.Ui64(v5) >> (uint(int64(63)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v18)
		if v5 < int64(0) {
			if v5 == int64(-9223372036854775807-1) {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v25 <= int32(2) {
					v29 = v25
					v30 = int32(2)
				} else {
					v29 = int32(3)
					v30 = v9
				}
				v31 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v29*int32(9) - int32(8)
				if v29 == v31 {
					v346 = v30
					v385 = v346
				} else {
					v41 = v29 << (uint(int32(2)) % 32)
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					if v29 == int32(1) {
						v359 = v42 + v41
						v362 = int64(-9223372036854775807 - 1)
						v370 = base.I64_div_u_s(v362, int64(1000000000))
						v373 = v370*int64(3294967296) + v362
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359-int32(4))), 0, 4))) = uint32(v373)
						v385 = v30
					} else {
						v57 = v42 + v41 - int32(8)
						v60 = int64(-9223372036854775807 - 1)
						v61 = v29 & int32(-2)
						for {
							v66 = base.I64_div_u_s(v60, int64(1000000000000000000))
							v67 = int64(3294967296)
							v70 = base.I64_div_u_s(v60, int64(1000000000))
							v71 = v66*v67 + v70
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = uint32(v71)
							v77 = v60 + v70*v67
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(4))), 0, 4))) = uint32(v77)
							v80 = v57 - int32(8)
							v82 = v61 - int32(2)
							if v82 != 0 {
								v57 = v80
								v60 = v66
								v61 = v82
								continue
							} else {
								break
							}
							break
						}
						if v29&int32(1) == int32(0) {
							v346 = v30
							v385 = v346
						} else {
							v359 = v80 + int32(8)
							v362 = v66
							v370 = base.I64_div_u_s(v362, int64(1000000000))
							v373 = v370*int64(3294967296) + v362
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359-int32(4))), 0, 4))) = uint32(v373)
							v385 = v30
						}
					}
				}
			} else {
				v87 = int32(1)
				v89 = int64(0) - v5
				if base.Ui64(int64(1000000000)) <= base.Ui64(v89) {
					v95 = v87
					v96 = v89
					for {
						v103 = base.I64_div_u_s(v96, int64(1000000000))
						v105 = v95 + int32(1)
						if base.Ui64(int64(999999999999999999)) < base.Ui64(v96) {
							v95 = v105
							v96 = v103
							continue
						} else {
							break
						}
						break
					}
					v111 = v105
					v112 = v103
				} else {
					v111 = v87
					v112 = v89
				}
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v118 < v111 {
					v121 = v118
					v122 = int32(2)
				} else {
					v121 = v111
					v122 = v9
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
				v125 = int32(9)
				v128 = v121*v125 - v125
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v128
				if v112 != int64(0) {
					v134 = v128
					v136 = v112
					for {
						v143 = v134 + int32(1)
						v147 = base.I64_div_u_s(v136, int64(10))
						if base.Ui64(int64(9)) < base.Ui64(v136) {
							v134 = v143
							v136 = v147
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v143
				} else {
				}
				if v121 == int32(0) {
					v346 = v122
				} else {
					v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v164 = v161 + v121<<(uint(int32(2))%32)
					if v121&int32(1) != 0 {
						v168 = v164 - int32(4)
						v170 = base.I64_div_u_s(v89, int64(1000000000))
						v173 = v170*int64(3294967296) - v5
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = uint32(v173)
						v177 = v168
						v178 = v170
						v179 = v121 - int32(1)
					} else {
						v177 = v164
						v178 = v89
						v179 = v121
					}
					if v121 == int32(1) {
						v346 = v122
					} else {
						v186 = v177 - int32(8)
						v189 = v178
						v190 = v179
						for {
							v195 = base.I64_div_u_s(v189, int64(1000000000))
							v197 = base.I64_div_u_s(v189, int64(1000000000000000000))
							v198 = int64(3294967296)
							v200 = v195 + v197*v198
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4))) = uint32(v200)
							v206 = v195*v198 + v189
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(4))), 0, 4))) = uint32(v206)
							v211 = v190 - int32(2)
							if v211 != 0 {
								v186 = v186 - int32(8)
								v189 = v197
								v190 = v211
								continue
							} else {
								break
							}
							break
						}
						v346 = v122
					}
				}
				v385 = v346
			}
		} else {
			if v5 == int64(0) {
				v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v350 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4))) = v350
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v350)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
				v385 = v350
			} else {
				v214 = int32(1)
				if base.Ui64(int64(1000000000)) <= base.Ui64(v5) {
					v220 = v214
					v221 = v5
					for {
						v228 = base.I64_div_u_s(v221, int64(1000000000))
						v230 = v220 + int32(1)
						if base.Ui64(int64(999999999999999999)) < base.Ui64(v221) {
							v220 = v230
							v221 = v228
							continue
						} else {
							break
						}
						break
					}
					v236 = v230
					v237 = v228
				} else {
					v236 = v214
					v237 = v5
				}
				v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v243 < v236 {
					v246 = v243
					v247 = int32(2)
				} else {
					v246 = v236
					v247 = v9
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
				v250 = int32(9)
				v253 = v246*v250 - v250
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v253
				if v237 != int64(0) {
					v259 = v253
					v261 = v237
					for {
						v268 = v259 + int32(1)
						v272 = base.I64_div_u_s(v261, int64(10))
						if base.Ui64(int64(9)) < base.Ui64(v261) {
							v259 = v268
							v261 = v272
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v268
				} else {
				}
				if v246 == int32(0) {
					v346 = v247
				} else {
					v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v289 = v286 + v246<<(uint(int32(2))%32)
					if v246&int32(1) == int32(0) {
						v304 = v289
						v305 = v5
						v306 = v246
					} else {
						v295 = v289 - int32(4)
						v297 = base.I64_div_u_s(v5, int64(1000000000))
						v300 = v297*int64(3294967296) + v5
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4))) = uint32(v300)
						v304 = v295
						v305 = v297
						v306 = v246 - int32(1)
					}
					if v246 == int32(1) {
						v346 = v247
					} else {
						v313 = v304 - int32(8)
						v315 = v305
						v317 = v306
						for {
							v322 = base.I64_div_u_s(v315, int64(1000000000))
							v324 = base.I64_div_u_s(v315, int64(1000000000000000000))
							v325 = int64(3294967296)
							v327 = v322 + v324*v325
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4))) = uint32(v327)
							v333 = v322*v325 + v315
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+int32(4))), 0, 4))) = uint32(v333)
							v338 = v317 - int32(2)
							if v338 != 0 {
								v313 = v313 - int32(8)
								v315 = v324
								v317 = v338
								continue
							} else {
								break
							}
							break
						}
						v346 = v247
					}
				}
				v385 = v346
			}
		}
		if v385&int32(30) != 0 {
			v390 = F__Z25decimal_operation_resultsiPKcS0_(m, v385, int32(8953159), int32(8763149))
			mBase = m.M
			v391 = m.ExcPending
			if v391 != 0 {
				return int32(0)
			} else {
				return l1
			}
		} else {
			return l1
		}
	}
}
func F__ZN9field_str12collect_enumEv(m *base.Module, l0 int32) int32 {
	return int32(11275)
}
func F__ZN9field_str12get_opt_typeEP6Stringy(m *base.Module, l0 int32, l1 int32, l2 int64) {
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 float64
	_ = v27
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v54 int64
	_ = v54
	var v59 int64
	_ = v59
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v74 int64
	_ = v74
	var v79 int64
	_ = v79
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int64
	_ = v93
	var v94 int64
	_ = v94
	var v99 int64
	_ = v99
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int64
	_ = v113
	var v114 int64
	_ = v114
	var v119 int64
	_ = v119
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int64
	_ = v151
	var v154 float64
	_ = v154
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int64
	_ = v188
	var v191 int64
	_ = v191
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	v8 = m.G0
	v10 = v8 - int32(912)
	m.G0 = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 443, 1))))
	if v12 == int32(1) {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 449, 1))))
		if v15 == int32(1) {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8780388, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 147, 4))) = v19
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8780385, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 144, 4))) = v22
			v145 = v10 + int32(144)
			v148 = F_strlen(m, v145)
			mBase = m.M
			v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
			mBase = m.M
			v150 = m.ExcPending
			if v150 != 0 {
				return
			} else {
				v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
				if v151 < int64(0) {
					v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
					if v163 != int32(1) {
						m.G0 = v10 + int32(912)
						return
					} else {
						v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
						mBase = m.M
						v169 = m.ExcPending
						if v169 != 0 {
							return
						} else {
							m.G0 = v10 + int32(912)
							return
						}
					}
				} else {
					v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
					if base.F64_ge(v154, float64(0)) == int32(0) {
						v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
						if v163 != int32(1) {
							m.G0 = v10 + int32(912)
							return
						} else {
							v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
							mBase = m.M
							v169 = m.ExcPending
							if v169 != 0 {
								return
							} else {
								m.G0 = v10 + int32(912)
								return
							}
						}
					} else {
						v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
						mBase = m.M
						v162 = m.ExcPending
						if v162 != 0 {
							return
						} else {
							v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
							if v163 != int32(1) {
								m.G0 = v10 + int32(912)
								return
							} else {
								v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
								mBase = m.M
								v169 = m.ExcPending
								if v169 != 0 {
									return
								} else {
									m.G0 = v10 + int32(912)
									return
								}
							}
						}
					}
				}
			}
		} else {
			v24 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 453, 1))))
			if v24 != 0 {
				v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
				v26 = v25 + v24
				v27 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 8)))
				if base.F64_lt(base.F64_abs(v27), float64(3.4028234663852886e+38)) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4))) = v24
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = v26
					v39 = F_snprintf(m, v10+int32(144), int32(766), int32(8883041), v10+int32(80))
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return
					} else {
						v145 = v10 + int32(144)
						v148 = F_strlen(m, v145)
						mBase = m.M
						v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
						mBase = m.M
						v150 = m.ExcPending
						if v150 != 0 {
							return
						} else {
							v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
							if v151 < int64(0) {
								v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
								if v163 != int32(1) {
									m.G0 = v10 + int32(912)
									return
								} else {
									v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
									mBase = m.M
									v169 = m.ExcPending
									if v169 != 0 {
										return
									} else {
										m.G0 = v10 + int32(912)
										return
									}
								}
							} else {
								v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
								if base.F64_ge(v154, float64(0)) == int32(0) {
									v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
									if v163 != int32(1) {
										m.G0 = v10 + int32(912)
										return
									} else {
										v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
										mBase = m.M
										v169 = m.ExcPending
										if v169 != 0 {
											return
										} else {
											m.G0 = v10 + int32(912)
											return
										}
									}
								} else {
									v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
									mBase = m.M
									v162 = m.ExcPending
									if v162 != 0 {
										return
									} else {
										v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
										if v163 != int32(1) {
											m.G0 = v10 + int32(912)
											return
										} else {
											v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
											mBase = m.M
											v169 = m.ExcPending
											if v169 != 0 {
												return
											} else {
												m.G0 = v10 + int32(912)
												return
											}
										}
									}
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4))) = v24
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = v26
					v49 = F_snprintf(m, v10+int32(144), int32(766), int32(8883054), v10+int32(96))
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return
					} else {
						v145 = v10 + int32(144)
						v148 = F_strlen(m, v145)
						mBase = m.M
						v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
						mBase = m.M
						v150 = m.ExcPending
						if v150 != 0 {
							return
						} else {
							v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
							if v151 < int64(0) {
								v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
								if v163 != int32(1) {
									m.G0 = v10 + int32(912)
									return
								} else {
									v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
									mBase = m.M
									v169 = m.ExcPending
									if v169 != 0 {
										return
									} else {
										m.G0 = v10 + int32(912)
										return
									}
								}
							} else {
								v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
								if base.F64_ge(v154, float64(0)) == int32(0) {
									v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
									if v163 != int32(1) {
										m.G0 = v10 + int32(912)
										return
									} else {
										v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
										mBase = m.M
										v169 = m.ExcPending
										if v169 != 0 {
											return
										} else {
											m.G0 = v10 + int32(912)
											return
										}
									}
								} else {
									v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
									mBase = m.M
									v162 = m.ExcPending
									if v162 != 0 {
										return
									} else {
										v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
										if v163 != int32(1) {
											m.G0 = v10 + int32(912)
											return
										} else {
											v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
											mBase = m.M
											v169 = m.ExcPending
											if v169 != 0 {
												return
											} else {
												m.G0 = v10 + int32(912)
												return
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
				if int64(-128) <= v51 {
					v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 8)))
					if int64(0) <= v51 {
						v59 = int64(255)
					} else {
						v59 = int64(127)
					}
					if base.Ui64(v59) < base.Ui64(v54) {
						v74 = v54
						if int64(0) <= v51 {
							v79 = int64(65535)
						} else {
							v79 = int64(32767)
						}
						if base.Ui64(v79) < base.Ui64(v74) {
							v94 = v74
							if int64(0) <= v51 {
								v99 = int64(16777215)
							} else {
								v99 = int64(8388607)
							}
							if base.Ui64(v99) < base.Ui64(v94) {
								v114 = v94
								if int64(0) <= v51 {
									v119 = int64(4294967295)
								} else {
									v119 = int64(2147483647)
								}
								if base.Ui64(v119) < base.Ui64(v114) {
									v132 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v132
									v138 = F_snprintf(m, v10+int32(144), int32(766), int32(8883133), v10)
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
										return
									} else {
										v145 = v10 + int32(144)
										v148 = F_strlen(m, v145)
										mBase = m.M
										v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
										mBase = m.M
										v150 = m.ExcPending
										if v150 != 0 {
											return
										} else {
											v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
											if v151 < int64(0) {
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
												if v163 != int32(1) {
													m.G0 = v10 + int32(912)
													return
												} else {
													v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return
													} else {
														m.G0 = v10 + int32(912)
														return
													}
												}
											} else {
												v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
												if base.F64_ge(v154, float64(0)) == int32(0) {
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
													if v163 != int32(1) {
														m.G0 = v10 + int32(912)
														return
													} else {
														v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return
														} else {
															m.G0 = v10 + int32(912)
															return
														}
													}
												} else {
													v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
													mBase = m.M
													v162 = m.ExcPending
													if v162 != 0 {
														return
													} else {
														v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
														if v163 != int32(1) {
															m.G0 = v10 + int32(912)
															return
														} else {
															v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
															mBase = m.M
															v169 = m.ExcPending
															if v169 != 0 {
																return
															} else {
																m.G0 = v10 + int32(912)
																return
															}
														}
													}
												}
											}
										}
									}
								} else {
									v121 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v121
									v129 = F_snprintf(m, v10+int32(144), int32(766), int32(8883136), v10+int32(16))
									mBase = m.M
									v130 = m.ExcPending
									if v130 != 0 {
										return
									} else {
										v145 = v10 + int32(144)
										v148 = F_strlen(m, v145)
										mBase = m.M
										v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
										mBase = m.M
										v150 = m.ExcPending
										if v150 != 0 {
											return
										} else {
											v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
											if v151 < int64(0) {
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
												if v163 != int32(1) {
													m.G0 = v10 + int32(912)
													return
												} else {
													v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return
													} else {
														m.G0 = v10 + int32(912)
														return
													}
												}
											} else {
												v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
												if base.F64_ge(v154, float64(0)) == int32(0) {
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
													if v163 != int32(1) {
														m.G0 = v10 + int32(912)
														return
													} else {
														v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return
														} else {
															m.G0 = v10 + int32(912)
															return
														}
													}
												} else {
													v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
													mBase = m.M
													v162 = m.ExcPending
													if v162 != 0 {
														return
													} else {
														v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
														if v163 != int32(1) {
															m.G0 = v10 + int32(912)
															return
														} else {
															v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
															mBase = m.M
															v169 = m.ExcPending
															if v169 != 0 {
																return
															} else {
																m.G0 = v10 + int32(912)
																return
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v101
								v109 = F_snprintf(m, v10+int32(144), int32(766), int32(8883106), v10+int32(32))
								mBase = m.M
								v110 = m.ExcPending
								if v110 != 0 {
									return
								} else {
									v145 = v10 + int32(144)
									v148 = F_strlen(m, v145)
									mBase = m.M
									v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
									mBase = m.M
									v150 = m.ExcPending
									if v150 != 0 {
										return
									} else {
										v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
										if v151 < int64(0) {
											v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
											if v163 != int32(1) {
												m.G0 = v10 + int32(912)
												return
											} else {
												v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
												mBase = m.M
												v169 = m.ExcPending
												if v169 != 0 {
													return
												} else {
													m.G0 = v10 + int32(912)
													return
												}
											}
										} else {
											v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
											if base.F64_ge(v154, float64(0)) == int32(0) {
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
												if v163 != int32(1) {
													m.G0 = v10 + int32(912)
													return
												} else {
													v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return
													} else {
														m.G0 = v10 + int32(912)
														return
													}
												}
											} else {
												v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
												mBase = m.M
												v162 = m.ExcPending
												if v162 != 0 {
													return
												} else {
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
													if v163 != int32(1) {
														m.G0 = v10 + int32(912)
														return
													} else {
														v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return
														} else {
															m.G0 = v10 + int32(912)
															return
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v81
							v89 = F_snprintf(m, v10+int32(144), int32(766), int32(8883120), v10+int32(48))
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								return
							} else {
								v145 = v10 + int32(144)
								v148 = F_strlen(m, v145)
								mBase = m.M
								v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
								mBase = m.M
								v150 = m.ExcPending
								if v150 != 0 {
									return
								} else {
									v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
									if v151 < int64(0) {
										v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
										if v163 != int32(1) {
											m.G0 = v10 + int32(912)
											return
										} else {
											v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
											mBase = m.M
											v169 = m.ExcPending
											if v169 != 0 {
												return
											} else {
												m.G0 = v10 + int32(912)
												return
											}
										}
									} else {
										v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
										if base.F64_ge(v154, float64(0)) == int32(0) {
											v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
											if v163 != int32(1) {
												m.G0 = v10 + int32(912)
												return
											} else {
												v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
												mBase = m.M
												v169 = m.ExcPending
												if v169 != 0 {
													return
												} else {
													m.G0 = v10 + int32(912)
													return
												}
											}
										} else {
											v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
											mBase = m.M
											v162 = m.ExcPending
											if v162 != 0 {
												return
											} else {
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
												if v163 != int32(1) {
													m.G0 = v10 + int32(912)
													return
												} else {
													v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return
													} else {
														m.G0 = v10 + int32(912)
														return
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4))) = v61
						v69 = F_snprintf(m, v10+int32(144), int32(766), int32(8883094), v10-int32(-64))
						mBase = m.M
						v70 = m.ExcPending
						if v70 != 0 {
							return
						} else {
							v145 = v10 + int32(144)
							v148 = F_strlen(m, v145)
							mBase = m.M
							v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
							mBase = m.M
							v150 = m.ExcPending
							if v150 != 0 {
								return
							} else {
								v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
								if v151 < int64(0) {
									v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
									if v163 != int32(1) {
										m.G0 = v10 + int32(912)
										return
									} else {
										v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
										mBase = m.M
										v169 = m.ExcPending
										if v169 != 0 {
											return
										} else {
											m.G0 = v10 + int32(912)
											return
										}
									}
								} else {
									v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
									if base.F64_ge(v154, float64(0)) == int32(0) {
										v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
										if v163 != int32(1) {
											m.G0 = v10 + int32(912)
											return
										} else {
											v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
											mBase = m.M
											v169 = m.ExcPending
											if v169 != 0 {
												return
											} else {
												m.G0 = v10 + int32(912)
												return
											}
										}
									} else {
										v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
										mBase = m.M
										v162 = m.ExcPending
										if v162 != 0 {
											return
										} else {
											v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
											if v163 != int32(1) {
												m.G0 = v10 + int32(912)
												return
											} else {
												v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
												mBase = m.M
												v169 = m.ExcPending
												if v169 != 0 {
													return
												} else {
													m.G0 = v10 + int32(912)
													return
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					if base.Ui64(v51) < base.Ui64(int64(-32768)) {
						if base.Ui64(v51) < base.Ui64(int64(-8388608)) {
							if base.Ui64(v51) < base.Ui64(int64(-2147483648)) {
								v132 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v132
								v138 = F_snprintf(m, v10+int32(144), int32(766), int32(8883133), v10)
								mBase = m.M
								v139 = m.ExcPending
								if v139 != 0 {
									return
								} else {
									v145 = v10 + int32(144)
									v148 = F_strlen(m, v145)
									mBase = m.M
									v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
									mBase = m.M
									v150 = m.ExcPending
									if v150 != 0 {
										return
									} else {
										v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
										if v151 < int64(0) {
											v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
											if v163 != int32(1) {
												m.G0 = v10 + int32(912)
												return
											} else {
												v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
												mBase = m.M
												v169 = m.ExcPending
												if v169 != 0 {
													return
												} else {
													m.G0 = v10 + int32(912)
													return
												}
											}
										} else {
											v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
											if base.F64_ge(v154, float64(0)) == int32(0) {
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
												if v163 != int32(1) {
													m.G0 = v10 + int32(912)
													return
												} else {
													v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return
													} else {
														m.G0 = v10 + int32(912)
														return
													}
												}
											} else {
												v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
												mBase = m.M
												v162 = m.ExcPending
												if v162 != 0 {
													return
												} else {
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
													if v163 != int32(1) {
														m.G0 = v10 + int32(912)
														return
													} else {
														v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return
														} else {
															m.G0 = v10 + int32(912)
															return
														}
													}
												}
											}
										}
									}
								}
							} else {
								v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 8)))
								v114 = v113
								if int64(0) <= v51 {
									v119 = int64(4294967295)
								} else {
									v119 = int64(2147483647)
								}
								if base.Ui64(v119) < base.Ui64(v114) {
									v132 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v132
									v138 = F_snprintf(m, v10+int32(144), int32(766), int32(8883133), v10)
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
										return
									} else {
										v145 = v10 + int32(144)
										v148 = F_strlen(m, v145)
										mBase = m.M
										v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
										mBase = m.M
										v150 = m.ExcPending
										if v150 != 0 {
											return
										} else {
											v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
											if v151 < int64(0) {
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
												if v163 != int32(1) {
													m.G0 = v10 + int32(912)
													return
												} else {
													v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return
													} else {
														m.G0 = v10 + int32(912)
														return
													}
												}
											} else {
												v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
												if base.F64_ge(v154, float64(0)) == int32(0) {
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
													if v163 != int32(1) {
														m.G0 = v10 + int32(912)
														return
													} else {
														v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return
														} else {
															m.G0 = v10 + int32(912)
															return
														}
													}
												} else {
													v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
													mBase = m.M
													v162 = m.ExcPending
													if v162 != 0 {
														return
													} else {
														v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
														if v163 != int32(1) {
															m.G0 = v10 + int32(912)
															return
														} else {
															v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
															mBase = m.M
															v169 = m.ExcPending
															if v169 != 0 {
																return
															} else {
																m.G0 = v10 + int32(912)
																return
															}
														}
													}
												}
											}
										}
									}
								} else {
									v121 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v121
									v129 = F_snprintf(m, v10+int32(144), int32(766), int32(8883136), v10+int32(16))
									mBase = m.M
									v130 = m.ExcPending
									if v130 != 0 {
										return
									} else {
										v145 = v10 + int32(144)
										v148 = F_strlen(m, v145)
										mBase = m.M
										v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
										mBase = m.M
										v150 = m.ExcPending
										if v150 != 0 {
											return
										} else {
											v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
											if v151 < int64(0) {
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
												if v163 != int32(1) {
													m.G0 = v10 + int32(912)
													return
												} else {
													v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return
													} else {
														m.G0 = v10 + int32(912)
														return
													}
												}
											} else {
												v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
												if base.F64_ge(v154, float64(0)) == int32(0) {
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
													if v163 != int32(1) {
														m.G0 = v10 + int32(912)
														return
													} else {
														v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return
														} else {
															m.G0 = v10 + int32(912)
															return
														}
													}
												} else {
													v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
													mBase = m.M
													v162 = m.ExcPending
													if v162 != 0 {
														return
													} else {
														v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
														if v163 != int32(1) {
															m.G0 = v10 + int32(912)
															return
														} else {
															v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
															mBase = m.M
															v169 = m.ExcPending
															if v169 != 0 {
																return
															} else {
																m.G0 = v10 + int32(912)
																return
															}
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 8)))
							v94 = v93
							if int64(0) <= v51 {
								v99 = int64(16777215)
							} else {
								v99 = int64(8388607)
							}
							if base.Ui64(v99) < base.Ui64(v94) {
								v114 = v94
								if int64(0) <= v51 {
									v119 = int64(4294967295)
								} else {
									v119 = int64(2147483647)
								}
								if base.Ui64(v119) < base.Ui64(v114) {
									v132 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v132
									v138 = F_snprintf(m, v10+int32(144), int32(766), int32(8883133), v10)
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
										return
									} else {
										v145 = v10 + int32(144)
										v148 = F_strlen(m, v145)
										mBase = m.M
										v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
										mBase = m.M
										v150 = m.ExcPending
										if v150 != 0 {
											return
										} else {
											v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
											if v151 < int64(0) {
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
												if v163 != int32(1) {
													m.G0 = v10 + int32(912)
													return
												} else {
													v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return
													} else {
														m.G0 = v10 + int32(912)
														return
													}
												}
											} else {
												v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
												if base.F64_ge(v154, float64(0)) == int32(0) {
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
													if v163 != int32(1) {
														m.G0 = v10 + int32(912)
														return
													} else {
														v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return
														} else {
															m.G0 = v10 + int32(912)
															return
														}
													}
												} else {
													v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
													mBase = m.M
													v162 = m.ExcPending
													if v162 != 0 {
														return
													} else {
														v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
														if v163 != int32(1) {
															m.G0 = v10 + int32(912)
															return
														} else {
															v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
															mBase = m.M
															v169 = m.ExcPending
															if v169 != 0 {
																return
															} else {
																m.G0 = v10 + int32(912)
																return
															}
														}
													}
												}
											}
										}
									}
								} else {
									v121 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v121
									v129 = F_snprintf(m, v10+int32(144), int32(766), int32(8883136), v10+int32(16))
									mBase = m.M
									v130 = m.ExcPending
									if v130 != 0 {
										return
									} else {
										v145 = v10 + int32(144)
										v148 = F_strlen(m, v145)
										mBase = m.M
										v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
										mBase = m.M
										v150 = m.ExcPending
										if v150 != 0 {
											return
										} else {
											v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
											if v151 < int64(0) {
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
												if v163 != int32(1) {
													m.G0 = v10 + int32(912)
													return
												} else {
													v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return
													} else {
														m.G0 = v10 + int32(912)
														return
													}
												}
											} else {
												v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
												if base.F64_ge(v154, float64(0)) == int32(0) {
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
													if v163 != int32(1) {
														m.G0 = v10 + int32(912)
														return
													} else {
														v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return
														} else {
															m.G0 = v10 + int32(912)
															return
														}
													}
												} else {
													v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
													mBase = m.M
													v162 = m.ExcPending
													if v162 != 0 {
														return
													} else {
														v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
														if v163 != int32(1) {
															m.G0 = v10 + int32(912)
															return
														} else {
															v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
															mBase = m.M
															v169 = m.ExcPending
															if v169 != 0 {
																return
															} else {
																m.G0 = v10 + int32(912)
																return
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v101
								v109 = F_snprintf(m, v10+int32(144), int32(766), int32(8883106), v10+int32(32))
								mBase = m.M
								v110 = m.ExcPending
								if v110 != 0 {
									return
								} else {
									v145 = v10 + int32(144)
									v148 = F_strlen(m, v145)
									mBase = m.M
									v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
									mBase = m.M
									v150 = m.ExcPending
									if v150 != 0 {
										return
									} else {
										v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
										if v151 < int64(0) {
											v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
											if v163 != int32(1) {
												m.G0 = v10 + int32(912)
												return
											} else {
												v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
												mBase = m.M
												v169 = m.ExcPending
												if v169 != 0 {
													return
												} else {
													m.G0 = v10 + int32(912)
													return
												}
											}
										} else {
											v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
											if base.F64_ge(v154, float64(0)) == int32(0) {
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
												if v163 != int32(1) {
													m.G0 = v10 + int32(912)
													return
												} else {
													v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return
													} else {
														m.G0 = v10 + int32(912)
														return
													}
												}
											} else {
												v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
												mBase = m.M
												v162 = m.ExcPending
												if v162 != 0 {
													return
												} else {
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
													if v163 != int32(1) {
														m.G0 = v10 + int32(912)
														return
													} else {
														v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return
														} else {
															m.G0 = v10 + int32(912)
															return
														}
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 8)))
						v74 = v73
						if int64(0) <= v51 {
							v79 = int64(65535)
						} else {
							v79 = int64(32767)
						}
						if base.Ui64(v79) < base.Ui64(v74) {
							v94 = v74
							if int64(0) <= v51 {
								v99 = int64(16777215)
							} else {
								v99 = int64(8388607)
							}
							if base.Ui64(v99) < base.Ui64(v94) {
								v114 = v94
								if int64(0) <= v51 {
									v119 = int64(4294967295)
								} else {
									v119 = int64(2147483647)
								}
								if base.Ui64(v119) < base.Ui64(v114) {
									v132 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v132
									v138 = F_snprintf(m, v10+int32(144), int32(766), int32(8883133), v10)
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
										return
									} else {
										v145 = v10 + int32(144)
										v148 = F_strlen(m, v145)
										mBase = m.M
										v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
										mBase = m.M
										v150 = m.ExcPending
										if v150 != 0 {
											return
										} else {
											v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
											if v151 < int64(0) {
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
												if v163 != int32(1) {
													m.G0 = v10 + int32(912)
													return
												} else {
													v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return
													} else {
														m.G0 = v10 + int32(912)
														return
													}
												}
											} else {
												v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
												if base.F64_ge(v154, float64(0)) == int32(0) {
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
													if v163 != int32(1) {
														m.G0 = v10 + int32(912)
														return
													} else {
														v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return
														} else {
															m.G0 = v10 + int32(912)
															return
														}
													}
												} else {
													v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
													mBase = m.M
													v162 = m.ExcPending
													if v162 != 0 {
														return
													} else {
														v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
														if v163 != int32(1) {
															m.G0 = v10 + int32(912)
															return
														} else {
															v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
															mBase = m.M
															v169 = m.ExcPending
															if v169 != 0 {
																return
															} else {
																m.G0 = v10 + int32(912)
																return
															}
														}
													}
												}
											}
										}
									}
								} else {
									v121 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v121
									v129 = F_snprintf(m, v10+int32(144), int32(766), int32(8883136), v10+int32(16))
									mBase = m.M
									v130 = m.ExcPending
									if v130 != 0 {
										return
									} else {
										v145 = v10 + int32(144)
										v148 = F_strlen(m, v145)
										mBase = m.M
										v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
										mBase = m.M
										v150 = m.ExcPending
										if v150 != 0 {
											return
										} else {
											v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
											if v151 < int64(0) {
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
												if v163 != int32(1) {
													m.G0 = v10 + int32(912)
													return
												} else {
													v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return
													} else {
														m.G0 = v10 + int32(912)
														return
													}
												}
											} else {
												v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
												if base.F64_ge(v154, float64(0)) == int32(0) {
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
													if v163 != int32(1) {
														m.G0 = v10 + int32(912)
														return
													} else {
														v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return
														} else {
															m.G0 = v10 + int32(912)
															return
														}
													}
												} else {
													v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
													mBase = m.M
													v162 = m.ExcPending
													if v162 != 0 {
														return
													} else {
														v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
														if v163 != int32(1) {
															m.G0 = v10 + int32(912)
															return
														} else {
															v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
															mBase = m.M
															v169 = m.ExcPending
															if v169 != 0 {
																return
															} else {
																m.G0 = v10 + int32(912)
																return
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v101
								v109 = F_snprintf(m, v10+int32(144), int32(766), int32(8883106), v10+int32(32))
								mBase = m.M
								v110 = m.ExcPending
								if v110 != 0 {
									return
								} else {
									v145 = v10 + int32(144)
									v148 = F_strlen(m, v145)
									mBase = m.M
									v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
									mBase = m.M
									v150 = m.ExcPending
									if v150 != 0 {
										return
									} else {
										v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
										if v151 < int64(0) {
											v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
											if v163 != int32(1) {
												m.G0 = v10 + int32(912)
												return
											} else {
												v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
												mBase = m.M
												v169 = m.ExcPending
												if v169 != 0 {
													return
												} else {
													m.G0 = v10 + int32(912)
													return
												}
											}
										} else {
											v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
											if base.F64_ge(v154, float64(0)) == int32(0) {
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
												if v163 != int32(1) {
													m.G0 = v10 + int32(912)
													return
												} else {
													v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return
													} else {
														m.G0 = v10 + int32(912)
														return
													}
												}
											} else {
												v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
												mBase = m.M
												v162 = m.ExcPending
												if v162 != 0 {
													return
												} else {
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
													if v163 != int32(1) {
														m.G0 = v10 + int32(912)
														return
													} else {
														v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return
														} else {
															m.G0 = v10 + int32(912)
															return
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							v81 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v81
							v89 = F_snprintf(m, v10+int32(144), int32(766), int32(8883120), v10+int32(48))
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								return
							} else {
								v145 = v10 + int32(144)
								v148 = F_strlen(m, v145)
								mBase = m.M
								v149 = F__ZN6String6appendEPKcm(m, l1, v145, v148)
								mBase = m.M
								v150 = m.ExcPending
								if v150 != 0 {
									return
								} else {
									v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 8)))
									if v151 < int64(0) {
										v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
										if v163 != int32(1) {
											m.G0 = v10 + int32(912)
											return
										} else {
											v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
											mBase = m.M
											v169 = m.ExcPending
											if v169 != 0 {
												return
											} else {
												m.G0 = v10 + int32(912)
												return
											}
										}
									} else {
										v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8)))
										if base.F64_ge(v154, float64(0)) == int32(0) {
											v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
											if v163 != int32(1) {
												m.G0 = v10 + int32(912)
												return
											} else {
												v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
												mBase = m.M
												v169 = m.ExcPending
												if v169 != 0 {
													return
												} else {
													m.G0 = v10 + int32(912)
													return
												}
											}
										} else {
											v161 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
											mBase = m.M
											v162 = m.ExcPending
											if v162 != 0 {
												return
											} else {
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 450, 1))))
												if v163 != int32(1) {
													m.G0 = v10 + int32(912)
													return
												} else {
													v168 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return
													} else {
														m.G0 = v10 + int32(912)
														return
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
		}
	} else {
		v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if base.Ui32(v170) <= base.Ui32(int32(255)) {
			v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 1))))
			if v173 == int32(1) {
				v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
				v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 12, 4)))
				if v177 == int32(18521900) {
					v182 = F__ZN6String6appendEPKcm(m, l1, int32(8797044), int32(8))
					mBase = m.M
					v183 = m.ExcPending
					if v183 != 0 {
						return
					} else {
						m.G0 = v10 + int32(912)
						return
					}
				} else {
					v186 = F__ZN6String6appendEPKcm(m, l1, int32(8722506), int32(8))
					mBase = m.M
					v187 = m.ExcPending
					if v187 != 0 {
						return
					} else {
						m.G0 = v10 + int32(912)
						return
					}
				}
			} else {
				v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8)))
				v191 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))))
				if base.Ui64(base.I64_extend_i32_u(v170)*(l2-v191)) < base.Ui64(v188+l2) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4))) = v170
					v202 = F_snprintf(m, v10+int32(144), int32(766), int32(8883147), v10+int32(112))
					mBase = m.M
					v203 = m.ExcPending
					if v203 != 0 {
						return
					} else {
						v205 = v10 + int32(144)
						v208 = F_strlen(m, v205)
						mBase = m.M
						v209 = F__ZN6String6appendEPKcm(m, l1, v205, v208)
						mBase = m.M
						v210 = m.ExcPending
						if v210 != 0 {
							return
						} else {
							m.G0 = v10 + int32(912)
							return
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 128, 4))) = v170
					v218 = F_snprintf(m, v10+int32(144), int32(766), int32(8883144), v10+int32(128))
					mBase = m.M
					v219 = m.ExcPending
					if v219 != 0 {
						return
					} else {
						v221 = v10 + int32(144)
						v224 = F_strlen(m, v221)
						mBase = m.M
						v225 = F__ZN6String6appendEPKcm(m, l1, v221, v224)
						mBase = m.M
						v226 = m.ExcPending
						if v226 != 0 {
							return
						} else {
							m.G0 = v10 + int32(912)
							return
						}
					}
				}
			}
		} else {
			if base.Ui32(v170) <= base.Ui32(int32(65535)) {
				v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
				v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 12, 4)))
				if v230 == int32(18521900) {
					v235 = F__ZN6String6appendEPKcm(m, l1, int32(8797075), int32(4))
					mBase = m.M
					v236 = m.ExcPending
					if v236 != 0 {
						return
					} else {
						m.G0 = v10 + int32(912)
						return
					}
				} else {
					v239 = F__ZN6String6appendEPKcm(m, l1, int32(8722912), int32(4))
					mBase = m.M
					v240 = m.ExcPending
					if v240 != 0 {
						return
					} else {
						m.G0 = v10 + int32(912)
						return
					}
				}
			} else {
				v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
				v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 12, 4)))
				if base.Ui32(v170) <= base.Ui32(int32(16777215)) {
					if v242 == int32(18521900) {
						v249 = F__ZN6String6appendEPKcm(m, l1, int32(8797060), int32(10))
						mBase = m.M
						v250 = m.ExcPending
						if v250 != 0 {
							return
						} else {
							m.G0 = v10 + int32(912)
							return
						}
					} else {
						v253 = F__ZN6String6appendEPKcm(m, l1, int32(8722574), int32(10))
						mBase = m.M
						v254 = m.ExcPending
						if v254 != 0 {
							return
						} else {
							m.G0 = v10 + int32(912)
							return
						}
					}
				} else {
					if v242 == int32(18521900) {
						v259 = F__ZN6String6appendEPKcm(m, l1, int32(8797071), int32(8))
						mBase = m.M
						v260 = m.ExcPending
						if v260 != 0 {
							return
						} else {
							m.G0 = v10 + int32(912)
							return
						}
					} else {
						v263 = F__ZN6String6appendEPKcm(m, l1, int32(8722908), int32(8))
						mBase = m.M
						v264 = m.ExcPending
						if v264 != 0 {
							return
						} else {
							m.G0 = v10 + int32(912)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN9field_str3stdEP6Stringy(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	return int32(0)
}
