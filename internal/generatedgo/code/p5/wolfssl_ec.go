package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EC_KEY_LoadDer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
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
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v4
	v13 = int32(-1)
	if l0 == v4 {
		v148 = v13
		m.G0 = v9 + int32(16)
		return v148
	} else {
		if l2 <= int32(0) {
			v148 = v13
			m.G0 = v9 + int32(16)
			return v148
		} else {
			if l1 == int32(0) {
				v148 = v13
				m.G0 = v9 + int32(16)
				return v148
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v20 == int32(0) {
					v148 = v13
					m.G0 = v9 + int32(16)
					return v148
				} else {
					v23 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 2))) = uint16(v23)
					v30 = F_ToTraditionalInline_ex2(m, l1, v9+int32(12), l2, v9+int32(8), v23)
					mBase = m.M
					if int32(0) <= v30 {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 2))) = uint16(v33)
						v38 = v9 + int32(12)
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v40 = int32(0)
						v43 = m.G0
						v45 = v43 - int32(256)
						m.G0 = v45
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 15, 1))) = uint8(v40)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = v40
						v66 = F_ToTraditionalInline_ex2(m, l1, v38, l2, v45+int32(8), v45+int32(4))
						mBase = m.M
						if v40 <= v66 {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
							v70 = int32(0)
							v72 = F_wc_ecc_get_oid(m, v69, v70, v70)
							mBase = m.M
							v73 = v72
						} else {
							v73 = v40
						}
						if base.B2i32(l1 != v40)&base.B2i32(v38 != v40)&base.B2i32(v39 != v40)&base.B2i32(l2 != v40) == int32(0) {
							v124 = int32(-173)
						} else {
							v78 = v45 + int32(16)
							base.MemoryFill(m, v78, int32(0), int32(224))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 144, 4))) = int32(3)
							v84 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 68, 1))) = uint8(v84)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 52, 4))) = v45 + int32(15)
							v94 = F_GetASN_Items(m, int32(15940048), v78, int32(8), v84, l1, v38, l2)
							mBase = m.M
							v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 15, 1))))
							if v96 != v84 {
								v99 = int32(-140)
							} else {
								v99 = v94
							}
							if v94 != 0 {
								v100 = v94
							} else {
								v100 = v99
							}
							if v100 != 0 {
								if v100 != 0 {
									v124 = v100
								} else {
									v118 = v73
									v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4)))
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 84, 4)))
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 220, 4)))
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 224, 4)))
									v123 = F_wc_ecc_import_private_key_ex(m, v119, v120, v121, v122, v39, v118)
									mBase = m.M
									v124 = v123
								}
							} else {
								v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 125, 1))))
								if v101 == int32(0) {
									if v100 != 0 {
										v124 = v100
									} else {
										v118 = v73
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4)))
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 84, 4)))
										v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 220, 4)))
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 224, 4)))
										v123 = F_wc_ecc_import_private_key_ex(m, v119, v120, v121, v122, v39, v118)
										mBase = m.M
										v124 = v123
									}
								} else {
									v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 153, 1))))
									if v104 == int32(0) {
										v124 = int32(-140)
									} else {
										v108 = int32(-172)
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 148, 4)))
										v110 = int32(0)
										v113 = F_wc_ecc_get_oid(m, v109, v110, v45+int32(252))
										mBase = m.M
										if v113 < v110 {
											v124 = v108
										} else {
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 252, 4)))
											if v116 != 0 {
												v118 = v113
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4)))
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 84, 4)))
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 220, 4)))
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 224, 4)))
												v123 = F_wc_ecc_import_private_key_ex(m, v119, v120, v121, v122, v39, v118)
												mBase = m.M
												v124 = v123
											} else {
												v124 = v108
											}
										}
									}
								}
							}
						}
						m.G0 = v45 + int32(256)
						v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
						v132 = int32(0)
						v134 = v129&int32(254) | base.B2i32(v132 <= v124)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v134)
						if v124 < v132 {
							v148 = v13
							m.G0 = v9 + int32(16)
							return v148
						} else {
							v140 = F_SetECKeyExternal(m, l0)
							mBase = m.M
							v143 = m.ExcPending
							if v143 != 0 {
								return int32(0)
							} else {
								if v140 == int32(1) {
									v146 = int32(1)
								} else {
									v146 = int32(-1)
								}
								v148 = v146
								m.G0 = v9 + int32(16)
								return v148
							}
						}
					} else {
						if v30 != int32(-140) {
							v148 = v13
							m.G0 = v9 + int32(16)
							return v148
						} else {
							v38 = v9 + int32(12)
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v40 = int32(0)
							v43 = m.G0
							v45 = v43 - int32(256)
							m.G0 = v45
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 15, 1))) = uint8(v40)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = v40
							v66 = F_ToTraditionalInline_ex2(m, l1, v38, l2, v45+int32(8), v45+int32(4))
							mBase = m.M
							if v40 <= v66 {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
								v70 = int32(0)
								v72 = F_wc_ecc_get_oid(m, v69, v70, v70)
								mBase = m.M
								v73 = v72
							} else {
								v73 = v40
							}
							if base.B2i32(l1 != v40)&base.B2i32(v38 != v40)&base.B2i32(v39 != v40)&base.B2i32(l2 != v40) == int32(0) {
								v124 = int32(-173)
							} else {
								v78 = v45 + int32(16)
								base.MemoryFill(m, v78, int32(0), int32(224))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 144, 4))) = int32(3)
								v84 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 68, 1))) = uint8(v84)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 52, 4))) = v45 + int32(15)
								v94 = F_GetASN_Items(m, int32(15940048), v78, int32(8), v84, l1, v38, l2)
								mBase = m.M
								v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 15, 1))))
								if v96 != v84 {
									v99 = int32(-140)
								} else {
									v99 = v94
								}
								if v94 != 0 {
									v100 = v94
								} else {
									v100 = v99
								}
								if v100 != 0 {
									if v100 != 0 {
										v124 = v100
									} else {
										v118 = v73
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4)))
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 84, 4)))
										v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 220, 4)))
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 224, 4)))
										v123 = F_wc_ecc_import_private_key_ex(m, v119, v120, v121, v122, v39, v118)
										mBase = m.M
										v124 = v123
									}
								} else {
									v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 125, 1))))
									if v101 == int32(0) {
										if v100 != 0 {
											v124 = v100
										} else {
											v118 = v73
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4)))
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 84, 4)))
											v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 220, 4)))
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 224, 4)))
											v123 = F_wc_ecc_import_private_key_ex(m, v119, v120, v121, v122, v39, v118)
											mBase = m.M
											v124 = v123
										}
									} else {
										v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 153, 1))))
										if v104 == int32(0) {
											v124 = int32(-140)
										} else {
											v108 = int32(-172)
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 148, 4)))
											v110 = int32(0)
											v113 = F_wc_ecc_get_oid(m, v109, v110, v45+int32(252))
											mBase = m.M
											if v113 < v110 {
												v124 = v108
											} else {
												v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 252, 4)))
												if v116 != 0 {
													v118 = v113
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4)))
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 84, 4)))
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 220, 4)))
													v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 224, 4)))
													v123 = F_wc_ecc_import_private_key_ex(m, v119, v120, v121, v122, v39, v118)
													mBase = m.M
													v124 = v123
												} else {
													v124 = v108
												}
											}
										}
									}
								}
							}
							m.G0 = v45 + int32(256)
							v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
							v132 = int32(0)
							v134 = v129&int32(254) | base.B2i32(v132 <= v124)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v134)
							if v124 < v132 {
								v148 = v13
								m.G0 = v9 + int32(16)
								return v148
							} else {
								v140 = F_SetECKeyExternal(m, l0)
								mBase = m.M
								v143 = m.ExcPending
								if v143 != 0 {
									return int32(0)
								} else {
									if v140 == int32(1) {
										v146 = int32(1)
									} else {
										v146 = int32(-1)
									}
									v148 = v146
									m.G0 = v9 + int32(16)
									return v148
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_EC_KEY_LoadDer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v22 int32
	_ = v22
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
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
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
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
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
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v282 int32
	_ = v282
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v5
	if l0 == v5 {
		v26 = int32(-1)
		v27 = int32(0)
	} else {
		if l2 <= int32(0) {
			v26 = int32(-1)
			v27 = int32(0)
		} else {
			if l1 == int32(0) {
				v26 = int32(-1)
				v27 = int32(0)
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v22 != 0 {
					v26 = int32(1)
					v27 = int32(1)
				} else {
					v26 = int32(-1)
					v27 = int32(0)
				}
			}
		}
	}
	if v27 != 0 {
		v29 = int32(-1)
	} else {
		v29 = v26
	}
	if base.Ui32(l3-int32(3)) < base.Ui32(int32(-2)) {
		v34 = v29
	} else {
		v34 = v26
	}
	if v34 != int32(1) {
		v337 = v34
		m.G0 = v10 + int32(16)
		return v337
	} else {
		v37 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 2))) = uint16(v37)
		v44 = F_ToTraditionalInline_ex2(m, l1, v10+int32(12), l2, v10+int32(8), v37)
		mBase = m.M
		if int32(0) <= v44 {
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 2))) = uint16(v47)
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if l3 == int32(1) {
				v57 = v10 + int32(12)
				v58 = int32(0)
				v61 = m.G0
				v63 = v61 - int32(256)
				m.G0 = v63
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 15, 1))) = uint8(v58)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v58
				v84 = F_ToTraditionalInline_ex2(m, l1, v57, l2, v63+int32(8), v63+int32(4))
				mBase = m.M
				if v58 <= v84 {
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
					v88 = int32(0)
					v90 = F_wc_ecc_get_oid(m, v87, v88, v88)
					mBase = m.M
					v91 = v90
				} else {
					v91 = v58
				}
				if base.B2i32(l1 != v58)&base.B2i32(v57 != v58)&base.B2i32(v53 != v58)&base.B2i32(l2 != v58) == int32(0) {
					v142 = int32(-173)
				} else {
					v96 = v63 + int32(16)
					base.MemoryFill(m, v96, int32(0), int32(224))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 144, 4))) = int32(3)
					v102 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 68, 1))) = uint8(v102)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 52, 4))) = v63 + int32(15)
					v112 = F_GetASN_Items(m, int32(15940048), v96, int32(8), v102, l1, v57, l2)
					mBase = m.M
					v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 15, 1))))
					if v114 != v102 {
						v117 = int32(-140)
					} else {
						v117 = v112
					}
					if v112 != 0 {
						v118 = v112
					} else {
						v118 = v117
					}
					if v118 != 0 {
						if v118 != 0 {
							v142 = v118
						} else {
							v136 = v91
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 4)))
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 84, 4)))
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 220, 4)))
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 224, 4)))
							v141 = F_wc_ecc_import_private_key_ex(m, v137, v138, v139, v140, v53, v136)
							mBase = m.M
							v142 = v141
						}
					} else {
						v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 125, 1))))
						if v119 == int32(0) {
							if v118 != 0 {
								v142 = v118
							} else {
								v136 = v91
								v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 4)))
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 84, 4)))
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 220, 4)))
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 224, 4)))
								v141 = F_wc_ecc_import_private_key_ex(m, v137, v138, v139, v140, v53, v136)
								mBase = m.M
								v142 = v141
							}
						} else {
							v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 153, 1))))
							if v122 == int32(0) {
								v142 = int32(-140)
							} else {
								v126 = int32(-172)
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 148, 4)))
								v128 = int32(0)
								v131 = F_wc_ecc_get_oid(m, v127, v128, v63+int32(252))
								mBase = m.M
								if v131 < v128 {
									v142 = v126
								} else {
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 252, 4)))
									if v134 != 0 {
										v136 = v131
										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 4)))
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 84, 4)))
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 220, 4)))
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 224, 4)))
										v141 = F_wc_ecc_import_private_key_ex(m, v137, v138, v139, v140, v53, v136)
										mBase = m.M
										v142 = v141
									} else {
										v142 = v126
									}
								}
							}
						}
					}
				}
				m.G0 = v63 + int32(256)
				v306 = v142
				v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
				v312 = int32(0)
				v314 = v309&int32(254) | base.B2i32(v312 <= v306)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v314)
				if v306 < v312 {
					v337 = int32(-1)
					m.G0 = v10 + int32(16)
					return v337
				} else {
					v330 = F_SetECKeyExternal(m, l0)
					mBase = m.M
					v331 = m.ExcPending
					if v331 != 0 {
						return int32(0)
					} else {
						if v330 == int32(1) {
							v334 = int32(1)
						} else {
							v334 = int32(-1)
						}
						v337 = v334
						m.G0 = v10 + int32(16)
						return v337
					}
				}
			} else {
				v148 = v10 + int32(12)
				v151 = m.G0
				v153 = v151 - int32(240)
				m.G0 = v153
				v155 = int32(-173)
				if l1 == int32(0) {
					v224 = v155
				} else {
					if v148 == int32(0) {
						v224 = v155
					} else {
						if v53 == int32(0) {
							v224 = v155
						} else {
							if l2 == int32(0) {
								v224 = v155
							} else {
								v164 = int32(0)
								base.MemoryFill(m, v153, v164, int32(168))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 100, 4))) = int32(3)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 68, 4))) = int32(7)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 64, 4))) = int32(15937998)
								v173 = int32(6)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 80, 1))) = uint8(v173)
								v178 = F_GetASN_Items(m, int32(15940080), v153, v173, int32(1), l1, v148, l2)
								mBase = m.M
								if v178 == v164 {
									v199 = v153 + int32(140)
									v200 = v153 + int32(84)
									v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 25, 1))))
									if v201 == int32(0) {
										v224 = int32(-140)
									} else {
										v205 = int32(-144)
										v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 20, 4)))
										v207 = int32(0)
										v210 = F_wc_ecc_get_oid(m, v206, v207, v153+int32(236))
										mBase = m.M
										if v210 < v207 {
											v224 = v205
										} else {
											v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 236, 4)))
											if v213 == int32(0) {
												v224 = v205
											} else {
												v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4)))
												v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 12, 4)))
												v220 = F_wc_ecc_import_x963_ex(m, v218, v219, v53, v210)
												mBase = m.M
												if v220 != 0 {
													v221 = int32(-171)
												} else {
													v221 = int32(0)
												}
												v224 = v221
											}
										}
									}
								} else {
									base.MemoryFill(m, v153, int32(0), int32(224))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 128, 4))) = int32(3)
									v193 = F_GetASN_Items(m, int32(15940048), v153, int32(8), int32(1), l1, v148, l2)
									mBase = m.M
									if v193 != 0 {
										v224 = int32(-140)
									} else {
										v199 = v153 + int32(196)
										v200 = v153 + int32(112)
										v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 25, 1))))
										if v201 == int32(0) {
											v224 = int32(-140)
										} else {
											v205 = int32(-144)
											v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 20, 4)))
											v207 = int32(0)
											v210 = F_wc_ecc_get_oid(m, v206, v207, v153+int32(236))
											mBase = m.M
											if v210 < v207 {
												v224 = v205
											} else {
												v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 236, 4)))
												if v213 == int32(0) {
													v224 = v205
												} else {
													v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4)))
													v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 12, 4)))
													v220 = F_wc_ecc_import_x963_ex(m, v218, v219, v53, v210)
													mBase = m.M
													if v220 != 0 {
														v221 = int32(-171)
													} else {
														v221 = int32(0)
													}
													v224 = v221
												}
											}
										}
									}
								}
							}
						}
					}
				}
				m.G0 = v153 + int32(240)
				if int32(0) <= v224 {
					v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
					v323 = v321 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v323)
					v330 = F_SetECKeyExternal(m, l0)
					mBase = m.M
					v331 = m.ExcPending
					if v331 != 0 {
						return int32(0)
					} else {
						if v330 == int32(1) {
							v334 = int32(1)
						} else {
							v334 = int32(-1)
						}
						v337 = v334
						m.G0 = v10 + int32(16)
						return v337
					}
				} else {
					v231 = F_wolfSSL_Malloc(m, int32(8272))
					mBase = m.M
					v234 = m.ExcPending
					if v234 != 0 {
						return int32(0)
					} else {
						if v231 == int32(0) {
							v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
							v239 = v237 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v239)
							v337 = int32(-1)
							m.G0 = v10 + int32(16)
							return v337
						} else {
							v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 20, 4)))
							if v231 == int32(0) {
								v265 = int32(-173)
							} else {
								v248 = int32(0)
								base.MemoryFill(m, v231, v248, int32(8272))
								v261 = F_sp_init_multi(m, v231+int32(6208), v231+int32(24), v231+int32(2084), v231+int32(4144), v248, v248)
								mBase = m.M
								if v261 != 0 {
									v265 = int32(-125)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 20, 4))) = v243
									v265 = int32(0)
								}
							}
							if v265 != 0 {
								v301 = v231
								v302 = v265
								F_wolfSSL_Free(m, v301)
								mBase = m.M
								v304 = m.ExcPending
								if v304 != 0 {
									return int32(0)
								} else {
									v306 = v302
									v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
									v312 = int32(0)
									v314 = v309&int32(254) | base.B2i32(v312 <= v306)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v314)
									if v306 < v312 {
										v337 = int32(-1)
										m.G0 = v10 + int32(16)
										return v337
									} else {
										v330 = F_SetECKeyExternal(m, l0)
										mBase = m.M
										v331 = m.ExcPending
										if v331 != 0 {
											return int32(0)
										} else {
											if v330 == int32(1) {
												v334 = int32(1)
											} else {
												v334 = int32(-1)
											}
											v337 = v334
											m.G0 = v10 + int32(16)
											return v337
										}
									}
								}
							} else {
								v268 = F_wc_ecc_import_x963_ex2(m, l1, l2, v231, int32(0), int32(1))
								mBase = m.M
								if v268 != 0 {
									if v231 != 0 {
										F_sp_clear(m, v231+int32(24))
										mBase = m.M
										F_sp_clear(m, v231+int32(2084))
										mBase = m.M
										F_sp_clear(m, v231+int32(4144))
										mBase = m.M
										F_sp_forcezero(m, v231+int32(6208))
										mBase = m.M
									} else {
									}
									v301 = v231
									v302 = v268
									F_wolfSSL_Free(m, v301)
									mBase = m.M
									v304 = m.ExcPending
									if v304 != 0 {
										return int32(0)
									} else {
										v306 = v302
										v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
										v312 = int32(0)
										v314 = v309&int32(254) | base.B2i32(v312 <= v306)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v314)
										if v306 < v312 {
											v337 = int32(-1)
											m.G0 = v10 + int32(16)
											return v337
										} else {
											v330 = F_SetECKeyExternal(m, l0)
											mBase = m.M
											v331 = m.ExcPending
											if v331 != 0 {
												return int32(0)
											} else {
												if v330 == int32(1) {
													v334 = int32(1)
												} else {
													v334 = int32(-1)
												}
												v337 = v334
												m.G0 = v10 + int32(16)
												return v337
											}
										}
									}
								} else {
									v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v231
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l2
									if v282 != 0 {
										F_sp_clear(m, v282+int32(24))
										mBase = m.M
										F_sp_clear(m, v282+int32(2084))
										mBase = m.M
										F_sp_clear(m, v282+int32(4144))
										mBase = m.M
										F_sp_forcezero(m, v282+int32(6208))
										mBase = m.M
									} else {
									}
									v298 = int32(0)
									if v282 == v298 {
										v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
										v323 = v321 | int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v323)
										v330 = F_SetECKeyExternal(m, l0)
										mBase = m.M
										v331 = m.ExcPending
										if v331 != 0 {
											return int32(0)
										} else {
											if v330 == int32(1) {
												v334 = int32(1)
											} else {
												v334 = int32(-1)
											}
											v337 = v334
											m.G0 = v10 + int32(16)
											return v337
										}
									} else {
										v301 = v282
										v302 = v298
										F_wolfSSL_Free(m, v301)
										mBase = m.M
										v304 = m.ExcPending
										if v304 != 0 {
											return int32(0)
										} else {
											v306 = v302
											v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
											v312 = int32(0)
											v314 = v309&int32(254) | base.B2i32(v312 <= v306)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v314)
											if v306 < v312 {
												v337 = int32(-1)
												m.G0 = v10 + int32(16)
												return v337
											} else {
												v330 = F_SetECKeyExternal(m, l0)
												mBase = m.M
												v331 = m.ExcPending
												if v331 != 0 {
													return int32(0)
												} else {
													if v330 == int32(1) {
														v334 = int32(1)
													} else {
														v334 = int32(-1)
													}
													v337 = v334
													m.G0 = v10 + int32(16)
													return v337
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
			if v44 != int32(-140) {
				v337 = int32(-1)
				m.G0 = v10 + int32(16)
				return v337
			} else {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if l3 == int32(1) {
					v57 = v10 + int32(12)
					v58 = int32(0)
					v61 = m.G0
					v63 = v61 - int32(256)
					m.G0 = v63
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 15, 1))) = uint8(v58)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v58
					v84 = F_ToTraditionalInline_ex2(m, l1, v57, l2, v63+int32(8), v63+int32(4))
					mBase = m.M
					if v58 <= v84 {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
						v88 = int32(0)
						v90 = F_wc_ecc_get_oid(m, v87, v88, v88)
						mBase = m.M
						v91 = v90
					} else {
						v91 = v58
					}
					if base.B2i32(l1 != v58)&base.B2i32(v57 != v58)&base.B2i32(v53 != v58)&base.B2i32(l2 != v58) == int32(0) {
						v142 = int32(-173)
					} else {
						v96 = v63 + int32(16)
						base.MemoryFill(m, v96, int32(0), int32(224))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 144, 4))) = int32(3)
						v102 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 68, 1))) = uint8(v102)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 52, 4))) = v63 + int32(15)
						v112 = F_GetASN_Items(m, int32(15940048), v96, int32(8), v102, l1, v57, l2)
						mBase = m.M
						v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 15, 1))))
						if v114 != v102 {
							v117 = int32(-140)
						} else {
							v117 = v112
						}
						if v112 != 0 {
							v118 = v112
						} else {
							v118 = v117
						}
						if v118 != 0 {
							if v118 != 0 {
								v142 = v118
							} else {
								v136 = v91
								v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 4)))
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 84, 4)))
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 220, 4)))
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 224, 4)))
								v141 = F_wc_ecc_import_private_key_ex(m, v137, v138, v139, v140, v53, v136)
								mBase = m.M
								v142 = v141
							}
						} else {
							v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 125, 1))))
							if v119 == int32(0) {
								if v118 != 0 {
									v142 = v118
								} else {
									v136 = v91
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 4)))
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 84, 4)))
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 220, 4)))
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 224, 4)))
									v141 = F_wc_ecc_import_private_key_ex(m, v137, v138, v139, v140, v53, v136)
									mBase = m.M
									v142 = v141
								}
							} else {
								v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 153, 1))))
								if v122 == int32(0) {
									v142 = int32(-140)
								} else {
									v126 = int32(-172)
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 148, 4)))
									v128 = int32(0)
									v131 = F_wc_ecc_get_oid(m, v127, v128, v63+int32(252))
									mBase = m.M
									if v131 < v128 {
										v142 = v126
									} else {
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 252, 4)))
										if v134 != 0 {
											v136 = v131
											v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 4)))
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 84, 4)))
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 220, 4)))
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 224, 4)))
											v141 = F_wc_ecc_import_private_key_ex(m, v137, v138, v139, v140, v53, v136)
											mBase = m.M
											v142 = v141
										} else {
											v142 = v126
										}
									}
								}
							}
						}
					}
					m.G0 = v63 + int32(256)
					v306 = v142
					v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
					v312 = int32(0)
					v314 = v309&int32(254) | base.B2i32(v312 <= v306)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v314)
					if v306 < v312 {
						v337 = int32(-1)
						m.G0 = v10 + int32(16)
						return v337
					} else {
						v330 = F_SetECKeyExternal(m, l0)
						mBase = m.M
						v331 = m.ExcPending
						if v331 != 0 {
							return int32(0)
						} else {
							if v330 == int32(1) {
								v334 = int32(1)
							} else {
								v334 = int32(-1)
							}
							v337 = v334
							m.G0 = v10 + int32(16)
							return v337
						}
					}
				} else {
					v148 = v10 + int32(12)
					v151 = m.G0
					v153 = v151 - int32(240)
					m.G0 = v153
					v155 = int32(-173)
					if l1 == int32(0) {
						v224 = v155
					} else {
						if v148 == int32(0) {
							v224 = v155
						} else {
							if v53 == int32(0) {
								v224 = v155
							} else {
								if l2 == int32(0) {
									v224 = v155
								} else {
									v164 = int32(0)
									base.MemoryFill(m, v153, v164, int32(168))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 100, 4))) = int32(3)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 68, 4))) = int32(7)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 64, 4))) = int32(15937998)
									v173 = int32(6)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 80, 1))) = uint8(v173)
									v178 = F_GetASN_Items(m, int32(15940080), v153, v173, int32(1), l1, v148, l2)
									mBase = m.M
									if v178 == v164 {
										v199 = v153 + int32(140)
										v200 = v153 + int32(84)
										v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 25, 1))))
										if v201 == int32(0) {
											v224 = int32(-140)
										} else {
											v205 = int32(-144)
											v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 20, 4)))
											v207 = int32(0)
											v210 = F_wc_ecc_get_oid(m, v206, v207, v153+int32(236))
											mBase = m.M
											if v210 < v207 {
												v224 = v205
											} else {
												v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 236, 4)))
												if v213 == int32(0) {
													v224 = v205
												} else {
													v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4)))
													v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 12, 4)))
													v220 = F_wc_ecc_import_x963_ex(m, v218, v219, v53, v210)
													mBase = m.M
													if v220 != 0 {
														v221 = int32(-171)
													} else {
														v221 = int32(0)
													}
													v224 = v221
												}
											}
										}
									} else {
										base.MemoryFill(m, v153, int32(0), int32(224))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 128, 4))) = int32(3)
										v193 = F_GetASN_Items(m, int32(15940048), v153, int32(8), int32(1), l1, v148, l2)
										mBase = m.M
										if v193 != 0 {
											v224 = int32(-140)
										} else {
											v199 = v153 + int32(196)
											v200 = v153 + int32(112)
											v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 25, 1))))
											if v201 == int32(0) {
												v224 = int32(-140)
											} else {
												v205 = int32(-144)
												v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 20, 4)))
												v207 = int32(0)
												v210 = F_wc_ecc_get_oid(m, v206, v207, v153+int32(236))
												mBase = m.M
												if v210 < v207 {
													v224 = v205
												} else {
													v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 236, 4)))
													if v213 == int32(0) {
														v224 = v205
													} else {
														v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4)))
														v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 12, 4)))
														v220 = F_wc_ecc_import_x963_ex(m, v218, v219, v53, v210)
														mBase = m.M
														if v220 != 0 {
															v221 = int32(-171)
														} else {
															v221 = int32(0)
														}
														v224 = v221
													}
												}
											}
										}
									}
								}
							}
						}
					}
					m.G0 = v153 + int32(240)
					if int32(0) <= v224 {
						v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
						v323 = v321 | int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v323)
						v330 = F_SetECKeyExternal(m, l0)
						mBase = m.M
						v331 = m.ExcPending
						if v331 != 0 {
							return int32(0)
						} else {
							if v330 == int32(1) {
								v334 = int32(1)
							} else {
								v334 = int32(-1)
							}
							v337 = v334
							m.G0 = v10 + int32(16)
							return v337
						}
					} else {
						v231 = F_wolfSSL_Malloc(m, int32(8272))
						mBase = m.M
						v234 = m.ExcPending
						if v234 != 0 {
							return int32(0)
						} else {
							if v231 == int32(0) {
								v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
								v239 = v237 & int32(254)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v239)
								v337 = int32(-1)
								m.G0 = v10 + int32(16)
								return v337
							} else {
								v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 20, 4)))
								if v231 == int32(0) {
									v265 = int32(-173)
								} else {
									v248 = int32(0)
									base.MemoryFill(m, v231, v248, int32(8272))
									v261 = F_sp_init_multi(m, v231+int32(6208), v231+int32(24), v231+int32(2084), v231+int32(4144), v248, v248)
									mBase = m.M
									if v261 != 0 {
										v265 = int32(-125)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 20, 4))) = v243
										v265 = int32(0)
									}
								}
								if v265 != 0 {
									v301 = v231
									v302 = v265
									F_wolfSSL_Free(m, v301)
									mBase = m.M
									v304 = m.ExcPending
									if v304 != 0 {
										return int32(0)
									} else {
										v306 = v302
										v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
										v312 = int32(0)
										v314 = v309&int32(254) | base.B2i32(v312 <= v306)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v314)
										if v306 < v312 {
											v337 = int32(-1)
											m.G0 = v10 + int32(16)
											return v337
										} else {
											v330 = F_SetECKeyExternal(m, l0)
											mBase = m.M
											v331 = m.ExcPending
											if v331 != 0 {
												return int32(0)
											} else {
												if v330 == int32(1) {
													v334 = int32(1)
												} else {
													v334 = int32(-1)
												}
												v337 = v334
												m.G0 = v10 + int32(16)
												return v337
											}
										}
									}
								} else {
									v268 = F_wc_ecc_import_x963_ex2(m, l1, l2, v231, int32(0), int32(1))
									mBase = m.M
									if v268 != 0 {
										if v231 != 0 {
											F_sp_clear(m, v231+int32(24))
											mBase = m.M
											F_sp_clear(m, v231+int32(2084))
											mBase = m.M
											F_sp_clear(m, v231+int32(4144))
											mBase = m.M
											F_sp_forcezero(m, v231+int32(6208))
											mBase = m.M
										} else {
										}
										v301 = v231
										v302 = v268
										F_wolfSSL_Free(m, v301)
										mBase = m.M
										v304 = m.ExcPending
										if v304 != 0 {
											return int32(0)
										} else {
											v306 = v302
											v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
											v312 = int32(0)
											v314 = v309&int32(254) | base.B2i32(v312 <= v306)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v314)
											if v306 < v312 {
												v337 = int32(-1)
												m.G0 = v10 + int32(16)
												return v337
											} else {
												v330 = F_SetECKeyExternal(m, l0)
												mBase = m.M
												v331 = m.ExcPending
												if v331 != 0 {
													return int32(0)
												} else {
													if v330 == int32(1) {
														v334 = int32(1)
													} else {
														v334 = int32(-1)
													}
													v337 = v334
													m.G0 = v10 + int32(16)
													return v337
												}
											}
										}
									} else {
										v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v231
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l2
										if v282 != 0 {
											F_sp_clear(m, v282+int32(24))
											mBase = m.M
											F_sp_clear(m, v282+int32(2084))
											mBase = m.M
											F_sp_clear(m, v282+int32(4144))
											mBase = m.M
											F_sp_forcezero(m, v282+int32(6208))
											mBase = m.M
										} else {
										}
										v298 = int32(0)
										if v282 == v298 {
											v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
											v323 = v321 | int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v323)
											v330 = F_SetECKeyExternal(m, l0)
											mBase = m.M
											v331 = m.ExcPending
											if v331 != 0 {
												return int32(0)
											} else {
												if v330 == int32(1) {
													v334 = int32(1)
												} else {
													v334 = int32(-1)
												}
												v337 = v334
												m.G0 = v10 + int32(16)
												return v337
											}
										} else {
											v301 = v282
											v302 = v298
											F_wolfSSL_Free(m, v301)
											mBase = m.M
											v304 = m.ExcPending
											if v304 != 0 {
												return int32(0)
											} else {
												v306 = v302
												v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
												v312 = int32(0)
												v314 = v309&int32(254) | base.B2i32(v312 <= v306)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v314)
												if v306 < v312 {
													v337 = int32(-1)
													m.G0 = v10 + int32(16)
													return v337
												} else {
													v330 = F_SetECKeyExternal(m, l0)
													mBase = m.M
													v331 = m.ExcPending
													if v331 != 0 {
														return int32(0)
													} else {
														if v330 == int32(1) {
															v334 = int32(1)
														} else {
															v334 = int32(-1)
														}
														v337 = v334
														m.G0 = v10 + int32(16)
														return v337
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
func F_wolfSSL_EC_KEY_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	if l0 == int32(0) {
		return
	} else {
		v6 = l0 + int32(28)
		v7 = int32(1)
		v9 = base.AtomicRmwSub32(m, v6, int32(0), v7)
		if v9 != v7 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(0)
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v14 != 0 {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
				F_wolfSSL_Free(m, v14)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					F_wolfSSL_EC_POINT_free(m, v18)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v21 != 0 {
							F_wolfSSL_Free(m, v21)
							mBase = m.M
							v23 = m.ExcPending
							if v23 != 0 {
								return
							} else {
								v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if v24 == int32(0) {
									v46 = base.AtomicFence(m)
									v47, v47__h = 0x0, 0x0
									base.Simd_p_v128_store(m, l0, int32(16), v47, v47__h)
									base.Simd_p_v128_store(m, l0, int32(0), v47, v47__h)
									v53 = base.AtomicFence(m)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return
									} else {
										return
									}
								} else {
									if v24 != 0 {
										F_sp_clear(m, v24+int32(24))
										mBase = m.M
										F_sp_clear(m, v24+int32(2084))
										mBase = m.M
										F_sp_clear(m, v24+int32(4144))
										mBase = m.M
										F_sp_forcezero(m, v24+int32(6208))
										mBase = m.M
									} else {
									}
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									if v40 == int32(0) {
										v46 = base.AtomicFence(m)
										v47, v47__h = 0x0, 0x0
										base.Simd_p_v128_store(m, l0, int32(16), v47, v47__h)
										base.Simd_p_v128_store(m, l0, int32(0), v47, v47__h)
										v53 = base.AtomicFence(m)
										F_wolfSSL_Free(m, l0)
										mBase = m.M
										v55 = m.ExcPending
										if v55 != 0 {
											return
										} else {
											return
										}
									} else {
										F_wolfSSL_Free(m, v40)
										mBase = m.M
										v44 = m.ExcPending
										if v44 != 0 {
											return
										} else {
											v46 = base.AtomicFence(m)
											v47, v47__h = 0x0, 0x0
											base.Simd_p_v128_store(m, l0, int32(16), v47, v47__h)
											base.Simd_p_v128_store(m, l0, int32(0), v47, v47__h)
											v53 = base.AtomicFence(m)
											F_wolfSSL_Free(m, l0)
											mBase = m.M
											v55 = m.ExcPending
											if v55 != 0 {
												return
											} else {
												return
											}
										}
									}
								}
							}
						} else {
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v24 == int32(0) {
								v46 = base.AtomicFence(m)
								v47, v47__h = 0x0, 0x0
								base.Simd_p_v128_store(m, l0, int32(16), v47, v47__h)
								base.Simd_p_v128_store(m, l0, int32(0), v47, v47__h)
								v53 = base.AtomicFence(m)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return
								} else {
									return
								}
							} else {
								if v24 != 0 {
									F_sp_clear(m, v24+int32(24))
									mBase = m.M
									F_sp_clear(m, v24+int32(2084))
									mBase = m.M
									F_sp_clear(m, v24+int32(4144))
									mBase = m.M
									F_sp_forcezero(m, v24+int32(6208))
									mBase = m.M
								} else {
								}
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if v40 == int32(0) {
									v46 = base.AtomicFence(m)
									v47, v47__h = 0x0, 0x0
									base.Simd_p_v128_store(m, l0, int32(16), v47, v47__h)
									base.Simd_p_v128_store(m, l0, int32(0), v47, v47__h)
									v53 = base.AtomicFence(m)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return
									} else {
										return
									}
								} else {
									F_wolfSSL_Free(m, v40)
									mBase = m.M
									v44 = m.ExcPending
									if v44 != 0 {
										return
									} else {
										v46 = base.AtomicFence(m)
										v47, v47__h = 0x0, 0x0
										base.Simd_p_v128_store(m, l0, int32(16), v47, v47__h)
										base.Simd_p_v128_store(m, l0, int32(0), v47, v47__h)
										v53 = base.AtomicFence(m)
										F_wolfSSL_Free(m, l0)
										mBase = m.M
										v55 = m.ExcPending
										if v55 != 0 {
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
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				F_wolfSSL_EC_POINT_free(m, v18)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v21 != 0 {
						F_wolfSSL_Free(m, v21)
						mBase = m.M
						v23 = m.ExcPending
						if v23 != 0 {
							return
						} else {
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v24 == int32(0) {
								v46 = base.AtomicFence(m)
								v47, v47__h = 0x0, 0x0
								base.Simd_p_v128_store(m, l0, int32(16), v47, v47__h)
								base.Simd_p_v128_store(m, l0, int32(0), v47, v47__h)
								v53 = base.AtomicFence(m)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return
								} else {
									return
								}
							} else {
								if v24 != 0 {
									F_sp_clear(m, v24+int32(24))
									mBase = m.M
									F_sp_clear(m, v24+int32(2084))
									mBase = m.M
									F_sp_clear(m, v24+int32(4144))
									mBase = m.M
									F_sp_forcezero(m, v24+int32(6208))
									mBase = m.M
								} else {
								}
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if v40 == int32(0) {
									v46 = base.AtomicFence(m)
									v47, v47__h = 0x0, 0x0
									base.Simd_p_v128_store(m, l0, int32(16), v47, v47__h)
									base.Simd_p_v128_store(m, l0, int32(0), v47, v47__h)
									v53 = base.AtomicFence(m)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return
									} else {
										return
									}
								} else {
									F_wolfSSL_Free(m, v40)
									mBase = m.M
									v44 = m.ExcPending
									if v44 != 0 {
										return
									} else {
										v46 = base.AtomicFence(m)
										v47, v47__h = 0x0, 0x0
										base.Simd_p_v128_store(m, l0, int32(16), v47, v47__h)
										base.Simd_p_v128_store(m, l0, int32(0), v47, v47__h)
										v53 = base.AtomicFence(m)
										F_wolfSSL_Free(m, l0)
										mBase = m.M
										v55 = m.ExcPending
										if v55 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						}
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v24 == int32(0) {
							v46 = base.AtomicFence(m)
							v47, v47__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l0, int32(16), v47, v47__h)
							base.Simd_p_v128_store(m, l0, int32(0), v47, v47__h)
							v53 = base.AtomicFence(m)
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return
							} else {
								return
							}
						} else {
							if v24 != 0 {
								F_sp_clear(m, v24+int32(24))
								mBase = m.M
								F_sp_clear(m, v24+int32(2084))
								mBase = m.M
								F_sp_clear(m, v24+int32(4144))
								mBase = m.M
								F_sp_forcezero(m, v24+int32(6208))
								mBase = m.M
							} else {
							}
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v40 == int32(0) {
								v46 = base.AtomicFence(m)
								v47, v47__h = 0x0, 0x0
								base.Simd_p_v128_store(m, l0, int32(16), v47, v47__h)
								base.Simd_p_v128_store(m, l0, int32(0), v47, v47__h)
								v53 = base.AtomicFence(m)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return
								} else {
									return
								}
							} else {
								F_wolfSSL_Free(m, v40)
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return
								} else {
									v46 = base.AtomicFence(m)
									v47, v47__h = 0x0, 0x0
									base.Simd_p_v128_store(m, l0, int32(16), v47, v47__h)
									base.Simd_p_v128_store(m, l0, int32(0), v47, v47__h)
									v53 = base.AtomicFence(m)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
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
func F_wolfSSL_EC_KEY_set_conv_form(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	if l0 == int32(0) {
	} else {
		if l1 != int32(4) {
		} else {
			v7 = int32(4)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v7)
		}
	}
	return
}
func F_wolfSSL_EC_POINT_copy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	v3 = int32(0)
	if l0 == v3 {
		v195 = v3
		return v195
	} else {
		if l1 == int32(0) {
			v195 = v3
			return v195
		} else {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
			if v10 == int32(0) {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if v13 == int32(0) {
					v195 = v3
					return v195
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v16 != 0 {
						v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
						if v17 == int32(0) {
							v156 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
							return v156
						} else {
							v20 = int32(0)
							v29 = base.B2i32(v17 == v20) | base.B2i32(v13 == v20)
							if v29 != 0 {
								v30 = int32(-98)
							} else {
								v30 = v20
							}
							v32 = base.B2i32(v17 == v13)
							if v17 == v13 {
								v33 = v30
							} else {
								v33 = int32(-98)
							}
							if v17 == v13 {
								v57 = v33
							} else {
								if v29 != 0 {
									v57 = v33
								} else {
									v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
									v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2, 2))))
									if base.Ui32(v36) < base.Ui32(v35) {
										v57 = int32(-98)
									} else {
										if v35 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(0)
										} else {
											v43 = v35 << (uint(int32(2)) % 32)
											if v43 == int32(0) {
											} else {
												v46 = int32(8)
												base.MemoryCopy(m, v13+v46, v17+v46, v43)
											}
										}
										v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))) = uint16(v52)
										v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))) = uint8(v54)
										v57 = int32(0)
									}
								}
							}
							if v57 != 0 {
								v156 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
								return v156
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								if v60 != 0 {
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
									if v61 == int32(0) {
										v156 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
										return v156
									} else {
										v65 = v13 + int32(2060)
										v66 = int32(0)
										v75 = base.B2i32(v61 == v66) | base.B2i32(v65 == v66)
										if v75 != 0 {
											v76 = int32(-98)
										} else {
											v76 = v66
										}
										v78 = base.B2i32(v61 == v65)
										if v61 == v65 {
											v79 = v76
										} else {
											v79 = int32(-98)
										}
										if v61 == v65 {
											v103 = v79
										} else {
											if v75 != 0 {
												v103 = v79
											} else {
												v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))))
												v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))))
												if base.Ui32(v82) < base.Ui32(v81) {
													v103 = int32(-98)
												} else {
													if v81 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = int32(0)
													} else {
														v89 = v81 << (uint(int32(2)) % 32)
														if v89 == int32(0) {
														} else {
															base.MemoryCopy(m, v13+int32(2068), v61+int32(8), v89)
														}
													}
													v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v98)
													v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))) = uint8(v100)
													v103 = int32(0)
												}
											}
										}
										if v103 != 0 {
											v156 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
											return v156
										} else {
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											if v106 == int32(0) {
												v161 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
												v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
												v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
												v168 = int32(-170)
												if v165 == int32(0) {
													v184 = v168
												} else {
													if v166 == int32(0) {
														v184 = v168
													} else {
														v173 = F_sp_copy(m, v165, v166)
														mBase = m.M
														if v173 != 0 {
															v184 = v173
														} else {
															v174 = int32(2060)
															v178 = F_sp_copy(m, v165+v174, v166+v174)
															mBase = m.M
															if v178 != 0 {
																v184 = v178
															} else {
																v179 = int32(4120)
																v183 = F_sp_copy(m, v165+v179, v166+v179)
																mBase = m.M
																v184 = v183
															}
														}
													}
												}
												if v184 != 0 {
													v195 = v3
													return v195
												} else {
													v185 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v185)
													v187 = F_ec_point_external_set(m, l0)
													mBase = m.M
													v190 = m.ExcPending
													if v190 != 0 {
														return int32(0)
													} else {
														v195 = base.B2i32(v187 == int32(1))
														return v195
													}
												}
											} else {
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
												if v109 == int32(0) {
													v156 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
													return v156
												} else {
													v113 = v13 + int32(4120)
													v114 = int32(0)
													v123 = base.B2i32(v109 == v114) | base.B2i32(v113 == v114)
													if v123 != 0 {
														v124 = int32(-98)
													} else {
														v124 = v114
													}
													v126 = base.B2i32(v109 == v113)
													if v109 == v113 {
														v127 = v124
													} else {
														v127 = int32(-98)
													}
													if v109 == v113 {
														v151 = v127
													} else {
														if v123 != 0 {
															v151 = v127
														} else {
															v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
															v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 2, 2))))
															if base.Ui32(v130) < base.Ui32(v129) {
																v151 = int32(-98)
															} else {
																if v129 == int32(0) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4))) = int32(0)
																} else {
																	v137 = v129 << (uint(int32(2)) % 32)
																	if v137 == int32(0) {
																	} else {
																		base.MemoryCopy(m, v13+int32(4128), v109+int32(8), v137)
																	}
																}
																v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 2))) = uint16(v146)
																v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 1))) = uint8(v148)
																v151 = int32(0)
															}
														}
													}
													if v151 == int32(0) {
														v161 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
														v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
														v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
														v168 = int32(-170)
														if v165 == int32(0) {
															v184 = v168
														} else {
															if v166 == int32(0) {
																v184 = v168
															} else {
																v173 = F_sp_copy(m, v165, v166)
																mBase = m.M
																if v173 != 0 {
																	v184 = v173
																} else {
																	v174 = int32(2060)
																	v178 = F_sp_copy(m, v165+v174, v166+v174)
																	mBase = m.M
																	if v178 != 0 {
																		v184 = v178
																	} else {
																		v179 = int32(4120)
																		v183 = F_sp_copy(m, v165+v179, v166+v179)
																		mBase = m.M
																		v184 = v183
																	}
																}
															}
														}
														if v184 != 0 {
															v195 = v3
															return v195
														} else {
															v185 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v185)
															v187 = F_ec_point_external_set(m, l0)
															mBase = m.M
															v190 = m.ExcPending
															if v190 != 0 {
																return int32(0)
															} else {
																v195 = base.B2i32(v187 == int32(1))
																return v195
															}
														}
													} else {
														v156 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
														return v156
													}
												}
											}
										}
									}
								} else {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									if v106 == int32(0) {
										v161 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										v168 = int32(-170)
										if v165 == int32(0) {
											v184 = v168
										} else {
											if v166 == int32(0) {
												v184 = v168
											} else {
												v173 = F_sp_copy(m, v165, v166)
												mBase = m.M
												if v173 != 0 {
													v184 = v173
												} else {
													v174 = int32(2060)
													v178 = F_sp_copy(m, v165+v174, v166+v174)
													mBase = m.M
													if v178 != 0 {
														v184 = v178
													} else {
														v179 = int32(4120)
														v183 = F_sp_copy(m, v165+v179, v166+v179)
														mBase = m.M
														v184 = v183
													}
												}
											}
										}
										if v184 != 0 {
											v195 = v3
											return v195
										} else {
											v185 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v185)
											v187 = F_ec_point_external_set(m, l0)
											mBase = m.M
											v190 = m.ExcPending
											if v190 != 0 {
												return int32(0)
											} else {
												v195 = base.B2i32(v187 == int32(1))
												return v195
											}
										}
									} else {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
										if v109 == int32(0) {
											v156 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
											return v156
										} else {
											v113 = v13 + int32(4120)
											v114 = int32(0)
											v123 = base.B2i32(v109 == v114) | base.B2i32(v113 == v114)
											if v123 != 0 {
												v124 = int32(-98)
											} else {
												v124 = v114
											}
											v126 = base.B2i32(v109 == v113)
											if v109 == v113 {
												v127 = v124
											} else {
												v127 = int32(-98)
											}
											if v109 == v113 {
												v151 = v127
											} else {
												if v123 != 0 {
													v151 = v127
												} else {
													v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
													v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 2, 2))))
													if base.Ui32(v130) < base.Ui32(v129) {
														v151 = int32(-98)
													} else {
														if v129 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4))) = int32(0)
														} else {
															v137 = v129 << (uint(int32(2)) % 32)
															if v137 == int32(0) {
															} else {
																base.MemoryCopy(m, v13+int32(4128), v109+int32(8), v137)
															}
														}
														v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 2))) = uint16(v146)
														v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 1))) = uint8(v148)
														v151 = int32(0)
													}
												}
											}
											if v151 == int32(0) {
												v161 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
												v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
												v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
												v168 = int32(-170)
												if v165 == int32(0) {
													v184 = v168
												} else {
													if v166 == int32(0) {
														v184 = v168
													} else {
														v173 = F_sp_copy(m, v165, v166)
														mBase = m.M
														if v173 != 0 {
															v184 = v173
														} else {
															v174 = int32(2060)
															v178 = F_sp_copy(m, v165+v174, v166+v174)
															mBase = m.M
															if v178 != 0 {
																v184 = v178
															} else {
																v179 = int32(4120)
																v183 = F_sp_copy(m, v165+v179, v166+v179)
																mBase = m.M
																v184 = v183
															}
														}
													}
												}
												if v184 != 0 {
													v195 = v3
													return v195
												} else {
													v185 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v185)
													v187 = F_ec_point_external_set(m, l0)
													mBase = m.M
													v190 = m.ExcPending
													if v190 != 0 {
														return int32(0)
													} else {
														v195 = base.B2i32(v187 == int32(1))
														return v195
													}
												}
											} else {
												v156 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
												return v156
											}
										}
									}
								}
							}
						}
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						if v60 != 0 {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
							if v61 == int32(0) {
								v156 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
								return v156
							} else {
								v65 = v13 + int32(2060)
								v66 = int32(0)
								v75 = base.B2i32(v61 == v66) | base.B2i32(v65 == v66)
								if v75 != 0 {
									v76 = int32(-98)
								} else {
									v76 = v66
								}
								v78 = base.B2i32(v61 == v65)
								if v61 == v65 {
									v79 = v76
								} else {
									v79 = int32(-98)
								}
								if v61 == v65 {
									v103 = v79
								} else {
									if v75 != 0 {
										v103 = v79
									} else {
										v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))))
										v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 2))))
										if base.Ui32(v82) < base.Ui32(v81) {
											v103 = int32(-98)
										} else {
											if v81 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = int32(0)
											} else {
												v89 = v81 << (uint(int32(2)) % 32)
												if v89 == int32(0) {
												} else {
													base.MemoryCopy(m, v13+int32(2068), v61+int32(8), v89)
												}
											}
											v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v98)
											v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))) = uint8(v100)
											v103 = int32(0)
										}
									}
								}
								if v103 != 0 {
									v156 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
									return v156
								} else {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									if v106 == int32(0) {
										v161 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										v168 = int32(-170)
										if v165 == int32(0) {
											v184 = v168
										} else {
											if v166 == int32(0) {
												v184 = v168
											} else {
												v173 = F_sp_copy(m, v165, v166)
												mBase = m.M
												if v173 != 0 {
													v184 = v173
												} else {
													v174 = int32(2060)
													v178 = F_sp_copy(m, v165+v174, v166+v174)
													mBase = m.M
													if v178 != 0 {
														v184 = v178
													} else {
														v179 = int32(4120)
														v183 = F_sp_copy(m, v165+v179, v166+v179)
														mBase = m.M
														v184 = v183
													}
												}
											}
										}
										if v184 != 0 {
											v195 = v3
											return v195
										} else {
											v185 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v185)
											v187 = F_ec_point_external_set(m, l0)
											mBase = m.M
											v190 = m.ExcPending
											if v190 != 0 {
												return int32(0)
											} else {
												v195 = base.B2i32(v187 == int32(1))
												return v195
											}
										}
									} else {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
										if v109 == int32(0) {
											v156 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
											return v156
										} else {
											v113 = v13 + int32(4120)
											v114 = int32(0)
											v123 = base.B2i32(v109 == v114) | base.B2i32(v113 == v114)
											if v123 != 0 {
												v124 = int32(-98)
											} else {
												v124 = v114
											}
											v126 = base.B2i32(v109 == v113)
											if v109 == v113 {
												v127 = v124
											} else {
												v127 = int32(-98)
											}
											if v109 == v113 {
												v151 = v127
											} else {
												if v123 != 0 {
													v151 = v127
												} else {
													v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
													v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 2, 2))))
													if base.Ui32(v130) < base.Ui32(v129) {
														v151 = int32(-98)
													} else {
														if v129 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4))) = int32(0)
														} else {
															v137 = v129 << (uint(int32(2)) % 32)
															if v137 == int32(0) {
															} else {
																base.MemoryCopy(m, v13+int32(4128), v109+int32(8), v137)
															}
														}
														v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 2))) = uint16(v146)
														v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 1))) = uint8(v148)
														v151 = int32(0)
													}
												}
											}
											if v151 == int32(0) {
												v161 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
												v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
												v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
												v168 = int32(-170)
												if v165 == int32(0) {
													v184 = v168
												} else {
													if v166 == int32(0) {
														v184 = v168
													} else {
														v173 = F_sp_copy(m, v165, v166)
														mBase = m.M
														if v173 != 0 {
															v184 = v173
														} else {
															v174 = int32(2060)
															v178 = F_sp_copy(m, v165+v174, v166+v174)
															mBase = m.M
															if v178 != 0 {
																v184 = v178
															} else {
																v179 = int32(4120)
																v183 = F_sp_copy(m, v165+v179, v166+v179)
																mBase = m.M
																v184 = v183
															}
														}
													}
												}
												if v184 != 0 {
													v195 = v3
													return v195
												} else {
													v185 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v185)
													v187 = F_ec_point_external_set(m, l0)
													mBase = m.M
													v190 = m.ExcPending
													if v190 != 0 {
														return int32(0)
													} else {
														v195 = base.B2i32(v187 == int32(1))
														return v195
													}
												}
											} else {
												v156 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
												return v156
											}
										}
									}
								}
							}
						} else {
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							if v106 == int32(0) {
								v161 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
								v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
								v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v168 = int32(-170)
								if v165 == int32(0) {
									v184 = v168
								} else {
									if v166 == int32(0) {
										v184 = v168
									} else {
										v173 = F_sp_copy(m, v165, v166)
										mBase = m.M
										if v173 != 0 {
											v184 = v173
										} else {
											v174 = int32(2060)
											v178 = F_sp_copy(m, v165+v174, v166+v174)
											mBase = m.M
											if v178 != 0 {
												v184 = v178
											} else {
												v179 = int32(4120)
												v183 = F_sp_copy(m, v165+v179, v166+v179)
												mBase = m.M
												v184 = v183
											}
										}
									}
								}
								if v184 != 0 {
									v195 = v3
									return v195
								} else {
									v185 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v185)
									v187 = F_ec_point_external_set(m, l0)
									mBase = m.M
									v190 = m.ExcPending
									if v190 != 0 {
										return int32(0)
									} else {
										v195 = base.B2i32(v187 == int32(1))
										return v195
									}
								}
							} else {
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
								if v109 == int32(0) {
									v156 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
									return v156
								} else {
									v113 = v13 + int32(4120)
									v114 = int32(0)
									v123 = base.B2i32(v109 == v114) | base.B2i32(v113 == v114)
									if v123 != 0 {
										v124 = int32(-98)
									} else {
										v124 = v114
									}
									v126 = base.B2i32(v109 == v113)
									if v109 == v113 {
										v127 = v124
									} else {
										v127 = int32(-98)
									}
									if v109 == v113 {
										v151 = v127
									} else {
										if v123 != 0 {
											v151 = v127
										} else {
											v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
											v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 2, 2))))
											if base.Ui32(v130) < base.Ui32(v129) {
												v151 = int32(-98)
											} else {
												if v129 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4))) = int32(0)
												} else {
													v137 = v129 << (uint(int32(2)) % 32)
													if v137 == int32(0) {
													} else {
														base.MemoryCopy(m, v13+int32(4128), v109+int32(8), v137)
													}
												}
												v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 2))) = uint16(v146)
												v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 1))) = uint8(v148)
												v151 = int32(0)
											}
										}
									}
									if v151 == int32(0) {
										v161 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v161)
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										v168 = int32(-170)
										if v165 == int32(0) {
											v184 = v168
										} else {
											if v166 == int32(0) {
												v184 = v168
											} else {
												v173 = F_sp_copy(m, v165, v166)
												mBase = m.M
												if v173 != 0 {
													v184 = v173
												} else {
													v174 = int32(2060)
													v178 = F_sp_copy(m, v165+v174, v166+v174)
													mBase = m.M
													if v178 != 0 {
														v184 = v178
													} else {
														v179 = int32(4120)
														v183 = F_sp_copy(m, v165+v179, v166+v179)
														mBase = m.M
														v184 = v183
													}
												}
											}
										}
										if v184 != 0 {
											v195 = v3
											return v195
										} else {
											v185 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v185)
											v187 = F_ec_point_external_set(m, l0)
											mBase = m.M
											v190 = m.ExcPending
											if v190 != 0 {
												return int32(0)
											} else {
												v195 = base.B2i32(v187 == int32(1))
												return v195
											}
										}
									} else {
										v156 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v156)
										return v156
									}
								}
							}
						}
					}
				}
			} else {
				v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v168 = int32(-170)
				if v165 == int32(0) {
					v184 = v168
				} else {
					if v166 == int32(0) {
						v184 = v168
					} else {
						v173 = F_sp_copy(m, v165, v166)
						mBase = m.M
						if v173 != 0 {
							v184 = v173
						} else {
							v174 = int32(2060)
							v178 = F_sp_copy(m, v165+v174, v166+v174)
							mBase = m.M
							if v178 != 0 {
								v184 = v178
							} else {
								v179 = int32(4120)
								v183 = F_sp_copy(m, v165+v179, v166+v179)
								mBase = m.M
								v184 = v183
							}
						}
					}
				}
				if v184 != 0 {
					v195 = v3
					return v195
				} else {
					v185 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v185)
					v187 = F_ec_point_external_set(m, l0)
					mBase = m.M
					v190 = m.ExcPending
					if v190 != 0 {
						return int32(0)
					} else {
						v195 = base.B2i32(v187 == int32(1))
						return v195
					}
				}
			}
		}
	}
}
func F_wolfSSL_EC_POINT_new(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	v2 = int32(0)
	if l0 == v2 {
		return v2
	} else {
		v7 = F_wolfSSL_Malloc(m, int32(20))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				return v2
			} else {
				v13 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v13
				v15, v15__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v7, v13, v15, v15__h)
				v18 = F_wc_ecc_new_point(m)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v18
					if v18 != 0 {
						return v7
					} else {
						F_wolfSSL_Free(m, v7)
						mBase = m.M
						v23 = m.ExcPending
						if v23 != 0 {
							return int32(0)
						} else {
							return v2
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_EC_POINT_oct2point(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v6 = int32(0)
	if l0 == v6 {
		v15 = v6
		return v15
	} else {
		if l1 == int32(0) {
			v15 = v6
			return v15
		} else {
			v11 = F_wolfSSL_ECPoint_d2i(m, l2, l3, l0, l1)
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				v15 = v11
				return v15
			}
		}
	}
}
func F_wolfSSL_EC_POINT_point2oct(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	v7 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l4
	if l0 == v7 {
		v262 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v262
L2:
	;
	if l1 == int32(0) {
		v262 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v19 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v22 == int32(0) {
		v262 = v7
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v172 = int32(0)
	if l0 == v172 {
		v215 = v172
		goto L73
	} else {
		goto L74
	}
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v25 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v168 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v168)
	goto L6
L9:
	;
	v165 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v165)
	v262 = v7
	goto L1
L10:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v26 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v69 != 0 {
		goto L31
	} else {
		goto L32
	}
L13:
	;
	v29 = int32(0)
	v38 = base.B2i32(v26 == v29) | base.B2i32(v22 == v29)
	if v38 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v66 != 0 {
		goto L9
	} else {
		goto L30
	}
L15:
	;
	v39 = int32(-98)
	goto L17
L16:
	;
	v39 = v29
	goto L17
L17:
	;
	v41 = base.B2i32(v26 == v22)
	if v26 == v22 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v42 = v39
	goto L20
L19:
	;
	v42 = int32(-98)
	goto L20
L20:
	;
	if v26 == v22 {
		v66 = v42
		goto L21
	} else {
		goto L22
	}
L21:
	;
	goto L14
L22:
	;
	if v38 != 0 {
		v66 = v42
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))))
	if base.Ui32(v45) < base.Ui32(v44) {
		v66 = int32(-98)
		goto L21
	} else {
		goto L24
	}
L24:
	;
	if v44 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v61)
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v63)
	v66 = int32(0)
	goto L21
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = int32(0)
	goto L25
L27:
	;
	goto L28
L28:
	;
	v52 = v44 << (uint(int32(2)) % 32)
	if v52 == int32(0) {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v55 = int32(8)
	base.MemoryCopy(m, v22+v55, v26+v55, v52)
	goto L25
L30:
	;
	goto L12
L31:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	if v70 == int32(0) {
		goto L9
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v115 == int32(0) {
		goto L8
	} else {
		goto L52
	}
L34:
	;
	v74 = v22 + int32(2060)
	v75 = int32(0)
	v84 = base.B2i32(v70 == v75) | base.B2i32(v74 == v75)
	if v84 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	if v112 != 0 {
		goto L9
	} else {
		goto L51
	}
L36:
	;
	v85 = int32(-98)
	goto L38
L37:
	;
	v85 = v75
	goto L38
L38:
	;
	v87 = base.B2i32(v70 == v74)
	if v70 == v74 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v88 = v85
	goto L41
L40:
	;
	v88 = int32(-98)
	goto L41
L41:
	;
	if v70 == v74 {
		v112 = v88
		goto L42
	} else {
		goto L43
	}
L42:
	;
	goto L35
L43:
	;
	if v84 != 0 {
		v112 = v88
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 2))))
	v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 2))))
	if base.Ui32(v91) < base.Ui32(v90) {
		v112 = int32(-98)
		goto L42
	} else {
		goto L45
	}
L45:
	;
	if v90 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))) = uint16(v107)
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 1))) = uint8(v109)
	v112 = int32(0)
	goto L42
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = int32(0)
	goto L46
L48:
	;
	goto L49
L49:
	;
	v98 = v90 << (uint(int32(2)) % 32)
	if v98 == int32(0) {
		goto L46
	} else {
		goto L50
	}
L50:
	;
	base.MemoryCopy(m, v22+int32(2068), v70+int32(8), v98)
	goto L46
L51:
	;
	goto L33
L52:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	if v118 == int32(0) {
		goto L9
	} else {
		goto L53
	}
L53:
	;
	v122 = v22 + int32(4120)
	v123 = int32(0)
	v132 = base.B2i32(v118 == v123) | base.B2i32(v122 == v123)
	if v132 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v160 == int32(0) {
		goto L8
	} else {
		goto L70
	}
L55:
	;
	v133 = int32(-98)
	goto L57
L56:
	;
	v133 = v123
	goto L57
L57:
	;
	v135 = base.B2i32(v118 == v122)
	if v118 == v122 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v136 = v133
	goto L60
L59:
	;
	v136 = int32(-98)
	goto L60
L60:
	;
	if v118 == v122 {
		v160 = v136
		goto L61
	} else {
		goto L62
	}
L61:
	;
	goto L54
L62:
	;
	if v132 != 0 {
		v160 = v136
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v138 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 2))))
	v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 2, 2))))
	if base.Ui32(v139) < base.Ui32(v138) {
		v160 = int32(-98)
		goto L61
	} else {
		goto L64
	}
L64:
	;
	if v138 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 2))) = uint16(v155)
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 1))) = uint8(v157)
	v160 = int32(0)
	goto L61
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4))) = int32(0)
	goto L65
L67:
	;
	goto L68
L68:
	;
	v146 = v138 << (uint(int32(2)) % 32)
	if v146 == int32(0) {
		goto L65
	} else {
		goto L69
	}
L69:
	;
	base.MemoryCopy(m, v22+int32(4128), v118+int32(8), v146)
	goto L65
L70:
	;
	goto L9
L71:
	;
	if v223 != 0 {
		goto L98
	} else {
		goto L99
	}
L72:
	;
	v217 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v217)
	v223 = v217
	goto L71
L73:
	;
	v223 = v215
	goto L71
L74:
	;
	if l1 == int32(0) {
		v215 = v172
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v177 == int32(0) {
		v215 = v172
		goto L73
	} else {
		goto L76
	}
L76:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v180 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v207 = v177
	goto L79
L78:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v181 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v208 = F_wc_ecc_point_is_at_infinity(m, v207)
	mBase = m.M
	v209 = int32(0)
	if v209 < v208 {
		goto L95
	} else {
		goto L96
	}
L80:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 4, 4)))
	if v182 == int32(0) {
		goto L72
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v187 != 0 {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	v185 = F_sp_copy(m, v182, v177)
	mBase = m.M
	if v185 != 0 {
		goto L72
	} else {
		goto L84
	}
L84:
	;
	goto L82
L85:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4)))
	if v188 == int32(0) {
		goto L72
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v195 != 0 {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	v193 = F_sp_copy(m, v188, v177+int32(2060))
	mBase = m.M
	if v193 != 0 {
		goto L72
	} else {
		goto L89
	}
L89:
	;
	goto L87
L90:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4)))
	if v196 == int32(0) {
		goto L72
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v203 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v203)
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v207 = v205
	goto L79
L93:
	;
	v201 = F_sp_copy(m, v196, v177+int32(4120))
	mBase = m.M
	if v201 != 0 {
		goto L72
	} else {
		goto L94
	}
L94:
	;
	goto L92
L95:
	;
	v212 = v208
	goto L97
L96:
	;
	v212 = v209
	goto L97
L97:
	;
	v215 = v212
	goto L73
L98:
	;
	v224 = int32(1)
	if l3 == int32(0) {
		v262 = v224
		goto L1
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	switch l2 - int32(2) {
	case 0, 2:
		goto L107
	default:
		v262 = v7
		goto L1
	}
L101:
	;
	if l4 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v229 = int32(0)
	F_WOLFSSL_ERROR_LINE(m, int32(-132), int32(15927514), int32(1617), int32(8707150), v229)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L105
	} else {
		goto L106
	}
L103:
	;
	goto L104
L104:
	;
	v239 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v239)
	v262 = v224
	goto L1
L105:
	;
	return int32(0)
L106:
	;
	v262 = v229
	goto L1
L107:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if l2 == int32(2) {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v254 = int32(0)
	if l3 != 0 {
		goto L112
	} else {
		goto L113
	}
L109:
	;
	v252 = int32(-174)
	goto L111
L110:
	;
	v251 = F_wc_ecc_export_point_der(m, v243, v244, l3, v12+int32(12))
	mBase = m.M
	v252 = v251
	goto L111
L111:
	;
	goto L108
L112:
	;
	v257 = v254
	goto L114
L113:
	;
	v257 = int32(-202)
	goto L114
L114:
	;
	if v252 == v257 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v259 = v253
	goto L117
L116:
	;
	v259 = v254
	goto L117
L117:
	;
	v262 = v259
	goto L1
}
