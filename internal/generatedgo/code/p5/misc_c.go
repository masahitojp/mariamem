package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_CM_VerifyBuffer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v41 int32
	_ = v41
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97, v97__h uint64
	_, _ = v97, v97__h
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	v6 = int32(0)
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v10 = v8 - int32(1488)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1484, 4))) = v6
	base.MemoryFill(m, v10-int32(-64), v6, int32(1420))
	if l3 == int32(1) {
		v21 = int32(0)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v27 = F_PemToDer(m, l1, l2, v21, v10+int32(1484), v24, v21, v21)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			if v27 != 0 {
				v126 = v27
				F_FreeDecodedCert(m, v10-int32(-64))
				mBase = m.M
				v130 = m.ExcPending
				if v130 != 0 {
					return int32(0)
				} else {
					F_FreeDer(m, v10+int32(1484))
					mBase = m.M
					v134 = m.ExcPending
					if v134 != 0 {
						return int32(0)
					} else {
						m.G0 = v10 + int32(1488)
						v138 = int32(1)
						if base.Ui32(v126) <= base.Ui32(v138) {
							v141 = v138
						} else {
							v141 = v126
						}
						return v141
					}
				}
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1484, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
				v34 = v33
				v35 = v32
				v38 = v10 - int32(-64)
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				v40, v40__h = 0x0, 0x0
				if v38 != 0 {
					v41 = int32(0)
					base.MemoryFill(m, v38, v41, int32(1420))
					v44, v44__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v38, int32(1272), v44, v44__h)
					v47 = int32(12)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1148, 1))) = uint8(v47)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1136, 1))) = uint8(v47)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1124, 1))) = uint8(v47)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1112, 1))) = uint8(v47)
					v55 = int32(19)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1100, 1))) = uint8(v55)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1088, 1))) = uint8(v47)
					v59 = int32(127)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1006, 2))) = uint16(v59)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 856, 4))) = v39
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 852, 4))) = v35
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 844, 4))) = v34
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 116, 1))) = uint8(v47)
					base.Simd_p_v128_store(m, v38, int32(1256), v40, v40__h)
					base.Simd_p_v128_store(m, v38, int32(1288), v40, v40__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1304, 4))) = v41
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1252, 4))) = v39
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1276, 4))) = int32(-2)
				} else {
				}
				v77 = int32(0)
				v80 = F_ParseCertRelative(m, v10-int32(-64), v77, int32(1), l0, v77)
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
					return int32(0)
				} else {
					if v80 != 0 {
						v93 = v80
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
						if v94 == int32(0) {
							v126 = v93
							F_FreeDecodedCert(m, v10-int32(-64))
							mBase = m.M
							v130 = m.ExcPending
							if v130 != 0 {
								return int32(0)
							} else {
								F_FreeDer(m, v10+int32(1484))
								mBase = m.M
								v134 = m.ExcPending
								if v134 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(1488)
									v138 = int32(1)
									if base.Ui32(v126) <= base.Ui32(v138) {
										v141 = v138
									} else {
										v141 = v126
									}
									return v141
								}
							}
						} else {
							v97, v97__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v10, int32(24), v97, v97__h)
							v100 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v100
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(0)
							base.Simd_p_v128_store(m, v10, int32(40), v7, v7__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = int32(1)
							v108 = int32(4)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 58, 1))) = uint8(v108)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v35
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v34
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v10 + int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v10 - int32(-64)
							if l4 != 0 {
								v119 = l4
							} else {
								v119 = v93
							}
							v122 = F_DoVerifyCallback(m, l0, v100, v119, v10+int32(16))
							mBase = m.M
							v123 = m.ExcPending
							if v123 != 0 {
								return int32(0)
							} else {
								v126 = v122
								F_FreeDecodedCert(m, v10-int32(-64))
								mBase = m.M
								v130 = m.ExcPending
								if v130 != 0 {
									return int32(0)
								} else {
									F_FreeDer(m, v10+int32(1484))
									mBase = m.M
									v134 = m.ExcPending
									if v134 != 0 {
										return int32(0)
									} else {
										m.G0 = v10 + int32(1488)
										v138 = int32(1)
										if base.Ui32(v126) <= base.Ui32(v138) {
											v141 = v138
										} else {
											v141 = v126
										}
										return v141
									}
								}
							}
						}
					} else {
						v82 = int32(0)
						v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
						if v83&int32(1) == v82 {
							v93 = v82
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
							if v94 == int32(0) {
								v126 = v93
								F_FreeDecodedCert(m, v10-int32(-64))
								mBase = m.M
								v130 = m.ExcPending
								if v130 != 0 {
									return int32(0)
								} else {
									F_FreeDer(m, v10+int32(1484))
									mBase = m.M
									v134 = m.ExcPending
									if v134 != 0 {
										return int32(0)
									} else {
										m.G0 = v10 + int32(1488)
										v138 = int32(1)
										if base.Ui32(v126) <= base.Ui32(v138) {
											v141 = v138
										} else {
											v141 = v126
										}
										return v141
									}
								}
							} else {
								v97, v97__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v10, int32(24), v97, v97__h)
								v100 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v100
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(0)
								base.Simd_p_v128_store(m, v10, int32(40), v7, v7__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = int32(1)
								v108 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 58, 1))) = uint8(v108)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v35
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v34
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v10 + int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v10 - int32(-64)
								if l4 != 0 {
									v119 = l4
								} else {
									v119 = v93
								}
								v122 = F_DoVerifyCallback(m, l0, v100, v119, v10+int32(16))
								mBase = m.M
								v123 = m.ExcPending
								if v123 != 0 {
									return int32(0)
								} else {
									v126 = v122
									F_FreeDecodedCert(m, v10-int32(-64))
									mBase = m.M
									v130 = m.ExcPending
									if v130 != 0 {
										return int32(0)
									} else {
										F_FreeDer(m, v10+int32(1484))
										mBase = m.M
										v134 = m.ExcPending
										if v134 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(1488)
											v138 = int32(1)
											if base.Ui32(v126) <= base.Ui32(v138) {
												v141 = v138
											} else {
												v141 = v126
											}
											return v141
										}
									}
								}
							}
						} else {
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							v91 = F_CheckCertCRL(m, v88, v10-int32(-64))
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
								return int32(0)
							} else {
								v93 = v91
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
								if v94 == int32(0) {
									v126 = v93
									F_FreeDecodedCert(m, v10-int32(-64))
									mBase = m.M
									v130 = m.ExcPending
									if v130 != 0 {
										return int32(0)
									} else {
										F_FreeDer(m, v10+int32(1484))
										mBase = m.M
										v134 = m.ExcPending
										if v134 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(1488)
											v138 = int32(1)
											if base.Ui32(v126) <= base.Ui32(v138) {
												v141 = v138
											} else {
												v141 = v126
											}
											return v141
										}
									}
								} else {
									v97, v97__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v10, int32(24), v97, v97__h)
									v100 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v100
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(0)
									base.Simd_p_v128_store(m, v10, int32(40), v7, v7__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = int32(1)
									v108 = int32(4)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 58, 1))) = uint8(v108)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v35
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v34
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v10 + int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v10 - int32(-64)
									if l4 != 0 {
										v119 = l4
									} else {
										v119 = v93
									}
									v122 = F_DoVerifyCallback(m, l0, v100, v119, v10+int32(16))
									mBase = m.M
									v123 = m.ExcPending
									if v123 != 0 {
										return int32(0)
									} else {
										v126 = v122
										F_FreeDecodedCert(m, v10-int32(-64))
										mBase = m.M
										v130 = m.ExcPending
										if v130 != 0 {
											return int32(0)
										} else {
											F_FreeDer(m, v10+int32(1484))
											mBase = m.M
											v134 = m.ExcPending
											if v134 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(1488)
												v138 = int32(1)
												if base.Ui32(v126) <= base.Ui32(v138) {
													v141 = v138
												} else {
													v141 = v126
												}
												return v141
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
		v34 = l1
		v35 = l2
		v38 = v10 - int32(-64)
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v40, v40__h = 0x0, 0x0
		if v38 != 0 {
			v41 = int32(0)
			base.MemoryFill(m, v38, v41, int32(1420))
			v44, v44__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v38, int32(1272), v44, v44__h)
			v47 = int32(12)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1148, 1))) = uint8(v47)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1136, 1))) = uint8(v47)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1124, 1))) = uint8(v47)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1112, 1))) = uint8(v47)
			v55 = int32(19)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1100, 1))) = uint8(v55)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1088, 1))) = uint8(v47)
			v59 = int32(127)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1006, 2))) = uint16(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 856, 4))) = v39
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 852, 4))) = v35
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 844, 4))) = v34
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 116, 1))) = uint8(v47)
			base.Simd_p_v128_store(m, v38, int32(1256), v40, v40__h)
			base.Simd_p_v128_store(m, v38, int32(1288), v40, v40__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1304, 4))) = v41
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1252, 4))) = v39
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1276, 4))) = int32(-2)
		} else {
		}
		v77 = int32(0)
		v80 = F_ParseCertRelative(m, v10-int32(-64), v77, int32(1), l0, v77)
		mBase = m.M
		v81 = m.ExcPending
		if v81 != 0 {
			return int32(0)
		} else {
			if v80 != 0 {
				v93 = v80
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
				if v94 == int32(0) {
					v126 = v93
					F_FreeDecodedCert(m, v10-int32(-64))
					mBase = m.M
					v130 = m.ExcPending
					if v130 != 0 {
						return int32(0)
					} else {
						F_FreeDer(m, v10+int32(1484))
						mBase = m.M
						v134 = m.ExcPending
						if v134 != 0 {
							return int32(0)
						} else {
							m.G0 = v10 + int32(1488)
							v138 = int32(1)
							if base.Ui32(v126) <= base.Ui32(v138) {
								v141 = v138
							} else {
								v141 = v126
							}
							return v141
						}
					}
				} else {
					v97, v97__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v10, int32(24), v97, v97__h)
					v100 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v100
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(0)
					base.Simd_p_v128_store(m, v10, int32(40), v7, v7__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = int32(1)
					v108 = int32(4)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 58, 1))) = uint8(v108)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v35
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v34
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v10 + int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v10 - int32(-64)
					if l4 != 0 {
						v119 = l4
					} else {
						v119 = v93
					}
					v122 = F_DoVerifyCallback(m, l0, v100, v119, v10+int32(16))
					mBase = m.M
					v123 = m.ExcPending
					if v123 != 0 {
						return int32(0)
					} else {
						v126 = v122
						F_FreeDecodedCert(m, v10-int32(-64))
						mBase = m.M
						v130 = m.ExcPending
						if v130 != 0 {
							return int32(0)
						} else {
							F_FreeDer(m, v10+int32(1484))
							mBase = m.M
							v134 = m.ExcPending
							if v134 != 0 {
								return int32(0)
							} else {
								m.G0 = v10 + int32(1488)
								v138 = int32(1)
								if base.Ui32(v126) <= base.Ui32(v138) {
									v141 = v138
								} else {
									v141 = v126
								}
								return v141
							}
						}
					}
				}
			} else {
				v82 = int32(0)
				v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
				if v83&int32(1) == v82 {
					v93 = v82
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
					if v94 == int32(0) {
						v126 = v93
						F_FreeDecodedCert(m, v10-int32(-64))
						mBase = m.M
						v130 = m.ExcPending
						if v130 != 0 {
							return int32(0)
						} else {
							F_FreeDer(m, v10+int32(1484))
							mBase = m.M
							v134 = m.ExcPending
							if v134 != 0 {
								return int32(0)
							} else {
								m.G0 = v10 + int32(1488)
								v138 = int32(1)
								if base.Ui32(v126) <= base.Ui32(v138) {
									v141 = v138
								} else {
									v141 = v126
								}
								return v141
							}
						}
					} else {
						v97, v97__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v10, int32(24), v97, v97__h)
						v100 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v100
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(0)
						base.Simd_p_v128_store(m, v10, int32(40), v7, v7__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = int32(1)
						v108 = int32(4)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 58, 1))) = uint8(v108)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v35
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v34
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v10 + int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v10 - int32(-64)
						if l4 != 0 {
							v119 = l4
						} else {
							v119 = v93
						}
						v122 = F_DoVerifyCallback(m, l0, v100, v119, v10+int32(16))
						mBase = m.M
						v123 = m.ExcPending
						if v123 != 0 {
							return int32(0)
						} else {
							v126 = v122
							F_FreeDecodedCert(m, v10-int32(-64))
							mBase = m.M
							v130 = m.ExcPending
							if v130 != 0 {
								return int32(0)
							} else {
								F_FreeDer(m, v10+int32(1484))
								mBase = m.M
								v134 = m.ExcPending
								if v134 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(1488)
									v138 = int32(1)
									if base.Ui32(v126) <= base.Ui32(v138) {
										v141 = v138
									} else {
										v141 = v126
									}
									return v141
								}
							}
						}
					}
				} else {
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v91 = F_CheckCertCRL(m, v88, v10-int32(-64))
					mBase = m.M
					v92 = m.ExcPending
					if v92 != 0 {
						return int32(0)
					} else {
						v93 = v91
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
						if v94 == int32(0) {
							v126 = v93
							F_FreeDecodedCert(m, v10-int32(-64))
							mBase = m.M
							v130 = m.ExcPending
							if v130 != 0 {
								return int32(0)
							} else {
								F_FreeDer(m, v10+int32(1484))
								mBase = m.M
								v134 = m.ExcPending
								if v134 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(1488)
									v138 = int32(1)
									if base.Ui32(v126) <= base.Ui32(v138) {
										v141 = v138
									} else {
										v141 = v126
									}
									return v141
								}
							}
						} else {
							v97, v97__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v10, int32(24), v97, v97__h)
							v100 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v100
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(0)
							base.Simd_p_v128_store(m, v10, int32(40), v7, v7__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = int32(1)
							v108 = int32(4)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 58, 1))) = uint8(v108)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v35
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v34
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v10 + int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v10 - int32(-64)
							if l4 != 0 {
								v119 = l4
							} else {
								v119 = v93
							}
							v122 = F_DoVerifyCallback(m, l0, v100, v119, v10+int32(16))
							mBase = m.M
							v123 = m.ExcPending
							if v123 != 0 {
								return int32(0)
							} else {
								v126 = v122
								F_FreeDecodedCert(m, v10-int32(-64))
								mBase = m.M
								v130 = m.ExcPending
								if v130 != 0 {
									return int32(0)
								} else {
									F_FreeDer(m, v10+int32(1484))
									mBase = m.M
									v134 = m.ExcPending
									if v134 != 0 {
										return int32(0)
									} else {
										m.G0 = v10 + int32(1488)
										v138 = int32(1)
										if base.Ui32(v126) <= base.Ui32(v138) {
											v141 = v138
										} else {
											v141 = v126
										}
										return v141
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
func F_ChachaAEADDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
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
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int64
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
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
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161, v161__h uint64
	_, _ = v161, v161__h
	var v163, v163__h uint64
	_, _ = v163, v163__h
	var v164, v164__h uint64
	_, _ = v164, v164__h
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v263 int64
	_ = v263
	var v264 int64
	_ = v264
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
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
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v412 int64
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v448 int64
	_ = v448
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v529 int32
	_ = v529
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v548 int32
	_ = v548
	var v553 int32
	_ = v553
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v572 int32
	_ = v572
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v600 int32
	_ = v600
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v615 int32
	_ = v615
	var v619 int32
	_ = v619
	var v625 int32
	_ = v625
	var v631 int32
	_ = v631
	var v637 int32
	_ = v637
	var v638, v638__h uint64
	_, _ = v638, v638__h
	var v641 int32
	_ = v641
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v663 int32
	_ = v663
	var v667 int32
	_ = v667
	var v674 int32
	_ = v674
	var v679 int32
	_ = v679
	var v686 int32
	_ = v686
	var v691 int32
	_ = v691
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v703 int32
	_ = v703
	var v710 int32
	_ = v710
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v723 int32
	_ = v723
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v738 int32
	_ = v738
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v769 int32
	_ = v769
	var v770 int64
	_ = v770
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v785 int64
	_ = v785
	var v789 int32
	_ = v789
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v815 int32
	_ = v815
	var v822 int32
	_ = v822
	var v827 int32
	_ = v827
	var v834 int32
	_ = v834
	var v839 int32
	_ = v839
	var v846 int32
	_ = v846
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v858 int32
	_ = v858
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v871 int32
	_ = v871
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v886 int32
	_ = v886
	var v895 int32
	_ = v895
	var v902 int32
	_ = v902
	var v907 int32
	_ = v907
	var v914 int32
	_ = v914
	var v919 int32
	_ = v919
	var v926 int32
	_ = v926
	var v928 int32
	_ = v928
	var v931 int32
	_ = v931
	var v938 int32
	_ = v938
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v951 int32
	_ = v951
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v966 int32
	_ = v966
	var v971 int32
	_ = v971
	var v974 int32
	_ = v974
	var v982 int32
	_ = v982
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v993, v993__h uint64
	_, _ = v993, v993__h
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1006, v1006__h uint64
	_, _ = v1006, v1006__h
	var v1007 int32
	_ = v1007
	var v1012 int32
	_ = v1012
	var v1015, v1015__h uint64
	_, _ = v1015, v1015__h
	var v1020 int32
	_ = v1020
	var v1025 int32
	_ = v1025
	var v1029 int32
	_ = v1029
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1062 int32
	_ = v1062
	var v1063 int32
	_ = v1063
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1071 int32
	_ = v1071
	var v1079 int32
	_ = v1079
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1097 int32
	_ = v1097
	var v1100 int32
	_ = v1100
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1132 int32
	_ = v1132
	v11, v11__h = 0x0, 0x0
	v18 = m.G0
	v20 = v18 - int32(80)
	m.G0 = v20
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
	if base.Ui32(l3) < base.Ui32(v23) {
		v1132 = int32(-173)
		m.G0 = v20 + int32(80)
		return v1132
	} else {
		v25, v25__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v20, int32(32), v25, v25__h)
		v28 = int32(0)
		base.Simd_p_v128_store(m, v20, v28, v11, v11__h)
		base.Simd_p_v128_store(m, v20, int32(16), v11, v11__h)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4))) = v28
		v37 = l3 - v23
		v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
		if v39&int32(64) != 0 {
			v51 = v28
			v52 = v28
		} else {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
			v44 = v42 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v44
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4)))
			if v44 != 0 {
				v51 = v42
				v52 = v46
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v46 + int32(1)
				v51 = int32(-1)
				v52 = v46
			}
		}
		v54 = int32(16)
		v57 = int32(-16711936)
		v59 = int32(8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4))) = int32(base.Ui32((v51^base.I32_rotr(v51, v54))&v57)>>(uint(v59)%32)) ^ base.I32_rotr(v51, v59)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4))) = int32(base.Ui32((v52^base.I32_rotr(v52, v54))&v57)>>(uint(v59)%32)) ^ base.I32_rotr(v52, v59)
		v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 485, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 1))) = uint8(v76)
		v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 486, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 73, 2))) = uint16(v78)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 76, 1))) = uint8(v37)
		v82 = int32(base.Ui32(v37) >> (uint(v59) % 32))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 75, 1))) = uint8(v82)
		v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 8))) = v84
		v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		if v86&int32(32768) != 0 {
		} else {
			v90 = l0 + int32(760)
			v92 = v90 & int32(3)
			if v92 == int32(0) {
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4))) = v95
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4))) = v97 ^ base.I32_wrap_i64(v84)
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4))) = v101 ^ base.I32_wrap_i64(int64(base.Ui64(v84)>>(uint(int64(32))%64)))
			} else {
				if v92 != 0 {
					v109 = v20 + int32(48)
					if base.B2i32(base.Ui32(v90) < base.Ui32(v20+int32(60)))&base.B2i32(base.Ui32(v109) < base.Ui32(l0+int32(772))) != 0 {
						v274 = v109
						v275 = v90
						v277 = int32(12)
					} else {
						v263 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
						v264 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8))) = v263 ^ v264
						v274 = v20 + int32(56)
						v275 = l0 + int32(768)
						v277 = int32(4)
					}
					v281 = v277 & int32(3)
					if v281 != 0 {
						v288 = v274
						v289 = v275
						v291 = v281
						for {
							v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
							v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
							v303 = v301 ^ v302
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))) = uint8(v303)
							v305 = int32(1)
							v306 = v288 + v305
							v308 = v289 + v305
							v310 = v291 - v305
							if v310 != 0 {
								v288 = v306
								v289 = v308
								v291 = v310
								continue
							} else {
								break
							}
							break
						}
						v315 = v306
						v316 = v308
						v319 = v277 & int32(12)
					} else {
						v315 = v274
						v316 = v275
						v319 = v277
					}
					if base.Ui32(v277-int32(1)) < base.Ui32(int32(3)) {
					} else {
						v334 = v315
						v335 = v316
						v338 = v319
						for {
							v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 1))))
							v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 1))))
							v349 = v347 ^ v348
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 1))) = uint8(v349)
							v351 = int32(1)
							v352 = v334 + v351
							v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 1))))
							v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+v351)), 0, 1))))
							v357 = v353 ^ v356
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 1))) = uint8(v357)
							v359 = int32(2)
							v360 = v334 + v359
							v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
							v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+v359)), 0, 1))))
							v365 = v361 ^ v364
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))) = uint8(v365)
							v367 = int32(3)
							v368 = v334 + v367
							v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 1))))
							v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+v367)), 0, 1))))
							v373 = v369 ^ v372
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 1))) = uint8(v373)
							v375 = int32(4)
							v380 = v338 - v375
							if v380 != 0 {
								v334 = v334 + v375
								v335 = v335 + v375
								v338 = v380
								continue
							} else {
								break
							}
							break
						}
					}
				} else {
					v112 = v20 + int32(48)
					v116 = l0 + int32(772)
					v118 = l0 + int32(764)
					if base.Ui32(v118) < base.Ui32(v116) {
						v120 = v116
					} else {
						v120 = v118
					}
					v121 = v90 ^ int32(-1) + v120
					if base.Ui32(v121) < base.Ui32(int32(76)) {
						v179 = v112
						v180 = v90
						v196 = v179
						v197 = v180
						for {
							v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
							v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = v209 ^ v210
							v213 = int32(4)
							v216 = v197 + v213
							if base.Ui32(v216) < base.Ui32(v116) {
								v196 = v196 + v213
								v197 = v216
								continue
							} else {
								break
							}
							break
						}
					} else {
						v127 = v121&int32(-4) + int32(4)
						if base.B2i32(base.Ui32(v112) < base.Ui32(v90+v127))&base.B2i32(base.Ui32(v90) < base.Ui32(v127+v112)) != 0 {
							v179 = v112
							v180 = v90
							v196 = v179
							v197 = v180
							for {
								v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
								v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = v209 ^ v210
								v213 = int32(4)
								v216 = v197 + v213
								if base.Ui32(v216) < base.Ui32(v116) {
									v196 = v196 + v213
									v197 = v216
									continue
								} else {
									break
								}
								break
							}
						} else {
							v133 = int32(2)
							v136 = int32(base.Ui32(v121)>>(uint(v133)%32)) + int32(1)
							v138 = v136 & int32(2147483644)
							v140 = v138 << (uint(v133) % 32)
							v150 = v112
							v152 = v90
							v157 = v138
							for {
								v160 = int32(0)
								base.Simd_p_fx40(m, v150, v152)
								v167 = int32(16)
								v172 = v157 - int32(4)
								if v172 != 0 {
									v150 = v150 + v167
									v152 = v152 + v167
									v157 = v172
									continue
								} else {
									break
								}
								break
							}
							if v138 == v136 {
							} else {
								v179 = v140 + v112
								v180 = v90 + v140
								v196 = v179
								v197 = v180
								for {
									v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
									v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = v209 ^ v210
									v213 = int32(4)
									v216 = v197 + v213
									if base.Ui32(v216) < base.Ui32(v116) {
										v196 = v196 + v213
										v197 = v216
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
			}
		}
		v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
		v400 = v20 + int32(48)
		v401 = int32(0)
		v404 = int32(-173)
		if v398 == v401 {
			v417 = v404
		} else {
			if v400 == int32(0) {
				v417 = v404
			} else {
				v409 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 64, 4))) = v409
				v412 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 8)))
				v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 60, 4))) = v413
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 52, 8))) = v412
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 48, 4))) = v401
				v417 = v409
			}
		}
		if v417 != 0 {
			v419 = base.AtomicFence(m)
			base.MemoryFill(m, v20+int32(48), int32(0), int32(12))
			v1127 = base.AtomicFence(m)
			v1132 = v417
			m.G0 = v20 + int32(80)
			return v1132
		} else {
			v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
			v427 = F_wc_Chacha_Process(m, v425, v20, v20, int32(32))
			mBase = m.M
			if v427 != 0 {
				v428 = base.AtomicFence(m)
				base.MemoryFill(m, v20+int32(48), int32(0), int32(12))
				v1126 = base.AtomicFence(m)
				v1132 = v427
				m.G0 = v20 + int32(80)
				return v1132
			} else {
				v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
				v436 = v20 + int32(48)
				v440 = int32(-173)
				if v434 == int32(0) {
					v453 = v440
				} else {
					if v436 == int32(0) {
						v453 = v440
					} else {
						v445 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 64, 4))) = v445
						v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 8)))
						v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 60, 4))) = v449
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 52, 8))) = v448
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 48, 4))) = int32(1)
						v453 = v445
					}
				}
				v455 = base.AtomicFence(m)
				if v453 != 0 {
					base.MemoryFill(m, v20+int32(48), int32(0), int32(12))
					v1120 = base.AtomicFence(m)
					base.Simd_p_v128_store(m, v20, int32(16), v11, v11__h)
					base.Simd_p_v128_store(m, v20, int32(0), v11, v11__h)
					v1125 = base.AtomicFence(m)
					v1132 = v453
					m.G0 = v20 + int32(80)
					return v1132
				} else {
					base.MemoryFill(m, v20+int32(48), int32(0), int32(12))
					v468 = v37 & int32(65535)
					v469 = base.AtomicFence(m)
					v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
					if v470&int32(128) != 0 {
						v479 = m.G0
						v481 = v479 - int32(16)
						m.G0 = v481
						v483 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
						v484 = l3 - v483
						if v484 < int32(0) {
							v520 = int32(-301)
						} else {
							v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
							v490 = F_wc_Poly1305SetKey(m, v488, v20, int32(32))
							mBase = m.M
							if v490 != 0 {
								v520 = v490
							} else {
								v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
								v493 = F_wc_Poly1305Update(m, v491, v20-int32(-64), int32(13))
								mBase = m.M
								if v493 != 0 {
									v520 = v493
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 8, 8))) = int64(0)
									v496 = int32(13)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 8, 1))) = uint8(v496)
									v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
									v499 = int32(8)
									v502 = F_wc_Poly1305Update(m, v498, v481+v499, v499)
									mBase = m.M
									if v502 != 0 {
										v520 = v502
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 8, 8))) = int64(0)
										v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
										v506 = F_wc_Poly1305Update(m, v505, l2, v484)
										mBase = m.M
										if v506 != 0 {
											v520 = v506
										} else {
											v507 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 10, 2))) = uint16(v507)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 8, 1))) = uint8(v484)
											v510 = int32(8)
											v511 = int32(base.Ui32(v484) >> (uint(v510) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 9, 1))) = uint8(v511)
											v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
											v517 = F_wc_Poly1305Update(m, v513, v481+v510, v510)
											mBase = m.M
											if v517 != 0 {
												v520 = v517
											} else {
												v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
												v519 = F_wc_Poly1305Final(m, v518, v20+int32(32))
												mBase = m.M
												v520 = v519
											}
										}
									}
								}
							}
						}
						m.G0 = v481 + int32(16)
						if v520 == int32(0) {
							v895 = base.AtomicFence(m)
							if v20&int32(3) == int32(0) {
								v944 = v20
								v945 = int32(32)
							} else {
								v902 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v902)
								v907 = v20 + int32(1)
								if v907&int32(3) == v902 {
									v944 = v907
									v945 = int32(31)
								} else {
									v914 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))) = uint8(v914)
									v919 = v20 + int32(2)
									if v919&int32(3) == v914 {
										v944 = v919
										v945 = int32(30)
									} else {
										v926 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))) = uint8(v926)
										v928 = int32(3)
										v931 = v20 + v928
										if v931&v928 == v926 {
											v944 = v931
											v945 = int32(29)
										} else {
											v938 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))) = uint8(v938)
											v944 = v20 + int32(4)
											v945 = int32(28)
										}
									}
								}
							}
							if base.Ui32(int32(4)) <= base.Ui32(v945) {
								v951 = v945 & int32(-4)
								if v951 != 0 {
									base.MemoryFill(m, v944, int32(0), v951)
								} else {
								}
								v957 = v944 + v951
								v958 = v945 & int32(3)
							} else {
								v957 = v944
								v958 = v945
							}
							if v958 == int32(0) {
							} else {
								if v958 == int32(0) {
								} else {
									base.MemoryFill(m, v957, int32(0), v958)
								}
							}
							v966 = base.AtomicFence(m)
							v971 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
							if v971 == int32(0) {
								v1118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
								v1119 = F_wc_Chacha_Process(m, v1118, l1, l2, v468)
								mBase = m.M
								v1132 = v1119
								m.G0 = v20 + int32(80)
								return v1132
							} else {
								v974 = int32(0)
								if base.Ui32(int32(4)) <= base.Ui32(v971) {
									v982 = v971 & int32(65532)
									v987 = l2 + v468
									v988 = v20 + int32(32)
									v990 = v982
									v993, v993__h = v11, v11__h
									for {
										v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 0, 4)))
										v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987)), 0, 4)))
										v1006, v1006__h = base.Simd_p_fx235(m, v1000^v1001, v993, v993__h)
										v1007 = int32(4)
										v1012 = v990 - v1007
										if v1012 != 0 {
											v987 = v987 + v1007
											v988 = v988 + v1007
											v990 = v1012
											v993, v993__h = v1006, v1006__h
											continue
										} else {
											break
										}
										break
									}
									v1015, v1015__h = base.Simd_p_fx236(m, v1006, v1006__h)
									__sv1, __sv1__h = base.Simd_p_fx222(m, v1015, v1015__h)
									v1020 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
									if v982 == v971 {
										v1079 = v1020
									} else {
										v1025 = v982
										v1029 = v1020
										v1049 = l2 + (v1025 + v468)
										v1050 = v20 + int32(32) + v1025
										v1052 = v1029
										v1053 = v971 - v1025
										for {
											v1062 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1050)), 0, 1))))
											v1063 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 0, 1))))
											v1065 = v1052 | (v1062 ^ v1063)
											v1066 = int32(1)
											v1071 = v1053 - v1066
											if v1071 != 0 {
												v1049 = v1049 + v1066
												v1050 = v1050 + v1066
												v1052 = v1065
												v1053 = v1071
												continue
											} else {
												break
											}
											break
										}
										v1079 = v1065
									}
								} else {
									v1025 = v974
									v1029 = v974
									v1049 = l2 + (v1025 + v468)
									v1050 = v20 + int32(32) + v1025
									v1052 = v1029
									v1053 = v971 - v1025
									for {
										v1062 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1050)), 0, 1))))
										v1063 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 0, 1))))
										v1065 = v1052 | (v1062 ^ v1063)
										v1066 = int32(1)
										v1071 = v1053 - v1066
										if v1071 != 0 {
											v1049 = v1049 + v1066
											v1050 = v1050 + v1066
											v1052 = v1065
											v1053 = v1071
											continue
										} else {
											break
										}
										break
									}
									v1079 = v1065
								}
								if v1079 == int32(0) {
									v1118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
									v1119 = F_wc_Chacha_Process(m, v1118, l1, l2, v468)
									mBase = m.M
									v1132 = v1119
									m.G0 = v20 + int32(80)
									return v1132
								} else {
									v1091 = int32(-305)
									v1092 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
									if v1092&int32(64) != 0 {
										v1132 = v1091
										m.G0 = v20 + int32(80)
										return v1132
									} else {
										v1097 = F_SendAlert(m, l0, int32(2), int32(20))
										mBase = m.M
										v1100 = m.ExcPending
										if v1100 != 0 {
											return int32(0)
										} else {
											v1132 = v1091
											m.G0 = v20 + int32(80)
											return v1132
										}
									}
								}
							}
						} else {
							v529 = base.AtomicFence(m)
							if v20&int32(3) == int32(0) {
								v578 = v20
								v579 = int32(32)
							} else {
								v536 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v536)
								v541 = v20 + int32(1)
								if v541&int32(3) == v536 {
									v578 = v541
									v579 = int32(31)
								} else {
									v548 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))) = uint8(v548)
									v553 = v20 + int32(2)
									if v553&int32(3) == v548 {
										v578 = v553
										v579 = int32(30)
									} else {
										v560 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))) = uint8(v560)
										v562 = int32(3)
										v565 = v20 + v562
										if v565&v562 == v560 {
											v578 = v565
											v579 = int32(29)
										} else {
											v572 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))) = uint8(v572)
											v578 = v20 + int32(4)
											v579 = int32(28)
										}
									}
								}
							}
							if base.Ui32(int32(4)) <= base.Ui32(v579) {
								v585 = v579 & int32(-4)
								if v585 != 0 {
									base.MemoryFill(m, v578, int32(0), v585)
								} else {
								}
								v591 = v578 + v585
								v592 = v579 & int32(3)
							} else {
								v591 = v578
								v592 = v579
							}
							if v592 == int32(0) {
							} else {
								if v592 == int32(0) {
								} else {
									base.MemoryFill(m, v591, int32(0), v592)
								}
							}
							v600 = base.AtomicFence(m)
							v1132 = v520
							m.G0 = v20 + int32(80)
							return v1132
						}
					} else {
						v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
						v608 = int32(-173)
						if v20 == int32(0) {
							v663 = v608
						} else {
							if v605 == int32(0) {
								v663 = v608
							} else {
								v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 0, 4))) = v615 & int32(67108863)
								v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 4, 4))) = int32(base.Ui32(v619)>>(uint(int32(2))%32)) & int32(67108611)
								v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 6, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 8, 4))) = int32(base.Ui32(v625)>>(uint(int32(4))%32)) & int32(67092735)
								v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 9, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 12, 4))) = int32(base.Ui32(v631)>>(uint(int32(6))%32)) & int32(66076671)
								v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
								v638, v638__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v605, int32(20), v638, v638__h)
								v641 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 36, 4))) = v641
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 16, 4))) = int32(base.Ui32(v637)>>(uint(int32(8))%32)) & int32(1048575)
								v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 40, 4))) = v649
								v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 44, 4))) = v651
								v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 48, 4))) = v653
								v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 76, 1))) = uint8(v641)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 56, 4))) = v641
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 52, 4))) = v655
								v663 = v641
							}
						}
						if v663 != 0 {
							v667 = base.AtomicFence(m)
							if v20&int32(3) == int32(0) {
								v716 = v20
								v717 = int32(32)
							} else {
								v674 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v674)
								v679 = v20 + int32(1)
								if v679&int32(3) == v674 {
									v716 = v679
									v717 = int32(31)
								} else {
									v686 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))) = uint8(v686)
									v691 = v20 + int32(2)
									if v691&int32(3) == v686 {
										v716 = v691
										v717 = int32(30)
									} else {
										v698 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))) = uint8(v698)
										v700 = int32(3)
										v703 = v20 + v700
										if v703&v700 == v698 {
											v716 = v703
											v717 = int32(29)
										} else {
											v710 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))) = uint8(v710)
											v716 = v20 + int32(4)
											v717 = int32(28)
										}
									}
								}
							}
							if base.Ui32(int32(4)) <= base.Ui32(v717) {
								v723 = v717 & int32(-4)
								if v723 != 0 {
									base.MemoryFill(m, v716, int32(0), v723)
								} else {
								}
								v729 = v716 + v723
								v730 = v717 & int32(3)
							} else {
								v729 = v716
								v730 = v717
							}
							if v730 == int32(0) {
							} else {
								if v730 == int32(0) {
								} else {
									base.MemoryFill(m, v729, int32(0), v730)
								}
							}
							v738 = base.AtomicFence(m)
							v1132 = v663
							m.G0 = v20 + int32(80)
							return v1132
						} else {
							v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
							v745 = v20 - int32(-64)
							v746 = int32(13)
							v748 = v20 + int32(32)
							v752 = m.G0
							v754 = v752 - int32(16)
							m.G0 = v754
							v756 = int32(-173)
							if v743 == int32(0) {
								v806 = v756
							} else {
								if l2 == int32(0) {
									v806 = v756
								} else {
									if v748 == int32(0) {
										v806 = v756
									} else {
										if v745 == int32(0) {
											v806 = v756
										} else {
											v769 = F_wc_Poly1305Update(m, v743, v745, v746)
											mBase = m.M
											if v769 != 0 {
												v806 = v769
											} else {
												v770 = int64(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 7, 8))) = v770
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 8))) = v770
												v780 = F_wc_Poly1305Update(m, v743, v754, int32(3))
												mBase = m.M
												if v780 != 0 {
													v806 = v780
												} else {
													v782 = F_wc_Poly1305Update(m, v743, l2, v468)
													mBase = m.M
													if v782 != 0 {
														v806 = v782
													} else {
														if v468 == int32(0) {
															v797 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 12, 4))) = v797
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 8, 4))) = v468
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 4, 4))) = v797
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 4))) = v746
															v804 = F_wc_Poly1305Update(m, v743, v754, int32(16))
															mBase = m.M
															if v804 != 0 {
																v806 = v804
															} else {
																v805 = F_wc_Poly1305Final(m, v743, v748)
																mBase = m.M
																v806 = v805
															}
														} else {
															v785 = int64(0)
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 7, 8))) = v785
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 8))) = v785
															v789 = int32(0)
															v792 = (v789 - v468) & int32(15)
															if v792 == v789 {
																v797 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 12, 4))) = v797
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 8, 4))) = v468
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 4, 4))) = v797
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 4))) = v746
																v804 = F_wc_Poly1305Update(m, v743, v754, int32(16))
																mBase = m.M
																if v804 != 0 {
																	v806 = v804
																} else {
																	v805 = F_wc_Poly1305Final(m, v743, v748)
																	mBase = m.M
																	v806 = v805
																}
															} else {
																v795 = F_wc_Poly1305Update(m, v743, v754, v792)
																mBase = m.M
																if v795 != 0 {
																	v806 = v795
																} else {
																	v797 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 12, 4))) = v797
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 8, 4))) = v468
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 4, 4))) = v797
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 4))) = v746
																	v804 = F_wc_Poly1305Update(m, v743, v754, int32(16))
																	mBase = m.M
																	if v804 != 0 {
																		v806 = v804
																	} else {
																		v805 = F_wc_Poly1305Final(m, v743, v748)
																		mBase = m.M
																		v806 = v805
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
							m.G0 = v754 + int32(16)
							if v806 == int32(0) {
								v895 = base.AtomicFence(m)
								if v20&int32(3) == int32(0) {
									v944 = v20
									v945 = int32(32)
								} else {
									v902 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v902)
									v907 = v20 + int32(1)
									if v907&int32(3) == v902 {
										v944 = v907
										v945 = int32(31)
									} else {
										v914 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))) = uint8(v914)
										v919 = v20 + int32(2)
										if v919&int32(3) == v914 {
											v944 = v919
											v945 = int32(30)
										} else {
											v926 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))) = uint8(v926)
											v928 = int32(3)
											v931 = v20 + v928
											if v931&v928 == v926 {
												v944 = v931
												v945 = int32(29)
											} else {
												v938 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))) = uint8(v938)
												v944 = v20 + int32(4)
												v945 = int32(28)
											}
										}
									}
								}
								if base.Ui32(int32(4)) <= base.Ui32(v945) {
									v951 = v945 & int32(-4)
									if v951 != 0 {
										base.MemoryFill(m, v944, int32(0), v951)
									} else {
									}
									v957 = v944 + v951
									v958 = v945 & int32(3)
								} else {
									v957 = v944
									v958 = v945
								}
								if v958 == int32(0) {
								} else {
									if v958 == int32(0) {
									} else {
										base.MemoryFill(m, v957, int32(0), v958)
									}
								}
								v966 = base.AtomicFence(m)
								v971 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
								if v971 == int32(0) {
									v1118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
									v1119 = F_wc_Chacha_Process(m, v1118, l1, l2, v468)
									mBase = m.M
									v1132 = v1119
									m.G0 = v20 + int32(80)
									return v1132
								} else {
									v974 = int32(0)
									if base.Ui32(int32(4)) <= base.Ui32(v971) {
										v982 = v971 & int32(65532)
										v987 = l2 + v468
										v988 = v20 + int32(32)
										v990 = v982
										v993, v993__h = v11, v11__h
										for {
											v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 0, 4)))
											v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987)), 0, 4)))
											v1006, v1006__h = base.Simd_p_fx235(m, v1000^v1001, v993, v993__h)
											v1007 = int32(4)
											v1012 = v990 - v1007
											if v1012 != 0 {
												v987 = v987 + v1007
												v988 = v988 + v1007
												v990 = v1012
												v993, v993__h = v1006, v1006__h
												continue
											} else {
												break
											}
											break
										}
										v1015, v1015__h = base.Simd_p_fx236(m, v1006, v1006__h)
										__sv2, __sv2__h = base.Simd_p_fx222(m, v1015, v1015__h)
										v1020 = base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, int32(0))
										if v982 == v971 {
											v1079 = v1020
										} else {
											v1025 = v982
											v1029 = v1020
											v1049 = l2 + (v1025 + v468)
											v1050 = v20 + int32(32) + v1025
											v1052 = v1029
											v1053 = v971 - v1025
											for {
												v1062 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1050)), 0, 1))))
												v1063 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 0, 1))))
												v1065 = v1052 | (v1062 ^ v1063)
												v1066 = int32(1)
												v1071 = v1053 - v1066
												if v1071 != 0 {
													v1049 = v1049 + v1066
													v1050 = v1050 + v1066
													v1052 = v1065
													v1053 = v1071
													continue
												} else {
													break
												}
												break
											}
											v1079 = v1065
										}
									} else {
										v1025 = v974
										v1029 = v974
										v1049 = l2 + (v1025 + v468)
										v1050 = v20 + int32(32) + v1025
										v1052 = v1029
										v1053 = v971 - v1025
										for {
											v1062 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1050)), 0, 1))))
											v1063 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 0, 1))))
											v1065 = v1052 | (v1062 ^ v1063)
											v1066 = int32(1)
											v1071 = v1053 - v1066
											if v1071 != 0 {
												v1049 = v1049 + v1066
												v1050 = v1050 + v1066
												v1052 = v1065
												v1053 = v1071
												continue
											} else {
												break
											}
											break
										}
										v1079 = v1065
									}
									if v1079 == int32(0) {
										v1118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
										v1119 = F_wc_Chacha_Process(m, v1118, l1, l2, v468)
										mBase = m.M
										v1132 = v1119
										m.G0 = v20 + int32(80)
										return v1132
									} else {
										v1091 = int32(-305)
										v1092 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
										if v1092&int32(64) != 0 {
											v1132 = v1091
											m.G0 = v20 + int32(80)
											return v1132
										} else {
											v1097 = F_SendAlert(m, l0, int32(2), int32(20))
											mBase = m.M
											v1100 = m.ExcPending
											if v1100 != 0 {
												return int32(0)
											} else {
												v1132 = v1091
												m.G0 = v20 + int32(80)
												return v1132
											}
										}
									}
								}
							} else {
								v815 = base.AtomicFence(m)
								if v20&int32(3) == int32(0) {
									v864 = v20
									v865 = int32(32)
								} else {
									v822 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v822)
									v827 = v20 + int32(1)
									if v827&int32(3) == v822 {
										v864 = v827
										v865 = int32(31)
									} else {
										v834 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))) = uint8(v834)
										v839 = v20 + int32(2)
										if v839&int32(3) == v834 {
											v864 = v839
											v865 = int32(30)
										} else {
											v846 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))) = uint8(v846)
											v848 = int32(3)
											v851 = v20 + v848
											if v851&v848 == v846 {
												v864 = v851
												v865 = int32(29)
											} else {
												v858 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))) = uint8(v858)
												v864 = v20 + int32(4)
												v865 = int32(28)
											}
										}
									}
								}
								if base.Ui32(int32(4)) <= base.Ui32(v865) {
									v871 = v865 & int32(-4)
									if v871 != 0 {
										base.MemoryFill(m, v864, int32(0), v871)
									} else {
									}
									v877 = v864 + v871
									v878 = v865 & int32(3)
								} else {
									v877 = v864
									v878 = v865
								}
								if v878 == int32(0) {
								} else {
									if v878 == int32(0) {
									} else {
										base.MemoryFill(m, v877, int32(0), v878)
									}
								}
								v886 = base.AtomicFence(m)
								v1132 = v806
								m.G0 = v20 + int32(80)
								return v1132
							}
						}
					}
				}
			}
		}
	}
}
func F_CheckAvailableSize(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	v3 = int32(0)
	if l1 < v3 {
		return int32(-173)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
		v16 = v14 + v15
		if base.Ui32(l1) <= base.Ui32(v13-v16) {
			v86 = v3
			return v86
		} else {
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
			if v21&int32(64) != 0 {
				v24 = int32(13)
			} else {
				v24 = int32(5)
			}
			v28 = int32(4)
			for {
				if base.Ui32(v28) < base.Ui32(v24) {
					v28 = v28 << (uint(int32(1)) % 32)
					continue
				} else {
					break
				}
				break
			}
			v37 = int32(-125)
			if base.Ui32(v14^int32(-1)) < base.Ui32(v15) {
				v86 = v37
				return v86
			} else {
				if base.Ui32(v16^int32(-1)) < base.Ui32(l1) {
					v86 = v37
					return v86
				} else {
					v44 = l1 + v16
					if base.Ui32(v44^int32(-1)) < base.Ui32(v28) {
						v86 = v37
						return v86
					} else {
						v49 = F_wolfSSL_Malloc(m, v44+v28)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							if v49 == int32(0) {
								v86 = v37
								return v86
							} else {
								v55 = v28 - v24
								v56 = v49 + v55
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
								if v57 == int32(0) {
								} else {
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
									v61 = v60 + v57
									if v61 == int32(0) {
									} else {
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
										base.MemoryCopy(m, v56, v64, v61)
									}
								}
								v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 1))))
								if v67 == int32(0) {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 293, 1))) = uint8(v55)
									v79 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 1))) = uint8(v79)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = v44
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = v56
									v86 = int32(0)
									return v86
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
									if v70 == int32(0) {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 293, 1))) = uint8(v55)
										v79 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 1))) = uint8(v79)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = v44
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = v56
										v86 = int32(0)
										return v86
									} else {
										v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 293, 1))))
										F_wolfSSL_Free(m, v70-v73)
										mBase = m.M
										v76 = m.ExcPending
										if v76 != 0 {
											return int32(0)
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 293, 1))) = uint8(v55)
											v79 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 1))) = uint8(v79)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = v44
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = v56
											v86 = int32(0)
											return v86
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
func F_CheckHostName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v101 int32
	_ = v101
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l0 == int32(0) {
		v127 = int32(-173)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v127
L2:
	;
	v15 = v9 + int32(12)
	v16 = int32(0)
	if l0 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v111 != int32(1) {
		goto L41
	} else {
		goto L42
	}
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v20 = v18
	goto L6
L5:
	;
	v20 = int32(0)
	goto L6
L6:
	;
	if v15 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = base.B2i32(v20 == int32(0))
	goto L9
L8:
	;
	goto L9
L9:
	;
	if v20 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v111 = int32(0)
	goto L3
L11:
	;
	goto L12
L12:
	;
	if l4 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v111 = v101
	goto L3
L14:
	;
	if v15 == int32(0) {
		v101 = int32(1)
		goto L13
	} else {
		goto L40
	}
L15:
	;
	v27 = v20
	v33 = v16
	goto L18
L16:
	;
	goto L17
L17:
	;
	v54 = v20
	v60 = v16
	goto L29
L18:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	if v35 != int32(7) {
		v51 = v33
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v101 = v51
	goto L13
L20:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v53 != 0 {
		v27 = v53
		v33 = v51
		goto L18
	} else {
		goto L28
	}
L21:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	v40 = F_MatchDomainName(m, v38, v39, l1, l2, l3)
	mBase = m.M
	if v40 != 0 {
		goto L14
	} else {
		goto L22
	}
L22:
	;
	if v38 == int32(0) {
		v51 = v33
		goto L20
	} else {
		goto L23
	}
L23:
	;
	if v39 == int32(0) {
		v51 = v33
		goto L20
	} else {
		goto L24
	}
L24:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if v46 == int32(42) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v49 = int32(-1)
	goto L27
L26:
	;
	v49 = v33
	goto L27
L27:
	;
	v51 = v49
	goto L20
L28:
	;
	goto L19
L29:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	if v62 == int32(7) {
		v78 = v60
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v101 = v78
	goto L13
L31:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if v80 != 0 {
		v54 = v80
		v60 = v78
		goto L29
	} else {
		goto L39
	}
L32:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
	v67 = F_MatchDomainName(m, v65, v66, l1, l2, l3)
	mBase = m.M
	if v67 != 0 {
		goto L14
	} else {
		goto L33
	}
L33:
	;
	if v65 == int32(0) {
		v78 = v60
		goto L31
	} else {
		goto L34
	}
L34:
	;
	if v66 == int32(0) {
		v78 = v60
		goto L31
	} else {
		goto L35
	}
L35:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v73 == int32(42) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v76 = int32(-1)
	goto L38
L37:
	;
	v76 = v60
	goto L38
L38:
	;
	v78 = v76
	goto L31
L39:
	;
	goto L30
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(0)
	v111 = int32(1)
	goto L3
L41:
	;
	v116 = int32(-322)
	goto L43
L42:
	;
	v116 = int32(0)
	goto L43
L43:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	if v117 != int32(1) {
		v127 = v116
		goto L1
	} else {
		goto L44
	}
L44:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v124 = F_MatchDomainName(m, v122, v123, l1, l2, l3)
	mBase = m.M
	if v124 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v125 = int32(0)
	goto L47
L46:
	;
	v125 = int32(-322)
	goto L47
L47:
	;
	v127 = v125
	goto L1
}
func F_ConfirmSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v310 int32
	_ = v310
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v396 int32
	_ = v396
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v589 int32
	_ = v589
	var v598 int32
	_ = v598
	var v603 int32
	_ = v603
	var v618 int32
	_ = v618
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v649 int32
	_ = v649
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v660 int32
	_ = v660
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v677 int32
	_ = v677
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v699, v699__h uint64
	_, _ = v699, v699__h
	var v702 int32
	_ = v702
	var v703, v703__h uint64
	_, _ = v703, v703__h
	var v711 int32
	_ = v711
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v730 int32
	_ = v730
	var v737 int32
	_ = v737
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v784 int32
	_ = v784
	var v794 int32
	_ = v794
	var v797 int32
	_ = v797
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v848 int32
	_ = v848
	var v852 int32
	_ = v852
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v916 int32
	_ = v916
	var v926 int32
	_ = v926
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v938 int32
	_ = v938
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v952 int32
	_ = v952
	var v957 int32
	_ = v957
	var v962 int32
	_ = v962
	var v970 int32
	_ = v970
	var v973 int32
	_ = v973
	var v980 int32
	_ = v980
	var v983 int32
	_ = v983
	var v990 int32
	_ = v990
	v15 = m.G0
	v17 = v15 - int32(1216)
	m.G0 = v17
	v19 = int32(-173)
	if l0 == int32(0) {
		v990 = v19
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(1216)
	return v990
L2:
	;
	if l1 == int32(0) {
		v990 = v19
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v990 = v19
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(0) {
		v990 = v19
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l4 == int32(0) {
		v990 = v19
		goto L1
	} else {
		goto L6
	}
L6:
	;
	if l6 == int32(0) {
		v990 = v19
		goto L1
	} else {
		goto L7
	}
L7:
	;
	if l7 == int32(0) {
		v990 = v19
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v34 = int32(-155)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	switch v35 {
	case 0:
		goto L14
	case 1:
		goto L13
	case 2:
		goto L12
	case 3:
		v737 = v34
		goto L11
	case 4:
		v784 = v34
		goto L10
	default:
		v980 = v34
		goto L9
	}
L9:
	;
	F_FreeSignatureCtx(m, l0)
	mBase = m.M
	v983 = m.ExcPending
	if v983 != 0 {
		goto L15
	} else {
		goto L357
	}
L10:
	;
	switch l5 - int32(2025223203) {
	case 0, 5:
		goto L273
	case 1, 2, 3, 4:
		v980 = v784
		goto L9
	default:
		goto L274
	}
L11:
	;
	switch l5 - int32(2025223203) {
	case 0, 5:
		goto L260
	case 1, 2, 3, 4:
		v774 = v737
		goto L258
	default:
		goto L261
	}
L12:
	;
	v396 = int32(-148)
	switch l5 - int32(2025223203) {
	case 0, 5:
		goto L156
	case 1, 2, 3, 4:
		v980 = v396
		goto L9
	default:
		goto L157
	}
L13:
	;
	v53 = int32(-152)
	switch l5 - int32(2025223203) {
	case 0:
		goto L28
	case 1, 2, 3, 4:
		v980 = v53
		goto L9
	case 5:
		goto L26
	default:
		goto L29
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l5
	v38 = F_wolfSSL_Malloc(m, int32(64))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
	if v38 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v980 = int32(-125)
	goto L9
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(20)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = int64(111669149700)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(1)
	goto L13
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(2)
	goto L12
L21:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v323 = l0 + int32(32)
	v325 = l0 + int32(36)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if l8 <= int32(2025223205) {
		goto L131
	} else {
		goto L132
	}
L22:
	;
	v310 = l8 - int32(2108914410)
	if base.Ui32(int32(13)) < base.Ui32(v310) {
		v980 = v53
		goto L9
	} else {
		goto L119
	}
L23:
	;
	if l8 == int32(1296794135) {
		goto L21
	} else {
		goto L117
	}
L24:
	;
	if int32(1)<<(uint(v81)%32)&int32(75) != 0 {
		goto L21
	} else {
		goto L116
	}
L25:
	;
	v88 = l0 + int32(44)
	v90 = l0 + int32(48)
	v92 = l0 + int32(52)
	v96 = m.G0
	v98 = v96 - int32(448)
	m.G0 = v98
	if l9 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L26:
	;
	if l8 != int32(2025223208) {
		v980 = v53
		goto L9
	} else {
		goto L43
	}
L27:
	;
	if l8 <= int32(1296794134) {
		goto L36
	} else {
		goto L37
	}
L28:
	;
	v63 = l8 - int32(2025223200)
	if base.Ui32(int32(15)) < base.Ui32(v63) {
		goto L22
	} else {
		goto L33
	}
L29:
	;
	if l5 == int32(826901527) {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	if l5 != int32(2140104148) {
		v980 = v53
		goto L9
	} else {
		goto L31
	}
L31:
	;
	if l8 == int32(2140104148) {
		goto L21
	} else {
		goto L32
	}
L32:
	;
	v980 = v53
	goto L9
L33:
	;
	if int32(1)<<(uint(v63)%32)&int32(53953) != 0 {
		goto L21
	} else {
		goto L34
	}
L34:
	;
	if v63 != int32(8) {
		goto L22
	} else {
		goto L35
	}
L35:
	;
	goto L25
L36:
	;
	if l8 == int32(826901015) {
		goto L21
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v81 = l8 - int32(2108914416)
	if base.Ui32(v81) <= base.Ui32(int32(6)) {
		goto L24
	} else {
		goto L42
	}
L39:
	;
	if l8 == int32(1246462487) {
		goto L21
	} else {
		goto L40
	}
L40:
	;
	if l8 == int32(1280016919) {
		goto L21
	} else {
		goto L41
	}
L41:
	;
	v980 = v53
	goto L9
L42:
	;
	goto L23
L43:
	;
	goto L25
L44:
	;
	if v216 != 0 {
		v980 = v216
		goto L9
	} else {
		goto L80
	}
L45:
	;
	m.G0 = v98 + int32(448)
	goto L44
L46:
	;
	v216 = int32(-173)
	goto L45
L47:
	;
	goto L48
L48:
	;
	if l10 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v216 = int32(0)
	goto L45
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(20)
	goto L49
L51:
	;
	goto L52
L52:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 1))))
	if v111 != int32(48) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v114 = int32(-140)
	if v111 != int32(5) {
		v216 = v114
		goto L45
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(26)
	v130 = int32(20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 14, 2))) = uint16(v130)
	v133 = v98 + int32(16)
	v134 = int32(0)
	base.MemoryFill(m, v133, v134, int32(420))
	v137 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 376, 1))) = uint8(v137)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 284, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 228, 4))) = int32(21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 116, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 360, 4))) = v98 + int32(14)
	v157 = F_GetASN_Items(m, int32(15942400), v133, int32(15), int32(1), l9, v98+int32(8), l10)
	mBase = m.M
	if v157 != 0 {
		v178 = v157
		goto L59
	} else {
		goto L60
	}
L56:
	;
	if l10 == int32(1) {
		v216 = v114
		goto L45
	} else {
		goto L57
	}
L57:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 1, 1))))
	if v119 != 0 {
		v216 = v114
		goto L45
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(20)
	goto L49
L59:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 232, 4)))
	if v181 != int32(2025223210) {
		goto L66
	} else {
		goto L67
	}
L60:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 125, 1))))
	if v158 == int32(0) {
		v178 = v157
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v161 = int32(-140)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 120, 4)))
	v164 = v162 - int32(2092137208)
	if base.Ui32(int32(6)) < base.Ui32(v164) {
		v178 = v161
		goto L59
	} else {
		goto L62
	}
L62:
	;
	if int32(base.Ui32(int32(75))>>(uint(v164)%32))&int32(1) == int32(0) {
		v178 = v161
		goto L59
	} else {
		goto L63
	}
L63:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+int32(15943116))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v175
	v178 = int32(0)
	goto L59
L64:
	;
	v209 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 14, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v209
	goto L49
L65:
	;
	if v187 != 0 {
		v216 = v187
		goto L45
	} else {
		goto L79
	}
L66:
	;
	v184 = int32(-140)
	goto L68
L67:
	;
	v184 = v178
	goto L68
L68:
	;
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 237, 1))))
	if v185 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v186 = v184
	goto L71
L70:
	;
	v186 = v178
	goto L71
L71:
	;
	if v178 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v187 = v178
	goto L74
L73:
	;
	v187 = v186
	goto L74
L74:
	;
	if v187 != 0 {
		goto L65
	} else {
		goto L75
	}
L75:
	;
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 293, 1))))
	if v188 == int32(0) {
		goto L65
	} else {
		goto L76
	}
L76:
	;
	v191 = int32(-140)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 288, 4)))
	v194 = v192 - int32(2092137208)
	if base.Ui32(int32(6)) < base.Ui32(v194) {
		v216 = v191
		goto L45
	} else {
		goto L77
	}
L77:
	;
	if int32(base.Ui32(int32(75))>>(uint(v194)%32))&int32(1) == int32(0) {
		v216 = v191
		goto L45
	} else {
		goto L78
	}
L78:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+int32(15943124))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v205
	goto L64
L79:
	;
	goto L64
L80:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v222 = int32(4)
	v223 = v221 - v222
	if base.Ui32(v222) < base.Ui32(v223) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v980 = int32(-140)
	goto L9
L82:
	;
	goto L83
L83:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223<<(uint(int32(2))%32)+int32(15943136))), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v234 = l0 + int32(32)
	v236 = l0 + int32(36)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v231 <= int32(2025223205) {
		goto L94
	} else {
		goto L95
	}
L84:
	;
	if v298 == int32(0) {
		goto L20
	} else {
		goto L115
	}
L85:
	;
	v298 = v296
	goto L84
L86:
	;
	v296 = int32(0)
	goto L85
L87:
	;
	v289 = F_wc_Sha512Hash_ex(m, l1, l2, v232, v237, v238)
	mBase = m.M
	if v289 != 0 {
		v296 = v289
		goto L85
	} else {
		goto L114
	}
L88:
	;
	v284 = F_wc_Sha224Hash_ex(m, l1, l2, v232, v237, v238)
	mBase = m.M
	if v284 != 0 {
		v296 = v284
		goto L85
	} else {
		goto L113
	}
L89:
	;
	v279 = F_wc_Sha384Hash_ex(m, l1, l2, v232, v237, v238)
	mBase = m.M
	if v279 != 0 {
		v296 = v279
		goto L85
	} else {
		goto L112
	}
L90:
	;
	v274 = F_wc_Sha256Hash_ex(m, l1, l2, v232, v237, v238)
	mBase = m.M
	if v274 != 0 {
		v296 = v274
		goto L85
	} else {
		goto L111
	}
L91:
	;
	v269 = F_wc_ShaHash_ex(m, l1, l2, v232, v237, v238)
	mBase = m.M
	if v269 != 0 {
		v296 = v269
		goto L85
	} else {
		goto L110
	}
L92:
	;
	v264 = F_wc_Md5Hash_ex(m, l1, l2, v232, v237, v238)
	mBase = m.M
	if v264 != 0 {
		v296 = v264
		goto L85
	} else {
		goto L109
	}
L93:
	;
	v298 = int32(-232)
	goto L84
L94:
	;
	if v231 <= int32(1280016918) {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	goto L96
L96:
	;
	switch v231 - int32(2025223206) {
	case 0:
		goto L92
	case 1:
		goto L91
	case 2, 4, 5, 7:
		goto L93
	case 3:
		goto L90
	case 6:
		goto L88
	case 8:
		goto L89
	case 9:
		goto L87
	default:
		goto L106
	}
L97:
	;
	if v231 == int32(826901015) {
		goto L91
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	if v231 == int32(1280016919) {
		goto L90
	} else {
		goto L103
	}
L100:
	;
	if v231 == int32(827032082) {
		goto L91
	} else {
		goto L101
	}
L101:
	;
	if v231 != int32(1246462487) {
		goto L93
	} else {
		goto L102
	}
L102:
	;
	goto L87
L103:
	;
	if v231 == int32(1296794135) {
		goto L89
	} else {
		goto L104
	}
L104:
	;
	if v231 != int32(1330348567) {
		goto L93
	} else {
		goto L105
	}
L105:
	;
	goto L88
L106:
	;
	if v231 == int32(2108914424) {
		goto L90
	} else {
		goto L107
	}
L107:
	;
	if v231 == int32(2140104148) {
		v296 = int32(0)
		goto L85
	} else {
		goto L108
	}
L108:
	;
	goto L93
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = int32(55217117)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = int32(16)
	goto L86
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = int32(2097410353)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = int32(20)
	goto L86
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = int32(2092137211)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = int32(32)
	goto L86
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = int32(2092137208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = int32(48)
	goto L86
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = int32(2092137214)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = int32(28)
	goto L86
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = int32(2092137209)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = int32(64)
	goto L86
L115:
	;
	v980 = v298
	goto L9
L116:
	;
	goto L23
L117:
	;
	if l8 == int32(1330348567) {
		goto L21
	} else {
		goto L118
	}
L118:
	;
	v980 = v53
	goto L9
L119:
	;
	if int32(1)<<(uint(v310)%32)&int32(11265) == int32(0) {
		v980 = v53
		goto L9
	} else {
		goto L120
	}
L120:
	;
	goto L21
L121:
	;
	if v387 != 0 {
		v980 = v387
		goto L9
	} else {
		goto L152
	}
L122:
	;
	v387 = v385
	goto L121
L123:
	;
	v385 = int32(0)
	goto L122
L124:
	;
	v378 = F_wc_Sha512Hash_ex(m, l1, l2, v321, v326, v327)
	mBase = m.M
	if v378 != 0 {
		v385 = v378
		goto L122
	} else {
		goto L151
	}
L125:
	;
	v373 = F_wc_Sha224Hash_ex(m, l1, l2, v321, v326, v327)
	mBase = m.M
	if v373 != 0 {
		v385 = v373
		goto L122
	} else {
		goto L150
	}
L126:
	;
	v368 = F_wc_Sha384Hash_ex(m, l1, l2, v321, v326, v327)
	mBase = m.M
	if v368 != 0 {
		v385 = v368
		goto L122
	} else {
		goto L149
	}
L127:
	;
	v363 = F_wc_Sha256Hash_ex(m, l1, l2, v321, v326, v327)
	mBase = m.M
	if v363 != 0 {
		v385 = v363
		goto L122
	} else {
		goto L148
	}
L128:
	;
	v358 = F_wc_ShaHash_ex(m, l1, l2, v321, v326, v327)
	mBase = m.M
	if v358 != 0 {
		v385 = v358
		goto L122
	} else {
		goto L147
	}
L129:
	;
	v353 = F_wc_Md5Hash_ex(m, l1, l2, v321, v326, v327)
	mBase = m.M
	if v353 != 0 {
		v385 = v353
		goto L122
	} else {
		goto L146
	}
L130:
	;
	v387 = int32(-232)
	goto L121
L131:
	;
	if l8 <= int32(1280016918) {
		goto L134
	} else {
		goto L135
	}
L132:
	;
	goto L133
L133:
	;
	switch l8 - int32(2025223206) {
	case 0:
		goto L129
	case 1:
		goto L128
	case 2, 4, 5, 7:
		goto L130
	case 3:
		goto L127
	case 6:
		goto L125
	case 8:
		goto L126
	case 9:
		goto L124
	default:
		goto L143
	}
L134:
	;
	if l8 == int32(826901015) {
		goto L128
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	if l8 == int32(1280016919) {
		goto L127
	} else {
		goto L140
	}
L137:
	;
	if l8 == int32(827032082) {
		goto L128
	} else {
		goto L138
	}
L138:
	;
	if l8 != int32(1246462487) {
		goto L130
	} else {
		goto L139
	}
L139:
	;
	goto L124
L140:
	;
	if l8 == int32(1296794135) {
		goto L126
	} else {
		goto L141
	}
L141:
	;
	if l8 != int32(1330348567) {
		goto L130
	} else {
		goto L142
	}
L142:
	;
	goto L125
L143:
	;
	if l8 == int32(2108914424) {
		goto L127
	} else {
		goto L144
	}
L144:
	;
	if l8 == int32(2140104148) {
		v385 = int32(0)
		goto L122
	} else {
		goto L145
	}
L145:
	;
	goto L130
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = int32(55217117)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4))) = int32(16)
	goto L123
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = int32(2097410353)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4))) = int32(20)
	goto L123
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = int32(2092137211)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4))) = int32(32)
	goto L123
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = int32(2092137208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4))) = int32(48)
	goto L123
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = int32(2092137214)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4))) = int32(28)
	goto L123
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = int32(2092137209)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4))) = int32(64)
	goto L123
L152:
	;
	goto L20
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(3)
	v737 = int32(0)
	goto L11
L154:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v406 == int32(0) {
		goto L237
	} else {
		goto L238
	}
L155:
	;
	v537 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v537
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v537
	v542 = F_wolfSSL_Malloc(m, int32(8272))
	mBase = m.M
	v543 = m.ExcPending
	if v543 != 0 {
		goto L15
	} else {
		goto L202
	}
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(0)
	v413 = F_wolfSSL_Malloc(m, int32(16508))
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L15
	} else {
		goto L162
	}
L157:
	;
	if l5 == int32(826901527) {
		goto L155
	} else {
		goto L158
	}
L158:
	;
	if l5 != int32(2140104148) {
		v980 = v396
		goto L9
	} else {
		goto L159
	}
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
	v406 = F_wolfSSL_Malloc(m, int32(104))
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L15
	} else {
		goto L160
	}
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v406
	if v406 != 0 {
		goto L154
	} else {
		goto L161
	}
L161:
	;
	v980 = int32(-125)
	goto L9
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v413
	if v413 == int32(0) {
		v980 = int32(-125)
		goto L9
	} else {
		goto L163
	}
L163:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v413 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	if v461 != 0 {
		v980 = v461
		goto L9
	} else {
		goto L171
	}
L165:
	;
	v461 = int32(-173)
	goto L164
L166:
	;
	goto L167
L167:
	;
	v425 = int32(0)
	base.MemoryFill(m, v413, v425, int32(16508))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 16480, 4))) = v419
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 16488, 4))) = int32(-1)
	v432 = v413 + int32(2060)
	v437 = F_sp_init_multi(m, v413, v432, v425, v425, v425, v425)
	mBase = m.M
	if v437 != 0 {
		v456 = v437
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v461 = v456
	goto L164
L169:
	;
	v438 = int32(0)
	v451 = F_sp_init_multi(m, v413+int32(4120), v413+int32(6180), v413+int32(8240), v413+int32(10300), v413+int32(12360), v413+int32(14420))
	mBase = m.M
	if v451 == v438 {
		v456 = v438
		goto L168
	} else {
		goto L170
	}
L170:
	;
	F_sp_clear(m, v413)
	mBase = m.M
	F_sp_clear(m, v432)
	mBase = m.M
	v456 = v451
	goto L168
L171:
	;
	v462 = F_wolfSSL_Malloc(m, l7)
	mBase = m.M
	v463 = m.ExcPending
	if v463 != 0 {
		goto L15
	} else {
		goto L172
	}
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v462
	if v462 == int32(0) {
		v980 = int32(-125)
		goto L9
	} else {
		goto L173
	}
L173:
	;
	if base.Ui32(int32(1024)) < base.Ui32(l7) {
		v980 = int32(-132)
		goto L9
	} else {
		goto L174
	}
L174:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v472 = int32(0)
	v475 = m.G0
	v477 = v475 - int32(16)
	m.G0 = v477
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 12, 4))) = v472
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4))) = v472
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 4, 4))) = v472
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = v472
	if v471 == v472 {
		goto L177
	} else {
		goto L178
	}
L175:
	;
	if v527 != 0 {
		v980 = v527
		goto L9
	} else {
		goto L198
	}
L176:
	;
	m.G0 = v477 + int32(16)
	goto L175
L177:
	;
	v527 = int32(-173)
	goto L176
L178:
	;
	goto L179
L179:
	;
	v496 = F_wc_RsaPublicKeyDecode_ex(m, l3, v17, l4, v477+int32(12), v477+int32(4), v477+int32(8), v477)
	mBase = m.M
	if v496 != 0 {
		v527 = v496
		goto L176
	} else {
		goto L180
	}
L180:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 12, 4)))
	if v497 == int32(0) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v527 = int32(-173)
	goto L176
L182:
	;
	goto L183
L183:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4)))
	if v502 == int32(0) {
		v527 = int32(-173)
		goto L176
	} else {
		goto L184
	}
L184:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 16488, 4))) = int32(0)
	v509 = F_sp_init(m, v471)
	mBase = m.M
	if v509 != 0 {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v527 = int32(-110)
	goto L176
L186:
	;
	goto L187
L187:
	;
	v511 = int32(-142)
	v512 = F_sp_read_unsigned_bin(m, v471, v497, v506)
	mBase = m.M
	if v512 != 0 {
		goto L189
	} else {
		goto L190
	}
L188:
	;
	F_sp_clear(m, v522)
	mBase = m.M
	v527 = v523
	goto L176
L189:
	;
	v522 = v471
	v523 = v511
	goto L188
L190:
	;
	goto L191
L191:
	;
	v514 = v471 + int32(2060)
	v515 = F_sp_init(m, v514)
	mBase = m.M
	if v515 != 0 {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v522 = v471
	v523 = int32(-110)
	goto L188
L193:
	;
	goto L194
L194:
	;
	v517 = F_sp_read_unsigned_bin(m, v514, v502, v505)
	mBase = m.M
	if v517 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v527 = int32(0)
	goto L176
L196:
	;
	goto L197
L197:
	;
	F_sp_clear(m, v471)
	mBase = m.M
	v522 = v514
	v523 = v511
	goto L188
L198:
	;
	if l7 != 0 {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	base.MemoryCopy(m, v533, l6, l7)
	goto L201
L200:
	;
	goto L201
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	goto L153
L202:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v542
	if v542 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v980 = int32(-125)
	goto L9
L204:
	;
	goto L205
L205:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v542 == int32(0) {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	if v570 < int32(0) {
		v980 = v570
		goto L9
	} else {
		goto L213
	}
L207:
	;
	v570 = int32(-173)
	goto L206
L208:
	;
	goto L209
L209:
	;
	v553 = int32(0)
	base.MemoryFill(m, v542, v553, int32(8272))
	v566 = F_sp_init_multi(m, v542+int32(6208), v542+int32(24), v542+int32(2084), v542+int32(4144), v553, v553)
	mBase = m.M
	if v566 != 0 {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v570 = int32(-125)
	goto L206
L211:
	;
	goto L212
L212:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 20, 4))) = v548
	v570 = int32(0)
	goto L206
L213:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v576 = m.G0
	v578 = v576 - int32(240)
	m.G0 = v578
	v580 = int32(-173)
	if l3 == int32(0) {
		v649 = v580
		goto L215
	} else {
		goto L216
	}
L214:
	;
	if int32(0) <= v649 {
		goto L153
	} else {
		goto L235
	}
L215:
	;
	m.G0 = v578 + int32(240)
	goto L214
L216:
	;
	if v17 == int32(0) {
		v649 = v580
		goto L215
	} else {
		goto L217
	}
L217:
	;
	if v573 == int32(0) {
		v649 = v580
		goto L215
	} else {
		goto L218
	}
L218:
	;
	if l4 == int32(0) {
		v649 = v580
		goto L215
	} else {
		goto L219
	}
L219:
	;
	v589 = int32(0)
	base.MemoryFill(m, v578, v589, int32(168))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 100, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 68, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 64, 4))) = int32(15940126)
	v598 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 80, 1))) = uint8(v598)
	v603 = F_GetASN_Items(m, int32(15942208), v578, v598, int32(1), l3, v17, l4)
	mBase = m.M
	if v603 == v589 {
		goto L221
	} else {
		goto L222
	}
L220:
	;
	v626 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 25, 1))))
	if v626 == int32(0) {
		goto L227
	} else {
		goto L228
	}
L221:
	;
	v624 = v578 + int32(140)
	v625 = v578 + int32(84)
	goto L220
L222:
	;
	goto L223
L223:
	;
	base.MemoryFill(m, v578, int32(0), int32(224))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 128, 4))) = int32(3)
	v618 = F_GetASN_Items(m, int32(15942176), v578, int32(8), int32(1), l3, v17, l4)
	mBase = m.M
	if v618 != 0 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v649 = int32(-140)
	goto L215
L225:
	;
	goto L226
L226:
	;
	v624 = v578 + int32(196)
	v625 = v578 + int32(112)
	goto L220
L227:
	;
	v649 = int32(-140)
	goto L215
L228:
	;
	goto L229
L229:
	;
	v630 = int32(-144)
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 20, 4)))
	v632 = int32(0)
	v635 = F_wc_ecc_get_oid(m, v631, v632, v578+int32(236))
	mBase = m.M
	if v635 < v632 {
		v649 = v630
		goto L215
	} else {
		goto L230
	}
L230:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 236, 4)))
	if v638 == int32(0) {
		v649 = v630
		goto L215
	} else {
		goto L231
	}
L231:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 8, 4)))
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 12, 4)))
	v645 = F_wc_ecc_import_x963_ex(m, v643, v644, v573, v635)
	mBase = m.M
	if v645 != 0 {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v646 = int32(-171)
	goto L234
L233:
	;
	v646 = int32(0)
	goto L234
L234:
	;
	v649 = v646
	goto L215
L235:
	;
	v980 = v649
	goto L9
L236:
	;
	if v665 < int32(0) {
		v980 = v665
		goto L9
	} else {
		goto L240
	}
L237:
	;
	v665 = int32(-173)
	goto L236
L238:
	;
	goto L239
L239:
	;
	v660 = int32(0)
	base.MemoryFill(m, v406, v660, int32(100))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 100, 4))) = v655
	v665 = v660
	goto L236
L240:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v670 = int32(-173)
	if base.Ui32(l4) < base.Ui32(int32(32)) {
		v727 = v670
		goto L242
	} else {
		goto L243
	}
L241:
	;
	if v730 != 0 {
		v980 = v730
		goto L9
	} else {
		goto L257
	}
L242:
	;
	v730 = v727
	goto L241
L243:
	;
	if l3 == int32(0) {
		v727 = v670
		goto L242
	} else {
		goto L244
	}
L244:
	;
	if v668 == int32(0) {
		v727 = v670
		goto L242
	} else {
		goto L245
	}
L245:
	;
	v677 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if l4 != int32(33) {
		goto L250
	} else {
		goto L251
	}
L246:
	;
	v722 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 96, 1))))
	v724 = v722 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 96, 1))) = uint8(v724)
	v727 = v721
	goto L242
L247:
	;
	v714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 96, 1))))
	v716 = v714 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 96, 1))) = uint8(v716)
	v718 = F_wc_ed25519_check_key(m, v668)
	mBase = m.M
	if v718 != 0 {
		v721 = v718
		goto L246
	} else {
		goto L256
	}
L248:
	;
	v711 = F_ge_compress_key(m, v668, l3+int32(1), l3+int32(33), int32(32))
	mBase = m.M
	if v711 != 0 {
		v721 = v711
		goto L246
	} else {
		goto L255
	}
L249:
	;
	v698 = int32(16)
	v702 = int32(0)
	base.Simd_p_fx42(m, v696, v668)
	goto L247
L250:
	;
	if base.B2i32(v677&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(l4)) != 0 {
		goto L248
	} else {
		goto L253
	}
L251:
	;
	if v677&int32(255) != int32(64) {
		goto L250
	} else {
		goto L252
	}
L252:
	;
	v696 = l3 + int32(1)
	goto L249
L253:
	;
	if l4 != int32(32) {
		v721 = int32(-173)
		goto L246
	} else {
		goto L254
	}
L254:
	;
	v696 = l3
	goto L249
L255:
	;
	goto L247
L256:
	;
	v730 = int32(0)
	goto L241
L257:
	;
	goto L153
L258:
	;
	if v774 < int32(0) {
		v980 = int32(-155)
		goto L9
	} else {
		goto L271
	}
L259:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v771 = F_wc_ecc_verify_hash(m, l6, l7, v766, v767, l0+int32(16), v770)
	mBase = m.M
	v772 = m.ExcPending
	if v772 != 0 {
		goto L15
	} else {
		goto L270
	}
L260:
	;
	v753 = l0 + int32(8)
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if l8 == int32(2025223208) {
		goto L265
	} else {
		goto L266
	}
L261:
	;
	if l5 == int32(826901527) {
		goto L259
	} else {
		goto L262
	}
L262:
	;
	if l5 != int32(2140104148) {
		v774 = v737
		goto L258
	} else {
		goto L263
	}
L263:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v749 = int32(0)
	v751 = F_wc_ed25519_verify_msg_ex(m, l6, l7, l1, l2, l0+int32(16), v747, int32(255), v749, v749)
	mBase = m.M
	goto L264
L264:
	;
	v774 = v751
	goto L258
L265:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v761 = F_wc_RsaPSS_VerifyInline_ex(m, v754, l7, v753, v757, v758, v759, v760)
	mBase = m.M
	v762 = m.ExcPending
	if v762 != 0 {
		goto L15
	} else {
		goto L268
	}
L266:
	;
	goto L267
L267:
	;
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v764 = F_wc_RsaSSL_VerifyInline(m, v754, l7, v753, v763)
	mBase = m.M
	v765 = m.ExcPending
	if v765 != 0 {
		goto L15
	} else {
		goto L269
	}
L268:
	;
	v774 = v761
	goto L258
L269:
	;
	v774 = v764
	goto L258
L270:
	;
	v774 = v771
	goto L258
L271:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(4)
	v784 = v774
	goto L10
L272:
	;
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v970 != int32(1) {
		goto L354
	} else {
		goto L355
	}
L273:
	;
	if l8 == int32(2025223208) {
		goto L280
	} else {
		goto L281
	}
L274:
	;
	if l5 == int32(826901527) {
		goto L272
	} else {
		goto L275
	}
L275:
	;
	if l5 != int32(2140104148) {
		v980 = v784
		goto L9
	} else {
		goto L276
	}
L276:
	;
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v794 != int32(1) {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v797 = int32(-155)
	goto L279
L278:
	;
	v797 = int32(0)
	goto L279
L279:
	;
	v980 = v797
	goto L9
L280:
	;
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v805 == int32(0) {
		goto L284
	} else {
		goto L285
	}
L281:
	;
	goto L282
L282:
	;
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v877 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1100, 4))) = v877
	base.MemoryFill(m, v17+int32(1104), v877, int32(100))
	switch v876 - int32(2092137208) {
	case 0:
		goto L324
	case 1:
		goto L321
	case 2, 5:
		v908 = v877
		goto L318
	case 3:
		goto L325
	case 4:
		goto L322
	case 6:
		goto L326
	case 7:
		goto L323
	default:
		goto L327
	}
L283:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v816 = m.G0
	v818 = v816 - int32(144)
	m.G0 = v818
	v820 = int32(-173)
	v821 = F_wc_HashGetDigestSize(m, v803)
	mBase = m.M
	if v800 == int32(0) {
		v869 = v820
		goto L288
	} else {
		goto L289
	}
L284:
	;
	v810 = int32(-173)
	goto L283
L285:
	;
	goto L286
L286:
	;
	v809 = F_sp_unsigned_bin_size(m, v805)
	mBase = m.M
	v810 = v809
	goto L283
L287:
	;
	v980 = v869
	goto L9
L288:
	;
	m.G0 = v818 + int32(144)
	goto L287
L289:
	;
	if v802 == int32(0) {
		v869 = v820
		goto L288
	} else {
		goto L290
	}
L290:
	;
	if v821 < int32(0) {
		v869 = v820
		goto L288
	} else {
		goto L291
	}
L291:
	;
	if v801 != v821 {
		v869 = v820
		goto L288
	} else {
		goto L292
	}
L292:
	;
	if v804 == int32(-1) {
		goto L294
	} else {
		goto L295
	}
L293:
	;
	v844 = int32(-250)
	if base.Ui32(v801^int32(-1)) < base.Ui32(v842) {
		v869 = v844
		goto L288
	} else {
		goto L305
	}
L294:
	;
	if v810<<(uint(int32(3))%32) == int32(1024) {
		goto L297
	} else {
		goto L298
	}
L295:
	;
	goto L296
L296:
	;
	v838 = int32(-250)
	if v801 < v804 {
		v869 = v838
		goto L288
	} else {
		goto L303
	}
L297:
	;
	v834 = int32(62)
	goto L299
L298:
	;
	v834 = v801
	goto L299
L299:
	;
	if v801 == int32(64) {
		goto L300
	} else {
		goto L301
	}
L300:
	;
	v837 = v834
	goto L302
L301:
	;
	v837 = v801
	goto L302
L302:
	;
	v842 = v837
	goto L293
L303:
	;
	if v804 < int32(-1) {
		v869 = v838
		goto L288
	} else {
		goto L304
	}
L304:
	;
	v842 = v804
	goto L293
L305:
	;
	v848 = v801 + v842
	if v784 != v848 {
		v869 = v844
		goto L288
	} else {
		goto L306
	}
L306:
	;
	v852 = v848 + int32(8)
	if base.Ui32(int32(136)) < base.Ui32(v852) {
		v869 = int32(-132)
		goto L288
	} else {
		goto L307
	}
L307:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 0, 8))) = int64(0)
	v858 = v818 | int32(8)
	if v801 != 0 {
		goto L308
	} else {
		goto L309
	}
L308:
	;
	base.MemoryCopy(m, v858, v800, v801)
	goto L310
L309:
	;
	goto L310
L310:
	;
	if v842 != 0 {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	base.MemoryCopy(m, v801+v858, v802, v842)
	goto L313
L312:
	;
	goto L313
L313:
	;
	v862 = F_wc_Hash(m, v803, v818, v852, v818, v801)
	mBase = m.M
	if v862 != 0 {
		v869 = v862
		goto L288
	} else {
		goto L314
	}
L314:
	;
	v866 = F_memcmp(m, v818, v802+v842, v801)
	mBase = m.M
	if v866 != 0 {
		goto L315
	} else {
		goto L316
	}
L315:
	;
	v867 = int32(-193)
	goto L317
L316:
	;
	v867 = int32(0)
	goto L317
L317:
	;
	v869 = v867
	goto L288
L318:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1152, 4))) = v908
	if v875 == v17 {
		goto L332
	} else {
		goto L333
	}
L319:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1156, 4))) = v906
	v908 = v905
	goto L318
L320:
	;
	v905 = v903
	v906 = int32(9)
	goto L319
L321:
	;
	v903 = int32(15939994)
	goto L320
L322:
	;
	v903 = int32(15939985)
	goto L320
L323:
	;
	v903 = int32(15939976)
	goto L320
L324:
	;
	v903 = int32(15939967)
	goto L320
L325:
	;
	v903 = int32(15939958)
	goto L320
L326:
	;
	v903 = int32(15939949)
	goto L320
L327:
	;
	if v876 == int32(55217117) {
		goto L328
	} else {
		goto L329
	}
L328:
	;
	v905 = int32(15939936)
	v906 = int32(8)
	goto L319
L329:
	;
	goto L330
L330:
	;
	if v876 != int32(2097410353) {
		v908 = v877
		goto L318
	} else {
		goto L331
	}
L331:
	;
	v905 = int32(15939944)
	v906 = int32(5)
	goto L319
L332:
	;
	if v874 != 0 {
		goto L335
	} else {
		goto L336
	}
L333:
	;
	v916 = v875
	goto L334
L334:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1196, 4))) = v874
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1192, 4))) = v916
	v926 = F_SizeASN_Items(m, int32(15940752), v17+int32(1104), int32(5), v17+int32(1100))
	mBase = m.M
	if v926 != 0 {
		goto L339
	} else {
		goto L340
	}
L335:
	;
	base.MemoryCopy(m, v17+int32(1024), v875, v874)
	goto L337
L336:
	;
	goto L337
L337:
	;
	v916 = v17 + int32(1024)
	goto L334
L338:
	;
	v980 = int32(-155)
	goto L9
L339:
	;
	v933 = int32(0)
	goto L341
L340:
	;
	v931 = F_SetASN_Items(m, int32(15940752), v17+int32(1104), int32(5), v17)
	mBase = m.M
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1100, 4)))
	v933 = v932
	goto L341
L341:
	;
	if v933 != v784 {
		goto L338
	} else {
		goto L342
	}
L342:
	;
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v935 == int32(0) {
		goto L338
	} else {
		goto L343
	}
L343:
	;
	v938 = int32(0)
	if v784 == v938 {
		v962 = v938
		goto L345
	} else {
		goto L346
	}
L344:
	;
	if v962 != 0 {
		goto L338
	} else {
		goto L353
	}
L345:
	;
	goto L344
L346:
	;
	v943 = v935
	v944 = v17
	v945 = v784
	goto L347
L347:
	;
	v949 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 0, 1))))
	v950 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 0, 1))))
	if v949 == v950 {
		goto L349
	} else {
		goto L350
	}
L348:
	;
	v962 = v949 - v950
	goto L345
L349:
	;
	v952 = int32(1)
	v957 = v945 - v952
	if v957 != 0 {
		v943 = v943 + v952
		v944 = v944 + v952
		v945 = v957
		goto L347
	} else {
		goto L352
	}
L350:
	;
	goto L351
L351:
	;
	goto L348
L352:
	;
	v962 = v938
	goto L345
L353:
	;
	v980 = int32(0)
	goto L9
L354:
	;
	v973 = int32(-155)
	goto L356
L355:
	;
	v973 = int32(0)
	goto L356
L356:
	;
	v980 = v973
	goto L9
L357:
	;
	v990 = v980
	goto L1
}
func F_check_limit_num(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	return base.B2i32(base.Ui32(int32(65535)) < base.Ui32(v3))
}
func F_check_skipped_lsn(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64) {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	v2 = l1
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8)))
	if v2 <= v12 {
		m.G0 = v9 + int32(32)
		return
	} else {
		v14 = int32(19001468)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001468, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001468, 0, 4))) = v16 + int32(1)
		if base.Ui32(int32(9)) < base.Ui32(v16) {
			m.G0 = v9 + int32(32)
			return
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1547, 1))))
			v25 = v23 + int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1547, 1))) = uint8(v25)
			if v23 != 0 {
				m.G0 = v9 + int32(32)
				return
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if l2 != 0 {
					v30 = int32(1164)
				} else {
					v30 = int32(1172)
				}
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v30)), 0, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(16))), 0, 8))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v32
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = uint32(v2)
				v39 = int64(base.Ui64(v2) >> (uint(int64(32)) % 64))
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = uint32(v39)
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
				F_eprint(m, v42, int32(8427299), v9)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return
				} else {
					v46 = int32(19001464)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001464, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001464, 0, 4))) = v48 + int32(1)
					m.G0 = v9 + int32(32)
					return
				}
			}
		}
	}
}
func F_chk_index_down_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int64
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v54 int32
	_ = v54
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v94 int64
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v108 int32
	_ = v108
	v14 = m.G0
	v16 = v14 - int32(112)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 8)))
	v20 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 2))))
	if base.Ui64(v19) < base.Ui64(l3+v20) {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 592, 4)))
		v28 = F_my_seek(m, v24, int64(0), int32(2), int32(2048))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			v33 = v16 + int32(80)
			v35 = F_longlong10_to_str(m, l3, v33, int32(-10))
			mBase = m.M
			v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 2))))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 8)))
			v40 = v16 + int32(48)
			v42 = F_longlong10_to_str(m, v38, v40, int32(-10))
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v40
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v33
			F_mi_check_print_error(m, l0, int32(8514602), v16+int32(32))
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				v51 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 2))))
				if base.Ui64(v28) < base.Ui64(l3+v51) {
					v108 = int32(1)
					m.G0 = v16 + int32(112)
					return v108
				} else {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 8))) = v28 & (int64(0) - v51)
					if l3&int64(1023) != int64(0) {
						v68 = v16 + int32(80)
						v70 = F_longlong10_to_str(m, l3, v68, int32(-10))
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(1024)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v68
						F_mi_check_print_error(m, l0, int32(8431614), v16+int32(16))
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return int32(0)
						} else {
							v108 = int32(1)
							m.G0 = v16 + int32(112)
							return v108
						}
					} else {
						v79 = int32(0)
						v81 = F__mi_fetch_keypage(m, l1, l2, l3, l4, v79)
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
							return int32(0)
						} else {
							if v81 == int32(0) {
								v86 = v16 + int32(80)
								v88 = F_longlong10_to_str(m, l3, v86, int32(-10))
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v86
								F_mi_check_print_error(m, l0, int32(8513180), v16)
								mBase = m.M
								v92 = m.ExcPending
								if v92 != 0 {
									return int32(0)
								} else {
									v108 = int32(1)
									m.G0 = v16 + int32(112)
									return v108
								}
							} else {
								v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 8)))
								v94 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 2))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 8))) = v93 + v94
								v97 = F_chk_index_1(m, l0, l1, l2, l3, l4, l5, l6, l7)
								mBase = m.M
								v98 = m.ExcPending
								if v98 != 0 {
									return int32(0)
								} else {
									if v97 == int32(0) {
										v108 = v79
									} else {
										v108 = int32(1)
									}
									m.G0 = v16 + int32(112)
									return v108
								}
							}
						}
					}
				}
			}
		}
	} else {
		if l3&int64(1023) != int64(0) {
			v68 = v16 + int32(80)
			v70 = F_longlong10_to_str(m, l3, v68, int32(-10))
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(1024)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v68
			F_mi_check_print_error(m, l0, int32(8431614), v16+int32(16))
			mBase = m.M
			v78 = m.ExcPending
			if v78 != 0 {
				return int32(0)
			} else {
				v108 = int32(1)
				m.G0 = v16 + int32(112)
				return v108
			}
		} else {
			v79 = int32(0)
			v81 = F__mi_fetch_keypage(m, l1, l2, l3, l4, v79)
			mBase = m.M
			v82 = m.ExcPending
			if v82 != 0 {
				return int32(0)
			} else {
				if v81 == int32(0) {
					v86 = v16 + int32(80)
					v88 = F_longlong10_to_str(m, l3, v86, int32(-10))
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v86
					F_mi_check_print_error(m, l0, int32(8513180), v16)
					mBase = m.M
					v92 = m.ExcPending
					if v92 != 0 {
						return int32(0)
					} else {
						v108 = int32(1)
						m.G0 = v16 + int32(112)
						return v108
					}
				} else {
					v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 8)))
					v94 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 2))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 8))) = v93 + v94
					v97 = F_chk_index_1(m, l0, l1, l2, l3, l4, l5, l6, l7)
					mBase = m.M
					v98 = m.ExcPending
					if v98 != 0 {
						return int32(0)
					} else {
						if v97 == int32(0) {
							v108 = v79
						} else {
							v108 = int32(1)
						}
						m.G0 = v16 + int32(112)
						return v108
					}
				}
			}
		}
	}
}
func F_cleanup_dirname(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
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
	var v302 int32
	_ = v302
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v438 int32
	_ = v438
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v499 int32
	_ = v499
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v529 int32
	_ = v529
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v553 int32
	_ = v553
	v9 = m.G0
	v11 = v9 - int32(528)
	m.G0 = v11
	v13 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 523, 1))) = uint8(v13)
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8861549, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 524, 2))) = uint16(v16)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8861551, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 526, 1))) = uint8(v19)
	v22 = l1
	v23 = v11
	v26 = v11
	goto L1
L1:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v29)
	if v29 != int32(47) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v547 = int32(1)
	v22 = v22 + v547
	v23 = v541 + v547
	v26 = v544
	goto L1
L4:
	;
	if v29 != 0 {
		v541 = v23
		v544 = v26
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v39 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v39)
	v41 = v23 - v26
	if base.Ui32(int32(4)) <= base.Ui32(v41) {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	v33 = F___stpcpy(m, l0, v11)
	mBase = m.M
	goto L8
L8:
	;
	m.G0 = v11 + int32(528)
	return v23 - v11
L9:
	;
	if v529 != int32(46) {
		v541 = v23
		v544 = v26
		goto L3
	} else {
		goto L162
	}
L10:
	;
	if v41 == int32(1) {
		v541 = v23
		v544 = v26
		goto L3
	} else {
		goto L161
	}
L11:
	;
	v522 = v23 - int32(1)
	v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 1))))
	if v523 != int32(47) {
		v529 = v523
		goto L9
	} else {
		goto L160
	}
L12:
	;
	if v41 <= int32(0) {
		v541 = v23
		v544 = v26
		goto L3
	} else {
		goto L158
	}
L13:
	;
	v45 = v23 - int32(3)
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 2))))
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 523, 2))))
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(2))), 0, 1))))
	v53 = v11 + int32(525)
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	if v46^v47|(v51^v54) != 0 {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if v41 != int32(2) {
		goto L12
	} else {
		goto L156
	}
L16:
	;
	if v26 == v45 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v541 = v45
	v544 = v26
	goto L3
L18:
	;
	goto L19
L19:
	;
	v59 = v23 - int32(4)
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	if v60 == int32(126) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if base.Ui32(v26) <= base.Ui32(v339) {
		goto L113
	} else {
		goto L114
	}
L21:
	;
	if v59 != v26 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v196 = v59
	v197 = v60
	goto L23
L23:
	;
	if v197&int32(255) != int32(46) {
		v339 = v196
		goto L20
	} else {
		goto L65
	}
L24:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23-int32(5))), 0, 1))))
	if v66 != int32(47) {
		v339 = v59
		goto L20
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893928, 0, 4)))
	if v70 == int32(0) {
		v541 = v23
		v544 = v26
		goto L3
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	if (v11^v70)&int32(3) != 0 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	v189 = v185 - int32(1)
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
	if v190 == int32(47) {
		goto L62
	} else {
		goto L63
	}
L30:
	;
	v185 = v180
	goto L29
L31:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))) = uint8(v158)
	if v158&int32(255) == int32(0) {
		goto L56
	} else {
		goto L57
	}
L32:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	v156 = v11
	v157 = v70
	v158 = v78
	goto L31
L33:
	;
	goto L34
L34:
	;
	if v70&int32(3) == int32(0) {
		v127 = v11
		v128 = v70
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v135 = int32(-2139062144)
	if (int32(16843008)-v132|v132)&v135 != v135 {
		v156 = v127
		v157 = v128
		v158 = v132
		goto L31
	} else {
		goto L52
	}
L36:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v83)
	if v83 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v185 = v11
	goto L29
L38:
	;
	goto L39
L39:
	;
	v87 = int32(1)
	v88 = v11 + v87
	v90 = v70 + v87
	if v90&int32(3) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v127 = v88
	v128 = v90
	goto L35
L41:
	;
	goto L42
L42:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v95)
	if v95 == int32(0) {
		v180 = v88
		goto L30
	} else {
		goto L43
	}
L43:
	;
	v99 = int32(2)
	v100 = v11 + v99
	v102 = v70 + v99
	if v102&int32(3) == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v127 = v100
	v128 = v102
	goto L35
L45:
	;
	goto L46
L46:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))) = uint8(v107)
	if v107 == int32(0) {
		v180 = v100
		goto L30
	} else {
		goto L47
	}
L47:
	;
	v111 = int32(3)
	v112 = v11 + v111
	v114 = v70 + v111
	if v114&v111 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v127 = v112
	v128 = v114
	goto L35
L49:
	;
	goto L50
L50:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))) = uint8(v119)
	if v119 == int32(0) {
		v180 = v112
		goto L30
	} else {
		goto L51
	}
L51:
	;
	v123 = int32(4)
	v127 = v11 + v123
	v128 = v70 + v123
	goto L35
L52:
	;
	v139 = v127
	v140 = v128
	v141 = v132
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4))) = v141
	v144 = int32(4)
	v145 = v139 + v144
	v148 = v140 + v144
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v152 = int32(-2139062144)
	if (int32(16843008)-v149|v149)&v152 == v152 {
		v139 = v145
		v140 = v148
		v141 = v149
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v156 = v145
	v157 = v148
	v158 = v149
	goto L31
L55:
	;
	goto L54
L56:
	;
	v185 = v156
	goto L29
L57:
	;
	goto L58
L58:
	;
	v169 = v157 + int32(1)
	v170 = v156
	goto L59
L59:
	;
	v171 = int32(1)
	v172 = v170 + v171
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))) = uint8(v173)
	if v173 != 0 {
		v169 = v169 + v171
		v170 = v172
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v180 = v172
	goto L30
L61:
	;
	goto L60
L62:
	;
	v193 = v185 - int32(2)
	goto L64
L63:
	;
	v193 = v189
	goto L64
L64:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))))
	v196 = v193
	v197 = v194
	goto L23
L65:
	;
	if v196 != v26 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196-int32(1))), 0, 1))))
	if v205 != int32(47) {
		v339 = v196
		goto L20
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v210 = F_my_getwd(m, int32(18893952), int32(512))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L68
L70:
	;
	return int32(0)
L71:
	;
	if v210 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v541 = v196 + int32(4)
	v544 = v26
	goto L3
L73:
	;
	goto L74
L74:
	;
	v216 = int32(18893952)
	if (v11^v216)&int32(3) != 0 {
		goto L78
	} else {
		goto L79
	}
L75:
	;
	v333 = v329 - int32(1)
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
	if v334 == int32(47) {
		goto L108
	} else {
		goto L109
	}
L76:
	;
	v329 = v316
	goto L75
L77:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))) = uint8(v302)
	if v302&int32(255) == int32(0) {
		goto L102
	} else {
		goto L103
	}
L78:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18893952, 0, 1))))
	v300 = v11
	v301 = v216
	v302 = v222
	goto L77
L79:
	;
	goto L80
L80:
	;
	goto L81
L81:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893952, 0, 4)))
	v279 = int32(-2139062144)
	if (int32(16843008)-v276|v276)&v279 != v279 {
		v300 = v11
		v301 = v216
		v302 = v276
		goto L77
	} else {
		goto L98
	}
L98:
	;
	v283 = v11
	v284 = v216
	v285 = v276
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = v285
	v288 = int32(4)
	v289 = v283 + v288
	v292 = v284 + v288
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v296 = int32(-2139062144)
	if (int32(16843008)-v293|v293)&v296 == v296 {
		v283 = v289
		v284 = v292
		v285 = v293
		goto L99
	} else {
		goto L101
	}
L100:
	;
	v300 = v289
	v301 = v292
	v302 = v293
	goto L77
L101:
	;
	goto L100
L102:
	;
	v329 = v300
	goto L75
L103:
	;
	goto L104
L104:
	;
	v313 = v301 + int32(1)
	v314 = v300
	goto L105
L105:
	;
	v315 = int32(1)
	v316 = v314 + v315
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))) = uint8(v317)
	if v317 != 0 {
		v313 = v313 + v315
		v314 = v316
		goto L105
	} else {
		goto L107
	}
L106:
	;
	goto L76
L107:
	;
	goto L106
L108:
	;
	v337 = v329 - int32(2)
	goto L110
L109:
	;
	v337 = v333
	goto L110
L110:
	;
	v339 = v337
	goto L20
L111:
	;
	v389 = v339 + int32(1)
	v391 = v11 + int32(523)
	if (v389^v391)&int32(3) != 0 {
		goto L126
	} else {
		goto L127
	}
L112:
	;
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+int32(1))), 0, 1))))
	if v368 == int32(126) {
		goto L111
	} else {
		goto L121
	}
L113:
	;
	v343 = v339
	goto L116
L114:
	;
	v357 = v339
	goto L115
L115:
	;
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 1, 1))))
	if v363 == int32(126) {
		goto L111
	} else {
		goto L120
	}
L116:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))))
	if v349 == int32(47) {
		goto L112
	} else {
		goto L118
	}
L117:
	;
	v357 = v353
	goto L115
L118:
	;
	v353 = v343 - int32(1)
	if base.Ui32(v26) <= base.Ui32(v353) {
		v343 = v353
		goto L116
	} else {
		goto L119
	}
L119:
	;
	goto L117
L120:
	;
	v541 = v357
	v544 = v26
	goto L3
L121:
	;
	v371 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 2))))
	v372 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 523, 2))))
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+int32(2))), 0, 1))))
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	if v371^v372|(v376^v377) != 0 {
		v541 = v343
		v544 = v26
		goto L3
	} else {
		goto L122
	}
L122:
	;
	goto L111
L123:
	;
	v505 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 1))) = uint8(v505)
	v541 = v504
	v544 = v26
	goto L3
L124:
	;
	v504 = v499
	goto L123
L125:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 1))) = uint8(v477)
	if v477&int32(255) == int32(0) {
		goto L150
	} else {
		goto L151
	}
L126:
	;
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))))
	v475 = v389
	v476 = v391
	v477 = v397
	goto L125
L127:
	;
	goto L128
L128:
	;
	if v391&int32(3) == int32(0) {
		v446 = v389
		v447 = v391
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4)))
	v454 = int32(-2139062144)
	if (int32(16843008)-v451|v451)&v454 != v454 {
		v475 = v446
		v476 = v447
		v477 = v451
		goto L125
	} else {
		goto L146
	}
L130:
	;
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))) = uint8(v402)
	if v402 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v504 = v389
	goto L123
L132:
	;
	goto L133
L133:
	;
	v407 = v339 + int32(2)
	v409 = v11 + int32(524)
	if v409&int32(3) == int32(0) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v446 = v407
	v447 = v409
	goto L129
L135:
	;
	goto L136
L136:
	;
	v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))) = uint8(v414)
	if v414 == int32(0) {
		v499 = v407
		goto L124
	} else {
		goto L137
	}
L137:
	;
	v553 = int32(3)
	v419 = v339 + v553
	v421 = v11 + int32(525)
	if v421&v553 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v446 = v419
	v447 = v421
	goto L129
L139:
	;
	goto L140
L140:
	;
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))) = uint8(v426)
	if v426 == int32(0) {
		v499 = v419
		goto L124
	} else {
		goto L141
	}
L141:
	;
	v431 = v339 + int32(4)
	v433 = v11 + int32(526)
	if v433&int32(3) == int32(0) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v446 = v431
	v447 = v433
	goto L129
L143:
	;
	goto L144
L144:
	;
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))) = uint8(v438)
	if v438 == int32(0) {
		v499 = v431
		goto L124
	} else {
		goto L145
	}
L145:
	;
	v446 = v339 + int32(5)
	v447 = v11 + int32(527)
	goto L129
L146:
	;
	v458 = v446
	v459 = v447
	v460 = v451
	goto L147
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4))) = v460
	v463 = int32(4)
	v464 = v458 + v463
	v467 = v459 + v463
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4)))
	v471 = int32(-2139062144)
	if (int32(16843008)-v468|v468)&v471 == v471 {
		v458 = v464
		v459 = v467
		v460 = v468
		goto L147
	} else {
		goto L149
	}
L148:
	;
	v475 = v464
	v476 = v467
	v477 = v468
	goto L125
L149:
	;
	goto L148
L150:
	;
	v504 = v475
	goto L123
L151:
	;
	goto L152
L152:
	;
	v488 = v476 + int32(1)
	v489 = v475
	goto L153
L153:
	;
	v490 = int32(1)
	v491 = v489 + v490
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 1))) = uint8(v492)
	if v492 != 0 {
		v488 = v488 + v490
		v489 = v491
		goto L153
	} else {
		goto L155
	}
L154:
	;
	v499 = v491
	goto L124
L155:
	;
	goto L154
L156:
	;
	v509 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
	v510 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 524, 2))))
	if v509 != v510 {
		goto L11
	} else {
		goto L157
	}
L157:
	;
	v541 = v23
	v544 = v23
	goto L3
L158:
	;
	v517 = v23 - int32(1)
	v518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))))
	if v518 != int32(47) {
		goto L10
	} else {
		goto L159
	}
L159:
	;
	v541 = v517
	v544 = v26
	goto L3
L160:
	;
	v541 = v522
	v544 = v26
	goto L3
L161:
	;
	v529 = v518
	goto L9
L162:
	;
	v534 = v23 - int32(2)
	v535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 1))))
	if v535 == int32(47) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v538 = v534
	goto L165
L164:
	;
	v538 = v23
	goto L165
L165:
	;
	v541 = v538
	v544 = v26
	goto L3
}
func F_cmdfunc_key(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(1040)
	m.G0 = v9
	if l0 == v3 {
		v115 = v3
		m.G0 = v9 + int32(1040)
		return v115
	} else {
		if l1 == int32(0) {
			v115 = int32(-3)
			m.G0 = v9 + int32(1040)
			return v115
		} else {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
			if v16&int32(32) == int32(0) {
				v115 = int32(-2)
				m.G0 = v9 + int32(1040)
				return v115
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v22 != 0 {
					v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 125, 2))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(1024)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9 + int32(16)
					v31 = F_wolfssl_read_file_static(m, l1, v9+int32(4), v9)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						if v31 != 0 {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
							v52 = v35
							v53 = int32(0)
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							if v54 == int32(0) {
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v61 == int32(0) {
									v115 = v53
									m.G0 = v9 + int32(1040)
									return v115
								} else {
									if v53 == int32(0) {
										v115 = v53
										m.G0 = v9 + int32(1040)
										return v115
									} else {
										v71 = int32(1)
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if v72 == int32(0) {
											v115 = v71
											m.G0 = v9 + int32(1040)
											return v115
										} else {
											v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 804, 4)))
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(1024)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9 + int32(16)
											v84 = F_wolfssl_read_file_static(m, l1, v9+int32(4), v9)
											mBase = m.M
											v85 = m.ExcPending
											if v85 != 0 {
												return int32(0)
											} else {
												if v84 != 0 {
													v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
													v104 = v86
													v105 = int32(0)
													v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
													if v106 == int32(0) {
														v115 = v105
														m.G0 = v9 + int32(1040)
														return v115
													} else {
														if v104 == int32(0) {
															v115 = v105
															m.G0 = v9 + int32(1040)
															return v115
														} else {
															F_wolfSSL_Free(m, v104)
															mBase = m.M
															v112 = m.ExcPending
															if v112 != 0 {
																return int32(0)
															} else {
																v115 = v105
																m.G0 = v9 + int32(1040)
																return v115
															}
														}
													}
												} else {
													v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
													v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
													v90 = int32(1)
													v92 = int32(0)
													v100 = F_ProcessBuffer(m, v76, v88, v89, v90, v90, v72, v92, v92, int32(base.Ui32(v75^int32(-1))>>(uint(int32(11))%32))&v90, v9)
													mBase = m.M
													v101 = m.ExcPending
													if v101 != 0 {
														return int32(0)
													} else {
														v104 = v88
														v105 = base.B2i32(v100 == int32(1))
														v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
														if v106 == int32(0) {
															v115 = v105
															m.G0 = v9 + int32(1040)
															return v115
														} else {
															if v104 == int32(0) {
																v115 = v105
																m.G0 = v9 + int32(1040)
																return v115
															} else {
																F_wolfSSL_Free(m, v104)
																mBase = m.M
																v112 = m.ExcPending
																if v112 != 0 {
																	return int32(0)
																} else {
																	v115 = v105
																	m.G0 = v9 + int32(1040)
																	return v115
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
								if v52 == int32(0) {
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v61 == int32(0) {
										v115 = v53
										m.G0 = v9 + int32(1040)
										return v115
									} else {
										if v53 == int32(0) {
											v115 = v53
											m.G0 = v9 + int32(1040)
											return v115
										} else {
											v71 = int32(1)
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v72 == int32(0) {
												v115 = v71
												m.G0 = v9 + int32(1040)
												return v115
											} else {
												v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 804, 4)))
												v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(1024)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9 + int32(16)
												v84 = F_wolfssl_read_file_static(m, l1, v9+int32(4), v9)
												mBase = m.M
												v85 = m.ExcPending
												if v85 != 0 {
													return int32(0)
												} else {
													if v84 != 0 {
														v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
														v104 = v86
														v105 = int32(0)
														v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
														if v106 == int32(0) {
															v115 = v105
															m.G0 = v9 + int32(1040)
															return v115
														} else {
															if v104 == int32(0) {
																v115 = v105
																m.G0 = v9 + int32(1040)
																return v115
															} else {
																F_wolfSSL_Free(m, v104)
																mBase = m.M
																v112 = m.ExcPending
																if v112 != 0 {
																	return int32(0)
																} else {
																	v115 = v105
																	m.G0 = v9 + int32(1040)
																	return v115
																}
															}
														}
													} else {
														v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
														v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
														v90 = int32(1)
														v92 = int32(0)
														v100 = F_ProcessBuffer(m, v76, v88, v89, v90, v90, v72, v92, v92, int32(base.Ui32(v75^int32(-1))>>(uint(int32(11))%32))&v90, v9)
														mBase = m.M
														v101 = m.ExcPending
														if v101 != 0 {
															return int32(0)
														} else {
															v104 = v88
															v105 = base.B2i32(v100 == int32(1))
															v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
															if v106 == int32(0) {
																v115 = v105
																m.G0 = v9 + int32(1040)
																return v115
															} else {
																if v104 == int32(0) {
																	v115 = v105
																	m.G0 = v9 + int32(1040)
																	return v115
																} else {
																	F_wolfSSL_Free(m, v104)
																	mBase = m.M
																	v112 = m.ExcPending
																	if v112 != 0 {
																		return int32(0)
																	} else {
																		v115 = v105
																		m.G0 = v9 + int32(1040)
																		return v115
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
									F_wolfSSL_Free(m, v52)
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return int32(0)
									} else {
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v61 == int32(0) {
											v115 = v53
											m.G0 = v9 + int32(1040)
											return v115
										} else {
											if v53 == int32(0) {
												v115 = v53
												m.G0 = v9 + int32(1040)
												return v115
											} else {
												v71 = int32(1)
												v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												if v72 == int32(0) {
													v115 = v71
													m.G0 = v9 + int32(1040)
													return v115
												} else {
													v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 804, 4)))
													v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(1024)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9 + int32(16)
													v84 = F_wolfssl_read_file_static(m, l1, v9+int32(4), v9)
													mBase = m.M
													v85 = m.ExcPending
													if v85 != 0 {
														return int32(0)
													} else {
														if v84 != 0 {
															v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
															v104 = v86
															v105 = int32(0)
															v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
															if v106 == int32(0) {
																v115 = v105
																m.G0 = v9 + int32(1040)
																return v115
															} else {
																if v104 == int32(0) {
																	v115 = v105
																	m.G0 = v9 + int32(1040)
																	return v115
																} else {
																	F_wolfSSL_Free(m, v104)
																	mBase = m.M
																	v112 = m.ExcPending
																	if v112 != 0 {
																		return int32(0)
																	} else {
																		v115 = v105
																		m.G0 = v9 + int32(1040)
																		return v115
																	}
																}
															}
														} else {
															v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
															v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
															v90 = int32(1)
															v92 = int32(0)
															v100 = F_ProcessBuffer(m, v76, v88, v89, v90, v90, v72, v92, v92, int32(base.Ui32(v75^int32(-1))>>(uint(int32(11))%32))&v90, v9)
															mBase = m.M
															v101 = m.ExcPending
															if v101 != 0 {
																return int32(0)
															} else {
																v104 = v88
																v105 = base.B2i32(v100 == int32(1))
																v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																if v106 == int32(0) {
																	v115 = v105
																	m.G0 = v9 + int32(1040)
																	return v115
																} else {
																	if v104 == int32(0) {
																		v115 = v105
																		m.G0 = v9 + int32(1040)
																		return v115
																	} else {
																		F_wolfSSL_Free(m, v104)
																		mBase = m.M
																		v112 = m.ExcPending
																		if v112 != 0 {
																			return int32(0)
																		} else {
																			v115 = v105
																			m.G0 = v9 + int32(1040)
																			return v115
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
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
							v39 = int32(1)
							v41 = int32(0)
							v48 = F_ProcessBuffer(m, v22, v37, v38, v39, v39, v41, v41, v41, base.B2i32(v23&int32(2) == v41), v9)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								v52 = v37
								v53 = base.B2i32(v48 == int32(1))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								if v54 == int32(0) {
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v61 == int32(0) {
										v115 = v53
										m.G0 = v9 + int32(1040)
										return v115
									} else {
										if v53 == int32(0) {
											v115 = v53
											m.G0 = v9 + int32(1040)
											return v115
										} else {
											v71 = int32(1)
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v72 == int32(0) {
												v115 = v71
												m.G0 = v9 + int32(1040)
												return v115
											} else {
												v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 804, 4)))
												v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(1024)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9 + int32(16)
												v84 = F_wolfssl_read_file_static(m, l1, v9+int32(4), v9)
												mBase = m.M
												v85 = m.ExcPending
												if v85 != 0 {
													return int32(0)
												} else {
													if v84 != 0 {
														v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
														v104 = v86
														v105 = int32(0)
														v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
														if v106 == int32(0) {
															v115 = v105
															m.G0 = v9 + int32(1040)
															return v115
														} else {
															if v104 == int32(0) {
																v115 = v105
																m.G0 = v9 + int32(1040)
																return v115
															} else {
																F_wolfSSL_Free(m, v104)
																mBase = m.M
																v112 = m.ExcPending
																if v112 != 0 {
																	return int32(0)
																} else {
																	v115 = v105
																	m.G0 = v9 + int32(1040)
																	return v115
																}
															}
														}
													} else {
														v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
														v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
														v90 = int32(1)
														v92 = int32(0)
														v100 = F_ProcessBuffer(m, v76, v88, v89, v90, v90, v72, v92, v92, int32(base.Ui32(v75^int32(-1))>>(uint(int32(11))%32))&v90, v9)
														mBase = m.M
														v101 = m.ExcPending
														if v101 != 0 {
															return int32(0)
														} else {
															v104 = v88
															v105 = base.B2i32(v100 == int32(1))
															v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
															if v106 == int32(0) {
																v115 = v105
																m.G0 = v9 + int32(1040)
																return v115
															} else {
																if v104 == int32(0) {
																	v115 = v105
																	m.G0 = v9 + int32(1040)
																	return v115
																} else {
																	F_wolfSSL_Free(m, v104)
																	mBase = m.M
																	v112 = m.ExcPending
																	if v112 != 0 {
																		return int32(0)
																	} else {
																		v115 = v105
																		m.G0 = v9 + int32(1040)
																		return v115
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
									if v52 == int32(0) {
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v61 == int32(0) {
											v115 = v53
											m.G0 = v9 + int32(1040)
											return v115
										} else {
											if v53 == int32(0) {
												v115 = v53
												m.G0 = v9 + int32(1040)
												return v115
											} else {
												v71 = int32(1)
												v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												if v72 == int32(0) {
													v115 = v71
													m.G0 = v9 + int32(1040)
													return v115
												} else {
													v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 804, 4)))
													v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(1024)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9 + int32(16)
													v84 = F_wolfssl_read_file_static(m, l1, v9+int32(4), v9)
													mBase = m.M
													v85 = m.ExcPending
													if v85 != 0 {
														return int32(0)
													} else {
														if v84 != 0 {
															v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
															v104 = v86
															v105 = int32(0)
															v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
															if v106 == int32(0) {
																v115 = v105
																m.G0 = v9 + int32(1040)
																return v115
															} else {
																if v104 == int32(0) {
																	v115 = v105
																	m.G0 = v9 + int32(1040)
																	return v115
																} else {
																	F_wolfSSL_Free(m, v104)
																	mBase = m.M
																	v112 = m.ExcPending
																	if v112 != 0 {
																		return int32(0)
																	} else {
																		v115 = v105
																		m.G0 = v9 + int32(1040)
																		return v115
																	}
																}
															}
														} else {
															v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
															v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
															v90 = int32(1)
															v92 = int32(0)
															v100 = F_ProcessBuffer(m, v76, v88, v89, v90, v90, v72, v92, v92, int32(base.Ui32(v75^int32(-1))>>(uint(int32(11))%32))&v90, v9)
															mBase = m.M
															v101 = m.ExcPending
															if v101 != 0 {
																return int32(0)
															} else {
																v104 = v88
																v105 = base.B2i32(v100 == int32(1))
																v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																if v106 == int32(0) {
																	v115 = v105
																	m.G0 = v9 + int32(1040)
																	return v115
																} else {
																	if v104 == int32(0) {
																		v115 = v105
																		m.G0 = v9 + int32(1040)
																		return v115
																	} else {
																		F_wolfSSL_Free(m, v104)
																		mBase = m.M
																		v112 = m.ExcPending
																		if v112 != 0 {
																			return int32(0)
																		} else {
																			v115 = v105
																			m.G0 = v9 + int32(1040)
																			return v115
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
										F_wolfSSL_Free(m, v52)
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											return int32(0)
										} else {
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if v61 == int32(0) {
												v115 = v53
												m.G0 = v9 + int32(1040)
												return v115
											} else {
												if v53 == int32(0) {
													v115 = v53
													m.G0 = v9 + int32(1040)
													return v115
												} else {
													v71 = int32(1)
													v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
													if v72 == int32(0) {
														v115 = v71
														m.G0 = v9 + int32(1040)
														return v115
													} else {
														v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 804, 4)))
														v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(1024)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9 + int32(16)
														v84 = F_wolfssl_read_file_static(m, l1, v9+int32(4), v9)
														mBase = m.M
														v85 = m.ExcPending
														if v85 != 0 {
															return int32(0)
														} else {
															if v84 != 0 {
																v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
																v104 = v86
																v105 = int32(0)
																v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																if v106 == int32(0) {
																	v115 = v105
																	m.G0 = v9 + int32(1040)
																	return v115
																} else {
																	if v104 == int32(0) {
																		v115 = v105
																		m.G0 = v9 + int32(1040)
																		return v115
																	} else {
																		F_wolfSSL_Free(m, v104)
																		mBase = m.M
																		v112 = m.ExcPending
																		if v112 != 0 {
																			return int32(0)
																		} else {
																			v115 = v105
																			m.G0 = v9 + int32(1040)
																			return v115
																		}
																	}
																}
															} else {
																v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
																v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
																v90 = int32(1)
																v92 = int32(0)
																v100 = F_ProcessBuffer(m, v76, v88, v89, v90, v90, v72, v92, v92, int32(base.Ui32(v75^int32(-1))>>(uint(int32(11))%32))&v90, v9)
																mBase = m.M
																v101 = m.ExcPending
																if v101 != 0 {
																	return int32(0)
																} else {
																	v104 = v88
																	v105 = base.B2i32(v100 == int32(1))
																	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																	if v106 == int32(0) {
																		v115 = v105
																		m.G0 = v9 + int32(1040)
																		return v115
																	} else {
																		if v104 == int32(0) {
																			v115 = v105
																			m.G0 = v9 + int32(1040)
																			return v115
																		} else {
																			F_wolfSSL_Free(m, v104)
																			mBase = m.M
																			v112 = m.ExcPending
																			if v112 != 0 {
																				return int32(0)
																			} else {
																				v115 = v105
																				m.G0 = v9 + int32(1040)
																				return v115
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
					v71 = int32(-3)
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v72 == int32(0) {
						v115 = v71
						m.G0 = v9 + int32(1040)
						return v115
					} else {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 804, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(1024)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9 + int32(16)
						v84 = F_wolfssl_read_file_static(m, l1, v9+int32(4), v9)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							return int32(0)
						} else {
							if v84 != 0 {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
								v104 = v86
								v105 = int32(0)
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								if v106 == int32(0) {
									v115 = v105
									m.G0 = v9 + int32(1040)
									return v115
								} else {
									if v104 == int32(0) {
										v115 = v105
										m.G0 = v9 + int32(1040)
										return v115
									} else {
										F_wolfSSL_Free(m, v104)
										mBase = m.M
										v112 = m.ExcPending
										if v112 != 0 {
											return int32(0)
										} else {
											v115 = v105
											m.G0 = v9 + int32(1040)
											return v115
										}
									}
								}
							} else {
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
								v90 = int32(1)
								v92 = int32(0)
								v100 = F_ProcessBuffer(m, v76, v88, v89, v90, v90, v72, v92, v92, int32(base.Ui32(v75^int32(-1))>>(uint(int32(11))%32))&v90, v9)
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
									return int32(0)
								} else {
									v104 = v88
									v105 = base.B2i32(v100 == int32(1))
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									if v106 == int32(0) {
										v115 = v105
										m.G0 = v9 + int32(1040)
										return v115
									} else {
										if v104 == int32(0) {
											v115 = v105
											m.G0 = v9 + int32(1040)
											return v115
										} else {
											F_wolfSSL_Free(m, v104)
											mBase = m.M
											v112 = m.ExcPending
											if v112 != 0 {
												return int32(0)
											} else {
												v115 = v105
												m.G0 = v9 + int32(1040)
												return v115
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
func F_compile_class_juxtaposition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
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
	var v91 int32
	_ = v91
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v94, v94__h uint64
	_, _ = v94, v94__h
	var v95, v95__h uint64
	_, _ = v95, v95__h
	var v98 int32
	_ = v98
	var v99, v99__h uint64
	_, _ = v99, v99__h
	var v101, v101__h uint64
	_, _ = v101, v101__h
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v164, v164__h uint64
	_, _ = v164, v164__h
	var v166, v166__h uint64
	_, _ = v166, v166__h
	var v167, v167__h uint64
	_, _ = v167, v167__h
	var v170 int32
	_ = v170
	var v171, v171__h uint64
	_, _ = v171, v171__h
	var v173, v173__h uint64
	_, _ = v173, v173__h
	var v174, v174__h uint64
	_, _ = v174, v174__h
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v245, v245__h uint64
	_, _ = v245, v245__h
	var v247, v247__h uint64
	_, _ = v247, v247__h
	var v248, v248__h uint64
	_, _ = v248, v248__h
	var v251 int32
	_ = v251
	var v252, v252__h uint64
	_, _ = v252, v252__h
	var v254, v254__h uint64
	_, _ = v254, v254__h
	var v255, v255__h uint64
	_, _ = v255, v255__h
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v280 int32
	_ = v280
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v330, v330__h uint64
	_, _ = v330, v330__h
	var v332, v332__h uint64
	_, _ = v332, v332__h
	var v333, v333__h uint64
	_, _ = v333, v333__h
	var v336 int32
	_ = v336
	var v337, v337__h uint64
	_, _ = v337, v337__h
	var v339, v339__h uint64
	_, _ = v339, v339__h
	var v340, v340__h uint64
	_, _ = v340, v340__h
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v378 int32
	_ = v378
	v7 = int32(0)
	v11 = m.G0
	v13 = v11 + int32(-64)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4))) = v17
	v23 = F_compile_class_operand(m, l0, l1, v11+int32(-4), v11+int32(-8), l4, l5)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 - int32(-64)
	return v378
L2:
	;
	return int32(0)
L3:
	;
	if v23 == int32(0) {
		v378 = v7
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v30 == int32(-2146631680) {
		v362 = v29
		goto L5
	} else {
		goto L6
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v362
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v366
	v378 = int32(1)
	goto L1
L6:
	;
	if base.Ui32(int32(-262146)) < base.Ui32(v30+int32(2142765055)) {
		v362 = v29
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if l1 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L61
L9:
	;
	if l5 == int32(0) {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if l5 != 0 {
		goto L27
	} else {
		goto L28
	}
L12:
	;
	goto L13
L13:
	;
	v58 = F_compile_class_operand(m, l0, int32(0), v11+int32(-4), v11+int32(-8), v11+int32(-52), l5)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L2
	} else {
		goto L15
	}
L14:
	;
	v362 = v105
	goto L5
L15:
	;
	if v58 == int32(0) {
		v378 = v7
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))))
	if v62 == int32(7) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v91 = int32(12)
	v98 = int32(28)
	base.Simd_p_fx754(m, l4, v13)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	if v106 == int32(-2146631680) {
		v362 = v105
		goto L5
	} else {
		goto L25
	}
L18:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
	if v65 == int32(7) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v85)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v86
	goto L17
L20:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v85 = v62
	v86 = v68
	goto L19
L21:
	;
	goto L22
L22:
	;
	v69 = int32(6)
	if v62 == v69 {
		v85 = v69
		v86 = int32(1)
		goto L19
	} else {
		goto L23
	}
L23:
	;
	if v65 == int32(6) {
		goto L17
	} else {
		goto L24
	}
L24:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v76 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v75 + v76
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v85 = int32(0)
	v86 = v80 + v81 + v76
	goto L19
L25:
	;
	if base.Ui32(v106+int32(2142765055)) < base.Ui32(int32(-262145)) {
		goto L13
	} else {
		goto L26
	}
L26:
	;
	goto L14
L27:
	;
	goto L30
L28:
	;
	goto L29
L29:
	;
	goto L44
L30:
	;
	v130 = F_compile_class_operand(m, l0, int32(1), v11+int32(-4), v11+int32(-8), v11+int32(-52), l5)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L2
	} else {
		goto L32
	}
L32:
	;
	if v130 == int32(0) {
		v378 = v7
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))))
	if v134 == int32(6) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v163 = int32(12)
	v170 = int32(28)
	base.Simd_p_fx755(m, l4, v13)
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	if v178 == int32(-2146631680) {
		v362 = v177
		goto L5
	} else {
		goto L42
	}
L35:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
	if v137 == int32(6) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v157)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v158
	goto L34
L37:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v157 = v134
	v158 = v140
	goto L36
L38:
	;
	goto L39
L39:
	;
	v141 = int32(7)
	if v134 == v141 {
		v157 = v141
		v158 = int32(1)
		goto L36
	} else {
		goto L40
	}
L40:
	;
	if v137 == int32(7) {
		goto L34
	} else {
		goto L41
	}
L41:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v148 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v147 + v148
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v157 = int32(0)
	v158 = v152 + v153 + v148
	goto L36
L42:
	;
	if base.Ui32(v178+int32(2142765055)) < base.Ui32(int32(-262145)) {
		goto L30
	} else {
		goto L43
	}
L43:
	;
	v362 = v177
	goto L5
L44:
	;
	v203 = F_compile_class_operand(m, l0, int32(1), v11+int32(-4), v11+int32(-8), v11+int32(-52), int32(0))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L2
	} else {
		goto L46
	}
L45:
	;
	v362 = v262
	goto L5
L46:
	;
	if v203 == int32(0) {
		v378 = v7
		goto L1
	} else {
		goto L47
	}
L47:
	;
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))))
	if v207 == int32(6) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v244 = int32(12)
	v251 = int32(28)
	base.Simd_p_fx755(m, l4, v13)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4))) = v258 + v259
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4)))
	if v263 == int32(-2146631680) {
		v362 = v262
		goto L5
	} else {
		goto L59
	}
L49:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
	if v210 == int32(6) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v239)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v238
	goto L48
L51:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	if v213 == int32(0) {
		v238 = v213
		v239 = v207
		goto L50
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	if v207 == int32(7) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	base.MemoryCopy(m, v216, v217, v213)
	v238 = v213
	v239 = v207
	goto L50
L55:
	;
	v221 = int32(7)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))) = uint8(v221)
	v238 = int32(1)
	v239 = v221
	goto L50
L56:
	;
	goto L57
L57:
	;
	if v210 == int32(7) {
		goto L48
	} else {
		goto L58
	}
L58:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v231 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v229)), 0, 1))) = uint8(v231)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v238 = v228 + v233 + v231
	v239 = int32(0)
	goto L50
L59:
	;
	if base.Ui32(v263+int32(2142765055)) < base.Ui32(int32(-262145)) {
		goto L44
	} else {
		goto L60
	}
L60:
	;
	goto L45
L61:
	;
	v280 = int32(0)
	v288 = F_compile_class_operand(m, l0, v280, v11+int32(-4), v11+int32(-8), v11+int32(-52), v280)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L2
	} else {
		goto L63
	}
L62:
	;
	v362 = v347
	goto L5
L63:
	;
	if v288 == int32(0) {
		v378 = v7
		goto L1
	} else {
		goto L64
	}
L64:
	;
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))))
	if v292 == int32(7) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v329 = int32(12)
	v336 = int32(28)
	base.Simd_p_fx754(m, l4, v13)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4))) = v343 + v344
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4)))
	if v348 == int32(-2146631680) {
		v362 = v347
		goto L5
	} else {
		goto L76
	}
L66:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
	if v295 == int32(7) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v323
	goto L65
L68:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	if v298 == int32(0) {
		v323 = v298
		v324 = v292
		goto L67
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	if v292 == int32(6) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	base.MemoryCopy(m, v301, v302, v298)
	v323 = v298
	v324 = v292
	goto L67
L72:
	;
	v306 = int32(6)
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))) = uint8(v306)
	v323 = int32(1)
	v324 = v306
	goto L67
L73:
	;
	goto L74
L74:
	;
	if v295 == int32(6) {
		goto L65
	} else {
		goto L75
	}
L75:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v316 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+v314)), 0, 1))) = uint8(v316)
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v323 = v313 + v318 + int32(1)
	v324 = int32(0)
	goto L67
L76:
	;
	if base.Ui32(v348+int32(2142765055)) < base.Ui32(int32(-262145)) {
		goto L61
	} else {
		goto L77
	}
L77:
	;
	goto L62
}
func F_compile_class_operand(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v49 int64
	_ = v49
	var v57 int32
	_ = v57
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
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
	var v119 int32
	_ = v119
	var v125 int64
	_ = v125
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v145, v145__h uint64
	_, _ = v145, v145__h
	var v148 int32
	_ = v148
	var v149, v149__h uint64
	_, _ = v149, v149__h
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v185, v185__h uint64
	_, _ = v185, v185__h
	var v187, v187__h uint64
	_, _ = v187, v187__h
	var v188 int32
	_ = v188
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v234 int32
	_ = v234
	v12, v12__h = 0x0, 0x0
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v22
	if l5 != 0 {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
		v26 = v24
	} else {
		v26 = int32(0)
	}
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v29 = v27 & int32(-65536)
	switch int32(base.Ui32(v27+int32(2146828288)) >> (uint(int32(16)) % 32)) {
	case 0, 4:
		if v27&int32(1) != 0 {
			v73 = F_compile_eclass_nested(m, l0, l1, v18+int32(12), v18+int32(8), l4, l5)
			mBase = m.M
			v76 = m.ExcPending
			if v76 != 0 {
				return int32(0)
			} else {
				if v73 == int32(0) {
					v234 = int32(0)
				} else {
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
					v215 = v82
					v216 = v79 + int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v215
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v216
					v234 = int32(1)
				}
				m.G0 = v18 + int32(16)
				return v234
			}
		} else {
			v85 = v20 + int32(4)
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v95 = l0 + int32(16)
			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v98 = F__pcre2_compile_class_not_nested_8(m, v87, v88, v85, v18+int32(8), base.B2i32(l1 == base.B2i32(v29 != int32(-2146566144))), v95, v96, v97, l5)
			mBase = m.M
			v99 = m.ExcPending
			if v99 != 0 {
				return int32(0)
			} else {
				if base.Ui32(v98) <= base.Ui32(v85) {
					v234 = int32(0)
				} else {
					if v27&int32(-327680) == int32(-2146828288) {
						v107 = int32(4)
					} else {
						v107 = int32(0)
					}
					if l5 != 0 {
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
						v110 = v108 - v26
					} else {
						v110 = int32(0)
					}
					v111 = v98 + v107
					v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
					if base.Ui32(int32(2)) <= base.Ui32(v112-int32(110)) {
						if v112 != int32(13) {
							v179 = int32(5)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v179)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v179)
							v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v185, v185__h = base.Simd_p_v128_load_rng(m, v183, int32(88), int32(88), int32(32))
							v187, v187__h = base.Simd_p_v128_load_nc(m, v183, int32(104))
							v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v188 + (v110 - v22)
							base.Simd_p_v128_store(m, l4, int32(28), v187, v187__h)
							base.Simd_p_v128_store(m, l4, int32(12), v185, v185__h)
							v198 = v111
							v199 = v188
						} else {
							v119 = int32(6)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v119)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v119)
							v125 = int64(-1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 36, 8))) = v125
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 8))) = v125
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 8))) = v125
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 8))) = v125
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
							v198 = v111
							v199 = v133
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(1)
						v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
						if v138 == int32(110) {
							v141 = int32(7)
						} else {
							v141 = int32(6)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v141)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v141)
						v148 = int32(1)
						v145, v145__h, v149, v149__h = base.Simd_p_fx756(m, v22, l4, v148)
						v153 = v22 + v148
						if l5 != 0 {
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
							v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v154 + (v155 - v153)
						} else {
						}
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
						if v159 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
							v198 = v111
							v199 = v153
						} else {
							v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
							if v160 != int32(7) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
								v198 = v111
								v199 = v153
							} else {
								v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(12))), 0, 4)))
								if v165 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
									v198 = v111
									v199 = v153
								} else {
									v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
									if v166 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
										v198 = v111
										v199 = v153
									} else {
										v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
										if v167 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
											v198 = v111
											v199 = v153
										} else {
											v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
											if v168 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
												v198 = v111
												v199 = v153
											} else {
												v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4)))
												if v169 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
													v198 = v111
													v199 = v153
												} else {
													v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4)))
													if v170 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
														v198 = v111
														v199 = v153
													} else {
														v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 36, 4)))
														if v171 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
															v198 = v111
															v199 = v153
														} else {
															v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
															if v172 == int32(0) {
																v198 = v111
																v199 = v153
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
																v198 = v111
																v199 = v153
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
					if l5 != 0 {
						v205 = int32(0)
					} else {
						v205 = v22
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
					if l5 == int32(0) {
						v215 = v199
						v216 = v198
					} else {
						v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v209 + (v199 - v22)
						v215 = v22
						v216 = v198
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v215
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v216
					v234 = int32(1)
				}
				m.G0 = v18 + int32(16)
				return v234
			}
		}
	case 1, 2:
		v34 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v34
		v37 = l4 + int32(12)
		v39 = v22 + v34
		v41 = v20 + int32(4)
		if base.B2i32(v29 == int32(-2146762752)) == l1 {
			v45 = int32(6)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v45)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v45)
			v49 = int64(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 8))) = v49
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 8))) = v49
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 8))) = v49
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8))) = v49
			v198 = v41
			v199 = v39
		} else {
			v57 = int32(7)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v57)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v57)
			v61, v61__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v37, int32(16), v61, v61__h)
			base.Simd_p_v128_store(m, v37, int32(0), v12, v12__h)
			v198 = v41
			v199 = v39
		}
		if l5 != 0 {
			v205 = int32(0)
		} else {
			v205 = v22
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
		if l5 == int32(0) {
			v215 = v199
			v216 = v198
		} else {
			v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v209 + (v199 - v22)
			v215 = v22
			v216 = v198
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v215
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v216
		v234 = int32(1)
		m.G0 = v18 + int32(16)
		return v234
	default:
		v85 = v20
		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v95 = l0 + int32(16)
		v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v98 = F__pcre2_compile_class_not_nested_8(m, v87, v88, v85, v18+int32(8), base.B2i32(l1 == base.B2i32(v29 != int32(-2146566144))), v95, v96, v97, l5)
		mBase = m.M
		v99 = m.ExcPending
		if v99 != 0 {
			return int32(0)
		} else {
			if base.Ui32(v98) <= base.Ui32(v85) {
				v234 = int32(0)
			} else {
				if v27&int32(-327680) == int32(-2146828288) {
					v107 = int32(4)
				} else {
					v107 = int32(0)
				}
				if l5 != 0 {
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
					v110 = v108 - v26
				} else {
					v110 = int32(0)
				}
				v111 = v98 + v107
				v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
				if base.Ui32(int32(2)) <= base.Ui32(v112-int32(110)) {
					if v112 != int32(13) {
						v179 = int32(5)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v179)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v179)
						v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v185, v185__h = base.Simd_p_v128_load_rng(m, v183, int32(88), int32(88), int32(32))
						v187, v187__h = base.Simd_p_v128_load_nc(m, v183, int32(104))
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v188 + (v110 - v22)
						base.Simd_p_v128_store(m, l4, int32(28), v187, v187__h)
						base.Simd_p_v128_store(m, l4, int32(12), v185, v185__h)
						v198 = v111
						v199 = v188
					} else {
						v119 = int32(6)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v119)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v119)
						v125 = int64(-1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 36, 8))) = v125
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 8))) = v125
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 8))) = v125
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 8))) = v125
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
						v198 = v111
						v199 = v133
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(1)
					v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
					if v138 == int32(110) {
						v141 = int32(7)
					} else {
						v141 = int32(6)
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v141)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v141)
					v148 = int32(1)
					v145, v145__h, v149, v149__h = base.Simd_p_fx756(m, v22, l4, v148)
					v153 = v22 + v148
					if l5 != 0 {
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
						v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v154 + (v155 - v153)
					} else {
					}
					v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
					if v159 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
						v198 = v111
						v199 = v153
					} else {
						v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
						if v160 != int32(7) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
							v198 = v111
							v199 = v153
						} else {
							v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(12))), 0, 4)))
							if v165 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
								v198 = v111
								v199 = v153
							} else {
								v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
								if v166 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
									v198 = v111
									v199 = v153
								} else {
									v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
									if v167 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
										v198 = v111
										v199 = v153
									} else {
										v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
										if v168 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
											v198 = v111
											v199 = v153
										} else {
											v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4)))
											if v169 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
												v198 = v111
												v199 = v153
											} else {
												v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4)))
												if v170 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
													v198 = v111
													v199 = v153
												} else {
													v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 36, 4)))
													if v171 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
														v198 = v111
														v199 = v153
													} else {
														v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
														if v172 == int32(0) {
															v198 = v111
															v199 = v153
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(1)
															v198 = v111
															v199 = v153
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
				if l5 != 0 {
					v205 = int32(0)
				} else {
					v205 = v22
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
				if l5 == int32(0) {
					v215 = v199
					v216 = v198
				} else {
					v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v209 + (v199 - v22)
					v215 = v22
					v216 = v198
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v215
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v216
				v234 = int32(1)
			}
			m.G0 = v18 + int32(16)
			return v234
		}
	}
}
func F_connect(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int64
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	base.MemoryFill(m, v8+int32(2), int32(0), int32(110))
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if base.Ui32(l2) < base.Ui32(int32(16)) {
		if base.Ui32(l2) < base.Ui32(int32(32)) {
			if base.Ui32(l2) < base.Ui32(int32(3)) {
				v103 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(65535)
				v113 = int32(-1)
			} else {
				if v15&int32(65535) != int32(3) {
					v103 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(65535)
					v113 = int32(-1)
				} else {
					v74 = int32(3)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 1))) = uint8(v74)
					v77 = l2 - int32(2)
					if base.Ui32(int32(107)) < base.Ui32(v77) {
						v103 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(65535)
						v113 = int32(-1)
					} else {
						if v77 != 0 {
							base.MemoryCopy(m, v8+int32(4), l1+int32(2), v77)
						} else {
						}
						v88 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(2)+l2)), 0, 1))) = uint8(v88)
						v92 = int32(0)
						v95 = m.Wasix_32v1.Sock_connect(m, l0, v8+int32(2))
						mBase = m.M
						v97 = v95 & int32(65535)
						if v97 == v92 {
							v113 = v92
						} else {
							v100 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v97
							v113 = int32(-1)
						}
					}
				}
			}
		} else {
			if v15&int32(65535) != int32(2) {
				if base.Ui32(l2) < base.Ui32(int32(3)) {
					v103 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(65535)
					v113 = int32(-1)
				} else {
					if v15&int32(65535) != int32(3) {
						v103 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(65535)
						v113 = int32(-1)
					} else {
						v74 = int32(3)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 1))) = uint8(v74)
						v77 = l2 - int32(2)
						if base.Ui32(int32(107)) < base.Ui32(v77) {
							v103 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(65535)
							v113 = int32(-1)
						} else {
							if v77 != 0 {
								base.MemoryCopy(m, v8+int32(4), l1+int32(2), v77)
							} else {
							}
							v88 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(2)+l2)), 0, 1))) = uint8(v88)
							v92 = int32(0)
							v95 = m.Wasix_32v1.Sock_connect(m, l0, v8+int32(2))
							mBase = m.M
							v97 = v95 & int32(65535)
							if v97 == v92 {
								v113 = v92
							} else {
								v100 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v97
								v113 = int32(-1)
							}
						}
					}
				}
			} else {
				v41 = int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 1))) = uint8(v41)
				v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
				v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(16))), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(14))), 0, 8))) = v48
				v50 = int32(8)
				v56 = (v43<<(uint(v50)%32) | int32(base.Ui32(v43)>>(uint(v50)%32))) & int32(65535)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 2))) = uint16(v56)
				v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 6, 8))) = v58
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v61 = int32(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 22, 4))) = base.I32_rotr(v60, v61)
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 26, 4))) = base.I32_rotr(v64, v61)
				v92 = int32(0)
				v95 = m.Wasix_32v1.Sock_connect(m, l0, v8+int32(2))
				mBase = m.M
				v97 = v95 & int32(65535)
				if v97 == v92 {
					v113 = v92
				} else {
					v100 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v97
					v113 = int32(-1)
				}
			}
		}
	} else {
		if v15&int32(65535) != int32(1) {
			if base.Ui32(l2) < base.Ui32(int32(32)) {
				if base.Ui32(l2) < base.Ui32(int32(3)) {
					v103 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(65535)
					v113 = int32(-1)
				} else {
					if v15&int32(65535) != int32(3) {
						v103 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(65535)
						v113 = int32(-1)
					} else {
						v74 = int32(3)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 1))) = uint8(v74)
						v77 = l2 - int32(2)
						if base.Ui32(int32(107)) < base.Ui32(v77) {
							v103 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(65535)
							v113 = int32(-1)
						} else {
							if v77 != 0 {
								base.MemoryCopy(m, v8+int32(4), l1+int32(2), v77)
							} else {
							}
							v88 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(2)+l2)), 0, 1))) = uint8(v88)
							v92 = int32(0)
							v95 = m.Wasix_32v1.Sock_connect(m, l0, v8+int32(2))
							mBase = m.M
							v97 = v95 & int32(65535)
							if v97 == v92 {
								v113 = v92
							} else {
								v100 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v97
								v113 = int32(-1)
							}
						}
					}
				}
			} else {
				if v15&int32(65535) != int32(2) {
					if base.Ui32(l2) < base.Ui32(int32(3)) {
						v103 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(65535)
						v113 = int32(-1)
					} else {
						if v15&int32(65535) != int32(3) {
							v103 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(65535)
							v113 = int32(-1)
						} else {
							v74 = int32(3)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 1))) = uint8(v74)
							v77 = l2 - int32(2)
							if base.Ui32(int32(107)) < base.Ui32(v77) {
								v103 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(65535)
								v113 = int32(-1)
							} else {
								if v77 != 0 {
									base.MemoryCopy(m, v8+int32(4), l1+int32(2), v77)
								} else {
								}
								v88 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(2)+l2)), 0, 1))) = uint8(v88)
								v92 = int32(0)
								v95 = m.Wasix_32v1.Sock_connect(m, l0, v8+int32(2))
								mBase = m.M
								v97 = v95 & int32(65535)
								if v97 == v92 {
									v113 = v92
								} else {
									v100 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v97
									v113 = int32(-1)
								}
							}
						}
					}
				} else {
					v41 = int32(2)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 1))) = uint8(v41)
					v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
					v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(16))), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(14))), 0, 8))) = v48
					v50 = int32(8)
					v56 = (v43<<(uint(v50)%32) | int32(base.Ui32(v43)>>(uint(v50)%32))) & int32(65535)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 2))) = uint16(v56)
					v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 6, 8))) = v58
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v61 = int32(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 22, 4))) = base.I32_rotr(v60, v61)
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 26, 4))) = base.I32_rotr(v64, v61)
					v92 = int32(0)
					v95 = m.Wasix_32v1.Sock_connect(m, l0, v8+int32(2))
					mBase = m.M
					v97 = v95 & int32(65535)
					if v97 == v92 {
						v113 = v92
					} else {
						v100 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v97
						v113 = int32(-1)
					}
				}
			}
		} else {
			v22 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 1))) = uint8(v22)
			v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
			v25 = int32(8)
			v31 = (v24<<(uint(v25)%32) | int32(base.Ui32(v24)>>(uint(v25)%32))) & int32(65535)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 2))) = uint16(v31)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 6, 4))) = v33
			v92 = int32(0)
			v95 = m.Wasix_32v1.Sock_connect(m, l0, v8+int32(2))
			mBase = m.M
			v97 = v95 & int32(65535)
			if v97 == v92 {
				v113 = v92
			} else {
				v100 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v97
				v113 = int32(-1)
			}
		}
	}
	m.G0 = v8 + int32(112)
	return v113
}
func F_copy_decode_table_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	v8 = l1
	v9 = l2
	for {
		v14 = v8 + int32(2)
		v17 = l0 + v8<<(uint(int32(1))%32)
		v18 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
		if int32(0) <= v18 {
			v21 = int32(2)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v21)
			v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
			v31 = v14
			v32 = v9 + v23<<(uint(int32(1))%32)
			for {
				v37 = v31 + int32(2)
				v40 = l0 + v31<<(uint(int32(1))%32)
				v41 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))))
				if int32(0) <= v41 {
					v44 = int32(2)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))) = uint16(v44)
					v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))))
					v50 = F_copy_decode_table_2(m, l0, v37, v32+v46<<(uint(int32(1))%32))
					mBase = m.M
					v52 = v50
				} else {
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))) = uint16(v41)
					v52 = v37
				}
				v53 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2, 2))))
				if int32(0) <= v53 {
					v56 = int32(2)
					v60 = v52 + (v31 ^ int32(-1))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v56)), 0, 2))) = uint16(v60)
					v63 = v32 + v56
					v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 2))))
					v31 = v52
					v32 = v63 + v64<<(uint(int32(1))%32)
					continue
				} else {
					break
				}
				break
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v31<<(uint(int32(1))%32)+int32(2))), 0, 2))) = uint16(v53)
			v75 = v52
		} else {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v18)
			v75 = v14
		}
		v76 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2, 2))))
		if int32(0) <= v76 {
			v79 = int32(2)
			v83 = v75 + (v8 ^ int32(-1))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v79)), 0, 2))) = uint16(v83)
			v86 = v9 + v79
			v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 2))))
			v8 = v75
			v9 = v86 + v87<<(uint(int32(1))%32)
			continue
		} else {
			break
		}
		break
	}
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v8<<(uint(int32(1))%32)+int32(2))), 0, 2))) = uint16(v76)
	return v75
}
func F_createExtFromStr(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82, v82__h uint64
	_, _ = v82, v82__h
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int64
	_ = v143
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int64
	_ = v164
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v236, v236__h uint64
	_, _ = v236, v236__h
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v274, v274__h uint64
	_, _ = v274, v274__h
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v320 int32
	_ = v320
	v5, v5__h = 0x0, 0x0
	v11 = F_wolfSSL_Malloc(m, int32(132))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 == int32(0) {
			return int32(0)
		} else {
			base.MemoryFill(m, v11, int32(0), int32(132))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = l0
			v24 = v11 + int32(8)
			switch base.I32_rotl(l0-int32(2145000874), int32(16)) {
			case 0:
				v259 = F_strlen(m, l1)
				mBase = m.M
				if v259 < int32(0) {
					F_wolfSSL_X509_EXTENSION_free(m, v11)
					mBase = m.M
					v320 = m.ExcPending
					if v320 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					if base.Ui32(int32(64)) <= base.Ui32(v259) {
						v266 = F_wolfSSL_Malloc(m, v259+int32(1))
						mBase = m.M
						v267 = m.ExcPending
						if v267 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v266
							if v266 == int32(0) {
								F_wolfSSL_X509_EXTENSION_free(m, v11)
								mBase = m.M
								v320 = m.ExcPending
								if v320 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))))
								v285 = v266
								v286 = v271 | int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))) = uint8(v286)
								if v259 != 0 {
									base.MemoryCopy(m, v285, l1, v259)
								} else {
								}
								v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4)))
								v291 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v259)), 0, 1))) = uint8(v291)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = int32(2145000874)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v259
								return v11
							}
						}
					} else {
						v274, v274__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v24, int32(48), v274, v274__h)
						base.Simd_p_v128_store(m, v24, int32(32), v5, v5__h)
						base.Simd_p_v128_store(m, v24, int32(16), v5, v5__h)
						v281 = int32(0)
						base.Simd_p_v128_store(m, v24, v281, v5, v5__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v24
						v285 = v24
						v286 = v281
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))) = uint8(v286)
						if v259 != 0 {
							base.MemoryCopy(m, v285, l1, v259)
						} else {
						}
						v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4)))
						v291 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v259)), 0, 1))) = uint8(v291)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = int32(2145000874)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v259
						return v11
					}
				}
			default:
				F_wolfSSL_X509_EXTENSION_free(m, v11)
				mBase = m.M
				v320 = m.ExcPending
				if v320 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			case 2, 23:
				v29 = F_strlen(m, l1)
				mBase = m.M
				if v29 < int32(0) {
					F_wolfSSL_X509_EXTENSION_free(m, v11)
					mBase = m.M
					v320 = m.ExcPending
					if v320 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					if base.Ui32(int32(64)) <= base.Ui32(v29) {
						v36 = F_wolfSSL_Malloc(m, v29+int32(1))
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v36
							if v36 == int32(0) {
								F_wolfSSL_X509_EXTENSION_free(m, v11)
								mBase = m.M
								v320 = m.ExcPending
								if v320 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))))
								v55 = v36
								v56 = v41 | int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))) = uint8(v56)
								if v29 != 0 {
									base.MemoryCopy(m, v55, l1, v29)
								} else {
								}
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4)))
								v61 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v29)), 0, 1))) = uint8(v61)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = int32(12)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v29
								return v11
							}
						}
					} else {
						v44, v44__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v24, int32(48), v44, v44__h)
						base.Simd_p_v128_store(m, v24, int32(32), v5, v5__h)
						base.Simd_p_v128_store(m, v24, int32(16), v5, v5__h)
						v51 = int32(0)
						base.Simd_p_v128_store(m, v24, v51, v5, v5__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v24
						v55 = v24
						v56 = v51
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))) = uint8(v56)
						if v29 != 0 {
							base.MemoryCopy(m, v55, l1, v29)
						} else {
						}
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4)))
						v61 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v29)), 0, 1))) = uint8(v61)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = int32(12)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v29
						return v11
					}
				}
			case 20:
				v67 = F_strlen(m, l1)
				mBase = m.M
				if v67 < int32(0) {
					F_wolfSSL_X509_EXTENSION_free(m, v11)
					mBase = m.M
					v320 = m.ExcPending
					if v320 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					if base.Ui32(int32(64)) <= base.Ui32(v67) {
						v74 = F_wolfSSL_Malloc(m, v67+int32(1))
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v74
							if v74 == int32(0) {
								F_wolfSSL_X509_EXTENSION_free(m, v11)
								mBase = m.M
								v320 = m.ExcPending
								if v320 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))))
								v93 = v74
								v94 = v79 | int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))) = uint8(v94)
								if v67 != 0 {
									base.MemoryCopy(m, v93, l1, v67)
								} else {
								}
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4)))
								v99 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v67)), 0, 1))) = uint8(v99)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v67
								v105 = F_wolfSSL_Malloc(m, int32(24))
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									if v105 == int32(0) {
										F_wolfSSL_X509_EXTENSION_free(m, v11)
										mBase = m.M
										v320 = m.ExcPending
										if v320 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										v109 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4))) = v109
										v111, v111__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v105, v109, v111, v111__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4))) = v105
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4))) = int32(1)
										v118 = F_wolfSSL_Malloc(m, int32(8))
										mBase = m.M
										v119 = m.ExcPending
										if v119 != 0 {
											return int32(0)
										} else {
											if v118 == int32(0) {
												F_wolfSSL_X509_EXTENSION_free(m, v11)
												mBase = m.M
												v320 = m.ExcPending
												if v320 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8))) = int64(0)
												v125 = F_wolfSSL_Malloc(m, int32(88))
												mBase = m.M
												v126 = m.ExcPending
												if v126 != 0 {
													return int32(0)
												} else {
													if v125 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = int32(0)
														F_wolfSSL_GENERAL_NAME_type_free(m, v118)
														mBase = m.M
														v307 = m.ExcPending
														if v307 != 0 {
															return int32(0)
														} else {
															F_wolfSSL_Free(m, v118)
															mBase = m.M
															v309 = m.ExcPending
															if v309 != 0 {
																return int32(0)
															} else {
																F_wolfSSL_X509_EXTENSION_free(m, v11)
																mBase = m.M
																v320 = m.ExcPending
																if v320 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															}
														}
													} else {
														v131 = int32(0)
														base.MemoryFill(m, v125, v131, int32(88))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(9)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v125
														v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
														if v137 == v131 {
															v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
															if v140 == int32(5) {
																v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8)))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 8))) = v143
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4))) = v118
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(1)
															v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
															v214 = F_wolfSSL_ASN1_STRING_set(m, v212, l1, int32(-1))
															mBase = m.M
															v215 = m.ExcPending
															if v215 != 0 {
																return int32(0)
															} else {
																if v214 == int32(0) {
																	F_wolfSSL_X509_EXTENSION_free(m, v11)
																	mBase = m.M
																	v320 = m.ExcPending
																	if v320 != 0 {
																		return int32(0)
																	} else {
																		return int32(0)
																	}
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(2)
																	return v11
																}
															}
														} else {
															v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4)))
															v150 = F_wolfSSL_Malloc(m, int32(24))
															mBase = m.M
															v151 = m.ExcPending
															if v151 != 0 {
																return int32(0)
															} else {
																if v150 == int32(0) {
																	F_wolfSSL_GENERAL_NAME_type_free(m, v118)
																	mBase = m.M
																	v307 = m.ExcPending
																	if v307 != 0 {
																		return int32(0)
																	} else {
																		F_wolfSSL_Free(m, v118)
																		mBase = m.M
																		v309 = m.ExcPending
																		if v309 != 0 {
																			return int32(0)
																		} else {
																			F_wolfSSL_X509_EXTENSION_free(m, v11)
																			mBase = m.M
																			v320 = m.ExcPending
																			if v320 != 0 {
																				return int32(0)
																			} else {
																				return int32(0)
																			}
																		}
																	}
																} else {
																	base.Simd_p_v128_store(m, v150, int32(0), v5, v5__h)
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 16, 8))) = int64(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 4))) = v148
																	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
																	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 20, 4))) = v160
																	if v160 == int32(5) {
																		v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8)))
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 8))) = v164
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4))) = v118
																	}
																	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = v167 + int32(1)
																	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4)))
																	if v171 == int32(0) {
																		v187 = v159
																		v194 = v105
																	} else {
																		v174 = v159
																		v182 = v171
																		for {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v174
																			v185 = v174 - int32(1)
																			v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 16, 4)))
																			if v186 != 0 {
																				v174 = v185
																				v182 = v186
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v187 = v185
																		v194 = v182
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = v187
																	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 16, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 16, 4))) = v197
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 16, 4))) = v150
																	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
																	if v200 <= int32(0) {
																		F_wolfSSL_GENERAL_NAME_type_free(m, v118)
																		mBase = m.M
																		v307 = m.ExcPending
																		if v307 != 0 {
																			return int32(0)
																		} else {
																			F_wolfSSL_Free(m, v118)
																			mBase = m.M
																			v309 = m.ExcPending
																			if v309 != 0 {
																				return int32(0)
																			} else {
																				F_wolfSSL_X509_EXTENSION_free(m, v11)
																				mBase = m.M
																				v320 = m.ExcPending
																				if v320 != 0 {
																					return int32(0)
																				} else {
																					return int32(0)
																				}
																			}
																		}
																	} else {
																		v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
																		v214 = F_wolfSSL_ASN1_STRING_set(m, v212, l1, int32(-1))
																		mBase = m.M
																		v215 = m.ExcPending
																		if v215 != 0 {
																			return int32(0)
																		} else {
																			if v214 == int32(0) {
																				F_wolfSSL_X509_EXTENSION_free(m, v11)
																				mBase = m.M
																				v320 = m.ExcPending
																				if v320 != 0 {
																					return int32(0)
																				} else {
																					return int32(0)
																				}
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(2)
																				return v11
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
						v82, v82__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v24, int32(48), v82, v82__h)
						base.Simd_p_v128_store(m, v24, int32(32), v5, v5__h)
						base.Simd_p_v128_store(m, v24, int32(16), v5, v5__h)
						v89 = int32(0)
						base.Simd_p_v128_store(m, v24, v89, v5, v5__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v24
						v93 = v24
						v94 = v89
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))) = uint8(v94)
						if v67 != 0 {
							base.MemoryCopy(m, v93, l1, v67)
						} else {
						}
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4)))
						v99 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v67)), 0, 1))) = uint8(v99)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v67
						v105 = F_wolfSSL_Malloc(m, int32(24))
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							if v105 == int32(0) {
								F_wolfSSL_X509_EXTENSION_free(m, v11)
								mBase = m.M
								v320 = m.ExcPending
								if v320 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								v109 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4))) = v109
								v111, v111__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v105, v109, v111, v111__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4))) = v105
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4))) = int32(1)
								v118 = F_wolfSSL_Malloc(m, int32(8))
								mBase = m.M
								v119 = m.ExcPending
								if v119 != 0 {
									return int32(0)
								} else {
									if v118 == int32(0) {
										F_wolfSSL_X509_EXTENSION_free(m, v11)
										mBase = m.M
										v320 = m.ExcPending
										if v320 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8))) = int64(0)
										v125 = F_wolfSSL_Malloc(m, int32(88))
										mBase = m.M
										v126 = m.ExcPending
										if v126 != 0 {
											return int32(0)
										} else {
											if v125 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = int32(0)
												F_wolfSSL_GENERAL_NAME_type_free(m, v118)
												mBase = m.M
												v307 = m.ExcPending
												if v307 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_Free(m, v118)
													mBase = m.M
													v309 = m.ExcPending
													if v309 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_X509_EXTENSION_free(m, v11)
														mBase = m.M
														v320 = m.ExcPending
														if v320 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													}
												}
											} else {
												v131 = int32(0)
												base.MemoryFill(m, v125, v131, int32(88))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(9)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v125
												v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
												if v137 == v131 {
													v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
													if v140 == int32(5) {
														v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 8))) = v143
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4))) = v118
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = int32(1)
													v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
													v214 = F_wolfSSL_ASN1_STRING_set(m, v212, l1, int32(-1))
													mBase = m.M
													v215 = m.ExcPending
													if v215 != 0 {
														return int32(0)
													} else {
														if v214 == int32(0) {
															F_wolfSSL_X509_EXTENSION_free(m, v11)
															mBase = m.M
															v320 = m.ExcPending
															if v320 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(2)
															return v11
														}
													}
												} else {
													v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4)))
													v150 = F_wolfSSL_Malloc(m, int32(24))
													mBase = m.M
													v151 = m.ExcPending
													if v151 != 0 {
														return int32(0)
													} else {
														if v150 == int32(0) {
															F_wolfSSL_GENERAL_NAME_type_free(m, v118)
															mBase = m.M
															v307 = m.ExcPending
															if v307 != 0 {
																return int32(0)
															} else {
																F_wolfSSL_Free(m, v118)
																mBase = m.M
																v309 = m.ExcPending
																if v309 != 0 {
																	return int32(0)
																} else {
																	F_wolfSSL_X509_EXTENSION_free(m, v11)
																	mBase = m.M
																	v320 = m.ExcPending
																	if v320 != 0 {
																		return int32(0)
																	} else {
																		return int32(0)
																	}
																}
															}
														} else {
															base.Simd_p_v128_store(m, v150, int32(0), v5, v5__h)
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 16, 8))) = int64(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 4))) = v148
															v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
															v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 20, 4))) = v160
															if v160 == int32(5) {
																v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8)))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 8))) = v164
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4))) = v118
															}
															v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = v167 + int32(1)
															v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4)))
															if v171 == int32(0) {
																v187 = v159
																v194 = v105
															} else {
																v174 = v159
																v182 = v171
																for {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v174
																	v185 = v174 - int32(1)
																	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 16, 4)))
																	if v186 != 0 {
																		v174 = v185
																		v182 = v186
																		continue
																	} else {
																		break
																	}
																	break
																}
																v187 = v185
																v194 = v182
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = v187
															v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 16, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 16, 4))) = v197
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 16, 4))) = v150
															v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
															if v200 <= int32(0) {
																F_wolfSSL_GENERAL_NAME_type_free(m, v118)
																mBase = m.M
																v307 = m.ExcPending
																if v307 != 0 {
																	return int32(0)
																} else {
																	F_wolfSSL_Free(m, v118)
																	mBase = m.M
																	v309 = m.ExcPending
																	if v309 != 0 {
																		return int32(0)
																	} else {
																		F_wolfSSL_X509_EXTENSION_free(m, v11)
																		mBase = m.M
																		v320 = m.ExcPending
																		if v320 != 0 {
																			return int32(0)
																		} else {
																			return int32(0)
																		}
																	}
																}
															} else {
																v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
																v214 = F_wolfSSL_ASN1_STRING_set(m, v212, l1, int32(-1))
																mBase = m.M
																v215 = m.ExcPending
																if v215 != 0 {
																	return int32(0)
																} else {
																	if v214 == int32(0) {
																		F_wolfSSL_X509_EXTENSION_free(m, v11)
																		mBase = m.M
																		v320 = m.ExcPending
																		if v320 != 0 {
																			return int32(0)
																		} else {
																			return int32(0)
																		}
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(2)
																		return v11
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
			case 22:
				v221 = F_strlen(m, l1)
				mBase = m.M
				if v221 < int32(0) {
					F_wolfSSL_X509_EXTENSION_free(m, v11)
					mBase = m.M
					v320 = m.ExcPending
					if v320 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					if base.Ui32(int32(64)) <= base.Ui32(v221) {
						v228 = F_wolfSSL_Malloc(m, v221+int32(1))
						mBase = m.M
						v229 = m.ExcPending
						if v229 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v228
							if v228 == int32(0) {
								F_wolfSSL_X509_EXTENSION_free(m, v11)
								mBase = m.M
								v320 = m.ExcPending
								if v320 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))))
								v247 = v228
								v248 = v233 | int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))) = uint8(v248)
								if v221 != 0 {
									base.MemoryCopy(m, v247, l1, v221)
								} else {
								}
								v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4)))
								v253 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v221)), 0, 1))) = uint8(v253)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = int32(2146442666)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v221
								return v11
							}
						}
					} else {
						v236, v236__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v24, int32(48), v236, v236__h)
						base.Simd_p_v128_store(m, v24, int32(32), v5, v5__h)
						base.Simd_p_v128_store(m, v24, int32(16), v5, v5__h)
						v243 = int32(0)
						base.Simd_p_v128_store(m, v24, v243, v5, v5__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v24
						v247 = v24
						v248 = v243
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))) = uint8(v248)
						if v221 != 0 {
							base.MemoryCopy(m, v247, l1, v221)
						} else {
						}
						v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4)))
						v253 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v221)), 0, 1))) = uint8(v253)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = int32(2146442666)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v221
						return v11
					}
				}
			}
		}
	}
}
func F_create_temp_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int64
	_ = v155
	var v156 int64
	_ = v156
	var v157 int64
	_ = v157
	var v161 int64
	_ = v161
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v199 int32
	_ = v199
	var v211 int32
	_ = v211
	var v223 int32
	_ = v223
	var v235 int32
	_ = v235
	var v245 int32
	_ = v245
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v281 int32
	_ = v281
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	if l1 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = F_getenv(m, int32(8742672))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v22 = l1
	goto L3
L3:
	;
	if l2 != 0 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	return int32(0)
L5:
	;
	if v16 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v21 = v16
	goto L8
L7:
	;
	v21 = int32(8539367)
	goto L8
L8:
	;
	v22 = v21
	goto L3
L9:
	;
	v24 = l2
	goto L11
L10:
	;
	v24 = int32(8840104)
	goto L11
L11:
	;
	goto L14
L12:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8720169, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 3, 4))) = v48
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8720166, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v51
	v53 = F_strlen(m, v22)
	mBase = m.M
	if base.Ui32(v53+(v43-v11)+int32(6)) <= base.Ui32(int32(510)) {
		goto L21
	} else {
		goto L22
	}
L13:
	;
	goto L12
L14:
	;
	v29 = v11
	v30 = v24
	v31 = int32(23)
	goto L15
L15:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(v33)
	if v33 == int32(0) {
		v43 = v29
		goto L13
	} else {
		goto L17
	}
L16:
	;
	v43 = v38
	goto L13
L17:
	;
	v37 = int32(1)
	v38 = v29 + v37
	v42 = v31 - v37
	if v42 != 0 {
		v29 = v38
		v30 = v30 + v37
		v31 = v42
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	m.G0 = v11 + int32(32)
	return v338
L20:
	;
	if v299 < int32(0) {
		v338 = v299
		goto L19
	} else {
		goto L70
	}
L21:
	;
	v63 = F_strmake(m, l0, v22, v22+int32(510)-v22)
	mBase = m.M
	if v63 == l0 {
		v77 = v63
		goto L25
	} else {
		goto L26
	}
L22:
	;
	goto L23
L23:
	;
	v319 = m.G1
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319+int32(368))), 0, 4)))
	goto L69
L24:
	;
	v78 = F___stpcpy(m, v77, v11)
	mBase = m.M
	goto L29
L25:
	;
	goto L24
L26:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63-int32(1))), 0, 1))))
	if v67 == int32(0) {
		v77 = v63
		goto L25
	} else {
		goto L27
	}
L27:
	;
	if v67 == int32(47) {
		v77 = v63
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v72 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 2))) = uint16(v72)
	v77 = v63 + int32(1)
	goto L25
L29:
	;
	v79 = m.G0
	v81 = v79 - int32(16)
	m.G0 = v81
	v83 = F_strlen(m, l0)
	mBase = m.M
	if base.Ui32(int32(6)) <= base.Ui32(v83) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	m.G0 = v81 + int32(16)
	if int32(0) <= v281 {
		goto L59
	} else {
		goto L60
	}
L31:
	;
	v281 = int32(-1)
	goto L30
L32:
	;
	v124 = m.G1
	v132 = int32(-99)
	goto L46
L33:
	;
	v87 = int32(6)
	v88 = l0 + v83 - v87
	goto L38
L34:
	;
	goto L35
L35:
	;
	v121 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = int32(28)
	goto L31
L36:
	;
	if v115 == int32(0) {
		goto L32
	} else {
		goto L45
	}
L37:
	;
	goto L36
L38:
	;
	v96 = v88
	v97 = int32(8720166)
	v98 = v87
	goto L39
L39:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	if v102 == v103 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v115 = v102 - v103
	goto L37
L41:
	;
	v105 = int32(1)
	v110 = v98 - v105
	if v110 != 0 {
		v96 = v96 + v105
		v97 = v97 + v105
		v98 = v110
		goto L39
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	goto L40
L44:
	;
	v115 = int32(0)
	goto L37
L45:
	;
	goto L35
L46:
	;
	v134 = m.G0
	v135 = int32(16)
	v136 = v134 - v135
	m.G0 = v136
	v142 = m.G0
	v144 = v142 - v135
	m.G0 = v144
	v149 = F___wasi_clock_time_get(m, int32(0), int64(1), v144+int32(8))
	mBase = m.M
	if v149 != 0 {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	v266 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8720170, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(4))), 0, 2))) = uint16(v266)
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8720166, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v269
	goto L31
L48:
	;
	v170 = int32(4)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 4)))
	v176 = int32(base.Ui32(v136)>>(uint(v170)%32)) + v88 ^ v173*int32(65537)
	v179 = int32(15)
	v183 = int32(32)
	v186 = int32(65)
	v187 = int32(base.Ui32(v176)>>(uint(int32(25))%32))&v179 | int32(base.Ui32(v176)>>(uint(int32(24))%32))&v183 + v186
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 5, 1))) = uint8(v187)
	v199 = int32(base.Ui32(v176)>>(uint(int32(20))%32))&v179 | int32(base.Ui32(v176)>>(uint(int32(19))%32))&v183 + v186
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 1))) = uint8(v199)
	v211 = int32(base.Ui32(v176)>>(uint(v179)%32))&v179 | int32(base.Ui32(v176)>>(uint(int32(14))%32))&v183 + v186
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 3, 1))) = uint8(v211)
	v223 = int32(base.Ui32(v176)>>(uint(int32(10))%32))&v179 | int32(base.Ui32(v176)>>(uint(int32(9))%32))&v183 + v186
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2, 1))) = uint8(v223)
	v235 = int32(base.Ui32(v176)>>(uint(int32(5))%32))&v179 | int32(base.Ui32(v176)>>(uint(v170)%32))&v183 + v186
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1, 1))) = uint8(v235)
	v245 = v176&v179 | v176<<(uint(int32(1))%32)&v183 + v186
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v245)
	m.G0 = v136 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = int32(384)
	v253 = F___wrap_open(m, l0, int32(1409306624), v81)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L4
	} else {
		goto L53
	}
L49:
	;
	m.G0 = v144 + int32(16)
	goto L48
L50:
	;
	v150 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = v149
	goto L49
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 12, 4))) = int32(0)
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 8)))
	v156 = int64(1000000000)
	v157 = base.I64_div_u_s(v155, v156)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 8))) = v157
	v161 = v155 - v157*v156
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 4))) = uint32(v161)
	goto L49
L53:
	;
	if int32(0) <= v253 {
		v281 = v253
		goto L30
	} else {
		goto L54
	}
L54:
	;
	if v132 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	if v259 == int32(20) {
		v132 = v132 + int32(1)
		goto L46
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	goto L47
L58:
	;
	goto L57
L59:
	;
	v294 = F_my_delete(m, l0, int32(16))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L4
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v299 = F_my_register_filename(m, v281, l0, int32(6), int32(1), int32(80))
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L4
	} else {
		goto L63
	}
L62:
	;
	goto L61
L63:
	;
	if v281 < int32(0) {
		goto L20
	} else {
		goto L64
	}
L64:
	;
	if int32(0) <= v299 {
		goto L20
	} else {
		goto L65
	}
L65:
	;
	v305 = m.G1
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305+int32(368))), 0, 4)))
	goto L66
L66:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	v310 = F___wrap_close(m, v281)
	mBase = m.M
	v312 = F_my_delete(m, l0, int32(16))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L4
	} else {
		goto L67
	}
L67:
	;
	v314 = m.G1
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314+int32(368))), 0, 4)))
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4))) = v309
	v338 = v299
	goto L19
L69:
	;
	v323 = int32(37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))) = v323
	v325 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4))) = v323
	v338 = int32(-1)
	goto L19
L70:
	;
	v331 = int32(18894980)
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18894980, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18894980, 0, 4))) = v333 + int32(1)
	v338 = v299
	goto L19
}
func F_cs_enter(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	v14 = int32(15913712)
	v18 = int32(8574977)
	goto L3
L1:
	;
	m.G0 = v9 + int32(32)
	return v145
L2:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1888, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l2
	m.T0[v134].(func(*base.Module, int32, int32, int32))(m, int32(1), int32(8904065), v9)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L34
	} else {
		goto L40
	}
L3:
	;
	if l2 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v80 = int32(0)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	switch v81 {
	case 0:
		goto L2
	case 1, 2, 3, 4, 5, 6, 7:
		v145 = v80
		goto L1
	case 8:
		goto L28
	case 9:
		goto L27
	default:
		goto L26
	}
L5:
	;
	goto L4
L6:
	;
	if v68 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L7:
	;
	v68 = int32(0)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v25 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v68 = v59 - v61
	goto L6
L11:
	;
	v57 = v18
	v59 = int32(0)
	goto L10
L12:
	;
	goto L13
L13:
	;
	v29 = int32(1)
	v33 = l1 + v29
	v34 = v18
	v35 = l2 - v29
	v36 = v25
	goto L15
L14:
	;
	v57 = v53
	v59 = v55
	goto L10
L15:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v36 != v38 {
		v53 = v34
		v55 = v36
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v53 = v47
	v55 = int32(0)
	goto L14
L17:
	;
	if v38 == int32(0) {
		v53 = v34
		v55 = v36
		goto L14
	} else {
		goto L18
	}
L18:
	;
	if v35 == int32(0) {
		v53 = v34
		v55 = v36
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v44 = int32(1)
	v47 = v34 + v44
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v48 != 0 {
		v33 = v33 + v44
		v34 = v47
		v35 = v35 - v44
		v36 = v48
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v18)), 0, 1))))
	if v72 == int32(0) {
		goto L5
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(12))), 0, 4)))
	if v79 != 0 {
		v14 = v14 + int32(8)
		v18 = v79
		goto L3
	} else {
		goto L25
	}
L24:
	;
	goto L23
L25:
	;
	goto L2
L26:
	;
	if v81 != int32(301) {
		v145 = v80
		goto L1
	} else {
		goto L29
	}
L27:
	;
	v87 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1712, 1))) = uint8(v87)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1704, 4))) = v87
	v145 = v80
	goto L1
L28:
	;
	base.MemoryFill(m, v11+int32(1776), int32(0), int32(112))
	v145 = v80
	goto L1
L29:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1708, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1704, 4)))
	if base.Ui32(v94-int32(-64)) < base.Ui32(v93) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(0)
	v120 = v115 + v117
	v125 = F_snprintf(m, v120, v116-v115, int32(8912787), v9+int32(16))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L34
	} else {
		goto L39
	}
L31:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1700, 4)))
	v115 = v94
	v116 = v93
	v117 = v98
	goto L30
L32:
	;
	goto L33
L33:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1888, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 136, 4)))
	v102 = v94 + int32(32832)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1708, 4))) = v102
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1700, 4)))
	v105 = m.T0[v100].(func(*base.Module, int32, int32) int32)(m, v104, v102)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	return int32(0)
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1700, 4))) = v105
	if v105 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v145 = int32(1)
	goto L1
L37:
	;
	goto L38
L38:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1708, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1704, 4)))
	v115 = v114
	v116 = v113
	v117 = v105
	goto L30
L39:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1704, 4)))
	v128 = F_strlen(m, v120)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1704, 4))) = v127 + v128
	v145 = v80
	goto L1
L40:
	;
	v145 = int32(0)
	goto L1
}
func F_ctx_size(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(1040)
}
