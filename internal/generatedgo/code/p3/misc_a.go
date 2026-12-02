package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_AddSession(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(804))), 0, 4)))
	if v8&int32(16) != 0 {
		return
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
		if v12&int32(1) != 0 {
			v44 = v8
			v45 = int32(32)
			v46 = v11 + int32(12)
			if v44&int32(64) == int32(0) {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v55 = int32(base.Ui32(v44)>>(uint(int32(8))%32)) & int32(3)
				v56 = int32(0)
				if v55 == int32(1) {
					v62 = l0 + int32(420)
				} else {
					v62 = v56
				}
				v63 = F_AddSessionToCache(m, v51, v11, v46, v45, l0, v55, v56, v62)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return
				} else {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 356, 4)))
					if v67 == int32(0) {
						return
					} else {
						v70 = int32(0)
						v74 = m.G0
						v76 = v74 + int32(-64)
						m.G0 = v76
						if v11 == v70 {
							v140 = v70
						} else {
							if base.Ui32(v11) < base.Ui32(int32(18978080)) {
								v140 = v11
							} else {
								if base.Ui32(int32(18995680)) <= base.Ui32(v11) {
									v140 = v11
								} else {
									v85 = F_wc_LockMutex(m, int32(18978048))
									mBase = m.M
									if v85 != 0 {
										v140 = v70
									} else {
										v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
										if base.Ui32(int32(10)) < base.Ui32(v86) {
											v134 = v70
										} else {
											v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
											if base.Ui32(int32(2)) < base.Ui32(v89) {
												v134 = v70
											} else {
												v92 = base.AtomicFence(m)
												v94 = F_wc_LockMutex(m, int32(18970800))
												mBase = m.M
												if v94 != 0 {
													v134 = v70
												} else {
													v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
													v96 = base.AtomicFence(m)
													v103 = v86*int32(656) + int32(18970832) + v95*int32(216)
													v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 108, 1))))
													if v104 == int32(0) {
														v129 = v70
													} else {
														v112 = F_wc_Md5Hash(m, v103+int32(76), int32(32), v76)
														mBase = m.M
														if v112 != 0 {
															v129 = v70
														} else {
															v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
															v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
															v121 = int32(8)
															if v114 == int32(base.Ui32((v115^base.I32_rotr(v115, int32(16)))&int32(-16711936))>>(uint(v121)%32))^base.I32_rotr(v115, v121) {
																v127 = v103 + int32(8)
															} else {
																v127 = int32(0)
															}
															v129 = v127
														}
													}
													v132 = F_wc_UnLockMutex(m, int32(18970800))
													mBase = m.M
													v134 = v129
												}
											}
										}
										v138 = F_wc_UnLockMutex(m, int32(18978048))
										mBase = m.M
										v140 = v134
									}
								}
							}
						}
						m.G0 = v76 - int32(-64)
						if v140 == int32(0) {
						} else {
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
							if v148 != int32(3) {
							} else {
								v155 = base.AtomicRmwAdd32(m, v140+int32(8), int32(0), int32(1))
							}
						}
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 356, 4)))
						v158 = m.T0[v157].(func(*base.Module, int32, int32) int32)(m, l0, v11)
						mBase = m.M
						v159 = m.ExcPending
						if v159 != 0 {
							return
						} else {
							if v158 != 0 {
								return
							} else {
								F_wolfSSL_FreeSession(m, l0, v11)
								mBase = m.M
								v161 = m.ExcPending
								if v161 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				}
			} else {
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 356, 4)))
				if v67 == int32(0) {
					return
				} else {
					v70 = int32(0)
					v74 = m.G0
					v76 = v74 + int32(-64)
					m.G0 = v76
					if v11 == v70 {
						v140 = v70
					} else {
						if base.Ui32(v11) < base.Ui32(int32(18978080)) {
							v140 = v11
						} else {
							if base.Ui32(int32(18995680)) <= base.Ui32(v11) {
								v140 = v11
							} else {
								v85 = F_wc_LockMutex(m, int32(18978048))
								mBase = m.M
								if v85 != 0 {
									v140 = v70
								} else {
									v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
									if base.Ui32(int32(10)) < base.Ui32(v86) {
										v134 = v70
									} else {
										v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
										if base.Ui32(int32(2)) < base.Ui32(v89) {
											v134 = v70
										} else {
											v92 = base.AtomicFence(m)
											v94 = F_wc_LockMutex(m, int32(18970800))
											mBase = m.M
											if v94 != 0 {
												v134 = v70
											} else {
												v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
												v96 = base.AtomicFence(m)
												v103 = v86*int32(656) + int32(18970832) + v95*int32(216)
												v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 108, 1))))
												if v104 == int32(0) {
													v129 = v70
												} else {
													v112 = F_wc_Md5Hash(m, v103+int32(76), int32(32), v76)
													mBase = m.M
													if v112 != 0 {
														v129 = v70
													} else {
														v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
														v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
														v121 = int32(8)
														if v114 == int32(base.Ui32((v115^base.I32_rotr(v115, int32(16)))&int32(-16711936))>>(uint(v121)%32))^base.I32_rotr(v115, v121) {
															v127 = v103 + int32(8)
														} else {
															v127 = int32(0)
														}
														v129 = v127
													}
												}
												v132 = F_wc_UnLockMutex(m, int32(18970800))
												mBase = m.M
												v134 = v129
											}
										}
									}
									v138 = F_wc_UnLockMutex(m, int32(18978048))
									mBase = m.M
									v140 = v134
								}
							}
						}
					}
					m.G0 = v76 - int32(-64)
					if v140 == int32(0) {
					} else {
						v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
						if v148 != int32(3) {
						} else {
							v155 = base.AtomicRmwAdd32(m, v140+int32(8), int32(0), int32(1))
						}
					}
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 356, 4)))
					v158 = m.T0[v157].(func(*base.Module, int32, int32) int32)(m, l0, v11)
					mBase = m.M
					v159 = m.ExcPending
					if v159 != 0 {
						return
					} else {
						if v158 != 0 {
							return
						} else {
							F_wolfSSL_FreeSession(m, l0, v11)
							mBase = m.M
							v161 = m.ExcPending
							if v161 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			}
		} else {
			v19 = v11 + int32(68)
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 1))))
			if v20 != 0 {
				v44 = v8
				v45 = v20
				v46 = v19
				if v44&int32(64) == int32(0) {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v55 = int32(base.Ui32(v44)>>(uint(int32(8))%32)) & int32(3)
					v56 = int32(0)
					if v55 == int32(1) {
						v62 = l0 + int32(420)
					} else {
						v62 = v56
					}
					v63 = F_AddSessionToCache(m, v51, v11, v46, v45, l0, v55, v56, v62)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return
					} else {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 356, 4)))
						if v67 == int32(0) {
							return
						} else {
							v70 = int32(0)
							v74 = m.G0
							v76 = v74 + int32(-64)
							m.G0 = v76
							if v11 == v70 {
								v140 = v70
							} else {
								if base.Ui32(v11) < base.Ui32(int32(18978080)) {
									v140 = v11
								} else {
									if base.Ui32(int32(18995680)) <= base.Ui32(v11) {
										v140 = v11
									} else {
										v85 = F_wc_LockMutex(m, int32(18978048))
										mBase = m.M
										if v85 != 0 {
											v140 = v70
										} else {
											v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
											if base.Ui32(int32(10)) < base.Ui32(v86) {
												v134 = v70
											} else {
												v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
												if base.Ui32(int32(2)) < base.Ui32(v89) {
													v134 = v70
												} else {
													v92 = base.AtomicFence(m)
													v94 = F_wc_LockMutex(m, int32(18970800))
													mBase = m.M
													if v94 != 0 {
														v134 = v70
													} else {
														v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
														v96 = base.AtomicFence(m)
														v103 = v86*int32(656) + int32(18970832) + v95*int32(216)
														v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 108, 1))))
														if v104 == int32(0) {
															v129 = v70
														} else {
															v112 = F_wc_Md5Hash(m, v103+int32(76), int32(32), v76)
															mBase = m.M
															if v112 != 0 {
																v129 = v70
															} else {
																v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
																v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
																v121 = int32(8)
																if v114 == int32(base.Ui32((v115^base.I32_rotr(v115, int32(16)))&int32(-16711936))>>(uint(v121)%32))^base.I32_rotr(v115, v121) {
																	v127 = v103 + int32(8)
																} else {
																	v127 = int32(0)
																}
																v129 = v127
															}
														}
														v132 = F_wc_UnLockMutex(m, int32(18970800))
														mBase = m.M
														v134 = v129
													}
												}
											}
											v138 = F_wc_UnLockMutex(m, int32(18978048))
											mBase = m.M
											v140 = v134
										}
									}
								}
							}
							m.G0 = v76 - int32(-64)
							if v140 == int32(0) {
							} else {
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
								if v148 != int32(3) {
								} else {
									v155 = base.AtomicRmwAdd32(m, v140+int32(8), int32(0), int32(1))
								}
							}
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 356, 4)))
							v158 = m.T0[v157].(func(*base.Module, int32, int32) int32)(m, l0, v11)
							mBase = m.M
							v159 = m.ExcPending
							if v159 != 0 {
								return
							} else {
								if v158 != 0 {
									return
								} else {
									F_wolfSSL_FreeSession(m, l0, v11)
									mBase = m.M
									v161 = m.ExcPending
									if v161 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					}
				} else {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 356, 4)))
					if v67 == int32(0) {
						return
					} else {
						v70 = int32(0)
						v74 = m.G0
						v76 = v74 + int32(-64)
						m.G0 = v76
						if v11 == v70 {
							v140 = v70
						} else {
							if base.Ui32(v11) < base.Ui32(int32(18978080)) {
								v140 = v11
							} else {
								if base.Ui32(int32(18995680)) <= base.Ui32(v11) {
									v140 = v11
								} else {
									v85 = F_wc_LockMutex(m, int32(18978048))
									mBase = m.M
									if v85 != 0 {
										v140 = v70
									} else {
										v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
										if base.Ui32(int32(10)) < base.Ui32(v86) {
											v134 = v70
										} else {
											v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
											if base.Ui32(int32(2)) < base.Ui32(v89) {
												v134 = v70
											} else {
												v92 = base.AtomicFence(m)
												v94 = F_wc_LockMutex(m, int32(18970800))
												mBase = m.M
												if v94 != 0 {
													v134 = v70
												} else {
													v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
													v96 = base.AtomicFence(m)
													v103 = v86*int32(656) + int32(18970832) + v95*int32(216)
													v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 108, 1))))
													if v104 == int32(0) {
														v129 = v70
													} else {
														v112 = F_wc_Md5Hash(m, v103+int32(76), int32(32), v76)
														mBase = m.M
														if v112 != 0 {
															v129 = v70
														} else {
															v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
															v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
															v121 = int32(8)
															if v114 == int32(base.Ui32((v115^base.I32_rotr(v115, int32(16)))&int32(-16711936))>>(uint(v121)%32))^base.I32_rotr(v115, v121) {
																v127 = v103 + int32(8)
															} else {
																v127 = int32(0)
															}
															v129 = v127
														}
													}
													v132 = F_wc_UnLockMutex(m, int32(18970800))
													mBase = m.M
													v134 = v129
												}
											}
										}
										v138 = F_wc_UnLockMutex(m, int32(18978048))
										mBase = m.M
										v140 = v134
									}
								}
							}
						}
						m.G0 = v76 - int32(-64)
						if v140 == int32(0) {
						} else {
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
							if v148 != int32(3) {
							} else {
								v155 = base.AtomicRmwAdd32(m, v140+int32(8), int32(0), int32(1))
							}
						}
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 356, 4)))
						v158 = m.T0[v157].(func(*base.Module, int32, int32) int32)(m, l0, v11)
						mBase = m.M
						v159 = m.ExcPending
						if v159 != 0 {
							return
						} else {
							if v158 != 0 {
								return
							} else {
								F_wolfSSL_FreeSession(m, l0, v11)
								mBase = m.M
								v161 = m.ExcPending
								if v161 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				}
			} else {
				if v8&int32(768) != int32(256) {
					v44 = v8
					v45 = int32(0)
					v46 = v19
					if v44&int32(64) == int32(0) {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v55 = int32(base.Ui32(v44)>>(uint(int32(8))%32)) & int32(3)
						v56 = int32(0)
						if v55 == int32(1) {
							v62 = l0 + int32(420)
						} else {
							v62 = v56
						}
						v63 = F_AddSessionToCache(m, v51, v11, v46, v45, l0, v55, v56, v62)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 356, 4)))
							if v67 == int32(0) {
								return
							} else {
								v70 = int32(0)
								v74 = m.G0
								v76 = v74 + int32(-64)
								m.G0 = v76
								if v11 == v70 {
									v140 = v70
								} else {
									if base.Ui32(v11) < base.Ui32(int32(18978080)) {
										v140 = v11
									} else {
										if base.Ui32(int32(18995680)) <= base.Ui32(v11) {
											v140 = v11
										} else {
											v85 = F_wc_LockMutex(m, int32(18978048))
											mBase = m.M
											if v85 != 0 {
												v140 = v70
											} else {
												v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
												if base.Ui32(int32(10)) < base.Ui32(v86) {
													v134 = v70
												} else {
													v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
													if base.Ui32(int32(2)) < base.Ui32(v89) {
														v134 = v70
													} else {
														v92 = base.AtomicFence(m)
														v94 = F_wc_LockMutex(m, int32(18970800))
														mBase = m.M
														if v94 != 0 {
															v134 = v70
														} else {
															v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
															v96 = base.AtomicFence(m)
															v103 = v86*int32(656) + int32(18970832) + v95*int32(216)
															v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 108, 1))))
															if v104 == int32(0) {
																v129 = v70
															} else {
																v112 = F_wc_Md5Hash(m, v103+int32(76), int32(32), v76)
																mBase = m.M
																if v112 != 0 {
																	v129 = v70
																} else {
																	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
																	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
																	v121 = int32(8)
																	if v114 == int32(base.Ui32((v115^base.I32_rotr(v115, int32(16)))&int32(-16711936))>>(uint(v121)%32))^base.I32_rotr(v115, v121) {
																		v127 = v103 + int32(8)
																	} else {
																		v127 = int32(0)
																	}
																	v129 = v127
																}
															}
															v132 = F_wc_UnLockMutex(m, int32(18970800))
															mBase = m.M
															v134 = v129
														}
													}
												}
												v138 = F_wc_UnLockMutex(m, int32(18978048))
												mBase = m.M
												v140 = v134
											}
										}
									}
								}
								m.G0 = v76 - int32(-64)
								if v140 == int32(0) {
								} else {
									v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
									if v148 != int32(3) {
									} else {
										v155 = base.AtomicRmwAdd32(m, v140+int32(8), int32(0), int32(1))
									}
								}
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 356, 4)))
								v158 = m.T0[v157].(func(*base.Module, int32, int32) int32)(m, l0, v11)
								mBase = m.M
								v159 = m.ExcPending
								if v159 != 0 {
									return
								} else {
									if v158 != 0 {
										return
									} else {
										F_wolfSSL_FreeSession(m, l0, v11)
										mBase = m.M
										v161 = m.ExcPending
										if v161 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						}
					} else {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 356, 4)))
						if v67 == int32(0) {
							return
						} else {
							v70 = int32(0)
							v74 = m.G0
							v76 = v74 + int32(-64)
							m.G0 = v76
							if v11 == v70 {
								v140 = v70
							} else {
								if base.Ui32(v11) < base.Ui32(int32(18978080)) {
									v140 = v11
								} else {
									if base.Ui32(int32(18995680)) <= base.Ui32(v11) {
										v140 = v11
									} else {
										v85 = F_wc_LockMutex(m, int32(18978048))
										mBase = m.M
										if v85 != 0 {
											v140 = v70
										} else {
											v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
											if base.Ui32(int32(10)) < base.Ui32(v86) {
												v134 = v70
											} else {
												v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
												if base.Ui32(int32(2)) < base.Ui32(v89) {
													v134 = v70
												} else {
													v92 = base.AtomicFence(m)
													v94 = F_wc_LockMutex(m, int32(18970800))
													mBase = m.M
													if v94 != 0 {
														v134 = v70
													} else {
														v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
														v96 = base.AtomicFence(m)
														v103 = v86*int32(656) + int32(18970832) + v95*int32(216)
														v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 108, 1))))
														if v104 == int32(0) {
															v129 = v70
														} else {
															v112 = F_wc_Md5Hash(m, v103+int32(76), int32(32), v76)
															mBase = m.M
															if v112 != 0 {
																v129 = v70
															} else {
																v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
																v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
																v121 = int32(8)
																if v114 == int32(base.Ui32((v115^base.I32_rotr(v115, int32(16)))&int32(-16711936))>>(uint(v121)%32))^base.I32_rotr(v115, v121) {
																	v127 = v103 + int32(8)
																} else {
																	v127 = int32(0)
																}
																v129 = v127
															}
														}
														v132 = F_wc_UnLockMutex(m, int32(18970800))
														mBase = m.M
														v134 = v129
													}
												}
											}
											v138 = F_wc_UnLockMutex(m, int32(18978048))
											mBase = m.M
											v140 = v134
										}
									}
								}
							}
							m.G0 = v76 - int32(-64)
							if v140 == int32(0) {
							} else {
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
								if v148 != int32(3) {
								} else {
									v155 = base.AtomicRmwAdd32(m, v140+int32(8), int32(0), int32(1))
								}
							}
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 356, 4)))
							v158 = m.T0[v157].(func(*base.Module, int32, int32) int32)(m, l0, v11)
							mBase = m.M
							v159 = m.ExcPending
							if v159 != 0 {
								return
							} else {
								if v158 != 0 {
									return
								} else {
									F_wolfSSL_FreeSession(m, l0, v11)
									mBase = m.M
									v161 = m.ExcPending
									if v161 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					}
				} else {
					v26 = int32(32)
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
					v31 = F_wc_RNG_GenerateBlock(m, v27, v11+int32(12), v26)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return
					} else {
						if v31 != 0 {
							return
						} else {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
							v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 44, 1))))
							v36 = v34 | int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 44, 1))) = uint8(v36)
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(804))), 0, 4)))
							v44 = v43
							v45 = v26
							v46 = v38 + int32(12)
							if v44&int32(64) == int32(0) {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v55 = int32(base.Ui32(v44)>>(uint(int32(8))%32)) & int32(3)
								v56 = int32(0)
								if v55 == int32(1) {
									v62 = l0 + int32(420)
								} else {
									v62 = v56
								}
								v63 = F_AddSessionToCache(m, v51, v11, v46, v45, l0, v55, v56, v62)
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return
								} else {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 356, 4)))
									if v67 == int32(0) {
										return
									} else {
										v70 = int32(0)
										v74 = m.G0
										v76 = v74 + int32(-64)
										m.G0 = v76
										if v11 == v70 {
											v140 = v70
										} else {
											if base.Ui32(v11) < base.Ui32(int32(18978080)) {
												v140 = v11
											} else {
												if base.Ui32(int32(18995680)) <= base.Ui32(v11) {
													v140 = v11
												} else {
													v85 = F_wc_LockMutex(m, int32(18978048))
													mBase = m.M
													if v85 != 0 {
														v140 = v70
													} else {
														v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
														if base.Ui32(int32(10)) < base.Ui32(v86) {
															v134 = v70
														} else {
															v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
															if base.Ui32(int32(2)) < base.Ui32(v89) {
																v134 = v70
															} else {
																v92 = base.AtomicFence(m)
																v94 = F_wc_LockMutex(m, int32(18970800))
																mBase = m.M
																if v94 != 0 {
																	v134 = v70
																} else {
																	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
																	v96 = base.AtomicFence(m)
																	v103 = v86*int32(656) + int32(18970832) + v95*int32(216)
																	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 108, 1))))
																	if v104 == int32(0) {
																		v129 = v70
																	} else {
																		v112 = F_wc_Md5Hash(m, v103+int32(76), int32(32), v76)
																		mBase = m.M
																		if v112 != 0 {
																			v129 = v70
																		} else {
																			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
																			v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
																			v121 = int32(8)
																			if v114 == int32(base.Ui32((v115^base.I32_rotr(v115, int32(16)))&int32(-16711936))>>(uint(v121)%32))^base.I32_rotr(v115, v121) {
																				v127 = v103 + int32(8)
																			} else {
																				v127 = int32(0)
																			}
																			v129 = v127
																		}
																	}
																	v132 = F_wc_UnLockMutex(m, int32(18970800))
																	mBase = m.M
																	v134 = v129
																}
															}
														}
														v138 = F_wc_UnLockMutex(m, int32(18978048))
														mBase = m.M
														v140 = v134
													}
												}
											}
										}
										m.G0 = v76 - int32(-64)
										if v140 == int32(0) {
										} else {
											v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
											if v148 != int32(3) {
											} else {
												v155 = base.AtomicRmwAdd32(m, v140+int32(8), int32(0), int32(1))
											}
										}
										v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 356, 4)))
										v158 = m.T0[v157].(func(*base.Module, int32, int32) int32)(m, l0, v11)
										mBase = m.M
										v159 = m.ExcPending
										if v159 != 0 {
											return
										} else {
											if v158 != 0 {
												return
											} else {
												F_wolfSSL_FreeSession(m, l0, v11)
												mBase = m.M
												v161 = m.ExcPending
												if v161 != 0 {
													return
												} else {
													return
												}
											}
										}
									}
								}
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 356, 4)))
								if v67 == int32(0) {
									return
								} else {
									v70 = int32(0)
									v74 = m.G0
									v76 = v74 + int32(-64)
									m.G0 = v76
									if v11 == v70 {
										v140 = v70
									} else {
										if base.Ui32(v11) < base.Ui32(int32(18978080)) {
											v140 = v11
										} else {
											if base.Ui32(int32(18995680)) <= base.Ui32(v11) {
												v140 = v11
											} else {
												v85 = F_wc_LockMutex(m, int32(18978048))
												mBase = m.M
												if v85 != 0 {
													v140 = v70
												} else {
													v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
													if base.Ui32(int32(10)) < base.Ui32(v86) {
														v134 = v70
													} else {
														v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
														if base.Ui32(int32(2)) < base.Ui32(v89) {
															v134 = v70
														} else {
															v92 = base.AtomicFence(m)
															v94 = F_wc_LockMutex(m, int32(18970800))
															mBase = m.M
															if v94 != 0 {
																v134 = v70
															} else {
																v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
																v96 = base.AtomicFence(m)
																v103 = v86*int32(656) + int32(18970832) + v95*int32(216)
																v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 108, 1))))
																if v104 == int32(0) {
																	v129 = v70
																} else {
																	v112 = F_wc_Md5Hash(m, v103+int32(76), int32(32), v76)
																	mBase = m.M
																	if v112 != 0 {
																		v129 = v70
																	} else {
																		v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
																		v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
																		v121 = int32(8)
																		if v114 == int32(base.Ui32((v115^base.I32_rotr(v115, int32(16)))&int32(-16711936))>>(uint(v121)%32))^base.I32_rotr(v115, v121) {
																			v127 = v103 + int32(8)
																		} else {
																			v127 = int32(0)
																		}
																		v129 = v127
																	}
																}
																v132 = F_wc_UnLockMutex(m, int32(18970800))
																mBase = m.M
																v134 = v129
															}
														}
													}
													v138 = F_wc_UnLockMutex(m, int32(18978048))
													mBase = m.M
													v140 = v134
												}
											}
										}
									}
									m.G0 = v76 - int32(-64)
									if v140 == int32(0) {
									} else {
										v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
										if v148 != int32(3) {
										} else {
											v155 = base.AtomicRmwAdd32(m, v140+int32(8), int32(0), int32(1))
										}
									}
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 356, 4)))
									v158 = m.T0[v157].(func(*base.Module, int32, int32) int32)(m, l0, v11)
									mBase = m.M
									v159 = m.ExcPending
									if v159 != 0 {
										return
									} else {
										if v158 != 0 {
											return
										} else {
											F_wolfSSL_FreeSession(m, l0, v11)
											mBase = m.M
											v161 = m.ExcPending
											if v161 != 0 {
												return
											} else {
												return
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
func F_AllocCopyDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v6 = F_AllocDer(m, l0, l2, l3, l4)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
		} else {
			if l2 == int32(0) {
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
				base.MemoryCopy(m, v13, l1, l2)
			}
		}
		return v6
	}
}
func F_AltNameNew(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9, v9__h uint64
	_, _ = v9, v9__h
	v3 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			v7 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 4))) = v7
			v9, v9__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v3, v7, v9, v9__h)
		} else {
		}
		return v3
	}
}
func F_access(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v62 int64
	_ = v62
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v14 = m.G1
	v16 = v14 + int32(328)
	v19 = F___wasilibc_find_relpath_alloc(m, l0, v9+int32(12), v16, v14+int32(332))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		if v19 == int32(-1) {
			v25 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(44)
			v85 = int32(-1)
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			v29 = m.G0
			v31 = v29 - int32(96)
			m.G0 = v31
			if base.Ui32(int32(7)) < base.Ui32(l1) {
				v35 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(28)
				v79 = int32(-1)
			} else {
				v41 = F___wasi_path_filestat_get(m, v19, int32(1), v28, v31+int32(32))
				mBase = m.M
				if v41 != 0 {
					v42 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v41
					v79 = int32(-1)
				} else {
					v44 = int32(0)
					if l1 == v44 {
						v79 = v44
					} else {
						v49 = F___wasi_fd_fdstat_get(m, v19, v31+int32(8))
						mBase = m.M
						if v49 != 0 {
							v50 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v49
							v79 = int32(-1)
						} else {
							v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 48, 1))))
							if v59 == int32(3) {
								v62 = int64(16384)
							} else {
								v62 = int64(2)
							}
							if base.Ui32(int32(4)) <= base.Ui32(l1) {
								v66 = v62
							} else {
								v66 = int64(0)
							}
							v67 = base.I64_extend_i32_u(l1<<(uint(int32(5))%32)&int32(64)) | v66
							v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 8)))
							if v67&v68 == v67 {
								v79 = v44
							} else {
								v71 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(2)
								v79 = int32(-1)
							}
						}
					}
				}
			}
			m.G0 = v31 + int32(96)
			v85 = v79
		}
		m.G0 = v9 + int32(16)
		return v85
	}
}
func F_add_entry(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v361 int32
	_ = v361
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v403 int32
	_ = v403
	var v411 int32
	_ = v411
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v437 int64
	_ = v437
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	v16 = l0 * int32(44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(27412840))), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(27412836))), 0, 4))) = l3
	v24 = v16 + int32(27412832)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = l1
	v26 = F_strlen(m, l1)
	mBase = m.M
	if base.Ui32(v26) < base.Ui32(int32(12)) {
		v30 = int32(-1640531527)
		v110 = l1
		v112 = v30
		v113 = int32(-17973521)
		v114 = v30
		v118 = v26
	} else {
		v32 = int32(-1640531527)
		v35 = l1
		v37 = v32
		v38 = int32(-17973521)
		v39 = v32
		v43 = v26
		for {
			v49 = int32(8)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v49)), 0, 4)))
			v52 = v51 + v38
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(4))), 0, 4)))
			v58 = v57 + v39
			v61 = int32(13)
			v63 = v53 + v37 - (v52 + v58) ^ int32(base.Ui32(v52)>>(uint(v61)%32))
			v68 = v58 - (v63 + v52) ^ v63<<(uint(v49)%32)
			v73 = v52 - (v63 + v68) ^ int32(base.Ui32(v68)>>(uint(v61)%32))
			v76 = int32(12)
			v78 = v63 - (v68 + v73) ^ int32(base.Ui32(v73)>>(uint(v76)%32))
			v83 = v68 - (v78 + v73) ^ v78<<(uint(int32(16))%32)
			v88 = v73 - (v78 + v83) ^ int32(base.Ui32(v83)>>(uint(int32(5))%32))
			v93 = v78 - (v83 + v88) ^ int32(base.Ui32(v88)>>(uint(int32(3))%32))
			v98 = v83 - (v93 + v88) ^ v93<<(uint(int32(10))%32)
			v103 = v88 - (v93 + v98) ^ int32(base.Ui32(v98)>>(uint(int32(15))%32))
			v105 = v35 + v76
			v107 = v43 - v76
			if base.Ui32(int32(11)) < base.Ui32(v107) {
				v35 = v105
				v37 = v93
				v38 = v103
				v39 = v98
				v43 = v107
				continue
			} else {
				break
			}
			break
		}
		v110 = v105
		v112 = v93
		v113 = v103
		v114 = v98
		v118 = v107
	}
	v124 = v113 + v26
	switch v118 - int32(1) {
	case 0:
		v182 = v112
		v183 = v124
		v184 = v114
		v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
		v187 = v182 + v185
		v188 = v183
		v189 = v184
	case 1:
		v175 = v112
		v176 = v124
		v177 = v114
		v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1, 1))))
		v182 = v178<<(uint(int32(8))%32) + v175
		v183 = v176
		v184 = v177
		v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
		v187 = v182 + v185
		v188 = v183
		v189 = v184
	case 2:
		v168 = v112
		v169 = v124
		v170 = v114
		v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 2, 1))))
		v175 = v171<<(uint(int32(16))%32) + v168
		v176 = v169
		v177 = v170
		v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1, 1))))
		v182 = v178<<(uint(int32(8))%32) + v175
		v183 = v176
		v184 = v177
		v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
		v187 = v182 + v185
		v188 = v183
		v189 = v184
	case 3:
		v162 = v124
		v163 = v114
		v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 3, 1))))
		v168 = v164<<(uint(int32(24))%32) + v112
		v169 = v162
		v170 = v163
		v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 2, 1))))
		v175 = v171<<(uint(int32(16))%32) + v168
		v176 = v169
		v177 = v170
		v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1, 1))))
		v182 = v178<<(uint(int32(8))%32) + v175
		v183 = v176
		v184 = v177
		v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
		v187 = v182 + v185
		v188 = v183
		v189 = v184
	case 4:
		v158 = v124
		v159 = v114
		v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 1))))
		v162 = v158
		v163 = v159 + v160
		v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 3, 1))))
		v168 = v164<<(uint(int32(24))%32) + v112
		v169 = v162
		v170 = v163
		v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 2, 1))))
		v175 = v171<<(uint(int32(16))%32) + v168
		v176 = v169
		v177 = v170
		v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1, 1))))
		v182 = v178<<(uint(int32(8))%32) + v175
		v183 = v176
		v184 = v177
		v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
		v187 = v182 + v185
		v188 = v183
		v189 = v184
	case 5:
		v152 = v124
		v153 = v114
		v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 5, 1))))
		v158 = v152
		v159 = v154<<(uint(int32(8))%32) + v153
		v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 1))))
		v162 = v158
		v163 = v159 + v160
		v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 3, 1))))
		v168 = v164<<(uint(int32(24))%32) + v112
		v169 = v162
		v170 = v163
		v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 2, 1))))
		v175 = v171<<(uint(int32(16))%32) + v168
		v176 = v169
		v177 = v170
		v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1, 1))))
		v182 = v178<<(uint(int32(8))%32) + v175
		v183 = v176
		v184 = v177
		v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
		v187 = v182 + v185
		v188 = v183
		v189 = v184
	case 6:
		v146 = v124
		v147 = v114
		v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 6, 1))))
		v152 = v146
		v153 = v148<<(uint(int32(16))%32) + v147
		v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 5, 1))))
		v158 = v152
		v159 = v154<<(uint(int32(8))%32) + v153
		v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 1))))
		v162 = v158
		v163 = v159 + v160
		v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 3, 1))))
		v168 = v164<<(uint(int32(24))%32) + v112
		v169 = v162
		v170 = v163
		v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 2, 1))))
		v175 = v171<<(uint(int32(16))%32) + v168
		v176 = v169
		v177 = v170
		v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1, 1))))
		v182 = v178<<(uint(int32(8))%32) + v175
		v183 = v176
		v184 = v177
		v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
		v187 = v182 + v185
		v188 = v183
		v189 = v184
	case 7:
		v141 = v124
		v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 7, 1))))
		v146 = v141
		v147 = v142<<(uint(int32(24))%32) + v114
		v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 6, 1))))
		v152 = v146
		v153 = v148<<(uint(int32(16))%32) + v147
		v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 5, 1))))
		v158 = v152
		v159 = v154<<(uint(int32(8))%32) + v153
		v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 1))))
		v162 = v158
		v163 = v159 + v160
		v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 3, 1))))
		v168 = v164<<(uint(int32(24))%32) + v112
		v169 = v162
		v170 = v163
		v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 2, 1))))
		v175 = v171<<(uint(int32(16))%32) + v168
		v176 = v169
		v177 = v170
		v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1, 1))))
		v182 = v178<<(uint(int32(8))%32) + v175
		v183 = v176
		v184 = v177
		v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
		v187 = v182 + v185
		v188 = v183
		v189 = v184
	case 8:
		v136 = v124
		v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 1))))
		v141 = v137<<(uint(int32(8))%32) + v136
		v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 7, 1))))
		v146 = v141
		v147 = v142<<(uint(int32(24))%32) + v114
		v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 6, 1))))
		v152 = v146
		v153 = v148<<(uint(int32(16))%32) + v147
		v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 5, 1))))
		v158 = v152
		v159 = v154<<(uint(int32(8))%32) + v153
		v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 1))))
		v162 = v158
		v163 = v159 + v160
		v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 3, 1))))
		v168 = v164<<(uint(int32(24))%32) + v112
		v169 = v162
		v170 = v163
		v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 2, 1))))
		v175 = v171<<(uint(int32(16))%32) + v168
		v176 = v169
		v177 = v170
		v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1, 1))))
		v182 = v178<<(uint(int32(8))%32) + v175
		v183 = v176
		v184 = v177
		v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
		v187 = v182 + v185
		v188 = v183
		v189 = v184
	case 9:
		v131 = v124
		v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 9, 1))))
		v136 = v132<<(uint(int32(16))%32) + v131
		v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 1))))
		v141 = v137<<(uint(int32(8))%32) + v136
		v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 7, 1))))
		v146 = v141
		v147 = v142<<(uint(int32(24))%32) + v114
		v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 6, 1))))
		v152 = v146
		v153 = v148<<(uint(int32(16))%32) + v147
		v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 5, 1))))
		v158 = v152
		v159 = v154<<(uint(int32(8))%32) + v153
		v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 1))))
		v162 = v158
		v163 = v159 + v160
		v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 3, 1))))
		v168 = v164<<(uint(int32(24))%32) + v112
		v169 = v162
		v170 = v163
		v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 2, 1))))
		v175 = v171<<(uint(int32(16))%32) + v168
		v176 = v169
		v177 = v170
		v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1, 1))))
		v182 = v178<<(uint(int32(8))%32) + v175
		v183 = v176
		v184 = v177
		v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
		v187 = v182 + v185
		v188 = v183
		v189 = v184
	case 10:
		v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 10, 1))))
		v131 = v127<<(uint(int32(24))%32) + v124
		v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 9, 1))))
		v136 = v132<<(uint(int32(16))%32) + v131
		v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 1))))
		v141 = v137<<(uint(int32(8))%32) + v136
		v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 7, 1))))
		v146 = v141
		v147 = v142<<(uint(int32(24))%32) + v114
		v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 6, 1))))
		v152 = v146
		v153 = v148<<(uint(int32(16))%32) + v147
		v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 5, 1))))
		v158 = v152
		v159 = v154<<(uint(int32(8))%32) + v153
		v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 1))))
		v162 = v158
		v163 = v159 + v160
		v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 3, 1))))
		v168 = v164<<(uint(int32(24))%32) + v112
		v169 = v162
		v170 = v163
		v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 2, 1))))
		v175 = v171<<(uint(int32(16))%32) + v168
		v176 = v169
		v177 = v170
		v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1, 1))))
		v182 = v178<<(uint(int32(8))%32) + v175
		v183 = v176
		v184 = v177
		v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
		v187 = v182 + v185
		v188 = v183
		v189 = v184
	default:
		v187 = v112
		v188 = v124
		v189 = v114
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4))) = l1
	v194 = int32(13)
	v196 = v187 - (v188 + v189) ^ int32(base.Ui32(v188)>>(uint(v194)%32))
	v201 = v189 - (v196 + v188) ^ v196<<(uint(int32(8))%32)
	v206 = v188 - (v196 + v201) ^ int32(base.Ui32(v201)>>(uint(v194)%32))
	v211 = v196 - (v201 + v206) ^ int32(base.Ui32(v206)>>(uint(int32(12))%32))
	v216 = v201 - (v211 + v206) ^ v211<<(uint(int32(16))%32)
	v221 = v206 - (v211 + v216) ^ int32(base.Ui32(v216)>>(uint(int32(5))%32))
	v226 = v211 - (v216 + v221) ^ int32(base.Ui32(v221)>>(uint(int32(3))%32))
	v231 = v216 - (v226 + v221) ^ v226<<(uint(int32(10))%32)
	v236 = v221 - (v226 + v231) ^ int32(base.Ui32(v231)>>(uint(int32(15))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4))) = v236
	v239 = v16 + int32(27412844)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412828, 0, 4)))
	if v241 == int32(0) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 8))) = int64(0)
		v248 = F___wrap_calloc(m, int32(1), int32(44))
		mBase = m.M
		v249 = m.ExcPending
		if v249 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v248
			if v248 == int32(0) {
				F_exit(m, int32(-1))
				mBase = m.M
				v480 = m.ExcPending
				if v480 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 20, 4))) = int32(12)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 8))) = int64(21474836512)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 16, 4))) = v239
				v260 = F___wrap_calloc(m, int32(1), int32(384))
				mBase = m.M
				v261 = m.ExcPending
				if v261 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 40, 4))) = int32(-1609490463)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = v260
					if v260 == int32(0) {
						F_exit(m, int32(-1))
						mBase = m.M
						v483 = m.ExcPending
						if v483 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412828, 0, 4))) = v24
						v283 = v248
						v284 = v260
						v285 = int32(32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = int32(0)
						v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 4)))
						v289 = int32(1)
						v290 = v288 + v289
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 4))) = v290
						v297 = v284 + (v285-v289)&v236*int32(12)
						v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4))) = v298
						v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 4, 4)))
						v302 = v300 + v289
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 4, 4))) = v302
						if v298 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 12, 4))) = v239
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 4))) = v239
						v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 8, 4)))
						v307 = int32(10)
						if base.Ui32(v302) < base.Ui32(v306*v307+v307) {
							return
						} else {
							v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 36, 4)))
							if v312 != 0 {
								return
							} else {
								v316 = F___wrap_calloc(m, int32(1), v285*int32(24))
								mBase = m.M
								v317 = m.ExcPending
								if v317 != 0 {
									return
								} else {
									if v316 == int32(0) {
										F_exit(m, int32(-1))
										mBase = m.M
										v486 = m.ExcPending
										if v486 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v320 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 28, 4))) = v320
										v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4)))
										v323 = int32(1)
										v329 = v285<<(uint(v323)%32) - v323
										v333 = int32(base.Ui32(v290)>>(uint(v322+v323)%32)) + base.B2i32(v329&v290 != v320)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 24, 4))) = v333
										if v285 != 0 {
											v343 = int32(0)
											v348 = int32(0)
											for {
												v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284+v348*int32(12))), 0, 4)))
												if v353 != 0 {
													v354 = v353
													v361 = v343
													for {
														v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 28, 4)))
														v372 = v316 + v368&v329*int32(12)
														v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 4, 4)))
														v375 = v373 + int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 4, 4))) = v375
														v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 16, 4)))
														if base.Ui32(v375) <= base.Ui32(v333) {
															v388 = v361
														} else {
															v380 = v361 + int32(1)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 28, 4))) = v380
															v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 8, 4)))
															if base.Ui32(v375) <= base.Ui32(v382*v333) {
																v388 = v380
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 8, 4))) = v382 + int32(1)
																v388 = v380
															}
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 12, 4))) = int32(0)
														v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 16, 4))) = v392
														if v392 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 12, 4))) = v354
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4))) = v354
														if v377 != 0 {
															v354 = v377
															v361 = v388
															continue
														} else {
															break
														}
														break
													}
													v403 = v388
												} else {
													v403 = v343
												}
												v411 = v348 + int32(1)
												if v411 != v285 {
													v343 = v403
													v348 = v411
													continue
												} else {
													break
												}
												break
											}
										} else {
										}
										if v284 == int32(0) {
										} else {
											v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v430 == int32(0) {
											} else {
												v434 = F_malloc_usable_size(m, v284)
												mBase = m.M
												v437 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v434))
											}
										}
										F_dlfree(m, v284)
										mBase = m.M
										v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4))) = v316
										v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 4, 4)))
										v442 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 4, 4))) = v441 << (uint(v442) % 32)
										v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 8, 4))) = v445 + v442
										v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 28, 4)))
										v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 12, 4)))
										if base.Ui32(v449) <= base.Ui32(int32(base.Ui32(v450)>>(uint(v442)%32))) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 32, 4))) = int32(0)
											return
										} else {
											v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 32, 4)))
											v458 = v456 + int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 32, 4))) = v458
											if base.Ui32(v458) < base.Ui32(int32(2)) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 36, 4))) = int32(1)
											}
											return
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
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4))) = int32(0)
		v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v272
		v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 8, 4))) = v24
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4))) = v239
		v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v274 - v277
		v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
		v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
		v283 = v272
		v284 = v280
		v285 = v281
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = int32(0)
		v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 4)))
		v289 = int32(1)
		v290 = v288 + v289
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 4))) = v290
		v297 = v284 + (v285-v289)&v236*int32(12)
		v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4))) = v298
		v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 4, 4)))
		v302 = v300 + v289
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 4, 4))) = v302
		if v298 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 12, 4))) = v239
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 4))) = v239
		v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 8, 4)))
		v307 = int32(10)
		if base.Ui32(v302) < base.Ui32(v306*v307+v307) {
			return
		} else {
			v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 36, 4)))
			if v312 != 0 {
				return
			} else {
				v316 = F___wrap_calloc(m, int32(1), v285*int32(24))
				mBase = m.M
				v317 = m.ExcPending
				if v317 != 0 {
					return
				} else {
					if v316 == int32(0) {
						F_exit(m, int32(-1))
						mBase = m.M
						v486 = m.ExcPending
						if v486 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v320 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 28, 4))) = v320
						v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4)))
						v323 = int32(1)
						v329 = v285<<(uint(v323)%32) - v323
						v333 = int32(base.Ui32(v290)>>(uint(v322+v323)%32)) + base.B2i32(v329&v290 != v320)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 24, 4))) = v333
						if v285 != 0 {
							v343 = int32(0)
							v348 = int32(0)
							for {
								v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284+v348*int32(12))), 0, 4)))
								if v353 != 0 {
									v354 = v353
									v361 = v343
									for {
										v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 28, 4)))
										v372 = v316 + v368&v329*int32(12)
										v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 4, 4)))
										v375 = v373 + int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 4, 4))) = v375
										v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 16, 4)))
										if base.Ui32(v375) <= base.Ui32(v333) {
											v388 = v361
										} else {
											v380 = v361 + int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 28, 4))) = v380
											v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 8, 4)))
											if base.Ui32(v375) <= base.Ui32(v382*v333) {
												v388 = v380
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 8, 4))) = v382 + int32(1)
												v388 = v380
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 12, 4))) = int32(0)
										v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 16, 4))) = v392
										if v392 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 12, 4))) = v354
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4))) = v354
										if v377 != 0 {
											v354 = v377
											v361 = v388
											continue
										} else {
											break
										}
										break
									}
									v403 = v388
								} else {
									v403 = v343
								}
								v411 = v348 + int32(1)
								if v411 != v285 {
									v343 = v403
									v348 = v411
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						if v284 == int32(0) {
						} else {
							v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v430 == int32(0) {
							} else {
								v434 = F_malloc_usable_size(m, v284)
								mBase = m.M
								v437 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v434))
							}
						}
						F_dlfree(m, v284)
						mBase = m.M
						v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4))) = v316
						v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 4, 4)))
						v442 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 4, 4))) = v441 << (uint(v442) % 32)
						v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 8, 4))) = v445 + v442
						v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 28, 4)))
						v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 12, 4)))
						if base.Ui32(v449) <= base.Ui32(int32(base.Ui32(v450)>>(uint(v442)%32))) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 32, 4))) = int32(0)
							return
						} else {
							v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 32, 4)))
							v458 = v456 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 32, 4))) = v458
							if base.Ui32(v458) < base.Ui32(int32(2)) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 36, 4))) = int32(1)
							}
							return
						}
					}
				}
			}
		}
	}
}
func F_adler32(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v415 int32
	_ = v415
	var v423 int32
	_ = v423
	v9 = l0 & int32(65535)
	v11 = int32(base.Ui32(l0) >> (uint(int32(16)) % 32))
	if l2 == int32(1) {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v15 = v9 + v14
		if base.Ui32(int32(65520)) < base.Ui32(v15) {
			v20 = v15 - int32(65521)
		} else {
			v20 = v15
		}
		v21 = v20 + v11
		v23 = v21 << (uint(int32(16)) % 32)
		if base.Ui32(int32(65520)) < base.Ui32(v21) {
			v28 = v23 + int32(983040)
		} else {
			v28 = v23
		}
		v423 = v28 | v20
	} else {
		if l1 != 0 {
			if base.Ui32(int32(16)) <= base.Ui32(l2) {
				if base.Ui32(int32(5552)) <= base.Ui32(l2) {
					v35 = l1
					v36 = l2
					v37 = v9
					v38 = v11
					for {
						v45 = v37
						v46 = v38
						v47 = int32(0)
						for {
							v49 = v35 + v47
							v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
							v51 = v45 + v50
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(1))), 0, 1))))
							v56 = v51 + v55
							v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(2))), 0, 1))))
							v61 = v56 + v60
							v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(3))), 0, 1))))
							v66 = v61 + v65
							v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(4))), 0, 1))))
							v71 = v66 + v70
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(5))), 0, 1))))
							v76 = v71 + v75
							v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(6))), 0, 1))))
							v81 = v76 + v80
							v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(7))), 0, 1))))
							v86 = v81 + v85
							v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(8))), 0, 1))))
							v91 = v86 + v90
							v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(9))), 0, 1))))
							v96 = v91 + v95
							v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(10))), 0, 1))))
							v101 = v96 + v100
							v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(11))), 0, 1))))
							v106 = v101 + v105
							v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(12))), 0, 1))))
							v111 = v106 + v110
							v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(13))), 0, 1))))
							v116 = v111 + v115
							v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(14))), 0, 1))))
							v121 = v116 + v120
							v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(15))), 0, 1))))
							v126 = v121 + v125
							v127 = v51 + v46 + v56 + v61 + v66 + v71 + v76 + v81 + v86 + v91 + v96 + v101 + v106 + v111 + v116 + v121 + v126
							v129 = v47 + int32(16)
							if v129 != int32(5552) {
								v45 = v126
								v46 = v127
								v47 = v129
								continue
							} else {
								break
							}
							break
						}
						v132 = int32(65521)
						v133 = base.I32_rem_u_s(v127, v132)
						v135 = base.I32_rem_u_s(v126, v132)
						v136 = int32(5552)
						v137 = v35 + v136
						v139 = v36 - v136
						if base.Ui32(int32(5551)) < base.Ui32(v139) {
							v35 = v137
							v36 = v139
							v37 = v135
							v38 = v133
							continue
						} else {
							break
						}
						break
					}
					if v139 == int32(0) {
						v400 = v135
						v401 = v133
					} else {
						if base.Ui32(v139) < base.Ui32(int32(16)) {
							v247 = v137
							v248 = v139
							v249 = v135
							v250 = v133
							v254 = v248 & int32(3)
							if v254 != 0 {
								v332 = v248
								v333 = v247
								v335 = v249
								v336 = v250
								v337 = v254
								for {
									v339 = int32(1)
									v340 = v333 + v339
									v342 = v332 - v339
									v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
									v344 = v335 + v343
									v345 = v344 + v336
									v347 = v337 - v339
									if v347 != 0 {
										v332 = v342
										v333 = v340
										v335 = v344
										v336 = v345
										v337 = v347
										continue
									} else {
										break
									}
									break
								}
								v348 = v342
								v349 = v340
								v351 = v344
								v352 = v345
							} else {
								v348 = v248
								v349 = v247
								v351 = v249
								v352 = v250
							}
							if base.Ui32(v248) < base.Ui32(int32(4)) {
								v389 = v351
								v390 = v352
							} else {
								v357 = v348
								v358 = v349
								v360 = v351
								v361 = v352
								for {
									v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 1))))
									v365 = v360 + v364
									v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+int32(1))), 0, 1))))
									v369 = v365 + v368
									v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+int32(2))), 0, 1))))
									v373 = v369 + v372
									v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+int32(3))), 0, 1))))
									v377 = v373 + v376
									v381 = v377 + (v373 + (v369 + (v361 + v365)))
									v382 = int32(4)
									v385 = v357 - v382
									if v385 != 0 {
										v357 = v385
										v358 = v358 + v382
										v360 = v377
										v361 = v381
										continue
									} else {
										break
									}
									break
								}
								v389 = v377
								v390 = v381
							}
						} else {
							v147 = v137
							v148 = v139
							v149 = v135
							v150 = v133
							v154 = v147
							v155 = v148
							v156 = v149
							v157 = v150
							for {
								v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
								v161 = v156 + v160
								v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(1))), 0, 1))))
								v166 = v161 + v165
								v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(2))), 0, 1))))
								v171 = v166 + v170
								v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(3))), 0, 1))))
								v176 = v171 + v175
								v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(4))), 0, 1))))
								v181 = v176 + v180
								v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(5))), 0, 1))))
								v186 = v181 + v185
								v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(6))), 0, 1))))
								v191 = v186 + v190
								v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(7))), 0, 1))))
								v196 = v191 + v195
								v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(8))), 0, 1))))
								v201 = v196 + v200
								v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(9))), 0, 1))))
								v206 = v201 + v205
								v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(10))), 0, 1))))
								v211 = v206 + v210
								v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(11))), 0, 1))))
								v216 = v211 + v215
								v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(12))), 0, 1))))
								v221 = v216 + v220
								v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(13))), 0, 1))))
								v226 = v221 + v225
								v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(14))), 0, 1))))
								v231 = v226 + v230
								v233 = int32(15)
								v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v233)), 0, 1))))
								v236 = v231 + v235
								v237 = v161 + v157 + v166 + v171 + v176 + v181 + v186 + v191 + v196 + v201 + v206 + v211 + v216 + v221 + v226 + v231 + v236
								v238 = int32(16)
								v239 = v154 + v238
								v241 = v155 - v238
								if base.Ui32(v233) < base.Ui32(v241) {
									v154 = v239
									v155 = v241
									v156 = v236
									v157 = v237
									continue
								} else {
									break
								}
								break
							}
							if v241 == int32(0) {
								v389 = v236
								v390 = v237
							} else {
								v247 = v239
								v248 = v241
								v249 = v236
								v250 = v237
								v254 = v248 & int32(3)
								if v254 != 0 {
									v332 = v248
									v333 = v247
									v335 = v249
									v336 = v250
									v337 = v254
									for {
										v339 = int32(1)
										v340 = v333 + v339
										v342 = v332 - v339
										v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
										v344 = v335 + v343
										v345 = v344 + v336
										v347 = v337 - v339
										if v347 != 0 {
											v332 = v342
											v333 = v340
											v335 = v344
											v336 = v345
											v337 = v347
											continue
										} else {
											break
										}
										break
									}
									v348 = v342
									v349 = v340
									v351 = v344
									v352 = v345
								} else {
									v348 = v248
									v349 = v247
									v351 = v249
									v352 = v250
								}
								if base.Ui32(v248) < base.Ui32(int32(4)) {
									v389 = v351
									v390 = v352
								} else {
									v357 = v348
									v358 = v349
									v360 = v351
									v361 = v352
									for {
										v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 1))))
										v365 = v360 + v364
										v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+int32(1))), 0, 1))))
										v369 = v365 + v368
										v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+int32(2))), 0, 1))))
										v373 = v369 + v372
										v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+int32(3))), 0, 1))))
										v377 = v373 + v376
										v381 = v377 + (v373 + (v369 + (v361 + v365)))
										v382 = int32(4)
										v385 = v357 - v382
										if v385 != 0 {
											v357 = v385
											v358 = v358 + v382
											v360 = v377
											v361 = v381
											continue
										} else {
											break
										}
										break
									}
									v389 = v377
									v390 = v381
								}
							}
						}
						v393 = int32(65521)
						v394 = base.I32_rem_u_s(v390, v393)
						v396 = base.I32_rem_u_s(v389, v393)
						v400 = v396
						v401 = v394
					}
				} else {
					v147 = l1
					v148 = l2
					v149 = v9
					v150 = v11
					v154 = v147
					v155 = v148
					v156 = v149
					v157 = v150
					for {
						v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
						v161 = v156 + v160
						v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(1))), 0, 1))))
						v166 = v161 + v165
						v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(2))), 0, 1))))
						v171 = v166 + v170
						v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(3))), 0, 1))))
						v176 = v171 + v175
						v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(4))), 0, 1))))
						v181 = v176 + v180
						v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(5))), 0, 1))))
						v186 = v181 + v185
						v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(6))), 0, 1))))
						v191 = v186 + v190
						v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(7))), 0, 1))))
						v196 = v191 + v195
						v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(8))), 0, 1))))
						v201 = v196 + v200
						v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(9))), 0, 1))))
						v206 = v201 + v205
						v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(10))), 0, 1))))
						v211 = v206 + v210
						v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(11))), 0, 1))))
						v216 = v211 + v215
						v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(12))), 0, 1))))
						v221 = v216 + v220
						v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(13))), 0, 1))))
						v226 = v221 + v225
						v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(14))), 0, 1))))
						v231 = v226 + v230
						v233 = int32(15)
						v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v233)), 0, 1))))
						v236 = v231 + v235
						v237 = v161 + v157 + v166 + v171 + v176 + v181 + v186 + v191 + v196 + v201 + v206 + v211 + v216 + v221 + v226 + v231 + v236
						v238 = int32(16)
						v239 = v154 + v238
						v241 = v155 - v238
						if base.Ui32(v233) < base.Ui32(v241) {
							v154 = v239
							v155 = v241
							v156 = v236
							v157 = v237
							continue
						} else {
							break
						}
						break
					}
					if v241 == int32(0) {
						v389 = v236
						v390 = v237
					} else {
						v247 = v239
						v248 = v241
						v249 = v236
						v250 = v237
						v254 = v248 & int32(3)
						if v254 != 0 {
							v332 = v248
							v333 = v247
							v335 = v249
							v336 = v250
							v337 = v254
							for {
								v339 = int32(1)
								v340 = v333 + v339
								v342 = v332 - v339
								v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
								v344 = v335 + v343
								v345 = v344 + v336
								v347 = v337 - v339
								if v347 != 0 {
									v332 = v342
									v333 = v340
									v335 = v344
									v336 = v345
									v337 = v347
									continue
								} else {
									break
								}
								break
							}
							v348 = v342
							v349 = v340
							v351 = v344
							v352 = v345
						} else {
							v348 = v248
							v349 = v247
							v351 = v249
							v352 = v250
						}
						if base.Ui32(v248) < base.Ui32(int32(4)) {
							v389 = v351
							v390 = v352
						} else {
							v357 = v348
							v358 = v349
							v360 = v351
							v361 = v352
							for {
								v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 1))))
								v365 = v360 + v364
								v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+int32(1))), 0, 1))))
								v369 = v365 + v368
								v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+int32(2))), 0, 1))))
								v373 = v369 + v372
								v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+int32(3))), 0, 1))))
								v377 = v373 + v376
								v381 = v377 + (v373 + (v369 + (v361 + v365)))
								v382 = int32(4)
								v385 = v357 - v382
								if v385 != 0 {
									v357 = v385
									v358 = v358 + v382
									v360 = v377
									v361 = v381
									continue
								} else {
									break
								}
								break
							}
							v389 = v377
							v390 = v381
						}
					}
					v393 = int32(65521)
					v394 = base.I32_rem_u_s(v390, v393)
					v396 = base.I32_rem_u_s(v389, v393)
					v400 = v396
					v401 = v394
				}
				v415 = v401<<(uint(int32(16))%32) | v400
				v423 = v415
			} else {
				if l2 == int32(0) {
					v318 = v9
					v319 = v11
				} else {
					v258 = l2 & int32(3)
					if v258 == int32(0) {
						v277 = l2
						v278 = l1
						v280 = v9
						v281 = v11
					} else {
						v261 = l2
						v262 = l1
						v264 = v9
						v265 = v11
						v266 = v258
						for {
							v268 = int32(1)
							v269 = v262 + v268
							v271 = v261 - v268
							v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 1))))
							v273 = v264 + v272
							v274 = v273 + v265
							v276 = v266 - v268
							if v276 != 0 {
								v261 = v271
								v262 = v269
								v264 = v273
								v265 = v274
								v266 = v276
								continue
							} else {
								break
							}
							break
						}
						v277 = v271
						v278 = v269
						v280 = v273
						v281 = v274
					}
					if base.Ui32(l2) < base.Ui32(int32(4)) {
						v318 = v280
						v319 = v281
					} else {
						v286 = v277
						v287 = v278
						v289 = v280
						v290 = v281
						for {
							v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 1))))
							v294 = v289 + v293
							v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(1))), 0, 1))))
							v298 = v294 + v297
							v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(2))), 0, 1))))
							v302 = v298 + v301
							v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(3))), 0, 1))))
							v306 = v302 + v305
							v310 = v306 + (v302 + (v298 + (v290 + v294)))
							v311 = int32(4)
							v314 = v286 - v311
							if v314 != 0 {
								v286 = v314
								v287 = v287 + v311
								v289 = v306
								v290 = v310
								continue
							} else {
								break
							}
							break
						}
						v318 = v306
						v319 = v310
					}
				}
				v322 = int32(65521)
				v323 = base.I32_rem_u_s(v319, v322)
				if base.Ui32(int32(65520)) < base.Ui32(v318) {
					v330 = v318 - v322
				} else {
					v330 = v318
				}
				v423 = v323<<(uint(int32(16))%32) | v330
			}
		} else {
			v415 = int32(1)
			v423 = v415
		}
	}
	return v423
}
func F_array_item(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v2
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4 - v5
	return v2
}
