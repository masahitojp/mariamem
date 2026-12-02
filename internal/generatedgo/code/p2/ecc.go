package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ECC_populate_EVP_PKEY(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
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
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v3
	if l0 == v3 {
		v135 = v3
		m.G0 = v9 + int32(16)
		return v135
	} else {
		if l1 == int32(0) {
			v135 = v3
			m.G0 = v9 + int32(16)
			return v135
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if v17 == int32(0) {
				v135 = v3
				m.G0 = v9 + int32(16)
				return v135
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				switch v20 - int32(1) {
				case 0:
					v112 = int32(0)
					v115 = F_SetEccPublicKey(m, v112, v17, v112, int32(1), v112)
					mBase = m.M
					if v115 <= int32(0) {
						v135 = v3
						m.G0 = v9 + int32(16)
						return v135
					} else {
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v119 = F_wolfSSL_Realloc(m, v118, v115)
						mBase = m.M
						v120 = m.ExcPending
						if v120 != 0 {
							return int32(0)
						} else {
							if v119 == int32(0) {
								v135 = v3
								m.G0 = v9 + int32(16)
								return v135
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v119
								v124 = int32(1)
								v127 = F_SetEccPublicKey(m, v119, v17, v115, v124, int32(0))
								mBase = m.M
								if v127 < int32(0) {
									F_wolfSSL_Free(m, v119)
									mBase = m.M
									v131 = m.ExcPending
									if v131 != 0 {
										return int32(0)
									} else {
										v135 = int32(0)
										m.G0 = v9 + int32(16)
										return v135
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v127
									v135 = v124
									m.G0 = v9 + int32(16)
									return v135
								}
							}
						}
					}
				case 1, 2:
					v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 22, 2))))
					if v23 != 0 {
						v27 = F_wc_EccKeyToPKCS8(m, v17, int32(0), v9+int32(12))
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return int32(0)
						} else {
							if v27 != int32(-202) {
								v135 = v3
								m.G0 = v9 + int32(16)
								return v135
							} else {
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								v34 = F_wolfSSL_Malloc(m, v33)
								mBase = m.M
								v35 = m.ExcPending
								if v35 != 0 {
									return int32(0)
								} else {
									if v34 == int32(0) {
										v135 = v3
										m.G0 = v9 + int32(16)
										return v135
									} else {
										v40 = F_wc_EccKeyToPKCS8(m, v17, v34, v9+int32(12))
										mBase = m.M
										v41 = m.ExcPending
										if v41 != 0 {
											return int32(0)
										} else {
											if int32(0) <= v40 {
												v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												if v44 != 0 {
													F_wolfSSL_Free(m, v44)
													mBase = m.M
													v46 = m.ExcPending
													if v46 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v34
														v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v48
														v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 22, 2))))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 2))) = uint16(v50)
														v135 = int32(1)
														m.G0 = v9 + int32(16)
														return v135
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v34
													v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v48
													v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 22, 2))))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 2))) = uint16(v50)
													v135 = int32(1)
													m.G0 = v9 + int32(16)
													return v135
												}
											} else {
												F_wolfSSL_Free(m, v34)
												mBase = m.M
												v54 = m.ExcPending
												if v54 != 0 {
													return int32(0)
												} else {
													v135 = v3
													m.G0 = v9 + int32(16)
													return v135
												}
											}
										}
									}
								}
							}
						}
					} else {
						if v20 != int32(3) {
							v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 2))))
							if v57 != 0 {
								v61 = int32(1)
								v62 = int32(0)
								v63 = m.G0
								v64 = int32(16)
								v65 = v63 - v64
								m.G0 = v65
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4))) = v62
								v73 = F_wc_BuildEccKeyDer(m, v17, v62, v65+int32(12), v61, v61)
								mBase = m.M
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
								m.G0 = v65 + v64
								if v73 == int32(-202) {
									v80 = v74
								} else {
									v80 = v73
								}
								if v80 <= int32(0) {
									v135 = v3
									m.G0 = v9 + int32(16)
									return v135
								} else {
									v83 = F_wolfSSL_Malloc(m, v80)
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										return int32(0)
									} else {
										if v83 == int32(0) {
											v135 = v3
											m.G0 = v9 + int32(16)
											return v135
										} else {
											v88 = m.G0
											v89 = int32(16)
											v90 = v88 - v89
											m.G0 = v90
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4))) = v80
											v95 = int32(1)
											v97 = F_wc_BuildEccKeyDer(m, v17, v83, v90+int32(12), v95, v95)
											mBase = m.M
											m.G0 = v90 + v89
											if int32(0) <= v97 {
												v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												if v103 != 0 {
													F_wolfSSL_Free(m, v103)
													mBase = m.M
													v105 = m.ExcPending
													if v105 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v83
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v80
														v135 = int32(1)
														m.G0 = v9 + int32(16)
														return v135
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v83
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v80
													v135 = int32(1)
													m.G0 = v9 + int32(16)
													return v135
												}
											} else {
												F_wolfSSL_Free(m, v83)
												mBase = m.M
												v110 = m.ExcPending
												if v110 != 0 {
													return int32(0)
												} else {
													v135 = v3
													m.G0 = v9 + int32(16)
													return v135
												}
											}
										}
									}
								}
							} else {
								v59 = F_wc_ecc_make_pub(m, v17, int32(0))
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									return int32(0)
								} else {
									if v59 != 0 {
										v135 = v3
										m.G0 = v9 + int32(16)
										return v135
									} else {
										v61 = int32(1)
										v62 = int32(0)
										v63 = m.G0
										v64 = int32(16)
										v65 = v63 - v64
										m.G0 = v65
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4))) = v62
										v73 = F_wc_BuildEccKeyDer(m, v17, v62, v65+int32(12), v61, v61)
										mBase = m.M
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
										m.G0 = v65 + v64
										if v73 == int32(-202) {
											v80 = v74
										} else {
											v80 = v73
										}
										if v80 <= int32(0) {
											v135 = v3
											m.G0 = v9 + int32(16)
											return v135
										} else {
											v83 = F_wolfSSL_Malloc(m, v80)
											mBase = m.M
											v84 = m.ExcPending
											if v84 != 0 {
												return int32(0)
											} else {
												if v83 == int32(0) {
													v135 = v3
													m.G0 = v9 + int32(16)
													return v135
												} else {
													v88 = m.G0
													v89 = int32(16)
													v90 = v88 - v89
													m.G0 = v90
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4))) = v80
													v95 = int32(1)
													v97 = F_wc_BuildEccKeyDer(m, v17, v83, v90+int32(12), v95, v95)
													mBase = m.M
													m.G0 = v90 + v89
													if int32(0) <= v97 {
														v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
														if v103 != 0 {
															F_wolfSSL_Free(m, v103)
															mBase = m.M
															v105 = m.ExcPending
															if v105 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v83
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v80
																v135 = int32(1)
																m.G0 = v9 + int32(16)
																return v135
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v83
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v80
															v135 = int32(1)
															m.G0 = v9 + int32(16)
															return v135
														}
													} else {
														F_wolfSSL_Free(m, v83)
														mBase = m.M
														v110 = m.ExcPending
														if v110 != 0 {
															return int32(0)
														} else {
															v135 = v3
															m.G0 = v9 + int32(16)
															return v135
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							v59 = F_wc_ecc_make_pub(m, v17, int32(0))
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return int32(0)
							} else {
								if v59 != 0 {
									v135 = v3
									m.G0 = v9 + int32(16)
									return v135
								} else {
									v61 = int32(1)
									v62 = int32(0)
									v63 = m.G0
									v64 = int32(16)
									v65 = v63 - v64
									m.G0 = v65
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4))) = v62
									v73 = F_wc_BuildEccKeyDer(m, v17, v62, v65+int32(12), v61, v61)
									mBase = m.M
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
									m.G0 = v65 + v64
									if v73 == int32(-202) {
										v80 = v74
									} else {
										v80 = v73
									}
									if v80 <= int32(0) {
										v135 = v3
										m.G0 = v9 + int32(16)
										return v135
									} else {
										v83 = F_wolfSSL_Malloc(m, v80)
										mBase = m.M
										v84 = m.ExcPending
										if v84 != 0 {
											return int32(0)
										} else {
											if v83 == int32(0) {
												v135 = v3
												m.G0 = v9 + int32(16)
												return v135
											} else {
												v88 = m.G0
												v89 = int32(16)
												v90 = v88 - v89
												m.G0 = v90
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4))) = v80
												v95 = int32(1)
												v97 = F_wc_BuildEccKeyDer(m, v17, v83, v90+int32(12), v95, v95)
												mBase = m.M
												m.G0 = v90 + v89
												if int32(0) <= v97 {
													v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
													if v103 != 0 {
														F_wolfSSL_Free(m, v103)
														mBase = m.M
														v105 = m.ExcPending
														if v105 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v83
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v80
															v135 = int32(1)
															m.G0 = v9 + int32(16)
															return v135
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v83
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v80
														v135 = int32(1)
														m.G0 = v9 + int32(16)
														return v135
													}
												} else {
													F_wolfSSL_Free(m, v83)
													mBase = m.M
													v110 = m.ExcPending
													if v110 != 0 {
														return int32(0)
													} else {
														v135 = v3
														m.G0 = v9 + int32(16)
														return v135
													}
												}
											}
										}
									}
								}
							}
						}
					}
				default:
					v135 = v3
					m.G0 = v9 + int32(16)
					return v135
				}
			}
		}
	}
}
func F_EccSign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v9 = F_wc_ecc_sign_hash(m, l1, l2, l3, l4, v8, l5)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F_ecc_projective_dbl_point_safe(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v6 != 0 {
		v138 = F__ecc_projective_dbl_point(m, l0, l1, l3, l4)
		mBase = m.M
		if v138 != 0 {
			v182 = v138
			return v182
		} else {
			v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4120, 2))))
			if v139 != 0 {
				return int32(0)
			} else {
				v142 = int32(0)
				if l1 == v142 {
					v153 = int32(-98)
				} else {
					v146 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v146)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v142
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(int32(0))
					v153 = v146
				}
				if v153 != 0 {
					v182 = v153
				} else {
					v155 = l1 + int32(2060)
					v156 = int32(0)
					if v155 == v156 {
						v167 = int32(-98)
					} else {
						v160 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 1))) = uint8(v160)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4))) = v156
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 2))) = uint16(int32(0))
						v167 = v160
					}
					if v167 != 0 {
						v182 = v167
					} else {
						v169 = l1 + int32(4120)
						if v169 == int32(0) {
							v181 = int32(-98)
						} else {
							v174 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 1))) = uint8(v174)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4))) = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 2))) = uint16(int32(1))
							v181 = v174
						}
						v182 = v181
					}
				}
				return v182
			}
		}
	} else {
		v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2060, 2))))
		if v7 != 0 {
			v138 = F__ecc_projective_dbl_point(m, l0, l1, l3, l4)
			mBase = m.M
			if v138 != 0 {
				v182 = v138
				return v182
			} else {
				v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4120, 2))))
				if v139 != 0 {
					return int32(0)
				} else {
					v142 = int32(0)
					if l1 == v142 {
						v153 = int32(-98)
					} else {
						v146 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v146)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v142
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(int32(0))
						v153 = v146
					}
					if v153 != 0 {
						v182 = v153
					} else {
						v155 = l1 + int32(2060)
						v156 = int32(0)
						if v155 == v156 {
							v167 = int32(-98)
						} else {
							v160 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 1))) = uint8(v160)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4))) = v156
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 2))) = uint16(int32(0))
							v167 = v160
						}
						if v167 != 0 {
							v182 = v167
						} else {
							v169 = l1 + int32(4120)
							if v169 == int32(0) {
								v181 = int32(-98)
							} else {
								v174 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 1))) = uint8(v174)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4))) = int32(1)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 2))) = uint16(int32(1))
								v181 = v174
							}
							v182 = v181
						}
					}
					return v182
				}
			}
		} else {
			if l1 == int32(0) {
				return int32(-170)
			} else {
				v12 = int32(0)
				v21 = base.B2i32(l0 == v12) | base.B2i32(l1 == v12)
				if v21 != 0 {
					v22 = int32(-98)
				} else {
					v22 = v12
				}
				v24 = base.B2i32(l0 == l1)
				if l0 == l1 {
					v25 = v22
				} else {
					v25 = int32(-98)
				}
				if l0 == l1 {
					v49 = v25
				} else {
					if v21 != 0 {
						v49 = v25
					} else {
						v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
						v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
						if base.Ui32(v28) < base.Ui32(v27) {
							v49 = int32(-98)
						} else {
							if v27 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
							} else {
								v35 = v27 << (uint(int32(2)) % 32)
								if v35 == int32(0) {
								} else {
									v38 = int32(8)
									base.MemoryCopy(m, l1+v38, l0+v38, v35)
								}
							}
							v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v44)
							v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v46)
							v49 = int32(0)
						}
					}
				}
				if v49 != 0 {
					v182 = v49
					return v182
				} else {
					v51 = int32(2060)
					v52 = l0 + v51
					v54 = l1 + v51
					v55 = int32(0)
					v64 = base.B2i32(v52 == v55) | base.B2i32(v54 == v55)
					if v64 != 0 {
						v65 = int32(-98)
					} else {
						v65 = v55
					}
					v67 = base.B2i32(v52 == v54)
					if v52 == v54 {
						v68 = v65
					} else {
						v68 = int32(-98)
					}
					if v52 == v54 {
						v92 = v68
					} else {
						if v64 != 0 {
							v92 = v68
						} else {
							v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))))
							v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2, 2))))
							if base.Ui32(v71) < base.Ui32(v70) {
								v92 = int32(-98)
							} else {
								if v70 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = int32(0)
								} else {
									v78 = v70 << (uint(int32(2)) % 32)
									if v78 == int32(0) {
									} else {
										v184 = int32(2068)
										base.MemoryCopy(m, l1+v184, l0+v184, v78)
									}
								}
								v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))) = uint16(v87)
								v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 1))) = uint8(v89)
								v92 = int32(0)
							}
						}
					}
					if v92 != 0 {
						v182 = v92
						return v182
					} else {
						v94 = int32(4120)
						v95 = l0 + v94
						v97 = l1 + v94
						v98 = int32(0)
						v107 = base.B2i32(v95 == v98) | base.B2i32(v97 == v98)
						if v107 != 0 {
							v108 = int32(-98)
						} else {
							v108 = v98
						}
						v110 = base.B2i32(v95 == v97)
						if v95 == v97 {
							v111 = v108
						} else {
							v111 = int32(-98)
						}
						if v95 == v97 {
							v135 = v111
						} else {
							if v107 != 0 {
								v135 = v111
							} else {
								v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
								v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 2))))
								if base.Ui32(v114) < base.Ui32(v113) {
									v135 = int32(-98)
								} else {
									if v113 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4))) = int32(0)
									} else {
										v121 = v113 << (uint(int32(2)) % 32)
										if v121 == int32(0) {
										} else {
											v186 = int32(4128)
											base.MemoryCopy(m, l1+v186, l0+v186, v121)
										}
									}
									v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 2))) = uint16(v130)
									v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 1))) = uint8(v132)
									v135 = int32(0)
								}
							}
						}
						return v135
					}
				}
			}
		}
	}
}
