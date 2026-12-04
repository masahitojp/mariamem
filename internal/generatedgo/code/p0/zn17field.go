package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Field_assoc_array14element_by_keyEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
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
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	v4 = int32(0)
	v7, v7__h = 0x0, 0x0
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	if l2 == v4 {
		v177 = v4
		m.G0 = v11 + int32(48)
		return v177
	} else {
		v15 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 2))) = uint16(v15)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 2))) = uint16(v15)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(18521900)
		v21, v21__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v11, int32(8), v21, v21__h)
		base.Simd_p_v128_store(m, v11, int32(28), v7, v7__h)
		v26 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 25, 1))) = uint8(v26)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 45, 1))) = uint8(v26)
		v32 = F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_(m, l0, l2, v11+int32(4))
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			v110 = int32(m.ExcTag)
			v111 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v11
			F__ZN16Assoc_array_dataD2Ev(m, v11+int32(4))
			mBase = m.M
			v119 = m.ExcPending
			if v119 != 0 {
			} else {
				{
					m.ExcTag = uint32(v110)
					m.ExcVals[0] = uint64(v111)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			if v32 != 0 {
				v143 = v4
				v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
				if v145 == int32(1) {
					v148 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v148)
					v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
					F_my_free(m, v150)
					mBase = m.M
					v152 = m.ExcPending
					if v152 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v158 = m.ExcPending
						if v158 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
						if v159 != int32(1) {
							v177 = v143
							m.G0 = v11 + int32(48)
							return v177
						} else {
							v162 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							F_my_free(m, v164)
							mBase = m.M
							v166 = m.ExcPending
							if v166 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v172 = m.ExcPending
								if v172 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v177 = v143
								m.G0 = v11 + int32(48)
								return v177
							}
						}
					}
				} else {
					v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
					if v159 != int32(1) {
						v177 = v143
						m.G0 = v11 + int32(48)
						return v177
					} else {
						v162 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
						v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						F_my_free(m, v164)
						mBase = m.M
						v166 = m.ExcPending
						if v166 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v172 = m.ExcPending
							if v172 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v177 = v143
							m.G0 = v11 + int32(48)
							return v177
						}
					}
				}
			} else {
				v35 = l0 + int32(148)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 116, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
				v41 = F_tree_search(m, v35, v11+int32(4), v40)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					v110 = int32(m.ExcTag)
					v111 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					F__ZN16Assoc_array_dataD2Ev(m, v11+int32(4))
					mBase = m.M
					v119 = m.ExcPending
					if v119 != 0 {
					} else {
						{
							m.ExcTag = uint32(v110)
							m.ExcVals[0] = uint64(v111)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					if v41 == int32(0) {
						v46 = v11 + int32(8)
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
						F__ZN13Binary_string6shrinkEm(m, v46, v47)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							v110 = int32(m.ExcTag)
							v111 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							F__ZN16Assoc_array_dataD2Ev(m, v11+int32(4))
							mBase = m.M
							v119 = m.ExcPending
							if v119 != 0 {
							} else {
								{
									m.ExcTag = uint32(v110)
									m.ExcVals[0] = uint64(v111)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 116, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
							v56 = F_tree_insert(m, v35, v11+int32(4), int32(0), v55)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								v110 = int32(m.ExcTag)
								v111 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								F__ZN16Assoc_array_dataD2Ev(m, v11+int32(4))
								mBase = m.M
								v119 = m.ExcPending
								if v119 != 0 {
								} else {
									{
										m.ExcTag = uint32(v110)
										m.ExcVals[0] = uint64(v111)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								if v56 != 0 {
									v59 = v11 + int32(28)
									v60 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 2))) = uint16(v60)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 2))) = uint16(v60)
									base.Simd_p_v128_store(m, v46, v60, v7, v7__h)
									base.Simd_p_v128_store(m, v59, v60, v7, v7__h)
									v68 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 45, 1))) = uint8(v68)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 25, 1))) = uint8(v68)
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if v88 != 0 {
										v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
										v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
										v93 = v89 & (v90 ^ int32(-1))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v93)
									} else {
									}
									v97 = F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_(m, l0, l2, v11+int32(4))
									mBase = m.M
									v98 = m.ExcPending
									if v98 != 0 {
										v110 = int32(m.ExcTag)
										v111 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										F__ZN16Assoc_array_dataD2Ev(m, v11+int32(4))
										mBase = m.M
										v119 = m.ExcPending
										if v119 != 0 {
										} else {
											{
												m.ExcTag = uint32(v110)
												m.ExcVals[0] = uint64(v111)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										if v97 != 0 {
											v143 = v4
											v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
											if v145 == int32(1) {
												v148 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v148)
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
												F_my_free(m, v150)
												mBase = m.M
												v152 = m.ExcPending
												if v152 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v158 = m.ExcPending
													if v158 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
													if v159 != int32(1) {
														v177 = v143
														m.G0 = v11 + int32(48)
														return v177
													} else {
														v162 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
														v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
														F_my_free(m, v164)
														mBase = m.M
														v166 = m.ExcPending
														if v166 != 0 {
															m.ExcPending = 0
															m.G0 = v11
															F__ZSt9terminatev(m)
															mBase = m.M
															v172 = m.ExcPending
															if v172 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v177 = v143
															m.G0 = v11 + int32(48)
															return v177
														}
													}
												}
											} else {
												v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
												if v159 != int32(1) {
													v177 = v143
													m.G0 = v11 + int32(48)
													return v177
												} else {
													v162 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
													v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
													F_my_free(m, v164)
													mBase = m.M
													v166 = m.ExcPending
													if v166 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v172 = m.ExcPending
														if v172 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v177 = v143
														m.G0 = v11 + int32(48)
														return v177
													}
												}
											}
										} else {
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 116, 4)))
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
											v104 = F_tree_search(m, v35, v11+int32(4), v103)
											mBase = m.M
											v105 = m.ExcPending
											if v105 != 0 {
												v110 = int32(m.ExcTag)
												v111 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v11
												F__ZN16Assoc_array_dataD2Ev(m, v11+int32(4))
												mBase = m.M
												v119 = m.ExcPending
												if v119 != 0 {
												} else {
													{
														m.ExcTag = uint32(v110)
														m.ExcVals[0] = uint64(v111)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4))) = v104 + int32(24)
												v130 = l0 + int32(496)
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
												if v131 == int32(0) {
													v143 = v4
													v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
													if v145 == int32(1) {
														v148 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v148)
														v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
														F_my_free(m, v150)
														mBase = m.M
														v152 = m.ExcPending
														if v152 != 0 {
															m.ExcPending = 0
															m.G0 = v11
															F__ZSt9terminatev(m)
															mBase = m.M
															v158 = m.ExcPending
															if v158 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
															if v159 != int32(1) {
																v177 = v143
																m.G0 = v11 + int32(48)
																return v177
															} else {
																v162 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
																v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
																F_my_free(m, v164)
																mBase = m.M
																v166 = m.ExcPending
																if v166 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v172 = m.ExcPending
																	if v172 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v177 = v143
																	m.G0 = v11 + int32(48)
																	return v177
																}
															}
														}
													} else {
														v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
														if v159 != int32(1) {
															v177 = v143
															m.G0 = v11 + int32(48)
															return v177
														} else {
															v162 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
															v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
															F_my_free(m, v164)
															mBase = m.M
															v166 = m.ExcPending
															if v166 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v172 = m.ExcPending
																if v172 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v177 = v143
																m.G0 = v11 + int32(48)
																return v177
															}
														}
													}
												} else {
													v137 = F___dynamic_cast(m, v131, int32(16886728), int32(16280060), int32(-2))
													mBase = m.M
													v138 = m.ExcPending
													if v138 != 0 {
														return int32(0)
													} else {
														v143 = v137
														v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
														if v145 == int32(1) {
															v148 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v148)
															v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
															F_my_free(m, v150)
															mBase = m.M
															v152 = m.ExcPending
															if v152 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v158 = m.ExcPending
																if v158 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
																if v159 != int32(1) {
																	v177 = v143
																	m.G0 = v11 + int32(48)
																	return v177
																} else {
																	v162 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
																	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
																	F_my_free(m, v164)
																	mBase = m.M
																	v166 = m.ExcPending
																	if v166 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v172 = m.ExcPending
																		if v172 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		v177 = v143
																		m.G0 = v11 + int32(48)
																		return v177
																	}
																}
															}
														} else {
															v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
															if v159 != int32(1) {
																v177 = v143
																m.G0 = v11 + int32(48)
																return v177
															} else {
																v162 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
																v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
																F_my_free(m, v164)
																mBase = m.M
																v166 = m.ExcPending
																if v166 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v172 = m.ExcPending
																	if v172 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v177 = v143
																	m.G0 = v11 + int32(48)
																	return v177
																}
															}
														}
													}
												}
											}
										}
									}
								} else {
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 556, 4)))
									if v73 != int32(5) {
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if v88 != 0 {
											v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
											v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
											v93 = v89 & (v90 ^ int32(-1))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v93)
										} else {
										}
										v97 = F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_(m, l0, l2, v11+int32(4))
										mBase = m.M
										v98 = m.ExcPending
										if v98 != 0 {
											v110 = int32(m.ExcTag)
											v111 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v11
											F__ZN16Assoc_array_dataD2Ev(m, v11+int32(4))
											mBase = m.M
											v119 = m.ExcPending
											if v119 != 0 {
											} else {
												{
													m.ExcTag = uint32(v110)
													m.ExcVals[0] = uint64(v111)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											if v97 != 0 {
												v143 = v4
												v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
												if v145 == int32(1) {
													v148 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v148)
													v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
													F_my_free(m, v150)
													mBase = m.M
													v152 = m.ExcPending
													if v152 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v158 = m.ExcPending
														if v158 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
														if v159 != int32(1) {
															v177 = v143
															m.G0 = v11 + int32(48)
															return v177
														} else {
															v162 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
															v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
															F_my_free(m, v164)
															mBase = m.M
															v166 = m.ExcPending
															if v166 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v172 = m.ExcPending
																if v172 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v177 = v143
																m.G0 = v11 + int32(48)
																return v177
															}
														}
													}
												} else {
													v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
													if v159 != int32(1) {
														v177 = v143
														m.G0 = v11 + int32(48)
														return v177
													} else {
														v162 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
														v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
														F_my_free(m, v164)
														mBase = m.M
														v166 = m.ExcPending
														if v166 != 0 {
															m.ExcPending = 0
															m.G0 = v11
															F__ZSt9terminatev(m)
															mBase = m.M
															v172 = m.ExcPending
															if v172 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v177 = v143
															m.G0 = v11 + int32(48)
															return v177
														}
													}
												}
											} else {
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 116, 4)))
												v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
												v104 = F_tree_search(m, v35, v11+int32(4), v103)
												mBase = m.M
												v105 = m.ExcPending
												if v105 != 0 {
													v110 = int32(m.ExcTag)
													v111 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v11
													F__ZN16Assoc_array_dataD2Ev(m, v11+int32(4))
													mBase = m.M
													v119 = m.ExcPending
													if v119 != 0 {
													} else {
														{
															m.ExcTag = uint32(v110)
															m.ExcVals[0] = uint64(v111)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4))) = v104 + int32(24)
													v130 = l0 + int32(496)
													v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
													if v131 == int32(0) {
														v143 = v4
														v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
														if v145 == int32(1) {
															v148 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v148)
															v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
															F_my_free(m, v150)
															mBase = m.M
															v152 = m.ExcPending
															if v152 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v158 = m.ExcPending
																if v158 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
																if v159 != int32(1) {
																	v177 = v143
																	m.G0 = v11 + int32(48)
																	return v177
																} else {
																	v162 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
																	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
																	F_my_free(m, v164)
																	mBase = m.M
																	v166 = m.ExcPending
																	if v166 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v172 = m.ExcPending
																		if v172 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		v177 = v143
																		m.G0 = v11 + int32(48)
																		return v177
																	}
																}
															}
														} else {
															v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
															if v159 != int32(1) {
																v177 = v143
																m.G0 = v11 + int32(48)
																return v177
															} else {
																v162 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
																v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
																F_my_free(m, v164)
																mBase = m.M
																v166 = m.ExcPending
																if v166 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v172 = m.ExcPending
																	if v172 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v177 = v143
																	m.G0 = v11 + int32(48)
																	return v177
																}
															}
														}
													} else {
														v137 = F___dynamic_cast(m, v131, int32(16886728), int32(16280060), int32(-2))
														mBase = m.M
														v138 = m.ExcPending
														if v138 != 0 {
															return int32(0)
														} else {
															v143 = v137
															v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
															if v145 == int32(1) {
																v148 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v148)
																v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
																F_my_free(m, v150)
																mBase = m.M
																v152 = m.ExcPending
																if v152 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v158 = m.ExcPending
																	if v158 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
																	if v159 != int32(1) {
																		v177 = v143
																		m.G0 = v11 + int32(48)
																		return v177
																	} else {
																		v162 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
																		v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
																		F_my_free(m, v164)
																		mBase = m.M
																		v166 = m.ExcPending
																		if v166 != 0 {
																			m.ExcPending = 0
																			m.G0 = v11
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v172 = m.ExcPending
																			if v172 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			v177 = v143
																			m.G0 = v11 + int32(48)
																			return v177
																		}
																	}
																}
															} else {
																v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
																if v159 != int32(1) {
																	v177 = v143
																	m.G0 = v11 + int32(48)
																	return v177
																} else {
																	v162 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
																	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
																	F_my_free(m, v164)
																	mBase = m.M
																	v166 = m.ExcPending
																	if v166 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v172 = m.ExcPending
																		if v172 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		v177 = v143
																		m.G0 = v11 + int32(48)
																		return v177
																	}
																}
															}
														}
													}
												}
											}
										}
									} else {
										v143 = v4
										v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
										if v145 == int32(1) {
											v148 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v148)
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
											F_my_free(m, v150)
											mBase = m.M
											v152 = m.ExcPending
											if v152 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v158 = m.ExcPending
												if v158 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
												if v159 != int32(1) {
													v177 = v143
													m.G0 = v11 + int32(48)
													return v177
												} else {
													v162 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
													v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
													F_my_free(m, v164)
													mBase = m.M
													v166 = m.ExcPending
													if v166 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v172 = m.ExcPending
														if v172 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v177 = v143
														m.G0 = v11 + int32(48)
														return v177
													}
												}
											}
										} else {
											v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
											if v159 != int32(1) {
												v177 = v143
												m.G0 = v11 + int32(48)
												return v177
											} else {
												v162 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
												v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
												F_my_free(m, v164)
												mBase = m.M
												v166 = m.ExcPending
												if v166 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v172 = m.ExcPending
													if v172 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v177 = v143
													m.G0 = v11 + int32(48)
													return v177
												}
											}
										}
									}
								}
							}
						}
					} else {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = v41 + int32(24)
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						v83 = m.T0[v82].(func(*base.Module, int32) int32)(m, v80)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							v110 = int32(m.ExcTag)
							v111 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							F__ZN16Assoc_array_dataD2Ev(m, v11+int32(4))
							mBase = m.M
							v119 = m.ExcPending
							if v119 != 0 {
							} else {
								{
									m.ExcTag = uint32(v110)
									m.ExcVals[0] = uint64(v111)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v130 = l0 + int32(496)
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
							if v131 == int32(0) {
								v143 = v4
								v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
								if v145 == int32(1) {
									v148 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v148)
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
									F_my_free(m, v150)
									mBase = m.M
									v152 = m.ExcPending
									if v152 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v158 = m.ExcPending
										if v158 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
										if v159 != int32(1) {
											v177 = v143
											m.G0 = v11 + int32(48)
											return v177
										} else {
											v162 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
											v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
											F_my_free(m, v164)
											mBase = m.M
											v166 = m.ExcPending
											if v166 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v172 = m.ExcPending
												if v172 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v177 = v143
												m.G0 = v11 + int32(48)
												return v177
											}
										}
									}
								} else {
									v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
									if v159 != int32(1) {
										v177 = v143
										m.G0 = v11 + int32(48)
										return v177
									} else {
										v162 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
										v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										F_my_free(m, v164)
										mBase = m.M
										v166 = m.ExcPending
										if v166 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v172 = m.ExcPending
											if v172 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v177 = v143
											m.G0 = v11 + int32(48)
											return v177
										}
									}
								}
							} else {
								v137 = F___dynamic_cast(m, v131, int32(16886728), int32(16280060), int32(-2))
								mBase = m.M
								v138 = m.ExcPending
								if v138 != 0 {
									return int32(0)
								} else {
									v143 = v137
									v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
									if v145 == int32(1) {
										v148 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v148)
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
										F_my_free(m, v150)
										mBase = m.M
										v152 = m.ExcPending
										if v152 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v158 = m.ExcPending
											if v158 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
											if v159 != int32(1) {
												v177 = v143
												m.G0 = v11 + int32(48)
												return v177
											} else {
												v162 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
												v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
												F_my_free(m, v164)
												mBase = m.M
												v166 = m.ExcPending
												if v166 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v172 = m.ExcPending
													if v172 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v177 = v143
													m.G0 = v11 + int32(48)
													return v177
												}
											}
										}
									} else {
										v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))))
										if v159 != int32(1) {
											v177 = v143
											m.G0 = v11 + int32(48)
											return v177
										} else {
											v162 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v162)
											v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
											F_my_free(m, v164)
											mBase = m.M
											v166 = m.ExcPending
											if v166 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v172 = m.ExcPending
												if v172 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v177 = v143
												m.G0 = v11 + int32(48)
												return v177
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
func F__ZN17Field_date_common14store_time_decEPK13st_mysql_timej(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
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
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	v6 = m.G0
	v8 = v6 - int32(560)
	m.G0 = v8
	base.MemoryFill(m, v8+int32(40), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = int32(16060500)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v18 != 0 {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
		v24 = v19
	} else {
		v20 = m.G1
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
		v24 = v23
	}
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1880, 4)))
	v29 = v27 & int32(58720256)
	v32 = F__ZN8DatetimeC2EP3THDPiPK13st_mysql_time16date_conv_mode_t(m, v8, v24, v8+int32(556), l1, v29&int32(58720281))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		return int32(0)
	} else {
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4)))
		if v29&int32(64) != 0 {
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4)))
			if v36 == int32(1) {
				v68 = v48
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
				if v69 != 0 {
					v80 = v68 | int32(16)
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
					if v70 != 0 {
						v80 = v68 | int32(16)
					} else {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4)))
						if v71 == int32(0) {
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
							if v78 != 0 {
								v79 = v68 | int32(16)
							} else {
								v79 = v68
							}
							v80 = v79
						} else {
							v80 = v68 | int32(16)
						}
					}
				}
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 584, 4)))
				m.T0[v82].(func(*base.Module, int32, int32))(m, l0, v32)
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					return int32(0)
				} else {
					v88 = F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m, l0, v80, v8+int32(36), int32(8623537))
					mBase = m.M
					v89 = m.ExcPending
					if v89 != 0 {
						return int32(0)
					} else {
						v92 = v88
						m.G0 = v8 + int32(560)
						return v92
					}
				}
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 192, 4)))
				v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return int32(0)
				} else {
					v58 = v48 & int32(8)
					if v58 != 0 {
						v59 = int32(1264)
					} else {
						v59 = int32(1265)
					}
					F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m, l0, v59, v8+int32(36), int32(8623537))
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						if v58 != 0 {
							v67 = int32(2)
						} else {
							v67 = int32(1)
						}
						v92 = v67
						m.G0 = v8 + int32(560)
						return v92
					}
				}
			}
		} else {
			if v36 != int32(1) {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4)))
				if v36 == int32(1) {
					v68 = v48
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
					if v69 != 0 {
						v80 = v68 | int32(16)
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
						if v70 != 0 {
							v80 = v68 | int32(16)
						} else {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4)))
							if v71 == int32(0) {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
								if v78 != 0 {
									v79 = v68 | int32(16)
								} else {
									v79 = v68
								}
								v80 = v79
							} else {
								v80 = v68 | int32(16)
							}
						}
					}
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 584, 4)))
					m.T0[v82].(func(*base.Module, int32, int32))(m, l0, v32)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return int32(0)
					} else {
						v88 = F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m, l0, v80, v8+int32(36), int32(8623537))
						mBase = m.M
						v89 = m.ExcPending
						if v89 != 0 {
							return int32(0)
						} else {
							v92 = v88
							m.G0 = v8 + int32(560)
							return v92
						}
					}
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 192, 4)))
					v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return int32(0)
					} else {
						v58 = v48 & int32(8)
						if v58 != 0 {
							v59 = int32(1264)
						} else {
							v59 = int32(1265)
						}
						F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m, l0, v59, v8+int32(36), int32(8623537))
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							if v58 != 0 {
								v67 = int32(2)
							} else {
								v67 = int32(1)
							}
							v92 = v67
							m.G0 = v8 + int32(560)
							return v92
						}
					}
				}
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550416, 0, 4)))
				v44 = base.I32_rem_s(v41, v43)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4))) = v41 - v44
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4)))
				v68 = v47
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
				if v69 != 0 {
					v80 = v68 | int32(16)
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
					if v70 != 0 {
						v80 = v68 | int32(16)
					} else {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4)))
						if v71 == int32(0) {
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
							if v78 != 0 {
								v79 = v68 | int32(16)
							} else {
								v79 = v68
							}
							v80 = v79
						} else {
							v80 = v68 | int32(16)
						}
					}
				}
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 584, 4)))
				m.T0[v82].(func(*base.Module, int32, int32))(m, l0, v32)
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					return int32(0)
				} else {
					v88 = F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m, l0, v80, v8+int32(36), int32(8623537))
					mBase = m.M
					v89 = m.ExcPending
					if v89 != 0 {
						return int32(0)
					} else {
						v92 = v88
						m.G0 = v8 + int32(560)
						return v92
					}
				}
			}
		}
	}
}
func F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137, v137__h uint64
	_, _ = v137, v137__h
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v211, v211__h uint64
	_, _ = v211, v211__h
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v257 int32
	_ = v257
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
	if v12 != int32(1) {
		v50 = l1
		v52 = v4
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
		v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
		v58 = F__ZNK10my_decimal9to_binaryEPhitj(m, v50, v54, v55, v56, int32(28))
		mBase = m.M
		v59 = m.ExcPending
		if v59 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v58
			if v58 == int32(2) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(9)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v8 + int32(-36)
				F__ZNK5Field11set_warningEji(m, l0, int32(1264))
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 1))))
					v73 = int32(0)
					v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
					v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
					v78 = v8 + int32(-56)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 1))) = uint8(v73)
					v86 = v75 - v76
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = v86
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
					v90 = v86 & int32(65535)
					if v90 == v73 {
						v169 = v88
					} else {
						v93 = int32(9)
						v94 = base.I32_div_u_s(v90, v93)
						v97 = v86 - v94*v93
						if v97&int32(65535) != 0 {
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v104 - int32(1)
							v110 = v88 + int32(4)
						} else {
							v110 = v88
						}
						if base.Ui32(v86&int32(65535)) < base.Ui32(int32(9)) {
							v169 = v110
						} else {
							v116 = v94 - int32(1)
							if base.Ui32(v116) < base.Ui32(int32(3)) {
								v145 = v110
								v149 = v94
								v153 = v145
								v157 = v149
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = int32(999999999)
									v164 = v153 + int32(4)
									v166 = v157 - int32(1)
									if v166&int32(65535) != 0 {
										v153 = v164
										v157 = v166
										continue
									} else {
										break
									}
									break
								}
								v169 = v164
							} else {
								v122 = v116&int32(65535) + int32(1)
								v124 = v122 & int32(131068)
								v128 = v110 + v124<<(uint(int32(2))%32)
								v132 = v110
								v134 = v124
								for {
									v137, v137__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
									base.Simd_p_v128_store(m, v132, int32(0), v137, v137__h)
									v143 = v134 - int32(4)
									if v143 != 0 {
										v132 = v132 + int32(16)
										v134 = v143
										continue
									} else {
										break
									}
									break
								}
								if v124 == v122 {
									v169 = v128
								} else {
									v145 = v128
									v149 = v94 - v124
									v153 = v145
									v157 = v149
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = int32(999999999)
										v164 = v153 + int32(4)
										v166 = v157 - int32(1)
										if v166&int32(65535) != 0 {
											v153 = v164
											v157 = v166
											continue
										} else {
											break
										}
										break
									}
									v169 = v164
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v76
					if v76 == int32(0) {
					} else {
						v180 = int32(9)
						v181 = base.I32_div_u_s(v76, v180)
						v186 = (v76 - v181*v180) & int32(65535)
						if base.Ui32(v76) < base.Ui32(v180) {
							v246 = v169
						} else {
							v190 = v181 - int32(1)
							if base.Ui32(v190) < base.Ui32(int32(3)) {
								v222 = v169
								v223 = v181
								v230 = v222
								v231 = v223
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = int32(999999999)
									v238 = v230 + int32(4)
									v240 = v231 - int32(1)
									if v240&int32(65535) != 0 {
										v230 = v238
										v231 = v240
										continue
									} else {
										break
									}
									break
								}
								v246 = v238
							} else {
								v196 = v190&int32(65535) + int32(1)
								v198 = v196 & int32(131068)
								v202 = v169 + v198<<(uint(int32(2))%32)
								v203 = v169
								v208 = v198
								for {
									v211, v211__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
									base.Simd_p_v128_store(m, v203, int32(0), v211, v211__h)
									v217 = v208 - int32(4)
									if v217 != 0 {
										v203 = v203 + int32(16)
										v208 = v217
										continue
									} else {
										break
									}
									break
								}
								if v198 == v196 {
									v246 = v202
								} else {
									v222 = v202
									v223 = v181 - v198
									v230 = v222
									v231 = v223
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = int32(999999999)
										v238 = v230 + int32(4)
										v240 = v231 - int32(1)
										if v240&int32(65535) != 0 {
											v230 = v238
											v231 = v240
											continue
										} else {
											break
										}
										break
									}
									v246 = v238
								}
							}
						}
						if v186 == int32(0) {
						} else {
							v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186<<(uint(int32(2))%32)+int32(16037196))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4))) = v257
						}
					}
					if v72 != v73 {
						v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
						if v267 == int32(1) {
							v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
							v271 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = v271
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8))) = int64(1)
							v277 = v271
						} else {
							v277 = int32(1)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 1))) = uint8(v277)
					} else {
					}
					v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
					v283 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
					v285 = F__ZNK10my_decimal9to_binaryEPhitj(m, v8+int32(-56), v281, v282, v283, int32(30))
					mBase = m.M
					v286 = m.ExcPending
					if v286 != 0 {
						return int32(0)
					} else {
						v289 = int32(1)
						m.G0 = v10 - int32(-64)
						return v289
					}
				}
			} else {
				v289 = v52
				m.G0 = v10 - int32(-64)
				return v289
			}
		}
	} else {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
		if v15 == int32(0) {
			v50 = l1
			v52 = v4
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
			v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
			v58 = F__ZNK10my_decimal9to_binaryEPhitj(m, v50, v54, v55, v56, int32(28))
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v58
				if v58 == int32(2) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(9)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v8 + int32(-36)
					F__ZNK5Field11set_warningEji(m, l0, int32(1264))
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						return int32(0)
					} else {
						v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 1))))
						v73 = int32(0)
						v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
						v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
						v78 = v8 + int32(-56)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 1))) = uint8(v73)
						v86 = v75 - v76
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = v86
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
						v90 = v86 & int32(65535)
						if v90 == v73 {
							v169 = v88
						} else {
							v93 = int32(9)
							v94 = base.I32_div_u_s(v90, v93)
							v97 = v86 - v94*v93
							if v97&int32(65535) != 0 {
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v104 - int32(1)
								v110 = v88 + int32(4)
							} else {
								v110 = v88
							}
							if base.Ui32(v86&int32(65535)) < base.Ui32(int32(9)) {
								v169 = v110
							} else {
								v116 = v94 - int32(1)
								if base.Ui32(v116) < base.Ui32(int32(3)) {
									v145 = v110
									v149 = v94
									v153 = v145
									v157 = v149
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = int32(999999999)
										v164 = v153 + int32(4)
										v166 = v157 - int32(1)
										if v166&int32(65535) != 0 {
											v153 = v164
											v157 = v166
											continue
										} else {
											break
										}
										break
									}
									v169 = v164
								} else {
									v122 = v116&int32(65535) + int32(1)
									v124 = v122 & int32(131068)
									v128 = v110 + v124<<(uint(int32(2))%32)
									v132 = v110
									v134 = v124
									for {
										v137, v137__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
										base.Simd_p_v128_store(m, v132, int32(0), v137, v137__h)
										v143 = v134 - int32(4)
										if v143 != 0 {
											v132 = v132 + int32(16)
											v134 = v143
											continue
										} else {
											break
										}
										break
									}
									if v124 == v122 {
										v169 = v128
									} else {
										v145 = v128
										v149 = v94 - v124
										v153 = v145
										v157 = v149
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = int32(999999999)
											v164 = v153 + int32(4)
											v166 = v157 - int32(1)
											if v166&int32(65535) != 0 {
												v153 = v164
												v157 = v166
												continue
											} else {
												break
											}
											break
										}
										v169 = v164
									}
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v76
						if v76 == int32(0) {
						} else {
							v180 = int32(9)
							v181 = base.I32_div_u_s(v76, v180)
							v186 = (v76 - v181*v180) & int32(65535)
							if base.Ui32(v76) < base.Ui32(v180) {
								v246 = v169
							} else {
								v190 = v181 - int32(1)
								if base.Ui32(v190) < base.Ui32(int32(3)) {
									v222 = v169
									v223 = v181
									v230 = v222
									v231 = v223
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = int32(999999999)
										v238 = v230 + int32(4)
										v240 = v231 - int32(1)
										if v240&int32(65535) != 0 {
											v230 = v238
											v231 = v240
											continue
										} else {
											break
										}
										break
									}
									v246 = v238
								} else {
									v196 = v190&int32(65535) + int32(1)
									v198 = v196 & int32(131068)
									v202 = v169 + v198<<(uint(int32(2))%32)
									v203 = v169
									v208 = v198
									for {
										v211, v211__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
										base.Simd_p_v128_store(m, v203, int32(0), v211, v211__h)
										v217 = v208 - int32(4)
										if v217 != 0 {
											v203 = v203 + int32(16)
											v208 = v217
											continue
										} else {
											break
										}
										break
									}
									if v198 == v196 {
										v246 = v202
									} else {
										v222 = v202
										v223 = v181 - v198
										v230 = v222
										v231 = v223
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = int32(999999999)
											v238 = v230 + int32(4)
											v240 = v231 - int32(1)
											if v240&int32(65535) != 0 {
												v230 = v238
												v231 = v240
												continue
											} else {
												break
											}
											break
										}
										v246 = v238
									}
								}
							}
							if v186 == int32(0) {
							} else {
								v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186<<(uint(int32(2))%32)+int32(16037196))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4))) = v257
							}
						}
						if v72 != v73 {
							v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
							if v267 == int32(1) {
								v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
								v271 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = v271
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8))) = int64(1)
								v277 = v271
							} else {
								v277 = int32(1)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 1))) = uint8(v277)
						} else {
						}
						v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
						v283 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
						v285 = F__ZNK10my_decimal9to_binaryEPhitj(m, v8+int32(-56), v281, v282, v283, int32(30))
						mBase = m.M
						v286 = m.ExcPending
						if v286 != 0 {
							return int32(0)
						} else {
							v289 = int32(1)
							m.G0 = v10 - int32(-64)
							return v289
						}
					}
				} else {
					v289 = v52
					m.G0 = v10 - int32(-64)
					return v289
				}
			}
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v18 != 0 {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
				v24 = v19
			} else {
				v20 = m.G1
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
				v24 = v23
			}
			v26 = int32(27398280)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10364, 4)))
			if v27 < int32(2) {
				v50 = v26
				v52 = int32(1)
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
				v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
				v58 = F__ZNK10my_decimal9to_binaryEPhitj(m, v50, v54, v55, v56, int32(28))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v58
					if v58 == int32(2) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(9)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v8 + int32(-36)
						F__ZNK5Field11set_warningEji(m, l0, int32(1264))
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							return int32(0)
						} else {
							v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 1))))
							v73 = int32(0)
							v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
							v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
							v78 = v8 + int32(-56)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 1))) = uint8(v73)
							v86 = v75 - v76
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = v86
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
							v90 = v86 & int32(65535)
							if v90 == v73 {
								v169 = v88
							} else {
								v93 = int32(9)
								v94 = base.I32_div_u_s(v90, v93)
								v97 = v86 - v94*v93
								if v97&int32(65535) != 0 {
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v104 - int32(1)
									v110 = v88 + int32(4)
								} else {
									v110 = v88
								}
								if base.Ui32(v86&int32(65535)) < base.Ui32(int32(9)) {
									v169 = v110
								} else {
									v116 = v94 - int32(1)
									if base.Ui32(v116) < base.Ui32(int32(3)) {
										v145 = v110
										v149 = v94
										v153 = v145
										v157 = v149
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = int32(999999999)
											v164 = v153 + int32(4)
											v166 = v157 - int32(1)
											if v166&int32(65535) != 0 {
												v153 = v164
												v157 = v166
												continue
											} else {
												break
											}
											break
										}
										v169 = v164
									} else {
										v122 = v116&int32(65535) + int32(1)
										v124 = v122 & int32(131068)
										v128 = v110 + v124<<(uint(int32(2))%32)
										v132 = v110
										v134 = v124
										for {
											v137, v137__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
											base.Simd_p_v128_store(m, v132, int32(0), v137, v137__h)
											v143 = v134 - int32(4)
											if v143 != 0 {
												v132 = v132 + int32(16)
												v134 = v143
												continue
											} else {
												break
											}
											break
										}
										if v124 == v122 {
											v169 = v128
										} else {
											v145 = v128
											v149 = v94 - v124
											v153 = v145
											v157 = v149
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = int32(999999999)
												v164 = v153 + int32(4)
												v166 = v157 - int32(1)
												if v166&int32(65535) != 0 {
													v153 = v164
													v157 = v166
													continue
												} else {
													break
												}
												break
											}
											v169 = v164
										}
									}
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v76
							if v76 == int32(0) {
							} else {
								v180 = int32(9)
								v181 = base.I32_div_u_s(v76, v180)
								v186 = (v76 - v181*v180) & int32(65535)
								if base.Ui32(v76) < base.Ui32(v180) {
									v246 = v169
								} else {
									v190 = v181 - int32(1)
									if base.Ui32(v190) < base.Ui32(int32(3)) {
										v222 = v169
										v223 = v181
										v230 = v222
										v231 = v223
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = int32(999999999)
											v238 = v230 + int32(4)
											v240 = v231 - int32(1)
											if v240&int32(65535) != 0 {
												v230 = v238
												v231 = v240
												continue
											} else {
												break
											}
											break
										}
										v246 = v238
									} else {
										v196 = v190&int32(65535) + int32(1)
										v198 = v196 & int32(131068)
										v202 = v169 + v198<<(uint(int32(2))%32)
										v203 = v169
										v208 = v198
										for {
											v211, v211__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
											base.Simd_p_v128_store(m, v203, int32(0), v211, v211__h)
											v217 = v208 - int32(4)
											if v217 != 0 {
												v203 = v203 + int32(16)
												v208 = v217
												continue
											} else {
												break
											}
											break
										}
										if v198 == v196 {
											v246 = v202
										} else {
											v222 = v202
											v223 = v181 - v198
											v230 = v222
											v231 = v223
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = int32(999999999)
												v238 = v230 + int32(4)
												v240 = v231 - int32(1)
												if v240&int32(65535) != 0 {
													v230 = v238
													v231 = v240
													continue
												} else {
													break
												}
												break
											}
											v246 = v238
										}
									}
								}
								if v186 == int32(0) {
								} else {
									v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186<<(uint(int32(2))%32)+int32(16037196))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4))) = v257
								}
							}
							if v72 != v73 {
								v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
								if v267 == int32(1) {
									v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
									v271 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = v271
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8))) = int64(1)
									v277 = v271
								} else {
									v277 = int32(1)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 1))) = uint8(v277)
							} else {
							}
							v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
							v283 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
							v285 = F__ZNK10my_decimal9to_binaryEPhitj(m, v8+int32(-56), v281, v282, v283, int32(30))
							mBase = m.M
							v286 = m.ExcPending
							if v286 != 0 {
								return int32(0)
							} else {
								v289 = int32(1)
								m.G0 = v10 - int32(-64)
								return v289
							}
						}
					} else {
						v289 = v52
						m.G0 = v10 - int32(-64)
						return v289
					}
				}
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
					v50 = v26
					v52 = v43
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
					v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
					v58 = F__ZNK10my_decimal9to_binaryEPhitj(m, v50, v54, v55, v56, int32(28))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v58
						if v58 == int32(2) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(9)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v8 + int32(-36)
							F__ZNK5Field11set_warningEji(m, l0, int32(1264))
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								return int32(0)
							} else {
								v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 1))))
								v73 = int32(0)
								v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
								v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
								v78 = v8 + int32(-56)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 1))) = uint8(v73)
								v86 = v75 - v76
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = v86
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
								v90 = v86 & int32(65535)
								if v90 == v73 {
									v169 = v88
								} else {
									v93 = int32(9)
									v94 = base.I32_div_u_s(v90, v93)
									v97 = v86 - v94*v93
									if v97&int32(65535) != 0 {
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v104 - int32(1)
										v110 = v88 + int32(4)
									} else {
										v110 = v88
									}
									if base.Ui32(v86&int32(65535)) < base.Ui32(int32(9)) {
										v169 = v110
									} else {
										v116 = v94 - int32(1)
										if base.Ui32(v116) < base.Ui32(int32(3)) {
											v145 = v110
											v149 = v94
											v153 = v145
											v157 = v149
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = int32(999999999)
												v164 = v153 + int32(4)
												v166 = v157 - int32(1)
												if v166&int32(65535) != 0 {
													v153 = v164
													v157 = v166
													continue
												} else {
													break
												}
												break
											}
											v169 = v164
										} else {
											v122 = v116&int32(65535) + int32(1)
											v124 = v122 & int32(131068)
											v128 = v110 + v124<<(uint(int32(2))%32)
											v132 = v110
											v134 = v124
											for {
												v137, v137__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
												base.Simd_p_v128_store(m, v132, int32(0), v137, v137__h)
												v143 = v134 - int32(4)
												if v143 != 0 {
													v132 = v132 + int32(16)
													v134 = v143
													continue
												} else {
													break
												}
												break
											}
											if v124 == v122 {
												v169 = v128
											} else {
												v145 = v128
												v149 = v94 - v124
												v153 = v145
												v157 = v149
												for {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = int32(999999999)
													v164 = v153 + int32(4)
													v166 = v157 - int32(1)
													if v166&int32(65535) != 0 {
														v153 = v164
														v157 = v166
														continue
													} else {
														break
													}
													break
												}
												v169 = v164
											}
										}
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v76
								if v76 == int32(0) {
								} else {
									v180 = int32(9)
									v181 = base.I32_div_u_s(v76, v180)
									v186 = (v76 - v181*v180) & int32(65535)
									if base.Ui32(v76) < base.Ui32(v180) {
										v246 = v169
									} else {
										v190 = v181 - int32(1)
										if base.Ui32(v190) < base.Ui32(int32(3)) {
											v222 = v169
											v223 = v181
											v230 = v222
											v231 = v223
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = int32(999999999)
												v238 = v230 + int32(4)
												v240 = v231 - int32(1)
												if v240&int32(65535) != 0 {
													v230 = v238
													v231 = v240
													continue
												} else {
													break
												}
												break
											}
											v246 = v238
										} else {
											v196 = v190&int32(65535) + int32(1)
											v198 = v196 & int32(131068)
											v202 = v169 + v198<<(uint(int32(2))%32)
											v203 = v169
											v208 = v198
											for {
												v211, v211__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
												base.Simd_p_v128_store(m, v203, int32(0), v211, v211__h)
												v217 = v208 - int32(4)
												if v217 != 0 {
													v203 = v203 + int32(16)
													v208 = v217
													continue
												} else {
													break
												}
												break
											}
											if v198 == v196 {
												v246 = v202
											} else {
												v222 = v202
												v223 = v181 - v198
												v230 = v222
												v231 = v223
												for {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = int32(999999999)
													v238 = v230 + int32(4)
													v240 = v231 - int32(1)
													if v240&int32(65535) != 0 {
														v230 = v238
														v231 = v240
														continue
													} else {
														break
													}
													break
												}
												v246 = v238
											}
										}
									}
									if v186 == int32(0) {
									} else {
										v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186<<(uint(int32(2))%32)+int32(16037196))), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4))) = v257
									}
								}
								if v72 != v73 {
									v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
									if v267 == int32(1) {
										v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
										v271 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = v271
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8))) = int64(1)
										v277 = v271
									} else {
										v277 = int32(1)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 1))) = uint8(v277)
								} else {
								}
								v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
								v283 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
								v285 = F__ZNK10my_decimal9to_binaryEPhitj(m, v8+int32(-56), v281, v282, v283, int32(30))
								mBase = m.M
								v286 = m.ExcPending
								if v286 != 0 {
									return int32(0)
								} else {
									v289 = int32(1)
									m.G0 = v10 - int32(-64)
									return v289
								}
							}
						} else {
							v289 = v52
							m.G0 = v10 - int32(-64)
							return v289
						}
					}
				}
			}
		}
	}
}
func F__ZN17Field_new_decimal5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int64
	_ = v71
	var v76 int32
	_ = v76
	var v80 int64
	_ = v80
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v103 int64
	_ = v103
	var v106 int64
	_ = v106
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v121 int64
	_ = v121
	var v122 int32
	_ = v122
	var v126 int64
	_ = v126
	var v128 int64
	_ = v128
	var v129 int64
	_ = v129
	var v131 int64
	_ = v131
	var v137 int64
	_ = v137
	var v142 int32
	_ = v142
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v179 int64
	_ = v179
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v218 int32
	_ = v218
	var v221 int64
	_ = v221
	var v222 int32
	_ = v222
	var v227 int64
	_ = v227
	var v228 int64
	_ = v228
	var v231 int64
	_ = v231
	var v232 int64
	_ = v232
	var v238 int64
	_ = v238
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v250 int64
	_ = v250
	var v256 int32
	_ = v256
	var v257 int64
	_ = v257
	var v264 int64
	_ = v264
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v273 int64
	_ = v273
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v297 int64
	_ = v297
	var v304 int32
	_ = v304
	var v308 int64
	_ = v308
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v331 int64
	_ = v331
	var v334 int64
	_ = v334
	var v338 int32
	_ = v338
	var v339 int64
	_ = v339
	var v340 int32
	_ = v340
	var v347 int32
	_ = v347
	var v350 int64
	_ = v350
	var v351 int32
	_ = v351
	var v356 int64
	_ = v356
	var v358 int64
	_ = v358
	var v359 int64
	_ = v359
	var v361 int64
	_ = v361
	var v367 int64
	_ = v367
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v382 int64
	_ = v382
	var v389 int64
	_ = v389
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v398 int64
	_ = v398
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v422 int64
	_ = v422
	var v429 int32
	_ = v429
	var v433 int64
	_ = v433
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v458 int64
	_ = v458
	var v461 int64
	_ = v461
	var v465 int32
	_ = v465
	var v466 int64
	_ = v466
	var v467 int32
	_ = v467
	var v474 int32
	_ = v474
	var v476 int64
	_ = v476
	var v478 int32
	_ = v478
	var v483 int64
	_ = v483
	var v485 int64
	_ = v485
	var v486 int64
	_ = v486
	var v488 int64
	_ = v488
	var v494 int64
	_ = v494
	var v499 int32
	_ = v499
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v520 int32
	_ = v520
	var v523 int64
	_ = v523
	var v531 int64
	_ = v531
	var v534 int64
	_ = v534
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v587 int32
	_ = v587
	var v593 int32
	_ = v593
	var v599 int32
	_ = v599
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v620, v620__h uint64
	_, _ = v620, v620__h
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v632 int32
	_ = v632
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v669 int32
	_ = v669
	var v673 int32
	_ = v673
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v691 int32
	_ = v691
	var v694, v694__h uint64
	_, _ = v694, v694__h
	var v700 int32
	_ = v700
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v729 int32
	_ = v729
	var v740 int32
	_ = v740
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v762 int32
	_ = v762
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v777 int32
	_ = v777
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v788 int32
	_ = v788
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v812 int64
	_ = v812
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v825 int32
	_ = v825
	var v829 int32
	_ = v829
	var v832 int32
	_ = v832
	v7 = m.G0
	v9 = v7 - int32(80)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v9 + int32(40)
	if l2 != 0 {
		v17 = v9 + int32(20)
		v18 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))) = uint8(v18)
		if l1 != int64(0) {
			v28 = int32(1)
			if base.Ui64(int64(1000000000)) <= base.Ui64(l1) {
				v34 = v28
				v35 = l1
				for {
					v40 = base.I64_div_u_s(v35, int64(1000000000))
					v42 = v34 + int32(1)
					if base.Ui64(int64(999999999999999999)) < base.Ui64(v35) {
						v34 = v42
						v35 = v40
						continue
					} else {
						break
					}
					break
				}
				v48 = v42
				v49 = v40
			} else {
				v48 = v28
				v49 = l1
			}
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
			if v53 < v48 {
				v56 = v53
				v57 = int32(2)
			} else {
				v56 = v48
				v57 = v18
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = int32(0)
			v60 = int32(9)
			v63 = v56*v60 - v60
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v63
			if v49 != int64(0) {
				v69 = v63
				v71 = v49
				for {
					v76 = v69 + int32(1)
					v80 = base.I64_div_u_s(v71, int64(10))
					if base.Ui64(int64(9)) < base.Ui64(v71) {
						v69 = v76
						v71 = v80
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v76
			} else {
			}
			if v56 == int32(0) {
			} else {
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
				v95 = v92 + v56<<(uint(int32(2))%32)
				if v56&int32(1) == int32(0) {
					v110 = v95
					v111 = l1
					v112 = v56
				} else {
					v101 = v95 - int32(4)
					v103 = base.I64_div_u_s(l1, int64(1000000000))
					v106 = v103*int64(3294967296) + l1
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = uint32(v106)
					v110 = v101
					v111 = v103
					v112 = v56 - int32(1)
				}
				if v56 == int32(1) {
				} else {
					v119 = v110 - int32(8)
					v121 = v111
					v122 = v112
					for {
						v126 = base.I64_div_u_s(v121, int64(1000000000))
						v128 = base.I64_div_u_s(v121, int64(1000000000000000000))
						v129 = int64(3294967296)
						v131 = v126 + v128*v129
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = uint32(v131)
						v137 = v126*v129 + v121
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(4))), 0, 4))) = uint32(v137)
						v142 = v122 - int32(2)
						if v142 != 0 {
							v119 = v119 - int32(8)
							v121 = v128
							v122 = v142
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v167 = v57
		} else {
			v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
			v152 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4))) = v152
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))) = uint8(v152)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = int64(1)
			v167 = v152
		}
		v547 = v167
	} else {
		v169 = v9 + int32(20)
		v170 = int32(0)
		v179 = int64(base.Ui64(l1) >> (uint(int64(63)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 12, 1))) = uint8(v179)
		if l1 < int64(0) {
			if l1 == int64(-9223372036854775807-1) {
				v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4)))
				if v186 <= int32(2) {
					v190 = v186
					v191 = int32(2)
				} else {
					v190 = int32(3)
					v191 = v170
				}
				v192 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 4))) = v192
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))) = v190*int32(9) - int32(8)
				if v190 == v192 {
					v507 = v191
					v546 = v507
				} else {
					v202 = v190 << (uint(int32(2)) % 32)
					v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 16, 4)))
					if v190 == int32(1) {
						v520 = v203 + v202
						v523 = int64(-9223372036854775807 - 1)
						v531 = base.I64_div_u_s(v523, int64(1000000000))
						v534 = v531*int64(3294967296) + v523
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520-int32(4))), 0, 4))) = uint32(v534)
						v546 = v191
					} else {
						v218 = v203 + v202 - int32(8)
						v221 = int64(-9223372036854775807 - 1)
						v222 = v190 & int32(-2)
						for {
							v227 = base.I64_div_u_s(v221, int64(1000000000000000000))
							v228 = int64(3294967296)
							v231 = base.I64_div_u_s(v221, int64(1000000000))
							v232 = v227*v228 + v231
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = uint32(v232)
							v238 = v221 + v231*v228
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+int32(4))), 0, 4))) = uint32(v238)
							v241 = v218 - int32(8)
							v243 = v222 - int32(2)
							if v243 != 0 {
								v218 = v241
								v221 = v227
								v222 = v243
								continue
							} else {
								break
							}
							break
						}
						if v190&int32(1) == int32(0) {
							v507 = v191
							v546 = v507
						} else {
							v520 = v241 + int32(8)
							v523 = v227
							v531 = base.I64_div_u_s(v523, int64(1000000000))
							v534 = v531*int64(3294967296) + v523
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520-int32(4))), 0, 4))) = uint32(v534)
							v546 = v191
						}
					}
				}
			} else {
				v248 = int32(1)
				v250 = int64(0) - l1
				if base.Ui64(int64(1000000000)) <= base.Ui64(v250) {
					v256 = v248
					v257 = v250
					for {
						v264 = base.I64_div_u_s(v257, int64(1000000000))
						v266 = v256 + int32(1)
						if base.Ui64(int64(999999999999999999)) < base.Ui64(v257) {
							v256 = v266
							v257 = v264
							continue
						} else {
							break
						}
						break
					}
					v272 = v266
					v273 = v264
				} else {
					v272 = v248
					v273 = v250
				}
				v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4)))
				if v279 < v272 {
					v282 = v279
					v283 = int32(2)
				} else {
					v282 = v272
					v283 = v170
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 4))) = int32(0)
				v286 = int32(9)
				v289 = v282*v286 - v286
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))) = v289
				if v273 != int64(0) {
					v295 = v289
					v297 = v273
					for {
						v304 = v295 + int32(1)
						v308 = base.I64_div_u_s(v297, int64(10))
						if base.Ui64(int64(9)) < base.Ui64(v297) {
							v295 = v304
							v297 = v308
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))) = v304
				} else {
				}
				if v282 == int32(0) {
					v507 = v283
				} else {
					v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 16, 4)))
					v325 = v322 + v282<<(uint(int32(2))%32)
					if v282&int32(1) != 0 {
						v329 = v325 - int32(4)
						v331 = base.I64_div_u_s(v250, int64(1000000000))
						v334 = v331*int64(3294967296) - l1
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4))) = uint32(v334)
						v338 = v329
						v339 = v331
						v340 = v282 - int32(1)
					} else {
						v338 = v325
						v339 = v250
						v340 = v282
					}
					if v282 == int32(1) {
						v507 = v283
					} else {
						v347 = v338 - int32(8)
						v350 = v339
						v351 = v340
						for {
							v356 = base.I64_div_u_s(v350, int64(1000000000))
							v358 = base.I64_div_u_s(v350, int64(1000000000000000000))
							v359 = int64(3294967296)
							v361 = v356 + v358*v359
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4))) = uint32(v361)
							v367 = v356*v359 + v350
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+int32(4))), 0, 4))) = uint32(v367)
							v372 = v351 - int32(2)
							if v372 != 0 {
								v347 = v347 - int32(8)
								v350 = v358
								v351 = v372
								continue
							} else {
								break
							}
							break
						}
						v507 = v283
					}
				}
				v546 = v507
			}
		} else {
			if l1 == int64(0) {
				v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 16, 4)))
				v511 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4))) = v511
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 12, 1))) = uint8(v511)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 8))) = int64(1)
				v546 = v511
			} else {
				v375 = int32(1)
				if base.Ui64(int64(1000000000)) <= base.Ui64(l1) {
					v381 = v375
					v382 = l1
					for {
						v389 = base.I64_div_u_s(v382, int64(1000000000))
						v391 = v381 + int32(1)
						if base.Ui64(int64(999999999999999999)) < base.Ui64(v382) {
							v381 = v391
							v382 = v389
							continue
						} else {
							break
						}
						break
					}
					v397 = v391
					v398 = v389
				} else {
					v397 = v375
					v398 = l1
				}
				v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4)))
				if v404 < v397 {
					v407 = v404
					v408 = int32(2)
				} else {
					v407 = v397
					v408 = v170
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 4))) = int32(0)
				v411 = int32(9)
				v414 = v407*v411 - v411
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))) = v414
				if v398 != int64(0) {
					v420 = v414
					v422 = v398
					for {
						v429 = v420 + int32(1)
						v433 = base.I64_div_u_s(v422, int64(10))
						if base.Ui64(int64(9)) < base.Ui64(v422) {
							v420 = v429
							v422 = v433
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))) = v429
				} else {
				}
				if v407 == int32(0) {
					v507 = v408
				} else {
					v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 16, 4)))
					v450 = v447 + v407<<(uint(int32(2))%32)
					if v407&int32(1) == int32(0) {
						v465 = v450
						v466 = l1
						v467 = v407
					} else {
						v456 = v450 - int32(4)
						v458 = base.I64_div_u_s(l1, int64(1000000000))
						v461 = v458*int64(3294967296) + l1
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4))) = uint32(v461)
						v465 = v456
						v466 = v458
						v467 = v407 - int32(1)
					}
					if v407 == int32(1) {
						v507 = v408
					} else {
						v474 = v465 - int32(8)
						v476 = v466
						v478 = v467
						for {
							v483 = base.I64_div_u_s(v476, int64(1000000000))
							v485 = base.I64_div_u_s(v476, int64(1000000000000000000))
							v486 = int64(3294967296)
							v488 = v483 + v485*v486
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4))) = uint32(v488)
							v494 = v483*v486 + v476
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+int32(4))), 0, 4))) = uint32(v494)
							v499 = v478 - int32(2)
							if v499 != 0 {
								v474 = v474 - int32(8)
								v476 = v485
								v478 = v499
								continue
							} else {
								break
							}
							break
						}
						v507 = v408
					}
				}
				v546 = v507
			}
		}
		v547 = v546
	}
	if v547&int32(28) != 0 {
		v552 = F__Z25decimal_operation_resultsiPKcS0_(m, v547, int32(8953159), int32(8763149))
		mBase = m.M
		v555 = m.ExcPending
		if v555 != 0 {
			return int32(0)
		} else {
			v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v766 != 0 {
				v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 32, 4)))
				v772 = v767
			} else {
				v768 = m.G1
				v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768+int32(372))), 0, 4)))
				v772 = v771
			}
			v773 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 10461, 1))) = uint8(v773)
			v777 = v773
			v782 = F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m, l0, v9+int32(20), v9+int32(76))
			mBase = m.M
			v783 = m.ExcPending
			if v783 != 0 {
				return int32(0)
			} else {
				if v782 != 0 {
					if v782|v777 != 0 {
						v832 = v782
						m.G0 = v9 + int32(80)
						return v832
					} else {
						v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v790 != 0 {
							v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 32, 4)))
							v796 = v791
						} else {
							v792 = m.G1
							v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792+int32(372))), 0, 4)))
							v796 = v795
						}
						v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 10461, 1))))
						if v797 != 0 {
							v832 = v547
							m.G0 = v9 + int32(80)
							return v832
						} else {
							if v547 != int32(2) {
								v832 = int32(0)
								m.G0 = v9 + int32(80)
								return v832
							} else {
								v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if v801 != 0 {
									v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 32, 4)))
									v807 = v802
								} else {
									v803 = m.G1
									v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803+int32(372))), 0, 4)))
									v807 = v806
								}
								v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10364, 4)))
								if v808 < int32(2) {
									v832 = int32(1)
									m.G0 = v9 + int32(80)
									return v832
								} else {
									v812 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10072, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10072, 8))) = v812 + int64(1)
									v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 2516, 4)))
									v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4)))
									v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 1056, 4)))
									v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 16248, 4)))
									v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 688, 4)))
									v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 64, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v822
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v819
									v825 = int32(1)
									F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v807, v825, int32(1264), v818, v9)
									mBase = m.M
									v829 = m.ExcPending
									if v829 != 0 {
										return int32(0)
									} else {
										v832 = v825
										m.G0 = v9 + int32(80)
										return v832
									}
								}
							}
						}
					}
				} else {
					v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
					if v784 != int32(1) {
						if v782|v777 != 0 {
							v832 = v782
							m.G0 = v9 + int32(80)
							return v832
						} else {
							v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v790 != 0 {
								v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 32, 4)))
								v796 = v791
							} else {
								v792 = m.G1
								v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792+int32(372))), 0, 4)))
								v796 = v795
							}
							v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 10461, 1))))
							if v797 != 0 {
								v832 = v547
								m.G0 = v9 + int32(80)
								return v832
							} else {
								if v547 != int32(2) {
									v832 = int32(0)
									m.G0 = v9 + int32(80)
									return v832
								} else {
									v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									if v801 != 0 {
										v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 32, 4)))
										v807 = v802
									} else {
										v803 = m.G1
										v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803+int32(372))), 0, 4)))
										v807 = v806
									}
									v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10364, 4)))
									if v808 < int32(2) {
										v832 = int32(1)
										m.G0 = v9 + int32(80)
										return v832
									} else {
										v812 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10072, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10072, 8))) = v812 + int64(1)
										v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 2516, 4)))
										v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4)))
										v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 1056, 4)))
										v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 16248, 4)))
										v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 688, 4)))
										v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 64, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v822
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v819
										v825 = int32(1)
										F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v807, v825, int32(1264), v818, v9)
										mBase = m.M
										v829 = m.ExcPending
										if v829 != 0 {
											return int32(0)
										} else {
											v832 = v825
											m.G0 = v9 + int32(80)
											return v832
										}
									}
								}
							}
						}
					} else {
						F__ZNK5Field8set_noteEji(m, l0)
						mBase = m.M
						v788 = m.ExcPending
						if v788 != 0 {
							return int32(0)
						} else {
							if v782|v777 != 0 {
								v832 = v782
								m.G0 = v9 + int32(80)
								return v832
							} else {
								v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if v790 != 0 {
									v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 32, 4)))
									v796 = v791
								} else {
									v792 = m.G1
									v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792+int32(372))), 0, 4)))
									v796 = v795
								}
								v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 10461, 1))))
								if v797 != 0 {
									v832 = v547
									m.G0 = v9 + int32(80)
									return v832
								} else {
									if v547 != int32(2) {
										v832 = int32(0)
										m.G0 = v9 + int32(80)
										return v832
									} else {
										v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										if v801 != 0 {
											v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 32, 4)))
											v807 = v802
										} else {
											v803 = m.G1
											v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803+int32(372))), 0, 4)))
											v807 = v806
										}
										v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10364, 4)))
										if v808 < int32(2) {
											v832 = int32(1)
											m.G0 = v9 + int32(80)
											return v832
										} else {
											v812 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10072, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10072, 8))) = v812 + int64(1)
											v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 2516, 4)))
											v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4)))
											v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 1056, 4)))
											v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 16248, 4)))
											v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 688, 4)))
											v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 64, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v822
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v819
											v825 = int32(1)
											F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v807, v825, int32(1264), v818, v9)
											mBase = m.M
											v829 = m.ExcPending
											if v829 != 0 {
												return int32(0)
											} else {
												v832 = v825
												m.G0 = v9 + int32(80)
												return v832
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
		switch v547 {
		case 0:
			v777 = int32(1)
		default:
			v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v766 != 0 {
				v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 32, 4)))
				v772 = v767
			} else {
				v768 = m.G1
				v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768+int32(372))), 0, 4)))
				v772 = v771
			}
			v773 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 10461, 1))) = uint8(v773)
			v777 = v773
		case 2:
			v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
			v558 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
			v559 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
			v561 = v9 + int32(20)
			v562 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 12, 1))) = uint8(v562)
			v569 = v558 - v559
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 4))) = v569
			v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 16, 4)))
			v573 = v569 & int32(65535)
			if v573 == v562 {
				v652 = v571
			} else {
				v576 = int32(9)
				v577 = base.I32_div_u_s(v573, v576)
				v580 = v569 - v577*v576
				if v580&int32(65535) != 0 {
					v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 0, 4))) = v587 - int32(1)
					v593 = v571 + int32(4)
				} else {
					v593 = v571
				}
				if base.Ui32(v569&int32(65535)) < base.Ui32(int32(9)) {
					v652 = v593
				} else {
					v599 = v577 - int32(1)
					if base.Ui32(v599) < base.Ui32(int32(3)) {
						v628 = v593
						v632 = v577
						v636 = v628
						v640 = v632
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 4))) = int32(999999999)
							v647 = v636 + int32(4)
							v649 = v640 - int32(1)
							if v649&int32(65535) != 0 {
								v636 = v647
								v640 = v649
								continue
							} else {
								break
							}
							break
						}
						v652 = v647
					} else {
						v605 = v599&int32(65535) + int32(1)
						v607 = v605 & int32(131068)
						v611 = v593 + v607<<(uint(int32(2))%32)
						v615 = v593
						v617 = v607
						for {
							v620, v620__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
							base.Simd_p_v128_store(m, v615, int32(0), v620, v620__h)
							v626 = v617 - int32(4)
							if v626 != 0 {
								v615 = v615 + int32(16)
								v617 = v626
								continue
							} else {
								break
							}
							break
						}
						if v607 == v605 {
							v652 = v611
						} else {
							v628 = v611
							v632 = v577 - v607
							v636 = v628
							v640 = v632
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 4))) = int32(999999999)
								v647 = v636 + int32(4)
								v649 = v640 - int32(1)
								if v649&int32(65535) != 0 {
									v636 = v647
									v640 = v649
									continue
								} else {
									break
								}
								break
							}
							v652 = v647
						}
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 4, 4))) = v559
			if v559 == int32(0) {
			} else {
				v663 = int32(9)
				v664 = base.I32_div_u_s(v559, v663)
				v669 = (v559 - v664*v663) & int32(65535)
				if base.Ui32(v559) < base.Ui32(v663) {
					v729 = v652
				} else {
					v673 = v664 - int32(1)
					if base.Ui32(v673) < base.Ui32(int32(3)) {
						v705 = v652
						v706 = v664
						v713 = v705
						v714 = v706
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 4))) = int32(999999999)
							v721 = v713 + int32(4)
							v723 = v714 - int32(1)
							if v723&int32(65535) != 0 {
								v713 = v721
								v714 = v723
								continue
							} else {
								break
							}
							break
						}
						v729 = v721
					} else {
						v679 = v673&int32(65535) + int32(1)
						v681 = v679 & int32(131068)
						v685 = v652 + v681<<(uint(int32(2))%32)
						v686 = v652
						v691 = v681
						for {
							v694, v694__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
							base.Simd_p_v128_store(m, v686, int32(0), v694, v694__h)
							v700 = v691 - int32(4)
							if v700 != 0 {
								v686 = v686 + int32(16)
								v691 = v700
								continue
							} else {
								break
							}
							break
						}
						if v681 == v679 {
							v729 = v685
						} else {
							v705 = v685
							v706 = v664 - v681
							v713 = v705
							v714 = v706
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 4))) = int32(999999999)
								v721 = v713 + int32(4)
								v723 = v714 - int32(1)
								if v723&int32(65535) != 0 {
									v713 = v721
									v714 = v723
									continue
								} else {
									break
								}
								break
							}
							v729 = v721
						}
					}
				}
				if v669 == int32(0) {
				} else {
					v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669<<(uint(int32(2))%32)+int32(16037196))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 4))) = v740
				}
			}
			if v557 == int32(0) {
			} else {
				v752 = int32(1)
				v753 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
				if v753 == v752 {
					v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
					v757 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 0, 4))) = v757
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 8))) = int64(1)
					v762 = v757
				} else {
					v762 = v752
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v762)
			}
			v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v766 != 0 {
				v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 32, 4)))
				v772 = v767
			} else {
				v768 = m.G1
				v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768+int32(372))), 0, 4)))
				v772 = v771
			}
			v773 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 10461, 1))) = uint8(v773)
			v777 = v773
		}
		v782 = F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m, l0, v9+int32(20), v9+int32(76))
		mBase = m.M
		v783 = m.ExcPending
		if v783 != 0 {
			return int32(0)
		} else {
			if v782 != 0 {
				if v782|v777 != 0 {
					v832 = v782
					m.G0 = v9 + int32(80)
					return v832
				} else {
					v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v790 != 0 {
						v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 32, 4)))
						v796 = v791
					} else {
						v792 = m.G1
						v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792+int32(372))), 0, 4)))
						v796 = v795
					}
					v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 10461, 1))))
					if v797 != 0 {
						v832 = v547
						m.G0 = v9 + int32(80)
						return v832
					} else {
						if v547 != int32(2) {
							v832 = int32(0)
							m.G0 = v9 + int32(80)
							return v832
						} else {
							v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v801 != 0 {
								v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 32, 4)))
								v807 = v802
							} else {
								v803 = m.G1
								v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803+int32(372))), 0, 4)))
								v807 = v806
							}
							v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10364, 4)))
							if v808 < int32(2) {
								v832 = int32(1)
								m.G0 = v9 + int32(80)
								return v832
							} else {
								v812 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10072, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10072, 8))) = v812 + int64(1)
								v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 2516, 4)))
								v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4)))
								v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 1056, 4)))
								v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 16248, 4)))
								v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 688, 4)))
								v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 64, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v822
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v819
								v825 = int32(1)
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v807, v825, int32(1264), v818, v9)
								mBase = m.M
								v829 = m.ExcPending
								if v829 != 0 {
									return int32(0)
								} else {
									v832 = v825
									m.G0 = v9 + int32(80)
									return v832
								}
							}
						}
					}
				}
			} else {
				v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
				if v784 != int32(1) {
					if v782|v777 != 0 {
						v832 = v782
						m.G0 = v9 + int32(80)
						return v832
					} else {
						v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v790 != 0 {
							v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 32, 4)))
							v796 = v791
						} else {
							v792 = m.G1
							v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792+int32(372))), 0, 4)))
							v796 = v795
						}
						v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 10461, 1))))
						if v797 != 0 {
							v832 = v547
							m.G0 = v9 + int32(80)
							return v832
						} else {
							if v547 != int32(2) {
								v832 = int32(0)
								m.G0 = v9 + int32(80)
								return v832
							} else {
								v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if v801 != 0 {
									v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 32, 4)))
									v807 = v802
								} else {
									v803 = m.G1
									v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803+int32(372))), 0, 4)))
									v807 = v806
								}
								v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10364, 4)))
								if v808 < int32(2) {
									v832 = int32(1)
									m.G0 = v9 + int32(80)
									return v832
								} else {
									v812 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10072, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10072, 8))) = v812 + int64(1)
									v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 2516, 4)))
									v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4)))
									v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 1056, 4)))
									v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 16248, 4)))
									v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 688, 4)))
									v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 64, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v822
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v819
									v825 = int32(1)
									F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v807, v825, int32(1264), v818, v9)
									mBase = m.M
									v829 = m.ExcPending
									if v829 != 0 {
										return int32(0)
									} else {
										v832 = v825
										m.G0 = v9 + int32(80)
										return v832
									}
								}
							}
						}
					}
				} else {
					F__ZNK5Field8set_noteEji(m, l0)
					mBase = m.M
					v788 = m.ExcPending
					if v788 != 0 {
						return int32(0)
					} else {
						if v782|v777 != 0 {
							v832 = v782
							m.G0 = v9 + int32(80)
							return v832
						} else {
							v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v790 != 0 {
								v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 32, 4)))
								v796 = v791
							} else {
								v792 = m.G1
								v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792+int32(372))), 0, 4)))
								v796 = v795
							}
							v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 10461, 1))))
							if v797 != 0 {
								v832 = v547
								m.G0 = v9 + int32(80)
								return v832
							} else {
								if v547 != int32(2) {
									v832 = int32(0)
									m.G0 = v9 + int32(80)
									return v832
								} else {
									v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									if v801 != 0 {
										v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 32, 4)))
										v807 = v802
									} else {
										v803 = m.G1
										v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803+int32(372))), 0, 4)))
										v807 = v806
									}
									v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10364, 4)))
									if v808 < int32(2) {
										v832 = int32(1)
										m.G0 = v9 + int32(80)
										return v832
									} else {
										v812 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10072, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 10072, 8))) = v812 + int64(1)
										v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 2516, 4)))
										v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4)))
										v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 1056, 4)))
										v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 16248, 4)))
										v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 688, 4)))
										v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 64, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v822
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v819
										v825 = int32(1)
										F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v807, v825, int32(1264), v818, v9)
										mBase = m.M
										v829 = m.ExcPending
										if v829 != 0 {
											return int32(0)
										} else {
											v832 = v825
											m.G0 = v9 + int32(80)
											return v832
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
func F__ZN17Field_new_decimal8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 float64
	_ = v30
	v4 = m.G0
	v6 = v4 + int32(-64)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v4 + int32(-44)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v16 = F_bin2decimal(m, v13, v6, v14, v15)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return float64(0)
	} else {
		if v16&int32(30) != 0 {
			v24 = F__Z25decimal_operation_resultsiPKcS0_(m, v16, int32(8953159), int32(8763149))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return float64(0)
			} else {
				v28 = F_decimal2double(m, v6, v4+int32(-8))
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return float64(0)
				} else {
					v30 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 56, 8)))
					m.G0 = v6 - int32(-64)
					return v30
				}
			}
		} else {
			v28 = F_decimal2double(m, v6, v4+int32(-8))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return float64(0)
			} else {
				v30 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 56, 8)))
				m.G0 = v6 - int32(-64)
				return v30
			}
		}
	}
}
