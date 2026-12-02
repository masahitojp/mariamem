package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_RNG_HealthTest_ex_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h
	mBase := m.M
	_ = mBase
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int64
	_ = v60
	var v62 int32
	_ = v62
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v66 int32
	_ = v66
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v70 int32
	_ = v70
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100, v100__h uint64
	_, _ = v100, v100__h
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v108, v108__h uint64
	_, _ = v108, v108__h
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v114, v114__h uint64
	_, _ = v114, v114__h
	var v117, v117__h uint64
	_, _ = v117, v117__h
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v123, v123__h uint64
	_, _ = v123, v123__h
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v129, v129__h uint64
	_, _ = v129, v129__h
	var v132, v132__h uint64
	_, _ = v132, v132__h
	var v135, v135__h uint64
	_, _ = v135, v135__h
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v150, v150__h uint64
	_, _ = v150, v150__h
	var v153, v153__h uint64
	_, _ = v153, v153__h
	var v156, v156__h uint64
	_, _ = v156, v156__h
	var v159, v159__h uint64
	_, _ = v159, v159__h
	var v162, v162__h uint64
	_, _ = v162, v162__h
	var v165, v165__h uint64
	_, _ = v165, v165__h
	var v168, v168__h uint64
	_, _ = v168, v168__h
	var v171, v171__h uint64
	_, _ = v171, v171__h
	var v174, v174__h uint64
	_, _ = v174, v174__h
	var v177, v177__h uint64
	_, _ = v177, v177__h
	var v180, v180__h uint64
	_, _ = v180, v180__h
	var v183, v183__h uint64
	_, _ = v183, v183__h
	var v186, v186__h uint64
	_, _ = v186, v186__h
	var v189, v189__h uint64
	_, _ = v189, v189__h
	var v192, v192__h uint64
	_, _ = v192, v192__h
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	v14, v14__h = 0x0, 0x0
	v15 = m.G0
	v17 = v15 + int32(-64)
	m.G0 = v17
	v19 = int32(-173)
	if l4 == int32(0) {
		v199 = v19
	} else {
		if l8 == int32(0) {
			v199 = v19
		} else {
			if l6 != 0 {
				v25 = int32(0)
			} else {
				v25 = l1
			}
			if v25 != 0 {
				v199 = v19
			} else {
				v26 = int32(-1)
				if l9 != int32(128) {
					v199 = v26
				} else {
					base.MemoryFill(m, l0, int32(0), int32(128))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = l10
					v34 = l0 + int32(8)
					v36 = F_Hash_df(m, l0, v34, int32(4), l4, l5, l2, l3)
					mBase = m.M
					if v36 != 0 {
						v92 = v26
					} else {
						v38 = l0 + int32(63)
						v39 = int32(0)
						v43 = F_Hash_df(m, l0, v38, v39, v34, int32(55), v39, v39)
						mBase = m.M
						if v43 != 0 {
							v92 = v26
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(1)
							if l1 != 0 {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 47, 8))) = int64(0)
								v48, v48__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v17, int32(32), v48, v48__h)
								base.Simd_p_v128_store(m, v17, int32(16), v14, v14__h)
								v53 = int32(0)
								base.Simd_p_v128_store(m, v17, v53, v14, v14__h)
								v57 = F_Hash_df(m, l0, v17, int32(1), v34, int32(55), l6, l7)
								mBase = m.M
								if v57 == v53 {
									v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 47, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 47, 8))) = v60
									v62 = int32(32)
									v66 = int32(16)
									v70 = int32(0)
									base.Simd_p_fx38(m, v17, v34)
									v74 = base.AtomicFence(m)
									v79 = F_Hash_df(m, l0, v38, v70, v34, int32(55), v70, v70)
									mBase = m.M
									if v79 == v70 {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(1)
										v85 = F_Hash_DRBG_Generate(m, l0, l8, int32(128))
										mBase = m.M
										if v85 != 0 {
											v92 = v26
										} else {
											v89 = F_Hash_DRBG_Generate(m, l0, l8, int32(128))
											mBase = m.M
											if v89 != 0 {
												v90 = int32(-1)
											} else {
												v90 = int32(0)
											}
											v92 = v90
										}
									} else {
										v92 = v26
									}
								} else {
									v92 = v26
								}
							} else {
								v85 = F_Hash_DRBG_Generate(m, l0, l8, int32(128))
								mBase = m.M
								if v85 != 0 {
									v92 = v26
								} else {
									v89 = F_Hash_DRBG_Generate(m, l0, l8, int32(128))
									mBase = m.M
									if v89 != 0 {
										v90 = int32(-1)
									} else {
										v90 = int32(0)
									}
									v92 = v90
								}
							}
						}
					}
					v93 = base.AtomicFence(m)
					v94 = int32(0)
					base.MemoryFill(m, l0, v94, int32(128))
					v97 = base.AtomicFence(m)
					v100, v100__h = base.Simd_p_v128_load64_zero(m, l0, v94)
					v102, v102__h = base.Simd_p_v128_load32_zero(m, l0, int32(4))
					v105, v105__h = base.Simd_p_v128_load64_zero(m, l0, int32(8))
					v108, v108__h = base.Simd_p_v128_load32_zero(m, l0, int32(12))
					v111, v111__h = base.Simd_p_v128_load64_zero(m, l0, int32(16))
					v114, v114__h = base.Simd_p_v128_load32_zero(m, l0, int32(20))
					v117, v117__h = base.Simd_p_v128_load64_zero(m, l0, int32(24))
					v120, v120__h = base.Simd_p_v128_load32_zero(m, l0, int32(28))
					v123, v123__h = base.Simd_p_v128_load64_zero(m, l0, int32(32))
					v126, v126__h = base.Simd_p_v128_load32_zero(m, l0, int32(36))
					v129, v129__h = base.Simd_p_v128_load64_zero(m, l0, int32(40))
					v132, v132__h = base.Simd_p_v128_load32_zero(m, l0, int32(44))
					v135, v135__h = base.Simd_p_v128_load64_zero(m, l0, int32(48))
					v138, v138__h = base.Simd_p_v128_load32_zero(m, l0, int32(52))
					v141, v141__h = base.Simd_p_v128_load64_zero(m, l0, int32(56))
					v144, v144__h = base.Simd_p_v128_load32_zero(m, l0, int32(60))
					v147, v147__h = base.Simd_p_v128_load64_zero(m, l0, int32(64))
					v150, v150__h = base.Simd_p_v128_load32_zero(m, l0, int32(68))
					v153, v153__h = base.Simd_p_v128_load64_zero(m, l0, int32(72))
					v156, v156__h = base.Simd_p_v128_load32_zero(m, l0, int32(76))
					v159, v159__h = base.Simd_p_v128_load64_zero(m, l0, int32(80))
					v162, v162__h = base.Simd_p_v128_load32_zero(m, l0, int32(84))
					v165, v165__h = base.Simd_p_v128_load64_zero(m, l0, int32(88))
					v168, v168__h = base.Simd_p_v128_load32_zero(m, l0, int32(92))
					v171, v171__h = base.Simd_p_v128_load64_zero(m, l0, int32(96))
					v174, v174__h = base.Simd_p_v128_load32_zero(m, l0, int32(100))
					v177, v177__h = base.Simd_p_v128_load64_zero(m, l0, int32(104))
					v180, v180__h = base.Simd_p_v128_load32_zero(m, l0, int32(108))
					v183, v183__h = base.Simd_p_v128_load64_zero(m, l0, int32(112))
					v186, v186__h = base.Simd_p_v128_load32_zero(m, l0, int32(116))
					v189, v189__h = base.Simd_p_v128_load64_zero(m, l0, int32(120))
					v192, v192__h = base.Simd_p_v128_load32_zero(m, l0, int32(124))
					__sv26, __sv26__h = base.Simd_p_fx733(m, v100, v100__h, v102, v102__h, v105, v105__h, v108, v108__h, v111, v111__h, v114, v114__h, v117, v117__h)
					__sv25, __sv25__h = base.Simd_p_v128_or(__sv26, __sv26__h, v120, v120__h)
					__sv24, __sv24__h = base.Simd_p_v128_or(__sv25, __sv25__h, v123, v123__h)
					__sv23, __sv23__h = base.Simd_p_v128_or(__sv24, __sv24__h, v126, v126__h)
					__sv22, __sv22__h = base.Simd_p_v128_or(__sv23, __sv23__h, v129, v129__h)
					__sv21, __sv21__h = base.Simd_p_v128_or(__sv22, __sv22__h, v132, v132__h)
					__sv20, __sv20__h = base.Simd_p_v128_or(__sv21, __sv21__h, v135, v135__h)
					__sv19, __sv19__h = base.Simd_p_v128_or(__sv20, __sv20__h, v138, v138__h)
					__sv18, __sv18__h = base.Simd_p_v128_or(__sv19, __sv19__h, v141, v141__h)
					__sv17, __sv17__h = base.Simd_p_v128_or(__sv18, __sv18__h, v144, v144__h)
					__sv16, __sv16__h = base.Simd_p_v128_or(__sv17, __sv17__h, v147, v147__h)
					__sv15, __sv15__h = base.Simd_p_v128_or(__sv16, __sv16__h, v150, v150__h)
					__sv14, __sv14__h = base.Simd_p_v128_or(__sv15, __sv15__h, v153, v153__h)
					__sv13, __sv13__h = base.Simd_p_v128_or(__sv14, __sv14__h, v156, v156__h)
					__sv12, __sv12__h = base.Simd_p_v128_or(__sv13, __sv13__h, v159, v159__h)
					__sv11, __sv11__h = base.Simd_p_v128_or(__sv12, __sv12__h, v162, v162__h)
					__sv10, __sv10__h = base.Simd_p_v128_or(__sv11, __sv11__h, v165, v165__h)
					__sv9, __sv9__h = base.Simd_p_v128_or(__sv10, __sv10__h, v168, v168__h)
					__sv8, __sv8__h = base.Simd_p_v128_or(__sv9, __sv9__h, v171, v171__h)
					__sv7, __sv7__h = base.Simd_p_v128_or(__sv8, __sv8__h, v174, v174__h)
					__sv6, __sv6__h = base.Simd_p_v128_or(__sv7, __sv7__h, v177, v177__h)
					__sv5, __sv5__h = base.Simd_p_v128_or(__sv6, __sv6__h, v180, v180__h)
					__sv4, __sv4__h = base.Simd_p_v128_or(__sv5, __sv5__h, v183, v183__h)
					__sv3, __sv3__h = base.Simd_p_v128_or(__sv4, __sv4__h, v186, v186__h)
					__sv2, __sv2__h = base.Simd_p_v128_or(__sv3, __sv3__h, v189, v189__h)
					__sv1, __sv1__h = base.Simd_p_v128_or(__sv2, __sv2__h, v192, v192__h)
					if base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, v94) != 0 {
						v196 = int32(-1)
					} else {
						v196 = v92
					}
					v199 = v196
				}
			}
		}
	}
	m.G0 = v17 - int32(-64)
	return v199
}
func F_wc_rng_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	if l0 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v5 != 0 {
			v6 = base.AtomicFence(m)
			v8 = v5 & int32(3)
			if v8 == int32(0) {
				base.MemoryFill(m, v5, int32(0), int32(128))
			} else {
				v15 = int32(4) - v8
				if v15 != 0 {
					base.MemoryFill(m, v5, int32(0), v15)
				} else {
				}
				v18 = v5 + v15
				v19 = int32(0)
				base.MemoryFill(m, v18, v19, int32(124))
				if v8 == v19 {
				} else {
					base.MemoryFill(m, v18+int32(124), int32(0), v8)
				}
			}
			v30 = base.AtomicFence(m)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v31 != 0 {
				F_wolfSSL_Free(m, v31)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
					v39 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v39)
					v41 = base.AtomicFence(m)
					v42, v42__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l0, v39, v42, v42__h)
					v45 = base.AtomicFence(m)
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
				v39 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v39)
				v41 = base.AtomicFence(m)
				v42, v42__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, v39, v42, v42__h)
				v45 = base.AtomicFence(m)
				F_wolfSSL_Free(m, l0)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			v39 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v39)
			v41 = base.AtomicFence(m)
			v42, v42__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l0, v39, v42, v42__h)
			v45 = base.AtomicFence(m)
			F_wolfSSL_Free(m, l0)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}
