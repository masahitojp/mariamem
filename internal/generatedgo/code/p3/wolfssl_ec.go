package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EC_KEY_check_key(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	v2 = int32(0)
	if l0 == v2 {
		v134 = v2
		return v134
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v6 == int32(0) {
			v134 = v2
			return v134
		} else {
			v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
			if v9&int32(1) != 0 {
				v127 = v6
				v128 = F_wc_ecc_check_key(m, v127)
				mBase = m.M
				v131 = m.ExcPending
				if v131 != 0 {
					return int32(0)
				} else {
					v134 = base.B2i32(v128 == int32(0))
					return v134
				}
			} else {
				v12 = int32(0)
				v18 = int32(-1)
				if l0 == v12 {
					v122 = v18
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v21 == int32(0) {
						v122 = v18
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v24 == int32(0) {
							v122 = v18
						} else {
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
							if v27 < int32(0) {
								v111 = v18
								v112 = v12
							} else {
								v30 = F_wc_ecc_is_valid_idx(m, v27)
								mBase = m.M
								if v30 == int32(0) {
									v111 = v18
									v112 = v12
								} else {
									v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v34
									v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v36*int32(52) + int32(18537440)
									v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v42 != 0 {
										v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
										if v43 == int32(0) {
											v111 = v18
											v112 = v12
										} else {
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
											if v46 != 0 {
												v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
												if v47 == int32(0) {
													v72 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v72)
													v111 = v18
													v112 = v12
												} else {
													v50 = F_sp_copy(m, v47, v43)
													mBase = m.M
													if v50 != 0 {
														v72 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v72)
														v111 = v18
														v112 = v12
													} else {
														v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
														if v52 != 0 {
															v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
															if v53 == int32(0) {
																v72 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v72)
																v111 = v18
																v112 = v12
															} else {
																v58 = F_sp_copy(m, v53, v43+int32(2060))
																mBase = m.M
																if v58 != 0 {
																	v72 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v72)
																	v111 = v18
																	v112 = v12
																} else {
																	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
																	if v60 == int32(0) {
																		v75 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v75)
																		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																		v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
																		v81 = F_wc_ecc_copy_point(m, v78, v21+int32(24))
																		mBase = m.M
																		if v81 != 0 {
																			v111 = v18
																			v112 = v12
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(1)
																			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																			if v86 == int32(0) {
																				v106 = int32(1)
																				v111 = v106
																				v112 = v106
																			} else {
																				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
																				if v89 == int32(0) {
																					v111 = v18
																					v112 = v12
																				} else {
																					v93 = v21 + int32(6208)
																					v94 = F_sp_copy(m, v89, v93)
																					mBase = m.M
																					if v94 != 0 {
																						v111 = v18
																						v112 = v12
																					} else {
																						v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 2))))
																						if v95 == int32(0) {
																							v106 = int32(1)
																							v111 = v106
																							v112 = v106
																						} else {
																							if v42 != 0 {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(2)
																								v106 = int32(1)
																								v111 = v106
																								v112 = v106
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(3)
																								v102 = int32(1)
																								v111 = v102
																								v112 = v102
																							}
																						}
																					}
																				}
																			}
																		}
																	} else {
																		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
																		if v63 == int32(0) {
																			v72 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v72)
																			v111 = v18
																			v112 = v12
																		} else {
																			v68 = F_sp_copy(m, v63, v43+int32(4120))
																			mBase = m.M
																			if v68 == int32(0) {
																				v75 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v75)
																				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
																				v81 = F_wc_ecc_copy_point(m, v78, v21+int32(24))
																				mBase = m.M
																				if v81 != 0 {
																					v111 = v18
																					v112 = v12
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(1)
																					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																					if v86 == int32(0) {
																						v106 = int32(1)
																						v111 = v106
																						v112 = v106
																					} else {
																						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
																						if v89 == int32(0) {
																							v111 = v18
																							v112 = v12
																						} else {
																							v93 = v21 + int32(6208)
																							v94 = F_sp_copy(m, v89, v93)
																							mBase = m.M
																							if v94 != 0 {
																								v111 = v18
																								v112 = v12
																							} else {
																								v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 2))))
																								if v95 == int32(0) {
																									v106 = int32(1)
																									v111 = v106
																									v112 = v106
																								} else {
																									if v42 != 0 {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(2)
																										v106 = int32(1)
																										v111 = v106
																										v112 = v106
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(3)
																										v102 = int32(1)
																										v111 = v102
																										v112 = v102
																									}
																								}
																							}
																						}
																					}
																				}
																			} else {
																				v72 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v72)
																				v111 = v18
																				v112 = v12
																			}
																		}
																	}
																}
															}
														} else {
															v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
															if v60 == int32(0) {
																v75 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v75)
																v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
																v81 = F_wc_ecc_copy_point(m, v78, v21+int32(24))
																mBase = m.M
																if v81 != 0 {
																	v111 = v18
																	v112 = v12
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(1)
																	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																	if v86 == int32(0) {
																		v106 = int32(1)
																		v111 = v106
																		v112 = v106
																	} else {
																		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
																		if v89 == int32(0) {
																			v111 = v18
																			v112 = v12
																		} else {
																			v93 = v21 + int32(6208)
																			v94 = F_sp_copy(m, v89, v93)
																			mBase = m.M
																			if v94 != 0 {
																				v111 = v18
																				v112 = v12
																			} else {
																				v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 2))))
																				if v95 == int32(0) {
																					v106 = int32(1)
																					v111 = v106
																					v112 = v106
																				} else {
																					if v42 != 0 {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(2)
																						v106 = int32(1)
																						v111 = v106
																						v112 = v106
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(3)
																						v102 = int32(1)
																						v111 = v102
																						v112 = v102
																					}
																				}
																			}
																		}
																	}
																}
															} else {
																v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
																if v63 == int32(0) {
																	v72 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v72)
																	v111 = v18
																	v112 = v12
																} else {
																	v68 = F_sp_copy(m, v63, v43+int32(4120))
																	mBase = m.M
																	if v68 == int32(0) {
																		v75 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v75)
																		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																		v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
																		v81 = F_wc_ecc_copy_point(m, v78, v21+int32(24))
																		mBase = m.M
																		if v81 != 0 {
																			v111 = v18
																			v112 = v12
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(1)
																			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																			if v86 == int32(0) {
																				v106 = int32(1)
																				v111 = v106
																				v112 = v106
																			} else {
																				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
																				if v89 == int32(0) {
																					v111 = v18
																					v112 = v12
																				} else {
																					v93 = v21 + int32(6208)
																					v94 = F_sp_copy(m, v89, v93)
																					mBase = m.M
																					if v94 != 0 {
																						v111 = v18
																						v112 = v12
																					} else {
																						v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 2))))
																						if v95 == int32(0) {
																							v106 = int32(1)
																							v111 = v106
																							v112 = v106
																						} else {
																							if v42 != 0 {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(2)
																								v106 = int32(1)
																								v111 = v106
																								v112 = v106
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(3)
																								v102 = int32(1)
																								v111 = v102
																								v112 = v102
																							}
																						}
																					}
																				}
																			}
																		}
																	} else {
																		v72 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v72)
																		v111 = v18
																		v112 = v12
																	}
																}
															}
														}
													}
												}
											} else {
												v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
												if v52 != 0 {
													v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
													if v53 == int32(0) {
														v72 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v72)
														v111 = v18
														v112 = v12
													} else {
														v58 = F_sp_copy(m, v53, v43+int32(2060))
														mBase = m.M
														if v58 != 0 {
															v72 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v72)
															v111 = v18
															v112 = v12
														} else {
															v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
															if v60 == int32(0) {
																v75 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v75)
																v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
																v81 = F_wc_ecc_copy_point(m, v78, v21+int32(24))
																mBase = m.M
																if v81 != 0 {
																	v111 = v18
																	v112 = v12
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(1)
																	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																	if v86 == int32(0) {
																		v106 = int32(1)
																		v111 = v106
																		v112 = v106
																	} else {
																		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
																		if v89 == int32(0) {
																			v111 = v18
																			v112 = v12
																		} else {
																			v93 = v21 + int32(6208)
																			v94 = F_sp_copy(m, v89, v93)
																			mBase = m.M
																			if v94 != 0 {
																				v111 = v18
																				v112 = v12
																			} else {
																				v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 2))))
																				if v95 == int32(0) {
																					v106 = int32(1)
																					v111 = v106
																					v112 = v106
																				} else {
																					if v42 != 0 {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(2)
																						v106 = int32(1)
																						v111 = v106
																						v112 = v106
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(3)
																						v102 = int32(1)
																						v111 = v102
																						v112 = v102
																					}
																				}
																			}
																		}
																	}
																}
															} else {
																v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
																if v63 == int32(0) {
																	v72 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v72)
																	v111 = v18
																	v112 = v12
																} else {
																	v68 = F_sp_copy(m, v63, v43+int32(4120))
																	mBase = m.M
																	if v68 == int32(0) {
																		v75 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v75)
																		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																		v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
																		v81 = F_wc_ecc_copy_point(m, v78, v21+int32(24))
																		mBase = m.M
																		if v81 != 0 {
																			v111 = v18
																			v112 = v12
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(1)
																			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																			if v86 == int32(0) {
																				v106 = int32(1)
																				v111 = v106
																				v112 = v106
																			} else {
																				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
																				if v89 == int32(0) {
																					v111 = v18
																					v112 = v12
																				} else {
																					v93 = v21 + int32(6208)
																					v94 = F_sp_copy(m, v89, v93)
																					mBase = m.M
																					if v94 != 0 {
																						v111 = v18
																						v112 = v12
																					} else {
																						v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 2))))
																						if v95 == int32(0) {
																							v106 = int32(1)
																							v111 = v106
																							v112 = v106
																						} else {
																							if v42 != 0 {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(2)
																								v106 = int32(1)
																								v111 = v106
																								v112 = v106
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(3)
																								v102 = int32(1)
																								v111 = v102
																								v112 = v102
																							}
																						}
																					}
																				}
																			}
																		}
																	} else {
																		v72 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v72)
																		v111 = v18
																		v112 = v12
																	}
																}
															}
														}
													}
												} else {
													v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
													if v60 == int32(0) {
														v75 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v75)
														v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
														v81 = F_wc_ecc_copy_point(m, v78, v21+int32(24))
														mBase = m.M
														if v81 != 0 {
															v111 = v18
															v112 = v12
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(1)
															v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
															if v86 == int32(0) {
																v106 = int32(1)
																v111 = v106
																v112 = v106
															} else {
																v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
																if v89 == int32(0) {
																	v111 = v18
																	v112 = v12
																} else {
																	v93 = v21 + int32(6208)
																	v94 = F_sp_copy(m, v89, v93)
																	mBase = m.M
																	if v94 != 0 {
																		v111 = v18
																		v112 = v12
																	} else {
																		v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 2))))
																		if v95 == int32(0) {
																			v106 = int32(1)
																			v111 = v106
																			v112 = v106
																		} else {
																			if v42 != 0 {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(2)
																				v106 = int32(1)
																				v111 = v106
																				v112 = v106
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(3)
																				v102 = int32(1)
																				v111 = v102
																				v112 = v102
																			}
																		}
																	}
																}
															}
														}
													} else {
														v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
														if v63 == int32(0) {
															v72 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v72)
															v111 = v18
															v112 = v12
														} else {
															v68 = F_sp_copy(m, v63, v43+int32(4120))
															mBase = m.M
															if v68 == int32(0) {
																v75 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v75)
																v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
																v81 = F_wc_ecc_copy_point(m, v78, v21+int32(24))
																mBase = m.M
																if v81 != 0 {
																	v111 = v18
																	v112 = v12
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(1)
																	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																	if v86 == int32(0) {
																		v106 = int32(1)
																		v111 = v106
																		v112 = v106
																	} else {
																		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
																		if v89 == int32(0) {
																			v111 = v18
																			v112 = v12
																		} else {
																			v93 = v21 + int32(6208)
																			v94 = F_sp_copy(m, v89, v93)
																			mBase = m.M
																			if v94 != 0 {
																				v111 = v18
																				v112 = v12
																			} else {
																				v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 2))))
																				if v95 == int32(0) {
																					v106 = int32(1)
																					v111 = v106
																					v112 = v106
																				} else {
																					if v42 != 0 {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(2)
																						v106 = int32(1)
																						v111 = v106
																						v112 = v106
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(3)
																						v102 = int32(1)
																						v111 = v102
																						v112 = v102
																					}
																				}
																			}
																		}
																	}
																}
															} else {
																v72 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v72)
																v111 = v18
																v112 = v12
															}
														}
													}
												}
											}
										}
									} else {
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if v86 == int32(0) {
											v106 = int32(1)
											v111 = v106
											v112 = v106
										} else {
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
											if v89 == int32(0) {
												v111 = v18
												v112 = v12
											} else {
												v93 = v21 + int32(6208)
												v94 = F_sp_copy(m, v89, v93)
												mBase = m.M
												if v94 != 0 {
													v111 = v18
													v112 = v12
												} else {
													v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 2))))
													if v95 == int32(0) {
														v106 = int32(1)
														v111 = v106
														v112 = v106
													} else {
														if v42 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(2)
															v106 = int32(1)
															v111 = v106
															v112 = v106
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(3)
															v102 = int32(1)
															v111 = v102
															v112 = v102
														}
													}
												}
											}
										}
									}
								}
							}
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
							v116 = v113&int32(254) | v112
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v116)
							v122 = v111
						}
					}
				}
				if v122 != int32(1) {
					v134 = v2
					return v134
				} else {
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v127 = v126
					v128 = F_wc_ecc_check_key(m, v127)
					mBase = m.M
					v131 = m.ExcPending
					if v131 != 0 {
						return int32(0)
					} else {
						v134 = base.B2i32(v128 == int32(0))
						return v134
					}
				}
			}
		}
	}
}
