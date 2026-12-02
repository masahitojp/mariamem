package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ECDSA_do_sign(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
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
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(288)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(257)
	if l0 == v4 {
		v157 = v4
		m.G0 = v8 + int32(288)
		return v157
	} else {
		if l2 == int32(0) {
			v157 = v4
			m.G0 = v8 + int32(288)
			return v157
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			if v16 == int32(0) {
				v157 = v4
				m.G0 = v8 + int32(288)
				return v157
			} else {
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 1))))
				if v19&int32(1) == int32(0) {
					v24 = int32(0)
					v30 = int32(-1)
					if l2 == v24 {
						v134 = v30
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
						if v33 == int32(0) {
							v134 = v30
						} else {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							if v36 == int32(0) {
								v134 = v30
							} else {
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
								if v39 < int32(0) {
									v123 = v30
									v124 = v24
								} else {
									v42 = F_wc_ecc_is_valid_idx(m, v39)
									mBase = m.M
									if v42 == int32(0) {
										v123 = v30
										v124 = v24
									} else {
										v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = v46
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4))) = v48*int32(52) + int32(18535264)
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										if v54 != 0 {
											v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
											if v55 == int32(0) {
												v123 = v30
												v124 = v24
											} else {
												v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
												if v58 != 0 {
													v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
													if v59 == int32(0) {
														v84 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v84)
														v123 = v30
														v124 = v24
													} else {
														v62 = F_sp_copy(m, v59, v55)
														mBase = m.M
														if v62 != 0 {
															v84 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v84)
															v123 = v30
															v124 = v24
														} else {
															v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
															if v64 != 0 {
																v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
																if v65 == int32(0) {
																	v84 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v84)
																	v123 = v30
																	v124 = v24
																} else {
																	v70 = F_sp_copy(m, v65, v55+int32(2060))
																	mBase = m.M
																	if v70 != 0 {
																		v84 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v84)
																		v123 = v30
																		v124 = v24
																	} else {
																		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
																		if v72 == int32(0) {
																			v87 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v87)
																			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
																			v93 = F_wc_ecc_copy_point(m, v90, v33+int32(24))
																			mBase = m.M
																			if v93 != 0 {
																				v123 = v30
																				v124 = v24
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(1)
																				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																				if v98 == int32(0) {
																					v118 = int32(1)
																					v123 = v118
																					v124 = v118
																				} else {
																					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
																					if v101 == int32(0) {
																						v123 = v30
																						v124 = v24
																					} else {
																						v105 = v33 + int32(6208)
																						v106 = F_sp_copy(m, v101, v105)
																						mBase = m.M
																						if v106 != 0 {
																							v123 = v30
																							v124 = v24
																						} else {
																							v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 2))))
																							if v107 == int32(0) {
																								v118 = int32(1)
																								v123 = v118
																								v124 = v118
																							} else {
																								if v54 != 0 {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(2)
																									v118 = int32(1)
																									v123 = v118
																									v124 = v118
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(3)
																									v114 = int32(1)
																									v123 = v114
																									v124 = v114
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
																			if v75 == int32(0) {
																				v84 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v84)
																				v123 = v30
																				v124 = v24
																			} else {
																				v80 = F_sp_copy(m, v75, v55+int32(4120))
																				mBase = m.M
																				if v80 == int32(0) {
																					v87 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v87)
																					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
																					v93 = F_wc_ecc_copy_point(m, v90, v33+int32(24))
																					mBase = m.M
																					if v93 != 0 {
																						v123 = v30
																						v124 = v24
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(1)
																						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																						if v98 == int32(0) {
																							v118 = int32(1)
																							v123 = v118
																							v124 = v118
																						} else {
																							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
																							if v101 == int32(0) {
																								v123 = v30
																								v124 = v24
																							} else {
																								v105 = v33 + int32(6208)
																								v106 = F_sp_copy(m, v101, v105)
																								mBase = m.M
																								if v106 != 0 {
																									v123 = v30
																									v124 = v24
																								} else {
																									v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 2))))
																									if v107 == int32(0) {
																										v118 = int32(1)
																										v123 = v118
																										v124 = v118
																									} else {
																										if v54 != 0 {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(2)
																											v118 = int32(1)
																											v123 = v118
																											v124 = v118
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(3)
																											v114 = int32(1)
																											v123 = v114
																											v124 = v114
																										}
																									}
																								}
																							}
																						}
																					}
																				} else {
																					v84 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v84)
																					v123 = v30
																					v124 = v24
																				}
																			}
																		}
																	}
																}
															} else {
																v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
																if v72 == int32(0) {
																	v87 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v87)
																	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
																	v93 = F_wc_ecc_copy_point(m, v90, v33+int32(24))
																	mBase = m.M
																	if v93 != 0 {
																		v123 = v30
																		v124 = v24
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(1)
																		v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																		if v98 == int32(0) {
																			v118 = int32(1)
																			v123 = v118
																			v124 = v118
																		} else {
																			v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
																			if v101 == int32(0) {
																				v123 = v30
																				v124 = v24
																			} else {
																				v105 = v33 + int32(6208)
																				v106 = F_sp_copy(m, v101, v105)
																				mBase = m.M
																				if v106 != 0 {
																					v123 = v30
																					v124 = v24
																				} else {
																					v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 2))))
																					if v107 == int32(0) {
																						v118 = int32(1)
																						v123 = v118
																						v124 = v118
																					} else {
																						if v54 != 0 {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(2)
																							v118 = int32(1)
																							v123 = v118
																							v124 = v118
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(3)
																							v114 = int32(1)
																							v123 = v114
																							v124 = v114
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
																	if v75 == int32(0) {
																		v84 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v84)
																		v123 = v30
																		v124 = v24
																	} else {
																		v80 = F_sp_copy(m, v75, v55+int32(4120))
																		mBase = m.M
																		if v80 == int32(0) {
																			v87 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v87)
																			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
																			v93 = F_wc_ecc_copy_point(m, v90, v33+int32(24))
																			mBase = m.M
																			if v93 != 0 {
																				v123 = v30
																				v124 = v24
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(1)
																				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																				if v98 == int32(0) {
																					v118 = int32(1)
																					v123 = v118
																					v124 = v118
																				} else {
																					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
																					if v101 == int32(0) {
																						v123 = v30
																						v124 = v24
																					} else {
																						v105 = v33 + int32(6208)
																						v106 = F_sp_copy(m, v101, v105)
																						mBase = m.M
																						if v106 != 0 {
																							v123 = v30
																							v124 = v24
																						} else {
																							v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 2))))
																							if v107 == int32(0) {
																								v118 = int32(1)
																								v123 = v118
																								v124 = v118
																							} else {
																								if v54 != 0 {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(2)
																									v118 = int32(1)
																									v123 = v118
																									v124 = v118
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(3)
																									v114 = int32(1)
																									v123 = v114
																									v124 = v114
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v84 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v84)
																			v123 = v30
																			v124 = v24
																		}
																	}
																}
															}
														}
													}
												} else {
													v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
													if v64 != 0 {
														v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
														if v65 == int32(0) {
															v84 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v84)
															v123 = v30
															v124 = v24
														} else {
															v70 = F_sp_copy(m, v65, v55+int32(2060))
															mBase = m.M
															if v70 != 0 {
																v84 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v84)
																v123 = v30
																v124 = v24
															} else {
																v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
																if v72 == int32(0) {
																	v87 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v87)
																	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
																	v93 = F_wc_ecc_copy_point(m, v90, v33+int32(24))
																	mBase = m.M
																	if v93 != 0 {
																		v123 = v30
																		v124 = v24
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(1)
																		v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																		if v98 == int32(0) {
																			v118 = int32(1)
																			v123 = v118
																			v124 = v118
																		} else {
																			v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
																			if v101 == int32(0) {
																				v123 = v30
																				v124 = v24
																			} else {
																				v105 = v33 + int32(6208)
																				v106 = F_sp_copy(m, v101, v105)
																				mBase = m.M
																				if v106 != 0 {
																					v123 = v30
																					v124 = v24
																				} else {
																					v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 2))))
																					if v107 == int32(0) {
																						v118 = int32(1)
																						v123 = v118
																						v124 = v118
																					} else {
																						if v54 != 0 {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(2)
																							v118 = int32(1)
																							v123 = v118
																							v124 = v118
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(3)
																							v114 = int32(1)
																							v123 = v114
																							v124 = v114
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
																	if v75 == int32(0) {
																		v84 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v84)
																		v123 = v30
																		v124 = v24
																	} else {
																		v80 = F_sp_copy(m, v75, v55+int32(4120))
																		mBase = m.M
																		if v80 == int32(0) {
																			v87 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v87)
																			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
																			v93 = F_wc_ecc_copy_point(m, v90, v33+int32(24))
																			mBase = m.M
																			if v93 != 0 {
																				v123 = v30
																				v124 = v24
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(1)
																				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																				if v98 == int32(0) {
																					v118 = int32(1)
																					v123 = v118
																					v124 = v118
																				} else {
																					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
																					if v101 == int32(0) {
																						v123 = v30
																						v124 = v24
																					} else {
																						v105 = v33 + int32(6208)
																						v106 = F_sp_copy(m, v101, v105)
																						mBase = m.M
																						if v106 != 0 {
																							v123 = v30
																							v124 = v24
																						} else {
																							v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 2))))
																							if v107 == int32(0) {
																								v118 = int32(1)
																								v123 = v118
																								v124 = v118
																							} else {
																								if v54 != 0 {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(2)
																									v118 = int32(1)
																									v123 = v118
																									v124 = v118
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(3)
																									v114 = int32(1)
																									v123 = v114
																									v124 = v114
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v84 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v84)
																			v123 = v30
																			v124 = v24
																		}
																	}
																}
															}
														}
													} else {
														v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
														if v72 == int32(0) {
															v87 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v87)
															v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
															v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
															v93 = F_wc_ecc_copy_point(m, v90, v33+int32(24))
															mBase = m.M
															if v93 != 0 {
																v123 = v30
																v124 = v24
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(1)
																v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																if v98 == int32(0) {
																	v118 = int32(1)
																	v123 = v118
																	v124 = v118
																} else {
																	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
																	if v101 == int32(0) {
																		v123 = v30
																		v124 = v24
																	} else {
																		v105 = v33 + int32(6208)
																		v106 = F_sp_copy(m, v101, v105)
																		mBase = m.M
																		if v106 != 0 {
																			v123 = v30
																			v124 = v24
																		} else {
																			v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 2))))
																			if v107 == int32(0) {
																				v118 = int32(1)
																				v123 = v118
																				v124 = v118
																			} else {
																				if v54 != 0 {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(2)
																					v118 = int32(1)
																					v123 = v118
																					v124 = v118
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(3)
																					v114 = int32(1)
																					v123 = v114
																					v124 = v114
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
															if v75 == int32(0) {
																v84 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v84)
																v123 = v30
																v124 = v24
															} else {
																v80 = F_sp_copy(m, v75, v55+int32(4120))
																mBase = m.M
																if v80 == int32(0) {
																	v87 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v87)
																	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
																	v93 = F_wc_ecc_copy_point(m, v90, v33+int32(24))
																	mBase = m.M
																	if v93 != 0 {
																		v123 = v30
																		v124 = v24
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(1)
																		v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																		if v98 == int32(0) {
																			v118 = int32(1)
																			v123 = v118
																			v124 = v118
																		} else {
																			v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
																			if v101 == int32(0) {
																				v123 = v30
																				v124 = v24
																			} else {
																				v105 = v33 + int32(6208)
																				v106 = F_sp_copy(m, v101, v105)
																				mBase = m.M
																				if v106 != 0 {
																					v123 = v30
																					v124 = v24
																				} else {
																					v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 2))))
																					if v107 == int32(0) {
																						v118 = int32(1)
																						v123 = v118
																						v124 = v118
																					} else {
																						if v54 != 0 {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(2)
																							v118 = int32(1)
																							v123 = v118
																							v124 = v118
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(3)
																							v114 = int32(1)
																							v123 = v114
																							v124 = v114
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v84 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v84)
																	v123 = v30
																	v124 = v24
																}
															}
														}
													}
												}
											}
										} else {
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
											if v98 == int32(0) {
												v118 = int32(1)
												v123 = v118
												v124 = v118
											} else {
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
												if v101 == int32(0) {
													v123 = v30
													v124 = v24
												} else {
													v105 = v33 + int32(6208)
													v106 = F_sp_copy(m, v101, v105)
													mBase = m.M
													if v106 != 0 {
														v123 = v30
														v124 = v24
													} else {
														v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 2))))
														if v107 == int32(0) {
															v118 = int32(1)
															v123 = v118
															v124 = v118
														} else {
															if v54 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(2)
																v118 = int32(1)
																v123 = v118
																v124 = v118
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(3)
																v114 = int32(1)
																v123 = v114
																v124 = v114
															}
														}
													}
												}
											}
										}
									}
								}
								v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 1))))
								v128 = v125&int32(254) | v124
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 1))) = uint8(v128)
								v134 = v123
							}
						}
					}
					if v134 != int32(1) {
						v157 = v4
						m.G0 = v8 + int32(288)
						return v157
					} else {
						v142 = F_wolfSSL_ECDSA_sign(m, v8, l0, l1, v8+int32(16), v8+int32(12), l2)
						mBase = m.M
						v145 = m.ExcPending
						if v145 != 0 {
							return int32(0)
						} else {
							if v142 == int32(0) {
								v157 = v4
								m.G0 = v8 + int32(288)
								return v157
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v8 + int32(16)
								v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								v155 = F_wolfSSL_d2i_ECDSA_SIG(m, int32(0), v8+int32(8), v154)
								mBase = m.M
								v156 = m.ExcPending
								if v156 != 0 {
									return int32(0)
								} else {
									v157 = v155
									m.G0 = v8 + int32(288)
									return v157
								}
							}
						}
					}
				} else {
					v142 = F_wolfSSL_ECDSA_sign(m, v8, l0, l1, v8+int32(16), v8+int32(12), l2)
					mBase = m.M
					v145 = m.ExcPending
					if v145 != 0 {
						return int32(0)
					} else {
						if v142 == int32(0) {
							v157 = v4
							m.G0 = v8 + int32(288)
							return v157
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v8 + int32(16)
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v155 = F_wolfSSL_d2i_ECDSA_SIG(m, int32(0), v8+int32(8), v154)
							mBase = m.M
							v156 = m.ExcPending
							if v156 != 0 {
								return int32(0)
							} else {
								v157 = v155
								m.G0 = v8 + int32(288)
								return v157
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_ECDSA_do_verify(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v5
	v14 = int32(-1)
	if l0 == v5 {
		v163 = v14
		m.G0 = v10 + int32(16)
		return v163
	} else {
		if l2 == int32(0) {
			v163 = v14
			m.G0 = v10 + int32(16)
			return v163
		} else {
			if l3 == int32(0) {
				v163 = v14
				m.G0 = v10 + int32(16)
				return v163
			} else {
				if base.Ui32(l1-int32(65)) < base.Ui32(int32(-49)) {
					v163 = v14
					m.G0 = v10 + int32(16)
					return v163
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
					if v25 == int32(0) {
						v163 = v14
						m.G0 = v10 + int32(16)
						return v163
					} else {
						v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 1))))
						if v28&int32(1) == int32(0) {
							v33 = int32(0)
							v39 = int32(-1)
							if l3 == v33 {
								v143 = v39
							} else {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
								if v42 == int32(0) {
									v143 = v39
								} else {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									if v45 == int32(0) {
										v143 = v39
									} else {
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
										if v48 < int32(0) {
											v132 = v39
											v133 = v33
										} else {
											v51 = F_wc_ecc_is_valid_idx(m, v48)
											mBase = m.M
											if v51 == int32(0) {
												v132 = v39
												v133 = v33
											} else {
												v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
												v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v55
												v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v57*int32(52) + int32(18535264)
												v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
												if v63 != 0 {
													v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4)))
													if v64 == int32(0) {
														v132 = v39
														v133 = v33
													} else {
														v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
														if v67 != 0 {
															v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
															if v68 == int32(0) {
																v93 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v93)
																v132 = v39
																v133 = v33
															} else {
																v71 = F_sp_copy(m, v68, v64)
																mBase = m.M
																if v71 != 0 {
																	v93 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v93)
																	v132 = v39
																	v133 = v33
																} else {
																	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
																	if v73 != 0 {
																		v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
																		if v74 == int32(0) {
																			v93 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v93)
																			v132 = v39
																			v133 = v33
																		} else {
																			v79 = F_sp_copy(m, v74, v64+int32(2060))
																			mBase = m.M
																			if v79 != 0 {
																				v93 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v93)
																				v132 = v39
																				v133 = v33
																			} else {
																				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
																				if v81 == int32(0) {
																					v96 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v96)
																					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 12, 4)))
																					v102 = F_wc_ecc_copy_point(m, v99, v42+int32(24))
																					mBase = m.M
																					if v102 != 0 {
																						v132 = v39
																						v133 = v33
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(1)
																						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																						if v107 == int32(0) {
																							v127 = int32(1)
																							v132 = v127
																							v133 = v127
																						} else {
																							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
																							if v110 == int32(0) {
																								v132 = v39
																								v133 = v33
																							} else {
																								v114 = v42 + int32(6208)
																								v115 = F_sp_copy(m, v110, v114)
																								mBase = m.M
																								if v115 != 0 {
																									v132 = v39
																									v133 = v33
																								} else {
																									v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
																									if v116 == int32(0) {
																										v127 = int32(1)
																										v132 = v127
																										v133 = v127
																									} else {
																										if v63 != 0 {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(2)
																											v127 = int32(1)
																											v132 = v127
																											v133 = v127
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(3)
																											v123 = int32(1)
																											v132 = v123
																											v133 = v123
																										}
																									}
																								}
																							}
																						}
																					}
																				} else {
																					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
																					if v84 == int32(0) {
																						v93 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v93)
																						v132 = v39
																						v133 = v33
																					} else {
																						v89 = F_sp_copy(m, v84, v64+int32(4120))
																						mBase = m.M
																						if v89 == int32(0) {
																							v96 = int32(1)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v96)
																							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 12, 4)))
																							v102 = F_wc_ecc_copy_point(m, v99, v42+int32(24))
																							mBase = m.M
																							if v102 != 0 {
																								v132 = v39
																								v133 = v33
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(1)
																								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																								if v107 == int32(0) {
																									v127 = int32(1)
																									v132 = v127
																									v133 = v127
																								} else {
																									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
																									if v110 == int32(0) {
																										v132 = v39
																										v133 = v33
																									} else {
																										v114 = v42 + int32(6208)
																										v115 = F_sp_copy(m, v110, v114)
																										mBase = m.M
																										if v115 != 0 {
																											v132 = v39
																											v133 = v33
																										} else {
																											v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
																											if v116 == int32(0) {
																												v127 = int32(1)
																												v132 = v127
																												v133 = v127
																											} else {
																												if v63 != 0 {
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(2)
																													v127 = int32(1)
																													v132 = v127
																													v133 = v127
																												} else {
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(3)
																													v123 = int32(1)
																													v132 = v123
																													v133 = v123
																												}
																											}
																										}
																									}
																								}
																							}
																						} else {
																							v93 = int32(0)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v93)
																							v132 = v39
																							v133 = v33
																						}
																					}
																				}
																			}
																		}
																	} else {
																		v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
																		if v81 == int32(0) {
																			v96 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v96)
																			v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 12, 4)))
																			v102 = F_wc_ecc_copy_point(m, v99, v42+int32(24))
																			mBase = m.M
																			if v102 != 0 {
																				v132 = v39
																				v133 = v33
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(1)
																				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																				if v107 == int32(0) {
																					v127 = int32(1)
																					v132 = v127
																					v133 = v127
																				} else {
																					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
																					if v110 == int32(0) {
																						v132 = v39
																						v133 = v33
																					} else {
																						v114 = v42 + int32(6208)
																						v115 = F_sp_copy(m, v110, v114)
																						mBase = m.M
																						if v115 != 0 {
																							v132 = v39
																							v133 = v33
																						} else {
																							v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
																							if v116 == int32(0) {
																								v127 = int32(1)
																								v132 = v127
																								v133 = v127
																							} else {
																								if v63 != 0 {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(2)
																									v127 = int32(1)
																									v132 = v127
																									v133 = v127
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(3)
																									v123 = int32(1)
																									v132 = v123
																									v133 = v123
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
																			if v84 == int32(0) {
																				v93 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v93)
																				v132 = v39
																				v133 = v33
																			} else {
																				v89 = F_sp_copy(m, v84, v64+int32(4120))
																				mBase = m.M
																				if v89 == int32(0) {
																					v96 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v96)
																					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 12, 4)))
																					v102 = F_wc_ecc_copy_point(m, v99, v42+int32(24))
																					mBase = m.M
																					if v102 != 0 {
																						v132 = v39
																						v133 = v33
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(1)
																						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																						if v107 == int32(0) {
																							v127 = int32(1)
																							v132 = v127
																							v133 = v127
																						} else {
																							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
																							if v110 == int32(0) {
																								v132 = v39
																								v133 = v33
																							} else {
																								v114 = v42 + int32(6208)
																								v115 = F_sp_copy(m, v110, v114)
																								mBase = m.M
																								if v115 != 0 {
																									v132 = v39
																									v133 = v33
																								} else {
																									v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
																									if v116 == int32(0) {
																										v127 = int32(1)
																										v132 = v127
																										v133 = v127
																									} else {
																										if v63 != 0 {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(2)
																											v127 = int32(1)
																											v132 = v127
																											v133 = v127
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(3)
																											v123 = int32(1)
																											v132 = v123
																											v133 = v123
																										}
																									}
																								}
																							}
																						}
																					}
																				} else {
																					v93 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v93)
																					v132 = v39
																					v133 = v33
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
															if v73 != 0 {
																v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
																if v74 == int32(0) {
																	v93 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v93)
																	v132 = v39
																	v133 = v33
																} else {
																	v79 = F_sp_copy(m, v74, v64+int32(2060))
																	mBase = m.M
																	if v79 != 0 {
																		v93 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v93)
																		v132 = v39
																		v133 = v33
																	} else {
																		v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
																		if v81 == int32(0) {
																			v96 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v96)
																			v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 12, 4)))
																			v102 = F_wc_ecc_copy_point(m, v99, v42+int32(24))
																			mBase = m.M
																			if v102 != 0 {
																				v132 = v39
																				v133 = v33
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(1)
																				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																				if v107 == int32(0) {
																					v127 = int32(1)
																					v132 = v127
																					v133 = v127
																				} else {
																					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
																					if v110 == int32(0) {
																						v132 = v39
																						v133 = v33
																					} else {
																						v114 = v42 + int32(6208)
																						v115 = F_sp_copy(m, v110, v114)
																						mBase = m.M
																						if v115 != 0 {
																							v132 = v39
																							v133 = v33
																						} else {
																							v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
																							if v116 == int32(0) {
																								v127 = int32(1)
																								v132 = v127
																								v133 = v127
																							} else {
																								if v63 != 0 {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(2)
																									v127 = int32(1)
																									v132 = v127
																									v133 = v127
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(3)
																									v123 = int32(1)
																									v132 = v123
																									v133 = v123
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
																			if v84 == int32(0) {
																				v93 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v93)
																				v132 = v39
																				v133 = v33
																			} else {
																				v89 = F_sp_copy(m, v84, v64+int32(4120))
																				mBase = m.M
																				if v89 == int32(0) {
																					v96 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v96)
																					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 12, 4)))
																					v102 = F_wc_ecc_copy_point(m, v99, v42+int32(24))
																					mBase = m.M
																					if v102 != 0 {
																						v132 = v39
																						v133 = v33
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(1)
																						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																						if v107 == int32(0) {
																							v127 = int32(1)
																							v132 = v127
																							v133 = v127
																						} else {
																							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
																							if v110 == int32(0) {
																								v132 = v39
																								v133 = v33
																							} else {
																								v114 = v42 + int32(6208)
																								v115 = F_sp_copy(m, v110, v114)
																								mBase = m.M
																								if v115 != 0 {
																									v132 = v39
																									v133 = v33
																								} else {
																									v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
																									if v116 == int32(0) {
																										v127 = int32(1)
																										v132 = v127
																										v133 = v127
																									} else {
																										if v63 != 0 {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(2)
																											v127 = int32(1)
																											v132 = v127
																											v133 = v127
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(3)
																											v123 = int32(1)
																											v132 = v123
																											v133 = v123
																										}
																									}
																								}
																							}
																						}
																					}
																				} else {
																					v93 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v93)
																					v132 = v39
																					v133 = v33
																				}
																			}
																		}
																	}
																}
															} else {
																v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
																if v81 == int32(0) {
																	v96 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v96)
																	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 12, 4)))
																	v102 = F_wc_ecc_copy_point(m, v99, v42+int32(24))
																	mBase = m.M
																	if v102 != 0 {
																		v132 = v39
																		v133 = v33
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(1)
																		v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																		if v107 == int32(0) {
																			v127 = int32(1)
																			v132 = v127
																			v133 = v127
																		} else {
																			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
																			if v110 == int32(0) {
																				v132 = v39
																				v133 = v33
																			} else {
																				v114 = v42 + int32(6208)
																				v115 = F_sp_copy(m, v110, v114)
																				mBase = m.M
																				if v115 != 0 {
																					v132 = v39
																					v133 = v33
																				} else {
																					v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
																					if v116 == int32(0) {
																						v127 = int32(1)
																						v132 = v127
																						v133 = v127
																					} else {
																						if v63 != 0 {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(2)
																							v127 = int32(1)
																							v132 = v127
																							v133 = v127
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(3)
																							v123 = int32(1)
																							v132 = v123
																							v133 = v123
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
																	if v84 == int32(0) {
																		v93 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v93)
																		v132 = v39
																		v133 = v33
																	} else {
																		v89 = F_sp_copy(m, v84, v64+int32(4120))
																		mBase = m.M
																		if v89 == int32(0) {
																			v96 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v96)
																			v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 12, 4)))
																			v102 = F_wc_ecc_copy_point(m, v99, v42+int32(24))
																			mBase = m.M
																			if v102 != 0 {
																				v132 = v39
																				v133 = v33
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(1)
																				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																				if v107 == int32(0) {
																					v127 = int32(1)
																					v132 = v127
																					v133 = v127
																				} else {
																					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
																					if v110 == int32(0) {
																						v132 = v39
																						v133 = v33
																					} else {
																						v114 = v42 + int32(6208)
																						v115 = F_sp_copy(m, v110, v114)
																						mBase = m.M
																						if v115 != 0 {
																							v132 = v39
																							v133 = v33
																						} else {
																							v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
																							if v116 == int32(0) {
																								v127 = int32(1)
																								v132 = v127
																								v133 = v127
																							} else {
																								if v63 != 0 {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(2)
																									v127 = int32(1)
																									v132 = v127
																									v133 = v127
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(3)
																									v123 = int32(1)
																									v132 = v123
																									v133 = v123
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v93 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 1))) = uint8(v93)
																			v132 = v39
																			v133 = v33
																		}
																	}
																}
															}
														}
													}
												} else {
													v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
													if v107 == int32(0) {
														v127 = int32(1)
														v132 = v127
														v133 = v127
													} else {
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
														if v110 == int32(0) {
															v132 = v39
															v133 = v33
														} else {
															v114 = v42 + int32(6208)
															v115 = F_sp_copy(m, v110, v114)
															mBase = m.M
															if v115 != 0 {
																v132 = v39
																v133 = v33
															} else {
																v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
																if v116 == int32(0) {
																	v127 = int32(1)
																	v132 = v127
																	v133 = v127
																} else {
																	if v63 != 0 {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(2)
																		v127 = int32(1)
																		v132 = v127
																		v133 = v127
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(3)
																		v123 = int32(1)
																		v132 = v123
																		v133 = v123
																	}
																}
															}
														}
													}
												}
											}
										}
										v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 1))))
										v137 = v134&int32(254) | v133
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 1))) = uint8(v137)
										v143 = v132
									}
								}
							}
							if v143 != int32(1) {
								v163 = v14
								m.G0 = v10 + int32(16)
								return v163
							} else {
								v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
								v148 = v147
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
								v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4)))
								v155 = F_wc_ecc_verify_hash_ex(m, v150, v152, l0, l1, v10+int32(12), v148)
								mBase = m.M
								v158 = m.ExcPending
								if v158 != 0 {
									return int32(0)
								} else {
									if v155 != 0 {
										v163 = v14
									} else {
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
										v163 = base.B2i32(v159 != int32(0))
									}
									m.G0 = v10 + int32(16)
									return v163
								}
							}
						} else {
							v148 = v25
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
							v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4)))
							v155 = F_wc_ecc_verify_hash_ex(m, v150, v152, l0, l1, v10+int32(12), v148)
							mBase = m.M
							v158 = m.ExcPending
							if v158 != 0 {
								return int32(0)
							} else {
								if v155 != 0 {
									v163 = v14
								} else {
									v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									v163 = base.B2i32(v159 != int32(0))
								}
								m.G0 = v10 + int32(16)
								return v163
							}
						}
					}
				}
			}
		}
	}
}
