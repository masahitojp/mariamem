package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_BuildTlsHandshakeHash(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v184 int64
	_ = v184
	var v186 int32
	_ = v186
	var v198 int32
	_ = v198
	var v210 int64
	_ = v210
	var v212 int32
	_ = v212
	var v224 int32
	_ = v224
	var v236 int32
	_ = v236
	var v248 int32
	_ = v248
	var v261, v261__h uint64
	_, _ = v261, v261__h
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300, v300__h uint64
	_, _ = v300, v300__h
	var v303 int32
	_ = v303
	var v304, v304__h uint64
	_, _ = v304, v304__h
	var v307 int32
	_ = v307
	var v308, v308__h uint64
	_, _ = v308, v308__h
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	v7 = int32(-173)
	if l0 == int32(0) {
		v325 = v7
	} else {
		if l1 == int32(0) {
			v325 = v7
		} else {
			if l2 == int32(0) {
				v325 = v7
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if base.Ui32(v14) < base.Ui32(int32(48)) {
					v325 = v7
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
					v19 = v17 + int32(460)
					v24 = m.G0
					v26 = v24 - int32(96)
					m.G0 = v26
					v28 = int32(-173)
					if v19 == int32(0) {
						v93 = v28
					} else {
						if l1 == int32(0) {
							v93 = v28
						} else {
							base.MemoryCopy(m, v26, v19, int32(96))
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
							if base.Ui32(int32(63)) < base.Ui32(v36) {
								v93 = int32(-132)
							} else {
								v40 = v26 + int32(12)
								v42 = int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v36)), 0, 1))) = uint8(v42)
								v45 = v36 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v45
								if base.Ui32(int32(56)) <= base.Ui32(v36) {
									if v36 == int32(63) {
									} else {
										v52 = v36 ^ int32(63)
										if v52 == int32(0) {
										} else {
											base.MemoryFill(m, v45+v40, int32(0), v52)
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(64)
									F_Transform_1(m, v26, v40)
									mBase = m.M
									v62 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v62
									v65 = v62
								} else {
									v65 = v45
								}
								v69 = int32(56) - v65
								if v69 != 0 {
									base.MemoryFill(m, v65+v40, int32(0), v69)
								} else {
								}
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
								v74 = int32(3)
								v75 = v73 << (uint(v74) % 32)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 4))) = v75
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v75
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
								v83 = v78<<(uint(v74)%32) | int32(base.Ui32(v73)>>(uint(int32(29))%32))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v83
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 4))) = v83
								F_Transform_1(m, v26, v40)
								mBase = m.M
								base.Simd_p_fx24(m, v26, l1)
								v93 = int32(0)
							}
						}
					}
					m.G0 = v26 + int32(96)
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
					v100 = v98 + int32(360)
					v102 = l1 + int32(16)
					v105 = m.G0
					v107 = v105 - int32(112)
					m.G0 = v107
					v109 = int32(-173)
					if v100 == int32(0) {
						v117 = v109
					} else {
						if v102 == int32(0) {
							v117 = v109
						} else {
							base.MemoryCopy(m, v107, v100, int32(100))
							v116 = F_wc_ShaFinal(m, v107, v102)
							mBase = m.M
							v117 = v116
						}
					}
					m.G0 = v107 + int32(112)
					v121 = v93 | v117
					v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
					if v122 == int32(3) {
						v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
						if base.Ui32(int32(2)) < base.Ui32(v126) {
							v130 = int32(1)
						} else {
							v130 = int32(0)
						}
					} else {
						v130 = int32(0)
					}
					if v130 == int32(0) {
						v318 = v121
						v319 = int32(36)
					} else {
						v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
						if base.Ui32(int32(5)) <= base.Ui32(v134) {
							if v134 != int32(8) {
								v274 = v121
								v275 = v134
								v276 = int32(36)
							} else {
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
								v142 = v140 + int32(556)
								v145 = m.G0
								v147 = v145 - int32(112)
								m.G0 = v147
								v149 = int32(-173)
								if v142 == int32(0) {
									v267 = v149
								} else {
									if l1 == int32(0) {
										v267 = v149
									} else {
										v154 = base.AtomicFence(m)
										base.MemoryCopy(m, v147, v142, int32(112))
										v157 = F_Sha256Final(m, v147)
										mBase = m.M
										if v157 == int32(0) {
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
											v161 = int32(16)
											v164 = int32(-16711936)
											v166 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(base.Ui32((v160^base.I32_rotr(v160, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v160, v166)
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4))) = int32(base.Ui32((v172^base.I32_rotr(v172, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v172, v166)
											v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v184
											v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4))) = int32(base.Ui32((v186^base.I32_rotr(v186, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v186, v166)
											v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 12, 4))) = int32(base.Ui32((v198^base.I32_rotr(v198, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v198, v166)
											v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v210
											v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 16, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 16, 4))) = int32(base.Ui32((v212^base.I32_rotr(v212, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v212, v166)
											v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 20, 4))) = int32(base.Ui32((v224^base.I32_rotr(v224, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v224, v166)
											v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 24, 4))) = int32(base.Ui32((v236^base.I32_rotr(v236, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v236, v166)
											v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 28, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 28, 4))) = int32(base.Ui32((v248^base.I32_rotr(v248, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v248, v166)
											v261, v261__h = base.Simd_p_fx119(m, v147, v161, l1)
										} else {
										}
										v265 = base.AtomicFence(m)
										v267 = v157
									}
								}
								m.G0 = v147 + int32(112)
								v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
								v274 = v267 | v121
								v275 = v272
								v276 = int32(32)
							}
						} else {
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
							v142 = v140 + int32(556)
							v145 = m.G0
							v147 = v145 - int32(112)
							m.G0 = v147
							v149 = int32(-173)
							if v142 == int32(0) {
								v267 = v149
							} else {
								if l1 == int32(0) {
									v267 = v149
								} else {
									v154 = base.AtomicFence(m)
									base.MemoryCopy(m, v147, v142, int32(112))
									v157 = F_Sha256Final(m, v147)
									mBase = m.M
									if v157 == int32(0) {
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
										v161 = int32(16)
										v164 = int32(-16711936)
										v166 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(base.Ui32((v160^base.I32_rotr(v160, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v160, v166)
										v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4))) = int32(base.Ui32((v172^base.I32_rotr(v172, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v172, v166)
										v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v184
										v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4))) = int32(base.Ui32((v186^base.I32_rotr(v186, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v186, v166)
										v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 12, 4))) = int32(base.Ui32((v198^base.I32_rotr(v198, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v198, v166)
										v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v210
										v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 16, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 16, 4))) = int32(base.Ui32((v212^base.I32_rotr(v212, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v212, v166)
										v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 20, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 20, 4))) = int32(base.Ui32((v224^base.I32_rotr(v224, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v224, v166)
										v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 24, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 24, 4))) = int32(base.Ui32((v236^base.I32_rotr(v236, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v236, v166)
										v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 28, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 28, 4))) = int32(base.Ui32((v248^base.I32_rotr(v248, v161))&v164)>>(uint(v166)%32)) ^ base.I32_rotr(v248, v166)
										v261, v261__h = base.Simd_p_fx119(m, v147, v161, l1)
									} else {
									}
									v265 = base.AtomicFence(m)
									v267 = v157
								}
							}
							m.G0 = v147 + int32(112)
							v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
							v274 = v267 | v121
							v275 = v272
							v276 = int32(32)
						}
						if v275 != int32(5) {
							v318 = v274
							v319 = v276
						} else {
							v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
							v281 = v279 + int32(672)
							v284 = m.G0
							v286 = v284 - int32(224)
							m.G0 = v286
							v288 = int32(-173)
							if v281 == int32(0) {
								v312 = v288
							} else {
								if l1 == int32(0) {
									v312 = v288
								} else {
									v293 = base.AtomicFence(m)
									base.MemoryCopy(m, v286, v281, int32(224))
									v296 = F_Sha512Final(m, v286)
									mBase = m.M
									if v296 == int32(0) {
										v299 = int32(32)
										v303 = int32(16)
										v307 = int32(0)
										base.Simd_p_fx38(m, v286, l1)
									} else {
									}
									v311 = base.AtomicFence(m)
									v312 = v296
								}
							}
							m.G0 = v286 + int32(224)
							v318 = v312 | v274
							v319 = int32(48)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v319
					if v318 != 0 {
						v324 = int32(-320)
					} else {
						v324 = int32(0)
					}
					v325 = v324
				}
			}
		}
	}
	return v325
}
