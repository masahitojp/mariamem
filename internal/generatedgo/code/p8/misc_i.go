package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_InitHandshakeHashesAndCopy(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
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
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	v5 = int32(-173)
	if l0 == int32(0) {
		v206 = v5
		return v206
	} else {
		if l1 == int32(0) {
			v206 = v5
			return v206
		} else {
			if l2 == int32(0) {
				v206 = v5
				return v206
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				F_Free_HS_Hashes(m, v12, l2)
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					v18 = F_wolfSSL_Malloc(m, int32(1136))
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v18
						if v18 == int32(0) {
							v206 = int32(-125)
							return v206
						} else {
							v24 = int32(0)
							base.MemoryFill(m, v18, v24, int32(1136))
							v27 = int32(360)
							v28 = l1 + v27
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v31 = v29 + v27
							v33 = int32(-173)
							if v28 == v24 {
								v41 = v33
							} else {
								if v31 == int32(0) {
									v41 = v33
								} else {
									base.MemoryCopy(m, v31, v28, int32(100))
									v41 = int32(0)
								}
							}
							if v41 != 0 {
								v206 = v41
								return v206
							} else {
								v42 = int32(460)
								v43 = l1 + v42
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v46 = v44 + v42
								v48 = int32(-173)
								if v43 == int32(0) {
									v56 = v48
								} else {
									if v46 == int32(0) {
										v56 = v48
									} else {
										base.MemoryCopy(m, v46, v43, int32(96))
										v56 = int32(0)
									}
								}
								if v56 != 0 {
									v206 = v56
									return v206
								} else {
									v57 = int32(556)
									v58 = l1 + v57
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v61 = v59 + v57
									v64 = int32(-173)
									if v58 == int32(0) {
										v96 = v64
									} else {
										if v61 == int32(0) {
											v96 = v64
										} else {
											v69 = base.AtomicFence(m)
											v71 = v61 & int32(3)
											if v71 == int32(0) {
												base.MemoryFill(m, v61, int32(0), int32(112))
											} else {
												v78 = int32(4) - v71
												if v78 != 0 {
													base.MemoryFill(m, v61, int32(0), v78)
												} else {
												}
												v81 = v61 + v78
												v82 = int32(0)
												base.MemoryFill(m, v81, v82, int32(108))
												if v71 == v82 {
												} else {
													base.MemoryFill(m, v81+int32(108), int32(0), v71)
												}
											}
											v92 = base.AtomicFence(m)
											base.MemoryCopy(m, v61, v58, int32(112))
											v96 = int32(0)
										}
									}
									if v96 != 0 {
										v206 = v96
										return v206
									} else {
										v98 = int32(672)
										v99 = l1 + v98
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										v102 = v100 + v98
										v105 = int32(-173)
										if v99 == int32(0) {
											v137 = v105
										} else {
											if v102 == int32(0) {
												v137 = v105
											} else {
												v110 = base.AtomicFence(m)
												v112 = v102 & int32(3)
												if v112 == int32(0) {
													base.MemoryFill(m, v102, int32(0), int32(224))
												} else {
													v119 = int32(4) - v112
													if v119 != 0 {
														base.MemoryFill(m, v102, int32(0), v119)
													} else {
													}
													v122 = v102 + v119
													v123 = int32(0)
													base.MemoryFill(m, v122, v123, int32(220))
													if v112 == v123 {
													} else {
														base.MemoryFill(m, v122+int32(220), int32(0), v112)
													}
												}
												v133 = base.AtomicFence(m)
												base.MemoryCopy(m, v102, v99, int32(224))
												v137 = int32(0)
											}
										}
										if v137 != 0 {
											v206 = v137
											return v206
										} else {
											v139 = int32(896)
											v140 = l1 + v139
											v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											v143 = v141 + v139
											v146 = int32(-173)
											if v140 == int32(0) {
												v178 = v146
											} else {
												if v143 == int32(0) {
													v178 = v146
												} else {
													v151 = base.AtomicFence(m)
													v153 = v143 & int32(3)
													if v153 == int32(0) {
														base.MemoryFill(m, v143, int32(0), int32(224))
													} else {
														v160 = int32(4) - v153
														if v160 != 0 {
															base.MemoryFill(m, v143, int32(0), v160)
														} else {
														}
														v163 = v143 + v160
														v164 = int32(0)
														base.MemoryFill(m, v163, v164, int32(220))
														if v153 == v164 {
														} else {
															base.MemoryFill(m, v163+int32(220), int32(0), v153)
														}
													}
													v174 = base.AtomicFence(m)
													base.MemoryCopy(m, v143, v140, int32(224))
													v178 = int32(0)
												}
											}
											if v178 != 0 {
												v206 = v178
												return v206
											} else {
												v180 = int32(0)
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1120, 4)))
												if v181 == v180 {
													v206 = v180
													return v206
												} else {
													v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1124, 4)))
													v185 = F_wolfSSL_Malloc(m, v184)
													mBase = m.M
													v186 = m.ExcPending
													if v186 != 0 {
														return int32(0)
													} else {
														v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 1120, 4))) = v185
														v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1124, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 1124, 4))) = v190
														v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1128, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 1128, 4))) = v193
														v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 1120, 4)))
														if v197 == int32(0) {
															v206 = int32(-125)
														} else {
															v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1124, 4)))
															if v200 != 0 {
																v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1120, 4)))
																base.MemoryCopy(m, v197, v201, v200)
															} else {
															}
															v206 = int32(0)
														}
														return v206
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
func F__InitHmac(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v70 int32
	_ = v70
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v78, v78__h uint64
	_, _ = v78, v78__h
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v84, v84__h uint64
	_, _ = v84, v84__h
	var v85 int32
	_ = v85
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v117, v117__h uint64
	_, _ = v117, v117__h
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	switch l1 - int32(3) {
	case 0:
		if l0 == int32(0) {
			v21 = int32(-173)
		} else {
			v12, v12__h = 0xefcdab8967452301, 0x1032547698badcfe
			base.Simd_p_v128_store(m, l0, int32(76), v12, v12__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = l2
			v16 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v16
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
			v21 = v16
		}
		v122 = v21
		if v122 != 0 {
			v125 = v122
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = l2
			v125 = int32(0)
		}
	case 1:
		if l0 == int32(0) {
			v36 = int32(-173)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = int32(-1009589776)
			v28, v28__h = 0xefcdab8967452301, 0x1032547698badcfe
			v29 = int32(76)
			base.Simd_p_v128_store(m, l0, v29, v28, v28__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = l2
			v32 = int32(0)
			base.MemoryFill(m, l0, v32, v29)
			v36 = v32
		}
		v122 = v36
		if v122 != 0 {
			v125 = v122
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = l2
			v125 = int32(0)
		}
	case 2:
		if l0 == int32(0) {
			v53 = int32(-173)
		} else {
			v41 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v41
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
			v45, v45__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
			base.Simd_p_v128_store(m, l0, int32(16), v45, v45__h)
			v48, v48__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
			base.Simd_p_v128_store(m, l0, v41, v48, v48__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l2
			v53 = v41
		}
		v122 = v53
		if v122 != 0 {
			v125 = v122
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = l2
			v125 = int32(0)
		}
	case 3:
		if l0 == int32(0) {
			v70 = int32(-173)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l2
			v59 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v59
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
			v63, v63__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
			base.Simd_p_v128_store(m, l0, int32(16), v63, v63__h)
			v66, v66__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
			base.Simd_p_v128_store(m, l0, v59, v66, v66__h)
			v70 = v59
		}
		v122 = v70
		if v122 != 0 {
			v125 = v122
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = l2
			v125 = int32(0)
		}
	case 4:
		if l0 == int32(0) {
			v94 = int32(-173)
		} else {
			v75, v75__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
			base.Simd_p_v128_store(m, l0, int32(48), v75, v75__h)
			v78, v78__h = 0x67332667ffc00b31, 0x8eb44a8768581511
			base.Simd_p_v128_store(m, l0, int32(32), v78, v78__h)
			v81, v81__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
			base.Simd_p_v128_store(m, l0, int32(16), v81, v81__h)
			v84, v84__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
			v85 = int32(0)
			base.Simd_p_v128_store(m, l0, v85, v84, v84__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v85
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = l2
			v90, v90__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l0, int32(200), v90, v90__h)
			v94 = v85
		}
		v122 = v94
		if v122 != 0 {
			v125 = v122
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = l2
			v125 = int32(0)
		}
	case 5:
		if l0 == int32(0) {
			v121 = int32(-173)
		} else {
			v101 = int32(0)
			base.MemoryFill(m, l0-int32(-64), v101, int32(160))
			v104, v104__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
			base.Simd_p_v128_store(m, l0, int32(48), v104, v104__h)
			v107, v107__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
			base.Simd_p_v128_store(m, l0, int32(32), v107, v107__h)
			v110, v110__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
			base.Simd_p_v128_store(m, l0, int32(16), v110, v110__h)
			v113, v113__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
			base.Simd_p_v128_store(m, l0, v101, v113, v113__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = l2
			v117, v117__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l0, int32(200), v117, v117__h)
			v121 = v101
		}
		v122 = v121
		if v122 != 0 {
			v125 = v122
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = l2
			v125 = int32(0)
		}
	default:
		v125 = int32(-173)
	}
	return v125
}
func F___isdigit_l(m *base.Module, l0 int32) int32 {
	return base.B2i32(base.Ui32(l0-int32(48)) < base.Ui32(int32(10)))
}
func F___iswlower_l(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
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
	var v81 int32
	_ = v81
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v117 int32
	_ = v117
	v2 = int32(1)
	if base.Ui32(int32(131071)) < base.Ui32(l0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return base.B2i32(v117 != l0)
L2:
	;
	v117 = l0
	goto L1
L3:
	;
	v12 = int32(255)
	v13 = l0 & v12
	v14 = int32(3)
	v15 = base.I32_div_u_s(v13, v14)
	v21 = int32(2)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((l0-v15*v14)&v12<<(uint(v21)%32))), 16487136, 4)))
	v24 = int32(8)
	v25 = int32(base.Ui32(l0) >> (uint(v24) % 32))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16488512, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26*int32(86)+v15)), 16488512, 1))))
	v35 = base.I32_rem_u_s(int32(base.Ui32(v23*v30)>>(uint(int32(11))%32)), int32(6))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16491184, 1))))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v35+v36)<<(uint(v21)%32))), 16487152, 4)))
	v42 = v40 >> (uint(v24) % 32)
	v44 = v40 & v12
	if base.Ui32(v44) <= base.Ui32(int32(1)) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v117 = v42&(int32(0)-(v2^v44)) + l0
	goto L1
L5:
	;
	goto L6
L6:
	;
	v53 = v42 & int32(255)
	if v53 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v60 = v53
	v61 = int32(base.Ui32(v42) >> (uint(int32(8)) % 32))
	goto L8
L8:
	;
	v67 = int32(1)
	v68 = int32(base.Ui32(v60) >> (uint(v67) % 32))
	v69 = v68 + v61
	v71 = v69 << (uint(v67) % 32)
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16488112, 1))))
	if v72 == v13 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L2
L10:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(16488112))), 1, 1))))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76<<(uint(int32(2))%32))), 16487152, 4)))
	v81 = v79 & int32(255)
	if base.Ui32(v81) <= base.Ui32(int32(1)) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v95 = base.B2i32(base.Ui32(v13) < base.Ui32(v72))
	if base.Ui32(v13) < base.Ui32(v72) {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	v117 = (int32(0)-(v2^v81))&(v79>>(uint(int32(8))%32)) + l0
	goto L1
L14:
	;
	goto L15
L15:
	;
	goto L16
L16:
	;
	goto L18
L18:
	;
	v117 = int32(-1) + l0
	goto L1
L19:
	;
	v96 = v61
	goto L21
L20:
	;
	v96 = v69
	goto L21
L21:
	;
	if base.Ui32(v13) < base.Ui32(v72) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v98 = v68
	goto L24
L23:
	;
	v98 = v60 - v68
	goto L24
L24:
	;
	if v98 != 0 {
		v60 = v98
		v61 = v96
		goto L8
	} else {
		goto L25
	}
L25:
	;
	goto L9
}
func F_inflate_table(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v74 int32
	_ = v74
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
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v135 int32
	_ = v135
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v341 int32
	_ = v341
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v556 int32
	_ = v556
	var v561 int32
	_ = v561
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v606 int32
	_ = v606
	var v612 int32
	_ = v612
	var v627 int32
	_ = v627
	var v648 int32
	_ = v648
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v691 int32
	_ = v691
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v750 int32
	_ = v750
	var v755 int32
	_ = v755
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v773 int32
	_ = v773
	var v786 int32
	_ = v786
	var v789 int32
	_ = v789
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v869 int32
	_ = v869
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v900 int32
	_ = v900
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v925 int32
	_ = v925
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v944 int32
	_ = v944
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v973 int32
	_ = v973
	var v976 int32
	_ = v976
	var v982 int32
	_ = v982
	var v987 int32
	_ = v987
	var v998 int32
	_ = v998
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1027 int32
	_ = v1027
	var v1030 int32
	_ = v1030
	var v1034 int32
	_ = v1034
	var v1037 int32
	_ = v1037
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1045 int32
	_ = v1045
	var v1048 int32
	_ = v1048
	var v1067 int32
	_ = v1067
	var v1090 int32
	_ = v1090
	v7 = int32(0)
	v29, v29__h = 0x0, 0x0
	v30 = m.G0
	v32 = v30 + int32(-64)
	base.Simd_p_v128_store(m, v32, int32(32), v29, v29__h)
	base.Simd_p_v128_store(m, v32, int32(48), v29, v29__h)
	if l2 != 0 {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	return v1090
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v1067
	v1090 = int32(0)
	goto L1
L3:
	;
	v417 = int32(-1)
	v418 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 34, 2))))
	if base.Ui32(int32(2)) < base.Ui32(v418) {
		v1090 = v417
		goto L1
	} else {
		goto L74
	}
L4:
	;
	if base.Ui32(v317) < base.Ui32(v320) {
		goto L63
	} else {
		goto L64
	}
L5:
	;
	v266 = int32(0)
	v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 60, 2))))
	if v267 != 0 {
		goto L21
	} else {
		goto L22
	}
L6:
	;
	v39 = l2 & int32(3)
	if base.Ui32(int32(4)) <= base.Ui32(l2) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v265 = v235
	goto L5
L9:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v231 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 62, 2))))
	if v231 == int32(0) {
		v265 = v230
		goto L5
	} else {
		goto L20
	}
L10:
	;
	v50 = l1
	v53 = v7
	goto L13
L11:
	;
	v135 = v7
	goto L12
L12:
	;
	v164 = l1 + v135<<(uint(int32(1))%32)
	v170 = v39
	goto L17
L13:
	;
	v74 = v30 + int32(-32)
	v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
	v76 = int32(1)
	v78 = v74 + v75<<(uint(v76)%32)
	v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))))
	v81 = v79 + v76
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))) = uint16(v81)
	v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(2))), 0, 2))))
	v90 = v74 + v87<<(uint(v76)%32)
	v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 2))))
	v93 = v91 + v76
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 2))) = uint16(v93)
	v97 = int32(4)
	v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v97)), 0, 2))))
	v102 = v74 + v99<<(uint(v76)%32)
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))))
	v105 = v103 + v76
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))) = uint16(v105)
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(6))), 0, 2))))
	v114 = v74 + v111<<(uint(v76)%32)
	v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
	v117 = v115 + v76
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))) = uint16(v117)
	v122 = v53 + v97
	if l2&int32(-4) != v122 {
		v50 = v50 + int32(8)
		v53 = v122
		goto L13
	} else {
		goto L15
	}
L14:
	;
	if v39 == int32(0) {
		goto L9
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	v135 = v122
	goto L12
L17:
	;
	v189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 2))))
	v190 = int32(1)
	v192 = v30 + int32(-32) + v189<<(uint(v190)%32)
	v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 2))))
	v195 = v193 + v190
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 2))) = uint16(v195)
	v200 = v170 - v190
	if v200 != 0 {
		v164 = v164 + int32(2)
		v170 = v200
		goto L17
	} else {
		goto L19
	}
L18:
	;
	goto L9
L19:
	;
	goto L18
L20:
	;
	v317 = v230
	v320 = int32(15)
	v322 = v231
	goto L4
L21:
	;
	v317 = v265
	v320 = int32(14)
	v322 = v266
	goto L4
L22:
	;
	goto L23
L23:
	;
	v269 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 58, 2))))
	if v269 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v317 = v265
	v320 = int32(13)
	v322 = v266
	goto L4
L25:
	;
	goto L26
L26:
	;
	v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 56, 2))))
	if v271 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v317 = v265
	v320 = int32(12)
	v322 = v266
	goto L4
L28:
	;
	goto L29
L29:
	;
	v273 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 54, 2))))
	if v273 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v317 = v265
	v320 = int32(11)
	v322 = v266
	goto L4
L31:
	;
	goto L32
L32:
	;
	v275 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 52, 2))))
	if v275 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v317 = v265
	v320 = int32(10)
	v322 = v266
	goto L4
L34:
	;
	goto L35
L35:
	;
	v277 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 50, 2))))
	if v277 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v317 = v265
	v320 = int32(9)
	v322 = v266
	goto L4
L37:
	;
	goto L38
L38:
	;
	v279 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 48, 2))))
	if v279 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v317 = v265
	v320 = int32(8)
	v322 = v266
	goto L4
L40:
	;
	goto L41
L41:
	;
	v281 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 46, 2))))
	if v281 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v317 = v265
	v320 = int32(7)
	v322 = v266
	goto L4
L43:
	;
	goto L44
L44:
	;
	v283 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 44, 2))))
	if v283 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v317 = v265
	v320 = int32(6)
	v322 = v266
	goto L4
L46:
	;
	goto L47
L47:
	;
	v285 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 42, 2))))
	if v285 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v317 = v265
	v320 = int32(5)
	v322 = v266
	goto L4
L49:
	;
	goto L50
L50:
	;
	v287 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 2))))
	if v287 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v317 = v265
	v320 = int32(4)
	v322 = v266
	goto L4
L52:
	;
	goto L53
L53:
	;
	v289 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 38, 2))))
	if v289 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v317 = v265
	v320 = int32(3)
	v322 = v266
	goto L4
L55:
	;
	goto L56
L56:
	;
	v291 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 36, 2))))
	if v291 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v317 = v265
	v320 = int32(2)
	v322 = v266
	goto L4
L58:
	;
	goto L59
L59:
	;
	v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 34, 2))))
	if v293 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v294 = int32(1)
	v396 = v294
	v398 = v266
	v399 = v294
	v401 = v294
	v416 = int32(0)
	goto L3
L61:
	;
	goto L62
L62:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v299 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v298 + v299
	v302 = int32(320)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4))) = v302
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v304 + v299
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4))) = v302
	v1067 = int32(1)
	goto L2
L63:
	;
	v341 = v317
	goto L65
L64:
	;
	v341 = v320
	goto L65
L65:
	;
	v353 = v30 + int32(-32) | int32(2)
	v359 = int32(1)
	goto L67
L66:
	;
	if base.Ui32(v383) < base.Ui32(v341) {
		goto L71
	} else {
		goto L72
	}
L67:
	;
	v376 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 2))))
	if v376 != 0 {
		v383 = v359
		goto L66
	} else {
		goto L69
	}
L68:
	;
	v383 = v320
	goto L66
L69:
	;
	v380 = v359 + int32(1)
	if v320 != v380 {
		v353 = v353 + int32(2)
		v359 = v380
		goto L67
	} else {
		goto L70
	}
L70:
	;
	goto L68
L71:
	;
	v385 = v341
	goto L73
L72:
	;
	v385 = v383
	goto L73
L73:
	;
	v396 = v320
	v398 = v322
	v399 = v383
	v401 = v385
	v416 = int32(1)
	goto L3
L74:
	;
	v427 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 36, 2))))
	v428 = (int32(4)-v418<<(uint(int32(1))%32))&int32(65534) - v427
	if v428 < int32(0) {
		v1090 = v417
		goto L1
	} else {
		goto L75
	}
L75:
	;
	v433 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 38, 2))))
	v434 = v428<<(uint(int32(1))%32) - v433
	if v434 < int32(0) {
		v1090 = v417
		goto L1
	} else {
		goto L76
	}
L76:
	;
	v439 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 2))))
	v440 = v434<<(uint(int32(1))%32) - v439
	if v440 < int32(0) {
		v1090 = v417
		goto L1
	} else {
		goto L77
	}
L77:
	;
	v445 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 42, 2))))
	v446 = v440<<(uint(int32(1))%32) - v445
	if v446 < int32(0) {
		v1090 = v417
		goto L1
	} else {
		goto L78
	}
L78:
	;
	v451 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 44, 2))))
	v452 = v446<<(uint(int32(1))%32) - v451
	if v452 < int32(0) {
		v1090 = v417
		goto L1
	} else {
		goto L79
	}
L79:
	;
	v457 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 46, 2))))
	v458 = v452<<(uint(int32(1))%32) - v457
	if v458 < int32(0) {
		v1090 = v417
		goto L1
	} else {
		goto L80
	}
L80:
	;
	v463 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 48, 2))))
	v464 = v458<<(uint(int32(1))%32) - v463
	if v464 < int32(0) {
		v1090 = v417
		goto L1
	} else {
		goto L81
	}
L81:
	;
	v469 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 50, 2))))
	v470 = v464<<(uint(int32(1))%32) - v469
	if v470 < int32(0) {
		v1090 = v417
		goto L1
	} else {
		goto L82
	}
L82:
	;
	v475 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 52, 2))))
	v476 = v470<<(uint(int32(1))%32) - v475
	if v476 < int32(0) {
		v1090 = v417
		goto L1
	} else {
		goto L83
	}
L83:
	;
	v481 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 54, 2))))
	v482 = v476<<(uint(int32(1))%32) - v481
	if v482 < int32(0) {
		v1090 = v417
		goto L1
	} else {
		goto L84
	}
L84:
	;
	v487 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 56, 2))))
	v488 = v482<<(uint(int32(1))%32) - v487
	if v488 < int32(0) {
		v1090 = v417
		goto L1
	} else {
		goto L85
	}
L85:
	;
	v493 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 58, 2))))
	v494 = v488<<(uint(int32(1))%32) - v493
	if v494 < int32(0) {
		v1090 = v417
		goto L1
	} else {
		goto L86
	}
L86:
	;
	v499 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 60, 2))))
	v500 = v494<<(uint(int32(1))%32) - v499
	if v500 < int32(0) {
		v1090 = v417
		goto L1
	} else {
		goto L87
	}
L87:
	;
	v504 = v500 << (uint(int32(1)) % 32)
	if base.Ui32(v504) < base.Ui32(v398) {
		v1090 = v417
		goto L1
	} else {
		goto L88
	}
L88:
	;
	v507 = int32(0)
	if base.B2i32(l0 == v507)|v416 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v511 = base.B2i32(v504 != v398)
	goto L91
L90:
	;
	v511 = v507
	goto L91
L91:
	;
	if v511 != 0 {
		v1090 = v417
		goto L1
	} else {
		goto L92
	}
L92:
	;
	v512 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2, 2))) = uint16(v512)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 2))) = uint16(v418)
	v516 = v418 + v427
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 6, 2))) = uint16(v516)
	v518 = v516 + v433
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 2))) = uint16(v518)
	v520 = v518 + v439
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 2))) = uint16(v520)
	v522 = v520 + v445
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 2))) = uint16(v522)
	v524 = v522 + v451
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 14, 2))) = uint16(v524)
	v526 = v524 + v457
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 2))) = uint16(v526)
	v528 = v526 + v463
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 18, 2))) = uint16(v528)
	v530 = v528 + v469
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 2))) = uint16(v530)
	v532 = v530 + v475
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 22, 2))) = uint16(v532)
	v534 = v532 + v481
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 2))) = uint16(v534)
	v536 = v534 + v487
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 26, 2))) = uint16(v536)
	v538 = v536 + v493
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 2))) = uint16(v538)
	v540 = v538 + v499
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 30, 2))) = uint16(v540)
	if l2 == v512 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v691 = int32(0)
	switch l0 {
	case 0:
		goto L112
	case 1:
		goto L111
	case 2:
		goto L110
	default:
		v711 = v691
		v712 = v691
		v713 = v691
		v714 = v691
		v715 = v691
		goto L109
	}
L94:
	;
	if l2 != int32(1) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v556 = l1
	v561 = v512
	goto L98
L96:
	;
	v627 = v512
	goto L97
L97:
	;
	v648 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v627<<(uint(int32(1))%32))), 0, 2))))
	if v648 == int32(0) {
		goto L93
	} else {
		goto L108
	}
L98:
	;
	v579 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 2))))
	if v579 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	if l2&int32(1) == int32(0) {
		goto L93
	} else {
		goto L107
	}
L100:
	;
	v580 = int32(1)
	v582 = v32 + v579<<(uint(v580)%32)
	v583 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 0, 2))))
	v585 = v583 + v580
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 0, 2))) = uint16(v585)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v583<<(uint(v580)%32))), 0, 2))) = uint16(v561)
	goto L102
L101:
	;
	goto L102
L102:
	;
	v594 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556+int32(2))), 0, 2))))
	if v594 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v595 = int32(1)
	v597 = v32 + v594<<(uint(v595)%32)
	v598 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 2))))
	v600 = v598 + v595
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 2))) = uint16(v600)
	v606 = v561 + v595
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v598<<(uint(v595)%32))), 0, 2))) = uint16(v606)
	goto L105
L104:
	;
	goto L105
L105:
	;
	v612 = v561 + int32(2)
	if l2&int32(-2) != v612 {
		v556 = v556 + int32(4)
		v561 = v612
		goto L98
	} else {
		goto L106
	}
L106:
	;
	goto L99
L107:
	;
	v627 = v612
	goto L97
L108:
	;
	v651 = int32(1)
	v653 = v32 + v648<<(uint(v651)%32)
	v654 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 2))))
	v656 = v654 + v651
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 2))) = uint16(v656)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v654<<(uint(v651)%32))), 0, 2))) = uint16(v627)
	goto L93
L109:
	;
	v716 = int32(1)
	v717 = v716 << (uint(v401) % 32)
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v721 = int32(0)
	v736 = v721
	v737 = v399
	v738 = v401
	v740 = v721
	v742 = v721
	v743 = v720
	v746 = v717
	v750 = int32(-1)
	goto L115
L110:
	;
	if base.Ui32(int32(9)) < base.Ui32(v401) {
		v1090 = int32(1)
		goto L1
	} else {
		goto L114
	}
L111:
	;
	if base.Ui32(int32(9)) < base.Ui32(v401) {
		v1090 = int32(1)
		goto L1
	} else {
		goto L113
	}
L112:
	;
	v711 = int32(20)
	v712 = v691
	v713 = v691
	v714 = v691
	v715 = v691
	goto L109
L113:
	;
	v711 = int32(257)
	v712 = int32(16063984)
	v713 = int32(16064048)
	v714 = int32(1)
	v715 = v691
	goto L109
L114:
	;
	v711 = v691
	v712 = int32(16064112)
	v713 = int32(16064176)
	v714 = v691
	v715 = int32(1)
	goto L109
L115:
	;
	v755 = int32(1) << (uint(v738) % 32)
	v767 = v736
	v768 = v737
	v773 = v742
	goto L118
L116:
	;
	if v907 != 0 {
		goto L155
	} else {
		goto L156
	}
L117:
	;
	goto L116
L118:
	;
	v786 = int32(1)
	v789 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v773<<(uint(v786)%32))), 0, 2))))
	if base.Ui32(v789+v786) < base.Ui32(v711) {
		v803 = v789
		v805 = int32(0)
		goto L120
	} else {
		goto L121
	}
L119:
	;
	if v740 != 0 {
		goto L140
	} else {
		goto L141
	}
L120:
	;
	v807 = int32(2)
	v810 = v768 - v740
	v811 = int32(-1) << (uint(v810) % 32)
	v825 = v743 + (int32(base.Ui32(v767)>>(uint(v740)%32))<<(uint(v807)%32) + (v755+v811)<<(uint(v807)%32))
	v827 = v755
	goto L125
L121:
	;
	if base.Ui32(v789) < base.Ui32(v711) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v803 = int32(0)
	v805 = int32(96)
	goto L120
L123:
	;
	goto L124
L124:
	;
	v798 = (v789 - v711) << (uint(int32(1)) % 32)
	v800 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712+v798)), 0, 2))))
	v802 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798+v713)), 0, 1))))
	v803 = v800
	v805 = v802
	goto L120
L125:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 0, 1))) = uint8(v805)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825+int32(2))), 0, 2))) = uint16(v803)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825+int32(1))), 0, 1))) = uint8(v810)
	v856 = v811 + v827
	if v856 != 0 {
		v825 = v825 + v811<<(uint(v807)%32)
		v827 = v856
		goto L125
	} else {
		goto L127
	}
L126:
	;
	v857 = int32(1)
	v869 = v857 << (uint(v768-v857) % 32)
	goto L128
L127:
	;
	goto L126
L128:
	;
	if v869&v767 != 0 {
		v869 = int32(base.Ui32(v869) >> (uint(int32(1)) % 32))
		goto L128
	} else {
		goto L130
	}
L129:
	;
	v895 = int32(1)
	v897 = v30 + int32(-32) + v768<<(uint(v895)%32)
	v898 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 2))))
	v900 = v898 - v895
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 2))) = uint16(v900)
	if v869 != 0 {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	goto L129
L131:
	;
	v907 = (v869-v895)&v767 + v869
	goto L133
L132:
	;
	v907 = int32(0)
	goto L133
L133:
	;
	v909 = v773 + int32(1)
	if v900&int32(65535) == int32(0) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	if v396 == v768 {
		goto L117
	} else {
		goto L137
	}
L135:
	;
	v923 = v768
	goto L136
L136:
	;
	if base.Ui32(v923) <= base.Ui32(v401) {
		v767 = v907
		v768 = v923
		v773 = v909
		goto L118
	} else {
		goto L138
	}
L137:
	;
	v915 = int32(1)
	v918 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v909<<(uint(v915)%32))), 0, 2))))
	v922 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v918<<(uint(v915)%32))), 0, 2))))
	v923 = v922
	goto L136
L138:
	;
	v925 = v907 & (v717 - v716)
	if v925 == v750 {
		v767 = v907
		v768 = v923
		v773 = v909
		goto L118
	} else {
		goto L139
	}
L139:
	;
	goto L119
L140:
	;
	v928 = v740
	goto L142
L141:
	;
	v928 = v401
	goto L142
L142:
	;
	v929 = v923 - v928
	v930 = int32(1) << (uint(v929) % 32)
	if base.Ui32(v923) < base.Ui32(v396) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v938 = v923
	v940 = v930
	v944 = v30 + int32(-32) + v923<<(uint(int32(1))%32)
	goto L147
L144:
	;
	v987 = v930
	v998 = v929
	goto L145
L145:
	;
	v1014 = int32(1)
	v1015 = v987 + v746
	if v714&base.B2i32(base.Ui32(int32(852)) < base.Ui32(v1015)) != 0 {
		v1090 = v1014
		goto L1
	} else {
		goto L153
	}
L146:
	;
	v987 = int32(1) << (uint(v982) % 32)
	v998 = v982
	goto L145
L147:
	;
	v967 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 0, 2))))
	v968 = v940 - v967
	if int32(0) < v968 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	v982 = v938 - v928
	goto L146
L149:
	;
	v973 = int32(1)
	v976 = v938 + v973
	if base.Ui32(v976) < base.Ui32(v396) {
		v938 = v976
		v940 = v968 << (uint(v973) % 32)
		v944 = v944 + int32(2)
		goto L147
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	goto L148
L152:
	;
	v982 = v396 - v928
	goto L146
L153:
	;
	if v715&base.B2i32(base.Ui32(int32(592)) < base.Ui32(v1015)) != 0 {
		v1090 = v1014
		goto L1
	} else {
		goto L154
	}
L154:
	;
	v1022 = int32(2)
	v1023 = v925 << (uint(v1022) % 32)
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023+v1024)), 0, 1))) = uint8(v998)
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027+v1023)), 1, 1))) = uint8(v401)
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v1034 = v743 + v755<<(uint(v1022)%32)
	v1037 = int32(base.Ui32(v1034-v1030) >> (uint(v1022) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030+v1023)), 2, 2))) = uint16(v1037)
	v736 = v907
	v737 = v923
	v738 = v998
	v740 = v928
	v742 = v909
	v743 = v1034
	v746 = v1015
	v750 = v925
	goto L115
L155:
	;
	v1041 = v743 + v907<<(uint(int32(2))%32)
	v1042 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 2, 2))) = uint16(v1042)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 1, 1))) = uint8(v810)
	v1045 = int32(64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 0, 1))) = uint8(v1045)
	goto L157
L156:
	;
	goto L157
L157:
	;
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v1048 + v746<<(uint(int32(2))%32)
	v1067 = v401
	goto L2
}
func F_init_slave_io_cache(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v7 = F_my_malloc(m, v5, int32(0))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		if v7 == int32(0) {
			return
		} else {
			base.MemoryCopy(m, l1, l0, int32(160))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v7
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if v14 != 0 {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				base.MemoryCopy(m, v7, v15, v14)
			} else {
			}
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v17 + (v18 - v19)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v17 + (v23 - v24)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			if v28 != 0 {
				v31 = v28
				for {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 128, 4)))
					if v33 != l0 {
						v31 = v33
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 128, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = l0
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = l1
				return
			}
		}
	}
}
func F_initialize_variables_for_repair(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v55 int64
	_ = v55
	var v60 int64
	_ = v60
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v217 int32
	_ = v217
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int64
	_ = v291
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v305 int64
	_ = v305
	var v306 int32
	_ = v306
	var v307 int64
	_ = v307
	var v308 int64
	_ = v308
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v319 int64
	_ = v319
	var v320 int64
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v326 int64
	_ = v326
	var v329 int64
	_ = v329
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int64
	_ = v339
	var v341 int64
	_ = v341
	var v343 int32
	_ = v343
	var v344 int64
	_ = v344
	var v346 int64
	_ = v346
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v354 int64
	_ = v354
	var v356 int64
	_ = v356
	var v359 int64
	_ = v359
	var v362 int64
	_ = v362
	var v364 int64
	_ = v364
	var v365 int64
	_ = v365
	var v369 int32
	_ = v369
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int64
	_ = v383
	var v385 int32
	_ = v385
	var v387 int64
	_ = v387
	var v389 int64
	_ = v389
	var v391 int64
	_ = v391
	var v394 int64
	_ = v394
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v445 int32
	_ = v445
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int64
	_ = v455
	var v458, v458__h uint64
	_, _ = v458, v458__h
	var v462, v462__h uint64
	_, _ = v462, v462__h
	var v466, v466__h uint64
	_, _ = v466, v466__h
	var v469 int64
	_ = v469
	var v470 int32
	_ = v470
	var v473 int64
	_ = v473
	var v485 int32
	_ = v485
	v8 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(2160)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	base.MemoryFill(m, l1, v8, int32(184))
	base.MemoryFill(m, l2, v8, int32(1264))
	base.MemoryFill(m, l3+int32(808), v8, int32(160))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1480, 4)))
	if v28 == int32(4) {
		F__ma_check_print_error(m, l0, int32(8797893), int32(0))
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			v485 = int32(1)
			m.G0 = v14 + int32(2160)
			return v485
		}
	} else {
		base.MemoryCopy(m, l5, v16, int32(2152))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1640, 4)))
		if v40 != 0 {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1144, 4)))
			m.T0[v40].(func(*base.Module, int32))(m, v41)
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8)))
				v46 = v44 | int64(131072)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8))) = v46
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1356, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = int32(0)
				if v48&int32(36) != 0 {
					v55 = v44 | int64(131080)
				} else {
					v55 = v46
				}
				if l4 != 0 {
					v60 = v55 | int64(32768)
				} else {
					v60 = v55 & int64(4294934527)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8))) = v60
				v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 288, 8)))
				v63 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100864, 1))) = uint8(v63)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 8))) = v62
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100858, 1))) = uint8(v63)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100860, 1))) = uint8(v63)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100812, 4))) = v63
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1228, 1))) = uint8(base.B2i32(l4 == v63))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 548, 4))) = l1
				v76 = int32(1)
				v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 1))))
				v81 = int32(base.Ui32(v77)>>(uint(int32(3))%32)) & v76
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1230, 1))) = uint8(v81)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4))) = l3
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1480, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = v87
				if v87 != int32(2) {
				} else {
					v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
					if v91&int32(4) == int32(0) {
					} else {
						v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 23, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = v96
						v99 = v14 + int32(8)
						base.MemoryCopy(m, v99, v86, int32(2152))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1364, 4))) = int32(-5)
						v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 31, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 30, 1))) = uint8(v104)
						v110 = int32(1287)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1308, 4))) = v110
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1304, 4))) = v110
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1272, 4))) = int32(1288)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1264, 4))) = int32(1289)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1260, 4))) = int32(1290)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1256, 4))) = int32(1291)
						v122 = int32(1292)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1252, 4))) = v122
						v124 = int32(1293)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1244, 4))) = v124
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1236, 4))) = v122
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1232, 4))) = v124
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1228, 4))) = int32(1294)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1224, 4))) = int32(1295)
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1480, 4)))
						switch v134 {
						case 0:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1284, 4))) = int32(1311)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1280, 4))) = int32(1312)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1248, 4))) = int32(1313)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1240, 4))) = int32(1314)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1276, 4))) = int32(1315)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1308, 4))) = int32(1316)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1304, 4))) = int32(1317)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1300, 4))) = int32(1318)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1268, 4))) = int32(1319)
							v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 23, 1))))
							if v199 != 0 {
								v206 = int32(1301)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 4))) = v206
								v270 = v206
							} else {
								v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1357, 1))))
								if v200&int32(4) != 0 {
									v206 = int32(1301)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 4))) = v206
									v270 = v206
								} else {
									v203 = int32(1300)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 4))) = v203
									v270 = v203
								}
							}
						case 1:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1300, 4))) = int32(1302)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1284, 4))) = int32(1303)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1280, 4))) = int32(1304)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1248, 4))) = int32(1305)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1240, 4))) = int32(1306)
							v167 = int32(1301)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1292, 4))) = v167
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 4))) = v167
							v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 900, 4)))
							if v172 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1268, 4))) = int32(1307)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1276, 4))) = int32(1308)
								v270 = v167
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1276, 4))) = int32(1309)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1268, 4))) = int32(1310)
								v270 = v167
							}
						case 2:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1248, 4))) = int32(1296)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1240, 4))) = int32(1297)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1228, 4))) = int32(1298)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1224, 4))) = int32(1299)
							v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 23, 1))))
							if v144 == int32(0) {
								v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1357, 1))))
								if v148&int32(4) == int32(0) {
									v154 = int32(1300)
								} else {
									v154 = int32(1301)
								}
							} else {
								v154 = int32(1301)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1292, 4))) = v154
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 4))) = v154
							v270 = v154
						case 3:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1272, 4))) = int32(1326)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1264, 4))) = int32(1327)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1236, 4))) = int32(1328)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1232, 4))) = int32(1329)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1228, 4))) = int32(1330)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1224, 4))) = int32(1331)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1252, 4))) = int32(1332)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1244, 4))) = int32(1333)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1260, 4))) = int32(1334)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1256, 4))) = int32(1335)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1248, 4))) = int32(1336)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1284, 4))) = int32(1337)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1280, 4))) = int32(1338)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1240, 4))) = int32(1339)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1276, 4))) = int32(1340)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1300, 4))) = int32(1341)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1268, 4))) = int32(1342)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1308, 4))) = int32(1343)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1304, 4))) = int32(1344)
							v265 = int32(1301)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 4))) = v265
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1292, 4))) = int32(0)
							v270 = v265
						case 4:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1280, 4))) = int32(1320)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1248, 4))) = int32(1321)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1240, 4))) = int32(1322)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1276, 4))) = int32(1323)
							v217 = int32(1324)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1308, 4))) = v217
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1268, 4))) = int32(1325)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1304, 4))) = v217
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1300, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1284, 8))) = int64(0)
							v270 = int32(0)
						default:
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 4)))
							v270 = v135
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1320, 4))) = int32(1210)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1316, 4))) = int32(1211)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1296, 4))) = v270
						if v134 == int32(2) {
						} else {
							v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1356, 4)))
							if v278&int32(32) != 0 {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 8))) = int64(0)
							}
						}
						v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1288, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1280, 4))) = v283
					}
				}
				v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1480, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4))) = v285
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1032, 4))) = int32(1025)
				v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 776, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 932, 4))) = v289
				v291 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8)))
				v296 = F_protect_against_repair_crash(m, l3, l0, base.B2i32(v291&int64(64) == int64(0)))
				mBase = m.M
				v297 = m.ExcPending
				if v297 != 0 {
					return int32(0)
				} else {
					if v296 != 0 {
						v485 = v76
						m.G0 = v14 + int32(2160)
						return v485
					} else {
						v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1538, 1))))
						if v298 == int32(0) {
							v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 776, 4)))
							v305 = F_my_seek(m, v301, int64(0), int32(2), int32(0))
							mBase = m.M
							v306 = m.ExcPending
							if v306 != 0 {
								return int32(0)
							} else {
								v308 = v305
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8))) = v308
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101576, 8))) = v308
								v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 1))))
								if v311&int32(64) == int32(0) {
									v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
									if v316 != int32(2) {
										v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
										v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 844, 4)))
										v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 852, 4)))
										if base.Ui32(v322) < base.Ui32(v321) {
											v324 = v321
										} else {
											v324 = v322
										}
										v326 = base.I64_div_u_s(v320, base.I64_extend_i32_u(v324))
										v329 = v326
									} else {
										v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
										v329 = v319
									}
								} else {
									v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
									v329 = v319
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8))) = v329
								v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2810, 1))))
								if v332&int32(8) != 0 {
									v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 892, 4)))
									v336 = v335
								} else {
									v336 = int32(1)
								}
								v339 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2848, 8)))
								v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
								v343 = base.I32_div_u_s(int32(429496729), v336)
								v344 = base.I64_extend_i32_u(v343)
								if base.Ui64(v341) < base.Ui64(v344) {
									v346 = v341
								} else {
									v346 = v344
								}
								v350 = v336 * base.I32_wrap_i64(v346) << (uint(int32(3)) % 32)
								if base.Ui32(v350) <= base.Ui32(int32(65536)) {
									v353 = int32(65536)
								} else {
									v353 = v350
								}
								v354 = base.I64_extend_i32_u(v353)
								if base.Ui64(v339) < base.Ui64(v354) {
									v356 = v339
								} else {
									v356 = v354
								}
								if base.Ui64(v356) <= base.Ui64(int64(16352)) {
									v359 = int64(16352)
								} else {
									v359 = v356
								}
								if base.Ui64(int64(1073741824)) <= base.Ui64(v359) {
									v362 = int64(1073741824)
								} else {
									v362 = v359
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2840, 8))) = v362
								v364 = int64(0)
								v365 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2816, 8)))
								if v365 == v364 {
									v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542976, 0, 4)))
									if int32(base.Ui32(v369^int32(-1))>>(uint(int32(31))%32)) != 0 {
										v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998436, 0, 4)))
										if v376 == int32(0) {
											v387 = int64(0)
										} else {
											v380 = int32(18999032)
											v381 = F___pthread_mutex_lock(m, v380)
											mBase = m.M
											v383 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998904, 0, 8)))
											v385 = F___pthread_mutex_unlock(m, v380)
											mBase = m.M
											v387 = v383
										}
										v389 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999184, 0, 8)))
										if base.Ui64(v389) < base.Ui64(v387) {
											v391 = v387
										} else {
											v391 = v389
										}
										v394 = v391
									} else {
										v394 = v364
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2816, 8))) = v394
								} else {
								}
								v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 992, 1))))
								if v400 != 0 {
									v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
									if v401 != 0 {
										v407 = v401
									} else {
										v402 = int32(27394024)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v402
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8))) = int64(0)
										v407 = v402
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 64, 8))) = int64(-1)
								} else {
								}
								v411 = int32(0)
								v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 1544, 1))))
								if v419 != 0 {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 1539, 1))) = uint8(v411)
									v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1156, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1156, 4))) = int32(13)
									v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 1472, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1016, 4))) = v427
									v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 940, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1020, 4))) = v429
									v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1120, 1))))
									if v435 != 0 {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1016, 4))) = v427 + int32(6)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1020, 4))) = v429 | int32(1)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1156, 4))) = v421
									v445 = int32(24) + v418
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 80, 4))) = v445
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v445
								} else {
								}
								v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
								v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 72, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 48, 8))) = v455
								v458, v458__h, v462, v462__h, v466, v466__h = base.Simd_p_fx799(m, v454, v453)
								v469 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
								v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1480, 4)))
								if v470 == int32(3) {
									v473 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1464, 4))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8))) = (v469 + v473 - int64(1)) & (int64(0) - v473)
									v485 = v411
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8))) = v469
									v485 = v411
								}
								m.G0 = v14 + int32(2160)
								return v485
							}
						} else {
							v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8)))
							v308 = v307
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8))) = v308
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101576, 8))) = v308
							v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 1))))
							if v311&int32(64) == int32(0) {
								v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
								if v316 != int32(2) {
									v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
									v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 844, 4)))
									v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 852, 4)))
									if base.Ui32(v322) < base.Ui32(v321) {
										v324 = v321
									} else {
										v324 = v322
									}
									v326 = base.I64_div_u_s(v320, base.I64_extend_i32_u(v324))
									v329 = v326
								} else {
									v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
									v329 = v319
								}
							} else {
								v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
								v329 = v319
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8))) = v329
							v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2810, 1))))
							if v332&int32(8) != 0 {
								v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 892, 4)))
								v336 = v335
							} else {
								v336 = int32(1)
							}
							v339 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2848, 8)))
							v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
							v343 = base.I32_div_u_s(int32(429496729), v336)
							v344 = base.I64_extend_i32_u(v343)
							if base.Ui64(v341) < base.Ui64(v344) {
								v346 = v341
							} else {
								v346 = v344
							}
							v350 = v336 * base.I32_wrap_i64(v346) << (uint(int32(3)) % 32)
							if base.Ui32(v350) <= base.Ui32(int32(65536)) {
								v353 = int32(65536)
							} else {
								v353 = v350
							}
							v354 = base.I64_extend_i32_u(v353)
							if base.Ui64(v339) < base.Ui64(v354) {
								v356 = v339
							} else {
								v356 = v354
							}
							if base.Ui64(v356) <= base.Ui64(int64(16352)) {
								v359 = int64(16352)
							} else {
								v359 = v356
							}
							if base.Ui64(int64(1073741824)) <= base.Ui64(v359) {
								v362 = int64(1073741824)
							} else {
								v362 = v359
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2840, 8))) = v362
							v364 = int64(0)
							v365 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2816, 8)))
							if v365 == v364 {
								v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542976, 0, 4)))
								if int32(base.Ui32(v369^int32(-1))>>(uint(int32(31))%32)) != 0 {
									v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998436, 0, 4)))
									if v376 == int32(0) {
										v387 = int64(0)
									} else {
										v380 = int32(18999032)
										v381 = F___pthread_mutex_lock(m, v380)
										mBase = m.M
										v383 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998904, 0, 8)))
										v385 = F___pthread_mutex_unlock(m, v380)
										mBase = m.M
										v387 = v383
									}
									v389 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999184, 0, 8)))
									if base.Ui64(v389) < base.Ui64(v387) {
										v391 = v387
									} else {
										v391 = v389
									}
									v394 = v391
								} else {
									v394 = v364
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2816, 8))) = v394
							} else {
							}
							v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 992, 1))))
							if v400 != 0 {
								v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
								if v401 != 0 {
									v407 = v401
								} else {
									v402 = int32(27394024)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v402
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8))) = int64(0)
									v407 = v402
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 64, 8))) = int64(-1)
							} else {
							}
							v411 = int32(0)
							v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 1544, 1))))
							if v419 != 0 {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 1539, 1))) = uint8(v411)
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1156, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1156, 4))) = int32(13)
								v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 1472, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1016, 4))) = v427
								v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 940, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1020, 4))) = v429
								v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1120, 1))))
								if v435 != 0 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1016, 4))) = v427 + int32(6)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1020, 4))) = v429 | int32(1)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1156, 4))) = v421
								v445 = int32(24) + v418
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 80, 4))) = v445
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v445
							} else {
							}
							v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
							v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							v455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 72, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 48, 8))) = v455
							v458, v458__h, v462, v462__h, v466, v466__h = base.Simd_p_fx799(m, v454, v453)
							v469 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
							v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1480, 4)))
							if v470 == int32(3) {
								v473 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1464, 4))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8))) = (v469 + v473 - int64(1)) & (int64(0) - v473)
								v485 = v411
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8))) = v469
								v485 = v411
							}
							m.G0 = v14 + int32(2160)
							return v485
						}
					}
				}
			}
		} else {
			v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8)))
			v46 = v44 | int64(131072)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8))) = v46
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1356, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = int32(0)
			if v48&int32(36) != 0 {
				v55 = v44 | int64(131080)
			} else {
				v55 = v46
			}
			if l4 != 0 {
				v60 = v55 | int64(32768)
			} else {
				v60 = v55 & int64(4294934527)
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8))) = v60
			v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 288, 8)))
			v63 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100864, 1))) = uint8(v63)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 8))) = v62
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100858, 1))) = uint8(v63)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100860, 1))) = uint8(v63)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100812, 4))) = v63
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1228, 1))) = uint8(base.B2i32(l4 == v63))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 548, 4))) = l1
			v76 = int32(1)
			v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 1))))
			v81 = int32(base.Ui32(v77)>>(uint(int32(3))%32)) & v76
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1230, 1))) = uint8(v81)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4))) = l3
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1480, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = v87
			if v87 != int32(2) {
			} else {
				v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
				if v91&int32(4) == int32(0) {
				} else {
					v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 23, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = v96
					v99 = v14 + int32(8)
					base.MemoryCopy(m, v99, v86, int32(2152))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1364, 4))) = int32(-5)
					v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 31, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 30, 1))) = uint8(v104)
					v110 = int32(1287)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1308, 4))) = v110
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1304, 4))) = v110
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1272, 4))) = int32(1288)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1264, 4))) = int32(1289)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1260, 4))) = int32(1290)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1256, 4))) = int32(1291)
					v122 = int32(1292)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1252, 4))) = v122
					v124 = int32(1293)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1244, 4))) = v124
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1236, 4))) = v122
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1232, 4))) = v124
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1228, 4))) = int32(1294)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1224, 4))) = int32(1295)
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1480, 4)))
					switch v134 {
					case 0:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1284, 4))) = int32(1311)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1280, 4))) = int32(1312)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1248, 4))) = int32(1313)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1240, 4))) = int32(1314)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1276, 4))) = int32(1315)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1308, 4))) = int32(1316)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1304, 4))) = int32(1317)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1300, 4))) = int32(1318)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1268, 4))) = int32(1319)
						v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 23, 1))))
						if v199 != 0 {
							v206 = int32(1301)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 4))) = v206
							v270 = v206
						} else {
							v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1357, 1))))
							if v200&int32(4) != 0 {
								v206 = int32(1301)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 4))) = v206
								v270 = v206
							} else {
								v203 = int32(1300)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 4))) = v203
								v270 = v203
							}
						}
					case 1:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1300, 4))) = int32(1302)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1284, 4))) = int32(1303)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1280, 4))) = int32(1304)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1248, 4))) = int32(1305)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1240, 4))) = int32(1306)
						v167 = int32(1301)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1292, 4))) = v167
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 4))) = v167
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 900, 4)))
						if v172 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1268, 4))) = int32(1307)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1276, 4))) = int32(1308)
							v270 = v167
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1276, 4))) = int32(1309)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1268, 4))) = int32(1310)
							v270 = v167
						}
					case 2:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1248, 4))) = int32(1296)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1240, 4))) = int32(1297)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1228, 4))) = int32(1298)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1224, 4))) = int32(1299)
						v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 23, 1))))
						if v144 == int32(0) {
							v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1357, 1))))
							if v148&int32(4) == int32(0) {
								v154 = int32(1300)
							} else {
								v154 = int32(1301)
							}
						} else {
							v154 = int32(1301)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1292, 4))) = v154
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 4))) = v154
						v270 = v154
					case 3:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1272, 4))) = int32(1326)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1264, 4))) = int32(1327)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1236, 4))) = int32(1328)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1232, 4))) = int32(1329)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1228, 4))) = int32(1330)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1224, 4))) = int32(1331)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1252, 4))) = int32(1332)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1244, 4))) = int32(1333)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1260, 4))) = int32(1334)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1256, 4))) = int32(1335)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1248, 4))) = int32(1336)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1284, 4))) = int32(1337)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1280, 4))) = int32(1338)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1240, 4))) = int32(1339)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1276, 4))) = int32(1340)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1300, 4))) = int32(1341)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1268, 4))) = int32(1342)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1308, 4))) = int32(1343)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1304, 4))) = int32(1344)
						v265 = int32(1301)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 4))) = v265
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1292, 4))) = int32(0)
						v270 = v265
					case 4:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1280, 4))) = int32(1320)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1248, 4))) = int32(1321)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1240, 4))) = int32(1322)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1276, 4))) = int32(1323)
						v217 = int32(1324)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1308, 4))) = v217
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1268, 4))) = int32(1325)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1304, 4))) = v217
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1300, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1284, 8))) = int64(0)
						v270 = int32(0)
					default:
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 4)))
						v270 = v135
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1320, 4))) = int32(1210)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1316, 4))) = int32(1211)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1296, 4))) = v270
					if v134 == int32(2) {
					} else {
						v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1356, 4)))
						if v278&int32(32) != 0 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1288, 8))) = int64(0)
						}
					}
					v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1288, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1280, 4))) = v283
				}
			}
			v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1480, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4))) = v285
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1032, 4))) = int32(1025)
			v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 776, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 932, 4))) = v289
			v291 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 8)))
			v296 = F_protect_against_repair_crash(m, l3, l0, base.B2i32(v291&int64(64) == int64(0)))
			mBase = m.M
			v297 = m.ExcPending
			if v297 != 0 {
				return int32(0)
			} else {
				if v296 != 0 {
					v485 = v76
					m.G0 = v14 + int32(2160)
					return v485
				} else {
					v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1538, 1))))
					if v298 == int32(0) {
						v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 776, 4)))
						v305 = F_my_seek(m, v301, int64(0), int32(2), int32(0))
						mBase = m.M
						v306 = m.ExcPending
						if v306 != 0 {
							return int32(0)
						} else {
							v308 = v305
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8))) = v308
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101576, 8))) = v308
							v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 1))))
							if v311&int32(64) == int32(0) {
								v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
								if v316 != int32(2) {
									v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
									v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 844, 4)))
									v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 852, 4)))
									if base.Ui32(v322) < base.Ui32(v321) {
										v324 = v321
									} else {
										v324 = v322
									}
									v326 = base.I64_div_u_s(v320, base.I64_extend_i32_u(v324))
									v329 = v326
								} else {
									v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
									v329 = v319
								}
							} else {
								v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
								v329 = v319
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8))) = v329
							v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2810, 1))))
							if v332&int32(8) != 0 {
								v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 892, 4)))
								v336 = v335
							} else {
								v336 = int32(1)
							}
							v339 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2848, 8)))
							v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
							v343 = base.I32_div_u_s(int32(429496729), v336)
							v344 = base.I64_extend_i32_u(v343)
							if base.Ui64(v341) < base.Ui64(v344) {
								v346 = v341
							} else {
								v346 = v344
							}
							v350 = v336 * base.I32_wrap_i64(v346) << (uint(int32(3)) % 32)
							if base.Ui32(v350) <= base.Ui32(int32(65536)) {
								v353 = int32(65536)
							} else {
								v353 = v350
							}
							v354 = base.I64_extend_i32_u(v353)
							if base.Ui64(v339) < base.Ui64(v354) {
								v356 = v339
							} else {
								v356 = v354
							}
							if base.Ui64(v356) <= base.Ui64(int64(16352)) {
								v359 = int64(16352)
							} else {
								v359 = v356
							}
							if base.Ui64(int64(1073741824)) <= base.Ui64(v359) {
								v362 = int64(1073741824)
							} else {
								v362 = v359
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2840, 8))) = v362
							v364 = int64(0)
							v365 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2816, 8)))
							if v365 == v364 {
								v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542976, 0, 4)))
								if int32(base.Ui32(v369^int32(-1))>>(uint(int32(31))%32)) != 0 {
									v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998436, 0, 4)))
									if v376 == int32(0) {
										v387 = int64(0)
									} else {
										v380 = int32(18999032)
										v381 = F___pthread_mutex_lock(m, v380)
										mBase = m.M
										v383 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998904, 0, 8)))
										v385 = F___pthread_mutex_unlock(m, v380)
										mBase = m.M
										v387 = v383
									}
									v389 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999184, 0, 8)))
									if base.Ui64(v389) < base.Ui64(v387) {
										v391 = v387
									} else {
										v391 = v389
									}
									v394 = v391
								} else {
									v394 = v364
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2816, 8))) = v394
							} else {
							}
							v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 992, 1))))
							if v400 != 0 {
								v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
								if v401 != 0 {
									v407 = v401
								} else {
									v402 = int32(27394024)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v402
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8))) = int64(0)
									v407 = v402
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 64, 8))) = int64(-1)
							} else {
							}
							v411 = int32(0)
							v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 1544, 1))))
							if v419 != 0 {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 1539, 1))) = uint8(v411)
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1156, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1156, 4))) = int32(13)
								v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 1472, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1016, 4))) = v427
								v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 940, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1020, 4))) = v429
								v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1120, 1))))
								if v435 != 0 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1016, 4))) = v427 + int32(6)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1020, 4))) = v429 | int32(1)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1156, 4))) = v421
								v445 = int32(24) + v418
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 80, 4))) = v445
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v445
							} else {
							}
							v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
							v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							v455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 72, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 48, 8))) = v455
							v458, v458__h, v462, v462__h, v466, v466__h = base.Simd_p_fx799(m, v454, v453)
							v469 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
							v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1480, 4)))
							if v470 == int32(3) {
								v473 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1464, 4))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8))) = (v469 + v473 - int64(1)) & (int64(0) - v473)
								v485 = v411
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8))) = v469
								v485 = v411
							}
							m.G0 = v14 + int32(2160)
							return v485
						}
					} else {
						v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8)))
						v308 = v307
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8))) = v308
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101576, 8))) = v308
						v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 1))))
						if v311&int32(64) == int32(0) {
							v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
							if v316 != int32(2) {
								v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
								v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 844, 4)))
								v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 852, 4)))
								if base.Ui32(v322) < base.Ui32(v321) {
									v324 = v321
								} else {
									v324 = v322
								}
								v326 = base.I64_div_u_s(v320, base.I64_extend_i32_u(v324))
								v329 = v326
							} else {
								v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
								v329 = v319
							}
						} else {
							v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
							v329 = v319
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8))) = v329
						v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2810, 1))))
						if v332&int32(8) != 0 {
							v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 892, 4)))
							v336 = v335
						} else {
							v336 = int32(1)
						}
						v339 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2848, 8)))
						v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
						v343 = base.I32_div_u_s(int32(429496729), v336)
						v344 = base.I64_extend_i32_u(v343)
						if base.Ui64(v341) < base.Ui64(v344) {
							v346 = v341
						} else {
							v346 = v344
						}
						v350 = v336 * base.I32_wrap_i64(v346) << (uint(int32(3)) % 32)
						if base.Ui32(v350) <= base.Ui32(int32(65536)) {
							v353 = int32(65536)
						} else {
							v353 = v350
						}
						v354 = base.I64_extend_i32_u(v353)
						if base.Ui64(v339) < base.Ui64(v354) {
							v356 = v339
						} else {
							v356 = v354
						}
						if base.Ui64(v356) <= base.Ui64(int64(16352)) {
							v359 = int64(16352)
						} else {
							v359 = v356
						}
						if base.Ui64(int64(1073741824)) <= base.Ui64(v359) {
							v362 = int64(1073741824)
						} else {
							v362 = v359
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2840, 8))) = v362
						v364 = int64(0)
						v365 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2816, 8)))
						if v365 == v364 {
							v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542976, 0, 4)))
							if int32(base.Ui32(v369^int32(-1))>>(uint(int32(31))%32)) != 0 {
								v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998436, 0, 4)))
								if v376 == int32(0) {
									v387 = int64(0)
								} else {
									v380 = int32(18999032)
									v381 = F___pthread_mutex_lock(m, v380)
									mBase = m.M
									v383 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998904, 0, 8)))
									v385 = F___pthread_mutex_unlock(m, v380)
									mBase = m.M
									v387 = v383
								}
								v389 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999184, 0, 8)))
								if base.Ui64(v389) < base.Ui64(v387) {
									v391 = v387
								} else {
									v391 = v389
								}
								v394 = v391
							} else {
								v394 = v364
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2816, 8))) = v394
						} else {
						}
						v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 992, 1))))
						if v400 != 0 {
							v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
							if v401 != 0 {
								v407 = v401
							} else {
								v402 = int32(27394024)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v402
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8))) = int64(0)
								v407 = v402
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 64, 8))) = int64(-1)
						} else {
						}
						v411 = int32(0)
						v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 1544, 1))))
						if v419 != 0 {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 1539, 1))) = uint8(v411)
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1156, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1156, 4))) = int32(13)
							v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 1472, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1016, 4))) = v427
							v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 940, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1020, 4))) = v429
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1120, 1))))
							if v435 != 0 {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1016, 4))) = v427 + int32(6)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1020, 4))) = v429 | int32(1)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1156, 4))) = v421
							v445 = int32(24) + v418
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 80, 4))) = v445
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v445
						} else {
						}
						v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
						v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 72, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 48, 8))) = v455
						v458, v458__h, v462, v462__h, v466, v466__h = base.Simd_p_fx799(m, v454, v453)
						v469 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
						v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1480, 4)))
						if v470 == int32(3) {
							v473 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1464, 4))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8))) = (v469 + v473 - int64(1)) & (int64(0) - v473)
							v485 = v411
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8))) = v469
							v485 = v411
						}
						m.G0 = v14 + int32(2160)
						return v485
					}
				}
			}
		}
	}
}
func F_int10_to_str(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	v6 = m.G0
	v8 = v6 - int32(80)
	if l0&l2 < int32(0) {
		v12 = int32(45)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v12)
		v18 = int32(0) - l0
		v19 = l1 + int32(1)
	} else {
		v18 = l0
		v19 = l1
	}
	v20 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 1))) = uint8(v20)
	v22 = int32(10)
	v23 = base.I32_div_u_s(v18, v22)
	v28 = v23*int32(246) + v18 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 63, 1))) = uint8(v28)
	v31 = v8 + int32(63)
	if base.Ui32(v22) <= base.Ui32(v18) {
		v36 = v23
		v37 = v31
		for {
			v40 = v37 - int32(1)
			v42 = base.I32_div_u_s(v36, int32(10))
			v47 = v42*int32(246) + v36 + int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v47)
			if base.Ui32(int32(9)) < base.Ui32(v36) {
				v36 = v42
				v37 = v40
				continue
			} else {
				break
			}
			break
		}
		v54 = v40
	} else {
		v54 = v31
	}
	v60 = v19 - int32(1)
	v61 = v54
	for {
		v63 = int32(1)
		v64 = v60 + v63
		v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))) = uint8(v65)
		if v65 != 0 {
			v60 = v64
			v61 = v61 + v63
			continue
		} else {
			break
		}
		break
	}
	return v64
}
func F_is_anchored(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v189 int32
	_ = v189
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v375 int32
	_ = v375
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v452 int32
	_ = v452
	v8 = int32(0)
	v21 = base.B2i32(l1&l2 != v8) | base.B2i32(v8 < l4)
	v23 = l4 + int32(1)
	v29 = base.B2i32(l6 == v8) | base.B2i32(l3|l5 != v8)
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16073104, 1))))
	goto L6
L1:
	;
	return v452
L2:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	v218 = v213 + (l0 + v214<<(uint(int32(8))%32))
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))))
	if v219 == int32(121) {
		goto L58
	} else {
		goto L59
	}
L3:
	;
	if v129&int32(251) != int32(128) {
		goto L43
	} else {
		goto L44
	}
L4:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	v131 = v129 - int32(137)
	if base.Ui32(int32(8)) < base.Ui32(v131) {
		goto L3
	} else {
		goto L31
	}
L5:
	;
	goto L4
L6:
	;
	v36 = l0 + v31
	goto L9
L9:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	switch v38 - int32(119) {
	case 0, 28, 29, 30, 31, 32, 33:
		goto L11
	case 1:
		goto L12
	default:
		goto L5
	case 22, 27:
		goto L14
	case 37, 39, 41, 43, 45:
		goto L15
	case 50:
		goto L13
	}
L11:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16073104, 1))))
	v36 = v36 + v73
	goto L9
L12:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 6, 1))))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 5, 1))))
	v36 = v67 + (v36 + v68<<(uint(int32(8))%32))
	goto L9
L13:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 3, 1))))
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
	v36 = v59 + (v36 + v60<<(uint(int32(8))%32)) + int32(4)
	goto L9
L14:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 3, 1))))
	if v45 != int32(151) {
		goto L5
	} else {
		goto L16
	}
L15:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16073104, 1))))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
	v36 = v41 + (v36 + v42)
	goto L9
L16:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
	v53 = v48 + (v36 + v49<<(uint(int32(8))%32))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	if v54 != int32(122) {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	v36 = v53 + int32(3)
	goto L9
L31:
	;
	if int32(1)<<(uint(v131)%32)&int32(99) == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	if int32(1)<<(uint(v131)%32)&int32(396) == int32(0) {
		goto L3
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v161 = F_is_anchored(m, v36, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	if v161 != 0 {
		goto L2
	} else {
		goto L40
	}
L35:
	;
	v146 = int32(1)
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 1))))
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 3, 1))))
	v152 = v148 | v149<<(uint(int32(8))%32)
	if base.Ui32(int32(32)) <= base.Ui32(v152) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v156 = v146
	goto L38
L37:
	;
	v156 = v146 << (uint(v152) % 32)
	goto L38
L38:
	;
	v158 = F_is_anchored(m, v36, v156|l1, l2, l3, l4, l5, l6)
	mBase = m.M
	if v158 != 0 {
		goto L2
	} else {
		goto L39
	}
L39:
	;
	return int32(0)
L40:
	;
	return int32(0)
L41:
	;
	v178 = int32(0)
	v180 = v129 - int32(85)
	if base.Ui32(int32(9)) < base.Ui32(v180) {
		goto L49
	} else {
		goto L50
	}
L42:
	;
	if int32(1)<<(uint(v129)%32)&int32(134217734) != 0 {
		goto L2
	} else {
		goto L48
	}
L43:
	;
	if base.Ui32(v129) <= base.Ui32(int32(27)) {
		goto L42
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v171 = F_is_anchored(m, v36, l1, l2, l3, l4, int32(1), l6)
	mBase = m.M
	if v171 != 0 {
		goto L2
	} else {
		goto L47
	}
L46:
	;
	goto L41
L47:
	;
	return int32(0)
L48:
	;
	goto L41
L49:
	;
	switch v129 - int32(135) {
	case 0:
		goto L54
	default:
		v452 = v178
		goto L1
	case 6, 11:
		goto L53
	}
L50:
	;
	if int32(1)<<(uint(v180)%32)&int32(515) == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
	if v29|(base.B2i32(v189 != int32(13))|v21) == int32(0) {
		goto L2
	} else {
		goto L52
	}
L52:
	;
	v452 = v178
	goto L1
L53:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+(v36+v200<<(uint(int32(8))%32)))), 0, 1))))
	if v205 != int32(121) {
		v452 = v178
		goto L1
	} else {
		goto L56
	}
L54:
	;
	v198 = F_is_anchored(m, v36, l1, l2, l3, v23, l5, l6)
	mBase = m.M
	if v198 != 0 {
		goto L2
	} else {
		goto L55
	}
L55:
	;
	v452 = v178
	goto L1
L56:
	;
	v208 = F_is_anchored(m, v36, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	if v208 == int32(0) {
		v452 = v178
		goto L1
	} else {
		goto L57
	}
L57:
	;
	goto L2
L58:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16073225, 0, 1))))
	v224 = v218
	goto L61
L59:
	;
	goto L60
L60:
	;
	v452 = int32(1)
	goto L1
L61:
	;
	goto L67
L62:
	;
	goto L60
L63:
	;
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 2, 1))))
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 1, 1))))
	v424 = v419 + (v224 + v420<<(uint(int32(8))%32))
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 1))))
	if v425 == int32(121) {
		v224 = v424
		goto L61
	} else {
		goto L119
	}
L64:
	;
	if v336&int32(251) == int32(128) {
		goto L102
	} else {
		goto L103
	}
L65:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	v338 = v336 - int32(137)
	if base.Ui32(int32(8)) < base.Ui32(v338) {
		goto L64
	} else {
		goto L92
	}
L66:
	;
	goto L65
L67:
	;
	v243 = v224 + v223
	goto L70
L70:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	switch v245 - int32(119) {
	case 0, 28, 29, 30, 31, 32, 33:
		goto L72
	case 1:
		goto L73
	default:
		goto L66
	case 22, 27:
		goto L75
	case 37, 39, 41, 43, 45:
		goto L76
	case 50:
		goto L74
	}
L72:
	;
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 16073104, 1))))
	v243 = v243 + v280
	goto L70
L73:
	;
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 6, 1))))
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 5, 1))))
	v243 = v274 + (v243 + v275<<(uint(int32(8))%32))
	goto L70
L74:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 3, 1))))
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 2, 1))))
	v243 = v266 + (v243 + v267<<(uint(int32(8))%32)) + int32(4)
	goto L70
L75:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 3, 1))))
	if v252 != int32(151) {
		goto L66
	} else {
		goto L77
	}
L76:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 16073104, 1))))
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1, 1))))
	v243 = v248 + (v243 + v249)
	goto L70
L77:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 2, 1))))
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1, 1))))
	v260 = v255 + (v243 + v256<<(uint(int32(8))%32))
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 1))))
	if v261 != int32(122) {
		goto L66
	} else {
		goto L78
	}
L78:
	;
	v243 = v260 + int32(3)
	goto L70
L92:
	;
	v342 = int32(1) << (uint(v338) % 32)
	if v342&int32(99) == int32(0) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	if v342&int32(396) == int32(0) {
		goto L64
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v366 = F_is_anchored(m, v243, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	if v366 != 0 {
		goto L63
	} else {
		goto L101
	}
L96:
	;
	v351 = int32(1)
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 1))))
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 3, 1))))
	v357 = v353 | v354<<(uint(int32(8))%32)
	if base.Ui32(int32(32)) <= base.Ui32(v357) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v361 = v351
	goto L99
L98:
	;
	v361 = v351 << (uint(v357) % 32)
	goto L99
L99:
	;
	v363 = F_is_anchored(m, v243, v361|l1, l2, l3, l4, l5, l6)
	mBase = m.M
	if v363 != 0 {
		goto L63
	} else {
		goto L100
	}
L100:
	;
	return int32(0)
L101:
	;
	return int32(0)
L102:
	;
	v375 = F_is_anchored(m, v243, l1, l2, l3, l4, int32(1), l6)
	mBase = m.M
	if v375 != 0 {
		goto L63
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	if int32(1)<<(uint(v336)%32)&int32(134217734) != 0 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	return int32(0)
L106:
	;
	v385 = base.B2i32(base.Ui32(v336) <= base.Ui32(int32(27)))
	goto L108
L107:
	;
	v385 = int32(0)
	goto L108
L108:
	;
	if v385 != 0 {
		goto L63
	} else {
		goto L109
	}
L109:
	;
	v386 = int32(0)
	v388 = v336 - int32(85)
	if base.Ui32(int32(9)) < base.Ui32(v388) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	switch v336 - int32(135) {
	case 0:
		goto L114
	default:
		v452 = v386
		goto L1
	case 6, 11:
		goto L115
	}
L111:
	;
	if int32(1)<<(uint(v388)%32)&int32(515) == int32(0) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1, 1))))
	if v29|(base.B2i32(v397 != int32(13))|v21) != 0 {
		v452 = v386
		goto L1
	} else {
		goto L113
	}
L113:
	;
	goto L63
L114:
	;
	v414 = F_is_anchored(m, v243, l1, l2, l3, v23, l5, l6)
	mBase = m.M
	if v414 == int32(0) {
		v452 = v386
		goto L1
	} else {
		goto L118
	}
L115:
	;
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 2, 1))))
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1, 1))))
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404+(v243+v405<<(uint(int32(8))%32)))), 0, 1))))
	if v410 != int32(121) {
		v452 = v386
		goto L1
	} else {
		goto L116
	}
L116:
	;
	v413 = F_is_anchored(m, v243, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	if v413 != 0 {
		goto L63
	} else {
		goto L117
	}
L117:
	;
	v452 = v386
	goto L1
L118:
	;
	goto L63
L119:
	;
	goto L62
}
func F_issue65_shutdown(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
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
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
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
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	v5 = int32(1)
	if base.Ui32(v5) < base.Ui32(l0-v5) {
		v97 = int32(0)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18888004, 0, 4)))
	if v101 != 0 {
		goto L41
	} else {
		goto L42
	}
L2:
	;
	v11 = F_mysql_init(m, int32(0))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v11 == int32(0) {
		v97 = int32(1)
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v17 = int32(0)
	v24 = F_mysql_real_connect(m, v11, v17, int32(8443929), int32(8951523), v17, v17, v17, v17)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L3
	} else {
		goto L7
	}
L6:
	;
	F_mysql_close(m, v11)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L3
	} else {
		goto L40
	}
L7:
	;
	if v24 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v92 = int32(2)
	goto L6
L9:
	;
	goto L10
L10:
	;
	v29 = int32(3)
	v33 = base.B2i32(l0 == int32(1))
	if l0 == int32(1) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v34 = int32(8817483)
	goto L13
L12:
	;
	v34 = int32(8815685)
	goto L13
L13:
	;
	v35 = F_mysql_query(m, v11, v34)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	if v35 != 0 {
		v92 = v29
		goto L6
	} else {
		goto L15
	}
L15:
	;
	v38 = F_mysql_query(m, v11, int32(8544772))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	if v38 != 0 {
		v92 = v29
		goto L6
	} else {
		goto L17
	}
L17:
	;
	v40 = F_mysql_store_result(m, v11)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L3
	} else {
		goto L18
	}
L18:
	;
	if v40 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v92 = int32(4)
	goto L6
L20:
	;
	goto L21
L21:
	;
	v45 = F_mysql_fetch_row(m, v40)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L3
	} else {
		goto L24
	}
L22:
	;
	F_mysql_free_result(m, v40)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L3
	} else {
		goto L39
	}
L23:
	;
	v88 = int32(4)
	goto L22
L24:
	;
	if v45 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v49 == int32(0) {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	if l0 == int32(1) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v54 = int32(8819566)
	goto L29
L28:
	;
	v54 = int32(8816563)
	goto L29
L29:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if v58 == int32(0) {
		v81 = v57
		v82 = v58
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v82-v81 != 0 {
		goto L23
	} else {
		goto L38
	}
L31:
	;
	goto L30
L32:
	;
	if v57 != v58 {
		v81 = v57
		v82 = v58
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v62 = int32(1)
	v66 = v49 + v62
	v67 = v54 + v62
	goto L34
L34:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	if v71 == int32(0) {
		v81 = v70
		v82 = v71
		goto L31
	} else {
		goto L36
	}
L35:
	;
	v81 = v70
	v82 = v71
	goto L31
L36:
	;
	v74 = int32(1)
	if v70 == v71 {
		v66 = v66 + v74
		v67 = v67 + v74
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v88 = int32(0)
	goto L22
L39:
	;
	v92 = v88
	goto L6
L40:
	;
	v97 = v92
	goto L1
L41:
	;
	F_mysql_close(m, v101)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L3
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18888000, 0, 1))))
	if v108 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18888004, 0, 4))) = int32(0)
	goto L43
L45:
	;
	F_mysql_server_end(m)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L3
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	return v97
L48:
	;
	v112 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18888000, 0, 1))) = uint8(v112)
	goto L47
}
