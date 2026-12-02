package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_DecodeBasicCaConstraint(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	v6 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(112)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v6
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 11, 1))) = uint8(v6)
	v16 = v9 + int32(16)
	base.MemoryFill(m, v16, v6, int32(84))
	v20 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 1))) = uint8(v20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4))) = v9 + int32(11)
	v33 = F_GetASN_Items(m, int32(15938644), v16, int32(3), int32(1), l0, v9+int32(12), l1)
	mBase = m.M
	if v33 != 0 {
		v56 = v33
	} else {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
		if v34 == int32(0) {
			v56 = v33
		} else {
			v37 = int32(-140)
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
			v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 11, 1))))
			if v40 != 0 {
				v41 = int32(0)
			} else {
				v41 = v39
			}
			if v41 != 0 {
				v56 = v37
			} else {
				v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
				if base.Ui32(int32(127)) < base.Ui32(v42) {
					v56 = v37
				} else {
					v45 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(base.B2i32(v40&int32(255) != v45))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(base.B2i32(v51 != v45))
					v56 = v45
				}
			}
		}
	}
	m.G0 = v9 + int32(112)
	return v56
}
func F_DecodeECC_DSA_Sig(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(112)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v5
	v14 = v9 + int32(16)
	base.MemoryFill(m, v14, v5, int32(84))
	v18 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 1))) = uint8(v18)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4))) = l2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 1))) = uint8(v18)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = l3
	v31 = F_GetASN_Items(m, int32(15940024), v14, int32(3), v5, l0, v9+int32(12), l1)
	mBase = m.M
	if v31 == v5 {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
		if v34 == l1 {
			v77 = v5
		} else {
			if l2 != 0 {
				v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
				if v37 == int32(0) {
				} else {
					v41 = v37 << (uint(int32(2)) % 32)
					if v41 == int32(0) {
					} else {
						base.MemoryFill(m, l2+int32(8), int32(0), v41)
					}
				}
				v49 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v49)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v49
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v49)
			} else {
			}
			if l3 != 0 {
				v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
				if v57 == int32(0) {
				} else {
					v61 = v57 << (uint(int32(2)) % 32)
					if v61 == int32(0) {
					} else {
						base.MemoryFill(m, l3+int32(8), int32(0), v61)
					}
				}
				v69 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v69)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v69
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))) = uint8(v69)
			} else {
			}
			v77 = int32(-171)
		}
	} else {
		if l2 != 0 {
			v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
			if v37 == int32(0) {
			} else {
				v41 = v37 << (uint(int32(2)) % 32)
				if v41 == int32(0) {
				} else {
					base.MemoryFill(m, l2+int32(8), int32(0), v41)
				}
			}
			v49 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v49)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v49
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v49)
		} else {
		}
		if l3 != 0 {
			v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
			if v57 == int32(0) {
			} else {
				v61 = v57 << (uint(int32(2)) % 32)
				if v61 == int32(0) {
				} else {
					base.MemoryFill(m, l3+int32(8), int32(0), v61)
				}
			}
			v69 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v69)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v69
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))) = uint8(v69)
		} else {
		}
		v77 = int32(-171)
	}
	m.G0 = v9 + int32(112)
	return v77
}
func F_DeriveMasterSecret(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124, v124__h uint64
	_, _ = v124, v124__h
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	v5, v5__h = 0x0, 0x0
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = int32(-173)
	if l0 == int32(0) {
		v134 = v10
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		if v13 == int32(0) {
			v134 = v10
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
			v21 = m.G0
			v23 = v21 - int32(288)
			m.G0 = v23
			switch v17 - int32(4) {
			case 0:
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
				v30 = F_wc_InitSha256_ex(m, v23, v28, v29)
				mBase = m.M
				if v30 != 0 {
					v79 = v30
				} else {
					v31 = int32(0)
					v33 = F_wc_Sha256Update(m, v23, v31, v31)
					mBase = m.M
					if v33 == v31 {
						v38 = F_wc_Sha256Final(m, v23, v23+int32(224))
						mBase = m.M
						v39 = v38
					} else {
						v39 = v33
					}
					F_wc_Sha224Free(m, v23)
					mBase = m.M
					v58 = v39
					v59 = int32(6)
					v60 = int32(32)
					if v58 != 0 {
						v79 = v58
					} else {
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
						if v61 != int32(4) {
							v79 = int32(-326)
						} else {
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
							v77 = F_wc_Tls13_HKDF_Expand_Label_ex(m, v8, v60, v16, v60, int32(15928792), int32(6), int32(15928799), int32(7), v23+int32(224), v60, v59, v73, v76)
							mBase = m.M
							v79 = v77
						}
					}
				}
			case 1:
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
				v45 = F_wc_InitSha384_ex(m, v23, v43, v44)
				mBase = m.M
				if v45 != 0 {
					v79 = v45
				} else {
					v46 = int32(0)
					v48 = F_wc_Sha512Update(m, v23, v46, v46)
					mBase = m.M
					if v48 == v46 {
						v53 = F_wc_Sha384Final(m, v23, v23+int32(224))
						mBase = m.M
						v54 = v53
					} else {
						v54 = v48
					}
					F_wc_Sha512Free(m, v23)
					mBase = m.M
					v58 = v54
					v59 = int32(7)
					v60 = int32(48)
					if v58 != 0 {
						v79 = v58
					} else {
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
						if v61 != int32(4) {
							v79 = int32(-326)
						} else {
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
							v77 = F_wc_Tls13_HKDF_Expand_Label_ex(m, v8, v60, v16, v60, int32(15928792), int32(6), int32(15928799), int32(7), v23+int32(224), v60, v59, v73, v76)
							mBase = m.M
							v79 = v77
						}
					}
				}
			default:
				v79 = int32(-232)
			}
			m.G0 = v23 + int32(288)
			if v79 == int32(0) {
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v88 = v86 + int32(165)
				v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
				v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
				if v94 == int32(5) {
					v97 = int32(7)
				} else {
					v97 = int32(0)
				}
				if v94 == int32(4) {
					v100 = int32(6)
				} else {
					v100 = v97
				}
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
				switch v100 - int32(6) {
				case 0:
					v114 = int32(32)
					if v114 != 0 {
						base.MemoryFill(m, v88, int32(0), v114)
					} else {
					}
					v118 = F_wc_HKDF_Extract_ex(m, v100, v8, v89, v88, v114, v88, v103, v106)
					mBase = m.M
					v120 = v118
				case 1:
					v114 = int32(48)
					if v114 != 0 {
						base.MemoryFill(m, v88, int32(0), v114)
					} else {
					}
					v118 = F_wc_HKDF_Extract_ex(m, v100, v8, v89, v88, v114, v88, v103, v106)
					mBase = m.M
					v120 = v118
				default:
					v120 = int32(-173)
				}
				v121 = v120
			} else {
				v121 = v79
			}
			v123 = base.AtomicFence(m)
			v124, v124__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v8, int32(48), v124, v124__h)
			base.Simd_p_v128_store(m, v8, int32(32), v5, v5__h)
			base.Simd_p_v128_store(m, v8, int32(16), v5, v5__h)
			base.Simd_p_v128_store(m, v8, int32(0), v5, v5__h)
			v133 = base.AtomicFence(m)
			v134 = v121
		}
	}
	m.G0 = v8 - int32(-64)
	return v134
}
func F___do_des(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v154 int32
	_ = v154
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v196 int32
	_ = v196
	var __phi196 int32
	_ = __phi196
	var v202 int32
	_ = v202
	var __phi202 int32
	_ = __phi202
	var v203 int32
	_ = v203
	var __phi203 int32
	_ = __phi203
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	if l0|l1 == int32(0) {
		v26 = int32(0)
		v154 = v26
		v171 = v26
	} else {
		v28 = int32(2)
		v30 = int32(60)
		v31 = l0 << (uint(v28) % 32) & v30
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16520528, 4)))
		v36 = int32(base.Ui32(l1)>>(uint(v28)%32)) & v30
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16520976, 4)))
		v41 = int32(base.Ui32(l0)>>(uint(v28)%32)) & v30
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16520464, 4)))
		v43 = int32(6)
		v46 = int32(base.Ui32(l1)>>(uint(v43)%32)) & v30
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16520912, 4)))
		v51 = int32(base.Ui32(l0)>>(uint(v43)%32)) & v30
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16520400, 4)))
		v53 = int32(10)
		v56 = int32(base.Ui32(l1)>>(uint(v53)%32)) & v30
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16520848, 4)))
		v61 = int32(base.Ui32(l0)>>(uint(v53)%32)) & v30
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16520336, 4)))
		v63 = int32(14)
		v66 = int32(base.Ui32(l1)>>(uint(v63)%32)) & v30
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16520784, 4)))
		v71 = int32(base.Ui32(l0)>>(uint(v63)%32)) & v30
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16520272, 4)))
		v73 = int32(18)
		v76 = int32(base.Ui32(l1)>>(uint(v73)%32)) & v30
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16520720, 4)))
		v81 = int32(base.Ui32(l0)>>(uint(v73)%32)) & v30
		v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 16520208, 4)))
		v83 = int32(22)
		v86 = int32(base.Ui32(l1)>>(uint(v83)%32)) & v30
		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16520656, 4)))
		v91 = int32(base.Ui32(l0)>>(uint(v83)%32)) & v30
		v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16520144, 4)))
		v93 = int32(26)
		v96 = int32(base.Ui32(l0)>>(uint(v93)%32)) & v30
		v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16520080, 4)))
		v101 = int32(base.Ui32(l1)>>(uint(v93)%32)) & v30
		v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16520592, 4)))
		v120 = l1 << (uint(v28) % 32) & v30
		v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16521040, 4)))
		v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16520016, 4)))
		v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16519504, 4)))
		v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16519952, 4)))
		v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16519440, 4)))
		v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16519888, 4)))
		v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16519376, 4)))
		v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16519824, 4)))
		v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16519312, 4)))
		v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16519760, 4)))
		v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16519248, 4)))
		v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16519696, 4)))
		v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 16519184, 4)))
		v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16519632, 4)))
		v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16519120, 4)))
		v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16519056, 4)))
		v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16519568, 4)))
		v154 = v32 | (v37 | (v42 | (v47 | (v52 | (v57 | (v62 | (v67 | (v72 | (v77 | (v82 | (v87 | (v92 | (v97 | v102))))))))))))) | v121
		v171 = v123 | (v124 | (v125 | (v126 | (v127 | (v128 | (v129 | (v130 | (v131 | (v132 | (v133 | (v134 | (v135 | (v136 | (v137 | v138))))))))))))))
	}
	if l4 != 0 {
		v172 = v154
		v173 = v171
		v176 = l4
		for {
			__phi196 = v172
			__phi202 = int32(0)
			__phi203 = v173
			v196 = __phi196
			v202 = __phi202
			v203 = __phi203
			for {
				v219 = int32(63)
				v223 = int32(4032)
				v227 = int32(16515072)
				v231 = int32(258048)
				v235 = int32(base.Ui32(v196)>>(uint(int32(15))%32))&v219 | (int32(base.Ui32(v196)>>(uint(int32(13))%32))&v223 | (base.I32_rotl(v196, int32(23))&v227 | int32(base.Ui32(v196)>>(uint(int32(11))%32))&v231))
				v236 = l6 + v202
				v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
				v260 = v196<<(uint(int32(1))%32)&int32(62) | (v196<<(uint(int32(3))%32)&v223 | (v196<<(uint(int32(7))%32)&v227 | (v196<<(uint(int32(5))%32)&v231 | int32(base.Ui32(v196)>>(uint(int32(31))%32)))))
				v262 = (v235 ^ v260) & l5
				v263 = v235 ^ v237 ^ v262
				v264 = int32(10)
				v266 = int32(252)
				v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v263)>>(uint(v264)%32))&v266)), 16521360, 4)))
				v269 = int32(16)
				v271 = int32(65532)
				v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v263)>>(uint(v269)%32))&v271)), 16521104, 4)))
				v275 = int32(4)
				v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v263)>>(uint(v275)%32))&v266)), 16521616, 4)))
				v283 = int32(2)
				v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263&v219<<(uint(v283)%32))), 16521872, 4)))
				v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236-int32(-64))), 0, 4)))
				v291 = v260 ^ v289 ^ v262
				v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v291)>>(uint(v269)%32))&v271)), 16522128, 4)))
				v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v291)>>(uint(v264)%32))&v266)), 16522384, 4)))
				v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v291)>>(uint(v275)%32))&v266)), 16522640, 4)))
				v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291&v219<<(uint(v283)%32))), 16522896, 4)))
				v316 = v268 | v273 | v279 | v285 | v296 | v302 | v308 | v314 ^ v203
				v318 = v202 + v275
				if v318 != int32(64) {
					__phi196 = v316
					__phi202 = v318
					__phi203 = v196
					v196 = __phi196
					v202 = __phi202
					v203 = __phi203
					continue
				} else {
					break
				}
				break
			}
			v322 = v176 - int32(1)
			if v322 != 0 {
				v172 = v196
				v173 = v316
				v176 = v322
				continue
			} else {
				break
			}
			break
		}
		v323 = v196
		v324 = v316
	} else {
		v323 = v154
		v324 = v171
	}
	v345 = int32(15)
	v347 = int32(2)
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323&v345<<(uint(v347)%32))), 16523600, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324&v345<<(uint(v347)%32))), 16523344, 4)))
	v355 = int32(6)
	v357 = int32(60)
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v323)>>(uint(v355)%32))&v357)), 16523536, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v324)>>(uint(v355)%32))&v357)), 16523280, 4)))
	v365 = int32(14)
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v323)>>(uint(v365)%32))&v357)), 16523472, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v324)>>(uint(v365)%32))&v357)), 16523216, 4)))
	v375 = int32(22)
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v324)>>(uint(v375)%32))&v357)), 16523152, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v323)>>(uint(v375)%32))&v357)), 16523408, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v349 | (v354 | (v359 | (v364 | (v369 | (v374 | (v379 | v384))))))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v323)>>(uint(v347)%32))&v357)), 16523600, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v324)>>(uint(v347)%32))&v357)), 16523344, 4)))
	v403 = int32(10)
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v323)>>(uint(v403)%32))&v357)), 16523536, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v324)>>(uint(v403)%32))&v357)), 16523280, 4)))
	v413 = int32(18)
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v323)>>(uint(v413)%32))&v357)), 16523472, 4)))
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v324)>>(uint(v413)%32))&v357)), 16523216, 4)))
	v423 = int32(26)
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v324)>>(uint(v423)%32))&v357)), 16523152, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v323)>>(uint(v423)%32))&v357)), 16523408, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v397 | (v402 | (v407 | (v412 | (v417 | (v422 | (v427 | v432))))))
	return
}
func F_d2b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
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
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v11 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v12
		v29 = v11
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 8))) = int64(0)
		v32 = int32(20)
		v33 = v29 + v32
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v33
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v37 = v35 & int32(2147483647)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v37
		v40 = v35 & int32(1048575)
		v44 = int32(base.Ui32(v37) >> (uint(v32) % 32))
		if v44 != 0 {
			v45 = v40 | int32(1048576)
		} else {
			v45 = v40
		}
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v46 != 0 {
			if v46&int32(7) != 0 {
				if v46&int32(1) != 0 {
					v174 = v46
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v174
					v178 = int32(0)
					v179 = v45
				} else {
					v51 = int32(2)
					if v46&v51 != 0 {
						v55 = int32(1)
					} else {
						v55 = v51
					}
					v102 = v55
					v103 = int32(base.Ui32(v46) >> (uint(v55) % 32))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v45<<(uint(int32(32)-v102)%32) | v103
					v178 = v102
					v179 = int32(base.Ui32(v45) >> (uint(v102) % 32))
				}
			} else {
				v60 = v46 & int32(65528)
				if v60 != 0 {
					v61 = int32(0)
				} else {
					v61 = int32(16)
				}
				if v60 != 0 {
					v66 = v46
				} else {
					v66 = int32(base.Ui32(v46) >> (uint(int32(16)) % 32))
				}
				v68 = v66 & int32(255)
				if v68 != 0 {
					v69 = v61
				} else {
					v69 = v61 | int32(8)
				}
				if v68 != 0 {
					v74 = v66
				} else {
					v74 = int32(base.Ui32(v66) >> (uint(int32(8)) % 32))
				}
				v76 = v74 & int32(15)
				if v76 != 0 {
					v77 = v69
				} else {
					v77 = v69 | int32(4)
				}
				if v76 != 0 {
					v82 = v74
				} else {
					v82 = int32(base.Ui32(v74) >> (uint(int32(4)) % 32))
				}
				v84 = v82 & int32(3)
				if v84 != 0 {
					v85 = v77
				} else {
					v85 = v77 | int32(2)
				}
				if v84 != 0 {
					v88 = v82
				} else {
					v88 = int32(base.Ui32(v82) >> (uint(int32(2)) % 32))
				}
				if v88&int32(1) == int32(0) {
					if v88 != 0 {
						v96 = v85 + int32(1)
					} else {
						v96 = int32(32)
					}
					if v88 != 0 {
						v99 = int32(base.Ui32(v88) >> (uint(int32(1)) % 32))
					} else {
						v99 = v46
					}
					v102 = v96
					v103 = v99
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v45<<(uint(int32(32)-v102)%32) | v103
					v178 = v102
					v179 = int32(base.Ui32(v45) >> (uint(v102) % 32))
				} else {
					if v85 == int32(0) {
						v174 = v88
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v174
						v178 = int32(0)
						v179 = v45
					} else {
						v102 = v85
						v103 = v88
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v45<<(uint(int32(32)-v102)%32) | v103
						v178 = v102
						v179 = int32(base.Ui32(v45) >> (uint(v102) % 32))
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = v179
			if v179 != 0 {
				v185 = int32(2)
			} else {
				v185 = int32(1)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v185
			v187 = v178
			v189 = v185
		} else {
			if v45&int32(7) != 0 {
				if v45&int32(1) != 0 {
					v163 = int32(0)
					v164 = v45
				} else {
					v116 = int32(2)
					if v45&v116 != 0 {
						v120 = int32(1)
					} else {
						v120 = v116
					}
					v163 = v120
					v164 = int32(base.Ui32(v45) >> (uint(v120) % 32))
				}
			} else {
				v125 = v45 & int32(65528)
				if v125 != 0 {
					v126 = int32(0)
				} else {
					v126 = int32(16)
				}
				if v125 != 0 {
					v131 = v45
				} else {
					v131 = int32(base.Ui32(v45) >> (uint(int32(16)) % 32))
				}
				v133 = v131 & int32(255)
				if v133 != 0 {
					v134 = v126
				} else {
					v134 = v126 | int32(8)
				}
				if v133 != 0 {
					v139 = v131
				} else {
					v139 = int32(base.Ui32(v131) >> (uint(int32(8)) % 32))
				}
				v141 = v139 & int32(15)
				if v141 != 0 {
					v142 = v134
				} else {
					v142 = v134 | int32(4)
				}
				if v141 != 0 {
					v147 = v139
				} else {
					v147 = int32(base.Ui32(v139) >> (uint(int32(4)) % 32))
				}
				v149 = v147 & int32(3)
				if v149 != 0 {
					v150 = v142
				} else {
					v150 = v142 | int32(2)
				}
				if v149 != 0 {
					v153 = v147
				} else {
					v153 = int32(base.Ui32(v147) >> (uint(int32(2)) % 32))
				}
				if v153&int32(1) != 0 {
					v163 = v150
					v164 = v153
				} else {
					if v153 != 0 {
						v159 = v150 + int32(1)
					} else {
						v159 = int32(32)
					}
					if v153 != 0 {
						v162 = int32(base.Ui32(v153) >> (uint(int32(1)) % 32))
					} else {
						v162 = v45
					}
					v163 = v159
					v164 = v162
				}
			}
			v167 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v167
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4))) = v164
			v187 = v163 + int32(32)
			v189 = v167
		}
		if v44 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v187 + v44 - int32(1075)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(53) - v187
			return v29
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v187 - int32(1074)
			v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v189<<(uint(int32(2))%32)-int32(4))), 0, 4)))
			v214 = base.B2i32(base.Ui32(v212) < base.Ui32(int32(65536)))
			if base.Ui32(v212) < base.Ui32(int32(65536)) {
				v215 = int32(16)
			} else {
				v215 = int32(0)
			}
			if base.Ui32(v212) < base.Ui32(int32(65536)) {
				v220 = v212 << (uint(int32(16)) % 32)
			} else {
				v220 = v212
			}
			v222 = base.B2i32(base.Ui32(v220) < base.Ui32(int32(16777216)))
			if base.Ui32(v220) < base.Ui32(int32(16777216)) {
				v223 = v215 | int32(8)
			} else {
				v223 = v215
			}
			if base.Ui32(v220) < base.Ui32(int32(16777216)) {
				v228 = v220 << (uint(int32(8)) % 32)
			} else {
				v228 = v220
			}
			v230 = base.B2i32(base.Ui32(v228) < base.Ui32(int32(268435456)))
			if base.Ui32(v228) < base.Ui32(int32(268435456)) {
				v231 = v223 | int32(4)
			} else {
				v231 = v223
			}
			if base.Ui32(v228) < base.Ui32(int32(268435456)) {
				v236 = v228 << (uint(int32(4)) % 32)
			} else {
				v236 = v228
			}
			v238 = base.B2i32(base.Ui32(v236) < base.Ui32(int32(1073741824)))
			if base.Ui32(v236) < base.Ui32(int32(1073741824)) {
				v239 = v231 | int32(2)
			} else {
				v239 = v231
			}
			if base.Ui32(v236) < base.Ui32(int32(1073741824)) {
				v245 = v236 << (uint(int32(2)) % 32)
			} else {
				v245 = v236
			}
			if base.Ui32(v245) < base.Ui32(int32(1073741824)) {
				v248 = int32(32)
			} else {
				v248 = v239 + int32(1)
			}
			if v245 < int32(0) {
				v251 = v239
			} else {
				v251 = v248
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v189<<(uint(int32(5))%32) - v251
			return v29
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
		v16 = v14 + int32(28)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if base.Ui32(v16) <= base.Ui32(v17) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v16
			v25 = v14
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 8))) = int64(8589934593)
			v29 = v25
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 8))) = int64(0)
			v32 = int32(20)
			v33 = v29 + v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v37 = v35 & int32(2147483647)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v37
			v40 = v35 & int32(1048575)
			v44 = int32(base.Ui32(v37) >> (uint(v32) % 32))
			if v44 != 0 {
				v45 = v40 | int32(1048576)
			} else {
				v45 = v40
			}
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v46 != 0 {
				if v46&int32(7) != 0 {
					if v46&int32(1) != 0 {
						v174 = v46
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v174
						v178 = int32(0)
						v179 = v45
					} else {
						v51 = int32(2)
						if v46&v51 != 0 {
							v55 = int32(1)
						} else {
							v55 = v51
						}
						v102 = v55
						v103 = int32(base.Ui32(v46) >> (uint(v55) % 32))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v45<<(uint(int32(32)-v102)%32) | v103
						v178 = v102
						v179 = int32(base.Ui32(v45) >> (uint(v102) % 32))
					}
				} else {
					v60 = v46 & int32(65528)
					if v60 != 0 {
						v61 = int32(0)
					} else {
						v61 = int32(16)
					}
					if v60 != 0 {
						v66 = v46
					} else {
						v66 = int32(base.Ui32(v46) >> (uint(int32(16)) % 32))
					}
					v68 = v66 & int32(255)
					if v68 != 0 {
						v69 = v61
					} else {
						v69 = v61 | int32(8)
					}
					if v68 != 0 {
						v74 = v66
					} else {
						v74 = int32(base.Ui32(v66) >> (uint(int32(8)) % 32))
					}
					v76 = v74 & int32(15)
					if v76 != 0 {
						v77 = v69
					} else {
						v77 = v69 | int32(4)
					}
					if v76 != 0 {
						v82 = v74
					} else {
						v82 = int32(base.Ui32(v74) >> (uint(int32(4)) % 32))
					}
					v84 = v82 & int32(3)
					if v84 != 0 {
						v85 = v77
					} else {
						v85 = v77 | int32(2)
					}
					if v84 != 0 {
						v88 = v82
					} else {
						v88 = int32(base.Ui32(v82) >> (uint(int32(2)) % 32))
					}
					if v88&int32(1) == int32(0) {
						if v88 != 0 {
							v96 = v85 + int32(1)
						} else {
							v96 = int32(32)
						}
						if v88 != 0 {
							v99 = int32(base.Ui32(v88) >> (uint(int32(1)) % 32))
						} else {
							v99 = v46
						}
						v102 = v96
						v103 = v99
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v45<<(uint(int32(32)-v102)%32) | v103
						v178 = v102
						v179 = int32(base.Ui32(v45) >> (uint(v102) % 32))
					} else {
						if v85 == int32(0) {
							v174 = v88
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v174
							v178 = int32(0)
							v179 = v45
						} else {
							v102 = v85
							v103 = v88
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v45<<(uint(int32(32)-v102)%32) | v103
							v178 = v102
							v179 = int32(base.Ui32(v45) >> (uint(v102) % 32))
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = v179
				if v179 != 0 {
					v185 = int32(2)
				} else {
					v185 = int32(1)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v185
				v187 = v178
				v189 = v185
			} else {
				if v45&int32(7) != 0 {
					if v45&int32(1) != 0 {
						v163 = int32(0)
						v164 = v45
					} else {
						v116 = int32(2)
						if v45&v116 != 0 {
							v120 = int32(1)
						} else {
							v120 = v116
						}
						v163 = v120
						v164 = int32(base.Ui32(v45) >> (uint(v120) % 32))
					}
				} else {
					v125 = v45 & int32(65528)
					if v125 != 0 {
						v126 = int32(0)
					} else {
						v126 = int32(16)
					}
					if v125 != 0 {
						v131 = v45
					} else {
						v131 = int32(base.Ui32(v45) >> (uint(int32(16)) % 32))
					}
					v133 = v131 & int32(255)
					if v133 != 0 {
						v134 = v126
					} else {
						v134 = v126 | int32(8)
					}
					if v133 != 0 {
						v139 = v131
					} else {
						v139 = int32(base.Ui32(v131) >> (uint(int32(8)) % 32))
					}
					v141 = v139 & int32(15)
					if v141 != 0 {
						v142 = v134
					} else {
						v142 = v134 | int32(4)
					}
					if v141 != 0 {
						v147 = v139
					} else {
						v147 = int32(base.Ui32(v139) >> (uint(int32(4)) % 32))
					}
					v149 = v147 & int32(3)
					if v149 != 0 {
						v150 = v142
					} else {
						v150 = v142 | int32(2)
					}
					if v149 != 0 {
						v153 = v147
					} else {
						v153 = int32(base.Ui32(v147) >> (uint(int32(2)) % 32))
					}
					if v153&int32(1) != 0 {
						v163 = v150
						v164 = v153
					} else {
						if v153 != 0 {
							v159 = v150 + int32(1)
						} else {
							v159 = int32(32)
						}
						if v153 != 0 {
							v162 = int32(base.Ui32(v153) >> (uint(int32(1)) % 32))
						} else {
							v162 = v45
						}
						v163 = v159
						v164 = v162
					}
				}
				v167 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v167
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4))) = v164
				v187 = v163 + int32(32)
				v189 = v167
			}
			if v44 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v187 + v44 - int32(1075)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(53) - v187
				return v29
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v187 - int32(1074)
				v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v189<<(uint(int32(2))%32)-int32(4))), 0, 4)))
				v214 = base.B2i32(base.Ui32(v212) < base.Ui32(int32(65536)))
				if base.Ui32(v212) < base.Ui32(int32(65536)) {
					v215 = int32(16)
				} else {
					v215 = int32(0)
				}
				if base.Ui32(v212) < base.Ui32(int32(65536)) {
					v220 = v212 << (uint(int32(16)) % 32)
				} else {
					v220 = v212
				}
				v222 = base.B2i32(base.Ui32(v220) < base.Ui32(int32(16777216)))
				if base.Ui32(v220) < base.Ui32(int32(16777216)) {
					v223 = v215 | int32(8)
				} else {
					v223 = v215
				}
				if base.Ui32(v220) < base.Ui32(int32(16777216)) {
					v228 = v220 << (uint(int32(8)) % 32)
				} else {
					v228 = v220
				}
				v230 = base.B2i32(base.Ui32(v228) < base.Ui32(int32(268435456)))
				if base.Ui32(v228) < base.Ui32(int32(268435456)) {
					v231 = v223 | int32(4)
				} else {
					v231 = v223
				}
				if base.Ui32(v228) < base.Ui32(int32(268435456)) {
					v236 = v228 << (uint(int32(4)) % 32)
				} else {
					v236 = v228
				}
				v238 = base.B2i32(base.Ui32(v236) < base.Ui32(int32(1073741824)))
				if base.Ui32(v236) < base.Ui32(int32(1073741824)) {
					v239 = v231 | int32(2)
				} else {
					v239 = v231
				}
				if base.Ui32(v236) < base.Ui32(int32(1073741824)) {
					v245 = v236 << (uint(int32(2)) % 32)
				} else {
					v245 = v236
				}
				if base.Ui32(v245) < base.Ui32(int32(1073741824)) {
					v248 = int32(32)
				} else {
					v248 = v239 + int32(1)
				}
				if v245 < int32(0) {
					v251 = v239
				} else {
					v251 = v248
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v189<<(uint(int32(5))%32) - v251
				return v29
			}
		} else {
			v21 = F___wrap_malloc(m, int32(28))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v25 = v21
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 8))) = int64(8589934593)
				v29 = v25
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 8))) = int64(0)
				v32 = int32(20)
				v33 = v29 + v32
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v33
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v37 = v35 & int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v37
				v40 = v35 & int32(1048575)
				v44 = int32(base.Ui32(v37) >> (uint(v32) % 32))
				if v44 != 0 {
					v45 = v40 | int32(1048576)
				} else {
					v45 = v40
				}
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v46 != 0 {
					if v46&int32(7) != 0 {
						if v46&int32(1) != 0 {
							v174 = v46
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v174
							v178 = int32(0)
							v179 = v45
						} else {
							v51 = int32(2)
							if v46&v51 != 0 {
								v55 = int32(1)
							} else {
								v55 = v51
							}
							v102 = v55
							v103 = int32(base.Ui32(v46) >> (uint(v55) % 32))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v45<<(uint(int32(32)-v102)%32) | v103
							v178 = v102
							v179 = int32(base.Ui32(v45) >> (uint(v102) % 32))
						}
					} else {
						v60 = v46 & int32(65528)
						if v60 != 0 {
							v61 = int32(0)
						} else {
							v61 = int32(16)
						}
						if v60 != 0 {
							v66 = v46
						} else {
							v66 = int32(base.Ui32(v46) >> (uint(int32(16)) % 32))
						}
						v68 = v66 & int32(255)
						if v68 != 0 {
							v69 = v61
						} else {
							v69 = v61 | int32(8)
						}
						if v68 != 0 {
							v74 = v66
						} else {
							v74 = int32(base.Ui32(v66) >> (uint(int32(8)) % 32))
						}
						v76 = v74 & int32(15)
						if v76 != 0 {
							v77 = v69
						} else {
							v77 = v69 | int32(4)
						}
						if v76 != 0 {
							v82 = v74
						} else {
							v82 = int32(base.Ui32(v74) >> (uint(int32(4)) % 32))
						}
						v84 = v82 & int32(3)
						if v84 != 0 {
							v85 = v77
						} else {
							v85 = v77 | int32(2)
						}
						if v84 != 0 {
							v88 = v82
						} else {
							v88 = int32(base.Ui32(v82) >> (uint(int32(2)) % 32))
						}
						if v88&int32(1) == int32(0) {
							if v88 != 0 {
								v96 = v85 + int32(1)
							} else {
								v96 = int32(32)
							}
							if v88 != 0 {
								v99 = int32(base.Ui32(v88) >> (uint(int32(1)) % 32))
							} else {
								v99 = v46
							}
							v102 = v96
							v103 = v99
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v45<<(uint(int32(32)-v102)%32) | v103
							v178 = v102
							v179 = int32(base.Ui32(v45) >> (uint(v102) % 32))
						} else {
							if v85 == int32(0) {
								v174 = v88
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v174
								v178 = int32(0)
								v179 = v45
							} else {
								v102 = v85
								v103 = v88
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v45<<(uint(int32(32)-v102)%32) | v103
								v178 = v102
								v179 = int32(base.Ui32(v45) >> (uint(v102) % 32))
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = v179
					if v179 != 0 {
						v185 = int32(2)
					} else {
						v185 = int32(1)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v185
					v187 = v178
					v189 = v185
				} else {
					if v45&int32(7) != 0 {
						if v45&int32(1) != 0 {
							v163 = int32(0)
							v164 = v45
						} else {
							v116 = int32(2)
							if v45&v116 != 0 {
								v120 = int32(1)
							} else {
								v120 = v116
							}
							v163 = v120
							v164 = int32(base.Ui32(v45) >> (uint(v120) % 32))
						}
					} else {
						v125 = v45 & int32(65528)
						if v125 != 0 {
							v126 = int32(0)
						} else {
							v126 = int32(16)
						}
						if v125 != 0 {
							v131 = v45
						} else {
							v131 = int32(base.Ui32(v45) >> (uint(int32(16)) % 32))
						}
						v133 = v131 & int32(255)
						if v133 != 0 {
							v134 = v126
						} else {
							v134 = v126 | int32(8)
						}
						if v133 != 0 {
							v139 = v131
						} else {
							v139 = int32(base.Ui32(v131) >> (uint(int32(8)) % 32))
						}
						v141 = v139 & int32(15)
						if v141 != 0 {
							v142 = v134
						} else {
							v142 = v134 | int32(4)
						}
						if v141 != 0 {
							v147 = v139
						} else {
							v147 = int32(base.Ui32(v139) >> (uint(int32(4)) % 32))
						}
						v149 = v147 & int32(3)
						if v149 != 0 {
							v150 = v142
						} else {
							v150 = v142 | int32(2)
						}
						if v149 != 0 {
							v153 = v147
						} else {
							v153 = int32(base.Ui32(v147) >> (uint(int32(2)) % 32))
						}
						if v153&int32(1) != 0 {
							v163 = v150
							v164 = v153
						} else {
							if v153 != 0 {
								v159 = v150 + int32(1)
							} else {
								v159 = int32(32)
							}
							if v153 != 0 {
								v162 = int32(base.Ui32(v153) >> (uint(int32(1)) % 32))
							} else {
								v162 = v45
							}
							v163 = v159
							v164 = v162
						}
					}
					v167 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v167
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4))) = v164
					v187 = v163 + int32(32)
					v189 = v167
				}
				if v44 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v187 + v44 - int32(1075)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(53) - v187
					return v29
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v187 - int32(1074)
					v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v189<<(uint(int32(2))%32)-int32(4))), 0, 4)))
					v214 = base.B2i32(base.Ui32(v212) < base.Ui32(int32(65536)))
					if base.Ui32(v212) < base.Ui32(int32(65536)) {
						v215 = int32(16)
					} else {
						v215 = int32(0)
					}
					if base.Ui32(v212) < base.Ui32(int32(65536)) {
						v220 = v212 << (uint(int32(16)) % 32)
					} else {
						v220 = v212
					}
					v222 = base.B2i32(base.Ui32(v220) < base.Ui32(int32(16777216)))
					if base.Ui32(v220) < base.Ui32(int32(16777216)) {
						v223 = v215 | int32(8)
					} else {
						v223 = v215
					}
					if base.Ui32(v220) < base.Ui32(int32(16777216)) {
						v228 = v220 << (uint(int32(8)) % 32)
					} else {
						v228 = v220
					}
					v230 = base.B2i32(base.Ui32(v228) < base.Ui32(int32(268435456)))
					if base.Ui32(v228) < base.Ui32(int32(268435456)) {
						v231 = v223 | int32(4)
					} else {
						v231 = v223
					}
					if base.Ui32(v228) < base.Ui32(int32(268435456)) {
						v236 = v228 << (uint(int32(4)) % 32)
					} else {
						v236 = v228
					}
					v238 = base.B2i32(base.Ui32(v236) < base.Ui32(int32(1073741824)))
					if base.Ui32(v236) < base.Ui32(int32(1073741824)) {
						v239 = v231 | int32(2)
					} else {
						v239 = v231
					}
					if base.Ui32(v236) < base.Ui32(int32(1073741824)) {
						v245 = v236 << (uint(int32(2)) % 32)
					} else {
						v245 = v236
					}
					if base.Ui32(v245) < base.Ui32(int32(1073741824)) {
						v248 = int32(32)
					} else {
						v248 = v239 + int32(1)
					}
					if v245 < int32(0) {
						v251 = v239
					} else {
						v251 = v248
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v189<<(uint(int32(5))%32) - v251
					return v29
				}
			}
		}
	}
}
func F_d2i_evp_pkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	v6 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v6
	if l2 == v6 {
		v168 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v168
L2:
	;
	if l3 < int32(0) {
		v168 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l4 == int32(0) {
		v55 = v6
		goto L4
	} else {
		goto L5
	}
L4:
	;
	if l1 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v29 = F_ToTraditionalInline_ex2(m, v23, v13+int32(12), l3, v13+int32(8), int32(0))
	mBase = m.M
	goto L6
L6:
	;
	if int32(0) <= v29 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if l0 == int32(16) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	if v29 != int32(-140) {
		v168 = v6
		goto L1
	} else {
		goto L17
	}
L10:
	;
	switch v32 - int32(2025223203) {
	case 0, 5:
		v55 = v33
		goto L4
	default:
		v168 = v6
		goto L1
	}
L11:
	;
	goto L12
L12:
	;
	if base.B2i32(l0 == int32(18))&base.B2i32(v32 != int32(826901527)) != 0 {
		v168 = v6
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if base.B2i32(l0 == int32(17))&base.B2i32(v32 != int32(826901010)) != 0 {
		v168 = v6
		goto L1
	} else {
		goto L14
	}
L14:
	;
	if l0 != int32(28) {
		v55 = v33
		goto L4
	} else {
		goto L15
	}
L15:
	;
	if v32 == int32(2058777635) {
		v55 = v33
		goto L4
	} else {
		goto L16
	}
L16:
	;
	v168 = v6
	goto L1
L17:
	;
	v55 = v6
	goto L4
L18:
	;
	v69 = F_wolfSSL_Malloc(m, int32(92))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L21
	} else {
		goto L23
	}
L19:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v58 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	F_wolfSSL_EVP_PKEY_free(m, v58)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	return int32(0)
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	goto L18
L23:
	;
	if v69 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v168 = int32(0)
	goto L1
L25:
	;
	goto L26
L26:
	;
	v74 = int32(0)
	base.MemoryFill(m, v69+int32(8), v74, int32(84))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 8))) = int64(68719476736)
	v86 = F_wc_InitRng_ex(m, v69+int32(36), v74, int32(-2))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L21
	} else {
		goto L27
	}
L27:
	;
	if v86 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	F_wolfSSL_Free(m, v69)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L21
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(16))), 0, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 88, 2))) = uint16(v55)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = l0
	v97 = F_wolfSSL_Malloc(m, l3)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L21
	} else {
		goto L32
	}
L31:
	;
	v168 = v74
	goto L1
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 4))) = v97
	if v97 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	F_wolfSSL_EVP_PKEY_free(m, v69)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L21
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if l3 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v168 = v74
	goto L1
L37:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	base.MemoryCopy(m, v97, v104, l3)
	goto L39
L38:
	;
	goto L39
L39:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 4)))
	switch l0 - int32(16) {
	case 0:
		goto L44
	default:
		goto L42
	case 2:
		goto L43
	}
L40:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4)))
	if v159 <= l3 {
		goto L68
	} else {
		goto L69
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 24, 4))) = v116
	goto L40
L42:
	;
	F_wolfSSL_EVP_PKEY_free(m, v69)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L21
	} else {
		goto L67
	}
L43:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 90, 1))))
	v133 = v131 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 90, 1))) = uint8(v133)
	v137 = F_wolfSSL_EC_KEY_new_ex(m, int32(0), int32(-2))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L21
	} else {
		goto L56
	}
L44:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 90, 1))))
	v111 = v109 | int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 90, 1))) = uint8(v111)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4)))
	v116 = F_wolfSSL_RSA_new_ex(m, int32(0), int32(-2))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L21
	} else {
		goto L45
	}
L45:
	;
	if v116 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if l4 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 24, 4))) = int32(0)
	F_wolfSSL_EVP_PKEY_free(m, v69)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L21
	} else {
		goto L55
	}
L49:
	;
	v120 = int32(1)
	goto L51
L50:
	;
	v120 = int32(2)
	goto L51
L51:
	;
	v121 = F_wolfSSL_RSA_LoadDer_ex(m, v116, v106, v113, v120)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L21
	} else {
		goto L52
	}
L52:
	;
	if v121 == int32(1) {
		goto L41
	} else {
		goto L53
	}
L53:
	;
	F_wolfSSL_RSA_free(m, v116)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L21
	} else {
		goto L54
	}
L54:
	;
	goto L48
L55:
	;
	v168 = v74
	goto L1
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 4))) = v137
	if v137 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	F_wolfSSL_EVP_PKEY_free(m, v69)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L21
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4)))
	if l4 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v168 = v74
	goto L1
L61:
	;
	v147 = int32(1)
	goto L63
L62:
	;
	v147 = int32(2)
	goto L63
L63:
	;
	v148 = F_wolfSSL_EC_KEY_LoadDer_ex(m, v137, v106, v144, v147)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L21
	} else {
		goto L64
	}
L64:
	;
	if v148 == int32(1) {
		goto L40
	} else {
		goto L65
	}
L65:
	;
	F_wolfSSL_EVP_PKEY_free(m, v69)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L21
	} else {
		goto L66
	}
L66:
	;
	v168 = v74
	goto L1
L67:
	;
	v168 = v74
	goto L1
L68:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v161 + v159
	goto L70
L69:
	;
	goto L70
L70:
	;
	if l1 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69
	goto L73
L72:
	;
	goto L73
L73:
	;
	v168 = v69
	goto L1
}
func F_decimal2bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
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
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454, v454__h uint64
	_, _ = v454, v454__h
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v485 int32
	_ = v485
	var v486, v486__h uint64
	_, _ = v486, v486__h
	var v487, v487__h uint64
	_, _ = v487, v487__h
	var v490 int32
	_ = v490
	var v495, v495__h uint64
	_, _ = v495, v495__h
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v527, v527__h uint64
	_, _ = v527, v527__h
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v607 int32
	_ = v607
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v663 int32
	_ = v663
	var v687 int32
	_ = v687
	var v692 int32
	_ = v692
	var v700 int32
	_ = v700
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v755 int32
	_ = v755
	var v770 int32
	_ = v770
	var v799 int32
	_ = v799
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v815 int32
	_ = v815
	var v828 int32
	_ = v828
	var v832, v832__h uint64
	_, _ = v832, v832__h
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v863 int32
	_ = v863
	var v866 int32
	_ = v866
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v887 int32
	_ = v887
	var v903 int32
	_ = v903
	var v906 int32
	_ = v906
	var v933 int32
	_ = v933
	var v936 int32
	_ = v936
	var v939 int32
	_ = v939
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	v31 = m.G0
	v33 = v31 - int32(16)
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v36 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v37 = int32(-1)
	goto L3
L2:
	;
	v37 = int32(0)
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v37
	v39 = int32(9)
	v40 = base.I32_div_u_s(l3, v39)
	v41 = int32(-9)
	v43 = v40*v41 + l3
	v44 = int32(2)
	v46 = int32(16035104)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43<<(uint(v44)%32)+v46)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v51 = base.I32_div_s(v49, v39)
	v54 = v51*v41 + v49
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54<<(uint(v44)%32)+v46)), 0, 4)))
	v61 = v51 << (uint(v44) % 32)
	v62 = v59 + v61
	v63 = l2 - l3
	v65 = base.I32_div_s(v63, v39)
	v68 = v65*v41 + v63
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68<<(uint(v44)%32)+v46)), 0, 4)))
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v78 = base.I32_rem_s(v74-int32(1), v39)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
	if v74 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v283 = v254 & int32(65535)
	if int32(0)-v283 == v62 {
		goto L29
	} else {
		goto L30
	}
L5:
	;
	v253 = v81
	v254 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	if v85 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v176 = base.I32_rem_u_s((v144-int32(1))&int32(65535), int32(9))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176<<(uint(int32(2))%32))), 16035024, 4)))
	if v145 < v179 {
		goto L23
	} else {
		goto L24
	}
L9:
	;
	v144 = v74
	v145 = v85
	v146 = v81
	goto L8
L10:
	;
	goto L11
L11:
	;
	v87 = v81 + int32(4)
	v90 = v74 + (v78 ^ int32(-1))
	v92 = v90 & int32(65535)
	if v92 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v253 = v87
	v254 = int32(0)
	goto L4
L13:
	;
	goto L14
L14:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	if v96 != 0 {
		v144 = v90
		v145 = v96
		v146 = v87
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v99 = v92
	v101 = v81 + int32(8)
	goto L17
L16:
	;
	v144 = v130
	v145 = v133
	v146 = v135 - int32(4)
	goto L8
L17:
	;
	v130 = v99 - int32(9)
	v132 = v130 & int32(65535)
	if v132 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v253 = v101
	v254 = int32(0)
	goto L4
L19:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v135 = v101 + int32(4)
	if v133 == int32(0) {
		v99 = v132
		v101 = v135
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	goto L18
L22:
	;
	goto L16
L23:
	;
	v181 = v176
	v184 = v144
	goto L26
L24:
	;
	v224 = v144
	goto L25
L25:
	;
	v253 = v146
	v254 = v224
	goto L4
L26:
	;
	v211 = int32(1)
	v212 = v184 - v211
	v214 = v181 - v211
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
	if v145 < v219 {
		v181 = v214
		v184 = v212
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v224 = v212
	goto L25
L28:
	;
	goto L27
L29:
	;
	v286 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v286
	v292 = v33 + int32(12)
	v293 = int32(1)
	v294 = v286
	goto L31
L30:
	;
	v292 = v253
	v293 = v63
	v294 = v37
	goto L31
L31:
	;
	v295 = int32(2)
	v296 = v40 << (uint(v295) % 32)
	v297 = v296 + v48
	v299 = v65 << (uint(v295) % 32)
	v300 = v299 + v73
	v303 = base.I32_div_u_s(v283, int32(9))
	v306 = v303*int32(-9) + v283
	if v293 < v283 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v62 <= v297 {
		goto L46
	} else {
		goto L47
	}
L33:
	;
	v313 = int32(0)
	if v313 < v306 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	v324 = int32(0)
	v325 = int32(2)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306<<(uint(v325)%32)+int32(16035104))), 0, 4)))
	v332 = v329 + v303<<(uint(v325)%32)
	if v300 <= v332 {
		v338 = v292
		v339 = v306
		v340 = v303
		v341 = v324
		v342 = l1
		goto L32
	} else {
		goto L42
	}
L36:
	;
	v316 = int32(4)
	goto L38
L37:
	;
	v316 = v313
	goto L38
L38:
	;
	v319 = int32(0)
	if v319 < v68 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v322 = int32(-4)
	goto L41
L40:
	;
	v322 = v319
	goto L41
L41:
	;
	v338 = v292 + (v303-v65)<<(uint(int32(2))%32) + v316 + v322
	v339 = v68
	v340 = v65
	v341 = v295
	v342 = l1
	goto L32
L42:
	;
	v334 = v300 - v332
	if v334 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	base.MemoryFill(m, l1, v294, v334)
	goto L45
L44:
	;
	goto L45
L45:
	;
	v338 = v292
	v339 = v306
	v340 = v303
	v341 = v324
	v342 = v334 + l1
	goto L32
L46:
	;
	if v54 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	v355 = v43
	v356 = v40
	v357 = v297
	v358 = int32(1)
	goto L48
L48:
	;
	if v339 != 0 {
		goto L54
	} else {
		goto L55
	}
L49:
	;
	v355 = v352
	v356 = v353
	v357 = v354
	v358 = v341
	goto L48
L50:
	;
	v352 = v54
	v353 = v51
	v354 = v297
	goto L49
L51:
	;
	if v297 <= v62 {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	if v51 == v40 {
		v352 = v43
		v353 = v40
		v354 = v62
		goto L49
	} else {
		goto L53
	}
L53:
	;
	v352 = int32(0)
	v353 = v51 + int32(1)
	v354 = v297
	goto L49
L54:
	;
	v360 = int32(8)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4)))
	v363 = v339 << (uint(int32(2)) % 32)
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+int32(16035024))), 0, 4)))
	v367 = base.I32_rem_s(v361, v366)
	v368 = v294 ^ v367
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+int32(16035104))), 0, 4)))
	switch v371 - int32(1) {
	case 0:
		v391 = v368
		goto L58
	case 1:
		v384 = v360
		v385 = v368
		goto L59
	case 2:
		v379 = v360
		v380 = int32(16)
		v381 = v368
		goto L60
	case 3:
		goto L61
	default:
		goto L57
	}
L55:
	;
	v405 = v338
	v407 = v342
	goto L56
L56:
	;
	v412 = v340 + v356
	if v412 <= int32(0) {
		goto L63
	} else {
		goto L64
	}
L57:
	;
	v405 = v338 + int32(4)
	v407 = v342 + v371
	goto L56
L58:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 1))) = uint8(v391)
	goto L57
L59:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 1, 1))) = uint8(v385)
	v391 = int32(base.Ui32(v368) >> (uint(v384) % 32))
	goto L58
L60:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 2, 1))) = uint8(v381)
	v384 = v380
	v385 = int32(base.Ui32(v368) >> (uint(v379) % 32))
	goto L59
L61:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 3, 1))) = uint8(v368)
	v379 = int32(16)
	v380 = int32(24)
	v381 = int32(base.Ui32(v368) >> (uint(int32(8)) % 32))
	goto L60
L62:
	;
	if v355 != 0 {
		goto L81
	} else {
		goto L82
	}
L63:
	;
	v618 = v405
	v621 = v407
	goto L62
L64:
	;
	goto L65
L65:
	;
	v419 = v405 + v412<<(uint(int32(2))%32)
	v421 = v405 + int32(4)
	if base.Ui32(v421) < base.Ui32(v419) {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	v569 = v539
	v572 = v542
	goto L78
L67:
	;
	v539 = v405
	v542 = v407
	goto L66
L68:
	;
	v423 = v419
	goto L70
L69:
	;
	v423 = v421
	goto L70
L70:
	;
	v424 = v405 ^ int32(-1) + v423
	if base.Ui32(v424) < base.Ui32(int32(60)) {
		goto L67
	} else {
		goto L71
	}
L71:
	;
	v433 = v424&int32(-4) + int32(4)
	v434 = v407 + v433
	if base.B2i32(base.Ui32(v407) < base.Ui32(v33+int32(16)))&base.B2i32(base.Ui32(v33+int32(12)) < base.Ui32(v434)) != 0 {
		goto L67
	} else {
		goto L72
	}
L72:
	;
	if base.B2i32(base.Ui32(v405) < base.Ui32(v434))&base.B2i32(base.Ui32(v407) < base.Ui32(v433+v405)) != 0 {
		goto L67
	} else {
		goto L73
	}
L73:
	;
	v443 = int32(2)
	v446 = int32(base.Ui32(v424)>>(uint(v443)%32)) + int32(1)
	v448 = v446 & int32(2147483644)
	v450 = v448 << (uint(v443) % 32)
	v451 = v405 + v450
	v452 = v450 + v407
	v454, v454__h = base.Simd_p_v128_load32_splat(m, v33, int32(12))
	v457 = v405
	v459 = v407
	v462 = v448
	goto L74
L74:
	;
	v485 = int32(0)
	v490 = int32(16)
	v487, v487__h, v495, v495__h = base.Simd_p_fx110(m, v457, v454, v454__h)
	v498 = int32(2)
	v502 = int32(3)
	v504 = int32(1)
	__sv8, __sv8__h = base.Simd_p_fx111(m, v487, v487__h)
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, v498, base.Simd_p_i32x4_extract_lane(v495, v495__h, v485))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, v502, base.Simd_p_i32x4_extract_lane(v487, v487__h, v485))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(6), base.Simd_p_i32x4_extract_lane(v495, v495__h, v504))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(7), base.Simd_p_i32x4_extract_lane(v487, v487__h, v504))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(10), base.Simd_p_i32x4_extract_lane(v495, v495__h, v498))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(11), base.Simd_p_i32x4_extract_lane(v487, v487__h, v498))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(14), base.Simd_p_i32x4_extract_lane(v495, v495__h, v502))
	v527, v527__h = base.Simd_p_i8x16_replace_lane(__sv1, __sv1__h, int32(15), base.Simd_p_i32x4_extract_lane(v487, v487__h, v502))
	base.Simd_p_v128_store(m, v459, v485, v527, v527__h)
	v535 = v462 - int32(4)
	if v535 != 0 {
		v457 = v457 + v490
		v459 = v459 + v490
		v462 = v535
		goto L74
	} else {
		goto L76
	}
L75:
	;
	if v448 == v446 {
		v618 = v451
		v621 = v452
		goto L62
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	v539 = v451
	v542 = v452
	goto L66
L78:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 4)))
	v601 = v599 ^ v600
	v607 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4))) = int32(base.Ui32((v601^base.I32_rotr(v601, int32(16)))&int32(-16711936))>>(uint(v607)%32)) ^ base.I32_rotr(v601, v607)
	v613 = int32(4)
	v614 = v572 + v613
	v616 = v569 + v613
	if base.Ui32(v616) < base.Ui32(v419) {
		v569 = v616
		v572 = v614
		goto L78
	} else {
		goto L80
	}
L79:
	;
	v618 = v616
	v621 = v614
	goto L62
L80:
	;
	goto L79
L81:
	;
	v651 = v355<<(uint(int32(2))%32) + int32(16035104)
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 4)))
	if v356 < v40 {
		goto L85
	} else {
		goto L86
	}
L82:
	;
	v770 = v621
	goto L83
L83:
	;
	if v357 <= v62 {
		goto L98
	} else {
		goto L99
	}
L84:
	;
	v725 = int32(8)
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4)))
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(0)-v700)<<(uint(int32(2))%32)+int32(16035060))), 0, 4)))
	v735 = base.I32_div_s(v727, v734)
	v736 = v726 ^ v735
	switch v652 - int32(1) {
	case 0:
		v755 = v736
		goto L94
	case 1:
		v749 = v725
		v750 = v736
		goto L95
	case 2:
		v744 = v725
		v745 = v736
		v746 = int32(16)
		goto L96
	case 3:
		goto L97
	default:
		goto L93
	}
L85:
	;
	v655 = int32(9)
	goto L87
L86:
	;
	v655 = v43
	goto L87
L87:
	;
	if v655 <= v355 {
		v700 = v355
		goto L84
	} else {
		goto L88
	}
L88:
	;
	v659 = v651
	v663 = v355
	goto L89
L89:
	;
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 4)))
	if v687 != v652 {
		v700 = v663
		goto L84
	} else {
		goto L91
	}
L90:
	;
	v700 = v655
	goto L84
L91:
	;
	v692 = v663 + int32(1)
	if v655 != v692 {
		v659 = v659 + int32(4)
		v663 = v692
		goto L89
	} else {
		goto L92
	}
L92:
	;
	goto L90
L93:
	;
	v770 = v621 + v652
	goto L83
L94:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 1))) = uint8(v755)
	goto L93
L95:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 1, 1))) = uint8(v750)
	v755 = int32(base.Ui32(v736) >> (uint(v749) % 32))
	goto L94
L96:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 2, 1))) = uint8(v745)
	v749 = v746
	v750 = int32(base.Ui32(v736) >> (uint(v744) % 32))
	goto L95
L97:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 3, 1))) = uint8(v736)
	v744 = int32(16)
	v745 = int32(base.Ui32(v736) >> (uint(int32(8)) % 32))
	v746 = int32(24)
	goto L96
L98:
	;
	v971 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v973 = v971 ^ int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v973)
	return v358
L99:
	;
	v799 = l1 + v297 + v300
	if base.Ui32(v799) <= base.Ui32(v770) {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v805 = int32(-1)
	v807 = v48 + v73 + l1 + v299 + v296 + (v770 ^ v805)
	v811 = v357 + (v59 ^ v805) - v61
	if base.Ui32(v807) < base.Ui32(v811) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v903 = v871
	v906 = v887 - int32(1)
	goto L115
L102:
	;
	v813 = v807
	goto L104
L103:
	;
	v813 = v811
	goto L104
L104:
	;
	v815 = v813 + int32(1)
	if base.Ui32(v815) < base.Ui32(int32(20)) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v871 = v770
	v887 = v357
	goto L101
L106:
	;
	goto L107
L107:
	;
	if base.Ui32(v33+int32(16)) <= base.Ui32(v770) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v828 = v815 & int32(-4)
	v832, v832__h = base.Simd_p_v128_load8_splat(m, v33, int32(12))
	v836 = v770
	v837 = v828
	goto L111
L109:
	;
	if base.Ui32(v813+v770+int32(1)) <= base.Ui32(v33+int32(12)) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v871 = v770
	v887 = v357
	goto L101
L111:
	;
	v863 = int32(0)
	base.Simd_p_v128_store32_lane(m, v836, v863, v863, v832, v832__h)
	v866 = int32(4)
	v869 = v837 - v866
	if v869 != 0 {
		v836 = v836 + v866
		v837 = v869
		goto L111
	} else {
		goto L113
	}
L112:
	;
	if v815 == v828 {
		goto L98
	} else {
		goto L114
	}
L113:
	;
	goto L112
L114:
	;
	v871 = v770 + v828
	v887 = v357 - v828
	goto L101
L115:
	;
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 0, 1))) = uint8(v933)
	if v906 <= v62 {
		goto L98
	} else {
		goto L117
	}
L116:
	;
	goto L98
L117:
	;
	v936 = int32(1)
	v939 = v903 + v936
	if base.Ui32(v939) < base.Ui32(v799) {
		v903 = v939
		v906 = v906 - v936
		goto L115
	} else {
		goto L118
	}
L118:
	;
	goto L116
}
func F_deflateReset(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v478 int32
	_ = v478
	var v484 int32
	_ = v484
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v619 int32
	_ = v619
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v657 int64
	_ = v657
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v682 int32
	_ = v682
	v5 = int32(-2)
	if l0 == int32(0) {
		v627 = v5
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v8 == int32(0) {
			v627 = v5
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			if v11 == int32(0) {
				v627 = v5
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				if v14 == int32(0) {
					v627 = v5
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
					if v17 != l0 {
						v627 = v5
					} else {
						v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
						switch v19 - int32(57) {
						case 0, 12, 16, 34, 46, 56:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(2)
							v28 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v28
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v28
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v34
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
							if v36 < v28 {
								v40 = int32(0) - v36
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v40
								v42 = v40
							} else {
								v42 = v36
							}
							if v42 == int32(2) {
								v47 = int32(57)
							} else {
								v47 = int32(42)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v47
							if v42 == int32(2) {
								v51 = int32(0)
								v54 = F_crc32_z(m, v51, v51, v51)
								mBase = m.M
								v478 = v54
							} else {
								v478 = int32(1)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v478
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = int32(-2)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5820, 8))) = int64(0)
							v484 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5816, 2))) = uint16(v484)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2872, 4))) = int32(16061928)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2860, 4))) = int32(16061908)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2848, 4))) = int32(16061888)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2864, 4))) = v14 + int32(2684)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2852, 4))) = v14 + int32(2440)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2840, 4))) = v14 + int32(148)
							v504 = v484
							for {
								v506 = v14 + v504
								v509 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+int32(152))), 0, 2))) = uint16(v509)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+int32(148))), 0, 2))) = uint16(v509)
								v516 = v504 + int32(8)
								if v516 != int32(1144) {
									v504 = v516
									continue
								} else {
									break
								}
								break
							}
							v519 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2756, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2752, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2748, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2744, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2740, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2736, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2732, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2728, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2724, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2720, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2716, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2712, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2708, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2704, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2700, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2696, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2692, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2688, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2684, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2556, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2552, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2548, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2544, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2540, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2536, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2532, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2528, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2524, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2520, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2516, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2512, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2508, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2504, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2500, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2496, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2492, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2488, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2484, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2480, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2476, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2472, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2468, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2464, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2460, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2456, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2452, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2448, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2444, 2))) = uint16(v519)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2440, 2))) = uint16(v519)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5804, 8))) = int64(0)
							v619 = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1172, 2))) = uint16(v619)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5800, 4))) = v519
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5792, 4))) = v519
							v627 = int32(0)
						case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
							v627 = v5
						default:
							if v19 == int32(666) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(2)
								v28 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v28
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v28
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v34
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
								if v36 < v28 {
									v40 = int32(0) - v36
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v40
									v42 = v40
								} else {
									v42 = v36
								}
								if v42 == int32(2) {
									v47 = int32(57)
								} else {
									v47 = int32(42)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v47
								if v42 == int32(2) {
									v51 = int32(0)
									v54 = F_crc32_z(m, v51, v51, v51)
									mBase = m.M
									v478 = v54
								} else {
									v478 = int32(1)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v478
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = int32(-2)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5820, 8))) = int64(0)
								v484 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5816, 2))) = uint16(v484)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2872, 4))) = int32(16061928)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2860, 4))) = int32(16061908)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2848, 4))) = int32(16061888)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2864, 4))) = v14 + int32(2684)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2852, 4))) = v14 + int32(2440)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2840, 4))) = v14 + int32(148)
								v504 = v484
								for {
									v506 = v14 + v504
									v509 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+int32(152))), 0, 2))) = uint16(v509)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+int32(148))), 0, 2))) = uint16(v509)
									v516 = v504 + int32(8)
									if v516 != int32(1144) {
										v504 = v516
										continue
									} else {
										break
									}
									break
								}
								v519 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2756, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2752, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2748, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2744, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2740, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2736, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2732, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2728, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2724, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2720, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2716, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2712, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2708, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2704, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2700, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2696, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2692, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2688, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2684, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2556, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2552, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2548, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2544, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2540, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2536, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2532, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2528, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2524, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2520, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2516, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2512, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2508, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2504, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2500, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2496, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2492, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2488, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2484, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2480, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2476, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2472, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2468, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2464, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2460, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2456, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2452, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2448, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2444, 2))) = uint16(v519)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2440, 2))) = uint16(v519)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5804, 8))) = int64(0)
								v619 = int32(1)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1172, 2))) = uint16(v619)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5800, 4))) = v519
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5792, 4))) = v519
								v627 = int32(0)
							} else {
								if v19 != int32(42) {
									v627 = v5
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(2)
									v28 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v28
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v28
									v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v34
									v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
									if v36 < v28 {
										v40 = int32(0) - v36
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v40
										v42 = v40
									} else {
										v42 = v36
									}
									if v42 == int32(2) {
										v47 = int32(57)
									} else {
										v47 = int32(42)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v47
									if v42 == int32(2) {
										v51 = int32(0)
										v54 = F_crc32_z(m, v51, v51, v51)
										mBase = m.M
										v478 = v54
									} else {
										v478 = int32(1)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v478
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = int32(-2)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5820, 8))) = int64(0)
									v484 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5816, 2))) = uint16(v484)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2872, 4))) = int32(16061928)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2860, 4))) = int32(16061908)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2848, 4))) = int32(16061888)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2864, 4))) = v14 + int32(2684)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2852, 4))) = v14 + int32(2440)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2840, 4))) = v14 + int32(148)
									v504 = v484
									for {
										v506 = v14 + v504
										v509 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+int32(152))), 0, 2))) = uint16(v509)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+int32(148))), 0, 2))) = uint16(v509)
										v516 = v504 + int32(8)
										if v516 != int32(1144) {
											v504 = v516
											continue
										} else {
											break
										}
										break
									}
									v519 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2756, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2752, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2748, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2744, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2740, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2736, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2732, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2728, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2724, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2720, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2716, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2712, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2708, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2704, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2700, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2696, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2692, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2688, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2684, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2556, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2552, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2548, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2544, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2540, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2536, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2532, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2528, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2524, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2520, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2516, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2512, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2508, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2504, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2500, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2496, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2492, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2488, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2484, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2480, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2476, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2472, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2468, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2464, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2460, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2456, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2452, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2448, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2444, 2))) = uint16(v519)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2440, 2))) = uint16(v519)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5804, 8))) = int64(0)
									v619 = int32(1)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1172, 2))) = uint16(v619)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5800, 4))) = v519
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5792, 4))) = v519
									v627 = int32(0)
								}
							}
						}
					}
				}
			}
		}
	}
	if v627 == int32(0) {
		v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 44, 4)))
		v633 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 60, 4))) = v632 << (uint(v633) % 32)
		v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 68, 4)))
		v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 76, 4)))
		v641 = int32(2)
		v643 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636+v637<<(uint(v633)%32)-v641)), 0, 2))) = uint16(v643)
		v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 76, 4)))
		v649 = v645<<(uint(v633)%32) - v641
		if v649 != 0 {
			v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 68, 4)))
			base.MemoryFill(m, v650, int32(0), v649)
		} else {
		}
		v653 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 5832, 4))) = v653
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 5812, 4))) = v653
		v657 = int64(8589934592)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 116, 8))) = v657
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 104, 8))) = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 92, 8))) = v657
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 72, 4))) = v653
		v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 132, 4)))
		v667 = v665 * int32(12)
		v670 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667+int32(16063860))), 0, 2))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 144, 4))) = v670
		v674 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667+int32(16063856))), 0, 2))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 140, 4))) = v674
		v678 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667+int32(16063858))), 0, 2))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 128, 4))) = v678
		v682 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667+int32(16063862))), 0, 2))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 124, 4))) = v682
	} else {
	}
	return v627
}
func F_deflate_stored(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v22 int32
	_ = v22
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v595 int32
	_ = v595
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v756 int32
	_ = v756
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v796 int32
	_ = v796
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v832 int32
	_ = v832
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v861 int32
	_ = v861
	var v866 int32
	_ = v866
	var v869 int32
	_ = v869
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v890 int32
	_ = v890
	var v894 int32
	_ = v894
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v924 int32
	_ = v924
	var v930 int32
	_ = v930
	var v932 int32
	_ = v932
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v944 int32
	_ = v944
	var v949 int32
	_ = v949
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1031 int32
	_ = v1031
	var v1032 int32
	_ = v1032
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1050 int32
	_ = v1050
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1086 int32
	_ = v1086
	var v1087 int32
	_ = v1087
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1106 int32
	_ = v1106
	var v1107 int32
	_ = v1107
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1154 int32
	_ = v1154
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1162 int32
	_ = v1162
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1175 int32
	_ = v1175
	var v1179 int32
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1190 int32
	_ = v1190
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1195 int32
	_ = v1195
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1214 int32
	_ = v1214
	var v1215 int32
	_ = v1215
	var v1218 int32
	_ = v1218
	var v1219 int32
	_ = v1219
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1226 int32
	_ = v1226
	var v1227 int32
	_ = v1227
	var v1231 int32
	_ = v1231
	var v1232 int32
	_ = v1232
	var v1235 int32
	_ = v1235
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1243 int32
	_ = v1243
	var v1244 int32
	_ = v1244
	var v1251 int32
	_ = v1251
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1258 int32
	_ = v1258
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1266 int32
	_ = v1266
	var v1268 int32
	_ = v1268
	var v1269 int32
	_ = v1269
	var v1270 int32
	_ = v1270
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1281 int32
	_ = v1281
	var v1282 int32
	_ = v1282
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1293 int32
	_ = v1293
	var v1294 int32
	_ = v1294
	var v1297 int32
	_ = v1297
	var v1298 int32
	_ = v1298
	var v1302 int32
	_ = v1302
	var v1303 int32
	_ = v1303
	var v1306 int32
	_ = v1306
	var v1310 int32
	_ = v1310
	var v1311 int32
	_ = v1311
	var v1314 int32
	_ = v1314
	var v1315 int32
	_ = v1315
	var v1317 int32
	_ = v1317
	var v1321 int32
	_ = v1321
	var v1322 int32
	_ = v1322
	var v1336 int32
	_ = v1336
	var v1344 int32
	_ = v1344
	var v1346 int32
	_ = v1346
	var v1347 int32
	_ = v1347
	var v1349 int32
	_ = v1349
	var v1352 int32
	_ = v1352
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1358 int32
	_ = v1358
	var v1359 int32
	_ = v1359
	var v1360 int32
	_ = v1360
	var v1362 int32
	_ = v1362
	var v1365 int32
	_ = v1365
	var v1369 int32
	_ = v1369
	var v1372 int32
	_ = v1372
	var v1373 int32
	_ = v1373
	var v1374 int32
	_ = v1374
	var v1375 int32
	_ = v1375
	var v1376 int32
	_ = v1376
	var v1381 int32
	_ = v1381
	var v1384 int32
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1387 int32
	_ = v1387
	var v1389 int32
	_ = v1389
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1402 int32
	_ = v1402
	var v1403 int32
	_ = v1403
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1409 int32
	_ = v1409
	var v1410 int32
	_ = v1410
	var v1414 int32
	_ = v1414
	var v1417 int32
	_ = v1417
	var v1419 int32
	_ = v1419
	var v1421 int32
	_ = v1421
	var v1422 int32
	_ = v1422
	var v1425 int32
	_ = v1425
	var v1428 int32
	_ = v1428
	var v1432 int32
	_ = v1432
	var v1434 int32
	_ = v1434
	var v1439 int32
	_ = v1439
	var v1441 int32
	_ = v1441
	var v1445 int32
	_ = v1445
	var v1447 int32
	_ = v1447
	var v1453 int32
	_ = v1453
	var v1454 int32
	_ = v1454
	var v1458 int32
	_ = v1458
	var v1459 int32
	_ = v1459
	var v1462 int32
	_ = v1462
	var v1465 int32
	_ = v1465
	var v1469 int32
	_ = v1469
	var v1471 int32
	_ = v1471
	var v1475 int32
	_ = v1475
	var v1479 int32
	_ = v1479
	var v1483 int32
	_ = v1483
	var v1485 int32
	_ = v1485
	var v1488 int32
	_ = v1488
	var v1489 int32
	_ = v1489
	var v1499 int32
	_ = v1499
	var v1502 int32
	_ = v1502
	var v1506 int32
	_ = v1506
	var v1508 int32
	_ = v1508
	var v1509 int32
	_ = v1509
	var v1511 int32
	_ = v1511
	var v1515 int32
	_ = v1515
	var v1518 int32
	_ = v1518
	var v1520 int32
	_ = v1520
	var v1524 int32
	_ = v1524
	var v1527 int32
	_ = v1527
	var v1533 int32
	_ = v1533
	var v1534 int32
	_ = v1534
	var v1537 int32
	_ = v1537
	var v1540 int32
	_ = v1540
	var v1543 int32
	_ = v1543
	var v1544 int32
	_ = v1544
	var v1546 int32
	_ = v1546
	var v1549 int32
	_ = v1549
	var v1550 int32
	_ = v1550
	var v1553 int32
	_ = v1553
	var v1555 int32
	_ = v1555
	var v1557 int32
	_ = v1557
	var v1561 int32
	_ = v1561
	var v1563 int32
	_ = v1563
	var v1565 int32
	_ = v1565
	var v1570 int32
	_ = v1570
	var v1574 int32
	_ = v1574
	var v1576 int32
	_ = v1576
	var v1578 int32
	_ = v1578
	var v1580 int32
	_ = v1580
	var v1584 int32
	_ = v1584
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1590 int32
	_ = v1590
	var v1593 int32
	_ = v1593
	var v1594 int32
	_ = v1594
	var v1596 int32
	_ = v1596
	var v1599 int32
	_ = v1599
	var v1602 int32
	_ = v1602
	var v1605 int32
	_ = v1605
	var v1608 int32
	_ = v1608
	var v1612 int32
	_ = v1612
	var v1625 int32
	_ = v1625
	var v1628 int32
	_ = v1628
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v17 = v15 - int32(5)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(v17) < base.Ui32(v18) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v20 = v17
	goto L3
L2:
	;
	v20 = v18
	goto L3
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	goto L5
L4:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 4, 4)))
	if v807 == v22 {
		goto L136
	} else {
		goto L137
	}
L5:
	;
	v39 = int32(1)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
	v46 = int32(base.Ui32(v42+int32(42)) >> (uint(int32(3)) % 32))
	if base.Ui32(v41) < base.Ui32(v46) {
		v801 = v40
		v804 = v39
		goto L4
	} else {
		goto L7
	}
L6:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v801 = v796
	v804 = int32(0)
	goto L4
L7:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v51 = v49 - v50
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	v53 = v51 + v52
	v54 = v41 - v46
	if base.Ui32(v53) < base.Ui32(v54) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v56 = v53
	goto L10
L9:
	;
	v56 = v54
	goto L10
L10:
	;
	if base.Ui32(int32(65535)) <= base.Ui32(v56) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v59 = int32(65535)
	goto L13
L12:
	;
	v59 = v56
	goto L13
L13:
	;
	if base.Ui32(v59) < base.Ui32(v20) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if base.B2i32(l1 != int32(4))&base.B2i32(v56 == int32(0)) != 0 {
		v801 = v40
		v804 = v39
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v67 = int32(0)
	v72 = base.B2i32(l1 == int32(4)) & base.B2i32(v53 == v59)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
	if int32(14) <= v75 {
		goto L22
	} else {
		goto L23
	}
L17:
	;
	if v53 != v59 {
		v801 = v40
		v804 = v39
		goto L4
	} else {
		goto L18
	}
L18:
	;
	if l1 == int32(0) {
		v801 = v40
		v804 = v39
		goto L4
	} else {
		goto L19
	}
L19:
	;
	goto L16
L20:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+v202-int32(4))), 0, 1))) = uint8(v59)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v212 = int32(8)
	v213 = int32(base.Ui32(v59) >> (uint(v212) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+v208-int32(3))), 0, 1))) = uint8(v213)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v221 = v59 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v216-int32(2))), 0, 1))) = uint8(v221)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v229 = int32(base.Ui32(v221) >> (uint(v212) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+v224-int32(1))), 0, 1))) = uint8(v229)
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 28, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 5820, 4)))
	if v234 == int32(16) {
		goto L36
	} else {
		goto L37
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4))) = v115
	if int32(9) <= v115 {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))))
	v80 = v78 | v72<<(uint(v75)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v80)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v83 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v82 + v83
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v86)), 0, 1))) = uint8(v80)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v89 + v83
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5817, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v93)), 0, 1))) = uint8(v95)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
	v102 = int32(base.Ui32(v72&int32(65535)) >> (uint(int32(16)-v100) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v102)
	v114 = v102
	v115 = v100 - int32(13)
	goto L21
L23:
	;
	goto L24
L24:
	;
	v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))))
	v108 = v106 | v72<<(uint(v75)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v108)
	v114 = v108
	v115 = v75 + int32(3)
	goto L21
L25:
	;
	v144 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v144)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4))) = v144
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v150 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v149 + v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5824, 4))) = (v146-v150)&int32(7) + v150
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v160)), 0, 1))) = uint8(v67)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v163 + v150
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+v167)), 0, 1))) = uint8(v144)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v172 + v150
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v178 = int32(65535)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v176)), 0, 1))) = uint8(v178)
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v181 + v150
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v188 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181+v185)), 0, 1))) = uint8(v188)
	goto L30
L26:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v120 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v119 + v120
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v123)), 0, 1))) = uint8(v114)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v126 + v120
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5817, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v130)), 0, 1))) = uint8(v132)
	goto L25
L27:
	;
	goto L28
L28:
	;
	if v115 <= int32(0) {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v136 + int32(1)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v140)), 0, 1))) = uint8(v114)
	goto L25
L30:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v198 + v67
	goto L20
L33:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 16, 4)))
	if base.Ui32(v275) < base.Ui32(v276) {
		goto L41
	} else {
		goto L42
	}
L34:
	;
	goto L33
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 5820, 4))) = v272
	goto L34
L36:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4)))
	v238 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4))) = v237 + v238
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4)))
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 5816, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+v241)), 0, 1))) = uint8(v243)
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4))) = v245 + v238
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4)))
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 5817, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v249)), 0, 1))) = uint8(v251)
	v253 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 5816, 2))) = uint16(v253)
	v272 = v253
	goto L35
L37:
	;
	goto L38
L38:
	;
	if v234 < int32(8) {
		goto L34
	} else {
		goto L39
	}
L39:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4))) = v258 + int32(1)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4)))
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 5816, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v262)), 0, 1))) = uint8(v264)
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 5817, 1))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 5816, 2))) = uint16(v266)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 5820, 4)))
	v272 = v268 - int32(8)
	goto L35
L40:
	;
	if v49 != v50 {
		goto L49
	} else {
		goto L50
	}
L41:
	;
	v278 = v275
	goto L43
L42:
	;
	v278 = v276
	goto L43
L43:
	;
	if v278 == int32(0) {
		goto L40
	} else {
		goto L44
	}
L44:
	;
	if v278 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 12, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 16, 4)))
	base.MemoryCopy(m, v281, v282, v278)
	goto L47
L46:
	;
	goto L47
L47:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 12, 4))) = v284 + v278
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 16, 4))) = v287 + v278
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 20, 4))) = v290 + v278
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 16, 4))) = v293 - v278
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4))) = v296 - v278
	if v296 != v278 {
		goto L40
	} else {
		goto L48
	}
L48:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 16, 4))) = v300
	goto L40
L49:
	;
	if base.Ui32(v51) < base.Ui32(v59) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	v329 = v59
	goto L51
L51:
	;
	if v329 != 0 {
		goto L58
	} else {
		goto L59
	}
L52:
	;
	v305 = v51
	goto L54
L53:
	;
	v305 = v59
	goto L54
L54:
	;
	if v305 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 12, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	base.MemoryCopy(m, v307, v308+v309, v305)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 12, 4))) = v313 + v305
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16, 4))) = v317 - v305
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 20, 4))) = v321 + v305
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v324 + v305
	v329 = v59 - v305
	goto L51
L58:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 12, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4, 4)))
	if v333 != 0 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L60
L60:
	;
	if v72 == int32(0) {
		goto L5
	} else {
		goto L134
	}
L61:
	;
	if base.Ui32(v333) < base.Ui32(v329) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	v777 = v331
	v778 = v332
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 12, 4))) = v329 + v778
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 16, 4))) = v783 - v329
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 20, 4))) = v787 + v329
	goto L60
L64:
	;
	v335 = v333
	goto L66
L65:
	;
	v335 = v329
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4, 4))) = v333 - v335
	if v335 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	base.MemoryCopy(m, v332, v338, v335)
	goto L69
L68:
	;
	goto L69
L69:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 28, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 24, 4)))
	switch v341 - int32(1) {
	case 0:
		goto L72
	case 1:
		goto L71
	default:
		goto L70
	}
L70:
	;
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = v769 + v335
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 8, 4))) = v772 + v335
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 12, 4)))
	v777 = v775
	v778 = v776
	goto L63
L71:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 48, 4)))
	v767 = F_crc32_z(m, v766, v332, v335)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 48, 4))) = v767
	goto L70
L72:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 48, 4)))
	v350 = v344 & int32(65535)
	v352 = int32(base.Ui32(v344) >> (uint(int32(16)) % 32))
	if v335 == int32(1) {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 48, 4))) = v764
	goto L70
L74:
	;
	goto L73
L75:
	;
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
	v356 = v350 + v355
	if base.Ui32(int32(65520)) < base.Ui32(v356) {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	goto L77
L77:
	;
	if v332 != 0 {
		goto L84
	} else {
		goto L85
	}
L78:
	;
	v361 = v356 - int32(65521)
	goto L80
L79:
	;
	v361 = v356
	goto L80
L80:
	;
	v362 = v361 + v352
	v364 = v362 << (uint(int32(16)) % 32)
	if base.Ui32(int32(65520)) < base.Ui32(v362) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v369 = v364 + int32(983040)
	goto L83
L82:
	;
	v369 = v364
	goto L83
L83:
	;
	v764 = v369 | v361
	goto L74
L84:
	;
	if base.Ui32(int32(16)) <= base.Ui32(v335) {
		goto L91
	} else {
		goto L92
	}
L85:
	;
	v756 = int32(1)
	goto L86
L86:
	;
	v764 = v756
	goto L74
L87:
	;
	v756 = v742<<(uint(int32(16))%32) | v741
	goto L86
L88:
	;
	v734 = int32(65521)
	v735 = base.I32_rem_u_s(v731, v734)
	v737 = base.I32_rem_u_s(v730, v734)
	v741 = v737
	v742 = v735
	goto L87
L89:
	;
	if base.Ui32(v589) < base.Ui32(int32(4)) {
		v730 = v692
		v731 = v693
		goto L88
	} else {
		goto L130
	}
L90:
	;
	v673 = v589
	v674 = v588
	v676 = v590
	v677 = v591
	v678 = v595
	goto L127
L91:
	;
	if base.Ui32(int32(5552)) <= base.Ui32(v335) {
		goto L95
	} else {
		goto L96
	}
L92:
	;
	goto L93
L93:
	;
	if v335 == int32(0) {
		v659 = v350
		v660 = v352
		goto L111
	} else {
		goto L112
	}
L94:
	;
	v595 = v589 & int32(3)
	if v595 != 0 {
		goto L90
	} else {
		goto L110
	}
L95:
	;
	v376 = v332
	v377 = v335
	v378 = v350
	v379 = v352
	goto L98
L96:
	;
	v488 = v332
	v489 = v335
	v490 = v350
	v491 = v352
	goto L97
L97:
	;
	v495 = v488
	v496 = v489
	v497 = v490
	v498 = v491
	goto L106
L98:
	;
	v386 = v378
	v387 = v379
	v388 = int32(0)
	goto L100
L99:
	;
	if v480 == int32(0) {
		v741 = v476
		v742 = v474
		goto L87
	} else {
		goto L104
	}
L100:
	;
	v390 = v376 + v388
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 1))))
	v392 = v386 + v391
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(1))), 0, 1))))
	v397 = v392 + v396
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(2))), 0, 1))))
	v402 = v397 + v401
	v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(3))), 0, 1))))
	v407 = v402 + v406
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(4))), 0, 1))))
	v412 = v407 + v411
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(5))), 0, 1))))
	v417 = v412 + v416
	v421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(6))), 0, 1))))
	v422 = v417 + v421
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(7))), 0, 1))))
	v427 = v422 + v426
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(8))), 0, 1))))
	v432 = v427 + v431
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(9))), 0, 1))))
	v437 = v432 + v436
	v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(10))), 0, 1))))
	v442 = v437 + v441
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(11))), 0, 1))))
	v447 = v442 + v446
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(12))), 0, 1))))
	v452 = v447 + v451
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(13))), 0, 1))))
	v457 = v452 + v456
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(14))), 0, 1))))
	v462 = v457 + v461
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(15))), 0, 1))))
	v467 = v462 + v466
	v468 = v392 + v387 + v397 + v402 + v407 + v412 + v417 + v422 + v427 + v432 + v437 + v442 + v447 + v452 + v457 + v462 + v467
	v470 = v388 + int32(16)
	if v470 != int32(5552) {
		v386 = v467
		v387 = v468
		v388 = v470
		goto L100
	} else {
		goto L102
	}
L101:
	;
	v473 = int32(65521)
	v474 = base.I32_rem_u_s(v468, v473)
	v476 = base.I32_rem_u_s(v467, v473)
	v477 = int32(5552)
	v478 = v376 + v477
	v480 = v377 - v477
	if base.Ui32(int32(5551)) < base.Ui32(v480) {
		v376 = v478
		v377 = v480
		v378 = v476
		v379 = v474
		goto L98
	} else {
		goto L103
	}
L102:
	;
	goto L101
L103:
	;
	goto L99
L104:
	;
	if base.Ui32(v480) < base.Ui32(int32(16)) {
		v588 = v478
		v589 = v480
		v590 = v476
		v591 = v474
		goto L94
	} else {
		goto L105
	}
L105:
	;
	v488 = v478
	v489 = v480
	v490 = v476
	v491 = v474
	goto L97
L106:
	;
	v501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))))
	v502 = v497 + v501
	v506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(1))), 0, 1))))
	v507 = v502 + v506
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(2))), 0, 1))))
	v512 = v507 + v511
	v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(3))), 0, 1))))
	v517 = v512 + v516
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(4))), 0, 1))))
	v522 = v517 + v521
	v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(5))), 0, 1))))
	v527 = v522 + v526
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(6))), 0, 1))))
	v532 = v527 + v531
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(7))), 0, 1))))
	v537 = v532 + v536
	v541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(8))), 0, 1))))
	v542 = v537 + v541
	v546 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(9))), 0, 1))))
	v547 = v542 + v546
	v551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(10))), 0, 1))))
	v552 = v547 + v551
	v556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(11))), 0, 1))))
	v557 = v552 + v556
	v561 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(12))), 0, 1))))
	v562 = v557 + v561
	v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(13))), 0, 1))))
	v567 = v562 + v566
	v571 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(14))), 0, 1))))
	v572 = v567 + v571
	v574 = int32(15)
	v576 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+v574)), 0, 1))))
	v577 = v572 + v576
	v578 = v502 + v498 + v507 + v512 + v517 + v522 + v527 + v532 + v537 + v542 + v547 + v552 + v557 + v562 + v567 + v572 + v577
	v579 = int32(16)
	v580 = v495 + v579
	v582 = v496 - v579
	if base.Ui32(v574) < base.Ui32(v582) {
		v495 = v580
		v496 = v582
		v497 = v577
		v498 = v578
		goto L106
	} else {
		goto L108
	}
L107:
	;
	if v582 == int32(0) {
		v730 = v577
		v731 = v578
		goto L88
	} else {
		goto L109
	}
L108:
	;
	goto L107
L109:
	;
	v588 = v580
	v589 = v582
	v590 = v577
	v591 = v578
	goto L94
L110:
	;
	v689 = v589
	v690 = v588
	v692 = v590
	v693 = v591
	goto L89
L111:
	;
	v663 = int32(65521)
	v664 = base.I32_rem_u_s(v660, v663)
	if base.Ui32(int32(65520)) < base.Ui32(v659) {
		goto L124
	} else {
		goto L125
	}
L112:
	;
	v599 = v335 & int32(3)
	if v599 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	if base.Ui32(v335) < base.Ui32(int32(4)) {
		v659 = v621
		v660 = v622
		goto L111
	} else {
		goto L120
	}
L114:
	;
	v618 = v335
	v619 = v332
	v621 = v350
	v622 = v352
	goto L113
L115:
	;
	goto L116
L116:
	;
	v602 = v335
	v603 = v332
	v605 = v350
	v606 = v352
	v607 = v599
	goto L117
L117:
	;
	v609 = int32(1)
	v610 = v603 + v609
	v612 = v602 - v609
	v613 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 0, 1))))
	v614 = v605 + v613
	v615 = v614 + v606
	v617 = v607 - v609
	if v617 != 0 {
		v602 = v612
		v603 = v610
		v605 = v614
		v606 = v615
		v607 = v617
		goto L117
	} else {
		goto L119
	}
L118:
	;
	v618 = v612
	v619 = v610
	v621 = v614
	v622 = v615
	goto L113
L119:
	;
	goto L118
L120:
	;
	v627 = v618
	v628 = v619
	v630 = v621
	v631 = v622
	goto L121
L121:
	;
	v634 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 1))))
	v635 = v630 + v634
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(1))), 0, 1))))
	v639 = v635 + v638
	v642 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(2))), 0, 1))))
	v643 = v639 + v642
	v646 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(3))), 0, 1))))
	v647 = v643 + v646
	v651 = v647 + (v643 + (v639 + (v631 + v635)))
	v652 = int32(4)
	v655 = v627 - v652
	if v655 != 0 {
		v627 = v655
		v628 = v628 + v652
		v630 = v647
		v631 = v651
		goto L121
	} else {
		goto L123
	}
L122:
	;
	v659 = v647
	v660 = v651
	goto L111
L123:
	;
	goto L122
L124:
	;
	v671 = v659 - v663
	goto L126
L125:
	;
	v671 = v659
	goto L126
L126:
	;
	v764 = v664<<(uint(int32(16))%32) | v671
	goto L74
L127:
	;
	v680 = int32(1)
	v681 = v674 + v680
	v683 = v673 - v680
	v684 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 1))))
	v685 = v676 + v684
	v686 = v685 + v677
	v688 = v678 - v680
	if v688 != 0 {
		v673 = v683
		v674 = v681
		v676 = v685
		v677 = v686
		v678 = v688
		goto L127
	} else {
		goto L129
	}
L128:
	;
	v689 = v683
	v690 = v681
	v692 = v685
	v693 = v686
	goto L89
L129:
	;
	goto L128
L130:
	;
	v698 = v689
	v699 = v690
	v701 = v692
	v702 = v693
	goto L131
L131:
	;
	v705 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 1))))
	v706 = v701 + v705
	v709 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699+int32(1))), 0, 1))))
	v710 = v706 + v709
	v713 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699+int32(2))), 0, 1))))
	v714 = v710 + v713
	v717 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699+int32(3))), 0, 1))))
	v718 = v714 + v717
	v722 = v718 + (v714 + (v710 + (v702 + v706)))
	v723 = int32(4)
	v726 = v698 - v723
	if v726 != 0 {
		v698 = v726
		v699 = v699 + v723
		v701 = v718
		v702 = v722
		goto L131
	} else {
		goto L133
	}
L132:
	;
	v730 = v718
	v731 = v722
	goto L88
L133:
	;
	goto L132
L134:
	;
	goto L6
L135:
	;
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5828, 4)))
	if base.Ui32(v869) < base.Ui32(v866) {
		goto L161
	} else {
		goto L162
	}
L136:
	;
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v866 = v809
	goto L135
L137:
	;
	goto L138
L138:
	;
	v810 = v22 - v807
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(v811) <= base.Ui32(v810) {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v861
	v866 = v861
	goto L135
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5808, 4))) = int32(2)
	if v811 != 0 {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	goto L142
L142:
	;
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if base.Ui32(v810) < base.Ui32(v822-v823) {
		v843 = v823
		goto L146
	} else {
		goto L147
	}
L143:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 0, 4)))
	base.MemoryCopy(m, v815, v816-v811, v811)
	goto L145
L144:
	;
	goto L145
L145:
	;
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5812, 4))) = v819
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v819
	v861 = v819
	goto L139
L146:
	;
	if v810 != 0 {
		goto L155
	} else {
		goto L156
	}
L147:
	;
	v826 = v823 - v811
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v826
	if v826 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	base.MemoryCopy(m, v828, v811+v828, v826)
	goto L150
L149:
	;
	goto L150
L150:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5808, 4)))
	if base.Ui32(v832) <= base.Ui32(int32(1)) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5808, 4))) = v832 + int32(1)
	goto L153
L152:
	;
	goto L153
L153:
	;
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5812, 4)))
	if base.Ui32(v839) <= base.Ui32(v838) {
		v843 = v838
		goto L146
	} else {
		goto L154
	}
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5812, 4))) = v838
	v843 = v838
	goto L146
L155:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 0, 4)))
	base.MemoryCopy(m, v845+v843, v848-v810, v810)
	goto L157
L156:
	;
	goto L157
L157:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v852 = v851 + v810
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v852
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5812, 4)))
	v856 = v854 - v855
	if base.Ui32(v810) < base.Ui32(v856) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v858 = v810
	goto L160
L159:
	;
	v858 = v856
	goto L160
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5812, 4))) = v858 + v855
	v861 = v852
	goto L139
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5828, 4))) = v866
	goto L163
L162:
	;
	goto L163
L163:
	;
	if v804 != 0 {
		goto L166
	} else {
		goto L167
	}
L164:
	;
	return int32(0)
L165:
	;
	return v1628
L166:
	;
	switch l1 {
	case 0, 4:
		goto L169
	default:
		goto L170
	}
L167:
	;
	v1625 = int32(3)
	goto L168
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5824, 4))) = int32(8)
	v1628 = v1625
	goto L165
L169:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v879 = v878 - v866
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 4, 4)))
	if base.Ui32(v881) <= base.Ui32(v879) {
		v906 = v879
		v907 = v866
		goto L173
	} else {
		goto L174
	}
L170:
	;
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 4, 4)))
	if v873 != 0 {
		goto L169
	} else {
		goto L171
	}
L171:
	;
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v866 != v874 {
		goto L169
	} else {
		goto L172
	}
L172:
	;
	return int32(1)
L173:
	;
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 4, 4)))
	if base.Ui32(v906) < base.Ui32(v911) {
		goto L183
	} else {
		goto L184
	}
L174:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v883 < v884 {
		v906 = v879
		v907 = v866
		goto L173
	} else {
		goto L175
	}
L175:
	;
	v886 = v866 - v884
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v886
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v883 - v884
	if v886 != 0 {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	base.MemoryCopy(m, v890, v884+v890, v886)
	goto L178
L177:
	;
	goto L178
L178:
	;
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5808, 4)))
	if base.Ui32(v894) <= base.Ui32(int32(1)) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5808, 4))) = v894 + int32(1)
	goto L181
L180:
	;
	goto L181
L181:
	;
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v901 = v900 + v879
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5812, 4)))
	if base.Ui32(v903) <= base.Ui32(v902) {
		v906 = v901
		v907 = v902
		goto L173
	} else {
		goto L182
	}
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5812, 4))) = v902
	v906 = v901
	v907 = v902
	goto L173
L183:
	;
	v913 = v906
	goto L185
L184:
	;
	v913 = v911
	goto L185
L185:
	;
	if v913 != 0 {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 4, 4))) = v911 - v913
	v917 = v907 + v914
	if v913 != 0 {
		goto L189
	} else {
		goto L190
	}
L187:
	;
	v1365 = v907
	goto L188
L188:
	;
	v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5828, 4)))
	if base.Ui32(v1369) < base.Ui32(v1365) {
		goto L259
	} else {
		goto L260
	}
L189:
	;
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 0, 4)))
	base.MemoryCopy(m, v917, v918, v913)
	goto L191
L190:
	;
	goto L191
L191:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 28, 4)))
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v920)), 24, 4)))
	switch v921 - int32(1) {
	case 0:
		goto L194
	case 1:
		goto L193
	default:
		goto L192
	}
L192:
	;
	v1349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 0, 4))) = v1349 + v913
	v1352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 8, 4))) = v1352 + v913
	v1355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v1356 = v1355 + v913
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v1356
	v1358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v1359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5812, 4)))
	v1360 = v1358 - v1359
	if base.Ui32(v913) < base.Ui32(v1360) {
		goto L256
	} else {
		goto L257
	}
L193:
	;
	v1346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 48, 4)))
	v1347 = F_crc32_z(m, v1346, v917, v913)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 48, 4))) = v1347
	goto L192
L194:
	;
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 48, 4)))
	v930 = v924 & int32(65535)
	v932 = int32(base.Ui32(v924) >> (uint(int32(16)) % 32))
	if v913 == int32(1) {
		goto L197
	} else {
		goto L198
	}
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 48, 4))) = v1344
	goto L192
L196:
	;
	goto L195
L197:
	;
	v935 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 0, 1))))
	v936 = v930 + v935
	if base.Ui32(int32(65520)) < base.Ui32(v936) {
		goto L200
	} else {
		goto L201
	}
L198:
	;
	goto L199
L199:
	;
	if v917 != 0 {
		goto L206
	} else {
		goto L207
	}
L200:
	;
	v941 = v936 - int32(65521)
	goto L202
L201:
	;
	v941 = v936
	goto L202
L202:
	;
	v942 = v941 + v932
	v944 = v942 << (uint(int32(16)) % 32)
	if base.Ui32(int32(65520)) < base.Ui32(v942) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v949 = v944 + int32(983040)
	goto L205
L204:
	;
	v949 = v944
	goto L205
L205:
	;
	v1344 = v949 | v941
	goto L196
L206:
	;
	if base.Ui32(int32(16)) <= base.Ui32(v913) {
		goto L213
	} else {
		goto L214
	}
L207:
	;
	v1336 = int32(1)
	goto L208
L208:
	;
	v1344 = v1336
	goto L196
L209:
	;
	v1336 = v1322<<(uint(int32(16))%32) | v1321
	goto L208
L210:
	;
	v1314 = int32(65521)
	v1315 = base.I32_rem_u_s(v1311, v1314)
	v1317 = base.I32_rem_u_s(v1310, v1314)
	v1321 = v1317
	v1322 = v1315
	goto L209
L211:
	;
	if base.Ui32(v1169) < base.Ui32(int32(4)) {
		v1310 = v1272
		v1311 = v1273
		goto L210
	} else {
		goto L252
	}
L212:
	;
	v1253 = v1169
	v1254 = v1168
	v1256 = v1170
	v1257 = v1171
	v1258 = v1175
	goto L249
L213:
	;
	if base.Ui32(int32(5552)) <= base.Ui32(v913) {
		goto L217
	} else {
		goto L218
	}
L214:
	;
	goto L215
L215:
	;
	if v913 == int32(0) {
		v1239 = v930
		v1240 = v932
		goto L233
	} else {
		goto L234
	}
L216:
	;
	v1175 = v1169 & int32(3)
	if v1175 != 0 {
		goto L212
	} else {
		goto L232
	}
L217:
	;
	v956 = v917
	v957 = v913
	v958 = v930
	v959 = v932
	goto L220
L218:
	;
	v1068 = v917
	v1069 = v913
	v1070 = v930
	v1071 = v932
	goto L219
L219:
	;
	v1075 = v1068
	v1076 = v1069
	v1077 = v1070
	v1078 = v1071
	goto L228
L220:
	;
	v966 = v958
	v967 = v959
	v968 = int32(0)
	goto L222
L221:
	;
	if v1060 == int32(0) {
		v1321 = v1056
		v1322 = v1054
		goto L209
	} else {
		goto L226
	}
L222:
	;
	v970 = v956 + v968
	v971 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 1))))
	v972 = v966 + v971
	v976 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(1))), 0, 1))))
	v977 = v972 + v976
	v981 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(2))), 0, 1))))
	v982 = v977 + v981
	v986 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(3))), 0, 1))))
	v987 = v982 + v986
	v991 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(4))), 0, 1))))
	v992 = v987 + v991
	v996 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(5))), 0, 1))))
	v997 = v992 + v996
	v1001 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(6))), 0, 1))))
	v1002 = v997 + v1001
	v1006 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(7))), 0, 1))))
	v1007 = v1002 + v1006
	v1011 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(8))), 0, 1))))
	v1012 = v1007 + v1011
	v1016 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(9))), 0, 1))))
	v1017 = v1012 + v1016
	v1021 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(10))), 0, 1))))
	v1022 = v1017 + v1021
	v1026 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(11))), 0, 1))))
	v1027 = v1022 + v1026
	v1031 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(12))), 0, 1))))
	v1032 = v1027 + v1031
	v1036 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(13))), 0, 1))))
	v1037 = v1032 + v1036
	v1041 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(14))), 0, 1))))
	v1042 = v1037 + v1041
	v1046 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970+int32(15))), 0, 1))))
	v1047 = v1042 + v1046
	v1048 = v972 + v967 + v977 + v982 + v987 + v992 + v997 + v1002 + v1007 + v1012 + v1017 + v1022 + v1027 + v1032 + v1037 + v1042 + v1047
	v1050 = v968 + int32(16)
	if v1050 != int32(5552) {
		v966 = v1047
		v967 = v1048
		v968 = v1050
		goto L222
	} else {
		goto L224
	}
L223:
	;
	v1053 = int32(65521)
	v1054 = base.I32_rem_u_s(v1048, v1053)
	v1056 = base.I32_rem_u_s(v1047, v1053)
	v1057 = int32(5552)
	v1058 = v956 + v1057
	v1060 = v957 - v1057
	if base.Ui32(int32(5551)) < base.Ui32(v1060) {
		v956 = v1058
		v957 = v1060
		v958 = v1056
		v959 = v1054
		goto L220
	} else {
		goto L225
	}
L224:
	;
	goto L223
L225:
	;
	goto L221
L226:
	;
	if base.Ui32(v1060) < base.Ui32(int32(16)) {
		v1168 = v1058
		v1169 = v1060
		v1170 = v1056
		v1171 = v1054
		goto L216
	} else {
		goto L227
	}
L227:
	;
	v1068 = v1058
	v1069 = v1060
	v1070 = v1056
	v1071 = v1054
	goto L219
L228:
	;
	v1081 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075)), 0, 1))))
	v1082 = v1077 + v1081
	v1086 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(1))), 0, 1))))
	v1087 = v1082 + v1086
	v1091 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(2))), 0, 1))))
	v1092 = v1087 + v1091
	v1096 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(3))), 0, 1))))
	v1097 = v1092 + v1096
	v1101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(4))), 0, 1))))
	v1102 = v1097 + v1101
	v1106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(5))), 0, 1))))
	v1107 = v1102 + v1106
	v1111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(6))), 0, 1))))
	v1112 = v1107 + v1111
	v1116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(7))), 0, 1))))
	v1117 = v1112 + v1116
	v1121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(8))), 0, 1))))
	v1122 = v1117 + v1121
	v1126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(9))), 0, 1))))
	v1127 = v1122 + v1126
	v1131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(10))), 0, 1))))
	v1132 = v1127 + v1131
	v1136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(11))), 0, 1))))
	v1137 = v1132 + v1136
	v1141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(12))), 0, 1))))
	v1142 = v1137 + v1141
	v1146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(13))), 0, 1))))
	v1147 = v1142 + v1146
	v1151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(14))), 0, 1))))
	v1152 = v1147 + v1151
	v1154 = int32(15)
	v1156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+v1154)), 0, 1))))
	v1157 = v1152 + v1156
	v1158 = v1082 + v1078 + v1087 + v1092 + v1097 + v1102 + v1107 + v1112 + v1117 + v1122 + v1127 + v1132 + v1137 + v1142 + v1147 + v1152 + v1157
	v1159 = int32(16)
	v1160 = v1075 + v1159
	v1162 = v1076 - v1159
	if base.Ui32(v1154) < base.Ui32(v1162) {
		v1075 = v1160
		v1076 = v1162
		v1077 = v1157
		v1078 = v1158
		goto L228
	} else {
		goto L230
	}
L229:
	;
	if v1162 == int32(0) {
		v1310 = v1157
		v1311 = v1158
		goto L210
	} else {
		goto L231
	}
L230:
	;
	goto L229
L231:
	;
	v1168 = v1160
	v1169 = v1162
	v1170 = v1157
	v1171 = v1158
	goto L216
L232:
	;
	v1269 = v1169
	v1270 = v1168
	v1272 = v1170
	v1273 = v1171
	goto L211
L233:
	;
	v1243 = int32(65521)
	v1244 = base.I32_rem_u_s(v1240, v1243)
	if base.Ui32(int32(65520)) < base.Ui32(v1239) {
		goto L246
	} else {
		goto L247
	}
L234:
	;
	v1179 = v913 & int32(3)
	if v1179 == int32(0) {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	if base.Ui32(v913) < base.Ui32(int32(4)) {
		v1239 = v1201
		v1240 = v1202
		goto L233
	} else {
		goto L242
	}
L236:
	;
	v1198 = v913
	v1199 = v917
	v1201 = v930
	v1202 = v932
	goto L235
L237:
	;
	goto L238
L238:
	;
	v1182 = v913
	v1183 = v917
	v1185 = v930
	v1186 = v932
	v1187 = v1179
	goto L239
L239:
	;
	v1189 = int32(1)
	v1190 = v1183 + v1189
	v1192 = v1182 - v1189
	v1193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 0, 1))))
	v1194 = v1185 + v1193
	v1195 = v1194 + v1186
	v1197 = v1187 - v1189
	if v1197 != 0 {
		v1182 = v1192
		v1183 = v1190
		v1185 = v1194
		v1186 = v1195
		v1187 = v1197
		goto L239
	} else {
		goto L241
	}
L240:
	;
	v1198 = v1192
	v1199 = v1190
	v1201 = v1194
	v1202 = v1195
	goto L235
L241:
	;
	goto L240
L242:
	;
	v1207 = v1198
	v1208 = v1199
	v1210 = v1201
	v1211 = v1202
	goto L243
L243:
	;
	v1214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1208)), 0, 1))))
	v1215 = v1210 + v1214
	v1218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1208+int32(1))), 0, 1))))
	v1219 = v1215 + v1218
	v1222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1208+int32(2))), 0, 1))))
	v1223 = v1219 + v1222
	v1226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1208+int32(3))), 0, 1))))
	v1227 = v1223 + v1226
	v1231 = v1227 + (v1223 + (v1219 + (v1211 + v1215)))
	v1232 = int32(4)
	v1235 = v1207 - v1232
	if v1235 != 0 {
		v1207 = v1235
		v1208 = v1208 + v1232
		v1210 = v1227
		v1211 = v1231
		goto L243
	} else {
		goto L245
	}
L244:
	;
	v1239 = v1227
	v1240 = v1231
	goto L233
L245:
	;
	goto L244
L246:
	;
	v1251 = v1239 - v1243
	goto L248
L247:
	;
	v1251 = v1239
	goto L248
L248:
	;
	v1344 = v1244<<(uint(int32(16))%32) | v1251
	goto L196
L249:
	;
	v1260 = int32(1)
	v1261 = v1254 + v1260
	v1263 = v1253 - v1260
	v1264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 0, 1))))
	v1265 = v1256 + v1264
	v1266 = v1265 + v1257
	v1268 = v1258 - v1260
	if v1268 != 0 {
		v1253 = v1263
		v1254 = v1261
		v1256 = v1265
		v1257 = v1266
		v1258 = v1268
		goto L249
	} else {
		goto L251
	}
L250:
	;
	v1269 = v1263
	v1270 = v1261
	v1272 = v1265
	v1273 = v1266
	goto L211
L251:
	;
	goto L250
L252:
	;
	v1278 = v1269
	v1279 = v1270
	v1281 = v1272
	v1282 = v1273
	goto L253
L253:
	;
	v1285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1279)), 0, 1))))
	v1286 = v1281 + v1285
	v1289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1279+int32(1))), 0, 1))))
	v1290 = v1286 + v1289
	v1293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1279+int32(2))), 0, 1))))
	v1294 = v1290 + v1293
	v1297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1279+int32(3))), 0, 1))))
	v1298 = v1294 + v1297
	v1302 = v1298 + (v1294 + (v1290 + (v1282 + v1286)))
	v1303 = int32(4)
	v1306 = v1278 - v1303
	if v1306 != 0 {
		v1278 = v1306
		v1279 = v1279 + v1303
		v1281 = v1298
		v1282 = v1302
		goto L253
	} else {
		goto L255
	}
L254:
	;
	v1310 = v1298
	v1311 = v1302
	goto L210
L255:
	;
	goto L254
L256:
	;
	v1362 = v913
	goto L258
L257:
	;
	v1362 = v1360
	goto L258
L258:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5812, 4))) = v1362 + v1359
	v1365 = v1356
	goto L188
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5828, 4))) = v1365
	goto L261
L260:
	;
	goto L261
L261:
	;
	v1372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v1373 = v1365 - v1372
	v1374 = int32(65535)
	v1375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v1376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
	v1381 = v1375 - int32(base.Ui32(v1376+int32(42))>>(uint(int32(3))%32))
	if base.Ui32(v1374) <= base.Ui32(v1381) {
		goto L262
	} else {
		goto L263
	}
L262:
	;
	v1384 = v1374
	goto L264
L263:
	;
	v1384 = v1381
	goto L264
L264:
	;
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(v1384) < base.Ui32(v1385) {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	v1387 = v1384
	goto L267
L266:
	;
	v1387 = v1385
	goto L267
L267:
	;
	if base.Ui32(v1373) < base.Ui32(v1387) {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	v1389 = int32(0)
	if l1 == v1389 {
		v1628 = v1389
		goto L165
	} else {
		goto L271
	}
L269:
	;
	goto L270
L270:
	;
	if base.Ui32(v1373) < base.Ui32(v1384) {
		goto L274
	} else {
		goto L275
	}
L271:
	;
	if base.B2i32(l1 == int32(4))|base.B2i32(v1365 != v1372) == int32(0) {
		v1628 = v1389
		goto L165
	} else {
		goto L272
	}
L272:
	;
	v1398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 4, 4)))
	if v1399 != 0 {
		v1628 = v1389
		goto L165
	} else {
		goto L273
	}
L273:
	;
	goto L270
L274:
	;
	v1402 = v1373
	goto L276
L275:
	;
	v1402 = v1384
	goto L276
L276:
	;
	v1403 = int32(0)
	if l1 != int32(4) {
		v1409 = v1403
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v1410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v1414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
	if int32(14) <= v1414 {
		goto L282
	} else {
		goto L283
	}
L278:
	;
	v1406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1406)), 4, 4)))
	if v1407 != 0 {
		v1409 = v1403
		goto L277
	} else {
		goto L279
	}
L279:
	;
	v1409 = base.B2i32(base.Ui32(v1373) <= base.Ui32(v1384))
	goto L277
L280:
	;
	v1540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v1540 + v1402
	v1543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1543)), 28, 4)))
	v1546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 5820, 4)))
	if v1546 == int32(16) {
		goto L296
	} else {
		goto L297
	}
L281:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4))) = v1454
	if int32(9) <= v1454 {
		goto L286
	} else {
		goto L287
	}
L282:
	;
	v1417 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))))
	v1419 = v1417 | v1409<<(uint(v1414)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v1419)
	v1421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1422 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1421 + v1422
	v1425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1421+v1425)), 0, 1))) = uint8(v1419)
	v1428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1428 + v1422
	v1432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5817, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1428+v1432)), 0, 1))) = uint8(v1434)
	v1439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
	v1441 = int32(base.Ui32(v1409&int32(65535)) >> (uint(int32(16)-v1439) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v1441)
	v1453 = v1441
	v1454 = v1439 - int32(13)
	goto L281
L283:
	;
	goto L284
L284:
	;
	v1445 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))))
	v1447 = v1445 | v1409<<(uint(v1414)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v1447)
	v1453 = v1447
	v1454 = v1414 + int32(3)
	goto L281
L285:
	;
	v1483 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v1483)
	v1485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4))) = v1483
	v1488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1489 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1488 + v1489
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5824, 4))) = (v1485-v1489)&int32(7) + v1489
	v1499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1488+v1499)), 0, 1))) = uint8(v1402)
	v1502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1502 + v1489
	v1506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1508 = int32(8)
	v1509 = int32(base.Ui32(v1402) >> (uint(v1508) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1502+v1506)), 0, 1))) = uint8(v1509)
	v1511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1511 + v1489
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1518 = v1402 ^ int32(65535)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1511+v1515)), 0, 1))) = uint8(v1518)
	v1520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1520 + v1489
	v1524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1527 = int32(base.Ui32(v1518) >> (uint(v1508) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1520+v1524)), 0, 1))) = uint8(v1527)
	if v1402 == v1483 {
		goto L290
	} else {
		goto L291
	}
L286:
	;
	v1458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1459 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1458 + v1459
	v1462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1458+v1462)), 0, 1))) = uint8(v1453)
	v1465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1465 + v1459
	v1469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5817, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1465+v1469)), 0, 1))) = uint8(v1471)
	goto L285
L287:
	;
	goto L288
L288:
	;
	if v1454 <= int32(0) {
		goto L285
	} else {
		goto L289
	}
L289:
	;
	v1475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1475 + int32(1)
	v1479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1475+v1479)), 0, 1))) = uint8(v1453)
	goto L285
L290:
	;
	v1537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1537 + v1402
	goto L280
L291:
	;
	if v1402 == int32(0) {
		goto L290
	} else {
		goto L292
	}
L292:
	;
	v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	base.MemoryCopy(m, v1533+v1534, v1410+v1372, v1402)
	goto L290
L293:
	;
	v1587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 20, 4)))
	v1588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1543)), 16, 4)))
	if base.Ui32(v1587) < base.Ui32(v1588) {
		goto L301
	} else {
		goto L302
	}
L294:
	;
	goto L293
L295:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 5820, 4))) = v1584
	goto L294
L296:
	;
	v1549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 20, 4)))
	v1550 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 20, 4))) = v1549 + v1550
	v1553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 8, 4)))
	v1555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 5816, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549+v1553)), 0, 1))) = uint8(v1555)
	v1557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 20, 4))) = v1557 + v1550
	v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 8, 4)))
	v1563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 5817, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1557+v1561)), 0, 1))) = uint8(v1563)
	v1565 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 5816, 2))) = uint16(v1565)
	v1584 = v1565
	goto L295
L297:
	;
	goto L298
L298:
	;
	if v1546 < int32(8) {
		goto L294
	} else {
		goto L299
	}
L299:
	;
	v1570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 20, 4))) = v1570 + int32(1)
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 8, 4)))
	v1576 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 5816, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570+v1574)), 0, 1))) = uint8(v1576)
	v1578 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 5817, 1))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 5816, 2))) = uint16(v1578)
	v1580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 5820, 4)))
	v1584 = v1580 - int32(8)
	goto L295
L300:
	;
	if v1409 == int32(0) {
		goto L164
	} else {
		goto L309
	}
L301:
	;
	v1590 = v1587
	goto L303
L302:
	;
	v1590 = v1588
	goto L303
L303:
	;
	if v1590 == int32(0) {
		goto L300
	} else {
		goto L304
	}
L304:
	;
	if v1590 != 0 {
		goto L305
	} else {
		goto L306
	}
L305:
	;
	v1593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1543)), 12, 4)))
	v1594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 16, 4)))
	base.MemoryCopy(m, v1593, v1594, v1590)
	goto L307
L306:
	;
	goto L307
L307:
	;
	v1596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1543)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1543)), 12, 4))) = v1596 + v1590
	v1599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 16, 4))) = v1599 + v1590
	v1602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1543)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1543)), 20, 4))) = v1602 + v1590
	v1605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1543)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1543)), 16, 4))) = v1605 - v1590
	v1608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 20, 4))) = v1608 - v1590
	if v1590 != v1608 {
		goto L300
	} else {
		goto L308
	}
L308:
	;
	v1612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 16, 4))) = v1612
	goto L300
L309:
	;
	v1625 = int32(2)
	goto L168
}
func F_der_write_to_bio_as_pem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	v5 = int32(0)
	v11 = F_wc_DerToPemEx(m, l0, l1, v5, v5, v5, l3)
	if v11 < int32(0) {
		v33 = v5
		return v33
	} else {
		v14 = F_wolfSSL_Malloc(m, v11)
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v14 == int32(0) {
				v33 = v5
				return v33
			} else {
				v21 = F_wc_DerToPemEx(m, l0, l1, v14, v11, int32(0), l3)
				if v21 < int32(0) {
					v29 = v5
					F_wolfSSL_Free(m, v14)
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						v33 = v29
						return v33
					}
				} else {
					v25 = F_wolfSSL_BIO_write(m, l2, v14, v11)
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						if v25 == v11 {
							v29 = int32(1)
						} else {
							v29 = int32(0)
						}
						F_wolfSSL_Free(m, v14)
						v31 = m.ExcPending
						if v31 != 0 {
							return int32(0)
						} else {
							v33 = v29
							return v33
						}
					}
				}
			}
		}
	}
}
func F_dummy_2(m *base.Module, l0 int64, l1 int32) {
	return
}
func F_dynstr_append(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = F_strlen(m, l1)
	mBase = m.M
	v12 = v10 + v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v13) <= base.Ui32(v12) {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893364, 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v18 = v17 + v12
		v19 = base.I32_rem_u_s(v18, v17)
		v20 = v18 - v19
		v22 = F_my_realloc(m, v9, v20, int32(16))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			if v22 == int32(0) {
				return int32(1)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v20
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v22
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v33 = v32
				v34 = v22
				if v11 != 0 {
					base.MemoryCopy(m, v33+v34, l1, v11)
				} else {
				}
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v41 = v40 + v11
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v41
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v45 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v41)), 0, 1))) = uint8(v45)
				return v45
			}
		}
	} else {
		v33 = v10
		v34 = v9
		if v11 != 0 {
			base.MemoryCopy(m, v33+v34, l1, v11)
		} else {
		}
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v41 = v40 + v11
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v41
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v45 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v41)), 0, 1))) = uint8(v45)
		return v45
	}
}
