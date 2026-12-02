package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN27Item_func_assoc_array_first18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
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
	v5 = base.AtomicLoad32_8u(m, int32(27748340), int32(0))
	if v5&int32(1) != 0 {
		v18 = int32(18761304)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v18
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18761304, 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4)))
		v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, v18, l0)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			return v24
		}
	} else {
		v9 = F___cxa_guard_acquire(m, int32(27748340))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				v18 = int32(18761304)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v18
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18761304, 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4)))
				v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, v18, l0)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					return v24
				}
			} else {
				F___cxa_guard_release(m, int32(27748340))
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					v18 = int32(18761304)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v18
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18761304, 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4)))
					v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, v18, l0)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						return v24
					}
				}
			}
		}
	}
}
func F__ZN27Item_func_assoc_array_prior18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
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
	v5 = base.AtomicLoad32_8u(m, int32(27748336), int32(0))
	if v5&int32(1) != 0 {
		v18 = int32(18761144)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v18
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18761144, 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4)))
		v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, v18, l0)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			return v24
		}
	} else {
		v9 = F___cxa_guard_acquire(m, int32(27748336))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				v18 = int32(18761144)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v18
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18761144, 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4)))
				v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, v18, l0)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					return v24
				}
			} else {
				F___cxa_guard_release(m, int32(27748336))
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					v18 = int32(18761144)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v18
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18761144, 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4)))
					v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, v18, l0)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						return v24
					}
				}
			}
		}
	}
}
func F__ZN27Item_func_geometry_from_wkb7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18, v18__h uint64
	_, _ = v18, v18__h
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
	var v29 int32
	_ = v29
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
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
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
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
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
	var v176 int32
	_ = v176
	var v187 int32
	_ = v187
	var v188 int64
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(48)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = int32(18519724)
	v18, v18__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v14, int32(28), v18, v18__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 2))) = uint16(v3)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 92, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v24)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		v187 = int32(m.ExcTag)
		v188 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v14
		v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
		if v191 == int32(1) {
			v194 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v194)
			v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
			F_my_free(m, v196)
			mBase = m.M
			v198 = m.ExcPending
			if v198 != 0 {
				m.ExcPending = 0
				m.G0 = v14
				F__ZSt9terminatev(m)
				mBase = m.M
				v206 = m.ExcPending
				if v206 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v187)
					m.ExcVals[0] = uint64(v188)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v187)
				m.ExcVals[0] = uint64(v188)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4)))
		v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v27)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			v187 = int32(m.ExcTag)
			v188 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v14
			v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
			if v191 == int32(1) {
				v194 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v194)
				v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
				F_my_free(m, v196)
				mBase = m.M
				v198 = m.ExcPending
				if v198 != 0 {
					m.ExcPending = 0
					m.G0 = v14
					F__ZSt9terminatev(m)
					mBase = m.M
					v206 = m.ExcPending
					if v206 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v187)
						m.ExcVals[0] = uint64(v188)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v187)
					m.ExcVals[0] = uint64(v188)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 148, 4)))
			if v31 == int32(255) {
				v39 = m.T0[v36].(func(*base.Module, int32, int32) int32)(m, v34, l1)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					v187 = int32(m.ExcTag)
					v188 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v14
					v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
					if v191 == int32(1) {
						v194 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v194)
						v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
						F_my_free(m, v196)
						mBase = m.M
						v198 = m.ExcPending
						if v198 != 0 {
							m.ExcPending = 0
							m.G0 = v14
							F__ZSt9terminatev(m)
							mBase = m.M
							v206 = m.ExcPending
							if v206 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v187)
								m.ExcVals[0] = uint64(v188)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v187)
							m.ExcVals[0] = uint64(v188)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
					v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 74, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v43)
					if v43 != 0 {
						v217 = v39
						v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
						if v225 == int32(1) {
							v228 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
							v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
							F_my_free(m, v230)
							mBase = m.M
							v232 = m.ExcPending
							if v232 != 0 {
								m.ExcPending = 0
								m.G0 = v14
								F__ZSt9terminatev(m)
								mBase = m.M
								v238 = m.ExcPending
								if v238 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v14 + int32(48)
								return v217
							}
						} else {
							m.G0 = v14 + int32(48)
							return v217
						}
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
						if v45 != int32(2) {
							v217 = v39
							v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
							if v225 == int32(1) {
								v228 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
								v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
								F_my_free(m, v230)
								mBase = m.M
								v232 = m.ExcPending
								if v232 != 0 {
									m.ExcPending = 0
									m.G0 = v14
									F__ZSt9terminatev(m)
									mBase = m.M
									v238 = m.ExcPending
									if v238 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v14 + int32(48)
									return v217
								}
							} else {
								m.G0 = v14 + int32(48)
								return v217
							}
						} else {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 132, 4)))
							v51 = m.T0[v50].(func(*base.Module, int32) int64)(m, v48)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								v187 = int32(m.ExcTag)
								v188 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v14
								v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
								if v191 == int32(1) {
									v194 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v194)
									v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
									F_my_free(m, v196)
									mBase = m.M
									v198 = m.ExcPending
									if v198 != 0 {
										m.ExcPending = 0
										m.G0 = v14
										F__ZSt9terminatev(m)
										mBase = m.M
										v206 = m.ExcPending
										if v206 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v187)
											m.ExcVals[0] = uint64(v188)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v187)
										m.ExcVals[0] = uint64(v188)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v53
								v55 = int32(4)
								v56 = l1 + v55
								v59 = F__ZN13Binary_string4copyERKS_(m, v56, v39+v55)
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									v187 = int32(m.ExcTag)
									v188 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v14
									v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
									if v191 == int32(1) {
										v194 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v194)
										v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
										F_my_free(m, v196)
										mBase = m.M
										v198 = m.ExcPending
										if v198 != 0 {
											m.ExcPending = 0
											m.G0 = v14
											F__ZSt9terminatev(m)
											mBase = m.M
											v206 = m.ExcPending
											if v206 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v187)
												m.ExcVals[0] = uint64(v188)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v187)
											m.ExcVals[0] = uint64(v188)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									if v59 != 0 {
										v217 = int32(0)
									} else {
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = uint32(v51)
										v217 = l1
									}
									v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
									if v225 == int32(1) {
										v228 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
										v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
										F_my_free(m, v230)
										mBase = m.M
										v232 = m.ExcPending
										if v232 != 0 {
											m.ExcPending = 0
											m.G0 = v14
											F__ZSt9terminatev(m)
											mBase = m.M
											v238 = m.ExcPending
											if v238 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v14 + int32(48)
											return v217
										}
									} else {
										m.G0 = v14 + int32(48)
										return v217
									}
								}
							}
						}
					}
				}
			} else {
				v66 = m.T0[v36].(func(*base.Module, int32, int32) int32)(m, v34, v14+int32(24))
				mBase = m.M
				v67 = m.ExcPending
				if v67 != 0 {
					v187 = int32(m.ExcTag)
					v188 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v14
					v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
					if v191 == int32(1) {
						v194 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v194)
						v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
						F_my_free(m, v196)
						mBase = m.M
						v198 = m.ExcPending
						if v198 != 0 {
							m.ExcPending = 0
							m.G0 = v14
							F__ZSt9terminatev(m)
							mBase = m.M
							v206 = m.ExcPending
							if v206 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v187)
								m.ExcVals[0] = uint64(v188)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v187)
							m.ExcVals[0] = uint64(v188)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
					if v69 == int32(2) {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 132, 4)))
						v76 = m.T0[v75].(func(*base.Module, int32) int64)(m, v73)
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							v187 = int32(m.ExcTag)
							v188 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
							if v191 == int32(1) {
								v194 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v194)
								v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
								F_my_free(m, v196)
								mBase = m.M
								v198 = m.ExcPending
								if v198 != 0 {
									m.ExcPending = 0
									m.G0 = v14
									F__ZSt9terminatev(m)
									mBase = m.M
									v206 = m.ExcPending
									if v206 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v187)
										m.ExcVals[0] = uint64(v188)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v187)
									m.ExcVals[0] = uint64(v188)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v80 = base.I32_wrap_i64(v76)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519724)
							v85 = int32(4)
							v89 = F__ZN13Binary_string7reserveEmm(m, l1+v85, v85, int32(512))
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								v187 = int32(m.ExcTag)
								v188 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v14
								v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
								if v191 == int32(1) {
									v194 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v194)
									v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
									F_my_free(m, v196)
									mBase = m.M
									v198 = m.ExcPending
									if v198 != 0 {
										m.ExcPending = 0
										m.G0 = v14
										F__ZSt9terminatev(m)
										mBase = m.M
										v206 = m.ExcPending
										if v206 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v187)
											m.ExcVals[0] = uint64(v188)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v187)
										m.ExcVals[0] = uint64(v188)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								if v89 != 0 {
									v91 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v91)
									v217 = int32(0)
									v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
									if v225 == int32(1) {
										v228 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
										v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
										F_my_free(m, v230)
										mBase = m.M
										v232 = m.ExcPending
										if v232 != 0 {
											m.ExcPending = 0
											m.G0 = v14
											F__ZSt9terminatev(m)
											mBase = m.M
											v238 = m.ExcPending
											if v238 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v14 + int32(48)
											return v217
										}
									} else {
										m.G0 = v14 + int32(48)
										return v217
									}
								} else {
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v94)), 0, 4))) = v80
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v97 + int32(4)
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
									v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 74, 1))))
									if v103 != 0 {
										v208 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v208)
										v217 = int32(0)
										v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
										if v225 == int32(1) {
											v228 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
											v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
											F_my_free(m, v230)
											mBase = m.M
											v232 = m.ExcPending
											if v232 != 0 {
												m.ExcPending = 0
												m.G0 = v14
												F__ZSt9terminatev(m)
												mBase = m.M
												v238 = m.ExcPending
												if v238 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v14 + int32(48)
												return v217
											}
										} else {
											m.G0 = v14 + int32(48)
											return v217
										}
									} else {
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4)))
										if base.Ui32(v107) < base.Ui32(int32(5)) {
											v176 = v3
											v211 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v176 == v211))
											if v176 != 0 {
												v215 = l1
											} else {
												v215 = v211
											}
											v217 = v215
											v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
											if v225 == int32(1) {
												v228 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
												v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
												F_my_free(m, v230)
												mBase = m.M
												v232 = m.ExcPending
												if v232 != 0 {
													m.ExcPending = 0
													m.G0 = v14
													F__ZSt9terminatev(m)
													mBase = m.M
													v238 = m.ExcPending
													if v238 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v14 + int32(48)
													return v217
												}
											} else {
												m.G0 = v14 + int32(48)
												return v217
											}
										} else {
											v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
											if base.Ui32(int32(1)) < base.Ui32(v110) {
												v176 = v3
												v211 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v176 == v211))
												if v176 != 0 {
													v215 = l1
												} else {
													v215 = v211
												}
												v217 = v215
												v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
												if v225 == int32(1) {
													v228 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
													v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
													F_my_free(m, v230)
													mBase = m.M
													v232 = m.ExcPending
													if v232 != 0 {
														m.ExcPending = 0
														m.G0 = v14
														F__ZSt9terminatev(m)
														mBase = m.M
														v238 = m.ExcPending
														if v238 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														m.G0 = v14 + int32(48)
														return v217
													}
												} else {
													m.G0 = v14 + int32(48)
													return v217
												}
											} else {
												if v110 != 0 {
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 4)))
													v126 = v113
												} else {
													v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 4)))
													v120 = int32(8)
													v126 = int32(base.Ui32((v114^base.I32_rotr(v114, int32(16)))&int32(-16711936))>>(uint(v120)%32)) ^ base.I32_rotr(v114, v120)
												}
												if base.Ui32(v126-int32(8)) < base.Ui32(int32(-7)) {
													v176 = v3
													v211 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v176 == v211))
													if v176 != 0 {
														v215 = l1
													} else {
														v215 = v211
													}
													v217 = v215
													v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
													if v225 == int32(1) {
														v228 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
														v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
														F_my_free(m, v230)
														mBase = m.M
														v232 = m.ExcPending
														if v232 != 0 {
															m.ExcPending = 0
															m.G0 = v14
															F__ZSt9terminatev(m)
															mBase = m.M
															v238 = m.ExcPending
															if v238 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															m.G0 = v14 + int32(48)
															return v217
														}
													} else {
														m.G0 = v14 + int32(48)
														return v217
													}
												} else {
													v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126<<(uint(int32(2))%32))), 18559024, 4)))
													if v133 == int32(0) {
														v176 = v3
														v211 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v176 == v211))
														if v176 != 0 {
															v215 = l1
														} else {
															v215 = v211
														}
														v217 = v215
														v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
														if v225 == int32(1) {
															v228 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
															v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
															F_my_free(m, v230)
															mBase = m.M
															v232 = m.ExcPending
															if v232 != 0 {
																m.ExcPending = 0
																m.G0 = v14
																F__ZSt9terminatev(m)
																mBase = m.M
																v238 = m.ExcPending
																if v238 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																m.G0 = v14 + int32(48)
																return v217
															}
														} else {
															m.G0 = v14 + int32(48)
															return v217
														}
													} else {
														v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 20, 4)))
														v137 = m.T0[v136].(func(*base.Module, int32) int32)(m, v14+int32(12))
														mBase = m.M
														v138 = m.ExcPending
														if v138 != 0 {
															v187 = int32(m.ExcTag)
															v188 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v14
															v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
															if v191 == int32(1) {
																v194 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v194)
																v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
																F_my_free(m, v196)
																mBase = m.M
																v198 = m.ExcPending
																if v198 != 0 {
																	m.ExcPending = 0
																	m.G0 = v14
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v206 = m.ExcPending
																	if v206 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	{
																		m.ExcTag = uint32(v187)
																		m.ExcVals[0] = uint64(v188)
																		m.ExcPending = 1
																	}
																	return int32(0)
																}
															} else {
																{
																	m.ExcTag = uint32(v187)
																	m.ExcVals[0] = uint64(v188)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															if v137 == int32(0) {
																v176 = v3
																v211 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v176 == v211))
																if v176 != 0 {
																	v215 = l1
																} else {
																	v215 = v211
																}
																v217 = v215
																v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
																if v225 == int32(1) {
																	v228 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
																	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
																	F_my_free(m, v230)
																	mBase = m.M
																	v232 = m.ExcPending
																	if v232 != 0 {
																		m.ExcPending = 0
																		m.G0 = v14
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v238 = m.ExcPending
																		if v238 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		m.G0 = v14 + int32(48)
																		return v217
																	}
																} else {
																	m.G0 = v14 + int32(48)
																	return v217
																}
															} else {
																v145 = F__ZN13Binary_string7reserveEmm(m, l1+int32(4), int32(5), int32(512))
																mBase = m.M
																v146 = m.ExcPending
																if v146 != 0 {
																	v187 = int32(m.ExcTag)
																	v188 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v14
																	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
																	if v191 == int32(1) {
																		v194 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v194)
																		v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
																		F_my_free(m, v196)
																		mBase = m.M
																		v198 = m.ExcPending
																		if v198 != 0 {
																			m.ExcPending = 0
																			m.G0 = v14
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v206 = m.ExcPending
																			if v206 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			{
																				m.ExcTag = uint32(v187)
																				m.ExcVals[0] = uint64(v188)
																				m.ExcPending = 1
																			}
																			return int32(0)
																		}
																	} else {
																		{
																			m.ExcTag = uint32(v187)
																			m.ExcVals[0] = uint64(v188)
																			m.ExcPending = 1
																		}
																		return int32(0)
																	}
																} else {
																	if v145 != 0 {
																		v176 = v3
																		v211 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v176 == v211))
																		if v176 != 0 {
																			v215 = l1
																		} else {
																			v215 = v211
																		}
																		v217 = v215
																		v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
																		if v225 == int32(1) {
																			v228 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
																			v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
																			F_my_free(m, v230)
																			mBase = m.M
																			v232 = m.ExcPending
																			if v232 != 0 {
																				m.ExcPending = 0
																				m.G0 = v14
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v238 = m.ExcPending
																				if v238 != 0 {
																					return int32(0)
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				m.G0 = v14 + int32(48)
																				return v217
																			}
																		} else {
																			m.G0 = v14 + int32(48)
																			return v217
																		}
																	} else {
																		v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																		v148 = int32(1)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v147 + v148
																		v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v151)), 0, 1))) = uint8(v148)
																		v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																		v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v156)), 0, 4))) = v126
																		v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v159 + int32(4)
																		v164 = int32(5)
																		v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
																		v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 20, 4)))
																		v170 = m.T0[v169].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v137, v106+v164, v107-v164, v110, l1)
																		mBase = m.M
																		v171 = m.ExcPending
																		if v171 != 0 {
																			v187 = int32(m.ExcTag)
																			v188 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v14
																			v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
																			if v191 == int32(1) {
																				v194 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v194)
																				v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
																				F_my_free(m, v196)
																				mBase = m.M
																				v198 = m.ExcPending
																				if v198 != 0 {
																					m.ExcPending = 0
																					m.G0 = v14
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v206 = m.ExcPending
																					if v206 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					{
																						m.ExcTag = uint32(v187)
																						m.ExcVals[0] = uint64(v188)
																						m.ExcPending = 1
																					}
																					return int32(0)
																				}
																			} else {
																				{
																					m.ExcTag = uint32(v187)
																					m.ExcVals[0] = uint64(v188)
																					m.ExcPending = 1
																				}
																				return int32(0)
																			}
																		} else {
																			if v170 != 0 {
																				v172 = v137
																			} else {
																				v172 = int32(0)
																			}
																			v176 = v172
																			v211 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v176 == v211))
																			if v176 != 0 {
																				v215 = l1
																			} else {
																				v215 = v211
																			}
																			v217 = v215
																			v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
																			if v225 == int32(1) {
																				v228 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
																				v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
																				F_my_free(m, v230)
																				mBase = m.M
																				v232 = m.ExcPending
																				if v232 != 0 {
																					m.ExcPending = 0
																					m.G0 = v14
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v238 = m.ExcPending
																					if v238 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					m.G0 = v14 + int32(48)
																					return v217
																				}
																			} else {
																				m.G0 = v14 + int32(48)
																				return v217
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
						v80 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519724)
						v85 = int32(4)
						v89 = F__ZN13Binary_string7reserveEmm(m, l1+v85, v85, int32(512))
						mBase = m.M
						v90 = m.ExcPending
						if v90 != 0 {
							v187 = int32(m.ExcTag)
							v188 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
							if v191 == int32(1) {
								v194 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v194)
								v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
								F_my_free(m, v196)
								mBase = m.M
								v198 = m.ExcPending
								if v198 != 0 {
									m.ExcPending = 0
									m.G0 = v14
									F__ZSt9terminatev(m)
									mBase = m.M
									v206 = m.ExcPending
									if v206 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v187)
										m.ExcVals[0] = uint64(v188)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v187)
									m.ExcVals[0] = uint64(v188)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							if v89 != 0 {
								v91 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v91)
								v217 = int32(0)
								v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
								if v225 == int32(1) {
									v228 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
									v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
									F_my_free(m, v230)
									mBase = m.M
									v232 = m.ExcPending
									if v232 != 0 {
										m.ExcPending = 0
										m.G0 = v14
										F__ZSt9terminatev(m)
										mBase = m.M
										v238 = m.ExcPending
										if v238 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v14 + int32(48)
										return v217
									}
								} else {
									m.G0 = v14 + int32(48)
									return v217
								}
							} else {
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v94)), 0, 4))) = v80
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v97 + int32(4)
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
								v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 74, 1))))
								if v103 != 0 {
									v208 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v208)
									v217 = int32(0)
									v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
									if v225 == int32(1) {
										v228 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
										v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
										F_my_free(m, v230)
										mBase = m.M
										v232 = m.ExcPending
										if v232 != 0 {
											m.ExcPending = 0
											m.G0 = v14
											F__ZSt9terminatev(m)
											mBase = m.M
											v238 = m.ExcPending
											if v238 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v14 + int32(48)
											return v217
										}
									} else {
										m.G0 = v14 + int32(48)
										return v217
									}
								} else {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4)))
									if base.Ui32(v107) < base.Ui32(int32(5)) {
										v176 = v3
										v211 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v176 == v211))
										if v176 != 0 {
											v215 = l1
										} else {
											v215 = v211
										}
										v217 = v215
										v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
										if v225 == int32(1) {
											v228 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
											v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
											F_my_free(m, v230)
											mBase = m.M
											v232 = m.ExcPending
											if v232 != 0 {
												m.ExcPending = 0
												m.G0 = v14
												F__ZSt9terminatev(m)
												mBase = m.M
												v238 = m.ExcPending
												if v238 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v14 + int32(48)
												return v217
											}
										} else {
											m.G0 = v14 + int32(48)
											return v217
										}
									} else {
										v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
										if base.Ui32(int32(1)) < base.Ui32(v110) {
											v176 = v3
											v211 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v176 == v211))
											if v176 != 0 {
												v215 = l1
											} else {
												v215 = v211
											}
											v217 = v215
											v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
											if v225 == int32(1) {
												v228 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
												v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
												F_my_free(m, v230)
												mBase = m.M
												v232 = m.ExcPending
												if v232 != 0 {
													m.ExcPending = 0
													m.G0 = v14
													F__ZSt9terminatev(m)
													mBase = m.M
													v238 = m.ExcPending
													if v238 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v14 + int32(48)
													return v217
												}
											} else {
												m.G0 = v14 + int32(48)
												return v217
											}
										} else {
											if v110 != 0 {
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 4)))
												v126 = v113
											} else {
												v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 4)))
												v120 = int32(8)
												v126 = int32(base.Ui32((v114^base.I32_rotr(v114, int32(16)))&int32(-16711936))>>(uint(v120)%32)) ^ base.I32_rotr(v114, v120)
											}
											if base.Ui32(v126-int32(8)) < base.Ui32(int32(-7)) {
												v176 = v3
												v211 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v176 == v211))
												if v176 != 0 {
													v215 = l1
												} else {
													v215 = v211
												}
												v217 = v215
												v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
												if v225 == int32(1) {
													v228 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
													v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
													F_my_free(m, v230)
													mBase = m.M
													v232 = m.ExcPending
													if v232 != 0 {
														m.ExcPending = 0
														m.G0 = v14
														F__ZSt9terminatev(m)
														mBase = m.M
														v238 = m.ExcPending
														if v238 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														m.G0 = v14 + int32(48)
														return v217
													}
												} else {
													m.G0 = v14 + int32(48)
													return v217
												}
											} else {
												v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126<<(uint(int32(2))%32))), 18559024, 4)))
												if v133 == int32(0) {
													v176 = v3
													v211 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v176 == v211))
													if v176 != 0 {
														v215 = l1
													} else {
														v215 = v211
													}
													v217 = v215
													v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
													if v225 == int32(1) {
														v228 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
														v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
														F_my_free(m, v230)
														mBase = m.M
														v232 = m.ExcPending
														if v232 != 0 {
															m.ExcPending = 0
															m.G0 = v14
															F__ZSt9terminatev(m)
															mBase = m.M
															v238 = m.ExcPending
															if v238 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															m.G0 = v14 + int32(48)
															return v217
														}
													} else {
														m.G0 = v14 + int32(48)
														return v217
													}
												} else {
													v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 20, 4)))
													v137 = m.T0[v136].(func(*base.Module, int32) int32)(m, v14+int32(12))
													mBase = m.M
													v138 = m.ExcPending
													if v138 != 0 {
														v187 = int32(m.ExcTag)
														v188 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v14
														v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
														if v191 == int32(1) {
															v194 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v194)
															v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
															F_my_free(m, v196)
															mBase = m.M
															v198 = m.ExcPending
															if v198 != 0 {
																m.ExcPending = 0
																m.G0 = v14
																F__ZSt9terminatev(m)
																mBase = m.M
																v206 = m.ExcPending
																if v206 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v187)
																	m.ExcVals[0] = uint64(v188)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															{
																m.ExcTag = uint32(v187)
																m.ExcVals[0] = uint64(v188)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														if v137 == int32(0) {
															v176 = v3
															v211 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v176 == v211))
															if v176 != 0 {
																v215 = l1
															} else {
																v215 = v211
															}
															v217 = v215
															v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
															if v225 == int32(1) {
																v228 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
																v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
																F_my_free(m, v230)
																mBase = m.M
																v232 = m.ExcPending
																if v232 != 0 {
																	m.ExcPending = 0
																	m.G0 = v14
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v238 = m.ExcPending
																	if v238 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	m.G0 = v14 + int32(48)
																	return v217
																}
															} else {
																m.G0 = v14 + int32(48)
																return v217
															}
														} else {
															v145 = F__ZN13Binary_string7reserveEmm(m, l1+int32(4), int32(5), int32(512))
															mBase = m.M
															v146 = m.ExcPending
															if v146 != 0 {
																v187 = int32(m.ExcTag)
																v188 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v14
																v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
																if v191 == int32(1) {
																	v194 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v194)
																	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
																	F_my_free(m, v196)
																	mBase = m.M
																	v198 = m.ExcPending
																	if v198 != 0 {
																		m.ExcPending = 0
																		m.G0 = v14
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v206 = m.ExcPending
																		if v206 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		{
																			m.ExcTag = uint32(v187)
																			m.ExcVals[0] = uint64(v188)
																			m.ExcPending = 1
																		}
																		return int32(0)
																	}
																} else {
																	{
																		m.ExcTag = uint32(v187)
																		m.ExcVals[0] = uint64(v188)
																		m.ExcPending = 1
																	}
																	return int32(0)
																}
															} else {
																if v145 != 0 {
																	v176 = v3
																	v211 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v176 == v211))
																	if v176 != 0 {
																		v215 = l1
																	} else {
																		v215 = v211
																	}
																	v217 = v215
																	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
																	if v225 == int32(1) {
																		v228 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
																		v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
																		F_my_free(m, v230)
																		mBase = m.M
																		v232 = m.ExcPending
																		if v232 != 0 {
																			m.ExcPending = 0
																			m.G0 = v14
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v238 = m.ExcPending
																			if v238 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			m.G0 = v14 + int32(48)
																			return v217
																		}
																	} else {
																		m.G0 = v14 + int32(48)
																		return v217
																	}
																} else {
																	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																	v148 = int32(1)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v147 + v148
																	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v151)), 0, 1))) = uint8(v148)
																	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v156)), 0, 4))) = v126
																	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v159 + int32(4)
																	v164 = int32(5)
																	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
																	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 20, 4)))
																	v170 = m.T0[v169].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v137, v106+v164, v107-v164, v110, l1)
																	mBase = m.M
																	v171 = m.ExcPending
																	if v171 != 0 {
																		v187 = int32(m.ExcTag)
																		v188 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v14
																		v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
																		if v191 == int32(1) {
																			v194 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v194)
																			v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
																			F_my_free(m, v196)
																			mBase = m.M
																			v198 = m.ExcPending
																			if v198 != 0 {
																				m.ExcPending = 0
																				m.G0 = v14
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v206 = m.ExcPending
																				if v206 != 0 {
																					return int32(0)
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				{
																					m.ExcTag = uint32(v187)
																					m.ExcVals[0] = uint64(v188)
																					m.ExcPending = 1
																				}
																				return int32(0)
																			}
																		} else {
																			{
																				m.ExcTag = uint32(v187)
																				m.ExcVals[0] = uint64(v188)
																				m.ExcPending = 1
																			}
																			return int32(0)
																		}
																	} else {
																		if v170 != 0 {
																			v172 = v137
																		} else {
																			v172 = int32(0)
																		}
																		v176 = v172
																		v211 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v176 == v211))
																		if v176 != 0 {
																			v215 = l1
																		} else {
																			v215 = v211
																		}
																		v217 = v215
																		v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))))
																		if v225 == int32(1) {
																			v228 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v228)
																			v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
																			F_my_free(m, v230)
																			mBase = m.M
																			v232 = m.ExcPending
																			if v232 != 0 {
																				m.ExcPending = 0
																				m.G0 = v14
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v238 = m.ExcPending
																				if v238 != 0 {
																					return int32(0)
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				m.G0 = v14 + int32(48)
																				return v217
																			}
																		} else {
																			m.G0 = v14 + int32(48)
																			return v217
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
			}
		}
	}
}
