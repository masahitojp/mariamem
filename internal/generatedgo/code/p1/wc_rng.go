package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_RNG_HealthTest_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v12 = m.G0
	v13 = int32(128)
	v14 = v12 - v13
	m.G0 = v14
	v16 = F_wc_RNG_HealthTest_ex_internal(m, v14, l0, l1, l2, l3, l4, l5, l6, l7, l8, l9)
	m.G0 = v14 + v13
	return v16
}
func F_wc_RNG_TestSeed(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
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
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v169 int32
	_ = v169
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v215 int32
	_ = v215
	var v220, v220__h uint64
	_, _ = v220, v220__h
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227, v227__h uint64
	_, _ = v227, v227__h
	var v228, v228__h uint64
	_, _ = v228, v228__h
	var v231, v231__h uint64
	_, _ = v231, v231__h
	var v237, v237__h uint64
	_, _ = v237, v237__h
	var v245, v245__h uint64
	_, _ = v245, v245__h
	var v253, v253__h uint64
	_, _ = v253, v253__h
	var v257, v257__h uint64
	_, _ = v257, v257__h
	var v259 int32
	_ = v259
	var v264, v264__h uint64
	_, _ = v264, v264__h
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(512)
	m.G0 = v15
	v17 = int32(-173)
	if l0 == v3 {
		v328 = v17
	} else {
		if base.Ui32(l1) < base.Ui32(int32(4)) {
			v328 = v17
		} else {
			v24 = int32(1)
			v25 = l1 - v24
			v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
			v34 = v30
			v35 = l0 + int32(2)
			v37 = v24
			v38 = v25 & int32(-2)
			v42 = v3
			for {
				v44 = int32(1)
				v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35-v44)), 0, 1))))
				if v49 != v34&int32(255) {
					v53 = v44
				} else {
					v53 = v37 + v44
				}
				v57 = int32(1)
				v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
				if v60 != v49 {
					v62 = v57
				} else {
					v62 = v53 + v57
				}
				v65 = v42 | base.B2i32(int32(30) < v53) | base.B2i32(int32(30) < v62)
				v66 = int32(2)
				v67 = v35 + v66
				v69 = v38 - v66
				if v69 != 0 {
					v34 = v60
					v35 = v67
					v37 = v62
					v38 = v69
					v42 = v65
					continue
				} else {
					break
				}
				break
			}
			if v25&v24 != 0 {
				v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67-int32(1))), 0, 1))))
				v78 = v65 | base.B2i32(v72 == v60)&base.B2i32(int32(29) < v62)
			} else {
				v78 = v65
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = base.I32_wrap_i64(int64(base.Ui64(base.I64_extend_i32_u(l1)-int64(512))>>(uint(int64(63))%64))) - int32(1)
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v90 = int32(0)
			v92 = int32(512)
			base.MemoryFill(m, v15, v90, v92)
			v96 = l1 & (v88 ^ int32(-1))
			v99 = v96 | v89&v92
			if v99 == v90 {
			} else {
				v103 = v96 & int32(3)
				if base.Ui32(int32(4)) <= base.Ui32(v99) {
					v113 = v90
					for {
						v119 = l0 + v113
						v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
						v121 = int32(1)
						v123 = v15 + v120<<(uint(v121)%32)
						v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 2))))
						v126 = v124 + v121
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 2))) = uint16(v126)
						v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v121)), 0, 1))))
						v133 = v15 + v130<<(uint(v121)%32)
						v134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 2))))
						v136 = v134 + v121
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 2))) = uint16(v136)
						v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(2))), 0, 1))))
						v143 = v15 + v140<<(uint(v121)%32)
						v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 2))))
						v146 = v144 + v121
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 2))) = uint16(v146)
						v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(3))), 0, 1))))
						v153 = v15 + v150<<(uint(v121)%32)
						v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 2))))
						v156 = v154 + v121
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 2))) = uint16(v156)
						v159 = v113 + int32(4)
						if v99-v103 != v159 {
							v113 = v159
							continue
						} else {
							break
						}
						break
					}
					if v103 == int32(0) {
					} else {
						v169 = v159
						v178 = v103
						v179 = l0 + v169
						for {
							v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
							v189 = int32(1)
							v191 = v15 + v188<<(uint(v189)%32)
							v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 2))))
							v194 = v192 + v189
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 2))) = uint16(v194)
							v199 = v178 - v189
							if v199 != 0 {
								v178 = v199
								v179 = v179 + v189
								continue
							} else {
								break
							}
							break
						}
					}
				} else {
					v169 = v90
					v178 = v103
					v179 = l0 + v169
					for {
						v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
						v189 = int32(1)
						v191 = v15 + v188<<(uint(v189)%32)
						v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 2))))
						v194 = v192 + v189
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 2))) = uint16(v194)
						v199 = v178 - v189
						if v199 != 0 {
							v178 = v199
							v179 = v179 + v189
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v215 = int32(0)
			v220, v220__h = 0x0, 0x0
			for {
				v225 = v215 + v15
				v226 = int32(0)
				v227, v227__h = base.Simd_p_v128_load(m, v225, v226)
				v228, v228__h = 0x144014401440144, 0x144014401440144
				v231, v231__h = 0x100000001, 0x100000001
				v237, v237__h = base.Simd_p_v128_load64_zero(m, v225+int32(8), v226)
				v245, v245__h = base.Simd_p_v128_load(m, v225+int32(16), v226)
				v253, v253__h = base.Simd_p_v128_load64_zero(m, v225+int32(24), v226)
				v257, v257__h = base.Simd_p_fx242(m, v220, v220__h, v227, v227__h, v228, v228__h, v231, v231__h, v237, v237__h, v245, v245__h, v253, v253__h)
				v259 = v215 + int32(32)
				if v259 != int32(512) {
					v215 = v259
					v220, v220__h = v257, v257__h
					continue
				} else {
					break
				}
				break
			}
			v264, v264__h = base.Simd_p_fx221(m, v257, v257__h, v228, v228__h)
			__sv1, __sv1__h = base.Simd_p_fx222(m, v264, v264__h)
			v269 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
			if base.Ui32(v99) < base.Ui32(l1) {
				v271 = l0
				v272 = l1
				v274 = v269
				for {
					v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))))
					v284 = int32(1)
					v286 = v15 + v283<<(uint(v284)%32)
					v287 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 2))))
					v289 = v287 - v284
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 2))) = uint16(v289)
					v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v99)), 0, 1))))
					v295 = v15 + v292<<(uint(v284)%32)
					v296 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 2))))
					v298 = v296 + v284
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 2))) = uint16(v298)
					v306 = v274 | base.B2i32(base.Ui32(int32(324)) < base.Ui32(v298&int32(65535)))
					v308 = v272 - v284
					if v99 != v308 {
						v271 = v271 + v284
						v272 = v308
						v274 = v306
						continue
					} else {
						break
					}
					break
				}
				v313 = v306
			} else {
				v313 = v269
			}
			if v78 != 0 {
				v328 = int32(-294)
			} else {
				if v313 != 0 {
					v325 = int32(-295)
				} else {
					v325 = int32(0)
				}
				v328 = v325
			}
		}
	}
	m.G0 = v15 + int32(512)
	return v328
}
