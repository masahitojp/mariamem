package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8Datafile14validate_to_ddEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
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
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int64
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	v8 = m.G0
	v10 = v8 - int32(160)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = l1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v14 == int32(-1) {
		v148 = int32(11)
		m.G0 = v10 + int32(160)
		return v148
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		v18 = F__ZN8Datafile19validate_first_pageEPKh(m, l0, v17)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v18 != 0 {
				v148 = v18
				m.G0 = v10 + int32(160)
				return v148
			} else {
				v23 = l2 & int32(134217727)
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				if v24 != l1 {
					v74 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))) = uint8(v74)
					v77 = v10 + int32(16)
					base.MemoryFill(m, v77, v74, int32(140))
					v83 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v77)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8912716)
						v89 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v83, v10+int32(8))
						mBase = m.M
						v90 = m.ExcPending
						if v90 != 0 {
							v135 = int32(m.ExcTag)
							v136 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							F__ZN2ib5errorD2Ev(m, v83)
							mBase = m.M
							v140 = m.ExcPending
							if v140 != 0 {
							} else {
								{
									m.ExcTag = uint32(v135)
									m.ExcVals[0] = uint64(v136)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v93 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v89, l0+int32(4))
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								v135 = int32(m.ExcTag)
								v136 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								F__ZN2ib5errorD2Ev(m, v83)
								mBase = m.M
								v140 = m.ExcPending
								if v140 != 0 {
								} else {
									{
										m.ExcTag = uint32(v135)
										m.ExcVals[0] = uint64(v136)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8802197)
								v99 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v93, v10+int32(8))
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									v135 = int32(m.ExcTag)
									v136 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									F__ZN2ib5errorD2Ev(m, v83)
									mBase = m.M
									v140 = m.ExcPending
									if v140 != 0 {
									} else {
										{
											m.ExcTag = uint32(v135)
											m.ExcVals[0] = uint64(v136)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v103 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v99, l0+int32(36))
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										v135 = int32(m.ExcTag)
										v136 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F__ZN2ib5errorD2Ev(m, v83)
										mBase = m.M
										v140 = m.ExcPending
										if v140 != 0 {
										} else {
											{
												m.ExcTag = uint32(v135)
												m.ExcVals[0] = uint64(v136)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8801760)
										v109 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v103, v10+int32(8))
										mBase = m.M
										v110 = m.ExcPending
										if v110 != 0 {
											v135 = int32(m.ExcTag)
											v136 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											F__ZN2ib5errorD2Ev(m, v83)
											mBase = m.M
											v140 = m.ExcPending
											if v140 != 0 {
											} else {
												{
													m.ExcTag = uint32(v135)
													m.ExcVals[0] = uint64(v136)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v111
											v115 = F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m, v109, v10+int32(8))
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												v135 = int32(m.ExcTag)
												v136 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F__ZN2ib5errorD2Ev(m, v83)
												mBase = m.M
												v140 = m.ExcPending
												if v140 != 0 {
												} else {
													{
														m.ExcTag = uint32(v135)
														m.ExcVals[0] = uint64(v136)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8802204)
												v119 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v115, v10)
												mBase = m.M
												v120 = m.ExcPending
												if v120 != 0 {
													v135 = int32(m.ExcTag)
													v136 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													F__ZN2ib5errorD2Ev(m, v83)
													mBase = m.M
													v140 = m.ExcPending
													if v140 != 0 {
													} else {
														{
															m.ExcTag = uint32(v135)
															m.ExcVals[0] = uint64(v136)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v123 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v119, v10+int32(156))
													mBase = m.M
													v124 = m.ExcPending
													if v124 != 0 {
														v135 = int32(m.ExcTag)
														v136 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														F__ZN2ib5errorD2Ev(m, v83)
														mBase = m.M
														v140 = m.ExcPending
														if v140 != 0 {
														} else {
															{
																m.ExcTag = uint32(v135)
																m.ExcVals[0] = uint64(v136)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8801760)
														v127 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v123, v10)
														mBase = m.M
														v128 = m.ExcPending
														if v128 != 0 {
															v135 = int32(m.ExcTag)
															v136 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															F__ZN2ib5errorD2Ev(m, v83)
															mBase = m.M
															v140 = m.ExcPending
															if v140 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v135)
																	m.ExcVals[0] = uint64(v136)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_extend_i32_u(v23)
															v131 = F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m, v127, v10)
															mBase = m.M
															v132 = m.ExcPending
															if v132 != 0 {
																v135 = int32(m.ExcTag)
																v136 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v10
																F__ZN2ib5errorD2Ev(m, v83)
																mBase = m.M
																v140 = m.ExcPending
																if v140 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v135)
																		m.ExcVals[0] = uint64(v136)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																F__ZN2ib5errorD2Ev(m, v83)
																mBase = m.M
																v143 = m.ExcPending
																if v143 != 0 {
																	return int32(0)
																} else {
																	v148 = int32(11)
																	m.G0 = v10 + int32(160)
																	return v148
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
					v26 = int32(0)
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					if (v27^v23)&int32(-1025) == v26 {
						v148 = v26
						m.G0 = v10 + int32(160)
						return v148
					} else {
						v33 = int32(16)
						v34 = v27 & v33
						if l2&v33 != 0 {
							if v34 != 0 {
								if (v27^l2)&int32(15) == int32(0) {
									v148 = v26
									m.G0 = v10 + int32(160)
									return v148
								} else {
									v66 = l2 & int32(15)
									if v27&int32(15) == v66 {
										v148 = v26
										m.G0 = v10 + int32(160)
										return v148
									} else {
										v74 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))) = uint8(v74)
										v77 = v10 + int32(16)
										base.MemoryFill(m, v77, v74, int32(140))
										v83 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v77)
										mBase = m.M
										v84 = m.ExcPending
										if v84 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8912716)
											v89 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v83, v10+int32(8))
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												v135 = int32(m.ExcTag)
												v136 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F__ZN2ib5errorD2Ev(m, v83)
												mBase = m.M
												v140 = m.ExcPending
												if v140 != 0 {
												} else {
													{
														m.ExcTag = uint32(v135)
														m.ExcVals[0] = uint64(v136)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v93 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v89, l0+int32(4))
												mBase = m.M
												v94 = m.ExcPending
												if v94 != 0 {
													v135 = int32(m.ExcTag)
													v136 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													F__ZN2ib5errorD2Ev(m, v83)
													mBase = m.M
													v140 = m.ExcPending
													if v140 != 0 {
													} else {
														{
															m.ExcTag = uint32(v135)
															m.ExcVals[0] = uint64(v136)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8802197)
													v99 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v93, v10+int32(8))
													mBase = m.M
													v100 = m.ExcPending
													if v100 != 0 {
														v135 = int32(m.ExcTag)
														v136 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														F__ZN2ib5errorD2Ev(m, v83)
														mBase = m.M
														v140 = m.ExcPending
														if v140 != 0 {
														} else {
															{
																m.ExcTag = uint32(v135)
																m.ExcVals[0] = uint64(v136)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v103 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v99, l0+int32(36))
														mBase = m.M
														v104 = m.ExcPending
														if v104 != 0 {
															v135 = int32(m.ExcTag)
															v136 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															F__ZN2ib5errorD2Ev(m, v83)
															mBase = m.M
															v140 = m.ExcPending
															if v140 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v135)
																	m.ExcVals[0] = uint64(v136)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8801760)
															v109 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v103, v10+int32(8))
															mBase = m.M
															v110 = m.ExcPending
															if v110 != 0 {
																v135 = int32(m.ExcTag)
																v136 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v10
																F__ZN2ib5errorD2Ev(m, v83)
																mBase = m.M
																v140 = m.ExcPending
																if v140 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v135)
																		m.ExcVals[0] = uint64(v136)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v111
																v115 = F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m, v109, v10+int32(8))
																mBase = m.M
																v116 = m.ExcPending
																if v116 != 0 {
																	v135 = int32(m.ExcTag)
																	v136 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v10
																	F__ZN2ib5errorD2Ev(m, v83)
																	mBase = m.M
																	v140 = m.ExcPending
																	if v140 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v135)
																			m.ExcVals[0] = uint64(v136)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8802204)
																	v119 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v115, v10)
																	mBase = m.M
																	v120 = m.ExcPending
																	if v120 != 0 {
																		v135 = int32(m.ExcTag)
																		v136 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v10
																		F__ZN2ib5errorD2Ev(m, v83)
																		mBase = m.M
																		v140 = m.ExcPending
																		if v140 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v135)
																				m.ExcVals[0] = uint64(v136)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		v123 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v119, v10+int32(156))
																		mBase = m.M
																		v124 = m.ExcPending
																		if v124 != 0 {
																			v135 = int32(m.ExcTag)
																			v136 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v10
																			F__ZN2ib5errorD2Ev(m, v83)
																			mBase = m.M
																			v140 = m.ExcPending
																			if v140 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v135)
																					m.ExcVals[0] = uint64(v136)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8801760)
																			v127 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v123, v10)
																			mBase = m.M
																			v128 = m.ExcPending
																			if v128 != 0 {
																				v135 = int32(m.ExcTag)
																				v136 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v10
																				F__ZN2ib5errorD2Ev(m, v83)
																				mBase = m.M
																				v140 = m.ExcPending
																				if v140 != 0 {
																				} else {
																					{
																						m.ExcTag = uint32(v135)
																						m.ExcVals[0] = uint64(v136)
																						m.ExcPending = 1
																					}
																				}
																				return int32(0)
																			} else {
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_extend_i32_u(v23)
																				v131 = F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m, v127, v10)
																				mBase = m.M
																				v132 = m.ExcPending
																				if v132 != 0 {
																					v135 = int32(m.ExcTag)
																					v136 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v10
																					F__ZN2ib5errorD2Ev(m, v83)
																					mBase = m.M
																					v140 = m.ExcPending
																					if v140 != 0 {
																					} else {
																						{
																							m.ExcTag = uint32(v135)
																							m.ExcVals[0] = uint64(v136)
																							m.ExcPending = 1
																						}
																					}
																					return int32(0)
																				} else {
																					F__ZN2ib5errorD2Ev(m, v83)
																					mBase = m.M
																					v143 = m.ExcPending
																					if v143 != 0 {
																						return int32(0)
																					} else {
																						v148 = int32(11)
																						m.G0 = v10 + int32(160)
																						return v148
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
								v37 = int32(15)
								v42 = int32(base.Ui32(v27)>>(uint(int32(6))%32)) & v37
								if v42 != 0 {
									v44 = v42
								} else {
									v44 = int32(5)
								}
								v45 = base.B2i32(l2&v37 == v44)
								if l2&v37 == v44 {
									v148 = v26
									m.G0 = v10 + int32(160)
									return v148
								} else {
									if v45 == int32(0) {
										v74 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))) = uint8(v74)
										v77 = v10 + int32(16)
										base.MemoryFill(m, v77, v74, int32(140))
										v83 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v77)
										mBase = m.M
										v84 = m.ExcPending
										if v84 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8912716)
											v89 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v83, v10+int32(8))
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												v135 = int32(m.ExcTag)
												v136 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F__ZN2ib5errorD2Ev(m, v83)
												mBase = m.M
												v140 = m.ExcPending
												if v140 != 0 {
												} else {
													{
														m.ExcTag = uint32(v135)
														m.ExcVals[0] = uint64(v136)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v93 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v89, l0+int32(4))
												mBase = m.M
												v94 = m.ExcPending
												if v94 != 0 {
													v135 = int32(m.ExcTag)
													v136 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													F__ZN2ib5errorD2Ev(m, v83)
													mBase = m.M
													v140 = m.ExcPending
													if v140 != 0 {
													} else {
														{
															m.ExcTag = uint32(v135)
															m.ExcVals[0] = uint64(v136)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8802197)
													v99 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v93, v10+int32(8))
													mBase = m.M
													v100 = m.ExcPending
													if v100 != 0 {
														v135 = int32(m.ExcTag)
														v136 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														F__ZN2ib5errorD2Ev(m, v83)
														mBase = m.M
														v140 = m.ExcPending
														if v140 != 0 {
														} else {
															{
																m.ExcTag = uint32(v135)
																m.ExcVals[0] = uint64(v136)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v103 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v99, l0+int32(36))
														mBase = m.M
														v104 = m.ExcPending
														if v104 != 0 {
															v135 = int32(m.ExcTag)
															v136 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															F__ZN2ib5errorD2Ev(m, v83)
															mBase = m.M
															v140 = m.ExcPending
															if v140 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v135)
																	m.ExcVals[0] = uint64(v136)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8801760)
															v109 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v103, v10+int32(8))
															mBase = m.M
															v110 = m.ExcPending
															if v110 != 0 {
																v135 = int32(m.ExcTag)
																v136 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v10
																F__ZN2ib5errorD2Ev(m, v83)
																mBase = m.M
																v140 = m.ExcPending
																if v140 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v135)
																		m.ExcVals[0] = uint64(v136)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v111
																v115 = F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m, v109, v10+int32(8))
																mBase = m.M
																v116 = m.ExcPending
																if v116 != 0 {
																	v135 = int32(m.ExcTag)
																	v136 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v10
																	F__ZN2ib5errorD2Ev(m, v83)
																	mBase = m.M
																	v140 = m.ExcPending
																	if v140 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v135)
																			m.ExcVals[0] = uint64(v136)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8802204)
																	v119 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v115, v10)
																	mBase = m.M
																	v120 = m.ExcPending
																	if v120 != 0 {
																		v135 = int32(m.ExcTag)
																		v136 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v10
																		F__ZN2ib5errorD2Ev(m, v83)
																		mBase = m.M
																		v140 = m.ExcPending
																		if v140 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v135)
																				m.ExcVals[0] = uint64(v136)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		v123 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v119, v10+int32(156))
																		mBase = m.M
																		v124 = m.ExcPending
																		if v124 != 0 {
																			v135 = int32(m.ExcTag)
																			v136 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v10
																			F__ZN2ib5errorD2Ev(m, v83)
																			mBase = m.M
																			v140 = m.ExcPending
																			if v140 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v135)
																					m.ExcVals[0] = uint64(v136)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8801760)
																			v127 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v123, v10)
																			mBase = m.M
																			v128 = m.ExcPending
																			if v128 != 0 {
																				v135 = int32(m.ExcTag)
																				v136 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v10
																				F__ZN2ib5errorD2Ev(m, v83)
																				mBase = m.M
																				v140 = m.ExcPending
																				if v140 != 0 {
																				} else {
																					{
																						m.ExcTag = uint32(v135)
																						m.ExcVals[0] = uint64(v136)
																						m.ExcPending = 1
																					}
																				}
																				return int32(0)
																			} else {
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_extend_i32_u(v23)
																				v131 = F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m, v127, v10)
																				mBase = m.M
																				v132 = m.ExcPending
																				if v132 != 0 {
																					v135 = int32(m.ExcTag)
																					v136 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v10
																					F__ZN2ib5errorD2Ev(m, v83)
																					mBase = m.M
																					v140 = m.ExcPending
																					if v140 != 0 {
																					} else {
																						{
																							m.ExcTag = uint32(v135)
																							m.ExcVals[0] = uint64(v136)
																							m.ExcPending = 1
																						}
																					}
																					return int32(0)
																				} else {
																					F__ZN2ib5errorD2Ev(m, v83)
																					mBase = m.M
																					v143 = m.ExcPending
																					if v143 != 0 {
																						return int32(0)
																					} else {
																						v148 = int32(11)
																						m.G0 = v10 + int32(160)
																						return v148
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
										v148 = v26
										m.G0 = v10 + int32(160)
										return v148
									}
								}
							}
						} else {
							if v34 == int32(0) {
								v74 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))) = uint8(v74)
								v77 = v10 + int32(16)
								base.MemoryFill(m, v77, v74, int32(140))
								v83 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v77)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8912716)
									v89 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v83, v10+int32(8))
									mBase = m.M
									v90 = m.ExcPending
									if v90 != 0 {
										v135 = int32(m.ExcTag)
										v136 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F__ZN2ib5errorD2Ev(m, v83)
										mBase = m.M
										v140 = m.ExcPending
										if v140 != 0 {
										} else {
											{
												m.ExcTag = uint32(v135)
												m.ExcVals[0] = uint64(v136)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v93 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v89, l0+int32(4))
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											v135 = int32(m.ExcTag)
											v136 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											F__ZN2ib5errorD2Ev(m, v83)
											mBase = m.M
											v140 = m.ExcPending
											if v140 != 0 {
											} else {
												{
													m.ExcTag = uint32(v135)
													m.ExcVals[0] = uint64(v136)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8802197)
											v99 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v93, v10+int32(8))
											mBase = m.M
											v100 = m.ExcPending
											if v100 != 0 {
												v135 = int32(m.ExcTag)
												v136 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F__ZN2ib5errorD2Ev(m, v83)
												mBase = m.M
												v140 = m.ExcPending
												if v140 != 0 {
												} else {
													{
														m.ExcTag = uint32(v135)
														m.ExcVals[0] = uint64(v136)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v103 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v99, l0+int32(36))
												mBase = m.M
												v104 = m.ExcPending
												if v104 != 0 {
													v135 = int32(m.ExcTag)
													v136 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													F__ZN2ib5errorD2Ev(m, v83)
													mBase = m.M
													v140 = m.ExcPending
													if v140 != 0 {
													} else {
														{
															m.ExcTag = uint32(v135)
															m.ExcVals[0] = uint64(v136)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8801760)
													v109 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v103, v10+int32(8))
													mBase = m.M
													v110 = m.ExcPending
													if v110 != 0 {
														v135 = int32(m.ExcTag)
														v136 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														F__ZN2ib5errorD2Ev(m, v83)
														mBase = m.M
														v140 = m.ExcPending
														if v140 != 0 {
														} else {
															{
																m.ExcTag = uint32(v135)
																m.ExcVals[0] = uint64(v136)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v111
														v115 = F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m, v109, v10+int32(8))
														mBase = m.M
														v116 = m.ExcPending
														if v116 != 0 {
															v135 = int32(m.ExcTag)
															v136 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															F__ZN2ib5errorD2Ev(m, v83)
															mBase = m.M
															v140 = m.ExcPending
															if v140 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v135)
																	m.ExcVals[0] = uint64(v136)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8802204)
															v119 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v115, v10)
															mBase = m.M
															v120 = m.ExcPending
															if v120 != 0 {
																v135 = int32(m.ExcTag)
																v136 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v10
																F__ZN2ib5errorD2Ev(m, v83)
																mBase = m.M
																v140 = m.ExcPending
																if v140 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v135)
																		m.ExcVals[0] = uint64(v136)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v123 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v119, v10+int32(156))
																mBase = m.M
																v124 = m.ExcPending
																if v124 != 0 {
																	v135 = int32(m.ExcTag)
																	v136 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v10
																	F__ZN2ib5errorD2Ev(m, v83)
																	mBase = m.M
																	v140 = m.ExcPending
																	if v140 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v135)
																			m.ExcVals[0] = uint64(v136)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8801760)
																	v127 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v123, v10)
																	mBase = m.M
																	v128 = m.ExcPending
																	if v128 != 0 {
																		v135 = int32(m.ExcTag)
																		v136 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v10
																		F__ZN2ib5errorD2Ev(m, v83)
																		mBase = m.M
																		v140 = m.ExcPending
																		if v140 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v135)
																				m.ExcVals[0] = uint64(v136)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_extend_i32_u(v23)
																		v131 = F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m, v127, v10)
																		mBase = m.M
																		v132 = m.ExcPending
																		if v132 != 0 {
																			v135 = int32(m.ExcTag)
																			v136 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v10
																			F__ZN2ib5errorD2Ev(m, v83)
																			mBase = m.M
																			v140 = m.ExcPending
																			if v140 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v135)
																					m.ExcVals[0] = uint64(v136)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			F__ZN2ib5errorD2Ev(m, v83)
																			mBase = m.M
																			v143 = m.ExcPending
																			if v143 != 0 {
																				return int32(0)
																			} else {
																				v148 = int32(11)
																				m.G0 = v10 + int32(160)
																				return v148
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
								v53 = int32(base.Ui32(l2)>>(uint(int32(6))%32)) & int32(15)
								if v53 != 0 {
									v55 = v53
								} else {
									v55 = int32(5)
								}
								if v55 != v27&int32(15) {
									v66 = v55
									if v27&int32(15) == v66 {
										v148 = v26
										m.G0 = v10 + int32(160)
										return v148
									} else {
										v74 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))) = uint8(v74)
										v77 = v10 + int32(16)
										base.MemoryFill(m, v77, v74, int32(140))
										v83 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v77)
										mBase = m.M
										v84 = m.ExcPending
										if v84 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8912716)
											v89 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v83, v10+int32(8))
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												v135 = int32(m.ExcTag)
												v136 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F__ZN2ib5errorD2Ev(m, v83)
												mBase = m.M
												v140 = m.ExcPending
												if v140 != 0 {
												} else {
													{
														m.ExcTag = uint32(v135)
														m.ExcVals[0] = uint64(v136)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v93 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v89, l0+int32(4))
												mBase = m.M
												v94 = m.ExcPending
												if v94 != 0 {
													v135 = int32(m.ExcTag)
													v136 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													F__ZN2ib5errorD2Ev(m, v83)
													mBase = m.M
													v140 = m.ExcPending
													if v140 != 0 {
													} else {
														{
															m.ExcTag = uint32(v135)
															m.ExcVals[0] = uint64(v136)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8802197)
													v99 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v93, v10+int32(8))
													mBase = m.M
													v100 = m.ExcPending
													if v100 != 0 {
														v135 = int32(m.ExcTag)
														v136 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														F__ZN2ib5errorD2Ev(m, v83)
														mBase = m.M
														v140 = m.ExcPending
														if v140 != 0 {
														} else {
															{
																m.ExcTag = uint32(v135)
																m.ExcVals[0] = uint64(v136)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v103 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v99, l0+int32(36))
														mBase = m.M
														v104 = m.ExcPending
														if v104 != 0 {
															v135 = int32(m.ExcTag)
															v136 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															F__ZN2ib5errorD2Ev(m, v83)
															mBase = m.M
															v140 = m.ExcPending
															if v140 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v135)
																	m.ExcVals[0] = uint64(v136)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8801760)
															v109 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v103, v10+int32(8))
															mBase = m.M
															v110 = m.ExcPending
															if v110 != 0 {
																v135 = int32(m.ExcTag)
																v136 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v10
																F__ZN2ib5errorD2Ev(m, v83)
																mBase = m.M
																v140 = m.ExcPending
																if v140 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v135)
																		m.ExcVals[0] = uint64(v136)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v111
																v115 = F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m, v109, v10+int32(8))
																mBase = m.M
																v116 = m.ExcPending
																if v116 != 0 {
																	v135 = int32(m.ExcTag)
																	v136 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v10
																	F__ZN2ib5errorD2Ev(m, v83)
																	mBase = m.M
																	v140 = m.ExcPending
																	if v140 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v135)
																			m.ExcVals[0] = uint64(v136)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8802204)
																	v119 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v115, v10)
																	mBase = m.M
																	v120 = m.ExcPending
																	if v120 != 0 {
																		v135 = int32(m.ExcTag)
																		v136 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v10
																		F__ZN2ib5errorD2Ev(m, v83)
																		mBase = m.M
																		v140 = m.ExcPending
																		if v140 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v135)
																				m.ExcVals[0] = uint64(v136)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		v123 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v119, v10+int32(156))
																		mBase = m.M
																		v124 = m.ExcPending
																		if v124 != 0 {
																			v135 = int32(m.ExcTag)
																			v136 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v10
																			F__ZN2ib5errorD2Ev(m, v83)
																			mBase = m.M
																			v140 = m.ExcPending
																			if v140 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v135)
																					m.ExcVals[0] = uint64(v136)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8801760)
																			v127 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v123, v10)
																			mBase = m.M
																			v128 = m.ExcPending
																			if v128 != 0 {
																				v135 = int32(m.ExcTag)
																				v136 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v10
																				F__ZN2ib5errorD2Ev(m, v83)
																				mBase = m.M
																				v140 = m.ExcPending
																				if v140 != 0 {
																				} else {
																					{
																						m.ExcTag = uint32(v135)
																						m.ExcVals[0] = uint64(v136)
																						m.ExcPending = 1
																					}
																				}
																				return int32(0)
																			} else {
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_extend_i32_u(v23)
																				v131 = F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m, v127, v10)
																				mBase = m.M
																				v132 = m.ExcPending
																				if v132 != 0 {
																					v135 = int32(m.ExcTag)
																					v136 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v10
																					F__ZN2ib5errorD2Ev(m, v83)
																					mBase = m.M
																					v140 = m.ExcPending
																					if v140 != 0 {
																					} else {
																						{
																							m.ExcTag = uint32(v135)
																							m.ExcVals[0] = uint64(v136)
																							m.ExcPending = 1
																						}
																					}
																					return int32(0)
																				} else {
																					F__ZN2ib5errorD2Ev(m, v83)
																					mBase = m.M
																					v143 = m.ExcPending
																					if v143 != 0 {
																						return int32(0)
																					} else {
																						v148 = int32(11)
																						m.G0 = v10 + int32(160)
																						return v148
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
									v148 = v26
									m.G0 = v10 + int32(160)
									return v148
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN8Datafile21read_first_page_flagsEPKh(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v47 int32
	_ = v47
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v158 int32
	_ = v158
	var v173 int32
	_ = v173
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	goto L2
L1:
	;
	m.G0 = v10 - int32(-64)
	return v216
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 34, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 38, 4)))
	if v12 != v13 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v216 = int32(45)
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L66
	} else {
		goto L67
	}
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v15
	F__Z15sql_print_errorPKcz(m, int32(8509563), v8+int32(-16))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 34, 4)))
	v24 = int32(16)
	v27 = int32(-16711936)
	v29 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(base.Ui32((v23^base.I32_rotr(v23, v24))&v27)>>(uint(v29)%32)) ^ base.I32_rotr(v23, v29)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(54))), 0, 4)))
	v47 = int32(base.Ui32((v37^base.I32_rotr(v37, v24))&v27)>>(uint(v29)%32)) ^ base.I32_rotr(v37, v29)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v47
	if v47&v24 != 0 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v216 = int32(37)
	goto L1
L9:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch int32(base.Ui32(v47)>>(uint(int32(13))%32))&int32(3) - int32(1) {
	case 0:
		goto L59
	case 1, 2:
		goto L60
	default:
		goto L61
	}
L10:
	;
	v216 = int32(0)
	goto L1
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v158
	goto L10
L12:
	;
	if base.Ui32(v47) <= base.Ui32(int32(223)) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	if v37 == int32(0) {
		goto L10
	} else {
		goto L20
	}
L15:
	;
	if base.Ui32(v47&int32(15)-int32(3)) < base.Ui32(int32(5)) {
		goto L10
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if v37 != int32(-1) {
		v158 = v47
		goto L11
	} else {
		goto L19
	}
L18:
	;
	goto L17
L19:
	;
	goto L9
L20:
	;
	v64 = v47 & int32(33)
	if v47&int32(-67584) != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if base.Ui32(int32(262143)) < base.Ui32(v47) {
		goto L9
	} else {
		goto L40
	}
L22:
	;
	if v64 == int32(32) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v72 = int32(base.Ui32(v47)>>(uint(int32(6))%32)) & int32(15)
	if int32(1)<<(uint(v72)%32)&int32(38) != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v80 = base.B2i32(base.Ui32(v72) <= base.Ui32(int32(5)))
	goto L26
L25:
	;
	v80 = int32(0)
	goto L26
L26:
	;
	if v80 != 0 {
		goto L21
	} else {
		goto L27
	}
L27:
	;
	if v47&int32(512) != 0 {
		goto L21
	} else {
		goto L28
	}
L28:
	;
	v86 = int32(base.Ui32(v47)>>(uint(int32(1))%32)) & int32(7)
	if v86 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	if v64 != int32(33) {
		goto L21
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v92 = int32(0)
	if v23 == v92 {
		v216 = v92
		goto L1
	} else {
		goto L37
	}
L32:
	;
	if v72 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v90 = v72
	goto L35
L34:
	;
	v90 = int32(5)
	goto L35
L35:
	;
	if base.Ui32(v90) < base.Ui32(v86) {
		goto L21
	} else {
		goto L36
	}
L36:
	;
	goto L31
L37:
	;
	if v72 == int32(0) {
		v216 = v92
		goto L1
	} else {
		goto L38
	}
L38:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v98 != int32(16384) {
		v216 = v92
		goto L1
	} else {
		goto L39
	}
L39:
	;
	goto L21
L40:
	;
	if v64 == int32(32) {
		goto L9
	} else {
		goto L41
	}
L41:
	;
	v107 = int32(6144)
	if v47&v107 == v107 {
		goto L9
	} else {
		goto L42
	}
L42:
	;
	v112 = int32(base.Ui32(v47) >> (uint(int32(6)) % 32))
	v116 = int32(base.Ui32(v47)>>(uint(int32(7))%32)) & int32(15)
	if (v112^base.B2i32(v116 != int32(0)))&int32(1) != 0 {
		goto L9
	} else {
		goto L43
	}
L43:
	;
	if base.Ui32(int32(9)) < base.Ui32(v116) {
		goto L9
	} else {
		goto L44
	}
L44:
	;
	v127 = int32(base.Ui32(v47)>>(uint(int32(13))%32)) & int32(15)
	if int32(1)<<(uint(v127)%32)&int32(38) != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v135 = base.B2i32(base.Ui32(v127) <= base.Ui32(int32(5)))
	goto L47
L46:
	;
	v135 = int32(0)
	goto L47
L47:
	;
	if v135 != 0 {
		goto L9
	} else {
		goto L48
	}
L48:
	;
	if v47&int32(65536) != 0 {
		goto L9
	} else {
		goto L49
	}
L49:
	;
	v141 = int32(base.Ui32(v47)>>(uint(int32(1))%32)) & int32(7)
	if v141 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	if v64 != int32(33) {
		goto L9
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v158 = v112<<(uint(int32(16))%32)&int32(65536) | (v47&int32(47) | v127<<(uint(int32(6))%32))
	goto L11
L53:
	;
	if v127 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v145 = v127
	goto L56
L55:
	;
	v145 = int32(5)
	goto L56
L56:
	;
	if base.Ui32(v145) < base.Ui32(v141) {
		goto L9
	} else {
		goto L57
	}
L57:
	;
	goto L52
L58:
	;
	F__Z15sql_print_errorPKcz(m, int32(8828429), int32(0))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L4
	} else {
		goto L65
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v173
	F__Z15sql_print_errorPKcz(m, int32(8509444), v8+int32(-32))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L4
	} else {
		goto L64
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v173
	F__Z15sql_print_errorPKcz(m, int32(8509485), v8+int32(-48))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L4
	} else {
		goto L63
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v173
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v47
	F__Z15sql_print_errorPKcz(m, int32(8509394), v10)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L4
	} else {
		goto L62
	}
L62:
	;
	v216 = int32(37)
	goto L1
L63:
	;
	goto L58
L64:
	;
	goto L58
L65:
	;
	goto L3
L66:
	;
	return int32(0)
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN8DeadlockL5printERK9ib_lock_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	v4 = m.G0
	v6 = v4 - int32(720)
	m.G0 = v6
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	if v8&int32(8) == int32(0) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 688, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 160, 4))) = v14
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 8))) = int64(68719476736)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v13
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 704, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v6 + int32(32)
		v28 = v6 + int32(164)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 176, 4))) = v28
		v31 = v6 + int32(172)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 168, 4))) = v31
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 164, 4))) = v31
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 172, 4))) = v28
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587788, 0, 4)))
		F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m, v36, l0, v6)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			v47 = int32(m.ExcTag)
			v48 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			F__ZN5mtr_tD2Ev(m, v6)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
			} else {
				{
					m.ExcTag = uint32(v47)
					m.ExcVals[0] = uint64(v48)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744908, 0, 1))))
			if v40 == int32(0) {
				F__ZN5mtr_tD2Ev(m, v6)
				mBase = m.M
				v67 = m.ExcPending
				if v67 != 0 {
					return
				} else {
					m.G0 = v6 + int32(720)
					return
				}
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
				F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m, v44, l0, v6)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					v47 = int32(m.ExcTag)
					v48 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v6
					F__ZN5mtr_tD2Ev(m, v6)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
					} else {
						{
							m.ExcTag = uint32(v47)
							m.ExcVals[0] = uint64(v48)
							m.ExcPending = 1
						}
					}
					return
				} else {
					F__ZN5mtr_tD2Ev(m, v6)
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return
					} else {
						m.G0 = v6 + int32(720)
						return
					}
				}
			}
		}
	} else {
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587788, 0, 4)))
		F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m, v55, l0)
		mBase = m.M
		v57 = m.ExcPending
		if v57 != 0 {
			return
		} else {
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744908, 0, 1))))
			if v59 == int32(0) {
				m.G0 = v6 + int32(720)
				return
			} else {
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
				F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m, v63, l0)
				mBase = m.M
				v65 = m.ExcPending
				if v65 != 0 {
					return
				} else {
					m.G0 = v6 + int32(720)
					return
				}
			}
		}
	}
}
func F__ZN8Sql_path3setEOS_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v83 int64
	_ = v83
	var v84 int64
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v131 int32
	_ = v131
	var v132 int64
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int64
	_ = v145
	var v147 int32
	_ = v147
	var v148 int64
	_ = v148
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	v3 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
	if base.Ui32(v13) < base.Ui32(v12) {
		v15 = v12
	} else {
		v15 = v13
	}
	if v15 != 0 {
		if base.Ui32(v15) < base.Ui32(int32(8)) {
			v58 = v3
			v66 = (v15 - v58) & int32(3)
			if v66 != 0 {
				v69 = v58 << (uint(int32(3)) % 32)
				v74 = l0 + v69
				v75 = l1 + v69
				v78 = v66
				for {
					v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8)))
					v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = v84
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8))) = v83
					v87 = int32(8)
					v92 = v78 - int32(1)
					if v92 != 0 {
						v74 = v74 + v87
						v75 = v75 + v87
						v78 = v92
						continue
					} else {
						break
					}
					break
				}
				v102 = v58 + v66
			} else {
				v102 = v58
			}
			if base.Ui32(int32(-4)) < base.Ui32(v58-v15) {
			} else {
				v108 = v102 << (uint(int32(3)) % 32)
				v114 = l1
				v116 = l0
				v119 = v15 - v102
				for {
					v121 = v108 + v116
					v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 8)))
					v123 = v114 + v108
					v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 8))) = v124
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 8))) = v122
					v127 = int32(8)
					v128 = v121 + v127
					v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8)))
					v131 = v123 + v127
					v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8))) = v132
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 8))) = v129
					v135 = int32(16)
					v136 = v121 + v135
					v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 8)))
					v139 = v123 + v135
					v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 8))) = v140
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8))) = v137
					v143 = int32(24)
					v144 = v121 + v143
					v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8)))
					v147 = v123 + v143
					v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8))) = v148
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8))) = v145
					v151 = int32(32)
					v156 = v119 - int32(4)
					if v156 != 0 {
						v114 = v114 + v151
						v116 = v116 + v151
						v119 = v156
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			v19 = v15 << (uint(int32(3)) % 32)
			if base.B2i32(base.Ui32(l0) < base.Ui32(l1+v19))&base.B2i32(base.Ui32(l1) < base.Ui32(l0+v19)) != 0 {
				v58 = v3
				v66 = (v15 - v58) & int32(3)
				if v66 != 0 {
					v69 = v58 << (uint(int32(3)) % 32)
					v74 = l0 + v69
					v75 = l1 + v69
					v78 = v66
					for {
						v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8)))
						v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = v84
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8))) = v83
						v87 = int32(8)
						v92 = v78 - int32(1)
						if v92 != 0 {
							v74 = v74 + v87
							v75 = v75 + v87
							v78 = v92
							continue
						} else {
							break
						}
						break
					}
					v102 = v58 + v66
				} else {
					v102 = v58
				}
				if base.Ui32(int32(-4)) < base.Ui32(v58-v15) {
				} else {
					v108 = v102 << (uint(int32(3)) % 32)
					v114 = l1
					v116 = l0
					v119 = v15 - v102
					for {
						v121 = v108 + v116
						v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 8)))
						v123 = v114 + v108
						v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 8))) = v124
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 8))) = v122
						v127 = int32(8)
						v128 = v121 + v127
						v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8)))
						v131 = v123 + v127
						v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8))) = v132
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 8))) = v129
						v135 = int32(16)
						v136 = v121 + v135
						v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 8)))
						v139 = v123 + v135
						v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 8))) = v140
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8))) = v137
						v143 = int32(24)
						v144 = v121 + v143
						v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8)))
						v147 = v123 + v143
						v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8))) = v148
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8))) = v145
						v151 = int32(32)
						v156 = v119 - int32(4)
						if v156 != 0 {
							v114 = v114 + v151
							v116 = v116 + v151
							v119 = v156
							continue
						} else {
							break
						}
						break
					}
				}
			} else {
				v26 = v15 & int32(-2)
				v29 = l0
				v30 = l1
				v33 = v26
				for {
					v38 = int32(0)
					base.Simd_p_fx8(m, v29, v30)
					v46 = int32(16)
					v51 = v33 - int32(2)
					if v51 != 0 {
						v29 = v29 + v46
						v30 = v30 + v46
						v33 = v51
						continue
					} else {
						break
					}
					break
				}
				if v15 == v26 {
				} else {
					v58 = v26
					v66 = (v15 - v58) & int32(3)
					if v66 != 0 {
						v69 = v58 << (uint(int32(3)) % 32)
						v74 = l0 + v69
						v75 = l1 + v69
						v78 = v66
						for {
							v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8)))
							v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = v84
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8))) = v83
							v87 = int32(8)
							v92 = v78 - int32(1)
							if v92 != 0 {
								v74 = v74 + v87
								v75 = v75 + v87
								v78 = v92
								continue
							} else {
								break
							}
							break
						}
						v102 = v58 + v66
					} else {
						v102 = v58
					}
					if base.Ui32(int32(-4)) < base.Ui32(v58-v15) {
					} else {
						v108 = v102 << (uint(int32(3)) % 32)
						v114 = l1
						v116 = l0
						v119 = v15 - v102
						for {
							v121 = v108 + v116
							v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 8)))
							v123 = v114 + v108
							v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 8))) = v124
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 8))) = v122
							v127 = int32(8)
							v128 = v121 + v127
							v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8)))
							v131 = v123 + v127
							v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8))) = v132
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 8))) = v129
							v135 = int32(16)
							v136 = v121 + v135
							v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 8)))
							v139 = v123 + v135
							v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 8))) = v140
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8))) = v137
							v143 = int32(24)
							v144 = v121 + v143
							v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8)))
							v147 = v123 + v143
							v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8))) = v148
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8))) = v145
							v151 = int32(32)
							v156 = v119 - int32(4)
							if v156 != 0 {
								v114 = v114 + v151
								v116 = v116 + v151
								v119 = v156
								continue
							} else {
								break
							}
							break
						}
					}
				}
			}
		}
		v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
		v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		v172 = v169
		v173 = v168
	} else {
		v172 = v12
		v173 = v13
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v173
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v172
	if v172 != 0 {
		v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		F_my_free(m, v183)
		mBase = m.M
		v185 = m.ExcPending
		if v185 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(0)
			return
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(0)
		return
	}
}
func F__ZN8Sql_path9from_textERK16system_variablesP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int64
	_ = v24
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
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
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v249, v249__h uint64
	_, _ = v249, v249__h
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int64
	_ = v315
	var v317 int64
	_ = v317
	var v320 int64
	_ = v320
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v411, v411__h uint64
	_, _ = v411, v411__h
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v469 int32
	_ = v469
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v504, v504__h uint64
	_, _ = v504, v504__h
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	var v521 int32
	_ = v521
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v589 int32
	_ = v589
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v642 int32
	_ = v642
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v679 int32
	_ = v679
	var v682 int32
	_ = v682
	var v699 int32
	_ = v699
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v743 int32
	_ = v743
	var v749 int32
	_ = v749
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v770 int32
	_ = v770
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v779 int32
	_ = v779
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v827 int32
	_ = v827
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v871 int32
	_ = v871
	var v877 int32
	_ = v877
	var v882 int32
	_ = v882
	var v885 int32
	_ = v885
	var v898 int32
	_ = v898
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v907 int32
	_ = v907
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v926 int32
	_ = v926
	var v928 int32
	_ = v928
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v935 int32
	_ = v935
	var v938 int32
	_ = v938
	var v955 int32
	_ = v955
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v999 int32
	_ = v999
	var v1021 int32
	_ = v1021
	var v1022 int64
	_ = v1022
	var v1025 int32
	_ = v1025
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1040 int32
	_ = v1040
	var v1044 int32
	_ = v1044
	var v1061 int32
	_ = v1061
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1068 int32
	_ = v1068
	var v1074 int32
	_ = v1074
	v4 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(736)
	m.G0 = v22
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 588, 4))) = v4
	v28 = v22 + int32(594)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 576, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 572, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 592, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 580, 8))) = int64(549755813888)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	goto L2
L1:
	;
	v1061 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 592, 1))))
	if v1061 == int32(1) {
		goto L178
	} else {
		goto L179
	}
L2:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	v42 = v39 * v41
	if base.Ui32(int32(129)) <= base.Ui32(v42) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v1021 = int32(m.ExcTag)
	v1022 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	v1025 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 592, 1))))
	if v1025 == int32(1) {
		goto L169
	} else {
		goto L170
	}
L5:
	;
	v93 = int32(1)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414736, 0, 4)))
	v99 = F_my_malloc(m, v56+v93, int32(16))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L4
	} else {
		goto L16
	}
L6:
	;
	v70 = v22 + int32(48)
	v72 = int32(512)
	base.MemoryFill(m, v70, int32(0), v72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4))) = int32(16060348)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 560, 4))) = v76
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 564, 4))) = v78
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 568, 4))) = v80
	v83 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v70, v72, v76, v78, v80)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L4
	} else {
		goto L14
	}
L7:
	;
	v47 = F__ZN13Binary_string10real_allocEm(m, v22+int32(576), v42)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L10
	}
L8:
	;
	v51 = int32(128)
	v52 = v28
	goto L9
L9:
	;
	v56 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v22+int32(724), int32(18485088), v52, v51, v37, v36, v39, v39)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L4
	} else {
		goto L12
	}
L10:
	;
	if v47 != 0 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 576, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 584, 4)))
	v51 = v50
	v52 = v49
	goto L9
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 572, 4))) = int32(18485088)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 580, 4))) = v56
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 728, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 732, 4)))
	if v61|v62 == int32(0) {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	goto L6
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(8765550)
	F_my_error(m, int32(1231), int32(0), v22)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v1044 = int32(1)
	goto L1
L16:
	;
	if v99 == int32(0) {
		v1044 = v93
		goto L1
	} else {
		goto L17
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v99
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v105 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v120 != 0 {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 576, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 580, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 36, 4)))
	v112 = m.T0[v111].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18485088), v107, v108, v99, v108)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L4
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 580, 4)))
	if v114 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v119 = v112
	goto L18
L23:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 576, 4)))
	base.MemoryCopy(m, v99, v115, v114)
	goto L25
L24:
	;
	goto L25
L25:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 580, 4)))
	v119 = v117
	goto L18
L26:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F_my_free(m, v121)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L4
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v126 = v119 + v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
	v130 = v22 + int32(44)
	v133 = v99
	v141 = v4
	goto L30
L29:
	;
	goto L28
L30:
	;
	if base.Ui32(v133) < base.Ui32(v126) {
		goto L41
	} else {
		goto L42
	}
L32:
	;
	v898 = v885 & int32(3)
	if v898 != 0 {
		goto L159
	} else {
		goto L160
	}
L33:
	;
	v877 = v133
	v882 = v189
	v885 = v155
	goto L32
L34:
	;
	v770 = v757 & int32(3)
	if v770 != 0 {
		goto L149
	} else {
		goto L150
	}
L35:
	;
	v749 = v363
	v754 = v366
	v757 = v155
	goto L34
L36:
	;
	v642 = v629 & int32(3)
	if v642 != 0 {
		goto L139
	} else {
		goto L140
	}
L37:
	;
	v621 = v133
	v626 = v459
	v629 = v155
	goto L36
L38:
	;
	v614 = int32(0)
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v615 != 0 {
		v1044 = v614
		goto L1
	} else {
		goto L137
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
	F_my_free(m, v99)
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		goto L4
	} else {
		goto L136
	}
L40:
	;
	v566 = v22 + int32(48)
	v568 = int32(512)
	base.MemoryFill(m, v566, int32(0), v568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4))) = int32(16060348)
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 576, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 560, 4))) = v572
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 564, 4))) = v574
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 572, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 568, 4))) = v576
	v579 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v566, v568, v572, v574, v576)
	mBase = m.M
	v580 = m.ExcPending
	if v580 != 0 {
		goto L4
	} else {
		goto L134
	}
L41:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 88, 4)))
	v155 = m.T0[v154].(func(*base.Module, int32, int32, int32) int32)(m, int32(18485088), v133, v126)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L4
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	switch v141 - int32(96) {
	case 0:
		goto L40
	case 1:
		goto L130
	default:
		goto L129
	}
L44:
	;
	switch v141 - int32(96) {
	case 0:
		goto L47
	case 1:
		goto L46
	case 2:
		goto L45
	default:
		goto L48
	}
L45:
	;
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
	if v521 == int32(44) {
		goto L125
	} else {
		goto L126
	}
L46:
	;
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
	v430 = base.B2i32(v428 == int32(44))
	if v430 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L47:
	;
	v266 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
	if v141 != v266 {
		v363 = v133
		goto L76
	} else {
		goto L77
	}
L48:
	;
	if v141 == int32(34) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	if v141 != 0 {
		goto L30
	} else {
		goto L50
	}
L50:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
	if v161 != int32(44) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if base.Ui32(int32(16)) <= base.Ui32(v175) {
		goto L56
	} else {
		goto L57
	}
L52:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485128, 0, 4)))
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v161)), 1, 1))))
	if v167&int32(8) == int32(0) {
		goto L51
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v133 = v133 + int32(1)
	v141 = int32(0)
	goto L30
L55:
	;
	goto L54
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = int32(8765550)
	F_my_error(m, int32(1742), int32(0), v22+int32(16))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L4
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v175<<(uint(int32(3))%32))), 0, 4))) = v189
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
	if v191 != int32(96) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L39
L60:
	;
	if v191 == int32(34) {
		goto L40
	} else {
		goto L66
	}
L61:
	;
	if v191 != int32(34) {
		goto L60
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v133 = v133 + int32(1)
	v141 = v191
	goto L30
L64:
	;
	if v24&int64(4) == int64(0) {
		goto L60
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	v202 = int32(97)
	if v155 == int32(0) {
		v141 = v202
		goto L30
	} else {
		goto L67
	}
L67:
	;
	if base.Ui32(v155) < base.Ui32(int32(8)) {
		goto L33
	} else {
		goto L68
	}
L68:
	;
	v208 = v189 + v155
	if base.B2i32(base.Ui32(v189) < base.Ui32(v130))&base.B2i32(base.Ui32(v22+int32(40)) < base.Ui32(v208)) != 0 {
		goto L33
	} else {
		goto L69
	}
L69:
	;
	v214 = v133 + v155
	if base.B2i32(base.Ui32(v133) < base.Ui32(v130))&base.B2i32(base.Ui32(v22+int32(40)) < base.Ui32(v214)) != 0 {
		goto L33
	} else {
		goto L70
	}
L70:
	;
	if base.B2i32(base.Ui32(v189) < base.Ui32(v214))&base.B2i32(base.Ui32(v133) < base.Ui32(v208)) != 0 {
		goto L33
	} else {
		goto L71
	}
L71:
	;
	v225 = v155 & int32(-4)
	v227 = v133 + v225
	v230 = v133
	v232 = v189
	v235 = v225
	goto L72
L72:
	;
	v249, v249__h = base.Simd_p_fx481(m, v232, 0x0, 0x300000000)
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.Simd_p_i32x4_extract_lane(v249, v249__h, int32(0)))), 0, 4))) = v252
	v254 = int32(4)
	v259 = v235 - v254
	if v259 != 0 {
		v230 = v230 + v254
		v232 = v232 + v254
		v235 = v259
		goto L72
	} else {
		goto L74
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = base.Simd_p_i32x4_extract_lane(v249, v249__h, int32(3)) + int32(1)
	if v155 == v225 {
		v133 = v227
		v141 = v202
		goto L30
	} else {
		goto L75
	}
L74:
	;
	goto L73
L75:
	;
	v877 = v227
	v882 = v189 + v225
	v885 = v155 & int32(3)
	goto L32
L76:
	;
	if v155 == int32(0) {
		v133 = v363
		goto L30
	} else {
		goto L95
	}
L77:
	;
	v269 = v133 + int32(1)
	if base.Ui32(v269) < base.Ui32(v126) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v271 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 1))))
	if v141 == v271 {
		v363 = v269
		goto L76
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v276 = l0 + v273<<(uint(int32(3))%32)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 4, 4))) = v277 - v278
	v281 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))) = uint8(v281)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v277 + int32(1)
	v286 = F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m, v276)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L4
	} else {
		goto L82
	}
L81:
	;
	goto L80
L82:
	;
	if v286 != 0 {
		goto L40
	} else {
		goto L83
	}
L83:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v288 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v291 = int32(0)
	v296 = v288
	goto L87
L85:
	;
	v360 = int32(1)
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v360
	v133 = v269
	v141 = int32(98)
	goto L30
L87:
	;
	v311 = l0 + v291<<(uint(int32(3))%32)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 4, 4)))
	if v312 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v360 = v333 + int32(1)
	goto L86
L89:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v315 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 8)))
	v317 = int64(32)
	v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 8)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 108, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 4, 4)))
	v328 = m.T0[v327].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v314, base.I32_wrap_i64(v315), base.I32_wrap_i64(int64(base.Ui64(v315)>>(uint(v317)%64))), base.I32_wrap_i64(v320), base.I32_wrap_i64(int64(base.Ui64(v320)>>(uint(v317)%64))), int32(0))
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L4
	} else {
		goto L92
	}
L90:
	;
	v333 = v296
	goto L91
L91:
	;
	v336 = v291 + int32(1)
	if base.Ui32(v336) < base.Ui32(v333) {
		v291 = v336
		v296 = v333
		goto L87
	} else {
		goto L94
	}
L92:
	;
	if v328 == int32(0) {
		goto L40
	} else {
		goto L93
	}
L93:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v333 = v332
	goto L91
L94:
	;
	goto L88
L95:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4)))
	if base.Ui32(v155) < base.Ui32(int32(8)) {
		goto L35
	} else {
		goto L96
	}
L96:
	;
	v370 = v366 + v155
	if base.B2i32(base.Ui32(v366) < base.Ui32(v130))&base.B2i32(base.Ui32(v22+int32(40)) < base.Ui32(v370)) != 0 {
		goto L35
	} else {
		goto L97
	}
L97:
	;
	v376 = v363 + v155
	if base.B2i32(base.Ui32(v363) < base.Ui32(v130))&base.B2i32(base.Ui32(v22+int32(40)) < base.Ui32(v376)) != 0 {
		goto L35
	} else {
		goto L98
	}
L98:
	;
	if base.B2i32(base.Ui32(v366) < base.Ui32(v376))&base.B2i32(base.Ui32(v363) < base.Ui32(v370)) != 0 {
		goto L35
	} else {
		goto L99
	}
L99:
	;
	v387 = v155 & int32(-4)
	v389 = v363 + v387
	v392 = v363
	v394 = v366
	v397 = v387
	goto L100
L100:
	;
	v411, v411__h = base.Simd_p_fx481(m, v394, 0x0, 0x300000000)
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.Simd_p_i32x4_extract_lane(v411, v411__h, int32(0)))), 0, 4))) = v414
	v416 = int32(4)
	v421 = v397 - v416
	if v421 != 0 {
		v392 = v392 + v416
		v394 = v394 + v416
		v397 = v421
		goto L100
	} else {
		goto L102
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = base.Simd_p_i32x4_extract_lane(v411, v411__h, int32(3)) + int32(1)
	if v155 == v387 {
		v133 = v389
		goto L30
	} else {
		goto L103
	}
L102:
	;
	goto L101
L103:
	;
	v749 = v389
	v754 = v366 + v387
	v757 = v155 & int32(3)
	goto L34
L104:
	;
	if v428 == int32(34) {
		goto L40
	} else {
		goto L114
	}
L105:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485128, 0, 4)))
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434+v428)), 1, 1))))
	if v436&int32(8) == int32(0) {
		goto L104
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v443 = F__ZN8Sql_path10add_schemaEPPcb(m, l0, v22+int32(40))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L4
	} else {
		goto L109
	}
L108:
	;
	goto L107
L109:
	;
	if v428 == int32(44) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v447 = int32(0)
	goto L112
L111:
	;
	v447 = int32(98)
	goto L112
L112:
	;
	if v443 == int32(0) {
		v133 = v133 + int32(1)
		v141 = v447
		goto L30
	} else {
		goto L113
	}
L113:
	;
	goto L40
L114:
	;
	if v428 == int32(96) {
		goto L40
	} else {
		goto L115
	}
L115:
	;
	v456 = int32(97)
	if v155 == int32(0) {
		v141 = v456
		goto L30
	} else {
		goto L116
	}
L116:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4)))
	if base.Ui32(v155) < base.Ui32(int32(8)) {
		goto L37
	} else {
		goto L117
	}
L117:
	;
	v463 = v459 + v155
	if base.B2i32(base.Ui32(v459) < base.Ui32(v130))&base.B2i32(base.Ui32(v22+int32(40)) < base.Ui32(v463)) != 0 {
		goto L37
	} else {
		goto L118
	}
L118:
	;
	v469 = v133 + v155
	if base.B2i32(base.Ui32(v133) < base.Ui32(v130))&base.B2i32(base.Ui32(v22+int32(40)) < base.Ui32(v469)) != 0 {
		goto L37
	} else {
		goto L119
	}
L119:
	;
	if base.B2i32(base.Ui32(v459) < base.Ui32(v469))&base.B2i32(base.Ui32(v133) < base.Ui32(v463)) != 0 {
		goto L37
	} else {
		goto L120
	}
L120:
	;
	v480 = v155 & int32(-4)
	v482 = v133 + v480
	v485 = v133
	v487 = v459
	v490 = v480
	goto L121
L121:
	;
	v504, v504__h = base.Simd_p_fx481(m, v487, 0x0, 0x300000000)
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.Simd_p_i32x4_extract_lane(v504, v504__h, int32(0)))), 0, 4))) = v507
	v509 = int32(4)
	v514 = v490 - v509
	if v514 != 0 {
		v485 = v485 + v509
		v487 = v487 + v509
		v490 = v514
		goto L121
	} else {
		goto L123
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = base.Simd_p_i32x4_extract_lane(v504, v504__h, int32(3)) + int32(1)
	if v155 == v480 {
		v133 = v482
		v141 = v456
		goto L30
	} else {
		goto L124
	}
L123:
	;
	goto L122
L124:
	;
	v621 = v482
	v626 = v459 + v480
	v629 = v155 & int32(3)
	goto L36
L125:
	;
	v133 = v133 + int32(1)
	v141 = int32(0)
	goto L30
L126:
	;
	goto L127
L127:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485128, 0, 4)))
	v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528+v521)), 1, 1))))
	if v530&int32(8) == int32(0) {
		goto L40
	} else {
		goto L128
	}
L128:
	;
	v133 = v133 + int32(1)
	v141 = int32(98)
	goto L30
L129:
	;
	if v141 != int32(34) {
		goto L38
	} else {
		goto L133
	}
L130:
	;
	v542 = F__ZN8Sql_path10add_schemaEPPcb(m, l0, v22+int32(40))
	mBase = m.M
	v543 = m.ExcPending
	if v543 != 0 {
		goto L4
	} else {
		goto L131
	}
L131:
	;
	if v542 != 0 {
		goto L40
	} else {
		goto L132
	}
L132:
	;
	goto L38
L133:
	;
	goto L40
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4))) = v566
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4))) = int32(8765550)
	F_my_error(m, int32(1231), int32(0), v22+int32(32))
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L4
	} else {
		goto L135
	}
L135:
	;
	goto L39
L136:
	;
	v1044 = int32(1)
	goto L1
L137:
	;
	F_my_free(m, v99)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L4
	} else {
		goto L138
	}
L138:
	;
	v1044 = v614
	goto L1
L139:
	;
	v646 = v621
	v647 = v642
	v651 = v626
	goto L142
L140:
	;
	v674 = v621
	v675 = v642
	v679 = v626
	v682 = v629
	goto L141
L141:
	;
	if base.Ui32(v629-int32(1)) < base.Ui32(int32(3)) {
		v133 = v675
		v141 = v456
		goto L30
	} else {
		goto L145
	}
L142:
	;
	v664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 1))) = uint8(v664)
	v666 = int32(1)
	v667 = v651 + v666
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v667
	v670 = v646 + v666
	v672 = v647 - v666
	if v672 != 0 {
		v646 = v670
		v647 = v672
		v651 = v667
		goto L142
	} else {
		goto L144
	}
L143:
	;
	v674 = v670
	v675 = v670
	v679 = v667
	v682 = v629 & int32(-4)
	goto L141
L144:
	;
	goto L143
L145:
	;
	v699 = int32(0)
	goto L146
L146:
	;
	v714 = v674 + v699
	v715 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 0, 1))))
	v716 = v699 + v679
	v717 = int32(1)
	v718 = v716 + v717
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v718
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 0, 1))) = uint8(v715)
	v723 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714+v717)), 0, 1))))
	v724 = int32(2)
	v725 = v716 + v724
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v725
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 1))) = uint8(v723)
	v730 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714+v724)), 0, 1))))
	v731 = int32(3)
	v732 = v716 + v731
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v732
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 0, 1))) = uint8(v730)
	v737 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714+v731)), 0, 1))))
	v738 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v716 + v738
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 0, 1))) = uint8(v737)
	v743 = v699 + v738
	if v682 != v743 {
		v699 = v743
		goto L146
	} else {
		goto L148
	}
L147:
	;
	v133 = v674 + v743
	v141 = v456
	goto L30
L148:
	;
	goto L147
L149:
	;
	v774 = v749
	v775 = v770
	v779 = v754
	goto L152
L150:
	;
	v802 = v749
	v803 = v770
	v807 = v754
	v810 = v757
	goto L151
L151:
	;
	if base.Ui32(v757-int32(1)) < base.Ui32(int32(3)) {
		v133 = v803
		goto L30
	} else {
		goto L155
	}
L152:
	;
	v792 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 0, 1))) = uint8(v792)
	v794 = int32(1)
	v795 = v779 + v794
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v795
	v798 = v774 + v794
	v800 = v775 - v794
	if v800 != 0 {
		v774 = v798
		v775 = v800
		v779 = v795
		goto L152
	} else {
		goto L154
	}
L153:
	;
	v802 = v798
	v803 = v798
	v807 = v795
	v810 = v757 & int32(-4)
	goto L151
L154:
	;
	goto L153
L155:
	;
	v827 = int32(0)
	goto L156
L156:
	;
	v842 = v802 + v827
	v843 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842)), 0, 1))))
	v844 = v827 + v807
	v845 = int32(1)
	v846 = v844 + v845
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v846
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 0, 1))) = uint8(v843)
	v851 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842+v845)), 0, 1))))
	v852 = int32(2)
	v853 = v844 + v852
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v853
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 0, 1))) = uint8(v851)
	v858 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842+v852)), 0, 1))))
	v859 = int32(3)
	v860 = v844 + v859
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v860
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 0, 1))) = uint8(v858)
	v865 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842+v859)), 0, 1))))
	v866 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v844 + v866
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860)), 0, 1))) = uint8(v865)
	v871 = v827 + v866
	if v810 != v871 {
		v827 = v871
		goto L156
	} else {
		goto L158
	}
L157:
	;
	v133 = v802 + v871
	goto L30
L158:
	;
	goto L157
L159:
	;
	v902 = v877
	v903 = v898
	v907 = v882
	goto L162
L160:
	;
	v930 = v877
	v931 = v898
	v935 = v882
	v938 = v885
	goto L161
L161:
	;
	if base.Ui32(v885-int32(1)) < base.Ui32(int32(3)) {
		v133 = v931
		v141 = v202
		goto L30
	} else {
		goto L165
	}
L162:
	;
	v920 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v907)), 0, 1))) = uint8(v920)
	v922 = int32(1)
	v923 = v907 + v922
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v923
	v926 = v902 + v922
	v928 = v903 - v922
	if v928 != 0 {
		v902 = v926
		v903 = v928
		v907 = v923
		goto L162
	} else {
		goto L164
	}
L163:
	;
	v930 = v926
	v931 = v926
	v935 = v923
	v938 = v885 & int32(-4)
	goto L161
L164:
	;
	goto L163
L165:
	;
	v955 = int32(0)
	goto L166
L166:
	;
	v970 = v930 + v955
	v971 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 1))))
	v972 = v955 + v935
	v973 = int32(1)
	v974 = v972 + v973
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v974
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 0, 1))) = uint8(v971)
	v979 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+v973)), 0, 1))))
	v980 = int32(2)
	v981 = v972 + v980
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v981
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974)), 0, 1))) = uint8(v979)
	v986 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+v980)), 0, 1))))
	v987 = int32(3)
	v988 = v972 + v987
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v988
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v981)), 0, 1))) = uint8(v986)
	v993 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+v987)), 0, 1))))
	v994 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v972 + v994
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 0, 1))) = uint8(v993)
	v999 = v955 + v994
	if v938 != v999 {
		v955 = v999
		goto L166
	} else {
		goto L168
	}
L167:
	;
	v133 = v930 + v999
	v141 = v202
	goto L30
L168:
	;
	goto L167
L169:
	;
	v1028 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 592, 1))) = uint8(v1028)
	goto L172
L170:
	;
	goto L171
L171:
	;
	{
		m.ExcTag = uint32(v1021)
		m.ExcVals[0] = uint64(v1022)
		m.ExcPending = 1
	}
	goto L176
L172:
	;
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 576, 4)))
	F_my_free(m, v1030)
	mBase = m.M
	v1032 = m.ExcPending
	if v1032 != 0 {
		goto L174
	} else {
		goto L175
	}
L173:
	;
	goto L171
L174:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v1040 = m.ExcPending
	if v1040 != 0 {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	goto L173
L176:
	;
	return int32(0)
L177:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L178:
	;
	v1064 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 592, 1))) = uint8(v1064)
	goto L181
L179:
	;
	goto L180
L180:
	;
	m.G0 = v22 + int32(736)
	return v1044
L181:
	;
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 576, 4)))
	F_my_free(m, v1066)
	mBase = m.M
	v1068 = m.ExcPending
	if v1068 != 0 {
		goto L183
	} else {
		goto L184
	}
L182:
	;
	goto L180
L183:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v1074 = m.ExcPending
	if v1074 != 0 {
		goto L176
	} else {
		goto L185
	}
L184:
	;
	goto L182
L185:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN8Sql_pathD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v3 != 0 {
		v4 = m.G0
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		F_my_free(m, v5)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN8Temporal18sql_mode_for_datesEP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 4)))
	return v2 & int32(58720256)
}
func F__ZN8feedback8Url_httpD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int64
	_ = v48
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16883072)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	F_my_free(m, v6)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		F_my_free(m, v9)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			F_my_free(m, v12)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v15 = int32(0)
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
				v19 = m.T0[v18].(func(*base.Module, int32, int32, int32) int32)(m, l0, v15, v15)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16883160)
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					F_my_free(m, v29)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if l0 == int32(0) {
						} else {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v41 == int32(0) {
							} else {
								v45 = F_malloc_usable_size(m, l0)
								mBase = m.M
								v48 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v45))
							}
						}
						F_dlfree(m, l0)
						mBase = m.M
						return
					}
				}
			}
		}
	}
}
func F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	v13 = l0 + int32(28)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v16 == int32(0) {
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
		if v19 == int32(0) {
		} else {
			v23 = l0 + int32(40)
			for {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
				v31 = base.AtomicRmwCmpxchg32(m, v23, int32(0), v27, v27|int32(-2147483648))
				if v27 != v31 {
					continue
				} else {
					break
				}
				break
			}
			v34 = l0 + int32(36)
			for {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				v42 = base.AtomicRmwCmpxchg32(m, v34, int32(0), v38, v38+int32(1))
				if v38 != v42 {
					continue
				} else {
					break
				}
				break
			}
			v44 = int32(2147483647)
			F___wasilibc_futex_wake_wasix(m, v34, v44)
			mBase = m.M
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			if v46&v44 == int32(0) {
			} else {
				v52 = v46
				for {
					F___wait(m, v23, int32(0), v52)
					mBase = m.M
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
					if v56&int32(2147483647) != 0 {
						v52 = v56
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	v67 = l0 + int32(76)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v70 == int32(0) {
	} else {
		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4)))
		if v73 == int32(0) {
		} else {
			v77 = l0 + int32(88)
			for {
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
				v85 = base.AtomicRmwCmpxchg32(m, v77, int32(0), v81, v81|int32(-2147483648))
				if v81 != v85 {
					continue
				} else {
					break
				}
				break
			}
			v88 = l0 + int32(84)
			for {
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
				v96 = base.AtomicRmwCmpxchg32(m, v88, int32(0), v92, v92+int32(1))
				if v92 != v96 {
					continue
				} else {
					break
				}
				break
			}
			v98 = int32(2147483647)
			F___wasilibc_futex_wake_wasix(m, v88, v98)
			mBase = m.M
			v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
			if v100&v98 == int32(0) {
			} else {
				v106 = v100
				for {
					F___wait(m, v77, int32(0), v106)
					mBase = m.M
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
					if v110&int32(2147483647) != 0 {
						v106 = v110
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	return
}
