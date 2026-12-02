package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ASN1_INTEGER_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v11 int32
	_ = v11
	v2, v2__h = 0x0, 0x0
	v4 = F_wolfSSL_Malloc(m, int32(44))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			v8, v8__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v4, int32(16), v8, v8__h)
			v11 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 40, 4))) = v11
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 8))) = int64(0)
			base.Simd_p_v128_store(m, v4, v11, v2, v2__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 28, 4))) = int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 24, 4))) = v4
		} else {
		}
		return v4
	}
}
func F_wolfSSL_ASN1_OBJECT_dup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int64
	_ = v22
	var v24 int32
	_ = v24
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28 int32
	_ = v28
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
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
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	v2 = int32(0)
	if l0 == v2 {
		v145 = v2
		return v145
	} else {
		v8 = F_wolfSSL_Malloc(m, int32(176))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				v145 = v2
				return v145
			} else {
				v14 = int32(0)
				base.MemoryFill(m, v8, v14, int32(176))
				v17 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))) = uint8(v17)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4))) = v8 + int32(80)
				v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v22
				v24 = int32(16)
				v28 = int32(32)
				base.Simd_p_fx996(m, l0, v8)
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = v32
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = v34
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4))) = v36
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 60, 4))) = v38
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 4))) = v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
				if v42 == v14 {
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v91 == int32(0) {
						v145 = v8
						return v145
					} else {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
						v95 = F_wolfSSL_Malloc(m, v94)
						mBase = m.M
						v96 = m.ExcPending
						if v96 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v95
							v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
							if v95 == int32(0) {
								if v98&int32(2) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(0)
								} else {
								}
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4)))
								if v105 != 0 {
									v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 32, 1))))
									if v106&int32(1) == int32(0) {
										F_wolfSSL_Free(m, v105)
										mBase = m.M
										v118 = m.ExcPending
										if v118 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = int32(0)
											v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
											v123 = v121
											v124 = int32(0)
											if v123&int32(1) == v124 {
												v145 = v124
												return v145
											} else {
												F_wolfSSL_Free(m, v8)
												mBase = m.M
												v130 = m.ExcPending
												if v130 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											}
										}
									} else {
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 24, 4)))
										if v111 == int32(0) {
											F_wolfSSL_Free(m, v105)
											mBase = m.M
											v118 = m.ExcPending
											if v118 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = int32(0)
												v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
												v123 = v121
												v124 = int32(0)
												if v123&int32(1) == v124 {
													v145 = v124
													return v145
												} else {
													F_wolfSSL_Free(m, v8)
													mBase = m.M
													v130 = m.ExcPending
													if v130 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												}
											}
										} else {
											F_wolfSSL_Free(m, v111)
											mBase = m.M
											v115 = m.ExcPending
											if v115 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_Free(m, v105)
												mBase = m.M
												v118 = m.ExcPending
												if v118 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = int32(0)
													v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
													v123 = v121
													v124 = int32(0)
													if v123&int32(1) == v124 {
														v145 = v124
														return v145
													} else {
														F_wolfSSL_Free(m, v8)
														mBase = m.M
														v130 = m.ExcPending
														if v130 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													}
												}
											}
										}
									}
								} else {
									v123 = v98
									v124 = int32(0)
									if v123&int32(1) == v124 {
										v145 = v124
										return v145
									} else {
										F_wolfSSL_Free(m, v8)
										mBase = m.M
										v130 = m.ExcPending
										if v130 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									}
								}
							} else {
								v134 = v98 | int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))) = uint8(v134)
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
								if v136 == int32(0) {
								} else {
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									base.MemoryCopy(m, v95, v139, v136)
								}
								v145 = v8
								return v145
							}
						}
					}
				} else {
					v45 = F_wolfSSL_ASN1_INTEGER_dup(m, v42)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = v45
						if v45 != 0 {
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v91 == int32(0) {
								v145 = v8
								return v145
							} else {
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
								v95 = F_wolfSSL_Malloc(m, v94)
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v95
									v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
									if v95 == int32(0) {
										if v98&int32(2) != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(0)
										} else {
										}
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4)))
										if v105 != 0 {
											v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 32, 1))))
											if v106&int32(1) == int32(0) {
												F_wolfSSL_Free(m, v105)
												mBase = m.M
												v118 = m.ExcPending
												if v118 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = int32(0)
													v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
													v123 = v121
													v124 = int32(0)
													if v123&int32(1) == v124 {
														v145 = v124
														return v145
													} else {
														F_wolfSSL_Free(m, v8)
														mBase = m.M
														v130 = m.ExcPending
														if v130 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													}
												}
											} else {
												v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 24, 4)))
												if v111 == int32(0) {
													F_wolfSSL_Free(m, v105)
													mBase = m.M
													v118 = m.ExcPending
													if v118 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = int32(0)
														v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
														v123 = v121
														v124 = int32(0)
														if v123&int32(1) == v124 {
															v145 = v124
															return v145
														} else {
															F_wolfSSL_Free(m, v8)
															mBase = m.M
															v130 = m.ExcPending
															if v130 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														}
													}
												} else {
													F_wolfSSL_Free(m, v111)
													mBase = m.M
													v115 = m.ExcPending
													if v115 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_Free(m, v105)
														mBase = m.M
														v118 = m.ExcPending
														if v118 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = int32(0)
															v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
															v123 = v121
															v124 = int32(0)
															if v123&int32(1) == v124 {
																v145 = v124
																return v145
															} else {
																F_wolfSSL_Free(m, v8)
																mBase = m.M
																v130 = m.ExcPending
																if v130 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															}
														}
													}
												}
											}
										} else {
											v123 = v98
											v124 = int32(0)
											if v123&int32(1) == v124 {
												v145 = v124
												return v145
											} else {
												F_wolfSSL_Free(m, v8)
												mBase = m.M
												v130 = m.ExcPending
												if v130 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											}
										}
									} else {
										v134 = v98 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))) = uint8(v134)
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
										if v136 == int32(0) {
										} else {
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											base.MemoryCopy(m, v95, v139, v136)
										}
										v145 = v8
										return v145
									}
								}
							}
						} else {
							v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
							if v48&int32(2) == int32(0) {
								v80 = int32(0)
								v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
								if v81&int32(1) == v80 {
									v145 = v80
									return v145
								} else {
									F_wolfSSL_Free(m, v8)
									mBase = m.M
									v87 = m.ExcPending
									if v87 != 0 {
										return int32(0)
									} else {
										return int32(0)
									}
								}
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
								if v53 == int32(0) {
									v80 = int32(0)
									v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
									if v81&int32(1) == v80 {
										v145 = v80
										return v145
									} else {
										F_wolfSSL_Free(m, v8)
										mBase = m.M
										v87 = m.ExcPending
										if v87 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									}
								} else {
									F_wolfSSL_Free(m, v53)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										v58 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v58
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4)))
										if v60 == v58 {
											v80 = int32(0)
											v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
											if v81&int32(1) == v80 {
												v145 = v80
												return v145
											} else {
												F_wolfSSL_Free(m, v8)
												mBase = m.M
												v87 = m.ExcPending
												if v87 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											}
										} else {
											v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 32, 1))))
											if v63&int32(1) == int32(0) {
												F_wolfSSL_Free(m, v60)
												mBase = m.M
												v75 = m.ExcPending
												if v75 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = int32(0)
													v80 = int32(0)
													v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
													if v81&int32(1) == v80 {
														v145 = v80
														return v145
													} else {
														F_wolfSSL_Free(m, v8)
														mBase = m.M
														v87 = m.ExcPending
														if v87 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													}
												}
											} else {
												v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4)))
												if v68 == int32(0) {
													F_wolfSSL_Free(m, v60)
													mBase = m.M
													v75 = m.ExcPending
													if v75 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = int32(0)
														v80 = int32(0)
														v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
														if v81&int32(1) == v80 {
															v145 = v80
															return v145
														} else {
															F_wolfSSL_Free(m, v8)
															mBase = m.M
															v87 = m.ExcPending
															if v87 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														}
													}
												} else {
													F_wolfSSL_Free(m, v68)
													mBase = m.M
													v72 = m.ExcPending
													if v72 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_Free(m, v60)
														mBase = m.M
														v75 = m.ExcPending
														if v75 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = int32(0)
															v80 = int32(0)
															v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 1))))
															if v81&int32(1) == v80 {
																v145 = v80
																return v145
															} else {
																F_wolfSSL_Free(m, v8)
																mBase = m.M
																v87 = m.ExcPending
																if v87 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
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
func F_wolfSSL_ASN1_STRING_type_new(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			base.MemoryFill(m, v4, int32(0), int32(88))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 68, 4))) = l0
		} else {
		}
		return v4
	}
}
func F_wolfSSL_ASN1_TIME_compare(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v13 = F_wolfSSL_ASN1_TIME_diff(m, v6+int32(12), v6+int32(8), l0, l1)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 == int32(0) {
			v31 = int32(-2)
		} else {
			v19 = int32(0)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
			v22 = v20 | v21
			if v22 == v19 {
				v31 = v19
			} else {
				if int32(0) <= v22 {
					v29 = int32(-1)
				} else {
					v29 = int32(1)
				}
				v31 = v29
			}
		}
		m.G0 = v6 + int32(16)
		return v31
	}
}
func F_wolfSSL_ASN1_TIME_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10, v10__h uint64
	_, _ = v10, v10__h
	v2, v2__h = 0x0, 0x0
	v4 = F_wolfSSL_Malloc(m, int32(40))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 8))) = int64(0)
			v10, v10__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v4, int32(16), v10, v10__h)
			base.Simd_p_v128_store(m, v4, int32(0), v2, v2__h)
		} else {
		}
		return v4
	}
}
