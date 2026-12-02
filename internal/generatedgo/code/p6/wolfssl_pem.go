package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_PEM_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v6
	if l0 == v6 {
		v54 = v6
		m.G0 = v10 + int32(16)
		return v54
	} else {
		if l1 == int32(0) {
			v54 = v6
			m.G0 = v10 + int32(16)
			return v54
		} else {
			if l2 == int32(0) {
				v54 = v6
				m.G0 = v10 + int32(16)
				return v54
			} else {
				if l3 == int32(0) {
					v54 = v6
					m.G0 = v10 + int32(16)
					return v54
				} else {
					if l4 == int32(0) {
						v54 = v6
						m.G0 = v10 + int32(16)
						return v54
					} else {
						v30 = F_wolfssl_read_file(m, l0, v10+int32(12), v10+int32(8))
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return int32(0)
						} else {
							if v30 != 0 {
								v54 = v6
								m.G0 = v10 + int32(16)
								return v54
							} else {
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								v36 = F_pem_read_data(m, v34, v35, l1, l2, l3, l4)
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									return int32(0)
								} else {
									if v36 == int32(0) {
										v54 = int32(1)
										m.G0 = v10 + int32(16)
										return v54
									} else {
										if v34 != 0 {
											F_wolfSSL_Free(m, v34)
											mBase = m.M
											v42 = m.ExcPending
											if v42 != 0 {
												return int32(0)
											} else {
												v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												if v43 != 0 {
													F_wolfSSL_Free(m, v43)
													mBase = m.M
													v45 = m.ExcPending
													if v45 != 0 {
														return int32(0)
													} else {
														v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														if v46 != 0 {
															F_wolfSSL_Free(m, v46)
															mBase = m.M
															v48 = m.ExcPending
															if v48 != 0 {
																return int32(0)
															} else {
																v49 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v49
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v49
																v54 = v6
																m.G0 = v10 + int32(16)
																return v54
															}
														} else {
															v49 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v49
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v49
															v54 = v6
															m.G0 = v10 + int32(16)
															return v54
														}
													}
												} else {
													v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													if v46 != 0 {
														F_wolfSSL_Free(m, v46)
														mBase = m.M
														v48 = m.ExcPending
														if v48 != 0 {
															return int32(0)
														} else {
															v49 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v49
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v49
															v54 = v6
															m.G0 = v10 + int32(16)
															return v54
														}
													} else {
														v49 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v49
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v49
														v54 = v6
														m.G0 = v10 + int32(16)
														return v54
													}
												}
											}
										} else {
											v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if v43 != 0 {
												F_wolfSSL_Free(m, v43)
												mBase = m.M
												v45 = m.ExcPending
												if v45 != 0 {
													return int32(0)
												} else {
													v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													if v46 != 0 {
														F_wolfSSL_Free(m, v46)
														mBase = m.M
														v48 = m.ExcPending
														if v48 != 0 {
															return int32(0)
														} else {
															v49 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v49
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v49
															v54 = v6
															m.G0 = v10 + int32(16)
															return v54
														}
													} else {
														v49 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v49
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v49
														v54 = v6
														m.G0 = v10 + int32(16)
														return v54
													}
												}
											} else {
												v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												if v46 != 0 {
													F_wolfSSL_Free(m, v46)
													mBase = m.M
													v48 = m.ExcPending
													if v48 != 0 {
														return int32(0)
													} else {
														v49 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v49
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v49
														v54 = v6
														m.G0 = v10 + int32(16)
														return v54
													}
												} else {
													v49 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v49
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v49
													v54 = v6
													m.G0 = v10 + int32(16)
													return v54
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
func F_wolfSSL_PEM_read_bio_ECPKParameters(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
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
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v5
	if l0 == v5 {
		v33 = v5
		F_FreeDer(m, v9+int32(12))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return int32(0)
		} else {
			m.G0 = v9 + int32(16)
			return v33
		}
	} else {
		v22 = F_pem_read_bio_key(m, l0, l2, l3, int32(41), v9+int32(8), v9+int32(12))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			if v22 < int32(0) {
				v33 = v5
				F_FreeDer(m, v9+int32(12))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(16)
					return v33
				}
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
				v30 = F_wolfssl_ec_group_d2i(m, l1, v28, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v30 != 0 {
						v33 = v30
					} else {
						v33 = int32(0)
					}
					F_FreeDer(m, v9+int32(12))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						m.G0 = v9 + int32(16)
						return v33
					}
				}
			}
		}
	}
}
func F_wolfSSL_PEM_read_bio_ECPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v5
	if l0 == v5 {
		v172 = v5
		F_FreeDer(m, v9+int32(4))
		mBase = m.M
		v176 = m.ExcPending
		if v176 != 0 {
			return int32(0)
		} else {
			F_wolfSSL_EC_KEY_free(m, v172)
			mBase = m.M
			v178 = m.ExcPending
			if v178 != 0 {
				return int32(0)
			} else {
				v190 = int32(0)
				m.G0 = v9 + int32(16)
				return v190
			}
		}
	} else {
		v19 = F_wolfSSL_EC_KEY_new_ex(m, int32(0), int32(-2))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v19 == int32(0) {
				v172 = int32(0)
				F_FreeDer(m, v9+int32(4))
				mBase = m.M
				v176 = m.ExcPending
				if v176 != 0 {
					return int32(0)
				} else {
					F_wolfSSL_EC_KEY_free(m, v172)
					mBase = m.M
					v178 = m.ExcPending
					if v178 != 0 {
						return int32(0)
					} else {
						v190 = int32(0)
						m.G0 = v9 + int32(16)
						return v190
					}
				}
			} else {
				v29 = F_pem_read_bio_key(m, l0, l2, l3, int32(1), v9, v9+int32(4))
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
					if v31 != int32(826901527) {
						v172 = v19
						F_FreeDer(m, v9+int32(4))
						mBase = m.M
						v176 = m.ExcPending
						if v176 != 0 {
							return int32(0)
						} else {
							F_wolfSSL_EC_KEY_free(m, v172)
							mBase = m.M
							v178 = m.ExcPending
							if v178 != 0 {
								return int32(0)
							} else {
								v190 = int32(0)
								m.G0 = v9 + int32(16)
								return v190
							}
						}
					} else {
						if v29 <= int32(0) {
							v172 = v19
							F_FreeDer(m, v9+int32(4))
							mBase = m.M
							v176 = m.ExcPending
							if v176 != 0 {
								return int32(0)
							} else {
								F_wolfSSL_EC_KEY_free(m, v172)
								mBase = m.M
								v178 = m.ExcPending
								if v178 != 0 {
									return int32(0)
								} else {
									v190 = int32(0)
									m.G0 = v9 + int32(16)
									return v190
								}
							}
						} else {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
							v39 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v39
							if v38 <= v39 {
								v172 = v19
								F_FreeDer(m, v9+int32(4))
								mBase = m.M
								v176 = m.ExcPending
								if v176 != 0 {
									return int32(0)
								} else {
									F_wolfSSL_EC_KEY_free(m, v172)
									mBase = m.M
									v178 = m.ExcPending
									if v178 != 0 {
										return int32(0)
									} else {
										v190 = int32(0)
										m.G0 = v9 + int32(16)
										return v190
									}
								}
							} else {
								if v37 == int32(0) {
									v172 = v19
									F_FreeDer(m, v9+int32(4))
									mBase = m.M
									v176 = m.ExcPending
									if v176 != 0 {
										return int32(0)
									} else {
										F_wolfSSL_EC_KEY_free(m, v172)
										mBase = m.M
										v178 = m.ExcPending
										if v178 != 0 {
											return int32(0)
										} else {
											v190 = int32(0)
											m.G0 = v9 + int32(16)
											return v190
										}
									}
								} else {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
									if v45 == int32(0) {
										v172 = v19
										F_FreeDer(m, v9+int32(4))
										mBase = m.M
										v176 = m.ExcPending
										if v176 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_EC_KEY_free(m, v172)
											mBase = m.M
											v178 = m.ExcPending
											if v178 != 0 {
												return int32(0)
											} else {
												v190 = int32(0)
												m.G0 = v9 + int32(16)
												return v190
											}
										}
									} else {
										v48 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 22, 2))) = uint16(v48)
										v55 = F_ToTraditionalInline_ex2(m, v37, v9+int32(12), v38, v9+int32(8), v48)
										mBase = m.M
										if int32(0) <= v55 {
											v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 22, 2))) = uint16(v58)
											v63 = v9 + int32(12)
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
											v65 = int32(0)
											v68 = m.G0
											v70 = v68 - int32(256)
											m.G0 = v70
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 15, 1))) = uint8(v65)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v65
											v91 = F_ToTraditionalInline_ex2(m, v37, v63, v38, v70+int32(8), v70+int32(4))
											mBase = m.M
											if v65 <= v91 {
												v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
												v95 = int32(0)
												v97 = F_wc_ecc_get_oid(m, v94, v95, v95)
												mBase = m.M
												v98 = v97
											} else {
												v98 = v65
											}
											if base.B2i32(v37 != v65)&base.B2i32(v63 != v65)&base.B2i32(v64 != v65)&base.B2i32(v38 != v65) == int32(0) {
												v149 = int32(-173)
											} else {
												v103 = v70 + int32(16)
												base.MemoryFill(m, v103, int32(0), int32(224))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 144, 4))) = int32(3)
												v109 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 68, 1))) = uint8(v109)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 52, 4))) = v70 + int32(15)
												v119 = F_GetASN_Items(m, int32(15940048), v103, int32(8), v109, v37, v63, v38)
												mBase = m.M
												v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 15, 1))))
												if v121 != v109 {
													v124 = int32(-140)
												} else {
													v124 = v119
												}
												if v119 != 0 {
													v125 = v119
												} else {
													v125 = v124
												}
												if v125 != 0 {
													if v125 != 0 {
														v149 = v125
													} else {
														v143 = v98
														v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 80, 4)))
														v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4)))
														v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 220, 4)))
														v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 224, 4)))
														v148 = F_wc_ecc_import_private_key_ex(m, v144, v145, v146, v147, v64, v143)
														mBase = m.M
														v149 = v148
													}
												} else {
													v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 125, 1))))
													if v126 == int32(0) {
														if v125 != 0 {
															v149 = v125
														} else {
															v143 = v98
															v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 80, 4)))
															v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4)))
															v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 220, 4)))
															v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 224, 4)))
															v148 = F_wc_ecc_import_private_key_ex(m, v144, v145, v146, v147, v64, v143)
															mBase = m.M
															v149 = v148
														}
													} else {
														v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 153, 1))))
														if v129 == int32(0) {
															v149 = int32(-140)
														} else {
															v133 = int32(-172)
															v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 148, 4)))
															v135 = int32(0)
															v138 = F_wc_ecc_get_oid(m, v134, v135, v70+int32(252))
															mBase = m.M
															if v138 < v135 {
																v149 = v133
															} else {
																v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 252, 4)))
																if v141 != 0 {
																	v143 = v138
																	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 80, 4)))
																	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4)))
																	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 220, 4)))
																	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 224, 4)))
																	v148 = F_wc_ecc_import_private_key_ex(m, v144, v145, v146, v147, v64, v143)
																	mBase = m.M
																	v149 = v148
																} else {
																	v149 = v133
																}
															}
														}
													}
												}
											}
											m.G0 = v70 + int32(256)
											v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 1))))
											v157 = int32(0)
											v159 = v154&int32(254) | base.B2i32(v157 <= v149)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 1))) = uint8(v159)
											if v149 < v157 {
												v172 = v19
												F_FreeDer(m, v9+int32(4))
												mBase = m.M
												v176 = m.ExcPending
												if v176 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_EC_KEY_free(m, v172)
													mBase = m.M
													v178 = m.ExcPending
													if v178 != 0 {
														return int32(0)
													} else {
														v190 = int32(0)
														m.G0 = v9 + int32(16)
														return v190
													}
												}
											} else {
												v163 = F_SetECKeyExternal(m, v19)
												mBase = m.M
												v164 = m.ExcPending
												if v164 != 0 {
													return int32(0)
												} else {
													if v163 == int32(1) {
														F_FreeDer(m, v9+int32(4))
														mBase = m.M
														v183 = m.ExcPending
														if v183 != 0 {
															return int32(0)
														} else {
															if l1 == int32(0) {
																v190 = v19
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v19
																v190 = v19
															}
															m.G0 = v9 + int32(16)
															return v190
														}
													} else {
														v172 = v19
														F_FreeDer(m, v9+int32(4))
														mBase = m.M
														v176 = m.ExcPending
														if v176 != 0 {
															return int32(0)
														} else {
															F_wolfSSL_EC_KEY_free(m, v172)
															mBase = m.M
															v178 = m.ExcPending
															if v178 != 0 {
																return int32(0)
															} else {
																v190 = int32(0)
																m.G0 = v9 + int32(16)
																return v190
															}
														}
													}
												}
											}
										} else {
											if v55 != int32(-140) {
												v172 = v19
												F_FreeDer(m, v9+int32(4))
												mBase = m.M
												v176 = m.ExcPending
												if v176 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_EC_KEY_free(m, v172)
													mBase = m.M
													v178 = m.ExcPending
													if v178 != 0 {
														return int32(0)
													} else {
														v190 = int32(0)
														m.G0 = v9 + int32(16)
														return v190
													}
												}
											} else {
												v63 = v9 + int32(12)
												v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
												v65 = int32(0)
												v68 = m.G0
												v70 = v68 - int32(256)
												m.G0 = v70
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 15, 1))) = uint8(v65)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v65
												v91 = F_ToTraditionalInline_ex2(m, v37, v63, v38, v70+int32(8), v70+int32(4))
												mBase = m.M
												if v65 <= v91 {
													v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
													v95 = int32(0)
													v97 = F_wc_ecc_get_oid(m, v94, v95, v95)
													mBase = m.M
													v98 = v97
												} else {
													v98 = v65
												}
												if base.B2i32(v37 != v65)&base.B2i32(v63 != v65)&base.B2i32(v64 != v65)&base.B2i32(v38 != v65) == int32(0) {
													v149 = int32(-173)
												} else {
													v103 = v70 + int32(16)
													base.MemoryFill(m, v103, int32(0), int32(224))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 144, 4))) = int32(3)
													v109 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 68, 1))) = uint8(v109)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 52, 4))) = v70 + int32(15)
													v119 = F_GetASN_Items(m, int32(15940048), v103, int32(8), v109, v37, v63, v38)
													mBase = m.M
													v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 15, 1))))
													if v121 != v109 {
														v124 = int32(-140)
													} else {
														v124 = v119
													}
													if v119 != 0 {
														v125 = v119
													} else {
														v125 = v124
													}
													if v125 != 0 {
														if v125 != 0 {
															v149 = v125
														} else {
															v143 = v98
															v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 80, 4)))
															v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4)))
															v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 220, 4)))
															v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 224, 4)))
															v148 = F_wc_ecc_import_private_key_ex(m, v144, v145, v146, v147, v64, v143)
															mBase = m.M
															v149 = v148
														}
													} else {
														v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 125, 1))))
														if v126 == int32(0) {
															if v125 != 0 {
																v149 = v125
															} else {
																v143 = v98
																v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 80, 4)))
																v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4)))
																v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 220, 4)))
																v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 224, 4)))
																v148 = F_wc_ecc_import_private_key_ex(m, v144, v145, v146, v147, v64, v143)
																mBase = m.M
																v149 = v148
															}
														} else {
															v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 153, 1))))
															if v129 == int32(0) {
																v149 = int32(-140)
															} else {
																v133 = int32(-172)
																v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 148, 4)))
																v135 = int32(0)
																v138 = F_wc_ecc_get_oid(m, v134, v135, v70+int32(252))
																mBase = m.M
																if v138 < v135 {
																	v149 = v133
																} else {
																	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 252, 4)))
																	if v141 != 0 {
																		v143 = v138
																		v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 80, 4)))
																		v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4)))
																		v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 220, 4)))
																		v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 224, 4)))
																		v148 = F_wc_ecc_import_private_key_ex(m, v144, v145, v146, v147, v64, v143)
																		mBase = m.M
																		v149 = v148
																	} else {
																		v149 = v133
																	}
																}
															}
														}
													}
												}
												m.G0 = v70 + int32(256)
												v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 1))))
												v157 = int32(0)
												v159 = v154&int32(254) | base.B2i32(v157 <= v149)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 1))) = uint8(v159)
												if v149 < v157 {
													v172 = v19
													F_FreeDer(m, v9+int32(4))
													mBase = m.M
													v176 = m.ExcPending
													if v176 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_EC_KEY_free(m, v172)
														mBase = m.M
														v178 = m.ExcPending
														if v178 != 0 {
															return int32(0)
														} else {
															v190 = int32(0)
															m.G0 = v9 + int32(16)
															return v190
														}
													}
												} else {
													v163 = F_SetECKeyExternal(m, v19)
													mBase = m.M
													v164 = m.ExcPending
													if v164 != 0 {
														return int32(0)
													} else {
														if v163 == int32(1) {
															F_FreeDer(m, v9+int32(4))
															mBase = m.M
															v183 = m.ExcPending
															if v183 != 0 {
																return int32(0)
															} else {
																if l1 == int32(0) {
																	v190 = v19
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v19
																	v190 = v19
																}
																m.G0 = v9 + int32(16)
																return v190
															}
														} else {
															v172 = v19
															F_FreeDer(m, v9+int32(4))
															mBase = m.M
															v176 = m.ExcPending
															if v176 != 0 {
																return int32(0)
															} else {
																F_wolfSSL_EC_KEY_free(m, v172)
																mBase = m.M
																v178 = m.ExcPending
																if v178 != 0 {
																	return int32(0)
																} else {
																	v190 = int32(0)
																	m.G0 = v9 + int32(16)
																	return v190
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
func F_wolfSSL_PEM_write_EC_PUBKEY(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	v3 = int32(0)
	if l0 == v3 {
		v42 = v3
		return v42
	} else {
		if l1 == int32(0) {
			v42 = v3
			return v42
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v12 = int32(0)
			v15 = F_SetEccPublicKey(m, v12, v10, v12, int32(1), v12)
			mBase = m.M
			if v15 <= int32(0) {
				v42 = v3
				return v42
			} else {
				v18 = int32(0)
				if v18 < v15 {
					v21 = v15
				} else {
					v21 = v18
				}
				v22 = F_wolfSSL_Malloc(m, v21)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					if v22 == int32(0) {
						v42 = v3
						return v42
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v31 = F_SetEccPublicKey(m, v22, v28, v21, int32(1), int32(0))
						mBase = m.M
						if v31 <= int32(0) {
							v38 = int32(0)
							F_wolfSSL_Free(m, v22)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return int32(0)
							} else {
								v42 = v38
								return v42
							}
						} else {
							v36 = F_der_write_to_file_as_pem(m, v22, v31, l0, int32(16))
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return int32(0)
							} else {
								v38 = v36
								F_wolfSSL_Free(m, v22)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									return int32(0)
								} else {
									v42 = v38
									return v42
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_PEM_write_bio_EC_PUBKEY(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	v3 = int32(0)
	if l0 == v3 {
		v42 = v3
		return v42
	} else {
		if l1 == int32(0) {
			v42 = v3
			return v42
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v12 = int32(0)
			v15 = F_SetEccPublicKey(m, v12, v10, v12, int32(1), v12)
			mBase = m.M
			if v15 <= int32(0) {
				v42 = v3
				return v42
			} else {
				v18 = int32(0)
				if v18 < v15 {
					v21 = v15
				} else {
					v21 = v18
				}
				v22 = F_wolfSSL_Malloc(m, v21)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					if v22 == int32(0) {
						v42 = v3
						return v42
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v31 = F_SetEccPublicKey(m, v22, v28, v21, int32(1), int32(0))
						mBase = m.M
						if v31 <= int32(0) {
							v38 = int32(0)
							F_wolfSSL_Free(m, v22)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return int32(0)
							} else {
								v42 = v38
								return v42
							}
						} else {
							v36 = F_der_write_to_bio_as_pem(m, v22, v31, l0, int32(16))
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return int32(0)
							} else {
								v38 = v36
								F_wolfSSL_Free(m, v22)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									return int32(0)
								} else {
									v42 = v38
									return v42
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_PEM_write_bio_PUBKEY(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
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
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	v3 = int32(0)
	if l0 == v3 {
		v53 = v3
		return v53
	} else {
		if l1 == int32(0) {
			v53 = v3
			return v53
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			switch v10 - int32(16) {
			case 0:
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				v14 = F_wolfSSL_PEM_write_bio_RSA_PUBKEY(m, l0, v13)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					return v14
				}
			default:
				v53 = v3
				return v53
			case 2:
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				if v19 == int32(0) {
					v53 = v3
					return v53
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
					v24 = int32(0)
					v27 = F_SetEccPublicKey(m, v24, v22, v24, int32(1), v24)
					mBase = m.M
					if v27 <= int32(0) {
						v53 = v3
						return v53
					} else {
						v30 = int32(0)
						if v30 < v27 {
							v33 = v27
						} else {
							v33 = v30
						}
						v34 = F_wolfSSL_Malloc(m, v33)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							if v34 == int32(0) {
								v53 = v3
								return v53
							} else {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
								v41 = F_SetEccPublicKey(m, v34, v38, v33, int32(1), int32(0))
								mBase = m.M
								if v41 <= int32(0) {
									v48 = int32(0)
									F_wolfSSL_Free(m, v34)
									mBase = m.M
									v50 = m.ExcPending
									if v50 != 0 {
										return int32(0)
									} else {
										v53 = v48
										return v53
									}
								} else {
									v46 = F_der_write_to_bio_as_pem(m, v34, v41, l0, int32(16))
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return int32(0)
									} else {
										v48 = v46
										F_wolfSSL_Free(m, v34)
										mBase = m.M
										v50 = m.ExcPending
										if v50 != 0 {
											return int32(0)
										} else {
											v53 = v48
											return v53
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
func F_wolfSSL_PEM_write_bio_X509(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	v3 = int32(0)
	if l0 == v3 {
		return v3
	} else {
		if l1 == int32(0) {
			return v3
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
			if v11 == int32(0) {
				return v3
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				if v14 == int32(0) {
					return v3
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					v18 = int32(0)
					v22 = F_wc_DerToPemEx(m, v14, v17, v18, v18, v18, v18)
					mBase = m.M
					if v22 < v18 {
						return v3
					} else {
						v25 = F_wolfSSL_Malloc(m, v22)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return int32(0)
						} else {
							if v25 == int32(0) {
								return v3
							} else {
								v31 = int32(0)
								v33 = F_wc_DerToPemEx(m, v14, v17, v25, v22, v31, v31)
								mBase = m.M
								if v31 <= v33 {
									v36 = F_wolfSSL_BIO_write(m, l0, v25, v22)
									mBase = m.M
									v37 = m.ExcPending
									if v37 != 0 {
										return int32(0)
									} else {
										F_wolfSSL_Free(m, v25)
										mBase = m.M
										v39 = m.ExcPending
										if v39 != 0 {
											return int32(0)
										} else {
											return base.B2i32(int32(0) < v36)
										}
									}
								} else {
									F_wolfSSL_Free(m, v25)
									mBase = m.M
									v44 = m.ExcPending
									if v44 != 0 {
										return int32(0)
									} else {
										return v3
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
func F_wolfSSL_PEM_write_mem_RSAPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	v7 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v7
	if l0 == v7 {
		v154 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v154
L2:
	;
	if l4 == int32(0) {
		v154 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l5 == int32(0) {
		v154 = v7
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v21 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v154 = v7
	goto L1
L6:
	;
	goto L7
L7:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	if v24&int32(1) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	if l0 != 0 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	goto L10
L10:
	;
	v141 = F_wolfSSL_RSA_To_Der_ex(m, l0, v11+int32(12), int32(0))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L65
	} else {
		goto L66
	}
L11:
	;
	if v135 != int32(1) {
		v154 = v7
		goto L1
	} else {
		goto L64
	}
L12:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v34 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v31 != 0 {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v135 = int32(-1)
	goto L11
L16:
	;
	goto L15
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16488, 4))) = int32(0)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v62 != 0 {
		goto L26
	} else {
		goto L27
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16488, 4))) = int32(0)
	v135 = int32(-1)
	goto L11
L19:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v44 == int32(0) {
		goto L17
	} else {
		goto L23
	}
L20:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if v37 == int32(0) {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v40 = F_sp_copy(m, v37, v31)
	mBase = m.M
	if v40 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	if v47 == int32(0) {
		goto L18
	} else {
		goto L24
	}
L24:
	;
	v52 = F_sp_copy(m, v47, v31+int32(2060))
	mBase = m.M
	if v52 == int32(0) {
		goto L17
	} else {
		goto L25
	}
L25:
	;
	goto L18
L26:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v63 != 0 {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L28
L28:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v73 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16488, 4))) = int32(1)
	goto L28
L30:
	;
	v66 = F_sp_copy(m, v63, v31+int32(4120))
	mBase = m.M
	if v66 == int32(0) {
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v135 = int32(-1)
	goto L11
L33:
	;
	goto L32
L34:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v84 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L35:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	if v76 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v79 = F_sp_copy(m, v76, v31+int32(6180))
	mBase = m.M
	if v79 == int32(0) {
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v135 = int32(-1)
	goto L11
L39:
	;
	goto L38
L40:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v95 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L41:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	if v87 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v90 = F_sp_copy(m, v87, v31+int32(8240))
	mBase = m.M
	if v90 == int32(0) {
		goto L40
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v135 = int32(-1)
	goto L11
L45:
	;
	goto L44
L46:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v106 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	if v98 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v101 = F_sp_copy(m, v98, v31+int32(10300))
	mBase = m.M
	if v101 == int32(0) {
		goto L46
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v135 = int32(-1)
	goto L11
L51:
	;
	goto L50
L52:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v117 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L53:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	if v109 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v112 = F_sp_copy(m, v109, v31+int32(12360))
	mBase = m.M
	if v112 == int32(0) {
		goto L52
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v135 = int32(-1)
	goto L11
L57:
	;
	goto L56
L58:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	v129 = int32(1)
	v130 = v128 | v129
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v130)
	v135 = v129
	goto L11
L59:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	if v120 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v123 = F_sp_copy(m, v120, v31+int32(14420))
	mBase = m.M
	if v123 == int32(0) {
		goto L58
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v135 = int32(-1)
	goto L11
L63:
	;
	goto L62
L64:
	;
	goto L10
L65:
	;
	return int32(0)
L66:
	;
	if v141 < int32(0) {
		v154 = v7
		goto L1
	} else {
		goto L67
	}
L67:
	;
	v147 = int32(1)
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v150 = F_der_to_enc_pem_alloc(m, v148, v141, l1, l2, l3, v147, l4, l5)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L65
	} else {
		goto L68
	}
L68:
	;
	if v150 != 0 {
		v154 = v147
		goto L1
	} else {
		goto L69
	}
L69:
	;
	v154 = int32(0)
	goto L1
}
