package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK24Type_handler_assoc_array18key_to_lex_cstringEP3THDRK16sp_rcontext_addrPP4ItemP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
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
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v123 int64
	_ = v123
	var v127 int64
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	v9 = m.G0
	v11 = v9 - int32(128)
	m.G0 = v11
	v13 = F__ZN3THD12get_variableERK16sp_rcontext_addr(m, l2, l3)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 488, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 1))))
		if v20&int32(4) == int32(0) {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4)))
			v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) int32)(m, v19, l2, l4)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return
			} else {
				if v27 != 0 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
					m.G0 = v11 + int32(128)
					return
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 236, 4)))
					v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v18)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v34 = F__ZN24Type_handler_assoc_array26check_subscript_expressionEPK12Type_handlerP4Item(m, v31, v33)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return
						} else {
							if v34 == int32(0) {
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 236, 4)))
								v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, v18)
								mBase = m.M
								v43 = m.ExcPending
								if v43 != 0 {
									return
								} else {
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
									v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v42)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return
									} else {
										if v46 != int32(15) {
											v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
											v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 148, 4)))
											v53 = m.T0[v52].(func(*base.Module, int32, int32) int32)(m, v50, l5)
											mBase = m.M
											v54 = m.ExcPending
											if v54 != 0 {
												return
											} else {
												if v53 != 0 {
													v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v123
													m.G0 = v11 + int32(128)
													return
												} else {
													v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v55
													F_my_error(m, int32(4229), int32(0), v11+int32(16))
													mBase = m.M
													v62 = m.ExcPending
													if v62 != 0 {
														return
													} else {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
														m.G0 = v11 + int32(128)
														return
													}
												}
											}
										} else {
											v65 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v65
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = int32(18519724)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 2))) = uint16(v65)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8))) = int64(343597383680)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v11 + int32(46)
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
											v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 148, 4)))
											v81 = m.T0[v80].(func(*base.Module, int32, int32) int32)(m, v76, v11+int32(24))
											mBase = m.M
											v82 = m.ExcPending
											if v82 != 0 {
												v104 = int32(m.ExcTag)
												v105 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v11
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
												if v108 == int32(1) {
													v111 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v111)
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
													F_my_free(m, v113)
													mBase = m.M
													v115 = m.ExcPending
													if v115 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v121 = m.ExcPending
														if v121 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v104)
															m.ExcVals[0] = uint64(v105)
															m.ExcPending = 1
														}
														return
													}
												} else {
													{
														m.ExcTag = uint32(v104)
														m.ExcVals[0] = uint64(v105)
														m.ExcPending = 1
													}
													return
												}
											} else {
												if v81 == int32(0) {
													v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v85
													F_my_error(m, int32(4229), int32(0), v11)
													mBase = m.M
													v90 = m.ExcPending
													if v90 != 0 {
														v104 = int32(m.ExcTag)
														v105 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v11
														v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
														if v108 == int32(1) {
															v111 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v111)
															v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
															F_my_free(m, v113)
															mBase = m.M
															v115 = m.ExcPending
															if v115 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v121 = m.ExcPending
																if v121 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v104)
																	m.ExcVals[0] = uint64(v105)
																	m.ExcPending = 1
																}
																return
															}
														} else {
															{
																m.ExcTag = uint32(v104)
																m.ExcVals[0] = uint64(v105)
																m.ExcPending = 1
															}
															return
														}
													} else {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
														v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
														if v130 != int32(1) {
															m.G0 = v11 + int32(128)
															return
														} else {
															v133 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v133)
															v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
															F_my_free(m, v135)
															mBase = m.M
															v137 = m.ExcPending
															if v137 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v143 = m.ExcPending
																if v143 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																m.G0 = v11 + int32(128)
																return
															}
														}
													}
												} else {
													v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
													v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 444, 4)))
													v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v18)
													mBase = m.M
													v96 = m.ExcPending
													if v96 != 0 {
														v104 = int32(m.ExcTag)
														v105 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v11
														v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
														if v108 == int32(1) {
															v111 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v111)
															v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
															F_my_free(m, v113)
															mBase = m.M
															v115 = m.ExcPending
															if v115 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v121 = m.ExcPending
																if v121 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v104)
																	m.ExcVals[0] = uint64(v105)
																	m.ExcPending = 1
																}
																return
															}
														} else {
															{
																m.ExcTag = uint32(v104)
																m.ExcVals[0] = uint64(v105)
																m.ExcPending = 1
															}
															return
														}
													} else {
														v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
														v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 492, 4)))
														v99 = m.T0[v98].(func(*base.Module, int32) int32)(m, v18)
														mBase = m.M
														v100 = m.ExcPending
														if v100 != 0 {
															v104 = int32(m.ExcTag)
															v105 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v11
															v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
															if v108 == int32(1) {
																v111 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v111)
																v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
																F_my_free(m, v113)
																mBase = m.M
																v115 = m.ExcPending
																if v115 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v121 = m.ExcPending
																	if v121 != 0 {
																		return
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	{
																		m.ExcTag = uint32(v104)
																		m.ExcVals[0] = uint64(v105)
																		m.ExcPending = 1
																	}
																	return
																}
															} else {
																{
																	m.ExcTag = uint32(v104)
																	m.ExcVals[0] = uint64(v105)
																	m.ExcPending = 1
																}
																return
															}
														} else {
															v101 = F__ZL26convert_charset_with_errorPK15charset_info_stP6StringRKS2_PKcm(m, v95, l5, v81, v99)
															mBase = m.M
															v102 = m.ExcPending
															if v102 != 0 {
																v104 = int32(m.ExcTag)
																v105 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v11
																v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
																if v108 == int32(1) {
																	v111 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v111)
																	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
																	F_my_free(m, v113)
																	mBase = m.M
																	v115 = m.ExcPending
																	if v115 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v121 = m.ExcPending
																		if v121 != 0 {
																			return
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		{
																			m.ExcTag = uint32(v104)
																			m.ExcVals[0] = uint64(v105)
																			m.ExcPending = 1
																		}
																		return
																	}
																} else {
																	{
																		m.ExcTag = uint32(v104)
																		m.ExcVals[0] = uint64(v105)
																		m.ExcPending = 1
																	}
																	return
																}
															} else {
																if v101 != 0 {
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
																} else {
																	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 8)))
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v127
																}
																v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
																if v130 != int32(1) {
																	m.G0 = v11 + int32(128)
																	return
																} else {
																	v133 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v133)
																	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
																	F_my_free(m, v135)
																	mBase = m.M
																	v137 = m.ExcPending
																	if v137 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v143 = m.ExcPending
																		if v143 != 0 {
																			return
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		m.G0 = v11 + int32(128)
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
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
								m.G0 = v11 + int32(128)
								return
							}
						}
					}
				}
			}
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 236, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v18)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v34 = F__ZN24Type_handler_assoc_array26check_subscript_expressionEPK12Type_handlerP4Item(m, v31, v33)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					if v34 == int32(0) {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 236, 4)))
						v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, v18)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return
						} else {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
							v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v42)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return
							} else {
								if v46 != int32(15) {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 148, 4)))
									v53 = m.T0[v52].(func(*base.Module, int32, int32) int32)(m, v50, l5)
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										return
									} else {
										if v53 != 0 {
											v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v123
											m.G0 = v11 + int32(128)
											return
										} else {
											v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v55
											F_my_error(m, int32(4229), int32(0), v11+int32(16))
											mBase = m.M
											v62 = m.ExcPending
											if v62 != 0 {
												return
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
												m.G0 = v11 + int32(128)
												return
											}
										}
									}
								} else {
									v65 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v65
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = int32(18519724)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 2))) = uint16(v65)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8))) = int64(343597383680)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v11 + int32(46)
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 148, 4)))
									v81 = m.T0[v80].(func(*base.Module, int32, int32) int32)(m, v76, v11+int32(24))
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										v104 = int32(m.ExcTag)
										v105 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
										if v108 == int32(1) {
											v111 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v111)
											v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
											F_my_free(m, v113)
											mBase = m.M
											v115 = m.ExcPending
											if v115 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v121 = m.ExcPending
												if v121 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v104)
													m.ExcVals[0] = uint64(v105)
													m.ExcPending = 1
												}
												return
											}
										} else {
											{
												m.ExcTag = uint32(v104)
												m.ExcVals[0] = uint64(v105)
												m.ExcPending = 1
											}
											return
										}
									} else {
										if v81 == int32(0) {
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v85
											F_my_error(m, int32(4229), int32(0), v11)
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												v104 = int32(m.ExcTag)
												v105 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v11
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
												if v108 == int32(1) {
													v111 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v111)
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
													F_my_free(m, v113)
													mBase = m.M
													v115 = m.ExcPending
													if v115 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v121 = m.ExcPending
														if v121 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v104)
															m.ExcVals[0] = uint64(v105)
															m.ExcPending = 1
														}
														return
													}
												} else {
													{
														m.ExcTag = uint32(v104)
														m.ExcVals[0] = uint64(v105)
														m.ExcPending = 1
													}
													return
												}
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
												v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
												if v130 != int32(1) {
													m.G0 = v11 + int32(128)
													return
												} else {
													v133 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v133)
													v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
													F_my_free(m, v135)
													mBase = m.M
													v137 = m.ExcPending
													if v137 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v143 = m.ExcPending
														if v143 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														m.G0 = v11 + int32(128)
														return
													}
												}
											}
										} else {
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
											v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 444, 4)))
											v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v18)
											mBase = m.M
											v96 = m.ExcPending
											if v96 != 0 {
												v104 = int32(m.ExcTag)
												v105 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v11
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
												if v108 == int32(1) {
													v111 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v111)
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
													F_my_free(m, v113)
													mBase = m.M
													v115 = m.ExcPending
													if v115 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v121 = m.ExcPending
														if v121 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v104)
															m.ExcVals[0] = uint64(v105)
															m.ExcPending = 1
														}
														return
													}
												} else {
													{
														m.ExcTag = uint32(v104)
														m.ExcVals[0] = uint64(v105)
														m.ExcPending = 1
													}
													return
												}
											} else {
												v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 492, 4)))
												v99 = m.T0[v98].(func(*base.Module, int32) int32)(m, v18)
												mBase = m.M
												v100 = m.ExcPending
												if v100 != 0 {
													v104 = int32(m.ExcTag)
													v105 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v11
													v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
													if v108 == int32(1) {
														v111 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v111)
														v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
														F_my_free(m, v113)
														mBase = m.M
														v115 = m.ExcPending
														if v115 != 0 {
															m.ExcPending = 0
															m.G0 = v11
															F__ZSt9terminatev(m)
															mBase = m.M
															v121 = m.ExcPending
															if v121 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															{
																m.ExcTag = uint32(v104)
																m.ExcVals[0] = uint64(v105)
																m.ExcPending = 1
															}
															return
														}
													} else {
														{
															m.ExcTag = uint32(v104)
															m.ExcVals[0] = uint64(v105)
															m.ExcPending = 1
														}
														return
													}
												} else {
													v101 = F__ZL26convert_charset_with_errorPK15charset_info_stP6StringRKS2_PKcm(m, v95, l5, v81, v99)
													mBase = m.M
													v102 = m.ExcPending
													if v102 != 0 {
														v104 = int32(m.ExcTag)
														v105 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v11
														v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
														if v108 == int32(1) {
															v111 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v111)
															v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
															F_my_free(m, v113)
															mBase = m.M
															v115 = m.ExcPending
															if v115 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v121 = m.ExcPending
																if v121 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v104)
																	m.ExcVals[0] = uint64(v105)
																	m.ExcPending = 1
																}
																return
															}
														} else {
															{
																m.ExcTag = uint32(v104)
																m.ExcVals[0] = uint64(v105)
																m.ExcPending = 1
															}
															return
														}
													} else {
														if v101 != 0 {
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
														} else {
															v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v127
														}
														v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
														if v130 != int32(1) {
															m.G0 = v11 + int32(128)
															return
														} else {
															v133 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v133)
															v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
															F_my_free(m, v135)
															mBase = m.M
															v137 = m.ExcPending
															if v137 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v143 = m.ExcPending
																if v143 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																m.G0 = v11 + int32(128)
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
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
						m.G0 = v11 + int32(128)
						return
					}
				}
			}
		}
	}
}
func F__ZNK24Type_handler_assoc_array31create_instr_set_assign_functorEP3THDP3LEXRK15Qualified_identRK16sp_rcontext_addrP4ListI4ItemERK16Lex_ident_sys_stPSB_RK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int64
	_ = v36
	var v38 int64
	_ = v38
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v50 int64
	_ = v50
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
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
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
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
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v127 int64
	_ = v127
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v154 int32
	_ = v154
	var v160 int64
	_ = v160
	var v165 int64
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v185 int64
	_ = v185
	var v200, v200__h uint64
	_, _ = v200, v200__h
	var v212 int32
	_ = v212
	var v218 int64
	_ = v218
	var v225 int32
	_ = v225
	v14 = m.G0
	v16 = v14 - int32(576)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	if v18 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8))) = int64(0)
		F__ZNK12Type_handler31raise_bad_data_type_for_functorERK15Qualified_identRK13Lex_ident_sys(m, l0, l3, v16+int32(40))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v225 = int32(0)
			m.G0 = v16 + int32(576)
			return v225
		}
	} else {
		if l5 == int32(0) {
			v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 560, 8))) = v36
			v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 568, 8))) = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = int32(16435020)
			v42 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v42)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 556, 4))) = v16 + int32(560)
			v48 = base.I32_wrap_i64(v38)
			v50 = int64(base.Ui64(v36) >> (uint(int64(32)) % 64))
			if v50 != int64(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(32))), 0, 4))) = v48
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(46)
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = uint32(v36)
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = uint32(v50)
				v61 = int64(base.Ui64(v38) >> (uint(int64(32)) % 64))
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = uint32(v61)
				v64 = v16 + int32(44)
				v69 = F_my_snprintf(m, v64, int32(512), int32(8505050), v16+int32(16))
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return int32(0)
				} else {
					v71 = v64
					if l5 != 0 {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
						v73 = v72
					} else {
						v73 = v42
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v73
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(8951523)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v71
					F_my_error(m, int32(1318), int32(0), v16)
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						return int32(0)
					} else {
						v225 = v42
						m.G0 = v16 + int32(576)
						return v225
					}
				}
			} else {
				v71 = v48
				if l5 != 0 {
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
					v73 = v72
				} else {
					v73 = v42
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v73
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(8951523)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v71
				F_my_error(m, int32(1318), int32(0), v16)
				mBase = m.M
				v83 = m.ExcPending
				if v83 != 0 {
					return int32(0)
				} else {
					v225 = v42
					m.G0 = v16 + int32(576)
					return v225
				}
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
			if v30 != int32(1) {
				v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 560, 8))) = v36
				v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 568, 8))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = int32(16435020)
				v42 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v42)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 556, 4))) = v16 + int32(560)
				v48 = base.I32_wrap_i64(v38)
				v50 = int64(base.Ui64(v36) >> (uint(int64(32)) % 64))
				if v50 != int64(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(32))), 0, 4))) = v48
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(46)
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = uint32(v36)
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = uint32(v50)
					v61 = int64(base.Ui64(v38) >> (uint(int64(32)) % 64))
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = uint32(v61)
					v64 = v16 + int32(44)
					v69 = F_my_snprintf(m, v64, int32(512), int32(8505050), v16+int32(16))
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						return int32(0)
					} else {
						v71 = v64
						if l5 != 0 {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
							v73 = v72
						} else {
							v73 = v42
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v73
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(8951523)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v71
						F_my_error(m, int32(1318), int32(0), v16)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							v225 = v42
							m.G0 = v16 + int32(576)
							return v225
						}
					}
				} else {
					v71 = v48
					if l5 != 0 {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
						v73 = v72
					} else {
						v73 = v42
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v73
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(8951523)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v71
					F_my_error(m, int32(1318), int32(0), v16)
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						return int32(0)
					} else {
						v225 = v42
						m.G0 = v16 + int32(576)
						return v225
					}
				}
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
				if v34 != 0 {
					v84 = int32(0)
					v85 = F__ZN24Type_handler_assoc_array25check_key_expression_typeEP4Item(m, v34)
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
						return int32(0)
					} else {
						if v85 != 0 {
							v225 = v84
							m.G0 = v16 + int32(576)
							return v225
						} else {
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
							if v88 == int32(0) {
								v92 = F_alloc_root(m, v87, int32(132))
								mBase = m.M
								v93 = m.ExcPending
								if v93 != 0 {
									m.ExcPending = 0
									m.G0 = v16
									F__ZSt9terminatev(m)
									mBase = m.M
									v99 = m.ExcPending
									if v99 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v92 == int32(0) {
										v225 = v84
									} else {
										v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
										v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 4)))
										v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
										v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4396, 4)))
										v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 2352, 4)))
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4444, 4)))
										v175 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 32, 4))) = v175
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 28, 4))) = v174
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 24, 4))) = v173
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4))) = v175
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 16, 2))) = uint16(v175)
										v183 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4))) = v183
										v185 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 8))) = v185
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 52, 1))) = uint8(v183)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 44, 8))) = v185
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 40, 1))) = uint8(v183)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 36, 4))) = l2
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(17029304)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4057, 1))) = uint8(v183)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 56, 4))) = int32(18519724)
										v200, v200__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v92, int32(60), v200, v200__h)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 76, 2))) = uint16(v175)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 92, 4))) = v175
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 88, 4))) = v92 + int32(84)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 80, 8))) = v185
										v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4396, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 100, 8))) = v171
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 96, 4))) = v212
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 108, 4))) = l7
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(17029508)
										v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 8)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 128, 4))) = v170
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(17030044)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 112, 8))) = v218
										v225 = v92
									}
									m.G0 = v16 + int32(576)
									return v225
								}
							} else {
								v101 = F_alloc_root(m, v87, int32(132))
								mBase = m.M
								v102 = m.ExcPending
								if v102 != 0 {
									m.ExcPending = 0
									m.G0 = v16
									F__ZSt9terminatev(m)
									mBase = m.M
									v108 = m.ExcPending
									if v108 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v101 == int32(0) {
										v225 = v84
									} else {
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
										v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4396, 4)))
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 2352, 4)))
										v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4444, 4)))
										v117 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 4))) = v117
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 28, 4))) = v116
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4))) = v115
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 20, 4))) = v117
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 2))) = uint16(v117)
										v125 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 12, 4))) = v125
										v127 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 8))) = v127
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 52, 1))) = uint8(v125)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 44, 8))) = v127
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 40, 1))) = uint8(v125)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 36, 4))) = l2
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(17029304)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4057, 1))) = uint8(v125)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 4))) = int32(18519724)
										v142, v142__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v101, int32(60), v142, v142__h)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 76, 2))) = uint16(v117)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 92, 4))) = v117
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 88, 4))) = v101 + int32(84)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 80, 8))) = v127
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4396, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 100, 8))) = v113
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 96, 4))) = v154
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 108, 4))) = l7
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(17029508)
										v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 8)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 120, 4))) = v112
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(17030184)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 112, 8))) = v160
										v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 124, 8))) = v165
										v225 = v101
									}
									m.G0 = v16 + int32(576)
									return v225
								}
							}
						}
					}
				} else {
					v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 560, 8))) = v36
					v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 568, 8))) = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = int32(16435020)
					v42 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v42)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 556, 4))) = v16 + int32(560)
					v48 = base.I32_wrap_i64(v38)
					v50 = int64(base.Ui64(v36) >> (uint(int64(32)) % 64))
					if v50 != int64(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(32))), 0, 4))) = v48
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(46)
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = uint32(v36)
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = uint32(v50)
						v61 = int64(base.Ui64(v38) >> (uint(int64(32)) % 64))
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = uint32(v61)
						v64 = v16 + int32(44)
						v69 = F_my_snprintf(m, v64, int32(512), int32(8505050), v16+int32(16))
						mBase = m.M
						v70 = m.ExcPending
						if v70 != 0 {
							return int32(0)
						} else {
							v71 = v64
							if l5 != 0 {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
								v73 = v72
							} else {
								v73 = v42
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v73
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(8951523)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v71
							F_my_error(m, int32(1318), int32(0), v16)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								v225 = v42
								m.G0 = v16 + int32(576)
								return v225
							}
						}
					} else {
						v71 = v48
						if l5 != 0 {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
							v73 = v72
						} else {
							v73 = v42
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v73
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(8951523)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v71
						F_my_error(m, int32(1318), int32(0), v16)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							v225 = v42
							m.G0 = v16 + int32(576)
							return v225
						}
					}
				}
			}
		}
	}
}
func F__ZNK24Type_handler_blob_common25make_table_field_from_defEP11TABLE_SHAREP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK8Bit_addrPK28Column_definition_attributesj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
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
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v76 int32
	_ = v76
	var v84 int64
	_ = v84
	var v104 int32
	_ = v104
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v137 int64
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205, v205__h uint64
	_, _ = v205, v205__h
	var v206 int32
	_ = v206
	var v214 int64
	_ = v214
	var v234 int32
	_ = v234
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v267 int64
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v278 int32
	_ = v278
	var v294 int32
	_ = v294
	var v302 int32
	_ = v302
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 26, 1))))
	if v15 == int32(24) {
		v19 = F_alloc_root(m, l2, int32(208))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			m.ExcPending = 0
			m.G0 = v13
			F__ZSt9terminatev(m)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v19 == int32(0) {
				v302 = v19
			} else {
				v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 26, 1))))
				v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
				v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
				v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4)))
				v181 = int32(base.Ui32(v175)>>(uint(int32(3))%32))&int32(15) - int32(1)
				if base.Ui32(v181) <= base.Ui32(int32(8)) {
					v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 16060900, 1))))
					v185 = v184
				} else {
					v185 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(2)
				v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v188
				v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 13, 1))))
				if v192&int32(16) != 0 {
					v195 = int32(223)
				} else {
					v195 = int32(255)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v195
				if v172 != 0 {
					v200 = int32(1) << (uint(v173) % 32)
				} else {
					v200 = int32(0)
				}
				v202 = v200 & int32(255)
				v203 = int32(4)
				v204 = v13 + v203
				v205, v205__h = 0x0, 0x0
				v206 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v206
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v172
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v171
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16038456)
				v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8))) = v214
				base.Simd_p_v128_store(m, v19, int32(40), v205, v205__h)
				base.Simd_p_v128_store(m, v19, int32(56), v205, v205__h)
				base.Simd_p_v128_store(m, v19, int32(72), v205, v205__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 103, 1))) = uint8(v206)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 102, 1))) = uint8(v202)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 89, 1))) = uint8(v206)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 1))) = uint8(v170)
				base.Simd_p_v128_store(m, v19, int32(116), v205, v205__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 132, 4))) = v206
				v234 = base.B2i32(v172 == v206)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 4))) = v234
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 112, 4))) = v206
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 8))) = int64(4607182418800017408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100, 2))) = uint16(v206)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v206
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(8951523)
				if base.Ui32(v203) <= base.Ui32(v185) {
					v250 = v203
				} else {
					v250 = v185
				}
				v251 = int32(3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 4))) = base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v250<<(uint(v251)%32)))%64)) ^ int32(-1)
				v259 = int32(18519724)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 136, 4))) = v259
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16039048)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 140, 8))) = int64(1095216660481)
				v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 144, 4))) = v265
				v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 136, 8))) = v267
				v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
				v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 152, 4))) = v259
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 148, 4))) = v185
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16039644)
				base.Simd_p_v128_store(m, v19, int32(156), v205, v205__h)
				v278 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 172, 2))) = uint16(v278)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 176, 4))) = v259
				base.Simd_p_v128_store(m, v19, int32(180), v205, v205__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 196, 2))) = uint16(v278)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 4))) = v270<<(uint(v251)%32)&int32(128) | v234 | int32(16)
				v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 608, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 608, 4))) = v294 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 200, 4))) = int32(18549136)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16055636)
				v302 = v19
			}
			m.G0 = v13 + int32(16)
			return v302
		}
	} else {
		v30 = F_alloc_root(m, l2, int32(200))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			m.ExcPending = 0
			m.G0 = v13
			F__ZSt9terminatev(m)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v30 == int32(0) {
				v302 = v30
			} else {
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 26, 1))))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4)))
				v51 = int32(base.Ui32(v45)>>(uint(int32(3))%32))&int32(15) - int32(1)
				if base.Ui32(v51) <= base.Ui32(int32(8)) {
					v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16060900, 1))))
					v55 = v54
				} else {
					v55 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(2)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v58
				v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 13, 1))))
				if v62&int32(16) != 0 {
					v65 = int32(223)
				} else {
					v65 = int32(255)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v65
				if v42 != 0 {
					v70 = int32(1) << (uint(v43) % 32)
				} else {
					v70 = int32(0)
				}
				v72 = v70 & int32(255)
				v73 = int32(4)
				v74 = v13 + v73
				v75, v75__h = 0x0, 0x0
				v76 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4))) = v76
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v42
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v41
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16038456)
				v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 8))) = v84
				base.Simd_p_v128_store(m, v30, int32(40), v75, v75__h)
				base.Simd_p_v128_store(m, v30, int32(56), v75, v75__h)
				base.Simd_p_v128_store(m, v30, int32(72), v75, v75__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 103, 1))) = uint8(v76)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 102, 1))) = uint8(v72)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 89, 1))) = uint8(v76)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 88, 1))) = uint8(v40)
				base.Simd_p_v128_store(m, v30, int32(116), v75, v75__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 132, 4))) = v76
				v104 = base.B2i32(v42 == v76)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 96, 4))) = v104
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 112, 4))) = v76
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 104, 8))) = int64(4607182418800017408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100, 2))) = uint16(v76)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 36, 4))) = v76
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4))) = int32(8951523)
				if base.Ui32(v73) <= base.Ui32(v55) {
					v120 = v73
				} else {
					v120 = v55
				}
				v121 = int32(3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 92, 4))) = base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v120<<(uint(v121)%32)))%64)) ^ int32(-1)
				v129 = int32(18519724)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 136, 4))) = v129
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16039048)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 140, 8))) = int64(1095216660481)
				v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 144, 4))) = v135
				v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 136, 8))) = v137
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 152, 4))) = v129
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 148, 4))) = v55
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16039644)
				base.Simd_p_v128_store(m, v30, int32(156), v75, v75__h)
				v148 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 172, 2))) = uint16(v148)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 176, 4))) = v129
				base.Simd_p_v128_store(m, v30, int32(180), v75, v75__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 196, 2))) = uint16(v148)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 96, 4))) = v140<<(uint(v121)%32)&int32(128) | v104 | int32(16)
				v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 608, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 608, 4))) = v164 + int32(1)
				v302 = v30
			}
			m.G0 = v13 + int32(16)
			return v302
		}
	}
}
func F__ZNK24Type_handler_date_common13default_valueEv(m *base.Module, l0 int32) int32 {
	return int32(18768132)
}
func F__ZNK24Type_handler_date_common20create_typecast_itemEP3THDP4ItemRK20Type_cast_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int64
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(128))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			v19 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 1))) = uint8(v19)
			v25 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v18 + int32(88)
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v37 = v35 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v37)
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16671552)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v39)
		} else {
		}
		return v8
	}
}
func F__ZNK24Type_handler_date_common31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 8))) = int64(10)
	return int32(0)
}
func F__ZNK24Type_handler_date_common32Item_func_min_max_fix_attributesEP3THDP17Item_func_min_maxPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 8))) = int64(10)
	if l4 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	if v14&int32(1) != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v20 = l3
	v21 = l4
	goto L4
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 92, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v22)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	v41 = v39 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))) = uint16(v41)
	goto L1
L6:
	;
	return int32(0)
L7:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 56, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v25)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	if v31 == int32(5) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v38 = v21 - int32(1)
	if v38 != 0 {
		v20 = v20 + int32(4)
		v21 = v38
		goto L4
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L5
L12:
	;
	goto L1
}
func F__ZNK24Type_handler_real_result25make_packed_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 float64
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v55 int64
	_ = v55
	var v69 int64
	_ = v69
	var v76 int64
	_ = v76
	var v79 int64
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 208, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) float64)(m, l2)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
		if v16&int32(1) != 0 {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
			if v19 == int32(1) {
				v22 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v22)
				return v22
			} else {
				v26 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v26)
				v30 = l1 + v26
				if base.F64_eq(v12, float64(0)) != 0 {
					v33 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1, 4))) = v33
					v35 = int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v35)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v33
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
					return v39
				} else {
					v41 = base.I64_reinterpret_f64(v12)
					v42 = int64(56)
					v44 = int64(65280)
					v46 = int64(40)
					v49 = int64(16711680)
					v51 = int64(24)
					v53 = int64(4278190080)
					v55 = int64(8)
					v69 = int64(base.Ui64(v41) >> (uint(v42) % 64))
					v76 = v41<<(uint(v42)%64) | v41&v44<<(uint(v46)%64) | (v41&v49<<(uint(v51)%64) | v41&v53<<(uint(v55)%64)) | (int64(base.Ui64(v41)>>(uint(v55)%64))&v53 | int64(base.Ui64(v41)>>(uint(v51)%64))&v49 | (v69 | int64(base.Ui64(v41)>>(uint(v46)%64))&v44))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8))) = v76
					v79 = int64(base.Ui64(v76) >> (uint(v55) % 64))
					v81 = base.I32_extend8_s(base.I32_wrap_i64(v69))
					if v81 < int32(0) {
						v84 = int32(-1)
						v85 = v81 ^ v84
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v85)
						v91 = base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(56))%64))) ^ v84
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 7, 1))) = uint8(v91)
						v97 = base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(48))%64))) ^ v84
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 6, 1))) = uint8(v97)
						v103 = base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(40))%64))) ^ v84
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 5, 1))) = uint8(v103)
						v107 = base.I32_wrap_i64(v76)
						v110 = int32(1)
						v123 = int32(0)
						__sv5, __sv5__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(v79))
						__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, v110, int32(base.Ui32(v107)>>(uint(int32(16))%32)))
						__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(2), int32(base.Ui32(v107)>>(uint(int32(24))%32)))
						__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(32))%64))))
						__sv1, __sv1__h = base.Simd_p_v128_not(__sv2, __sv2__h)
						base.Simd_p_v128_store32_lane(m, v30, v110, v123, __sv1, __sv1__h)
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
						return v125
					} else {
						v131 = int32(8)
						v135 = base.I32_wrap_i64(v79)&int32(255) | base.I32_wrap_i64(v76)<<(uint(v131)%32) - int32(32752)
						v142 = v135<<(uint(v131)%32) | int32(base.Ui32(v135&int32(65280))>>(uint(v131)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))) = uint16(v142)
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
						return v144
					}
				}
			}
		} else {
			v30 = l1
			if base.F64_eq(v12, float64(0)) != 0 {
				v33 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1, 4))) = v33
				v35 = int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v35)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v33
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
				return v39
			} else {
				v41 = base.I64_reinterpret_f64(v12)
				v42 = int64(56)
				v44 = int64(65280)
				v46 = int64(40)
				v49 = int64(16711680)
				v51 = int64(24)
				v53 = int64(4278190080)
				v55 = int64(8)
				v69 = int64(base.Ui64(v41) >> (uint(v42) % 64))
				v76 = v41<<(uint(v42)%64) | v41&v44<<(uint(v46)%64) | (v41&v49<<(uint(v51)%64) | v41&v53<<(uint(v55)%64)) | (int64(base.Ui64(v41)>>(uint(v55)%64))&v53 | int64(base.Ui64(v41)>>(uint(v51)%64))&v49 | (v69 | int64(base.Ui64(v41)>>(uint(v46)%64))&v44))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8))) = v76
				v79 = int64(base.Ui64(v76) >> (uint(v55) % 64))
				v81 = base.I32_extend8_s(base.I32_wrap_i64(v69))
				if v81 < int32(0) {
					v84 = int32(-1)
					v85 = v81 ^ v84
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v85)
					v91 = base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(56))%64))) ^ v84
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 7, 1))) = uint8(v91)
					v97 = base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(48))%64))) ^ v84
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 6, 1))) = uint8(v97)
					v103 = base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(40))%64))) ^ v84
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 5, 1))) = uint8(v103)
					v107 = base.I32_wrap_i64(v76)
					v110 = int32(1)
					v123 = int32(0)
					__sv10, __sv10__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(v79))
					__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, v110, int32(base.Ui32(v107)>>(uint(int32(16))%32)))
					__sv8, __sv8__h = base.Simd_p_i8x16_replace_lane(__sv9, __sv9__h, int32(2), int32(base.Ui32(v107)>>(uint(int32(24))%32)))
					__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(32))%64))))
					__sv6, __sv6__h = base.Simd_p_v128_not(__sv7, __sv7__h)
					base.Simd_p_v128_store32_lane(m, v30, v110, v123, __sv6, __sv6__h)
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
					return v125
				} else {
					v131 = int32(8)
					v135 = base.I32_wrap_i64(v79)&int32(255) | base.I32_wrap_i64(v76)<<(uint(v131)%32) - int32(32752)
					v142 = v135<<(uint(v131)%32) | int32(base.Ui32(v135&int32(65280))>>(uint(v131)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))) = uint16(v142)
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
					return v144
				}
			}
		}
	}
}
func F__ZNK24Type_handler_real_result32Item_func_abs_fix_length_and_decEP13Item_func_abs(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(18767672)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v8)
	if base.Ui32(int32(31)) <= base.Ui32(v8) {
		v15 = int32(23)
	} else {
		v15 = v8 + int32(17)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v18)
	return int32(0)
}
func F__ZNK24Type_handler_real_result35Item_func_signed_fix_length_and_decEP16Item_func_signed(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v8 int64
	_ = v8
	var v13 int32
	_ = v13
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v6 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4))))
	v8 = v6 * int64(20)
	if base.I32_wrap_i64(int64(base.Ui64(v8)>>(uint(int64(32))%64))) != 0 {
		v13 = int32(-1)
	} else {
		v13 = base.I32_wrap_i64(v8)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v13
	return int32(0)
}
func F__ZNK24Type_handler_real_result39Column_definition_attributes_frm_unpackEP28Column_definition_attributesP11TABLE_SHAREPKhP34st_mysql_const_unsigned_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	v6 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 3, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v6
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 10, 1))))
	v14 = int32(base.Ui32(v8)>>(uint(int32(8))%32)) & int32(63)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))) = uint16(v14)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v8 & int32(49407)
	v20 = v10 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 26, 1))) = uint8(v20)
	v22 = F__ZN28Column_definition_attributes18frm_unpack_charsetEP11TABLE_SHAREPKh(m, l1, l2, l3)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		return v22
	}
}
func F__ZNK24Type_handler_time_common18Item_decimal_scaleEPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
	if base.Ui32(int32(39)) <= base.Ui32(v4) {
		v7 = int32(6)
	} else {
		v7 = v4
	}
	return v7
}
func F__ZNK24Type_handler_time_common19create_literal_itemEP3THDPKcmPK15charset_info_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v23 int64
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int64
	_ = v36
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v75 int32
	_ = v75
	var v77, v77__h uint64
	_, _ = v77, v77__h
	var v79, v79__h uint64
	_, _ = v79, v79__h
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
	if v23&int64(17179869184) == int64(0) {
		v28 = int32(36)
	} else {
		v28 = int32(68)
	}
	v29 = F__ZN8Temporal31str_to_datetime_or_date_or_timeEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m, v13+int32(-56), l1, v13+int32(-20), l2, l3, l4, v28)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		return int32(0)
	} else {
		if v29 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = int32(-2)
			v92 = int32(0)
			v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
			F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b(m, l1, v92, l2, l3, l4, v98, int32(8777460), l5)
			mBase = m.M
			v101 = m.ExcPending
			if v101 != 0 {
				return int32(0)
			} else {
				m.G0 = v15 - int32(-64)
				return v92
			}
		} else {
			v36 = base.I64_extend_i32_u(v28)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = v36
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 8))) = v36
			F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE(m, v13+int32(-56), l1, v13+int32(-20), v15)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				v45 = int32(0)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
				if v46 != int32(2) {
					v92 = v45
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
					F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b(m, l1, v92, l2, l3, l4, v98, int32(8777460), l5)
					mBase = m.M
					v101 = m.ExcPending
					if v101 != 0 {
						return int32(0)
					} else {
						m.G0 = v15 - int32(-64)
						return v92
					}
				} else {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
					if v49&int32(-17) != 0 {
						v92 = v45
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
						F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b(m, l1, v92, l2, l3, l4, v98, int32(8777460), l5)
						mBase = m.M
						v101 = m.ExcPending
						if v101 != 0 {
							return int32(0)
						} else {
							m.G0 = v15 - int32(-64)
							return v92
						}
					} else {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v54 = F_alloc_root(m, v52, int32(120))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							m.ExcPending = 0
							m.G0 = v15
							F__ZSt9terminatev(m)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v54 == int32(0) {
								v92 = v45
							} else {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4)))
								v65 = F__ZN4ItemC2EP3THD(m, v54, l1)
								mBase = m.M
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4))) = int32(18519836)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 2))) = uint16(v64)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = int32(16286792)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 80, 4))) = int32(16287668)
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
								v77, v77__h = base.Simd_p_v128_load_rng(m, v15, int32(24), int32(8), int32(32))
								v79, v79__h = base.Simd_p_v128_load_nc(m, v15, int32(8))
								v81 = v64 & int32(65535)
								if v81 != 0 {
									v85 = v81 + int32(11)
								} else {
									v85 = int32(10)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v85
								base.Simd_p_v128_store(m, v65, int32(84), v79, v79__h)
								base.Simd_p_v128_store(m, v65, int32(100), v77, v77__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 116, 4))) = v75
								v92 = v65
							}
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
							F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b(m, l1, v92, l2, l3, l4, v98, int32(8777460), l5)
							mBase = m.M
							v101 = m.ExcPending
							if v101 != 0 {
								return int32(0)
							} else {
								m.G0 = v15 - int32(-64)
								return v92
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK24Type_handler_time_common25Item_func_between_val_intEP17Item_func_between(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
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
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int64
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
	var v34 int64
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
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v76 int64
	_ = v76
	v8 = m.G1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 340, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32, int32) int64)(m, v13, v11)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int64(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v22)
		if v22 != 0 {
			v76 = int64(0)
			return v76
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 340, 4)))
			v28 = m.T0[v27].(func(*base.Module, int32, int32) int64)(m, v25, v11)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int64(0)
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 340, 4)))
				v34 = m.T0[v33].(func(*base.Module, int32, int32) int64)(m, v31, v11)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int64(0)
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 74, 1))))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 74, 1))))
					if v40 == int32(0) {
						if v38&int32(1) != 0 {
							v60 = base.B2i32(v28 <= v16)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v60)
							if v60 == int32(0) {
								v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
								v68 = v66
							} else {
								v68 = int32(0)
							}
						} else {
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
							v68 = base.B2i32(v45 != base.B2i32(v16 <= v34)&base.B2i32(v28 <= v16))
						}
					} else {
						if v38&int32(1) != 0 {
							v52 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v52)
							v68 = int32(0)
						} else {
							v55 = base.B2i32(v16 <= v34)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v55)
							if v55 == int32(0) {
								v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
								v68 = v66
							} else {
								v68 = int32(0)
							}
						}
					}
					v76 = base.I64_extend_i32_u(v68) & int64(1)
					return v76
				}
			}
		}
	}
}
func F__ZNK24Type_handler_time_common26Item_func_min_max_val_realEP17Item_func_min_max(m *base.Module, l0 int32, l1 int32) float64 {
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
	var v15 int64
	_ = v15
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
	var v36 int64
	_ = v36
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v69 float64
	_ = v69
	var v71 float64
	_ = v71
	var v75 float64
	_ = v75
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1880, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4))) = int32(0)
	if v15&int64(17179869184) == int64(0) {
		v27 = int32(33554468)
	} else {
		v27 = int32(33554500)
	}
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 332, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v14, v7+int32(-48), v27)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		return float64(0)
	} else {
		if v30 != 0 {
			v75 = float64(0)
			m.G0 = v9 - int32(-64)
			return v75
		} else {
			v36 = base.I64_extend_i32_u(v27) | int64(4294967296)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v36
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 8))) = v36
			F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE(m, v7+int32(-48), v14, v7+int32(-12), v7+int32(-56))
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return float64(0)
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
				if v48 != int32(2) {
					v75 = float64(0)
				} else {
					v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
					v53 = v7 + int32(-48)
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
					v69 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v64), float64(1e+06)), base.F64_convert_i64_u(base.I64_extend_i32_u(v54+(v55*int32(100)+v58*int32(10000)))))
					if v51 != 0 {
						v71 = base.F64_neg(v69)
					} else {
						v71 = v69
					}
					v75 = v71
				}
				m.G0 = v9 - int32(-64)
				return v75
			}
		}
	}
}
func F__ZNK24Type_handler_time_common39Column_definition_attributes_frm_unpackEP28Column_definition_attributesP11TABLE_SHAREPKhP34st_mysql_const_unsigned_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZN28Column_definition_attributes28frm_unpack_temporal_with_decEP11TABLE_SHAREjPKh(m, l1, l2, int32(10), l3)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
