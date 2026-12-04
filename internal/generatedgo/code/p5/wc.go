package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_AesDelete(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v9 = base.AtomicFence(m)
		v11 = l0 & int32(3)
		if v11 == int32(0) {
			base.MemoryFill(m, l0, int32(0), int32(336))
		} else {
			v18 = int32(4) - v11
			if v18 != 0 {
				base.MemoryFill(m, l0, int32(0), v18)
			} else {
			}
			v21 = l0 + v18
			v22 = int32(0)
			base.MemoryFill(m, v21, v22, int32(332))
			if v11 == v22 {
			} else {
				base.MemoryFill(m, v21+int32(332), int32(0), v11)
			}
		}
		v32 = base.AtomicFence(m)
		F_wolfSSL_Free(m, l0)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			if l1 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
			} else {
			}
			return int32(0)
		}
	}
}
func F_wc_CertNew(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	v4 = F_wolfSSL_Malloc(m, int32(4480))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			base.MemoryFill(m, v4+int32(4), int32(0), int32(4476))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2220, 4))) = int32(10)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2200, 8))) = int64(4294967796)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 28, 4))) = int32(2025223207)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(2)
			v21 = int32(12)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1830, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1765, 1))) = uint8(v21)
			v25 = int32(19)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1700, 1))) = uint8(v25)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1635, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1570, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1505, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1440, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1375, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1310, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1245, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1180, 1))) = uint8(v25)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 746, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 681, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 616, 1))) = uint8(v25)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 551, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 486, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 421, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 356, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 291, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 226, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 161, 1))) = uint8(v21)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 96, 1))) = uint8(v25)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1904, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 820, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 896, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1980, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 972, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2056, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1048, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2132, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4472, 4))) = l0
		} else {
		}
		return v4
	}
}
func F_wc_CertPemToDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v6
	v14 = int32(-173)
	if l0 == v6 {
		v141 = v14
		m.G0 = v10 + int32(16)
		return v141
	} else {
		if l2 == int32(0) {
			v141 = v14
			m.G0 = v10 + int32(16)
			return v141
		} else {
			if l3 <= int32(0) {
				v141 = v14
				m.G0 = v10 + int32(16)
				return v141
			} else {
				switch l4 {
				case 0, 6, 10, 42, 43:
					v23 = int32(0)
					v26 = F_PemToDer(m, l0, l1, l4, v10+int32(12), v23, v23, v23)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						if v26 < int32(0) {
							if v30 == int32(0) {
								v141 = v26
								m.G0 = v10 + int32(16)
								return v141
							} else {
								v44 = v26
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
								v46 = int32(1)
								if base.Ui32(v46) < base.Ui32(v45-v46) {
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
									if v50 == int32(0) {
									} else {
										v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
										v54 = base.AtomicFence(m)
										if v50&int32(3) == int32(0) {
											v105 = v53
											v106 = v50
											if base.Ui32(int32(4)) <= base.Ui32(v105) {
												v110 = v105 & int32(-4)
												if v110 != 0 {
													base.MemoryFill(m, v106, int32(0), v110)
												} else {
												}
												v117 = v105 & int32(3)
												v118 = v110 + v106
											} else {
												v117 = v105
												v118 = v106
											}
											if v117 == int32(0) {
											} else {
												if v117 == int32(0) {
												} else {
													base.MemoryFill(m, v118, int32(0), v117)
												}
											}
											v125 = base.AtomicFence(m)
										} else {
											if v53 == int32(0) {
											} else {
												v61 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v61)
												v63 = int32(1)
												v64 = v53 - v63
												v66 = v50 + v63
												if v66&int32(3) == v61 {
													v105 = v64
													v106 = v66
													if base.Ui32(int32(4)) <= base.Ui32(v105) {
														v110 = v105 & int32(-4)
														if v110 != 0 {
															base.MemoryFill(m, v106, int32(0), v110)
														} else {
														}
														v117 = v105 & int32(3)
														v118 = v110 + v106
													} else {
														v117 = v105
														v118 = v106
													}
													if v117 == int32(0) {
													} else {
														if v117 == int32(0) {
														} else {
															base.MemoryFill(m, v118, int32(0), v117)
														}
													}
													v125 = base.AtomicFence(m)
												} else {
													if v64 == int32(0) {
													} else {
														v73 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1, 1))) = uint8(v73)
														v75 = int32(2)
														v76 = v53 - v75
														v78 = v50 + v75
														if v78&int32(3) == v73 {
															v105 = v76
															v106 = v78
															if base.Ui32(int32(4)) <= base.Ui32(v105) {
																v110 = v105 & int32(-4)
																if v110 != 0 {
																	base.MemoryFill(m, v106, int32(0), v110)
																} else {
																}
																v117 = v105 & int32(3)
																v118 = v110 + v106
															} else {
																v117 = v105
																v118 = v106
															}
															if v117 == int32(0) {
															} else {
																if v117 == int32(0) {
																} else {
																	base.MemoryFill(m, v118, int32(0), v117)
																}
															}
															v125 = base.AtomicFence(m)
														} else {
															if v76 == int32(0) {
															} else {
																v85 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 1))) = uint8(v85)
																v87 = int32(3)
																v88 = v53 - v87
																v90 = v50 + v87
																if v90&v87 == v85 {
																	v105 = v88
																	v106 = v90
																	if base.Ui32(int32(4)) <= base.Ui32(v105) {
																		v110 = v105 & int32(-4)
																		if v110 != 0 {
																			base.MemoryFill(m, v106, int32(0), v110)
																		} else {
																		}
																		v117 = v105 & int32(3)
																		v118 = v110 + v106
																	} else {
																		v117 = v105
																		v118 = v106
																	}
																	if v117 == int32(0) {
																	} else {
																		if v117 == int32(0) {
																		} else {
																			base.MemoryFill(m, v118, int32(0), v117)
																		}
																	}
																	v125 = base.AtomicFence(m)
																} else {
																	if v88 == int32(0) {
																	} else {
																		v97 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3, 1))) = uint8(v97)
																		v99 = int32(4)
																		v105 = v53 - v99
																		v106 = v50 + v99
																		if base.Ui32(int32(4)) <= base.Ui32(v105) {
																			v110 = v105 & int32(-4)
																			if v110 != 0 {
																				base.MemoryFill(m, v106, int32(0), v110)
																			} else {
																			}
																			v117 = v105 & int32(3)
																			v118 = v110 + v106
																		} else {
																			v117 = v105
																			v118 = v106
																		}
																		if v117 == int32(0) {
																		} else {
																			if v117 == int32(0) {
																			} else {
																				base.MemoryFill(m, v118, int32(0), v117)
																			}
																		}
																		v125 = base.AtomicFence(m)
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
								v130 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v130
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v130
								F_wolfSSL_Free(m, v30)
								mBase = m.M
								v135 = m.ExcPending
								if v135 != 0 {
									return int32(0)
								} else {
									v141 = v44
									m.G0 = v10 + int32(16)
									return v141
								}
							}
						} else {
							if v30 == int32(0) {
								if v30 == int32(0) {
									v141 = v26
									m.G0 = v10 + int32(16)
									return v141
								} else {
									v44 = v26
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
									v46 = int32(1)
									if base.Ui32(v46) < base.Ui32(v45-v46) {
									} else {
										v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
										if v50 == int32(0) {
										} else {
											v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
											v54 = base.AtomicFence(m)
											if v50&int32(3) == int32(0) {
												v105 = v53
												v106 = v50
												if base.Ui32(int32(4)) <= base.Ui32(v105) {
													v110 = v105 & int32(-4)
													if v110 != 0 {
														base.MemoryFill(m, v106, int32(0), v110)
													} else {
													}
													v117 = v105 & int32(3)
													v118 = v110 + v106
												} else {
													v117 = v105
													v118 = v106
												}
												if v117 == int32(0) {
												} else {
													if v117 == int32(0) {
													} else {
														base.MemoryFill(m, v118, int32(0), v117)
													}
												}
												v125 = base.AtomicFence(m)
											} else {
												if v53 == int32(0) {
												} else {
													v61 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v61)
													v63 = int32(1)
													v64 = v53 - v63
													v66 = v50 + v63
													if v66&int32(3) == v61 {
														v105 = v64
														v106 = v66
														if base.Ui32(int32(4)) <= base.Ui32(v105) {
															v110 = v105 & int32(-4)
															if v110 != 0 {
																base.MemoryFill(m, v106, int32(0), v110)
															} else {
															}
															v117 = v105 & int32(3)
															v118 = v110 + v106
														} else {
															v117 = v105
															v118 = v106
														}
														if v117 == int32(0) {
														} else {
															if v117 == int32(0) {
															} else {
																base.MemoryFill(m, v118, int32(0), v117)
															}
														}
														v125 = base.AtomicFence(m)
													} else {
														if v64 == int32(0) {
														} else {
															v73 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1, 1))) = uint8(v73)
															v75 = int32(2)
															v76 = v53 - v75
															v78 = v50 + v75
															if v78&int32(3) == v73 {
																v105 = v76
																v106 = v78
																if base.Ui32(int32(4)) <= base.Ui32(v105) {
																	v110 = v105 & int32(-4)
																	if v110 != 0 {
																		base.MemoryFill(m, v106, int32(0), v110)
																	} else {
																	}
																	v117 = v105 & int32(3)
																	v118 = v110 + v106
																} else {
																	v117 = v105
																	v118 = v106
																}
																if v117 == int32(0) {
																} else {
																	if v117 == int32(0) {
																	} else {
																		base.MemoryFill(m, v118, int32(0), v117)
																	}
																}
																v125 = base.AtomicFence(m)
															} else {
																if v76 == int32(0) {
																} else {
																	v85 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 1))) = uint8(v85)
																	v87 = int32(3)
																	v88 = v53 - v87
																	v90 = v50 + v87
																	if v90&v87 == v85 {
																		v105 = v88
																		v106 = v90
																		if base.Ui32(int32(4)) <= base.Ui32(v105) {
																			v110 = v105 & int32(-4)
																			if v110 != 0 {
																				base.MemoryFill(m, v106, int32(0), v110)
																			} else {
																			}
																			v117 = v105 & int32(3)
																			v118 = v110 + v106
																		} else {
																			v117 = v105
																			v118 = v106
																		}
																		if v117 == int32(0) {
																		} else {
																			if v117 == int32(0) {
																			} else {
																				base.MemoryFill(m, v118, int32(0), v117)
																			}
																		}
																		v125 = base.AtomicFence(m)
																	} else {
																		if v88 == int32(0) {
																		} else {
																			v97 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3, 1))) = uint8(v97)
																			v99 = int32(4)
																			v105 = v53 - v99
																			v106 = v50 + v99
																			if base.Ui32(int32(4)) <= base.Ui32(v105) {
																				v110 = v105 & int32(-4)
																				if v110 != 0 {
																					base.MemoryFill(m, v106, int32(0), v110)
																				} else {
																				}
																				v117 = v105 & int32(3)
																				v118 = v110 + v106
																			} else {
																				v117 = v105
																				v118 = v106
																			}
																			if v117 == int32(0) {
																			} else {
																				if v117 == int32(0) {
																				} else {
																					base.MemoryFill(m, v118, int32(0), v117)
																				}
																			}
																			v125 = base.AtomicFence(m)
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
									v130 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v130
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v130
									F_wolfSSL_Free(m, v30)
									mBase = m.M
									v135 = m.ExcPending
									if v135 != 0 {
										return int32(0)
									} else {
										v141 = v44
										m.G0 = v10 + int32(16)
										return v141
									}
								}
							} else {
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
								if base.Ui32(l3) < base.Ui32(v36) {
									v44 = int32(-173)
								} else {
									if v36 != 0 {
										v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
										base.MemoryCopy(m, l2, v38, v36)
									} else {
									}
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
									v44 = v40
								}
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
								v46 = int32(1)
								if base.Ui32(v46) < base.Ui32(v45-v46) {
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
									if v50 == int32(0) {
									} else {
										v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
										v54 = base.AtomicFence(m)
										if v50&int32(3) == int32(0) {
											v105 = v53
											v106 = v50
											if base.Ui32(int32(4)) <= base.Ui32(v105) {
												v110 = v105 & int32(-4)
												if v110 != 0 {
													base.MemoryFill(m, v106, int32(0), v110)
												} else {
												}
												v117 = v105 & int32(3)
												v118 = v110 + v106
											} else {
												v117 = v105
												v118 = v106
											}
											if v117 == int32(0) {
											} else {
												if v117 == int32(0) {
												} else {
													base.MemoryFill(m, v118, int32(0), v117)
												}
											}
											v125 = base.AtomicFence(m)
										} else {
											if v53 == int32(0) {
											} else {
												v61 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v61)
												v63 = int32(1)
												v64 = v53 - v63
												v66 = v50 + v63
												if v66&int32(3) == v61 {
													v105 = v64
													v106 = v66
													if base.Ui32(int32(4)) <= base.Ui32(v105) {
														v110 = v105 & int32(-4)
														if v110 != 0 {
															base.MemoryFill(m, v106, int32(0), v110)
														} else {
														}
														v117 = v105 & int32(3)
														v118 = v110 + v106
													} else {
														v117 = v105
														v118 = v106
													}
													if v117 == int32(0) {
													} else {
														if v117 == int32(0) {
														} else {
															base.MemoryFill(m, v118, int32(0), v117)
														}
													}
													v125 = base.AtomicFence(m)
												} else {
													if v64 == int32(0) {
													} else {
														v73 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1, 1))) = uint8(v73)
														v75 = int32(2)
														v76 = v53 - v75
														v78 = v50 + v75
														if v78&int32(3) == v73 {
															v105 = v76
															v106 = v78
															if base.Ui32(int32(4)) <= base.Ui32(v105) {
																v110 = v105 & int32(-4)
																if v110 != 0 {
																	base.MemoryFill(m, v106, int32(0), v110)
																} else {
																}
																v117 = v105 & int32(3)
																v118 = v110 + v106
															} else {
																v117 = v105
																v118 = v106
															}
															if v117 == int32(0) {
															} else {
																if v117 == int32(0) {
																} else {
																	base.MemoryFill(m, v118, int32(0), v117)
																}
															}
															v125 = base.AtomicFence(m)
														} else {
															if v76 == int32(0) {
															} else {
																v85 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 1))) = uint8(v85)
																v87 = int32(3)
																v88 = v53 - v87
																v90 = v50 + v87
																if v90&v87 == v85 {
																	v105 = v88
																	v106 = v90
																	if base.Ui32(int32(4)) <= base.Ui32(v105) {
																		v110 = v105 & int32(-4)
																		if v110 != 0 {
																			base.MemoryFill(m, v106, int32(0), v110)
																		} else {
																		}
																		v117 = v105 & int32(3)
																		v118 = v110 + v106
																	} else {
																		v117 = v105
																		v118 = v106
																	}
																	if v117 == int32(0) {
																	} else {
																		if v117 == int32(0) {
																		} else {
																			base.MemoryFill(m, v118, int32(0), v117)
																		}
																	}
																	v125 = base.AtomicFence(m)
																} else {
																	if v88 == int32(0) {
																	} else {
																		v97 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3, 1))) = uint8(v97)
																		v99 = int32(4)
																		v105 = v53 - v99
																		v106 = v50 + v99
																		if base.Ui32(int32(4)) <= base.Ui32(v105) {
																			v110 = v105 & int32(-4)
																			if v110 != 0 {
																				base.MemoryFill(m, v106, int32(0), v110)
																			} else {
																			}
																			v117 = v105 & int32(3)
																			v118 = v110 + v106
																		} else {
																			v117 = v105
																			v118 = v106
																		}
																		if v117 == int32(0) {
																		} else {
																			if v117 == int32(0) {
																			} else {
																				base.MemoryFill(m, v118, int32(0), v117)
																			}
																		}
																		v125 = base.AtomicFence(m)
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
								v130 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v130
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v130
								F_wolfSSL_Free(m, v30)
								mBase = m.M
								v135 = m.ExcPending
								if v135 != 0 {
									return int32(0)
								} else {
									v141 = v44
									m.G0 = v10 + int32(16)
									return v141
								}
							}
						}
					}
				default:
					v141 = v14
					m.G0 = v10 + int32(16)
					return v141
				}
			}
		}
	}
}
func F_wc_ChaCha20Poly1305_UpdateData(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v48 int64
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	v6 = int32(-173)
	if l0 == int32(0) {
		v85 = v6
		return v85
	} else {
		if l1 == int32(0) {
			v85 = v6
			return v85
		} else {
			if l2 == int32(0) {
				v85 = v6
				return v85
			} else {
				v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
				if base.Ui32(int32(2)) < base.Ui32((v13-int32(1))&int32(255)) {
					return int32(-192)
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
					if base.Ui32(v22^int32(-1)) < base.Ui32(l3) {
						return int32(-274)
					} else {
						if v13&int32(255) != int32(2) {
							v32 = int32(3)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v32)
							v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 157, 1))))
							if v68&int32(1) != 0 {
								v71 = F_wc_Chacha_Process(m, l0, l2, l1, l3)
								mBase = m.M
								if v71 != 0 {
									v85 = v71
								} else {
									v74 = F_wc_Poly1305Update(m, l0+int32(68), l2, l3)
									mBase = m.M
									v80 = v74
									if v80 != 0 {
										v85 = v80
									} else {
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v81 + l3
										v85 = int32(0)
									}
								}
							} else {
								v77 = F_wc_Poly1305Update(m, l0+int32(68), l1, l3)
								mBase = m.M
								if v77 != 0 {
									v85 = v77
								} else {
									v78 = F_wc_Chacha_Process(m, l0, l2, l1, l3)
									mBase = m.M
									v80 = v78
									if v80 != 0 {
										v85 = v80
									} else {
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v81 + l3
										v85 = int32(0)
									}
								}
							}
						} else {
							v35 = l0 + int32(68)
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							v38 = m.G0
							v40 = v38 - int32(16)
							m.G0 = v40
							if v35 == int32(0) {
								v61 = int32(-173)
							} else {
								v45 = int32(0)
								if v36 == v45 {
									v61 = v45
								} else {
									v48 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 7, 8))) = v48
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 8))) = v48
									v52 = int32(0)
									v56 = (v52 - v36) & int32(15)
									if v56 == v52 {
										v61 = v52
									} else {
										v59 = F_wc_Poly1305Update(m, v35, v40, v56)
										mBase = m.M
										v61 = v59
									}
								}
							}
							m.G0 = v40 + int32(16)
							v65 = int32(3)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v65)
							if v61 != 0 {
								v85 = v61
							} else {
								v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 157, 1))))
								if v68&int32(1) != 0 {
									v71 = F_wc_Chacha_Process(m, l0, l2, l1, l3)
									mBase = m.M
									if v71 != 0 {
										v85 = v71
									} else {
										v74 = F_wc_Poly1305Update(m, l0+int32(68), l2, l3)
										mBase = m.M
										v80 = v74
										if v80 != 0 {
											v85 = v80
										} else {
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v81 + l3
											v85 = int32(0)
										}
									}
								} else {
									v77 = F_wc_Poly1305Update(m, l0+int32(68), l1, l3)
									mBase = m.M
									if v77 != 0 {
										v85 = v77
									} else {
										v78 = F_wc_Chacha_Process(m, l0, l2, l1, l3)
										mBase = m.M
										v80 = v78
										if v80 != 0 {
											v85 = v80
										} else {
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v81 + l3
											v85 = int32(0)
										}
									}
								}
							}
						}
						return v85
					}
				}
			}
		}
	}
}
func F_wc_Chacha_SetIV(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	v6 = int32(-173)
	if l0 == int32(0) {
		v19 = v6
	} else {
		if l1 == int32(0) {
			v19 = v6
		} else {
			v11 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v11
			v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v15
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v14
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l2
			v19 = v11
		}
	}
	return v19
}
func F_wc_CheckProbablePrime(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F_wc_CheckProbablePrime_ex(m, l0, l1, l2, l3, l4, l5, l6, l7, int32(0))
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_wc_ClearErrorNodes(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v38 int32
	_ = v38
	v6 = F___pthread_mutex_lock(m, int32(18998096))
	mBase = m.M
	if v6 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v7 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v7 = int32(-106)
	goto L4
L3:
	;
	v7 = int32(0)
	goto L4
L4:
	;
	goto L1
L5:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4)))
	if v11 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	return
L8:
	;
	v12 = v11
	goto L11
L9:
	;
	goto L10
L10:
	;
	v20 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998080, 0, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998088, 0, 4))) = v20
	v38 = F___pthread_mutex_unlock(m, int32(18998096))
	mBase = m.M
	goto L17
L11:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	F_wolfSSL_Free(m, v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return
L14:
	;
	if v14 != 0 {
		v12 = v14
		goto L11
	} else {
		goto L15
	}
L15:
	;
	goto L12
L16:
	;
	goto L7
L17:
	;
	goto L19
L19:
	;
	goto L16
}
func F_wc_CryptKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103, v103__h uint64
	_, _ = v103, v103__h
	var v104 int32
	_ = v104
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v108 int32
	_ = v108
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v120 int32
	_ = v120
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v235 int32
	_ = v235
	var v249 int32
	_ = v249
	var v260 int64
	_ = v260
	var v263 int64
	_ = v263
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v279 int64
	_ = v279
	var v282 int64
	_ = v282
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v323 int32
	_ = v323
	var v351 int64
	_ = v351
	var v353 int64
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v369 int32
	_ = v369
	var v397 int64
	_ = v397
	var v399 int64
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v495 int32
	_ = v495
	var v502 int32
	_ = v502
	var v503, v503__h uint64
	_, _ = v503, v503__h
	var v515 int32
	_ = v515
	var v529 int32
	_ = v529
	v13 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(480)
	m.G0 = v23
	v25 = int32(-173)
	if l0 == v13 {
		v529 = v25
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v23 + int32(480)
	return v529
L2:
	;
	if l2 == int32(0) {
		v529 = v25
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l6 == int32(0) {
		v529 = v25
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l7 < int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v529 = int32(-279)
	goto L1
L6:
	;
	goto L7
L7:
	;
	v35 = int32(16)
	v37 = int32(-133)
	switch l5 {
	case 0:
		v56 = int32(3)
		v57 = v35
		goto L9
	default:
		v495 = v37
		goto L8
	case 2:
		goto L13
	case 3:
		goto L12
	case 4:
		goto L11
	case 5:
		goto L10
	}
L8:
	;
	v502 = base.AtomicFence(m)
	v503, v503__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v23, int32(464), v503, v503__h)
	base.Simd_p_v128_store(m, v23, int32(448), v503, v503__h)
	base.Simd_p_v128_store(m, v23, int32(432), v503, v503__h)
	base.Simd_p_v128_store(m, v23, int32(416), v503, v503__h)
	v515 = base.AtomicFence(m)
	v529 = v495
	goto L1
L9:
	;
	switch l8 - int32(5) {
	case 0:
		goto L25
	case 1:
		goto L26
	default:
		v495 = v37
		goto L8
	case 7:
		goto L24
	}
L10:
	;
	if l11 == int32(256543709) {
		goto L20
	} else {
		goto L21
	}
L11:
	;
	if l11 == int32(256543709) {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	if l11 == int32(256543709) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v56 = int32(4)
	v57 = v35
	goto L9
L14:
	;
	v43 = int32(6)
	goto L16
L15:
	;
	v43 = int32(4)
	goto L16
L16:
	;
	v56 = v43
	v57 = int32(32)
	goto L9
L17:
	;
	v49 = int32(6)
	goto L19
L18:
	;
	v49 = int32(4)
	goto L19
L19:
	;
	v56 = v49
	v57 = int32(32)
	goto L9
L20:
	;
	v55 = int32(6)
	goto L22
L21:
	;
	v55 = int32(4)
	goto L22
L22:
	;
	v56 = v55
	v57 = v35
	goto L9
L23:
	;
	if v235 != 0 {
		v495 = v235
		goto L8
	} else {
		goto L50
	}
L24:
	;
	if int32(127) < l1 {
		v235 = int32(-175)
		goto L23
	} else {
		goto L29
	}
L25:
	;
	v67 = int32(0)
	v70 = F_wc_PBKDF1_ex(m, v23+int32(416), v57, v67, v67, l0, l1, l2, l3, l4, v56, v67)
	mBase = m.M
	goto L28
L26:
	;
	v64 = F_wc_PBKDF2_ex(m, v23+int32(416), l0, l1, l2, l3, l4, v57, v56, int32(0), int32(-2))
	mBase = m.M
	goto L27
L27:
	;
	v235 = v64
	goto L23
L28:
	;
	v235 = v70
	goto L23
L29:
	;
	v74 = int32(0)
	if l1 <= v74 {
		v190 = v74
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v198 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v190)), 0, 2))) = uint16(v198)
	v203 = v190 + int32(2)
	v205 = F_wc_PKCS12_PBKDF(m, v23+int32(416), v23, v203, l2, l3, l4, v57, v56, int32(1))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L42
	} else {
		goto L43
	}
L31:
	;
	if base.Ui32(int32(16)) <= base.Ui32(l1) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v80 = l1 & int32(2147483632)
	v82 = v80 << (uint(int32(1)) % 32)
	v94 = v23
	v100 = l0
	v101 = v80
	goto L35
L33:
	;
	v135 = v74
	v138 = v13
	goto L34
L34:
	;
	v144 = l0 + v138
	v155 = l1 - v138
	v157 = v135
	goto L39
L35:
	;
	v103, v103__h = 0x0, 0x0
	v104 = int32(0)
	v108 = int32(16)
	base.Simd_p_fx734(m, v100, v94, v103, v103__h)
	v120 = v101 - v108
	if v120 != 0 {
		v94 = v94 + int32(32)
		v100 = v100 + v108
		v101 = v120
		goto L35
	} else {
		goto L37
	}
L36:
	;
	if l1 == v80 {
		v190 = v82
		goto L30
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	v135 = v82
	v138 = v80
	goto L34
L39:
	;
	v164 = v23 + v157
	v165 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v165)
	v167 = int32(1)
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+v167)), 0, 1))) = uint8(v169)
	v174 = v157 + int32(2)
	v176 = v155 - v167
	if v176 != 0 {
		v144 = v144 + v167
		v155 = v176
		v157 = v174
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v190 = v174
	goto L30
L41:
	;
	goto L40
L42:
	;
	return int32(0)
L43:
	;
	if l5 == int32(1) {
		v235 = v205
		goto L23
	} else {
		goto L44
	}
L44:
	;
	if v205 < int32(0) {
		v235 = v205
		goto L23
	} else {
		goto L45
	}
L45:
	;
	v216 = F_wc_PKCS12_PBKDF(m, l9, v23, v203, l2, l3, l4, int32(8), v56, int32(2))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L42
	} else {
		goto L46
	}
L46:
	;
	if int32(0) <= v216 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v220 = v205
	goto L49
L48:
	;
	v220 = int32(0)
	goto L49
L49:
	;
	v235 = v220 + v216
	goto L23
L50:
	;
	switch l5 {
	case 0, 2:
		goto L54
	default:
		v495 = int32(-133)
		goto L8
	case 3:
		goto L53
	case 4, 5:
		goto L52
	}
L51:
	;
	v481 = base.AtomicFence(m)
	v495 = v480
	goto L8
L52:
	;
	v405 = int32(0)
	if v23 == v405 {
		goto L120
	} else {
		goto L121
	}
L53:
	;
	switch l8 - int32(6) {
	case 0, 6:
		goto L79
	default:
		v301 = v23 + int32(440)
		goto L78
	}
L54:
	;
	switch l8 - int32(6) {
	case 0, 6:
		goto L56
	default:
		v249 = v23 + int32(416) | int32(8)
		goto L55
	}
L55:
	;
	if l10 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	v249 = l9
	goto L55
L57:
	;
	v293 = base.AtomicFence(m)
	base.MemoryFill(m, v23, int32(0), int32(144))
	v480 = int32(0)
	goto L51
L58:
	;
	goto L57
L59:
	;
	if v23 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L60:
	;
	goto L61
L61:
	;
	v273 = int32(0)
	if v23 == v273 {
		goto L73
	} else {
		goto L74
	}
L62:
	;
	goto L69
L63:
	;
	F_DesSetKey(m, v23+int32(416), int32(1), v23+int32(16))
	mBase = m.M
	goto L62
L64:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v263
	goto L63
L65:
	;
	if v23 == int32(0) {
		goto L63
	} else {
		goto L68
	}
L66:
	;
	if v249 == int32(0) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 8)))
	v263 = v260
	goto L64
L68:
	;
	v263 = int64(0)
	goto L64
L69:
	;
	v270 = F_wc_Des_CbcDecrypt(m, v23, l6, l6, l7)
	mBase = m.M
	goto L58
L70:
	;
	goto L77
L71:
	;
	F_DesSetKey(m, v23+int32(416), v273, v23+int32(16))
	mBase = m.M
	goto L70
L72:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v282
	goto L71
L73:
	;
	if v23 == int32(0) {
		goto L71
	} else {
		goto L76
	}
L74:
	;
	if v249 == int32(0) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 8)))
	v282 = v279
	goto L72
L76:
	;
	v282 = int64(0)
	goto L72
L77:
	;
	v289 = F_wc_Des_CbcEncrypt(m, v23, l6, l6, l7)
	mBase = m.M
	goto L58
L78:
	;
	v302 = int32(0)
	if v23 == v302 {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	v301 = l9
	goto L78
L80:
	;
	if v309 != 0 {
		v495 = v309
		goto L8
	} else {
		goto L84
	}
L81:
	;
	v309 = int32(-173)
	goto L80
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 400, 4))) = v302
	v309 = int32(0)
	goto L80
L84:
	;
	if l10 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v495 = v404
	goto L8
L86:
	;
	v314 = int32(1)
	v316 = int32(-173)
	if v23 == int32(0) {
		v356 = v316
		goto L90
	} else {
		goto L91
	}
L87:
	;
	goto L88
L88:
	;
	v360 = int32(0)
	v362 = int32(-173)
	if v23 == v360 {
		v402 = v362
		goto L105
	} else {
		goto L106
	}
L89:
	;
	if v356 != 0 {
		v404 = v356
		goto L85
	} else {
		goto L103
	}
L90:
	;
	goto L89
L91:
	;
	if v23+int32(416) == int32(0) {
		v356 = v316
		goto L90
	} else {
		goto L92
	}
L92:
	;
	goto L93
L93:
	;
	v323 = int32(0)
	base.MemoryFill(m, v23, v323, int32(128))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 392, 4))) = v323
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 384, 4))) = v323
	goto L94
L94:
	;
	goto L96
L96:
	;
	F_DesSetKey(m, v23+int32(432), v314, v23)
	mBase = m.M
	F_DesSetKey(m, v23+int32(424), int32(0), v23+int32(128))
	mBase = m.M
	goto L98
L98:
	;
	goto L99
L99:
	;
	F_DesSetKey(m, v23+int32(416), v314, v23+int32(256))
	mBase = m.M
	if v301 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v351 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 8)))
	v353 = v351
	goto L102
L101:
	;
	v353 = int64(0)
	goto L102
L102:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 384, 8))) = v353
	v356 = int32(0)
	goto L90
L103:
	;
	v357 = F_wc_Des3_CbcDecrypt(m, v23, l6, l6, l7)
	mBase = m.M
	v495 = v357
	goto L8
L104:
	;
	if v402 != 0 {
		v404 = v402
		goto L85
	} else {
		goto L118
	}
L105:
	;
	goto L104
L106:
	;
	if v23+int32(416) == int32(0) {
		v402 = v362
		goto L105
	} else {
		goto L107
	}
L107:
	;
	goto L108
L108:
	;
	v369 = int32(0)
	base.MemoryFill(m, v23, v369, int32(128))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 392, 4))) = v369
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 384, 4))) = v369
	goto L110
L110:
	;
	goto L111
L111:
	;
	F_DesSetKey(m, v23+int32(416), v360, v23)
	mBase = m.M
	F_DesSetKey(m, v23+int32(424), int32(1), v23+int32(128))
	mBase = m.M
	goto L112
L112:
	;
	goto L114
L114:
	;
	F_DesSetKey(m, v23+int32(432), v360, v23+int32(256))
	mBase = m.M
	if v301 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v397 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 8)))
	v399 = v397
	goto L117
L116:
	;
	v399 = int64(0)
	goto L117
L117:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 384, 8))) = v399
	v402 = int32(0)
	goto L105
L118:
	;
	v403 = F_wc_Des3_CbcEncrypt(m, v23, l6, l6, l7)
	mBase = m.M
	v404 = v403
	goto L85
L119:
	;
	if v415 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	v415 = int32(-173)
	goto L119
L121:
	;
	goto L122
L122:
	;
	v410 = int32(0)
	base.MemoryFill(m, v23, v410, int32(332))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 332, 4))) = v405
	v415 = v410
	goto L119
L123:
	;
	if l10 != 0 {
		goto L127
	} else {
		goto L128
	}
L124:
	;
	v475 = v415
	goto L125
L125:
	;
	v476 = base.AtomicFence(m)
	base.MemoryFill(m, v23, int32(0), int32(336))
	v480 = v475
	goto L51
L126:
	;
	if v23 != 0 {
		goto L141
	} else {
		goto L142
	}
L127:
	;
	v420 = int32(0)
	v422 = int32(-173)
	if v23 == v420 {
		v428 = v422
		goto L131
	} else {
		goto L132
	}
L128:
	;
	goto L129
L129:
	;
	v434 = int32(-173)
	if v23 == int32(0) {
		v440 = v434
		goto L136
	} else {
		goto L137
	}
L130:
	;
	if v428 != 0 {
		v442 = v428
		goto L126
	} else {
		goto L134
	}
L131:
	;
	goto L130
L132:
	;
	if base.Ui32(int32(240)) < base.Ui32(v57) {
		v428 = v422
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v427 = F_wc_AesSetKeyLocal(m, v23, v23+int32(416), v57, l9, v420)
	mBase = m.M
	v428 = v427
	goto L131
L134:
	;
	v429 = F_wc_AesCbcEncrypt(m, v23, l6, l6, l7)
	mBase = m.M
	v442 = v429
	goto L126
L135:
	;
	if v440 != 0 {
		v442 = v440
		goto L126
	} else {
		goto L139
	}
L136:
	;
	goto L135
L137:
	;
	if base.Ui32(int32(240)) < base.Ui32(v57) {
		v440 = v434
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v439 = F_wc_AesSetKeyLocal(m, v23, v23+int32(416), v57, l9, int32(1))
	mBase = m.M
	v440 = v439
	goto L136
L139:
	;
	v441 = F_wc_AesCbcDecrypt(m, v23, l6, l6, l7)
	mBase = m.M
	v442 = v441
	goto L126
L140:
	;
	v475 = v442
	goto L125
L141:
	;
	v445 = base.AtomicFence(m)
	v447 = v23 & int32(3)
	if v447 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L142:
	;
	goto L143
L143:
	;
	goto L140
L144:
	;
	v471 = base.AtomicFence(m)
	goto L143
L145:
	;
	base.MemoryFill(m, v23, int32(0), int32(336))
	goto L144
L146:
	;
	goto L147
L147:
	;
	v454 = int32(4) - v447
	if v454 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	base.MemoryFill(m, v23, int32(0), v454)
	goto L150
L149:
	;
	goto L150
L150:
	;
	v457 = v23 + v454
	v458 = int32(0)
	base.MemoryFill(m, v457, v458, int32(332))
	if v447 == v458 {
		goto L144
	} else {
		goto L151
	}
L151:
	;
	if v447 == int32(0) {
		goto L144
	} else {
		goto L152
	}
L152:
	;
	base.MemoryFill(m, v457+int32(332), int32(0), v447)
	goto L144
}
func F_wc_Des_SetIV(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int64
	_ = v8
	var v11 int64
	_ = v11
	if l0 == int32(0) {
		if l0 == int32(0) {
		} else {
			v11 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v11
		}
	} else {
		if l1 == int32(0) {
			if l0 == int32(0) {
			} else {
				v11 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v11
			}
		} else {
			v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			v11 = v8
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v11
		}
	}
	return
}
func F_wc_DhCopyNamedKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v8 = int32(0)
	if l0 != int32(256) {
		v26 = v8
		v27 = v8
		v28 = v8
	} else {
		v14 = int32(1)
		if l1 == int32(0) {
			v26 = v14
			v27 = int32(15956464)
			v28 = int32(256)
		} else {
			v21 = int32(256)
			base.MemoryCopy(m, l1, int32(15956208), v21)
			v26 = v14
			v27 = int32(15956464)
			v28 = v21
		}
	}
	if l2 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v28
	} else {
	}
	if l0 != int32(256) {
	} else {
		if l3 == int32(0) {
		} else {
			if v26 == int32(0) {
			} else {
				base.MemoryCopy(m, l3, v27, v26)
			}
		}
	}
	if l4 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v26
	} else {
	}
	if l6 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
	} else {
	}
	return int32(0)
}
func F_wc_DhExportParamsRaw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v209 int32
	_ = v209
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v323 int32
	_ = v323
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	var v457 int32
	_ = v457
	var v468 int32
	_ = v468
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v537 int32
	_ = v537
	var v543 int32
	_ = v543
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v592 int32
	_ = v592
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v619 int32
	_ = v619
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v635 int32
	_ = v635
	var v640 int32
	_ = v640
	var v646 int32
	_ = v646
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v672 int32
	_ = v672
	var v678 int32
	_ = v678
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v710 int32
	_ = v710
	var v715 int32
	_ = v715
	var v726 int32
	_ = v726
	var v737 int32
	_ = v737
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v765 int32
	_ = v765
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v807 int32
	_ = v807
	var v813 int32
	_ = v813
	var v825 int32
	_ = v825
	var v828 int32
	_ = v828
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v845 int32
	_ = v845
	var v862 int32
	_ = v862
	var v873 int32
	_ = v873
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v889 int32
	_ = v889
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v905 int32
	_ = v905
	var v910 int32
	_ = v910
	var v916 int32
	_ = v916
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v942 int32
	_ = v942
	var v948 int32
	_ = v948
	var v962 int32
	_ = v962
	var v964 int32
	_ = v964
	var v972 int32
	_ = v972
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v980 int32
	_ = v980
	var v985 int32
	_ = v985
	var v996 int32
	_ = v996
	var v1007 int32
	_ = v1007
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	v14 = int32(-173)
	if l0 == int32(0) {
		v1032 = v14
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v1032
L2:
	;
	if l2 == int32(0) {
		v1032 = v14
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l4 == int32(0) {
		v1032 = v14
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l6 == int32(0) {
		v1032 = v14
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v23 = int32(0)
	if l0 == v23 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v85 = l0 + int32(4120)
	v86 = int32(0)
	if v85 == v86 {
		goto L27
	} else {
		goto L28
	}
L7:
	;
	v83 = int32(0)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v29 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v83 = (v73 + int32(7)) >> (uint(int32(3)) % 32)
	goto L6
L11:
	;
	v73 = v23
	goto L10
L12:
	;
	goto L13
L13:
	;
	v41 = v29<<(uint(int32(2))%32) + l0 + int32(4)
	v43 = v29 << (uint(int32(5)) % 32)
	v44 = v29 + int32(1)
	goto L15
L14:
	;
	if base.Ui32(v45) <= base.Ui32(int32(65535)) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v45 != 0 {
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v73 = int32(0)
	goto L10
L17:
	;
	v51 = v44 - int32(1)
	if int32(2) <= v51 {
		v41 = v41 - int32(4)
		v43 = v43 - int32(32)
		v44 = v51
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v73 = v43 - base.I32_clz(v45)
	goto L10
L20:
	;
	goto L21
L21:
	;
	if v45 < int32(0) {
		v73 = v43
		goto L10
	} else {
		goto L22
	}
L22:
	;
	v62 = v45
	v63 = v43
	goto L23
L23:
	;
	v65 = int32(1)
	v66 = v63 - v65
	v68 = v62 << (uint(v65) % 32)
	if int32(0) <= v68 {
		v62 = v68
		v63 = v66
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v73 = v66
	goto L10
L25:
	;
	goto L24
L26:
	;
	v148 = l0 + int32(2060)
	v149 = int32(0)
	if v148 == v149 {
		goto L47
	} else {
		goto L48
	}
L27:
	;
	v146 = int32(0)
	goto L26
L28:
	;
	goto L29
L29:
	;
	v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 2))))
	if v92 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v146 = (v136 + int32(7)) >> (uint(int32(3)) % 32)
	goto L26
L31:
	;
	v136 = v86
	goto L30
L32:
	;
	goto L33
L33:
	;
	v104 = v92<<(uint(int32(2))%32) + v85 + int32(4)
	v106 = v92 << (uint(int32(5)) % 32)
	v107 = v92 + int32(1)
	goto L35
L34:
	;
	if base.Ui32(v108) <= base.Ui32(int32(65535)) {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	if v108 != 0 {
		goto L34
	} else {
		goto L37
	}
L36:
	;
	v136 = int32(0)
	goto L30
L37:
	;
	v114 = v107 - int32(1)
	if int32(2) <= v114 {
		v104 = v104 - int32(4)
		v106 = v106 - int32(32)
		v107 = v114
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v136 = v106 - base.I32_clz(v108)
	goto L30
L40:
	;
	goto L41
L41:
	;
	if v108 < int32(0) {
		v136 = v106
		goto L30
	} else {
		goto L42
	}
L42:
	;
	v125 = v108
	v126 = v106
	goto L43
L43:
	;
	v128 = int32(1)
	v129 = v126 - v128
	v131 = v125 << (uint(v128) % 32)
	if int32(0) <= v131 {
		v125 = v131
		v126 = v129
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v136 = v129
	goto L30
L45:
	;
	goto L44
L46:
	;
	if l1 != 0 {
		goto L66
	} else {
		goto L67
	}
L47:
	;
	v209 = int32(0)
	goto L46
L48:
	;
	goto L49
L49:
	;
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 2))))
	if v155 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v209 = (v199 + int32(7)) >> (uint(int32(3)) % 32)
	goto L46
L51:
	;
	v199 = v149
	goto L50
L52:
	;
	goto L53
L53:
	;
	v167 = v155<<(uint(int32(2))%32) + v148 + int32(4)
	v169 = v155 << (uint(int32(5)) % 32)
	v170 = v155 + int32(1)
	goto L55
L54:
	;
	if base.Ui32(v171) <= base.Ui32(int32(65535)) {
		goto L59
	} else {
		goto L60
	}
L55:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	if v171 != 0 {
		goto L54
	} else {
		goto L57
	}
L56:
	;
	v199 = int32(0)
	goto L50
L57:
	;
	v177 = v170 - int32(1)
	if int32(2) <= v177 {
		v167 = v167 - int32(4)
		v169 = v169 - int32(32)
		v170 = v177
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	v199 = v169 - base.I32_clz(v171)
	goto L50
L60:
	;
	goto L61
L61:
	;
	if v171 < int32(0) {
		v199 = v169
		goto L50
	} else {
		goto L62
	}
L62:
	;
	v188 = v171
	v189 = v169
	goto L63
L63:
	;
	v191 = int32(1)
	v192 = v189 - v191
	v194 = v188 << (uint(v191) % 32)
	if int32(0) <= v194 {
		v188 = v194
		v189 = v192
		goto L63
	} else {
		goto L65
	}
L64:
	;
	v199 = v192
	goto L50
L65:
	;
	goto L64
L66:
	;
	if l1 == int32(0) {
		v1032 = v14
		goto L1
	} else {
		goto L70
	}
L67:
	;
	if l3 != 0 {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	if l5 != 0 {
		goto L66
	} else {
		goto L69
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v146
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v209
	return int32(-202)
L70:
	;
	if l3 == int32(0) {
		v1032 = v14
		goto L1
	} else {
		goto L71
	}
L71:
	;
	if l5 == int32(0) {
		v1032 = v14
		goto L1
	} else {
		goto L72
	}
L72:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
	if base.Ui32(v221) < base.Ui32(v83) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	return int32(-132)
L74:
	;
	goto L75
L75:
	;
	v226 = int32(-113)
	v227 = int32(0)
	v239 = int32(-98)
	if l0 == v227 {
		v468 = v239
		goto L77
	} else {
		goto L78
	}
L76:
	;
	if v490 != 0 {
		v1032 = v226
		goto L1
	} else {
		goto L124
	}
L77:
	;
	v490 = v468
	goto L76
L78:
	;
	v242 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v242 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	if l1 == int32(0) {
		v468 = v239
		goto L77
	} else {
		goto L95
	}
L80:
	;
	v306 = v227
	goto L79
L81:
	;
	goto L82
L82:
	;
	v256 = v242 << (uint(int32(5)) % 32)
	v257 = v242 + int32(1)
	v258 = v242<<(uint(int32(2))%32) + l0 + int32(4)
	goto L84
L83:
	;
	if base.Ui32(v268) <= base.Ui32(int32(65535)) {
		goto L88
	} else {
		goto L89
	}
L84:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	if v268 != 0 {
		goto L83
	} else {
		goto L86
	}
L85:
	;
	v306 = int32(0)
	goto L79
L86:
	;
	v274 = v257 - int32(1)
	if int32(2) <= v274 {
		v256 = v256 - int32(32)
		v257 = v274
		v258 = v258 - int32(4)
		goto L84
	} else {
		goto L87
	}
L87:
	;
	goto L85
L88:
	;
	v306 = v256 - base.I32_clz(v268)
	goto L79
L89:
	;
	goto L90
L90:
	;
	if v268 < int32(0) {
		v306 = v256
		goto L79
	} else {
		goto L91
	}
L91:
	;
	v286 = v256
	v289 = v268
	goto L92
L92:
	;
	v298 = int32(1)
	v299 = v286 - v298
	v301 = v289 << (uint(v298) % 32)
	if int32(0) <= v301 {
		v286 = v299
		v289 = v301
		goto L92
	} else {
		goto L94
	}
L93:
	;
	v306 = v299
	goto L79
L94:
	;
	goto L93
L95:
	;
	v323 = (v306 + int32(7)) >> (uint(int32(3)) % 32)
	if v323 < int32(0) {
		v468 = v239
		goto L77
	} else {
		goto L96
	}
L96:
	;
	if v323 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v457 = int32(0)
	if v446 == v457 {
		v468 = v457
		goto L77
	} else {
		goto L123
	}
L98:
	;
	if v323 != 0 {
		v446 = v323
		goto L97
	} else {
		goto L122
	}
L99:
	;
	if v242 == int32(0) {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v323-int32(1))), 0, 1))) = uint8(v334)
	v337 = int32(base.Ui32(v334) >> (uint(int32(8)) % 32))
	v338 = int32(2)
	v341 = int32(base.Ui32(v323+v338) >> (uint(v338) % 32))
	if v341 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v433 = int32(-98)
	if v423 != 0 {
		goto L116
	} else {
		goto L117
	}
L102:
	;
	v350 = int32(0)
	v354 = v350
	v356 = v337
	v357 = v334
	v358 = v350
	v360 = int32(-1)
	v361 = l1 - int32(5)
	goto L105
L103:
	;
	v409 = v337
	goto L104
L104:
	;
	v423 = v409
	v425 = v341
	goto L101
L105:
	;
	v366 = v323 + v361
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366+int32(3))), 0, 1))) = uint8(v356)
	v371 = int32(base.Ui32(v357) >> (uint(int32(16)) % 32))
	if v354 == v323-int32(2) {
		v423 = v371
		v425 = v358
		goto L101
	} else {
		goto L107
	}
L106:
	;
	v409 = v403
	goto L104
L107:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366+int32(2))), 0, 1))) = uint8(v371)
	v377 = int32(base.Ui32(v357) >> (uint(int32(24)) % 32))
	if base.Ui32(v323+v360) < base.Ui32(int32(3)) {
		v423 = v377
		v425 = v358
		goto L101
	} else {
		goto L108
	}
L108:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366+int32(1))), 0, 1))) = uint8(v377)
	if v354 == v323-int32(4) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v423 = int32(0)
	v425 = v358
	goto L101
L110:
	;
	goto L111
L111:
	;
	v387 = v358 + int32(1)
	v388 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v388) <= base.Ui32(v387) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v446 = v323 - v354 - int32(4)
	goto L97
L113:
	;
	goto L114
L114:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354+(l0+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 1))) = uint8(v394)
	v396 = int32(4)
	v403 = int32(base.Ui32(v394) >> (uint(int32(8)) % 32))
	if v387 != v341 {
		v354 = v354 + v396
		v356 = v403
		v357 = v394
		v358 = v387
		v360 = v360 - v396
		v361 = v361 - v396
		goto L105
	} else {
		goto L115
	}
L115:
	;
	goto L106
L116:
	;
	v436 = v433
	goto L118
L117:
	;
	v436 = int32(0)
	goto L118
L118:
	;
	v437 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v425) < base.Ui32(v437-int32(1)) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v441 = v433
	goto L121
L120:
	;
	v441 = v436
	goto L121
L121:
	;
	v490 = v441
	goto L76
L122:
	;
	v490 = int32(0)
	goto L76
L123:
	;
	base.MemoryFill(m, l1, int32(0), v446)
	v468 = v457
	goto L77
L124:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v146
	if base.Ui32(v491) < base.Ui32(v146) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	return int32(-132)
L126:
	;
	goto L127
L127:
	;
	v496 = int32(0)
	v508 = int32(-98)
	if v85 == v496 {
		v737 = v508
		goto L129
	} else {
		goto L130
	}
L128:
	;
	if v759 != 0 {
		v1032 = v226
		goto L1
	} else {
		goto L176
	}
L129:
	;
	v759 = v737
	goto L128
L130:
	;
	v511 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 2))))
	if v511 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	if l3 == int32(0) {
		v737 = v508
		goto L129
	} else {
		goto L147
	}
L132:
	;
	v575 = v496
	goto L131
L133:
	;
	goto L134
L134:
	;
	v525 = v511 << (uint(int32(5)) % 32)
	v526 = v511 + int32(1)
	v527 = v511<<(uint(int32(2))%32) + v85 + int32(4)
	goto L136
L135:
	;
	if base.Ui32(v537) <= base.Ui32(int32(65535)) {
		goto L140
	} else {
		goto L141
	}
L136:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4)))
	if v537 != 0 {
		goto L135
	} else {
		goto L138
	}
L137:
	;
	v575 = int32(0)
	goto L131
L138:
	;
	v543 = v526 - int32(1)
	if int32(2) <= v543 {
		v525 = v525 - int32(32)
		v526 = v543
		v527 = v527 - int32(4)
		goto L136
	} else {
		goto L139
	}
L139:
	;
	goto L137
L140:
	;
	v575 = v525 - base.I32_clz(v537)
	goto L131
L141:
	;
	goto L142
L142:
	;
	if v537 < int32(0) {
		v575 = v525
		goto L131
	} else {
		goto L143
	}
L143:
	;
	v555 = v525
	v558 = v537
	goto L144
L144:
	;
	v567 = int32(1)
	v568 = v555 - v567
	v570 = v558 << (uint(v567) % 32)
	if int32(0) <= v570 {
		v555 = v568
		v558 = v570
		goto L144
	} else {
		goto L146
	}
L145:
	;
	v575 = v568
	goto L131
L146:
	;
	goto L145
L147:
	;
	v592 = (v575 + int32(7)) >> (uint(int32(3)) % 32)
	if v592 < int32(0) {
		v737 = v508
		goto L129
	} else {
		goto L148
	}
L148:
	;
	if v592 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	v726 = int32(0)
	if v715 == v726 {
		v737 = v726
		goto L129
	} else {
		goto L175
	}
L150:
	;
	if v592 != 0 {
		v715 = v592
		goto L149
	} else {
		goto L174
	}
L151:
	;
	if v511 == int32(0) {
		goto L150
	} else {
		goto L152
	}
L152:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v592-int32(1))), 0, 1))) = uint8(v603)
	v606 = int32(base.Ui32(v603) >> (uint(int32(8)) % 32))
	v607 = int32(2)
	v610 = int32(base.Ui32(v592+v607) >> (uint(v607) % 32))
	if v610 != 0 {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	v702 = int32(-98)
	if v692 != 0 {
		goto L168
	} else {
		goto L169
	}
L154:
	;
	v619 = int32(0)
	v623 = v619
	v625 = v606
	v626 = v603
	v627 = v619
	v629 = int32(-1)
	v630 = l3 - int32(5)
	goto L157
L155:
	;
	v678 = v606
	goto L156
L156:
	;
	v692 = v678
	v694 = v610
	goto L153
L157:
	;
	v635 = v592 + v630
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+int32(3))), 0, 1))) = uint8(v625)
	v640 = int32(base.Ui32(v626) >> (uint(int32(16)) % 32))
	if v623 == v592-int32(2) {
		v692 = v640
		v694 = v627
		goto L153
	} else {
		goto L159
	}
L158:
	;
	v678 = v672
	goto L156
L159:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+int32(2))), 0, 1))) = uint8(v640)
	v646 = int32(base.Ui32(v626) >> (uint(int32(24)) % 32))
	if base.Ui32(v592+v629) < base.Ui32(int32(3)) {
		v692 = v646
		v694 = v627
		goto L153
	} else {
		goto L160
	}
L160:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+int32(1))), 0, 1))) = uint8(v646)
	if v623 == v592-int32(4) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v692 = int32(0)
	v694 = v627
	goto L153
L162:
	;
	goto L163
L163:
	;
	v656 = v627 + int32(1)
	v657 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 2))))
	if base.Ui32(v657) <= base.Ui32(v656) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v715 = v592 - v623 - int32(4)
	goto L149
L165:
	;
	goto L166
L166:
	;
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623+(l0+int32(4132)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 0, 1))) = uint8(v663)
	v665 = int32(4)
	v672 = int32(base.Ui32(v663) >> (uint(int32(8)) % 32))
	if v656 != v610 {
		v623 = v623 + v665
		v625 = v672
		v626 = v663
		v627 = v656
		v629 = v629 - v665
		v630 = v630 - v665
		goto L157
	} else {
		goto L167
	}
L167:
	;
	goto L158
L168:
	;
	v705 = v702
	goto L170
L169:
	;
	v705 = int32(0)
	goto L170
L170:
	;
	v706 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 2))))
	if base.Ui32(v694) < base.Ui32(v706-int32(1)) {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v710 = v702
	goto L173
L172:
	;
	v710 = v705
	goto L173
L173:
	;
	v759 = v710
	goto L128
L174:
	;
	v759 = int32(0)
	goto L128
L175:
	;
	base.MemoryFill(m, l3, int32(0), v715)
	v737 = v726
	goto L129
L176:
	;
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v209
	if base.Ui32(v760) < base.Ui32(v209) {
		v1032 = int32(-132)
		goto L1
	} else {
		goto L177
	}
L177:
	;
	v765 = int32(0)
	v778 = int32(-98)
	if v148 == v765 {
		v1007 = v778
		goto L179
	} else {
		goto L180
	}
L178:
	;
	if v1029 != 0 {
		goto L226
	} else {
		goto L227
	}
L179:
	;
	v1029 = v1007
	goto L178
L180:
	;
	v781 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 2))))
	if v781 == int32(0) {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	if l5 == int32(0) {
		v1007 = v778
		goto L179
	} else {
		goto L197
	}
L182:
	;
	v845 = v765
	goto L181
L183:
	;
	goto L184
L184:
	;
	v795 = v781 << (uint(int32(5)) % 32)
	v796 = v781 + int32(1)
	v797 = v781<<(uint(int32(2))%32) + v148 + int32(4)
	goto L186
L185:
	;
	if base.Ui32(v807) <= base.Ui32(int32(65535)) {
		goto L190
	} else {
		goto L191
	}
L186:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 0, 4)))
	if v807 != 0 {
		goto L185
	} else {
		goto L188
	}
L187:
	;
	v845 = int32(0)
	goto L181
L188:
	;
	v813 = v796 - int32(1)
	if int32(2) <= v813 {
		v795 = v795 - int32(32)
		v796 = v813
		v797 = v797 - int32(4)
		goto L186
	} else {
		goto L189
	}
L189:
	;
	goto L187
L190:
	;
	v845 = v795 - base.I32_clz(v807)
	goto L181
L191:
	;
	goto L192
L192:
	;
	if v807 < int32(0) {
		v845 = v795
		goto L181
	} else {
		goto L193
	}
L193:
	;
	v825 = v795
	v828 = v807
	goto L194
L194:
	;
	v837 = int32(1)
	v838 = v825 - v837
	v840 = v828 << (uint(v837) % 32)
	if int32(0) <= v840 {
		v825 = v838
		v828 = v840
		goto L194
	} else {
		goto L196
	}
L195:
	;
	v845 = v838
	goto L181
L196:
	;
	goto L195
L197:
	;
	v862 = (v845 + int32(7)) >> (uint(int32(3)) % 32)
	if v862 < int32(0) {
		v1007 = v778
		goto L179
	} else {
		goto L198
	}
L198:
	;
	if v862 == int32(0) {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	v996 = int32(0)
	if v985 == v996 {
		v1007 = v996
		goto L179
	} else {
		goto L225
	}
L200:
	;
	if v862 != 0 {
		v985 = v862
		goto L199
	} else {
		goto L224
	}
L201:
	;
	if v781 == int32(0) {
		goto L200
	} else {
		goto L202
	}
L202:
	;
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v862-int32(1))), 0, 1))) = uint8(v873)
	v876 = int32(base.Ui32(v873) >> (uint(int32(8)) % 32))
	v877 = int32(2)
	v880 = int32(base.Ui32(v862+v877) >> (uint(v877) % 32))
	if v880 != 0 {
		goto L204
	} else {
		goto L205
	}
L203:
	;
	v972 = int32(-98)
	if v962 != 0 {
		goto L218
	} else {
		goto L219
	}
L204:
	;
	v889 = int32(0)
	v893 = v889
	v895 = v876
	v896 = v873
	v897 = v889
	v899 = int32(-1)
	v900 = l5 - int32(5)
	goto L207
L205:
	;
	v948 = v876
	goto L206
L206:
	;
	v962 = v948
	v964 = v880
	goto L203
L207:
	;
	v905 = v862 + v900
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905+int32(3))), 0, 1))) = uint8(v895)
	v910 = int32(base.Ui32(v896) >> (uint(int32(16)) % 32))
	if v893 == v862-int32(2) {
		v962 = v910
		v964 = v897
		goto L203
	} else {
		goto L209
	}
L208:
	;
	v948 = v942
	goto L206
L209:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905+int32(2))), 0, 1))) = uint8(v910)
	v916 = int32(base.Ui32(v896) >> (uint(int32(24)) % 32))
	if base.Ui32(v862+v899) < base.Ui32(int32(3)) {
		v962 = v916
		v964 = v897
		goto L203
	} else {
		goto L210
	}
L210:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905+int32(1))), 0, 1))) = uint8(v916)
	if v893 == v862-int32(4) {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v962 = int32(0)
	v964 = v897
	goto L203
L212:
	;
	goto L213
L213:
	;
	v926 = v897 + int32(1)
	v927 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 2))))
	if base.Ui32(v927) <= base.Ui32(v926) {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v985 = v862 - v893 - int32(4)
	goto L199
L215:
	;
	goto L216
L216:
	;
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+(l0+int32(2072)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 0, 1))) = uint8(v933)
	v935 = int32(4)
	v942 = int32(base.Ui32(v933) >> (uint(int32(8)) % 32))
	if v926 != v880 {
		v893 = v893 + v935
		v895 = v942
		v896 = v933
		v897 = v926
		v899 = v899 - v935
		v900 = v900 - v935
		goto L207
	} else {
		goto L217
	}
L217:
	;
	goto L208
L218:
	;
	v975 = v972
	goto L220
L219:
	;
	v975 = int32(0)
	goto L220
L220:
	;
	v976 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 2))))
	if base.Ui32(v964) < base.Ui32(v976-int32(1)) {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	v980 = v972
	goto L223
L222:
	;
	v980 = v975
	goto L223
L223:
	;
	v1029 = v980
	goto L178
L224:
	;
	v1029 = int32(0)
	goto L178
L225:
	;
	base.MemoryFill(m, l5, int32(0), v985)
	v1007 = v996
	goto L179
L226:
	;
	v1030 = int32(-113)
	goto L228
L227:
	;
	v1030 = v765
	goto L228
L228:
	;
	v1032 = v1030
	goto L1
}
func F_wc_DhGenerateKeyPair(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v240 int32
	_ = v240
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v379 int64
	_ = v379
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v412 int64
	_ = v412
	var v413 int64
	_ = v413
	var v415 int64
	_ = v415
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int64
	_ = v422
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v446 int32
	_ = v446
	var v453 int32
	_ = v453
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v509 int32
	_ = v509
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v555 int32
	_ = v555
	var v563 int32
	_ = v563
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v609 int32
	_ = v609
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v651 int32
	_ = v651
	var v656 int32
	_ = v656
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v688 int32
	_ = v688
	var v693 int32
	_ = v693
	var v701 int32
	_ = v701
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v716 int32
	_ = v716
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v739 int32
	_ = v739
	var v744 int32
	_ = v744
	var v758 int32
	_ = v758
	var v766 int32
	_ = v766
	var v770 int32
	_ = v770
	var v781 int32
	_ = v781
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v809 int32
	_ = v809
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v823 int32
	_ = v823
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v836 int32
	_ = v836
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v886 int32
	_ = v886
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v912 int32
	_ = v912
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v927 int32
	_ = v927
	var v930 int32
	_ = v930
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v944 int32
	_ = v944
	var v952 int32
	_ = v952
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v960 int32
	_ = v960
	var v963 int32
	_ = v963
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v975 int32
	_ = v975
	var v977 int32
	_ = v977
	var v982 int32
	_ = v982
	var v984 int32
	_ = v984
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v995 int32
	_ = v995
	var v1006 int32
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1015 int32
	_ = v1015
	var v1017 int32
	_ = v1017
	var v1022 int32
	_ = v1022
	var v1024 int32
	_ = v1024
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1045 int32
	_ = v1045
	var v1049 int32
	_ = v1049
	var v1053 int32
	_ = v1053
	var v1065 int32
	_ = v1065
	var v1067 int32
	_ = v1067
	var v1069 int32
	_ = v1069
	var v1087 int32
	_ = v1087
	var v1099 int32
	_ = v1099
	var v1101 int32
	_ = v1101
	var v1103 int32
	_ = v1103
	var v1108 int32
	_ = v1108
	var v1115 int32
	_ = v1115
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1143 int32
	_ = v1143
	var v1148 int32
	_ = v1148
	var v1153 int32
	_ = v1153
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1159 int32
	_ = v1159
	var v1161 int32
	_ = v1161
	var v1169 int32
	_ = v1169
	var v1171 int32
	_ = v1171
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1182 int32
	_ = v1182
	var v1185 int32
	_ = v1185
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1191 int32
	_ = v1191
	var v1193 int32
	_ = v1193
	var v1197 int32
	_ = v1197
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1208 int32
	_ = v1208
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1226 int32
	_ = v1226
	var v1228 int32
	_ = v1228
	var v1231 int32
	_ = v1231
	var v1232 int32
	_ = v1232
	var v1241 int32
	_ = v1241
	var v1243 int32
	_ = v1243
	var v1246 int32
	_ = v1246
	var v1248 int32
	_ = v1248
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1256 int32
	_ = v1256
	var v1264 int32
	_ = v1264
	var v1266 int32
	_ = v1266
	var v1268 int32
	_ = v1268
	var v1272 int32
	_ = v1272
	var v1275 int32
	_ = v1275
	var v1280 int32
	_ = v1280
	var v1281 int32
	_ = v1281
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1294 int32
	_ = v1294
	var v1296 int32
	_ = v1296
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1307 int32
	_ = v1307
	var v1318 int32
	_ = v1318
	var v1320 int32
	_ = v1320
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1334 int32
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1357 int32
	_ = v1357
	var v1360 int32
	_ = v1360
	var v1365 int32
	_ = v1365
	var v1376 int32
	_ = v1376
	var v1380 int32
	_ = v1380
	var v1383 int32
	_ = v1383
	var v1392 int32
	_ = v1392
	var v1404 int32
	_ = v1404
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1414 int32
	_ = v1414
	var v1426 int32
	_ = v1426
	var v1428 int32
	_ = v1428
	var v1429 int32
	_ = v1429
	var v1430 int32
	_ = v1430
	var v1436 int32
	_ = v1436
	var v1447 int32
	_ = v1447
	var v1448 int32
	_ = v1448
	var v1450 int32
	_ = v1450
	var v1451 int32
	_ = v1451
	var v1453 int32
	_ = v1453
	var v1458 int32
	_ = v1458
	var v1468 int32
	_ = v1468
	var v1469 int32
	_ = v1469
	var v1473 int32
	_ = v1473
	var v1474 int32
	_ = v1474
	var v1486 int32
	_ = v1486
	var v1489 int32
	_ = v1489
	var v1503 int32
	_ = v1503
	var v1504 int32
	_ = v1504
	var v1505 int32
	_ = v1505
	var v1515 int32
	_ = v1515
	var v1521 int32
	_ = v1521
	var v1533 int32
	_ = v1533
	var v1536 int32
	_ = v1536
	var v1545 int32
	_ = v1545
	var v1546 int32
	_ = v1546
	var v1548 int32
	_ = v1548
	var v1553 int32
	_ = v1553
	var v1570 int32
	_ = v1570
	var v1581 int32
	_ = v1581
	var v1584 int32
	_ = v1584
	var v1585 int32
	_ = v1585
	var v1588 int32
	_ = v1588
	var v1597 int32
	_ = v1597
	var v1601 int32
	_ = v1601
	var v1603 int32
	_ = v1603
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1607 int32
	_ = v1607
	var v1608 int32
	_ = v1608
	var v1613 int32
	_ = v1613
	var v1618 int32
	_ = v1618
	var v1624 int32
	_ = v1624
	var v1634 int32
	_ = v1634
	var v1635 int32
	_ = v1635
	var v1641 int32
	_ = v1641
	var v1643 int32
	_ = v1643
	var v1650 int32
	_ = v1650
	var v1656 int32
	_ = v1656
	var v1670 int32
	_ = v1670
	var v1672 int32
	_ = v1672
	var v1680 int32
	_ = v1680
	var v1683 int32
	_ = v1683
	var v1684 int32
	_ = v1684
	var v1688 int32
	_ = v1688
	var v1693 int32
	_ = v1693
	var v1704 int32
	_ = v1704
	var v1715 int32
	_ = v1715
	var v1737 int32
	_ = v1737
	var v1739 int32
	_ = v1739
	var v1741 int32
	_ = v1741
	var v1745 int32
	_ = v1745
	var v1747 int32
	_ = v1747
	var v1748 int32
	_ = v1748
	var v1750 int32
	_ = v1750
	var v1757 int32
	_ = v1757
	var v1760 int32
	_ = v1760
	var v1767 int32
	_ = v1767
	var v1770 int32
	_ = v1770
	var v1777 int32
	_ = v1777
	var v1780 int32
	_ = v1780
	var v1787 int32
	_ = v1787
	var v1793 int32
	_ = v1793
	var v1794 int32
	_ = v1794
	var v1798 int32
	_ = v1798
	var v1804 int32
	_ = v1804
	var v1805 int32
	_ = v1805
	var v1813 int32
	_ = v1813
	var v1817 int32
	_ = v1817
	var v1827 int32
	_ = v1827
	var v1829 int32
	_ = v1829
	var v1833 int32
	_ = v1833
	var v1841 int32
	_ = v1841
	var v1848 int32
	_ = v1848
	var v1849 int32
	_ = v1849
	var v1855 int32
	_ = v1855
	var v1867 int32
	_ = v1867
	var v1869 int32
	_ = v1869
	var v1870 int32
	_ = v1870
	var v1871 int32
	_ = v1871
	var v1877 int32
	_ = v1877
	var v1888 int32
	_ = v1888
	var v1889 int32
	_ = v1889
	var v1891 int32
	_ = v1891
	var v1892 int32
	_ = v1892
	var v1894 int32
	_ = v1894
	var v1899 int32
	_ = v1899
	var v1909 int32
	_ = v1909
	var v1913 int32
	_ = v1913
	var v1919 int32
	_ = v1919
	var v1920 float64
	_ = v1920
	var v1922 float64
	_ = v1922
	var v1925 float64
	_ = v1925
	var v1927 float64
	_ = v1927
	var v1940 int32
	_ = v1940
	var v1942 int32
	_ = v1942
	var v1944 int32
	_ = v1944
	var v1946 int32
	_ = v1946
	var v1953 int32
	_ = v1953
	var v1956 int32
	_ = v1956
	var v1957 int32
	_ = v1957
	var v1960 int32
	_ = v1960
	var v1961 int32
	_ = v1961
	var v1962 int32
	_ = v1962
	var v1964 int32
	_ = v1964
	var v1975 int32
	_ = v1975
	var v1980 int32
	_ = v1980
	var v1982 int32
	_ = v1982
	var v1984 int32
	_ = v1984
	var v1985 int32
	_ = v1985
	var v1990 int32
	_ = v1990
	var v1994 int32
	_ = v1994
	var v1999 int32
	_ = v1999
	var v2005 int32
	_ = v2005
	var v2007 int32
	_ = v2007
	var v2008 int32
	_ = v2008
	var v2011 int32
	_ = v2011
	var v2016 int32
	_ = v2016
	var v2027 int32
	_ = v2027
	v13 = m.G0
	v15 = v13 - int32(12336)
	m.G0 = v15
	v17 = int32(-173)
	if l0 == int32(0) {
		v2027 = v17
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(12336)
	return v2027
L2:
	;
	if l1 == int32(0) {
		v2027 = v17
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v2027 = v17
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(0) {
		v2027 = v17
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l4 == int32(0) {
		v2027 = v17
		goto L1
	} else {
		goto L6
	}
L6:
	;
	if l5 == int32(0) {
		v2027 = v17
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v30 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
	if v37 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v33&int32(1) != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v2027 = int32(-98)
	goto L1
L11:
	;
	v1980 = m.G0
	v1982 = v1980 - int32(4128)
	m.G0 = v1982
	v1984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v1985 = F_sp_unsigned_bin_size(m, l0)
	mBase = m.M
	if base.Ui32(v1984) < base.Ui32(v1985) {
		goto L512
	} else {
		goto L513
	}
L12:
	;
	v39 = l0 + int32(4120)
	v40 = int32(0)
	if v39 == v40 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	goto L14
L14:
	;
	v1849 = int32(0)
	if l0 == v1849 {
		goto L477
	} else {
		goto L478
	}
L15:
	;
	v101 = int32(0)
	if l0 == v101 {
		goto L36
	} else {
		goto L37
	}
L16:
	;
	v100 = int32(0)
	goto L15
L17:
	;
	goto L18
L18:
	;
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 2))))
	if v46 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v100 = (v90 + int32(7)) >> (uint(int32(3)) % 32)
	goto L15
L20:
	;
	v90 = v40
	goto L19
L21:
	;
	goto L22
L22:
	;
	v58 = v46<<(uint(int32(2))%32) + v39 + int32(4)
	v60 = v46 << (uint(int32(5)) % 32)
	v61 = v46 + int32(1)
	goto L24
L23:
	;
	if base.Ui32(v62) <= base.Ui32(int32(65535)) {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v62 != 0 {
		goto L23
	} else {
		goto L26
	}
L25:
	;
	v90 = int32(0)
	goto L19
L26:
	;
	v68 = v61 - int32(1)
	if int32(2) <= v68 {
		v58 = v58 - int32(4)
		v60 = v60 - int32(32)
		v61 = v68
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v90 = v60 - base.I32_clz(v62)
	goto L19
L29:
	;
	goto L30
L30:
	;
	if v62 < int32(0) {
		v90 = v60
		goto L19
	} else {
		goto L31
	}
L31:
	;
	v79 = v62
	v80 = v60
	goto L32
L32:
	;
	v82 = int32(1)
	v83 = v80 - v82
	v85 = v79 << (uint(v82) % 32)
	if int32(0) <= v85 {
		v79 = v85
		v80 = v83
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v90 = v83
	goto L19
L34:
	;
	goto L33
L35:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6184, 4)))
	if v162 != 0 {
		goto L55
	} else {
		goto L56
	}
L36:
	;
	v161 = int32(0)
	goto L35
L37:
	;
	goto L38
L38:
	;
	v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v107 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v161 = (v151 + int32(7)) >> (uint(int32(3)) % 32)
	goto L35
L40:
	;
	v151 = v101
	goto L39
L41:
	;
	goto L42
L42:
	;
	v119 = v107<<(uint(int32(2))%32) + l0 + int32(4)
	v121 = v107 << (uint(int32(5)) % 32)
	v122 = v107 + int32(1)
	goto L44
L43:
	;
	if base.Ui32(v123) <= base.Ui32(int32(65535)) {
		goto L48
	} else {
		goto L49
	}
L44:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	if v123 != 0 {
		goto L43
	} else {
		goto L46
	}
L45:
	;
	v151 = int32(0)
	goto L39
L46:
	;
	v129 = v122 - int32(1)
	if int32(2) <= v129 {
		v119 = v119 - int32(4)
		v121 = v121 - int32(32)
		v122 = v129
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	v151 = v121 - base.I32_clz(v123)
	goto L39
L49:
	;
	goto L50
L50:
	;
	if v123 < int32(0) {
		v151 = v121
		goto L39
	} else {
		goto L51
	}
L51:
	;
	v140 = v123
	v141 = v121
	goto L52
L52:
	;
	v143 = int32(1)
	v144 = v141 - v143
	v146 = v140 << (uint(v143) % 32)
	if int32(0) <= v146 {
		v140 = v146
		v141 = v144
		goto L52
	} else {
		goto L54
	}
L53:
	;
	v151 = v144
	goto L39
L54:
	;
	goto L53
L55:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v183 = v15 + int32(8208)
	v185 = v15 + int32(10272)
	if v183 != 0 {
		goto L64
	} else {
		goto L65
	}
L56:
	;
	v164 = v100 << (uint(int32(3)) % 32)
	v165 = int32(-173)
	v167 = v161 & int32(536870911)
	if v167 != int32(256) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	if v167 != int32(128) {
		v2027 = v165
		goto L1
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	if (v164-int32(224))&int32(-40) != 0 {
		v2027 = v165
		goto L1
	} else {
		goto L62
	}
L60:
	;
	if v164 == int32(160) {
		goto L55
	} else {
		goto L61
	}
L61:
	;
	v2027 = v165
	goto L1
L62:
	;
	goto L55
L63:
	;
	goto L82
L64:
	;
	v190 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 2))) = uint16(v190)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 8, 4))) = v190
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 4, 1))) = uint8(v190)
	v196 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 2, 2))) = uint16(v196)
	goto L66
L65:
	;
	goto L66
L66:
	;
	if v185 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v198 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 2))) = uint16(v198)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4))) = v198
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 1))) = uint8(v198)
	v204 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 2, 2))) = uint16(v204)
	goto L69
L68:
	;
	goto L69
L69:
	;
	goto L71
L71:
	;
	goto L72
L72:
	;
	goto L74
L74:
	;
	goto L75
L75:
	;
	goto L77
L77:
	;
	goto L78
L78:
	;
	goto L80
L80:
	;
	goto L81
L81:
	;
	goto L63
L82:
	;
	v240 = v181 + int32(8)
	goto L83
L83:
	;
	v253 = F_wc_RNG_GenerateBlock(m, l1, v15, v240)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	v622 = base.AtomicFence(m)
	if base.Ui32(int32(4)) <= base.Ui32(v240) {
		goto L181
	} else {
		goto L182
	}
L85:
	;
	v590 = v15 + int32(8208)
	v591 = int32(1)
	v593 = int32(-1)
	if v590 == int32(0) {
		v616 = v593
		goto L164
	} else {
		goto L165
	}
L86:
	;
	return int32(0)
L87:
	;
	if v253 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v260 = v15 + int32(8208)
	v267 = m.G0
	v269 = v267 - int32(16)
	v270 = int32(-98)
	if v260 == int32(0) {
		v453 = v270
		goto L92
	} else {
		goto L93
	}
L89:
	;
	v461 = v253
	goto L90
L90:
	;
	v463 = v15 + int32(8208)
	if v463 != 0 {
		goto L122
	} else {
		goto L123
	}
L91:
	;
	if v453 == int32(0) {
		goto L85
	} else {
		goto L120
	}
L92:
	;
	goto L91
L93:
	;
	if v240 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v274 = v15
	goto L96
L95:
	;
	v274 = int32(1)
	goto L96
L96:
	;
	if v274 == int32(0) {
		v453 = v270
		goto L92
	} else {
		goto L97
	}
L97:
	;
	v277 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 2, 2))))
	if base.Ui32(v277<<(uint(int32(2))%32)) < base.Ui32(v240) {
		v453 = v270
		goto L92
	} else {
		goto L98
	}
L98:
	;
	v282 = v181 + int32(11)
	v284 = int32(base.Ui32(v282) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 2))) = uint16(v284)
	v287 = v240 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v240) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v295 = v282
	v299 = v15 + int32(8216)
	goto L102
L100:
	;
	v329 = v287
	goto L101
L101:
	;
	v333 = int32(0)
	if v333 <= v329 {
		goto L105
	} else {
		goto L106
	}
L102:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v295-int32(7))), 0, 4)))
	v310 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4))) = int32(base.Ui32((v304^base.I32_rotr(v304, int32(16)))&int32(-16711936))>>(uint(v310)%32)) ^ base.I32_rotr(v304, v310)
	v316 = int32(4)
	v319 = v295 - v316
	if base.Ui32(int32(6)) < base.Ui32(v319) {
		v295 = v319
		v299 = v299 + v316
		goto L102
	} else {
		goto L104
	}
L103:
	;
	v329 = v319 - int32(4)
	goto L101
L104:
	;
	goto L103
L105:
	;
	v337 = v15 + int32(8216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337+v284<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v329 - int32(1) {
	case 0:
		goto L109
	case 1:
		goto L110
	default:
		goto L108
	}
L106:
	;
	v362 = v284
	goto L107
L107:
	;
	v363 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 14, 2))) = uint16(v363)
	v366 = v362 & v363
	if v366 == int32(0) {
		v446 = v333
		goto L111
	} else {
		goto L112
	}
L108:
	;
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337+v287)), 0, 1))) = uint8(v358)
	v360 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 2))))
	v362 = v360
	goto L107
L109:
	;
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+v337-int32(2))), 0, 1))) = uint8(v355)
	goto L108
L110:
	;
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+v337-int32(3))), 0, 1))) = uint8(v350)
	goto L109
L111:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 2))) = uint16(v446)
	v453 = int32(0)
	goto L92
L112:
	;
	if v362&int32(1) != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v371 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 14, 2))))
	v375 = v366 - int32(1)
	v379 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(8216)+v375<<(uint(int32(2))%32))), 0, 4))))
	v385 = v371 & base.I32_wrap_i64(int64(base.Ui64(v379-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 14, 2))) = uint16(v385)
	v387 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 14, 2))))
	v389 = v375
	v390 = v387 + v362
	goto L115
L114:
	;
	v389 = v366
	v390 = v362
	goto L115
L115:
	;
	if v362&int32(65535) == int32(1) {
		v446 = v390
		goto L111
	} else {
		goto L116
	}
L116:
	;
	v395 = int32(2)
	v403 = v260 + v389<<(uint(v395)%32)
	v405 = v389 + v395
	v407 = v390
	goto L117
L117:
	;
	v409 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 14, 2))))
	v412 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403+int32(4))), 0, 4))))
	v413 = int64(1)
	v415 = int64(32)
	v418 = v409 & base.I32_wrap_i64(int64(base.Ui64(v412-v413)>>(uint(v415)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 14, 2))) = uint16(v418)
	v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 14, 2))))
	v421 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 14, 2))))
	v422 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))))
	v428 = v421 & base.I32_wrap_i64(int64(base.Ui64(v422-v413)>>(uint(v415)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 14, 2))) = uint16(v428)
	v432 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 14, 2))))
	v434 = v432 + (v420 + v407)
	v435 = int32(2)
	v436 = v405 - v435
	if v435 < v436 {
		v403 = v403 - int32(8)
		v405 = v436
		v407 = v434
		goto L117
	} else {
		goto L119
	}
L118:
	;
	v446 = v434
	goto L111
L119:
	;
	goto L118
L120:
	;
	v461 = v453
	goto L90
L121:
	;
	v549 = v15 + int32(10272)
	if v549 != 0 {
		goto L148
	} else {
		goto L149
	}
L122:
	;
	v467 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 2, 2))))
	v469 = v467 << (uint(int32(2)) % 32)
	v470 = base.AtomicFence(m)
	v472 = v15 + int32(8216)
	if v472&int32(3) == int32(0) {
		v515 = v469
		v516 = v472
		goto L126
	} else {
		goto L127
	}
L123:
	;
	goto L124
L124:
	;
	goto L121
L125:
	;
	v539 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 2))) = uint16(v539)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 8, 4))) = v539
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 4, 1))) = uint8(v539)
	goto L124
L126:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v515) {
		goto L138
	} else {
		goto L139
	}
L127:
	;
	if v467 == int32(0) {
		goto L125
	} else {
		goto L128
	}
L128:
	;
	v479 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 8, 1))) = uint8(v479)
	v482 = v15 + int32(8217)
	if v482&int32(3) == v479 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v515 = v469 - int32(1)
	v516 = v482
	goto L126
L130:
	;
	goto L131
L131:
	;
	v489 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 9, 1))) = uint8(v489)
	v492 = v15 + int32(8218)
	if v492&int32(3) == v489 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v515 = v469 - int32(2)
	v516 = v492
	goto L126
L133:
	;
	goto L134
L134:
	;
	v499 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 10, 1))) = uint8(v499)
	v502 = v15 + int32(8219)
	if v502&int32(3) == v499 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v515 = v469 - int32(3)
	v516 = v502
	goto L126
L136:
	;
	goto L137
L137:
	;
	v509 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 11, 1))) = uint8(v509)
	v515 = v469 - int32(4)
	v516 = v15 + int32(8220)
	goto L126
L138:
	;
	v520 = v515 & int32(-4)
	if v520 != 0 {
		goto L141
	} else {
		goto L142
	}
L139:
	;
	v526 = v515
	v527 = v516
	goto L140
L140:
	;
	if v526 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L141:
	;
	base.MemoryFill(m, v516, int32(0), v520)
	goto L143
L142:
	;
	goto L143
L143:
	;
	v526 = v515 & int32(3)
	v527 = v516 + v520
	goto L140
L144:
	;
	v535 = base.AtomicFence(m)
	goto L125
L145:
	;
	if v526 == int32(0) {
		goto L144
	} else {
		goto L146
	}
L146:
	;
	base.MemoryFill(m, v527, int32(0), v526)
	goto L144
L147:
	;
	v570 = base.AtomicFence(m)
	if base.Ui32(int32(4)) <= base.Ui32(v240) {
		goto L154
	} else {
		goto L155
	}
L148:
	;
	v551 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 2))))
	if v551 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	goto L150
L150:
	;
	goto L147
L151:
	;
	v563 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 2))) = uint16(v563)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 8, 4))) = v563
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 4, 1))) = uint8(v563)
	goto L150
L152:
	;
	v555 = v551 << (uint(int32(2)) % 32)
	if v555 == int32(0) {
		goto L151
	} else {
		goto L153
	}
L153:
	;
	base.MemoryFill(m, v15+int32(10280), int32(0), v555)
	goto L151
L154:
	;
	v574 = v240 & int32(-4)
	if v574 != 0 {
		goto L157
	} else {
		goto L158
	}
L155:
	;
	v580 = v15
	v581 = v240
	goto L156
L156:
	;
	if v581 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L157:
	;
	base.MemoryFill(m, v15, int32(0), v574)
	goto L159
L158:
	;
	goto L159
L159:
	;
	v580 = v574 + v15
	v581 = v181 & int32(3)
	goto L156
L160:
	;
	v588 = base.AtomicFence(m)
	v2027 = v461
	goto L1
L161:
	;
	if v581 == int32(0) {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	base.MemoryFill(m, v580, int32(0), v581)
	goto L160
L163:
	;
	if v619 != int32(1) {
		goto L83
	} else {
		goto L180
	}
L164:
	;
	v619 = v616
	goto L163
L165:
	;
	v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 4, 1))))
	if v596 == int32(1) {
		v616 = v593
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v599 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 2))))
	if base.Ui32(int32(1)) < base.Ui32(v599) {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v619 = int32(1)
	goto L163
L168:
	;
	goto L169
L169:
	;
	if v599 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	goto L173
L171:
	;
	goto L172
L172:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4)))
	if base.Ui32(v591) < base.Ui32(v609) {
		v616 = int32(1)
		goto L164
	} else {
		goto L176
	}
L173:
	;
	goto L175
L175:
	;
	v619 = int32(-1)
	goto L163
L176:
	;
	if base.Ui32(v609) < base.Ui32(v591) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v614 = int32(-1)
	goto L179
L178:
	;
	v614 = int32(0)
	goto L179
L179:
	;
	v616 = v614
	goto L164
L180:
	;
	goto L84
L181:
	;
	v626 = v240 & int32(-4)
	if v626 != 0 {
		goto L184
	} else {
		goto L185
	}
L182:
	;
	v632 = v15
	v633 = v240
	goto L183
L183:
	;
	if v633 == int32(0) {
		goto L187
	} else {
		goto L188
	}
L184:
	;
	base.MemoryFill(m, v15, int32(0), v626)
	goto L186
L185:
	;
	goto L186
L186:
	;
	v632 = v15 + v626
	v633 = v181 & int32(3)
	goto L183
L187:
	;
	v640 = base.AtomicFence(m)
	v642 = v15 + int32(10272)
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v645 = v643 << (uint(int32(3)) % 32)
	v651 = int32(-98)
	if v642 == int32(0) {
		v688 = v651
		goto L192
	} else {
		goto L193
	}
L188:
	;
	if v633 == int32(0) {
		goto L187
	} else {
		goto L189
	}
L189:
	;
	base.MemoryFill(m, v632, int32(0), v633)
	goto L187
L190:
	;
	v1741 = v15 + int32(8208)
	if v1741 != 0 {
		goto L442
	} else {
		goto L443
	}
L191:
	;
	if v688 != 0 {
		v1739 = v688
		goto L190
	} else {
		goto L199
	}
L192:
	;
	goto L191
L193:
	;
	if v645 < int32(0) {
		v688 = v651
		goto L192
	} else {
		goto L194
	}
L194:
	;
	v656 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 0, 2))) = uint16(v656)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 8, 4))) = v656
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 4, 1))) = uint8(v656)
	v663 = int32(base.Ui32(v645) >> (uint(int32(5)) % 32))
	v665 = v663 & int32(65535)
	v666 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 2, 2))))
	if base.Ui32(v666) <= base.Ui32(v665) {
		v688 = v651
		goto L192
	} else {
		goto L195
	}
L195:
	;
	v669 = v15 + int32(10280)
	v672 = v665 << (uint(int32(2)) % 32)
	v674 = v672 + int32(4)
	if v674 != 0 {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	base.MemoryFill(m, v669, int32(0), v674)
	goto L198
L197:
	;
	goto L198
L198:
	;
	v677 = int32(1)
	v678 = v663 + v677
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 0, 2))) = uint16(v678)
	v680 = v672 + v669
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 4))) = v681 | v677<<(uint(v645)%32)
	v688 = int32(0)
	goto L192
L199:
	;
	v693 = v15 + int32(10272)
	if v693 == v39 {
		goto L201
	} else {
		goto L202
	}
L200:
	;
	if v781 == int32(1) {
		goto L226
	} else {
		goto L227
	}
L201:
	;
	v781 = int32(0)
	goto L200
L202:
	;
	goto L203
L203:
	;
	v701 = int32(-1)
	if v693 == int32(0) {
		v770 = v701
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v781 = v770
	goto L200
L205:
	;
	if v39 == int32(0) {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v781 = int32(1)
	goto L200
L207:
	;
	goto L208
L208:
	;
	v707 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 4, 1))))
	v708 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 1))))
	if base.Ui32(v708) < base.Ui32(v707) {
		v770 = v701
		goto L204
	} else {
		goto L209
	}
L209:
	;
	v710 = int32(1)
	if base.Ui32(v707) < base.Ui32(v708) {
		v770 = v710
		goto L204
	} else {
		goto L210
	}
L210:
	;
	v712 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 0, 2))))
	v713 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 2))))
	if base.Ui32(v713) < base.Ui32(v712) {
		v758 = v710
		goto L211
	} else {
		goto L212
	}
L211:
	;
	if v707 == int32(1) {
		goto L223
	} else {
		goto L224
	}
L212:
	;
	if base.Ui32(v712) < base.Ui32(v713) {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v758 = int32(-1)
	goto L211
L214:
	;
	v716 = int32(0)
	if v712 == v716 {
		v758 = v716
		goto L211
	} else {
		goto L215
	}
L215:
	;
	v724 = v712<<(uint(int32(2))%32) + int32(4)
	v727 = v693 + v724
	v728 = v39 + v724
	v733 = v712 + int32(1)
	goto L216
L216:
	;
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 0, 4)))
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 4)))
	if base.Ui32(v735) < base.Ui32(v734) {
		goto L218
	} else {
		goto L219
	}
L217:
	;
	v758 = v716
	goto L211
L218:
	;
	v758 = int32(1)
	goto L211
L219:
	;
	goto L220
L220:
	;
	if base.Ui32(v734) < base.Ui32(v735) {
		goto L213
	} else {
		goto L221
	}
L221:
	;
	v739 = int32(4)
	v744 = v733 - int32(1)
	if int32(2) <= v744 {
		v727 = v727 - v739
		v728 = v728 - v739
		v733 = v744
		goto L216
	} else {
		goto L222
	}
L222:
	;
	goto L217
L223:
	;
	v766 = int32(0) - v758
	goto L225
L224:
	;
	v766 = v758
	goto L225
L225:
	;
	v770 = v766
	goto L204
L226:
	;
	v785 = v15 + int32(10272)
	v786 = int32(0)
	v795 = base.B2i32(v39 == v786) | base.B2i32(v785 == v786)
	if v795 != 0 {
		goto L230
	} else {
		goto L231
	}
L227:
	;
	goto L228
L228:
	;
	v827 = v15 + int32(10272)
	v828 = int32(1)
	v836 = int32(-98)
	if v827 == int32(0) {
		v1087 = v836
		goto L247
	} else {
		goto L248
	}
L229:
	;
	if v823 != 0 {
		v1739 = v823
		goto L190
	} else {
		goto L245
	}
L230:
	;
	v796 = int32(-98)
	goto L232
L231:
	;
	v796 = v786
	goto L232
L232:
	;
	v798 = base.B2i32(v39 == v785)
	if v39 == v785 {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v799 = v796
	goto L235
L234:
	;
	v799 = int32(-98)
	goto L235
L235:
	;
	if v39 == v785 {
		v823 = v799
		goto L236
	} else {
		goto L237
	}
L236:
	;
	goto L229
L237:
	;
	if v795 != 0 {
		v823 = v799
		goto L236
	} else {
		goto L238
	}
L238:
	;
	v801 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 2))))
	v802 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 2, 2))))
	if base.Ui32(v802) < base.Ui32(v801) {
		v823 = int32(-98)
		goto L236
	} else {
		goto L239
	}
L239:
	;
	if v801 == int32(0) {
		goto L241
	} else {
		goto L242
	}
L240:
	;
	v818 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 2))) = uint16(v818)
	v820 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 4, 1))) = uint8(v820)
	v823 = int32(0)
	goto L236
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 8, 4))) = int32(0)
	goto L240
L242:
	;
	goto L243
L243:
	;
	v809 = v801 << (uint(int32(2)) % 32)
	if v809 == int32(0) {
		goto L240
	} else {
		goto L244
	}
L244:
	;
	base.MemoryCopy(m, v15+int32(10280), l0+int32(4128), v809)
	goto L240
L245:
	;
	goto L228
L246:
	;
	if v1099 != 0 {
		v1739 = v1099
		goto L190
	} else {
		goto L301
	}
L247:
	;
	v1099 = v1087
	goto L246
L248:
	;
	if v827 == int32(0) {
		v1087 = v836
		goto L247
	} else {
		goto L249
	}
L249:
	;
	v841 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))))
	v842 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 4, 1))))
	switch v842 {
	case 0:
		goto L252
	case 1:
		goto L253
	default:
		goto L251
	}
L250:
	;
	v1087 = int32(0)
	goto L247
L251:
	;
	if base.Ui32(v841&int32(65535)) <= base.Ui32(int32(1)) {
		goto L275
	} else {
		goto L276
	}
L252:
	;
	v944 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 2, 2))))
	if base.Ui32(v944) < base.Ui32(v841&int32(65535)) {
		v1087 = v836
		goto L247
	} else {
		goto L273
	}
L253:
	;
	v843 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 2, 2))))
	if base.Ui32(v843) <= base.Ui32(v841&int32(65535)) {
		v1087 = v836
		goto L247
	} else {
		goto L254
	}
L254:
	;
	v847 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 4, 1))) = uint8(v847)
	v849 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))))
	if v849 == int32(0) {
		goto L255
	} else {
		goto L256
	}
L255:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 8, 4))) = v828
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))) = uint16(int32(1))
	v1099 = int32(0)
	goto L246
L256:
	;
	goto L257
L257:
	;
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))) = uint16(v849)
	v859 = v828 + v857
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 8, 4))) = v859
	if base.Ui32(v857) <= base.Ui32(v859) {
		v912 = int32(0)
		goto L258
	} else {
		goto L259
	}
L258:
	;
	if v827 == v827 {
		goto L250
	} else {
		goto L268
	}
L259:
	;
	v863 = int32(1)
	v864 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))))
	if base.Ui32(v864) < base.Ui32(int32(2)) {
		v891 = v863
		v893 = v864
		goto L260
	} else {
		goto L261
	}
L260:
	;
	if v891 != v893 {
		v912 = v891
		goto L258
	} else {
		goto L266
	}
L261:
	;
	v869 = int32(12)
	v871 = v863
	goto L262
L262:
	;
	v876 = v869 + v827
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 0, 4)))
	v880 = v878 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 0, 4))) = v880
	v882 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))))
	if v880 != 0 {
		v891 = v871
		v893 = v882
		goto L260
	} else {
		goto L264
	}
L263:
	;
	v891 = v886
	v893 = v882
	goto L260
L264:
	;
	v886 = v871 + int32(1)
	if base.Ui32(v886) < base.Ui32(v882) {
		v869 = v869 + int32(4)
		v871 = v886
		goto L262
	} else {
		goto L265
	}
L265:
	;
	goto L263
L266:
	;
	v897 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 2, 2))))
	if base.Ui32(v897) <= base.Ui32(v891) {
		v1087 = v836
		goto L247
	} else {
		goto L267
	}
L267:
	;
	v899 = int32(1)
	v900 = v849 + v899
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))) = uint16(v900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(10280)+v891<<(uint(int32(2))%32))), 0, 4))) = v899
	v912 = v891
	goto L258
L268:
	;
	v919 = v912 + int32(1)
	v920 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))))
	if base.Ui32(v920) <= base.Ui32(v919) {
		goto L250
	} else {
		goto L269
	}
L269:
	;
	v927 = v919
	v930 = v912<<(uint(int32(2))%32) + int32(12)
	goto L270
L270:
	;
	v934 = v827 + v930
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v934)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v934)), 0, 4))) = v936
	v941 = v927 + int32(1)
	v942 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))))
	if base.Ui32(v941) < base.Ui32(v942) {
		v927 = v941
		v930 = v930 + int32(4)
		goto L270
	} else {
		goto L272
	}
L271:
	;
	goto L250
L272:
	;
	goto L271
L273:
	;
	goto L251
L274:
	;
	v1067 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 4, 1))) = uint8(v1067)
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))) = uint16(v1067)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 8, 4))) = v828 - v1069
	goto L250
L275:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 8, 4)))
	if base.Ui32(v952) < base.Ui32(v828) {
		goto L274
	} else {
		goto L278
	}
L276:
	;
	goto L277
L277:
	;
	v954 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 4, 1))) = uint8(v954)
	v956 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))) = uint16(v956)
	if v956 == v954 {
		goto L279
	} else {
		goto L280
	}
L278:
	;
	goto L277
L279:
	;
	v960 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 8, 4))) = v960
	v1099 = v960
	goto L246
L280:
	;
	goto L281
L281:
	;
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 8, 4))) = v963 - v828
	if base.Ui32(v828) <= base.Ui32(v963) {
		v1006 = int32(1)
		goto L282
	} else {
		goto L283
	}
L282:
	;
	if v827 == v827 {
		goto L290
	} else {
		goto L291
	}
L283:
	;
	v968 = int32(2)
	v969 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))))
	if base.Ui32(v969) < base.Ui32(v968) {
		v1006 = v968
		goto L282
	} else {
		goto L284
	}
L284:
	;
	v975 = int32(12)
	v977 = int32(1)
	goto L285
L285:
	;
	v982 = v975 + v827
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 0, 4))) = v984 - int32(1)
	if v984 != 0 {
		v995 = v977
		goto L287
	} else {
		goto L288
	}
L286:
	;
	v1006 = v995 + int32(1)
	goto L282
L287:
	;
	goto L286
L288:
	;
	v991 = v977 + int32(1)
	v992 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))))
	if base.Ui32(v991) < base.Ui32(v992) {
		v975 = v975 + int32(4)
		v977 = v991
		goto L285
	} else {
		goto L289
	}
L289:
	;
	v995 = v991
	goto L287
L290:
	;
	v1045 = v956<<(uint(int32(2))%32) + v827 + int32(4)
	v1049 = v956
	goto L297
L291:
	;
	v1008 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))))
	if base.Ui32(v1008) <= base.Ui32(v1006) {
		goto L290
	} else {
		goto L292
	}
L292:
	;
	v1015 = v1006<<(uint(int32(2))%32) + int32(8)
	v1017 = v1006
	goto L293
L293:
	;
	v1022 = v1015 + v827
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 0, 4))) = v1024
	v1029 = v1017 + int32(1)
	v1030 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))))
	if base.Ui32(v1029) < base.Ui32(v1030) {
		v1015 = v1015 + int32(4)
		v1017 = v1029
		goto L293
	} else {
		goto L295
	}
L294:
	;
	goto L290
L295:
	;
	goto L294
L296:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 2))) = uint16(v1065)
	goto L250
L297:
	;
	v1053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 0, 4)))
	if v1053 != 0 {
		v1065 = v1049
		goto L296
	} else {
		goto L299
	}
L298:
	;
	v1065 = int32(0)
	goto L296
L299:
	;
	if base.B2i32(v1049 < int32(2)) == int32(0) {
		v1045 = v1045 - int32(4)
		v1049 = v1049 - int32(1)
		goto L297
	} else {
		goto L300
	}
L300:
	;
	goto L298
L301:
	;
	v1101 = v15 + int32(8208)
	v1103 = v15 + int32(10272)
	v1108 = int32(-98)
	if v1101 == int32(0) {
		v1133 = v1108
		goto L303
	} else {
		goto L304
	}
L302:
	;
	if v1137 != 0 {
		v1739 = v1137
		goto L190
	} else {
		goto L316
	}
L303:
	;
	v1137 = v1133
	goto L302
L304:
	;
	if v1103 == int32(0) {
		v1133 = v1108
		goto L303
	} else {
		goto L305
	}
L305:
	;
	if v1101 == int32(0) {
		v1133 = v1108
		goto L303
	} else {
		goto L306
	}
L306:
	;
	v1115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1101)), 0, 2))))
	if v1103 == v1101 {
		goto L307
	} else {
		goto L308
	}
L307:
	;
	if base.Ui32(int32(512)) < base.Ui32(v1115) {
		v1133 = v1108
		goto L303
	} else {
		goto L315
	}
L308:
	;
	if base.Ui32(int32(512)) < base.Ui32(v1115) {
		goto L307
	} else {
		goto L309
	}
L309:
	;
	v1120 = F_sp_div_2(m, v1101, v1103, int32(0), v1101)
	mBase = m.M
	if v1120 != 0 {
		v1133 = v1120
		goto L303
	} else {
		goto L310
	}
L310:
	;
	v1121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1101)), 0, 2))))
	if v1121 == int32(0) {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	v1137 = int32(0)
	goto L302
L312:
	;
	goto L313
L313:
	;
	v1126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1101)), 4, 1))))
	v1127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 4, 1))))
	if v1126 == v1127 {
		v1133 = int32(0)
		goto L303
	} else {
		goto L314
	}
L314:
	;
	v1129 = F_sp_add(m, v1101, v1103, v1101)
	mBase = m.M
	v1137 = v1129
	goto L302
L315:
	;
	v1132 = F__sp_mod(m, v1101, v1103, v1101)
	mBase = m.M
	v1133 = v1132
	goto L303
L316:
	;
	v1139 = v15 + int32(8208)
	v1140 = int32(1)
	v1143 = int32(0)
	v1148 = int32(-98)
	if v1139 == v1143 {
		v1392 = v1148
		goto L318
	} else {
		goto L319
	}
L317:
	;
	if v1404 != 0 {
		v1739 = v1404
		goto L190
	} else {
		goto L371
	}
L318:
	;
	v1404 = v1392
	goto L317
L319:
	;
	if v1139 == int32(0) {
		v1392 = v1148
		goto L318
	} else {
		goto L320
	}
L320:
	;
	v1153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))))
	v1154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 4, 1))))
	switch v1154 {
	case 0:
		goto L323
	case 1:
		goto L322
	default:
		goto L321
	}
L321:
	;
	if base.Ui32(v1153&int32(65535)) <= base.Ui32(int32(1)) {
		goto L345
	} else {
		goto L346
	}
L322:
	;
	v1256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 2, 2))))
	if base.Ui32(v1256) < base.Ui32(v1153&int32(65535)) {
		v1392 = v1148
		goto L318
	} else {
		goto L343
	}
L323:
	;
	v1155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 2, 2))))
	if base.Ui32(v1155) <= base.Ui32(v1153&int32(65535)) {
		v1392 = v1148
		goto L318
	} else {
		goto L324
	}
L324:
	;
	v1159 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 4, 1))) = uint8(v1159)
	v1161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))))
	if v1161 == v1159 {
		goto L325
	} else {
		goto L326
	}
L325:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 8, 4))) = v1140
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))) = uint16(int32(1))
	v1404 = int32(0)
	goto L317
L326:
	;
	goto L327
L327:
	;
	v1169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))) = uint16(v1161)
	v1171 = v1140 + v1169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 8, 4))) = v1171
	if base.Ui32(v1169) <= base.Ui32(v1171) {
		v1226 = v1143
		goto L328
	} else {
		goto L329
	}
L328:
	;
	v1228 = int32(0)
	if v1139 == v1139 {
		v1392 = v1228
		goto L318
	} else {
		goto L338
	}
L329:
	;
	v1174 = int32(1)
	v1175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))))
	if base.Ui32(v1175) < base.Ui32(int32(2)) {
		v1204 = v1175
		v1205 = v1174
		goto L330
	} else {
		goto L331
	}
L330:
	;
	if v1204 != v1205 {
		v1226 = v1205
		goto L328
	} else {
		goto L336
	}
L331:
	;
	v1182 = int32(12)
	v1185 = v1174
	goto L332
L332:
	;
	v1187 = v1139 + v1182
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187)), 0, 4)))
	v1191 = v1189 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187)), 0, 4))) = v1191
	v1193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))))
	if v1191 != 0 {
		v1204 = v1193
		v1205 = v1185
		goto L330
	} else {
		goto L334
	}
L333:
	;
	v1204 = v1193
	v1205 = v1197
	goto L330
L334:
	;
	v1197 = v1185 + int32(1)
	if base.Ui32(v1197) < base.Ui32(v1193) {
		v1182 = v1182 + int32(4)
		v1185 = v1197
		goto L332
	} else {
		goto L335
	}
L335:
	;
	goto L333
L336:
	;
	v1208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 2, 2))))
	if base.Ui32(v1208) <= base.Ui32(v1205) {
		v1392 = v1148
		goto L318
	} else {
		goto L337
	}
L337:
	;
	v1210 = int32(1)
	v1211 = v1161 + v1210
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))) = uint16(v1211)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(8216)+v1205<<(uint(int32(2))%32))), 0, 4))) = v1210
	v1226 = v1205
	goto L328
L338:
	;
	v1231 = v1226 + int32(1)
	v1232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))))
	if base.Ui32(v1232) <= base.Ui32(v1231) {
		v1392 = v1228
		goto L318
	} else {
		goto L339
	}
L339:
	;
	v1241 = v1226<<(uint(int32(2))%32) + int32(12)
	v1243 = v1231
	goto L340
L340:
	;
	v1246 = v1139 + v1241
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246)), 0, 4))) = v1248
	v1253 = v1243 + int32(1)
	v1254 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))))
	if base.Ui32(v1253) < base.Ui32(v1254) {
		v1241 = v1241 + int32(4)
		v1243 = v1253
		goto L340
	} else {
		goto L342
	}
L341:
	;
	v1392 = v1228
	goto L318
L342:
	;
	goto L341
L343:
	;
	goto L321
L344:
	;
	v1380 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 4, 1))) = uint8(v1380)
	v1383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))) = uint16(base.B2i32(v1140 != v1383))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 8, 4))) = v1140 - v1383
	v1392 = v1380
	goto L318
L345:
	;
	v1264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 8, 4)))
	if base.Ui32(v1264) <= base.Ui32(v1140) {
		goto L344
	} else {
		goto L348
	}
L346:
	;
	goto L347
L347:
	;
	v1266 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 4, 1))) = uint8(v1266)
	v1268 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))) = uint16(v1268)
	if v1268 == int32(0) {
		goto L349
	} else {
		goto L350
	}
L348:
	;
	goto L347
L349:
	;
	v1272 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 8, 4))) = v1272
	v1404 = v1272
	goto L317
L350:
	;
	goto L351
L351:
	;
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 8, 4))) = v1275 - v1140
	if base.Ui32(v1140) <= base.Ui32(v1275) {
		v1318 = int32(1)
		goto L352
	} else {
		goto L353
	}
L352:
	;
	if v1139 == v1139 {
		goto L360
	} else {
		goto L361
	}
L353:
	;
	v1280 = int32(2)
	v1281 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))))
	if base.Ui32(v1281) < base.Ui32(v1280) {
		v1318 = v1280
		goto L352
	} else {
		goto L354
	}
L354:
	;
	v1290 = int32(12)
	v1291 = int32(1)
	goto L355
L355:
	;
	v1294 = v1139 + v1290
	v1296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1294)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1294)), 0, 4))) = v1296 - int32(1)
	if v1296 != 0 {
		v1307 = v1291
		goto L357
	} else {
		goto L358
	}
L356:
	;
	v1318 = v1307 + int32(1)
	goto L352
L357:
	;
	goto L356
L358:
	;
	v1303 = v1291 + int32(1)
	v1304 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))))
	if base.Ui32(v1303) < base.Ui32(v1304) {
		v1290 = v1290 + int32(4)
		v1291 = v1303
		goto L355
	} else {
		goto L359
	}
L359:
	;
	v1307 = v1303
	goto L357
L360:
	;
	v1357 = v1268<<(uint(int32(2))%32) + v1139 + int32(4)
	v1360 = v1268
	goto L367
L361:
	;
	v1320 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))))
	if base.Ui32(v1320) <= base.Ui32(v1318) {
		goto L360
	} else {
		goto L362
	}
L362:
	;
	v1330 = v1318<<(uint(int32(2))%32) + int32(8)
	v1331 = v1318
	goto L363
L363:
	;
	v1334 = v1139 + v1330
	v1336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1334)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1334)), 0, 4))) = v1336
	v1341 = v1331 + int32(1)
	v1342 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))))
	if base.Ui32(v1341) < base.Ui32(v1342) {
		v1330 = v1330 + int32(4)
		v1331 = v1341
		goto L363
	} else {
		goto L365
	}
L364:
	;
	goto L360
L365:
	;
	goto L364
L366:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 2))) = uint16(v1376)
	v1404 = int32(0)
	goto L317
L367:
	;
	v1365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1357)), 0, 4)))
	if v1365 != 0 {
		v1376 = v1360
		goto L366
	} else {
		goto L369
	}
L368:
	;
	v1376 = int32(0)
	goto L366
L369:
	;
	if base.B2i32(v1360 < int32(2)) == int32(0) {
		v1357 = v1357 - int32(4)
		v1360 = v1360 - int32(1)
		goto L367
	} else {
		goto L370
	}
L370:
	;
	goto L368
L371:
	;
	v1407 = v15 + int32(8208)
	v1408 = int32(0)
	if v1407 == v1408 {
		goto L373
	} else {
		goto L374
	}
L372:
	;
	v1469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v1469) < base.Ui32(v1468) {
		v1739 = int32(-173)
		goto L190
	} else {
		goto L392
	}
L373:
	;
	v1468 = int32(0)
	goto L372
L374:
	;
	goto L375
L375:
	;
	v1414 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 0, 2))))
	if v1414 == int32(0) {
		goto L377
	} else {
		goto L378
	}
L376:
	;
	v1468 = (v1458 + int32(7)) >> (uint(int32(3)) % 32)
	goto L372
L377:
	;
	v1458 = v1408
	goto L376
L378:
	;
	goto L379
L379:
	;
	v1426 = v1414<<(uint(int32(2))%32) + v1407 + int32(4)
	v1428 = v1414 << (uint(int32(5)) % 32)
	v1429 = v1414 + int32(1)
	goto L381
L380:
	;
	if base.Ui32(v1430) <= base.Ui32(int32(65535)) {
		goto L385
	} else {
		goto L386
	}
L381:
	;
	v1430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1426)), 0, 4)))
	if v1430 != 0 {
		goto L380
	} else {
		goto L383
	}
L382:
	;
	v1458 = int32(0)
	goto L376
L383:
	;
	v1436 = v1429 - int32(1)
	if int32(2) <= v1436 {
		v1426 = v1426 - int32(4)
		v1428 = v1428 - int32(32)
		v1429 = v1436
		goto L381
	} else {
		goto L384
	}
L384:
	;
	goto L382
L385:
	;
	v1458 = v1428 - base.I32_clz(v1430)
	goto L376
L386:
	;
	goto L387
L387:
	;
	if v1430 < int32(0) {
		v1458 = v1428
		goto L376
	} else {
		goto L388
	}
L388:
	;
	v1447 = v1430
	v1448 = v1428
	goto L389
L389:
	;
	v1450 = int32(1)
	v1451 = v1448 - v1450
	v1453 = v1447 << (uint(v1450) % 32)
	if int32(0) <= v1453 {
		v1447 = v1453
		v1448 = v1451
		goto L389
	} else {
		goto L391
	}
L390:
	;
	v1458 = v1451
	goto L376
L391:
	;
	goto L390
L392:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v1468
	v1473 = v15 + int32(8208)
	v1474 = int32(0)
	v1486 = int32(-98)
	if v1473 == v1474 {
		v1715 = v1486
		goto L394
	} else {
		goto L395
	}
L393:
	;
	v1739 = v1737
	goto L190
L394:
	;
	v1737 = v1715
	goto L393
L395:
	;
	v1489 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1473)), 0, 2))))
	if v1489 == int32(0) {
		goto L397
	} else {
		goto L398
	}
L396:
	;
	if l2 == int32(0) {
		v1715 = v1486
		goto L394
	} else {
		goto L412
	}
L397:
	;
	v1553 = v1474
	goto L396
L398:
	;
	goto L399
L399:
	;
	v1503 = v1489 << (uint(int32(5)) % 32)
	v1504 = v1489 + int32(1)
	v1505 = v1489<<(uint(int32(2))%32) + v1473 + int32(4)
	goto L401
L400:
	;
	if base.Ui32(v1515) <= base.Ui32(int32(65535)) {
		goto L405
	} else {
		goto L406
	}
L401:
	;
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1505)), 0, 4)))
	if v1515 != 0 {
		goto L400
	} else {
		goto L403
	}
L402:
	;
	v1553 = int32(0)
	goto L396
L403:
	;
	v1521 = v1504 - int32(1)
	if int32(2) <= v1521 {
		v1503 = v1503 - int32(32)
		v1504 = v1521
		v1505 = v1505 - int32(4)
		goto L401
	} else {
		goto L404
	}
L404:
	;
	goto L402
L405:
	;
	v1553 = v1503 - base.I32_clz(v1515)
	goto L396
L406:
	;
	goto L407
L407:
	;
	if v1515 < int32(0) {
		v1553 = v1503
		goto L396
	} else {
		goto L408
	}
L408:
	;
	v1533 = v1503
	v1536 = v1515
	goto L409
L409:
	;
	v1545 = int32(1)
	v1546 = v1533 - v1545
	v1548 = v1536 << (uint(v1545) % 32)
	if int32(0) <= v1548 {
		v1533 = v1546
		v1536 = v1548
		goto L409
	} else {
		goto L411
	}
L410:
	;
	v1553 = v1546
	goto L396
L411:
	;
	goto L410
L412:
	;
	v1570 = (v1553 + int32(7)) >> (uint(int32(3)) % 32)
	if v1570 < int32(0) {
		v1715 = v1486
		goto L394
	} else {
		goto L413
	}
L413:
	;
	if v1570 == int32(0) {
		goto L415
	} else {
		goto L416
	}
L414:
	;
	v1704 = int32(0)
	if v1693 == v1704 {
		v1715 = v1704
		goto L394
	} else {
		goto L440
	}
L415:
	;
	if v1570 != 0 {
		v1693 = v1570
		goto L414
	} else {
		goto L439
	}
L416:
	;
	if v1489 == int32(0) {
		goto L415
	} else {
		goto L417
	}
L417:
	;
	v1581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1473)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1570-int32(1))), 0, 1))) = uint8(v1581)
	v1584 = int32(base.Ui32(v1581) >> (uint(int32(8)) % 32))
	v1585 = int32(2)
	v1588 = int32(base.Ui32(v1570+v1585) >> (uint(v1585) % 32))
	if v1588 != 0 {
		goto L419
	} else {
		goto L420
	}
L418:
	;
	v1680 = int32(-98)
	if v1670 != 0 {
		goto L433
	} else {
		goto L434
	}
L419:
	;
	v1597 = int32(0)
	v1601 = v1597
	v1603 = v1584
	v1604 = v1581
	v1605 = v1597
	v1607 = int32(-1)
	v1608 = l2 - int32(5)
	goto L422
L420:
	;
	v1656 = v1584
	goto L421
L421:
	;
	v1670 = v1656
	v1672 = v1588
	goto L418
L422:
	;
	v1613 = v1570 + v1608
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1613+int32(3))), 0, 1))) = uint8(v1603)
	v1618 = int32(base.Ui32(v1604) >> (uint(int32(16)) % 32))
	if v1601 == v1570-int32(2) {
		v1670 = v1618
		v1672 = v1605
		goto L418
	} else {
		goto L424
	}
L423:
	;
	v1656 = v1650
	goto L421
L424:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1613+int32(2))), 0, 1))) = uint8(v1618)
	v1624 = int32(base.Ui32(v1604) >> (uint(int32(24)) % 32))
	if base.Ui32(v1570+v1607) < base.Ui32(int32(3)) {
		v1670 = v1624
		v1672 = v1605
		goto L418
	} else {
		goto L425
	}
L425:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1613+int32(1))), 0, 1))) = uint8(v1624)
	if v1601 == v1570-int32(4) {
		goto L426
	} else {
		goto L427
	}
L426:
	;
	v1670 = int32(0)
	v1672 = v1605
	goto L418
L427:
	;
	goto L428
L428:
	;
	v1634 = v1605 + int32(1)
	v1635 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1473)), 0, 2))))
	if base.Ui32(v1635) <= base.Ui32(v1634) {
		goto L429
	} else {
		goto L430
	}
L429:
	;
	v1693 = v1570 - v1601 - int32(4)
	goto L414
L430:
	;
	goto L431
L431:
	;
	v1641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1601+(v15+int32(8220)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1613)), 0, 1))) = uint8(v1641)
	v1643 = int32(4)
	v1650 = int32(base.Ui32(v1641) >> (uint(int32(8)) % 32))
	if v1634 != v1588 {
		v1601 = v1601 + v1643
		v1603 = v1650
		v1604 = v1641
		v1605 = v1634
		v1607 = v1607 - v1643
		v1608 = v1608 - v1643
		goto L422
	} else {
		goto L432
	}
L432:
	;
	goto L423
L433:
	;
	v1683 = v1680
	goto L435
L434:
	;
	v1683 = int32(0)
	goto L435
L435:
	;
	v1684 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1473)), 0, 2))))
	if base.Ui32(v1672) < base.Ui32(v1684-int32(1)) {
		goto L436
	} else {
		goto L437
	}
L436:
	;
	v1688 = v1680
	goto L438
L437:
	;
	v1688 = v1683
	goto L438
L438:
	;
	v1737 = v1688
	goto L393
L439:
	;
	v1737 = int32(0)
	goto L393
L440:
	;
	base.MemoryFill(m, l2, int32(0), v1693)
	v1715 = v1704
	goto L394
L441:
	;
	v1827 = v15 + int32(10272)
	if v1827 != 0 {
		goto L468
	} else {
		goto L469
	}
L442:
	;
	v1745 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1741)), 2, 2))))
	v1747 = v1745 << (uint(int32(2)) % 32)
	v1748 = base.AtomicFence(m)
	v1750 = v15 + int32(8216)
	if v1750&int32(3) == int32(0) {
		v1793 = v1747
		v1794 = v1750
		goto L446
	} else {
		goto L447
	}
L443:
	;
	goto L444
L444:
	;
	goto L441
L445:
	;
	v1817 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1741)), 0, 2))) = uint16(v1817)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1741)), 8, 4))) = v1817
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1741)), 4, 1))) = uint8(v1817)
	goto L444
L446:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v1793) {
		goto L458
	} else {
		goto L459
	}
L447:
	;
	if v1745 == int32(0) {
		goto L445
	} else {
		goto L448
	}
L448:
	;
	v1757 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1741)), 8, 1))) = uint8(v1757)
	v1760 = v15 + int32(8217)
	if v1760&int32(3) == v1757 {
		goto L449
	} else {
		goto L450
	}
L449:
	;
	v1793 = v1747 - int32(1)
	v1794 = v1760
	goto L446
L450:
	;
	goto L451
L451:
	;
	v1767 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1741)), 9, 1))) = uint8(v1767)
	v1770 = v15 + int32(8218)
	if v1770&int32(3) == v1767 {
		goto L452
	} else {
		goto L453
	}
L452:
	;
	v1793 = v1747 - int32(2)
	v1794 = v1770
	goto L446
L453:
	;
	goto L454
L454:
	;
	v1777 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1741)), 10, 1))) = uint8(v1777)
	v1780 = v15 + int32(8219)
	if v1780&int32(3) == v1777 {
		goto L455
	} else {
		goto L456
	}
L455:
	;
	v1793 = v1747 - int32(3)
	v1794 = v1780
	goto L446
L456:
	;
	goto L457
L457:
	;
	v1787 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1741)), 11, 1))) = uint8(v1787)
	v1793 = v1747 - int32(4)
	v1794 = v15 + int32(8220)
	goto L446
L458:
	;
	v1798 = v1793 & int32(-4)
	if v1798 != 0 {
		goto L461
	} else {
		goto L462
	}
L459:
	;
	v1804 = v1793
	v1805 = v1794
	goto L460
L460:
	;
	if v1804 == int32(0) {
		goto L464
	} else {
		goto L465
	}
L461:
	;
	base.MemoryFill(m, v1794, int32(0), v1798)
	goto L463
L462:
	;
	goto L463
L463:
	;
	v1804 = v1793 & int32(3)
	v1805 = v1794 + v1798
	goto L460
L464:
	;
	v1813 = base.AtomicFence(m)
	goto L445
L465:
	;
	if v1804 == int32(0) {
		goto L464
	} else {
		goto L466
	}
L466:
	;
	base.MemoryFill(m, v1805, int32(0), v1804)
	goto L464
L467:
	;
	if v1739 != 0 {
		v2027 = v1739
		goto L1
	} else {
		goto L474
	}
L468:
	;
	v1829 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1827)), 0, 2))))
	if v1829 == int32(0) {
		goto L471
	} else {
		goto L472
	}
L469:
	;
	goto L470
L470:
	;
	goto L467
L471:
	;
	v1841 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1827)), 0, 2))) = uint16(v1841)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1827)), 8, 4))) = v1841
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1827)), 4, 1))) = uint8(v1841)
	goto L470
L472:
	;
	v1833 = v1829 << (uint(int32(2)) % 32)
	if v1833 == int32(0) {
		goto L471
	} else {
		goto L473
	}
L473:
	;
	base.MemoryFill(m, v15+int32(10280), int32(0), v1833)
	goto L471
L474:
	;
	v1848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v1975 = v1848
	goto L11
L475:
	;
	v1957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v1957) < base.Ui32(v1956) {
		goto L505
	} else {
		goto L506
	}
L476:
	;
	v1913 = base.I32_rotl(v1909, int32(25)) - int32(1)
	if base.Ui32(int32(8)) <= base.Ui32(v1913) {
		goto L496
	} else {
		goto L497
	}
L477:
	;
	v1909 = int32(0)
	goto L476
L478:
	;
	goto L479
L479:
	;
	v1855 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v1855 == int32(0) {
		goto L481
	} else {
		goto L482
	}
L480:
	;
	v1909 = (v1899 + int32(7)) >> (uint(int32(3)) % 32)
	goto L476
L481:
	;
	v1899 = v1849
	goto L480
L482:
	;
	goto L483
L483:
	;
	v1867 = v1855<<(uint(int32(2))%32) + l0 + int32(4)
	v1869 = v1855 << (uint(int32(5)) % 32)
	v1870 = v1855 + int32(1)
	goto L485
L484:
	;
	if base.Ui32(v1871) <= base.Ui32(int32(65535)) {
		goto L489
	} else {
		goto L490
	}
L485:
	;
	v1871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1867)), 0, 4)))
	if v1871 != 0 {
		goto L484
	} else {
		goto L487
	}
L486:
	;
	v1899 = int32(0)
	goto L480
L487:
	;
	v1877 = v1870 - int32(1)
	if int32(2) <= v1877 {
		v1867 = v1867 - int32(4)
		v1869 = v1869 - int32(32)
		v1870 = v1877
		goto L485
	} else {
		goto L488
	}
L488:
	;
	goto L486
L489:
	;
	v1899 = v1869 - base.I32_clz(v1871)
	goto L480
L490:
	;
	goto L491
L491:
	;
	if v1871 < int32(0) {
		v1899 = v1869
		goto L480
	} else {
		goto L492
	}
L492:
	;
	v1888 = v1871
	v1889 = v1869
	goto L493
L493:
	;
	v1891 = int32(1)
	v1892 = v1889 - v1891
	v1894 = v1888 << (uint(v1891) % 32)
	if int32(0) <= v1894 {
		v1888 = v1894
		v1889 = v1892
		goto L493
	} else {
		goto L495
	}
L494:
	;
	v1899 = v1892
	goto L480
L495:
	;
	goto L494
L496:
	;
	v1919 = v1909 << (uint(int32(3)) % 32)
	if v1919 != 0 {
		goto L499
	} else {
		goto L500
	}
L497:
	;
	goto L498
L498:
	;
	v1953 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1913+int32(15956468))), 0, 1))))
	v1956 = v1953
	goto L475
L499:
	;
	v1920 = base.F64_convert_i32_u(v1919)
	v1922 = F_pow(m, v1920, float64(0.3333333333333333))
	mBase = m.M
	v1925 = F_log(m, v1920)
	mBase = m.M
	v1927 = F_pow(m, v1925, float64(0.6666666666666666))
	mBase = m.M
	v1940 = int32(base.Ui32(base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(base.F64_mul(v1922, float64(2.4)), v1927), float64(-5))))>>(uint(int32(2))%32))&int32(536870911) + int32(1)
	goto L501
L500:
	;
	v1940 = int32(1)
	goto L501
L501:
	;
	if base.Ui32(v1940) <= base.Ui32(v1909) {
		goto L502
	} else {
		goto L503
	}
L502:
	;
	v1942 = int32(-1)
	goto L504
L503:
	;
	v1942 = int32(0)
	goto L504
L504:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v1942
	v1944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v1946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v1956 = v1944&v1940 | v1909&(v1946^int32(-1))
	goto L475
L505:
	;
	v2027 = int32(-234)
	goto L1
L506:
	;
	goto L507
L507:
	;
	v1960 = F_wc_RNG_GenerateBlock(m, l1, l2, v1956)
	mBase = m.M
	v1961 = m.ExcPending
	if v1961 != 0 {
		goto L86
	} else {
		goto L508
	}
L508:
	;
	if v1960 != 0 {
		v2027 = v1960
		goto L1
	} else {
		goto L509
	}
L509:
	;
	v1962 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v1964 = v1962 | int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v1964)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v1956
	v1975 = v1956
	goto L11
L510:
	;
	v2027 = v2016
	goto L1
L511:
	;
	m.G0 = v1982 + int32(4128)
	goto L510
L512:
	;
	v2016 = int32(-234)
	goto L511
L513:
	;
	goto L514
L514:
	;
	v1990 = int32(0)
	v1994 = F_sp_init_multi(m, v1982+int32(2064), v1982, v1990, v1990, v1990, v1990)
	mBase = m.M
	if v1994 != 0 {
		goto L515
	} else {
		goto L516
	}
L515:
	;
	v2016 = int32(-110)
	goto L511
L516:
	;
	goto L517
L517:
	;
	v1999 = F_sp_read_unsigned_bin(m, v1982+int32(2064), l2, v1975)
	mBase = m.M
	if v1999 != 0 {
		v2011 = int32(-111)
		goto L518
	} else {
		goto L519
	}
L518:
	;
	F_sp_clear(m, v1982)
	mBase = m.M
	F_sp_forcezero(m, v1982+int32(2064))
	mBase = m.M
	v2016 = v2011
	goto L511
L519:
	;
	v2005 = F_sp_exptmod(m, l0+int32(2060), v1982+int32(2064), l0, v1982)
	mBase = m.M
	if v2005 != 0 {
		v2011 = int32(-112)
		goto L518
	} else {
		goto L520
	}
L520:
	;
	v2007 = F_sp_to_unsigned_bin(m, v1982, l4)
	mBase = m.M
	if v2007 != 0 {
		v2011 = int32(-113)
		goto L518
	} else {
		goto L521
	}
L521:
	;
	v2008 = F_sp_unsigned_bin_size(m, v1982)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v2008
	v2011 = int32(0)
	goto L518
}
func F_wc_DhGetNamedKeyMinSize(m *base.Module, l0 int32) int32 {
	var v6 int32
	_ = v6
	if l0 == int32(256) {
		v6 = int32(29)
	} else {
		v6 = int32(0)
	}
	return v6
}
func F_wc_DhSetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v6 = int32(0)
	v10 = F__DhSetKey(m, l0, l1, l2, l3, l4, v6, v6, int32(1), v6)
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_wc_EccPrivateKeyToDer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	v5 = m.G0
	v6 = int32(16)
	v7 = v5 - v6
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	v14 = F_wc_BuildEccKeyDer(m, l0, l1, v7+int32(12), int32(0), int32(1))
	mBase = m.M
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	m.G0 = v7 + v6
	if v14 == int32(-202) {
		v21 = v15
	} else {
		v21 = v14
	}
	return v21
}
func F_wc_EccPublicKeyToDer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v6 int32
	_ = v6
	v6 = F_SetEccPublicKey(m, l1, l0, l2, l3, l4)
	return v6
}
func F_wc_Ed25519KeyToDer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v72 int32
	_ = v72
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v76 int32
	_ = v76
	var v78, v78__h uint64
	_, _ = v78, v78__h
	var v82, v82__h uint64
	_, _ = v82, v82__h
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	v7 = m.G0
	v9 = v7 - int32(256)
	m.G0 = v9
	if l0 == int32(0) {
		v92 = int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
		if l1 != 0 {
			if l2 == int32(0) {
				v92 = int32(-132)
			} else {
				v20 = v9 + int32(16)
				v21 = int32(0)
				base.MemoryFill(m, v20, v21, int32(240))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = int32(3)
				v26 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 1))) = uint8(v26)
				v28 = int32(32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 248, 4))) = v28
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 233, 1))) = uint8(v26)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 213, 1))) = uint8(v26)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 193, 1))) = uint8(v26)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 173, 1))) = uint8(v26)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 153, 1))) = uint8(v26)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v28
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = int32(15940133)
				v47 = int32(12)
				v50 = F_SizeASN_Items(m, int32(15942240), v20, v47, v9+v47)
				mBase = m.M
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				if base.Ui32(l2) < base.Ui32(v53) {
					v55 = int32(-173)
				} else {
					v55 = v21
				}
				if v50 != 0 {
					v56 = v50
				} else {
					v56 = v55
				}
				if l1 != 0 {
					v57 = v56
				} else {
					v57 = v50
				}
				if l1 == int32(0) {
				} else {
					if v57 != 0 {
					} else {
						v61 = int32(16)
						v64 = F_SetASN_Items(m, int32(15942240), v9+v61, int32(12), l1)
						mBase = m.M
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4)))
						v67 = l0 + int32(32)
						v72 = int32(0)
						v69, v69__h, v73, v73__h = base.Simd_p_fx51(m, v67, v61, v65, v72)
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 244, 4)))
						v78, v78__h, v82, v82__h = base.Simd_p_fx51(m, l0, v61, v76, v72)
					}
				}
				if v57 != 0 {
					v87 = v57
				} else {
					v87 = v53
				}
				v92 = v87
			}
		} else {
			v20 = v9 + int32(16)
			v21 = int32(0)
			base.MemoryFill(m, v20, v21, int32(240))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = int32(3)
			v26 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 1))) = uint8(v26)
			v28 = int32(32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 248, 4))) = v28
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 233, 1))) = uint8(v26)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 213, 1))) = uint8(v26)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 193, 1))) = uint8(v26)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 173, 1))) = uint8(v26)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 153, 1))) = uint8(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = int32(15940133)
			v47 = int32(12)
			v50 = F_SizeASN_Items(m, int32(15942240), v20, v47, v9+v47)
			mBase = m.M
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			if base.Ui32(l2) < base.Ui32(v53) {
				v55 = int32(-173)
			} else {
				v55 = v21
			}
			if v50 != 0 {
				v56 = v50
			} else {
				v56 = v55
			}
			if l1 != 0 {
				v57 = v56
			} else {
				v57 = v50
			}
			if l1 == int32(0) {
			} else {
				if v57 != 0 {
				} else {
					v61 = int32(16)
					v64 = F_SetASN_Items(m, int32(15942240), v9+v61, int32(12), l1)
					mBase = m.M
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4)))
					v67 = l0 + int32(32)
					v72 = int32(0)
					v69, v69__h, v73, v73__h = base.Simd_p_fx51(m, v67, v61, v65, v72)
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 244, 4)))
					v78, v78__h, v82, v82__h = base.Simd_p_fx51(m, l0, v61, v76, v72)
				}
			}
			if v57 != 0 {
				v87 = v57
			} else {
				v87 = v53
			}
			v92 = v87
		}
	}
	m.G0 = v9 + int32(256)
	return v92
}
func F_wc_EncodeRsaPssAlgoId(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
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
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int64
	_ = v282
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v359 int32
	_ = v359
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v452 int32
	_ = v452
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v531 int32
	_ = v531
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v574 int64
	_ = v574
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v618 int32
	_ = v618
	var v622 int32
	_ = v622
	var v630 int32
	_ = v630
	v2 = l1
	v5 = int32(0)
	v14, v14__h = 0x0, 0x0
	v18 = m.G0
	v20 = v18 - int32(208)
	m.G0 = v20
	if base.Ui32(int32(255)) < base.Ui32(v2) {
		v630 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v20 + int32(208)
	return v630
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 200, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 192, 8))) = int64(0)
	v28, v28__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v20, int32(176), v28, v28__h)
	base.Simd_p_v128_store(m, v20, int32(160), v14, v14__h)
	base.Simd_p_v128_store(m, v20, int32(144), v14, v14__h)
	switch l0 - int32(2092137208) {
	case 0:
		goto L8
	case 1:
		goto L5
	case 2, 5:
		v630 = v5
		goto L1
	case 3:
		goto L9
	case 4:
		goto L6
	case 6:
		goto L10
	case 7:
		goto L7
	default:
		goto L11
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 176, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 172, 4))) = v54
	v64 = F_SizeASN_Items(m, int32(15942384), v20+int32(144), int32(3), v20+int32(140))
	mBase = m.M
	if l2 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L4:
	;
	v54 = v52
	v55 = int32(9)
	goto L3
L5:
	;
	v52 = int32(15939994)
	goto L4
L6:
	;
	v52 = int32(15939985)
	goto L4
L7:
	;
	v52 = int32(15939976)
	goto L4
L8:
	;
	v52 = int32(15939967)
	goto L4
L9:
	;
	v52 = int32(15939958)
	goto L4
L10:
	;
	v52 = int32(15939949)
	goto L4
L11:
	;
	if l0 == int32(55217117) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v54 = int32(15939936)
	v55 = int32(8)
	goto L3
L13:
	;
	goto L14
L14:
	;
	if l0 != int32(2097410353) {
		v630 = v5
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v54 = int32(15939944)
	v55 = int32(5)
	goto L3
L16:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 140, 4)))
	if v72 == int32(0) {
		v630 = v5
		goto L1
	} else {
		goto L21
	}
L17:
	;
	if v64 != 0 {
		v630 = v5
		goto L1
	} else {
		goto L20
	}
L18:
	;
	if v64 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v71 = F_SetASN_Items(m, int32(15942384), v20+int32(144), int32(3), v20)
	mBase = m.M
	goto L16
L20:
	;
	goto L16
L21:
	;
	v75 = int32(2)
	if base.Ui32(v72) < base.Ui32(int32(128)) {
		v93 = v75
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v116 = int32(2)
	v118 = v113 + v114
	if base.Ui32(v118) < base.Ui32(int32(128)) {
		v132 = v116
		goto L44
	} else {
		goto L45
	}
L23:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v100) {
		goto L34
	} else {
		goto L35
	}
L24:
	;
	v95 = v72 + int32(11)
	if base.Ui32(int32(128)) <= base.Ui32(v95) {
		v99 = v93
		v100 = v95
		goto L23
	} else {
		goto L33
	}
L25:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v72) {
		v93 = int32(6)
		goto L24
	} else {
		goto L26
	}
L26:
	;
	if base.Ui32(v72) < base.Ui32(int32(256)) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v87 = int32(3)
	goto L29
L28:
	;
	v87 = int32(4)
	goto L29
L29:
	;
	if base.Ui32(int32(65536)) <= base.Ui32(v72) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v90 = int32(5)
	goto L32
L31:
	;
	v90 = v87
	goto L32
L32:
	;
	v99 = v90
	v100 = v72 + int32(11)
	goto L23
L33:
	;
	v112 = v93
	v113 = v75
	v114 = v95
	v115 = int32(1)
	goto L22
L34:
	;
	v112 = v99
	v113 = int32(6)
	v114 = v100
	v115 = v5
	goto L22
L35:
	;
	goto L36
L36:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v100) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v112 = v99
	v113 = int32(5)
	v114 = v100
	v115 = v5
	goto L22
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(v100) < base.Ui32(int32(256)) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v111 = int32(3)
	goto L42
L41:
	;
	v111 = int32(4)
	goto L42
L42:
	;
	v112 = v99
	v113 = v111
	v114 = v100
	v115 = v5
	goto L22
L43:
	;
	v158 = v142 + v156
	v160 = v158 + int32(11)
	if base.Ui32(v160) < base.Ui32(int32(128)) {
		v174 = int32(13)
		goto L64
	} else {
		goto L65
	}
L44:
	;
	v135 = base.I32_extend8_s(v2)
	if v135 < int32(0) {
		goto L51
	} else {
		goto L52
	}
L45:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v118) {
		v132 = int32(6)
		goto L44
	} else {
		goto L46
	}
L46:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v118) {
		v132 = int32(5)
		goto L44
	} else {
		goto L47
	}
L47:
	;
	if base.Ui32(v118) < base.Ui32(int32(256)) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v131 = int32(3)
	goto L50
L49:
	;
	v131 = int32(4)
	goto L50
L50:
	;
	v132 = v131
	goto L44
L51:
	;
	v138 = int32(11)
	goto L53
L52:
	;
	v138 = int32(10)
	goto L53
L53:
	;
	v142 = v132 + (v138 + v72 + v112 + v118)
	if base.Ui32(v142) < base.Ui32(int32(128)) {
		v156 = v116
		goto L43
	} else {
		goto L54
	}
L54:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v142) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v156 = int32(6)
	goto L43
L56:
	;
	goto L57
L57:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v142) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v156 = int32(5)
	goto L43
L59:
	;
	goto L60
L60:
	;
	if base.Ui32(v142) < base.Ui32(int32(256)) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v155 = int32(3)
	goto L63
L62:
	;
	v155 = int32(4)
	goto L63
L63:
	;
	v156 = v155
	goto L43
L64:
	;
	v175 = v174 + v158
	if l2 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L65:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v160) {
		v174 = int32(17)
		goto L64
	} else {
		goto L66
	}
L66:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v160) {
		v174 = int32(16)
		goto L64
	} else {
		goto L67
	}
L67:
	;
	if base.Ui32(v160) < base.Ui32(int32(256)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v173 = int32(14)
	goto L70
L69:
	;
	v173 = int32(15)
	goto L70
L70:
	;
	v174 = v173
	goto L64
L71:
	;
	v630 = v175
	goto L1
L72:
	;
	goto L73
L73:
	;
	v178 = int32(0)
	if base.Ui32(int32(128)) < base.Ui32(v72) {
		v630 = v178
		goto L1
	} else {
		goto L74
	}
L74:
	;
	if base.Ui32(l3) < base.Ui32(v175) {
		v630 = v178
		goto L1
	} else {
		goto L75
	}
L75:
	;
	v182 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v182)
	if base.Ui32(v142) < base.Ui32(int32(128)) {
		v198 = int32(2)
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v273 = int32(1)
	v274 = l2 + v260
	v277 = int32(2310)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v273)), 0, 2))) = uint16(v277)
	v281 = int32(15940057)
	v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15940057, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+int32(3))), 0, 8))) = v282
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15940057, 8, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+int32(11))), 0, 1))) = uint8(v286)
	v290 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+int32(12))), 0, 1))) = uint8(v290)
	if base.Ui32(v142) <= base.Ui32(int32(127)) {
		goto L97
	} else {
		goto L98
	}
L77:
	;
	v201 = v198 + v142 + int32(11)
	if base.Ui32(v201) <= base.Ui32(int32(127)) {
		goto L84
	} else {
		goto L85
	}
L78:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v142) {
		v198 = int32(6)
		goto L77
	} else {
		goto L79
	}
L79:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v142) {
		v198 = int32(5)
		goto L77
	} else {
		goto L80
	}
L80:
	;
	if base.Ui32(v142) < base.Ui32(int32(256)) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v197 = int32(3)
	goto L83
L82:
	;
	v197 = int32(4)
	goto L83
L83:
	;
	v198 = v197
	goto L77
L84:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v201)
	v260 = int32(1)
	goto L76
L85:
	;
	goto L86
L86:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v201) {
		v217 = int32(4)
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v219 = v217 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v219)
	v222 = v217
	v226 = int32(1)
	goto L93
L88:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v201) {
		v217 = int32(3)
		goto L87
	} else {
		goto L89
	}
L89:
	;
	if base.Ui32(v201) < base.Ui32(int32(256)) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v216 = int32(1)
	goto L92
L91:
	;
	v216 = int32(2)
	goto L92
L92:
	;
	v217 = v216
	goto L87
L93:
	;
	v240 = int32(1)
	v242 = int32(255)
	v248 = int32(base.Ui32(v201) >> (uint(v222&v242<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v226+v240)), 0, 1))) = uint8(v248)
	v251 = v226 + v240
	v253 = v222 - v240
	if v253&v242 != 0 {
		v222 = v253
		v226 = v251
		goto L93
	} else {
		goto L95
	}
L94:
	;
	v260 = v251
	goto L76
L95:
	;
	goto L94
L96:
	;
	v368 = v260 + v359 + int32(13)
	v369 = l2 + v368
	v370 = int32(160)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))) = uint8(v370)
	if base.Ui32(v72) <= base.Ui32(int32(127)) {
		goto L110
	} else {
		goto L111
	}
L97:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+int32(13))), 0, 1))) = uint8(v142)
	v359 = v273
	goto L96
L98:
	;
	goto L99
L99:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v142) {
		v310 = int32(4)
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v312 = v310 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+int32(13))), 0, 1))) = uint8(v312)
	v315 = v310
	v318 = int32(14)
	goto L106
L101:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v142) {
		v310 = int32(3)
		goto L100
	} else {
		goto L102
	}
L102:
	;
	if base.Ui32(v142) < base.Ui32(int32(256)) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v309 = int32(1)
	goto L105
L104:
	;
	v309 = int32(2)
	goto L105
L105:
	;
	v310 = v309
	goto L100
L106:
	;
	v333 = int32(255)
	v339 = int32(base.Ui32(v142) >> (uint(v315&v333<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318+v274)), 0, 1))) = uint8(v339)
	v341 = int32(1)
	v342 = v318 + v341
	v344 = v315 - v341
	if v344&v333 != 0 {
		v315 = v344
		v318 = v342
		goto L106
	} else {
		goto L108
	}
L107:
	;
	v359 = v342 - int32(13)
	goto L96
L108:
	;
	goto L107
L109:
	;
	v383 = v380 + v368 + int32(1)
	v384 = int32(0)
	v385 = base.B2i32(v72 == v384)
	if v385 == v384 {
		goto L113
	} else {
		goto L114
	}
L110:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 1, 1))) = uint8(v72)
	v380 = int32(1)
	goto L109
L111:
	;
	goto L112
L112:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 2, 1))) = uint8(v72)
	v377 = int32(129)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 1, 1))) = uint8(v377)
	v380 = int32(2)
	goto L109
L113:
	;
	base.MemoryCopy(m, v383+l2, v20, v72)
	goto L115
L114:
	;
	goto L115
L115:
	;
	v390 = v383 + v72
	v391 = v390 + l2
	v392 = int32(161)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))) = uint8(v392)
	if v115 != 0 {
		v406 = int32(2)
		goto L117
	} else {
		goto L118
	}
L116:
	;
	v483 = int32(1)
	v486 = v466 + v390 + v483
	v487 = l2 + v486
	v488 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 1))) = uint8(v488)
	if v115 != 0 {
		goto L137
	} else {
		goto L138
	}
L117:
	;
	v407 = v406 + v114
	if base.Ui32(v407) <= base.Ui32(int32(127)) {
		goto L124
	} else {
		goto L125
	}
L118:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v114) {
		v406 = int32(6)
		goto L117
	} else {
		goto L119
	}
L119:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v114) {
		v406 = int32(5)
		goto L117
	} else {
		goto L120
	}
L120:
	;
	if base.Ui32(v114) < base.Ui32(int32(256)) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v405 = int32(3)
	goto L123
L122:
	;
	v405 = int32(4)
	goto L123
L123:
	;
	v406 = v405
	goto L117
L124:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 1, 1))) = uint8(v407)
	v466 = int32(1)
	goto L116
L125:
	;
	goto L126
L126:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v407) {
		v423 = int32(4)
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v425 = v423 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 1, 1))) = uint8(v425)
	v432 = int32(1)
	v435 = v423
	goto L133
L128:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v407) {
		v423 = int32(3)
		goto L127
	} else {
		goto L129
	}
L129:
	;
	if base.Ui32(v407) < base.Ui32(int32(256)) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v422 = int32(1)
	goto L132
L131:
	;
	v422 = int32(2)
	goto L132
L132:
	;
	v423 = v422
	goto L127
L133:
	;
	v452 = int32(255)
	v458 = int32(base.Ui32(v407) >> (uint(v435&v452<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432+(l2+(v260+v72+v359+v380))+int32(15))), 0, 1))) = uint8(v458)
	v460 = int32(1)
	v461 = v432 + v460
	v463 = v435 - v460
	if v463&v452 != 0 {
		v432 = v461
		v435 = v463
		goto L133
	} else {
		goto L135
	}
L134:
	;
	v466 = v461
	goto L116
L135:
	;
	goto L134
L136:
	;
	v564 = v548 + v486
	v565 = v564 + l2
	v568 = int32(2310)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565+int32(1))), 0, 2))) = uint16(v568)
	v570 = int32(3)
	v573 = int32(15940486)
	v574 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15940486, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565+v570)), 0, 8))) = v574
	v578 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15940486, 8, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565+int32(11))), 0, 1))) = uint8(v578)
	v581 = v564 + int32(12)
	if v385 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L137:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 1, 1))) = uint8(v114)
	v548 = v483
	goto L136
L138:
	;
	goto L139
L139:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v114) {
		v502 = int32(4)
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v504 = v502 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 1, 1))) = uint8(v504)
	v514 = v483
	v516 = v502
	goto L146
L141:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v114) {
		v502 = int32(3)
		goto L140
	} else {
		goto L142
	}
L142:
	;
	if base.Ui32(v114) < base.Ui32(int32(256)) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v501 = int32(1)
	goto L145
L144:
	;
	v501 = int32(2)
	goto L145
L145:
	;
	v502 = v501
	goto L140
L146:
	;
	v531 = int32(255)
	v537 = int32(base.Ui32(v114) >> (uint(v516&v531<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514+(l2+(v260+v72+v466+v359+v380))+int32(16))), 0, 1))) = uint8(v537)
	v539 = int32(1)
	v540 = v514 + v539
	v542 = v516 - v539
	if v542&v531 != 0 {
		v514 = v540
		v516 = v542
		goto L146
	} else {
		goto L148
	}
L147:
	;
	v548 = v540
	goto L136
L148:
	;
	goto L147
L149:
	;
	base.MemoryCopy(m, v581+l2, v20, v72)
	goto L151
L150:
	;
	goto L151
L151:
	;
	v587 = int32(base.Ui32(v2)>>(uint(int32(7))%32)) + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))) = uint8(v587)
	v589 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v589)
	v591 = v581 + v72
	if int32(0) <= v135 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v601 = v570
	v602 = v20 | int32(2)
	goto L154
L153:
	;
	v596 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))) = uint8(v596)
	v601 = int32(4)
	v602 = v20 | int32(3)
	goto L154
L154:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 1))) = uint8(v2)
	v604 = v591 + l2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 1, 1))) = uint8(v601)
	v606 = int32(162)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 1))) = uint8(v606)
	v609 = v591 + int32(2)
	if v601 != 0 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	base.MemoryCopy(m, v609+l2, v20, v601)
	goto L157
L156:
	;
	goto L157
L157:
	;
	v612 = v609 + v601
	v613 = l2 + v612
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4))) = int32(16909219)
	v618 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613+int32(4))), 0, 1))) = uint8(v618)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))) = uint8(v618)
	v622 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))) = uint16(v622)
	v630 = v612 + int32(5)
	goto L1
}
func F_wc_FreeRsaKey(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v327 int32
	_ = v327
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v499 int32
	_ = v499
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v525 int32
	_ = v525
	var v529 int32
	_ = v529
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v585 int32
	_ = v585
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v611 int32
	_ = v611
	var v615 int32
	_ = v615
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v639 int32
	_ = v639
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v659 int32
	_ = v659
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16484, 4)))
		if v10 == int32(0) {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16496, 4)))
			if v13 == int32(0) {
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16488, 4)))
				if v16&int32(-2) != int32(2) {
				} else {
					v21 = base.AtomicFence(m)
					if v10&int32(3) == int32(0) {
						v68 = v10
						v69 = v13
						if base.Ui32(int32(4)) <= base.Ui32(v69) {
							v75 = v69 & int32(-4)
							if v75 != 0 {
								base.MemoryFill(m, v68, int32(0), v75)
							} else {
							}
							v81 = v68 + v75
							v82 = v69 & int32(3)
						} else {
							v81 = v68
							v82 = v69
						}
						if v82 == int32(0) {
						} else {
							if v82 == int32(0) {
							} else {
								base.MemoryFill(m, v81, int32(0), v82)
							}
						}
						v90 = base.AtomicFence(m)
					} else {
						v26 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))) = uint8(v26)
						v28 = int32(1)
						v29 = v13 - v28
						v31 = v10 + v28
						if v31&int32(3) == v26 {
							v68 = v31
							v69 = v29
							if base.Ui32(int32(4)) <= base.Ui32(v69) {
								v75 = v69 & int32(-4)
								if v75 != 0 {
									base.MemoryFill(m, v68, int32(0), v75)
								} else {
								}
								v81 = v68 + v75
								v82 = v69 & int32(3)
							} else {
								v81 = v68
								v82 = v69
							}
							if v82 == int32(0) {
							} else {
								if v82 == int32(0) {
								} else {
									base.MemoryFill(m, v81, int32(0), v82)
								}
							}
							v90 = base.AtomicFence(m)
						} else {
							if v29 == int32(0) {
							} else {
								v38 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1, 1))) = uint8(v38)
								v40 = int32(2)
								v41 = v13 - v40
								v43 = v10 + v40
								if v43&int32(3) == v38 {
									v68 = v43
									v69 = v41
									if base.Ui32(int32(4)) <= base.Ui32(v69) {
										v75 = v69 & int32(-4)
										if v75 != 0 {
											base.MemoryFill(m, v68, int32(0), v75)
										} else {
										}
										v81 = v68 + v75
										v82 = v69 & int32(3)
									} else {
										v81 = v68
										v82 = v69
									}
									if v82 == int32(0) {
									} else {
										if v82 == int32(0) {
										} else {
											base.MemoryFill(m, v81, int32(0), v82)
										}
									}
									v90 = base.AtomicFence(m)
								} else {
									if v41 == int32(0) {
									} else {
										v50 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 1))) = uint8(v50)
										v52 = int32(3)
										v53 = v13 - v52
										v55 = v10 + v52
										if v55&v52 == v50 {
											v68 = v55
											v69 = v53
											if base.Ui32(int32(4)) <= base.Ui32(v69) {
												v75 = v69 & int32(-4)
												if v75 != 0 {
													base.MemoryFill(m, v68, int32(0), v75)
												} else {
												}
												v81 = v68 + v75
												v82 = v69 & int32(3)
											} else {
												v81 = v68
												v82 = v69
											}
											if v82 == int32(0) {
											} else {
												if v82 == int32(0) {
												} else {
													base.MemoryFill(m, v81, int32(0), v82)
												}
											}
											v90 = base.AtomicFence(m)
										} else {
											if v53 == int32(0) {
											} else {
												v62 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 3, 1))) = uint8(v62)
												v64 = int32(4)
												v68 = v10 + v64
												v69 = v13 - v64
												if base.Ui32(int32(4)) <= base.Ui32(v69) {
													v75 = v69 & int32(-4)
													if v75 != 0 {
														base.MemoryFill(m, v68, int32(0), v75)
													} else {
													}
													v81 = v68 + v75
													v82 = v69 & int32(3)
												} else {
													v81 = v68
													v82 = v69
												}
												if v82 == int32(0) {
												} else {
													if v82 == int32(0) {
													} else {
														base.MemoryFill(m, v81, int32(0), v82)
													}
												}
												v90 = base.AtomicFence(m)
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
		v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16504, 1))))
		if v95 != 0 {
			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16484, 4)))
			if v96 != 0 {
				F_wolfSSL_Free(m, v96)
				mBase = m.M
				v100 = m.ExcPending
				if v100 != 0 {
					return int32(0)
				} else {
					v101 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16504, 1))) = uint8(v101)
					v104 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16496, 4))) = v104
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16484, 4))) = v104
					v109 = l0 + int32(14420)
					if v109 != 0 {
						v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2, 2))))
						v115 = v113 << (uint(int32(2)) % 32)
						v116 = base.AtomicFence(m)
						v118 = l0 + int32(14428)
						if v118&int32(3) == int32(0) {
							v161 = v115
							v162 = v118
							if base.Ui32(int32(4)) <= base.Ui32(v161) {
								v166 = v161 & int32(-4)
								if v166 != 0 {
									base.MemoryFill(m, v162, int32(0), v166)
								} else {
								}
								v172 = v161 & int32(3)
								v173 = v162 + v166
							} else {
								v172 = v161
								v173 = v162
							}
							if v172 == int32(0) {
							} else {
								if v172 == int32(0) {
								} else {
									base.MemoryFill(m, v173, int32(0), v172)
								}
							}
							v181 = base.AtomicFence(m)
						} else {
							if v113 == int32(0) {
							} else {
								v125 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 1))) = uint8(v125)
								v128 = l0 + int32(14429)
								if v128&int32(3) == v125 {
									v161 = v115 - int32(1)
									v162 = v128
								} else {
									v135 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 9, 1))) = uint8(v135)
									v138 = l0 + int32(14430)
									if v138&int32(3) == v135 {
										v161 = v115 - int32(2)
										v162 = v138
									} else {
										v145 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 10, 1))) = uint8(v145)
										v148 = l0 + int32(14431)
										if v148&int32(3) == v145 {
											v161 = v115 - int32(3)
											v162 = v148
										} else {
											v155 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 11, 1))) = uint8(v155)
											v161 = v115 - int32(4)
											v162 = l0 + int32(14432)
										}
									}
								}
								if base.Ui32(int32(4)) <= base.Ui32(v161) {
									v166 = v161 & int32(-4)
									if v166 != 0 {
										base.MemoryFill(m, v162, int32(0), v166)
									} else {
									}
									v172 = v161 & int32(3)
									v173 = v162 + v166
								} else {
									v172 = v161
									v173 = v162
								}
								if v172 == int32(0) {
								} else {
									if v172 == int32(0) {
									} else {
										base.MemoryFill(m, v173, int32(0), v172)
									}
								}
								v181 = base.AtomicFence(m)
							}
						}
						v185 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))) = uint16(v185)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4))) = v185
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))) = uint8(v185)
					} else {
					}
					v195 = l0 + int32(12360)
					if v195 != 0 {
						v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 2, 2))))
						v201 = v199 << (uint(int32(2)) % 32)
						v202 = base.AtomicFence(m)
						v204 = l0 + int32(12368)
						if v204&int32(3) == int32(0) {
							v247 = v201
							v248 = v204
							if base.Ui32(int32(4)) <= base.Ui32(v247) {
								v252 = v247 & int32(-4)
								if v252 != 0 {
									base.MemoryFill(m, v248, int32(0), v252)
								} else {
								}
								v258 = v247 & int32(3)
								v259 = v248 + v252
							} else {
								v258 = v247
								v259 = v248
							}
							if v258 == int32(0) {
							} else {
								if v258 == int32(0) {
								} else {
									base.MemoryFill(m, v259, int32(0), v258)
								}
							}
							v267 = base.AtomicFence(m)
						} else {
							if v199 == int32(0) {
							} else {
								v211 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 1))) = uint8(v211)
								v214 = l0 + int32(12369)
								if v214&int32(3) == v211 {
									v247 = v201 - int32(1)
									v248 = v214
								} else {
									v221 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 9, 1))) = uint8(v221)
									v224 = l0 + int32(12370)
									if v224&int32(3) == v221 {
										v247 = v201 - int32(2)
										v248 = v224
									} else {
										v231 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 10, 1))) = uint8(v231)
										v234 = l0 + int32(12371)
										if v234&int32(3) == v231 {
											v247 = v201 - int32(3)
											v248 = v234
										} else {
											v241 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 11, 1))) = uint8(v241)
											v247 = v201 - int32(4)
											v248 = l0 + int32(12372)
										}
									}
								}
								if base.Ui32(int32(4)) <= base.Ui32(v247) {
									v252 = v247 & int32(-4)
									if v252 != 0 {
										base.MemoryFill(m, v248, int32(0), v252)
									} else {
									}
									v258 = v247 & int32(3)
									v259 = v248 + v252
								} else {
									v258 = v247
									v259 = v248
								}
								if v258 == int32(0) {
								} else {
									if v258 == int32(0) {
									} else {
										base.MemoryFill(m, v259, int32(0), v258)
									}
								}
								v267 = base.AtomicFence(m)
							}
						}
						v271 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 2))) = uint16(v271)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4))) = v271
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 1))) = uint8(v271)
					} else {
					}
					v281 = l0 + int32(10300)
					if v281 != 0 {
						v285 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 2, 2))))
						v287 = v285 << (uint(int32(2)) % 32)
						v288 = base.AtomicFence(m)
						v290 = l0 + int32(10308)
						if v290&int32(3) == int32(0) {
							v333 = v287
							v334 = v290
							if base.Ui32(int32(4)) <= base.Ui32(v333) {
								v338 = v333 & int32(-4)
								if v338 != 0 {
									base.MemoryFill(m, v334, int32(0), v338)
								} else {
								}
								v344 = v333 & int32(3)
								v345 = v334 + v338
							} else {
								v344 = v333
								v345 = v334
							}
							if v344 == int32(0) {
							} else {
								if v344 == int32(0) {
								} else {
									base.MemoryFill(m, v345, int32(0), v344)
								}
							}
							v353 = base.AtomicFence(m)
						} else {
							if v285 == int32(0) {
							} else {
								v297 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 1))) = uint8(v297)
								v300 = l0 + int32(10309)
								if v300&int32(3) == v297 {
									v333 = v287 - int32(1)
									v334 = v300
								} else {
									v307 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 9, 1))) = uint8(v307)
									v310 = l0 + int32(10310)
									if v310&int32(3) == v307 {
										v333 = v287 - int32(2)
										v334 = v310
									} else {
										v317 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 10, 1))) = uint8(v317)
										v320 = l0 + int32(10311)
										if v320&int32(3) == v317 {
											v333 = v287 - int32(3)
											v334 = v320
										} else {
											v327 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 11, 1))) = uint8(v327)
											v333 = v287 - int32(4)
											v334 = l0 + int32(10312)
										}
									}
								}
								if base.Ui32(int32(4)) <= base.Ui32(v333) {
									v338 = v333 & int32(-4)
									if v338 != 0 {
										base.MemoryFill(m, v334, int32(0), v338)
									} else {
									}
									v344 = v333 & int32(3)
									v345 = v334 + v338
								} else {
									v344 = v333
									v345 = v334
								}
								if v344 == int32(0) {
								} else {
									if v344 == int32(0) {
									} else {
										base.MemoryFill(m, v345, int32(0), v344)
									}
								}
								v353 = base.AtomicFence(m)
							}
						}
						v357 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 2))) = uint16(v357)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 4))) = v357
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 4, 1))) = uint8(v357)
					} else {
					}
					v367 = l0 + int32(8240)
					if v367 != 0 {
						v371 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 2, 2))))
						v373 = v371 << (uint(int32(2)) % 32)
						v374 = base.AtomicFence(m)
						v376 = l0 + int32(8248)
						if v376&int32(3) == int32(0) {
							v419 = v373
							v420 = v376
							if base.Ui32(int32(4)) <= base.Ui32(v419) {
								v424 = v419 & int32(-4)
								if v424 != 0 {
									base.MemoryFill(m, v420, int32(0), v424)
								} else {
								}
								v430 = v419 & int32(3)
								v431 = v420 + v424
							} else {
								v430 = v419
								v431 = v420
							}
							if v430 == int32(0) {
							} else {
								if v430 == int32(0) {
								} else {
									base.MemoryFill(m, v431, int32(0), v430)
								}
							}
							v439 = base.AtomicFence(m)
						} else {
							if v371 == int32(0) {
							} else {
								v383 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 1))) = uint8(v383)
								v386 = l0 + int32(8249)
								if v386&int32(3) == v383 {
									v419 = v373 - int32(1)
									v420 = v386
								} else {
									v393 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 9, 1))) = uint8(v393)
									v396 = l0 + int32(8250)
									if v396&int32(3) == v393 {
										v419 = v373 - int32(2)
										v420 = v396
									} else {
										v403 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 10, 1))) = uint8(v403)
										v406 = l0 + int32(8251)
										if v406&int32(3) == v403 {
											v419 = v373 - int32(3)
											v420 = v406
										} else {
											v413 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 11, 1))) = uint8(v413)
											v419 = v373 - int32(4)
											v420 = l0 + int32(8252)
										}
									}
								}
								if base.Ui32(int32(4)) <= base.Ui32(v419) {
									v424 = v419 & int32(-4)
									if v424 != 0 {
										base.MemoryFill(m, v420, int32(0), v424)
									} else {
									}
									v430 = v419 & int32(3)
									v431 = v420 + v424
								} else {
									v430 = v419
									v431 = v420
								}
								if v430 == int32(0) {
								} else {
									if v430 == int32(0) {
									} else {
										base.MemoryFill(m, v431, int32(0), v430)
									}
								}
								v439 = base.AtomicFence(m)
							}
						}
						v443 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 2))) = uint16(v443)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 4))) = v443
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 4, 1))) = uint8(v443)
					} else {
					}
					v453 = l0 + int32(6180)
					if v453 != 0 {
						v457 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 2, 2))))
						v459 = v457 << (uint(int32(2)) % 32)
						v460 = base.AtomicFence(m)
						v462 = l0 + int32(6188)
						if v462&int32(3) == int32(0) {
							v505 = v459
							v506 = v462
							if base.Ui32(int32(4)) <= base.Ui32(v505) {
								v510 = v505 & int32(-4)
								if v510 != 0 {
									base.MemoryFill(m, v506, int32(0), v510)
								} else {
								}
								v516 = v505 & int32(3)
								v517 = v506 + v510
							} else {
								v516 = v505
								v517 = v506
							}
							if v516 == int32(0) {
							} else {
								if v516 == int32(0) {
								} else {
									base.MemoryFill(m, v517, int32(0), v516)
								}
							}
							v525 = base.AtomicFence(m)
						} else {
							if v457 == int32(0) {
							} else {
								v469 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 8, 1))) = uint8(v469)
								v472 = l0 + int32(6189)
								if v472&int32(3) == v469 {
									v505 = v459 - int32(1)
									v506 = v472
								} else {
									v479 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 9, 1))) = uint8(v479)
									v482 = l0 + int32(6190)
									if v482&int32(3) == v479 {
										v505 = v459 - int32(2)
										v506 = v482
									} else {
										v489 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 10, 1))) = uint8(v489)
										v492 = l0 + int32(6191)
										if v492&int32(3) == v489 {
											v505 = v459 - int32(3)
											v506 = v492
										} else {
											v499 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 11, 1))) = uint8(v499)
											v505 = v459 - int32(4)
											v506 = l0 + int32(6192)
										}
									}
								}
								if base.Ui32(int32(4)) <= base.Ui32(v505) {
									v510 = v505 & int32(-4)
									if v510 != 0 {
										base.MemoryFill(m, v506, int32(0), v510)
									} else {
									}
									v516 = v505 & int32(3)
									v517 = v506 + v510
								} else {
									v516 = v505
									v517 = v506
								}
								if v516 == int32(0) {
								} else {
									if v516 == int32(0) {
									} else {
										base.MemoryFill(m, v517, int32(0), v516)
									}
								}
								v525 = base.AtomicFence(m)
							}
						}
						v529 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 2))) = uint16(v529)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 8, 4))) = v529
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 1))) = uint8(v529)
					} else {
					}
					v539 = l0 + int32(4120)
					if v539 != 0 {
						v543 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 2, 2))))
						v545 = v543 << (uint(int32(2)) % 32)
						v546 = base.AtomicFence(m)
						v548 = l0 + int32(4128)
						if v548&int32(3) == int32(0) {
							v591 = v545
							v592 = v548
							if base.Ui32(int32(4)) <= base.Ui32(v591) {
								v596 = v591 & int32(-4)
								if v596 != 0 {
									base.MemoryFill(m, v592, int32(0), v596)
								} else {
								}
								v602 = v591 & int32(3)
								v603 = v592 + v596
							} else {
								v602 = v591
								v603 = v592
							}
							if v602 == int32(0) {
							} else {
								if v602 == int32(0) {
								} else {
									base.MemoryFill(m, v603, int32(0), v602)
								}
							}
							v611 = base.AtomicFence(m)
						} else {
							if v543 == int32(0) {
							} else {
								v555 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 8, 1))) = uint8(v555)
								v558 = l0 + int32(4129)
								if v558&int32(3) == v555 {
									v591 = v545 - int32(1)
									v592 = v558
								} else {
									v565 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 9, 1))) = uint8(v565)
									v568 = l0 + int32(4130)
									if v568&int32(3) == v565 {
										v591 = v545 - int32(2)
										v592 = v568
									} else {
										v575 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 10, 1))) = uint8(v575)
										v578 = l0 + int32(4131)
										if v578&int32(3) == v575 {
											v591 = v545 - int32(3)
											v592 = v578
										} else {
											v585 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 11, 1))) = uint8(v585)
											v591 = v545 - int32(4)
											v592 = l0 + int32(4132)
										}
									}
								}
								if base.Ui32(int32(4)) <= base.Ui32(v591) {
									v596 = v591 & int32(-4)
									if v596 != 0 {
										base.MemoryFill(m, v592, int32(0), v596)
									} else {
									}
									v602 = v591 & int32(3)
									v603 = v592 + v596
								} else {
									v602 = v591
									v603 = v592
								}
								if v602 == int32(0) {
								} else {
									if v602 == int32(0) {
									} else {
										base.MemoryFill(m, v603, int32(0), v602)
									}
								}
								v611 = base.AtomicFence(m)
							}
						}
						v615 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 2))) = uint16(v615)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 8, 4))) = v615
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 4, 1))) = uint8(v615)
					} else {
					}
					v625 = l0 + int32(2060)
					if v625 != 0 {
						v627 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 2))))
						if v627 == int32(0) {
						} else {
							v631 = v627 << (uint(int32(2)) % 32)
							if v631 == int32(0) {
							} else {
								base.MemoryFill(m, l0+int32(2068), int32(0), v631)
							}
						}
						v639 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 2))) = uint16(v639)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 8, 4))) = v639
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 4, 1))) = uint8(v639)
					} else {
					}
					if l0 != 0 {
						v647 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
						if v647 == int32(0) {
						} else {
							v651 = v647 << (uint(int32(2)) % 32)
							if v651 == int32(0) {
							} else {
								base.MemoryFill(m, l0+int32(8), int32(0), v651)
							}
						}
						v659 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v659)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v659
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v659)
					} else {
					}
					return int32(0)
				}
			} else {
				v101 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16504, 1))) = uint8(v101)
				v104 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16496, 4))) = v104
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16484, 4))) = v104
				v109 = l0 + int32(14420)
				if v109 != 0 {
					v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2, 2))))
					v115 = v113 << (uint(int32(2)) % 32)
					v116 = base.AtomicFence(m)
					v118 = l0 + int32(14428)
					if v118&int32(3) == int32(0) {
						v161 = v115
						v162 = v118
						if base.Ui32(int32(4)) <= base.Ui32(v161) {
							v166 = v161 & int32(-4)
							if v166 != 0 {
								base.MemoryFill(m, v162, int32(0), v166)
							} else {
							}
							v172 = v161 & int32(3)
							v173 = v162 + v166
						} else {
							v172 = v161
							v173 = v162
						}
						if v172 == int32(0) {
						} else {
							if v172 == int32(0) {
							} else {
								base.MemoryFill(m, v173, int32(0), v172)
							}
						}
						v181 = base.AtomicFence(m)
					} else {
						if v113 == int32(0) {
						} else {
							v125 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 1))) = uint8(v125)
							v128 = l0 + int32(14429)
							if v128&int32(3) == v125 {
								v161 = v115 - int32(1)
								v162 = v128
							} else {
								v135 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 9, 1))) = uint8(v135)
								v138 = l0 + int32(14430)
								if v138&int32(3) == v135 {
									v161 = v115 - int32(2)
									v162 = v138
								} else {
									v145 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 10, 1))) = uint8(v145)
									v148 = l0 + int32(14431)
									if v148&int32(3) == v145 {
										v161 = v115 - int32(3)
										v162 = v148
									} else {
										v155 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 11, 1))) = uint8(v155)
										v161 = v115 - int32(4)
										v162 = l0 + int32(14432)
									}
								}
							}
							if base.Ui32(int32(4)) <= base.Ui32(v161) {
								v166 = v161 & int32(-4)
								if v166 != 0 {
									base.MemoryFill(m, v162, int32(0), v166)
								} else {
								}
								v172 = v161 & int32(3)
								v173 = v162 + v166
							} else {
								v172 = v161
								v173 = v162
							}
							if v172 == int32(0) {
							} else {
								if v172 == int32(0) {
								} else {
									base.MemoryFill(m, v173, int32(0), v172)
								}
							}
							v181 = base.AtomicFence(m)
						}
					}
					v185 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))) = uint16(v185)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4))) = v185
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))) = uint8(v185)
				} else {
				}
				v195 = l0 + int32(12360)
				if v195 != 0 {
					v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 2, 2))))
					v201 = v199 << (uint(int32(2)) % 32)
					v202 = base.AtomicFence(m)
					v204 = l0 + int32(12368)
					if v204&int32(3) == int32(0) {
						v247 = v201
						v248 = v204
						if base.Ui32(int32(4)) <= base.Ui32(v247) {
							v252 = v247 & int32(-4)
							if v252 != 0 {
								base.MemoryFill(m, v248, int32(0), v252)
							} else {
							}
							v258 = v247 & int32(3)
							v259 = v248 + v252
						} else {
							v258 = v247
							v259 = v248
						}
						if v258 == int32(0) {
						} else {
							if v258 == int32(0) {
							} else {
								base.MemoryFill(m, v259, int32(0), v258)
							}
						}
						v267 = base.AtomicFence(m)
					} else {
						if v199 == int32(0) {
						} else {
							v211 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 1))) = uint8(v211)
							v214 = l0 + int32(12369)
							if v214&int32(3) == v211 {
								v247 = v201 - int32(1)
								v248 = v214
							} else {
								v221 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 9, 1))) = uint8(v221)
								v224 = l0 + int32(12370)
								if v224&int32(3) == v221 {
									v247 = v201 - int32(2)
									v248 = v224
								} else {
									v231 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 10, 1))) = uint8(v231)
									v234 = l0 + int32(12371)
									if v234&int32(3) == v231 {
										v247 = v201 - int32(3)
										v248 = v234
									} else {
										v241 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 11, 1))) = uint8(v241)
										v247 = v201 - int32(4)
										v248 = l0 + int32(12372)
									}
								}
							}
							if base.Ui32(int32(4)) <= base.Ui32(v247) {
								v252 = v247 & int32(-4)
								if v252 != 0 {
									base.MemoryFill(m, v248, int32(0), v252)
								} else {
								}
								v258 = v247 & int32(3)
								v259 = v248 + v252
							} else {
								v258 = v247
								v259 = v248
							}
							if v258 == int32(0) {
							} else {
								if v258 == int32(0) {
								} else {
									base.MemoryFill(m, v259, int32(0), v258)
								}
							}
							v267 = base.AtomicFence(m)
						}
					}
					v271 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 2))) = uint16(v271)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4))) = v271
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 1))) = uint8(v271)
				} else {
				}
				v281 = l0 + int32(10300)
				if v281 != 0 {
					v285 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 2, 2))))
					v287 = v285 << (uint(int32(2)) % 32)
					v288 = base.AtomicFence(m)
					v290 = l0 + int32(10308)
					if v290&int32(3) == int32(0) {
						v333 = v287
						v334 = v290
						if base.Ui32(int32(4)) <= base.Ui32(v333) {
							v338 = v333 & int32(-4)
							if v338 != 0 {
								base.MemoryFill(m, v334, int32(0), v338)
							} else {
							}
							v344 = v333 & int32(3)
							v345 = v334 + v338
						} else {
							v344 = v333
							v345 = v334
						}
						if v344 == int32(0) {
						} else {
							if v344 == int32(0) {
							} else {
								base.MemoryFill(m, v345, int32(0), v344)
							}
						}
						v353 = base.AtomicFence(m)
					} else {
						if v285 == int32(0) {
						} else {
							v297 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 1))) = uint8(v297)
							v300 = l0 + int32(10309)
							if v300&int32(3) == v297 {
								v333 = v287 - int32(1)
								v334 = v300
							} else {
								v307 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 9, 1))) = uint8(v307)
								v310 = l0 + int32(10310)
								if v310&int32(3) == v307 {
									v333 = v287 - int32(2)
									v334 = v310
								} else {
									v317 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 10, 1))) = uint8(v317)
									v320 = l0 + int32(10311)
									if v320&int32(3) == v317 {
										v333 = v287 - int32(3)
										v334 = v320
									} else {
										v327 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 11, 1))) = uint8(v327)
										v333 = v287 - int32(4)
										v334 = l0 + int32(10312)
									}
								}
							}
							if base.Ui32(int32(4)) <= base.Ui32(v333) {
								v338 = v333 & int32(-4)
								if v338 != 0 {
									base.MemoryFill(m, v334, int32(0), v338)
								} else {
								}
								v344 = v333 & int32(3)
								v345 = v334 + v338
							} else {
								v344 = v333
								v345 = v334
							}
							if v344 == int32(0) {
							} else {
								if v344 == int32(0) {
								} else {
									base.MemoryFill(m, v345, int32(0), v344)
								}
							}
							v353 = base.AtomicFence(m)
						}
					}
					v357 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 2))) = uint16(v357)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 4))) = v357
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 4, 1))) = uint8(v357)
				} else {
				}
				v367 = l0 + int32(8240)
				if v367 != 0 {
					v371 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 2, 2))))
					v373 = v371 << (uint(int32(2)) % 32)
					v374 = base.AtomicFence(m)
					v376 = l0 + int32(8248)
					if v376&int32(3) == int32(0) {
						v419 = v373
						v420 = v376
						if base.Ui32(int32(4)) <= base.Ui32(v419) {
							v424 = v419 & int32(-4)
							if v424 != 0 {
								base.MemoryFill(m, v420, int32(0), v424)
							} else {
							}
							v430 = v419 & int32(3)
							v431 = v420 + v424
						} else {
							v430 = v419
							v431 = v420
						}
						if v430 == int32(0) {
						} else {
							if v430 == int32(0) {
							} else {
								base.MemoryFill(m, v431, int32(0), v430)
							}
						}
						v439 = base.AtomicFence(m)
					} else {
						if v371 == int32(0) {
						} else {
							v383 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 1))) = uint8(v383)
							v386 = l0 + int32(8249)
							if v386&int32(3) == v383 {
								v419 = v373 - int32(1)
								v420 = v386
							} else {
								v393 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 9, 1))) = uint8(v393)
								v396 = l0 + int32(8250)
								if v396&int32(3) == v393 {
									v419 = v373 - int32(2)
									v420 = v396
								} else {
									v403 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 10, 1))) = uint8(v403)
									v406 = l0 + int32(8251)
									if v406&int32(3) == v403 {
										v419 = v373 - int32(3)
										v420 = v406
									} else {
										v413 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 11, 1))) = uint8(v413)
										v419 = v373 - int32(4)
										v420 = l0 + int32(8252)
									}
								}
							}
							if base.Ui32(int32(4)) <= base.Ui32(v419) {
								v424 = v419 & int32(-4)
								if v424 != 0 {
									base.MemoryFill(m, v420, int32(0), v424)
								} else {
								}
								v430 = v419 & int32(3)
								v431 = v420 + v424
							} else {
								v430 = v419
								v431 = v420
							}
							if v430 == int32(0) {
							} else {
								if v430 == int32(0) {
								} else {
									base.MemoryFill(m, v431, int32(0), v430)
								}
							}
							v439 = base.AtomicFence(m)
						}
					}
					v443 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 2))) = uint16(v443)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 4))) = v443
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 4, 1))) = uint8(v443)
				} else {
				}
				v453 = l0 + int32(6180)
				if v453 != 0 {
					v457 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 2, 2))))
					v459 = v457 << (uint(int32(2)) % 32)
					v460 = base.AtomicFence(m)
					v462 = l0 + int32(6188)
					if v462&int32(3) == int32(0) {
						v505 = v459
						v506 = v462
						if base.Ui32(int32(4)) <= base.Ui32(v505) {
							v510 = v505 & int32(-4)
							if v510 != 0 {
								base.MemoryFill(m, v506, int32(0), v510)
							} else {
							}
							v516 = v505 & int32(3)
							v517 = v506 + v510
						} else {
							v516 = v505
							v517 = v506
						}
						if v516 == int32(0) {
						} else {
							if v516 == int32(0) {
							} else {
								base.MemoryFill(m, v517, int32(0), v516)
							}
						}
						v525 = base.AtomicFence(m)
					} else {
						if v457 == int32(0) {
						} else {
							v469 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 8, 1))) = uint8(v469)
							v472 = l0 + int32(6189)
							if v472&int32(3) == v469 {
								v505 = v459 - int32(1)
								v506 = v472
							} else {
								v479 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 9, 1))) = uint8(v479)
								v482 = l0 + int32(6190)
								if v482&int32(3) == v479 {
									v505 = v459 - int32(2)
									v506 = v482
								} else {
									v489 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 10, 1))) = uint8(v489)
									v492 = l0 + int32(6191)
									if v492&int32(3) == v489 {
										v505 = v459 - int32(3)
										v506 = v492
									} else {
										v499 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 11, 1))) = uint8(v499)
										v505 = v459 - int32(4)
										v506 = l0 + int32(6192)
									}
								}
							}
							if base.Ui32(int32(4)) <= base.Ui32(v505) {
								v510 = v505 & int32(-4)
								if v510 != 0 {
									base.MemoryFill(m, v506, int32(0), v510)
								} else {
								}
								v516 = v505 & int32(3)
								v517 = v506 + v510
							} else {
								v516 = v505
								v517 = v506
							}
							if v516 == int32(0) {
							} else {
								if v516 == int32(0) {
								} else {
									base.MemoryFill(m, v517, int32(0), v516)
								}
							}
							v525 = base.AtomicFence(m)
						}
					}
					v529 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 2))) = uint16(v529)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 8, 4))) = v529
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 1))) = uint8(v529)
				} else {
				}
				v539 = l0 + int32(4120)
				if v539 != 0 {
					v543 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 2, 2))))
					v545 = v543 << (uint(int32(2)) % 32)
					v546 = base.AtomicFence(m)
					v548 = l0 + int32(4128)
					if v548&int32(3) == int32(0) {
						v591 = v545
						v592 = v548
						if base.Ui32(int32(4)) <= base.Ui32(v591) {
							v596 = v591 & int32(-4)
							if v596 != 0 {
								base.MemoryFill(m, v592, int32(0), v596)
							} else {
							}
							v602 = v591 & int32(3)
							v603 = v592 + v596
						} else {
							v602 = v591
							v603 = v592
						}
						if v602 == int32(0) {
						} else {
							if v602 == int32(0) {
							} else {
								base.MemoryFill(m, v603, int32(0), v602)
							}
						}
						v611 = base.AtomicFence(m)
					} else {
						if v543 == int32(0) {
						} else {
							v555 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 8, 1))) = uint8(v555)
							v558 = l0 + int32(4129)
							if v558&int32(3) == v555 {
								v591 = v545 - int32(1)
								v592 = v558
							} else {
								v565 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 9, 1))) = uint8(v565)
								v568 = l0 + int32(4130)
								if v568&int32(3) == v565 {
									v591 = v545 - int32(2)
									v592 = v568
								} else {
									v575 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 10, 1))) = uint8(v575)
									v578 = l0 + int32(4131)
									if v578&int32(3) == v575 {
										v591 = v545 - int32(3)
										v592 = v578
									} else {
										v585 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 11, 1))) = uint8(v585)
										v591 = v545 - int32(4)
										v592 = l0 + int32(4132)
									}
								}
							}
							if base.Ui32(int32(4)) <= base.Ui32(v591) {
								v596 = v591 & int32(-4)
								if v596 != 0 {
									base.MemoryFill(m, v592, int32(0), v596)
								} else {
								}
								v602 = v591 & int32(3)
								v603 = v592 + v596
							} else {
								v602 = v591
								v603 = v592
							}
							if v602 == int32(0) {
							} else {
								if v602 == int32(0) {
								} else {
									base.MemoryFill(m, v603, int32(0), v602)
								}
							}
							v611 = base.AtomicFence(m)
						}
					}
					v615 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 2))) = uint16(v615)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 8, 4))) = v615
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 4, 1))) = uint8(v615)
				} else {
				}
				v625 = l0 + int32(2060)
				if v625 != 0 {
					v627 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 2))))
					if v627 == int32(0) {
					} else {
						v631 = v627 << (uint(int32(2)) % 32)
						if v631 == int32(0) {
						} else {
							base.MemoryFill(m, l0+int32(2068), int32(0), v631)
						}
					}
					v639 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 2))) = uint16(v639)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 8, 4))) = v639
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 4, 1))) = uint8(v639)
				} else {
				}
				if l0 != 0 {
					v647 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
					if v647 == int32(0) {
					} else {
						v651 = v647 << (uint(int32(2)) % 32)
						if v651 == int32(0) {
						} else {
							base.MemoryFill(m, l0+int32(8), int32(0), v651)
						}
					}
					v659 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v659)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v659
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v659)
				} else {
				}
				return int32(0)
			}
		} else {
			v104 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16496, 4))) = v104
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16484, 4))) = v104
			v109 = l0 + int32(14420)
			if v109 != 0 {
				v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2, 2))))
				v115 = v113 << (uint(int32(2)) % 32)
				v116 = base.AtomicFence(m)
				v118 = l0 + int32(14428)
				if v118&int32(3) == int32(0) {
					v161 = v115
					v162 = v118
					if base.Ui32(int32(4)) <= base.Ui32(v161) {
						v166 = v161 & int32(-4)
						if v166 != 0 {
							base.MemoryFill(m, v162, int32(0), v166)
						} else {
						}
						v172 = v161 & int32(3)
						v173 = v162 + v166
					} else {
						v172 = v161
						v173 = v162
					}
					if v172 == int32(0) {
					} else {
						if v172 == int32(0) {
						} else {
							base.MemoryFill(m, v173, int32(0), v172)
						}
					}
					v181 = base.AtomicFence(m)
				} else {
					if v113 == int32(0) {
					} else {
						v125 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 1))) = uint8(v125)
						v128 = l0 + int32(14429)
						if v128&int32(3) == v125 {
							v161 = v115 - int32(1)
							v162 = v128
						} else {
							v135 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 9, 1))) = uint8(v135)
							v138 = l0 + int32(14430)
							if v138&int32(3) == v135 {
								v161 = v115 - int32(2)
								v162 = v138
							} else {
								v145 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 10, 1))) = uint8(v145)
								v148 = l0 + int32(14431)
								if v148&int32(3) == v145 {
									v161 = v115 - int32(3)
									v162 = v148
								} else {
									v155 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 11, 1))) = uint8(v155)
									v161 = v115 - int32(4)
									v162 = l0 + int32(14432)
								}
							}
						}
						if base.Ui32(int32(4)) <= base.Ui32(v161) {
							v166 = v161 & int32(-4)
							if v166 != 0 {
								base.MemoryFill(m, v162, int32(0), v166)
							} else {
							}
							v172 = v161 & int32(3)
							v173 = v162 + v166
						} else {
							v172 = v161
							v173 = v162
						}
						if v172 == int32(0) {
						} else {
							if v172 == int32(0) {
							} else {
								base.MemoryFill(m, v173, int32(0), v172)
							}
						}
						v181 = base.AtomicFence(m)
					}
				}
				v185 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))) = uint16(v185)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4))) = v185
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))) = uint8(v185)
			} else {
			}
			v195 = l0 + int32(12360)
			if v195 != 0 {
				v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 2, 2))))
				v201 = v199 << (uint(int32(2)) % 32)
				v202 = base.AtomicFence(m)
				v204 = l0 + int32(12368)
				if v204&int32(3) == int32(0) {
					v247 = v201
					v248 = v204
					if base.Ui32(int32(4)) <= base.Ui32(v247) {
						v252 = v247 & int32(-4)
						if v252 != 0 {
							base.MemoryFill(m, v248, int32(0), v252)
						} else {
						}
						v258 = v247 & int32(3)
						v259 = v248 + v252
					} else {
						v258 = v247
						v259 = v248
					}
					if v258 == int32(0) {
					} else {
						if v258 == int32(0) {
						} else {
							base.MemoryFill(m, v259, int32(0), v258)
						}
					}
					v267 = base.AtomicFence(m)
				} else {
					if v199 == int32(0) {
					} else {
						v211 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 1))) = uint8(v211)
						v214 = l0 + int32(12369)
						if v214&int32(3) == v211 {
							v247 = v201 - int32(1)
							v248 = v214
						} else {
							v221 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 9, 1))) = uint8(v221)
							v224 = l0 + int32(12370)
							if v224&int32(3) == v221 {
								v247 = v201 - int32(2)
								v248 = v224
							} else {
								v231 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 10, 1))) = uint8(v231)
								v234 = l0 + int32(12371)
								if v234&int32(3) == v231 {
									v247 = v201 - int32(3)
									v248 = v234
								} else {
									v241 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 11, 1))) = uint8(v241)
									v247 = v201 - int32(4)
									v248 = l0 + int32(12372)
								}
							}
						}
						if base.Ui32(int32(4)) <= base.Ui32(v247) {
							v252 = v247 & int32(-4)
							if v252 != 0 {
								base.MemoryFill(m, v248, int32(0), v252)
							} else {
							}
							v258 = v247 & int32(3)
							v259 = v248 + v252
						} else {
							v258 = v247
							v259 = v248
						}
						if v258 == int32(0) {
						} else {
							if v258 == int32(0) {
							} else {
								base.MemoryFill(m, v259, int32(0), v258)
							}
						}
						v267 = base.AtomicFence(m)
					}
				}
				v271 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 2))) = uint16(v271)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4))) = v271
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 1))) = uint8(v271)
			} else {
			}
			v281 = l0 + int32(10300)
			if v281 != 0 {
				v285 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 2, 2))))
				v287 = v285 << (uint(int32(2)) % 32)
				v288 = base.AtomicFence(m)
				v290 = l0 + int32(10308)
				if v290&int32(3) == int32(0) {
					v333 = v287
					v334 = v290
					if base.Ui32(int32(4)) <= base.Ui32(v333) {
						v338 = v333 & int32(-4)
						if v338 != 0 {
							base.MemoryFill(m, v334, int32(0), v338)
						} else {
						}
						v344 = v333 & int32(3)
						v345 = v334 + v338
					} else {
						v344 = v333
						v345 = v334
					}
					if v344 == int32(0) {
					} else {
						if v344 == int32(0) {
						} else {
							base.MemoryFill(m, v345, int32(0), v344)
						}
					}
					v353 = base.AtomicFence(m)
				} else {
					if v285 == int32(0) {
					} else {
						v297 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 1))) = uint8(v297)
						v300 = l0 + int32(10309)
						if v300&int32(3) == v297 {
							v333 = v287 - int32(1)
							v334 = v300
						} else {
							v307 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 9, 1))) = uint8(v307)
							v310 = l0 + int32(10310)
							if v310&int32(3) == v307 {
								v333 = v287 - int32(2)
								v334 = v310
							} else {
								v317 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 10, 1))) = uint8(v317)
								v320 = l0 + int32(10311)
								if v320&int32(3) == v317 {
									v333 = v287 - int32(3)
									v334 = v320
								} else {
									v327 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 11, 1))) = uint8(v327)
									v333 = v287 - int32(4)
									v334 = l0 + int32(10312)
								}
							}
						}
						if base.Ui32(int32(4)) <= base.Ui32(v333) {
							v338 = v333 & int32(-4)
							if v338 != 0 {
								base.MemoryFill(m, v334, int32(0), v338)
							} else {
							}
							v344 = v333 & int32(3)
							v345 = v334 + v338
						} else {
							v344 = v333
							v345 = v334
						}
						if v344 == int32(0) {
						} else {
							if v344 == int32(0) {
							} else {
								base.MemoryFill(m, v345, int32(0), v344)
							}
						}
						v353 = base.AtomicFence(m)
					}
				}
				v357 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 2))) = uint16(v357)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 4))) = v357
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 4, 1))) = uint8(v357)
			} else {
			}
			v367 = l0 + int32(8240)
			if v367 != 0 {
				v371 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 2, 2))))
				v373 = v371 << (uint(int32(2)) % 32)
				v374 = base.AtomicFence(m)
				v376 = l0 + int32(8248)
				if v376&int32(3) == int32(0) {
					v419 = v373
					v420 = v376
					if base.Ui32(int32(4)) <= base.Ui32(v419) {
						v424 = v419 & int32(-4)
						if v424 != 0 {
							base.MemoryFill(m, v420, int32(0), v424)
						} else {
						}
						v430 = v419 & int32(3)
						v431 = v420 + v424
					} else {
						v430 = v419
						v431 = v420
					}
					if v430 == int32(0) {
					} else {
						if v430 == int32(0) {
						} else {
							base.MemoryFill(m, v431, int32(0), v430)
						}
					}
					v439 = base.AtomicFence(m)
				} else {
					if v371 == int32(0) {
					} else {
						v383 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 1))) = uint8(v383)
						v386 = l0 + int32(8249)
						if v386&int32(3) == v383 {
							v419 = v373 - int32(1)
							v420 = v386
						} else {
							v393 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 9, 1))) = uint8(v393)
							v396 = l0 + int32(8250)
							if v396&int32(3) == v393 {
								v419 = v373 - int32(2)
								v420 = v396
							} else {
								v403 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 10, 1))) = uint8(v403)
								v406 = l0 + int32(8251)
								if v406&int32(3) == v403 {
									v419 = v373 - int32(3)
									v420 = v406
								} else {
									v413 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 11, 1))) = uint8(v413)
									v419 = v373 - int32(4)
									v420 = l0 + int32(8252)
								}
							}
						}
						if base.Ui32(int32(4)) <= base.Ui32(v419) {
							v424 = v419 & int32(-4)
							if v424 != 0 {
								base.MemoryFill(m, v420, int32(0), v424)
							} else {
							}
							v430 = v419 & int32(3)
							v431 = v420 + v424
						} else {
							v430 = v419
							v431 = v420
						}
						if v430 == int32(0) {
						} else {
							if v430 == int32(0) {
							} else {
								base.MemoryFill(m, v431, int32(0), v430)
							}
						}
						v439 = base.AtomicFence(m)
					}
				}
				v443 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 2))) = uint16(v443)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 4))) = v443
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 4, 1))) = uint8(v443)
			} else {
			}
			v453 = l0 + int32(6180)
			if v453 != 0 {
				v457 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 2, 2))))
				v459 = v457 << (uint(int32(2)) % 32)
				v460 = base.AtomicFence(m)
				v462 = l0 + int32(6188)
				if v462&int32(3) == int32(0) {
					v505 = v459
					v506 = v462
					if base.Ui32(int32(4)) <= base.Ui32(v505) {
						v510 = v505 & int32(-4)
						if v510 != 0 {
							base.MemoryFill(m, v506, int32(0), v510)
						} else {
						}
						v516 = v505 & int32(3)
						v517 = v506 + v510
					} else {
						v516 = v505
						v517 = v506
					}
					if v516 == int32(0) {
					} else {
						if v516 == int32(0) {
						} else {
							base.MemoryFill(m, v517, int32(0), v516)
						}
					}
					v525 = base.AtomicFence(m)
				} else {
					if v457 == int32(0) {
					} else {
						v469 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 8, 1))) = uint8(v469)
						v472 = l0 + int32(6189)
						if v472&int32(3) == v469 {
							v505 = v459 - int32(1)
							v506 = v472
						} else {
							v479 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 9, 1))) = uint8(v479)
							v482 = l0 + int32(6190)
							if v482&int32(3) == v479 {
								v505 = v459 - int32(2)
								v506 = v482
							} else {
								v489 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 10, 1))) = uint8(v489)
								v492 = l0 + int32(6191)
								if v492&int32(3) == v489 {
									v505 = v459 - int32(3)
									v506 = v492
								} else {
									v499 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 11, 1))) = uint8(v499)
									v505 = v459 - int32(4)
									v506 = l0 + int32(6192)
								}
							}
						}
						if base.Ui32(int32(4)) <= base.Ui32(v505) {
							v510 = v505 & int32(-4)
							if v510 != 0 {
								base.MemoryFill(m, v506, int32(0), v510)
							} else {
							}
							v516 = v505 & int32(3)
							v517 = v506 + v510
						} else {
							v516 = v505
							v517 = v506
						}
						if v516 == int32(0) {
						} else {
							if v516 == int32(0) {
							} else {
								base.MemoryFill(m, v517, int32(0), v516)
							}
						}
						v525 = base.AtomicFence(m)
					}
				}
				v529 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 2))) = uint16(v529)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 8, 4))) = v529
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 1))) = uint8(v529)
			} else {
			}
			v539 = l0 + int32(4120)
			if v539 != 0 {
				v543 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 2, 2))))
				v545 = v543 << (uint(int32(2)) % 32)
				v546 = base.AtomicFence(m)
				v548 = l0 + int32(4128)
				if v548&int32(3) == int32(0) {
					v591 = v545
					v592 = v548
					if base.Ui32(int32(4)) <= base.Ui32(v591) {
						v596 = v591 & int32(-4)
						if v596 != 0 {
							base.MemoryFill(m, v592, int32(0), v596)
						} else {
						}
						v602 = v591 & int32(3)
						v603 = v592 + v596
					} else {
						v602 = v591
						v603 = v592
					}
					if v602 == int32(0) {
					} else {
						if v602 == int32(0) {
						} else {
							base.MemoryFill(m, v603, int32(0), v602)
						}
					}
					v611 = base.AtomicFence(m)
				} else {
					if v543 == int32(0) {
					} else {
						v555 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 8, 1))) = uint8(v555)
						v558 = l0 + int32(4129)
						if v558&int32(3) == v555 {
							v591 = v545 - int32(1)
							v592 = v558
						} else {
							v565 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 9, 1))) = uint8(v565)
							v568 = l0 + int32(4130)
							if v568&int32(3) == v565 {
								v591 = v545 - int32(2)
								v592 = v568
							} else {
								v575 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 10, 1))) = uint8(v575)
								v578 = l0 + int32(4131)
								if v578&int32(3) == v575 {
									v591 = v545 - int32(3)
									v592 = v578
								} else {
									v585 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 11, 1))) = uint8(v585)
									v591 = v545 - int32(4)
									v592 = l0 + int32(4132)
								}
							}
						}
						if base.Ui32(int32(4)) <= base.Ui32(v591) {
							v596 = v591 & int32(-4)
							if v596 != 0 {
								base.MemoryFill(m, v592, int32(0), v596)
							} else {
							}
							v602 = v591 & int32(3)
							v603 = v592 + v596
						} else {
							v602 = v591
							v603 = v592
						}
						if v602 == int32(0) {
						} else {
							if v602 == int32(0) {
							} else {
								base.MemoryFill(m, v603, int32(0), v602)
							}
						}
						v611 = base.AtomicFence(m)
					}
				}
				v615 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 2))) = uint16(v615)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 8, 4))) = v615
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 4, 1))) = uint8(v615)
			} else {
			}
			v625 = l0 + int32(2060)
			if v625 != 0 {
				v627 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 2))))
				if v627 == int32(0) {
				} else {
					v631 = v627 << (uint(int32(2)) % 32)
					if v631 == int32(0) {
					} else {
						base.MemoryFill(m, l0+int32(2068), int32(0), v631)
					}
				}
				v639 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 2))) = uint16(v639)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 8, 4))) = v639
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 4, 1))) = uint8(v639)
			} else {
			}
			if l0 != 0 {
				v647 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
				if v647 == int32(0) {
				} else {
					v651 = v647 << (uint(int32(2)) % 32)
					if v651 == int32(0) {
					} else {
						base.MemoryFill(m, l0+int32(8), int32(0), v651)
					}
				}
				v659 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v659)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v659
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v659)
			} else {
			}
			return int32(0)
		}
	}
}
func F_wc_GetDateInfo(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	v6 = int32(0)
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v10 = v8 - int32(80)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v6
	if l0 == v6 {
		v63 = int32(-173)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 8))) = int64(0)
		v19, v19__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v10, int32(48), v19, v19__h)
		base.Simd_p_v128_store(m, v10, int32(32), v7, v7__h)
		v24 = int32(16)
		base.Simd_p_v128_store(m, v10, v24, v7, v7__h)
		v33 = F_GetASN_Items(m, int32(15942609), v10+v24, int32(2), int32(0), l0, v10+int32(12), l1)
		mBase = m.M
		if v33 != 0 {
			v63 = v33
		} else {
			v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 41, 1))))
			if l3 != 0 {
				v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 69, 1))))
				if v34&int32(255) != 0 {
					v38 = v34
				} else {
					v38 = v35
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v38)
			} else {
			}
			if l2 != 0 {
				if v34&int32(255) != 0 {
					v46 = int32(8)
				} else {
					v46 = int32(36)
				}
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16)+v46)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v48
			} else {
			}
			v50 = int32(0)
			if l4 == v50 {
				v63 = v50
			} else {
				if v34&int32(255) != 0 {
					v59 = int32(12)
				} else {
					v59 = int32(40)
				}
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16)+v59)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v61
				v63 = v50
			}
		}
	}
	m.G0 = v10 + int32(80)
	return v63
}
func F_wc_GetErrorNodeErr(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	v11 = F___pthread_mutex_lock(m, int32(18998096))
	mBase = m.M
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v12 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v12 = int32(-106)
	goto L4
L3:
	;
	v12 = int32(0)
	goto L4
L4:
	;
	goto L1
L5:
	;
	v15 = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998088, 0, 4)))
	if v17 == v15 {
		v180 = v15
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v191 = int32(106)
	goto L7
L7:
	;
	return v191
L8:
	;
	v189 = F___pthread_mutex_unlock(m, int32(18998096))
	mBase = m.M
	goto L77
L9:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998088, 0, 4))) = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 172, 4)))
	if v23 < int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v180 = v177
	goto L8
L11:
	;
	v164 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4))) = v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4))) = v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998088, 0, 4))) = v164
	v177 = v160
	goto L10
L12:
	;
	if v23 == int32(-192) {
		v180 = v15
		goto L8
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4)))
	if v53 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L15:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4)))
	if v29 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v30 = v29
	goto L19
L17:
	;
	goto L18
L18:
	;
	v47 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998080, 0, 4))) = v47
	v160 = v47 - v23
	goto L11
L19:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	F_wolfSSL_Free(m, v30)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L18
L21:
	;
	return int32(0)
L22:
	;
	if v36 != 0 {
		v30 = v36
		goto L19
	} else {
		goto L23
	}
L23:
	;
	goto L20
L24:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	if v134 != 0 {
		goto L62
	} else {
		goto L63
	}
L25:
	;
	if v53 == int32(0) {
		v177 = v23
		goto L10
	} else {
		goto L61
	}
L26:
	;
	if v53 == v21 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v58 = v53
	v59 = int32(0)
	goto L28
L28:
	;
	v65 = v59 + int32(1)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	if v66 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v66 == int32(0) {
		goto L24
	} else {
		goto L33
	}
L30:
	;
	goto L29
L31:
	;
	if v66 != v21 {
		v58 = v66
		v59 = v65
		goto L28
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	if v53 == int32(0) {
		v91 = v53
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4)))
	if v98 != 0 {
		goto L44
	} else {
		goto L45
	}
L35:
	;
	if v65 == int32(1) {
		v91 = v53
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v76 = v53
	v77 = v65
	goto L37
L37:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	if v82 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	if v82 == int32(0) {
		v177 = v23
		goto L10
	} else {
		goto L43
	}
L39:
	;
	if base.Ui32(int32(2)) < base.Ui32(v77) {
		v76 = v82
		v77 = v77 - int32(1)
		goto L37
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	goto L38
L42:
	;
	goto L41
L43:
	;
	v91 = v82
	goto L34
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4))) = v97
	goto L46
L45:
	;
	goto L46
L46:
	;
	if v97 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4))) = v100
	goto L49
L48:
	;
	goto L49
L49:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4)))
	if v91 == v103 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4))) = v106
	goto L52
L51:
	;
	goto L52
L52:
	;
	if v91 == v53 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4))) = v110
	goto L55
L54:
	;
	goto L55
L55:
	;
	if v91 == v21 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998088, 0, 4))) = v114
	goto L58
L57:
	;
	goto L58
L58:
	;
	F_wolfSSL_Free(m, v91)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L21
	} else {
		goto L59
	}
L59:
	;
	v118 = int32(18998080)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998080, 0, 4)))
	v121 = v119 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998080, 0, 4))) = v121
	if v121 == int32(0) {
		v160 = v23
		goto L11
	} else {
		goto L60
	}
L60:
	;
	v180 = v23
	goto L8
L61:
	;
	goto L24
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4))) = v133
	goto L64
L63:
	;
	goto L64
L64:
	;
	if v133 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 8, 4))) = v136
	goto L67
L66:
	;
	goto L67
L67:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4)))
	if v53 == v139 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4))) = v142
	goto L70
L69:
	;
	goto L70
L70:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4))) = v145
	if v53 == v21 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998088, 0, 4))) = v145
	goto L73
L72:
	;
	goto L73
L73:
	;
	F_wolfSSL_Free(m, v53)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L21
	} else {
		goto L74
	}
L74:
	;
	v152 = int32(18998080)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998080, 0, 4)))
	v155 = v153 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998080, 0, 4))) = v155
	if v155 != 0 {
		v180 = v23
		goto L8
	} else {
		goto L75
	}
L75:
	;
	v160 = v23
	goto L11
L76:
	;
	v191 = v180
	goto L7
L77:
	;
	goto L79
L79:
	;
	goto L76
}
func F_wc_GetPkcs8TraditionalOffset(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(-173)
	if l0 == int32(0) {
		v139 = v10
	} else {
		if l1 == int32(0) {
			v139 = v10
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if base.Ui32(l2) < base.Ui32(v15) {
				v139 = v10
			} else {
				v19 = int32(0)
				v22 = m.G0
				v24 = v22 - int32(288)
				m.G0 = v24
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 31, 1))) = uint8(v19)
				v28 = int32(-173)
				if l0 == v19 {
					v135 = v28
				} else {
					if l1 == int32(0) {
						v135 = v28
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v33
						v36 = v24 + int32(32)
						v37 = int32(0)
						base.MemoryFill(m, v36, v37, int32(252))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 160, 4))) = int32(3)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4))) = int32(2)
						v44 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 1))) = uint8(v44)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 4))) = v24 + int32(31)
						v56 = F_GetASN_Items(m, int32(15940496), v36, int32(9), v44, l0, v24+int32(24), l2)
						mBase = m.M
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 31, 1))))
						if base.Ui32(v44) < base.Ui32(v59) {
							v62 = int32(-140)
						} else {
							v62 = v37
						}
						if v56 != 0 {
							v63 = v56
						} else {
							v63 = v62
						}
						if v63 != 0 {
							v135 = v63
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 136, 4)))
							if v56 != 0 {
								v66 = int32(9)
							} else {
								v66 = v65
							}
							if v66 <= int32(2058777634) {
								switch v66 - int32(2025223203) {
								case 0:
									v80 = int32(-140)
									v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 197, 1))))
									if v81 == int32(0) {
										v135 = v80
									} else {
										v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 169, 1))))
										if v84 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(12))), 0, 4))) = v66
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v129 - l0
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
											v135 = v132
										} else {
											v135 = v80
										}
									}
								case 1, 2, 3, 4:
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(12))), 0, 4))) = v66
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v129 - l0
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
									v135 = v132
								case 5:
									v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 225, 1))))
									if v88 == int32(0) {
										v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 197, 1))))
										if v93 != 0 {
											v94 = int32(-140)
										} else {
											v94 = int32(0)
										}
										if v94 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(12))), 0, 4))) = v66
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v129 - l0
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
											v135 = v132
										} else {
											v135 = v94
										}
									} else {
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 200, 4)))
										v98 = l0 + v97
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 208, 4)))
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 204, 4)))
										v109 = F_DecodeRsaPssParams(m, v98, v99+(v100-v98), v24+int32(20), v24+int32(16), v24+int32(12))
										mBase = m.M
										if v109 != 0 {
											v135 = int32(-140)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(12))), 0, 4))) = v66
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v129 - l0
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
											v135 = v132
										}
									}
								default:
									if v66 != int32(826901527) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(12))), 0, 4))) = v66
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v129 - l0
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
										v135 = v132
									} else {
										v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 197, 1))))
										if v114 != 0 {
											v115 = int32(-140)
										} else {
											v115 = int32(0)
										}
										if v115 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(12))), 0, 4))) = v66
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v129 - l0
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
											v135 = v132
										} else {
											v135 = v115
										}
									}
								}
							} else {
								if v66 == int32(2058777635) {
									v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 197, 1))))
									v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 169, 1))))
									if v120|v121 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(12))), 0, 4))) = v66
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v129 - l0
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
										v135 = v132
									} else {
										v135 = int32(-140)
									}
								} else {
									if v66 != int32(2140104148) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(12))), 0, 4))) = v66
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v129 - l0
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
										v135 = v132
									} else {
										v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 197, 1))))
										v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 169, 1))))
										if v75|v76 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(12))), 0, 4))) = v66
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v129 - l0
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
											v135 = v132
										} else {
											v135 = int32(-140)
										}
									}
								}
							}
						}
					}
				}
				m.G0 = v24 + int32(288)
				v139 = v135
			}
		}
	}
	m.G0 = v8 + int32(16)
	return v139
}
func F_wc_HashFinal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v76 int32
	_ = v76
	var v82, v82__h uint64
	_, _ = v82, v82__h
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v123 int32
	_ = v123
	var v135 int32
	_ = v135
	var v147 int32
	_ = v147
	var v159 int32
	_ = v159
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v184 int64
	_ = v184
	var v186 int32
	_ = v186
	var v187, v187__h uint64
	_, _ = v187, v187__h
	var v195, v195__h uint64
	_, _ = v195, v195__h
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v234 int32
	_ = v234
	var v246 int32
	_ = v246
	var v258 int32
	_ = v258
	var v270 int32
	_ = v270
	var v282 int32
	_ = v282
	var v294 int32
	_ = v294
	var v307, v307__h uint64
	_, _ = v307, v307__h
	var v310 int32
	_ = v310
	var v311, v311__h uint64
	_, _ = v311, v311__h
	var v314, v314__h uint64
	_, _ = v314, v314__h
	var v317, v317__h uint64
	_, _ = v317, v317__h
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335, v335__h uint64
	_, _ = v335, v335__h
	var v338 int32
	_ = v338
	var v339, v339__h uint64
	_, _ = v339, v339__h
	var v342 int32
	_ = v342
	var v343, v343__h uint64
	_, _ = v343, v343__h
	var v346, v346__h uint64
	_, _ = v346, v346__h
	var v349, v349__h uint64
	_, _ = v349, v349__h
	var v352, v352__h uint64
	_, _ = v352, v352__h
	var v355, v355__h uint64
	_, _ = v355, v355__h
	var v361, v361__h uint64
	_, _ = v361, v361__h
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374, v374__h uint64
	_, _ = v374, v374__h
	var v377 int32
	_ = v377
	var v378, v378__h uint64
	_, _ = v378, v378__h
	var v381 int32
	_ = v381
	var v382, v382__h uint64
	_, _ = v382, v382__h
	var v385 int32
	_ = v385
	var v386, v386__h uint64
	_, _ = v386, v386__h
	var v389, v389__h uint64
	_, _ = v389, v389__h
	var v392, v392__h uint64
	_, _ = v392, v392__h
	var v395, v395__h uint64
	_, _ = v395, v395__h
	var v398, v398__h uint64
	_, _ = v398, v398__h
	var v404, v404__h uint64
	_, _ = v404, v404__h
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int64
	_ = v418
	var v420 int32
	_ = v420
	var v421, v421__h uint64
	_, _ = v421, v421__h
	var v424, v424__h uint64
	_, _ = v424, v424__h
	var v427, v427__h uint64
	_, _ = v427, v427__h
	var v430, v430__h uint64
	_, _ = v430, v430__h
	var v433, v433__h uint64
	_, _ = v433, v433__h
	var v439, v439__h uint64
	_, _ = v439, v439__h
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452, v452__h uint64
	_, _ = v452, v452__h
	var v455 int32
	_ = v455
	var v456, v456__h uint64
	_, _ = v456, v456__h
	var v459, v459__h uint64
	_, _ = v459, v459__h
	var v462, v462__h uint64
	_, _ = v462, v462__h
	var v465, v465__h uint64
	_, _ = v465, v465__h
	var v468, v468__h uint64
	_, _ = v468, v468__h
	var v474, v474__h uint64
	_, _ = v474, v474__h
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	v5 = int32(-173)
	if l0 == int32(0) {
		v480 = v5
		return v480
	} else {
		if l2 == int32(0) {
			v480 = v5
			return v480
		} else {
			switch l1 - int32(1) {
			case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
				v480 = int32(-232)
				return v480
			case 2:
				v17 = int32(-173)
				if l0 == int32(0) {
					v87 = v17
				} else {
					if l2 == int32(0) {
						v87 = v17
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if base.Ui32(int32(63)) < base.Ui32(v23) {
							v87 = int32(-132)
						} else {
							v27 = l0 + int32(12)
							v29 = int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v23)), 0, 1))) = uint8(v29)
							v32 = v23 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v32
							if base.Ui32(int32(56)) <= base.Ui32(v23) {
								if v23 == int32(63) {
								} else {
									v39 = v23 ^ int32(63)
									if v39 == int32(0) {
									} else {
										base.MemoryFill(m, v32+v27, int32(0), v39)
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(64)
								F_Transform_1(m, l0, v27)
								mBase = m.M
								v49 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v49
								v52 = v49
							} else {
								v52 = v32
							}
							v56 = int32(56) - v52
							if v56 != 0 {
								base.MemoryFill(m, v52+v27, int32(0), v56)
							} else {
							}
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v61 = int32(3)
							v62 = v60 << (uint(v61) % 32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v62
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v62
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v70 = v65<<(uint(v61)%32) | int32(base.Ui32(v60)>>(uint(int32(29))%32))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v70
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v70
							F_Transform_1(m, l0, v27)
							mBase = m.M
							v74 = int32(76)
							v76 = int32(0)
							base.Simd_p_fx24(m, l0, l2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v76
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
							v82, v82__h = 0xefcdab8967452301, 0x1032547698badcfe
							base.Simd_p_v128_store(m, l0, v74, v82, v82__h)
							v87 = int32(0)
						}
					}
				}
				return v87
			case 3:
				v90 = F_wc_ShaFinal(m, l0, l2)
				mBase = m.M
				return v90
			case 4:
				v93 = int32(-173)
				if l0 == int32(0) {
					v201 = v93
				} else {
					if l2 == int32(0) {
						v201 = v93
					} else {
						v98 = F_Sha256Final(m, l0)
						mBase = m.M
						if v98 != 0 {
							v201 = v98
						} else {
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v100 = int32(16)
							v103 = int32(-16711936)
							v105 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v99^base.I32_rotr(v99, v100))&v103)>>(uint(v105)%32)) ^ base.I32_rotr(v99, v105)
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v111^base.I32_rotr(v111, v100))&v103)>>(uint(v105)%32)) ^ base.I32_rotr(v111, v105)
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v123^base.I32_rotr(v123, v100))&v103)>>(uint(v105)%32)) ^ base.I32_rotr(v123, v105)
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v135^base.I32_rotr(v135, v100))&v103)>>(uint(v105)%32)) ^ base.I32_rotr(v135, v105)
							v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v147^base.I32_rotr(v147, v100))&v103)>>(uint(v105)%32)) ^ base.I32_rotr(v147, v105)
							v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v159^base.I32_rotr(v159, v100))&v103)>>(uint(v105)%32)) ^ base.I32_rotr(v159, v105)
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v181 = int32(base.Ui32((v171^base.I32_rotr(v171, v100))&v103)>>(uint(v105)%32)) ^ base.I32_rotr(v171, v105)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v181
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v181
							v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v184
							v186 = int32(0)
							base.Simd_p_fx0(m, l0, l2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v186
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
							v195, v195__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
							base.Simd_p_v128_store(m, l0, v186, v195, v195__h)
							v198, v198__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
							base.Simd_p_v128_store(m, l0, v100, v198, v198__h)
							v201 = v186
						}
					}
				}
				return v201
			case 5:
				v204 = int32(-173)
				if l0 == int32(0) {
					v325 = v204
				} else {
					if l2 == int32(0) {
						v325 = v204
					} else {
						v209 = F_Sha256Final(m, l0)
						mBase = m.M
						if v209 != 0 {
							v325 = v209
						} else {
							v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v211 = int32(16)
							v214 = int32(-16711936)
							v216 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v210^base.I32_rotr(v210, v211))&v214)>>(uint(v216)%32)) ^ base.I32_rotr(v210, v216)
							v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v222^base.I32_rotr(v222, v211))&v214)>>(uint(v216)%32)) ^ base.I32_rotr(v222, v216)
							v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(base.Ui32((v234^base.I32_rotr(v234, v211))&v214)>>(uint(v216)%32)) ^ base.I32_rotr(v234, v216)
							v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(base.Ui32((v246^base.I32_rotr(v246, v211))&v214)>>(uint(v216)%32)) ^ base.I32_rotr(v246, v216)
							v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v258^base.I32_rotr(v258, v211))&v214)>>(uint(v216)%32)) ^ base.I32_rotr(v258, v216)
							v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v270^base.I32_rotr(v270, v211))&v214)>>(uint(v216)%32)) ^ base.I32_rotr(v270, v216)
							v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v282^base.I32_rotr(v282, v211))&v214)>>(uint(v216)%32)) ^ base.I32_rotr(v282, v216)
							v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v294^base.I32_rotr(v294, v211))&v214)>>(uint(v216)%32)) ^ base.I32_rotr(v294, v216)
							v310 = int32(0)
							v314, v314__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
							v317, v317__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
							base.Simd_p_fx59(m, l0, l2, v314, v314__h, v317, v317__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v310
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
							v325 = v310
						}
					}
				}
				return v325
			case 6:
				v328 = int32(-173)
				if l0 == int32(0) {
					v364 = v328
				} else {
					if l2 == int32(0) {
						v364 = v328
					} else {
						v333 = F_Sha512Final(m, l0)
						mBase = m.M
						if v333 != 0 {
							v364 = v333
						} else {
							v334 = int32(32)
							v338 = int32(16)
							v342 = int32(0)
							v346, v346__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
							v349, v349__h = 0x67332667ffc00b31, 0x8eb44a8768581511
							v352, v352__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
							v355, v355__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
							base.Simd_p_fx290(m, l0, l2, v346, v346__h, v349, v349__h, v352, v352__h, v355, v355__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v342
							v361, v361__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l0, int32(200), v361, v361__h)
							v364 = v342
						}
					}
				}
				return v364
			case 7:
				v367 = int32(-173)
				if l0 == int32(0) {
					v407 = v367
				} else {
					if l2 == int32(0) {
						v407 = v367
					} else {
						v372 = F_Sha512Final(m, l0)
						mBase = m.M
						if v372 != 0 {
							v407 = v372
						} else {
							v373 = int32(48)
							v377 = int32(32)
							v381 = int32(16)
							v385 = int32(0)
							v389, v389__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
							v392, v392__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
							v395, v395__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
							v398, v398__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
							base.Simd_p_fx122(m, l0, l2, v389, v389__h, v392, v392__h, v395, v395__h, v398, v398__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v385
							v404, v404__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l0, int32(200), v404, v404__h)
							v407 = v385
						}
					}
				}
				return v407
			case 15:
				v410 = int32(-173)
				if l0 == int32(0) {
					v442 = v410
				} else {
					if l2 == int32(0) {
						v442 = v410
					} else {
						v415 = F_Sha512Final(m, l0)
						mBase = m.M
						if v415 != 0 {
							v442 = v415
						} else {
							v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v416
							v418 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v418
							v420 = int32(0)
							v424, v424__h = 0x3f9d85a86a1d36c8, 0x1112e6ad91d692a1
							v427, v427__h = 0xf6d2b697bd44da8, 0x77e36f7304c48942
							v430, v430__h = 0x8c3d37c819544da2, 0x73e1996689dcd4d6
							v433, v433__h = 0x1dfab7ae32ff9c82, 0x679dd514582f9fcf
							base.Simd_p_fx373(m, l0, l2, v424, v424__h, v427, v427__h, v430, v430__h, v433, v433__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v420
							v439, v439__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l0, int32(200), v439, v439__h)
							v442 = v420
						}
					}
				}
				return v442
			case 16:
				v445 = int32(-173)
				if l0 == int32(0) {
					v477 = v445
				} else {
					if l2 == int32(0) {
						v477 = v445
					} else {
						v450 = F_Sha512Final(m, l0)
						mBase = m.M
						if v450 != 0 {
							v477 = v450
						} else {
							v451 = int32(16)
							v455 = int32(0)
							v459, v459__h = 0x2b0199fc2c85b8aa, 0xeb72ddc81c52ca2
							v462, v462__h = 0x96283ee2a88effe3, 0xbe5e1e2553863992
							v465, v465__h = 0x22312194fc2bf72c, 0x9f555fa3c84c64c2
							v468, v468__h = 0x2393b86b6f53b151, 0x963877195940eabd
							base.Simd_p_fx61(m, l0, l2, v459, v459__h, v462, v462__h, v465, v465__h, v468, v468__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v455
							v474, v474__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l0, int32(200), v474, v474__h)
							v477 = v455
						}
					}
				}
				return v477
			default:
				v480 = int32(-173)
				return v480
			}
		}
	}
}
func F_wc_HashGetBlockSize(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v5 = l0 - int32(1)
	if base.Ui32(v5) <= base.Ui32(int32(19)) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5<<(uint(int32(2))%32)+int32(15990384))), 0, 4)))
		v13 = v12
	} else {
		v13 = int32(-173)
	}
	return v13
}
func F_wc_HashGetOID(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v5 = l0 - int32(1)
	if base.Ui32(v5) <= base.Ui32(int32(19)) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5<<(uint(int32(2))%32)+int32(15990224))), 0, 4)))
		v13 = v12
	} else {
		v13 = int32(-173)
	}
	return v13
}
func F_wc_HashTypeConvert(m *base.Module, l0 int32) int32 {
	var v7 int32
	_ = v7
	if base.Ui32(l0-int32(1)) < base.Ui32(int32(20)) {
		v7 = l0
	} else {
		v7 = int32(0)
	}
	return v7
}
func F_wc_HmacSetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	v6 = F_wc_HmacSetKey_ex(m, l0, l1, l2, l3, int32(1))
	return v6
}
func F_wc_IndexSequenceOf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v73 int32
	_ = v73
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v111 int32
	_ = v111
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v413 int32
	_ = v413
	v6 = int32(0)
	v17 = int32(-140)
	if l0 == v6 {
		v413 = v17
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v413
L2:
	;
	if l1 == int32(0) {
		v413 = v17
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(l1) < base.Ui32(int32(2)) {
		v413 = v17
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v24 != int32(48) {
		v413 = v17
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v27 = int32(2)
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	v29 = base.I32_extend8_s(v28)
	if v29 < int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v33 = v28 & int32(127)
	if v29 != int32(-128) {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v187 = v27
	v188 = v28
	goto L8
L8:
	;
	v198 = v187 + v188
	if base.Ui32(l1) < base.Ui32(v198) {
		v413 = v17
		goto L1
	} else {
		goto L34
	}
L9:
	;
	if v169 < int32(0) {
		v413 = v17
		goto L1
	} else {
		goto L32
	}
L10:
	;
	v57 = int32(3)
	v58 = v28 & v57
	if base.Ui32(v33-int32(1)) < base.Ui32(v57) {
		goto L22
	} else {
		goto L23
	}
L11:
	;
	v51 = int32(3)
	if base.Ui32(l1) < base.Ui32(v51) {
		v413 = v17
		goto L1
	} else {
		goto L19
	}
L12:
	;
	if v33 == int32(1) {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	v46 = v6
	goto L14
L14:
	;
	v48 = v33 + int32(2)
	if base.Ui32(l1) < base.Ui32(v48) {
		v413 = v17
		goto L1
	} else {
		goto L17
	}
L15:
	;
	if base.Ui32(int32(4)) < base.Ui32(v33) {
		v413 = v17
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v46 = int32(1) << (uint(v33<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L14
L17:
	;
	if v33 != 0 {
		v55 = v46
		v56 = v48
		goto L10
	} else {
		goto L18
	}
L18:
	;
	v168 = v27
	v169 = int32(0)
	v172 = v46
	goto L9
L19:
	;
	v55 = int32(128)
	v56 = v51
	goto L10
L20:
	;
	v168 = v56
	v169 = v153
	v172 = v55
	goto L9
L21:
	;
	v128 = v121 + l0
	v129 = v111
	v131 = v58
	goto L29
L22:
	;
	v111 = int32(0)
	v121 = int32(2)
	goto L21
L23:
	;
	goto L24
L24:
	;
	v73 = int32(0)
	goto L25
L25:
	;
	v85 = v73 + int32(4)
	if v28&int32(124) != v85 {
		v73 = v85
		goto L25
	} else {
		goto L27
	}
L26:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v85-int32(2))), 0, 4)))
	v96 = int32(8)
	v100 = int32(base.Ui32((v90^base.I32_rotr(v90, int32(16)))&int32(-16711936))>>(uint(v96)%32)) ^ base.I32_rotr(v90, v96)
	if v58 == int32(0) {
		v153 = v100
		goto L20
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	v111 = v100
	v121 = v73 + int32(6)
	goto L21
L29:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))))
	v142 = v139 | v129<<(uint(int32(8))%32)
	v143 = int32(1)
	v146 = v131 - v143
	if v146 != 0 {
		v128 = v128 + v143
		v129 = v142
		v131 = v146
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v153 = v142
	goto L20
L31:
	;
	goto L30
L32:
	;
	if base.Ui32(v169) < base.Ui32(v172) {
		v413 = v17
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v187 = v168
	v188 = v169
	goto L8
L34:
	;
	v206 = v187
	v212 = int32(0)
	goto L35
L35:
	;
	if base.Ui32(v198) <= base.Ui32(v206) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v391 - v206
	v413 = int32(0)
	goto L1
L37:
	;
	return int32(-1003)
L38:
	;
	goto L39
L39:
	;
	v221 = v206 + int32(2)
	if base.Ui32(v198) < base.Ui32(v221) {
		v413 = v17
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v223 = l0 + v206
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 1, 1))))
	v225 = base.I32_extend8_s(v224)
	if int32(0) <= v225 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v391 = v380 + v384
	if base.Ui32(v198) < base.Ui32(v391) {
		v413 = v17
		goto L1
	} else {
		goto L69
	}
L42:
	;
	v380 = v224
	v384 = v221
	goto L41
L43:
	;
	goto L44
L44:
	;
	v229 = v224 & int32(127)
	if v225 != int32(-128) {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	if v361 < int32(0) {
		v413 = v17
		goto L1
	} else {
		goto L67
	}
L46:
	;
	v253 = int32(3)
	v254 = v224 & v253
	if base.Ui32(v253) <= base.Ui32(v229-int32(1)) {
		goto L57
	} else {
		goto L58
	}
L47:
	;
	v249 = v206 + int32(3)
	if base.Ui32(v198) < base.Ui32(v249) {
		v413 = v17
		goto L1
	} else {
		goto L55
	}
L48:
	;
	if v229 == int32(1) {
		goto L47
	} else {
		goto L51
	}
L49:
	;
	v243 = int32(0)
	goto L50
L50:
	;
	v244 = v221 + v229
	if base.Ui32(v198) < base.Ui32(v244) {
		v413 = v17
		goto L1
	} else {
		goto L53
	}
L51:
	;
	if base.Ui32(int32(4)) < base.Ui32(v229) {
		v413 = v17
		goto L1
	} else {
		goto L52
	}
L52:
	;
	v243 = int32(1) << (uint(v229<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L50
L53:
	;
	if v229 != 0 {
		v251 = v243
		v252 = v244
		goto L46
	} else {
		goto L54
	}
L54:
	;
	v361 = int32(0)
	v365 = v221
	v368 = v243
	goto L45
L55:
	;
	v251 = int32(128)
	v252 = v249
	goto L46
L56:
	;
	v361 = v345
	v365 = v252
	v368 = v251
	goto L45
L57:
	;
	v261 = v224 & int32(124)
	v264 = v206 + v261 + int32(2)
	v266 = v261
	goto L60
L58:
	;
	v304 = int32(0)
	v308 = v221
	goto L59
L59:
	;
	v317 = l0 + v308
	v321 = v304
	v322 = v254
	goto L64
L60:
	;
	v282 = v266 - int32(4)
	if v282 != 0 {
		v266 = v282
		goto L60
	} else {
		goto L62
	}
L61:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v264-int32(4))), 0, 4)))
	v292 = int32(8)
	v296 = int32(base.Ui32((v286^base.I32_rotr(v286, int32(16)))&int32(-16711936))>>(uint(v292)%32)) ^ base.I32_rotr(v286, v292)
	if v254 == int32(0) {
		v345 = v296
		goto L56
	} else {
		goto L63
	}
L62:
	;
	goto L61
L63:
	;
	v304 = v296
	v308 = v264
	goto L59
L64:
	;
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))))
	v335 = v332 | v321<<(uint(int32(8))%32)
	v336 = int32(1)
	v339 = v322 - v336
	if v339 != 0 {
		v317 = v317 + v336
		v321 = v335
		v322 = v339
		goto L64
	} else {
		goto L66
	}
L65:
	;
	v345 = v335
	goto L56
L66:
	;
	goto L65
L67:
	;
	if base.Ui32(v361) < base.Ui32(v368) {
		v413 = v17
		goto L1
	} else {
		goto L68
	}
L68:
	;
	v380 = v361
	v384 = v365
	goto L41
L69:
	;
	v394 = v212 + int32(1)
	if base.Ui32(v394) <= base.Ui32(l2) {
		v206 = v391
		v212 = v394
		goto L35
	} else {
		goto L70
	}
L70:
	;
	goto L36
}
func F_wc_InitAndAllocMutex(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v28 int64
	_ = v28
	var v32 int64
	_ = v32
	var v36 int64
	_ = v36
	v3 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 == int32(0) {
			return int32(0)
		} else {
			v15 = m.G0
			v17 = v15 - int32(32)
			v18 = int32(16)
			v19 = v17 + v18
			v20 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v20
			v23 = v17 + int32(24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v20
			v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 8))) = v28
			v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(8))), 0, 8))) = v32
			v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+v18)), 0, 8))) = v36
			return v3
		}
	}
}
func F_wc_InitCert(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8 = int32(0)
		base.MemoryFill(m, l0+int32(4), v8, int32(4476))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2220, 4))) = int32(10)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2200, 8))) = int64(4294967796)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(2025223207)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
		v19 = int32(12)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1830, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1765, 1))) = uint8(v19)
		v23 = int32(19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1700, 1))) = uint8(v23)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1635, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1570, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1505, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1440, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1375, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1310, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1245, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1180, 1))) = uint8(v23)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 746, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 681, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 1))) = uint8(v23)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 551, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 486, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 421, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 291, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 226, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 161, 1))) = uint8(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))) = uint8(v23)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 4))) = v19
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4))) = v19
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = v19
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1980, 4))) = v19
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 972, 4))) = v19
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2056, 4))) = v19
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 4))) = v19
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2132, 4))) = v19
		return v8
	}
}
func F_wc_InitDhKey_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v69 int32
	_ = v69
	if l0 == int32(0) {
		return int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6184, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6180, 4))) = l1
		v12 = l0 + int32(2060)
		v14 = l0 + int32(4120)
		if l0 != 0 {
			v18 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v18
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v18)
			v24 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v24)
		} else {
		}
		if v12 != 0 {
			v26 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v26
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))) = uint8(v26)
			v32 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 2))) = uint16(v32)
		} else {
		}
		if v14 != 0 {
			v34 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))) = uint16(v34)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v34
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))) = uint8(v34)
			v40 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2, 2))) = uint16(v40)
		} else {
		}
		v69 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6184, 4))) = v69
		return v69
	}
}
func F_wc_InitMd5(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v9 int32
	_ = v9
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6, v6__h = 0xefcdab8967452301, 0x1032547698badcfe
		base.Simd_p_v128_store(m, l0, int32(76), v6, v6__h)
		v9 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v9
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v9
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
		return v9
	}
}
func F_wc_InitSha224(m *base.Module, l0 int32) int32 {
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v10 int32
	_ = v10
	var v12, v12__h uint64
	_, _ = v12, v12__h
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6, v6__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
		base.Simd_p_v128_store(m, l0, int32(16), v6, v6__h)
		v9, v9__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
		v10 = int32(0)
		base.Simd_p_v128_store(m, l0, v10, v9, v9__h)
		v12, v12__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(96), v12, v12__h)
		return v10
	}
}
func F_wc_LoggingInit(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	v1 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4))) = v1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998080, 0, 4))) = v1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998088, 0, 4))) = v1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4))) = v1
	return v1
}
func F_wc_Md5Final(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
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
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v183 int32
	_ = v183
	var v192 int32
	_ = v192
	var v201 int32
	_ = v201
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v225 int32
	_ = v225
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v292 int32
	_ = v292
	var v305 int32
	_ = v305
	var v314 int32
	_ = v314
	var v323 int32
	_ = v323
	var v332 int32
	_ = v332
	var v345 int32
	_ = v345
	var v354 int32
	_ = v354
	var v363 int32
	_ = v363
	var v372 int32
	_ = v372
	var v384 int32
	_ = v384
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v446 int32
	_ = v446
	var v457 int32
	_ = v457
	var v465 int32
	_ = v465
	var v475 int32
	_ = v475
	var v482 int32
	_ = v482
	var v493 int32
	_ = v493
	var v501 int32
	_ = v501
	var v511 int32
	_ = v511
	var v518 int32
	_ = v518
	var v529 int32
	_ = v529
	var v539 int32
	_ = v539
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v600 int32
	_ = v600
	var v614 int32
	_ = v614
	var v624 int32
	_ = v624
	var v634 int32
	_ = v634
	var v644 int32
	_ = v644
	var v658 int32
	_ = v658
	var v668 int32
	_ = v668
	var v678 int32
	_ = v678
	var v688 int32
	_ = v688
	var v701 int32
	_ = v701
	var v714 int32
	_ = v714
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v737 int32
	_ = v737
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v751 int32
	_ = v751
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v813 int32
	_ = v813
	var v815 int32
	_ = v815
	var v822 int32
	_ = v822
	var v824 int32
	_ = v824
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v857 int32
	_ = v857
	var v866 int32
	_ = v866
	var v875 int32
	_ = v875
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v899 int32
	_ = v899
	var v908 int32
	_ = v908
	var v917 int32
	_ = v917
	var v926 int32
	_ = v926
	var v928 int32
	_ = v928
	var v930 int32
	_ = v930
	var v941 int32
	_ = v941
	var v950 int32
	_ = v950
	var v959 int32
	_ = v959
	var v966 int32
	_ = v966
	var v968 int32
	_ = v968
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1008 int32
	_ = v1008
	var v1021 int32
	_ = v1021
	var v1030 int32
	_ = v1030
	var v1039 int32
	_ = v1039
	var v1048 int32
	_ = v1048
	var v1061 int32
	_ = v1061
	var v1070 int32
	_ = v1070
	var v1079 int32
	_ = v1079
	var v1088 int32
	_ = v1088
	var v1100 int32
	_ = v1100
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1119 int32
	_ = v1119
	var v1124 int32
	_ = v1124
	var v1126 int32
	_ = v1126
	var v1135 int32
	_ = v1135
	var v1137 int32
	_ = v1137
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1153 int32
	_ = v1153
	var v1155 int32
	_ = v1155
	var v1162 int32
	_ = v1162
	var v1173 int32
	_ = v1173
	var v1181 int32
	_ = v1181
	var v1191 int32
	_ = v1191
	var v1198 int32
	_ = v1198
	var v1209 int32
	_ = v1209
	var v1217 int32
	_ = v1217
	var v1227 int32
	_ = v1227
	var v1234 int32
	_ = v1234
	var v1245 int32
	_ = v1245
	var v1255 int32
	_ = v1255
	var v1262 int32
	_ = v1262
	var v1263 int32
	_ = v1263
	var v1270 int32
	_ = v1270
	var v1272 int32
	_ = v1272
	var v1284 int32
	_ = v1284
	var v1286 int32
	_ = v1286
	var v1294 int32
	_ = v1294
	var v1296 int32
	_ = v1296
	var v1304 int32
	_ = v1304
	var v1306 int32
	_ = v1306
	var v1316 int32
	_ = v1316
	var v1330 int32
	_ = v1330
	var v1340 int32
	_ = v1340
	var v1350 int32
	_ = v1350
	var v1360 int32
	_ = v1360
	var v1374 int32
	_ = v1374
	var v1384 int32
	_ = v1384
	var v1394 int32
	_ = v1394
	var v1404 int32
	_ = v1404
	var v1417 int32
	_ = v1417
	var v1430 int32
	_ = v1430
	var v1446 int32
	_ = v1446
	var v1447, v1447__h uint64
	_, _ = v1447, v1447__h
	var v1448 int32
	_ = v1448
	var v1454, v1454__h uint64
	_, _ = v1454, v1454__h
	var v1459 int32
	_ = v1459
	v7 = int32(-173)
	if l0 == int32(0) {
		v1459 = v7
	} else {
		if l1 == int32(0) {
			v1459 = v7
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if base.Ui32(int32(63)) < base.Ui32(v13) {
				v1459 = int32(-132)
			} else {
				v17 = l0 + int32(12)
				v19 = int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v13)), 0, 1))) = uint8(v19)
				v22 = v13 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v22
				if base.Ui32(int32(56)) <= base.Ui32(v13) {
					if v13 == int32(63) {
					} else {
						v29 = v13 ^ int32(63)
						if v29 == int32(0) {
						} else {
							base.MemoryFill(m, v22+v17, int32(0), v29)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(64)
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v82 = int32(7)
					v84 = base.I32_rotl(v66+v71+(v73&(v74^v75)^v74)-int32(680876936), v82) + v73
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
					v97 = int32(12)
					v99 = base.I32_rotl(v69+v74+(v84&(v73^v75)^v75)-int32(389564586), v97) + v84
					v106 = int32(17)
					v108 = base.I32_rotl(v75+v88+(v99&(v84^v73)^v73)+int32(606105819), v106) + v99
					v115 = int32(22)
					v117 = base.I32_rotl(v73+v86+(v108&(v84^v99)^v84)-int32(1044525330), v115) + v108
					v126 = base.I32_rotl(v63+v84+(v117&(v99^v108)^v99)-int32(176418897), v82) + v117
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
					v141 = base.I32_rotl(v99+v70+(v126&(v117^v108)^v108)+int32(1200080426), v97) + v126
					v150 = base.I32_rotl(v130+v108+(v141&(v117^v126)^v117)-int32(1473231341), v106) + v141
					v159 = base.I32_rotl(v128+v117+(v150&(v141^v126)^v126)-int32(45705983), v115) + v150
					v168 = base.I32_rotl(v64+v126+(v159&(v150^v141)^v141)+int32(1770035416), v82) + v159
					v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4)))
					v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
					v183 = base.I32_rotl(v141+v67+(v168&(v150^v159)^v150)-int32(1958414417), v97) + v168
					v192 = base.I32_rotl(v172+v150+(v183&(v159^v168)^v159)-int32(42063), v106) + v183
					v201 = base.I32_rotl(v170+v159+(v192&(v183^v168)^v168)-int32(1990404162), v115) + v192
					v210 = base.I32_rotl(v65+v168+(v201&(v183^v192)^v183)+int32(1804603682), v82) + v201
					v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
					v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4)))
					v225 = base.I32_rotl(v183+v68+(v210&(v192^v201)^v192)-int32(40341101), v97) + v210
					v234 = base.I32_rotl(v214+v192+(v225&(v201^v210)^v201)-int32(1502002290), v106) + v225
					v243 = base.I32_rotl(v212+v201+(v234&(v210^v225)^v210)+int32(1236535329), v115) + v234
					v250 = int32(5)
					v252 = base.I32_rotl(v69+v210+((v243^v234)&v225^v234)-int32(165796510), v250) + v243
					v263 = int32(9)
					v265 = base.I32_rotl(v225+v130+((v243^v252)&v234^v243)-int32(1069501632), v263) + v252
					v272 = int32(14)
					v274 = base.I32_rotl(v234+v170+((v265^v252)&v243^v252)+int32(643717713), v272) + v265
					v281 = int32(20)
					v283 = base.I32_rotl(v243+v66+((v274^v265)&v252^v265)-int32(373897302), v281) + v274
					v292 = base.I32_rotl(v70+v252+((v283^v274)&v265^v274)-int32(701558691), v250) + v283
					v305 = base.I32_rotl(v265+v172+((v283^v292)&v274^v283)+int32(38016083), v263) + v292
					v314 = base.I32_rotl(v274+v212+((v305^v292)&v283^v292)-int32(660478335), v272) + v305
					v323 = base.I32_rotl(v283+v63+((v314^v305)&v292^v305)-int32(405537848), v281) + v314
					v332 = base.I32_rotl(v67+v292+((v323^v314)&v305^v314)+int32(568446438), v250) + v323
					v345 = base.I32_rotl(v305+v214+((v323^v332)&v314^v323)-int32(1019803690), v263) + v332
					v354 = base.I32_rotl(v314+v86+((v345^v332)&v323^v332)-int32(187363961), v272) + v345
					v363 = base.I32_rotl(v323+v64+((v354^v345)&v332^v345)+int32(1163531501), v281) + v354
					v372 = base.I32_rotl(v68+v332+((v363^v354)&v345^v354)-int32(1444681467), v250) + v363
					v384 = base.I32_rotl(v345+v88+((v363^v372)&v354^v363)-int32(51403784), v263) + v372
					v393 = base.I32_rotl(v354+v128+((v384^v372)&v363^v372)+int32(1735328473), v272) + v384
					v394 = v393 ^ v384
					v403 = base.I32_rotl(v363+v65+(v394&v372^v384)-int32(1926607734), v281) + v393
					v408 = int32(4)
					v410 = base.I32_rotl(v70+v372+(v394^v403)-int32(378558), v408) + v403
					v419 = int32(11)
					v421 = base.I32_rotl(v384+v64+(v403^v393^v410)-int32(2022574463), v419) + v410
					v427 = int32(16)
					v429 = base.I32_rotl(v393+v170+(v421^(v403^v410))+int32(1839030562), v427) + v421
					v437 = int32(23)
					v439 = base.I32_rotl(v403+v214+(v421^v410^v429)-int32(35309556), v437) + v429
					v446 = base.I32_rotl(v69+v410+(v429^v421^v439)-int32(1530992060), v408) + v439
					v457 = base.I32_rotl(v421+v63+(v439^v429^v446)+int32(1272893353), v419) + v446
					v465 = base.I32_rotl(v429+v128+(v457^(v439^v446))-int32(155497632), v427) + v457
					v475 = base.I32_rotl(v439+v172+(v457^v446^v465)-int32(1094730640), v437) + v465
					v482 = base.I32_rotl(v68+v446+(v465^v457^v475)+int32(681279174), v408) + v475
					v493 = base.I32_rotl(v457+v66+(v475^v465^v482)-int32(358537222), v419) + v482
					v501 = base.I32_rotl(v465+v86+(v493^(v475^v482))-int32(722521979), v427) + v493
					v511 = base.I32_rotl(v475+v130+(v493^v482^v501)+int32(76029189), v437) + v501
					v518 = base.I32_rotl(v67+v482+(v501^v493^v511)-int32(640364487), v408) + v511
					v529 = base.I32_rotl(v493+v65+(v511^v501^v518)-int32(421815835), v419) + v518
					v539 = base.I32_rotl(v501+v212+(v511^v518^v529)+int32(530742520), v427) + v529
					v546 = base.I32_rotl(v511+v88+(v529^v518^v539)-int32(995338651), v437) + v539
					v547 = int32(-1)
					v554 = int32(6)
					v556 = base.I32_rotl(v66+v518+(v546|(v529^v547)^v539)-int32(198630844), v554) + v546
					v568 = int32(10)
					v570 = base.I32_rotl(v529+v128+(v556|(v539^v547)^v546)+int32(1126891415), v568) + v556
					v578 = int32(15)
					v580 = base.I32_rotl(v539+v214+(v570|(v546^v547)^v556)-int32(1416354905), v578) + v570
					v588 = int32(21)
					v590 = base.I32_rotl(v546+v70+(v580|(v556^v547)^v570)-int32(57434055), v588) + v580
					v600 = base.I32_rotl(v65+v556+(v590|(v570^v547)^v580)+int32(1700485571), v554) + v590
					v614 = base.I32_rotl(v570+v86+(v600|(v580^v547)^v590)-int32(1894986606), v568) + v600
					v624 = base.I32_rotl(v580+v172+(v614|(v590^v547)^v600)-int32(1051523), v578) + v614
					v634 = base.I32_rotl(v590+v69+(v624|(v600^v547)^v614)-int32(2054922799), v588) + v624
					v644 = base.I32_rotl(v64+v600+(v634|(v614^v547)^v624)+int32(1873313359), v554) + v634
					v658 = base.I32_rotl(v614+v212+(v644|(v624^v547)^v634)-int32(30611744), v568) + v644
					v668 = base.I32_rotl(v624+v130+(v658|(v634^v547)^v644)-int32(1560198380), v578) + v658
					v678 = base.I32_rotl(v634+v68+(v668|(v644^v547)^v658)+int32(1309151649), v588) + v668
					v688 = base.I32_rotl(v63+v644+(v678|(v658^v547)^v668)-int32(145523070), v554) + v678
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v688 + v71
					v701 = base.I32_rotl(v658+v170+(v688|(v668^v547)^v678)-int32(1120210379), v568) + v688
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v74 + v701
					v714 = base.I32_rotl(v668+v88+(v701|(v678^v547)^v688)+int32(718787259), v578) + v701
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v75 + v714
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v714 + v73 + base.I32_rotl(v678+v67+(v714|(v688^v547)^v701)-int32(343485551), v588)
					v730 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v730
					v733 = v730
				} else {
					v733 = v22
				}
				v737 = int32(56) - v733
				if v737 != 0 {
					base.MemoryFill(m, v733+v17, int32(0), v737)
				} else {
				}
				v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v742 = int32(3)
				v743 = v741 << (uint(v742) % 32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v743
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v743
				v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v751 = v746<<(uint(v742)%32) | int32(base.Ui32(v741)>>(uint(int32(29))%32))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v751
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v751
				v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
				v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
				v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
				v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
				v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
				v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
				v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
				v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
				v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
				v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v798 = int32(7)
				v800 = base.I32_rotl(v782+v787+(v789&(v790^v791)^v790)-int32(680876936), v798) + v789
				v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
				v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
				v813 = int32(12)
				v815 = base.I32_rotl(v785+v790+(v800&(v789^v791)^v791)-int32(389564586), v813) + v800
				v822 = int32(17)
				v824 = base.I32_rotl(v791+v804+(v815&(v800^v789)^v789)+int32(606105819), v822) + v815
				v831 = int32(22)
				v833 = base.I32_rotl(v789+v802+(v824&(v800^v815)^v800)-int32(1044525330), v831) + v824
				v842 = base.I32_rotl(v779+v800+(v833&(v815^v824)^v815)-int32(176418897), v798) + v833
				v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
				v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
				v857 = base.I32_rotl(v815+v786+(v842&(v833^v824)^v824)+int32(1200080426), v813) + v842
				v866 = base.I32_rotl(v846+v824+(v857&(v833^v842)^v833)-int32(1473231341), v822) + v857
				v875 = base.I32_rotl(v844+v833+(v866&(v857^v842)^v842)-int32(45705983), v831) + v866
				v884 = base.I32_rotl(v780+v842+(v875&(v866^v857)^v857)+int32(1770035416), v798) + v875
				v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4)))
				v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
				v899 = base.I32_rotl(v857+v783+(v884&(v866^v875)^v866)-int32(1958414417), v813) + v884
				v908 = base.I32_rotl(v888+v866+(v899&(v875^v884)^v875)-int32(42063), v822) + v899
				v917 = base.I32_rotl(v886+v875+(v908&(v899^v884)^v884)-int32(1990404162), v831) + v908
				v926 = base.I32_rotl(v781+v884+(v917&(v899^v908)^v899)+int32(1804603682), v798) + v917
				v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
				v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4)))
				v941 = base.I32_rotl(v899+v784+(v926&(v908^v917)^v908)-int32(40341101), v813) + v926
				v950 = base.I32_rotl(v930+v908+(v941&(v917^v926)^v917)-int32(1502002290), v822) + v941
				v959 = base.I32_rotl(v928+v917+(v950&(v926^v941)^v926)+int32(1236535329), v831) + v950
				v966 = int32(5)
				v968 = base.I32_rotl(v785+v926+((v959^v950)&v941^v950)-int32(165796510), v966) + v959
				v979 = int32(9)
				v981 = base.I32_rotl(v941+v846+((v959^v968)&v950^v959)-int32(1069501632), v979) + v968
				v988 = int32(14)
				v990 = base.I32_rotl(v950+v886+((v981^v968)&v959^v968)+int32(643717713), v988) + v981
				v997 = int32(20)
				v999 = base.I32_rotl(v959+v782+((v990^v981)&v968^v981)-int32(373897302), v997) + v990
				v1008 = base.I32_rotl(v786+v968+((v999^v990)&v981^v990)-int32(701558691), v966) + v999
				v1021 = base.I32_rotl(v981+v888+((v999^v1008)&v990^v999)+int32(38016083), v979) + v1008
				v1030 = base.I32_rotl(v990+v928+((v1021^v1008)&v999^v1008)-int32(660478335), v988) + v1021
				v1039 = base.I32_rotl(v999+v779+((v1030^v1021)&v1008^v1021)-int32(405537848), v997) + v1030
				v1048 = base.I32_rotl(v783+v1008+((v1039^v1030)&v1021^v1030)+int32(568446438), v966) + v1039
				v1061 = base.I32_rotl(v1021+v930+((v1039^v1048)&v1030^v1039)-int32(1019803690), v979) + v1048
				v1070 = base.I32_rotl(v1030+v802+((v1061^v1048)&v1039^v1048)-int32(187363961), v988) + v1061
				v1079 = base.I32_rotl(v1039+v780+((v1070^v1061)&v1048^v1061)+int32(1163531501), v997) + v1070
				v1088 = base.I32_rotl(v784+v1048+((v1079^v1070)&v1061^v1070)-int32(1444681467), v966) + v1079
				v1100 = base.I32_rotl(v1061+v804+((v1079^v1088)&v1070^v1079)-int32(51403784), v979) + v1088
				v1109 = base.I32_rotl(v1070+v844+((v1100^v1088)&v1079^v1088)+int32(1735328473), v988) + v1100
				v1110 = v1109 ^ v1100
				v1119 = base.I32_rotl(v1079+v781+(v1110&v1088^v1100)-int32(1926607734), v997) + v1109
				v1124 = int32(4)
				v1126 = base.I32_rotl(v786+v1088+(v1110^v1119)-int32(378558), v1124) + v1119
				v1135 = int32(11)
				v1137 = base.I32_rotl(v1100+v780+(v1119^v1109^v1126)-int32(2022574463), v1135) + v1126
				v1143 = int32(16)
				v1145 = base.I32_rotl(v1109+v886+(v1137^(v1119^v1126))+int32(1839030562), v1143) + v1137
				v1153 = int32(23)
				v1155 = base.I32_rotl(v1119+v930+(v1137^v1126^v1145)-int32(35309556), v1153) + v1145
				v1162 = base.I32_rotl(v785+v1126+(v1145^v1137^v1155)-int32(1530992060), v1124) + v1155
				v1173 = base.I32_rotl(v1137+v779+(v1155^v1145^v1162)+int32(1272893353), v1135) + v1162
				v1181 = base.I32_rotl(v1145+v844+(v1173^(v1155^v1162))-int32(155497632), v1143) + v1173
				v1191 = base.I32_rotl(v1155+v888+(v1173^v1162^v1181)-int32(1094730640), v1153) + v1181
				v1198 = base.I32_rotl(v784+v1162+(v1181^v1173^v1191)+int32(681279174), v1124) + v1191
				v1209 = base.I32_rotl(v1173+v782+(v1191^v1181^v1198)-int32(358537222), v1135) + v1198
				v1217 = base.I32_rotl(v1181+v802+(v1209^(v1191^v1198))-int32(722521979), v1143) + v1209
				v1227 = base.I32_rotl(v1191+v846+(v1209^v1198^v1217)+int32(76029189), v1153) + v1217
				v1234 = base.I32_rotl(v783+v1198+(v1217^v1209^v1227)-int32(640364487), v1124) + v1227
				v1245 = base.I32_rotl(v1209+v781+(v1227^v1217^v1234)-int32(421815835), v1135) + v1234
				v1255 = base.I32_rotl(v1217+v928+(v1227^v1234^v1245)+int32(530742520), v1143) + v1245
				v1262 = base.I32_rotl(v1227+v804+(v1245^v1234^v1255)-int32(995338651), v1153) + v1255
				v1263 = int32(-1)
				v1270 = int32(6)
				v1272 = base.I32_rotl(v782+v1234+(v1262|(v1245^v1263)^v1255)-int32(198630844), v1270) + v1262
				v1284 = int32(10)
				v1286 = base.I32_rotl(v1245+v844+(v1272|(v1255^v1263)^v1262)+int32(1126891415), v1284) + v1272
				v1294 = int32(15)
				v1296 = base.I32_rotl(v1255+v930+(v1286|(v1262^v1263)^v1272)-int32(1416354905), v1294) + v1286
				v1304 = int32(21)
				v1306 = base.I32_rotl(v1262+v786+(v1296|(v1272^v1263)^v1286)-int32(57434055), v1304) + v1296
				v1316 = base.I32_rotl(v781+v1272+(v1306|(v1286^v1263)^v1296)+int32(1700485571), v1270) + v1306
				v1330 = base.I32_rotl(v1286+v802+(v1316|(v1296^v1263)^v1306)-int32(1894986606), v1284) + v1316
				v1340 = base.I32_rotl(v1296+v888+(v1330|(v1306^v1263)^v1316)-int32(1051523), v1294) + v1330
				v1350 = base.I32_rotl(v1306+v785+(v1340|(v1316^v1263)^v1330)-int32(2054922799), v1304) + v1340
				v1360 = base.I32_rotl(v780+v1316+(v1350|(v1330^v1263)^v1340)+int32(1873313359), v1270) + v1350
				v1374 = base.I32_rotl(v1330+v928+(v1360|(v1340^v1263)^v1350)-int32(30611744), v1284) + v1360
				v1384 = base.I32_rotl(v1340+v846+(v1374|(v1350^v1263)^v1360)-int32(1560198380), v1294) + v1374
				v1394 = base.I32_rotl(v1350+v784+(v1384|(v1360^v1263)^v1374)+int32(1309151649), v1304) + v1384
				v1404 = base.I32_rotl(v779+v1360+(v1394|(v1374^v1263)^v1384)-int32(145523070), v1270) + v1394
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v1404 + v787
				v1417 = base.I32_rotl(v1374+v886+(v1404|(v1384^v1263)^v1394)-int32(1120210379), v1284) + v1404
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v790 + v1417
				v1430 = base.I32_rotl(v1384+v804+(v1417|(v1394^v1263)^v1404)+int32(718787259), v1294) + v1417
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v791 + v1430
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v1430 + v789 + base.I32_rotl(v1394+v783+(v1430|(v1404^v1263)^v1417)-int32(343485551), v1304)
				v1446 = int32(76)
				v1448 = int32(0)
				base.Simd_p_fx24(m, l0, l1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v1448
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
				v1454, v1454__h = 0xefcdab8967452301, 0x1032547698badcfe
				base.Simd_p_v128_store(m, l0, v1446, v1454, v1454__h)
				v1459 = int32(0)
			}
		}
	}
	return v1459
}
func F_wc_Md5Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v165 int32
	_ = v165
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v207 int32
	_ = v207
	var v216 int32
	_ = v216
	var v225 int32
	_ = v225
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v249 int32
	_ = v249
	var v258 int32
	_ = v258
	var v267 int32
	_ = v267
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v316 int32
	_ = v316
	var v329 int32
	_ = v329
	var v338 int32
	_ = v338
	var v347 int32
	_ = v347
	var v356 int32
	_ = v356
	var v369 int32
	_ = v369
	var v378 int32
	_ = v378
	var v387 int32
	_ = v387
	var v396 int32
	_ = v396
	var v408 int32
	_ = v408
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v470 int32
	_ = v470
	var v481 int32
	_ = v481
	var v489 int32
	_ = v489
	var v499 int32
	_ = v499
	var v506 int32
	_ = v506
	var v517 int32
	_ = v517
	var v525 int32
	_ = v525
	var v535 int32
	_ = v535
	var v542 int32
	_ = v542
	var v553 int32
	_ = v553
	var v563 int32
	_ = v563
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v624 int32
	_ = v624
	var v638 int32
	_ = v638
	var v648 int32
	_ = v648
	var v658 int32
	_ = v658
	var v668 int32
	_ = v668
	var v682 int32
	_ = v682
	var v692 int32
	_ = v692
	var v702 int32
	_ = v702
	var v712 int32
	_ = v712
	var v725 int32
	_ = v725
	var v738 int32
	_ = v738
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v770 int32
	_ = v770
	var v771, v771__h uint64
	_, _ = v771, v771__h
	var v774 int32
	_ = v774
	var v775, v775__h uint64
	_, _ = v775, v775__h
	var v778 int32
	_ = v778
	var v779, v779__h uint64
	_, _ = v779, v779__h
	var v782 int32
	_ = v782
	var v783, v783__h uint64
	_, _ = v783, v783__h
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v836 int32
	_ = v836
	var v845 int32
	_ = v845
	var v847 int32
	_ = v847
	var v854 int32
	_ = v854
	var v856 int32
	_ = v856
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v889 int32
	_ = v889
	var v898 int32
	_ = v898
	var v907 int32
	_ = v907
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v920 int32
	_ = v920
	var v931 int32
	_ = v931
	var v940 int32
	_ = v940
	var v949 int32
	_ = v949
	var v958 int32
	_ = v958
	var v960 int32
	_ = v960
	var v962 int32
	_ = v962
	var v973 int32
	_ = v973
	var v982 int32
	_ = v982
	var v991 int32
	_ = v991
	var v998 int32
	_ = v998
	var v1000 int32
	_ = v1000
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1040 int32
	_ = v1040
	var v1053 int32
	_ = v1053
	var v1062 int32
	_ = v1062
	var v1071 int32
	_ = v1071
	var v1080 int32
	_ = v1080
	var v1093 int32
	_ = v1093
	var v1102 int32
	_ = v1102
	var v1111 int32
	_ = v1111
	var v1120 int32
	_ = v1120
	var v1132 int32
	_ = v1132
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1151 int32
	_ = v1151
	var v1156 int32
	_ = v1156
	var v1158 int32
	_ = v1158
	var v1167 int32
	_ = v1167
	var v1169 int32
	_ = v1169
	var v1177 int32
	_ = v1177
	var v1185 int32
	_ = v1185
	var v1187 int32
	_ = v1187
	var v1194 int32
	_ = v1194
	var v1205 int32
	_ = v1205
	var v1213 int32
	_ = v1213
	var v1223 int32
	_ = v1223
	var v1230 int32
	_ = v1230
	var v1241 int32
	_ = v1241
	var v1249 int32
	_ = v1249
	var v1259 int32
	_ = v1259
	var v1266 int32
	_ = v1266
	var v1277 int32
	_ = v1277
	var v1287 int32
	_ = v1287
	var v1294 int32
	_ = v1294
	var v1295 int32
	_ = v1295
	var v1302 int32
	_ = v1302
	var v1304 int32
	_ = v1304
	var v1316 int32
	_ = v1316
	var v1318 int32
	_ = v1318
	var v1326 int32
	_ = v1326
	var v1328 int32
	_ = v1328
	var v1336 int32
	_ = v1336
	var v1338 int32
	_ = v1338
	var v1348 int32
	_ = v1348
	var v1362 int32
	_ = v1362
	var v1372 int32
	_ = v1372
	var v1382 int32
	_ = v1382
	var v1392 int32
	_ = v1392
	var v1406 int32
	_ = v1406
	var v1416 int32
	_ = v1416
	var v1426 int32
	_ = v1426
	var v1436 int32
	_ = v1436
	var v1449 int32
	_ = v1449
	var v1462 int32
	_ = v1462
	var v1478 int32
	_ = v1478
	var v1479 int32
	_ = v1479
	var v1481 int32
	_ = v1481
	var v1485 int32
	_ = v1485
	var v1486 int32
	_ = v1486
	var v1503 int32
	_ = v1503
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(-173)
	if l0 == int32(0) {
		v1503 = v13
	} else {
		if l2 != 0 {
			v17 = l1
		} else {
			v17 = int32(1)
		}
		if v17 == int32(0) {
			v1503 = v13
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if base.Ui32(int32(63)) < base.Ui32(v21) {
				v1503 = int32(-132)
			} else {
				v24 = int32(0)
				if l1|l2 == v24 {
					v1503 = v24
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v29 = v28 + l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v29
					if base.Ui32(v29) < base.Ui32(v28) {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v32 + int32(1)
					} else {
					}
					v37 = l0 + int32(12)
					if v21 == int32(0) {
						v756 = l1
						v757 = l2
					} else {
						v43 = int32(64) - v21
						if base.Ui32(v43) <= base.Ui32(l2) {
							v45 = int32(-1)
						} else {
							v45 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v45
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
						v53 = v47&v43 | l2&(v49^int32(-1))
						if v53 != 0 {
							base.MemoryCopy(m, v37+v21, l1, v53)
						} else {
						}
						v56 = v53 + v21
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v56
						v58 = l2 - v53
						v59 = l1 + v53
						if v56 != int32(64) {
							v756 = v59
							v757 = v58
						} else {
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 36, 4)))
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 52, 4)))
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v106 = int32(7)
							v108 = base.I32_rotl(v90+v95+(v97&(v98^v99)^v98)-int32(680876936), v106) + v97
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
							v121 = int32(12)
							v123 = base.I32_rotl(v93+v98+(v108&(v97^v99)^v99)-int32(389564586), v121) + v108
							v130 = int32(17)
							v132 = base.I32_rotl(v99+v112+(v123&(v108^v97)^v97)+int32(606105819), v130) + v123
							v139 = int32(22)
							v141 = base.I32_rotl(v97+v110+(v132&(v108^v123)^v108)-int32(1044525330), v139) + v132
							v150 = base.I32_rotl(v87+v108+(v141&(v123^v132)^v123)-int32(176418897), v106) + v141
							v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4)))
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
							v165 = base.I32_rotl(v123+v94+(v150&(v141^v132)^v132)+int32(1200080426), v121) + v150
							v174 = base.I32_rotl(v154+v132+(v165&(v141^v150)^v141)-int32(1473231341), v130) + v165
							v183 = base.I32_rotl(v152+v141+(v174&(v165^v150)^v150)-int32(45705983), v139) + v174
							v192 = base.I32_rotl(v88+v150+(v183&(v174^v165)^v165)+int32(1770035416), v106) + v183
							v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 44, 4)))
							v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 40, 4)))
							v207 = base.I32_rotl(v165+v91+(v192&(v174^v183)^v174)-int32(1958414417), v121) + v192
							v216 = base.I32_rotl(v196+v174+(v207&(v183^v192)^v183)-int32(42063), v130) + v207
							v225 = base.I32_rotl(v194+v183+(v216&(v207^v192)^v192)-int32(1990404162), v139) + v216
							v234 = base.I32_rotl(v89+v192+(v225&(v207^v216)^v207)+int32(1804603682), v106) + v225
							v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 60, 4)))
							v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4)))
							v249 = base.I32_rotl(v207+v92+(v234&(v216^v225)^v216)-int32(40341101), v121) + v234
							v258 = base.I32_rotl(v238+v216+(v249&(v225^v234)^v225)-int32(1502002290), v130) + v249
							v267 = base.I32_rotl(v236+v225+(v258&(v234^v249)^v234)+int32(1236535329), v139) + v258
							v274 = int32(5)
							v276 = base.I32_rotl(v93+v234+((v267^v258)&v249^v258)-int32(165796510), v274) + v267
							v287 = int32(9)
							v289 = base.I32_rotl(v249+v154+((v267^v276)&v258^v267)-int32(1069501632), v287) + v276
							v296 = int32(14)
							v298 = base.I32_rotl(v258+v194+((v289^v276)&v267^v276)+int32(643717713), v296) + v289
							v305 = int32(20)
							v307 = base.I32_rotl(v267+v90+((v298^v289)&v276^v289)-int32(373897302), v305) + v298
							v316 = base.I32_rotl(v94+v276+((v307^v298)&v289^v298)-int32(701558691), v274) + v307
							v329 = base.I32_rotl(v289+v196+((v307^v316)&v298^v307)+int32(38016083), v287) + v316
							v338 = base.I32_rotl(v298+v236+((v329^v316)&v307^v316)-int32(660478335), v296) + v329
							v347 = base.I32_rotl(v307+v87+((v338^v329)&v316^v329)-int32(405537848), v305) + v338
							v356 = base.I32_rotl(v91+v316+((v347^v338)&v329^v338)+int32(568446438), v274) + v347
							v369 = base.I32_rotl(v329+v238+((v347^v356)&v338^v347)-int32(1019803690), v287) + v356
							v378 = base.I32_rotl(v338+v110+((v369^v356)&v347^v356)-int32(187363961), v296) + v369
							v387 = base.I32_rotl(v347+v88+((v378^v369)&v356^v369)+int32(1163531501), v305) + v378
							v396 = base.I32_rotl(v92+v356+((v387^v378)&v369^v378)-int32(1444681467), v274) + v387
							v408 = base.I32_rotl(v369+v112+((v387^v396)&v378^v387)-int32(51403784), v287) + v396
							v417 = base.I32_rotl(v378+v152+((v408^v396)&v387^v396)+int32(1735328473), v296) + v408
							v418 = v417 ^ v408
							v427 = base.I32_rotl(v387+v89+(v418&v396^v408)-int32(1926607734), v305) + v417
							v432 = int32(4)
							v434 = base.I32_rotl(v94+v396+(v418^v427)-int32(378558), v432) + v427
							v443 = int32(11)
							v445 = base.I32_rotl(v408+v88+(v427^v417^v434)-int32(2022574463), v443) + v434
							v451 = int32(16)
							v453 = base.I32_rotl(v417+v194+(v445^(v427^v434))+int32(1839030562), v451) + v445
							v461 = int32(23)
							v463 = base.I32_rotl(v427+v238+(v445^v434^v453)-int32(35309556), v461) + v453
							v470 = base.I32_rotl(v93+v434+(v453^v445^v463)-int32(1530992060), v432) + v463
							v481 = base.I32_rotl(v445+v87+(v463^v453^v470)+int32(1272893353), v443) + v470
							v489 = base.I32_rotl(v453+v152+(v481^(v463^v470))-int32(155497632), v451) + v481
							v499 = base.I32_rotl(v463+v196+(v481^v470^v489)-int32(1094730640), v461) + v489
							v506 = base.I32_rotl(v92+v470+(v489^v481^v499)+int32(681279174), v432) + v499
							v517 = base.I32_rotl(v481+v90+(v499^v489^v506)-int32(358537222), v443) + v506
							v525 = base.I32_rotl(v489+v110+(v517^(v499^v506))-int32(722521979), v451) + v517
							v535 = base.I32_rotl(v499+v154+(v517^v506^v525)+int32(76029189), v461) + v525
							v542 = base.I32_rotl(v91+v506+(v525^v517^v535)-int32(640364487), v432) + v535
							v553 = base.I32_rotl(v517+v89+(v535^v525^v542)-int32(421815835), v443) + v542
							v563 = base.I32_rotl(v525+v236+(v535^v542^v553)+int32(530742520), v451) + v553
							v570 = base.I32_rotl(v535+v112+(v553^v542^v563)-int32(995338651), v461) + v563
							v571 = int32(-1)
							v578 = int32(6)
							v580 = base.I32_rotl(v90+v542+(v570|(v553^v571)^v563)-int32(198630844), v578) + v570
							v592 = int32(10)
							v594 = base.I32_rotl(v553+v152+(v580|(v563^v571)^v570)+int32(1126891415), v592) + v580
							v602 = int32(15)
							v604 = base.I32_rotl(v563+v238+(v594|(v570^v571)^v580)-int32(1416354905), v602) + v594
							v612 = int32(21)
							v614 = base.I32_rotl(v570+v94+(v604|(v580^v571)^v594)-int32(57434055), v612) + v604
							v624 = base.I32_rotl(v89+v580+(v614|(v594^v571)^v604)+int32(1700485571), v578) + v614
							v638 = base.I32_rotl(v594+v110+(v624|(v604^v571)^v614)-int32(1894986606), v592) + v624
							v648 = base.I32_rotl(v604+v196+(v638|(v614^v571)^v624)-int32(1051523), v602) + v638
							v658 = base.I32_rotl(v614+v93+(v648|(v624^v571)^v638)-int32(2054922799), v612) + v648
							v668 = base.I32_rotl(v88+v624+(v658|(v638^v571)^v648)+int32(1873313359), v578) + v658
							v682 = base.I32_rotl(v638+v236+(v668|(v648^v571)^v658)-int32(30611744), v592) + v668
							v692 = base.I32_rotl(v648+v154+(v682|(v658^v571)^v668)-int32(1560198380), v602) + v682
							v702 = base.I32_rotl(v658+v92+(v692|(v668^v571)^v682)+int32(1309151649), v612) + v692
							v712 = base.I32_rotl(v87+v668+(v702|(v682^v571)^v692)-int32(145523070), v578) + v702
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v712 + v95
							v725 = base.I32_rotl(v682+v194+(v712|(v692^v571)^v702)-int32(1120210379), v592) + v712
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v98 + v725
							v738 = base.I32_rotl(v692+v112+(v725|(v702^v571)^v712)+int32(718787259), v602) + v725
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v99 + v738
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v738 + v97 + base.I32_rotl(v702+v91+(v738|(v712^v571)^v725)-int32(343485551), v612)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
							v756 = v59
							v757 = v58
						}
					}
					if base.Ui32(int32(64)) <= base.Ui32(v757) {
						v763 = v756
						v764 = v757
						for {
							v770 = int32(48)
							v774 = int32(32)
							v778 = int32(16)
							v782 = int32(0)
							base.Simd_p_fx23(m, v763, v37)
							v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
							v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 4)))
							v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 4)))
							v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 36, 4)))
							v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 52, 4)))
							v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
							v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
							v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
							v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
							v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
							v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v830 = int32(7)
							v832 = base.I32_rotl(v814+v819+(v821&(v822^v823)^v822)-int32(680876936), v830) + v821
							v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
							v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
							v845 = int32(12)
							v847 = base.I32_rotl(v817+v822+(v832&(v821^v823)^v823)-int32(389564586), v845) + v832
							v854 = int32(17)
							v856 = base.I32_rotl(v823+v836+(v847&(v832^v821)^v821)+int32(606105819), v854) + v847
							v863 = int32(22)
							v865 = base.I32_rotl(v821+v834+(v856&(v832^v847)^v832)-int32(1044525330), v863) + v856
							v874 = base.I32_rotl(v811+v832+(v865&(v847^v856)^v847)-int32(176418897), v830) + v865
							v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4)))
							v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
							v889 = base.I32_rotl(v847+v818+(v874&(v865^v856)^v856)+int32(1200080426), v845) + v874
							v898 = base.I32_rotl(v878+v856+(v889&(v865^v874)^v865)-int32(1473231341), v854) + v889
							v907 = base.I32_rotl(v876+v865+(v898&(v889^v874)^v874)-int32(45705983), v863) + v898
							v916 = base.I32_rotl(v812+v874+(v907&(v898^v889)^v889)+int32(1770035416), v830) + v907
							v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 44, 4)))
							v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 40, 4)))
							v931 = base.I32_rotl(v889+v815+(v916&(v898^v907)^v898)-int32(1958414417), v845) + v916
							v940 = base.I32_rotl(v920+v898+(v931&(v907^v916)^v907)-int32(42063), v854) + v931
							v949 = base.I32_rotl(v918+v907+(v940&(v931^v916)^v916)-int32(1990404162), v863) + v940
							v958 = base.I32_rotl(v813+v916+(v949&(v931^v940)^v931)+int32(1804603682), v830) + v949
							v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 60, 4)))
							v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4)))
							v973 = base.I32_rotl(v931+v816+(v958&(v940^v949)^v940)-int32(40341101), v845) + v958
							v982 = base.I32_rotl(v962+v940+(v973&(v949^v958)^v949)-int32(1502002290), v854) + v973
							v991 = base.I32_rotl(v960+v949+(v982&(v958^v973)^v958)+int32(1236535329), v863) + v982
							v998 = int32(5)
							v1000 = base.I32_rotl(v817+v958+((v991^v982)&v973^v982)-int32(165796510), v998) + v991
							v1011 = int32(9)
							v1013 = base.I32_rotl(v973+v878+((v991^v1000)&v982^v991)-int32(1069501632), v1011) + v1000
							v1020 = int32(14)
							v1022 = base.I32_rotl(v982+v918+((v1013^v1000)&v991^v1000)+int32(643717713), v1020) + v1013
							v1029 = int32(20)
							v1031 = base.I32_rotl(v991+v814+((v1022^v1013)&v1000^v1013)-int32(373897302), v1029) + v1022
							v1040 = base.I32_rotl(v818+v1000+((v1031^v1022)&v1013^v1022)-int32(701558691), v998) + v1031
							v1053 = base.I32_rotl(v1013+v920+((v1031^v1040)&v1022^v1031)+int32(38016083), v1011) + v1040
							v1062 = base.I32_rotl(v1022+v960+((v1053^v1040)&v1031^v1040)-int32(660478335), v1020) + v1053
							v1071 = base.I32_rotl(v1031+v811+((v1062^v1053)&v1040^v1053)-int32(405537848), v1029) + v1062
							v1080 = base.I32_rotl(v815+v1040+((v1071^v1062)&v1053^v1062)+int32(568446438), v998) + v1071
							v1093 = base.I32_rotl(v1053+v962+((v1071^v1080)&v1062^v1071)-int32(1019803690), v1011) + v1080
							v1102 = base.I32_rotl(v1062+v834+((v1093^v1080)&v1071^v1080)-int32(187363961), v1020) + v1093
							v1111 = base.I32_rotl(v1071+v812+((v1102^v1093)&v1080^v1093)+int32(1163531501), v1029) + v1102
							v1120 = base.I32_rotl(v816+v1080+((v1111^v1102)&v1093^v1102)-int32(1444681467), v998) + v1111
							v1132 = base.I32_rotl(v1093+v836+((v1111^v1120)&v1102^v1111)-int32(51403784), v1011) + v1120
							v1141 = base.I32_rotl(v1102+v876+((v1132^v1120)&v1111^v1120)+int32(1735328473), v1020) + v1132
							v1142 = v1141 ^ v1132
							v1151 = base.I32_rotl(v1111+v813+(v1142&v1120^v1132)-int32(1926607734), v1029) + v1141
							v1156 = int32(4)
							v1158 = base.I32_rotl(v818+v1120+(v1142^v1151)-int32(378558), v1156) + v1151
							v1167 = int32(11)
							v1169 = base.I32_rotl(v1132+v812+(v1151^v1141^v1158)-int32(2022574463), v1167) + v1158
							v1177 = base.I32_rotl(v1141+v918+(v1169^(v1151^v1158))+int32(1839030562), v778) + v1169
							v1185 = int32(23)
							v1187 = base.I32_rotl(v1151+v962+(v1169^v1158^v1177)-int32(35309556), v1185) + v1177
							v1194 = base.I32_rotl(v817+v1158+(v1177^v1169^v1187)-int32(1530992060), v1156) + v1187
							v1205 = base.I32_rotl(v1169+v811+(v1187^v1177^v1194)+int32(1272893353), v1167) + v1194
							v1213 = base.I32_rotl(v1177+v876+(v1205^(v1187^v1194))-int32(155497632), v778) + v1205
							v1223 = base.I32_rotl(v1187+v920+(v1205^v1194^v1213)-int32(1094730640), v1185) + v1213
							v1230 = base.I32_rotl(v816+v1194+(v1213^v1205^v1223)+int32(681279174), v1156) + v1223
							v1241 = base.I32_rotl(v1205+v814+(v1223^v1213^v1230)-int32(358537222), v1167) + v1230
							v1249 = base.I32_rotl(v1213+v834+(v1241^(v1223^v1230))-int32(722521979), v778) + v1241
							v1259 = base.I32_rotl(v1223+v878+(v1241^v1230^v1249)+int32(76029189), v1185) + v1249
							v1266 = base.I32_rotl(v815+v1230+(v1249^v1241^v1259)-int32(640364487), v1156) + v1259
							v1277 = base.I32_rotl(v1241+v813+(v1259^v1249^v1266)-int32(421815835), v1167) + v1266
							v1287 = base.I32_rotl(v1249+v960+(v1259^v1266^v1277)+int32(530742520), v778) + v1277
							v1294 = base.I32_rotl(v1259+v836+(v1277^v1266^v1287)-int32(995338651), v1185) + v1287
							v1295 = int32(-1)
							v1302 = int32(6)
							v1304 = base.I32_rotl(v814+v1266+(v1294|(v1277^v1295)^v1287)-int32(198630844), v1302) + v1294
							v1316 = int32(10)
							v1318 = base.I32_rotl(v1277+v876+(v1304|(v1287^v1295)^v1294)+int32(1126891415), v1316) + v1304
							v1326 = int32(15)
							v1328 = base.I32_rotl(v1287+v962+(v1318|(v1294^v1295)^v1304)-int32(1416354905), v1326) + v1318
							v1336 = int32(21)
							v1338 = base.I32_rotl(v1294+v818+(v1328|(v1304^v1295)^v1318)-int32(57434055), v1336) + v1328
							v1348 = base.I32_rotl(v813+v1304+(v1338|(v1318^v1295)^v1328)+int32(1700485571), v1302) + v1338
							v1362 = base.I32_rotl(v1318+v834+(v1348|(v1328^v1295)^v1338)-int32(1894986606), v1316) + v1348
							v1372 = base.I32_rotl(v1328+v920+(v1362|(v1338^v1295)^v1348)-int32(1051523), v1326) + v1362
							v1382 = base.I32_rotl(v1338+v817+(v1372|(v1348^v1295)^v1362)-int32(2054922799), v1336) + v1372
							v1392 = base.I32_rotl(v812+v1348+(v1382|(v1362^v1295)^v1372)+int32(1873313359), v1302) + v1382
							v1406 = base.I32_rotl(v1362+v960+(v1392|(v1372^v1295)^v1382)-int32(30611744), v1316) + v1392
							v1416 = base.I32_rotl(v1372+v878+(v1406|(v1382^v1295)^v1392)-int32(1560198380), v1326) + v1406
							v1426 = base.I32_rotl(v1382+v816+(v1416|(v1392^v1295)^v1406)+int32(1309151649), v1336) + v1416
							v1436 = base.I32_rotl(v811+v1392+(v1426|(v1406^v1295)^v1416)-int32(145523070), v1302) + v1426
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v1436 + v819
							v1449 = base.I32_rotl(v1406+v918+(v1436|(v1416^v1295)^v1426)-int32(1120210379), v1316) + v1436
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v822 + v1449
							v1462 = base.I32_rotl(v1416+v836+(v1449|(v1426^v1295)^v1436)+int32(718787259), v1326) + v1449
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v823 + v1462
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v1462 + v821 + base.I32_rotl(v1426+v815+(v1462|(v1436^v1295)^v1449)-int32(343485551), v1336)
							v1478 = int32(-64)
							v1479 = v763 - v1478
							v1481 = v764 + v1478
							if base.Ui32(int32(63)) < base.Ui32(v1481) {
								v763 = v1479
								v764 = v1481
								continue
							} else {
								break
							}
							break
						}
						v1485 = v1479
						v1486 = v1481
					} else {
						v1485 = v756
						v1486 = v757
					}
					if v1486 == int32(0) {
						v1503 = v24
					} else {
						if v1486 != 0 {
							base.MemoryCopy(m, v37, v1485, v1486)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1486
						v1503 = v24
					}
				}
			}
		}
	}
	m.G0 = v11 + int32(16)
	return v1503
}
func F_wc_OBJ_sn2nid(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	v5 = int32(-2180)
	goto L1
L1:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18531584))), 0, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v12 == int32(0) {
		v35 = v11
		v36 = v12
		goto L4
	} else {
		goto L5
	}
L2:
	;
	return int32(0)
L3:
	;
	if v36-v35 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	goto L3
L5:
	;
	if v11 != v12 {
		v35 = v11
		v36 = v12
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v16 = int32(1)
	v20 = l0 + v16
	v21 = v8 + v16
	goto L7
L7:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v25 == int32(0) {
		v35 = v24
		v36 = v25
		goto L4
	} else {
		goto L9
	}
L8:
	;
	v35 = v24
	v36 = v25
	goto L4
L9:
	;
	v28 = int32(1)
	if v24 == v25 {
		v20 = v20 + v28
		v21 = v21 + v28
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18531572))), 0, 4)))
	return v42
L12:
	;
	goto L13
L13:
	;
	v45 = v5 + int32(20)
	if v45 != 0 {
		v5 = v45
		goto L1
	} else {
		goto L14
	}
L14:
	;
	goto L2
}
func F_wc_PBKDF1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v9 = int32(0)
	v12 = F_wc_PBKDF1_ex(m, l0, l6, v9, v9, l1, l2, l3, l4, l5, l7, v9)
	return v12
}
func F_wc_PemGetHeaderFooter(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	switch l0 {
	case 0, 6, 17, 42:
		if l1 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(15940864)
		} else {
		}
		v8 = int32(0)
		if l2 == v8 {
			v100 = v8
		} else {
			v97 = v8
			v98 = int32(15940896)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v98
			v100 = v97
		}
		v101 = v100
	case 1, 13:
		if l1 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(15941280)
		} else {
		}
		v50 = int32(0)
		if l2 == v50 {
			v100 = v50
		} else {
			v97 = v50
			v98 = int32(15941312)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v98
			v100 = v97
		}
		v101 = v100
	default:
		v101 = int32(-173)
	case 3:
		if l1 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(15940992)
		} else {
		}
		v22 = int32(0)
		if l2 == v22 {
			v100 = v22
		} else {
			v97 = v22
			v98 = int32(15941024)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v98
			v100 = v97
		}
		v101 = v100
	case 5:
		if l1 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(15940928)
		} else {
		}
		v15 = int32(0)
		if l2 == v15 {
			v100 = v15
		} else {
			v97 = v15
			v98 = int32(15940960)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v98
			v100 = v97
		}
		v101 = v100
	case 7, 12:
		if l1 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(15941152)
		} else {
		}
		v36 = int32(0)
		if l2 == v36 {
			v100 = v36
		} else {
			v97 = v36
			v98 = int32(15941184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v98
			v100 = v97
		}
		v101 = v100
	case 14, 16:
		if l1 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(15941424)
		} else {
		}
		v64 = int32(0)
		if l2 == v64 {
			v100 = v64
		} else {
			v97 = v64
			v98 = int32(15941456)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v98
			v100 = v97
		}
		v101 = v100
	case 15:
		if l1 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(15941488)
		} else {
		}
		v71 = int32(0)
		if l2 == v71 {
			v100 = v71
		} else {
			v97 = v71
			v98 = int32(15941520)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v98
			v100 = v97
		}
		v101 = v100
	case 18, 19:
		if l1 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(15941344)
		} else {
		}
		v57 = int32(0)
		if l2 == v57 {
			v100 = v57
		} else {
			v97 = v57
			v98 = int32(15941392)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v98
			v100 = v97
		}
		v101 = v100
	case 22, 25:
		if l1 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(15941552)
		} else {
		}
		v78 = int32(0)
		if l2 == v78 {
			v100 = v78
		} else {
			v97 = v78
			v98 = int32(15941584)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v98
			v100 = v97
		}
		v101 = v100
	case 23:
		if l1 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(15941616)
		} else {
		}
		v85 = int32(0)
		if l2 == v85 {
			v100 = v85
		} else {
			v97 = v85
			v98 = int32(15941664)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v98
			v100 = v97
		}
		v101 = v100
	case 26:
		if l1 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(15941056)
		} else {
		}
		v29 = int32(0)
		if l2 == v29 {
			v100 = v29
		} else {
			v97 = v29
			v98 = int32(15941104)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v98
			v100 = v97
		}
		v101 = v100
	case 41:
		if l1 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(15941216)
		} else {
		}
		v43 = int32(0)
		if l2 == v43 {
			v100 = v43
		} else {
			v97 = v43
			v98 = int32(15941248)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v98
			v100 = v97
		}
		v101 = v100
	case 44:
		if l1 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(15941712)
		} else {
		}
		v92 = int32(0)
		if l2 == v92 {
			v100 = v92
		} else {
			v97 = v92
			v98 = int32(15941760)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v98
			v100 = v97
		}
		v101 = v100
	}
	return v101
}
func F_wc_RsaKeyToDer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(224)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v4
	v13 = int32(-173)
	if l0 == v4 {
		v77 = v13
		v78 = v4
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16488, 4)))
		if v18 != int32(1) {
			v77 = v13
			v78 = int32(0)
		} else {
			v22 = v9 + int32(16)
			base.MemoryFill(m, v22, int32(0), int32(200))
			v26 = int32(8)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 1))) = uint8(v26)
			v28 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 1))) = uint8(v28)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 1))) = uint8(v26)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v26)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 1))) = uint8(v26)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 1))) = uint8(v26)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 1))) = uint8(v26)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 192, 1))) = uint8(v26)
			v42 = int32(18536608)
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4))) = l0 + v43
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = l0 + v46
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4))) = l0 + v49
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = l0 + v52
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 4))) = l0 + v55
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 164, 4))) = l0 + v58
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 212, 1))) = uint8(v26)
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 4))) = l0 + v63
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 204, 4))) = l0 + v66
			v75 = F_SizeASN_Items(m, int32(15942032), v22, int32(10), v9+int32(12))
			mBase = m.M
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			v77 = v75
			v78 = v76
		}
	}
	if base.Ui32(l2) < base.Ui32(v78) {
		v82 = int32(-173)
	} else {
		v82 = int32(0)
	}
	if v77 != 0 {
		v83 = v77
	} else {
		v83 = v82
	}
	if l1 != 0 {
		v84 = v83
	} else {
		v84 = v77
	}
	if l1 == int32(0) {
	} else {
		if v84 != 0 {
		} else {
			v91 = F_SetASN_Items(m, int32(15942032), v9+int32(16), int32(10), l1)
			mBase = m.M
		}
	}
	m.G0 = v9 + int32(224)
	if v84 != 0 {
		v95 = v84
	} else {
		v95 = v78
	}
	return v95
}
func F_wc_RsaSSL_Sign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v9 = int32(0)
	v15 = F_RsaPublicEncryptEx(m, l0, l1, l2, l3, l4, int32(2), int32(1), v9, v9, v9, v9, v9, v9, l5)
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		return v15
	}
}
func F_wc_RsaSSL_VerifyInline(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	if l3 == int32(0) {
		return int32(-173)
	} else {
		v9 = int32(1)
		v11 = int32(0)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16500, 4)))
		v18 = F_RsaPrivateDecryptEx(m, l0, l1, l0, l1, l2, l3, v9, v9, v11, v11, v11, v11, v11, v11, v17)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			return v18
		}
	}
}
func F_wc_SetTimeCb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998076, 0, 4))) = l0
	return int32(0)
}
func F_wc_Sha224Final(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	var v70 int32
	_ = v70
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	var v97 int32
	_ = v97
	var v98, v98__h uint64
	_, _ = v98, v98__h
	var v106, v106__h uint64
	_, _ = v106, v106__h
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v112 int32
	_ = v112
	v4 = int32(-173)
	if l0 == int32(0) {
		v112 = v4
	} else {
		if l1 == int32(0) {
			v112 = v4
		} else {
			v9 = F_Sha256Final(m, l0)
			mBase = m.M
			if v9 != 0 {
				v112 = v9
			} else {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v11 = int32(16)
				v14 = int32(-16711936)
				v16 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v10^base.I32_rotr(v10, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v10, v16)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v22^base.I32_rotr(v22, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v22, v16)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v34^base.I32_rotr(v34, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v34, v16)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v46^base.I32_rotr(v46, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v46, v16)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v58^base.I32_rotr(v58, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v58, v16)
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v70^base.I32_rotr(v70, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v70, v16)
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v92 = int32(base.Ui32((v82^base.I32_rotr(v82, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v82, v16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v92
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v92
				v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v95
				v97 = int32(0)
				base.Simd_p_fx0(m, l0, l1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v97
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
				v106, v106__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
				base.Simd_p_v128_store(m, l0, v97, v106, v106__h)
				v109, v109__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
				base.Simd_p_v128_store(m, l0, v11, v109, v109__h)
				v112 = v97
			}
		}
	}
	return v112
}
func F_wc_Sha256FinalRaw(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v113 int32
	_ = v113
	v10 = int32(-173)
	if l0 == int32(0) {
		v113 = v10
	} else {
		if l1 == int32(0) {
			v113 = v10
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v23 = int32(16)
			v26 = int32(-16711936)
			v28 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(base.Ui32((v22^base.I32_rotr(v22, v23))&v26)>>(uint(v28)%32)) ^ base.I32_rotr(v22, v28)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(base.Ui32((v21^base.I32_rotr(v21, v23))&v26)>>(uint(v28)%32)) ^ base.I32_rotr(v21, v28)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(base.Ui32((v20^base.I32_rotr(v20, v23))&v26)>>(uint(v28)%32)) ^ base.I32_rotr(v20, v28)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(base.Ui32((v19^base.I32_rotr(v19, v23))&v26)>>(uint(v28)%32)) ^ base.I32_rotr(v19, v28)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(base.Ui32((v18^base.I32_rotr(v18, v23))&v26)>>(uint(v28)%32)) ^ base.I32_rotr(v18, v28)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(base.Ui32((v17^base.I32_rotr(v17, v23))&v26)>>(uint(v28)%32)) ^ base.I32_rotr(v17, v28)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(base.Ui32((v16^base.I32_rotr(v16, v23))&v26)>>(uint(v28)%32)) ^ base.I32_rotr(v16, v28)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(base.Ui32((v15^base.I32_rotr(v15, v23))&v26)>>(uint(v28)%32)) ^ base.I32_rotr(v15, v28)
			v113 = int32(0)
		}
	}
	return v113
}
func F_wc_Sha256Transform(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v30 int32
	_ = v30
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v34 int32
	_ = v34
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v38 int32
	_ = v38
	var v39, v39__h uint64
	_, _ = v39, v39__h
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413, v413__h uint64
	_, _ = v413, v413__h
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v421, v421__h uint64
	_, _ = v421, v421__h
	var v424 int32
	_ = v424
	var v425, v425__h uint64
	_, _ = v425, v425__h
	var v433, v433__h uint64
	_, _ = v433, v433__h
	var v440 int32
	_ = v440
	v4 = int32(-173)
	if l0 == int32(0) {
		v440 = v4
	} else {
		if l1 == int32(0) {
			v440 = v4
		} else {
			v9 = int32(0)
			v22 = m.G0
			v24 = v22 - int32(256)
			m.G0 = v24
			v30 = int32(16)
			v34 = int32(32)
			v38 = int32(48)
			base.Simd_p_fx637(m, l1, v24)
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v61 = v9
			for {
				v65 = v61 + v24
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(36))), 0, 4)))
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(56))), 0, 4)))
				v85 = int32(4)
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v85)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65-int32(-64))), 0, 4))) = v68 + (v71 + (base.I32_rotl(v74, int32(15)) ^ base.I32_rotl(v74, int32(13)) ^ int32(base.Ui32(v74)>>(uint(int32(10))%32)))) + (base.I32_rotl(v87, int32(25)) ^ base.I32_rotl(v87, int32(14)) ^ int32(base.Ui32(v87)>>(uint(int32(3))%32)))
				v99 = v61 + v85
				if v99 != int32(192) {
					v61 = v99
					continue
				} else {
					break
				}
				break
			}
			v105 = v49
			v106 = v45
			v107 = v42
			v108 = v43
			v109 = v44
			v110 = v46
			v111 = v47
			v112 = v48
			v117 = int32(0)
			v118 = int32(-8)
			for {
				v119 = v24 + v117
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(15989328))), 0, 4)))
				v124 = int32(26)
				v126 = int32(21)
				v129 = int32(7)
				v138 = v120 + (v123 + (base.I32_rotl(v106, v124) ^ base.I32_rotl(v106, v126) ^ base.I32_rotl(v106, v129) + v107)) + ((v108^v109)&v106 ^ v108)
				v139 = int32(30)
				v141 = int32(19)
				v144 = int32(10)
				v152 = v138 + (base.I32_rotl(v105, v139) ^ base.I32_rotl(v105, v141) ^ base.I32_rotl(v105, v144)) + ((v105|v112)&v111 | v105&v112)
				v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(4))), 0, 4)))
				v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(15989332))), 0, 4)))
				v172 = v110 + v138
				v187 = v168 + (v171 + (v172&(v106^v109) ^ v109 + v108) + (base.I32_rotl(v172, v124) ^ base.I32_rotl(v172, v126) ^ base.I32_rotl(v172, v129)))
				v188 = base.I32_rotl(v152, v139) ^ base.I32_rotl(v152, v141) ^ base.I32_rotl(v152, v144) + ((v105|v152)&v112 | v105&v152) + v187
				v202 = int32(8)
				v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v202)), 0, 4)))
				v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(15989336))), 0, 4)))
				v210 = v111 + v187
				v223 = v204 + (v207 + v109) + (v210&(v106^v172) ^ v106) + (base.I32_rotl(v210, v124) ^ base.I32_rotl(v210, v126) ^ base.I32_rotl(v210, v129))
				v224 = base.I32_rotl(v188, v139) ^ base.I32_rotl(v188, v141) ^ base.I32_rotl(v188, v144) + ((v152|v188)&v105 | v152&v188) + v223
				v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(12))), 0, 4)))
				v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(15989340))), 0, 4)))
				v246 = v112 + v223
				v259 = v240 + (v243 + v106) + (v246&(v172^v210) ^ v172) + (base.I32_rotl(v246, v124) ^ base.I32_rotl(v246, v126) ^ base.I32_rotl(v246, v129))
				v260 = base.I32_rotl(v224, v139) ^ base.I32_rotl(v224, v141) ^ base.I32_rotl(v224, v144) + ((v188|v224)&v152 | v188&v224) + v259
				v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(16))), 0, 4)))
				v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(15989344))), 0, 4)))
				v282 = v105 + v259
				v295 = v276 + (v279 + v172) + (v282&(v210^v246) ^ v210) + (base.I32_rotl(v282, v124) ^ base.I32_rotl(v282, v126) ^ base.I32_rotl(v282, v129))
				v296 = base.I32_rotl(v260, v139) ^ base.I32_rotl(v260, v141) ^ base.I32_rotl(v260, v144) + ((v260|v224)&v188 | v260&v224) + v295
				v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(20))), 0, 4)))
				v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(15989348))), 0, 4)))
				v318 = v152 + v295
				v331 = v312 + (v315 + v210) + (v318&(v282^v246) ^ v246) + (base.I32_rotl(v318, v124) ^ base.I32_rotl(v318, v126) ^ base.I32_rotl(v318, v129))
				v332 = base.I32_rotl(v296, v139) ^ base.I32_rotl(v296, v141) ^ base.I32_rotl(v296, v144) + ((v260|v296)&v224 | v260&v296) + v331
				v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(24))), 0, 4)))
				v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(15989352))), 0, 4)))
				v354 = v188 + v331
				v367 = v348 + (v351 + v246) + (v354&(v282^v318) ^ v282) + (base.I32_rotl(v354, v124) ^ base.I32_rotl(v354, v126) ^ base.I32_rotl(v354, v129))
				v368 = base.I32_rotl(v332, v139) ^ base.I32_rotl(v332, v141) ^ base.I32_rotl(v332, v144) + ((v296|v332)&v260 | v296&v332) + v367
				v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(28))), 0, 4)))
				v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(15989356))), 0, 4)))
				v390 = v224 + v367
				v403 = v384 + (v387 + v282) + (v390&(v318^v354) ^ v318) + (base.I32_rotl(v390, v124) ^ base.I32_rotl(v390, v126) ^ base.I32_rotl(v390, v129))
				v404 = base.I32_rotl(v368, v139) ^ base.I32_rotl(v368, v141) ^ base.I32_rotl(v368, v144) + ((v332|v368)&v296 | v332&v368) + v403
				v405 = v260 + v403
				v409 = v118 + v202
				if base.Ui32(v409) < base.Ui32(int32(56)) {
					v105 = v404
					v106 = v405
					v107 = v318
					v108 = v354
					v109 = v390
					v110 = v296
					v111 = v332
					v112 = v368
					v117 = v117 + int32(32)
					v118 = v409
					continue
				} else {
					break
				}
				break
			}
			v412 = int32(0)
			v415 = int32(1)
			v417 = int32(2)
			v419 = int32(3)
			v424 = int32(16)
			__sv4, __sv4__h = base.Simd_p_i32x4_splat(v404)
			__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v415, v368)
			__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v417, v332)
			__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v419, v296)
			__sv8, __sv8__h = base.Simd_p_i32x4_splat(v405)
			__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v415, v390)
			__sv6, __sv6__h = base.Simd_p_i32x4_replace_lane(__sv7, __sv7__h, v417, v354)
			__sv5, __sv5__h = base.Simd_p_i32x4_replace_lane(__sv6, __sv6__h, v419, v318)
			base.Simd_p_fx638(m, l0, __sv1, __sv1__h, __sv5, __sv5__h)
			m.G0 = v24 + int32(256)
			v440 = int32(0)
		}
	}
	return v440
}
func F_wc_Sha384Final(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14 int32
	_ = v14
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18 int32
	_ = v18
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v40 int32
	_ = v40
	v4 = int32(-173)
	if l0 == int32(0) {
		v40 = v4
	} else {
		if l1 == int32(0) {
			v40 = v4
		} else {
			v9 = F_Sha512Final(m, l0)
			mBase = m.M
			if v9 != 0 {
				v40 = v9
			} else {
				v10 = int32(32)
				v14 = int32(16)
				v18 = int32(0)
				v22, v22__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
				v25, v25__h = 0x67332667ffc00b31, 0x8eb44a8768581511
				v28, v28__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
				v31, v31__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
				base.Simd_p_fx290(m, l0, l1, v22, v22__h, v25, v25__h, v28, v28__h, v31, v31__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v18
				v37, v37__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(200), v37, v37__h)
				v40 = v18
			}
		}
	}
	return v40
}
func F_wc_Sha512Hash(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v54 int32
	_ = v54
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v58 int32
	_ = v58
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v62 int32
	_ = v62
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(224)
	m.G0 = v8
	if v8 == v4 {
		v37 = int32(-173)
	} else {
		v17 = int32(0)
		base.MemoryFill(m, v8-int32(-64), v17, int32(160))
		v20, v20__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
		base.Simd_p_v128_store(m, v8, int32(48), v20, v20__h)
		v23, v23__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
		base.Simd_p_v128_store(m, v8, int32(32), v23, v23__h)
		v26, v26__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
		base.Simd_p_v128_store(m, v8, int32(16), v26, v26__h)
		v29, v29__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
		base.Simd_p_v128_store(m, v8, v17, v29, v29__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 4))) = v4
		v33, v33__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v8, int32(200), v33, v33__h)
		v37 = v17
	}
	if v37 == int32(0) {
		v40 = F_wc_Sha512Update(m, v8, l0, l1)
		mBase = m.M
		if v40 == int32(0) {
			v44 = int32(-173)
			if v8 == int32(0) {
				v84 = v44
			} else {
				if l2 == int32(0) {
					v84 = v44
				} else {
					v49 = F_Sha512Final(m, v8)
					mBase = m.M
					if v49 != 0 {
						v84 = v49
					} else {
						v50 = int32(48)
						v54 = int32(32)
						v58 = int32(16)
						v62 = int32(0)
						v66, v66__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
						v69, v69__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
						v72, v72__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
						v75, v75__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
						base.Simd_p_fx122(m, v8, l2, v66, v66__h, v69, v69__h, v72, v72__h, v75, v75__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = v62
						v81, v81__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v8, int32(200), v81, v81__h)
						v84 = v62
					}
				}
			}
			v85 = v84
		} else {
			v85 = v40
		}
		if v8 != 0 {
			v88 = base.AtomicFence(m)
			v90 = v8 & int32(3)
			if v90 == int32(0) {
				base.MemoryFill(m, v8, int32(0), int32(224))
			} else {
				v97 = int32(4) - v90
				if v97 != 0 {
					base.MemoryFill(m, v8, int32(0), v97)
				} else {
				}
				v100 = v8 + v97
				v101 = int32(0)
				base.MemoryFill(m, v100, v101, int32(220))
				if v90 == v101 {
				} else {
					if v90 == int32(0) {
					} else {
						base.MemoryFill(m, v100+int32(220), int32(0), v90)
					}
				}
			}
			v114 = base.AtomicFence(m)
		} else {
		}
		v118 = v85
	} else {
		v118 = v37
	}
	m.G0 = v8 + int32(224)
	return v118
}
func F_wc_Tls13_HKDF_Expand_Label_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	v2 = l1
	v10 = l9
	v17 = m.G0
	v19 = v17 - int32(112)
	m.G0 = v19
	v22 = l5 + l7
	if base.Ui32(v22+v10+int32(4)) <= base.Ui32(int32(111)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2, 1))) = uint8(v22)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))) = uint8(v2)
	v31 = int32(base.Ui32(v2) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v31)
	if l5 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v232 = int32(-132)
	goto L3
L3:
	;
	m.G0 = v19 + int32(112)
	return v232
L4:
	;
	if l5 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v39 = int32(3)
	goto L6
L6:
	;
	if l7 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	base.MemoryCopy(m, v19|int32(3), l4, l5)
	goto L9
L8:
	;
	goto L9
L9:
	;
	v39 = l5 + int32(3)
	goto L6
L10:
	;
	if l7 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v43 = v39
	goto L12
L12:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v19)), 0, 1))) = uint8(v10)
	v47 = v43 + int32(1)
	if v10 != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	base.MemoryCopy(m, v39+v19, l6, l7)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v43 = v39 + l7
	goto L12
L16:
	;
	if v10 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v51 = v47
	goto L18
L18:
	;
	v54, v54__h = 0x0, 0x0
	v57 = m.G0
	v59 = v57 - int32(656)
	m.G0 = v59
	v61 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 15, 1))) = uint8(v61)
	v63 = int32(-173)
	v65 = l10 - int32(3)
	if base.Ui32(int32(5)) < base.Ui32(v65) {
		v203 = v63
		goto L23
	} else {
		goto L24
	}
L19:
	;
	base.MemoryCopy(m, v47+v19, l8, v10)
	goto L21
L20:
	;
	goto L21
L21:
	;
	v51 = v47 + v10
	goto L18
L22:
	;
	v211 = base.AtomicFence(m)
	if base.Ui32(int32(4)) <= base.Ui32(v51) {
		goto L46
	} else {
		goto L47
	}
L23:
	;
	m.G0 = v59 + int32(656)
	goto L22
L24:
	;
	if l0 == int32(0) {
		v203 = v63
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(15988472)+v65)), 0, 1))))
	v74 = base.I32_div_u_s(v2, v73)
	if base.Ui32(int32(255)) < base.Ui32(v74+base.B2i32(v2 != v74*v73)) {
		v203 = v63
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v82 = int32(0)
	base.MemoryFill(m, v59+int32(16), v82, int32(552))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 560, 4))) = l11
	v86, v86__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v59, int32(576), v86, v86__h)
	base.Simd_p_v128_store(m, v59, int32(592), v54, v54__h)
	base.Simd_p_v128_store(m, v59, int32(608), v54, v54__h)
	base.Simd_p_v128_store(m, v59, int32(624), v54, v54__h)
	if v2 == v82 {
		v176 = v82
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v181 = base.AtomicFence(m)
	base.Simd_p_v128_store(m, v59, int32(624), v54, v54__h)
	base.Simd_p_v128_store(m, v59, int32(608), v54, v54__h)
	base.Simd_p_v128_store(m, v59, int32(592), v54, v54__h)
	base.Simd_p_v128_store(m, v59, int32(576), v54, v54__h)
	v190 = base.AtomicFence(m)
	F_wc_HmacFree(m, v59+int32(16))
	mBase = m.M
	v203 = v176
	goto L23
L28:
	;
	v107 = int32(0)
	v113 = int32(1)
	goto L29
L29:
	;
	v117 = F_wc_HmacSetKey_ex(m, v59+int32(16), l10, l2, l3, int32(1))
	mBase = m.M
	if v117 != 0 {
		v176 = v117
		goto L27
	} else {
		goto L31
	}
L30:
	;
	v176 = v143
	goto L27
L31:
	;
	if v113&int32(255) != int32(1) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v127 = v73
	goto L34
L33:
	;
	v127 = int32(0)
	goto L34
L34:
	;
	v128 = F_wc_HmacUpdate(m, v59+int32(16), v59+int32(576), v127)
	mBase = m.M
	if v128 != 0 {
		v176 = v128
		goto L27
	} else {
		goto L35
	}
L35:
	;
	v131 = F_wc_HmacUpdate(m, v59+int32(16), v19, v51)
	mBase = m.M
	if v131 != 0 {
		v176 = v131
		goto L27
	} else {
		goto L36
	}
L36:
	;
	v137 = F_wc_HmacUpdate(m, v59+int32(16), v59+int32(15), int32(1))
	mBase = m.M
	if v137 != 0 {
		v176 = v137
		goto L27
	} else {
		goto L37
	}
L37:
	;
	v142 = F_wc_HmacFinal(m, v59+int32(16), v59+int32(576))
	mBase = m.M
	if v142 != 0 {
		v176 = v142
		goto L27
	} else {
		goto L38
	}
L38:
	;
	v143 = int32(0)
	v146 = v2 - v107
	if base.Ui32(v73) <= base.Ui32(v146) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v148 = int32(-1)
	goto L41
L40:
	;
	v148 = v143
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 652, 4))) = v148
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 652, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 652, 4)))
	v156 = v150&v73 | v146&(v152^int32(-1))
	if v156 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	base.MemoryCopy(m, l0+v107, v59+int32(576), v156)
	goto L44
L43:
	;
	goto L44
L44:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 15, 1))))
	v163 = v161 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 15, 1))) = uint8(v163)
	v165 = v107 + v156
	if base.Ui32(v165) < base.Ui32(v2) {
		v107 = v165
		v113 = v163
		goto L29
	} else {
		goto L45
	}
L45:
	;
	goto L30
L46:
	;
	v215 = v51 & int32(-4)
	if v215 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v221 = v51
	v222 = v19
	goto L48
L48:
	;
	if v221 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	base.MemoryFill(m, v19, int32(0), v215)
	goto L51
L50:
	;
	goto L51
L51:
	;
	v221 = v51 & int32(3)
	v222 = v215 + v19
	goto L48
L52:
	;
	v229 = base.AtomicFence(m)
	v232 = v203
	goto L3
L53:
	;
	if v221 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	base.MemoryFill(m, v222, int32(0), v221)
	goto L52
}
func F_wc_strlcat(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	v4 = int32(0)
	if l2 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v12 = F_strlen(m, l0)
	mBase = m.M
	if base.Ui32(l2) < base.Ui32(v12) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v14 = F_strlen(m, l1)
	mBase = m.M
	return v14 + v12
L5:
	;
	goto L6
L6:
	;
	if l2 != v12 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v18 = l0 + v12
	v21 = l2 + (v12 ^ int32(-1))
	if v21 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v56 = v4
	goto L9
L9:
	;
	return v12 + v56
L10:
	;
	v50 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v50)
	v56 = v47
	goto L9
L11:
	;
	v43 = v18
	v47 = int32(0)
	goto L10
L12:
	;
	goto L13
L13:
	;
	v28 = int32(0)
	goto L15
L14:
	;
	v43 = v33
	v47 = v28
	goto L10
L15:
	;
	v33 = v28 + v18
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v28)), 0, 1))))
	if v35 == int32(0) {
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v43 = v40 + v18
	v47 = v21
	goto L10
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v35)
	v40 = v28 + int32(1)
	if v21 != v40 {
		v28 = v40
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
}
func F_wc_strtok(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	v4 = int32(0)
	if l0 != 0 {
		v14 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v14 == int32(0) {
		v114 = v4
		goto L4
	} else {
		goto L5
	}
L2:
	;
	if l2 == int32(0) {
		v14 = l0
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v14 = v13
	goto L1
L4:
	;
	return v114
L5:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	if v17 == int32(0) {
		v114 = v4
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v20 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v67 = int32(0)
	v73 = v62
	goto L20
L8:
	;
	v60 = v14
	v62 = v17
	goto L7
L9:
	;
	goto L10
L10:
	;
	v31 = v17
	v32 = v4
	goto L11
L11:
	;
	v38 = v20
	v40 = l1 + int32(1)
	goto L14
L12:
	;
	v114 = v4
	goto L4
L13:
	;
	v53 = v32 + int32(1)
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v53)), 0, 1))))
	if v55 != 0 {
		v31 = v55
		v32 = v53
		goto L11
	} else {
		goto L18
	}
L14:
	;
	if v38&int32(255) == v31 {
		goto L13
	} else {
		goto L16
	}
L15:
	;
	v60 = v14 + v32
	v62 = v31
	goto L7
L16:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if v48 != 0 {
		v38 = v48
		v40 = v40 + int32(1)
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	goto L12
L19:
	;
	if l2 == int32(0) {
		v114 = v60
		goto L4
	} else {
		goto L32
	}
L20:
	;
	v80 = l1
	goto L22
L21:
	;
	v99 = v67 + v60
	v100 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))) = uint8(v100)
	v105 = v99 + int32(1)
	goto L19
L22:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v87 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v87 != v73 {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	if v87 != v73 {
		v80 = v80 + int32(1)
		goto L22
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	goto L23
L27:
	;
	goto L26
L28:
	;
	v94 = v67 + int32(1)
	v95 = v60 + v94
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	if v96 == int32(0) {
		v105 = v95
		goto L19
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	goto L21
L31:
	;
	v67 = v94
	v73 = v96
	goto L20
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v105
	v114 = v60
	goto L4
}
