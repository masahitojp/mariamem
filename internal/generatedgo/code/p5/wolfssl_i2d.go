package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_i2d_ECPrivateKey(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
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
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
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
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	v3 = int32(0)
	if l0 == v3 {
		v210 = v3
		return v210
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
		if v9&int32(1) == int32(0) {
			v14 = int32(0)
			v20 = int32(-1)
			if l0 == v14 {
				v124 = v20
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v23 == int32(0) {
					v124 = v20
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v26 == int32(0) {
						v124 = v20
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
						if v29 < int32(0) {
							v113 = v20
							v114 = v14
						} else {
							v32 = F_wc_ecc_is_valid_idx(m, v29)
							mBase = m.M
							if v32 == int32(0) {
								v113 = v20
								v114 = v14
							} else {
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v36
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v38*int32(52) + int32(18535264)
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v44 != 0 {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
									if v45 == int32(0) {
										v113 = v20
										v114 = v14
									} else {
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
										if v48 != 0 {
											v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
											if v49 == int32(0) {
												v74 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v74)
												v113 = v20
												v114 = v14
											} else {
												v52 = F_sp_copy(m, v49, v45)
												mBase = m.M
												if v52 != 0 {
													v74 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v74)
													v113 = v20
													v114 = v14
												} else {
													v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
													if v54 != 0 {
														v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
														if v55 == int32(0) {
															v74 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v74)
															v113 = v20
															v114 = v14
														} else {
															v60 = F_sp_copy(m, v55, v45+int32(2060))
															mBase = m.M
															if v60 != 0 {
																v74 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v74)
																v113 = v20
																v114 = v14
															} else {
																v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
																if v62 == int32(0) {
																	v77 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v77)
																	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
																	v83 = F_wc_ecc_copy_point(m, v80, v23+int32(24))
																	mBase = m.M
																	if v83 != 0 {
																		v113 = v20
																		v114 = v14
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(1)
																		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																		if v88 == int32(0) {
																			v108 = int32(1)
																			v113 = v108
																			v114 = v108
																		} else {
																			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
																			if v91 == int32(0) {
																				v113 = v20
																				v114 = v14
																			} else {
																				v95 = v23 + int32(6208)
																				v96 = F_sp_copy(m, v91, v95)
																				mBase = m.M
																				if v96 != 0 {
																					v113 = v20
																					v114 = v14
																				} else {
																					v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
																					if v97 == int32(0) {
																						v108 = int32(1)
																						v113 = v108
																						v114 = v108
																					} else {
																						if v44 != 0 {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(2)
																							v108 = int32(1)
																							v113 = v108
																							v114 = v108
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(3)
																							v104 = int32(1)
																							v113 = v104
																							v114 = v104
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
																	if v65 == int32(0) {
																		v74 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v74)
																		v113 = v20
																		v114 = v14
																	} else {
																		v70 = F_sp_copy(m, v65, v45+int32(4120))
																		mBase = m.M
																		if v70 == int32(0) {
																			v77 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v77)
																			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
																			v83 = F_wc_ecc_copy_point(m, v80, v23+int32(24))
																			mBase = m.M
																			if v83 != 0 {
																				v113 = v20
																				v114 = v14
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(1)
																				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																				if v88 == int32(0) {
																					v108 = int32(1)
																					v113 = v108
																					v114 = v108
																				} else {
																					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
																					if v91 == int32(0) {
																						v113 = v20
																						v114 = v14
																					} else {
																						v95 = v23 + int32(6208)
																						v96 = F_sp_copy(m, v91, v95)
																						mBase = m.M
																						if v96 != 0 {
																							v113 = v20
																							v114 = v14
																						} else {
																							v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
																							if v97 == int32(0) {
																								v108 = int32(1)
																								v113 = v108
																								v114 = v108
																							} else {
																								if v44 != 0 {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(2)
																									v108 = int32(1)
																									v113 = v108
																									v114 = v108
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(3)
																									v104 = int32(1)
																									v113 = v104
																									v114 = v104
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v74 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v74)
																			v113 = v20
																			v114 = v14
																		}
																	}
																}
															}
														}
													} else {
														v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
														if v62 == int32(0) {
															v77 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v77)
															v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
															v83 = F_wc_ecc_copy_point(m, v80, v23+int32(24))
															mBase = m.M
															if v83 != 0 {
																v113 = v20
																v114 = v14
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(1)
																v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																if v88 == int32(0) {
																	v108 = int32(1)
																	v113 = v108
																	v114 = v108
																} else {
																	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
																	if v91 == int32(0) {
																		v113 = v20
																		v114 = v14
																	} else {
																		v95 = v23 + int32(6208)
																		v96 = F_sp_copy(m, v91, v95)
																		mBase = m.M
																		if v96 != 0 {
																			v113 = v20
																			v114 = v14
																		} else {
																			v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
																			if v97 == int32(0) {
																				v108 = int32(1)
																				v113 = v108
																				v114 = v108
																			} else {
																				if v44 != 0 {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(2)
																					v108 = int32(1)
																					v113 = v108
																					v114 = v108
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(3)
																					v104 = int32(1)
																					v113 = v104
																					v114 = v104
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
															if v65 == int32(0) {
																v74 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v74)
																v113 = v20
																v114 = v14
															} else {
																v70 = F_sp_copy(m, v65, v45+int32(4120))
																mBase = m.M
																if v70 == int32(0) {
																	v77 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v77)
																	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
																	v83 = F_wc_ecc_copy_point(m, v80, v23+int32(24))
																	mBase = m.M
																	if v83 != 0 {
																		v113 = v20
																		v114 = v14
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(1)
																		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																		if v88 == int32(0) {
																			v108 = int32(1)
																			v113 = v108
																			v114 = v108
																		} else {
																			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
																			if v91 == int32(0) {
																				v113 = v20
																				v114 = v14
																			} else {
																				v95 = v23 + int32(6208)
																				v96 = F_sp_copy(m, v91, v95)
																				mBase = m.M
																				if v96 != 0 {
																					v113 = v20
																					v114 = v14
																				} else {
																					v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
																					if v97 == int32(0) {
																						v108 = int32(1)
																						v113 = v108
																						v114 = v108
																					} else {
																						if v44 != 0 {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(2)
																							v108 = int32(1)
																							v113 = v108
																							v114 = v108
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(3)
																							v104 = int32(1)
																							v113 = v104
																							v114 = v104
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v74 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v74)
																	v113 = v20
																	v114 = v14
																}
															}
														}
													}
												}
											}
										} else {
											v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
											if v54 != 0 {
												v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
												if v55 == int32(0) {
													v74 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v74)
													v113 = v20
													v114 = v14
												} else {
													v60 = F_sp_copy(m, v55, v45+int32(2060))
													mBase = m.M
													if v60 != 0 {
														v74 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v74)
														v113 = v20
														v114 = v14
													} else {
														v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
														if v62 == int32(0) {
															v77 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v77)
															v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
															v83 = F_wc_ecc_copy_point(m, v80, v23+int32(24))
															mBase = m.M
															if v83 != 0 {
																v113 = v20
																v114 = v14
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(1)
																v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																if v88 == int32(0) {
																	v108 = int32(1)
																	v113 = v108
																	v114 = v108
																} else {
																	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
																	if v91 == int32(0) {
																		v113 = v20
																		v114 = v14
																	} else {
																		v95 = v23 + int32(6208)
																		v96 = F_sp_copy(m, v91, v95)
																		mBase = m.M
																		if v96 != 0 {
																			v113 = v20
																			v114 = v14
																		} else {
																			v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
																			if v97 == int32(0) {
																				v108 = int32(1)
																				v113 = v108
																				v114 = v108
																			} else {
																				if v44 != 0 {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(2)
																					v108 = int32(1)
																					v113 = v108
																					v114 = v108
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(3)
																					v104 = int32(1)
																					v113 = v104
																					v114 = v104
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
															if v65 == int32(0) {
																v74 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v74)
																v113 = v20
																v114 = v14
															} else {
																v70 = F_sp_copy(m, v65, v45+int32(4120))
																mBase = m.M
																if v70 == int32(0) {
																	v77 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v77)
																	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
																	v83 = F_wc_ecc_copy_point(m, v80, v23+int32(24))
																	mBase = m.M
																	if v83 != 0 {
																		v113 = v20
																		v114 = v14
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(1)
																		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																		if v88 == int32(0) {
																			v108 = int32(1)
																			v113 = v108
																			v114 = v108
																		} else {
																			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
																			if v91 == int32(0) {
																				v113 = v20
																				v114 = v14
																			} else {
																				v95 = v23 + int32(6208)
																				v96 = F_sp_copy(m, v91, v95)
																				mBase = m.M
																				if v96 != 0 {
																					v113 = v20
																					v114 = v14
																				} else {
																					v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
																					if v97 == int32(0) {
																						v108 = int32(1)
																						v113 = v108
																						v114 = v108
																					} else {
																						if v44 != 0 {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(2)
																							v108 = int32(1)
																							v113 = v108
																							v114 = v108
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(3)
																							v104 = int32(1)
																							v113 = v104
																							v114 = v104
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v74 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v74)
																	v113 = v20
																	v114 = v14
																}
															}
														}
													}
												}
											} else {
												v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
												if v62 == int32(0) {
													v77 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v77)
													v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
													v83 = F_wc_ecc_copy_point(m, v80, v23+int32(24))
													mBase = m.M
													if v83 != 0 {
														v113 = v20
														v114 = v14
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(1)
														v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														if v88 == int32(0) {
															v108 = int32(1)
															v113 = v108
															v114 = v108
														} else {
															v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
															if v91 == int32(0) {
																v113 = v20
																v114 = v14
															} else {
																v95 = v23 + int32(6208)
																v96 = F_sp_copy(m, v91, v95)
																mBase = m.M
																if v96 != 0 {
																	v113 = v20
																	v114 = v14
																} else {
																	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
																	if v97 == int32(0) {
																		v108 = int32(1)
																		v113 = v108
																		v114 = v108
																	} else {
																		if v44 != 0 {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(2)
																			v108 = int32(1)
																			v113 = v108
																			v114 = v108
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(3)
																			v104 = int32(1)
																			v113 = v104
																			v114 = v104
																		}
																	}
																}
															}
														}
													}
												} else {
													v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
													if v65 == int32(0) {
														v74 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v74)
														v113 = v20
														v114 = v14
													} else {
														v70 = F_sp_copy(m, v65, v45+int32(4120))
														mBase = m.M
														if v70 == int32(0) {
															v77 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v77)
															v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
															v83 = F_wc_ecc_copy_point(m, v80, v23+int32(24))
															mBase = m.M
															if v83 != 0 {
																v113 = v20
																v114 = v14
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(1)
																v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																if v88 == int32(0) {
																	v108 = int32(1)
																	v113 = v108
																	v114 = v108
																} else {
																	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
																	if v91 == int32(0) {
																		v113 = v20
																		v114 = v14
																	} else {
																		v95 = v23 + int32(6208)
																		v96 = F_sp_copy(m, v91, v95)
																		mBase = m.M
																		if v96 != 0 {
																			v113 = v20
																			v114 = v14
																		} else {
																			v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
																			if v97 == int32(0) {
																				v108 = int32(1)
																				v113 = v108
																				v114 = v108
																			} else {
																				if v44 != 0 {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(2)
																					v108 = int32(1)
																					v113 = v108
																					v114 = v108
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(3)
																					v104 = int32(1)
																					v113 = v104
																					v114 = v104
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v74 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 1))) = uint8(v74)
															v113 = v20
															v114 = v14
														}
													}
												}
											}
										}
									}
								} else {
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if v88 == int32(0) {
										v108 = int32(1)
										v113 = v108
										v114 = v108
									} else {
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
										if v91 == int32(0) {
											v113 = v20
											v114 = v14
										} else {
											v95 = v23 + int32(6208)
											v96 = F_sp_copy(m, v91, v95)
											mBase = m.M
											if v96 != 0 {
												v113 = v20
												v114 = v14
											} else {
												v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
												if v97 == int32(0) {
													v108 = int32(1)
													v113 = v108
													v114 = v108
												} else {
													if v44 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(2)
														v108 = int32(1)
														v113 = v108
														v114 = v108
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(3)
														v104 = int32(1)
														v113 = v104
														v114 = v104
													}
												}
											}
										}
									}
								}
							}
						}
						v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
						v118 = v115&int32(254) | v114
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v118)
						v124 = v113
					}
				}
			}
			if v124 != int32(1) {
				v210 = v3
				return v210
			} else {
				v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v129 = int32(0)
				v131 = m.G0
				v132 = int32(16)
				v133 = v131 - v132
				m.G0 = v133
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4))) = v129
				v141 = F_wc_BuildEccKeyDer(m, v128, v129, v133+int32(12), v129, int32(1))
				mBase = m.M
				v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4)))
				m.G0 = v133 + v132
				if v141 == int32(-202) {
					v148 = v142
				} else {
					v148 = v141
				}
				if l1 == int32(0) {
					v210 = v148
					return v210
				} else {
					if v148 <= int32(0) {
						v210 = v148
						return v210
					} else {
						v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v153 == int32(0) {
							v156 = F_wolfSSL_Malloc(m, v148)
							mBase = m.M
							v159 = m.ExcPending
							if v159 != 0 {
								return int32(0)
							} else {
								if v156 == int32(0) {
									v162 = int32(0)
									v190 = v162
									v191 = v162
									v193 = v3
									v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if v191 != v194 {
										v196 = v190 + v194
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v196
										v198 = v196
									} else {
										v198 = v191
									}
									if v193 != 0 {
										v210 = v190
										return v210
									} else {
										v199 = v198
										v200 = v190
										v201 = v191
										if v199 != v201 {
											v210 = v200
											return v210
										} else {
											if v199 != 0 {
												F_wolfSSL_Free(m, v201)
												mBase = m.M
												v206 = m.ExcPending
												if v206 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
													v210 = v200
													return v210
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
												v210 = v200
												return v210
											}
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v156
									v165 = v156
									v166 = v156
									v167 = int32(1)
									v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									v170 = m.G0
									v171 = int32(16)
									v172 = v170 - v171
									m.G0 = v172
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 12, 4))) = v148
									v179 = F_wc_BuildEccKeyDer(m, v168, v166, v172+int32(12), int32(0), v167)
									mBase = m.M
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 12, 4)))
									m.G0 = v172 + v171
									if v179 == int32(-202) {
										v186 = v180
									} else {
										v186 = v179
									}
									if int32(0) <= v186 {
										v190 = v148
										v191 = v165
										v193 = v167
										v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v191 != v194 {
											v196 = v190 + v194
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v196
											v198 = v196
										} else {
											v198 = v191
										}
										if v193 != 0 {
											v210 = v190
											return v210
										} else {
											v199 = v198
											v200 = v190
											v201 = v191
											if v199 != v201 {
												v210 = v200
												return v210
											} else {
												if v199 != 0 {
													F_wolfSSL_Free(m, v201)
													mBase = m.M
													v206 = m.ExcPending
													if v206 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
														v210 = v200
														return v210
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
													v210 = v200
													return v210
												}
											}
										}
									} else {
										v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v199 = v189
										v200 = v148
										v201 = v165
										if v199 != v201 {
											v210 = v200
											return v210
										} else {
											if v199 != 0 {
												F_wolfSSL_Free(m, v201)
												mBase = m.M
												v206 = m.ExcPending
												if v206 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
													v210 = v200
													return v210
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
												v210 = v200
												return v210
											}
										}
									}
								}
							}
						} else {
							v165 = v3
							v166 = v153
							v167 = int32(1)
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v170 = m.G0
							v171 = int32(16)
							v172 = v170 - v171
							m.G0 = v172
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 12, 4))) = v148
							v179 = F_wc_BuildEccKeyDer(m, v168, v166, v172+int32(12), int32(0), v167)
							mBase = m.M
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 12, 4)))
							m.G0 = v172 + v171
							if v179 == int32(-202) {
								v186 = v180
							} else {
								v186 = v179
							}
							if int32(0) <= v186 {
								v190 = v148
								v191 = v165
								v193 = v167
								v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v191 != v194 {
									v196 = v190 + v194
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v196
									v198 = v196
								} else {
									v198 = v191
								}
								if v193 != 0 {
									v210 = v190
									return v210
								} else {
									v199 = v198
									v200 = v190
									v201 = v191
									if v199 != v201 {
										v210 = v200
										return v210
									} else {
										if v199 != 0 {
											F_wolfSSL_Free(m, v201)
											mBase = m.M
											v206 = m.ExcPending
											if v206 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
												v210 = v200
												return v210
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
											v210 = v200
											return v210
										}
									}
								}
							} else {
								v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v199 = v189
								v200 = v148
								v201 = v165
								if v199 != v201 {
									v210 = v200
									return v210
								} else {
									if v199 != 0 {
										F_wolfSSL_Free(m, v201)
										mBase = m.M
										v206 = m.ExcPending
										if v206 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
											v210 = v200
											return v210
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
										v210 = v200
										return v210
									}
								}
							}
						}
					}
				}
			}
		} else {
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v129 = int32(0)
			v131 = m.G0
			v132 = int32(16)
			v133 = v131 - v132
			m.G0 = v133
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4))) = v129
			v141 = F_wc_BuildEccKeyDer(m, v128, v129, v133+int32(12), v129, int32(1))
			mBase = m.M
			v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4)))
			m.G0 = v133 + v132
			if v141 == int32(-202) {
				v148 = v142
			} else {
				v148 = v141
			}
			if l1 == int32(0) {
				v210 = v148
				return v210
			} else {
				if v148 <= int32(0) {
					v210 = v148
					return v210
				} else {
					v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v153 == int32(0) {
						v156 = F_wolfSSL_Malloc(m, v148)
						mBase = m.M
						v159 = m.ExcPending
						if v159 != 0 {
							return int32(0)
						} else {
							if v156 == int32(0) {
								v162 = int32(0)
								v190 = v162
								v191 = v162
								v193 = v3
								v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v191 != v194 {
									v196 = v190 + v194
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v196
									v198 = v196
								} else {
									v198 = v191
								}
								if v193 != 0 {
									v210 = v190
									return v210
								} else {
									v199 = v198
									v200 = v190
									v201 = v191
									if v199 != v201 {
										v210 = v200
										return v210
									} else {
										if v199 != 0 {
											F_wolfSSL_Free(m, v201)
											mBase = m.M
											v206 = m.ExcPending
											if v206 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
												v210 = v200
												return v210
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
											v210 = v200
											return v210
										}
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v156
								v165 = v156
								v166 = v156
								v167 = int32(1)
								v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v170 = m.G0
								v171 = int32(16)
								v172 = v170 - v171
								m.G0 = v172
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 12, 4))) = v148
								v179 = F_wc_BuildEccKeyDer(m, v168, v166, v172+int32(12), int32(0), v167)
								mBase = m.M
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 12, 4)))
								m.G0 = v172 + v171
								if v179 == int32(-202) {
									v186 = v180
								} else {
									v186 = v179
								}
								if int32(0) <= v186 {
									v190 = v148
									v191 = v165
									v193 = v167
									v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if v191 != v194 {
										v196 = v190 + v194
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v196
										v198 = v196
									} else {
										v198 = v191
									}
									if v193 != 0 {
										v210 = v190
										return v210
									} else {
										v199 = v198
										v200 = v190
										v201 = v191
										if v199 != v201 {
											v210 = v200
											return v210
										} else {
											if v199 != 0 {
												F_wolfSSL_Free(m, v201)
												mBase = m.M
												v206 = m.ExcPending
												if v206 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
													v210 = v200
													return v210
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
												v210 = v200
												return v210
											}
										}
									}
								} else {
									v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v199 = v189
									v200 = v148
									v201 = v165
									if v199 != v201 {
										v210 = v200
										return v210
									} else {
										if v199 != 0 {
											F_wolfSSL_Free(m, v201)
											mBase = m.M
											v206 = m.ExcPending
											if v206 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
												v210 = v200
												return v210
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
											v210 = v200
											return v210
										}
									}
								}
							}
						}
					} else {
						v165 = v3
						v166 = v153
						v167 = int32(1)
						v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v170 = m.G0
						v171 = int32(16)
						v172 = v170 - v171
						m.G0 = v172
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 12, 4))) = v148
						v179 = F_wc_BuildEccKeyDer(m, v168, v166, v172+int32(12), int32(0), v167)
						mBase = m.M
						v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 12, 4)))
						m.G0 = v172 + v171
						if v179 == int32(-202) {
							v186 = v180
						} else {
							v186 = v179
						}
						if int32(0) <= v186 {
							v190 = v148
							v191 = v165
							v193 = v167
							v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v191 != v194 {
								v196 = v190 + v194
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v196
								v198 = v196
							} else {
								v198 = v191
							}
							if v193 != 0 {
								v210 = v190
								return v210
							} else {
								v199 = v198
								v200 = v190
								v201 = v191
								if v199 != v201 {
									v210 = v200
									return v210
								} else {
									if v199 != 0 {
										F_wolfSSL_Free(m, v201)
										mBase = m.M
										v206 = m.ExcPending
										if v206 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
											v210 = v200
											return v210
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
										v210 = v200
										return v210
									}
								}
							}
						} else {
							v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v199 = v189
							v200 = v148
							v201 = v165
							if v199 != v201 {
								v210 = v200
								return v210
							} else {
								if v199 != 0 {
									F_wolfSSL_Free(m, v201)
									mBase = m.M
									v206 = m.ExcPending
									if v206 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
										v210 = v200
										return v210
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
									v210 = v200
									return v210
								}
							}
						}
					}
				}
			}
		}
	}
}
