package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL26buf_buddy_remove_from_freeP16buf_buddy_free_tm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	v7 = l1 << (uint(int32(4)) % 32)
	v9 = v7 + int32(18742016)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 876, 4)))
	if v10 != 0 {
		v12 = v7 + int32(18742892)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 888, 4)))
		v14 = l0 + v13
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		if v15 != 0 {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v13)), 0, 4))) = v17
			v21 = v17
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v19
			v21 = v19
		}
		if v21 != 0 {
			v23 = v21 + v13
		} else {
			v23 = v12
		}
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v24
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = int64(0)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v28 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 4))) = int32(-1)
		return
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZL26convert_charset_with_errorPK15charset_info_stP6StringRKS2_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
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
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v199 int32
	_ = v199
	var v213 int32
	_ = v213
	v11 = m.G0
	v13 = v11 - int32(592)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v19 = v17 * v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v20 != 0 {
		v23 = base.B2i32(base.Ui32(v19) <= base.Ui32(v20))
	} else {
		v23 = int32(0)
	}
	if v23 == int32(0) {
		v28 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), v19)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			if v28 != 0 {
				v213 = int32(1)
				m.G0 = v13 + int32(592)
				return v213
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v33 = v32
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v37 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v13+int32(580), l0, v36, v33, v16, v15, v17, l3)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v37
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 584, 4)))
					if v41 != 0 {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						v45 = v13 + int32(52)
						base.MemoryFill(m, v45, int32(0), int32(512))
						v49 = int32(18521900)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 572, 4))) = v49
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 564, 4))) = v41
						v53 = v42 + (v43 - v41)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 568, 4))) = v53
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = int32(16060348)
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						if v57 == v49 {
							v60 = l0
						} else {
							v60 = v57
						}
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
						v64 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v45, int32(512), v41, v53, int32(18521900))
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v45
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v61
							F_my_error(m, int32(1300), int32(0), v13+int32(32))
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								return int32(0)
							} else {
								v213 = int32(1)
								m.G0 = v13 + int32(592)
								return v213
							}
						}
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 588, 4)))
						if v74 != 0 {
							v76 = v13 + int32(48)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 104, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 88, 4)))
							v83 = m.T0[v82].(func(*base.Module, int32, int32, int32) int32)(m, v77, v74, v78+v79)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return int32(0)
							} else {
								if v83 == int32(0) {
									v152 = v76
								} else {
									if v83&int32(1) != 0 {
										v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
										v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v90)>>(uint(int32(4))%32)))), 9692512, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v93)
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
										v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95&int32(15)+int32(9692512))), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1, 1))) = uint8(v100)
										v106 = v13 + int32(50)
										v107 = v74 + int32(1)
									} else {
										v106 = v76
										v107 = v74
									}
									if v83 == int32(1) {
										v152 = v106
									} else {
										v111 = v106
										v114 = v107
										for {
											v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
											v116 = int32(4)
											v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v115)>>(uint(v116)%32)))), 9692512, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))) = uint8(v118)
											v120 = int32(1)
											v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
											v123 = int32(15)
											v125 = int32(9692512)
											v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122&v123+v125)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v120)), 0, 1))) = uint8(v127)
											v129 = int32(2)
											v132 = v114 + v120
											v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
											v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v133)>>(uint(v116)%32)))), 9692512, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v129)), 0, 1))) = uint8(v136)
											v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
											v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140&v123+v125)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+int32(3))), 0, 1))) = uint8(v145)
											v148 = v111 + v116
											v150 = v114 + v129
											if v150 != v74+v83 {
												v111 = v148
												v114 = v150
												continue
											} else {
												break
											}
											break
										}
										v152 = v148
									}
								}
								v156 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))) = uint8(v156)
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 4)))
								v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v160
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v159
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v13 + int32(48)
								F_my_error(m, int32(1977), int32(0), v13+int32(16))
								mBase = m.M
								v171 = m.ExcPending
								if v171 != 0 {
									return int32(0)
								} else {
									v213 = int32(1)
									m.G0 = v13 + int32(592)
									return v213
								}
							}
						} else {
							v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 580, 4)))
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							if base.Ui32(v174+v175) <= base.Ui32(v173) {
								v213 = int32(0)
								m.G0 = v13 + int32(592)
								return v213
							} else {
								v179 = v13 + int32(52)
								v181 = int32(512)
								base.MemoryFill(m, v179, int32(0), v181)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 568, 4))) = v175
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 564, 4))) = v174
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = int32(16060348)
								v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 572, 4))) = v187
								v190 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v179, v181, v174, v175, v187)
								mBase = m.M
								v191 = m.ExcPending
								if v191 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l3
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(8719708)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v179
									F_my_error(m, int32(1470), int32(0), v13)
									mBase = m.M
									v199 = m.ExcPending
									if v199 != 0 {
										return int32(0)
									} else {
										v213 = int32(1)
										m.G0 = v13 + int32(592)
										return v213
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v33 = v20
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v37 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v13+int32(580), l0, v36, v33, v16, v15, v17, l3)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v37
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 584, 4)))
			if v41 != 0 {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				v45 = v13 + int32(52)
				base.MemoryFill(m, v45, int32(0), int32(512))
				v49 = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 572, 4))) = v49
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 564, 4))) = v41
				v53 = v42 + (v43 - v41)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 568, 4))) = v53
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = int32(16060348)
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if v57 == v49 {
					v60 = l0
				} else {
					v60 = v57
				}
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
				v64 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v45, int32(512), v41, v53, int32(18521900))
				mBase = m.M
				v65 = m.ExcPending
				if v65 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v61
					F_my_error(m, int32(1300), int32(0), v13+int32(32))
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						v213 = int32(1)
						m.G0 = v13 + int32(592)
						return v213
					}
				}
			} else {
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 588, 4)))
				if v74 != 0 {
					v76 = v13 + int32(48)
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 104, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 88, 4)))
					v83 = m.T0[v82].(func(*base.Module, int32, int32, int32) int32)(m, v77, v74, v78+v79)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return int32(0)
					} else {
						if v83 == int32(0) {
							v152 = v76
						} else {
							if v83&int32(1) != 0 {
								v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
								v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v90)>>(uint(int32(4))%32)))), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v93)
								v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
								v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95&int32(15)+int32(9692512))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1, 1))) = uint8(v100)
								v106 = v13 + int32(50)
								v107 = v74 + int32(1)
							} else {
								v106 = v76
								v107 = v74
							}
							if v83 == int32(1) {
								v152 = v106
							} else {
								v111 = v106
								v114 = v107
								for {
									v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
									v116 = int32(4)
									v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v115)>>(uint(v116)%32)))), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))) = uint8(v118)
									v120 = int32(1)
									v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
									v123 = int32(15)
									v125 = int32(9692512)
									v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122&v123+v125)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v120)), 0, 1))) = uint8(v127)
									v129 = int32(2)
									v132 = v114 + v120
									v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
									v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v133)>>(uint(v116)%32)))), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v129)), 0, 1))) = uint8(v136)
									v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
									v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140&v123+v125)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+int32(3))), 0, 1))) = uint8(v145)
									v148 = v111 + v116
									v150 = v114 + v129
									if v150 != v74+v83 {
										v111 = v148
										v114 = v150
										continue
									} else {
										break
									}
									break
								}
								v152 = v148
							}
						}
						v156 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))) = uint8(v156)
						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 4)))
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v160
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v159
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v13 + int32(48)
						F_my_error(m, int32(1977), int32(0), v13+int32(16))
						mBase = m.M
						v171 = m.ExcPending
						if v171 != 0 {
							return int32(0)
						} else {
							v213 = int32(1)
							m.G0 = v13 + int32(592)
							return v213
						}
					}
				} else {
					v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 580, 4)))
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					if base.Ui32(v174+v175) <= base.Ui32(v173) {
						v213 = int32(0)
						m.G0 = v13 + int32(592)
						return v213
					} else {
						v179 = v13 + int32(52)
						v181 = int32(512)
						base.MemoryFill(m, v179, int32(0), v181)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 568, 4))) = v175
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 564, 4))) = v174
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = int32(16060348)
						v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 572, 4))) = v187
						v190 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v179, v181, v174, v175, v187)
						mBase = m.M
						v191 = m.ExcPending
						if v191 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l3
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(8719708)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v179
							F_my_error(m, int32(1470), int32(0), v13)
							mBase = m.M
							v199 = m.ExcPending
							if v199 != 0 {
								return int32(0)
							} else {
								v213 = int32(1)
								m.G0 = v13 + int32(592)
								return v213
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL26exchange_name_with_ddl_logP3THDPKcS2_S2_P10handlerton(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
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
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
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
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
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
	var v146 int32
	_ = v146
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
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
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(176)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = v6
	v17 = int32(1)
	v19 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, v6, l0, l4)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		if v19 == int32(0) {
			v221 = v17
			m.G0 = v11 + int32(176)
			return v221
		} else {
			base.MemoryFill(m, v11+int32(80), int32(0), int32(96))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4))) = l1
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 164, 8))) = int64(17179869186)
			v33 = F_strlen(m, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4))) = v33
			v36 = F_strlen(m, l2)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = v36
			v39 = F_strlen(m, l3)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 108, 4))) = v39
			switch l4 {
			case 0:
				v48 = int32(8749734)
			case 1:
				v48 = int32(8722237)
			default:
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42<<(uint(int32(2))%32))), 27460256, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
				v48 = v46
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v48
			v50 = F_strlen(m, v48)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = v50
			v53 = F___pthread_mutex_lock(m, int32(27500920))
			mBase = m.M
			v58 = F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m, v11+int32(56), v11+int32(52))
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return int32(0)
			} else {
				if v58 == int32(0) {
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
					v67 = F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m, v63, int32(0), v11+int32(48))
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						return int32(0)
					} else {
						if v67 == int32(0) {
							v72 = F___pthread_mutex_unlock(m, int32(27500920))
							mBase = m.M
							v73 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v19, l1, l3)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								if v73 != 0 {
									v75 = m.G1
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(368))), 0, 4)))
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v79
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = l3
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = l1
									F_my_error(m, int32(1025), int32(0), v11+int32(32))
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										return int32(0)
									} else {
										v161 = int32(1)
										v162 = m.G1
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(372))), 0, 4)))
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
										v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
										v168 = F__Z21ddl_log_execute_entryP3THDj(m, v165, v167)
										mBase = m.M
										v169 = m.ExcPending
										if v169 != 0 {
											return int32(0)
										} else {
											v171 = F___pthread_mutex_lock(m, int32(27500920))
											mBase = m.M
											F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry(m, v11+int32(48))
											mBase = m.M
											v175 = m.ExcPending
											if v175 != 0 {
												return int32(0)
											} else {
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
												v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4)))
												v180 = int32(27500952)
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4))) = v181
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v176
												v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 4)))
												if v185 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4))) = v179
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v179
												}
												if v179 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4))) = v185
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 12, 4))) = int32(1)
												v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
												v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4)))
												v196 = int32(27500952)
												v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4))) = v197
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v192
												v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4)))
												if v201 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 4, 4))) = v195
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v195
												}
												if v195 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4))) = v201
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 12, 4))) = int32(1)
												v209 = F___pthread_mutex_unlock(m, int32(27500920))
												mBase = m.M
												v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
												v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 16, 4)))
												m.T0[v211].(func(*base.Module, int32))(m, v19)
												mBase = m.M
												v213 = m.ExcPending
												if v213 != 0 {
													return int32(0)
												} else {
													if v161 != 0 {
														v221 = v17
														m.G0 = v11 + int32(176)
														return v221
													} else {
														v216 = int32(0)
														F_my_error(m, int32(1565), v216, v216)
														mBase = m.M
														v219 = m.ExcPending
														if v219 != 0 {
															return int32(0)
														} else {
															v221 = v17
															m.G0 = v11 + int32(176)
															return v221
														}
													}
												}
											}
										}
									}
								} else {
									v89 = int32(0)
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
									v92 = F__Z23ddl_log_increment_phasej(m, v91)
									mBase = m.M
									v93 = m.ExcPending
									if v93 != 0 {
										return int32(0)
									} else {
										if v92 != 0 {
											v161 = v89
											v162 = m.G1
											v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(372))), 0, 4)))
											v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
											v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
											v168 = F__Z21ddl_log_execute_entryP3THDj(m, v165, v167)
											mBase = m.M
											v169 = m.ExcPending
											if v169 != 0 {
												return int32(0)
											} else {
												v171 = F___pthread_mutex_lock(m, int32(27500920))
												mBase = m.M
												F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry(m, v11+int32(48))
												mBase = m.M
												v175 = m.ExcPending
												if v175 != 0 {
													return int32(0)
												} else {
													v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
													v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4)))
													v180 = int32(27500952)
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4))) = v181
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v176
													v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 4)))
													if v185 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4))) = v179
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v179
													}
													if v179 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4))) = v185
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 12, 4))) = int32(1)
													v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
													v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4)))
													v196 = int32(27500952)
													v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4))) = v197
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v192
													v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4)))
													if v201 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 4, 4))) = v195
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v195
													}
													if v195 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4))) = v201
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 12, 4))) = int32(1)
													v209 = F___pthread_mutex_unlock(m, int32(27500920))
													mBase = m.M
													v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
													v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 16, 4)))
													m.T0[v211].(func(*base.Module, int32))(m, v19)
													mBase = m.M
													v213 = m.ExcPending
													if v213 != 0 {
														return int32(0)
													} else {
														if v161 != 0 {
															v221 = v17
															m.G0 = v11 + int32(176)
															return v221
														} else {
															v216 = int32(0)
															F_my_error(m, int32(1565), v216, v216)
															mBase = m.M
															v219 = m.ExcPending
															if v219 != 0 {
																return int32(0)
															} else {
																v221 = v17
																m.G0 = v11 + int32(176)
																return v221
															}
														}
													}
												}
											}
										} else {
											v94 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v19, l2, l1)
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												return int32(0)
											} else {
												if v94 != 0 {
													v96 = m.G1
													v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(368))), 0, 4)))
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v100
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l1
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = l2
													F_my_error(m, int32(1025), int32(0), v11+int32(16))
													mBase = m.M
													v109 = m.ExcPending
													if v109 != 0 {
														return int32(0)
													} else {
														v161 = int32(1)
														v162 = m.G1
														v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(372))), 0, 4)))
														v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
														v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
														v168 = F__Z21ddl_log_execute_entryP3THDj(m, v165, v167)
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return int32(0)
														} else {
															v171 = F___pthread_mutex_lock(m, int32(27500920))
															mBase = m.M
															F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry(m, v11+int32(48))
															mBase = m.M
															v175 = m.ExcPending
															if v175 != 0 {
																return int32(0)
															} else {
																v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
																v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4)))
																v180 = int32(27500952)
																v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4))) = v181
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v176
																v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 4)))
																if v185 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4))) = v179
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v179
																}
																if v179 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4))) = v185
																} else {
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 12, 4))) = int32(1)
																v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
																v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4)))
																v196 = int32(27500952)
																v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4))) = v197
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v192
																v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4)))
																if v201 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 4, 4))) = v195
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v195
																}
																if v195 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4))) = v201
																} else {
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 12, 4))) = int32(1)
																v209 = F___pthread_mutex_unlock(m, int32(27500920))
																mBase = m.M
																v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
																v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 16, 4)))
																m.T0[v211].(func(*base.Module, int32))(m, v19)
																mBase = m.M
																v213 = m.ExcPending
																if v213 != 0 {
																	return int32(0)
																} else {
																	if v161 != 0 {
																		v221 = v17
																		m.G0 = v11 + int32(176)
																		return v221
																	} else {
																		v216 = int32(0)
																		F_my_error(m, int32(1565), v216, v216)
																		mBase = m.M
																		v219 = m.ExcPending
																		if v219 != 0 {
																			return int32(0)
																		} else {
																			v221 = v17
																			m.G0 = v11 + int32(176)
																			return v221
																		}
																	}
																}
															}
														}
													}
												} else {
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
													v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
													v112 = F__Z23ddl_log_increment_phasej(m, v111)
													mBase = m.M
													v113 = m.ExcPending
													if v113 != 0 {
														return int32(0)
													} else {
														if v112 != 0 {
															v161 = v89
															v162 = m.G1
															v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(372))), 0, 4)))
															v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
															v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
															v168 = F__Z21ddl_log_execute_entryP3THDj(m, v165, v167)
															mBase = m.M
															v169 = m.ExcPending
															if v169 != 0 {
																return int32(0)
															} else {
																v171 = F___pthread_mutex_lock(m, int32(27500920))
																mBase = m.M
																F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry(m, v11+int32(48))
																mBase = m.M
																v175 = m.ExcPending
																if v175 != 0 {
																	return int32(0)
																} else {
																	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
																	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4)))
																	v180 = int32(27500952)
																	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4))) = v181
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v176
																	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 4)))
																	if v185 != 0 {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4))) = v179
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v179
																	}
																	if v179 != 0 {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4))) = v185
																	} else {
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 12, 4))) = int32(1)
																	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
																	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4)))
																	v196 = int32(27500952)
																	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4))) = v197
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v192
																	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4)))
																	if v201 != 0 {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 4, 4))) = v195
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v195
																	}
																	if v195 != 0 {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4))) = v201
																	} else {
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 12, 4))) = int32(1)
																	v209 = F___pthread_mutex_unlock(m, int32(27500920))
																	mBase = m.M
																	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
																	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 16, 4)))
																	m.T0[v211].(func(*base.Module, int32))(m, v19)
																	mBase = m.M
																	v213 = m.ExcPending
																	if v213 != 0 {
																		return int32(0)
																	} else {
																		if v161 != 0 {
																			v221 = v17
																			m.G0 = v11 + int32(176)
																			return v221
																		} else {
																			v216 = int32(0)
																			F_my_error(m, int32(1565), v216, v216)
																			mBase = m.M
																			v219 = m.ExcPending
																			if v219 != 0 {
																				return int32(0)
																			} else {
																				v221 = v17
																				m.G0 = v11 + int32(176)
																				return v221
																			}
																		}
																	}
																}
															}
														} else {
															v114 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v19, l3, l2)
															mBase = m.M
															v115 = m.ExcPending
															if v115 != 0 {
																return int32(0)
															} else {
																if v114 != 0 {
																	v116 = m.G1
																	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+int32(368))), 0, 4)))
																	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v120
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l2
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l3
																	F_my_error(m, int32(1025), int32(0), v11)
																	mBase = m.M
																	v127 = m.ExcPending
																	if v127 != 0 {
																		return int32(0)
																	} else {
																		v161 = int32(1)
																		v162 = m.G1
																		v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(372))), 0, 4)))
																		v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
																		v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
																		v168 = F__Z21ddl_log_execute_entryP3THDj(m, v165, v167)
																		mBase = m.M
																		v169 = m.ExcPending
																		if v169 != 0 {
																			return int32(0)
																		} else {
																			v171 = F___pthread_mutex_lock(m, int32(27500920))
																			mBase = m.M
																			F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry(m, v11+int32(48))
																			mBase = m.M
																			v175 = m.ExcPending
																			if v175 != 0 {
																				return int32(0)
																			} else {
																				v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
																				v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4)))
																				v180 = int32(27500952)
																				v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4))) = v181
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v176
																				v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 4)))
																				if v185 != 0 {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4))) = v179
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v179
																				}
																				if v179 != 0 {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4))) = v185
																				} else {
																				}
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 12, 4))) = int32(1)
																				v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
																				v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4)))
																				v196 = int32(27500952)
																				v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4))) = v197
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v192
																				v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4)))
																				if v201 != 0 {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 4, 4))) = v195
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v195
																				}
																				if v195 != 0 {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4))) = v201
																				} else {
																				}
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 12, 4))) = int32(1)
																				v209 = F___pthread_mutex_unlock(m, int32(27500920))
																				mBase = m.M
																				v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
																				v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 16, 4)))
																				m.T0[v211].(func(*base.Module, int32))(m, v19)
																				mBase = m.M
																				v213 = m.ExcPending
																				if v213 != 0 {
																					return int32(0)
																				} else {
																					if v161 != 0 {
																						v221 = v17
																						m.G0 = v11 + int32(176)
																						return v221
																					} else {
																						v216 = int32(0)
																						F_my_error(m, int32(1565), v216, v216)
																						mBase = m.M
																						v219 = m.ExcPending
																						if v219 != 0 {
																							return int32(0)
																						} else {
																							v221 = v17
																							m.G0 = v11 + int32(176)
																							return v221
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
																	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
																	v130 = F__Z23ddl_log_increment_phasej(m, v129)
																	mBase = m.M
																	v131 = m.ExcPending
																	if v131 != 0 {
																		return int32(0)
																	} else {
																		if v130 != 0 {
																			v161 = v89
																			v162 = m.G1
																			v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(372))), 0, 4)))
																			v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
																			v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
																			v168 = F__Z21ddl_log_execute_entryP3THDj(m, v165, v167)
																			mBase = m.M
																			v169 = m.ExcPending
																			if v169 != 0 {
																				return int32(0)
																			} else {
																				v171 = F___pthread_mutex_lock(m, int32(27500920))
																				mBase = m.M
																				F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry(m, v11+int32(48))
																				mBase = m.M
																				v175 = m.ExcPending
																				if v175 != 0 {
																					return int32(0)
																				} else {
																					v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
																					v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4)))
																					v180 = int32(27500952)
																					v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4))) = v181
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v176
																					v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 4)))
																					if v185 != 0 {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4))) = v179
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v179
																					}
																					if v179 != 0 {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4))) = v185
																					} else {
																					}
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 12, 4))) = int32(1)
																					v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
																					v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4)))
																					v196 = int32(27500952)
																					v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4))) = v197
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v192
																					v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4)))
																					if v201 != 0 {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 4, 4))) = v195
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v195
																					}
																					if v195 != 0 {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4))) = v201
																					} else {
																					}
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 12, 4))) = int32(1)
																					v209 = F___pthread_mutex_unlock(m, int32(27500920))
																					mBase = m.M
																					v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
																					v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 16, 4)))
																					m.T0[v211].(func(*base.Module, int32))(m, v19)
																					mBase = m.M
																					v213 = m.ExcPending
																					if v213 != 0 {
																						return int32(0)
																					} else {
																						if v161 != 0 {
																							v221 = v17
																							m.G0 = v11 + int32(176)
																							return v221
																						} else {
																							v216 = int32(0)
																							F_my_error(m, int32(1565), v216, v216)
																							mBase = m.M
																							v219 = m.ExcPending
																							if v219 != 0 {
																								return int32(0)
																							} else {
																								v221 = v17
																								m.G0 = v11 + int32(176)
																								return v221
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
																			v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 16, 4)))
																			m.T0[v133].(func(*base.Module, int32))(m, v19)
																			mBase = m.M
																			v135 = m.ExcPending
																			if v135 != 0 {
																				return int32(0)
																			} else {
																				v221 = int32(0)
																				m.G0 = v11 + int32(176)
																				return v221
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
							}
						} else {
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4)))
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
							v141 = int32(27500952)
							v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4))) = v142
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v137
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 8, 4)))
							if v146 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4))) = v140
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v140
							}
							if v140 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 8, 4))) = v146
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 12, 4))) = int32(1)
							v154 = F___pthread_mutex_unlock(m, int32(27500920))
							mBase = m.M
							v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4)))
							m.T0[v156].(func(*base.Module, int32))(m, v19)
							mBase = m.M
							v158 = m.ExcPending
							if v158 != 0 {
								return int32(0)
							} else {
								v216 = int32(0)
								F_my_error(m, int32(1565), v216, v216)
								mBase = m.M
								v219 = m.ExcPending
								if v219 != 0 {
									return int32(0)
								} else {
									v221 = v17
									m.G0 = v11 + int32(176)
									return v221
								}
							}
						}
					}
				} else {
					v154 = F___pthread_mutex_unlock(m, int32(27500920))
					mBase = m.M
					v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4)))
					m.T0[v156].(func(*base.Module, int32))(m, v19)
					mBase = m.M
					v158 = m.ExcPending
					if v158 != 0 {
						return int32(0)
					} else {
						v216 = int32(0)
						F_my_error(m, int32(1565), v216, v216)
						mBase = m.M
						v219 = m.ExcPending
						if v219 != 0 {
							return int32(0)
						} else {
							v221 = v17
							m.G0 = v11 + int32(176)
							return v221
						}
					}
				}
			}
		}
	}
}
func F__ZL26fill_innodb_trx_from_cacheP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v40 int32
	_ = v40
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
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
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
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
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
	var v106 int32
	_ = v106
	var v108 int64
	_ = v108
	var v117 int32
	_ = v117
	var v121 int64
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v159, v159__h uint64
	_, _ = v159, v159__h
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int64
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int64
	_ = v204
	var v211 int32
	_ = v211
	var v213 int64
	_ = v213
	var v222 int32
	_ = v222
	var v226 int64
	_ = v226
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v264, v264__h uint64
	_, _ = v264, v264__h
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v305 int64
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int64
	_ = v312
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
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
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
	var v369 int32
	_ = v369
	var v370 int64
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int64
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int64
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int64
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int64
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
	var v405 int64
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int64
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int64
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int64
	_ = v467
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int64
	_ = v474
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v505 int32
	_ = v505
	var v524 int32
	_ = v524
	var v525 int64
	_ = v525
	var v531 int32
	_ = v531
	v4 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(224)
	m.G0 = v15
	goto L1
L1:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746558, 0, 1))))
	if v18 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v524 = int32(m.ExcTag)
	v525 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__Z22trx_i_s_cache_end_readv(m)
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L148
	} else {
		goto L149
	}
L4:
	;
	m.G0 = v15 + int32(224)
	return v505
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v21
	goto L8
L6:
	;
	goto L7
L7:
	;
	goto L12
L8:
	;
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682909), v15+int32(16))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v505 = v4
	goto L4
L10:
	;
	goto L3
L11:
	;
	goto L9
L12:
	;
	v30 = F__Z38trx_i_s_possibly_fetch_data_into_cachev(m)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v30 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L3
L15:
	;
	goto L13
L16:
	;
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(16777216)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = base.I64_rotl(v32, int64(32))
	goto L19
L17:
	;
	goto L18
L18:
	;
	F__Z24trx_i_s_cache_start_readv(m)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L3
	} else {
		goto L23
	}
L19:
	;
	F__Z17sql_print_warningPKcz(m, int32(8484267), v15)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L18
L21:
	;
	goto L3
L22:
	;
	goto L20
L23:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 116, 4)))
	v47 = F__Z27trx_i_s_cache_get_rows_used9i_s_table(m, int32(0))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v59 = v4
	goto L25
L25:
	;
	if base.Ui32(v47) <= base.Ui32(v59) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	F__Z22trx_i_s_cache_end_readv(m)
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L3
	} else {
		goto L147
	}
L27:
	;
	goto L26
L28:
	;
	v492 = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v64 = F__Z25trx_i_s_cache_get_nth_row9i_s_tablem(m, int32(0), v59)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L3
	} else {
		goto L31
	}
L31:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 72, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32, int64, int32) int32)(m, v66, v67, int32(1))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L3
	} else {
		goto L32
	}
L32:
	;
	v73 = int32(1)
	if v71 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L33
	}
L33:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
	if v76 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 8))) = v99
	if v99 != int64(0) {
		goto L45
	} else {
		goto L46
	}
L35:
	;
	if v75 == int32(0) {
		goto L34
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	if v75 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 102, 1))))
	v83 = v81 | v82
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v83)
	goto L34
L39:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 102, 1))))
	v89 = v85 & (v86 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v89)
	goto L41
L40:
	;
	goto L41
L41:
	;
	v91 = F_strlen(m, v76)
	mBase = m.M
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 48, 4)))
	v96 = m.T0[v95].(func(*base.Module, int32, int32, int32, int32) int32)(m, v74, v76, v91, v93)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L3
	} else {
		goto L42
	}
L42:
	;
	if v96 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L43
	}
L43:
	;
	goto L34
L44:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 80, 4)))
	v170 = m.T0[v169].(func(*base.Module, int32, int32, int32) int32)(m, v98, v15+int32(176), int32(6))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L3
	} else {
		goto L55
	}
L45:
	;
	v106 = v15 + int32(128)
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(216))), 0, 8)))
	if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v108-int64(67908586878892801)) {
		goto L50
	} else {
		goto L51
	}
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4))) = int32(0)
	v159, v159__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(192), v159, v159__h)
	base.Simd_p_v128_store(m, v15, int32(176), v159, v159__h)
	goto L44
L48:
	;
	v130 = v15 + int32(176)
	v132 = v15 + int32(128)
	v133 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 24, 4))) = v133
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 28, 1))) = uint8(v133)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 20, 4)))
	v141 = base.I32_rem_s(v137+int32(1900), int32(10000))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v141
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v143 + int32(1)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 4))) = v147
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 12, 4))) = v149
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 4))) = v151
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 20, 4))) = v153
	goto L54
L49:
	;
	goto L48
L50:
	;
	v117 = int32(0)
	F___secs_to_zone(m, v15+int32(160), v15+int32(164), v117, v15+int32(168))
	mBase = m.M
	v121 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 36, 4))))
	v123 = F___secs_to_tm(m, v108+v121, v106)
	mBase = m.M
	if v117 <= v123 {
		goto L49
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v126 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))) = int32(61)
	goto L49
L53:
	;
	goto L52
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4))) = int32(1)
	goto L44
L55:
	;
	if v170 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L56
	}
L56:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 32, 8)))
	if v173 != int64(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
	v305 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 40, 8)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 72, 4)))
	v309 = m.T0[v308].(func(*base.Module, int32, int64, int32) int32)(m, v304, v305, int32(1))
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L3
	} else {
		goto L90
	}
L58:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 24, 4)))
	v179 = F__Z22trx_i_s_create_lock_idPK15i_s_locks_row_tPcm(m, v176, v15+int32(32))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L3
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 8, 4)))
	if v287 != 0 {
		goto L86
	} else {
		goto L87
	}
L61:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 8, 4)))
	if v179 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
	v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 8))) = v204
	if v204 != int64(0) {
		goto L73
	} else {
		goto L74
	}
L63:
	;
	if v181 == int32(0) {
		goto L62
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	if v181 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 102, 1))))
	v188 = v186 | v187
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))) = uint8(v188)
	goto L62
L67:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 102, 1))))
	v194 = v190 & (v191 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))) = uint8(v194)
	goto L69
L68:
	;
	goto L69
L69:
	;
	v196 = F_strlen(m, v179)
	mBase = m.M
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 48, 4)))
	v201 = m.T0[v200].(func(*base.Module, int32, int32, int32, int32) int32)(m, v172, v179, v196, v198)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L3
	} else {
		goto L70
	}
L70:
	;
	if v201 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L71
	}
L71:
	;
	goto L62
L72:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 80, 4)))
	v275 = m.T0[v274].(func(*base.Module, int32, int32, int32) int32)(m, v203, v15+int32(176), int32(6))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L3
	} else {
		goto L83
	}
L73:
	;
	v211 = v15 + int32(128)
	v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(216))), 0, 8)))
	if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v213-int64(67908586878892801)) {
		goto L78
	} else {
		goto L79
	}
L74:
	;
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4))) = int32(0)
	v264, v264__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(192), v264, v264__h)
	base.Simd_p_v128_store(m, v15, int32(176), v264, v264__h)
	goto L72
L76:
	;
	v235 = v15 + int32(176)
	v237 = v15 + int32(128)
	v238 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 24, 4))) = v238
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 28, 1))) = uint8(v238)
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 20, 4)))
	v246 = base.I32_rem_s(v242+int32(1900), int32(10000))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4))) = v246
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4))) = v248 + int32(1)
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 8, 4))) = v252
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 12, 4))) = v254
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 16, 4))) = v256
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 20, 4))) = v258
	goto L82
L77:
	;
	goto L76
L78:
	;
	v222 = int32(0)
	F___secs_to_zone(m, v15+int32(160), v15+int32(164), v222, v15+int32(168))
	mBase = m.M
	v226 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 36, 4))))
	v228 = F___secs_to_tm(m, v213+v226, v211)
	mBase = m.M
	if v222 <= v228 {
		goto L77
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v231 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4))) = int32(61)
	goto L77
L81:
	;
	goto L80
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4))) = int32(1)
	goto L72
L83:
	;
	if v275 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L84
	}
L84:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 8, 4)))
	if v278 == int32(0) {
		goto L57
	} else {
		goto L85
	}
L85:
	;
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))))
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 102, 1))))
	v285 = v281 & (v282 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))) = uint8(v285)
	goto L57
L86:
	;
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 1))))
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 102, 1))))
	v290 = v288 | v289
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 1))) = uint8(v290)
	goto L88
L87:
	;
	goto L88
L88:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 8, 4)))
	if v293 == int32(0) {
		goto L57
	} else {
		goto L89
	}
L89:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 1))))
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 102, 1))))
	v298 = v296 | v297
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 1))) = uint8(v298)
	goto L57
L90:
	;
	if v309 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L91
	}
L91:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 24, 4)))
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 48, 8)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 72, 4)))
	v316 = m.T0[v315].(func(*base.Module, int32, int64, int32) int32)(m, v311, v312, int32(1))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L3
	} else {
		goto L92
	}
L92:
	;
	if v316 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L93
	}
L93:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 56, 4)))
	if v319 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 8, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 64, 4)))
	if v347 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L95:
	;
	v320 = F_strlen(m, v319)
	mBase = m.M
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 60, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 48, 4)))
	v324 = m.T0[v323].(func(*base.Module, int32, int32, int32, int32) int32)(m, v318, v319, v320, v321)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L3
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
	if v336 == int32(0) {
		goto L94
	} else {
		goto L100
	}
L98:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 8, 4)))
	if v327 == int32(0) {
		goto L94
	} else {
		goto L99
	}
L99:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))))
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 102, 1))))
	v334 = v330 & (v331 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v334)
	goto L94
L100:
	;
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 1))))
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 102, 1))))
	v341 = v339 | v340
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 1))) = uint8(v341)
	goto L94
L101:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 36, 4)))
	v370 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 68, 4))))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 72, 4)))
	v374 = m.T0[v373].(func(*base.Module, int32, int64, int32) int32)(m, v369, v370, int32(1))
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L3
	} else {
		goto L111
	}
L102:
	;
	if v346 == int32(0) {
		goto L101
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	if v346 != 0 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))))
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 102, 1))))
	v354 = v352 | v353
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))) = uint8(v354)
	goto L101
L106:
	;
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))))
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 102, 1))))
	v360 = v356 & (v357 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))) = uint8(v360)
	goto L108
L107:
	;
	goto L108
L108:
	;
	v362 = F_strlen(m, v347)
	mBase = m.M
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 48, 4)))
	v367 = m.T0[v366].(func(*base.Module, int32, int32, int32, int32) int32)(m, v345, v347, v362, v364)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L3
	} else {
		goto L109
	}
L109:
	;
	if v367 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L110
	}
L110:
	;
	goto L101
L111:
	;
	if v374 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L112
	}
L112:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 4)))
	v377 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4))))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 72, 4)))
	v381 = m.T0[v380].(func(*base.Module, int32, int64, int32) int32)(m, v376, v377, int32(1))
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L3
	} else {
		goto L113
	}
L113:
	;
	if v381 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L114
	}
L114:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 44, 4)))
	v384 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 76, 4))))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 72, 4)))
	v388 = m.T0[v387].(func(*base.Module, int32, int64, int32) int32)(m, v383, v384, int32(1))
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L3
	} else {
		goto L115
	}
L115:
	;
	if v388 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L116
	}
L116:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 48, 4)))
	v391 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 72, 4)))
	v395 = m.T0[v394].(func(*base.Module, int32, int64, int32) int32)(m, v390, v391, int32(1))
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L3
	} else {
		goto L117
	}
L117:
	;
	if v395 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L118
	}
L118:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 52, 4)))
	v398 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 84, 4))))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 72, 4)))
	v402 = m.T0[v401].(func(*base.Module, int32, int64, int32) int32)(m, v397, v398, int32(1))
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L3
	} else {
		goto L119
	}
L119:
	;
	if v402 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L120
	}
L120:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 56, 4)))
	v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 88, 8)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 72, 4)))
	v409 = m.T0[v408].(func(*base.Module, int32, int64, int32) int32)(m, v404, v405, int32(1))
	mBase = m.M
	v410 = m.ExcPending
	if v410 != 0 {
		goto L3
	} else {
		goto L121
	}
L121:
	;
	if v409 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L122
	}
L122:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 60, 4)))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 72, 4)))
	v416 = m.T0[v415].(func(*base.Module, int32, int64, int32) int32)(m, v411, int64(0), int32(1))
	mBase = m.M
	v417 = m.ExcPending
	if v417 != 0 {
		goto L3
	} else {
		goto L123
	}
L123:
	;
	if v416 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L124
	}
L124:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 64, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 96, 4)))
	v420 = int32(1)
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 72, 4)))
	v426 = m.T0[v425].(func(*base.Module, int32, int64, int32) int32)(m, v418, base.I64_extend_i32_u(v419+v420), v420)
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L3
	} else {
		goto L125
	}
L125:
	;
	if v426 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L126
	}
L126:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 68, 4)))
	v429 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 100, 1))))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 72, 4)))
	v433 = m.T0[v432].(func(*base.Module, int32, int64, int32) int32)(m, v428, v429, int32(1))
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L3
	} else {
		goto L127
	}
L127:
	;
	if v433 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L128
	}
L128:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
	v436 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 101, 1))))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 72, 4)))
	v440 = m.T0[v439].(func(*base.Module, int32, int64, int32) int32)(m, v435, v436, int32(1))
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L3
	} else {
		goto L129
	}
L129:
	;
	if v440 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L130
	}
L130:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 76, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 8, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 104, 4)))
	if v444 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4)))
	v467 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 108, 1))))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 72, 4)))
	v471 = m.T0[v470].(func(*base.Module, int32, int64, int32) int32)(m, v466, v467, int32(1))
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L3
	} else {
		goto L141
	}
L132:
	;
	if v443 == int32(0) {
		goto L131
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	if v443 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 1))))
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 102, 1))))
	v451 = v449 | v450
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 1))) = uint8(v451)
	goto L131
L136:
	;
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 1))))
	v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 102, 1))))
	v457 = v453 & (v454 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 1))) = uint8(v457)
	goto L138
L137:
	;
	goto L138
L138:
	;
	v459 = F_strlen(m, v444)
	mBase = m.M
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4)))
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 48, 4)))
	v464 = m.T0[v463].(func(*base.Module, int32, int32, int32, int32) int32)(m, v442, v444, v459, v461)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L3
	} else {
		goto L139
	}
L139:
	;
	if v464 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L140
	}
L140:
	;
	goto L131
L141:
	;
	if v471 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L142
	}
L142:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 84, 4)))
	v474 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 109, 1))))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 72, 4)))
	v478 = m.T0[v477].(func(*base.Module, int32, int64, int32) int32)(m, v473, v474, int32(1))
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L3
	} else {
		goto L143
	}
L143:
	;
	if v478 != 0 {
		v492 = v73
		goto L27
	} else {
		goto L144
	}
L144:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v481 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v480)
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L3
	} else {
		goto L145
	}
L145:
	;
	if v481 == int32(0) {
		v59 = v59 + int32(1)
		goto L25
	} else {
		goto L146
	}
L146:
	;
	v492 = v73
	goto L27
L147:
	;
	v505 = v492
	goto L4
L148:
	;
	return int32(0)
L149:
	;
	{
		m.ExcTag = uint32(v524)
		m.ExcVals[0] = uint64(v525)
		m.ExcPending = 1
	}
	goto L148
}
func F__ZL26get_schema_sequence_recordP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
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
	var v87 int32
	_ = v87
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
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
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
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int64
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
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
	var v125 int64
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
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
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
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 424, 4)))
	if v13 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 288, 4)))
		base.MemoryCopy(m, v14, v15, v13)
	} else {
	}
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 548, 4)))
	if v19 == int32(2) {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 752, 4)))
		v23 = F__ZN19sequence_definition18value_type_handlerEv(m, v22)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 48, 4)))
			v33 = m.T0[v32].(func(*base.Module, int32, int32, int32, int32) int32)(m, v28, int32(8609852), int32(3), v11)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
				v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32) int32)(m, v36, v37, v38, v11)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 4)))
					v49 = m.T0[v48].(func(*base.Module, int32, int32, int32, int32) int32)(m, v44, v45, v46, v11)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 48, 4)))
						v57 = m.T0[v56].(func(*base.Module, int32, int32, int32, int32) int32)(m, v52, v53, v54, v11)
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							return int32(0)
						} else {
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 440, 4)))
							v64 = m.T0[v63].(func(*base.Module, int32, int32) int32)(m, v23, int32(0))
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return int32(0)
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 68, 4)))
								v71 = m.T0[v70].(func(*base.Module, int32, float64) int32)(m, v60, base.F64_convert_i32_u(v64<<(uint(int32(3))%32)))
								mBase = m.M
								v72 = m.ExcPending
								if v72 != 0 {
									return int32(0)
								} else {
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 20, 4)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 68, 4)))
									v78 = m.T0[v77].(func(*base.Module, int32, float64) int32)(m, v74, float64(2))
									mBase = m.M
									v79 = m.ExcPending
									if v79 != 0 {
										return int32(0)
									} else {
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4)))
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
										if v82 != 0 {
											v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
											v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 102, 1))))
											v87 = v83 & (v84 ^ int32(-1))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))) = uint8(v87)
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
											v90 = v89
										} else {
											v90 = v80
										}
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4)))
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
										v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 68, 4)))
										v95 = m.T0[v94].(func(*base.Module, int32, float64) int32)(m, v91, float64(0))
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											return int32(0)
										} else {
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 24, 4)))
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
											if v99 != 0 {
												v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
												v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 102, 1))))
												v104 = v100 & (v101 ^ int32(-1))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))) = uint8(v104)
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
												v107 = v106
											} else {
												v107 = v97
											}
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 28, 4)))
											v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 8)))
											v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 140, 1))))
											v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
											v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 72, 4)))
											v113 = m.T0[v112].(func(*base.Module, int32, int64, int32) int32)(m, v108, v109, v110)
											mBase = m.M
											v114 = m.ExcPending
											if v114 != 0 {
												return int32(0)
											} else {
												v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
												v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 32, 4)))
												v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8)))
												v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 140, 1))))
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 72, 4)))
												v121 = m.T0[v120].(func(*base.Module, int32, int64, int32) int32)(m, v116, v117, v118)
												mBase = m.M
												v122 = m.ExcPending
												if v122 != 0 {
													return int32(0)
												} else {
													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 36, 4)))
													v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 8)))
													v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 140, 1))))
													v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
													v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 72, 4)))
													v129 = m.T0[v128].(func(*base.Module, int32, int64, int32) int32)(m, v124, v125, v126)
													mBase = m.M
													v130 = m.ExcPending
													if v130 != 0 {
														return int32(0)
													} else {
														v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
														v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 40, 4)))
														v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 8)))
														v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
														v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 72, 4)))
														v137 = m.T0[v136].(func(*base.Module, int32, int64, int32) int32)(m, v132, v133, int32(0))
														mBase = m.M
														v138 = m.ExcPending
														if v138 != 0 {
															return int32(0)
														} else {
															v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
															v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 44, 4)))
															v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 128, 1))))
															v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
															v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 68, 4)))
															v145 = m.T0[v144].(func(*base.Module, int32, float64) int32)(m, v140, base.F64_convert_i32_u(v141))
															mBase = m.M
															v146 = m.ExcPending
															if v146 != 0 {
																return int32(0)
															} else {
																v147 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l2)
																mBase = m.M
																v148 = m.ExcPending
																if v148 != 0 {
																	return int32(0)
																} else {
																	v155 = v147
																	return v155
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
				}
			}
		}
	} else {
		v155 = int32(0)
		return v155
	}
}
func F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int64
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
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
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v117 int64
	_ = v117
	var v119 int64
	_ = v119
	var v122 int64
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v137 int64
	_ = v137
	var v139 int64
	_ = v139
	var v142 int64
	_ = v142
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v162 int64
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v177 int64
	_ = v177
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v190 int64
	_ = v190
	var v192 int32
	_ = v192
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v445 int32
	_ = v445
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v474 int32
	_ = v474
	var v493 int32
	_ = v493
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v18&int32(24576) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v18&int32(8192) != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v26 = int32(168)
	goto L3
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	v31 = base.AtomicRmwSub32(m, v28, int32(348), int32(1))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 27587524, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 27587520, 4)))
	v41 = base.I32_rem_u_s(base.I32_wrap_i64(v16)+base.I32_wrap_i64(int64(base.Ui64(v16)>>(uint(int64(32))%64)))*int32(1048577), v40)
	v42 = int32(2)
	v46 = base.I32_div_u_s(v41, int32(15))
	v51 = v32 + v41<<(uint(v42)%32) + v46<<(uint(v42)%32) + int32(4)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if l0 == v52 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	v25 = int32(176)
	goto L6
L5:
	;
	v25 = int32(184)
	goto L6
L6:
	;
	v26 = v25
	goto L3
L7:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = int32(0)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 1284, 4)))
	if v86 != 0 {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	v72 = v52
	v80 = v51
	goto L7
L9:
	;
	goto L10
L10:
	;
	v57 = v52
	goto L11
L11:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4)))
	if v65 != l0 {
		v57 = v65
		goto L11
	} else {
		goto L13
	}
L12:
	;
	v72 = v65
	v80 = v57 + int32(16)
	goto L7
L13:
	;
	goto L12
L14:
	;
	v88 = v85 + int32(1284)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 1296, 4)))
	v90 = l0 + v89
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	if v91 != 0 {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	goto L16
L16:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L52
	} else {
		goto L141
	}
L17:
	;
	if v97 != 0 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v89)), 0, 4))) = v93
	v97 = v93
	goto L17
L19:
	;
	goto L20
L20:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 1292, 4))) = v95
	v97 = v95
	goto L17
L21:
	;
	v99 = v97 + v89
	goto L23
L22:
	;
	v99 = v88
	goto L23
L23:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v100
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = int64(0)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v104 - int32(1)
	v109 = int32(0)
	v110 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
	if v110&int32(1024) == v109 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v129 = int32(0)
	v130 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
	if v130&int32(2048) == v129 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v115 = int32(27551624)
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551624, 0, 8)))
	v119 = v117 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551624, 0, 8))) = v119
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551632, 0, 8)))
	if v117 < v122 {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551632, 0, 8))) = v119
	goto L24
L27:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if v148 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v135 = int32(27551720)
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8)))
	v139 = v137 - int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551720, 0, 8))) = v139
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551736, 0, 8)))
	if v142 < v137 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551736, 0, 8))) = v139
	goto L27
L30:
	;
	m.G0 = v14 + int32(16)
	return
L31:
	;
	v154 = v148
	goto L32
L32:
	;
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 40, 8)))
	if v16 != v162 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v167 = l1
	v169 = v154
	v171 = int32(0)
	goto L38
L34:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
	if v164 != 0 {
		v154 = v164
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	goto L30
L38:
	;
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 40, 8)))
	v181 = v169
	goto L40
L39:
	;
	if v463&int32(1) == int32(0) {
		goto L30
	} else {
		goto L140
	}
L40:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 16, 4)))
	if v189 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 57, 1))))
	if v192&int32(1) != 0 {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 40, 8)))
	if v190 != v177 {
		v181 = v189
		goto L40
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	goto L41
L45:
	;
	goto L44
L46:
	;
	if v167&int32(1) == int32(0) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v459 = v167
	v463 = v171
	goto L48
L48:
	;
	if v189 != 0 {
		v167 = v459
		v169 = v189
		v171 = v463
		goto L38
	} else {
		goto L139
	}
L49:
	;
	v200 = F___pthread_mutex_lock(m, int32(27587712))
	mBase = m.M
	v202 = int32(1)
	goto L51
L50:
	;
	v202 = v171
	goto L51
L51:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	F__ZL29lock_rec_has_to_wait_in_queueRK11hash_cell_tPK9ib_lock_t(m, v14+int32(8), v205, v169)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	return
L53:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	if v208 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v459 = int32(1)
	v463 = v202
	goto L48
L55:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 132, 4))) = v210
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 132, 4)))
	if v212 == int32(0) {
		goto L54
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v396 != 0 {
		goto L129
	} else {
		goto L130
	}
L58:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27587496, 0, 1))))
	if v216 == int32(0) {
		goto L54
	} else {
		goto L59
	}
L59:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587780, 0, 4)))
	if v220 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v255 = F__Znwm(m, int32(20))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L52
	} else {
		goto L72
	}
L61:
	;
	v223 = int32(27587780)
	v243 = v223
	v247 = v223
	goto L60
L62:
	;
	goto L63
L63:
	;
	v227 = v220
	goto L64
L64:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 16, 4)))
	if base.Ui32(v210) < base.Ui32(v236) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v243 = v227
	v247 = v227 + int32(4)
	goto L60
L66:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	if v238 != 0 {
		v227 = v238
		goto L64
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	if base.Ui32(v210) <= base.Ui32(v236) {
		goto L54
	} else {
		goto L70
	}
L69:
	;
	v243 = v227
	v247 = v227
	goto L60
L70:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4)))
	if v240 != 0 {
		v227 = v240
		goto L64
	} else {
		goto L71
	}
L71:
	;
	goto L65
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 8, 4))) = v243
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 16, 4))) = v210
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4))) = v255
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587776, 0, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	if v264 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587776, 0, 4))) = v264
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	v268 = v267
	goto L75
L74:
	;
	v268 = v255
	goto L75
L75:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587780, 0, 4)))
	v274 = base.B2i32(v270 == v268)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 12, 1))) = uint8(v274)
	if v270 == v268 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v386 = int32(27587784)
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587784, 0, 4)))
	v389 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587784, 0, 4))) = v388 + v389
	base.AtomicStore32_8(m, int32(27587792), int32(0), v389)
	goto L54
L77:
	;
	goto L76
L78:
	;
	v277 = v268
	goto L79
L79:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 8, 4)))
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 12, 1))))
	if v282 != 0 {
		goto L77
	} else {
		goto L81
	}
L80:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
	if v342 != v277 {
		goto L112
	} else {
		goto L113
	}
L81:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	if v284 == v281 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	goto L80
L83:
	;
	if v270 != v283 {
		v277 = v283
		goto L79
	} else {
		goto L110
	}
L84:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4)))
	if v286 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	goto L86
L86:
	;
	if v284 == int32(0) {
		goto L82
	} else {
		goto L108
	}
L87:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
	if v296 == v277 {
		goto L91
	} else {
		goto L92
	}
L88:
	;
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 12, 1))))
	if v289 != 0 {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v290 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 12, 1))) = uint8(v290)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 1))) = uint8(base.B2i32(v270 == v283))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 12, 1))) = uint8(v290)
	goto L83
L90:
	;
	v315 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 12, 1))) = uint8(v315)
	v317 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 12, 1))) = uint8(v317)
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4))) = v320
	if v320 != 0 {
		goto L101
	} else {
		goto L102
	}
L91:
	;
	v313 = v281
	v314 = v283
	goto L90
L92:
	;
	goto L93
L93:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 4, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 4, 4))) = v299
	if v299 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 8, 4))) = v281
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 4)))
	v303 = v302
	goto L96
L95:
	;
	v303 = v283
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 8, 4))) = v303
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	if v305 == v281 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4))) = v281
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 4))) = v298
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 8, 4)))
	v313 = v298
	v314 = v311
	goto L90
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4))) = v298
	goto L97
L99:
	;
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4))) = v298
	goto L97
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 8, 4))) = v314
	goto L103
L102:
	;
	goto L103
L103:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 8, 4))) = v323
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4)))
	if v325 == v314 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 4, 4))) = v314
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 8, 4))) = v319
	goto L76
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = v319
	goto L104
L106:
	;
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 4, 4))) = v319
	goto L104
L108:
	;
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 12, 1))))
	if v333 != 0 {
		goto L82
	} else {
		goto L109
	}
L109:
	;
	v334 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 12, 1))) = uint8(v334)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 1))) = uint8(base.B2i32(v270 == v283))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 12, 1))) = uint8(v334)
	goto L83
L110:
	;
	goto L77
L111:
	;
	v360 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 12, 1))) = uint8(v360)
	v362 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 12, 1))) = uint8(v362)
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 4, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 4, 4))) = v365
	if v365 != 0 {
		goto L122
	} else {
		goto L123
	}
L112:
	;
	v358 = v281
	v359 = v283
	goto L111
L113:
	;
	goto L114
L114:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v344
	if v344 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 8, 4))) = v281
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 4)))
	v348 = v347
	goto L117
L116:
	;
	v348 = v283
	goto L117
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 8, 4))) = v348
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	if v350 == v281 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 4, 4))) = v281
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 4))) = v342
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 8, 4)))
	v358 = v342
	v359 = v356
	goto L111
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4))) = v342
	goto L118
L120:
	;
	goto L121
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 4, 4))) = v342
	goto L118
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 8, 4))) = v359
	goto L124
L123:
	;
	goto L124
L124:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 8, 4))) = v368
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4)))
	if v370 == v359 {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4))) = v359
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 8, 4))) = v364
	goto L77
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4))) = v364
	goto L125
L127:
	;
	goto L128
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 4, 4))) = v364
	goto L125
L129:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if v169 == v397 {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	goto L131
L131:
	;
	F__ZL10lock_grantP9ib_lock_t(m, v169)
	mBase = m.M
	v445 = m.ExcPending
	if v445 != 0 {
		goto L52
	} else {
		goto L138
	}
L132:
	;
	v415 = v397
	v425 = v51
	goto L134
L133:
	;
	v400 = v397
	goto L135
L134:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4))) = v426
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 16, 4))) = int32(0)
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 16, 4))) = v430
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 16, 4))) = v169
	goto L131
L135:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 16, 4)))
	if v410 != v169 {
		v400 = v410
		goto L135
	} else {
		goto L137
	}
L136:
	;
	v415 = v410
	v425 = v400 + int32(16)
	goto L134
L137:
	;
	goto L136
L138:
	;
	goto L54
L139:
	;
	goto L39
L140:
	;
	v474 = F___pthread_mutex_unlock(m, int32(27587712))
	mBase = m.M
	goto L30
L141:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL26maria_create_trn_for_mysqlP16st_maria_handler(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v121 int64
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int64
	_ = v170
	var v173 int32
	_ = v173
	var v183 int32
	_ = v183
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+v11<<(uint(int32(5))%32))), 7552, 4)))
	if v15 != 0 {
		v102 = v15
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v102
		v105 = v102 + int32(40)
		v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 40, 4)))
		if v106 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 12, 4))) = l0 + int32(8)
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
			v111 = v110
		} else {
			v111 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v105
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v111
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 40, 4))) = l0
		v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 104, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 104, 4))) = v115 + int32(1)
		if v115 != 0 {
			return int32(0)
		} else {
			v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 56, 8)))
			v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
			v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 9936, 4)))
			v141 = v127 + int32(20)
			v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
			v147 = v8 + v144<<(uint(int32(5))%32)
			v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+int32(0))), 7560, 4)))
			if v151 != 0 {
			} else {
				v153 = v147 + int32(7556)
				v154 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 1))) = uint8(v154)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4))) = v124
				v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = v157
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4))) = v153
				v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
				v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 40, 4)))
				v164 = v160 | base.B2i32(v161 == v154)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))) = uint8(v164)
				v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 9936, 4)))
				v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 44, 4)))
				if v167 == int32(-1) {
					v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10192, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 68, 8))) = v170
					v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 64, 4))) = v173
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 56, 8))) = int64(7235411361152596301)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 52, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 44, 8))) = int64(85899345921)
				} else {
				}
				if v124 == int32(27471048) {
				} else {
					v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10184, 4)))
					if v183 != 0 {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10184, 4))) = int32(0)
					}
				}
			}
			return int32(0)
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 9936, 4)))
		v19 = F_trnman_new_trn(m, v16+int32(184))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v19 == int32(0) {
				return int32(128)
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
				F_thd_set_ha_data(m, v8, v28, v19)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1906, 1))))
					if v31&int32(24) == int32(0) {
						v102 = v19
					} else {
						v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 9936, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10340, 4)))
						v44 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10340, 4))) = v43 | v44
						v48 = v42 + int32(4)
						v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10360, 1))))
						if v49 != v44 {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10340, 4))) = v43 | int32(8193)
						}
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
						v62 = v8 + v59<<(uint(int32(5))%32)
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(12))), 7560, 4)))
						if v66 != 0 {
						} else {
							v68 = v62 + int32(7568)
							v69 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 1))) = uint8(v69)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4))) = v39
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = v72
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v68
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 40, 4)))
							v79 = v75 | base.B2i32(v76 == v69)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))) = uint8(v79)
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 9936, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 44, 4)))
							if v82 == int32(-1) {
								v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10192, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 68, 8))) = v85
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 64, 4))) = v88
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 56, 8))) = int64(7235411361152596301)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 52, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 44, 8))) = int64(85899345921)
							} else {
							}
							if v39 == int32(27471048) {
							} else {
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10184, 4)))
								if v98 != 0 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10184, 4))) = int32(0)
								}
							}
						}
						v102 = v19
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v102
					v105 = v102 + int32(40)
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 40, 4)))
					if v106 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 12, 4))) = l0 + int32(8)
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
						v111 = v110
					} else {
						v111 = int32(0)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v105
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v111
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 40, 4))) = l0
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 104, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 104, 4))) = v115 + int32(1)
					if v115 != 0 {
						return int32(0)
					} else {
						v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 56, 8)))
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 9936, 4)))
						v141 = v127 + int32(20)
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
						v147 = v8 + v144<<(uint(int32(5))%32)
						v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+int32(0))), 7560, 4)))
						if v151 != 0 {
						} else {
							v153 = v147 + int32(7556)
							v154 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 1))) = uint8(v154)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4))) = v124
							v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = v157
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4))) = v153
							v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
							v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 40, 4)))
							v164 = v160 | base.B2i32(v161 == v154)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))) = uint8(v164)
							v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 9936, 4)))
							v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 44, 4)))
							if v167 == int32(-1) {
								v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10192, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 68, 8))) = v170
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 64, 4))) = v173
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 56, 8))) = int64(7235411361152596301)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 52, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 44, 8))) = int64(85899345921)
							} else {
							}
							if v124 == int32(27471048) {
							} else {
								v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10184, 4)))
								if v183 != 0 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10184, 4))) = int32(0)
								}
							}
						}
						return int32(0)
					}
				}
			}
		}
	}
}
func F__ZL26mysql_prepare_create_tableP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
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
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(312))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v17
	v36 = l2 - int32(-64)
	goto L4
L1:
	;
	m.G0 = v15 + int32(16)
	return v89
L2:
	;
	v83 = F__ZL35mysql_prepare_create_table_finalizeP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i(m, l0, l1, l2, l3, l4, l5, l6, l7)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L10
	} else {
		goto L18
	}
L3:
	;
	v89 = int32(1)
	goto L1
L4:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	if v38 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L5:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v74
	F_my_error(m, int32(1166), int32(0), v15)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L10
	} else {
		goto L17
	}
L6:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 96, 4)))
	if v41 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 68, 4))) = v42 & int32(-2)
	goto L9
L8:
	;
	goto L9
L9:
	;
	v46 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 64, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 8))) = v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 336, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32, int32, int32, int32) int32)(m, v48, v38, v15+int32(12), v15+int32(8))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v55 != 0 {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 332, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v59, l0, v60, v38, int32(0), v15+int32(12))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	if v66 != 0 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	v69 = v38 + int32(40)
	v70 = F__Z17check_column_nameRK11Lex_cstring(m, v69)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	if v70 == int32(0) {
		v36 = v37
		goto L4
	} else {
		goto L16
	}
L16:
	;
	goto L5
L17:
	;
	goto L3
L18:
	;
	v89 = base.B2i32(v83 != int32(0))
	goto L1
}
func F__ZL26upgrade_lock_if_not_existsP3THDRK14DDL_options_stP10TABLE_LISTm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v12 != int32(147) {
		if v12 != int32(1) {
			v67 = int32(0)
			m.G0 = v9 + int32(32)
			return v67
		} else {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
			if v18&int32(16) != 0 {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 772, 4)))
				v63 = F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m, l0+int32(296), v60, int32(9), base.F64_convert_i32_u(l3))
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					v67 = v63
					m.G0 = v9 + int32(32)
					return v67
				}
			} else {
				v24 = l2 + int32(28)
				v25 = int32(0)
				v29 = F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb(m, l0, l2+int32(20), v24, v25, l2+int32(628), v25)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					if v29 == int32(0) {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 772, 4)))
						v63 = F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m, l0+int32(296), v60, int32(9), base.F64_convert_i32_u(l3))
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							v67 = v63
							m.G0 = v9 + int32(32)
							return v67
						}
					} else {
						v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
						if v35&int32(2) != 0 {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 200, 4)))
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v41
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(0), int32(1050), v40, v9+int32(16))
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return int32(0)
							} else {
								v67 = int32(1)
								m.G0 = v9 + int32(32)
								return v67
							}
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v50
							F_my_error(m, int32(1050), int32(0), v9)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								v67 = int32(1)
								m.G0 = v9 + int32(32)
								return v67
							}
						}
					}
				}
			}
		}
	} else {
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		if v18&int32(16) != 0 {
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 772, 4)))
			v63 = F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m, l0+int32(296), v60, int32(9), base.F64_convert_i32_u(l3))
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				return int32(0)
			} else {
				v67 = v63
				m.G0 = v9 + int32(32)
				return v67
			}
		} else {
			v24 = l2 + int32(28)
			v25 = int32(0)
			v29 = F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb(m, l0, l2+int32(20), v24, v25, l2+int32(628), v25)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				if v29 == int32(0) {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 772, 4)))
					v63 = F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m, l0+int32(296), v60, int32(9), base.F64_convert_i32_u(l3))
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						v67 = v63
						m.G0 = v9 + int32(32)
						return v67
					}
				} else {
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
					if v35&int32(2) != 0 {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 200, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v41
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(0), int32(1050), v40, v9+int32(16))
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return int32(0)
						} else {
							v67 = int32(1)
							m.G0 = v9 + int32(32)
							return v67
						}
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v50
						F_my_error(m, int32(1050), int32(0), v9)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							v67 = int32(1)
							m.G0 = v9 + int32(32)
							return v67
						}
					}
				}
			}
		}
	}
}
func F__ZL26xid_cache_iterate_callbackPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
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
	var v23 int32
	_ = v23
	v4 = int32(0)
	v5 = base.AtomicRmwAdd32(m, l0, v4, int32(1))
	if v5&int32(1610612736) == v4 {
		v11 = int32(0)
		v12 = base.AtomicRmwSub32(m, l0, v11, int32(1))
		return v11
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32, int32) int32)(m, l0, v15)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v23 = base.AtomicRmwSub32(m, l0, int32(0), int32(1))
			return v17
		}
	}
}
