package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SendAlert_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	v2 = l1
	v3 = l2
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4))) = v3
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
	if v13 != 0 {
		m.T0[v13].(func(*base.Module, int32, int32, int32))(m, l0, int32(16384), v3)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v20 = F_CheckAvailableSize(m, l0, int32(104))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				if v20 != 0 {
					v128 = v20
					m.G0 = v9 + int32(16)
					return v128
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
					if v22 == int32(0) {
						v128 = int32(-132)
						m.G0 = v9 + int32(16)
						return v128
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4))) = v2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 4))) = v3
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v3)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v2)
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
						if v2 == int32(2) {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v35 | int32(16777216)
						} else {
						}
						v39 = v22 + v30 + v32
						v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
						if v40 != 0 {
							v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
							if v41 != 0 {
								v72 = int32(0)
								v76 = F_BuildMessage(m, l0, v39, int32(104), v9+int32(14), int32(2), int32(21), v72, v72, v72, v72)
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									return int32(0)
								} else {
									if int32(0) <= v76 {
										v81 = v76
										v82 = v39
										v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
										if v84 == int32(0) {
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
											v122 = F_SendBuffered(m, l0)
											mBase = m.M
											v123 = m.ExcPending
											if v123 != 0 {
												return int32(0)
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
												v128 = v122
												m.G0 = v9 + int32(16)
												return v128
											}
										} else {
											if v81 == int32(0) {
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
												v122 = F_SendBuffered(m, l0)
												mBase = m.M
												v123 = m.ExcPending
												if v123 != 0 {
													return int32(0)
												} else {
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
													v128 = v122
													m.G0 = v9 + int32(16)
													return v128
												}
											} else {
												v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
												if v89 == int32(0) {
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
													v122 = F_SendBuffered(m, l0)
													mBase = m.M
													v123 = m.ExcPending
													if v123 != 0 {
														return int32(0)
													} else {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
														v128 = v122
														m.G0 = v9 + int32(16)
														return v128
													}
												} else {
													v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
													if v92 == int32(1) {
														v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
														v122 = F_SendBuffered(m, l0)
														mBase = m.M
														v123 = m.ExcPending
														if v123 != 0 {
															return int32(0)
														} else {
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
															v128 = v122
															m.G0 = v9 + int32(16)
															return v128
														}
													} else {
														v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
														v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
														v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
														m.T0[v89].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v96<<(uint(int32(4))%32)|v96)&int32(3855)+v102<<(uint(int32(8))%32)&int32(3840)|v102<<(uint(int32(12))%32)&int32(983040), int32(21), v82, v81, l0, v114)
														mBase = m.M
														v116 = m.ExcPending
														if v116 != 0 {
															return int32(0)
														} else {
															v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
															v122 = F_SendBuffered(m, l0)
															mBase = m.M
															v123 = m.ExcPending
															if v123 != 0 {
																return int32(0)
															} else {
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
																v128 = v122
																m.G0 = v9 + int32(16)
																return v128
															}
														}
													}
												}
											}
										}
									} else {
										v128 = int32(-320)
										m.G0 = v9 + int32(16)
										return v128
									}
								}
							} else {
								v42 = int32(21)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v42)
								v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))) = uint8(v44)
								v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
								if base.Ui32(int32(4)) <= base.Ui32(v46) {
									v50 = int32(3)
								} else {
									v50 = v46
								}
								if v44 != int32(3) {
									v53 = v46
								} else {
									v53 = v50
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))) = uint8(v53)
								v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
								if v55&int32(64) == int32(0) {
									v60 = int32(512)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 3, 2))) = uint16(v60)
								} else {
								}
								v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 5, 2))) = uint16(v62)
								v81 = int32(7)
								v82 = v39 + int32(5)
								v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
								if v84 == int32(0) {
									v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
									v122 = F_SendBuffered(m, l0)
									mBase = m.M
									v123 = m.ExcPending
									if v123 != 0 {
										return int32(0)
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
										v128 = v122
										m.G0 = v9 + int32(16)
										return v128
									}
								} else {
									if v81 == int32(0) {
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
										v122 = F_SendBuffered(m, l0)
										mBase = m.M
										v123 = m.ExcPending
										if v123 != 0 {
											return int32(0)
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
											v128 = v122
											m.G0 = v9 + int32(16)
											return v128
										}
									} else {
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
										if v89 == int32(0) {
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
											v122 = F_SendBuffered(m, l0)
											mBase = m.M
											v123 = m.ExcPending
											if v123 != 0 {
												return int32(0)
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
												v128 = v122
												m.G0 = v9 + int32(16)
												return v128
											}
										} else {
											v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
											if v92 == int32(1) {
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
												v122 = F_SendBuffered(m, l0)
												mBase = m.M
												v123 = m.ExcPending
												if v123 != 0 {
													return int32(0)
												} else {
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
													v128 = v122
													m.G0 = v9 + int32(16)
													return v128
												}
											} else {
												v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
												v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
												v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
												m.T0[v89].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v96<<(uint(int32(4))%32)|v96)&int32(3855)+v102<<(uint(int32(8))%32)&int32(3840)|v102<<(uint(int32(12))%32)&int32(983040), int32(21), v82, v81, l0, v114)
												mBase = m.M
												v116 = m.ExcPending
												if v116 != 0 {
													return int32(0)
												} else {
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
													v122 = F_SendBuffered(m, l0)
													mBase = m.M
													v123 = m.ExcPending
													if v123 != 0 {
														return int32(0)
													} else {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
														v128 = v122
														m.G0 = v9 + int32(16)
														return v128
													}
												}
											}
										}
									}
								}
							}
						} else {
							v42 = int32(21)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v42)
							v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))) = uint8(v44)
							v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
							if base.Ui32(int32(4)) <= base.Ui32(v46) {
								v50 = int32(3)
							} else {
								v50 = v46
							}
							if v44 != int32(3) {
								v53 = v46
							} else {
								v53 = v50
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))) = uint8(v53)
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
							if v55&int32(64) == int32(0) {
								v60 = int32(512)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 3, 2))) = uint16(v60)
							} else {
							}
							v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 5, 2))) = uint16(v62)
							v81 = int32(7)
							v82 = v39 + int32(5)
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
							if v84 == int32(0) {
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
								v122 = F_SendBuffered(m, l0)
								mBase = m.M
								v123 = m.ExcPending
								if v123 != 0 {
									return int32(0)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
									v128 = v122
									m.G0 = v9 + int32(16)
									return v128
								}
							} else {
								if v81 == int32(0) {
									v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
									v122 = F_SendBuffered(m, l0)
									mBase = m.M
									v123 = m.ExcPending
									if v123 != 0 {
										return int32(0)
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
										v128 = v122
										m.G0 = v9 + int32(16)
										return v128
									}
								} else {
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
									if v89 == int32(0) {
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
										v122 = F_SendBuffered(m, l0)
										mBase = m.M
										v123 = m.ExcPending
										if v123 != 0 {
											return int32(0)
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
											v128 = v122
											m.G0 = v9 + int32(16)
											return v128
										}
									} else {
										v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
										if v92 == int32(1) {
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
											v122 = F_SendBuffered(m, l0)
											mBase = m.M
											v123 = m.ExcPending
											if v123 != 0 {
												return int32(0)
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
												v128 = v122
												m.G0 = v9 + int32(16)
												return v128
											}
										} else {
											v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
											v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
											m.T0[v89].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v96<<(uint(int32(4))%32)|v96)&int32(3855)+v102<<(uint(int32(8))%32)&int32(3840)|v102<<(uint(int32(12))%32)&int32(983040), int32(21), v82, v81, l0, v114)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												return int32(0)
											} else {
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
												v122 = F_SendBuffered(m, l0)
												mBase = m.M
												v123 = m.ExcPending
												if v123 != 0 {
													return int32(0)
												} else {
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
													v128 = v122
													m.G0 = v9 + int32(16)
													return v128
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
		v20 = F_CheckAvailableSize(m, l0, int32(104))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v20 != 0 {
				v128 = v20
				m.G0 = v9 + int32(16)
				return v128
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
				if v22 == int32(0) {
					v128 = int32(-132)
					m.G0 = v9 + int32(16)
					return v128
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4))) = v2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 4))) = v3
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v3)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v2)
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
					if v2 == int32(2) {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v35 | int32(16777216)
					} else {
					}
					v39 = v22 + v30 + v32
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
					if v40 != 0 {
						v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
						if v41 != 0 {
							v72 = int32(0)
							v76 = F_BuildMessage(m, l0, v39, int32(104), v9+int32(14), int32(2), int32(21), v72, v72, v72, v72)
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								if int32(0) <= v76 {
									v81 = v76
									v82 = v39
									v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
									if v84 == int32(0) {
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
										v122 = F_SendBuffered(m, l0)
										mBase = m.M
										v123 = m.ExcPending
										if v123 != 0 {
											return int32(0)
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
											v128 = v122
											m.G0 = v9 + int32(16)
											return v128
										}
									} else {
										if v81 == int32(0) {
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
											v122 = F_SendBuffered(m, l0)
											mBase = m.M
											v123 = m.ExcPending
											if v123 != 0 {
												return int32(0)
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
												v128 = v122
												m.G0 = v9 + int32(16)
												return v128
											}
										} else {
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
											if v89 == int32(0) {
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
												v122 = F_SendBuffered(m, l0)
												mBase = m.M
												v123 = m.ExcPending
												if v123 != 0 {
													return int32(0)
												} else {
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
													v128 = v122
													m.G0 = v9 + int32(16)
													return v128
												}
											} else {
												v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
												if v92 == int32(1) {
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
													v122 = F_SendBuffered(m, l0)
													mBase = m.M
													v123 = m.ExcPending
													if v123 != 0 {
														return int32(0)
													} else {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
														v128 = v122
														m.G0 = v9 + int32(16)
														return v128
													}
												} else {
													v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
													v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
													v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
													m.T0[v89].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v96<<(uint(int32(4))%32)|v96)&int32(3855)+v102<<(uint(int32(8))%32)&int32(3840)|v102<<(uint(int32(12))%32)&int32(983040), int32(21), v82, v81, l0, v114)
													mBase = m.M
													v116 = m.ExcPending
													if v116 != 0 {
														return int32(0)
													} else {
														v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
														v122 = F_SendBuffered(m, l0)
														mBase = m.M
														v123 = m.ExcPending
														if v123 != 0 {
															return int32(0)
														} else {
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
															v128 = v122
															m.G0 = v9 + int32(16)
															return v128
														}
													}
												}
											}
										}
									}
								} else {
									v128 = int32(-320)
									m.G0 = v9 + int32(16)
									return v128
								}
							}
						} else {
							v42 = int32(21)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v42)
							v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))) = uint8(v44)
							v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
							if base.Ui32(int32(4)) <= base.Ui32(v46) {
								v50 = int32(3)
							} else {
								v50 = v46
							}
							if v44 != int32(3) {
								v53 = v46
							} else {
								v53 = v50
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))) = uint8(v53)
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
							if v55&int32(64) == int32(0) {
								v60 = int32(512)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 3, 2))) = uint16(v60)
							} else {
							}
							v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 5, 2))) = uint16(v62)
							v81 = int32(7)
							v82 = v39 + int32(5)
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
							if v84 == int32(0) {
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
								v122 = F_SendBuffered(m, l0)
								mBase = m.M
								v123 = m.ExcPending
								if v123 != 0 {
									return int32(0)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
									v128 = v122
									m.G0 = v9 + int32(16)
									return v128
								}
							} else {
								if v81 == int32(0) {
									v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
									v122 = F_SendBuffered(m, l0)
									mBase = m.M
									v123 = m.ExcPending
									if v123 != 0 {
										return int32(0)
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
										v128 = v122
										m.G0 = v9 + int32(16)
										return v128
									}
								} else {
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
									if v89 == int32(0) {
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
										v122 = F_SendBuffered(m, l0)
										mBase = m.M
										v123 = m.ExcPending
										if v123 != 0 {
											return int32(0)
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
											v128 = v122
											m.G0 = v9 + int32(16)
											return v128
										}
									} else {
										v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
										if v92 == int32(1) {
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
											v122 = F_SendBuffered(m, l0)
											mBase = m.M
											v123 = m.ExcPending
											if v123 != 0 {
												return int32(0)
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
												v128 = v122
												m.G0 = v9 + int32(16)
												return v128
											}
										} else {
											v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
											v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
											m.T0[v89].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v96<<(uint(int32(4))%32)|v96)&int32(3855)+v102<<(uint(int32(8))%32)&int32(3840)|v102<<(uint(int32(12))%32)&int32(983040), int32(21), v82, v81, l0, v114)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												return int32(0)
											} else {
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
												v122 = F_SendBuffered(m, l0)
												mBase = m.M
												v123 = m.ExcPending
												if v123 != 0 {
													return int32(0)
												} else {
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
													v128 = v122
													m.G0 = v9 + int32(16)
													return v128
												}
											}
										}
									}
								}
							}
						}
					} else {
						v42 = int32(21)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v42)
						v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))) = uint8(v44)
						v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
						if base.Ui32(int32(4)) <= base.Ui32(v46) {
							v50 = int32(3)
						} else {
							v50 = v46
						}
						if v44 != int32(3) {
							v53 = v46
						} else {
							v53 = v50
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))) = uint8(v53)
						v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
						if v55&int32(64) == int32(0) {
							v60 = int32(512)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 3, 2))) = uint16(v60)
						} else {
						}
						v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 5, 2))) = uint16(v62)
						v81 = int32(7)
						v82 = v39 + int32(5)
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
						if v84 == int32(0) {
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
							v122 = F_SendBuffered(m, l0)
							mBase = m.M
							v123 = m.ExcPending
							if v123 != 0 {
								return int32(0)
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
								v128 = v122
								m.G0 = v9 + int32(16)
								return v128
							}
						} else {
							if v81 == int32(0) {
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
								v122 = F_SendBuffered(m, l0)
								mBase = m.M
								v123 = m.ExcPending
								if v123 != 0 {
									return int32(0)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
									v128 = v122
									m.G0 = v9 + int32(16)
									return v128
								}
							} else {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
								if v89 == int32(0) {
									v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
									v122 = F_SendBuffered(m, l0)
									mBase = m.M
									v123 = m.ExcPending
									if v123 != 0 {
										return int32(0)
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
										v128 = v122
										m.G0 = v9 + int32(16)
										return v128
									}
								} else {
									v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
									if v92 == int32(1) {
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
										v122 = F_SendBuffered(m, l0)
										mBase = m.M
										v123 = m.ExcPending
										if v123 != 0 {
											return int32(0)
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
											v128 = v122
											m.G0 = v9 + int32(16)
											return v128
										}
									} else {
										v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
										v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
										m.T0[v89].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v96<<(uint(int32(4))%32)|v96)&int32(3855)+v102<<(uint(int32(8))%32)&int32(3840)|v102<<(uint(int32(12))%32)&int32(983040), int32(21), v82, v81, l0, v114)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
											return int32(0)
										} else {
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v119 + v81
											v122 = F_SendBuffered(m, l0)
											mBase = m.M
											v123 = m.ExcPending
											if v123 != 0 {
												return int32(0)
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
												v128 = v122
												m.G0 = v9 + int32(16)
												return v128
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
func F_SendCertificateRequest(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	v2 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v13 == v2 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4)))
		v18 = v17
	} else {
		v18 = v13
	}
	v19 = int32(4)
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v20 != int32(3) {
		v29 = v19
	} else {
		v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
		if base.Ui32(v23) < base.Ui32(int32(3)) {
			v29 = v19
		} else {
			v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 2))))
			v29 = v26 + int32(6)
		}
	}
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v30&int32(3) == int32(0) {
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4528, 4)))
		if v35 != 0 {
			v42 = v35
			v44 = v42
			v46 = v2
			for {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
				if v51 != 0 {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1280, 4)))
					v54 = v11 + int32(6)
					v55 = int32(0)
					if v54 == v55 {
						v60 = int32(1)
						if base.Ui32(v52) < base.Ui32(int32(128)) {
							v112 = v60
						} else {
							v71 = v60
							v72 = v55
							if base.Ui32(int32(16777215)) < base.Ui32(v52) {
								v84 = int32(4)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v52) {
									v84 = int32(3)
								} else {
									if base.Ui32(v52) < base.Ui32(int32(256)) {
										v83 = int32(1)
									} else {
										v83 = int32(2)
									}
									v84 = v83
								}
							}
							if v54 != 0 {
								v86 = v84 | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v86)
								v90 = v71
								v91 = v84
								for {
									v94 = int32(255)
									v100 = int32(base.Ui32(v52) >> (uint(v91&v94<<(uint(int32(3))%32)-int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v72)), 0, 1))) = uint8(v100)
									v102 = int32(1)
									v103 = v90 + v102
									v105 = v91 - v102
									if v105&v94 != 0 {
										v90 = v103
										v91 = v105
										continue
									} else {
										break
									}
									break
								}
								v112 = v103
							} else {
								v112 = v84 + int32(1)
							}
						}
					} else {
						v63 = int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v63)
						v65 = int32(1)
						v67 = v11 + int32(7)
						if base.Ui32(int32(127)) < base.Ui32(v52) {
							v71 = v65
							v72 = v67
							if base.Ui32(int32(16777215)) < base.Ui32(v52) {
								v84 = int32(4)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v52) {
									v84 = int32(3)
								} else {
									if base.Ui32(v52) < base.Ui32(int32(256)) {
										v83 = int32(1)
									} else {
										v83 = int32(2)
									}
									v84 = v83
								}
							}
							if v54 != 0 {
								v86 = v84 | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v86)
								v90 = v71
								v91 = v84
								for {
									v94 = int32(255)
									v100 = int32(base.Ui32(v52) >> (uint(v91&v94<<(uint(int32(3))%32)-int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v72)), 0, 1))) = uint8(v100)
									v102 = int32(1)
									v103 = v90 + v102
									v105 = v91 - v102
									if v105&v94 != 0 {
										v90 = v103
										v91 = v105
										continue
									} else {
										break
									}
									break
								}
								v112 = v103
							} else {
								v112 = v84 + int32(1)
							}
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v52)
							v112 = v65
						}
					}
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1280, 4)))
					v122 = v112 + int32(1) + v46 + v118 + int32(2)
				} else {
					v122 = v46
				}
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
				if v123 != 0 {
					v44 = v123
					v46 = v122
					continue
				} else {
					break
				}
				break
			}
			v127 = v122
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 64, 4)))
			if v37 != 0 {
				v42 = v37
				v44 = v42
				v46 = v2
				for {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
					if v51 != 0 {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1280, 4)))
						v54 = v11 + int32(6)
						v55 = int32(0)
						if v54 == v55 {
							v60 = int32(1)
							if base.Ui32(v52) < base.Ui32(int32(128)) {
								v112 = v60
							} else {
								v71 = v60
								v72 = v55
								if base.Ui32(int32(16777215)) < base.Ui32(v52) {
									v84 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v52) {
										v84 = int32(3)
									} else {
										if base.Ui32(v52) < base.Ui32(int32(256)) {
											v83 = int32(1)
										} else {
											v83 = int32(2)
										}
										v84 = v83
									}
								}
								if v54 != 0 {
									v86 = v84 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v86)
									v90 = v71
									v91 = v84
									for {
										v94 = int32(255)
										v100 = int32(base.Ui32(v52) >> (uint(v91&v94<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v72)), 0, 1))) = uint8(v100)
										v102 = int32(1)
										v103 = v90 + v102
										v105 = v91 - v102
										if v105&v94 != 0 {
											v90 = v103
											v91 = v105
											continue
										} else {
											break
										}
										break
									}
									v112 = v103
								} else {
									v112 = v84 + int32(1)
								}
							}
						} else {
							v63 = int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v63)
							v65 = int32(1)
							v67 = v11 + int32(7)
							if base.Ui32(int32(127)) < base.Ui32(v52) {
								v71 = v65
								v72 = v67
								if base.Ui32(int32(16777215)) < base.Ui32(v52) {
									v84 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v52) {
										v84 = int32(3)
									} else {
										if base.Ui32(v52) < base.Ui32(int32(256)) {
											v83 = int32(1)
										} else {
											v83 = int32(2)
										}
										v84 = v83
									}
								}
								if v54 != 0 {
									v86 = v84 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v86)
									v90 = v71
									v91 = v84
									for {
										v94 = int32(255)
										v100 = int32(base.Ui32(v52) >> (uint(v91&v94<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v72)), 0, 1))) = uint8(v100)
										v102 = int32(1)
										v103 = v90 + v102
										v105 = v91 - v102
										if v105&v94 != 0 {
											v90 = v103
											v91 = v105
											continue
										} else {
											break
										}
										break
									}
									v112 = v103
								} else {
									v112 = v84 + int32(1)
								}
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v52)
								v112 = v65
							}
						}
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1280, 4)))
						v122 = v112 + int32(1) + v46 + v118 + int32(2)
					} else {
						v122 = v46
					}
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
					if v123 != 0 {
						v44 = v123
						v46 = v122
						continue
					} else {
						break
					}
					break
				}
				v127 = v122
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
				if v39 != 0 {
					v42 = v39
					v44 = v42
					v46 = v2
					for {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
						if v51 != 0 {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1280, 4)))
							v54 = v11 + int32(6)
							v55 = int32(0)
							if v54 == v55 {
								v60 = int32(1)
								if base.Ui32(v52) < base.Ui32(int32(128)) {
									v112 = v60
								} else {
									v71 = v60
									v72 = v55
									if base.Ui32(int32(16777215)) < base.Ui32(v52) {
										v84 = int32(4)
									} else {
										if base.Ui32(int32(65535)) < base.Ui32(v52) {
											v84 = int32(3)
										} else {
											if base.Ui32(v52) < base.Ui32(int32(256)) {
												v83 = int32(1)
											} else {
												v83 = int32(2)
											}
											v84 = v83
										}
									}
									if v54 != 0 {
										v86 = v84 | int32(128)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v86)
										v90 = v71
										v91 = v84
										for {
											v94 = int32(255)
											v100 = int32(base.Ui32(v52) >> (uint(v91&v94<<(uint(int32(3))%32)-int32(8)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v72)), 0, 1))) = uint8(v100)
											v102 = int32(1)
											v103 = v90 + v102
											v105 = v91 - v102
											if v105&v94 != 0 {
												v90 = v103
												v91 = v105
												continue
											} else {
												break
											}
											break
										}
										v112 = v103
									} else {
										v112 = v84 + int32(1)
									}
								}
							} else {
								v63 = int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v63)
								v65 = int32(1)
								v67 = v11 + int32(7)
								if base.Ui32(int32(127)) < base.Ui32(v52) {
									v71 = v65
									v72 = v67
									if base.Ui32(int32(16777215)) < base.Ui32(v52) {
										v84 = int32(4)
									} else {
										if base.Ui32(int32(65535)) < base.Ui32(v52) {
											v84 = int32(3)
										} else {
											if base.Ui32(v52) < base.Ui32(int32(256)) {
												v83 = int32(1)
											} else {
												v83 = int32(2)
											}
											v84 = v83
										}
									}
									if v54 != 0 {
										v86 = v84 | int32(128)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v86)
										v90 = v71
										v91 = v84
										for {
											v94 = int32(255)
											v100 = int32(base.Ui32(v52) >> (uint(v91&v94<<(uint(int32(3))%32)-int32(8)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v72)), 0, 1))) = uint8(v100)
											v102 = int32(1)
											v103 = v90 + v102
											v105 = v91 - v102
											if v105&v94 != 0 {
												v90 = v103
												v91 = v105
												continue
											} else {
												break
											}
											break
										}
										v112 = v103
									} else {
										v112 = v84 + int32(1)
									}
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v52)
									v112 = v65
								}
							}
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1280, 4)))
							v122 = v112 + int32(1) + v46 + v118 + int32(2)
						} else {
							v122 = v46
						}
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
						if v123 != 0 {
							v44 = v123
							v46 = v122
							continue
						} else {
							break
						}
						break
					}
					v127 = v122
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4)))
					if v41 != 0 {
						v42 = v41
						v44 = v42
						v46 = v2
						for {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
							if v51 != 0 {
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1280, 4)))
								v54 = v11 + int32(6)
								v55 = int32(0)
								if v54 == v55 {
									v60 = int32(1)
									if base.Ui32(v52) < base.Ui32(int32(128)) {
										v112 = v60
									} else {
										v71 = v60
										v72 = v55
										if base.Ui32(int32(16777215)) < base.Ui32(v52) {
											v84 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v52) {
												v84 = int32(3)
											} else {
												if base.Ui32(v52) < base.Ui32(int32(256)) {
													v83 = int32(1)
												} else {
													v83 = int32(2)
												}
												v84 = v83
											}
										}
										if v54 != 0 {
											v86 = v84 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v86)
											v90 = v71
											v91 = v84
											for {
												v94 = int32(255)
												v100 = int32(base.Ui32(v52) >> (uint(v91&v94<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v72)), 0, 1))) = uint8(v100)
												v102 = int32(1)
												v103 = v90 + v102
												v105 = v91 - v102
												if v105&v94 != 0 {
													v90 = v103
													v91 = v105
													continue
												} else {
													break
												}
												break
											}
											v112 = v103
										} else {
											v112 = v84 + int32(1)
										}
									}
								} else {
									v63 = int32(48)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v63)
									v65 = int32(1)
									v67 = v11 + int32(7)
									if base.Ui32(int32(127)) < base.Ui32(v52) {
										v71 = v65
										v72 = v67
										if base.Ui32(int32(16777215)) < base.Ui32(v52) {
											v84 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v52) {
												v84 = int32(3)
											} else {
												if base.Ui32(v52) < base.Ui32(int32(256)) {
													v83 = int32(1)
												} else {
													v83 = int32(2)
												}
												v84 = v83
											}
										}
										if v54 != 0 {
											v86 = v84 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v86)
											v90 = v71
											v91 = v84
											for {
												v94 = int32(255)
												v100 = int32(base.Ui32(v52) >> (uint(v91&v94<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v72)), 0, 1))) = uint8(v100)
												v102 = int32(1)
												v103 = v90 + v102
												v105 = v91 - v102
												if v105&v94 != 0 {
													v90 = v103
													v91 = v105
													continue
												} else {
													break
												}
												break
											}
											v112 = v103
										} else {
											v112 = v84 + int32(1)
										}
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v52)
										v112 = v65
									}
								}
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1280, 4)))
								v122 = v112 + int32(1) + v46 + v118 + int32(2)
							} else {
								v122 = v46
							}
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
							if v123 != 0 {
								v44 = v123
								v46 = v122
								continue
							} else {
								break
							}
							break
						}
						v127 = v122
					} else {
						v127 = v2
					}
				}
			}
		}
	} else {
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
		if v39 != 0 {
			v42 = v39
			v44 = v42
			v46 = v2
			for {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
				if v51 != 0 {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1280, 4)))
					v54 = v11 + int32(6)
					v55 = int32(0)
					if v54 == v55 {
						v60 = int32(1)
						if base.Ui32(v52) < base.Ui32(int32(128)) {
							v112 = v60
						} else {
							v71 = v60
							v72 = v55
							if base.Ui32(int32(16777215)) < base.Ui32(v52) {
								v84 = int32(4)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v52) {
									v84 = int32(3)
								} else {
									if base.Ui32(v52) < base.Ui32(int32(256)) {
										v83 = int32(1)
									} else {
										v83 = int32(2)
									}
									v84 = v83
								}
							}
							if v54 != 0 {
								v86 = v84 | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v86)
								v90 = v71
								v91 = v84
								for {
									v94 = int32(255)
									v100 = int32(base.Ui32(v52) >> (uint(v91&v94<<(uint(int32(3))%32)-int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v72)), 0, 1))) = uint8(v100)
									v102 = int32(1)
									v103 = v90 + v102
									v105 = v91 - v102
									if v105&v94 != 0 {
										v90 = v103
										v91 = v105
										continue
									} else {
										break
									}
									break
								}
								v112 = v103
							} else {
								v112 = v84 + int32(1)
							}
						}
					} else {
						v63 = int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v63)
						v65 = int32(1)
						v67 = v11 + int32(7)
						if base.Ui32(int32(127)) < base.Ui32(v52) {
							v71 = v65
							v72 = v67
							if base.Ui32(int32(16777215)) < base.Ui32(v52) {
								v84 = int32(4)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v52) {
									v84 = int32(3)
								} else {
									if base.Ui32(v52) < base.Ui32(int32(256)) {
										v83 = int32(1)
									} else {
										v83 = int32(2)
									}
									v84 = v83
								}
							}
							if v54 != 0 {
								v86 = v84 | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v86)
								v90 = v71
								v91 = v84
								for {
									v94 = int32(255)
									v100 = int32(base.Ui32(v52) >> (uint(v91&v94<<(uint(int32(3))%32)-int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v72)), 0, 1))) = uint8(v100)
									v102 = int32(1)
									v103 = v90 + v102
									v105 = v91 - v102
									if v105&v94 != 0 {
										v90 = v103
										v91 = v105
										continue
									} else {
										break
									}
									break
								}
								v112 = v103
							} else {
								v112 = v84 + int32(1)
							}
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v52)
							v112 = v65
						}
					}
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1280, 4)))
					v122 = v112 + int32(1) + v46 + v118 + int32(2)
				} else {
					v122 = v46
				}
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
				if v123 != 0 {
					v44 = v123
					v46 = v122
					continue
				} else {
					break
				}
				break
			}
			v127 = v122
		} else {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4)))
			if v41 != 0 {
				v42 = v41
				v44 = v42
				v46 = v2
				for {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
					if v51 != 0 {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1280, 4)))
						v54 = v11 + int32(6)
						v55 = int32(0)
						if v54 == v55 {
							v60 = int32(1)
							if base.Ui32(v52) < base.Ui32(int32(128)) {
								v112 = v60
							} else {
								v71 = v60
								v72 = v55
								if base.Ui32(int32(16777215)) < base.Ui32(v52) {
									v84 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v52) {
										v84 = int32(3)
									} else {
										if base.Ui32(v52) < base.Ui32(int32(256)) {
											v83 = int32(1)
										} else {
											v83 = int32(2)
										}
										v84 = v83
									}
								}
								if v54 != 0 {
									v86 = v84 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v86)
									v90 = v71
									v91 = v84
									for {
										v94 = int32(255)
										v100 = int32(base.Ui32(v52) >> (uint(v91&v94<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v72)), 0, 1))) = uint8(v100)
										v102 = int32(1)
										v103 = v90 + v102
										v105 = v91 - v102
										if v105&v94 != 0 {
											v90 = v103
											v91 = v105
											continue
										} else {
											break
										}
										break
									}
									v112 = v103
								} else {
									v112 = v84 + int32(1)
								}
							}
						} else {
							v63 = int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v63)
							v65 = int32(1)
							v67 = v11 + int32(7)
							if base.Ui32(int32(127)) < base.Ui32(v52) {
								v71 = v65
								v72 = v67
								if base.Ui32(int32(16777215)) < base.Ui32(v52) {
									v84 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v52) {
										v84 = int32(3)
									} else {
										if base.Ui32(v52) < base.Ui32(int32(256)) {
											v83 = int32(1)
										} else {
											v83 = int32(2)
										}
										v84 = v83
									}
								}
								if v54 != 0 {
									v86 = v84 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v86)
									v90 = v71
									v91 = v84
									for {
										v94 = int32(255)
										v100 = int32(base.Ui32(v52) >> (uint(v91&v94<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v72)), 0, 1))) = uint8(v100)
										v102 = int32(1)
										v103 = v90 + v102
										v105 = v91 - v102
										if v105&v94 != 0 {
											v90 = v103
											v91 = v105
											continue
										} else {
											break
										}
										break
									}
									v112 = v103
								} else {
									v112 = v84 + int32(1)
								}
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v52)
								v112 = v65
							}
						}
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1280, 4)))
						v122 = v112 + int32(1) + v46 + v118 + int32(2)
					} else {
						v122 = v46
					}
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
					if v123 != 0 {
						v44 = v123
						v46 = v122
						continue
					} else {
						break
					}
					break
				}
				v127 = v122
			} else {
				v127 = v2
			}
		}
	}
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 1))))
	if v133&int32(96) != 0 {
		v478 = int32(0)
		m.G0 = v11 + int32(16)
		return v478
	} else {
		v136 = v29 + v127
		v138 = v136 + int32(9)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v138
		v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
		v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
		if v141&int32(64) == int32(0) {
			if v140&int32(255) == int32(0) {
				v183 = v138
			} else {
				v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
				if v150 == int32(0) {
					v160 = v138
				} else {
					v154 = v136 + int32(111)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v154
					v160 = v154
				}
				v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
				if v161 == int32(0) {
					v183 = v160
				} else {
					v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
					if v164 == int32(2) {
						v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
						v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
						if v170 == int32(9) {
							v173 = v167
						} else {
							v173 = v167 + int32(8)
						}
						v180 = v173
					} else {
						v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
						v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 502, 2))))
						v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
						v180 = v174 + (v175 + v176)
					}
					v181 = v180 + v160
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v181
					v183 = v181
				}
			}
		} else {
			if v140&int32(255) == int32(0) {
				v183 = v138
			} else {
				v160 = v138
				v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
				if v161 == int32(0) {
					v183 = v160
				} else {
					v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
					if v164 == int32(2) {
						v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
						v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
						if v170 == int32(9) {
							v173 = v167
						} else {
							v173 = v167 + int32(8)
						}
						v180 = v173
					} else {
						v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
						v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 502, 2))))
						v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
						v180 = v174 + (v175 + v176)
					}
					v181 = v180 + v160
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v181
					v183 = v181
				}
			}
		}
		v185 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v185)
		v187 = F_CheckAvailableSize(m, l0, v183)
		mBase = m.M
		v190 = m.ExcPending
		if v190 != 0 {
			return int32(0)
		} else {
			if v187 != 0 {
				v478 = v187
				m.G0 = v11 + int32(16)
				return v478
			} else {
				v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
				v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
				v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
				v195 = v191 + (v192 + v193)
				if v192 == int32(0) {
				} else {
					v198 = int32(22)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))) = uint8(v198)
					v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 1, 1))) = uint8(v200)
					v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
					if base.Ui32(int32(4)) <= base.Ui32(v202) {
						v206 = int32(3)
					} else {
						v206 = v202
					}
					if v200 != int32(3) {
						v209 = v202
					} else {
						v209 = v206
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 2, 1))) = uint8(v209)
					v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
					if v211&int32(64) != 0 {
					} else {
						v215 = v136 + int32(4)
						v216 = int32(8)
						v222 = v215<<(uint(v216)%32) | int32(base.Ui32(v215&int32(65280))>>(uint(v216)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 3, 2))) = uint16(v222)
					}
				}
				v226 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 9, 1))) = uint8(v226)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 1))) = uint8(v136)
				v229 = int32(13)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 5, 1))) = uint8(v229)
				v232 = int32(base.Ui32(v136) >> (uint(int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 7, 1))) = uint8(v232)
				v235 = int32(base.Ui32(v136) >> (uint(int32(16)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 6, 1))) = uint8(v235)
				v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
				switch v237 - int32(192) {
				case 0, 12:
					v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 510, 1))))
					if v241 == int32(3) {
						v245 = int32(64)
					} else {
						v245 = int32(1)
					}
				default:
					v245 = int32(1)
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 10, 1))) = uint8(v245)
				v247 = int32(11)
				v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				if v248 != int32(3) {
					v270 = v247
				} else {
					v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
					if base.Ui32(v251) < base.Ui32(int32(3)) {
						v270 = v247
					} else {
						v254 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 2))))
						v255 = int32(8)
						v259 = v254<<(uint(v255)%32) | int32(base.Ui32(v254)>>(uint(v255)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 11, 2))) = uint16(v259)
						v261 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 2))))
						if v261 != 0 {
							base.MemoryCopy(m, v195+int32(13), v18+int32(304), v261)
						} else {
						}
						v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 2))))
						v270 = v267 + int32(13)
					}
				}
				v272 = int32(8)
				v278 = v127<<(uint(v272)%32) | int32(base.Ui32(v127&int32(65280))>>(uint(v272)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v195)), 0, 2))) = uint16(v278)
				v281 = v270 + int32(2)
				v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
				if v282&int32(3) == int32(0) {
					v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4528, 4)))
					if v287 != 0 {
						v296 = v287
						v300 = v281
						v301 = v296
						for {
							v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 4, 4)))
							if v305 != 0 {
								v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
								v309 = v11 + int32(6)
								v310 = int32(0)
								if v309 == v310 {
									v315 = int32(1)
									if base.Ui32(v307) < base.Ui32(int32(128)) {
										v367 = v315
									} else {
										v326 = v315
										v327 = v310
										if base.Ui32(int32(16777215)) < base.Ui32(v307) {
											v339 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v307) {
												v339 = int32(3)
											} else {
												if base.Ui32(v307) < base.Ui32(int32(256)) {
													v338 = int32(1)
												} else {
													v338 = int32(2)
												}
												v339 = v338
											}
										}
										if v309 != 0 {
											v341 = v339 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v341)
											v345 = v326
											v346 = v339
											for {
												v349 = int32(255)
												v355 = int32(base.Ui32(v307) >> (uint(v346&v349<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v327)), 0, 1))) = uint8(v355)
												v357 = int32(1)
												v358 = v345 + v357
												v360 = v346 - v357
												if v360&v349 != 0 {
													v345 = v358
													v346 = v360
													continue
												} else {
													break
												}
												break
											}
											v367 = v358
										} else {
											v367 = v339 + int32(1)
										}
									}
								} else {
									v318 = int32(48)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v318)
									v320 = int32(1)
									v322 = v11 + int32(7)
									if base.Ui32(int32(127)) < base.Ui32(v307) {
										v326 = v320
										v327 = v322
										if base.Ui32(int32(16777215)) < base.Ui32(v307) {
											v339 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v307) {
												v339 = int32(3)
											} else {
												if base.Ui32(v307) < base.Ui32(int32(256)) {
													v338 = int32(1)
												} else {
													v338 = int32(2)
												}
												v339 = v338
											}
										}
										if v309 != 0 {
											v341 = v339 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v341)
											v345 = v326
											v346 = v339
											for {
												v349 = int32(255)
												v355 = int32(base.Ui32(v307) >> (uint(v346&v349<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v327)), 0, 1))) = uint8(v355)
												v357 = int32(1)
												v358 = v345 + v357
												v360 = v346 - v357
												if v360&v349 != 0 {
													v345 = v358
													v346 = v360
													continue
												} else {
													break
												}
												break
											}
											v367 = v358
										} else {
											v367 = v339 + int32(1)
										}
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))) = uint8(v307)
										v367 = v320
									}
								}
								v372 = v367 + int32(1) + v307
								v373 = int32(8)
								v379 = v372<<(uint(v373)%32) | int32(base.Ui32(v372&int32(65280))>>(uint(v373)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v300)), 0, 2))) = uint16(v379)
								v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
								v383 = v300 + int32(2)
								v384 = v195 + v383
								v385 = int32(0)
								if v384 == v385 {
									v390 = int32(1)
									if base.Ui32(v381) < base.Ui32(int32(128)) {
										v442 = v390
									} else {
										v401 = v390
										v402 = v385
										if base.Ui32(int32(16777215)) < base.Ui32(v381) {
											v414 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v381) {
												v414 = int32(3)
											} else {
												if base.Ui32(v381) < base.Ui32(int32(256)) {
													v413 = int32(1)
												} else {
													v413 = int32(2)
												}
												v414 = v413
											}
										}
										if v384 != 0 {
											v416 = v414 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))) = uint8(v416)
											v420 = v401
											v421 = v414
											for {
												v424 = int32(255)
												v430 = int32(base.Ui32(v381) >> (uint(v421&v424<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v402)), 0, 1))) = uint8(v430)
												v432 = int32(1)
												v433 = v420 + v432
												v435 = v421 - v432
												if v435&v424 != 0 {
													v420 = v433
													v421 = v435
													continue
												} else {
													break
												}
												break
											}
											v442 = v433
										} else {
											v442 = v414 + int32(1)
										}
									}
								} else {
									v393 = int32(48)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v393)
									v395 = int32(1)
									v397 = v384 + v395
									if base.Ui32(int32(127)) < base.Ui32(v381) {
										v401 = v395
										v402 = v397
										if base.Ui32(int32(16777215)) < base.Ui32(v381) {
											v414 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v381) {
												v414 = int32(3)
											} else {
												if base.Ui32(v381) < base.Ui32(int32(256)) {
													v413 = int32(1)
												} else {
													v413 = int32(2)
												}
												v414 = v413
											}
										}
										if v384 != 0 {
											v416 = v414 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))) = uint8(v416)
											v420 = v401
											v421 = v414
											for {
												v424 = int32(255)
												v430 = int32(base.Ui32(v381) >> (uint(v421&v424<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v402)), 0, 1))) = uint8(v430)
												v432 = int32(1)
												v433 = v420 + v432
												v435 = v421 - v432
												if v435&v424 != 0 {
													v420 = v433
													v421 = v435
													continue
												} else {
													break
												}
												break
											}
											v442 = v433
										} else {
											v442 = v414 + int32(1)
										}
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))) = uint8(v381)
										v442 = v395
									}
								}
								v447 = v442 + int32(1) + v383
								v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
								if v448 != 0 {
									base.MemoryCopy(m, v195+v447, v305+int32(920), v448)
								} else {
								}
								v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
								v455 = v453 + v447
							} else {
								v455 = v300
							}
							v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 16, 4)))
							if v457 != 0 {
								v300 = v455
								v301 = v457
								continue
							} else {
								break
							}
							break
						}
						v461 = v455
					} else {
						v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 64, 4)))
						if v289 != 0 {
							v296 = v289
							v300 = v281
							v301 = v296
							for {
								v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 4, 4)))
								if v305 != 0 {
									v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
									v309 = v11 + int32(6)
									v310 = int32(0)
									if v309 == v310 {
										v315 = int32(1)
										if base.Ui32(v307) < base.Ui32(int32(128)) {
											v367 = v315
										} else {
											v326 = v315
											v327 = v310
											if base.Ui32(int32(16777215)) < base.Ui32(v307) {
												v339 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v307) {
													v339 = int32(3)
												} else {
													if base.Ui32(v307) < base.Ui32(int32(256)) {
														v338 = int32(1)
													} else {
														v338 = int32(2)
													}
													v339 = v338
												}
											}
											if v309 != 0 {
												v341 = v339 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v341)
												v345 = v326
												v346 = v339
												for {
													v349 = int32(255)
													v355 = int32(base.Ui32(v307) >> (uint(v346&v349<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v327)), 0, 1))) = uint8(v355)
													v357 = int32(1)
													v358 = v345 + v357
													v360 = v346 - v357
													if v360&v349 != 0 {
														v345 = v358
														v346 = v360
														continue
													} else {
														break
													}
													break
												}
												v367 = v358
											} else {
												v367 = v339 + int32(1)
											}
										}
									} else {
										v318 = int32(48)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v318)
										v320 = int32(1)
										v322 = v11 + int32(7)
										if base.Ui32(int32(127)) < base.Ui32(v307) {
											v326 = v320
											v327 = v322
											if base.Ui32(int32(16777215)) < base.Ui32(v307) {
												v339 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v307) {
													v339 = int32(3)
												} else {
													if base.Ui32(v307) < base.Ui32(int32(256)) {
														v338 = int32(1)
													} else {
														v338 = int32(2)
													}
													v339 = v338
												}
											}
											if v309 != 0 {
												v341 = v339 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v341)
												v345 = v326
												v346 = v339
												for {
													v349 = int32(255)
													v355 = int32(base.Ui32(v307) >> (uint(v346&v349<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v327)), 0, 1))) = uint8(v355)
													v357 = int32(1)
													v358 = v345 + v357
													v360 = v346 - v357
													if v360&v349 != 0 {
														v345 = v358
														v346 = v360
														continue
													} else {
														break
													}
													break
												}
												v367 = v358
											} else {
												v367 = v339 + int32(1)
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))) = uint8(v307)
											v367 = v320
										}
									}
									v372 = v367 + int32(1) + v307
									v373 = int32(8)
									v379 = v372<<(uint(v373)%32) | int32(base.Ui32(v372&int32(65280))>>(uint(v373)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v300)), 0, 2))) = uint16(v379)
									v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
									v383 = v300 + int32(2)
									v384 = v195 + v383
									v385 = int32(0)
									if v384 == v385 {
										v390 = int32(1)
										if base.Ui32(v381) < base.Ui32(int32(128)) {
											v442 = v390
										} else {
											v401 = v390
											v402 = v385
											if base.Ui32(int32(16777215)) < base.Ui32(v381) {
												v414 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v381) {
													v414 = int32(3)
												} else {
													if base.Ui32(v381) < base.Ui32(int32(256)) {
														v413 = int32(1)
													} else {
														v413 = int32(2)
													}
													v414 = v413
												}
											}
											if v384 != 0 {
												v416 = v414 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))) = uint8(v416)
												v420 = v401
												v421 = v414
												for {
													v424 = int32(255)
													v430 = int32(base.Ui32(v381) >> (uint(v421&v424<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v402)), 0, 1))) = uint8(v430)
													v432 = int32(1)
													v433 = v420 + v432
													v435 = v421 - v432
													if v435&v424 != 0 {
														v420 = v433
														v421 = v435
														continue
													} else {
														break
													}
													break
												}
												v442 = v433
											} else {
												v442 = v414 + int32(1)
											}
										}
									} else {
										v393 = int32(48)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v393)
										v395 = int32(1)
										v397 = v384 + v395
										if base.Ui32(int32(127)) < base.Ui32(v381) {
											v401 = v395
											v402 = v397
											if base.Ui32(int32(16777215)) < base.Ui32(v381) {
												v414 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v381) {
													v414 = int32(3)
												} else {
													if base.Ui32(v381) < base.Ui32(int32(256)) {
														v413 = int32(1)
													} else {
														v413 = int32(2)
													}
													v414 = v413
												}
											}
											if v384 != 0 {
												v416 = v414 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))) = uint8(v416)
												v420 = v401
												v421 = v414
												for {
													v424 = int32(255)
													v430 = int32(base.Ui32(v381) >> (uint(v421&v424<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v402)), 0, 1))) = uint8(v430)
													v432 = int32(1)
													v433 = v420 + v432
													v435 = v421 - v432
													if v435&v424 != 0 {
														v420 = v433
														v421 = v435
														continue
													} else {
														break
													}
													break
												}
												v442 = v433
											} else {
												v442 = v414 + int32(1)
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))) = uint8(v381)
											v442 = v395
										}
									}
									v447 = v442 + int32(1) + v383
									v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
									if v448 != 0 {
										base.MemoryCopy(m, v195+v447, v305+int32(920), v448)
									} else {
									}
									v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
									v455 = v453 + v447
								} else {
									v455 = v300
								}
								v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 16, 4)))
								if v457 != 0 {
									v300 = v455
									v301 = v457
									continue
								} else {
									break
								}
								break
							}
							v461 = v455
						} else {
							v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
							if v291 != 0 {
								v296 = v291
								v300 = v281
								v301 = v296
								for {
									v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 4, 4)))
									if v305 != 0 {
										v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
										v309 = v11 + int32(6)
										v310 = int32(0)
										if v309 == v310 {
											v315 = int32(1)
											if base.Ui32(v307) < base.Ui32(int32(128)) {
												v367 = v315
											} else {
												v326 = v315
												v327 = v310
												if base.Ui32(int32(16777215)) < base.Ui32(v307) {
													v339 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v307) {
														v339 = int32(3)
													} else {
														if base.Ui32(v307) < base.Ui32(int32(256)) {
															v338 = int32(1)
														} else {
															v338 = int32(2)
														}
														v339 = v338
													}
												}
												if v309 != 0 {
													v341 = v339 | int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v341)
													v345 = v326
													v346 = v339
													for {
														v349 = int32(255)
														v355 = int32(base.Ui32(v307) >> (uint(v346&v349<<(uint(int32(3))%32)-int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v327)), 0, 1))) = uint8(v355)
														v357 = int32(1)
														v358 = v345 + v357
														v360 = v346 - v357
														if v360&v349 != 0 {
															v345 = v358
															v346 = v360
															continue
														} else {
															break
														}
														break
													}
													v367 = v358
												} else {
													v367 = v339 + int32(1)
												}
											}
										} else {
											v318 = int32(48)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v318)
											v320 = int32(1)
											v322 = v11 + int32(7)
											if base.Ui32(int32(127)) < base.Ui32(v307) {
												v326 = v320
												v327 = v322
												if base.Ui32(int32(16777215)) < base.Ui32(v307) {
													v339 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v307) {
														v339 = int32(3)
													} else {
														if base.Ui32(v307) < base.Ui32(int32(256)) {
															v338 = int32(1)
														} else {
															v338 = int32(2)
														}
														v339 = v338
													}
												}
												if v309 != 0 {
													v341 = v339 | int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v341)
													v345 = v326
													v346 = v339
													for {
														v349 = int32(255)
														v355 = int32(base.Ui32(v307) >> (uint(v346&v349<<(uint(int32(3))%32)-int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v327)), 0, 1))) = uint8(v355)
														v357 = int32(1)
														v358 = v345 + v357
														v360 = v346 - v357
														if v360&v349 != 0 {
															v345 = v358
															v346 = v360
															continue
														} else {
															break
														}
														break
													}
													v367 = v358
												} else {
													v367 = v339 + int32(1)
												}
											} else {
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))) = uint8(v307)
												v367 = v320
											}
										}
										v372 = v367 + int32(1) + v307
										v373 = int32(8)
										v379 = v372<<(uint(v373)%32) | int32(base.Ui32(v372&int32(65280))>>(uint(v373)%32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v300)), 0, 2))) = uint16(v379)
										v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
										v383 = v300 + int32(2)
										v384 = v195 + v383
										v385 = int32(0)
										if v384 == v385 {
											v390 = int32(1)
											if base.Ui32(v381) < base.Ui32(int32(128)) {
												v442 = v390
											} else {
												v401 = v390
												v402 = v385
												if base.Ui32(int32(16777215)) < base.Ui32(v381) {
													v414 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v381) {
														v414 = int32(3)
													} else {
														if base.Ui32(v381) < base.Ui32(int32(256)) {
															v413 = int32(1)
														} else {
															v413 = int32(2)
														}
														v414 = v413
													}
												}
												if v384 != 0 {
													v416 = v414 | int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))) = uint8(v416)
													v420 = v401
													v421 = v414
													for {
														v424 = int32(255)
														v430 = int32(base.Ui32(v381) >> (uint(v421&v424<<(uint(int32(3))%32)-int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v402)), 0, 1))) = uint8(v430)
														v432 = int32(1)
														v433 = v420 + v432
														v435 = v421 - v432
														if v435&v424 != 0 {
															v420 = v433
															v421 = v435
															continue
														} else {
															break
														}
														break
													}
													v442 = v433
												} else {
													v442 = v414 + int32(1)
												}
											}
										} else {
											v393 = int32(48)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v393)
											v395 = int32(1)
											v397 = v384 + v395
											if base.Ui32(int32(127)) < base.Ui32(v381) {
												v401 = v395
												v402 = v397
												if base.Ui32(int32(16777215)) < base.Ui32(v381) {
													v414 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v381) {
														v414 = int32(3)
													} else {
														if base.Ui32(v381) < base.Ui32(int32(256)) {
															v413 = int32(1)
														} else {
															v413 = int32(2)
														}
														v414 = v413
													}
												}
												if v384 != 0 {
													v416 = v414 | int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))) = uint8(v416)
													v420 = v401
													v421 = v414
													for {
														v424 = int32(255)
														v430 = int32(base.Ui32(v381) >> (uint(v421&v424<<(uint(int32(3))%32)-int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v402)), 0, 1))) = uint8(v430)
														v432 = int32(1)
														v433 = v420 + v432
														v435 = v421 - v432
														if v435&v424 != 0 {
															v420 = v433
															v421 = v435
															continue
														} else {
															break
														}
														break
													}
													v442 = v433
												} else {
													v442 = v414 + int32(1)
												}
											} else {
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))) = uint8(v381)
												v442 = v395
											}
										}
										v447 = v442 + int32(1) + v383
										v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
										if v448 != 0 {
											base.MemoryCopy(m, v195+v447, v305+int32(920), v448)
										} else {
										}
										v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
										v455 = v453 + v447
									} else {
										v455 = v300
									}
									v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 16, 4)))
									if v457 != 0 {
										v300 = v455
										v301 = v457
										continue
									} else {
										break
									}
									break
								}
								v461 = v455
							} else {
								v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 68, 4)))
								if v293 == int32(0) {
									v461 = v281
								} else {
									v296 = v293
									v300 = v281
									v301 = v296
									for {
										v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 4, 4)))
										if v305 != 0 {
											v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
											v309 = v11 + int32(6)
											v310 = int32(0)
											if v309 == v310 {
												v315 = int32(1)
												if base.Ui32(v307) < base.Ui32(int32(128)) {
													v367 = v315
												} else {
													v326 = v315
													v327 = v310
													if base.Ui32(int32(16777215)) < base.Ui32(v307) {
														v339 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v307) {
															v339 = int32(3)
														} else {
															if base.Ui32(v307) < base.Ui32(int32(256)) {
																v338 = int32(1)
															} else {
																v338 = int32(2)
															}
															v339 = v338
														}
													}
													if v309 != 0 {
														v341 = v339 | int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v341)
														v345 = v326
														v346 = v339
														for {
															v349 = int32(255)
															v355 = int32(base.Ui32(v307) >> (uint(v346&v349<<(uint(int32(3))%32)-int32(8)) % 32))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v327)), 0, 1))) = uint8(v355)
															v357 = int32(1)
															v358 = v345 + v357
															v360 = v346 - v357
															if v360&v349 != 0 {
																v345 = v358
																v346 = v360
																continue
															} else {
																break
															}
															break
														}
														v367 = v358
													} else {
														v367 = v339 + int32(1)
													}
												}
											} else {
												v318 = int32(48)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v318)
												v320 = int32(1)
												v322 = v11 + int32(7)
												if base.Ui32(int32(127)) < base.Ui32(v307) {
													v326 = v320
													v327 = v322
													if base.Ui32(int32(16777215)) < base.Ui32(v307) {
														v339 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v307) {
															v339 = int32(3)
														} else {
															if base.Ui32(v307) < base.Ui32(int32(256)) {
																v338 = int32(1)
															} else {
																v338 = int32(2)
															}
															v339 = v338
														}
													}
													if v309 != 0 {
														v341 = v339 | int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v341)
														v345 = v326
														v346 = v339
														for {
															v349 = int32(255)
															v355 = int32(base.Ui32(v307) >> (uint(v346&v349<<(uint(int32(3))%32)-int32(8)) % 32))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v327)), 0, 1))) = uint8(v355)
															v357 = int32(1)
															v358 = v345 + v357
															v360 = v346 - v357
															if v360&v349 != 0 {
																v345 = v358
																v346 = v360
																continue
															} else {
																break
															}
															break
														}
														v367 = v358
													} else {
														v367 = v339 + int32(1)
													}
												} else {
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))) = uint8(v307)
													v367 = v320
												}
											}
											v372 = v367 + int32(1) + v307
											v373 = int32(8)
											v379 = v372<<(uint(v373)%32) | int32(base.Ui32(v372&int32(65280))>>(uint(v373)%32))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v300)), 0, 2))) = uint16(v379)
											v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
											v383 = v300 + int32(2)
											v384 = v195 + v383
											v385 = int32(0)
											if v384 == v385 {
												v390 = int32(1)
												if base.Ui32(v381) < base.Ui32(int32(128)) {
													v442 = v390
												} else {
													v401 = v390
													v402 = v385
													if base.Ui32(int32(16777215)) < base.Ui32(v381) {
														v414 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v381) {
															v414 = int32(3)
														} else {
															if base.Ui32(v381) < base.Ui32(int32(256)) {
																v413 = int32(1)
															} else {
																v413 = int32(2)
															}
															v414 = v413
														}
													}
													if v384 != 0 {
														v416 = v414 | int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))) = uint8(v416)
														v420 = v401
														v421 = v414
														for {
															v424 = int32(255)
															v430 = int32(base.Ui32(v381) >> (uint(v421&v424<<(uint(int32(3))%32)-int32(8)) % 32))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v402)), 0, 1))) = uint8(v430)
															v432 = int32(1)
															v433 = v420 + v432
															v435 = v421 - v432
															if v435&v424 != 0 {
																v420 = v433
																v421 = v435
																continue
															} else {
																break
															}
															break
														}
														v442 = v433
													} else {
														v442 = v414 + int32(1)
													}
												}
											} else {
												v393 = int32(48)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v393)
												v395 = int32(1)
												v397 = v384 + v395
												if base.Ui32(int32(127)) < base.Ui32(v381) {
													v401 = v395
													v402 = v397
													if base.Ui32(int32(16777215)) < base.Ui32(v381) {
														v414 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v381) {
															v414 = int32(3)
														} else {
															if base.Ui32(v381) < base.Ui32(int32(256)) {
																v413 = int32(1)
															} else {
																v413 = int32(2)
															}
															v414 = v413
														}
													}
													if v384 != 0 {
														v416 = v414 | int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))) = uint8(v416)
														v420 = v401
														v421 = v414
														for {
															v424 = int32(255)
															v430 = int32(base.Ui32(v381) >> (uint(v421&v424<<(uint(int32(3))%32)-int32(8)) % 32))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v402)), 0, 1))) = uint8(v430)
															v432 = int32(1)
															v433 = v420 + v432
															v435 = v421 - v432
															if v435&v424 != 0 {
																v420 = v433
																v421 = v435
																continue
															} else {
																break
															}
															break
														}
														v442 = v433
													} else {
														v442 = v414 + int32(1)
													}
												} else {
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))) = uint8(v381)
													v442 = v395
												}
											}
											v447 = v442 + int32(1) + v383
											v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
											if v448 != 0 {
												base.MemoryCopy(m, v195+v447, v305+int32(920), v448)
											} else {
											}
											v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
											v455 = v453 + v447
										} else {
											v455 = v300
										}
										v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 16, 4)))
										if v457 != 0 {
											v300 = v455
											v301 = v457
											continue
										} else {
											break
										}
										break
									}
									v461 = v455
								}
							}
						}
					}
				} else {
					v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
					if v291 != 0 {
						v296 = v291
						v300 = v281
						v301 = v296
						for {
							v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 4, 4)))
							if v305 != 0 {
								v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
								v309 = v11 + int32(6)
								v310 = int32(0)
								if v309 == v310 {
									v315 = int32(1)
									if base.Ui32(v307) < base.Ui32(int32(128)) {
										v367 = v315
									} else {
										v326 = v315
										v327 = v310
										if base.Ui32(int32(16777215)) < base.Ui32(v307) {
											v339 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v307) {
												v339 = int32(3)
											} else {
												if base.Ui32(v307) < base.Ui32(int32(256)) {
													v338 = int32(1)
												} else {
													v338 = int32(2)
												}
												v339 = v338
											}
										}
										if v309 != 0 {
											v341 = v339 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v341)
											v345 = v326
											v346 = v339
											for {
												v349 = int32(255)
												v355 = int32(base.Ui32(v307) >> (uint(v346&v349<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v327)), 0, 1))) = uint8(v355)
												v357 = int32(1)
												v358 = v345 + v357
												v360 = v346 - v357
												if v360&v349 != 0 {
													v345 = v358
													v346 = v360
													continue
												} else {
													break
												}
												break
											}
											v367 = v358
										} else {
											v367 = v339 + int32(1)
										}
									}
								} else {
									v318 = int32(48)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v318)
									v320 = int32(1)
									v322 = v11 + int32(7)
									if base.Ui32(int32(127)) < base.Ui32(v307) {
										v326 = v320
										v327 = v322
										if base.Ui32(int32(16777215)) < base.Ui32(v307) {
											v339 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v307) {
												v339 = int32(3)
											} else {
												if base.Ui32(v307) < base.Ui32(int32(256)) {
													v338 = int32(1)
												} else {
													v338 = int32(2)
												}
												v339 = v338
											}
										}
										if v309 != 0 {
											v341 = v339 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v341)
											v345 = v326
											v346 = v339
											for {
												v349 = int32(255)
												v355 = int32(base.Ui32(v307) >> (uint(v346&v349<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v327)), 0, 1))) = uint8(v355)
												v357 = int32(1)
												v358 = v345 + v357
												v360 = v346 - v357
												if v360&v349 != 0 {
													v345 = v358
													v346 = v360
													continue
												} else {
													break
												}
												break
											}
											v367 = v358
										} else {
											v367 = v339 + int32(1)
										}
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))) = uint8(v307)
										v367 = v320
									}
								}
								v372 = v367 + int32(1) + v307
								v373 = int32(8)
								v379 = v372<<(uint(v373)%32) | int32(base.Ui32(v372&int32(65280))>>(uint(v373)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v300)), 0, 2))) = uint16(v379)
								v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
								v383 = v300 + int32(2)
								v384 = v195 + v383
								v385 = int32(0)
								if v384 == v385 {
									v390 = int32(1)
									if base.Ui32(v381) < base.Ui32(int32(128)) {
										v442 = v390
									} else {
										v401 = v390
										v402 = v385
										if base.Ui32(int32(16777215)) < base.Ui32(v381) {
											v414 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v381) {
												v414 = int32(3)
											} else {
												if base.Ui32(v381) < base.Ui32(int32(256)) {
													v413 = int32(1)
												} else {
													v413 = int32(2)
												}
												v414 = v413
											}
										}
										if v384 != 0 {
											v416 = v414 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))) = uint8(v416)
											v420 = v401
											v421 = v414
											for {
												v424 = int32(255)
												v430 = int32(base.Ui32(v381) >> (uint(v421&v424<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v402)), 0, 1))) = uint8(v430)
												v432 = int32(1)
												v433 = v420 + v432
												v435 = v421 - v432
												if v435&v424 != 0 {
													v420 = v433
													v421 = v435
													continue
												} else {
													break
												}
												break
											}
											v442 = v433
										} else {
											v442 = v414 + int32(1)
										}
									}
								} else {
									v393 = int32(48)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v393)
									v395 = int32(1)
									v397 = v384 + v395
									if base.Ui32(int32(127)) < base.Ui32(v381) {
										v401 = v395
										v402 = v397
										if base.Ui32(int32(16777215)) < base.Ui32(v381) {
											v414 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v381) {
												v414 = int32(3)
											} else {
												if base.Ui32(v381) < base.Ui32(int32(256)) {
													v413 = int32(1)
												} else {
													v413 = int32(2)
												}
												v414 = v413
											}
										}
										if v384 != 0 {
											v416 = v414 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))) = uint8(v416)
											v420 = v401
											v421 = v414
											for {
												v424 = int32(255)
												v430 = int32(base.Ui32(v381) >> (uint(v421&v424<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v402)), 0, 1))) = uint8(v430)
												v432 = int32(1)
												v433 = v420 + v432
												v435 = v421 - v432
												if v435&v424 != 0 {
													v420 = v433
													v421 = v435
													continue
												} else {
													break
												}
												break
											}
											v442 = v433
										} else {
											v442 = v414 + int32(1)
										}
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))) = uint8(v381)
										v442 = v395
									}
								}
								v447 = v442 + int32(1) + v383
								v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
								if v448 != 0 {
									base.MemoryCopy(m, v195+v447, v305+int32(920), v448)
								} else {
								}
								v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
								v455 = v453 + v447
							} else {
								v455 = v300
							}
							v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 16, 4)))
							if v457 != 0 {
								v300 = v455
								v301 = v457
								continue
							} else {
								break
							}
							break
						}
						v461 = v455
					} else {
						v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 68, 4)))
						if v293 == int32(0) {
							v461 = v281
						} else {
							v296 = v293
							v300 = v281
							v301 = v296
							for {
								v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 4, 4)))
								if v305 != 0 {
									v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
									v309 = v11 + int32(6)
									v310 = int32(0)
									if v309 == v310 {
										v315 = int32(1)
										if base.Ui32(v307) < base.Ui32(int32(128)) {
											v367 = v315
										} else {
											v326 = v315
											v327 = v310
											if base.Ui32(int32(16777215)) < base.Ui32(v307) {
												v339 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v307) {
													v339 = int32(3)
												} else {
													if base.Ui32(v307) < base.Ui32(int32(256)) {
														v338 = int32(1)
													} else {
														v338 = int32(2)
													}
													v339 = v338
												}
											}
											if v309 != 0 {
												v341 = v339 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v341)
												v345 = v326
												v346 = v339
												for {
													v349 = int32(255)
													v355 = int32(base.Ui32(v307) >> (uint(v346&v349<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v327)), 0, 1))) = uint8(v355)
													v357 = int32(1)
													v358 = v345 + v357
													v360 = v346 - v357
													if v360&v349 != 0 {
														v345 = v358
														v346 = v360
														continue
													} else {
														break
													}
													break
												}
												v367 = v358
											} else {
												v367 = v339 + int32(1)
											}
										}
									} else {
										v318 = int32(48)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v318)
										v320 = int32(1)
										v322 = v11 + int32(7)
										if base.Ui32(int32(127)) < base.Ui32(v307) {
											v326 = v320
											v327 = v322
											if base.Ui32(int32(16777215)) < base.Ui32(v307) {
												v339 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v307) {
													v339 = int32(3)
												} else {
													if base.Ui32(v307) < base.Ui32(int32(256)) {
														v338 = int32(1)
													} else {
														v338 = int32(2)
													}
													v339 = v338
												}
											}
											if v309 != 0 {
												v341 = v339 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v341)
												v345 = v326
												v346 = v339
												for {
													v349 = int32(255)
													v355 = int32(base.Ui32(v307) >> (uint(v346&v349<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v327)), 0, 1))) = uint8(v355)
													v357 = int32(1)
													v358 = v345 + v357
													v360 = v346 - v357
													if v360&v349 != 0 {
														v345 = v358
														v346 = v360
														continue
													} else {
														break
													}
													break
												}
												v367 = v358
											} else {
												v367 = v339 + int32(1)
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))) = uint8(v307)
											v367 = v320
										}
									}
									v372 = v367 + int32(1) + v307
									v373 = int32(8)
									v379 = v372<<(uint(v373)%32) | int32(base.Ui32(v372&int32(65280))>>(uint(v373)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v300)), 0, 2))) = uint16(v379)
									v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
									v383 = v300 + int32(2)
									v384 = v195 + v383
									v385 = int32(0)
									if v384 == v385 {
										v390 = int32(1)
										if base.Ui32(v381) < base.Ui32(int32(128)) {
											v442 = v390
										} else {
											v401 = v390
											v402 = v385
											if base.Ui32(int32(16777215)) < base.Ui32(v381) {
												v414 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v381) {
													v414 = int32(3)
												} else {
													if base.Ui32(v381) < base.Ui32(int32(256)) {
														v413 = int32(1)
													} else {
														v413 = int32(2)
													}
													v414 = v413
												}
											}
											if v384 != 0 {
												v416 = v414 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))) = uint8(v416)
												v420 = v401
												v421 = v414
												for {
													v424 = int32(255)
													v430 = int32(base.Ui32(v381) >> (uint(v421&v424<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v402)), 0, 1))) = uint8(v430)
													v432 = int32(1)
													v433 = v420 + v432
													v435 = v421 - v432
													if v435&v424 != 0 {
														v420 = v433
														v421 = v435
														continue
													} else {
														break
													}
													break
												}
												v442 = v433
											} else {
												v442 = v414 + int32(1)
											}
										}
									} else {
										v393 = int32(48)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v393)
										v395 = int32(1)
										v397 = v384 + v395
										if base.Ui32(int32(127)) < base.Ui32(v381) {
											v401 = v395
											v402 = v397
											if base.Ui32(int32(16777215)) < base.Ui32(v381) {
												v414 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v381) {
													v414 = int32(3)
												} else {
													if base.Ui32(v381) < base.Ui32(int32(256)) {
														v413 = int32(1)
													} else {
														v413 = int32(2)
													}
													v414 = v413
												}
											}
											if v384 != 0 {
												v416 = v414 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))) = uint8(v416)
												v420 = v401
												v421 = v414
												for {
													v424 = int32(255)
													v430 = int32(base.Ui32(v381) >> (uint(v421&v424<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v402)), 0, 1))) = uint8(v430)
													v432 = int32(1)
													v433 = v420 + v432
													v435 = v421 - v432
													if v435&v424 != 0 {
														v420 = v433
														v421 = v435
														continue
													} else {
														break
													}
													break
												}
												v442 = v433
											} else {
												v442 = v414 + int32(1)
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))) = uint8(v381)
											v442 = v395
										}
									}
									v447 = v442 + int32(1) + v383
									v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
									if v448 != 0 {
										base.MemoryCopy(m, v195+v447, v305+int32(920), v448)
									} else {
									}
									v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1280, 4)))
									v455 = v453 + v447
								} else {
									v455 = v300
								}
								v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 16, 4)))
								if v457 != 0 {
									v300 = v455
									v301 = v457
									continue
								} else {
									break
								}
								break
							}
							v461 = v455
						}
					}
				}
				v469 = F_BuildMsgOrHashOutput(m, l0, v195, v11+int32(12), v461, int32(13))
				mBase = m.M
				v470 = m.ExcPending
				if v470 != 0 {
					return int32(0)
				} else {
					if v469 != 0 {
						v478 = v469
						m.G0 = v11 + int32(16)
						return v478
					} else {
						v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
						if v472&int32(4) != 0 {
							v478 = int32(0)
							m.G0 = v11 + int32(16)
							return v478
						} else {
							v475 = F_SendBuffered(m, l0)
							mBase = m.M
							v476 = m.ExcPending
							if v476 != 0 {
								return int32(0)
							} else {
								v478 = v475
								m.G0 = v11 + int32(16)
								return v478
							}
						}
					}
				}
			}
		}
	}
}
func F_SendFinished(m *base.Module, l0 int32) int32 {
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int64
	_ = v157
	var v160 int32
	_ = v160
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v14 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v14)
	v17 = F_CheckAvailableSize(m, l0, int32(150))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 != 0 {
			v262 = v17
			m.G0 = v11 + int32(48)
			return v262
		} else {
			if v13&int32(524288) != 0 {
				v25 = int32(12)
			} else {
				v25 = int32(36)
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 3, 1))) = uint8(v25)
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 1))) = uint8(v27)
			v29 = int32(20)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v29)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
			v35 = v11 | int32(4)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			if v38&int32(768) == int32(256) {
				v43 = int32(15921416)
			} else {
				v43 = int32(15921421)
			}
			v44 = int32(0)
			v47 = m.G0
			v49 = v47 - int32(144)
			m.G0 = v49
			if l0 == v44 {
				v138 = int32(-173)
			} else {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
				if v54&int32(524288) != 0 {
					v57 = F_BuildTlsFinished(m, l0, v35, v43)
					mBase = m.M
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					v59 = v57
					v60 = v58
				} else {
					v59 = v44
					v60 = v54
				}
				if v60&int32(524288) != 0 {
					v138 = v59
				} else {
					base.MemoryFill(m, v49, int32(0), int32(96))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
					v69 = F_wc_Md5Copy(m, v66+int32(460), v49)
					mBase = m.M
					if v69 != 0 {
						v138 = v69
					} else {
						v71 = F_wc_Md5Update(m, v49, v43, int32(4))
						mBase = m.M
						if v71 != 0 {
							v138 = v71
						} else {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v76 = F_wc_Md5Update(m, v49, v72+int32(165), int32(48))
							mBase = m.M
							if v76 != 0 {
								v138 = v76
							} else {
								v79 = F_wc_Md5Update(m, v49, int32(15921440), int32(48))
								mBase = m.M
								if v79 != 0 {
									v138 = v79
								} else {
									v82 = F_wc_Md5Final(m, v49, v49+int32(112))
									mBase = m.M
									if v82 != 0 {
										v138 = v82
									} else {
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
										v85 = F_wc_InitMd5_ex(m, v49, v83, v84)
										mBase = m.M
										if v85 != 0 {
											v138 = v85
										} else {
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v90 = F_wc_Md5Update(m, v49, v86+int32(165), int32(48))
											mBase = m.M
											if v90 != 0 {
												v138 = v90
											} else {
												v93 = F_wc_Md5Update(m, v49, int32(15921488), int32(48))
												mBase = m.M
												if v93 != 0 {
													v138 = v93
												} else {
													v97 = F_wc_Md5Update(m, v49, v49+int32(112), int32(16))
													mBase = m.M
													if v97 != 0 {
														v138 = v97
													} else {
														v98 = F_wc_Md5Final(m, v49, v35)
														mBase = m.M
														if v98 != 0 {
															v138 = v98
														} else {
															base.MemoryFill(m, v49, int32(0), int32(100))
															v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
															v105 = F_wc_ShaCopy(m, v102+int32(360), v49)
															mBase = m.M
															if v105 != 0 {
																v138 = v105
															} else {
																v107 = F_wc_ShaUpdate(m, v49, v43, int32(4))
																mBase = m.M
																if v107 != 0 {
																	v138 = v107
																} else {
																	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																	v112 = F_wc_ShaUpdate(m, v49, v108+int32(165), int32(48))
																	mBase = m.M
																	if v112 != 0 {
																		v138 = v112
																	} else {
																		v115 = F_wc_ShaUpdate(m, v49, int32(15921440), int32(40))
																		mBase = m.M
																		if v115 != 0 {
																			v138 = v115
																		} else {
																			v118 = F_wc_ShaFinal(m, v49, v49+int32(112))
																			mBase = m.M
																			if v118 != 0 {
																				v138 = v118
																			} else {
																				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
																				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
																				v121 = F_wc_InitSha_ex(m, v49, v119, v120)
																				mBase = m.M
																				if v121 != 0 {
																					v138 = v121
																				} else {
																					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																					v126 = F_wc_ShaUpdate(m, v49, v122+int32(165), int32(48))
																					mBase = m.M
																					if v126 != 0 {
																						v137 = v126
																					} else {
																						v129 = F_wc_ShaUpdate(m, v49, int32(15921488), int32(40))
																						mBase = m.M
																						if v129 != 0 {
																							v137 = v129
																						} else {
																							v133 = F_wc_ShaUpdate(m, v49, v49+int32(112), int32(20))
																							mBase = m.M
																							if v133 != 0 {
																								v137 = v133
																							} else {
																								v136 = F_wc_ShaFinal(m, v49, v35+int32(16))
																								mBase = m.M
																								v137 = v136
																							}
																						}
																					}
																					v138 = v137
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
			m.G0 = v49 + int32(144)
			if v138 != 0 {
				v262 = v138
				m.G0 = v11 + int32(48)
				return v262
			} else {
				v144 = v31 + v32 + v33
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
				if v145 != 0 {
					v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					if v148&int32(768) == int32(256) {
						v153 = int32(8)
					} else {
						v153 = int32(20)
					}
					v154 = v145 + v153
					v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4))) = v155
					v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8))) = v157
				} else {
				}
				v160 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v160)
				v167 = int32(0)
				v170 = F_BuildMessage(m, l0, v144, int32(150), v11, v25+int32(4), int32(22), v160, v167, v167, v167)
				mBase = m.M
				v171 = m.ExcPending
				if v171 != 0 {
					return int32(0)
				} else {
					if v170 < int32(0) {
						v262 = int32(-320)
						m.G0 = v11 + int32(48)
						return v262
					} else {
						v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
						if v175&int32(32768) == int32(0) {
							F_SetupSession(m, l0)
							mBase = m.M
							v181 = m.ExcPending
							if v181 != 0 {
								return int32(0)
							} else {
								F_AddSession(m, l0)
								mBase = m.M
								v183 = m.ExcPending
								if v183 != 0 {
									return int32(0)
								} else {
									v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									if v184&int32(768) != 0 {
										v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
										if v219 == int32(0) {
											v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
											v257 = F_SendBuffered(m, l0)
											mBase = m.M
											v258 = m.ExcPending
											if v258 != 0 {
												return int32(0)
											} else {
												v259 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
												v262 = v257
												m.G0 = v11 + int32(48)
												return v262
											}
										} else {
											if v170 == int32(0) {
												v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
												v257 = F_SendBuffered(m, l0)
												mBase = m.M
												v258 = m.ExcPending
												if v258 != 0 {
													return int32(0)
												} else {
													v259 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
													v262 = v257
													m.G0 = v11 + int32(48)
													return v262
												}
											} else {
												v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
												if v224 == int32(0) {
													v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
													v257 = F_SendBuffered(m, l0)
													mBase = m.M
													v258 = m.ExcPending
													if v258 != 0 {
														return int32(0)
													} else {
														v259 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
														v262 = v257
														m.G0 = v11 + int32(48)
														return v262
													}
												} else {
													v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
													if v227 == int32(1) {
														v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
														v257 = F_SendBuffered(m, l0)
														mBase = m.M
														v258 = m.ExcPending
														if v258 != 0 {
															return int32(0)
														} else {
															v259 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
															v262 = v257
															m.G0 = v11 + int32(48)
															return v262
														}
													} else {
														v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
														v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
														v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
														m.T0[v224].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v231<<(uint(int32(4))%32)|v231)&int32(3855)+v237<<(uint(int32(8))%32)&int32(3840)|v237<<(uint(int32(12))%32)&int32(983040), int32(22), v144, v170, l0, v249)
														mBase = m.M
														v251 = m.ExcPending
														if v251 != 0 {
															return int32(0)
														} else {
															v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
															v257 = F_SendBuffered(m, l0)
															mBase = m.M
															v258 = m.ExcPending
															if v258 != 0 {
																return int32(0)
															} else {
																v259 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
																v262 = v257
																m.G0 = v11 + int32(48)
																return v262
															}
														}
													}
												}
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(2)
										v189 = int32(10)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v189)
										v199 = v184
										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
										if v200 != 0 {
											m.T0[v200].(func(*base.Module, int32, int32, int32))(m, l0, int32(32), int32(1))
											mBase = m.M
											v204 = m.ExcPending
											if v204 != 0 {
												return int32(0)
											} else {
												v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
												v206 = v205
												v207 = int32(272)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v207)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v206<<(uint(int32(1))%32)&int32(65536) | v206&int32(-65537)
												v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
												if v219 == int32(0) {
													v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
													v257 = F_SendBuffered(m, l0)
													mBase = m.M
													v258 = m.ExcPending
													if v258 != 0 {
														return int32(0)
													} else {
														v259 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
														v262 = v257
														m.G0 = v11 + int32(48)
														return v262
													}
												} else {
													if v170 == int32(0) {
														v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
														v257 = F_SendBuffered(m, l0)
														mBase = m.M
														v258 = m.ExcPending
														if v258 != 0 {
															return int32(0)
														} else {
															v259 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
															v262 = v257
															m.G0 = v11 + int32(48)
															return v262
														}
													} else {
														v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
														if v224 == int32(0) {
															v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
															v257 = F_SendBuffered(m, l0)
															mBase = m.M
															v258 = m.ExcPending
															if v258 != 0 {
																return int32(0)
															} else {
																v259 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
																v262 = v257
																m.G0 = v11 + int32(48)
																return v262
															}
														} else {
															v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
															if v227 == int32(1) {
																v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
																v257 = F_SendBuffered(m, l0)
																mBase = m.M
																v258 = m.ExcPending
																if v258 != 0 {
																	return int32(0)
																} else {
																	v259 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
																	v262 = v257
																	m.G0 = v11 + int32(48)
																	return v262
																}
															} else {
																v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
																v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
																v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
																m.T0[v224].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v231<<(uint(int32(4))%32)|v231)&int32(3855)+v237<<(uint(int32(8))%32)&int32(3840)|v237<<(uint(int32(12))%32)&int32(983040), int32(22), v144, v170, l0, v249)
																mBase = m.M
																v251 = m.ExcPending
																if v251 != 0 {
																	return int32(0)
																} else {
																	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
																	v257 = F_SendBuffered(m, l0)
																	mBase = m.M
																	v258 = m.ExcPending
																	if v258 != 0 {
																		return int32(0)
																	} else {
																		v259 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
																		v262 = v257
																		m.G0 = v11 + int32(48)
																		return v262
																	}
																}
															}
														}
													}
												}
											}
										} else {
											v206 = v199
											v207 = int32(272)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v207)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v206<<(uint(int32(1))%32)&int32(65536) | v206&int32(-65537)
											v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
											if v219 == int32(0) {
												v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
												v257 = F_SendBuffered(m, l0)
												mBase = m.M
												v258 = m.ExcPending
												if v258 != 0 {
													return int32(0)
												} else {
													v259 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
													v262 = v257
													m.G0 = v11 + int32(48)
													return v262
												}
											} else {
												if v170 == int32(0) {
													v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
													v257 = F_SendBuffered(m, l0)
													mBase = m.M
													v258 = m.ExcPending
													if v258 != 0 {
														return int32(0)
													} else {
														v259 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
														v262 = v257
														m.G0 = v11 + int32(48)
														return v262
													}
												} else {
													v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
													if v224 == int32(0) {
														v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
														v257 = F_SendBuffered(m, l0)
														mBase = m.M
														v258 = m.ExcPending
														if v258 != 0 {
															return int32(0)
														} else {
															v259 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
															v262 = v257
															m.G0 = v11 + int32(48)
															return v262
														}
													} else {
														v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
														if v227 == int32(1) {
															v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
															v257 = F_SendBuffered(m, l0)
															mBase = m.M
															v258 = m.ExcPending
															if v258 != 0 {
																return int32(0)
															} else {
																v259 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
																v262 = v257
																m.G0 = v11 + int32(48)
																return v262
															}
														} else {
															v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
															v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
															v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
															m.T0[v224].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v231<<(uint(int32(4))%32)|v231)&int32(3855)+v237<<(uint(int32(8))%32)&int32(3840)|v237<<(uint(int32(12))%32)&int32(983040), int32(22), v144, v170, l0, v249)
															mBase = m.M
															v251 = m.ExcPending
															if v251 != 0 {
																return int32(0)
															} else {
																v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
																v257 = F_SendBuffered(m, l0)
																mBase = m.M
																v258 = m.ExcPending
																if v258 != 0 {
																	return int32(0)
																} else {
																	v259 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
																	v262 = v257
																	m.G0 = v11 + int32(48)
																	return v262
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
							if v175&int32(768) != int32(256) {
								v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
								if v219 == int32(0) {
									v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
									v257 = F_SendBuffered(m, l0)
									mBase = m.M
									v258 = m.ExcPending
									if v258 != 0 {
										return int32(0)
									} else {
										v259 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
										v262 = v257
										m.G0 = v11 + int32(48)
										return v262
									}
								} else {
									if v170 == int32(0) {
										v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
										v257 = F_SendBuffered(m, l0)
										mBase = m.M
										v258 = m.ExcPending
										if v258 != 0 {
											return int32(0)
										} else {
											v259 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
											v262 = v257
											m.G0 = v11 + int32(48)
											return v262
										}
									} else {
										v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
										if v224 == int32(0) {
											v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
											v257 = F_SendBuffered(m, l0)
											mBase = m.M
											v258 = m.ExcPending
											if v258 != 0 {
												return int32(0)
											} else {
												v259 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
												v262 = v257
												m.G0 = v11 + int32(48)
												return v262
											}
										} else {
											v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
											if v227 == int32(1) {
												v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
												v257 = F_SendBuffered(m, l0)
												mBase = m.M
												v258 = m.ExcPending
												if v258 != 0 {
													return int32(0)
												} else {
													v259 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
													v262 = v257
													m.G0 = v11 + int32(48)
													return v262
												}
											} else {
												v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
												v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
												v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
												m.T0[v224].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v231<<(uint(int32(4))%32)|v231)&int32(3855)+v237<<(uint(int32(8))%32)&int32(3840)|v237<<(uint(int32(12))%32)&int32(983040), int32(22), v144, v170, l0, v249)
												mBase = m.M
												v251 = m.ExcPending
												if v251 != 0 {
													return int32(0)
												} else {
													v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
													v257 = F_SendBuffered(m, l0)
													mBase = m.M
													v258 = m.ExcPending
													if v258 != 0 {
														return int32(0)
													} else {
														v259 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
														v262 = v257
														m.G0 = v11 + int32(48)
														return v262
													}
												}
											}
										}
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(2)
								v197 = int32(15)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))) = uint8(v197)
								v199 = v175
								v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
								if v200 != 0 {
									m.T0[v200].(func(*base.Module, int32, int32, int32))(m, l0, int32(32), int32(1))
									mBase = m.M
									v204 = m.ExcPending
									if v204 != 0 {
										return int32(0)
									} else {
										v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
										v206 = v205
										v207 = int32(272)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v207)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v206<<(uint(int32(1))%32)&int32(65536) | v206&int32(-65537)
										v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
										if v219 == int32(0) {
											v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
											v257 = F_SendBuffered(m, l0)
											mBase = m.M
											v258 = m.ExcPending
											if v258 != 0 {
												return int32(0)
											} else {
												v259 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
												v262 = v257
												m.G0 = v11 + int32(48)
												return v262
											}
										} else {
											if v170 == int32(0) {
												v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
												v257 = F_SendBuffered(m, l0)
												mBase = m.M
												v258 = m.ExcPending
												if v258 != 0 {
													return int32(0)
												} else {
													v259 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
													v262 = v257
													m.G0 = v11 + int32(48)
													return v262
												}
											} else {
												v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
												if v224 == int32(0) {
													v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
													v257 = F_SendBuffered(m, l0)
													mBase = m.M
													v258 = m.ExcPending
													if v258 != 0 {
														return int32(0)
													} else {
														v259 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
														v262 = v257
														m.G0 = v11 + int32(48)
														return v262
													}
												} else {
													v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
													if v227 == int32(1) {
														v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
														v257 = F_SendBuffered(m, l0)
														mBase = m.M
														v258 = m.ExcPending
														if v258 != 0 {
															return int32(0)
														} else {
															v259 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
															v262 = v257
															m.G0 = v11 + int32(48)
															return v262
														}
													} else {
														v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
														v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
														v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
														m.T0[v224].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v231<<(uint(int32(4))%32)|v231)&int32(3855)+v237<<(uint(int32(8))%32)&int32(3840)|v237<<(uint(int32(12))%32)&int32(983040), int32(22), v144, v170, l0, v249)
														mBase = m.M
														v251 = m.ExcPending
														if v251 != 0 {
															return int32(0)
														} else {
															v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
															v257 = F_SendBuffered(m, l0)
															mBase = m.M
															v258 = m.ExcPending
															if v258 != 0 {
																return int32(0)
															} else {
																v259 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
																v262 = v257
																m.G0 = v11 + int32(48)
																return v262
															}
														}
													}
												}
											}
										}
									}
								} else {
									v206 = v199
									v207 = int32(272)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v207)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v206<<(uint(int32(1))%32)&int32(65536) | v206&int32(-65537)
									v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
									if v219 == int32(0) {
										v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
										v257 = F_SendBuffered(m, l0)
										mBase = m.M
										v258 = m.ExcPending
										if v258 != 0 {
											return int32(0)
										} else {
											v259 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
											v262 = v257
											m.G0 = v11 + int32(48)
											return v262
										}
									} else {
										if v170 == int32(0) {
											v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
											v257 = F_SendBuffered(m, l0)
											mBase = m.M
											v258 = m.ExcPending
											if v258 != 0 {
												return int32(0)
											} else {
												v259 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
												v262 = v257
												m.G0 = v11 + int32(48)
												return v262
											}
										} else {
											v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
											if v224 == int32(0) {
												v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
												v257 = F_SendBuffered(m, l0)
												mBase = m.M
												v258 = m.ExcPending
												if v258 != 0 {
													return int32(0)
												} else {
													v259 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
													v262 = v257
													m.G0 = v11 + int32(48)
													return v262
												}
											} else {
												v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
												if v227 == int32(1) {
													v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
													v257 = F_SendBuffered(m, l0)
													mBase = m.M
													v258 = m.ExcPending
													if v258 != 0 {
														return int32(0)
													} else {
														v259 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
														v262 = v257
														m.G0 = v11 + int32(48)
														return v262
													}
												} else {
													v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
													v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
													v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
													m.T0[v224].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v231<<(uint(int32(4))%32)|v231)&int32(3855)+v237<<(uint(int32(8))%32)&int32(3840)|v237<<(uint(int32(12))%32)&int32(983040), int32(22), v144, v170, l0, v249)
													mBase = m.M
													v251 = m.ExcPending
													if v251 != 0 {
														return int32(0)
													} else {
														v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v254 + v170
														v257 = F_SendBuffered(m, l0)
														mBase = m.M
														v258 = m.ExcPending
														if v258 != 0 {
															return int32(0)
														} else {
															v259 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v259)
															v262 = v257
															m.G0 = v11 + int32(48)
															return v262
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
func F_SetAlgoID(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v49 int32
	_ = v49
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	v5 = int32(0)
	v8, v8__h = 0x0, 0x0
	v9 = m.G0
	v11 = v9 - int32(80)
	m.G0 = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = int64(0)
	base.Simd_p_v128_store(m, v11, int32(24), v8, v8__h)
	base.Simd_p_v128_store(m, v11, int32(40), v8, v8__h)
	base.Simd_p_v128_store(m, v11, int32(56), v8, v8__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v5
	v28 = F_OidFromId(m, l0, l2, v11+int32(12))
	mBase = m.M
	if v28 != 0 {
		v31 = F_OidFromId(m, l0, l2, v11+int32(48))
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = v31
		switch l2 {
		case 0:
		case 1:
			if l0 <= int32(1280016918) {
				if l0 == int32(826901015) {
					v49 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
				} else {
					if l0 == int32(1246462487) {
						v49 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
					} else {
					}
				}
			} else {
				if l0 == int32(1280016919) {
					v49 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
				} else {
					if l0 == int32(1296794135) {
						v49 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
					} else {
						if l0 == int32(2140104148) {
							v49 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
						} else {
						}
					}
				}
			}
		default:
			if l0 != int32(2025223203) {
				v49 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
			} else {
				if l2 == int32(2) {
				} else {
					v49 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v49)
				}
			}
		}
		if l0 == int32(826901010) {
			v72 = v11 + int32(36)
			v73 = int32(1)
		} else {
			v61 = v11 + int32(16)
			v62 = int32(0)
			if l3 <= v62 {
				v72 = v61
				v73 = v62
			} else {
				v65 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = v65
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 73, 1))) = uint8(v65)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = l3 - int32(2)
				v72 = v61
				v73 = v62
			}
		}
		v77 = v73<<(uint(int32(2))%32) + int32(15942384)
		v79 = v73 ^ int32(3)
		v82 = F_SizeASN_Items(m, v77, v72, v79, v11+int32(8))
		mBase = m.M
		if l1 == int32(0) {
		} else {
			if v82 != 0 {
			} else {
				v85 = F_SetASN_Items(m, v77, v72, v79, l1)
				mBase = m.M
				if l3 <= int32(0) {
				} else {
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v88 - v89
				}
			}
		}
		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
		if v82 != 0 {
			v94 = int32(0)
		} else {
			v94 = v93
		}
		v98 = v94
	} else {
		v98 = v5
	}
	m.G0 = v11 + int32(80)
	return v98
}
func F_SetSet(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	v1 = l0
	v3 = int32(0)
	if l1 == v3 {
		v8 = int32(1)
		if base.Ui32(v1) < base.Ui32(int32(128)) {
			v60 = v8
		} else {
			v19 = v8
			v20 = v3
			if base.Ui32(int32(16777215)) < base.Ui32(v1) {
				v32 = int32(4)
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v1) {
					v32 = int32(3)
				} else {
					if base.Ui32(v1) < base.Ui32(int32(256)) {
						v31 = int32(1)
					} else {
						v31 = int32(2)
					}
					v32 = v31
				}
			}
			if l1 != 0 {
				v34 = v32 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v34)
				v38 = v19
				v39 = v32
				for {
					v42 = int32(255)
					v48 = int32(base.Ui32(v1) >> (uint(v39&v42<<(uint(int32(3))%32)-int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v20)), 0, 1))) = uint8(v48)
					v50 = int32(1)
					v51 = v38 + v50
					v53 = v39 - v50
					if v53&v42 != 0 {
						v38 = v51
						v39 = v53
						continue
					} else {
						break
					}
					break
				}
				v60 = v51
			} else {
				v60 = v32 + int32(1)
			}
		}
	} else {
		v11 = int32(49)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v11)
		v13 = int32(1)
		v15 = l1 + v13
		if base.Ui32(int32(127)) < base.Ui32(v1) {
			v19 = v13
			v20 = v15
			if base.Ui32(int32(16777215)) < base.Ui32(v1) {
				v32 = int32(4)
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v1) {
					v32 = int32(3)
				} else {
					if base.Ui32(v1) < base.Ui32(int32(256)) {
						v31 = int32(1)
					} else {
						v31 = int32(2)
					}
					v32 = v31
				}
			}
			if l1 != 0 {
				v34 = v32 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v34)
				v38 = v19
				v39 = v32
				for {
					v42 = int32(255)
					v48 = int32(base.Ui32(v1) >> (uint(v39&v42<<(uint(int32(3))%32)-int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v20)), 0, 1))) = uint8(v48)
					v50 = int32(1)
					v51 = v38 + v50
					v53 = v39 - v50
					if v53&v42 != 0 {
						v38 = v51
						v39 = v53
						continue
					} else {
						break
					}
					break
				}
				v60 = v51
			} else {
				v60 = v32 + int32(1)
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v1)
			v60 = v13
		}
	}
	return v60 + int32(1)
}
func F_SetSuitesHashSigAlgo(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v407 int32
	_ = v407
	v3 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v3)
	v14 = l0 + int32(304)
	v16 = l1
	v19 = l1
	v20 = v3
	v22 = v3
	v23 = l1
	goto L3
L1:
	;
	return v407
L2:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v396)
	v407 = v392
	goto L1
L3:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	switch v25 - int32(43) {
	case 0:
		goto L10
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		v365 = v25
		v367 = v19
		v368 = v20
		v370 = v22
		goto L6
	case 15:
		goto L8
	default:
		goto L9
	}
L4:
	;
	if v378 == v381 {
		v392 = v380
		v396 = v384
		goto L2
	} else {
		goto L125
	}
L5:
	;
	goto L4
L6:
	;
	v371 = int32(1)
	v375 = v16 + v371
	if v365&int32(255) != 0 {
		v16 = v375
		v19 = v367
		v20 = v368
		v22 = v370
		v23 = v23 + v371
		goto L3
	} else {
		goto L124
	}
L7:
	;
	v365 = v358
	v367 = v16 + int32(1)
	v368 = v360
	v370 = v362
	goto L6
L8:
	;
	v83 = v23 - v19
	if v20&int32(255) == int32(0) {
		goto L32
	} else {
		goto L33
	}
L9:
	;
	if v25 != 0 {
		v365 = v25
		v367 = v19
		v368 = v20
		v370 = v22
		goto L6
	} else {
		goto L30
	}
L10:
	;
	v29 = v23 - v19
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522964, 0, 4)))
	v34 = F_strlen(m, v33)
	mBase = m.M
	if v34 == v29 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	if v81 != 0 {
		v358 = int32(43)
		v360 = v81
		v362 = v22
		goto L7
	} else {
		goto L29
	}
L12:
	;
	v81 = v78 & int32(255)
	goto L11
L13:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	v78 = v77
	goto L12
L14:
	;
	v37 = F_memcmp(m, v33, v19, v29)
	mBase = m.M
	if v37 == int32(0) {
		v75 = int32(18522960)
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522972, 0, 4)))
	v43 = F_strlen(m, v42)
	mBase = m.M
	if v43 != v29 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L16
L18:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522980, 0, 4)))
	v52 = F_strlen(m, v51)
	mBase = m.M
	if v52 != v29 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v46 = F_memcmp(m, v42, v19, v29)
	mBase = m.M
	if v46 != 0 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v75 = int32(18522968)
	goto L13
L21:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522988, 0, 4)))
	v61 = F_strlen(m, v60)
	mBase = m.M
	if v61 != v29 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v55 = F_memcmp(m, v51, v19, v29)
	mBase = m.M
	if v55 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v75 = int32(18522976)
	goto L13
L24:
	;
	v68 = int32(0)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522996, 0, 4)))
	v71 = F_strlen(m, v70)
	mBase = m.M
	if v71 != v29 {
		v78 = v68
		goto L12
	} else {
		goto L27
	}
L25:
	;
	v64 = F_memcmp(m, v60, v19, v29)
	mBase = m.M
	if v64 != 0 {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v75 = int32(18522984)
	goto L13
L27:
	;
	v73 = F_memcmp(m, v70, v19, v29)
	mBase = m.M
	if v73 != 0 {
		v78 = v68
		goto L12
	} else {
		goto L28
	}
L28:
	;
	v75 = int32(18522992)
	goto L13
L29:
	;
	v392 = int32(0)
	v396 = v22
	goto L2
L30:
	;
	goto L8
L31:
	;
	v330 = v14 + v22&int32(65535)
	switch v326&int32(255) - int32(8) {
	case 0:
		goto L122
	case 1:
		goto L123
	default:
		goto L121
	}
L32:
	;
	v88 = int32(0)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522964, 0, 4)))
	v93 = F_strlen(m, v92)
	mBase = m.M
	if v93 == v83 {
		goto L38
	} else {
		goto L39
	}
L33:
	;
	goto L34
L34:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522916, 0, 4)))
	v147 = F_strlen(m, v146)
	mBase = m.M
	if v147 == v83 {
		goto L55
	} else {
		goto L56
	}
L35:
	;
	if v140&int32(253) != int32(9) {
		v378 = v16
		v380 = v88
		v381 = v19
		v382 = v140
		v384 = v22
		goto L5
	} else {
		goto L53
	}
L36:
	;
	v140 = v137 & int32(255)
	goto L35
L37:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
	v137 = v136
	goto L36
L38:
	;
	v96 = F_memcmp(m, v92, v19, v83)
	mBase = m.M
	if v96 == int32(0) {
		v134 = int32(18522960)
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522972, 0, 4)))
	v102 = F_strlen(m, v101)
	mBase = m.M
	if v102 != v83 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L40
L42:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522980, 0, 4)))
	v111 = F_strlen(m, v110)
	mBase = m.M
	if v111 != v83 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v105 = F_memcmp(m, v101, v19, v83)
	mBase = m.M
	if v105 != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v134 = int32(18522968)
	goto L37
L45:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522988, 0, 4)))
	v120 = F_strlen(m, v119)
	mBase = m.M
	if v120 != v83 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v114 = F_memcmp(m, v110, v19, v83)
	mBase = m.M
	if v114 != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v134 = int32(18522976)
	goto L37
L48:
	;
	v127 = int32(0)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522996, 0, 4)))
	v130 = F_strlen(m, v129)
	mBase = m.M
	if v130 != v83 {
		v137 = v127
		goto L36
	} else {
		goto L51
	}
L49:
	;
	v123 = F_memcmp(m, v119, v19, v83)
	mBase = m.M
	if v123 != 0 {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v134 = int32(18522984)
	goto L37
L51:
	;
	v132 = F_memcmp(m, v129, v19, v83)
	mBase = m.M
	if v132 != 0 {
		v137 = v127
		goto L36
	} else {
		goto L52
	}
L52:
	;
	v134 = int32(18522992)
	goto L37
L53:
	;
	v325 = v88
	v326 = v140
	goto L31
L54:
	;
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))))
	if v322 != 0 {
		v325 = v322
		v326 = v20
		goto L31
	} else {
		goto L119
	}
L55:
	;
	v150 = int32(0)
	if v83 == v150 {
		v174 = v150
		goto L59
	} else {
		goto L60
	}
L56:
	;
	goto L57
L57:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522924, 0, 4)))
	v182 = F_strlen(m, v181)
	mBase = m.M
	if v182 != v83 {
		goto L68
	} else {
		goto L69
	}
L58:
	;
	if v174 == int32(0) {
		v320 = int32(18522912)
		goto L54
	} else {
		goto L67
	}
L59:
	;
	goto L58
L60:
	;
	v155 = v146
	v156 = v19
	v157 = v83
	goto L61
L61:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	if v161 == v162 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v174 = v161 - v162
	goto L59
L63:
	;
	v164 = int32(1)
	v169 = v157 - v164
	if v169 != 0 {
		v155 = v155 + v164
		v156 = v156 + v164
		v157 = v169
		goto L61
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	goto L62
L66:
	;
	v174 = v150
	goto L59
L67:
	;
	goto L57
L68:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522932, 0, 4)))
	v217 = F_strlen(m, v216)
	mBase = m.M
	if v217 != v83 {
		goto L80
	} else {
		goto L81
	}
L69:
	;
	v185 = int32(0)
	if v83 == v185 {
		v209 = v185
		goto L71
	} else {
		goto L72
	}
L70:
	;
	if v209 != 0 {
		goto L68
	} else {
		goto L79
	}
L71:
	;
	goto L70
L72:
	;
	v190 = v181
	v191 = v19
	v192 = v83
	goto L73
L73:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	if v196 == v197 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v209 = v196 - v197
	goto L71
L75:
	;
	v199 = int32(1)
	v204 = v192 - v199
	if v204 != 0 {
		v190 = v190 + v199
		v191 = v191 + v199
		v192 = v204
		goto L73
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	goto L74
L78:
	;
	v209 = v185
	goto L71
L79:
	;
	v320 = int32(18522920)
	goto L54
L80:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522940, 0, 4)))
	v252 = F_strlen(m, v251)
	mBase = m.M
	if v252 != v83 {
		goto L92
	} else {
		goto L93
	}
L81:
	;
	v220 = int32(0)
	if v83 == v220 {
		v244 = v220
		goto L83
	} else {
		goto L84
	}
L82:
	;
	if v244 != 0 {
		goto L80
	} else {
		goto L91
	}
L83:
	;
	goto L82
L84:
	;
	v225 = v216
	v226 = v19
	v227 = v83
	goto L85
L85:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))))
	if v231 == v232 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v244 = v231 - v232
	goto L83
L87:
	;
	v234 = int32(1)
	v239 = v227 - v234
	if v239 != 0 {
		v225 = v225 + v234
		v226 = v226 + v234
		v227 = v239
		goto L85
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	goto L86
L90:
	;
	v244 = v220
	goto L83
L91:
	;
	v320 = int32(18522928)
	goto L54
L92:
	;
	v285 = int32(0)
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522948, 0, 4)))
	v288 = F_strlen(m, v287)
	mBase = m.M
	if v288 != v83 {
		goto L104
	} else {
		goto L105
	}
L93:
	;
	v255 = int32(0)
	if v83 == v255 {
		v279 = v255
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v279 != 0 {
		goto L92
	} else {
		goto L103
	}
L95:
	;
	goto L94
L96:
	;
	v260 = v251
	v261 = v19
	v262 = v83
	goto L97
L97:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 1))))
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))))
	if v266 == v267 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	v279 = v266 - v267
	goto L95
L99:
	;
	v269 = int32(1)
	v274 = v262 - v269
	if v274 != 0 {
		v260 = v260 + v269
		v261 = v261 + v269
		v262 = v274
		goto L97
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	goto L98
L102:
	;
	v279 = v255
	goto L95
L103:
	;
	v320 = int32(18522936)
	goto L54
L104:
	;
	v378 = v16
	v380 = v285
	v381 = v19
	v382 = int32(1)
	v384 = v22
	goto L5
L105:
	;
	goto L106
L106:
	;
	v291 = int32(0)
	if v83 == v291 {
		v315 = v291
		goto L108
	} else {
		goto L109
	}
L107:
	;
	if v315 != 0 {
		goto L116
	} else {
		goto L117
	}
L108:
	;
	goto L107
L109:
	;
	v296 = v287
	v297 = v19
	v298 = v83
	goto L110
L110:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))))
	if v302 == v303 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	v315 = v302 - v303
	goto L108
L112:
	;
	v305 = int32(1)
	v310 = v298 - v305
	if v310 != 0 {
		v296 = v296 + v305
		v297 = v297 + v305
		v298 = v310
		goto L110
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	goto L111
L115:
	;
	v315 = v291
	goto L108
L116:
	;
	v378 = v16
	v380 = v285
	v381 = v19
	v382 = int32(1)
	v384 = v22
	goto L5
L117:
	;
	goto L118
L118:
	;
	v320 = int32(18522944)
	goto L54
L119:
	;
	v378 = v16
	v380 = int32(0)
	v381 = v19
	v382 = int32(1)
	v384 = v22
	goto L5
L120:
	;
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v358 = v356
	v360 = int32(0)
	v362 = v353 + int32(2)
	goto L7
L121:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 1, 1))) = uint8(v326)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 1))) = uint8(v325)
	v353 = v22
	goto L120
L122:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 1, 1))) = uint8(v325)
	v338 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 1))) = uint8(v338)
	v341 = v22 + int32(2)
	v344 = v14 + v341&int32(65535)
	v346 = v325 + int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 1, 1))) = uint8(v346)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))) = uint8(v338)
	v353 = v341
	goto L120
L123:
	;
	v335 = int32(1800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 2))) = uint16(v335)
	v353 = v22
	goto L120
L124:
	;
	v378 = v375
	v380 = v371
	v381 = v367
	v382 = v368
	v384 = v370
	goto L5
L125:
	;
	if v382&int32(255) != 0 {
		v407 = int32(0)
		goto L1
	} else {
		goto L126
	}
L126:
	;
	v392 = v380
	v396 = v384
	goto L2
}
func F___SIG_ERR(m *base.Module, l0 int32) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func F___stdio_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int64
	_ = v54
	var v57 int64
	_ = v57
	var v59 int64
	_ = v59
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v102 int64
	_ = v102
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v118 int64
	_ = v118
	var v122 int64
	_ = v122
	var v127 int64
	_ = v127
	var v133 int32
	_ = v133
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v16
	v20 = l2 - base.B2i32(v14 != int32(0))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v20 != 0 {
		v23 = m.G0
		v25 = v23 - int32(16)
		m.G0 = v25
		v31 = F___wasi_fd_read(m, v22, v11, int32(2), v25+int32(12))
		mBase = m.M
		if v31 != 0 {
			v32 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v31
			v35 = int32(-1)
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
			v35 = v34
		}
		m.G0 = v25 + int32(16)
		v147 = v35
	} else {
		v45 = m.G0
		v47 = v45 - int32(16)
		m.G0 = v47
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v50 != 0 {
			v52 = F___clock_gettime(m, int32(1), v47)
			mBase = m.M
			v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8)))
			v57 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))))
			if v52 != 0 {
				v59 = int64(0)
			} else {
				v59 = v54*int64(-1000000000) - v57
			}
			v62 = v59
		} else {
			v62 = int64(0)
		}
		v63 = m.G0
		v65 = v63 - int32(16)
		m.G0 = v65
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = v16
		v74 = F___wasi_fd_read(m, v22, v65+int32(8), int32(1), v65+int32(4))
		mBase = m.M
		if v74 != 0 {
			v75 = m.G1
			if v74 == int32(76) {
				v79 = int32(8)
			} else {
				v79 = v74
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v79
			v83 = int32(-1)
		} else {
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
			v83 = v82
		}
		m.G0 = v65 + int32(16)
		v87 = m.G1
		if v83 < int32(0) {
		} else {
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v91 == int32(0) {
			} else {
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(344))), 0, 4)))
				if v96 != 0 {
				} else {
					v97 = m.G1
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
					v100 = F___clock_gettime(m, int32(1), v47)
					mBase = m.M
					v101 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))))
					v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8)))
					v104 = F___pthread_mutex_lock(m, int32(18774108))
					mBase = m.M
					if base.Ui32(int32(4095)) < base.Ui32(v22) {
					} else {
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22<<(uint(int32(2))%32))), 18873792, 4)))
						if v109 < int32(0) {
						} else {
							v113 = v109 * int32(440)
							v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 18831936, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 18831936, 8))) = v114 + base.I64_extend_i32_u(v83)
							v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 18831952, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 18831952, 8))) = v118 + int64(1)
							v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 18831968, 8)))
							if v100 != 0 {
								v127 = int64(0)
							} else {
								v127 = v102*int64(1000000000) + v101
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 18831968, 8))) = v122 + (v127 + v62)
						}
					}
					v133 = F___pthread_mutex_unlock(m, int32(18774108))
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = v98
				}
			}
		}
		m.G0 = v47 + int32(16)
		v147 = v83
	}
	v148 = int32(0)
	if v147 <= v148 {
		v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v147 != 0 {
			v154 = int32(32)
		} else {
			v154 = int32(16)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v151 | v154
		v173 = v148
	} else {
		v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
		if base.Ui32(v147) <= base.Ui32(v157) {
			v173 = v147
		} else {
			v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v159
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v159 + (v147 - v157)
			v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			if v164 != 0 {
				v165 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v159 + v165
				v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+l2-v165)), 0, 1))) = uint8(v171)
			} else {
			}
			v173 = l2
		}
	}
	m.G0 = v11 + int32(16)
	return v173
}
func F___stdio_seek(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v5 = F___lseek(m, v4, l1, l2)
	mBase = m.M
	return v5
}
func F_sched_yield(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v2 = m.Wasi_snapshot_preview1.Sched_yield(m)
	mBase = m.M
	v4 = v2 & int32(65535)
	if v4 == int32(0) {
		return
	} else {
		v7 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v4
		return
	}
}
func F_setsockopt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int64
	_ = v64
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v77 int64
	_ = v77
	var v80 int64
	_ = v80
	var v85 int64
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int64
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v20 = base.B2i32(l1 == int32(41)) & base.B2i32(l2 == int32(26))
	if v20 != 0 {
		v21 = int32(2147483647)
	} else {
		v21 = l1
	}
	if v20 != 0 {
		v25 = int32(5)
	} else {
		v25 = l2
	}
	v28 = base.B2i32(v21 == int32(6)) & base.B2i32(v25 == int32(1))
	if v21 == int32(2147483647) {
		v35 = int32(-1)
		if v28 != 0 {
			v37 = int32(3)
		} else {
			v37 = v25
		}
		switch v37 - int32(1) {
		case 0, 1, 2, 3, 4, 5, 6, 7, 9, 11, 13:
			if base.Ui32(l4) <= base.Ui32(int32(3)) {
				v42 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(28)
				v119 = v35
			} else {
				v45 = int32(0)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v49 = m.Wasix_32v1.Sock_set_opt_flag(m, l0, v37, base.B2i32(v46 != v45))
				mBase = m.M
				v51 = v49 & int32(65535)
				if v51 == v45 {
					v119 = v45
				} else {
					v54 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v51
					v119 = int32(-1)
				}
			}
		default:
			v112 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = int32(50)
			v119 = v35
		case 12:
			if base.Ui32(l4) < base.Ui32(int32(8)) {
				v115 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4))) = int32(28)
				v119 = v35
			} else {
				v59 = int32(0)
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(base.B2i32(v59 < v60))
				v64 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v64 * int64(1000000000)
				v69 = F___wasi_sock_set_opt_time(m, l0, int32(13), v13)
				mBase = m.M
				if v69 == v59 {
					v119 = v59
				} else {
					v72 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v69
					v119 = int32(-1)
				}
			}
		case 14, 15, 22, 23:
			if base.Ui32(int32(4)) <= base.Ui32(l4) {
				v101 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))))
				v102 = m.Wasix_32v1.Sock_set_opt_size(m, l0, v37, v101)
				mBase = m.M
				v104 = v102 & int32(65535)
				if v104 != 0 {
					v109 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v104
					v119 = int32(-1)
				} else {
					v119 = int32(0)
				}
			} else {
				v106 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(28)
				v119 = v35
			}
		case 18, 19, 20, 21:
			if base.Ui32(int32(16)) <= base.Ui32(l4) {
				v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8)))
				v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v77*int64(1000) + v80*int64(1000000000)
				v85 = int64(0)
				v89 = base.B2i32(v85 < v80) | base.B2i32(v85 < v77)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v89)
				v91 = F___wasi_sock_set_opt_time(m, l0, v37, v13)
				mBase = m.M
				if v91 != 0 {
					v96 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = v91
					v119 = int32(-1)
				} else {
					v119 = int32(0)
				}
			} else {
				v93 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = int32(28)
				v119 = v35
			}
		}
	} else {
		if v28 != 0 {
			v35 = int32(-1)
			if v28 != 0 {
				v37 = int32(3)
			} else {
				v37 = v25
			}
			switch v37 - int32(1) {
			case 0, 1, 2, 3, 4, 5, 6, 7, 9, 11, 13:
				if base.Ui32(l4) <= base.Ui32(int32(3)) {
					v42 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(28)
					v119 = v35
				} else {
					v45 = int32(0)
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					v49 = m.Wasix_32v1.Sock_set_opt_flag(m, l0, v37, base.B2i32(v46 != v45))
					mBase = m.M
					v51 = v49 & int32(65535)
					if v51 == v45 {
						v119 = v45
					} else {
						v54 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v51
						v119 = int32(-1)
					}
				}
			default:
				v112 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = int32(50)
				v119 = v35
			case 12:
				if base.Ui32(l4) < base.Ui32(int32(8)) {
					v115 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4))) = int32(28)
					v119 = v35
				} else {
					v59 = int32(0)
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(base.B2i32(v59 < v60))
					v64 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v64 * int64(1000000000)
					v69 = F___wasi_sock_set_opt_time(m, l0, int32(13), v13)
					mBase = m.M
					if v69 == v59 {
						v119 = v59
					} else {
						v72 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v69
						v119 = int32(-1)
					}
				}
			case 14, 15, 22, 23:
				if base.Ui32(int32(4)) <= base.Ui32(l4) {
					v101 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))))
					v102 = m.Wasix_32v1.Sock_set_opt_size(m, l0, v37, v101)
					mBase = m.M
					v104 = v102 & int32(65535)
					if v104 != 0 {
						v109 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v104
						v119 = int32(-1)
					} else {
						v119 = int32(0)
					}
				} else {
					v106 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(28)
					v119 = v35
				}
			case 18, 19, 20, 21:
				if base.Ui32(int32(16)) <= base.Ui32(l4) {
					v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8)))
					v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v77*int64(1000) + v80*int64(1000000000)
					v85 = int64(0)
					v89 = base.B2i32(v85 < v80) | base.B2i32(v85 < v77)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v89)
					v91 = F___wasi_sock_set_opt_time(m, l0, v37, v13)
					mBase = m.M
					if v91 != 0 {
						v96 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = v91
						v119 = int32(-1)
					} else {
						v119 = int32(0)
					}
				} else {
					v93 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = int32(28)
					v119 = v35
				}
			}
		} else {
			v31 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(52)
			v119 = int32(-1)
		}
	}
	m.G0 = v13 + int32(16)
	return v119
}
func F_sort_get_next_record_2(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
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
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int64
	_ = v47
	var v48 int64
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v88 int64
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v102 int64
	_ = v102
	var v128 int64
	_ = v128
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v153 int64
	_ = v153
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v188 int64
	_ = v188
	var v190 int64
	_ = v190
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v225 int64
	_ = v225
	var v254 int64
	_ = v254
	var v275 int64
	_ = v275
	var v276 int64
	_ = v276
	var v280 int64
	_ = v280
	var v281 int64
	_ = v281
	var v282 int64
	_ = v282
	var v285 int64
	_ = v285
	var v290 int64
	_ = v290
	var v291 int64
	_ = v291
	var v292 int64
	_ = v292
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v431 int64
	_ = v431
	var v435 int32
	_ = v435
	var v436 int64
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int64
	_ = v440
	var v441 int64
	_ = v441
	var v444 int64
	_ = v444
	var v445 int64
	_ = v445
	var v446 int64
	_ = v446
	var v448 int64
	_ = v448
	var v455 int32
	_ = v455
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v469 int32
	_ = v469
	var v470 int64
	_ = v470
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v481 int32
	_ = v481
	var v484 int64
	_ = v484
	var v485 int64
	_ = v485
	var v494 int32
	_ = v494
	var v516 int64
	_ = v516
	var v517 int64
	_ = v517
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v546 int64
	_ = v546
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v556 int32
	_ = v556
	var v558 int64
	_ = v558
	var v560 int32
	_ = v560
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v581 int32
	_ = v581
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v593 int64
	_ = v593
	var v596 int32
	_ = v596
	var v601 int32
	_ = v601
	var v603 int64
	_ = v603
	var v608 int32
	_ = v608
	var v614 int64
	_ = v614
	var v617 int32
	_ = v617
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v638 int32
	_ = v638
	var v645 int32
	_ = v645
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	var v671 int32
	_ = v671
	var v674 int64
	_ = v674
	var v676 int32
	_ = v676
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v697 int32
	_ = v697
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v709 int64
	_ = v709
	var v712 int32
	_ = v712
	var v717 int32
	_ = v717
	var v719 int64
	_ = v719
	var v724 int32
	_ = v724
	var v730 int64
	_ = v730
	var v733 int32
	_ = v733
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v754 int32
	_ = v754
	var v761 int32
	_ = v761
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v801 int64
	_ = v801
	var v805 int64
	_ = v805
	var v808 int64
	_ = v808
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v819 int64
	_ = v819
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v836 int64
	_ = v836
	var v837 int64
	_ = v837
	var v841 int32
	_ = v841
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v846 int64
	_ = v846
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v850 int64
	_ = v850
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v873 int64
	_ = v873
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v883 int32
	_ = v883
	var v884 int64
	_ = v884
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v895 int32
	_ = v895
	var v896 int64
	_ = v896
	var v898 int64
	_ = v898
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v930 int32
	_ = v930
	var v933 int32
	_ = v933
	var v936 int32
	_ = v936
	var v940 int64
	_ = v940
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v950 int64
	_ = v950
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v960 int64
	_ = v960
	var v961 int64
	_ = v961
	var v965 int32
	_ = v965
	var v967 int32
	_ = v967
	var v969 int32
	_ = v969
	var v970 int64
	_ = v970
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v986 int64
	_ = v986
	var v988 int64
	_ = v988
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v1022 int32
	_ = v1022
	var v1023 int64
	_ = v1023
	var v1025 int32
	_ = v1025
	var v1028 int64
	_ = v1028
	var v1032 int64
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1035 int64
	_ = v1035
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1043 int32
	_ = v1043
	var v1044 int32
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1046 int32
	_ = v1046
	var v1048 int32
	_ = v1048
	var v1051 int64
	_ = v1051
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1065 int32
	_ = v1065
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1074 int64
	_ = v1074
	var v1077 int32
	_ = v1077
	var v1087 int32
	_ = v1087
	var v1090 int32
	_ = v1090
	var v1097 int64
	_ = v1097
	var v1104 int64
	_ = v1104
	var v1106 int64
	_ = v1106
	var v1111 int32
	_ = v1111
	var v1112 int64
	_ = v1112
	var v1115 int32
	_ = v1115
	var v1118 int32
	_ = v1118
	var v1125 int32
	_ = v1125
	var v1133 int64
	_ = v1133
	var v1140 int32
	_ = v1140
	var v1144 int32
	_ = v1144
	var v1148 int32
	_ = v1148
	var v1150 int32
	_ = v1150
	var v1156 int32
	_ = v1156
	var v1159 int64
	_ = v1159
	var v1162 int32
	_ = v1162
	var v1164 int32
	_ = v1164
	var v1165 int64
	_ = v1165
	var v1167 int32
	_ = v1167
	var v1169 int32
	_ = v1169
	var v1176 int32
	_ = v1176
	var v1183 int32
	_ = v1183
	var v1186 int32
	_ = v1186
	var v1187 int32
	_ = v1187
	var v1191 int64
	_ = v1191
	var v1193 int32
	_ = v1193
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1203 int32
	_ = v1203
	var v1206 int32
	_ = v1206
	var v1207 int32
	_ = v1207
	var v1210 int32
	_ = v1210
	var v1214 int64
	_ = v1214
	var v1218 int32
	_ = v1218
	var v1221 int32
	_ = v1221
	var v1227 int32
	_ = v1227
	var v1228 int32
	_ = v1228
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1238 int32
	_ = v1238
	var v1241 int64
	_ = v1241
	var v1246 int32
	_ = v1246
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1250 int32
	_ = v1250
	var v1252 int32
	_ = v1252
	var v1261 int32
	_ = v1261
	var v1268 int32
	_ = v1268
	var v1276 int32
	_ = v1276
	var v1284 int32
	_ = v1284
	var v1293 int32
	_ = v1293
	var v1300 int64
	_ = v1300
	var v1301 int64
	_ = v1301
	var v1302 int64
	_ = v1302
	var v1307 int32
	_ = v1307
	var v1308 int64
	_ = v1308
	var v1311 int32
	_ = v1311
	var v1312 int32
	_ = v1312
	var v1314 int32
	_ = v1314
	var v1317 int32
	_ = v1317
	var v1319 int32
	_ = v1319
	var v1326 int32
	_ = v1326
	var v1327 int64
	_ = v1327
	var v1330 int64
	_ = v1330
	var v1332 int64
	_ = v1332
	var v1335 int64
	_ = v1335
	var v1339 int32
	_ = v1339
	var v1341 int32
	_ = v1341
	var v1347 int32
	_ = v1347
	var v1350 int32
	_ = v1350
	var v1357 int32
	_ = v1357
	var v1359 int32
	_ = v1359
	var v1366 int32
	_ = v1366
	var v1370 int32
	_ = v1370
	var v1377 int32
	_ = v1377
	var v1380 int64
	_ = v1380
	var v1384 int64
	_ = v1384
	var v1385 int64
	_ = v1385
	var v1388 int64
	_ = v1388
	var v1393 int64
	_ = v1393
	var v1397 int64
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1403 int32
	_ = v1403
	var v1406 int64
	_ = v1406
	var v1412 int32
	_ = v1412
	var v1415 int32
	_ = v1415
	var v1420 int32
	_ = v1420
	var v1424 int64
	_ = v1424
	var v1427 int32
	_ = v1427
	var v1430 int32
	_ = v1430
	var v1432 int32
	_ = v1432
	var v1433 int32
	_ = v1433
	var v1434 int32
	_ = v1434
	var v1437 int64
	_ = v1437
	var v1438 int64
	_ = v1438
	var v1439 int64
	_ = v1439
	var v1441 int32
	_ = v1441
	var v1443 int32
	_ = v1443
	var v1444 int32
	_ = v1444
	var v1452 int32
	_ = v1452
	var v1460 int32
	_ = v1460
	var v1461 int32
	_ = v1461
	var v1462 int32
	_ = v1462
	var v1463 int32
	_ = v1463
	var v1464 int32
	_ = v1464
	var v1468 int64
	_ = v1468
	var v1470 int32
	_ = v1470
	var v1472 int32
	_ = v1472
	var v1478 int32
	_ = v1478
	var v1479 int64
	_ = v1479
	var v1480 int64
	_ = v1480
	var v1484 int64
	_ = v1484
	var v1486 int32
	_ = v1486
	var v1488 int32
	_ = v1488
	var v1494 int32
	_ = v1494
	var v1497 int32
	_ = v1497
	var v1498 int32
	_ = v1498
	var v1500 int32
	_ = v1500
	var v1507 int64
	_ = v1507
	var v1509 int64
	_ = v1509
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1517 int32
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1519 int64
	_ = v1519
	var v1520 int32
	_ = v1520
	var v1521 int32
	_ = v1521
	var v1522 int32
	_ = v1522
	var v1523 int32
	_ = v1523
	var v1525 int32
	_ = v1525
	var v1527 int32
	_ = v1527
	var v1528 int32
	_ = v1528
	var v1529 int32
	_ = v1529
	var v1530 int32
	_ = v1530
	var v1531 int64
	_ = v1531
	var v1536 int64
	_ = v1536
	var v1538 int32
	_ = v1538
	var v1540 int32
	_ = v1540
	var v1546 int32
	_ = v1546
	var v1547 int64
	_ = v1547
	var v1553 int64
	_ = v1553
	var v1555 int32
	_ = v1555
	var v1557 int32
	_ = v1557
	var v1558 int32
	_ = v1558
	var v1561 int32
	_ = v1561
	var v1562 int32
	_ = v1562
	var v1569 int32
	_ = v1569
	var v1571 int32
	_ = v1571
	var v1573 int32
	_ = v1573
	var v1574 int64
	_ = v1574
	var v1576 int32
	_ = v1576
	var v1578 int32
	_ = v1578
	var v1585 int32
	_ = v1585
	var v1588 int64
	_ = v1588
	var v1590 int32
	_ = v1590
	var v1594 int64
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1597 int32
	_ = v1597
	var v1603 int32
	_ = v1603
	var v1606 int32
	_ = v1606
	var v1607 int32
	_ = v1607
	var v1608 int32
	_ = v1608
	var v1609 int32
	_ = v1609
	var v1610 int32
	_ = v1610
	var v1611 int32
	_ = v1611
	var v1614 int32
	_ = v1614
	var v1618 int32
	_ = v1618
	var v1619 int32
	_ = v1619
	var v1620 int32
	_ = v1620
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1623 int32
	_ = v1623
	var v1626 int64
	_ = v1626
	var v1632 int32
	_ = v1632
	var v1637 int32
	_ = v1637
	var v1640 int32
	_ = v1640
	var v1643 int32
	_ = v1643
	var v1644 int32
	_ = v1644
	var v1645 int32
	_ = v1645
	var v1646 int32
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1650 int64
	_ = v1650
	var v1652 int32
	_ = v1652
	var v1654 int32
	_ = v1654
	var v1660 int32
	_ = v1660
	var v1662 int32
	_ = v1662
	var v1663 int32
	_ = v1663
	var v1666 int32
	_ = v1666
	var v1669 int32
	_ = v1669
	var v1670 int64
	_ = v1670
	var v1672 int32
	_ = v1672
	var v1674 int32
	_ = v1674
	var v1683 int32
	_ = v1683
	var v1694 int32
	_ = v1694
	var v1696 int32
	_ = v1696
	var v1698 int64
	_ = v1698
	var v1700 int64
	_ = v1700
	var v1729 int32
	_ = v1729
	var v1730 int32
	_ = v1730
	var v1731 int32
	_ = v1731
	var v1732 int32
	_ = v1732
	var v1736 int32
	_ = v1736
	var v1739 int32
	_ = v1739
	var v1740 int32
	_ = v1740
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1748 int32
	_ = v1748
	var v1749 int32
	_ = v1749
	var v1752 int32
	_ = v1752
	var v1753 int32
	_ = v1753
	var v1756 int32
	_ = v1756
	var v1757 int32
	_ = v1757
	var v1758 int32
	_ = v1758
	var v1759 int32
	_ = v1759
	var v1761 int64
	_ = v1761
	var v1765 int64
	_ = v1765
	var v1768 int32
	_ = v1768
	var v1770 int32
	_ = v1770
	var v1773 int64
	_ = v1773
	var v1777 int64
	_ = v1777
	var v1778 int64
	_ = v1778
	var v1779 int64
	_ = v1779
	var v1780 int64
	_ = v1780
	var v1783 int32
	_ = v1783
	var v1784 int32
	_ = v1784
	var v1785 int32
	_ = v1785
	var v1786 int32
	_ = v1786
	var v1790 int32
	_ = v1790
	var v1791 int32
	_ = v1791
	var v1792 int32
	_ = v1792
	var v1794 int32
	_ = v1794
	var v1797 int32
	_ = v1797
	var v1798 int32
	_ = v1798
	var v1801 int64
	_ = v1801
	var v1805 int64
	_ = v1805
	var v1806 int64
	_ = v1806
	var v1811 int32
	_ = v1811
	var v1835 int32
	_ = v1835
	var v1836 int32
	_ = v1836
	var v1837 int32
	_ = v1837
	var v1838 int32
	_ = v1838
	var v1840 int64
	_ = v1840
	var v1846 int32
	_ = v1846
	v2 = int32(0)
	v25 = m.G0
	v27 = v25 - int32(576)
	m.G0 = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 80, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 88, 4)))
	v33 = F__ma_killed_ptr(m, v32)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v27 + int32(576)
	return v1846
L2:
	;
	return int32(0)
L3:
	;
	if v33 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v1846 = int32(1)
	goto L1
L5:
	;
	goto L6
L6:
	;
	v38 = int32(1)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 101560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 101560, 4))) = v39 + v38
	if base.Ui32(int32(100000)) <= base.Ui32(v39) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 101560, 4))) = int32(0)
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 101568, 8)))
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 101576, 8)))
	F__ma_report_progress(m, v32, v47, v48)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L2
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 176, 4)))
	switch v51 {
	case 0:
		goto L12
	case 1:
		goto L13
	case 2:
		goto L14
	case 3:
		goto L15
	default:
		v1846 = v38
		goto L1
	}
L10:
	;
	goto L9
L11:
	;
	if v1811 < int32(120) {
		v1846 = v1811
		goto L1
	} else {
		goto L445
	}
L12:
	;
	goto L418
L13:
	;
	v1051 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 101568, 8))) = v1051
	v1054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 1))))
	if v1054 != 0 {
		goto L225
	} else {
		goto L226
	}
L14:
	;
	v808 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 101568, 8))) = v808
	v811 = l0 + int32(8)
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1140, 4)))
	v816 = F__ma_read_cache(m, v30, v811, v27+int32(464), v808, v814, int32(1))
	mBase = m.M
	v817 = m.ExcPending
	if v817 != 0 {
		goto L2
	} else {
		goto L170
	}
L15:
	;
	goto L18
L16:
	;
	v805 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 8))) = v805
	v1846 = int32(-1)
	goto L1
L17:
	;
	v801 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8))) = v801
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1192, 8))) = v801
	v1846 = int32(0)
	goto L1
L18:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1484, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1484, 4))) = int32(3)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 84, 4)))
	if v81 != v30 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 132, 4))) = v532
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 748, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 748, 4))) = v797 + v532
	goto L17
L20:
	;
	v516 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1464, 4))))
	v517 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 101568, 8))) = v516 * int64(base.Ui64(v517)>>(uint(int64(8))%64))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1484, 4))) = v78
	switch v494 - int32(176) {
	case 0, 16:
		goto L18
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		v1811 = v494
		goto L11
	default:
		goto L113
	}
L21:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 424, 4)))
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 136, 8)))
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 120, 8)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v92 = v86
	v93 = v87
	v102 = v88
	goto L24
L22:
	;
	goto L23
L23:
	;
	v431 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 64, 8))) = v431
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 144, 8))) = int64(0)
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v436 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 120, 8)))
	v438 = F__ma_scan_block_record(m, v30, v435, v436, int32(1))
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L2
	} else {
		goto L98
	}
L24:
	;
	if base.Ui64(base.I64_extend_i32_u(v92)) <= base.Ui64(v102) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v254 = v93
	goto L46
L27:
	;
	v128 = v102
	goto L28
L28:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 392, 4)))
	v144 = v141
	v150 = base.I32_wrap_i64(v128)
	v153 = v128
	goto L31
L29:
	;
	goto L26
L30:
	;
	v188 = v153 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 120, 8))) = v188
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 432, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 112, 8))) = v190 + v153
	v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(2))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 392, 4))) = v144 - int32(4)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 388, 4)))
	v200 = v199 + v166
	v201 = v195 + v200
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4)))
	if base.Ui32(v202) < base.Ui32(v201) {
		goto L37
	} else {
		goto L38
	}
L31:
	;
	v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 2))))
	if v166 != 0 {
		goto L30
	} else {
		goto L33
	}
L32:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 88, 4)))
	v178 = v27 + int32(464)
	v180 = F_longlong10_to_str(m, v93, v178, int32(-10))
	mBase = m.M
	goto L35
L33:
	;
	v168 = v144 - int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 392, 4))) = v168
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4)))
	if base.Ui32(v174) <= base.Ui32(v168) {
		v144 = v168
		v150 = v150 + int32(1)
		v153 = v153 + int64(1)
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 4))) = v178
	F__ma_check_print_info(m, v176, int32(8511362), v27+int32(96))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L2
	} else {
		goto L36
	}
L36:
	;
	goto L26
L37:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 88, 4)))
	v215 = v27 + int32(464)
	v217 = F_longlong10_to_str(m, v93, v215, int32(-10))
	mBase = m.M
	goto L42
L38:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 2128, 4)))
	if base.Ui32(v166) < base.Ui32(v205+int32(12)) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 852, 4)))
	if base.Ui32(v195) < base.Ui32(v209) {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v211 = F__ma_read_block_record2(m, v30, v89, v200, v201)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L2
	} else {
		goto L41
	}
L41:
	;
	v494 = v211
	goto L20
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 4))) = v215
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 112, 4))) = v150
	F__ma_check_print_info(m, v213, int32(8511228), v27+int32(112))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L2
	} else {
		goto L43
	}
L43:
	;
	v225 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 424, 4))))
	if base.Ui64(v188) < base.Ui64(v225) {
		v128 = v188
		goto L28
	} else {
		goto L44
	}
L44:
	;
	goto L29
L45:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1464, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 432, 8))) = v290 << (uint(int64(8)) % 64)
	v422 = v378 + v416 - int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 392, 4))) = v422
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v422 - v384<<(uint(int32(2))%32) + int32(4)
	v92 = v384
	v93 = v290
	v102 = int64(0)
	goto L24
L46:
	;
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 136, 8)))
	v276 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 136, 8))) = v275 + v276
	v280 = v254 + v276
	v281 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 2048, 4))))
	v282 = base.I64_rem_u_s(v280, v281)
	if v282 == int64(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v411 = m.G1
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411+int32(368))), 0, 4)))
	goto L97
L48:
	;
	v285 = int64(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 136, 8))) = v275 + v285
	v290 = v254 + v285
	goto L50
L49:
	;
	v290 = v280
	goto L50
L50:
	;
	v291 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 112, 8)))
	v292 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1464, 4))))
	if base.Ui64(v291) < base.Ui64(v292*(v290+int64(1))) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v494 = int32(137)
	goto L20
L52:
	;
	goto L53
L53:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1196, 4)))
	v299 = int32(0)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 388, 4)))
	v304 = F_pagecache_read(m, v298, v30+int32(768), v290, v299, v300, int32(3), v299, v299)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L2
	} else {
		goto L55
	}
L54:
	;
	goto L47
L55:
	;
	if v304 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v308 = m.G1
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+int32(368))), 0, 4)))
	goto L59
L57:
	;
	goto L58
L58:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 388, 4)))
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 7, 1))))
	v381 = v379 & int32(7)
	if v381 == int32(1) {
		goto L88
	} else {
		goto L89
	}
L59:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	if v312 != int32(176) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v315 = m.G1
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315+int32(368))), 0, 4)))
	goto L63
L61:
	;
	goto L62
L62:
	;
	v322 = int32(0)
	v324 = F__ma_bitmap_get_page_bits(m, v30, v83+int32(1824), v290)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L2
	} else {
		goto L65
	}
L63:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
	if v319 != int32(192) {
		goto L54
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	v327 = int32(7)
	switch int32(-1) {
	case 0:
		goto L70
	case 1:
		goto L69
	case 2:
		v360 = v327
		goto L67
	default:
		goto L68
	}
L66:
	;
	if v364 == int32(0) {
		v254 = v290
		goto L46
	} else {
		goto L85
	}
L67:
	;
	v364 = base.B2i32(v324 != v360)
	goto L66
L68:
	;
	v360 = int32(0)
	goto L67
L69:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 2000, 4)))
	if base.Ui32(v347) <= base.Ui32(v322) {
		goto L68
	} else {
		goto L80
	}
L70:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 2012, 4)))
	if base.Ui32(v322) < base.Ui32(v331) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v364 = base.B2i32(v324 != int32(4))
	goto L66
L72:
	;
	goto L73
L73:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 2008, 4)))
	if base.Ui32(v322) < base.Ui32(v335) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v364 = base.B2i32(v324 != int32(3))
	goto L66
L75:
	;
	goto L76
L76:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 2004, 4)))
	if base.Ui32(v322) < base.Ui32(v339) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v364 = base.B2i32(v324 != int32(2))
	goto L66
L78:
	;
	goto L79
L79:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 2000, 4)))
	v364 = base.B2i32(v324 != base.B2i32(base.Ui32(v322) < base.Ui32(v343)))
	goto L66
L80:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 2024, 4)))
	if base.Ui32(v322) < base.Ui32(v349) {
		v360 = v327
		goto L67
	} else {
		goto L81
	}
L81:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 2020, 4)))
	if base.Ui32(v322) < base.Ui32(v353) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v355 = int32(6)
	goto L84
L83:
	;
	v355 = int32(5)
	goto L84
L84:
	;
	v364 = base.B2i32(v324 != v355)
	goto L66
L85:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 88, 4)))
	v369 = v27 + int32(464)
	v371 = F_longlong10_to_str(m, v290, v369, int32(-10))
	mBase = m.M
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 48, 4))) = v369
	F__ma_check_print_info(m, v367, int32(8507496), v27+int32(48))
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L2
	} else {
		goto L87
	}
L87:
	;
	v254 = v290
	goto L46
L88:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 424, 4))) = v384
	if v384 != 0 {
		goto L45
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	if base.Ui32(v381) < base.Ui32(int32(4)) {
		v254 = v290
		goto L46
	} else {
		goto L94
	}
L91:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 88, 4)))
	v388 = v27 + int32(464)
	v390 = F_longlong10_to_str(m, v290, v388, int32(-10))
	mBase = m.M
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 4))) = v388
	F__ma_check_print_info(m, v386, int32(8511298), v27-int32(-64))
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L2
	} else {
		goto L93
	}
L93:
	;
	v254 = v290
	goto L46
L94:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 88, 4)))
	v401 = v27 + int32(464)
	v403 = F_longlong10_to_str(m, v290, v401, int32(-10))
	mBase = m.M
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4))) = v401
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v381
	F__ma_check_print_info(m, v399, int32(8511325), v27+int32(80))
	mBase = m.M
	v410 = m.ExcPending
	if v410 != 0 {
		goto L2
	} else {
		goto L96
	}
L96:
	;
	v254 = v290
	goto L46
L97:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4)))
	v494 = v415
	goto L20
L98:
	;
	v440 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 144, 8)))
	v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2824, 8)))
	if base.Ui64(v441) < base.Ui64(v440) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2824, 8))) = v440
	v444 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 144, 8)))
	v445 = v444
	goto L101
L100:
	;
	v445 = v440
	goto L101
L101:
	;
	v446 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2816, 8)))
	if base.Ui64(v445) <= base.Ui64(v446) {
		v494 = v438
		goto L20
	} else {
		goto L102
	}
L102:
	;
	v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2832, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2832, 8))) = v448 + int64(1)
	if v448 != int64(0) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v484 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1464, 4))))
	v485 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 101568, 8))) = v484 * int64(base.Ui64(v485)>>(uint(int64(8))%64))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1484, 4))) = v78
	v1811 = int32(187)
	goto L11
L104:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545152, 0, 4)))
	goto L105
L105:
	;
	v461 = v27 + int32(464)
	v463 = F_longlong10_to_str(m, v445, v461, int32(-10))
	mBase = m.M
	goto L106
L106:
	;
	if int32(base.Ui32(v455^int32(-1))>>(uint(int32(31))%32)) == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v461
	F__ma_check_print_warning(m, v32, int32(8672789), v27)
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L2
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	v470 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2816, 8)))
	v472 = v27 + int32(544)
	v474 = F_longlong10_to_str(m, v470, v472, int32(-10))
	mBase = m.M
	goto L111
L110:
	;
	goto L103
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4))) = v472
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4))) = v461
	F__ma_check_print_error(m, v32, int32(8507924), v27+int32(16))
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L2
	} else {
		goto L112
	}
L112:
	;
	goto L103
L113:
	;
	switch v494 - int32(127) {
	case 0:
		goto L18
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		v1811 = v494
		goto L11
	case 10:
		goto L16
	default:
		goto L114
	}
L114:
	;
	if v494 != 0 {
		v1811 = v494
		goto L11
	} else {
		goto L115
	}
L115:
	;
	v527 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1230, 1))))
	if v527 == int32(0) {
		goto L17
	} else {
		goto L116
	}
L116:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1296, 4)))
	v532 = m.T0[v531].(func(*base.Module, int32, int32) int32)(m, v30, v530)
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L2
	} else {
		goto L117
	}
L117:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1288, 4)))
	if v534 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	goto L19
L119:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 132, 4)))
	if v537 == v532&int32(255) {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	v541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2811, 1))))
	if v541&int32(16) == int32(0) {
		goto L18
	} else {
		goto L121
	}
L121:
	;
	v546 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 112, 8)))
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547+int32(1480))), 0, 4)))
	if v550 != int32(3) {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4))) = v27 + int32(432)
	F__ma_check_print_info(m, v32, int32(8507187), v27+int32(32))
	mBase = m.M
	v795 = m.ExcPending
	if v795 != 0 {
		goto L2
	} else {
		goto L169
	}
L123:
	;
	v556 = F_longlong10_to_str(m, v546, v27+int32(432), int32(-10))
	mBase = m.M
	goto L126
L124:
	;
	goto L125
L125:
	;
	v558 = int64(base.Ui64(v546) >> (uint(int64(8)) % 64))
	v560 = v27 + int32(432)
	v566 = m.G0
	v568 = v566 - int32(80)
	if int64(0) <= v558 {
		goto L130
	} else {
		goto L131
	}
L126:
	;
	goto L122
L127:
	;
	v671 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 1))) = uint8(v671)
	v674 = v546 & int64(255)
	v676 = v666 + int32(1)
	v682 = m.G0
	v684 = v682 - int32(80)
	if int64(0) <= v674 {
		goto L151
	} else {
		goto L152
	}
L128:
	;
	goto L127
L129:
	;
	v587 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 64, 1))) = uint8(v587)
	v590 = v568 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v558) {
		goto L135
	} else {
		goto L136
	}
L130:
	;
	if v558 != int64(0) {
		goto L129
	} else {
		goto L133
	}
L131:
	;
	goto L130
L133:
	;
	v581 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 0, 2))) = uint16(v581)
	v666 = v27 + int32(433)
	goto L128
L134:
	;
	v653 = v560 - int32(1)
	v654 = v645
	goto L145
L135:
	;
	v593 = v558
	v596 = v590
	goto L138
L136:
	;
	v614 = v558
	v617 = v590
	goto L137
L137:
	;
	v624 = base.I32_wrap_i64(v614)
	v625 = v617
	goto L142
L138:
	;
	v601 = v596 - int32(1)
	v603 = base.I64_div_u_s(v593, int64(10))
	v608 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v593+v603*int64(4294967286)))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 1))) = uint8(v608)
	if base.Ui64(int64(21474836479)) < base.Ui64(v593) {
		v593 = v603
		v596 = v601
		goto L138
	} else {
		goto L140
	}
L139:
	;
	if base.Ui64(v593) < base.Ui64(int64(10)) {
		v645 = v601
		goto L134
	} else {
		goto L141
	}
L140:
	;
	goto L139
L141:
	;
	v614 = v603
	v617 = v601
	goto L137
L142:
	;
	v630 = v625 - int32(1)
	v632 = base.I32_div_u_s(v624, int32(10))
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v632*int32(246)+v624)&int32(255))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 1))) = uint8(v638)
	if base.Ui32(int32(9)) < base.Ui32(v624) {
		v624 = v632
		v625 = v630
		goto L142
	} else {
		goto L144
	}
L143:
	;
	v645 = v630
	goto L134
L144:
	;
	goto L143
L145:
	;
	v658 = int32(1)
	v659 = v653 + v658
	v660 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 1))) = uint8(v660)
	if v660 != 0 {
		v653 = v659
		v654 = v654 + v658
		goto L145
	} else {
		goto L147
	}
L146:
	;
	v666 = v659
	goto L128
L147:
	;
	goto L146
L148:
	;
	goto L122
L149:
	;
	goto L148
L150:
	;
	v703 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 64, 1))) = uint8(v703)
	v706 = v684 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v674) {
		goto L156
	} else {
		goto L157
	}
L151:
	;
	if v674 != int64(0) {
		goto L150
	} else {
		goto L154
	}
L152:
	;
	goto L151
L154:
	;
	v697 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 2))) = uint16(v697)
	goto L149
L155:
	;
	v769 = v676 - int32(1)
	v770 = v761
	goto L166
L156:
	;
	v709 = v674
	v712 = v706
	goto L159
L157:
	;
	v730 = v674
	v733 = v706
	goto L158
L158:
	;
	v740 = base.I32_wrap_i64(v730)
	v741 = v733
	goto L163
L159:
	;
	v717 = v712 - int32(1)
	v719 = base.I64_div_u_s(v709, int64(10))
	v724 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v709+v719*int64(4294967286)))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 0, 1))) = uint8(v724)
	if base.Ui64(int64(21474836479)) < base.Ui64(v709) {
		v709 = v719
		v712 = v717
		goto L159
	} else {
		goto L161
	}
L160:
	;
	if base.Ui64(v709) < base.Ui64(int64(10)) {
		v761 = v717
		goto L155
	} else {
		goto L162
	}
L161:
	;
	goto L160
L162:
	;
	v730 = v719
	v733 = v717
	goto L158
L163:
	;
	v746 = v741 - int32(1)
	v748 = base.I32_div_u_s(v740, int32(10))
	v754 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v748*int32(246)+v740)&int32(255))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))) = uint8(v754)
	if base.Ui32(int32(9)) < base.Ui32(v740) {
		v740 = v748
		v741 = v746
		goto L163
	} else {
		goto L165
	}
L164:
	;
	v761 = v746
	goto L155
L165:
	;
	goto L164
L166:
	;
	v774 = int32(1)
	v775 = v769 + v774
	v776 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 0, 1))) = uint8(v776)
	if v776 != 0 {
		v769 = v775
		v770 = v770 + v774
		goto L166
	} else {
		goto L168
	}
L167:
	;
	goto L149
L168:
	;
	goto L167
L169:
	;
	goto L18
L170:
	;
	if v816 != 0 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v1846 = int32(-1)
	goto L1
L172:
	;
	goto L173
L173:
	;
	v819 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8))) = v819
	v821 = int32(-1)
	v823 = l0 + int32(516)
	v827 = l0 + int32(560)
	v829 = l0 + int32(1232)
	v831 = F__ma_pack_get_block_info(m, v30, v823, v27+int32(464), v827, v829, v821, v819)
	mBase = m.M
	v832 = m.ExcPending
	if v832 != 0 {
		goto L2
	} else {
		goto L174
	}
L174:
	;
	if v831 != 0 {
		v1846 = v821
		goto L1
	} else {
		goto L175
	}
L175:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 484, 4)))
	if v833 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v836 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v837 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8)))
	if v836 == v837+int64(7) {
		v1846 = v821
		goto L1
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1360, 4)))
	if base.Ui32(v833) < base.Ui32(v841) {
		goto L182
	} else {
		goto L183
	}
L179:
	;
	goto L178
L180:
	;
	v1022 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 1))))
	if v1022 != 0 {
		goto L220
	} else {
		goto L221
	}
L181:
	;
	v896 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8)))
	v898 = v896 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8))) = v898
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1140, 4)))
	v904 = F__ma_read_cache(m, v30, v811, v27+int32(464), v898, v902, int32(1))
	mBase = m.M
	v905 = m.ExcPending
	if v905 != 0 {
		goto L2
	} else {
		goto L197
	}
L182:
	;
	v884 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8)))
	v886 = v27 + int32(432)
	v888 = F_longlong10_to_str(m, v884, v886, int32(-10))
	mBase = m.M
	goto L195
L183:
	;
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1364, 4)))
	if base.Ui32(v843) < base.Ui32(v833) {
		goto L182
	} else {
		goto L184
	}
L184:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 4)))
	v846 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 504, 8)))
	v848 = F__ma_read_cache(m, v30, v811, v845, v846, v833, int32(1))
	mBase = m.M
	v849 = m.ExcPending
	if v849 != 0 {
		goto L2
	} else {
		goto L185
	}
L185:
	;
	if v848 != 0 {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v850 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8)))
	v852 = v27 + int32(432)
	v854 = F_longlong10_to_str(m, v850, v852, int32(-10))
	mBase = m.M
	goto L189
L187:
	;
	goto L188
L188:
	;
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 484, 4)))
	v864 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861+v862)), 0, 1))) = uint8(v864)
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 484, 4)))
	v869 = F__ma_pack_rec_unpack(m, v30, v823, v866, v867, v868)
	mBase = m.M
	v870 = m.ExcPending
	if v870 != 0 {
		goto L2
	} else {
		goto L191
	}
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 416, 4))) = v852
	F__ma_check_print_info(m, v32, int32(8509784), v27+int32(416))
	mBase = m.M
	v860 = m.ExcPending
	if v860 != 0 {
		goto L2
	} else {
		goto L190
	}
L190:
	;
	goto L181
L191:
	;
	if v869 == int32(0) {
		goto L180
	} else {
		goto L192
	}
L192:
	;
	v873 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8)))
	v875 = v27 + int32(432)
	v877 = F_longlong10_to_str(m, v873, v875, int32(-10))
	mBase = m.M
	goto L193
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 400, 4))) = v875
	F__ma_check_print_info(m, v32, int32(8507555), v27+int32(400))
	mBase = m.M
	v883 = m.ExcPending
	if v883 != 0 {
		goto L2
	} else {
		goto L194
	}
L194:
	;
	goto L181
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 388, 4))) = v886
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 384, 4))) = v833
	F__ma_check_print_info(m, v32, int32(8506992), v27+int32(384))
	mBase = m.M
	v895 = m.ExcPending
	if v895 != 0 {
		goto L2
	} else {
		goto L196
	}
L196:
	;
	goto L181
L197:
	;
	if v904 != 0 {
		v1846 = v821
		goto L1
	} else {
		goto L198
	}
L198:
	;
	goto L199
L199:
	;
	v930 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 1))))
	if v930 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L200:
	;
	v1846 = v821
	goto L1
L201:
	;
	v933 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100864, 1))) = uint8(v933)
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100812, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100812, 4))) = v936 + v933
	v940 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2808, 8))) = v940 | int64(1048576)
	v944 = m.G1
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944+int32(368))), 0, 4)))
	goto L204
L202:
	;
	goto L203
L203:
	;
	v950 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8))) = v950
	v955 = F__ma_pack_get_block_info(m, v30, v823, v27+int32(464), v827, v829, int32(-1), v950)
	mBase = m.M
	v956 = m.ExcPending
	if v956 != 0 {
		goto L2
	} else {
		goto L205
	}
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 0, 4))) = int32(127)
	v1846 = v933
	goto L1
L205:
	;
	if v955 != 0 {
		v1846 = v821
		goto L1
	} else {
		goto L206
	}
L206:
	;
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 484, 4)))
	if v957 == int32(0) {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v960 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v961 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8)))
	if v960 == v961+int64(7) {
		v1846 = v821
		goto L1
	} else {
		goto L210
	}
L208:
	;
	goto L209
L209:
	;
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1360, 4)))
	if base.Ui32(v957) < base.Ui32(v965) {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	goto L209
L211:
	;
	v986 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8)))
	v988 = v986 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8))) = v988
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1140, 4)))
	v994 = F__ma_read_cache(m, v30, v811, v27+int32(464), v988, v992, int32(1))
	mBase = m.M
	v995 = m.ExcPending
	if v995 != 0 {
		goto L2
	} else {
		goto L218
	}
L212:
	;
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1364, 4)))
	if base.Ui32(v967) < base.Ui32(v957) {
		goto L211
	} else {
		goto L213
	}
L213:
	;
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 4)))
	v970 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 504, 8)))
	v972 = F__ma_read_cache(m, v30, v811, v969, v970, v957, int32(1))
	mBase = m.M
	v973 = m.ExcPending
	if v973 != 0 {
		goto L2
	} else {
		goto L214
	}
L214:
	;
	if v972 != 0 {
		goto L211
	} else {
		goto L215
	}
L215:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 484, 4)))
	v977 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974+v975)), 0, 1))) = uint8(v977)
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 484, 4)))
	v982 = F__ma_pack_rec_unpack(m, v30, v823, v979, v980, v981)
	mBase = m.M
	v983 = m.ExcPending
	if v983 != 0 {
		goto L2
	} else {
		goto L216
	}
L216:
	;
	if v982 == int32(0) {
		goto L180
	} else {
		goto L217
	}
L217:
	;
	goto L211
L218:
	;
	if v994 == int32(0) {
		goto L199
	} else {
		goto L219
	}
L219:
	;
	goto L200
L220:
	;
	v1032 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 504, 8)))
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 484, 4)))
	v1035 = v1032 + base.I64_extend_i32_u(v1033)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 8))) = v1035
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8))) = v1035
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 752, 4))) = v1033
	v1039 = int32(0)
	v1040 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1230, 1))))
	if v1040 == v1039 {
		v1846 = v1039
		goto L1
	} else {
		goto L223
	}
L221:
	;
	v1023 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1192, 8))) = v1023
	v1025 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1229, 1))))
	if v1025 == int32(0) {
		goto L220
	} else {
		goto L222
	}
L222:
	;
	v1028 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 192, 8))) = v1028 + int64(1)
	goto L220
L223:
	;
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v1044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1296, 4)))
	v1045 = m.T0[v1044].(func(*base.Module, int32, int32) int32)(m, v30, v1043)
	mBase = m.M
	v1046 = m.ExcPending
	if v1046 != 0 {
		goto L2
	} else {
		goto L224
	}
L224:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 132, 4))) = v1045
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 748, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 748, 4))) = v1045 + v1048
	v1846 = v1039
	goto L1
L225:
	;
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2808, 4)))
	v1060 = int32(base.Ui32(v1055)>>(uint(int32(9))%32)) & int32(1)
	goto L227
L226:
	;
	v1060 = int32(0)
	goto L227
L227:
	;
	v1061 = m.G1
	v1065 = l0 + int32(560)
	v1067 = l0 + int32(8)
	v1068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v1074 = v1051
	v1077 = v1060
	v1087 = v2
	v1090 = v2
	goto L228
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 528, 4))) = int32(0)
	if v1077 != 0 {
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v1097 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2808, 8))) = v1097 | int64(1048576)
	v1104 = (v1074 + int64(3)) & int64(-4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8))) = v1104
	v1106 = v1104
	goto L232
L231:
	;
	v1106 = v1074
	goto L232
L232:
	;
	v1111 = int32(0)
	v1112 = v1106
	v1115 = v1077
	v1118 = int32(1)
	v1125 = v1087
	goto L234
L233:
	;
	v1698 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8)))
	v1700 = v1698 + int64(4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8))) = v1700
	v1074 = v1700
	v1077 = int32(1)
	v1087 = v1694
	v1090 = v1696
	goto L228
L234:
	;
	v1133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 8)))
	if base.Ui64(v1133) < base.Ui64(v1112) {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	v1607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v1608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v1609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 4)))
	v1610 = F__ma_rec_unpack(m, v30, v1607, v1608, v1609)
	mBase = m.M
	v1611 = m.ExcPending
	if v1611 != 0 {
		goto L2
	} else {
		goto L395
	}
L236:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 8))) = v1112
	goto L238
L237:
	;
	goto L238
L238:
	;
	if v1112&int64(3) != int64(0) {
		goto L239
	} else {
		goto L240
	}
L239:
	;
	v1140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2811, 1))))
	if v1115 != 0 {
		goto L242
	} else {
		goto L243
	}
L240:
	;
	goto L241
L241:
	;
	if v1111 == int32(0) {
		goto L249
	} else {
		goto L250
	}
L242:
	;
	v1144 = v1140 & int32(16)
	goto L244
L243:
	;
	v1144 = int32(1)
	goto L244
L244:
	;
	if v1144 == int32(0) {
		v1694 = v1125
		v1696 = v1090
		goto L233
	} else {
		goto L245
	}
L245:
	;
	v1148 = v27 + int32(432)
	v1150 = F_longlong10_to_str(m, v1112, v1148, int32(-10))
	mBase = m.M
	goto L246
L246:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 368, 4))) = v1148
	F__ma_check_print_info(m, v32, int32(8507226), v27+int32(368))
	mBase = m.M
	v1156 = m.ExcPending
	if v1156 != 0 {
		goto L2
	} else {
		goto L247
	}
L247:
	;
	if v1115 != 0 {
		v1694 = v1125
		v1696 = v1090
		goto L233
	} else {
		goto L248
	}
L248:
	;
	goto L241
L249:
	;
	v1183 = base.B2i32(v1068 < int32(0)) | base.B2i32(v1111 == int32(0))
	v1186 = F__ma_read_cache(m, v30, v1067, v27+int32(464), v1112, int32(20), v1183|int32(2))
	mBase = m.M
	v1187 = m.ExcPending
	if v1187 != 0 {
		goto L2
	} else {
		goto L255
	}
L250:
	;
	v1159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 592, 8)))
	if v1112 != v1159 {
		goto L249
	} else {
		goto L251
	}
L251:
	;
	v1162 = v27 + int32(432)
	v1164 = F_longlong10_to_str(m, v1112, v1162, int32(-10))
	mBase = m.M
	goto L252
L252:
	;
	v1165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8)))
	v1167 = v27 + int32(544)
	v1169 = F_longlong10_to_str(m, v1165, v1167, int32(-10))
	mBase = m.M
	goto L253
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 356, 4))) = v1167
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 352, 4))) = v1162
	F__ma_check_print_info(m, v32, int32(8507524), v27+int32(352))
	mBase = m.M
	v1176 = m.ExcPending
	if v1176 != 0 {
		goto L2
	} else {
		goto L254
	}
L254:
	;
	goto L249
L255:
	;
	if v1186 != 0 {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	if v1111 == int32(0) {
		goto L259
	} else {
		goto L260
	}
L257:
	;
	goto L258
L258:
	;
	if v1115 == int32(0) {
		goto L264
	} else {
		goto L265
	}
L259:
	;
	v1846 = int32(-1)
	goto L1
L260:
	;
	goto L261
L261:
	;
	v1191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8)))
	v1193 = v27 + int32(432)
	v1195 = F_longlong10_to_str(m, v1191, v1193, int32(-10))
	mBase = m.M
	goto L262
L262:
	;
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 340, 4))) = v1196
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 336, 4))) = v1193
	F__ma_check_print_info(m, v32, int32(8883848), v27+int32(336))
	mBase = m.M
	v1203 = m.ExcPending
	if v1203 != 0 {
		goto L2
	} else {
		goto L263
	}
L263:
	;
	v1694 = v1125
	v1696 = v1090
	goto L233
L264:
	;
	v1227 = F__ma_get_block_info(m, v30, v27+int32(464), int32(-1), v1112)
	mBase = m.M
	v1228 = m.ExcPending
	if v1228 != 0 {
		goto L2
	} else {
		goto L271
	}
L265:
	;
	v1206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 1))))
	if v1206 != 0 {
		goto L264
	} else {
		goto L266
	}
L266:
	;
	v1207 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100864, 1))) = uint8(v1207)
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100812, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100812, 4))) = v1210 + v1207
	v1214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2808, 8))) = v1214 | int64(1048576)
	v1218 = m.G1
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218+int32(368))), 0, 4)))
	goto L267
L267:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 0, 4))) = int32(127)
	v1846 = v1207
	goto L1
L268:
	;
	if v1597 != 0 {
		v1111 = v1606
		v1112 = v1594
		v1115 = v1595
		v1118 = v1597
		v1125 = v1603
		goto L234
	} else {
		goto L394
	}
L269:
	;
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 492, 4)))
	v1308 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 504, 8)))
	v1311 = v1307 + base.I32_wrap_i64(v1308-v1112)
	v1312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 852, 4)))
	v1314 = v1227 & int32(4)
	if v1314 != 0 {
		goto L293
	} else {
		goto L294
	}
L270:
	;
	if v1115 != 0 {
		goto L277
	} else {
		goto L278
	}
L271:
	;
	if v1227&int32(40) != 0 {
		goto L270
	} else {
		goto L272
	}
L272:
	;
	if v1227&int32(1) == int32(0) {
		goto L269
	} else {
		goto L273
	}
L273:
	;
	v1235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 484, 4)))
	v1236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 844, 4)))
	if base.Ui32(v1235) < base.Ui32(v1236) {
		goto L270
	} else {
		goto L274
	}
L274:
	;
	v1238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 848, 4)))
	if base.Ui32(v1235) <= base.Ui32(v1238) {
		goto L269
	} else {
		goto L275
	}
L275:
	;
	goto L270
L276:
	;
	if v1111 != 0 {
		v1694 = v1125
		v1696 = v1090
		goto L233
	} else {
		goto L283
	}
L277:
	;
	v1241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2808, 8)))
	if v1241&int64(268435456) == int64(0) {
		goto L276
	} else {
		goto L280
	}
L278:
	;
	goto L279
L279:
	;
	v1246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 464, 1))))
	v1247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 465, 1))))
	v1248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 466, 1))))
	v1250 = v27 + int32(432)
	v1252 = F_longlong10_to_str(m, v1112, v1250, int32(-10))
	mBase = m.M
	goto L281
L280:
	;
	goto L279
L281:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 332, 4))) = v1250
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 328, 4))) = v1248
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 324, 4))) = v1247
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 320, 4))) = v1246
	F__ma_check_print_info(m, v32, int32(8681145), v27+int32(320))
	mBase = m.M
	v1261 = m.ExcPending
	if v1261 != 0 {
		goto L2
	} else {
		goto L282
	}
L282:
	;
	goto L276
L283:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 528, 4))) = int32(0)
	v1268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 468, 1))))
	if base.Ui32((v1268-int32(1))&int32(255)) < base.Ui32(int32(13)) {
		v1301 = int64(4)
		goto L284
	} else {
		goto L285
	}
L284:
	;
	v1302 = v1301 + v1112
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8))) = v1302
	v1594 = v1302
	v1595 = int32(1)
	v1597 = v1118
	v1603 = v1125
	v1606 = int32(0)
	goto L268
L285:
	;
	v1276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 472, 1))))
	if base.Ui32((v1276-int32(1))&int32(255)) < base.Ui32(int32(13)) {
		v1301 = int64(8)
		goto L284
	} else {
		goto L286
	}
L286:
	;
	v1284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 476, 1))))
	if base.Ui32((v1284-int32(1))&int32(255)) < base.Ui32(int32(13)) {
		v1301 = int64(12)
		goto L284
	} else {
		goto L287
	}
L287:
	;
	v1293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 480, 1))))
	if base.Ui32((v1293-int32(1))&int32(255)) < base.Ui32(int32(13)) {
		goto L288
	} else {
		goto L289
	}
L288:
	;
	v1300 = int64(16)
	goto L290
L289:
	;
	v1300 = int64(20)
	goto L290
L290:
	;
	v1301 = v1300
	goto L284
L291:
	;
	v1588 = v1112 + int64(4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8))) = v1588
	v1590 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 528, 4))) = v1590
	v1594 = v1588
	v1595 = int32(1)
	v1597 = v1118
	v1603 = v1125
	v1606 = v1590
	goto L268
L292:
	;
	v1370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 1))))
	if v1227&int32(20) != 0 {
		goto L324
	} else {
		goto L325
	}
L293:
	;
	if base.Ui32(v1311) < base.Ui32(v1312) {
		goto L297
	} else {
		goto L298
	}
L294:
	;
	goto L295
L295:
	;
	if base.Ui32(v1312) <= base.Ui32(v1311) {
		goto L314
	} else {
		goto L315
	}
L296:
	;
	if v1111 != 0 {
		v1694 = v1125
		v1696 = v1090
		goto L233
	} else {
		goto L313
	}
L297:
	;
	if v1115 != 0 {
		goto L296
	} else {
		goto L300
	}
L298:
	;
	goto L299
L299:
	;
	v1327 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 512, 8)))
	if v1327 != int64(-1) {
		goto L304
	} else {
		goto L305
	}
L300:
	;
	v1317 = v27 + int32(432)
	v1319 = F_longlong10_to_str(m, v1112, v1317, int32(-10))
	mBase = m.M
	goto L301
L301:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 292, 4))) = v1317
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 288, 4))) = v1307
	F__ma_check_print_info(m, v32, int32(8506945), v27+int32(288))
	mBase = m.M
	v1326 = m.ExcPending
	if v1326 != 0 {
		goto L2
	} else {
		goto L302
	}
L302:
	;
	goto L296
L303:
	;
	if v1115 != 0 {
		goto L296
	} else {
		goto L310
	}
L304:
	;
	v1330 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 64, 8)))
	if base.Ui64(v1330) <= base.Ui64(v1327) {
		goto L303
	} else {
		goto L307
	}
L305:
	;
	goto L306
L306:
	;
	v1332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 520, 8)))
	if v1332 == int64(-1) {
		goto L292
	} else {
		goto L308
	}
L307:
	;
	goto L306
L308:
	;
	v1335 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 64, 8)))
	if base.Ui64(v1332) < base.Ui64(v1335) {
		goto L292
	} else {
		goto L309
	}
L309:
	;
	goto L303
L310:
	;
	v1339 = v27 + int32(432)
	v1341 = F_longlong10_to_str(m, v1112, v1339, int32(-10))
	mBase = m.M
	goto L311
L311:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 304, 4))) = v1339
	F__ma_check_print_info(m, v32, int32(8507406), v27+int32(304))
	mBase = m.M
	v1347 = m.ExcPending
	if v1347 != 0 {
		goto L2
	} else {
		goto L312
	}
L312:
	;
	goto L296
L313:
	;
	goto L291
L314:
	;
	v1350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 848, 4)))
	if base.Ui32(v1307) <= base.Ui32(v1350+int32(48)) {
		goto L292
	} else {
		goto L317
	}
L315:
	;
	goto L316
L316:
	;
	if v1115 == int32(0) {
		goto L318
	} else {
		goto L319
	}
L317:
	;
	goto L316
L318:
	;
	v1357 = v27 + int32(432)
	v1359 = F_longlong10_to_str(m, v1112, v1357, int32(-10))
	mBase = m.M
	goto L321
L319:
	;
	goto L320
L320:
	;
	if v1111 == int32(0) {
		goto L291
	} else {
		goto L323
	}
L321:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 164, 4))) = v1357
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 160, 4))) = v1311
	F__ma_check_print_info(m, v32, int32(8681189), v27+int32(160))
	mBase = m.M
	v1366 = m.ExcPending
	if v1366 != 0 {
		goto L2
	} else {
		goto L322
	}
L322:
	;
	goto L320
L323:
	;
	v1694 = v1125
	v1696 = v1090
	goto L233
L324:
	;
	if v1370&int32(255) != 0 {
		goto L327
	} else {
		goto L328
	}
L325:
	;
	goto L326
L326:
	;
	if v1370&int32(255) != 0 {
		goto L336
	} else {
		goto L337
	}
L327:
	;
	if v1111 != 0 {
		v1694 = v1125
		v1696 = v1090
		goto L233
	} else {
		goto L331
	}
L328:
	;
	if v1314 == int32(0) {
		goto L327
	} else {
		goto L329
	}
L329:
	;
	v1377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1229, 1))))
	if v1377 == int32(0) {
		goto L327
	} else {
		goto L330
	}
L330:
	;
	v1380 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 8))) = v1380 + base.I64_extend_i32_u(v1307)
	v1384 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 8)))
	v1385 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 8))) = v1384 + v1385
	v1388 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 192, 8))) = v1388 + v1385
	goto L327
L331:
	;
	if v1115 != 0 {
		goto L333
	} else {
		goto L334
	}
L332:
	;
	v1398 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 528, 4))) = v1398
	v1594 = v1397
	v1595 = v1115
	v1597 = v1118
	v1603 = v1125
	v1606 = v1398
	goto L268
L333:
	;
	v1393 = v1112 + int64(4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8))) = v1393
	v1397 = v1393
	goto L332
L334:
	;
	goto L335
L335:
	;
	v1397 = v1308 + base.I64_extend_i32_u(v1307)
	goto L332
L336:
	;
	if v1111 == int32(0) {
		goto L339
	} else {
		goto L340
	}
L337:
	;
	v1403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1229, 1))))
	if v1403 == int32(0) {
		goto L336
	} else {
		goto L338
	}
L338:
	;
	v1406 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 192, 8))) = v1406 + int64(1)
	goto L336
L339:
	;
	v1412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 484, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 4))) = v1412
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8))) = v1112
	v1415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 1))))
	if v1415 == int32(0) {
		goto L344
	} else {
		goto L345
	}
L340:
	;
	v1462 = v1118
	v1463 = v1125
	goto L341
L341:
	;
	v1464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 488, 4)))
	if base.Ui32(v1462) <= base.Ui32(v1464-int32(1)) {
		goto L358
	} else {
		goto L359
	}
L342:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8))) = v1424 + v1308
	v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 900, 4)))
	if v1427 == int32(0) {
		goto L348
	} else {
		goto L349
	}
L343:
	;
	v1424 = base.I64_extend_i32_u(v1307)
	goto L342
L344:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1192, 8))) = v1112
	goto L343
L345:
	;
	goto L346
L346:
	;
	v1420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2809, 1))))
	if v1420&int32(2) != 0 {
		v1424 = int64(1)
		goto L342
	} else {
		goto L347
	}
L347:
	;
	goto L343
L348:
	;
	v1461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065)), 0, 4)))
	v1462 = v1412
	v1463 = v1461
	goto L341
L349:
	;
	v1430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 952, 4)))
	v1432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 101628, 4)))
	v1433 = F__ma_alloc_buffer(m, v1065, l0+int32(1232), v1430+v1412, v1432)
	mBase = m.M
	v1434 = m.ExcPending
	if v1434 != 0 {
		goto L2
	} else {
		goto L350
	}
L350:
	;
	if v1433 == int32(0) {
		goto L348
	} else {
		goto L351
	}
L351:
	;
	v1437 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 48, 8)))
	v1438 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 484, 4))))
	v1439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8)))
	v1441 = v27 + int32(432)
	v1443 = F_longlong10_to_str(m, v1439, v1441, int32(-10))
	mBase = m.M
	goto L352
L352:
	;
	v1444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 484, 4)))
	if base.Ui64(v1438) <= base.Ui64(v1437) {
		goto L353
	} else {
		goto L354
	}
L353:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 276, 4))) = v1444
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 272, 4))) = v1441
	F__ma_check_print_error(m, v32, int32(8868446), v27+int32(272))
	mBase = m.M
	v1452 = m.ExcPending
	if v1452 != 0 {
		goto L2
	} else {
		goto L356
	}
L354:
	;
	goto L355
L355:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 260, 4))) = v1444
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 256, 4))) = v1441
	F__ma_check_print_info(m, v32, int32(8681053), v27+int32(256))
	mBase = m.M
	v1460 = m.ExcPending
	if v1460 != 0 {
		goto L2
	} else {
		goto L357
	}
L356:
	;
	v1846 = int32(1)
	goto L1
L357:
	;
	v1694 = v1125
	v1696 = v1090
	goto L233
L358:
	;
	v1468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8)))
	v1470 = v27 + int32(432)
	v1472 = F_longlong10_to_str(m, v1468, v1470, int32(-10))
	mBase = m.M
	goto L361
L359:
	;
	goto L360
L360:
	;
	v1479 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v1480 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 504, 8)))
	if base.Ui64(v1479) < base.Ui64(v1480+base.I64_extend_i32_u(v1464)) {
		goto L363
	} else {
		goto L364
	}
L361:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 240, 4))) = v1470
	F__ma_check_print_info(m, v32, int32(8681243), v27+int32(240))
	mBase = m.M
	v1478 = m.ExcPending
	if v1478 != 0 {
		goto L2
	} else {
		goto L362
	}
L362:
	;
	v1694 = v1463
	v1696 = v1090
	goto L233
L363:
	;
	v1484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8)))
	v1486 = v27 + int32(432)
	v1488 = F_longlong10_to_str(m, v1484, v1486, int32(-10))
	mBase = m.M
	goto L366
L364:
	;
	goto L365
L365:
	;
	v1497 = base.I32_wrap_i64(v1480 - v1112)
	v1498 = int32(20) - v1497
	if base.Ui32(v1498) < base.Ui32(v1464) {
		goto L372
	} else {
		goto L373
	}
L366:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 176, 4))) = v1486
	F__ma_check_print_info(m, v32, int32(8507448), v27+int32(176))
	mBase = m.M
	v1494 = m.ExcPending
	if v1494 != 0 {
		goto L2
	} else {
		goto L367
	}
L367:
	;
	v1694 = v1463
	v1696 = v1090
	goto L233
L368:
	;
	v1571 = v27 + int32(544)
	v1573 = F_longlong10_to_str(m, v1531, v1571, int32(-10))
	mBase = m.M
	goto L391
L369:
	;
	v1553 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 504, 8)))
	v1555 = v27 + int32(432)
	v1557 = F_longlong10_to_str(m, v1553, v1555, int32(-10))
	mBase = m.M
	goto L388
L370:
	;
	v1529 = v1528 + v1527
	v1530 = v1525 - v1528
	v1531 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 512, 8)))
	if v1531 != int64(-1) {
		goto L382
	} else {
		goto L383
	}
L371:
	;
	v1521 = F__ma_read_cache(m, v30, v1067, v1520, v1519, v1517, v1183)
	mBase = m.M
	v1522 = m.ExcPending
	if v1522 != 0 {
		goto L2
	} else {
		goto L380
	}
L372:
	;
	v1500 = v1498
	goto L374
L373:
	;
	v1500 = v1464
	goto L374
L374:
	;
	if v1500 == int32(0) {
		v1517 = v1464
		v1518 = v1462
		v1519 = v1480
		v1520 = v1463
		goto L371
	} else {
		goto L375
	}
L375:
	;
	if v1500 != 0 {
		goto L376
	} else {
		goto L377
	}
L376:
	;
	base.MemoryCopy(m, v1463, v27+int32(464)+v1497, v1500)
	goto L378
L377:
	;
	goto L378
L378:
	;
	v1507 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 504, 8)))
	v1509 = v1507 + base.I64_extend_i32_u(v1500)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 504, 8))) = v1509
	v1511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 488, 4)))
	v1512 = v1511 - v1500
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 488, 4))) = v1512
	v1514 = v1500 + v1463
	v1515 = v1462 - v1500
	if v1512 != 0 {
		v1517 = v1512
		v1518 = v1515
		v1519 = v1509
		v1520 = v1514
		goto L371
	} else {
		goto L379
	}
L379:
	;
	v1525 = v1515
	v1527 = v1514
	v1528 = int32(0)
	goto L370
L380:
	;
	if v1521 != 0 {
		goto L369
	} else {
		goto L381
	}
L381:
	;
	v1523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 488, 4)))
	v1525 = v1518
	v1527 = v1520
	v1528 = v1523
	goto L370
L382:
	;
	v1547 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if base.Ui64(v1547) < base.Ui64(v1531+int64(20)) {
		goto L368
	} else {
		goto L387
	}
L383:
	;
	if v1530 == int32(0) {
		goto L382
	} else {
		goto L384
	}
L384:
	;
	v1536 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8)))
	v1538 = v27 + int32(432)
	v1540 = F_longlong10_to_str(m, v1536, v1538, int32(-10))
	mBase = m.M
	goto L385
L385:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 192, 4))) = v1538
	F__ma_check_print_info(m, v32, int32(8507252), v27+int32(192))
	mBase = m.M
	v1546 = m.ExcPending
	if v1546 != 0 {
		goto L2
	} else {
		goto L386
	}
L386:
	;
	v1694 = v1529
	v1696 = v1090
	goto L233
L387:
	;
	v1594 = v1531
	v1595 = v1115
	v1597 = v1530
	v1603 = v1529
	v1606 = v1111 + int32(1)
	goto L268
L388:
	;
	v1558 = m.G1
	v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1558+int32(368))), 0, 4)))
	goto L389
L389:
	;
	v1562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1561)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 228, 4))) = v1562
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 224, 4))) = v1555
	F__ma_check_print_info(m, v32, int32(8681292), v27+int32(224))
	mBase = m.M
	v1569 = m.ExcPending
	if v1569 != 0 {
		goto L2
	} else {
		goto L390
	}
L390:
	;
	v1694 = v1520
	v1696 = v1090
	goto L233
L391:
	;
	v1574 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8)))
	v1576 = v27 + int32(432)
	v1578 = F_longlong10_to_str(m, v1574, v1576, int32(-10))
	mBase = m.M
	goto L392
L392:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 212, 4))) = v1576
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 208, 4))) = v1571
	F__ma_check_print_info(m, v32, int32(8507845), v27+int32(208))
	mBase = m.M
	v1585 = m.ExcPending
	if v1585 != 0 {
		goto L2
	} else {
		goto L393
	}
L393:
	;
	v1694 = v1529
	v1696 = v1090
	goto L233
L394:
	;
	goto L235
L395:
	;
	if v1610 != int32(-1) {
		goto L396
	} else {
		goto L397
	}
L396:
	;
	v1614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v1614 < int32(0) {
		goto L399
	} else {
		goto L400
	}
L397:
	;
	goto L398
L398:
	;
	if v1595 != 0 {
		v1694 = v1603
		v1696 = v1090
		goto L233
	} else {
		goto L415
	}
L399:
	;
	v1846 = int32(1)
	goto L1
L400:
	;
	goto L401
L401:
	;
	v1618 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1230, 1))))
	if v1618 != 0 {
		goto L402
	} else {
		goto L403
	}
L402:
	;
	v1619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v1620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1296, 4)))
	v1621 = m.T0[v1620].(func(*base.Module, int32, int32) int32)(m, v30, v1619)
	mBase = m.M
	v1622 = m.ExcPending
	if v1622 != 0 {
		goto L2
	} else {
		goto L405
	}
L403:
	;
	v1623 = v1090
	goto L404
L404:
	;
	v1626 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2808, 8)))
	if base.B2i32(v1595 == int32(0))&base.B2i32(v1626&int64(131584) == int64(0)) != 0 {
		goto L406
	} else {
		goto L407
	}
L405:
	;
	v1623 = v1621
	goto L404
L406:
	;
	v1662 = int32(0)
	v1663 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1230, 1))))
	if v1663 == v1662 {
		v1846 = v1662
		goto L1
	} else {
		goto L414
	}
L407:
	;
	v1632 = int32(0)
	if v1626&int64(32768) == int64(0) {
		v1643 = v1632
		goto L408
	} else {
		goto L409
	}
L408:
	;
	v1644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v1645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v1646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 4)))
	v1647 = F__ma_rec_check(m, v30, v1644, v1645, v1646, v1643, v1623)
	mBase = m.M
	if v1647 == int32(0) {
		goto L406
	} else {
		goto L411
	}
L409:
	;
	v1637 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1230, 1))))
	if v1637 == int32(0) {
		v1643 = v1632
		goto L408
	} else {
		goto L410
	}
L410:
	;
	v1640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1288, 4)))
	v1643 = base.B2i32(v1640 != int32(0))
	goto L408
L411:
	;
	v1650 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8)))
	v1652 = v27 + int32(432)
	v1654 = F_longlong10_to_str(m, v1650, v1652, int32(-10))
	mBase = m.M
	goto L412
L412:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 144, 4))) = v1652
	F__ma_check_print_info(m, v32, int32(8507621), v27+int32(144))
	mBase = m.M
	v1660 = m.ExcPending
	if v1660 != 0 {
		goto L2
	} else {
		goto L413
	}
L413:
	;
	v1694 = v1603
	v1696 = v1623
	goto L233
L414:
	;
	v1666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 748, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 748, 4))) = v1666 + v1623
	v1846 = v1662
	goto L1
L415:
	;
	v1669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	v1670 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8)))
	v1672 = v27 + int32(432)
	v1674 = F_longlong10_to_str(m, v1670, v1672, int32(-10))
	mBase = m.M
	goto L416
L416:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 132, 4))) = v1672
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4))) = v1669 + int32(1)
	F__ma_check_print_info(m, v32, int32(8507580), v27+int32(128))
	mBase = m.M
	v1683 = m.ExcPending
	if v1683 != 0 {
		goto L2
	} else {
		goto L417
	}
L417:
	;
	v1694 = v1603
	v1696 = v1090
	goto L233
L418:
	;
	v1729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v1730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v1731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v1732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 840, 4)))
	if base.Ui32(v1731+v1732) <= base.Ui32(v1730) {
		goto L421
	} else {
		goto L422
	}
L420:
	;
	v1765 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 8))) = v1765
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 101568, 8))) = v1765
	v1768 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 1))))
	if v1768 != 0 {
		v1778 = v1765
		goto L435
	} else {
		goto L436
	}
L421:
	;
	if v1732 != 0 {
		goto L424
	} else {
		goto L425
	}
L422:
	;
	goto L423
L423:
	;
	v1739 = F__my_b_read(m, l0+int32(8), v1729, v1732)
	mBase = m.M
	v1740 = m.ExcPending
	if v1740 != 0 {
		goto L2
	} else {
		goto L427
	}
L424:
	;
	base.MemoryCopy(m, v1729, v1731, v1732)
	goto L426
L425:
	;
	goto L426
L426:
	;
	v1736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v1736 + v1732
	goto L420
L427:
	;
	if v1739 == int32(0) {
		goto L420
	} else {
		goto L428
	}
L428:
	;
	v1743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v1743 != 0 {
		goto L429
	} else {
		goto L430
	}
L429:
	;
	v1744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100808, 4))) = v1744 | int32(4)
	goto L431
L430:
	;
	goto L431
L431:
	;
	v1748 = int32(-1)
	v1749 = m.G1
	v1752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1749+int32(368))), 0, 4)))
	goto L432
L432:
	;
	v1753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 0, 4)))
	if v1753 < int32(120) {
		v1846 = v1748
		goto L1
	} else {
		goto L433
	}
L433:
	;
	v1756 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 1))))
	if v1756 != 0 {
		v1846 = v1748
		goto L1
	} else {
		goto L434
	}
L434:
	;
	v1757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v1758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1757)), 88, 4)))
	v1759 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 100864, 1))) = uint8(v1759)
	v1761 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 2808, 8))) = v1761 | int64(1048576)
	v1846 = v1748
	goto L1
L435:
	;
	v1779 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 840, 4))))
	v1780 = v1778 + v1779
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 8))) = v1780
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8))) = v1780
	v1783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v1784 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1783)), 0, 1))))
	if v1784 != 0 {
		goto L438
	} else {
		goto L439
	}
L436:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1192, 8))) = v1765
	v1770 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1229, 1))))
	if v1770 == int32(0) {
		v1778 = v1765
		goto L435
	} else {
		goto L437
	}
L437:
	;
	v1773 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 192, 8))) = v1773 + int64(1)
	v1777 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8)))
	v1778 = v1777
	goto L435
L438:
	;
	v1785 = int32(0)
	v1786 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1230, 1))))
	if v1786 == v1785 {
		v1846 = v1785
		goto L1
	} else {
		goto L441
	}
L439:
	;
	goto L440
L440:
	;
	v1797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 1))))
	if v1797 != 0 {
		goto L418
	} else {
		goto L443
	}
L441:
	;
	v1790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v1791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1790)), 836, 4)))
	v1792 = F_crc32_z(m, int32(0), v1783, v1791)
	mBase = m.M
	goto L442
L442:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 132, 4))) = v1792
	v1794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 748, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 748, 4))) = v1792 + v1794
	v1846 = v1785
	goto L1
L443:
	;
	v1798 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1229, 1))))
	if v1798 == int32(0) {
		goto L418
	} else {
		goto L444
	}
L444:
	;
	v1801 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 8))) = v1801 + int64(1)
	v1805 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 8)))
	v1806 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 840, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 40, 8))) = v1805 + v1806
	goto L418
L445:
	;
	v1835 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 1))))
	if v1835 != 0 {
		v1846 = v1811
		goto L1
	} else {
		goto L446
	}
L446:
	;
	v1836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v1837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1836)), 88, 4)))
	v1838 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1837)), 100864, 1))) = uint8(v1838)
	v1840 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1837)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1837)), 2808, 8))) = v1840 | int64(1048576)
	v1846 = v1811
	goto L1
}
func F_str2int(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	v11 = m.G0
	v13 = v11 - int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v20 = l0
	goto L1
L1:
	;
	v31 = v20 + int32(1)
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(1)+v32)), 0, 1))))
	if v34&int32(8) != 0 {
		v20 = v31
		goto L1
	} else {
		goto L3
	}
L2:
	;
	switch v32 - int32(43) {
	case 0:
		v41 = v31
		goto L6
	default:
		goto L7
	case 2:
		goto L5
	}
L3:
	;
	goto L2
L4:
	;
	v46 = int32(-2147483647)
	v51 = v44
	goto L8
L5:
	;
	v44 = v31
	v45 = int32(0)
	goto L4
L6:
	;
	v44 = v41
	v45 = int32(1)
	goto L4
L7:
	;
	v41 = v31 - int32(1)
	goto L6
L8:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	v59 = v51 + int32(1)
	if v57 == int32(48) {
		v51 = v59
		goto L8
	} else {
		goto L10
	}
L9:
	;
	if int32(37) <= l1 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L9
L11:
	;
	v281 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v274
	return
L12:
	;
	if v44 == v178 {
		goto L38
	} else {
		goto L39
	}
L13:
	;
	v65 = v13
	v68 = v57
	v69 = int32(0)
	goto L16
L14:
	;
	goto L15
L15:
	;
	v117 = v13
	v120 = v57
	v121 = int32(0)
	goto L27
L16:
	;
	v78 = (v68 - int32(48)) & int32(255)
	if base.Ui32(v78) <= base.Ui32(int32(9)) {
		v102 = v78
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v172 = v69
	v178 = v69 + v59 - int32(1)
	goto L12
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v102
	if base.Ui32(l1) <= base.Ui32(v102) {
		goto L24
	} else {
		goto L25
	}
L19:
	;
	if base.Ui32((v68-int32(65))&int32(255)) <= base.Ui32(int32(25)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v102 = v68&int32(255) - int32(55)
	goto L18
L21:
	;
	goto L22
L22:
	;
	if base.Ui32(int32(25)) < base.Ui32((v68-int32(97))&int32(255)) {
		v102 = int32(127)
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v102 = (v68 - int32(61)) & int32(255)
	goto L18
L24:
	;
	goto L17
L25:
	;
	if base.Ui32(int32(19)) < base.Ui32(v69) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v59)), 0, 1))))
	v65 = v65 + int32(4)
	v68 = v110
	v69 = v69 + int32(1)
	goto L16
L27:
	;
	v130 = (v120 - int32(48)) & int32(255)
	if base.Ui32(v130) < base.Ui32(int32(10)) {
		v154 = v130
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v172 = v121
	v178 = v121 + v59 - int32(1)
	goto L12
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v154
	if l1 <= v154 {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	if base.Ui32(int32(26)) <= base.Ui32((v120-int32(65))&int32(255)) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if base.Ui32(int32(25)) < base.Ui32((v120-int32(97))&int32(255)) {
		v154 = int32(127)
		goto L29
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v154 = v120&int32(255) - int32(55)
	goto L29
L34:
	;
	v154 = (v120 - int32(87)) & int32(255)
	goto L29
L35:
	;
	goto L28
L36:
	;
	if base.Ui32(int32(19)) < base.Ui32(v121) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v59)), 0, 1))))
	v117 = v117 + int32(4)
	v120 = v162
	v121 = v121 + int32(1)
	goto L27
L38:
	;
	v274 = int32(18)
	goto L11
L39:
	;
	goto L40
L40:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v172) {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v274 = int32(68)
	goto L11
L42:
	;
	if v45 != 0 {
		goto L54
	} else {
		goto L55
	}
L43:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if int32(0)-v230 < v227 {
		goto L41
	} else {
		goto L52
	}
L44:
	;
	v190 = int32(-1)
	v193 = v172<<(uint(int32(2))%32) + v13 - int32(4)
	v194 = v172
	v195 = int32(0)
	v198 = v46
	goto L47
L45:
	;
	goto L46
L46:
	;
	v216 = int32(0)
	if v172-int32(1) != 0 {
		v245 = v216
		goto L42
	} else {
		goto L51
	}
L47:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	if int32(0)-v201 < v198 {
		goto L41
	} else {
		goto L49
	}
L48:
	;
	v224 = v207
	v225 = v210
	v227 = v209
	goto L43
L49:
	;
	v207 = v190*v201 + v195
	v209 = base.I32_div_s(v201+v198, l1)
	v210 = v190 * l1
	v211 = int32(1)
	v212 = v194 - v211
	if v211 < v212 {
		v190 = v210
		v193 = v193 - int32(4)
		v194 = v212
		v195 = v207
		v198 = v209
		goto L47
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	v224 = v216
	v225 = int32(-1)
	v227 = v46
	goto L43
L52:
	;
	v245 = v230*v225 + v224
	goto L42
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v257
	v274 = int32(0)
	goto L11
L54:
	;
	v246 = int32(68)
	if v245 == int32(-2147483648) {
		v274 = v246
		goto L11
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	if int32(0) <= v245 {
		v257 = v245
		goto L53
	} else {
		goto L59
	}
L57:
	;
	v250 = int32(0) - v245
	if int32(2147483647) < v250 {
		v274 = v246
		goto L11
	} else {
		goto L58
	}
L58:
	;
	v257 = v250
	goto L53
L59:
	;
	v274 = int32(68)
	goto L11
}
func F_strcspn(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v137 int64
	_ = v137
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v8 + int32(32)
	return v188 - l0
L2:
	;
	v137 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(24))), 0, 8))) = v137
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(16))), 0, 8))) = v137
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v137
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v137
	v150 = l1 + int32(1)
	v151 = v10
	goto L44
L3:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v11 != 0 {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v12 = base.I32_extend8_s(v10)
	v17 = v12 & int32(255)
	if v17 != 0 {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	goto L5
L7:
	;
	v188 = v134
	goto L1
L8:
	;
	v134 = v126
	goto L7
L9:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v75 = int32(-2139062144)
	if (int32(16843008)-v72|v72)&v75 != v75 {
		v104 = v68
		goto L34
	} else {
		goto L35
	}
L10:
	;
	v31 = l0 + int32(1)
	if v31&int32(3) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L11:
	;
	if l0&int32(3) == int32(0) {
		v68 = l0
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v28 = F_strlen(m, l0)
	mBase = m.M
	v134 = v28 + l0
	goto L7
L14:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v22 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v134 = l0
	goto L7
L16:
	;
	goto L17
L17:
	;
	if v22 != v12&int32(255) {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	v134 = l0
	goto L7
L19:
	;
	v68 = v31
	goto L9
L20:
	;
	goto L21
L21:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	if v36 == int32(0) {
		v126 = v31
		goto L8
	} else {
		goto L22
	}
L22:
	;
	if v36 == v12&int32(255) {
		v126 = v31
		goto L8
	} else {
		goto L23
	}
L23:
	;
	v43 = l0 + int32(2)
	if v43&int32(3) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v68 = v43
	goto L9
L25:
	;
	goto L26
L26:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	if v48 == int32(0) {
		v126 = v43
		goto L8
	} else {
		goto L27
	}
L27:
	;
	if v48 == v12&int32(255) {
		v126 = v43
		goto L8
	} else {
		goto L28
	}
L28:
	;
	v54 = int32(3)
	v55 = l0 + v54
	if v55&v54 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v68 = v55
	goto L9
L30:
	;
	goto L31
L31:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	if v60 == int32(0) {
		v126 = v55
		goto L8
	} else {
		goto L32
	}
L32:
	;
	if v60 == v12&int32(255) {
		v126 = v55
		goto L8
	} else {
		goto L33
	}
L33:
	;
	v68 = l0 + int32(4)
	goto L9
L34:
	;
	v113 = v104 - int32(1)
	goto L40
L35:
	;
	v81 = v68
	v83 = v72
	goto L36
L36:
	;
	v87 = v83 ^ v17*int32(16843009)
	v90 = int32(-2139062144)
	if (int32(16843008)-v87|v87)&v90 != v90 {
		v104 = v81
		goto L34
	} else {
		goto L38
	}
L37:
	;
	v104 = v96
	goto L34
L38:
	;
	v96 = v81 + int32(4)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v100 = int32(-2139062144)
	if (int32(16843008)-v97|v97)&v100 == v100 {
		v81 = v96
		v83 = v97
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v117 = v113 + int32(1)
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	if v118 == int32(0) {
		v126 = v117
		goto L8
	} else {
		goto L42
	}
L41:
	;
	v126 = v117
	goto L8
L42:
	;
	if v118 != v12&int32(255) {
		v113 = v117
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v158 = v8 + int32(base.Ui32(v151)>>(uint(int32(3))%32))&int32(28)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	v160 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = v159 | v160<<(uint(v151)%32)
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	if v164 != 0 {
		v150 = v150 + v160
		v151 = v164
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v167 == int32(0) {
		v188 = l0
		goto L1
	} else {
		goto L47
	}
L46:
	;
	goto L45
L47:
	;
	v171 = l0
	v172 = v167
	goto L48
L48:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(base.Ui32(v172)>>(uint(int32(3))%32))&int32(28))), 0, 4)))
	if int32(base.Ui32(v180)>>(uint(v172)%32))&int32(1) != 0 {
		v188 = v171
		goto L1
	} else {
		goto L50
	}
L49:
	;
	v188 = v185
	goto L1
L50:
	;
	v185 = v171 + int32(1)
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	if v186 != 0 {
		v171 = v185
		v172 = v186
		goto L48
	} else {
		goto L51
	}
L51:
	;
	goto L49
}
func F_string_ptr_cmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
	if base.Ui32(v8) < base.Ui32(v9) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = v8
	goto L3
L2:
	;
	v11 = v9
	goto L3
L3:
	;
	v12 = int32(0)
	if v11 == v12 {
		v36 = v12
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v36 != 0 {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	goto L4
L6:
	;
	v17 = v5
	v18 = v7
	v19 = v11
	goto L7
L7:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v23 == v24 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v36 = v23 - v24
	goto L5
L9:
	;
	v26 = int32(1)
	v31 = v19 - v26
	if v31 != 0 {
		v17 = v17 + v26
		v18 = v18 + v26
		v19 = v31
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L8
L12:
	;
	v36 = v12
	goto L5
L13:
	;
	v40 = v36
	goto L15
L14:
	;
	v40 = v9 - v8
	goto L15
L15:
	;
	return v40
}
func F_strlen(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	if l0&int32(3) == int32(0) {
		v45 = l0
		v51 = v45 - int32(5)
		v52 = v45 - int32(4)
		for {
			v54 = int32(4)
			v55 = v51 + v54
			v58 = v52 + v54
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
			v62 = int32(-2139062144)
			if (int32(16843008)-v59|v59)&v62 == v62 {
				v51 = v55
				v52 = v58
				continue
			} else {
				break
			}
			break
		}
		v67 = v55
		v68 = v58
		for {
			v70 = int32(1)
			v71 = v67 + v70
			v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
			if v72 != 0 {
				v67 = v71
				v68 = v68 + v70
				continue
			} else {
				break
			}
			break
		}
		v76 = v71
		return v76 - l0
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
		if v9 == int32(0) {
			return int32(0)
		} else {
			v15 = l0 + int32(1)
			if v15&int32(3) == int32(0) {
				v45 = v15
				v51 = v45 - int32(5)
				v52 = v45 - int32(4)
				for {
					v54 = int32(4)
					v55 = v51 + v54
					v58 = v52 + v54
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
					v62 = int32(-2139062144)
					if (int32(16843008)-v59|v59)&v62 == v62 {
						v51 = v55
						v52 = v58
						continue
					} else {
						break
					}
					break
				}
				v67 = v55
				v68 = v58
				for {
					v70 = int32(1)
					v71 = v67 + v70
					v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
					if v72 != 0 {
						v67 = v71
						v68 = v68 + v70
						continue
					} else {
						break
					}
					break
				}
				v76 = v71
			} else {
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
				if v20 == int32(0) {
					v76 = v15
				} else {
					v24 = l0 + int32(2)
					if v24&int32(3) == int32(0) {
						v45 = v24
						v51 = v45 - int32(5)
						v52 = v45 - int32(4)
						for {
							v54 = int32(4)
							v55 = v51 + v54
							v58 = v52 + v54
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
							v62 = int32(-2139062144)
							if (int32(16843008)-v59|v59)&v62 == v62 {
								v51 = v55
								v52 = v58
								continue
							} else {
								break
							}
							break
						}
						v67 = v55
						v68 = v58
						for {
							v70 = int32(1)
							v71 = v67 + v70
							v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
							if v72 != 0 {
								v67 = v71
								v68 = v68 + v70
								continue
							} else {
								break
							}
							break
						}
						v76 = v71
					} else {
						v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
						if v29 == int32(0) {
							v76 = v24
						} else {
							v32 = int32(3)
							v33 = l0 + v32
							if v33&v32 == int32(0) {
								v45 = v33
								v51 = v45 - int32(5)
								v52 = v45 - int32(4)
								for {
									v54 = int32(4)
									v55 = v51 + v54
									v58 = v52 + v54
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
									v62 = int32(-2139062144)
									if (int32(16843008)-v59|v59)&v62 == v62 {
										v51 = v55
										v52 = v58
										continue
									} else {
										break
									}
									break
								}
								v67 = v55
								v68 = v58
								for {
									v70 = int32(1)
									v71 = v67 + v70
									v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
									if v72 != 0 {
										v67 = v71
										v68 = v68 + v70
										continue
									} else {
										break
									}
									break
								}
								v76 = v71
							} else {
								v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
								if v38 == int32(0) {
									v76 = v33
								} else {
									v42 = l0 + int32(4)
									if v42&int32(3) != 0 {
										v76 = v42
									} else {
										v45 = v42
										v51 = v45 - int32(5)
										v52 = v45 - int32(4)
										for {
											v54 = int32(4)
											v55 = v51 + v54
											v58 = v52 + v54
											v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
											v62 = int32(-2139062144)
											if (int32(16843008)-v59|v59)&v62 == v62 {
												v51 = v55
												v52 = v58
												continue
											} else {
												break
											}
											break
										}
										v67 = v55
										v68 = v58
										for {
											v70 = int32(1)
											v71 = v67 + v70
											v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
											if v72 != 0 {
												v67 = v71
												v68 = v68 + v70
												continue
											} else {
												break
											}
											break
										}
										v76 = v71
									}
								}
							}
						}
					}
				}
			}
			return v76 - l0
		}
	}
}
func F_strtok_r(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int64
	_ = v121
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	if l0 != 0 {
		v7 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = int32(8864752)
	v12 = m.G0
	v14 = v12 - int32(32)
	v17 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(24))), 0, 8))) = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(16))), 0, 8))) = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = v17
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8864752, 0, 1))))
	if v27 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v4 != 0 {
		v7 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	return int32(0)
L4:
	;
	v99 = v98 + v7
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	if v100 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L5:
	;
	v98 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8864752, 1, 1))))
	if v31 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v35 = int32(8864753)
	v36 = v27
	goto L11
L9:
	;
	goto L10
L10:
	;
	v82 = int32(0)
	goto L20
L11:
	;
	v43 = v14 + int32(base.Ui32(v36)>>(uint(int32(3))%32))&int32(28)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v45 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v44 | v45<<(uint(v36)%32)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v49 != 0 {
		v35 = v35 + v45
		v36 = v49
		goto L11
	} else {
		goto L13
	}
L12:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
	if v52 == int32(0) {
		v75 = v7
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L12
L14:
	;
	v98 = v75 - v7
	goto L4
L15:
	;
	v56 = v7
	v57 = v52
	goto L16
L16:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(base.Ui32(v57)>>(uint(int32(3))%32))&int32(28))), 0, 4)))
	if int32(base.Ui32(v65)>>(uint(v57)%32))&int32(1) == int32(0) {
		v75 = v56
		goto L14
	} else {
		goto L18
	}
L17:
	;
	v75 = v72
	goto L14
L18:
	;
	v72 = v56 + int32(1)
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if v73 != 0 {
		v56 = v72
		v57 = v73
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v88 = v82 + int32(1)
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v82)), 0, 1))))
	if v89 == v27 {
		v82 = v88
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v98 = v88 - int32(1)
	goto L4
L22:
	;
	goto L21
L23:
	;
	v103 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v103
	return v103
L24:
	;
	goto L25
L25:
	;
	v107 = int32(8864752)
	v111 = m.G0
	v113 = v111 - int32(32)
	m.G0 = v113
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8864752, 0, 1))))
	if v115 != 0 {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	v180 = v172 - v99 + v99
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
	if v181 != 0 {
		goto L41
	} else {
		goto L42
	}
L27:
	;
	m.G0 = v113 + int32(32)
	goto L26
L28:
	;
	v121 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(24))), 0, 8))) = v121
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(16))), 0, 8))) = v121
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 8))) = v121
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v121
	v134 = int32(8864753)
	v135 = v115
	goto L33
L29:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8864752, 1, 1))))
	if v116 != 0 {
		goto L28
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v118 = F___strchrnul(m, v99, base.I32_extend8_s(v115))
	mBase = m.M
	v172 = v118
	goto L27
L32:
	;
	goto L31
L33:
	;
	v142 = v113 + int32(base.Ui32(v135)>>(uint(int32(3))%32))&int32(28)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v144 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v143 | v144<<(uint(v135)%32)
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
	if v148 != 0 {
		v134 = v134 + v144
		v135 = v148
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	if v151 == int32(0) {
		v172 = v99
		goto L27
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	v155 = v99
	v156 = v151
	goto L37
L37:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(base.Ui32(v156)>>(uint(int32(3))%32))&int32(28))), 0, 4)))
	if int32(base.Ui32(v164)>>(uint(v156)%32))&int32(1) != 0 {
		v172 = v155
		goto L27
	} else {
		goto L39
	}
L38:
	;
	v172 = v169
	goto L27
L39:
	;
	v169 = v155 + int32(1)
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))))
	if v170 != 0 {
		v155 = v169
		v156 = v170
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v182 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))) = uint8(v182)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v180 + int32(1)
	return v99
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	return v99
}
func F_strtoll(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	v6 = m.G0
	v8 = v6 - int32(144)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(-1)
	v15 = v8 + int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 8))) = int64(0)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 8))) = base.I64_extend_i32_s(v20 - v21)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 100, 4))) = v25
	v39 = F___intscan(m, v8+int32(8), l2, int32(1), int64(-9223372036854775807-1))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		return int64(0)
	} else {
		if l1 != 0 {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 120, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v43 + (l0 + (v44 - v45))
		} else {
		}
		m.G0 = v8 + int32(144)
		return v39
	}
}
