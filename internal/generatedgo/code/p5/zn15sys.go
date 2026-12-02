package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Sys_var_charptr13global_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	v4 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v10 == v4 {
		v28 = v4
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
		m.T0[v34].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v37 | int32(2048)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(27400680))), 0, 4))) = v28
			if v28 != 0 {
				v48 = v4
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
				v48 = base.B2i32(v45 != int32(0))
			}
			return v48
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412560, 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
		v19 = F_my_memdup(m, v10, v15+int32(1), int32(16))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v19 == int32(0) {
				v28 = v4
			} else {
				v26 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v15)), 0, 1))) = uint8(v26)
				v28 = v19
			}
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
			m.T0[v34].(func(*base.Module, int32))(m, l0)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v37 | int32(2048)
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(27400680))), 0, 4))) = v28
				if v28 != 0 {
					v48 = v4
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
					v48 = base.B2i32(v45 != int32(0))
				}
				return v48
			}
		}
	}
}
func F__ZN15Sys_var_charptr8do_checkEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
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
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = m.G0
		v20 = v18 - int32(224)
		m.G0 = v20
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v14
		v23 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4))) = v23
		v25 = int64(343597383760)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 8))) = v25
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 2))) = uint16(v23)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v20 + int32(144)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = v23
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 8))) = v25
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 2))) = uint16(v23)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v20 - int32(-64)
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 148, 4)))
		v47 = m.T0[v46].(func(*base.Module, int32, int32) int32)(m, v42, v20+int32(40))
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
			v101 = int32(m.ExcTag)
			v102 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v20
			v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 1))))
			if v105 == int32(1) {
				v108 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 1))) = uint8(v108)
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
				F_my_free(m, v110)
				mBase = m.M
				v112 = m.ExcPending
				if v112 != 0 {
					m.ExcPending = 0
					m.G0 = v20
					F__ZSt9terminatev(m)
					mBase = m.M
					v118 = m.ExcPending
					if v118 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))))
					if v119 == int32(1) {
						v122 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))) = uint8(v122)
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
						F_my_free(m, v124)
						mBase = m.M
						v126 = m.ExcPending
						if v126 != 0 {
							m.ExcPending = 0
							m.G0 = v20
							F__ZSt9terminatev(m)
							mBase = m.M
							v132 = m.ExcPending
							if v132 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v101)
								m.ExcVals[0] = uint64(v102)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v101)
							m.ExcVals[0] = uint64(v102)
							m.ExcPending = 1
						}
						return int32(0)
					}
				}
			} else {
				v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))))
				if v119 == int32(1) {
					v122 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))) = uint8(v122)
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
					F_my_free(m, v124)
					mBase = m.M
					v126 = m.ExcPending
					if v126 != 0 {
						m.ExcPending = 0
						m.G0 = v20
						F__ZSt9terminatev(m)
						mBase = m.M
						v132 = m.ExcPending
						if v132 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v101)
							m.ExcVals[0] = uint64(v102)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v101)
						m.ExcVals[0] = uint64(v102)
						m.ExcPending = 1
					}
					return int32(0)
				}
			}
		} else {
			if v47 == int32(0) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = int64(0)
				v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))))
				if v153 == int32(1) {
					v156 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))) = uint8(v156)
					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
					F_my_free(m, v158)
					mBase = m.M
					v160 = m.ExcPending
					if v160 != 0 {
						m.ExcPending = 0
						m.G0 = v20
						F__ZSt9terminatev(m)
						mBase = m.M
						v166 = m.ExcPending
						if v166 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v20 + int32(224)
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
						if base.Ui32(v172) <= base.Ui32(v171) {
							v186 = int32(0)
							m.G0 = v10 + int32(16)
							return v186
						} else {
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
							v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v171
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v175
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v174
							F_my_error(m, int32(1470), int32(0), v10)
							mBase = m.M
							v182 = m.ExcPending
							if v182 != 0 {
								return int32(0)
							} else {
								v186 = int32(1)
								m.G0 = v10 + int32(16)
								return v186
							}
						}
					}
				} else {
					m.G0 = v20 + int32(224)
					v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
					v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
					if base.Ui32(v172) <= base.Ui32(v171) {
						v186 = int32(0)
						m.G0 = v10 + int32(16)
						return v186
					} else {
						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
						v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v171
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v175
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v174
						F_my_error(m, int32(1470), int32(0), v10)
						mBase = m.M
						v182 = m.ExcPending
						if v182 != 0 {
							return int32(0)
						} else {
							v186 = int32(1)
							m.G0 = v10 + int32(16)
							return v186
						}
					}
				}
			} else {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
				v56 = v20 + int32(12)
				v57 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v57
				if v54 == v14 {
					v82 = v57
				} else {
					if v14 == int32(0) {
						v82 = v57
					} else {
						if v14 == int32(18519724) {
							v82 = v57
						} else {
							v65 = int32(16)
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v65)), 0, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v65)), 0, 4)))
							if v67 == v70 {
								v82 = v57
							} else {
								if v54 == int32(18519724) {
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4)))
									v75 = base.I32_rem_u_s(v53, v74)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v75
									if v75 == int32(0) {
										v82 = v57
									} else {
										v82 = int32(1)
									}
								} else {
									v82 = int32(1)
								}
							}
						}
					}
				}
				if v82 != 0 {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
					v90 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v20+int32(16), v85, v86, v87, v14, v20+int32(8))
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						v101 = int32(m.ExcTag)
						v102 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v20
						v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 1))))
						if v105 == int32(1) {
							v108 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 1))) = uint8(v108)
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
							F_my_free(m, v110)
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								m.ExcPending = 0
								m.G0 = v20
								F__ZSt9terminatev(m)
								mBase = m.M
								v118 = m.ExcPending
								if v118 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))))
								if v119 == int32(1) {
									v122 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))) = uint8(v122)
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
									F_my_free(m, v124)
									mBase = m.M
									v126 = m.ExcPending
									if v126 != 0 {
										m.ExcPending = 0
										m.G0 = v20
										F__ZSt9terminatev(m)
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v101)
											m.ExcVals[0] = uint64(v102)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v101)
										m.ExcVals[0] = uint64(v102)
										m.ExcPending = 1
									}
									return int32(0)
								}
							}
						} else {
							v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))))
							if v119 == int32(1) {
								v122 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))) = uint8(v122)
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
								F_my_free(m, v124)
								mBase = m.M
								v126 = m.ExcPending
								if v126 != 0 {
									m.ExcPending = 0
									m.G0 = v20
									F__ZSt9terminatev(m)
									mBase = m.M
									v132 = m.ExcPending
									if v132 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v101)
										m.ExcVals[0] = uint64(v102)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v101)
									m.ExcVals[0] = uint64(v102)
									m.ExcPending = 1
								}
								return int32(0)
							}
						}
					} else {
						v94 = v20 + int32(16)
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
						v98 = F_strmake_root(m, v95, v96, v97)
						mBase = m.M
						v99 = m.ExcPending
						if v99 != 0 {
							v101 = int32(m.ExcTag)
							v102 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v20
							v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 1))))
							if v105 == int32(1) {
								v108 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 1))) = uint8(v108)
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
								F_my_free(m, v110)
								mBase = m.M
								v112 = m.ExcPending
								if v112 != 0 {
									m.ExcPending = 0
									m.G0 = v20
									F__ZSt9terminatev(m)
									mBase = m.M
									v118 = m.ExcPending
									if v118 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))))
									if v119 == int32(1) {
										v122 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))) = uint8(v122)
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
										F_my_free(m, v124)
										mBase = m.M
										v126 = m.ExcPending
										if v126 != 0 {
											m.ExcPending = 0
											m.G0 = v20
											F__ZSt9terminatev(m)
											mBase = m.M
											v132 = m.ExcPending
											if v132 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v101)
												m.ExcVals[0] = uint64(v102)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v101)
											m.ExcVals[0] = uint64(v102)
											m.ExcPending = 1
										}
										return int32(0)
									}
								}
							} else {
								v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))))
								if v119 == int32(1) {
									v122 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))) = uint8(v122)
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
									F_my_free(m, v124)
									mBase = m.M
									v126 = m.ExcPending
									if v126 != 0 {
										m.ExcPending = 0
										m.G0 = v20
										F__ZSt9terminatev(m)
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v101)
											m.ExcVals[0] = uint64(v102)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v101)
										m.ExcVals[0] = uint64(v102)
										m.ExcPending = 1
									}
									return int32(0)
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v98
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v135
							v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 1))))
							if v137 != int32(1) {
								v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))))
								if v153 == int32(1) {
									v156 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))) = uint8(v156)
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
									F_my_free(m, v158)
									mBase = m.M
									v160 = m.ExcPending
									if v160 != 0 {
										m.ExcPending = 0
										m.G0 = v20
										F__ZSt9terminatev(m)
										mBase = m.M
										v166 = m.ExcPending
										if v166 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v20 + int32(224)
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
										v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
										if base.Ui32(v172) <= base.Ui32(v171) {
											v186 = int32(0)
											m.G0 = v10 + int32(16)
											return v186
										} else {
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v171
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v175
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v174
											F_my_error(m, int32(1470), int32(0), v10)
											mBase = m.M
											v182 = m.ExcPending
											if v182 != 0 {
												return int32(0)
											} else {
												v186 = int32(1)
												m.G0 = v10 + int32(16)
												return v186
											}
										}
									}
								} else {
									m.G0 = v20 + int32(224)
									v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
									v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
									if base.Ui32(v172) <= base.Ui32(v171) {
										v186 = int32(0)
										m.G0 = v10 + int32(16)
										return v186
									} else {
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v171
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v175
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v174
										F_my_error(m, int32(1470), int32(0), v10)
										mBase = m.M
										v182 = m.ExcPending
										if v182 != 0 {
											return int32(0)
										} else {
											v186 = int32(1)
											m.G0 = v10 + int32(16)
											return v186
										}
									}
								}
							} else {
								v140 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 1))) = uint8(v140)
								v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
								F_my_free(m, v142)
								mBase = m.M
								v144 = m.ExcPending
								if v144 != 0 {
									m.ExcPending = 0
									m.G0 = v20
									F__ZSt9terminatev(m)
									mBase = m.M
									v150 = m.ExcPending
									if v150 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))))
									if v153 == int32(1) {
										v156 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))) = uint8(v156)
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
										F_my_free(m, v158)
										mBase = m.M
										v160 = m.ExcPending
										if v160 != 0 {
											m.ExcPending = 0
											m.G0 = v20
											F__ZSt9terminatev(m)
											mBase = m.M
											v166 = m.ExcPending
											if v166 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v20 + int32(224)
											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
											if base.Ui32(v172) <= base.Ui32(v171) {
												v186 = int32(0)
												m.G0 = v10 + int32(16)
												return v186
											} else {
												v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
												v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v171
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v175
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v174
												F_my_error(m, int32(1470), int32(0), v10)
												mBase = m.M
												v182 = m.ExcPending
												if v182 != 0 {
													return int32(0)
												} else {
													v186 = int32(1)
													m.G0 = v10 + int32(16)
													return v186
												}
											}
										}
									} else {
										m.G0 = v20 + int32(224)
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
										v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
										if base.Ui32(v172) <= base.Ui32(v171) {
											v186 = int32(0)
											m.G0 = v10 + int32(16)
											return v186
										} else {
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v171
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v175
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v174
											F_my_error(m, int32(1470), int32(0), v10)
											mBase = m.M
											v182 = m.ExcPending
											if v182 != 0 {
												return int32(0)
											} else {
												v186 = int32(1)
												m.G0 = v10 + int32(16)
												return v186
											}
										}
									}
								}
							}
						}
					}
				} else {
					v94 = v47
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
					v98 = F_strmake_root(m, v95, v96, v97)
					mBase = m.M
					v99 = m.ExcPending
					if v99 != 0 {
						v101 = int32(m.ExcTag)
						v102 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v20
						v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 1))))
						if v105 == int32(1) {
							v108 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 1))) = uint8(v108)
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
							F_my_free(m, v110)
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								m.ExcPending = 0
								m.G0 = v20
								F__ZSt9terminatev(m)
								mBase = m.M
								v118 = m.ExcPending
								if v118 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))))
								if v119 == int32(1) {
									v122 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))) = uint8(v122)
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
									F_my_free(m, v124)
									mBase = m.M
									v126 = m.ExcPending
									if v126 != 0 {
										m.ExcPending = 0
										m.G0 = v20
										F__ZSt9terminatev(m)
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v101)
											m.ExcVals[0] = uint64(v102)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v101)
										m.ExcVals[0] = uint64(v102)
										m.ExcPending = 1
									}
									return int32(0)
								}
							}
						} else {
							v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))))
							if v119 == int32(1) {
								v122 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))) = uint8(v122)
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
								F_my_free(m, v124)
								mBase = m.M
								v126 = m.ExcPending
								if v126 != 0 {
									m.ExcPending = 0
									m.G0 = v20
									F__ZSt9terminatev(m)
									mBase = m.M
									v132 = m.ExcPending
									if v132 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v101)
										m.ExcVals[0] = uint64(v102)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v101)
									m.ExcVals[0] = uint64(v102)
									m.ExcPending = 1
								}
								return int32(0)
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v98
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v135
						v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 1))))
						if v137 != int32(1) {
							v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))))
							if v153 == int32(1) {
								v156 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))) = uint8(v156)
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
								F_my_free(m, v158)
								mBase = m.M
								v160 = m.ExcPending
								if v160 != 0 {
									m.ExcPending = 0
									m.G0 = v20
									F__ZSt9terminatev(m)
									mBase = m.M
									v166 = m.ExcPending
									if v166 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v20 + int32(224)
									v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
									v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
									if base.Ui32(v172) <= base.Ui32(v171) {
										v186 = int32(0)
										m.G0 = v10 + int32(16)
										return v186
									} else {
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v171
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v175
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v174
										F_my_error(m, int32(1470), int32(0), v10)
										mBase = m.M
										v182 = m.ExcPending
										if v182 != 0 {
											return int32(0)
										} else {
											v186 = int32(1)
											m.G0 = v10 + int32(16)
											return v186
										}
									}
								}
							} else {
								m.G0 = v20 + int32(224)
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
								v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
								if base.Ui32(v172) <= base.Ui32(v171) {
									v186 = int32(0)
									m.G0 = v10 + int32(16)
									return v186
								} else {
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v171
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v175
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v174
									F_my_error(m, int32(1470), int32(0), v10)
									mBase = m.M
									v182 = m.ExcPending
									if v182 != 0 {
										return int32(0)
									} else {
										v186 = int32(1)
										m.G0 = v10 + int32(16)
										return v186
									}
								}
							}
						} else {
							v140 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 1))) = uint8(v140)
							v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
							F_my_free(m, v142)
							mBase = m.M
							v144 = m.ExcPending
							if v144 != 0 {
								m.ExcPending = 0
								m.G0 = v20
								F__ZSt9terminatev(m)
								mBase = m.M
								v150 = m.ExcPending
								if v150 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))))
								if v153 == int32(1) {
									v156 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 1))) = uint8(v156)
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
									F_my_free(m, v158)
									mBase = m.M
									v160 = m.ExcPending
									if v160 != 0 {
										m.ExcPending = 0
										m.G0 = v20
										F__ZSt9terminatev(m)
										mBase = m.M
										v166 = m.ExcPending
										if v166 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v20 + int32(224)
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
										v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
										if base.Ui32(v172) <= base.Ui32(v171) {
											v186 = int32(0)
											m.G0 = v10 + int32(16)
											return v186
										} else {
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v171
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v175
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v174
											F_my_error(m, int32(1470), int32(0), v10)
											mBase = m.M
											v182 = m.ExcPending
											if v182 != 0 {
												return int32(0)
											} else {
												v186 = int32(1)
												m.G0 = v10 + int32(16)
												return v186
											}
										}
									}
								} else {
									m.G0 = v20 + int32(224)
									v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
									v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
									if base.Ui32(v172) <= base.Ui32(v171) {
										v186 = int32(0)
										m.G0 = v10 + int32(16)
										return v186
									} else {
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v171
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v175
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v174
										F_my_error(m, int32(1470), int32(0), v10)
										mBase = m.M
										v182 = m.ExcPending
										if v182 != 0 {
											return int32(0)
										} else {
											v186 = int32(1)
											m.G0 = v10 + int32(16)
											return v186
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
