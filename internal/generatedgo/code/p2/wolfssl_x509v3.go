package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_X509V3_EXT_i2d(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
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
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137, v137__h uint64
	_, _ = v137, v137__h
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v183 int32
	_ = v183
	var v191 int32
	_ = v191
	v4 = int32(0)
	v7, v7__h = 0x0, 0x0
	if l2 == v4 {
		v183 = v4
		return v183
	} else {
		v11 = F_wolfSSL_Malloc(m, int32(132))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			if v11 == int32(0) {
				v183 = v4
				return v183
			} else {
				base.MemoryFill(m, v11, int32(0), int32(132))
				if l0 <= int32(2146246057) {
					if l0 <= int32(2145131945) {
						if l0 == int32(67109166) {
							v43 = F_wolfSSL_sk_dup(m, l2)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4))) = v43
								if v43 == int32(0) {
									F_wolfSSL_X509_EXTENSION_free(m, v11)
									mBase = m.M
									v191 = m.ExcPending
									if v191 != 0 {
										return int32(0)
									} else {
										return int32(0)
									}
								} else {
									v49 = F_wolfSSL_OBJ_nid2obj_ex(m, l0, int32(0))
									mBase = m.M
									v50 = m.ExcPending
									if v50 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v49
										if v49 == int32(0) {
											F_wolfSSL_X509_EXTENSION_free(m, v11)
											mBase = m.M
											v191 = m.ExcPending
											if v191 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
											v183 = v11
											return v183
										}
									}
								}
							}
						} else {
							if l0 == int32(2145000874) {
								v43 = F_wolfSSL_sk_dup(m, l2)
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4))) = v43
									if v43 == int32(0) {
										F_wolfSSL_X509_EXTENSION_free(m, v11)
										mBase = m.M
										v191 = m.ExcPending
										if v191 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										v49 = F_wolfSSL_OBJ_nid2obj_ex(m, l0, int32(0))
										mBase = m.M
										v50 = m.ExcPending
										if v50 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v49
											if v49 == int32(0) {
												F_wolfSSL_X509_EXTENSION_free(m, v11)
												mBase = m.M
												v191 = m.ExcPending
												if v191 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
												v183 = v11
												return v183
											}
										}
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
								v183 = v11
								return v183
							}
						}
					} else {
						if l0 == int32(2145131946) {
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							if v110 != 0 {
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 64, 4)))
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 76, 4)))
								if v111 != 0 {
									v114 = v112
								} else {
									v114 = int32(1)
								}
								if v114 == int32(0) {
									F_wolfSSL_X509_EXTENSION_free(m, v11)
									mBase = m.M
									v191 = m.ExcPending
									if v191 != 0 {
										return int32(0)
									} else {
										return int32(0)
									}
								} else {
									if v111 < int32(0) {
										v119 = F_strlen(m, v112)
										mBase = m.M
										if v119 < int32(0) {
											F_wolfSSL_X509_EXTENSION_free(m, v11)
											mBase = m.M
											v191 = m.ExcPending
											if v191 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										} else {
											v122 = v119
											if base.Ui32(int32(64)) <= base.Ui32(v122) {
												v127 = F_wolfSSL_Malloc(m, v122+int32(1))
												mBase = m.M
												v128 = m.ExcPending
												if v128 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v127
													if v127 == int32(0) {
														F_wolfSSL_X509_EXTENSION_free(m, v11)
														mBase = m.M
														v191 = m.ExcPending
														if v191 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													} else {
														v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))))
														v148 = v127
														v149 = v132 | int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))) = uint8(v149)
														if v112 != 0 {
															if v122 != 0 {
																base.MemoryCopy(m, v148, v112, v122)
															} else {
															}
															v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4)))
															v154 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v122)), 0, 1))) = uint8(v154)
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v122
														v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 68, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = v158
														v162 = F_wolfSSL_OBJ_nid2obj_ex(m, int32(2145131946), int32(0))
														mBase = m.M
														v163 = m.ExcPending
														if v163 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v162
															if v162 == int32(0) {
																F_wolfSSL_X509_EXTENSION_free(m, v11)
																mBase = m.M
																v191 = m.ExcPending
																if v191 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
																v183 = v11
																return v183
															}
														}
													}
												}
											} else {
												v136 = v11 + int32(8)
												v137, v137__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v136, int32(48), v137, v137__h)
												base.Simd_p_v128_store(m, v136, int32(32), v7, v7__h)
												base.Simd_p_v128_store(m, v136, int32(16), v7, v7__h)
												v144 = int32(0)
												base.Simd_p_v128_store(m, v136, v144, v7, v7__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v136
												v148 = v136
												v149 = v144
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))) = uint8(v149)
												if v112 != 0 {
													if v122 != 0 {
														base.MemoryCopy(m, v148, v112, v122)
													} else {
													}
													v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4)))
													v154 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v122)), 0, 1))) = uint8(v154)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v122
												v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 68, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = v158
												v162 = F_wolfSSL_OBJ_nid2obj_ex(m, int32(2145131946), int32(0))
												mBase = m.M
												v163 = m.ExcPending
												if v163 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v162
													if v162 == int32(0) {
														F_wolfSSL_X509_EXTENSION_free(m, v11)
														mBase = m.M
														v191 = m.ExcPending
														if v191 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
														v183 = v11
														return v183
													}
												}
											}
										}
									} else {
										v122 = v111
										if base.Ui32(int32(64)) <= base.Ui32(v122) {
											v127 = F_wolfSSL_Malloc(m, v122+int32(1))
											mBase = m.M
											v128 = m.ExcPending
											if v128 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v127
												if v127 == int32(0) {
													F_wolfSSL_X509_EXTENSION_free(m, v11)
													mBase = m.M
													v191 = m.ExcPending
													if v191 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												} else {
													v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))))
													v148 = v127
													v149 = v132 | int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))) = uint8(v149)
													if v112 != 0 {
														if v122 != 0 {
															base.MemoryCopy(m, v148, v112, v122)
														} else {
														}
														v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4)))
														v154 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v122)), 0, 1))) = uint8(v154)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v122
													v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 68, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = v158
													v162 = F_wolfSSL_OBJ_nid2obj_ex(m, int32(2145131946), int32(0))
													mBase = m.M
													v163 = m.ExcPending
													if v163 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v162
														if v162 == int32(0) {
															F_wolfSSL_X509_EXTENSION_free(m, v11)
															mBase = m.M
															v191 = m.ExcPending
															if v191 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
															v183 = v11
															return v183
														}
													}
												}
											}
										} else {
											v136 = v11 + int32(8)
											v137, v137__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v136, int32(48), v137, v137__h)
											base.Simd_p_v128_store(m, v136, int32(32), v7, v7__h)
											base.Simd_p_v128_store(m, v136, int32(16), v7, v7__h)
											v144 = int32(0)
											base.Simd_p_v128_store(m, v136, v144, v7, v7__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v136
											v148 = v136
											v149 = v144
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 1))) = uint8(v149)
											if v112 != 0 {
												if v122 != 0 {
													base.MemoryCopy(m, v148, v112, v122)
												} else {
												}
												v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4)))
												v154 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v122)), 0, 1))) = uint8(v154)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v122
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 68, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = v158
											v162 = F_wolfSSL_OBJ_nid2obj_ex(m, int32(2145131946), int32(0))
											mBase = m.M
											v163 = m.ExcPending
											if v163 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v162
												if v162 == int32(0) {
													F_wolfSSL_X509_EXTENSION_free(m, v11)
													mBase = m.M
													v191 = m.ExcPending
													if v191 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
													v183 = v11
													return v183
												}
											}
										}
									}
								}
							} else {
								v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
								if v167 == int32(0) {
									F_wolfSSL_X509_EXTENSION_free(m, v11)
									mBase = m.M
									v191 = m.ExcPending
									if v191 != 0 {
										return int32(0)
									} else {
										return int32(0)
									}
								} else {
									v170 = F_wolfSSL_ASN1_OBJECT_dup(m, v167)
									mBase = m.M
									v171 = m.ExcPending
									if v171 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v170
										if v170 == int32(0) {
											F_wolfSSL_X509_EXTENSION_free(m, v11)
											mBase = m.M
											v191 = m.ExcPending
											if v191 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
											v183 = v11
											return v183
										}
									}
								}
							}
						} else {
							if l0 != int32(2146180522) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
								v183 = v11
								return v183
							} else {
								v33 = F_wolfSSL_Malloc(m, int32(176))
								mBase = m.M
								v34 = m.ExcPending
								if v34 != 0 {
									return int32(0)
								} else {
									if v33 != 0 {
										v90 = int32(0)
										base.MemoryFill(m, v33, v90, int32(176))
										v93 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 72, 1))) = uint8(v93)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 168, 4))) = v33 + int32(80)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v33
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 64, 4))) = v99
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										if v101 == v90 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
											v183 = v11
											return v183
										} else {
											v104 = F_wolfSSL_ASN1_INTEGER_dup(m, v101)
											mBase = m.M
											v105 = m.ExcPending
											if v105 != 0 {
												return int32(0)
											} else {
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 68, 4))) = v104
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 68, 4)))
												if v109 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
													v183 = v11
													return v183
												} else {
													F_wolfSSL_X509_EXTENSION_free(m, v11)
													mBase = m.M
													v191 = m.ExcPending
													if v191 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												}
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(0)
										F_wolfSSL_X509_EXTENSION_free(m, v11)
										mBase = m.M
										v191 = m.ExcPending
										if v191 != 0 {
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
					if int32(2146442665) < l0 {
						if l0 != int32(2146442666) {
							if l0 != int32(2146508202) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
								v183 = v11
								return v183
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 120, 4))) = int32(729)
								v61 = v11 + int32(8)
								base.MemoryCopy(m, v61, l2, int32(88))
								v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 1))))
								if v64&int32(1) != 0 {
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
									v68 = F_wolfSSL_Malloc(m, v67)
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v68
										if v68 == int32(0) {
											base.MemoryFill(m, v61, int32(0), int32(88))
											F_wolfSSL_X509_EXTENSION_free(m, v11)
											mBase = m.M
											v191 = m.ExcPending
											if v191 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										} else {
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
											if v76 == int32(0) {
											} else {
												v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 4)))
												base.MemoryCopy(m, v68, v79, v76)
											}
											v85 = F_wolfSSL_OBJ_nid2obj_ex(m, l0, int32(0))
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v85
												if v85 == int32(0) {
													F_wolfSSL_X509_EXTENSION_free(m, v11)
													mBase = m.M
													v191 = m.ExcPending
													if v191 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
													v183 = v11
													return v183
												}
											}
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v61
									v85 = F_wolfSSL_OBJ_nid2obj_ex(m, l0, int32(0))
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v85
										if v85 == int32(0) {
											F_wolfSSL_X509_EXTENSION_free(m, v11)
											mBase = m.M
											v191 = m.ExcPending
											if v191 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
											v183 = v11
											return v183
										}
									}
								}
							}
						} else {
							v61 = v11 + int32(8)
							base.MemoryCopy(m, v61, l2, int32(88))
							v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 1))))
							if v64&int32(1) != 0 {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
								v68 = F_wolfSSL_Malloc(m, v67)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v68
									if v68 == int32(0) {
										base.MemoryFill(m, v61, int32(0), int32(88))
										F_wolfSSL_X509_EXTENSION_free(m, v11)
										mBase = m.M
										v191 = m.ExcPending
										if v191 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
										if v76 == int32(0) {
										} else {
											v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 4)))
											base.MemoryCopy(m, v68, v79, v76)
										}
										v85 = F_wolfSSL_OBJ_nid2obj_ex(m, l0, int32(0))
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v85
											if v85 == int32(0) {
												F_wolfSSL_X509_EXTENSION_free(m, v11)
												mBase = m.M
												v191 = m.ExcPending
												if v191 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
												v183 = v11
												return v183
											}
										}
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4))) = v61
								v85 = F_wolfSSL_OBJ_nid2obj_ex(m, l0, int32(0))
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v85
									if v85 == int32(0) {
										F_wolfSSL_X509_EXTENSION_free(m, v11)
										mBase = m.M
										v191 = m.ExcPending
										if v191 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
										v183 = v11
										return v183
									}
								}
							}
						}
					} else {
						if l0 == int32(2146246058) {
							v43 = F_wolfSSL_sk_dup(m, l2)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4))) = v43
								if v43 == int32(0) {
									F_wolfSSL_X509_EXTENSION_free(m, v11)
									mBase = m.M
									v191 = m.ExcPending
									if v191 != 0 {
										return int32(0)
									} else {
										return int32(0)
									}
								} else {
									v49 = F_wolfSSL_OBJ_nid2obj_ex(m, l0, int32(0))
									mBase = m.M
									v50 = m.ExcPending
									if v50 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v49
										if v49 == int32(0) {
											F_wolfSSL_X509_EXTENSION_free(m, v11)
											mBase = m.M
											v191 = m.ExcPending
											if v191 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
											v183 = v11
											return v183
										}
									}
								}
							}
						} else {
							if l0 != int32(2146311594) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
								v183 = v11
								return v183
							} else {
								v43 = F_wolfSSL_sk_dup(m, l2)
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4))) = v43
									if v43 == int32(0) {
										F_wolfSSL_X509_EXTENSION_free(m, v11)
										mBase = m.M
										v191 = m.ExcPending
										if v191 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										v49 = F_wolfSSL_OBJ_nid2obj_ex(m, l0, int32(0))
										mBase = m.M
										v50 = m.ExcPending
										if v50 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v49
											if v49 == int32(0) {
												F_wolfSSL_X509_EXTENSION_free(m, v11)
												mBase = m.M
												v191 = m.ExcPending
												if v191 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
												v183 = v11
												return v183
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
