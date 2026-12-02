package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN32Item_splocal_assoc_array_element14append_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int64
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
	var v50 int32
	_ = v50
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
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
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	v8 = m.G0
	v10 = v8 - int32(96)
	m.G0 = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v12&int32(4) == int32(0) {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, int32(0))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v120 = int32(1)
				m.G0 = v10 + int32(96)
				return v120
			} else {
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 1))))
				if v26 == int32(1) {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 132, 4)))
					v33 = m.T0[v32].(func(*base.Module, int32) int64)(m, l0)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						v35 = F__ZN13Binary_string16append_ulonglongEy(m, l2+int32(4), v33)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							v120 = v35
							m.G0 = v10 + int32(96)
							return v120
						}
					}
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
					v38 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v10 + int32(26)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v37
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 2))) = uint16(v38)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 8))) = int64(274877906944)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
					v53 = F__ZN6String6appendEPKcmPK15charset_info_st(m, v10+int32(4), v50, v51, int32(18483248))
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						v84 = int32(m.ExcTag)
						v85 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
						if v88 == int32(1) {
							v91 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							F_my_free(m, v93)
							mBase = m.M
							v95 = m.ExcPending
							if v95 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v84)
									m.ExcVals[0] = uint64(v85)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v84)
								m.ExcVals[0] = uint64(v85)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v55 = int32(1)
						if v53 != 0 {
							v103 = v55
							v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
							if v106 != int32(1) {
								v120 = v103
								m.G0 = v10 + int32(96)
								return v120
							} else {
								v109 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								F_my_free(m, v111)
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v119 = m.ExcPending
									if v119 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v120 = v103
									m.G0 = v10 + int32(96)
									return v120
								}
							}
						} else {
							v58 = F__ZN6String6appendEPKcm(m, l2, int32(8895740), int32(11))
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								v84 = int32(m.ExcTag)
								v85 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
								if v88 == int32(1) {
									v91 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
									F_my_free(m, v93)
									mBase = m.M
									v95 = m.ExcPending
									if v95 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v84)
											m.ExcVals[0] = uint64(v85)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v84)
										m.ExcVals[0] = uint64(v85)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								if v58 != 0 {
									v103 = v55
									v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
									if v106 != int32(1) {
										v120 = v103
										m.G0 = v10 + int32(96)
										return v120
									} else {
										v109 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
										F_my_free(m, v111)
										mBase = m.M
										v113 = m.ExcPending
										if v113 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v119 = m.ExcPending
											if v119 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v120 = v103
											m.G0 = v10 + int32(96)
											return v120
										}
									}
								} else {
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									v63 = F__Z19append_query_stringPK15charset_info_stP6StringPKcmb(m, v37, l2, v60, v61, int32(0))
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										v84 = int32(m.ExcTag)
										v85 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
										if v88 == int32(1) {
											v91 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
											F_my_free(m, v93)
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v101 = m.ExcPending
												if v101 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v84)
													m.ExcVals[0] = uint64(v85)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v84)
												m.ExcVals[0] = uint64(v85)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										if v63 != 0 {
											v103 = v55
											v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
											if v106 != int32(1) {
												v120 = v103
												m.G0 = v10 + int32(96)
												return v120
											} else {
												v109 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
												v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
												F_my_free(m, v111)
												mBase = m.M
												v113 = m.ExcPending
												if v113 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v119 = m.ExcPending
													if v119 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v120 = v103
													m.G0 = v10 + int32(96)
													return v120
												}
											}
										} else {
											v65 = int32(44)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 95, 1))) = uint8(v65)
											v70 = F__ZN6String6appendEPKcm(m, l2, v10+int32(95), int32(1))
											mBase = m.M
											v71 = m.ExcPending
											if v71 != 0 {
												v84 = int32(m.ExcTag)
												v85 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
												if v88 == int32(1) {
													v91 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
													v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
													F_my_free(m, v93)
													mBase = m.M
													v95 = m.ExcPending
													if v95 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v101 = m.ExcPending
														if v101 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v84)
															m.ExcVals[0] = uint64(v85)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													{
														m.ExcTag = uint32(v84)
														m.ExcVals[0] = uint64(v85)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												if v70 != 0 {
													v103 = v55
													v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
													if v106 != int32(1) {
														v120 = v103
														m.G0 = v10 + int32(96)
														return v120
													} else {
														v109 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
														v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
														F_my_free(m, v111)
														mBase = m.M
														v113 = m.ExcPending
														if v113 != 0 {
															m.ExcPending = 0
															m.G0 = v10
															F__ZSt9terminatev(m)
															mBase = m.M
															v119 = m.ExcPending
															if v119 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v120 = v103
															m.G0 = v10 + int32(96)
															return v120
														}
													}
												} else {
													v72 = F__ZN12Item_splocal20append_value_for_logEP3THDP6String(m, l0, l1, l2)
													mBase = m.M
													v73 = m.ExcPending
													if v73 != 0 {
														v84 = int32(m.ExcTag)
														v85 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
														if v88 == int32(1) {
															v91 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
															v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
															F_my_free(m, v93)
															mBase = m.M
															v95 = m.ExcPending
															if v95 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v101 = m.ExcPending
																if v101 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v84)
																	m.ExcVals[0] = uint64(v85)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															{
																m.ExcTag = uint32(v84)
																m.ExcVals[0] = uint64(v85)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														if v72 != 0 {
															v103 = v55
															v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
															if v106 != int32(1) {
																v120 = v103
																m.G0 = v10 + int32(96)
																return v120
															} else {
																v109 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
																v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
																F_my_free(m, v111)
																mBase = m.M
																v113 = m.ExcPending
																if v113 != 0 {
																	m.ExcPending = 0
																	m.G0 = v10
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v119 = m.ExcPending
																	if v119 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v120 = v103
																	m.G0 = v10 + int32(96)
																	return v120
																}
															}
														} else {
															v74 = int32(41)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 95, 1))) = uint8(v74)
															v79 = F__ZN6String6appendEPKcm(m, l2, v10+int32(95), int32(1))
															mBase = m.M
															v80 = m.ExcPending
															if v80 != 0 {
																v84 = int32(m.ExcTag)
																v85 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v10
																v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
																if v88 == int32(1) {
																	v91 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
																	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
																	F_my_free(m, v93)
																	mBase = m.M
																	v95 = m.ExcPending
																	if v95 != 0 {
																		m.ExcPending = 0
																		m.G0 = v10
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v101 = m.ExcPending
																		if v101 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		{
																			m.ExcTag = uint32(v84)
																			m.ExcVals[0] = uint64(v85)
																			m.ExcPending = 1
																		}
																		return int32(0)
																	}
																} else {
																	{
																		m.ExcTag = uint32(v84)
																		m.ExcVals[0] = uint64(v85)
																		m.ExcPending = 1
																	}
																	return int32(0)
																}
															} else {
																v103 = v79
																v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
																if v106 != int32(1) {
																	v120 = v103
																	m.G0 = v10 + int32(96)
																	return v120
																} else {
																	v109 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
																	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
																	F_my_free(m, v111)
																	mBase = m.M
																	v113 = m.ExcPending
																	if v113 != 0 {
																		m.ExcPending = 0
																		m.G0 = v10
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v119 = m.ExcPending
																		if v119 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		v120 = v103
																		m.G0 = v10 + int32(96)
																		return v120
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
	} else {
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 1))))
		if v26 == int32(1) {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 132, 4)))
			v33 = m.T0[v32].(func(*base.Module, int32) int64)(m, l0)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				v35 = F__ZN13Binary_string16append_ulonglongEy(m, l2+int32(4), v33)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v120 = v35
					m.G0 = v10 + int32(96)
					return v120
				}
			}
		} else {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
			v38 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v10 + int32(26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v37
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 2))) = uint16(v38)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 8))) = int64(274877906944)
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
			v53 = F__ZN6String6appendEPKcmPK15charset_info_st(m, v10+int32(4), v50, v51, int32(18483248))
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				v84 = int32(m.ExcTag)
				v85 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
				if v88 == int32(1) {
					v91 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
					F_my_free(m, v93)
					mBase = m.M
					v95 = m.ExcPending
					if v95 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v101 = m.ExcPending
						if v101 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v84)
							m.ExcVals[0] = uint64(v85)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v84)
						m.ExcVals[0] = uint64(v85)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v55 = int32(1)
				if v53 != 0 {
					v103 = v55
					v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
					if v106 != int32(1) {
						v120 = v103
						m.G0 = v10 + int32(96)
						return v120
					} else {
						v109 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						F_my_free(m, v111)
						mBase = m.M
						v113 = m.ExcPending
						if v113 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v119 = m.ExcPending
							if v119 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v120 = v103
							m.G0 = v10 + int32(96)
							return v120
						}
					}
				} else {
					v58 = F__ZN6String6appendEPKcm(m, l2, int32(8895740), int32(11))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						v84 = int32(m.ExcTag)
						v85 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
						if v88 == int32(1) {
							v91 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							F_my_free(m, v93)
							mBase = m.M
							v95 = m.ExcPending
							if v95 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v84)
									m.ExcVals[0] = uint64(v85)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v84)
								m.ExcVals[0] = uint64(v85)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v58 != 0 {
							v103 = v55
							v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
							if v106 != int32(1) {
								v120 = v103
								m.G0 = v10 + int32(96)
								return v120
							} else {
								v109 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								F_my_free(m, v111)
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v119 = m.ExcPending
									if v119 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v120 = v103
									m.G0 = v10 + int32(96)
									return v120
								}
							}
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							v63 = F__Z19append_query_stringPK15charset_info_stP6StringPKcmb(m, v37, l2, v60, v61, int32(0))
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								v84 = int32(m.ExcTag)
								v85 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
								if v88 == int32(1) {
									v91 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
									F_my_free(m, v93)
									mBase = m.M
									v95 = m.ExcPending
									if v95 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v84)
											m.ExcVals[0] = uint64(v85)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v84)
										m.ExcVals[0] = uint64(v85)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								if v63 != 0 {
									v103 = v55
									v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
									if v106 != int32(1) {
										v120 = v103
										m.G0 = v10 + int32(96)
										return v120
									} else {
										v109 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
										F_my_free(m, v111)
										mBase = m.M
										v113 = m.ExcPending
										if v113 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v119 = m.ExcPending
											if v119 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v120 = v103
											m.G0 = v10 + int32(96)
											return v120
										}
									}
								} else {
									v65 = int32(44)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 95, 1))) = uint8(v65)
									v70 = F__ZN6String6appendEPKcm(m, l2, v10+int32(95), int32(1))
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										v84 = int32(m.ExcTag)
										v85 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
										if v88 == int32(1) {
											v91 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
											F_my_free(m, v93)
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v101 = m.ExcPending
												if v101 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v84)
													m.ExcVals[0] = uint64(v85)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v84)
												m.ExcVals[0] = uint64(v85)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										if v70 != 0 {
											v103 = v55
											v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
											if v106 != int32(1) {
												v120 = v103
												m.G0 = v10 + int32(96)
												return v120
											} else {
												v109 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
												v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
												F_my_free(m, v111)
												mBase = m.M
												v113 = m.ExcPending
												if v113 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v119 = m.ExcPending
													if v119 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v120 = v103
													m.G0 = v10 + int32(96)
													return v120
												}
											}
										} else {
											v72 = F__ZN12Item_splocal20append_value_for_logEP3THDP6String(m, l0, l1, l2)
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
												v84 = int32(m.ExcTag)
												v85 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
												if v88 == int32(1) {
													v91 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
													v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
													F_my_free(m, v93)
													mBase = m.M
													v95 = m.ExcPending
													if v95 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v101 = m.ExcPending
														if v101 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v84)
															m.ExcVals[0] = uint64(v85)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													{
														m.ExcTag = uint32(v84)
														m.ExcVals[0] = uint64(v85)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												if v72 != 0 {
													v103 = v55
													v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
													if v106 != int32(1) {
														v120 = v103
														m.G0 = v10 + int32(96)
														return v120
													} else {
														v109 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
														v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
														F_my_free(m, v111)
														mBase = m.M
														v113 = m.ExcPending
														if v113 != 0 {
															m.ExcPending = 0
															m.G0 = v10
															F__ZSt9terminatev(m)
															mBase = m.M
															v119 = m.ExcPending
															if v119 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v120 = v103
															m.G0 = v10 + int32(96)
															return v120
														}
													}
												} else {
													v74 = int32(41)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 95, 1))) = uint8(v74)
													v79 = F__ZN6String6appendEPKcm(m, l2, v10+int32(95), int32(1))
													mBase = m.M
													v80 = m.ExcPending
													if v80 != 0 {
														v84 = int32(m.ExcTag)
														v85 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
														if v88 == int32(1) {
															v91 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
															v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
															F_my_free(m, v93)
															mBase = m.M
															v95 = m.ExcPending
															if v95 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v101 = m.ExcPending
																if v101 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v84)
																	m.ExcVals[0] = uint64(v85)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															{
																m.ExcTag = uint32(v84)
																m.ExcVals[0] = uint64(v85)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														v103 = v79
														v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
														if v106 != int32(1) {
															v120 = v103
															m.G0 = v10 + int32(96)
															return v120
														} else {
															v109 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
															v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
															F_my_free(m, v111)
															mBase = m.M
															v113 = m.ExcPending
															if v113 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v119 = m.ExcPending
																if v119 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v120 = v103
																m.G0 = v10 + int32(96)
																return v120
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
