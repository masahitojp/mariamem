package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_loadX509orX509REQFromBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v55 int32
	_ = v55
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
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
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	v8 = m.G0
	v10 = v8 - int32(1424)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1420, 4))) = int32(0)
	if l2 == int32(1) {
		v16 = int32(0)
		base.MemoryFill(m, v10, v16, int32(140))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l5
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = l4
		v25 = F_PemToDer(m, l0, l1, l3, v10+int32(1420), v16, v10, v16)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if v25 == int32(0) {
				v44 = v25
				v45 = int32(0)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1420, 4)))
				if v46 == v45 {
					v168 = v45
					v169 = v44
					if v169 != 0 {
						F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
						mBase = m.M
						v177 = m.ExcPending
						if v177 != 0 {
							return int32(0)
						} else {
							m.G0 = v10 + int32(1424)
							return v168
						}
					} else {
						m.G0 = v10 + int32(1424)
						return v168
					}
				} else {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
					if v49 == int32(0) {
						v168 = v45
						v169 = v44
						if v169 != 0 {
							F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
							mBase = m.M
							v177 = m.ExcPending
							if v177 != 0 {
								return int32(0)
							} else {
								m.G0 = v10 + int32(1424)
								return v168
							}
						} else {
							m.G0 = v10 + int32(1424)
							return v168
						}
					} else {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
						v53 = int32(0)
						v54, v54__h = 0x0, 0x0
						if v10 != 0 {
							v55 = int32(0)
							base.MemoryFill(m, v10, v55, int32(1420))
							v58, v58__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v10, int32(1272), v58, v58__h)
							v61 = int32(12)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1148, 1))) = uint8(v61)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1136, 1))) = uint8(v61)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1124, 1))) = uint8(v61)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1112, 1))) = uint8(v61)
							v69 = int32(19)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1100, 1))) = uint8(v69)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1088, 1))) = uint8(v61)
							v73 = int32(127)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1006, 2))) = uint16(v73)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 856, 4))) = v53
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 852, 4))) = v52
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 844, 4))) = v49
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))) = uint8(v61)
							base.Simd_p_v128_store(m, v10, int32(1256), v54, v54__h)
							base.Simd_p_v128_store(m, v10, int32(1288), v54, v54__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1304, 4))) = v55
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1252, 4))) = v53
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1276, 4))) = int32(-2)
						} else {
						}
						if l3 != int32(44) {
							v92 = l3
						} else {
							v92 = int32(0)
						}
						v93 = int32(0)
						v96 = F_ParseCertRelative(m, v10, v92, v93, v93, v93)
						mBase = m.M
						v97 = m.ExcPending
						if v97 != 0 {
							return int32(0)
						} else {
							if v96 != 0 {
								v159 = v45
								v160 = v96
								F_FreeDecodedCert(m, v10)
								mBase = m.M
								v163 = m.ExcPending
								if v163 != 0 {
									return int32(0)
								} else {
									F_FreeDer(m, v10+int32(1420))
									mBase = m.M
									v167 = m.ExcPending
									if v167 != 0 {
										return int32(0)
									} else {
										v168 = v159
										v169 = v160
										if v169 != 0 {
											F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
											mBase = m.M
											v177 = m.ExcPending
											if v177 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(1424)
												return v168
											}
										} else {
											m.G0 = v10 + int32(1424)
											return v168
										}
									}
								}
							} else {
								if l3 != int32(44) {
								} else {
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 848, 4)))
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 852, 4)))
									if base.Ui32(v101) <= base.Ui32(v100) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 852, 4))) = v100
									}
								}
								v106 = F_wolfSSL_Malloc(m, int32(3420))
								mBase = m.M
								v107 = m.ExcPending
								if v107 != 0 {
									return int32(0)
								} else {
									if v106 == int32(0) {
										v159 = v45
										v160 = int32(-303)
										F_FreeDecodedCert(m, v10)
										mBase = m.M
										v163 = m.ExcPending
										if v163 != 0 {
											return int32(0)
										} else {
											F_FreeDer(m, v10+int32(1420))
											mBase = m.M
											v167 = m.ExcPending
											if v167 != 0 {
												return int32(0)
											} else {
												v168 = v159
												v169 = v160
												if v169 != 0 {
													F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
													mBase = m.M
													v177 = m.ExcPending
													if v177 != 0 {
														return int32(0)
													} else {
														m.G0 = v10 + int32(1424)
														return v168
													}
												} else {
													m.G0 = v10 + int32(1424)
													return v168
												}
											}
										}
									} else {
										v111 = int32(1)
										v112 = int32(0)
										if v106 != 0 {
											v113 = int32(0)
											base.MemoryFill(m, v106, v113, int32(3420))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 156, 4))) = v112
											v120 = int32(1280)
											base.MemoryFill(m, v106+int32(760), v113, v120)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2040, 4))) = v112
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 752, 4))) = v106 + int32(764)
											base.MemoryFill(m, v106+int32(2052), v113, v120)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 3332, 4))) = v112
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2044, 4))) = v106 + int32(2056)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 160, 1))) = uint8(v111)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(164))), 0, 4))) = int32(1)
										} else {
										}
										v140 = F_CopyDecodedToX509(m, v106, v10)
										mBase = m.M
										v141 = m.ExcPending
										if v141 != 0 {
											return int32(0)
										} else {
											if v140 == int32(0) {
												v159 = v106
												v160 = int32(0)
												F_FreeDecodedCert(m, v10)
												mBase = m.M
												v163 = m.ExcPending
												if v163 != 0 {
													return int32(0)
												} else {
													F_FreeDer(m, v10+int32(1420))
													mBase = m.M
													v167 = m.ExcPending
													if v167 != 0 {
														return int32(0)
													} else {
														v168 = v159
														v169 = v160
														if v169 != 0 {
															F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
															mBase = m.M
															v177 = m.ExcPending
															if v177 != 0 {
																return int32(0)
															} else {
																m.G0 = v10 + int32(1424)
																return v168
															}
														} else {
															m.G0 = v10 + int32(1424)
															return v168
														}
													}
												}
											} else {
												v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 160, 1))))
												if v145 == int32(0) {
													v159 = v45
													v160 = v140
													F_FreeDecodedCert(m, v10)
													mBase = m.M
													v163 = m.ExcPending
													if v163 != 0 {
														return int32(0)
													} else {
														F_FreeDer(m, v10+int32(1420))
														mBase = m.M
														v167 = m.ExcPending
														if v167 != 0 {
															return int32(0)
														} else {
															v168 = v159
															v169 = v160
															if v169 != 0 {
																F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
																mBase = m.M
																v177 = m.ExcPending
																if v177 != 0 {
																	return int32(0)
																} else {
																	m.G0 = v10 + int32(1424)
																	return v168
																}
															} else {
																m.G0 = v10 + int32(1424)
																return v168
															}
														}
													}
												} else {
													v150 = int32(1)
													v152 = base.AtomicRmwSub32(m, v106+int32(164), int32(0), v150)
													if v152 != v150 {
														v159 = v45
														v160 = v140
														F_FreeDecodedCert(m, v10)
														mBase = m.M
														v163 = m.ExcPending
														if v163 != 0 {
															return int32(0)
														} else {
															F_FreeDer(m, v10+int32(1420))
															mBase = m.M
															v167 = m.ExcPending
															if v167 != 0 {
																return int32(0)
															} else {
																v168 = v159
																v169 = v160
																if v169 != 0 {
																	F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
																	mBase = m.M
																	v177 = m.ExcPending
																	if v177 != 0 {
																		return int32(0)
																	} else {
																		m.G0 = v10 + int32(1424)
																		return v168
																	}
																} else {
																	m.G0 = v10 + int32(1424)
																	return v168
																}
															}
														}
													} else {
														F_FreeX509(m, v106)
														mBase = m.M
														v156 = m.ExcPending
														if v156 != 0 {
															return int32(0)
														} else {
															F_wolfSSL_Free(m, v106)
															mBase = m.M
															v158 = m.ExcPending
															if v158 != 0 {
																return int32(0)
															} else {
																v159 = v45
																v160 = v140
																F_FreeDecodedCert(m, v10)
																mBase = m.M
																v163 = m.ExcPending
																if v163 != 0 {
																	return int32(0)
																} else {
																	F_FreeDer(m, v10+int32(1420))
																	mBase = m.M
																	v167 = m.ExcPending
																	if v167 != 0 {
																		return int32(0)
																	} else {
																		v168 = v159
																		v169 = v160
																		if v169 != 0 {
																			F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
																			mBase = m.M
																			v177 = m.ExcPending
																			if v177 != 0 {
																				return int32(0)
																			} else {
																				m.G0 = v10 + int32(1424)
																				return v168
																			}
																		} else {
																			m.G0 = v10 + int32(1424)
																			return v168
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
				F_FreeDer(m, v10+int32(1420))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					v44 = v25
					v45 = int32(0)
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1420, 4)))
					if v46 == v45 {
						v168 = v45
						v169 = v44
						if v169 != 0 {
							F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
							mBase = m.M
							v177 = m.ExcPending
							if v177 != 0 {
								return int32(0)
							} else {
								m.G0 = v10 + int32(1424)
								return v168
							}
						} else {
							m.G0 = v10 + int32(1424)
							return v168
						}
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
						if v49 == int32(0) {
							v168 = v45
							v169 = v44
							if v169 != 0 {
								F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
								mBase = m.M
								v177 = m.ExcPending
								if v177 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(1424)
									return v168
								}
							} else {
								m.G0 = v10 + int32(1424)
								return v168
							}
						} else {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
							v53 = int32(0)
							v54, v54__h = 0x0, 0x0
							if v10 != 0 {
								v55 = int32(0)
								base.MemoryFill(m, v10, v55, int32(1420))
								v58, v58__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v10, int32(1272), v58, v58__h)
								v61 = int32(12)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1148, 1))) = uint8(v61)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1136, 1))) = uint8(v61)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1124, 1))) = uint8(v61)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1112, 1))) = uint8(v61)
								v69 = int32(19)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1100, 1))) = uint8(v69)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1088, 1))) = uint8(v61)
								v73 = int32(127)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1006, 2))) = uint16(v73)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 856, 4))) = v53
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 852, 4))) = v52
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 844, 4))) = v49
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))) = uint8(v61)
								base.Simd_p_v128_store(m, v10, int32(1256), v54, v54__h)
								base.Simd_p_v128_store(m, v10, int32(1288), v54, v54__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1304, 4))) = v55
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1252, 4))) = v53
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1276, 4))) = int32(-2)
							} else {
							}
							if l3 != int32(44) {
								v92 = l3
							} else {
								v92 = int32(0)
							}
							v93 = int32(0)
							v96 = F_ParseCertRelative(m, v10, v92, v93, v93, v93)
							mBase = m.M
							v97 = m.ExcPending
							if v97 != 0 {
								return int32(0)
							} else {
								if v96 != 0 {
									v159 = v45
									v160 = v96
									F_FreeDecodedCert(m, v10)
									mBase = m.M
									v163 = m.ExcPending
									if v163 != 0 {
										return int32(0)
									} else {
										F_FreeDer(m, v10+int32(1420))
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return int32(0)
										} else {
											v168 = v159
											v169 = v160
											if v169 != 0 {
												F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
												mBase = m.M
												v177 = m.ExcPending
												if v177 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(1424)
													return v168
												}
											} else {
												m.G0 = v10 + int32(1424)
												return v168
											}
										}
									}
								} else {
									if l3 != int32(44) {
									} else {
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 848, 4)))
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 852, 4)))
										if base.Ui32(v101) <= base.Ui32(v100) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 852, 4))) = v100
										}
									}
									v106 = F_wolfSSL_Malloc(m, int32(3420))
									mBase = m.M
									v107 = m.ExcPending
									if v107 != 0 {
										return int32(0)
									} else {
										if v106 == int32(0) {
											v159 = v45
											v160 = int32(-303)
											F_FreeDecodedCert(m, v10)
											mBase = m.M
											v163 = m.ExcPending
											if v163 != 0 {
												return int32(0)
											} else {
												F_FreeDer(m, v10+int32(1420))
												mBase = m.M
												v167 = m.ExcPending
												if v167 != 0 {
													return int32(0)
												} else {
													v168 = v159
													v169 = v160
													if v169 != 0 {
														F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
														mBase = m.M
														v177 = m.ExcPending
														if v177 != 0 {
															return int32(0)
														} else {
															m.G0 = v10 + int32(1424)
															return v168
														}
													} else {
														m.G0 = v10 + int32(1424)
														return v168
													}
												}
											}
										} else {
											v111 = int32(1)
											v112 = int32(0)
											if v106 != 0 {
												v113 = int32(0)
												base.MemoryFill(m, v106, v113, int32(3420))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 156, 4))) = v112
												v120 = int32(1280)
												base.MemoryFill(m, v106+int32(760), v113, v120)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2040, 4))) = v112
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 752, 4))) = v106 + int32(764)
												base.MemoryFill(m, v106+int32(2052), v113, v120)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 3332, 4))) = v112
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2044, 4))) = v106 + int32(2056)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 160, 1))) = uint8(v111)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(164))), 0, 4))) = int32(1)
											} else {
											}
											v140 = F_CopyDecodedToX509(m, v106, v10)
											mBase = m.M
											v141 = m.ExcPending
											if v141 != 0 {
												return int32(0)
											} else {
												if v140 == int32(0) {
													v159 = v106
													v160 = int32(0)
													F_FreeDecodedCert(m, v10)
													mBase = m.M
													v163 = m.ExcPending
													if v163 != 0 {
														return int32(0)
													} else {
														F_FreeDer(m, v10+int32(1420))
														mBase = m.M
														v167 = m.ExcPending
														if v167 != 0 {
															return int32(0)
														} else {
															v168 = v159
															v169 = v160
															if v169 != 0 {
																F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
																mBase = m.M
																v177 = m.ExcPending
																if v177 != 0 {
																	return int32(0)
																} else {
																	m.G0 = v10 + int32(1424)
																	return v168
																}
															} else {
																m.G0 = v10 + int32(1424)
																return v168
															}
														}
													}
												} else {
													v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 160, 1))))
													if v145 == int32(0) {
														v159 = v45
														v160 = v140
														F_FreeDecodedCert(m, v10)
														mBase = m.M
														v163 = m.ExcPending
														if v163 != 0 {
															return int32(0)
														} else {
															F_FreeDer(m, v10+int32(1420))
															mBase = m.M
															v167 = m.ExcPending
															if v167 != 0 {
																return int32(0)
															} else {
																v168 = v159
																v169 = v160
																if v169 != 0 {
																	F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
																	mBase = m.M
																	v177 = m.ExcPending
																	if v177 != 0 {
																		return int32(0)
																	} else {
																		m.G0 = v10 + int32(1424)
																		return v168
																	}
																} else {
																	m.G0 = v10 + int32(1424)
																	return v168
																}
															}
														}
													} else {
														v150 = int32(1)
														v152 = base.AtomicRmwSub32(m, v106+int32(164), int32(0), v150)
														if v152 != v150 {
															v159 = v45
															v160 = v140
															F_FreeDecodedCert(m, v10)
															mBase = m.M
															v163 = m.ExcPending
															if v163 != 0 {
																return int32(0)
															} else {
																F_FreeDer(m, v10+int32(1420))
																mBase = m.M
																v167 = m.ExcPending
																if v167 != 0 {
																	return int32(0)
																} else {
																	v168 = v159
																	v169 = v160
																	if v169 != 0 {
																		F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
																		mBase = m.M
																		v177 = m.ExcPending
																		if v177 != 0 {
																			return int32(0)
																		} else {
																			m.G0 = v10 + int32(1424)
																			return v168
																		}
																	} else {
																		m.G0 = v10 + int32(1424)
																		return v168
																	}
																}
															}
														} else {
															F_FreeX509(m, v106)
															mBase = m.M
															v156 = m.ExcPending
															if v156 != 0 {
																return int32(0)
															} else {
																F_wolfSSL_Free(m, v106)
																mBase = m.M
																v158 = m.ExcPending
																if v158 != 0 {
																	return int32(0)
																} else {
																	v159 = v45
																	v160 = v140
																	F_FreeDecodedCert(m, v10)
																	mBase = m.M
																	v163 = m.ExcPending
																	if v163 != 0 {
																		return int32(0)
																	} else {
																		F_FreeDer(m, v10+int32(1420))
																		mBase = m.M
																		v167 = m.ExcPending
																		if v167 != 0 {
																			return int32(0)
																		} else {
																			v168 = v159
																			v169 = v160
																			if v169 != 0 {
																				F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
																				mBase = m.M
																				v177 = m.ExcPending
																				if v177 != 0 {
																					return int32(0)
																				} else {
																					m.G0 = v10 + int32(1424)
																					return v168
																				}
																			} else {
																				m.G0 = v10 + int32(1424)
																				return v168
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
	} else {
		v38 = F_AllocDer(m, v10+int32(1420), l1, l3, int32(0))
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return int32(0)
		} else {
			if v38 != 0 {
				v44 = v38
			} else {
				if l1 != 0 {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1420, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
					base.MemoryCopy(m, v41, l0, l1)
				} else {
				}
				v44 = int32(0)
			}
			v45 = int32(0)
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1420, 4)))
			if v46 == v45 {
				v168 = v45
				v169 = v44
				if v169 != 0 {
					F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
					mBase = m.M
					v177 = m.ExcPending
					if v177 != 0 {
						return int32(0)
					} else {
						m.G0 = v10 + int32(1424)
						return v168
					}
				} else {
					m.G0 = v10 + int32(1424)
					return v168
				}
			} else {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
				if v49 == int32(0) {
					v168 = v45
					v169 = v44
					if v169 != 0 {
						F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
						mBase = m.M
						v177 = m.ExcPending
						if v177 != 0 {
							return int32(0)
						} else {
							m.G0 = v10 + int32(1424)
							return v168
						}
					} else {
						m.G0 = v10 + int32(1424)
						return v168
					}
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
					v53 = int32(0)
					v54, v54__h = 0x0, 0x0
					if v10 != 0 {
						v55 = int32(0)
						base.MemoryFill(m, v10, v55, int32(1420))
						v58, v58__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v10, int32(1272), v58, v58__h)
						v61 = int32(12)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1148, 1))) = uint8(v61)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1136, 1))) = uint8(v61)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1124, 1))) = uint8(v61)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1112, 1))) = uint8(v61)
						v69 = int32(19)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1100, 1))) = uint8(v69)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1088, 1))) = uint8(v61)
						v73 = int32(127)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1006, 2))) = uint16(v73)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 856, 4))) = v53
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 852, 4))) = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 844, 4))) = v49
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))) = uint8(v61)
						base.Simd_p_v128_store(m, v10, int32(1256), v54, v54__h)
						base.Simd_p_v128_store(m, v10, int32(1288), v54, v54__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1304, 4))) = v55
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1252, 4))) = v53
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1276, 4))) = int32(-2)
					} else {
					}
					if l3 != int32(44) {
						v92 = l3
					} else {
						v92 = int32(0)
					}
					v93 = int32(0)
					v96 = F_ParseCertRelative(m, v10, v92, v93, v93, v93)
					mBase = m.M
					v97 = m.ExcPending
					if v97 != 0 {
						return int32(0)
					} else {
						if v96 != 0 {
							v159 = v45
							v160 = v96
							F_FreeDecodedCert(m, v10)
							mBase = m.M
							v163 = m.ExcPending
							if v163 != 0 {
								return int32(0)
							} else {
								F_FreeDer(m, v10+int32(1420))
								mBase = m.M
								v167 = m.ExcPending
								if v167 != 0 {
									return int32(0)
								} else {
									v168 = v159
									v169 = v160
									if v169 != 0 {
										F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
										mBase = m.M
										v177 = m.ExcPending
										if v177 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(1424)
											return v168
										}
									} else {
										m.G0 = v10 + int32(1424)
										return v168
									}
								}
							}
						} else {
							if l3 != int32(44) {
							} else {
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 848, 4)))
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 852, 4)))
								if base.Ui32(v101) <= base.Ui32(v100) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 852, 4))) = v100
								}
							}
							v106 = F_wolfSSL_Malloc(m, int32(3420))
							mBase = m.M
							v107 = m.ExcPending
							if v107 != 0 {
								return int32(0)
							} else {
								if v106 == int32(0) {
									v159 = v45
									v160 = int32(-303)
									F_FreeDecodedCert(m, v10)
									mBase = m.M
									v163 = m.ExcPending
									if v163 != 0 {
										return int32(0)
									} else {
										F_FreeDer(m, v10+int32(1420))
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return int32(0)
										} else {
											v168 = v159
											v169 = v160
											if v169 != 0 {
												F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
												mBase = m.M
												v177 = m.ExcPending
												if v177 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(1424)
													return v168
												}
											} else {
												m.G0 = v10 + int32(1424)
												return v168
											}
										}
									}
								} else {
									v111 = int32(1)
									v112 = int32(0)
									if v106 != 0 {
										v113 = int32(0)
										base.MemoryFill(m, v106, v113, int32(3420))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 156, 4))) = v112
										v120 = int32(1280)
										base.MemoryFill(m, v106+int32(760), v113, v120)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2040, 4))) = v112
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 752, 4))) = v106 + int32(764)
										base.MemoryFill(m, v106+int32(2052), v113, v120)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 3332, 4))) = v112
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2044, 4))) = v106 + int32(2056)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 160, 1))) = uint8(v111)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(164))), 0, 4))) = int32(1)
									} else {
									}
									v140 = F_CopyDecodedToX509(m, v106, v10)
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										return int32(0)
									} else {
										if v140 == int32(0) {
											v159 = v106
											v160 = int32(0)
											F_FreeDecodedCert(m, v10)
											mBase = m.M
											v163 = m.ExcPending
											if v163 != 0 {
												return int32(0)
											} else {
												F_FreeDer(m, v10+int32(1420))
												mBase = m.M
												v167 = m.ExcPending
												if v167 != 0 {
													return int32(0)
												} else {
													v168 = v159
													v169 = v160
													if v169 != 0 {
														F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
														mBase = m.M
														v177 = m.ExcPending
														if v177 != 0 {
															return int32(0)
														} else {
															m.G0 = v10 + int32(1424)
															return v168
														}
													} else {
														m.G0 = v10 + int32(1424)
														return v168
													}
												}
											}
										} else {
											v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 160, 1))))
											if v145 == int32(0) {
												v159 = v45
												v160 = v140
												F_FreeDecodedCert(m, v10)
												mBase = m.M
												v163 = m.ExcPending
												if v163 != 0 {
													return int32(0)
												} else {
													F_FreeDer(m, v10+int32(1420))
													mBase = m.M
													v167 = m.ExcPending
													if v167 != 0 {
														return int32(0)
													} else {
														v168 = v159
														v169 = v160
														if v169 != 0 {
															F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
															mBase = m.M
															v177 = m.ExcPending
															if v177 != 0 {
																return int32(0)
															} else {
																m.G0 = v10 + int32(1424)
																return v168
															}
														} else {
															m.G0 = v10 + int32(1424)
															return v168
														}
													}
												}
											} else {
												v150 = int32(1)
												v152 = base.AtomicRmwSub32(m, v106+int32(164), int32(0), v150)
												if v152 != v150 {
													v159 = v45
													v160 = v140
													F_FreeDecodedCert(m, v10)
													mBase = m.M
													v163 = m.ExcPending
													if v163 != 0 {
														return int32(0)
													} else {
														F_FreeDer(m, v10+int32(1420))
														mBase = m.M
														v167 = m.ExcPending
														if v167 != 0 {
															return int32(0)
														} else {
															v168 = v159
															v169 = v160
															if v169 != 0 {
																F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
																mBase = m.M
																v177 = m.ExcPending
																if v177 != 0 {
																	return int32(0)
																} else {
																	m.G0 = v10 + int32(1424)
																	return v168
																}
															} else {
																m.G0 = v10 + int32(1424)
																return v168
															}
														}
													}
												} else {
													F_FreeX509(m, v106)
													mBase = m.M
													v156 = m.ExcPending
													if v156 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_Free(m, v106)
														mBase = m.M
														v158 = m.ExcPending
														if v158 != 0 {
															return int32(0)
														} else {
															v159 = v45
															v160 = v140
															F_FreeDecodedCert(m, v10)
															mBase = m.M
															v163 = m.ExcPending
															if v163 != 0 {
																return int32(0)
															} else {
																F_FreeDer(m, v10+int32(1420))
																mBase = m.M
																v167 = m.ExcPending
																if v167 != 0 {
																	return int32(0)
																} else {
																	v168 = v159
																	v169 = v160
																	if v169 != 0 {
																		F_WOLFSSL_ERROR_LINE(m, v169, int32(8534365), int32(6145), int32(8707391), int32(0))
																		mBase = m.M
																		v177 = m.ExcPending
																		if v177 != 0 {
																			return int32(0)
																		} else {
																			m.G0 = v10 + int32(1424)
																			return v168
																		}
																	} else {
																		m.G0 = v10 + int32(1424)
																		return v168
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
func F_load_4(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
	return v2
}
func F_lock_io_cache(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v7 = F___pthread_mutex_lock(m, v6)
	mBase = m.M
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 156, 4)))
	v10 = v8 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 156, 4))) = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 4)))
	if v12 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v107
L2:
	;
	v102 = F___pthread_mutex_unlock(m, v6)
	mBase = m.M
	v107 = int32(0)
	goto L1
L3:
	;
	if l0 == v12 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v76 = int32(1)
	if v10 == int32(0) {
		v107 = v76
		goto L1
	} else {
		goto L38
	}
L6:
	;
	v14 = int32(1)
	if v10 == int32(0) {
		v107 = v14
		goto L1
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	if v10 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	goto L10
L10:
	;
	v25 = F___pthread_cond_timedwait(m, v6+int32(80), v6, int32(0))
	mBase = m.M
	goto L12
L11:
	;
	v107 = v14
	goto L1
L12:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 156, 4)))
	if v26 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v30 = v6 + int32(80)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v32 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	goto L16
L16:
	;
	goto L27
L17:
	;
	goto L16
L18:
	;
	v36 = F___private_cond_signal(m, v30, int32(1))
	mBase = m.M
	goto L17
L19:
	;
	goto L20
L20:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	if v37 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v39 = v6 + int32(88)
	goto L24
L22:
	;
	goto L23
L23:
	;
	goto L17
L24:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v46 = base.AtomicRmwCmpxchg32(m, v39, int32(0), v42, v42+int32(1))
	if v42 != v46 {
		goto L24
	} else {
		goto L26
	}
L25:
	;
	F___wasilibc_futex_wake_wasix(m, v39, int32(1))
	mBase = m.M
	goto L23
L26:
	;
	goto L25
L27:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 152, 4)))
	if v63 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v75 = F___pthread_cond_timedwait(m, v6+int32(28), v6, int32(0))
	mBase = m.M
	goto L37
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 164, 4))) = int32(0)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 152, 4))) = v72
	goto L2
L31:
	;
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 136, 8)))
	if base.Ui64(l1) <= base.Ui64(v64) {
		goto L2
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 4)))
	if v69 != 0 {
		goto L29
	} else {
		goto L36
	}
L34:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 4)))
	if v66 == int32(0) {
		goto L30
	} else {
		goto L35
	}
L35:
	;
	goto L29
L36:
	;
	goto L30
L37:
	;
	goto L27
L38:
	;
	goto L39
L39:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 152, 4)))
	if v86 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v96 = F___pthread_cond_timedwait(m, v6+int32(28), v6, int32(0))
	mBase = m.M
	goto L48
L42:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 136, 8)))
	if base.Ui64(l1) <= base.Ui64(v87) {
		goto L2
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 156, 4)))
	if v92 == int32(0) {
		v107 = v76
		goto L1
	} else {
		goto L47
	}
L45:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 156, 4)))
	if v89 == int32(0) {
		v107 = v76
		goto L1
	} else {
		goto L46
	}
L46:
	;
	goto L41
L47:
	;
	goto L41
L48:
	;
	goto L39
}
