package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z22create_default_definerP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(20))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 == int32(0) {
			v33 = int32(0)
			m.G0 = v7 + int32(16)
			return v33
		} else {
			if l1 != 0 {
				v20 = int32(2)
			} else {
				v20 = int32(1)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16252, 4))) = v20
			F__Z19get_default_definerP3THDP8LEX_USERb(m, l0, v11, l1)
			mBase = m.M
			if l1 == int32(0) {
				v33 = v11
				m.G0 = v7 + int32(16)
				return v33
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				if v25 != 0 {
					v33 = v11
					m.G0 = v7 + int32(16)
					return v33
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8776401)
					v28 = int32(0)
					F_my_error(m, int32(1959), v28, v7)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						v33 = v28
						m.G0 = v7 + int32(16)
						return v33
					}
				}
			}
		}
	}
}
func F__Z22eval_node_free_val_bufPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v25 int32
	_ = v25
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(32))), 0, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v5 == int32(0) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8710552), int32(8704180), int32(113))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v5 == int32(0) {
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v11 == int32(0) {
				} else {
					v15 = F_malloc_usable_size(m, v5)
					mBase = m.M
					v18 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v15))
				}
			}
			F_dlfree(m, v5)
			mBase = m.M
			return
		}
	} else {
		return
	}
}
func F__Z22init_global_user_statsv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v1 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396052, 0, 4)))
	v12 = F_my_hash_init2(m, v1, int32(27499152), v1, int32(18483136), v6, v1, v1, int32(11813), int32(663), v1)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		return
	}
}
func F__Z22os_file_get_last_errorbb(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	v5 = m.G0
	v7 = v5 - int32(160)
	m.G0 = v7
	v9 = m.G1
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4))) = v10
	if v10 == int32(0) {
		v207 = int32(0)
		m.G0 = v7 + int32(160)
		return v207
	} else {
		if l0 != 0 {
			base.MemoryFill(m, v7+int32(12), int32(0), int32(140))
			v26 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v7+int32(12))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v180 = m.ExcPending
				if v180 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8918916)
				v32 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v26, v7+int32(156))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v180 = m.ExcPending
					if v180 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v36 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v32, v7+int32(152))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v180 = m.ExcPending
						if v180 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8840011)
						v42 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v36, v7+int32(156))
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v180 = m.ExcPending
							if v180 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F__ZN2ib5errorD2Ev(m, v26)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v180 = m.ExcPending
								if v180 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
								if v46 == int32(2) {
									v50 = v7 + int32(12)
									base.MemoryFill(m, v50, int32(0), int32(140))
									v56 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v50)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v180 = m.ExcPending
										if v180 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8826511)
										v62 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v56, v7+int32(156))
										mBase = m.M
										v63 = m.ExcPending
										if v63 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v180 = m.ExcPending
											if v180 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											F__ZN2ib5errorD2Ev(m, v56)
											mBase = m.M
											v65 = m.ExcPending
											if v65 != 0 {
												m.ExcPending = 0
												m.G0 = v7
												F__ZSt9terminatev(m)
												mBase = m.M
												v180 = m.ExcPending
												if v180 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
												v187 = v185
												switch v187 - int32(2) {
												case 0:
													v207 = int32(81)
												default:
													v207 = v187 + int32(200)
												case 4:
													v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
													if v195 == int32(0) {
														v207 = v187 + int32(200)
													} else {
														v207 = int32(75)
													}
												case 18:
													v207 = int32(73)
												case 25:
													v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
													if v200 == int32(0) {
														v207 = v187 + int32(200)
													} else {
														v207 = int32(79)
													}
												case 29, 52, 61, 73:
													v207 = int32(74)
												case 42:
													v207 = int32(71)
												case 49:
													v207 = int32(72)
												}
												m.G0 = v7 + int32(160)
												return v207
											}
										}
									}
								} else {
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
									if v69 == int32(0) {
										v73 = int32(18769992)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v73
										v76 = v73
									} else {
										v76 = v69
									}
									v78 = v46 >> (uint(int32(31)) % 32)
									v80 = v46 ^ v78 - v78
									if base.Ui32(v80) <= base.Ui32(int32(79)) {
										v84 = v80
									} else {
										v84 = int32(0)
									}
									v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84<<(uint(int32(1))%32))), 8390192, 2))))
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 20, 4)))
									v91 = F___lctrans_impl(m, v87+int32(8388608), v90)
									mBase = m.M
									if v91 != 0 {
										v93 = v7 + int32(12)
										base.MemoryFill(m, v93, int32(0), int32(140))
										v99 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v93)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v180 = m.ExcPending
											if v180 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8918947)
											v105 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v99, v7+int32(156))
											mBase = m.M
											v106 = m.ExcPending
											if v106 != 0 {
												m.ExcPending = 0
												m.G0 = v7
												F__ZSt9terminatev(m)
												mBase = m.M
												v180 = m.ExcPending
												if v180 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v109 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v105, v7+int32(152))
												mBase = m.M
												v110 = m.ExcPending
												if v110 != 0 {
													m.ExcPending = 0
													m.G0 = v7
													F__ZSt9terminatev(m)
													mBase = m.M
													v180 = m.ExcPending
													if v180 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8910030)
													v115 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v109, v7+int32(156))
													mBase = m.M
													v116 = m.ExcPending
													if v116 != 0 {
														m.ExcPending = 0
														m.G0 = v7
														F__ZSt9terminatev(m)
														mBase = m.M
														v180 = m.ExcPending
														if v180 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
														v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
														if v121 == int32(0) {
															v125 = int32(18769992)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v125
															v128 = v125
														} else {
															v128 = v121
														}
														v130 = v117 >> (uint(int32(31)) % 32)
														v132 = v117 ^ v130 - v130
														if base.Ui32(v132) <= base.Ui32(int32(79)) {
															v136 = v132
														} else {
															v136 = int32(0)
														}
														v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136<<(uint(int32(1))%32))), 8390192, 2))))
														v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 20, 4)))
														v143 = F___lctrans_impl(m, v139+int32(8388608), v142)
														mBase = m.M
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v143
														v147 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v115, v7+int32(8))
														mBase = m.M
														v148 = m.ExcPending
														if v148 != 0 {
															m.ExcPending = 0
															m.G0 = v7
															F__ZSt9terminatev(m)
															mBase = m.M
															v180 = m.ExcPending
															if v180 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8911146)
															v153 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v147, v7+int32(156))
															mBase = m.M
															v154 = m.ExcPending
															if v154 != 0 {
																m.ExcPending = 0
																m.G0 = v7
																F__ZSt9terminatev(m)
																mBase = m.M
																v180 = m.ExcPending
																if v180 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																F__ZN2ib5errorD2Ev(m, v99)
																mBase = m.M
																v156 = m.ExcPending
																if v156 != 0 {
																	m.ExcPending = 0
																	m.G0 = v7
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v180 = m.ExcPending
																	if v180 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v160 = v7 + int32(12)
																	base.MemoryFill(m, v160, int32(0), int32(140))
																	v166 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v160)
																	mBase = m.M
																	v167 = m.ExcPending
																	if v167 != 0 {
																		m.ExcPending = 0
																		m.G0 = v7
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v180 = m.ExcPending
																		if v180 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		v169 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v166, int32(18754360))
																		mBase = m.M
																		v170 = m.ExcPending
																		if v170 != 0 {
																			m.ExcPending = 0
																			m.G0 = v7
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v180 = m.ExcPending
																			if v180 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			F__ZN2ib4infoD2Ev(m, v166)
																			mBase = m.M
																			v182 = m.ExcPending
																			if v182 != 0 {
																				return int32(0)
																			} else {
																				v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
																				v187 = v185
																				switch v187 - int32(2) {
																				case 0:
																					v207 = int32(81)
																				default:
																					v207 = v187 + int32(200)
																				case 4:
																					v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
																					if v195 == int32(0) {
																						v207 = v187 + int32(200)
																					} else {
																						v207 = int32(75)
																					}
																				case 18:
																					v207 = int32(73)
																				case 25:
																					v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
																					if v200 == int32(0) {
																						v207 = v187 + int32(200)
																					} else {
																						v207 = int32(79)
																					}
																				case 29, 52, 61, 73:
																					v207 = int32(74)
																				case 42:
																					v207 = int32(71)
																				case 49:
																					v207 = int32(72)
																				}
																				m.G0 = v7 + int32(160)
																				return v207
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
										v160 = v7 + int32(12)
										base.MemoryFill(m, v160, int32(0), int32(140))
										v166 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v160)
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v180 = m.ExcPending
											if v180 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v169 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v166, int32(18754360))
											mBase = m.M
											v170 = m.ExcPending
											if v170 != 0 {
												m.ExcPending = 0
												m.G0 = v7
												F__ZSt9terminatev(m)
												mBase = m.M
												v180 = m.ExcPending
												if v180 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												F__ZN2ib4infoD2Ev(m, v166)
												mBase = m.M
												v182 = m.ExcPending
												if v182 != 0 {
													return int32(0)
												} else {
													v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
													v187 = v185
													switch v187 - int32(2) {
													case 0:
														v207 = int32(81)
													default:
														v207 = v187 + int32(200)
													case 4:
														v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
														if v195 == int32(0) {
															v207 = v187 + int32(200)
														} else {
															v207 = int32(75)
														}
													case 18:
														v207 = int32(73)
													case 25:
														v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
														if v200 == int32(0) {
															v207 = v187 + int32(200)
														} else {
															v207 = int32(79)
														}
													case 29, 52, 61, 73:
														v207 = int32(74)
													case 42:
														v207 = int32(71)
													case 49:
														v207 = int32(72)
													}
													m.G0 = v7 + int32(160)
													return v207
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
			if l1 != 0 {
				v187 = v10
				switch v187 - int32(2) {
				case 0:
					v207 = int32(81)
				default:
					v207 = v187 + int32(200)
				case 4:
					v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
					if v195 == int32(0) {
						v207 = v187 + int32(200)
					} else {
						v207 = int32(75)
					}
				case 18:
					v207 = int32(73)
				case 25:
					v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
					if v200 == int32(0) {
						v207 = v187 + int32(200)
					} else {
						v207 = int32(79)
					}
				case 29, 52, 61, 73:
					v207 = int32(74)
				case 42:
					v207 = int32(71)
				case 49:
					v207 = int32(72)
				}
				m.G0 = v7 + int32(160)
				return v207
			} else {
				switch v10 - int32(44) {
				case 0, 7:
					v187 = v10
					switch v187 - int32(2) {
					case 0:
						v207 = int32(81)
					default:
						v207 = v187 + int32(200)
					case 4:
						v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
						if v195 == int32(0) {
							v207 = v187 + int32(200)
						} else {
							v207 = int32(75)
						}
					case 18:
						v207 = int32(73)
					case 25:
						v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
						if v200 == int32(0) {
							v207 = v187 + int32(200)
						} else {
							v207 = int32(79)
						}
					case 29, 52, 61, 73:
						v207 = int32(74)
					case 42:
						v207 = int32(71)
					case 49:
						v207 = int32(72)
					}
					m.G0 = v7 + int32(160)
					return v207
				case 1, 2, 3, 4, 5, 6:
					base.MemoryFill(m, v7+int32(12), int32(0), int32(140))
					v26 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v7+int32(12))
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v180 = m.ExcPending
						if v180 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8918916)
						v32 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v26, v7+int32(156))
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v180 = m.ExcPending
							if v180 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v36 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v32, v7+int32(152))
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v180 = m.ExcPending
								if v180 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8840011)
								v42 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v36, v7+int32(156))
								mBase = m.M
								v43 = m.ExcPending
								if v43 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v180 = m.ExcPending
									if v180 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									F__ZN2ib5errorD2Ev(m, v26)
									mBase = m.M
									v45 = m.ExcPending
									if v45 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v180 = m.ExcPending
										if v180 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
										if v46 == int32(2) {
											v50 = v7 + int32(12)
											base.MemoryFill(m, v50, int32(0), int32(140))
											v56 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v50)
											mBase = m.M
											v57 = m.ExcPending
											if v57 != 0 {
												m.ExcPending = 0
												m.G0 = v7
												F__ZSt9terminatev(m)
												mBase = m.M
												v180 = m.ExcPending
												if v180 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8826511)
												v62 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v56, v7+int32(156))
												mBase = m.M
												v63 = m.ExcPending
												if v63 != 0 {
													m.ExcPending = 0
													m.G0 = v7
													F__ZSt9terminatev(m)
													mBase = m.M
													v180 = m.ExcPending
													if v180 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													F__ZN2ib5errorD2Ev(m, v56)
													mBase = m.M
													v65 = m.ExcPending
													if v65 != 0 {
														m.ExcPending = 0
														m.G0 = v7
														F__ZSt9terminatev(m)
														mBase = m.M
														v180 = m.ExcPending
														if v180 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
														v187 = v185
														switch v187 - int32(2) {
														case 0:
															v207 = int32(81)
														default:
															v207 = v187 + int32(200)
														case 4:
															v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
															if v195 == int32(0) {
																v207 = v187 + int32(200)
															} else {
																v207 = int32(75)
															}
														case 18:
															v207 = int32(73)
														case 25:
															v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
															if v200 == int32(0) {
																v207 = v187 + int32(200)
															} else {
																v207 = int32(79)
															}
														case 29, 52, 61, 73:
															v207 = int32(74)
														case 42:
															v207 = int32(71)
														case 49:
															v207 = int32(72)
														}
														m.G0 = v7 + int32(160)
														return v207
													}
												}
											}
										} else {
											v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
											if v69 == int32(0) {
												v73 = int32(18769992)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v73
												v76 = v73
											} else {
												v76 = v69
											}
											v78 = v46 >> (uint(int32(31)) % 32)
											v80 = v46 ^ v78 - v78
											if base.Ui32(v80) <= base.Ui32(int32(79)) {
												v84 = v80
											} else {
												v84 = int32(0)
											}
											v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84<<(uint(int32(1))%32))), 8390192, 2))))
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 20, 4)))
											v91 = F___lctrans_impl(m, v87+int32(8388608), v90)
											mBase = m.M
											if v91 != 0 {
												v93 = v7 + int32(12)
												base.MemoryFill(m, v93, int32(0), int32(140))
												v99 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v93)
												mBase = m.M
												v100 = m.ExcPending
												if v100 != 0 {
													m.ExcPending = 0
													m.G0 = v7
													F__ZSt9terminatev(m)
													mBase = m.M
													v180 = m.ExcPending
													if v180 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8918947)
													v105 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v99, v7+int32(156))
													mBase = m.M
													v106 = m.ExcPending
													if v106 != 0 {
														m.ExcPending = 0
														m.G0 = v7
														F__ZSt9terminatev(m)
														mBase = m.M
														v180 = m.ExcPending
														if v180 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v109 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v105, v7+int32(152))
														mBase = m.M
														v110 = m.ExcPending
														if v110 != 0 {
															m.ExcPending = 0
															m.G0 = v7
															F__ZSt9terminatev(m)
															mBase = m.M
															v180 = m.ExcPending
															if v180 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8910030)
															v115 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v109, v7+int32(156))
															mBase = m.M
															v116 = m.ExcPending
															if v116 != 0 {
																m.ExcPending = 0
																m.G0 = v7
																F__ZSt9terminatev(m)
																mBase = m.M
																v180 = m.ExcPending
																if v180 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
																v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
																if v121 == int32(0) {
																	v125 = int32(18769992)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v125
																	v128 = v125
																} else {
																	v128 = v121
																}
																v130 = v117 >> (uint(int32(31)) % 32)
																v132 = v117 ^ v130 - v130
																if base.Ui32(v132) <= base.Ui32(int32(79)) {
																	v136 = v132
																} else {
																	v136 = int32(0)
																}
																v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136<<(uint(int32(1))%32))), 8390192, 2))))
																v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 20, 4)))
																v143 = F___lctrans_impl(m, v139+int32(8388608), v142)
																mBase = m.M
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v143
																v147 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v115, v7+int32(8))
																mBase = m.M
																v148 = m.ExcPending
																if v148 != 0 {
																	m.ExcPending = 0
																	m.G0 = v7
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v180 = m.ExcPending
																	if v180 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8911146)
																	v153 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v147, v7+int32(156))
																	mBase = m.M
																	v154 = m.ExcPending
																	if v154 != 0 {
																		m.ExcPending = 0
																		m.G0 = v7
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v180 = m.ExcPending
																		if v180 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		F__ZN2ib5errorD2Ev(m, v99)
																		mBase = m.M
																		v156 = m.ExcPending
																		if v156 != 0 {
																			m.ExcPending = 0
																			m.G0 = v7
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v180 = m.ExcPending
																			if v180 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			v160 = v7 + int32(12)
																			base.MemoryFill(m, v160, int32(0), int32(140))
																			v166 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v160)
																			mBase = m.M
																			v167 = m.ExcPending
																			if v167 != 0 {
																				m.ExcPending = 0
																				m.G0 = v7
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v180 = m.ExcPending
																				if v180 != 0 {
																					return int32(0)
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				v169 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v166, int32(18754360))
																				mBase = m.M
																				v170 = m.ExcPending
																				if v170 != 0 {
																					m.ExcPending = 0
																					m.G0 = v7
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v180 = m.ExcPending
																					if v180 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					F__ZN2ib4infoD2Ev(m, v166)
																					mBase = m.M
																					v182 = m.ExcPending
																					if v182 != 0 {
																						return int32(0)
																					} else {
																						v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
																						v187 = v185
																						switch v187 - int32(2) {
																						case 0:
																							v207 = int32(81)
																						default:
																							v207 = v187 + int32(200)
																						case 4:
																							v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
																							if v195 == int32(0) {
																								v207 = v187 + int32(200)
																							} else {
																								v207 = int32(75)
																							}
																						case 18:
																							v207 = int32(73)
																						case 25:
																							v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
																							if v200 == int32(0) {
																								v207 = v187 + int32(200)
																							} else {
																								v207 = int32(79)
																							}
																						case 29, 52, 61, 73:
																							v207 = int32(74)
																						case 42:
																							v207 = int32(71)
																						case 49:
																							v207 = int32(72)
																						}
																						m.G0 = v7 + int32(160)
																						return v207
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
												v160 = v7 + int32(12)
												base.MemoryFill(m, v160, int32(0), int32(140))
												v166 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v160)
												mBase = m.M
												v167 = m.ExcPending
												if v167 != 0 {
													m.ExcPending = 0
													m.G0 = v7
													F__ZSt9terminatev(m)
													mBase = m.M
													v180 = m.ExcPending
													if v180 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v169 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v166, int32(18754360))
													mBase = m.M
													v170 = m.ExcPending
													if v170 != 0 {
														m.ExcPending = 0
														m.G0 = v7
														F__ZSt9terminatev(m)
														mBase = m.M
														v180 = m.ExcPending
														if v180 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														F__ZN2ib4infoD2Ev(m, v166)
														mBase = m.M
														v182 = m.ExcPending
														if v182 != 0 {
															return int32(0)
														} else {
															v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
															v187 = v185
															switch v187 - int32(2) {
															case 0:
																v207 = int32(81)
															default:
																v207 = v187 + int32(200)
															case 4:
																v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
																if v195 == int32(0) {
																	v207 = v187 + int32(200)
																} else {
																	v207 = int32(75)
																}
															case 18:
																v207 = int32(73)
															case 25:
																v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
																if v200 == int32(0) {
																	v207 = v187 + int32(200)
																} else {
																	v207 = int32(79)
																}
															case 29, 52, 61, 73:
																v207 = int32(74)
															case 42:
																v207 = int32(71)
															case 49:
																v207 = int32(72)
															}
															m.G0 = v7 + int32(160)
															return v207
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
				default:
					if v10 == int32(20) {
						v187 = v10
						switch v187 - int32(2) {
						case 0:
							v207 = int32(81)
						default:
							v207 = v187 + int32(200)
						case 4:
							v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
							if v195 == int32(0) {
								v207 = v187 + int32(200)
							} else {
								v207 = int32(75)
							}
						case 18:
							v207 = int32(73)
						case 25:
							v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
							if v200 == int32(0) {
								v207 = v187 + int32(200)
							} else {
								v207 = int32(79)
							}
						case 29, 52, 61, 73:
							v207 = int32(74)
						case 42:
							v207 = int32(71)
						case 49:
							v207 = int32(72)
						}
						m.G0 = v7 + int32(160)
						return v207
					} else {
						base.MemoryFill(m, v7+int32(12), int32(0), int32(140))
						v26 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v7+int32(12))
						mBase = m.M
						v27 = m.ExcPending
						if v27 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v180 = m.ExcPending
							if v180 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8918916)
							v32 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v26, v7+int32(156))
							mBase = m.M
							v33 = m.ExcPending
							if v33 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v180 = m.ExcPending
								if v180 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v36 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v32, v7+int32(152))
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v180 = m.ExcPending
									if v180 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8840011)
									v42 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v36, v7+int32(156))
									mBase = m.M
									v43 = m.ExcPending
									if v43 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v180 = m.ExcPending
										if v180 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										F__ZN2ib5errorD2Ev(m, v26)
										mBase = m.M
										v45 = m.ExcPending
										if v45 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v180 = m.ExcPending
											if v180 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
											if v46 == int32(2) {
												v50 = v7 + int32(12)
												base.MemoryFill(m, v50, int32(0), int32(140))
												v56 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v50)
												mBase = m.M
												v57 = m.ExcPending
												if v57 != 0 {
													m.ExcPending = 0
													m.G0 = v7
													F__ZSt9terminatev(m)
													mBase = m.M
													v180 = m.ExcPending
													if v180 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8826511)
													v62 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v56, v7+int32(156))
													mBase = m.M
													v63 = m.ExcPending
													if v63 != 0 {
														m.ExcPending = 0
														m.G0 = v7
														F__ZSt9terminatev(m)
														mBase = m.M
														v180 = m.ExcPending
														if v180 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														F__ZN2ib5errorD2Ev(m, v56)
														mBase = m.M
														v65 = m.ExcPending
														if v65 != 0 {
															m.ExcPending = 0
															m.G0 = v7
															F__ZSt9terminatev(m)
															mBase = m.M
															v180 = m.ExcPending
															if v180 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
															v187 = v185
															switch v187 - int32(2) {
															case 0:
																v207 = int32(81)
															default:
																v207 = v187 + int32(200)
															case 4:
																v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
																if v195 == int32(0) {
																	v207 = v187 + int32(200)
																} else {
																	v207 = int32(75)
																}
															case 18:
																v207 = int32(73)
															case 25:
																v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
																if v200 == int32(0) {
																	v207 = v187 + int32(200)
																} else {
																	v207 = int32(79)
																}
															case 29, 52, 61, 73:
																v207 = int32(74)
															case 42:
																v207 = int32(71)
															case 49:
																v207 = int32(72)
															}
															m.G0 = v7 + int32(160)
															return v207
														}
													}
												}
											} else {
												v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
												if v69 == int32(0) {
													v73 = int32(18769992)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v73
													v76 = v73
												} else {
													v76 = v69
												}
												v78 = v46 >> (uint(int32(31)) % 32)
												v80 = v46 ^ v78 - v78
												if base.Ui32(v80) <= base.Ui32(int32(79)) {
													v84 = v80
												} else {
													v84 = int32(0)
												}
												v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84<<(uint(int32(1))%32))), 8390192, 2))))
												v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 20, 4)))
												v91 = F___lctrans_impl(m, v87+int32(8388608), v90)
												mBase = m.M
												if v91 != 0 {
													v93 = v7 + int32(12)
													base.MemoryFill(m, v93, int32(0), int32(140))
													v99 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v93)
													mBase = m.M
													v100 = m.ExcPending
													if v100 != 0 {
														m.ExcPending = 0
														m.G0 = v7
														F__ZSt9terminatev(m)
														mBase = m.M
														v180 = m.ExcPending
														if v180 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8918947)
														v105 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v99, v7+int32(156))
														mBase = m.M
														v106 = m.ExcPending
														if v106 != 0 {
															m.ExcPending = 0
															m.G0 = v7
															F__ZSt9terminatev(m)
															mBase = m.M
															v180 = m.ExcPending
															if v180 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v109 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v105, v7+int32(152))
															mBase = m.M
															v110 = m.ExcPending
															if v110 != 0 {
																m.ExcPending = 0
																m.G0 = v7
																F__ZSt9terminatev(m)
																mBase = m.M
																v180 = m.ExcPending
																if v180 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8910030)
																v115 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v109, v7+int32(156))
																mBase = m.M
																v116 = m.ExcPending
																if v116 != 0 {
																	m.ExcPending = 0
																	m.G0 = v7
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v180 = m.ExcPending
																	if v180 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
																	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
																	if v121 == int32(0) {
																		v125 = int32(18769992)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v125
																		v128 = v125
																	} else {
																		v128 = v121
																	}
																	v130 = v117 >> (uint(int32(31)) % 32)
																	v132 = v117 ^ v130 - v130
																	if base.Ui32(v132) <= base.Ui32(int32(79)) {
																		v136 = v132
																	} else {
																		v136 = int32(0)
																	}
																	v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136<<(uint(int32(1))%32))), 8390192, 2))))
																	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 20, 4)))
																	v143 = F___lctrans_impl(m, v139+int32(8388608), v142)
																	mBase = m.M
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v143
																	v147 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v115, v7+int32(8))
																	mBase = m.M
																	v148 = m.ExcPending
																	if v148 != 0 {
																		m.ExcPending = 0
																		m.G0 = v7
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v180 = m.ExcPending
																		if v180 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(8911146)
																		v153 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v147, v7+int32(156))
																		mBase = m.M
																		v154 = m.ExcPending
																		if v154 != 0 {
																			m.ExcPending = 0
																			m.G0 = v7
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v180 = m.ExcPending
																			if v180 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			F__ZN2ib5errorD2Ev(m, v99)
																			mBase = m.M
																			v156 = m.ExcPending
																			if v156 != 0 {
																				m.ExcPending = 0
																				m.G0 = v7
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v180 = m.ExcPending
																				if v180 != 0 {
																					return int32(0)
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				v160 = v7 + int32(12)
																				base.MemoryFill(m, v160, int32(0), int32(140))
																				v166 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v160)
																				mBase = m.M
																				v167 = m.ExcPending
																				if v167 != 0 {
																					m.ExcPending = 0
																					m.G0 = v7
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v180 = m.ExcPending
																					if v180 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					v169 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v166, int32(18754360))
																					mBase = m.M
																					v170 = m.ExcPending
																					if v170 != 0 {
																						m.ExcPending = 0
																						m.G0 = v7
																						F__ZSt9terminatev(m)
																						mBase = m.M
																						v180 = m.ExcPending
																						if v180 != 0 {
																							return int32(0)
																						} else {
																							base.Wasm_trap_unreachable()
																							for {
																							}
																						}
																					} else {
																						F__ZN2ib4infoD2Ev(m, v166)
																						mBase = m.M
																						v182 = m.ExcPending
																						if v182 != 0 {
																							return int32(0)
																						} else {
																							v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
																							v187 = v185
																							switch v187 - int32(2) {
																							case 0:
																								v207 = int32(81)
																							default:
																								v207 = v187 + int32(200)
																							case 4:
																								v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
																								if v195 == int32(0) {
																									v207 = v187 + int32(200)
																								} else {
																									v207 = int32(75)
																								}
																							case 18:
																								v207 = int32(73)
																							case 25:
																								v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
																								if v200 == int32(0) {
																									v207 = v187 + int32(200)
																								} else {
																									v207 = int32(79)
																								}
																							case 29, 52, 61, 73:
																								v207 = int32(74)
																							case 42:
																								v207 = int32(71)
																							case 49:
																								v207 = int32(72)
																							}
																							m.G0 = v7 + int32(160)
																							return v207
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
													v160 = v7 + int32(12)
													base.MemoryFill(m, v160, int32(0), int32(140))
													v166 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v160)
													mBase = m.M
													v167 = m.ExcPending
													if v167 != 0 {
														m.ExcPending = 0
														m.G0 = v7
														F__ZSt9terminatev(m)
														mBase = m.M
														v180 = m.ExcPending
														if v180 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v169 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v166, int32(18754360))
														mBase = m.M
														v170 = m.ExcPending
														if v170 != 0 {
															m.ExcPending = 0
															m.G0 = v7
															F__ZSt9terminatev(m)
															mBase = m.M
															v180 = m.ExcPending
															if v180 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															F__ZN2ib4infoD2Ev(m, v166)
															mBase = m.M
															v182 = m.ExcPending
															if v182 != 0 {
																return int32(0)
															} else {
																v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
																v187 = v185
																switch v187 - int32(2) {
																case 0:
																	v207 = int32(81)
																default:
																	v207 = v187 + int32(200)
																case 4:
																	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
																	if v195 == int32(0) {
																		v207 = v187 + int32(200)
																	} else {
																		v207 = int32(75)
																	}
																case 18:
																	v207 = int32(73)
																case 25:
																	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
																	if v200 == int32(0) {
																		v207 = v187 + int32(200)
																	} else {
																		v207 = int32(79)
																	}
																case 29, 52, 61, 73:
																	v207 = int32(74)
																case 42:
																	v207 = int32(71)
																case 49:
																	v207 = int32(72)
																}
																m.G0 = v7 + int32(160)
																return v207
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
func F__Z22page_zip_calc_checksumPKvmb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v37 int32
	_ = v37
	var v39 int64
	_ = v39
	var v46 int64
	_ = v46
	var v49 int64
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v63 int32
	_ = v63
	var v66 int64
	_ = v66
	var v69 int64
	_ = v69
	var v70 int64
	_ = v70
	var v74 int32
	_ = v74
	var v76 int64
	_ = v76
	var v77 int64
	_ = v77
	var v79 int64
	_ = v79
	var v84 int64
	_ = v84
	var v91 int64
	_ = v91
	var v92 int64
	_ = v92
	var v97 int64
	_ = v97
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v110 int64
	_ = v110
	var v117 int64
	_ = v117
	var v118 int64
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int64
	_ = v125
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v255 int64
	_ = v255
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v330 int64
	_ = v330
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v342 int64
	_ = v342
	var v343 int32
	_ = v343
	var v345 int64
	_ = v345
	var v352 int64
	_ = v352
	var v355 int64
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int64
	_ = v363
	var v369 int32
	_ = v369
	var v372 int64
	_ = v372
	var v375 int64
	_ = v375
	var v376 int64
	_ = v376
	var v380 int32
	_ = v380
	var v382 int64
	_ = v382
	var v383 int64
	_ = v383
	var v385 int64
	_ = v385
	var v390 int64
	_ = v390
	var v397 int64
	_ = v397
	var v398 int64
	_ = v398
	var v403 int64
	_ = v403
	var v410 int64
	_ = v410
	var v411 int64
	_ = v411
	var v416 int64
	_ = v416
	var v423 int64
	_ = v423
	var v424 int64
	_ = v424
	var v426 int32
	_ = v426
	var v431 int64
	_ = v431
	var v444 int64
	_ = v444
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v461 int64
	_ = v461
	var v462 int32
	_ = v462
	var v464 int64
	_ = v464
	var v471 int64
	_ = v471
	var v474 int64
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int64
	_ = v482
	var v488 int32
	_ = v488
	var v491 int64
	_ = v491
	var v494 int64
	_ = v494
	var v495 int64
	_ = v495
	var v499 int32
	_ = v499
	var v501 int64
	_ = v501
	var v502 int64
	_ = v502
	var v504 int64
	_ = v504
	var v509 int64
	_ = v509
	var v516 int64
	_ = v516
	var v517 int64
	_ = v517
	var v522 int64
	_ = v522
	var v529 int64
	_ = v529
	var v530 int64
	_ = v530
	var v535 int64
	_ = v535
	var v542 int64
	_ = v542
	var v543 int64
	_ = v543
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v550 int64
	_ = v550
	var v553 int32
	_ = v553
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v603 int32
	_ = v603
	var v608 int32
	_ = v608
	var v614 int32
	_ = v614
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v627 int32
	_ = v627
	var v632 int32
	_ = v632
	var v638 int32
	_ = v638
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v651 int32
	_ = v651
	var v656 int32
	_ = v656
	var v662 int32
	_ = v662
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v679 int32
	_ = v679
	var v680 int64
	_ = v680
	var v681 int32
	_ = v681
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v726 int32
	_ = v726
	var v731 int32
	_ = v731
	var v737 int32
	_ = v737
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v754 int32
	_ = v754
	var v755 int64
	_ = v755
	var v761 int32
	_ = v761
	var v764 int32
	_ = v764
	var v767 int64
	_ = v767
	var v768 int32
	_ = v768
	var v770 int64
	_ = v770
	var v777 int64
	_ = v777
	var v780 int64
	_ = v780
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v788 int64
	_ = v788
	var v794 int32
	_ = v794
	var v797 int64
	_ = v797
	var v800 int64
	_ = v800
	var v801 int64
	_ = v801
	var v805 int32
	_ = v805
	var v807 int64
	_ = v807
	var v808 int64
	_ = v808
	var v810 int64
	_ = v810
	var v815 int64
	_ = v815
	var v822 int64
	_ = v822
	var v823 int64
	_ = v823
	var v828 int64
	_ = v828
	var v835 int64
	_ = v835
	var v836 int64
	_ = v836
	var v841 int64
	_ = v841
	var v848 int64
	_ = v848
	var v849 int64
	_ = v849
	var v851 int32
	_ = v851
	var v856 int64
	_ = v856
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v873 int64
	_ = v873
	var v874 int32
	_ = v874
	var v878 int32
	_ = v878
	var v881 int32
	_ = v881
	var v884 int32
	_ = v884
	var v887 int32
	_ = v887
	var v890 int64
	_ = v890
	var v891 int32
	_ = v891
	var v893 int64
	_ = v893
	var v900 int64
	_ = v900
	var v903 int64
	_ = v903
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v911 int64
	_ = v911
	var v917 int32
	_ = v917
	var v920 int64
	_ = v920
	var v923 int64
	_ = v923
	var v924 int64
	_ = v924
	var v928 int32
	_ = v928
	var v930 int64
	_ = v930
	var v931 int64
	_ = v931
	var v933 int64
	_ = v933
	var v938 int64
	_ = v938
	var v945 int64
	_ = v945
	var v946 int64
	_ = v946
	var v951 int64
	_ = v951
	var v958 int64
	_ = v958
	var v959 int64
	_ = v959
	var v964 int64
	_ = v964
	var v971 int64
	_ = v971
	var v972 int64
	_ = v972
	var v974 int32
	_ = v974
	var v978 int32
	_ = v978
	var v979 int64
	_ = v979
	var v982 int32
	_ = v982
	var v987 int32
	_ = v987
	var v989 int32
	_ = v989
	var v991 int32
	_ = v991
	var v995 int32
	_ = v995
	var v998 int32
	_ = v998
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1006 int32
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1025 int32
	_ = v1025
	var v1027 int32
	_ = v1027
	var v1032 int32
	_ = v1032
	var v1037 int32
	_ = v1037
	var v1043 int32
	_ = v1043
	var v1049 int32
	_ = v1049
	var v1051 int32
	_ = v1051
	var v1056 int32
	_ = v1056
	var v1061 int32
	_ = v1061
	var v1067 int32
	_ = v1067
	var v1073 int32
	_ = v1073
	var v1075 int32
	_ = v1075
	var v1080 int32
	_ = v1080
	var v1085 int32
	_ = v1085
	var v1091 int32
	_ = v1091
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1108 int32
	_ = v1108
	var v1109 int64
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1116 int32
	_ = v1116
	var v1118 int32
	_ = v1118
	var v1120 int32
	_ = v1120
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1134 int32
	_ = v1134
	var v1136 int32
	_ = v1136
	var v1138 int32
	_ = v1138
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1148 int32
	_ = v1148
	var v1150 int32
	_ = v1150
	var v1155 int32
	_ = v1155
	var v1160 int32
	_ = v1160
	var v1166 int32
	_ = v1166
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1177 int32
	_ = v1177
	var v1183 int32
	_ = v1183
	var v1184 int64
	_ = v1184
	var v1190 int32
	_ = v1190
	var v1193 int32
	_ = v1193
	var v1196 int64
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1199 int64
	_ = v1199
	var v1206 int64
	_ = v1206
	var v1209 int64
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1217 int64
	_ = v1217
	var v1223 int32
	_ = v1223
	var v1226 int64
	_ = v1226
	var v1229 int64
	_ = v1229
	var v1230 int64
	_ = v1230
	var v1234 int32
	_ = v1234
	var v1236 int64
	_ = v1236
	var v1237 int64
	_ = v1237
	var v1239 int64
	_ = v1239
	var v1244 int64
	_ = v1244
	var v1251 int64
	_ = v1251
	var v1252 int64
	_ = v1252
	var v1257 int64
	_ = v1257
	var v1264 int64
	_ = v1264
	var v1265 int64
	_ = v1265
	var v1270 int64
	_ = v1270
	var v1277 int64
	_ = v1277
	var v1278 int64
	_ = v1278
	var v1280 int32
	_ = v1280
	var v1285 int64
	_ = v1285
	var v1293 int32
	_ = v1293
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1580 int32
	_ = v1580
	var v1581 int32
	_ = v1581
	var v1584 int32
	_ = v1584
	var v1585 int32
	_ = v1585
	var v1588 int32
	_ = v1588
	var v1589 int32
	_ = v1589
	var v1592 int32
	_ = v1592
	var v1593 int32
	_ = v1593
	var v1596 int32
	_ = v1596
	var v1597 int32
	_ = v1597
	var v1601 int32
	_ = v1601
	var v1602 int32
	_ = v1602
	var v1605 int32
	_ = v1605
	var v1613 int32
	_ = v1613
	var v1614 int32
	_ = v1614
	var v1621 int32
	_ = v1621
	var v1714 int32
	_ = v1714
	var v1974 int32
	_ = v1974
	var v1976 int32
	_ = v1976
	var v1977 int32
	_ = v1977
	var v1978 int32
	_ = v1978
	var v1980 int32
	_ = v1980
	var v1984 int32
	_ = v1984
	var v1985 int32
	_ = v1985
	var v1986 int32
	_ = v1986
	var v1988 int32
	_ = v1988
	var v2034 int32
	_ = v2034
	var v2035 int32
	_ = v2035
	var v2042 int32
	_ = v2042
	var v2135 int32
	_ = v2135
	var v2136 int32
	_ = v2136
	var v2137 int32
	_ = v2137
	var v2139 int32
	_ = v2139
	var v2145 int32
	_ = v2145
	var v2147 int32
	_ = v2147
	var v2150 int32
	_ = v2150
	var v2151 int32
	_ = v2151
	var v2156 int32
	_ = v2156
	var v2157 int32
	_ = v2157
	var v2159 int32
	_ = v2159
	var v2164 int32
	_ = v2164
	var v2171 int32
	_ = v2171
	var v2172 int32
	_ = v2172
	var v2173 int32
	_ = v2173
	var v2174 int32
	_ = v2174
	var v2181 int32
	_ = v2181
	var v2182 int32
	_ = v2182
	var v2183 int32
	_ = v2183
	var v2185 int32
	_ = v2185
	var v2186 int32
	_ = v2186
	var v2187 int32
	_ = v2187
	var v2191 int32
	_ = v2191
	var v2192 int32
	_ = v2192
	var v2196 int32
	_ = v2196
	var v2197 int32
	_ = v2197
	var v2201 int32
	_ = v2201
	var v2202 int32
	_ = v2202
	var v2206 int32
	_ = v2206
	var v2207 int32
	_ = v2207
	var v2211 int32
	_ = v2211
	var v2212 int32
	_ = v2212
	var v2216 int32
	_ = v2216
	var v2217 int32
	_ = v2217
	var v2221 int32
	_ = v2221
	var v2222 int32
	_ = v2222
	var v2226 int32
	_ = v2226
	var v2227 int32
	_ = v2227
	var v2231 int32
	_ = v2231
	var v2232 int32
	_ = v2232
	var v2236 int32
	_ = v2236
	var v2237 int32
	_ = v2237
	var v2241 int32
	_ = v2241
	var v2242 int32
	_ = v2242
	var v2246 int32
	_ = v2246
	var v2247 int32
	_ = v2247
	var v2251 int32
	_ = v2251
	var v2252 int32
	_ = v2252
	var v2256 int32
	_ = v2256
	var v2257 int32
	_ = v2257
	var v2261 int32
	_ = v2261
	var v2262 int32
	_ = v2262
	var v2263 int32
	_ = v2263
	var v2265 int32
	_ = v2265
	var v2268 int32
	_ = v2268
	var v2269 int32
	_ = v2269
	var v2271 int32
	_ = v2271
	var v2272 int32
	_ = v2272
	var v2273 int32
	_ = v2273
	var v2275 int32
	_ = v2275
	var v2283 int32
	_ = v2283
	var v2284 int32
	_ = v2284
	var v2285 int32
	_ = v2285
	var v2286 int32
	_ = v2286
	var v2290 int32
	_ = v2290
	var v2291 int32
	_ = v2291
	var v2292 int32
	_ = v2292
	var v2293 int32
	_ = v2293
	var v2296 int32
	_ = v2296
	var v2297 int32
	_ = v2297
	var v2301 int32
	_ = v2301
	var v2302 int32
	_ = v2302
	var v2306 int32
	_ = v2306
	var v2307 int32
	_ = v2307
	var v2311 int32
	_ = v2311
	var v2312 int32
	_ = v2312
	var v2316 int32
	_ = v2316
	var v2317 int32
	_ = v2317
	var v2321 int32
	_ = v2321
	var v2322 int32
	_ = v2322
	var v2326 int32
	_ = v2326
	var v2327 int32
	_ = v2327
	var v2331 int32
	_ = v2331
	var v2332 int32
	_ = v2332
	var v2336 int32
	_ = v2336
	var v2337 int32
	_ = v2337
	var v2341 int32
	_ = v2341
	var v2342 int32
	_ = v2342
	var v2346 int32
	_ = v2346
	var v2347 int32
	_ = v2347
	var v2351 int32
	_ = v2351
	var v2352 int32
	_ = v2352
	var v2356 int32
	_ = v2356
	var v2357 int32
	_ = v2357
	var v2361 int32
	_ = v2361
	var v2362 int32
	_ = v2362
	var v2366 int32
	_ = v2366
	var v2367 int32
	_ = v2367
	var v2369 int32
	_ = v2369
	var v2371 int32
	_ = v2371
	var v2372 int32
	_ = v2372
	var v2373 int32
	_ = v2373
	var v2374 int32
	_ = v2374
	var v2375 int32
	_ = v2375
	var v2377 int32
	_ = v2377
	var v2383 int32
	_ = v2383
	var v2384 int32
	_ = v2384
	var v2385 int32
	_ = v2385
	var v2386 int32
	_ = v2386
	var v2390 int32
	_ = v2390
	var v2394 int32
	_ = v2394
	var v2397 int32
	_ = v2397
	var v2398 int32
	_ = v2398
	var v2400 int32
	_ = v2400
	var v2401 int32
	_ = v2401
	var v2402 int32
	_ = v2402
	var v2404 int32
	_ = v2404
	var v2405 int32
	_ = v2405
	var v2407 int32
	_ = v2407
	var v2408 int32
	_ = v2408
	var v2409 int32
	_ = v2409
	var v2410 int32
	_ = v2410
	var v2412 int32
	_ = v2412
	var v2413 int32
	_ = v2413
	var v2414 int32
	_ = v2414
	var v2416 int32
	_ = v2416
	var v2417 int32
	_ = v2417
	var v2422 int32
	_ = v2422
	var v2423 int32
	_ = v2423
	var v2425 int32
	_ = v2425
	var v2426 int32
	_ = v2426
	var v2429 int32
	_ = v2429
	var v2430 int32
	_ = v2430
	var v2433 int32
	_ = v2433
	var v2434 int32
	_ = v2434
	var v2437 int32
	_ = v2437
	var v2438 int32
	_ = v2438
	var v2441 int32
	_ = v2441
	var v2442 int32
	_ = v2442
	var v2446 int32
	_ = v2446
	var v2447 int32
	_ = v2447
	var v2450 int32
	_ = v2450
	var v2454 int32
	_ = v2454
	var v2455 int32
	_ = v2455
	var v2458 int32
	_ = v2458
	var v2459 int32
	_ = v2459
	var v2466 int32
	_ = v2466
	var v2468 int32
	_ = v2468
	var v2469 int32
	_ = v2469
	var v2471 int32
	_ = v2471
	var v2472 int32
	_ = v2472
	var v2473 int32
	_ = v2473
	var v2475 int32
	_ = v2475
	var v2476 int32
	_ = v2476
	var v2478 int32
	_ = v2478
	var v2479 int32
	_ = v2479
	var v2480 int32
	_ = v2480
	var v2481 int32
	_ = v2481
	var v2483 int32
	_ = v2483
	var v2484 int32
	_ = v2484
	var v2485 int32
	_ = v2485
	var v2487 int32
	_ = v2487
	var v2488 int32
	_ = v2488
	var v2493 int32
	_ = v2493
	var v2494 int32
	_ = v2494
	var v2496 int32
	_ = v2496
	var v2497 int32
	_ = v2497
	var v2500 int32
	_ = v2500
	var v2501 int32
	_ = v2501
	var v2504 int32
	_ = v2504
	var v2505 int32
	_ = v2505
	var v2508 int32
	_ = v2508
	var v2509 int32
	_ = v2509
	var v2512 int32
	_ = v2512
	var v2513 int32
	_ = v2513
	var v2517 int32
	_ = v2517
	var v2518 int32
	_ = v2518
	var v2521 int32
	_ = v2521
	var v2525 int32
	_ = v2525
	var v2526 int32
	_ = v2526
	var v2529 int32
	_ = v2529
	var v2530 int32
	_ = v2530
	var v2532 int32
	_ = v2532
	var v2536 int32
	_ = v2536
	var v2537 int32
	_ = v2537
	var v2551 int32
	_ = v2551
	var v2559 int32
	_ = v2559
	v7 = l0 + int32(24)
	v9 = l0 + int32(4)
	if l2 == int32(0) {
		v19 = base.I64_extend_i32_u(int32(-1))
		v20 = l0 + int32(16)
		v24 = (l0 + int32(19)) & int32(-16)
		if base.Ui32(v20) < base.Ui32(v24) {
			v124 = v9
			v125 = v19
		} else {
			if v9 == v24 {
				v124 = v9
				v125 = v19
			} else {
				v27 = int32(0)
				v30 = (v27 - v9) & int32(3)
				if v30 == v27 {
					v54 = v9
					v57 = v19
				} else {
					v33 = v9
					v36 = v19
					v37 = v30
					for {
						v39 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
						v46 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v39^v36&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
						v49 = v46 ^ int64(base.Ui64(v36)>>(uint(int64(8))%64))
						v50 = int32(1)
						v51 = v33 + v50
						v53 = v37 - v50
						if v53 != 0 {
							v33 = v51
							v36 = v49
							v37 = v53
							continue
						} else {
							break
						}
						break
					}
					v54 = v51
					v57 = v49
				}
				if base.Ui32(int32(-4)) < base.Ui32(v9-v24) {
					v124 = v24
					v125 = v57
				} else {
					v63 = v54
					v66 = v57
					for {
						v69 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
						v70 = int64(255)
						v74 = int32(2)
						v76 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v69^v66&v70)<<(uint(v74)%32))), 16320896, 4))))
						v77 = int64(8)
						v79 = v76 ^ int64(base.Ui64(v66)>>(uint(v77)%64))
						v84 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(1))), 0, 1))))
						v91 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v84^v79&v70)<<(uint(v74)%32))), 16320896, 4))))
						v92 = int64(base.Ui64(v79)>>(uint(v77)%64)) ^ v91
						v97 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v74)), 0, 1))))
						v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v97^v92&v70)<<(uint(v74)%32))), 16320896, 4))))
						v105 = int64(base.Ui64(v92)>>(uint(v77)%64)) ^ v104
						v110 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(3))), 0, 1))))
						v117 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v110^v105&v70)<<(uint(v74)%32))), 16320896, 4))))
						v118 = int64(base.Ui64(v105)>>(uint(v77)%64)) ^ v117
						v120 = v63 + int32(4)
						if v120 != v24 {
							v63 = v120
							v66 = v118
							continue
						} else {
							break
						}
						break
					}
					v124 = v24
					v125 = v118
				}
			}
		}
		v128 = v20 - v124
		if int32(16) <= v128 {
			v133 = base.I32_wrap_i64(v125)
			v135 = v124
			v137 = v20 - v124
			for {
				v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(12))), 0, 4)))
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(8))), 0, 4)))
				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(4))), 0, 4)))
				v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
				v149 = v148 ^ v133
				v150 = int32(6)
				v152 = int32(1020)
				v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v149)>>(uint(v150)%32))&v152)), 16322944, 4)))
				v155 = int32(255)
				v157 = int32(2)
				v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149&v155<<(uint(v157)%32))), 16321920, 4)))
				v161 = int32(14)
				v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v149)>>(uint(v161)%32))&v152)), 16323968, 4)))
				v167 = int32(22)
				v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v149)>>(uint(v167)%32))&v152)), 16320896, 4)))
				v173 = v147 ^ (v154 ^ v159 ^ v165 ^ v171)
				v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v173)>>(uint(v150)%32))&v152)), 16322944, 4)))
				v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173&v155<<(uint(v157)%32))), 16321920, 4)))
				v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v173)>>(uint(v161)%32))&v152)), 16323968, 4)))
				v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v173)>>(uint(v167)%32))&v152)), 16320896, 4)))
				v197 = v144 ^ (v178 ^ v183 ^ v189 ^ v195)
				v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v197)>>(uint(v150)%32))&v152)), 16322944, 4)))
				v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197&v155<<(uint(v157)%32))), 16321920, 4)))
				v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v197)>>(uint(v161)%32))&v152)), 16323968, 4)))
				v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v197)>>(uint(v167)%32))&v152)), 16320896, 4)))
				v221 = v141 ^ (v202 ^ v207 ^ v213 ^ v219)
				v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v221)>>(uint(v150)%32))&v152)), 16322944, 4)))
				v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221&v155<<(uint(v157)%32))), 16321920, 4)))
				v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v221)>>(uint(v161)%32))&v152)), 16323968, 4)))
				v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v221)>>(uint(v167)%32))&v152)), 16320896, 4)))
				v244 = v226 ^ v231 ^ v237 ^ v243
				v245 = int32(16)
				v246 = v135 + v245
				v248 = v137 - v245
				if int32(15) < v248 {
					v133 = v244
					v135 = v246
					v137 = v248
					continue
				} else {
					break
				}
				break
			}
			v254 = v246
			v255 = base.I64_extend_i32_u(v244)
			v256 = v248
		} else {
			v254 = v124
			v255 = v125
			v256 = v128
		}
		if int32(8) <= v256 {
			v262 = base.I32_wrap_i64(v255)
			v264 = v254
			v266 = v20 - v254
			for {
				v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(4))), 0, 4)))
				v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
				v272 = v271 ^ v262
				v273 = int32(6)
				v275 = int32(1020)
				v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v272)>>(uint(v273)%32))&v275)), 16322944, 4)))
				v278 = int32(255)
				v280 = int32(2)
				v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272&v278<<(uint(v280)%32))), 16321920, 4)))
				v284 = int32(14)
				v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v272)>>(uint(v284)%32))&v275)), 16323968, 4)))
				v290 = int32(22)
				v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v272)>>(uint(v290)%32))&v275)), 16320896, 4)))
				v296 = v270 ^ (v277 ^ v282 ^ v288 ^ v294)
				v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v296)>>(uint(v273)%32))&v275)), 16322944, 4)))
				v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296&v278<<(uint(v280)%32))), 16321920, 4)))
				v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v296)>>(uint(v284)%32))&v275)), 16323968, 4)))
				v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v296)>>(uint(v290)%32))&v275)), 16320896, 4)))
				v319 = v301 ^ v306 ^ v312 ^ v318
				v320 = int32(8)
				v321 = v264 + v320
				v323 = v266 - v320
				if int32(7) < v323 {
					v262 = v319
					v264 = v321
					v266 = v323
					continue
				} else {
					break
				}
				break
			}
			v329 = v321
			v330 = base.I64_extend_i32_u(v319)
		} else {
			v329 = v254
			v330 = v255
		}
		if v329 == v20 {
			v431 = v330
		} else {
			v336 = (v20 - v329) & int32(3)
			if v336 == int32(0) {
				v360 = v329
				v363 = v330
			} else {
				v339 = v329
				v342 = v330
				v343 = v336
				for {
					v345 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 1))))
					v352 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v345^v342&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
					v355 = v352 ^ int64(base.Ui64(v342)>>(uint(int64(8))%64))
					v356 = int32(1)
					v357 = v339 + v356
					v359 = v343 - v356
					if v359 != 0 {
						v339 = v357
						v342 = v355
						v343 = v359
						continue
					} else {
						break
					}
					break
				}
				v360 = v357
				v363 = v355
			}
			if base.Ui32(int32(-4)) < base.Ui32(v329-v20) {
				v431 = v363
			} else {
				v369 = v360
				v372 = v363
				for {
					v375 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))))
					v376 = int64(255)
					v380 = int32(2)
					v382 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v375^v372&v376)<<(uint(v380)%32))), 16320896, 4))))
					v383 = int64(8)
					v385 = v382 ^ int64(base.Ui64(v372)>>(uint(v383)%64))
					v390 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+int32(1))), 0, 1))))
					v397 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v390^v385&v376)<<(uint(v380)%32))), 16320896, 4))))
					v398 = int64(base.Ui64(v385)>>(uint(v383)%64)) ^ v397
					v403 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+v380)), 0, 1))))
					v410 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v403^v398&v376)<<(uint(v380)%32))), 16320896, 4))))
					v411 = int64(base.Ui64(v398)>>(uint(v383)%64)) ^ v410
					v416 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+int32(3))), 0, 1))))
					v423 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v416^v411&v376)<<(uint(v380)%32))), 16320896, 4))))
					v424 = int64(base.Ui64(v411)>>(uint(v383)%64)) ^ v423
					v426 = v369 + int32(4)
					if v426 != v20 {
						v369 = v426
						v372 = v424
						continue
					} else {
						break
					}
					break
				}
				v431 = v424
			}
		}
		v444 = base.I64_extend_i32_u(int32(-1))
		v445 = l0 + int32(26)
		v449 = (l0 + int32(39)) & int32(-16)
		if base.Ui32(v445) < base.Ui32(v449) {
			v549 = v7
			v550 = v444
		} else {
			if v7 == v449 {
				v549 = v7
				v550 = v444
			} else {
				v452 = int32(0)
				v455 = (v452 - v7) & int32(3)
				if v455 == v452 {
					v479 = v7
					v482 = v444
				} else {
					v458 = v7
					v461 = v444
					v462 = v455
					for {
						v464 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 1))))
						v471 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v464^v461&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
						v474 = v471 ^ int64(base.Ui64(v461)>>(uint(int64(8))%64))
						v475 = int32(1)
						v476 = v458 + v475
						v478 = v462 - v475
						if v478 != 0 {
							v458 = v476
							v461 = v474
							v462 = v478
							continue
						} else {
							break
						}
						break
					}
					v479 = v476
					v482 = v474
				}
				if base.Ui32(int32(-4)) < base.Ui32(v7-v449) {
					v549 = v449
					v550 = v482
				} else {
					v488 = v479
					v491 = v482
					for {
						v494 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 1))))
						v495 = int64(255)
						v499 = int32(2)
						v501 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v494^v491&v495)<<(uint(v499)%32))), 16320896, 4))))
						v502 = int64(8)
						v504 = v501 ^ int64(base.Ui64(v491)>>(uint(v502)%64))
						v509 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488+int32(1))), 0, 1))))
						v516 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v509^v504&v495)<<(uint(v499)%32))), 16320896, 4))))
						v517 = int64(base.Ui64(v504)>>(uint(v502)%64)) ^ v516
						v522 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488+v499)), 0, 1))))
						v529 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v522^v517&v495)<<(uint(v499)%32))), 16320896, 4))))
						v530 = int64(base.Ui64(v517)>>(uint(v502)%64)) ^ v529
						v535 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488+int32(3))), 0, 1))))
						v542 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v535^v530&v495)<<(uint(v499)%32))), 16320896, 4))))
						v543 = int64(base.Ui64(v530)>>(uint(v502)%64)) ^ v542
						v545 = v488 + int32(4)
						if v545 != v449 {
							v488 = v545
							v491 = v543
							continue
						} else {
							break
						}
						break
					}
					v549 = v449
					v550 = v543
				}
			}
		}
		v553 = v445 - v549
		if int32(16) <= v553 {
			v558 = base.I32_wrap_i64(v550)
			v560 = v549
			v562 = v445 - v549
			for {
				v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(12))), 0, 4)))
				v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(8))), 0, 4)))
				v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(4))), 0, 4)))
				v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 0, 4)))
				v574 = v573 ^ v558
				v575 = int32(6)
				v577 = int32(1020)
				v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v574)>>(uint(v575)%32))&v577)), 16322944, 4)))
				v580 = int32(255)
				v582 = int32(2)
				v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574&v580<<(uint(v582)%32))), 16321920, 4)))
				v586 = int32(14)
				v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v574)>>(uint(v586)%32))&v577)), 16323968, 4)))
				v592 = int32(22)
				v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v574)>>(uint(v592)%32))&v577)), 16320896, 4)))
				v598 = v572 ^ (v579 ^ v584 ^ v590 ^ v596)
				v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v598)>>(uint(v575)%32))&v577)), 16322944, 4)))
				v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598&v580<<(uint(v582)%32))), 16321920, 4)))
				v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v598)>>(uint(v586)%32))&v577)), 16323968, 4)))
				v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v598)>>(uint(v592)%32))&v577)), 16320896, 4)))
				v622 = v569 ^ (v603 ^ v608 ^ v614 ^ v620)
				v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v622)>>(uint(v575)%32))&v577)), 16322944, 4)))
				v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622&v580<<(uint(v582)%32))), 16321920, 4)))
				v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v622)>>(uint(v586)%32))&v577)), 16323968, 4)))
				v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v622)>>(uint(v592)%32))&v577)), 16320896, 4)))
				v646 = v566 ^ (v627 ^ v632 ^ v638 ^ v644)
				v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v646)>>(uint(v575)%32))&v577)), 16322944, 4)))
				v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646&v580<<(uint(v582)%32))), 16321920, 4)))
				v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v646)>>(uint(v586)%32))&v577)), 16323968, 4)))
				v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v646)>>(uint(v592)%32))&v577)), 16320896, 4)))
				v669 = v651 ^ v656 ^ v662 ^ v668
				v670 = int32(16)
				v671 = v560 + v670
				v673 = v562 - v670
				if int32(15) < v673 {
					v558 = v669
					v560 = v671
					v562 = v673
					continue
				} else {
					break
				}
				break
			}
			v679 = v671
			v680 = base.I64_extend_i32_u(v669)
			v681 = v673
		} else {
			v679 = v549
			v680 = v550
			v681 = v553
		}
		if int32(8) <= v681 {
			v687 = base.I32_wrap_i64(v680)
			v689 = v679
			v691 = v445 - v679
			for {
				v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689+int32(4))), 0, 4)))
				v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 4)))
				v697 = v696 ^ v687
				v698 = int32(6)
				v700 = int32(1020)
				v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v697)>>(uint(v698)%32))&v700)), 16322944, 4)))
				v703 = int32(255)
				v705 = int32(2)
				v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697&v703<<(uint(v705)%32))), 16321920, 4)))
				v709 = int32(14)
				v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v697)>>(uint(v709)%32))&v700)), 16323968, 4)))
				v715 = int32(22)
				v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v697)>>(uint(v715)%32))&v700)), 16320896, 4)))
				v721 = v695 ^ (v702 ^ v707 ^ v713 ^ v719)
				v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v721)>>(uint(v698)%32))&v700)), 16322944, 4)))
				v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721&v703<<(uint(v705)%32))), 16321920, 4)))
				v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v721)>>(uint(v709)%32))&v700)), 16323968, 4)))
				v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v721)>>(uint(v715)%32))&v700)), 16320896, 4)))
				v744 = v726 ^ v731 ^ v737 ^ v743
				v745 = int32(8)
				v746 = v689 + v745
				v748 = v691 - v745
				if int32(7) < v748 {
					v687 = v744
					v689 = v746
					v691 = v748
					continue
				} else {
					break
				}
				break
			}
			v754 = v746
			v755 = base.I64_extend_i32_u(v744)
		} else {
			v754 = v679
			v755 = v680
		}
		if v754 == v445 {
			v856 = v755
		} else {
			v761 = (v445 - v754) & int32(3)
			if v761 == int32(0) {
				v785 = v754
				v788 = v755
			} else {
				v764 = v754
				v767 = v755
				v768 = v761
				for {
					v770 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 0, 1))))
					v777 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v770^v767&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
					v780 = v777 ^ int64(base.Ui64(v767)>>(uint(int64(8))%64))
					v781 = int32(1)
					v782 = v764 + v781
					v784 = v768 - v781
					if v784 != 0 {
						v764 = v782
						v767 = v780
						v768 = v784
						continue
					} else {
						break
					}
					break
				}
				v785 = v782
				v788 = v780
			}
			if base.Ui32(int32(-4)) < base.Ui32(v754-v445) {
				v856 = v788
			} else {
				v794 = v785
				v797 = v788
				for {
					v800 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 1))))
					v801 = int64(255)
					v805 = int32(2)
					v807 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v800^v797&v801)<<(uint(v805)%32))), 16320896, 4))))
					v808 = int64(8)
					v810 = v807 ^ int64(base.Ui64(v797)>>(uint(v808)%64))
					v815 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794+int32(1))), 0, 1))))
					v822 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v815^v810&v801)<<(uint(v805)%32))), 16320896, 4))))
					v823 = int64(base.Ui64(v810)>>(uint(v808)%64)) ^ v822
					v828 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794+v805)), 0, 1))))
					v835 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v828^v823&v801)<<(uint(v805)%32))), 16320896, 4))))
					v836 = int64(base.Ui64(v823)>>(uint(v808)%64)) ^ v835
					v841 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794+int32(3))), 0, 1))))
					v848 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v841^v836&v801)<<(uint(v805)%32))), 16320896, 4))))
					v849 = int64(base.Ui64(v836)>>(uint(v808)%64)) ^ v848
					v851 = v794 + int32(4)
					if v851 != v445 {
						v794 = v851
						v797 = v849
						continue
					} else {
						break
					}
					break
				}
				v856 = v849
			}
		}
		v864 = int32(34)
		v865 = l0 + v864
		v873 = base.I64_extend_i32_u(int32(-1))
		v874 = v865 + (l1 - v864)
		v878 = (l0 + int32(49)) & int32(-16)
		if base.Ui32(v874) < base.Ui32(v878) {
			v978 = v865
			v979 = v873
		} else {
			if v865 == v878 {
				v978 = v865
				v979 = v873
			} else {
				v881 = int32(0)
				v884 = (v881 - v865) & int32(3)
				if v884 == v881 {
					v908 = v865
					v911 = v873
				} else {
					v887 = v865
					v890 = v873
					v891 = v884
					for {
						v893 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 0, 1))))
						v900 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v893^v890&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
						v903 = v900 ^ int64(base.Ui64(v890)>>(uint(int64(8))%64))
						v904 = int32(1)
						v905 = v887 + v904
						v907 = v891 - v904
						if v907 != 0 {
							v887 = v905
							v890 = v903
							v891 = v907
							continue
						} else {
							break
						}
						break
					}
					v908 = v905
					v911 = v903
				}
				if base.Ui32(int32(-4)) < base.Ui32(v865-v878) {
					v978 = v878
					v979 = v911
				} else {
					v917 = v908
					v920 = v911
					for {
						v923 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 0, 1))))
						v924 = int64(255)
						v928 = int32(2)
						v930 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v923^v920&v924)<<(uint(v928)%32))), 16320896, 4))))
						v931 = int64(8)
						v933 = v930 ^ int64(base.Ui64(v920)>>(uint(v931)%64))
						v938 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917+int32(1))), 0, 1))))
						v945 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v938^v933&v924)<<(uint(v928)%32))), 16320896, 4))))
						v946 = int64(base.Ui64(v933)>>(uint(v931)%64)) ^ v945
						v951 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917+v928)), 0, 1))))
						v958 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v951^v946&v924)<<(uint(v928)%32))), 16320896, 4))))
						v959 = int64(base.Ui64(v946)>>(uint(v931)%64)) ^ v958
						v964 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917+int32(3))), 0, 1))))
						v971 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v964^v959&v924)<<(uint(v928)%32))), 16320896, 4))))
						v972 = int64(base.Ui64(v959)>>(uint(v931)%64)) ^ v971
						v974 = v917 + int32(4)
						if v974 != v878 {
							v917 = v974
							v920 = v972
							continue
						} else {
							break
						}
						break
					}
					v978 = v878
					v979 = v972
				}
			}
		}
		v982 = v874 - v978
		if int32(16) <= v982 {
			v987 = base.I32_wrap_i64(v979)
			v989 = v978
			v991 = v874 - v978
			for {
				v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989+int32(12))), 0, 4)))
				v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989+int32(8))), 0, 4)))
				v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989+int32(4))), 0, 4)))
				v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989)), 0, 4)))
				v1003 = v1002 ^ v987
				v1004 = int32(6)
				v1006 = int32(1020)
				v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1003)>>(uint(v1004)%32))&v1006)), 16322944, 4)))
				v1009 = int32(255)
				v1011 = int32(2)
				v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003&v1009<<(uint(v1011)%32))), 16321920, 4)))
				v1015 = int32(14)
				v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1003)>>(uint(v1015)%32))&v1006)), 16323968, 4)))
				v1021 = int32(22)
				v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1003)>>(uint(v1021)%32))&v1006)), 16320896, 4)))
				v1027 = v1001 ^ (v1008 ^ v1013 ^ v1019 ^ v1025)
				v1032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1027)>>(uint(v1004)%32))&v1006)), 16322944, 4)))
				v1037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027&v1009<<(uint(v1011)%32))), 16321920, 4)))
				v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1027)>>(uint(v1015)%32))&v1006)), 16323968, 4)))
				v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1027)>>(uint(v1021)%32))&v1006)), 16320896, 4)))
				v1051 = v998 ^ (v1032 ^ v1037 ^ v1043 ^ v1049)
				v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1051)>>(uint(v1004)%32))&v1006)), 16322944, 4)))
				v1061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1051&v1009<<(uint(v1011)%32))), 16321920, 4)))
				v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1051)>>(uint(v1015)%32))&v1006)), 16323968, 4)))
				v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1051)>>(uint(v1021)%32))&v1006)), 16320896, 4)))
				v1075 = v995 ^ (v1056 ^ v1061 ^ v1067 ^ v1073)
				v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1075)>>(uint(v1004)%32))&v1006)), 16322944, 4)))
				v1085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075&v1009<<(uint(v1011)%32))), 16321920, 4)))
				v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1075)>>(uint(v1015)%32))&v1006)), 16323968, 4)))
				v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1075)>>(uint(v1021)%32))&v1006)), 16320896, 4)))
				v1098 = v1080 ^ v1085 ^ v1091 ^ v1097
				v1099 = int32(16)
				v1100 = v989 + v1099
				v1102 = v991 - v1099
				if int32(15) < v1102 {
					v987 = v1098
					v989 = v1100
					v991 = v1102
					continue
				} else {
					break
				}
				break
			}
			v1108 = v1100
			v1109 = base.I64_extend_i32_u(v1098)
			v1110 = v1102
		} else {
			v1108 = v978
			v1109 = v979
			v1110 = v982
		}
		if int32(8) <= v1110 {
			v1116 = base.I32_wrap_i64(v1109)
			v1118 = v1108
			v1120 = v874 - v1108
			for {
				v1124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118+int32(4))), 0, 4)))
				v1125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118)), 0, 4)))
				v1126 = v1125 ^ v1116
				v1127 = int32(6)
				v1129 = int32(1020)
				v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1126)>>(uint(v1127)%32))&v1129)), 16322944, 4)))
				v1132 = int32(255)
				v1134 = int32(2)
				v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126&v1132<<(uint(v1134)%32))), 16321920, 4)))
				v1138 = int32(14)
				v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1126)>>(uint(v1138)%32))&v1129)), 16323968, 4)))
				v1144 = int32(22)
				v1148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1126)>>(uint(v1144)%32))&v1129)), 16320896, 4)))
				v1150 = v1124 ^ (v1131 ^ v1136 ^ v1142 ^ v1148)
				v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1150)>>(uint(v1127)%32))&v1129)), 16322944, 4)))
				v1160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1150&v1132<<(uint(v1134)%32))), 16321920, 4)))
				v1166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1150)>>(uint(v1138)%32))&v1129)), 16323968, 4)))
				v1172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1150)>>(uint(v1144)%32))&v1129)), 16320896, 4)))
				v1173 = v1155 ^ v1160 ^ v1166 ^ v1172
				v1174 = int32(8)
				v1175 = v1118 + v1174
				v1177 = v1120 - v1174
				if int32(7) < v1177 {
					v1116 = v1173
					v1118 = v1175
					v1120 = v1177
					continue
				} else {
					break
				}
				break
			}
			v1183 = v1175
			v1184 = base.I64_extend_i32_u(v1173)
		} else {
			v1183 = v1108
			v1184 = v1109
		}
		if v1183 == v874 {
			v1285 = v1184
		} else {
			v1190 = (v874 - v1183) & int32(3)
			if v1190 == int32(0) {
				v1214 = v1183
				v1217 = v1184
			} else {
				v1193 = v1183
				v1196 = v1184
				v1197 = v1190
				for {
					v1199 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1193)), 0, 1))))
					v1206 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1199^v1196&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
					v1209 = v1206 ^ int64(base.Ui64(v1196)>>(uint(int64(8))%64))
					v1210 = int32(1)
					v1211 = v1193 + v1210
					v1213 = v1197 - v1210
					if v1213 != 0 {
						v1193 = v1211
						v1196 = v1209
						v1197 = v1213
						continue
					} else {
						break
					}
					break
				}
				v1214 = v1211
				v1217 = v1209
			}
			if base.Ui32(int32(-4)) < base.Ui32(v1183-v874) {
				v1285 = v1217
			} else {
				v1223 = v1214
				v1226 = v1217
				for {
					v1229 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 0, 1))))
					v1230 = int64(255)
					v1234 = int32(2)
					v1236 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1229^v1226&v1230)<<(uint(v1234)%32))), 16320896, 4))))
					v1237 = int64(8)
					v1239 = v1236 ^ int64(base.Ui64(v1226)>>(uint(v1237)%64))
					v1244 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223+int32(1))), 0, 1))))
					v1251 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1244^v1239&v1230)<<(uint(v1234)%32))), 16320896, 4))))
					v1252 = int64(base.Ui64(v1239)>>(uint(v1237)%64)) ^ v1251
					v1257 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223+v1234)), 0, 1))))
					v1264 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1257^v1252&v1230)<<(uint(v1234)%32))), 16320896, 4))))
					v1265 = int64(base.Ui64(v1252)>>(uint(v1237)%64)) ^ v1264
					v1270 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223+int32(3))), 0, 1))))
					v1277 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1270^v1265&v1230)<<(uint(v1234)%32))), 16320896, 4))))
					v1278 = int64(base.Ui64(v1265)>>(uint(v1237)%64)) ^ v1277
					v1280 = v1223 + int32(4)
					if v1280 != v874 {
						v1223 = v1280
						v1226 = v1278
						continue
					} else {
						break
					}
					break
				}
				v1285 = v1278
			}
		}
		return base.I32_wrap_i64(v431) ^ int32(-1) ^ (base.I32_wrap_i64(v856) ^ int32(-1)) ^ (base.I32_wrap_i64(v1285) ^ int32(-1))
	} else {
		v1293 = int32(0)
		if v9 != 0 {
			v1577 = int32(12)
			v1578 = v9
			v1580 = v1293
			v1581 = v1293
			for {
				v1584 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578)), 0, 1))))
				v1585 = v1580 + v1584
				v1588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578+int32(1))), 0, 1))))
				v1589 = v1585 + v1588
				v1592 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578+int32(2))), 0, 1))))
				v1593 = v1589 + v1592
				v1596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578+int32(3))), 0, 1))))
				v1597 = v1593 + v1596
				v1601 = v1597 + (v1593 + (v1589 + (v1581 + v1585)))
				v1602 = int32(4)
				v1605 = v1577 - v1602
				if v1605 != 0 {
					v1577 = v1605
					v1578 = v1578 + v1602
					v1580 = v1597
					v1581 = v1601
					continue
				} else {
					break
				}
				break
			}
			v1613 = int32(65521)
			v1614 = base.I32_rem_u_s(v1601, v1613)
			if base.Ui32(int32(65520)) < base.Ui32(v1597) {
				v1621 = v1597 - v1613
			} else {
				v1621 = v1597
			}
			v1714 = v1614<<(uint(int32(16))%32) | v1621
		} else {
			v1714 = int32(1)
		}
		if v7 != 0 {
			v1974 = v7
			v1976 = v1714 & int32(65535)
			v1977 = int32(base.Ui32(v1714) >> (uint(int32(16)) % 32))
			v1978 = int32(2)
			for {
				v1980 = int32(1)
				v1984 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1974)), 0, 1))))
				v1985 = v1976 + v1984
				v1986 = v1985 + v1977
				v1988 = v1978 - v1980
				if v1988 != 0 {
					v1974 = v1974 + v1980
					v1976 = v1985
					v1977 = v1986
					v1978 = v1988
					continue
				} else {
					break
				}
				break
			}
			v2034 = int32(65521)
			v2035 = base.I32_rem_u_s(v1986, v2034)
			if base.Ui32(int32(65520)) < base.Ui32(v1985) {
				v2042 = v1985 - v2034
			} else {
				v2042 = v1985
			}
			v2135 = v2035<<(uint(int32(16))%32) | v2042
		} else {
			v2135 = int32(1)
		}
		v2136 = int32(34)
		v2137 = l0 + v2136
		v2139 = l1 - v2136
		v2145 = v2135 & int32(65535)
		v2147 = int32(base.Ui32(v2135) >> (uint(int32(16)) % 32))
		if v2139 == int32(1) {
			v2150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2137)), 0, 1))))
			v2151 = v2145 + v2150
			if base.Ui32(int32(65520)) < base.Ui32(v2151) {
				v2156 = v2151 - int32(65521)
			} else {
				v2156 = v2151
			}
			v2157 = v2156 + v2147
			v2159 = v2157 << (uint(int32(16)) % 32)
			if base.Ui32(int32(65520)) < base.Ui32(v2157) {
				v2164 = v2159 + int32(983040)
			} else {
				v2164 = v2159
			}
			v2559 = v2164 | v2156
		} else {
			if v2137 != 0 {
				if base.Ui32(int32(16)) <= base.Ui32(v2139) {
					if base.Ui32(int32(5552)) <= base.Ui32(v2139) {
						v2171 = v2137
						v2172 = v2139
						v2173 = v2145
						v2174 = v2147
						for {
							v2181 = v2173
							v2182 = v2174
							v2183 = int32(0)
							for {
								v2185 = v2171 + v2183
								v2186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185)), 0, 1))))
								v2187 = v2181 + v2186
								v2191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(1))), 0, 1))))
								v2192 = v2187 + v2191
								v2196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(2))), 0, 1))))
								v2197 = v2192 + v2196
								v2201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(3))), 0, 1))))
								v2202 = v2197 + v2201
								v2206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(4))), 0, 1))))
								v2207 = v2202 + v2206
								v2211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(5))), 0, 1))))
								v2212 = v2207 + v2211
								v2216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(6))), 0, 1))))
								v2217 = v2212 + v2216
								v2221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(7))), 0, 1))))
								v2222 = v2217 + v2221
								v2226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(8))), 0, 1))))
								v2227 = v2222 + v2226
								v2231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(9))), 0, 1))))
								v2232 = v2227 + v2231
								v2236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(10))), 0, 1))))
								v2237 = v2232 + v2236
								v2241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(11))), 0, 1))))
								v2242 = v2237 + v2241
								v2246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(12))), 0, 1))))
								v2247 = v2242 + v2246
								v2251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(13))), 0, 1))))
								v2252 = v2247 + v2251
								v2256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(14))), 0, 1))))
								v2257 = v2252 + v2256
								v2261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2185+int32(15))), 0, 1))))
								v2262 = v2257 + v2261
								v2263 = v2187 + v2182 + v2192 + v2197 + v2202 + v2207 + v2212 + v2217 + v2222 + v2227 + v2232 + v2237 + v2242 + v2247 + v2252 + v2257 + v2262
								v2265 = v2183 + int32(16)
								if v2265 != int32(5552) {
									v2181 = v2262
									v2182 = v2263
									v2183 = v2265
									continue
								} else {
									break
								}
								break
							}
							v2268 = int32(65521)
							v2269 = base.I32_rem_u_s(v2263, v2268)
							v2271 = base.I32_rem_u_s(v2262, v2268)
							v2272 = int32(5552)
							v2273 = v2171 + v2272
							v2275 = v2172 - v2272
							if base.Ui32(int32(5551)) < base.Ui32(v2275) {
								v2171 = v2273
								v2172 = v2275
								v2173 = v2271
								v2174 = v2269
								continue
							} else {
								break
							}
							break
						}
						if v2275 == int32(0) {
							v2536 = v2271
							v2537 = v2269
						} else {
							if base.Ui32(v2275) < base.Ui32(int32(16)) {
								v2383 = v2273
								v2384 = v2275
								v2385 = v2271
								v2386 = v2269
								v2390 = v2384 & int32(3)
								if v2390 != 0 {
									v2468 = v2384
									v2469 = v2383
									v2471 = v2385
									v2472 = v2386
									v2473 = v2390
									for {
										v2475 = int32(1)
										v2476 = v2469 + v2475
										v2478 = v2468 - v2475
										v2479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2469)), 0, 1))))
										v2480 = v2471 + v2479
										v2481 = v2480 + v2472
										v2483 = v2473 - v2475
										if v2483 != 0 {
											v2468 = v2478
											v2469 = v2476
											v2471 = v2480
											v2472 = v2481
											v2473 = v2483
											continue
										} else {
											break
										}
										break
									}
									v2484 = v2478
									v2485 = v2476
									v2487 = v2480
									v2488 = v2481
								} else {
									v2484 = v2384
									v2485 = v2383
									v2487 = v2385
									v2488 = v2386
								}
								if base.Ui32(v2384) < base.Ui32(int32(4)) {
									v2525 = v2487
									v2526 = v2488
								} else {
									v2493 = v2484
									v2494 = v2485
									v2496 = v2487
									v2497 = v2488
									for {
										v2500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2494)), 0, 1))))
										v2501 = v2496 + v2500
										v2504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2494+int32(1))), 0, 1))))
										v2505 = v2501 + v2504
										v2508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2494+int32(2))), 0, 1))))
										v2509 = v2505 + v2508
										v2512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2494+int32(3))), 0, 1))))
										v2513 = v2509 + v2512
										v2517 = v2513 + (v2509 + (v2505 + (v2497 + v2501)))
										v2518 = int32(4)
										v2521 = v2493 - v2518
										if v2521 != 0 {
											v2493 = v2521
											v2494 = v2494 + v2518
											v2496 = v2513
											v2497 = v2517
											continue
										} else {
											break
										}
										break
									}
									v2525 = v2513
									v2526 = v2517
								}
							} else {
								v2283 = v2273
								v2284 = v2275
								v2285 = v2271
								v2286 = v2269
								v2290 = v2283
								v2291 = v2284
								v2292 = v2285
								v2293 = v2286
								for {
									v2296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290)), 0, 1))))
									v2297 = v2292 + v2296
									v2301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(1))), 0, 1))))
									v2302 = v2297 + v2301
									v2306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(2))), 0, 1))))
									v2307 = v2302 + v2306
									v2311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(3))), 0, 1))))
									v2312 = v2307 + v2311
									v2316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(4))), 0, 1))))
									v2317 = v2312 + v2316
									v2321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(5))), 0, 1))))
									v2322 = v2317 + v2321
									v2326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(6))), 0, 1))))
									v2327 = v2322 + v2326
									v2331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(7))), 0, 1))))
									v2332 = v2327 + v2331
									v2336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(8))), 0, 1))))
									v2337 = v2332 + v2336
									v2341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(9))), 0, 1))))
									v2342 = v2337 + v2341
									v2346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(10))), 0, 1))))
									v2347 = v2342 + v2346
									v2351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(11))), 0, 1))))
									v2352 = v2347 + v2351
									v2356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(12))), 0, 1))))
									v2357 = v2352 + v2356
									v2361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(13))), 0, 1))))
									v2362 = v2357 + v2361
									v2366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(14))), 0, 1))))
									v2367 = v2362 + v2366
									v2369 = int32(15)
									v2371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+v2369)), 0, 1))))
									v2372 = v2367 + v2371
									v2373 = v2297 + v2293 + v2302 + v2307 + v2312 + v2317 + v2322 + v2327 + v2332 + v2337 + v2342 + v2347 + v2352 + v2357 + v2362 + v2367 + v2372
									v2374 = int32(16)
									v2375 = v2290 + v2374
									v2377 = v2291 - v2374
									if base.Ui32(v2369) < base.Ui32(v2377) {
										v2290 = v2375
										v2291 = v2377
										v2292 = v2372
										v2293 = v2373
										continue
									} else {
										break
									}
									break
								}
								if v2377 == int32(0) {
									v2525 = v2372
									v2526 = v2373
								} else {
									v2383 = v2375
									v2384 = v2377
									v2385 = v2372
									v2386 = v2373
									v2390 = v2384 & int32(3)
									if v2390 != 0 {
										v2468 = v2384
										v2469 = v2383
										v2471 = v2385
										v2472 = v2386
										v2473 = v2390
										for {
											v2475 = int32(1)
											v2476 = v2469 + v2475
											v2478 = v2468 - v2475
											v2479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2469)), 0, 1))))
											v2480 = v2471 + v2479
											v2481 = v2480 + v2472
											v2483 = v2473 - v2475
											if v2483 != 0 {
												v2468 = v2478
												v2469 = v2476
												v2471 = v2480
												v2472 = v2481
												v2473 = v2483
												continue
											} else {
												break
											}
											break
										}
										v2484 = v2478
										v2485 = v2476
										v2487 = v2480
										v2488 = v2481
									} else {
										v2484 = v2384
										v2485 = v2383
										v2487 = v2385
										v2488 = v2386
									}
									if base.Ui32(v2384) < base.Ui32(int32(4)) {
										v2525 = v2487
										v2526 = v2488
									} else {
										v2493 = v2484
										v2494 = v2485
										v2496 = v2487
										v2497 = v2488
										for {
											v2500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2494)), 0, 1))))
											v2501 = v2496 + v2500
											v2504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2494+int32(1))), 0, 1))))
											v2505 = v2501 + v2504
											v2508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2494+int32(2))), 0, 1))))
											v2509 = v2505 + v2508
											v2512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2494+int32(3))), 0, 1))))
											v2513 = v2509 + v2512
											v2517 = v2513 + (v2509 + (v2505 + (v2497 + v2501)))
											v2518 = int32(4)
											v2521 = v2493 - v2518
											if v2521 != 0 {
												v2493 = v2521
												v2494 = v2494 + v2518
												v2496 = v2513
												v2497 = v2517
												continue
											} else {
												break
											}
											break
										}
										v2525 = v2513
										v2526 = v2517
									}
								}
							}
							v2529 = int32(65521)
							v2530 = base.I32_rem_u_s(v2526, v2529)
							v2532 = base.I32_rem_u_s(v2525, v2529)
							v2536 = v2532
							v2537 = v2530
						}
					} else {
						v2283 = v2137
						v2284 = v2139
						v2285 = v2145
						v2286 = v2147
						v2290 = v2283
						v2291 = v2284
						v2292 = v2285
						v2293 = v2286
						for {
							v2296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290)), 0, 1))))
							v2297 = v2292 + v2296
							v2301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(1))), 0, 1))))
							v2302 = v2297 + v2301
							v2306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(2))), 0, 1))))
							v2307 = v2302 + v2306
							v2311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(3))), 0, 1))))
							v2312 = v2307 + v2311
							v2316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(4))), 0, 1))))
							v2317 = v2312 + v2316
							v2321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(5))), 0, 1))))
							v2322 = v2317 + v2321
							v2326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(6))), 0, 1))))
							v2327 = v2322 + v2326
							v2331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(7))), 0, 1))))
							v2332 = v2327 + v2331
							v2336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(8))), 0, 1))))
							v2337 = v2332 + v2336
							v2341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(9))), 0, 1))))
							v2342 = v2337 + v2341
							v2346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(10))), 0, 1))))
							v2347 = v2342 + v2346
							v2351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(11))), 0, 1))))
							v2352 = v2347 + v2351
							v2356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(12))), 0, 1))))
							v2357 = v2352 + v2356
							v2361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(13))), 0, 1))))
							v2362 = v2357 + v2361
							v2366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+int32(14))), 0, 1))))
							v2367 = v2362 + v2366
							v2369 = int32(15)
							v2371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2290+v2369)), 0, 1))))
							v2372 = v2367 + v2371
							v2373 = v2297 + v2293 + v2302 + v2307 + v2312 + v2317 + v2322 + v2327 + v2332 + v2337 + v2342 + v2347 + v2352 + v2357 + v2362 + v2367 + v2372
							v2374 = int32(16)
							v2375 = v2290 + v2374
							v2377 = v2291 - v2374
							if base.Ui32(v2369) < base.Ui32(v2377) {
								v2290 = v2375
								v2291 = v2377
								v2292 = v2372
								v2293 = v2373
								continue
							} else {
								break
							}
							break
						}
						if v2377 == int32(0) {
							v2525 = v2372
							v2526 = v2373
						} else {
							v2383 = v2375
							v2384 = v2377
							v2385 = v2372
							v2386 = v2373
							v2390 = v2384 & int32(3)
							if v2390 != 0 {
								v2468 = v2384
								v2469 = v2383
								v2471 = v2385
								v2472 = v2386
								v2473 = v2390
								for {
									v2475 = int32(1)
									v2476 = v2469 + v2475
									v2478 = v2468 - v2475
									v2479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2469)), 0, 1))))
									v2480 = v2471 + v2479
									v2481 = v2480 + v2472
									v2483 = v2473 - v2475
									if v2483 != 0 {
										v2468 = v2478
										v2469 = v2476
										v2471 = v2480
										v2472 = v2481
										v2473 = v2483
										continue
									} else {
										break
									}
									break
								}
								v2484 = v2478
								v2485 = v2476
								v2487 = v2480
								v2488 = v2481
							} else {
								v2484 = v2384
								v2485 = v2383
								v2487 = v2385
								v2488 = v2386
							}
							if base.Ui32(v2384) < base.Ui32(int32(4)) {
								v2525 = v2487
								v2526 = v2488
							} else {
								v2493 = v2484
								v2494 = v2485
								v2496 = v2487
								v2497 = v2488
								for {
									v2500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2494)), 0, 1))))
									v2501 = v2496 + v2500
									v2504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2494+int32(1))), 0, 1))))
									v2505 = v2501 + v2504
									v2508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2494+int32(2))), 0, 1))))
									v2509 = v2505 + v2508
									v2512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2494+int32(3))), 0, 1))))
									v2513 = v2509 + v2512
									v2517 = v2513 + (v2509 + (v2505 + (v2497 + v2501)))
									v2518 = int32(4)
									v2521 = v2493 - v2518
									if v2521 != 0 {
										v2493 = v2521
										v2494 = v2494 + v2518
										v2496 = v2513
										v2497 = v2517
										continue
									} else {
										break
									}
									break
								}
								v2525 = v2513
								v2526 = v2517
							}
						}
						v2529 = int32(65521)
						v2530 = base.I32_rem_u_s(v2526, v2529)
						v2532 = base.I32_rem_u_s(v2525, v2529)
						v2536 = v2532
						v2537 = v2530
					}
					v2551 = v2537<<(uint(int32(16))%32) | v2536
					v2559 = v2551
				} else {
					if v2139 == int32(0) {
						v2454 = v2145
						v2455 = v2147
					} else {
						v2394 = v2139 & int32(3)
						if v2394 == int32(0) {
							v2413 = v2139
							v2414 = v2137
							v2416 = v2145
							v2417 = v2147
						} else {
							v2397 = v2139
							v2398 = v2137
							v2400 = v2145
							v2401 = v2147
							v2402 = v2394
							for {
								v2404 = int32(1)
								v2405 = v2398 + v2404
								v2407 = v2397 - v2404
								v2408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2398)), 0, 1))))
								v2409 = v2400 + v2408
								v2410 = v2409 + v2401
								v2412 = v2402 - v2404
								if v2412 != 0 {
									v2397 = v2407
									v2398 = v2405
									v2400 = v2409
									v2401 = v2410
									v2402 = v2412
									continue
								} else {
									break
								}
								break
							}
							v2413 = v2407
							v2414 = v2405
							v2416 = v2409
							v2417 = v2410
						}
						if base.Ui32(v2139) < base.Ui32(int32(4)) {
							v2454 = v2416
							v2455 = v2417
						} else {
							v2422 = v2413
							v2423 = v2414
							v2425 = v2416
							v2426 = v2417
							for {
								v2429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2423)), 0, 1))))
								v2430 = v2425 + v2429
								v2433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2423+int32(1))), 0, 1))))
								v2434 = v2430 + v2433
								v2437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2423+int32(2))), 0, 1))))
								v2438 = v2434 + v2437
								v2441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2423+int32(3))), 0, 1))))
								v2442 = v2438 + v2441
								v2446 = v2442 + (v2438 + (v2434 + (v2426 + v2430)))
								v2447 = int32(4)
								v2450 = v2422 - v2447
								if v2450 != 0 {
									v2422 = v2450
									v2423 = v2423 + v2447
									v2425 = v2442
									v2426 = v2446
									continue
								} else {
									break
								}
								break
							}
							v2454 = v2442
							v2455 = v2446
						}
					}
					v2458 = int32(65521)
					v2459 = base.I32_rem_u_s(v2455, v2458)
					if base.Ui32(int32(65520)) < base.Ui32(v2454) {
						v2466 = v2454 - v2458
					} else {
						v2466 = v2454
					}
					v2559 = v2459<<(uint(int32(16))%32) | v2466
				}
			} else {
				v2551 = int32(1)
				v2559 = v2551
			}
		}
		return v2559
	}
}
func F__Z22partition_key_modifiedP5TABLEPK9st_bitmap(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	v3 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	if v7 == v3 {
		v60 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v60
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 727, 1))))
	if v12 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v17 = int32(1)
	goto L5
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 432, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(36))), 0, 4)))
	v17 = v16
	goto L5
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 136, 4)))
	if v18 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v19 = m.T0[v18].(func(*base.Module) int32)(m)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v26 == int32(0) {
		v60 = v3
		goto L1
	} else {
		goto L12
	}
L9:
	;
	return int32(0)
L10:
	;
	if v19&int32(2) != 0 {
		v60 = v3
		goto L1
	} else {
		goto L11
	}
L11:
	;
	goto L8
L12:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v32 = v26
	v34 = v25 + int32(4)
	goto L13
L13:
	;
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100, 2))))
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(base.Ui32(v39)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	v50 = base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(v39))%64)&v47 != int64(0))
	if int64(1)<<(uint(base.I64_extend_i32_u(v39))%64)&v47 != int64(0) {
		v60 = v50
		goto L1
	} else {
		goto L15
	}
L14:
	;
	v60 = v50
	goto L1
L15:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	if v53 != 0 {
		v32 = v53
		v34 = v34 + int32(4)
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
}
