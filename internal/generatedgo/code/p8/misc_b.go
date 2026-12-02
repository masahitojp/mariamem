package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_Base16_Encode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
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
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v55 int32
	_ = v55
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v84, v84__h uint64
	_, _ = v84, v84__h
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v98, v98__h uint64
	_, _ = v98, v98__h
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v115, v115__h uint64
	_, _ = v115, v115__h
	var v118, v118__h uint64
	_, _ = v118, v118__h
	var v121, v121__h uint64
	_, _ = v121, v121__h
	var v124, v124__h uint64
	_, _ = v124, v124__h
	var v126 int32
	_ = v126
	var v127, v127__h uint64
	_, _ = v127, v127__h
	var v129 int32
	_ = v129
	var v130, v130__h uint64
	_, _ = v130, v130__h
	var v132 int32
	_ = v132
	var v133, v133__h uint64
	_, _ = v133, v133__h
	var v135 int32
	_ = v135
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v138 int32
	_ = v138
	var v139, v139__h uint64
	_, _ = v139, v139__h
	var v141 int32
	_ = v141
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v144 int32
	_ = v144
	var v145, v145__h uint64
	_, _ = v145, v145__h
	var v147 int32
	_ = v147
	var v148, v148__h uint64
	_, _ = v148, v148__h
	var v150 int32
	_ = v150
	var v151, v151__h uint64
	_, _ = v151, v151__h
	var v153 int32
	_ = v153
	var v154, v154__h uint64
	_, _ = v154, v154__h
	var v156 int32
	_ = v156
	var v157, v157__h uint64
	_, _ = v157, v157__h
	var v159, v159__h uint64
	_, _ = v159, v159__h
	var v160, v160__h uint64
	_, _ = v160, v160__h
	var v161, v161__h uint64
	_, _ = v161, v161__h
	var v174, v174__h uint64
	_, _ = v174, v174__h
	var v187, v187__h uint64
	_, _ = v187, v187__h
	var v188, v188__h uint64
	_, _ = v188, v188__h
	var v201, v201__h uint64
	_, _ = v201, v201__h
	var v215, v215__h uint64
	_, _ = v215, v215__h
	var v218, v218__h uint64
	_, _ = v218, v218__h
	var v221, v221__h uint64
	_, _ = v221, v221__h
	var v224, v224__h uint64
	_, _ = v224, v224__h
	var v227, v227__h uint64
	_, _ = v227, v227__h
	var v230, v230__h uint64
	_, _ = v230, v230__h
	var v233, v233__h uint64
	_, _ = v233, v233__h
	var v236, v236__h uint64
	_, _ = v236, v236__h
	var v239, v239__h uint64
	_, _ = v239, v239__h
	var v242, v242__h uint64
	_, _ = v242, v242__h
	var v245, v245__h uint64
	_, _ = v245, v245__h
	var v248, v248__h uint64
	_, _ = v248, v248__h
	var v251, v251__h uint64
	_, _ = v251, v251__h
	var v254, v254__h uint64
	_, _ = v254, v254__h
	var v257, v257__h uint64
	_, _ = v257, v257__h
	var v260, v260__h uint64
	_, _ = v260, v260__h
	var v262, v262__h uint64
	_, _ = v262, v262__h
	var v263 int32
	_ = v263
	var v266, v266__h uint64
	_, _ = v266, v266__h
	var v274 int32
	_ = v274
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v334 int32
	_ = v334
	var v341 int32
	_ = v341
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v369 int32
	_ = v369
	v5 = int32(0)
	v15 = int32(-173)
	if l0 == v5 {
		v369 = v15
	} else {
		if l2 == int32(0) {
			v369 = v15
		} else {
			if l3 == int32(0) {
				v369 = v15
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v24 = l1 << (uint(int32(1)) % 32)
				if base.Ui32(v22) < base.Ui32(v24) {
					v369 = v15
				} else {
					if l1 == int32(0) {
						v348 = v22
						v349 = v5
					} else {
						if base.Ui32(l1) < base.Ui32(int32(16)) {
							v283 = v5
							v285 = v5
							v296 = l0 + v285
							v298 = l1 - v285
							v299 = v283
							for {
								v306 = l2 + v299
								v307 = int32(1)
								v309 = int32(15941136)
								v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
								v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v310&int32(15))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v307)), 0, 1))) = uint8(v314)
								v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(base.Ui32(v310)>>(uint(int32(4))%32)))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))) = uint8(v319)
								v324 = v299 + int32(2)
								v326 = v298 - v307
								if v326 != 0 {
									v296 = v296 + v307
									v298 = v326
									v299 = v324
									continue
								} else {
									break
								}
								break
							}
							v334 = v324
						} else {
							if base.Ui32(l2) < base.Ui32(l0+l1) {
								if base.Ui32(l0) < base.Ui32(l2+v24) {
									v283 = v5
									v285 = v5
									v296 = l0 + v285
									v298 = l1 - v285
									v299 = v283
									for {
										v306 = l2 + v299
										v307 = int32(1)
										v309 = int32(15941136)
										v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
										v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v310&int32(15))), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v307)), 0, 1))) = uint8(v314)
										v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(base.Ui32(v310)>>(uint(int32(4))%32)))), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))) = uint8(v319)
										v324 = v299 + int32(2)
										v326 = v298 - v307
										if v326 != 0 {
											v296 = v296 + v307
											v298 = v326
											v299 = v324
											continue
										} else {
											break
										}
										break
									}
									v334 = v324
								} else {
									v35 = l1 & int32(-16)
									v37 = v35 << (uint(int32(1)) % 32)
									v44 = l2
									v46 = l0
									v50 = v35
									for {
										v52 = int32(15941136)
										v53 = int32(0)
										v54, v54__h = base.Simd_p_v128_load(m, v46, v53)
										v55 = int32(4)
										v56, v56__h = base.Simd_p_i8x16_shr_u(v54, v54__h, v55)
										v59 = int32(3)
										v62 = int32(2)
										v65 = int32(1)
										v57, v57__h, v58, v58__h, v71, v71__h, v84, v84__h = base.Simd_p_fx1008(m, v56, v56__h)
										v85, v85__h = base.Simd_p_i32x4_extend_high_i16x8_u(v84, v84__h)
										v98, v98__h = base.Simd_p_i32x4_extend_low_i16x8_u(v84, v84__h)
										v112, v112__h = base.Simd_p_v128_load8_splat(m, v52+base.Simd_p_i32x4_extract_lane(v98, v98__h, v53), v53)
										v115, v115__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v98, v98__h, v65), v53, v65, v112, v112__h)
										v118, v118__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v98, v98__h, v62), v53, v62, v115, v115__h)
										v121, v121__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v98, v98__h, v59), v53, v59, v118, v118__h)
										v124, v124__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v85, v85__h, v53), v53, v55, v121, v121__h)
										v126 = int32(5)
										v127, v127__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v85, v85__h, v65), v53, v126, v124, v124__h)
										v129 = int32(6)
										v130, v130__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v85, v85__h, v62), v53, v129, v127, v127__h)
										v132 = int32(7)
										v133, v133__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v85, v85__h, v59), v53, v132, v130, v130__h)
										v135 = int32(8)
										v136, v136__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v71, v71__h, v53), v53, v135, v133, v133__h)
										v138 = int32(9)
										v139, v139__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v71, v71__h, v65), v53, v138, v136, v136__h)
										v141 = int32(10)
										v142, v142__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v71, v71__h, v62), v53, v141, v139, v139__h)
										v144 = int32(11)
										v145, v145__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v71, v71__h, v59), v53, v144, v142, v142__h)
										v147 = int32(12)
										v148, v148__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v58, v58__h, v53), v53, v147, v145, v145__h)
										v150 = int32(13)
										v151, v151__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v58, v58__h, v65), v53, v150, v148, v148__h)
										v153 = int32(14)
										v154, v154__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v58, v58__h, v62), v53, v153, v151, v151__h)
										v156 = int32(15)
										v157, v157__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v58, v58__h, v59), v53, v156, v154, v154__h)
										v159, v159__h, v160, v160__h, v161, v161__h, v174, v174__h = base.Simd_p_fx1009(m, v54, v54__h, 0xf0f0f0f0f0f0f0f, 0xf0f0f0f0f0f0f0f)
										v187, v187__h, v188, v188__h, v201, v201__h = base.Simd_p_fx1010(m, v159, v159__h)
										v215, v215__h = base.Simd_p_v128_load8_splat(m, v52+base.Simd_p_i32x4_extract_lane(v201, v201__h, v53), v53)
										v218, v218__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v201, v201__h, v65), v53, v65, v215, v215__h)
										v221, v221__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v201, v201__h, v62), v53, v62, v218, v218__h)
										v224, v224__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v201, v201__h, v59), v53, v59, v221, v221__h)
										v227, v227__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v188, v188__h, v53), v53, v55, v224, v224__h)
										v230, v230__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v188, v188__h, v65), v53, v126, v227, v227__h)
										v233, v233__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v188, v188__h, v62), v53, v129, v230, v230__h)
										v236, v236__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v188, v188__h, v59), v53, v132, v233, v233__h)
										v239, v239__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v174, v174__h, v53), v53, v135, v236, v236__h)
										v242, v242__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v174, v174__h, v65), v53, v138, v239, v239__h)
										v245, v245__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v174, v174__h, v62), v53, v141, v242, v242__h)
										v248, v248__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v174, v174__h, v59), v53, v144, v245, v245__h)
										v251, v251__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v161, v161__h, v53), v53, v147, v248, v248__h)
										v254, v254__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v161, v161__h, v65), v53, v150, v251, v251__h)
										v257, v257__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v161, v161__h, v62), v53, v153, v254, v254__h)
										v260, v260__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v161, v161__h, v59), v53, v156, v257, v257__h)
										v263 = int32(16)
										v262, v262__h, v266, v266__h = base.Simd_p_fx1011(m, v44, v263, v53, v157, v157__h, v260, v260__h)
										v274 = v50 - v263
										if v274 != 0 {
											v44 = v44 + int32(32)
											v46 = v46 + v263
											v50 = v274
											continue
										} else {
											break
										}
										break
									}
									if l1 == v35 {
										v334 = v37
									} else {
										v283 = v37
										v285 = v35
										v296 = l0 + v285
										v298 = l1 - v285
										v299 = v283
										for {
											v306 = l2 + v299
											v307 = int32(1)
											v309 = int32(15941136)
											v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
											v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v310&int32(15))), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v307)), 0, 1))) = uint8(v314)
											v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(base.Ui32(v310)>>(uint(int32(4))%32)))), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))) = uint8(v319)
											v324 = v299 + int32(2)
											v326 = v298 - v307
											if v326 != 0 {
												v296 = v296 + v307
												v298 = v326
												v299 = v324
												continue
											} else {
												break
											}
											break
										}
										v334 = v324
									}
								}
							} else {
								v35 = l1 & int32(-16)
								v37 = v35 << (uint(int32(1)) % 32)
								v44 = l2
								v46 = l0
								v50 = v35
								for {
									v52 = int32(15941136)
									v53 = int32(0)
									v54, v54__h = base.Simd_p_v128_load(m, v46, v53)
									v55 = int32(4)
									v56, v56__h = base.Simd_p_i8x16_shr_u(v54, v54__h, v55)
									v59 = int32(3)
									v62 = int32(2)
									v65 = int32(1)
									v57, v57__h, v58, v58__h, v71, v71__h, v84, v84__h = base.Simd_p_fx1008(m, v56, v56__h)
									v85, v85__h = base.Simd_p_i32x4_extend_high_i16x8_u(v84, v84__h)
									v98, v98__h = base.Simd_p_i32x4_extend_low_i16x8_u(v84, v84__h)
									v112, v112__h = base.Simd_p_v128_load8_splat(m, v52+base.Simd_p_i32x4_extract_lane(v98, v98__h, v53), v53)
									v115, v115__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v98, v98__h, v65), v53, v65, v112, v112__h)
									v118, v118__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v98, v98__h, v62), v53, v62, v115, v115__h)
									v121, v121__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v98, v98__h, v59), v53, v59, v118, v118__h)
									v124, v124__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v85, v85__h, v53), v53, v55, v121, v121__h)
									v126 = int32(5)
									v127, v127__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v85, v85__h, v65), v53, v126, v124, v124__h)
									v129 = int32(6)
									v130, v130__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v85, v85__h, v62), v53, v129, v127, v127__h)
									v132 = int32(7)
									v133, v133__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v85, v85__h, v59), v53, v132, v130, v130__h)
									v135 = int32(8)
									v136, v136__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v71, v71__h, v53), v53, v135, v133, v133__h)
									v138 = int32(9)
									v139, v139__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v71, v71__h, v65), v53, v138, v136, v136__h)
									v141 = int32(10)
									v142, v142__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v71, v71__h, v62), v53, v141, v139, v139__h)
									v144 = int32(11)
									v145, v145__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v71, v71__h, v59), v53, v144, v142, v142__h)
									v147 = int32(12)
									v148, v148__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v58, v58__h, v53), v53, v147, v145, v145__h)
									v150 = int32(13)
									v151, v151__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v58, v58__h, v65), v53, v150, v148, v148__h)
									v153 = int32(14)
									v154, v154__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v58, v58__h, v62), v53, v153, v151, v151__h)
									v156 = int32(15)
									v157, v157__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v58, v58__h, v59), v53, v156, v154, v154__h)
									v159, v159__h, v160, v160__h, v161, v161__h, v174, v174__h = base.Simd_p_fx1009(m, v54, v54__h, 0xf0f0f0f0f0f0f0f, 0xf0f0f0f0f0f0f0f)
									v187, v187__h, v188, v188__h, v201, v201__h = base.Simd_p_fx1010(m, v159, v159__h)
									v215, v215__h = base.Simd_p_v128_load8_splat(m, v52+base.Simd_p_i32x4_extract_lane(v201, v201__h, v53), v53)
									v218, v218__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v201, v201__h, v65), v53, v65, v215, v215__h)
									v221, v221__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v201, v201__h, v62), v53, v62, v218, v218__h)
									v224, v224__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v201, v201__h, v59), v53, v59, v221, v221__h)
									v227, v227__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v188, v188__h, v53), v53, v55, v224, v224__h)
									v230, v230__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v188, v188__h, v65), v53, v126, v227, v227__h)
									v233, v233__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v188, v188__h, v62), v53, v129, v230, v230__h)
									v236, v236__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v188, v188__h, v59), v53, v132, v233, v233__h)
									v239, v239__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v174, v174__h, v53), v53, v135, v236, v236__h)
									v242, v242__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v174, v174__h, v65), v53, v138, v239, v239__h)
									v245, v245__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v174, v174__h, v62), v53, v141, v242, v242__h)
									v248, v248__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v174, v174__h, v59), v53, v144, v245, v245__h)
									v251, v251__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v161, v161__h, v53), v53, v147, v248, v248__h)
									v254, v254__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v161, v161__h, v65), v53, v150, v251, v251__h)
									v257, v257__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v161, v161__h, v62), v53, v153, v254, v254__h)
									v260, v260__h = base.Simd_p_v128_load8_lane(m, v52+base.Simd_p_i32x4_extract_lane(v161, v161__h, v59), v53, v156, v257, v257__h)
									v263 = int32(16)
									v262, v262__h, v266, v266__h = base.Simd_p_fx1011(m, v44, v263, v53, v157, v157__h, v260, v260__h)
									v274 = v50 - v263
									if v274 != 0 {
										v44 = v44 + int32(32)
										v46 = v46 + v263
										v50 = v274
										continue
									} else {
										break
									}
									break
								}
								if l1 == v35 {
									v334 = v37
								} else {
									v283 = v37
									v285 = v35
									v296 = l0 + v285
									v298 = l1 - v285
									v299 = v283
									for {
										v306 = l2 + v299
										v307 = int32(1)
										v309 = int32(15941136)
										v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
										v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v310&int32(15))), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v307)), 0, 1))) = uint8(v314)
										v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(base.Ui32(v310)>>(uint(int32(4))%32)))), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))) = uint8(v319)
										v324 = v299 + int32(2)
										v326 = v298 - v307
										if v326 != 0 {
											v296 = v296 + v307
											v298 = v326
											v299 = v324
											continue
										} else {
											break
										}
										break
									}
									v334 = v324
								}
							}
						}
						v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v348 = v341
						v349 = v334
					}
					if base.Ui32(v349) < base.Ui32(v348) {
						v358 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v349)), 0, 1))) = uint8(v358)
						v362 = v349 | int32(1)
					} else {
						v362 = v349
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v362
					v369 = int32(0)
				}
			}
		}
	}
	return v369
}
func F_Base64_Decode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v339 int32
	_ = v339
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v451 int32
	_ = v451
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v607 int32
	_ = v607
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v682, v682__h uint64
	_, _ = v682, v682__h
	var v688 int32
	_ = v688
	var v705, v705__h uint64
	_, _ = v705, v705__h
	var v734, v734__h uint64
	_, _ = v734, v734__h
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v749 int32
	_ = v749
	var v755 int32
	_ = v755
	var v798 int32
	_ = v798
	var v800, v800__h uint64
	_, _ = v800, v800__h
	var v802 int32
	_ = v802
	var v813 int32
	_ = v813
	var v819 int32
	_ = v819
	var v862 int32
	_ = v862
	var v867, v867__h uint64
	_, _ = v867, v867__h
	var v888 int32
	_ = v888
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v897 int32
	_ = v897
	var v902 int32
	_ = v902
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v921 int32
	_ = v921
	var v924 int32
	_ = v924
	var v926 int32
	_ = v926
	var v939 int32
	_ = v939
	var v959 int32
	_ = v959
	var v967 int32
	_ = v967
	var v970 int32
	_ = v970
	var v982 int32
	_ = v982
	var v1006 int32
	_ = v1006
	v5 = int32(0)
	if base.Ui32(l1) < base.Ui32(int32(4)) {
		v939 = v5
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v1006
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v982
	v1006 = int32(0)
	goto L1
L3:
	;
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v967) <= base.Ui32(v959) {
		v982 = v959
		goto L2
	} else {
		goto L163
	}
L4:
	;
	if l2 == int32(0) {
		v982 = v939
		goto L2
	} else {
		goto L162
	}
L5:
	;
	v24 = l1
	v29 = v5
	v33 = v5
	goto L6
L6:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v29)), 0, 1))))
	if v42 != int32(32) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v959 = v924
	goto L3
L8:
	;
	v94 = v80 & int32(255)
	switch v94 - int32(10) {
	case 0, 3:
		goto L17
	default:
		v124 = v76
		v125 = v79
		v126 = v80
		goto L16
	}
L9:
	;
	v76 = v24
	v79 = v29
	v80 = v42
	goto L8
L10:
	;
	goto L11
L11:
	;
	v46 = v24
	v51 = v29
	goto L12
L12:
	;
	v63 = int32(1)
	v64 = v51 + v63
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+(l0+int32(1)))), 0, 1))))
	v68 = v46 - v63
	if base.Ui32(v68) < base.Ui32(int32(2)) {
		v76 = v68
		v79 = v64
		v80 = v66
		goto L8
	} else {
		goto L14
	}
L13:
	;
	v76 = v68
	v79 = v64
	v80 = v66
	goto L8
L14:
	;
	if v66&int32(255) == int32(32) {
		v46 = v68
		v51 = v64
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	if v126&int32(255) == int32(32) {
		goto L28
	} else {
		goto L29
	}
L17:
	;
	v97 = int32(1)
	v98 = v79 + v97
	v100 = v76 - v97
	if v100 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v112&int32(255) != int32(10) {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v111 = v98
	v112 = v80
	v113 = v100
	goto L18
L20:
	;
	if v94 != int32(13) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v105 = int32(2)
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v98)), 0, 1))))
	v111 = v79 + v105
	v112 = v108
	v113 = v76 - v105
	goto L18
L22:
	;
	return int32(-154)
L23:
	;
	goto L24
L24:
	;
	if v113 == int32(0) {
		v939 = v33
		goto L4
	} else {
		goto L25
	}
L25:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v111)), 0, 1))))
	v124 = v113
	v125 = v111
	v126 = v123
	goto L16
L26:
	;
	if v176&int32(255) == int32(0) {
		v939 = v33
		goto L4
	} else {
		goto L36
	}
L27:
	;
	v142 = v134
	v145 = v125 + int32(1)
	goto L32
L28:
	;
	v134 = v124 - int32(1)
	if v134 == int32(0) {
		v939 = v33
		goto L4
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v125)), 0, 1))))
	v168 = v124
	v171 = v125
	v176 = v140
	goto L26
L31:
	;
	goto L27
L32:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v145)), 0, 1))))
	if v160 != int32(32) {
		v168 = v142
		v171 = v145
		v176 = v160
		goto L26
	} else {
		goto L34
	}
L33:
	;
	v939 = v33
	goto L4
L34:
	;
	v163 = int32(1)
	v166 = v142 - v163
	if v166 != 0 {
		v142 = v166
		v145 = v145 + v163
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v189 = int32(-132)
	v191 = v168 - int32(1)
	if v191 == int32(0) {
		v1006 = v189
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v194 = int32(1)
	v195 = v171 + v194
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v195)), 0, 1))))
	if v191 == v194 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v255 = v241 & int32(255)
	switch v255 - int32(10) {
	case 0, 3:
		goto L50
	default:
		v285 = v237
		v286 = v240
		v287 = v241
		goto L49
	}
L39:
	;
	v237 = v191
	v240 = v195
	v241 = v197
	goto L38
L40:
	;
	goto L41
L41:
	;
	if v197&int32(255) != int32(32) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v237 = v191
	v240 = v195
	v241 = v197
	goto L38
L43:
	;
	goto L44
L44:
	;
	v205 = v191
	v210 = v195
	goto L45
L45:
	;
	v222 = int32(1)
	v223 = v210 + v222
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v210+v222)), 0, 1))))
	v229 = v205 - v222
	if base.Ui32(v229) < base.Ui32(int32(2)) {
		v237 = v229
		v240 = v223
		v241 = v227
		goto L38
	} else {
		goto L47
	}
L46:
	;
	v237 = v229
	v240 = v223
	v241 = v227
	goto L38
L47:
	;
	if v227&int32(255) == int32(32) {
		v205 = v229
		v210 = v223
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	if v287&int32(255) == int32(32) {
		goto L61
	} else {
		goto L62
	}
L50:
	;
	v258 = int32(1)
	v259 = v240 + v258
	v261 = v237 - v258
	if v261 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if v273&int32(255) != int32(10) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	v272 = v259
	v273 = v241
	v274 = v261
	goto L51
L53:
	;
	if v255 != int32(13) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v266 = int32(2)
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v259)), 0, 1))))
	v272 = v240 + v266
	v273 = v269
	v274 = v237 - v266
	goto L51
L55:
	;
	return int32(-154)
L56:
	;
	goto L57
L57:
	;
	if v274 == int32(0) {
		v1006 = v189
		goto L1
	} else {
		goto L58
	}
L58:
	;
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v272)), 0, 1))))
	v285 = v274
	v286 = v272
	v287 = v284
	goto L49
L59:
	;
	v347 = v329 - int32(1)
	if v347 == int32(0) {
		v1006 = v189
		goto L1
	} else {
		goto L69
	}
L60:
	;
	v303 = v295
	v306 = v286 + int32(1)
	goto L65
L61:
	;
	v295 = v285 - int32(1)
	if v295 == int32(0) {
		v1006 = v189
		goto L1
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v286)), 0, 1))))
	v329 = v285
	v332 = v286
	v339 = v301
	goto L59
L64:
	;
	goto L60
L65:
	;
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v306)), 0, 1))))
	if v321 != int32(32) {
		v329 = v303
		v332 = v306
		v339 = v321
		goto L59
	} else {
		goto L67
	}
L66:
	;
	v1006 = v189
	goto L1
L67:
	;
	v324 = int32(1)
	v327 = v303 - v324
	if v327 != 0 {
		v303 = v327
		v306 = v306 + v324
		goto L65
	} else {
		goto L68
	}
L68:
	;
	goto L66
L69:
	;
	v350 = int32(1)
	v351 = v332 + v350
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v351)), 0, 1))))
	if v347 == v350 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v411 = v397 & int32(255)
	switch v411 - int32(10) {
	case 0, 3:
		goto L82
	default:
		v441 = v393
		v442 = v396
		v443 = v397
		goto L81
	}
L71:
	;
	v393 = v347
	v396 = v351
	v397 = v353
	goto L70
L72:
	;
	goto L73
L73:
	;
	if v353&int32(255) != int32(32) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v393 = v347
	v396 = v351
	v397 = v353
	goto L70
L75:
	;
	goto L76
L76:
	;
	v361 = v347
	v366 = v351
	goto L77
L77:
	;
	v378 = int32(1)
	v379 = v366 + v378
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v366+v378)), 0, 1))))
	v385 = v361 - v378
	if base.Ui32(v385) < base.Ui32(int32(2)) {
		v393 = v385
		v396 = v379
		v397 = v383
		goto L70
	} else {
		goto L79
	}
L78:
	;
	v393 = v385
	v396 = v379
	v397 = v383
	goto L70
L79:
	;
	if v383&int32(255) == int32(32) {
		v361 = v385
		v366 = v379
		goto L77
	} else {
		goto L80
	}
L80:
	;
	goto L78
L81:
	;
	if v443&int32(255) == int32(32) {
		goto L93
	} else {
		goto L94
	}
L82:
	;
	v414 = int32(1)
	v415 = v396 + v414
	v417 = v393 - v414
	if v417 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	if v429&int32(255) != int32(10) {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	v428 = v415
	v429 = v397
	v430 = v417
	goto L83
L85:
	;
	if v411 != int32(13) {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v422 = int32(2)
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v415)), 0, 1))))
	v428 = v396 + v422
	v429 = v425
	v430 = v393 - v422
	goto L83
L87:
	;
	return int32(-154)
L88:
	;
	goto L89
L89:
	;
	if v430 == int32(0) {
		v1006 = v189
		goto L1
	} else {
		goto L90
	}
L90:
	;
	v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v428)), 0, 1))))
	v441 = v430
	v442 = v428
	v443 = v440
	goto L81
L91:
	;
	v503 = v485 - int32(1)
	if v503 == int32(0) {
		v1006 = v189
		goto L1
	} else {
		goto L101
	}
L92:
	;
	v459 = v451
	v462 = v442 + int32(1)
	goto L97
L93:
	;
	v451 = v441 - int32(1)
	if v451 == int32(0) {
		v1006 = v189
		goto L1
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v442)), 0, 1))))
	v485 = v441
	v488 = v442
	v492 = v457
	goto L91
L96:
	;
	goto L92
L97:
	;
	v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v462)), 0, 1))))
	if v477 != int32(32) {
		v485 = v459
		v488 = v462
		v492 = v477
		goto L91
	} else {
		goto L99
	}
L98:
	;
	v1006 = v189
	goto L1
L99:
	;
	v480 = int32(1)
	v483 = v459 - v480
	if v483 != 0 {
		v459 = v483
		v462 = v462 + v480
		goto L97
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	v506 = int32(1)
	v507 = v488 + v506
	v509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v507)), 0, 1))))
	if v503 == v506 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	v567 = v553 & int32(255)
	switch v567 - int32(10) {
	case 0, 3:
		goto L114
	default:
		v597 = v549
		v598 = v552
		v599 = v553
		goto L113
	}
L103:
	;
	v549 = v503
	v552 = v507
	v553 = v509
	goto L102
L104:
	;
	goto L105
L105:
	;
	if v509&int32(255) != int32(32) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v549 = v503
	v552 = v507
	v553 = v509
	goto L102
L107:
	;
	goto L108
L108:
	;
	v517 = v503
	v522 = v507
	goto L109
L109:
	;
	v534 = int32(1)
	v535 = v522 + v534
	v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v522+v534)), 0, 1))))
	v541 = v517 - v534
	if base.Ui32(v541) < base.Ui32(int32(2)) {
		v549 = v541
		v552 = v535
		v553 = v539
		goto L102
	} else {
		goto L111
	}
L110:
	;
	v549 = v541
	v552 = v535
	v553 = v539
	goto L102
L111:
	;
	if v539&int32(255) == int32(32) {
		v517 = v541
		v522 = v535
		goto L109
	} else {
		goto L112
	}
L112:
	;
	goto L110
L113:
	;
	if v599&int32(255) == int32(32) {
		goto L125
	} else {
		goto L126
	}
L114:
	;
	v570 = int32(1)
	v571 = v552 + v570
	v573 = v549 - v570
	if v573 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	if v585&int32(255) != int32(10) {
		goto L119
	} else {
		goto L120
	}
L116:
	;
	v584 = v571
	v585 = v553
	v586 = v573
	goto L115
L117:
	;
	if v567 != int32(13) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v578 = int32(2)
	v581 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v571)), 0, 1))))
	v584 = v552 + v578
	v585 = v581
	v586 = v549 - v578
	goto L115
L119:
	;
	return int32(-154)
L120:
	;
	goto L121
L121:
	;
	if v586 == int32(0) {
		v1006 = v189
		goto L1
	} else {
		goto L122
	}
L122:
	;
	v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v584)), 0, 1))))
	v597 = v586
	v598 = v584
	v599 = v596
	goto L113
L123:
	;
	v659 = v492 & int32(255)
	v661 = base.B2i32(v659 != int32(61))
	if v659 != int32(61) {
		goto L133
	} else {
		goto L134
	}
L124:
	;
	v615 = v607
	v618 = v598 + int32(1)
	goto L129
L125:
	;
	v607 = v597 - int32(1)
	if v607 == int32(0) {
		v1006 = v189
		goto L1
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v613 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v598)), 0, 1))))
	v641 = v597
	v644 = v598
	v646 = v613
	goto L123
L128:
	;
	goto L124
L129:
	;
	v633 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v618)), 0, 1))))
	if v633 != int32(32) {
		v641 = v615
		v644 = v618
		v646 = v633
		goto L123
	} else {
		goto L131
	}
L130:
	;
	v1006 = v189
	goto L1
L131:
	;
	v636 = int32(1)
	v639 = v615 - v636
	if v639 != 0 {
		v615 = v639
		v618 = v618 + v636
		goto L129
	} else {
		goto L132
	}
L132:
	;
	goto L130
L133:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v670 = v33 + int32(1)
	v673 = v646 & int32(255)
	if base.Ui32(v668) < base.Ui32(v670+v661+base.B2i32(v673 != int32(61))) {
		v1006 = v189
		goto L1
	} else {
		goto L136
	}
L134:
	;
	if v646&int32(255) == int32(61) {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	return int32(-154)
L136:
	;
	v688 = int32(8)
	__sv2, __sv2__h = base.Simd_p_i8x16_splat(v339)
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(1), v176)
	v682, v682__h, v705, v705__h = base.Simd_p_fx1002(m, __sv1, __sv1__h, 0xffffffd0ffffffd0, 0xffffffd0ffffffd0)
	__sv5, __sv5__h = base.Simd_p_fx1003(m, v682, v682__h, 0xffffff9fffffff9f, 0xffffff9fffffff9f, 0xffffff85ffffff85, 0xffffff85ffffff85, 0xffffffbaffffffba, 0xffffffbaffffffba, 0xffffffbfffffffbf, 0xffffffbfffffffbf, 0xffffffa5ffffffa5, 0xffffffa5ffffffa5, 0xffffffc0ffffffc0, 0xffffffc0ffffffc0)
	__sv6, __sv6__h = base.Simd_p_fx1004(m, v705, v705__h, v682, v682__h, 0x1ffc60001ffc6, 0x1ffc60001ffc6, 0x500000005, 0x500000005)
	__sv4, __sv4__h = base.Simd_p_v128_or(__sv5, __sv5__h, __sv6, __sv6__h)
	__sv7, __sv7__h = base.Simd_p_fx1005(m, v682, v682__h, 0x1ffd10001ffd1, 0x1ffd10001ffd1, v705, v705__h, 0x1100000011, 0x1100000011)
	__sv3, __sv3__h = base.Simd_p_v128_or(__sv4, __sv4__h, __sv7, __sv7__h)
	__sv8, __sv8__h = base.Simd_p_fx1006(m, v682, v682__h, 0xffd50000ffd5, 0xffd50000ffd5, 0xffd40000ffd4, 0xffd40000ffd4, 0x1400000014, 0x1400000014)
	v734, v734__h = base.Simd_p_v128_or(__sv3, __sv3__h, __sv8, __sv8__h)
	v735 = int32(0)
	v738 = base.B2i32(v659 == int32(61))
	if v738 == v735 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v749 = int32(8)
	v755 = v659 - int32(48)
	goto L140
L138:
	;
	v798 = v735
	goto L139
L139:
	;
	v800, v800__h = base.Simd_p_i8x16_shuffle(v734, v734__h, v734, v734__h, 0x400, 0x0)
	v802 = base.B2i32(v673 == int32(61))
	if v802 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	v798 = ((v659+int32(20))&int32(base.Ui32(v659+int32(65493)^(v659+int32(65492)))>>(uint(v749)%32)) | ((v659+int32(5))&int32(base.Ui32(v755^(v659+int32(131014)))>>(uint(v749)%32)) | ((v659-int32(70))&((v659-int32(97)^(v659-int32(123)))>>(uint(v749)%32)) | (v659+int32(-64))&((v659-int32(65)^(v659-int32(91)))>>(uint(v749)%32))) | (v659+int32(17))&int32(base.Ui32(v659+int32(131025)^v755)>>(uint(v749)%32))) - int32(1)) & int32(255)
	goto L139
L141:
	;
	v813 = int32(8)
	v819 = v673 - int32(48)
	goto L144
L142:
	;
	v862 = v735
	goto L143
L143:
	;
	v867, v867__h = base.Simd_p_fx1007(m, v800, v800__h, 0x0, 0x0)
	if base.Simd_p_i32x4_extract_lane(v867, v867__h, int32(2))&int32(1) != 0 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	v862 = ((v673+int32(20))&int32(base.Ui32(v673+int32(65493)^(v673+int32(65492)))>>(uint(v813)%32)) | ((v673+int32(5))&int32(base.Ui32(v819^(v673+int32(131014)))>>(uint(v813)%32)) | ((v673-int32(70))&((v673-int32(97)^(v673-int32(123)))>>(uint(v813)%32)) | (v673+int32(-64))&((v673-int32(65)^(v673-int32(91)))>>(uint(v813)%32))) | (v673+int32(17))&int32(base.Ui32(v673+int32(131025)^v819)>>(uint(v813)%32))) - int32(1)) & int32(255)
	goto L143
L145:
	;
	return int32(-154)
L146:
	;
	goto L147
L147:
	;
	if base.Simd_p_i32x4_extract_lane(v867, v867__h, int32(0))&int32(1) != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	return int32(-154)
L149:
	;
	goto L150
L150:
	;
	if v798 == int32(255) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	return int32(-154)
L152:
	;
	goto L153
L153:
	;
	if v862 == int32(255) {
		v1006 = int32(-154)
		goto L1
	} else {
		goto L154
	}
L154:
	;
	v888 = int32(1)
	v892 = int32(4)
	v894 = int32(0)
	v897 = base.Simd_p_i32x4_extract_lane(v734, v734__h, v894) - v888
	v902 = base.Simd_p_i8x16_extract_lane_u(v800, v800__h, v888)<<(uint(int32(2))%32) - v892 | int32(base.Ui32(v897&int32(240))>>(uint(v892)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v33)), 0, 1))) = uint8(v902)
	if v738 == v894 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v909 = int32(2)
	v911 = v897<<(uint(int32(4))%32) | int32(base.Ui32(v798)>>(uint(v909)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v670)), 0, 1))) = uint8(v911)
	v915 = v33 + v909
	goto L157
L156:
	;
	v915 = v670
	goto L157
L157:
	;
	if v673 == int32(61) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v959 = v915
	goto L3
L159:
	;
	goto L160
L160:
	;
	v916 = int32(1)
	v921 = v862 | v798<<(uint(int32(6))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v915)), 0, 1))) = uint8(v921)
	v924 = v915 + v916
	v926 = v641 - v916
	if base.Ui32(int32(3)) < base.Ui32(v926) {
		v24 = v926
		v29 = v644 + v916
		v33 = v924
		goto L6
	} else {
		goto L161
	}
L161:
	;
	goto L7
L162:
	;
	v959 = v939
	goto L3
L163:
	;
	v970 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v959)), 0, 1))) = uint8(v970)
	v982 = v959
	goto L2
}
func F_Base64_SkipNewline(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v129 int32
	_ = v129
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-132)
L2:
	;
	goto L3
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v14)), 0, 1))))
	if v9 == int32(1) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	switch v46 - int32(10) {
	case 0, 3:
		goto L17
	default:
		v77 = v44
		v78 = v45
		v79 = v46
		goto L16
	}
L5:
	;
	v44 = v9
	v45 = v14
	v46 = v16
	goto L4
L6:
	;
	goto L7
L7:
	;
	if v16 != int32(32) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v44 = v9
	v45 = v14
	v46 = v16
	goto L4
L9:
	;
	goto L10
L10:
	;
	v26 = v9
	v29 = v14
	goto L11
L11:
	;
	v31 = int32(1)
	v32 = v29 + v31
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+(l0+int32(1)))), 0, 1))))
	v36 = v26 - v31
	if base.Ui32(v36) < base.Ui32(int32(2)) {
		v44 = v36
		v45 = v32
		v46 = v34
		goto L4
	} else {
		goto L13
	}
L12:
	;
	v44 = v36
	v45 = v32
	v46 = v34
	goto L4
L13:
	;
	if v34 == int32(32) {
		v26 = v36
		v29 = v32
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	return v129
L16:
	;
	if v79 != int32(32) {
		v113 = v77
		v114 = v78
		goto L26
	} else {
		goto L27
	}
L17:
	;
	v51 = int32(1)
	v52 = v45 + v51
	v54 = v44 - v51
	if v54 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v66 != int32(10) {
		v129 = int32(-154)
		goto L15
	} else {
		goto L22
	}
L19:
	;
	v65 = v54
	v66 = v46
	v67 = v52
	goto L18
L20:
	;
	if v46 != int32(13) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v59 = int32(2)
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v52)), 0, 1))))
	v65 = v44 - v59
	v66 = v62
	v67 = v45 + v59
	goto L18
L22:
	;
	if v65 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	return int32(-132)
L24:
	;
	goto L25
L25:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v67)), 0, 1))))
	v77 = v65
	v78 = v67
	v79 = v76
	goto L16
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v114
	v129 = int32(0)
	goto L15
L27:
	;
	v85 = v77 - int32(1)
	if v85 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(-132)
L29:
	;
	goto L30
L30:
	;
	v95 = v85
	v96 = v78 + int32(1)
	goto L31
L31:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v96)), 0, 1))))
	if v101 != int32(32) {
		v113 = v95
		v114 = v96
		goto L26
	} else {
		goto L33
	}
L32:
	;
	return int32(-132)
L33:
	;
	v104 = int32(1)
	v107 = v95 - v104
	if v107 != 0 {
		v95 = v107
		v96 = v96 + v104
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
}
func F_BuildMessage(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v224, v224__h uint64
	_, _ = v224, v224__h
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v299 int32
	_ = v299
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v386 int32
	_ = v386
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v477 int32
	_ = v477
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v512 int32
	_ = v512
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v527 int32
	_ = v527
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v544 int64
	_ = v544
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v561 int32
	_ = v561
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v609 int32
	_ = v609
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v626 int32
	_ = v626
	var v630 int32
	_ = v630
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v662 int32
	_ = v662
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v718 int32
	_ = v718
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v733 int32
	_ = v733
	var v738 int32
	_ = v738
	var v749 int32
	_ = v749
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v763 int32
	_ = v763
	var v774 int32
	_ = v774
	v6 = l5
	v16 = m.G0
	v18 = v16 + int32(-64)
	m.G0 = v18
	v20 = int32(-173)
	if l0 == int32(0) {
		v774 = v20
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v18 - int32(-64)
	return v774
L2:
	;
	if l7 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v28&int32(2097152) != 0 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	if l1 == int32(0) {
		v774 = v20
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if l1|l3 != 0 {
		v774 = v20
		goto L1
	} else {
		goto L9
	}
L7:
	;
	if l3 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v774 = v20
	goto L1
L9:
	;
	goto L3
L10:
	;
	v31 = F_BuildTls13Message(m, l0, l1, l2, l3, l4, v6, l6, l7, l8)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v35 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 833, 1))) = uint8(v35)
	v37, v37__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v18, int32(32), v37, v37__h)
	base.Simd_p_v128_store(m, v18, int32(16), v37, v37__h)
	v43 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4))) = v43
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 1))) = uint8(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 8))) = int64(21474836485)
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v51
	v55 = l4 + v51 + int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v55
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
	switch v57 - v35 {
	case 0:
		goto L20
	case 1:
		goto L19
	default:
		v103 = v43
		v104 = v55
		goto L16
	}
L13:
	;
	return int32(0)
L14:
	;
	v774 = v31
	goto L1
L15:
	;
	v754 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 833, 1))) = uint8(v754)
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4)))
	if v756 == v754 {
		v774 = v749
		goto L1
	} else {
		goto L190
	}
L16:
	;
	if l7 != 0 {
		v749 = v104
		goto L15
	} else {
		goto L32
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v101
	v103 = v97
	v104 = v101
	goto L16
L18:
	;
	v89 = base.I32_rem_u_s(v86-int32(4), v60)
	if v89 != 0 {
		goto L29
	} else {
		goto L30
	}
L19:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
	if v74 != int32(9) {
		goto L26
	} else {
		goto L27
	}
L20:
	;
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 502, 2))))
	if v60 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v749 = int32(-192)
	goto L15
L22:
	;
	goto L23
L23:
	;
	if v28&int32(1048576) == int32(0) {
		v85 = v43
		v86 = v55
		goto L18
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v60
	v69 = v55 + v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v69
	if base.Ui32(v60) <= base.Ui32(int32(16)) {
		v85 = v60
		v86 = v69
		goto L18
	} else {
		goto L25
	}
L25:
	;
	v749 = int32(-132)
	goto L15
L26:
	;
	v77 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v77
	v80 = v77
	goto L28
L27:
	;
	v80 = v43
	goto L28
L28:
	;
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
	v97 = v80
	v101 = v81 + (v80 - v51) + v55
	goto L17
L29:
	;
	v92 = v60 - v89
	goto L31
L30:
	;
	v92 = int32(0)
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v92
	v97 = v85
	v101 = v86 + v92 + int32(1)
	goto L17
L32:
	;
	if base.Ui32(l2) < base.Ui32(v104) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v749 = int32(-132)
	goto L15
L34:
	;
	goto L35
L35:
	;
	if v103 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v110 = v16 + int32(-20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = v110
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v113 = F_wc_RNG_GenerateBlock(m, v112, v110, v103)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L13
	} else {
		goto L39
	}
L37:
	;
	v118 = v104
	v119 = int32(5)
	goto L38
L38:
	;
	v120 = v118 - v119
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 2))) = uint16(v120)
	if l1 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	if v113 != 0 {
		v749 = v113
		goto L15
	} else {
		goto L40
	}
L40:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	v118 = v115
	v119 = v116
	goto L38
L41:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	if v151 != 0 {
		goto L50
	} else {
		goto L51
	}
L42:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v124)
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v126)
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(int32(4)) <= base.Ui32(v128) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v132 = int32(3)
	goto L45
L44:
	;
	v132 = v128
	goto L45
L45:
	;
	if v126 != int32(3) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v135 = v128
	goto L48
L47:
	;
	v135 = v132
	goto L48
L48:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v135)
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v137&int32(64) != 0 {
		goto L41
	} else {
		goto L49
	}
L49:
	;
	v140 = int32(8)
	v146 = v120<<(uint(v140)%32) | int32(base.Ui32(v120&int32(65280))>>(uint(v140)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 2))) = uint16(v146)
	goto L41
L50:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v151) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	v180 = v150
	goto L52
L52:
	;
	if l4 != 0 {
		goto L59
	} else {
		goto L60
	}
L53:
	;
	v157 = int32(-1)
	goto L55
L54:
	;
	v157 = int32(0)
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 4))) = v157
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 4)))
	v166 = v159&int32(16) | v151&(v162^int32(-1))
	if v166 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	base.MemoryCopy(m, l1+v150, v152, v166)
	goto L58
L57:
	;
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 4))) = v157
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 4)))
	v180 = v170&int32(16) | v151&(v173^int32(-1)) + v150
	goto L52
L59:
	;
	base.MemoryCopy(m, l1+v180, l3, l4)
	goto L61
L60:
	;
	goto L61
L61:
	;
	v185 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 833, 1))) = uint8(v185)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = l4 + v180
	if v6 != int32(22) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
	if v208 == int32(1) {
		goto L69
	} else {
		goto L70
	}
L63:
	;
	if l6 == int32(0) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v193 = int32(-173)
	if l1 == int32(0) {
		v749 = v193
		goto L15
	} else {
		goto L65
	}
L65:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v196 == int32(0) {
		v749 = v193
		goto L15
	} else {
		goto L66
	}
L66:
	;
	v200 = int32(5)
	v205 = F_HashRaw(m, l0, l1+v151+v200, v119+l4-v200)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L13
	} else {
		goto L67
	}
L67:
	;
	if v205 != 0 {
		v749 = v205
		goto L15
	} else {
		goto L68
	}
L68:
	;
	goto L62
L69:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v213 = v211 + v212
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v217 = v215 + int32(1)
	if base.Ui32(int32(16)) <= base.Ui32(v217) {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	v310 = v208
	goto L71
L71:
	;
	v315 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 833, 1))) = uint8(v315)
	if v310&int32(255) != int32(2) {
		goto L83
	} else {
		goto L84
	}
L72:
	;
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
	v310 = v299
	goto L71
L73:
	;
	v222 = v217 & int32(-16)
	v224, v224__h = base.Simd_p_i8x16_splat(v215)
	v230 = v222
	v235 = l1 + v213
	goto L76
L74:
	;
	v249 = v213
	v254 = int32(0)
	goto L75
L75:
	;
	v270 = v254
	v273 = l1 + v249
	goto L80
L76:
	;
	base.Simd_p_v128_store(m, v235, int32(0), v224, v224__h)
	v242 = int32(16)
	v245 = v230 - v242
	if v245 != 0 {
		v230 = v245
		v235 = v235 + v242
		goto L76
	} else {
		goto L78
	}
L77:
	;
	if v217 == v222 {
		goto L72
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	v249 = v213 + v222
	v254 = v222
	goto L75
L80:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 1))) = uint8(v215)
	v279 = int32(1)
	v282 = v270 + v279
	if base.Ui32(v282) <= base.Ui32(v215) {
		v270 = v282
		v273 = v273 + v279
		goto L80
	} else {
		goto L82
	}
L81:
	;
	goto L72
L82:
	;
	goto L81
L83:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 1))))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	v331 = m.T0[v330].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1+v321, v323+(l1+v324), l4, int32(-1), v328, int32(0), l9)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L13
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v334 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 833, 1))) = uint8(v334)
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	v337 = l1 + v336
	v338 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 2))))
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 1))))
	v340 = int32(0)
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))))
	switch v343 {
	case 0:
		goto L93
	case 1:
		goto L92
	case 2:
		v556 = v340
		goto L91
	default:
		v630 = v340
		goto L90
	}
L86:
	;
	if v331 != 0 {
		v749 = v331
		goto L15
	} else {
		goto L87
	}
L87:
	;
	goto L85
L88:
	;
	if v656 != 0 {
		goto L161
	} else {
		goto L162
	}
L89:
	;
	v656 = v640
	goto L88
L90:
	;
	v638 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))) = uint8(v638)
	v640 = v630
	goto L89
L91:
	;
	v561 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
	if base.Ui32(int32(1)) < base.Ui32((v561-int32(7))&int32(255)) {
		goto L147
	} else {
		goto L148
	}
L92:
	;
	if v337 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L93:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
	if v345 == int32(0) {
		v656 = int32(-314)
		goto L88
	} else {
		goto L94
	}
L94:
	;
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
	if base.Ui32(int32(14)) < base.Ui32(v348) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v386 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))) = uint8(v386)
	goto L92
L96:
	;
	if int32(1)<<(uint(v348)%32)&int32(16768) == int32(0) {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v357 = int32(0)
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	if v358 == v357 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v362 = F_wolfSSL_Malloc(m, int32(13))
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L13
	} else {
		goto L101
	}
L99:
	;
	v367 = v357
	goto L100
L100:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	if v368 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = v362
	v367 = base.B2i32(v362 == int32(0))
	goto L100
L102:
	;
	v372 = F_wolfSSL_Malloc(m, int32(12))
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L13
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	if v367 == int32(0) {
		goto L95
	} else {
		goto L108
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v372
	v375 = int32(-125)
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	if v376 == int32(0) {
		v640 = v375
		goto L89
	} else {
		goto L106
	}
L106:
	;
	if v372 == int32(0) {
		v640 = v375
		goto L89
	} else {
		goto L107
	}
L107:
	;
	goto L95
L108:
	;
	v656 = int32(-125)
	goto L88
L109:
	;
	v553 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))) = uint8(v553)
	v556 = v548
	goto L91
L110:
	;
	v548 = int32(-173)
	goto L109
L111:
	;
	goto L112
L112:
	;
	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
	switch v394 - int32(4) {
	case 0:
		goto L116
	default:
		v548 = int32(-314)
		goto L109
	case 2:
		goto L115
	case 3, 4:
		goto L114
	case 5:
		goto L113
	}
L113:
	;
	v546 = F_ChachaAEADEncrypt(m, l0, v337, v337, v338, v339)
	mBase = m.M
	v548 = v546
	goto L109
L114:
	;
	v402 = v338 - int32(8)
	v403 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
	v404 = v402 - v403
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v407&int32(64) != 0 {
		v419 = int32(0)
		v420 = v340
		goto L117
	} else {
		goto L118
	}
L115:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v400 = F_wc_AesCbcEncrypt(m, v399, v337, v337, v338)
	mBase = m.M
	v548 = v400
	goto L109
L116:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v398 = F_wc_Des3_CbcEncrypt(m, v397, v337, v337, v338)
	mBase = m.M
	v548 = v398
	goto L109
L117:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 8, 1))) = uint8(v339)
	v423 = int32(16)
	v426 = int32(-16711936)
	v428 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 4, 4))) = int32(base.Ui32((v419^base.I32_rotr(v419, v423))&v426)>>(uint(v428)%32)) ^ base.I32_rotr(v419, v428)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 4))) = int32(base.Ui32((v420^base.I32_rotr(v420, v423))&v426)>>(uint(v428)%32)) ^ base.I32_rotr(v420, v428)
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 9, 1))) = uint8(v445)
	v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 12, 1))) = uint8(v404)
	v450 = int32(base.Ui32(v404) >> (uint(v428) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 11, 1))) = uint8(v450)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 10, 1))) = uint8(v447)
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v455 = v337 + v428
	v458 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
	v459 = v402 - v458
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v461 = int32(12)
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v468 = int32(-173)
	if v453 == int32(0) {
		v541 = v468
		goto L121
	} else {
		goto L122
	}
L118:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
	v412 = v410 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v412
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
	if v412 != 0 {
		v419 = v410
		v420 = v414
		goto L117
	} else {
		goto L119
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v414 + int32(1)
	v419 = int32(-1)
	v420 = v414
	goto L117
L120:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v544 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 8))) = v544
	v548 = v541
	goto L109
L121:
	;
	goto L120
L122:
	;
	if v459 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	if v455 == int32(0) {
		v541 = v468
		goto L121
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	if v460 == int32(0) {
		v541 = v468
		goto L121
	} else {
		goto L128
	}
L126:
	;
	if v455 == int32(0) {
		v541 = v468
		goto L121
	} else {
		goto L127
	}
L127:
	;
	goto L125
L128:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 288, 4)))
	if v461 != v477 {
		v541 = v468
		goto L121
	} else {
		goto L129
	}
L129:
	;
	goto L130
L130:
	;
	goto L132
L132:
	;
	if v464 == int32(0) {
		v541 = v468
		goto L121
	} else {
		goto L133
	}
L133:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 280, 4)))
	v485 = v483 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 280, 4))) = v485
	if v485 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 284, 4)))
	v491 = v489 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 284, 4))) = v491
	if v491 == int32(0) {
		v541 = int32(-260)
		goto L121
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	v499 = v453 + int32(248)
	goto L138
L137:
	;
	goto L136
L138:
	;
	base.MemoryCopy(m, v460, v499, v461)
	goto L140
L140:
	;
	v501 = F_wc_AesGcmEncrypt(m, v453, v455, v455, v459, v499, v461, v337+v338-v458, v458, v464, int32(13))
	mBase = m.M
	if v501 != 0 {
		v541 = v501
		goto L121
	} else {
		goto L141
	}
L141:
	;
	v502 = int32(0)
	goto L142
L142:
	;
	v512 = v461
	goto L143
L143:
	;
	v519 = v453 + int32(247) + v512
	v520 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))))
	v522 = v520 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v522)
	if v522&int32(255) == v522 {
		v541 = v502
		goto L121
	} else {
		goto L145
	}
L144:
	;
	v541 = v502
	goto L121
L145:
	;
	v527 = int32(1)
	if v527 < v512 {
		v512 = v512 - v527
		goto L143
	} else {
		goto L146
	}
L146:
	;
	goto L144
L147:
	;
	v630 = v556
	goto L90
L148:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	if v568 == int32(0) {
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v571 = int32(3)
	v572 = base.AtomicFence(m)
	if v568&v571 != 0 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	v626 = base.AtomicFence(m)
	goto L147
L151:
	;
	v575 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 1))) = uint8(v575)
	v578 = v568 + int32(1)
	if v578&int32(3) == v575 {
		v599 = v578
		v600 = v571
		goto L155
	} else {
		goto L156
	}
L152:
	;
	v615 = v568
	v618 = int32(12)
	goto L153
L153:
	;
	if v618 == int32(0) {
		goto L150
	} else {
		goto L160
	}
L154:
	;
	v609 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 3, 1))) = uint8(v609)
	v615 = v568 + int32(4)
	v618 = int32(8)
	goto L153
L155:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 0, 8))) = int64(0)
	if v600 == int32(0) {
		goto L150
	} else {
		goto L159
	}
L156:
	;
	v583 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 1, 1))) = uint8(v583)
	v585 = int32(2)
	v587 = v568 + v585
	if v587&int32(3) == v583 {
		v599 = v587
		v600 = v585
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v592 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 2, 1))) = uint8(v592)
	v594 = int32(3)
	v595 = v568 + v594
	if v595&v594 != 0 {
		goto L154
	} else {
		goto L158
	}
L158:
	;
	v599 = v595
	v600 = int32(1)
	goto L155
L159:
	;
	base.MemoryFill(m, v599+int32(8), int32(0), v600)
	goto L150
L160:
	;
	base.MemoryFill(m, v615, int32(0), v618)
	goto L150
L161:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	v658 = l1 + v657
	v659 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 2))))
	v662 = base.AtomicFence(m)
	if v658&int32(3) == int32(0) {
		v711 = v658
		v712 = v659
		goto L166
	} else {
		goto L167
	}
L162:
	;
	goto L163
L163:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v749 = v738
	goto L15
L164:
	;
	v749 = v656
	goto L15
L165:
	;
	goto L164
L166:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v712) {
		goto L181
	} else {
		goto L182
	}
L167:
	;
	if v659 == int32(0) {
		goto L165
	} else {
		goto L168
	}
L168:
	;
	v669 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 0, 1))) = uint8(v669)
	v671 = int32(1)
	v672 = v659 - v671
	v674 = v658 + v671
	if v674&int32(3) == v669 {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v711 = v674
	v712 = v672
	goto L166
L170:
	;
	goto L171
L171:
	;
	if v672 == int32(0) {
		goto L165
	} else {
		goto L172
	}
L172:
	;
	v681 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 1, 1))) = uint8(v681)
	v683 = int32(2)
	v684 = v659 - v683
	v686 = v658 + v683
	if v686&int32(3) == v681 {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v711 = v686
	v712 = v684
	goto L166
L174:
	;
	goto L175
L175:
	;
	if v684 == int32(0) {
		goto L165
	} else {
		goto L176
	}
L176:
	;
	v693 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 2, 1))) = uint8(v693)
	v695 = int32(3)
	v696 = v659 - v695
	v698 = v658 + v695
	if v698&v695 == v693 {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v711 = v698
	v712 = v696
	goto L166
L178:
	;
	goto L179
L179:
	;
	if v696 == int32(0) {
		goto L165
	} else {
		goto L180
	}
L180:
	;
	v705 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 3, 1))) = uint8(v705)
	v707 = int32(4)
	v711 = v658 + v707
	v712 = v659 - v707
	goto L166
L181:
	;
	v718 = v712 & int32(-4)
	if v718 != 0 {
		goto L184
	} else {
		goto L185
	}
L182:
	;
	v724 = v711
	v725 = v712
	goto L183
L183:
	;
	if v725 == int32(0) {
		goto L187
	} else {
		goto L188
	}
L184:
	;
	base.MemoryFill(m, v711, int32(0), v718)
	goto L186
L185:
	;
	goto L186
L186:
	;
	v724 = v711 + v718
	v725 = v712 & int32(3)
	goto L183
L187:
	;
	v733 = base.AtomicFence(m)
	goto L165
L188:
	;
	if v725 == int32(0) {
		goto L187
	} else {
		goto L189
	}
L189:
	;
	base.MemoryFill(m, v724, int32(0), v725)
	goto L187
L190:
	;
	if v756 == v16+int32(-20) {
		v774 = v749
		goto L1
	} else {
		goto L191
	}
L191:
	;
	F_wolfSSL_Free(m, v756)
	mBase = m.M
	v763 = m.ExcPending
	if v763 != 0 {
		goto L13
	} else {
		goto L192
	}
L192:
	;
	v774 = v749
	goto L1
}
func F_background_thread(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v9 int64
	_ = v9
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v26 int64
	_ = v26
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v34 int64
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v95 int64
	_ = v95
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int64
	_ = v105
	var v108 int64
	_ = v108
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v116 int64
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v179 int64
	_ = v179
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int64
	_ = v189
	var v192 int64
	_ = v192
	var v194 int64
	_ = v194
	var v196 int64
	_ = v196
	var v200 int64
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v262 int32
	_ = v262
	var v264 int64
	_ = v264
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int64
	_ = v274
	var v277 int64
	_ = v277
	var v279 int64
	_ = v279
	var v281 int64
	_ = v281
	var v285 int64
	_ = v285
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	v2 = F_my_thread_init(m)
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v2 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v9 = F__Z14next_thread_idv(m)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	return int32(0)
L6:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748056, 0, 8))) = v9
	v13 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18759400, 0, 4))))
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	v23 = F_my_hrtime(m)
	mBase = m.M
	v26 = int64(1000000000)
	v28 = v23*int64(1000) + v13*v26
	v30 = base.I64_div_u_s(v28, v26)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 8))) = v30
	v34 = v28 - v30*v26
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = uint32(v34)
	v37 = F___pthread_mutex_lock(m, int32(27748080))
	mBase = m.M
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v39 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v87 != 0 {
		goto L23
	} else {
		goto L24
	}
L8:
	;
	v71 = F___pthread_mutex_unlock(m, int32(27748080))
	mBase = m.M
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v74 != 0 {
		v87 = int32(0)
		goto L19
	} else {
		goto L20
	}
L9:
	;
	v43 = int32(0)
	goto L10
L10:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395665, 0, 1))))
	if v47 != 0 {
		goto L8
	} else {
		goto L12
	}
L11:
	;
	goto L8
L12:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	if v50 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10404, 4)))
	v54 = base.B2i32(v51 != int32(0))
	goto L15
L14:
	;
	v54 = int32(0)
	goto L15
L15:
	;
	if v43 == int32(73) {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	if v54 != 0 {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v59 = F___pthread_cond_timedwait(m, int32(27748108), int32(27748080), v21)
	mBase = m.M
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v61 != int32(1) {
		v43 = v59
		goto L10
	} else {
		goto L18
	}
L18:
	;
	goto L11
L19:
	;
	m.G0 = v21 + int32(16)
	goto L7
L20:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395665, 0, 1))))
	if v77 != 0 {
		v87 = int32(0)
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	if v80 == int32(0) {
		v87 = int32(1)
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 10404, 4)))
	v87 = base.B2i32(v83 == int32(0))
	goto L19
L23:
	;
	F__ZN8feedbackL11send_reportEPKc(m, int32(8537922))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L1
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v347 = int32(0)
	v349 = m.G1
	v351 = v349 + int32(368)
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4))) = v347
	if v352 == v347 {
		goto L85
	} else {
		goto L86
	}
L26:
	;
	v95 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18759404, 0, 4))))
	v101 = m.G0
	v103 = v101 - int32(16)
	m.G0 = v103
	v105 = F_my_hrtime(m)
	mBase = m.M
	v108 = int64(1000000000)
	v110 = v105*int64(1000) + v95*v108
	v112 = base.I64_div_u_s(v110, v108)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8))) = v112
	v116 = v110 - v112*v108
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4))) = uint32(v116)
	v119 = F___pthread_mutex_lock(m, int32(27748080))
	mBase = m.M
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v121 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	F__ZN8feedbackL11send_reportEPKc(m, int32(8545039))
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L1
	} else {
		goto L83
	}
L28:
	;
	if v169 == int32(0) {
		goto L27
	} else {
		goto L44
	}
L29:
	;
	v153 = F___pthread_mutex_unlock(m, int32(27748080))
	mBase = m.M
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v156 != 0 {
		v169 = int32(0)
		goto L40
	} else {
		goto L41
	}
L30:
	;
	v125 = int32(0)
	goto L31
L31:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395665, 0, 1))))
	if v129 != 0 {
		goto L29
	} else {
		goto L33
	}
L32:
	;
	goto L29
L33:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	if v132 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 10404, 4)))
	v136 = base.B2i32(v133 != int32(0))
	goto L36
L35:
	;
	v136 = int32(0)
	goto L36
L36:
	;
	if v125 == int32(73) {
		goto L29
	} else {
		goto L37
	}
L37:
	;
	if v136 != 0 {
		goto L29
	} else {
		goto L38
	}
L38:
	;
	v141 = F___pthread_cond_timedwait(m, int32(27748108), int32(27748080), v103)
	mBase = m.M
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v143 != int32(1) {
		v125 = v141
		goto L31
	} else {
		goto L39
	}
L39:
	;
	goto L32
L40:
	;
	m.G0 = v103 + int32(16)
	goto L28
L41:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395665, 0, 1))))
	if v159 != 0 {
		v169 = int32(0)
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	if v162 == int32(0) {
		v169 = int32(1)
		goto L40
	} else {
		goto L43
	}
L43:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 10404, 4)))
	v169 = base.B2i32(v165 == int32(0))
	goto L40
L44:
	;
	F__ZN8feedbackL11send_reportEPKc(m, int32(0))
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v179 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18759408, 0, 4))))
	v185 = m.G0
	v187 = v185 - int32(16)
	m.G0 = v187
	v189 = F_my_hrtime(m)
	mBase = m.M
	v192 = int64(1000000000)
	v194 = v189*int64(1000) + v179*v192
	v196 = base.I64_div_u_s(v194, v192)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 8))) = v196
	v200 = v194 - v196*v192
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 4))) = uint32(v200)
	v203 = F___pthread_mutex_lock(m, int32(27748080))
	mBase = m.M
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v205 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v253 == int32(0) {
		goto L27
	} else {
		goto L62
	}
L47:
	;
	v237 = F___pthread_mutex_unlock(m, int32(27748080))
	mBase = m.M
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v240 != 0 {
		v253 = int32(0)
		goto L58
	} else {
		goto L59
	}
L48:
	;
	v209 = int32(0)
	goto L49
L49:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395665, 0, 1))))
	if v213 != 0 {
		goto L47
	} else {
		goto L51
	}
L50:
	;
	goto L47
L51:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	if v216 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 10404, 4)))
	v220 = base.B2i32(v217 != int32(0))
	goto L54
L53:
	;
	v220 = int32(0)
	goto L54
L54:
	;
	if v209 == int32(73) {
		goto L47
	} else {
		goto L55
	}
L55:
	;
	if v220 != 0 {
		goto L47
	} else {
		goto L56
	}
L56:
	;
	v225 = F___pthread_cond_timedwait(m, int32(27748108), int32(27748080), v187)
	mBase = m.M
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v227 != int32(1) {
		v209 = v225
		goto L49
	} else {
		goto L57
	}
L57:
	;
	goto L50
L58:
	;
	m.G0 = v187 + int32(16)
	goto L46
L59:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395665, 0, 1))))
	if v243 != 0 {
		v253 = int32(0)
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	if v246 == int32(0) {
		v253 = int32(1)
		goto L58
	} else {
		goto L61
	}
L61:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 10404, 4)))
	v253 = base.B2i32(v249 == int32(0))
	goto L58
L62:
	;
	goto L63
L63:
	;
	F__ZN8feedbackL11send_reportEPKc(m, int32(0))
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L1
	} else {
		goto L65
	}
L64:
	;
	goto L27
L65:
	;
	v264 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18759408, 0, 4))))
	v270 = m.G0
	v272 = v270 - int32(16)
	m.G0 = v272
	v274 = F_my_hrtime(m)
	mBase = m.M
	v277 = int64(1000000000)
	v279 = v274*int64(1000) + v264*v277
	v281 = base.I64_div_u_s(v279, v277)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 8))) = v281
	v285 = v279 - v281*v277
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 8, 4))) = uint32(v285)
	v288 = F___pthread_mutex_lock(m, int32(27748080))
	mBase = m.M
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v290 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v338 != 0 {
		goto L63
	} else {
		goto L82
	}
L67:
	;
	v322 = F___pthread_mutex_unlock(m, int32(27748080))
	mBase = m.M
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v325 != 0 {
		v338 = int32(0)
		goto L78
	} else {
		goto L79
	}
L68:
	;
	v294 = int32(0)
	goto L69
L69:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395665, 0, 1))))
	if v298 != 0 {
		goto L67
	} else {
		goto L71
	}
L70:
	;
	goto L67
L71:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	if v301 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 10404, 4)))
	v305 = base.B2i32(v302 != int32(0))
	goto L74
L73:
	;
	v305 = int32(0)
	goto L74
L74:
	;
	if v294 == int32(73) {
		goto L67
	} else {
		goto L75
	}
L75:
	;
	if v305 != 0 {
		goto L67
	} else {
		goto L76
	}
L76:
	;
	v310 = F___pthread_cond_timedwait(m, int32(27748108), int32(27748080), v272)
	mBase = m.M
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v312 != int32(1) {
		v294 = v310
		goto L69
	} else {
		goto L77
	}
L77:
	;
	goto L70
L78:
	;
	m.G0 = v272 + int32(16)
	goto L66
L79:
	;
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395665, 0, 1))))
	if v328 != 0 {
		v338 = int32(0)
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	if v331 == int32(0) {
		v338 = int32(1)
		goto L78
	} else {
		goto L81
	}
L81:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 10404, 4)))
	v338 = base.B2i32(v334 == int32(0))
	goto L78
L82:
	;
	goto L64
L83:
	;
	goto L25
L84:
	;
	goto L5
L85:
	;
	goto L84
L86:
	;
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 144, 1))))
	if v357 == int32(0) {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v362 = F_pthread_mutex_destroy(m, v352+int32(56))
	mBase = m.M
	v365 = F_pthread_cond_destroy(m, v352+int32(4))
	mBase = m.M
	v367 = F___pthread_mutex_lock(m, int32(18966624))
	mBase = m.M
	v368 = int32(18966424)
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4)))
	v372 = v370 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4))) = v372
	if v372 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v377 = F_pthread_cond_signal(m, int32(18966680))
	mBase = m.M
	goto L90
L89:
	;
	goto L90
L90:
	;
	v379 = F___pthread_mutex_unlock(m, int32(18966624))
	mBase = m.M
	F___wrap_free(m, v352)
	mBase = m.M
	goto L85
}
