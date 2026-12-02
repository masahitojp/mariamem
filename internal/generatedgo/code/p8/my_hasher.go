package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_hasher_crc32c_hash_str(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v37 int64
	_ = v37
	var v40 int64
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int64
	_ = v48
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v60 int64
	_ = v60
	var v61 int64
	_ = v61
	var v65 int32
	_ = v65
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v70 int64
	_ = v70
	var v75 int64
	_ = v75
	var v82 int64
	_ = v82
	var v83 int64
	_ = v83
	var v88 int64
	_ = v88
	var v95 int64
	_ = v95
	var v96 int64
	_ = v96
	var v101 int64
	_ = v101
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v119 int32
	_ = v119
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
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v246 int64
	_ = v246
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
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
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	var v321 int64
	_ = v321
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v333 int64
	_ = v333
	var v334 int32
	_ = v334
	var v336 int64
	_ = v336
	var v343 int64
	_ = v343
	var v346 int64
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v354 int64
	_ = v354
	var v360 int32
	_ = v360
	var v363 int64
	_ = v363
	var v366 int64
	_ = v366
	var v367 int64
	_ = v367
	var v371 int32
	_ = v371
	var v373 int64
	_ = v373
	var v374 int64
	_ = v374
	var v376 int64
	_ = v376
	var v381 int64
	_ = v381
	var v388 int64
	_ = v388
	var v389 int64
	_ = v389
	var v394 int64
	_ = v394
	var v401 int64
	_ = v401
	var v402 int64
	_ = v402
	var v407 int64
	_ = v407
	var v414 int64
	_ = v414
	var v415 int64
	_ = v415
	var v417 int32
	_ = v417
	var v422 int64
	_ = v422
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = base.I64_extend_i32_u(v4 ^ int32(-1))
	v11 = l1 + l2
	v15 = (l1 + int32(15)) & int32(-16)
	if base.Ui32(v11) < base.Ui32(v15) {
		v115 = l1
		v116 = v10
	} else {
		if l1 == v15 {
			v115 = l1
			v116 = v10
		} else {
			v18 = int32(0)
			v21 = (v18 - l1) & int32(3)
			if v21 == v18 {
				v45 = l1
				v48 = v10
			} else {
				v24 = l1
				v27 = v10
				v28 = v21
				for {
					v30 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
					v37 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v30^v27&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
					v40 = v37 ^ int64(base.Ui64(v27)>>(uint(int64(8))%64))
					v41 = int32(1)
					v42 = v24 + v41
					v44 = v28 - v41
					if v44 != 0 {
						v24 = v42
						v27 = v40
						v28 = v44
						continue
					} else {
						break
					}
					break
				}
				v45 = v42
				v48 = v40
			}
			if base.Ui32(int32(-4)) < base.Ui32(l1-v15) {
				v115 = v15
				v116 = v48
			} else {
				v54 = v45
				v57 = v48
				for {
					v60 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
					v61 = int64(255)
					v65 = int32(2)
					v67 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v60^v57&v61)<<(uint(v65)%32))), 16320896, 4))))
					v68 = int64(8)
					v70 = v67 ^ int64(base.Ui64(v57)>>(uint(v68)%64))
					v75 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(1))), 0, 1))))
					v82 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v75^v70&v61)<<(uint(v65)%32))), 16320896, 4))))
					v83 = int64(base.Ui64(v70)>>(uint(v68)%64)) ^ v82
					v88 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v65)), 0, 1))))
					v95 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v88^v83&v61)<<(uint(v65)%32))), 16320896, 4))))
					v96 = int64(base.Ui64(v83)>>(uint(v68)%64)) ^ v95
					v101 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(3))), 0, 1))))
					v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v101^v96&v61)<<(uint(v65)%32))), 16320896, 4))))
					v109 = int64(base.Ui64(v96)>>(uint(v68)%64)) ^ v108
					v111 = v54 + int32(4)
					if v111 != v15 {
						v54 = v111
						v57 = v109
						continue
					} else {
						break
					}
					break
				}
				v115 = v15
				v116 = v109
			}
		}
	}
	v119 = v11 - v115
	if int32(16) <= v119 {
		v124 = base.I32_wrap_i64(v116)
		v126 = v115
		v128 = v11 - v115
		for {
			v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+int32(12))), 0, 4)))
			v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+int32(8))), 0, 4)))
			v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+int32(4))), 0, 4)))
			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
			v140 = v139 ^ v124
			v141 = int32(6)
			v143 = int32(1020)
			v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v140)>>(uint(v141)%32))&v143)), 16322944, 4)))
			v146 = int32(255)
			v148 = int32(2)
			v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140&v146<<(uint(v148)%32))), 16321920, 4)))
			v152 = int32(14)
			v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v140)>>(uint(v152)%32))&v143)), 16323968, 4)))
			v158 = int32(22)
			v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v140)>>(uint(v158)%32))&v143)), 16320896, 4)))
			v164 = v138 ^ (v145 ^ v150 ^ v156 ^ v162)
			v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v164)>>(uint(v141)%32))&v143)), 16322944, 4)))
			v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164&v146<<(uint(v148)%32))), 16321920, 4)))
			v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v164)>>(uint(v152)%32))&v143)), 16323968, 4)))
			v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v164)>>(uint(v158)%32))&v143)), 16320896, 4)))
			v188 = v135 ^ (v169 ^ v174 ^ v180 ^ v186)
			v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v188)>>(uint(v141)%32))&v143)), 16322944, 4)))
			v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188&v146<<(uint(v148)%32))), 16321920, 4)))
			v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v188)>>(uint(v152)%32))&v143)), 16323968, 4)))
			v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v188)>>(uint(v158)%32))&v143)), 16320896, 4)))
			v212 = v132 ^ (v193 ^ v198 ^ v204 ^ v210)
			v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v212)>>(uint(v141)%32))&v143)), 16322944, 4)))
			v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212&v146<<(uint(v148)%32))), 16321920, 4)))
			v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v212)>>(uint(v152)%32))&v143)), 16323968, 4)))
			v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v212)>>(uint(v158)%32))&v143)), 16320896, 4)))
			v235 = v217 ^ v222 ^ v228 ^ v234
			v236 = int32(16)
			v237 = v126 + v236
			v239 = v128 - v236
			if int32(15) < v239 {
				v124 = v235
				v126 = v237
				v128 = v239
				continue
			} else {
				break
			}
			break
		}
		v245 = v237
		v246 = base.I64_extend_i32_u(v235)
		v247 = v239
	} else {
		v245 = v115
		v246 = v116
		v247 = v119
	}
	if int32(8) <= v247 {
		v253 = base.I32_wrap_i64(v246)
		v255 = v245
		v257 = v11 - v245
		for {
			v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(4))), 0, 4)))
			v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4)))
			v263 = v262 ^ v253
			v264 = int32(6)
			v266 = int32(1020)
			v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v263)>>(uint(v264)%32))&v266)), 16322944, 4)))
			v269 = int32(255)
			v271 = int32(2)
			v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263&v269<<(uint(v271)%32))), 16321920, 4)))
			v275 = int32(14)
			v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v263)>>(uint(v275)%32))&v266)), 16323968, 4)))
			v281 = int32(22)
			v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v263)>>(uint(v281)%32))&v266)), 16320896, 4)))
			v287 = v261 ^ (v268 ^ v273 ^ v279 ^ v285)
			v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v287)>>(uint(v264)%32))&v266)), 16322944, 4)))
			v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287&v269<<(uint(v271)%32))), 16321920, 4)))
			v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v287)>>(uint(v275)%32))&v266)), 16323968, 4)))
			v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v287)>>(uint(v281)%32))&v266)), 16320896, 4)))
			v310 = v292 ^ v297 ^ v303 ^ v309
			v311 = int32(8)
			v312 = v255 + v311
			v314 = v257 - v311
			if int32(7) < v314 {
				v253 = v310
				v255 = v312
				v257 = v314
				continue
			} else {
				break
			}
			break
		}
		v320 = v312
		v321 = base.I64_extend_i32_u(v310)
	} else {
		v320 = v245
		v321 = v246
	}
	if v320 == v11 {
		v422 = v321
	} else {
		v327 = (v11 - v320) & int32(3)
		if v327 == int32(0) {
			v351 = v320
			v354 = v321
		} else {
			v330 = v320
			v333 = v321
			v334 = v327
			for {
				v336 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 1))))
				v343 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v336^v333&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
				v346 = v343 ^ int64(base.Ui64(v333)>>(uint(int64(8))%64))
				v347 = int32(1)
				v348 = v330 + v347
				v350 = v334 - v347
				if v350 != 0 {
					v330 = v348
					v333 = v346
					v334 = v350
					continue
				} else {
					break
				}
				break
			}
			v351 = v348
			v354 = v346
		}
		if base.Ui32(int32(-4)) < base.Ui32(v320-v11) {
			v422 = v354
		} else {
			v360 = v351
			v363 = v354
			for {
				v366 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
				v367 = int64(255)
				v371 = int32(2)
				v373 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v366^v363&v367)<<(uint(v371)%32))), 16320896, 4))))
				v374 = int64(8)
				v376 = v373 ^ int64(base.Ui64(v363)>>(uint(v374)%64))
				v381 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360+int32(1))), 0, 1))))
				v388 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v381^v376&v367)<<(uint(v371)%32))), 16320896, 4))))
				v389 = int64(base.Ui64(v376)>>(uint(v374)%64)) ^ v388
				v394 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360+v371)), 0, 1))))
				v401 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v394^v389&v367)<<(uint(v371)%32))), 16320896, 4))))
				v402 = int64(base.Ui64(v389)>>(uint(v374)%64)) ^ v401
				v407 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360+int32(3))), 0, 1))))
				v414 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v407^v402&v367)<<(uint(v371)%32))), 16320896, 4))))
				v415 = int64(base.Ui64(v402)>>(uint(v374)%64)) ^ v414
				v417 = v360 + int32(4)
				if v417 != v11 {
					v360 = v417
					v363 = v415
					continue
				} else {
					break
				}
				break
			}
			v422 = v415
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(base.I32_wrap_i64(v422) ^ int32(-1))
	return
}
func F_my_hasher_xxh32_hash_str(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v617 int32
	_ = v617
	var v622 int32
	_ = v622
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v9 == int32(0) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v185 = v12
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
		if v14 != 0 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
			v33 = base.I32_rotl(v15, int32(7)) + base.I32_rotl(v18, int32(1)) + base.I32_rotl(v22, int32(12)) + base.I32_rotl(v26, int32(18))
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
			v33 = v30 + int32(374761393)
		}
		v35 = v13 + int32(24)
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v37 = v36 + v33
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
		v40 = v38 & int32(15)
		if base.Ui32(v40) < base.Ui32(int32(4)) {
			v100 = v40
			v102 = v37
			v103 = v35
		} else {
			v43 = int32(4)
			v44 = v40 - v43
			if v44&v43 == int32(0) {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
				v59 = v44
				v60 = base.I32_rotl(v51*int32(-1028477379)+v37, int32(17)) * int32(668265263)
				v61 = v13 + int32(28)
			} else {
				v59 = v40
				v60 = v37
				v61 = v35
			}
			if base.Ui32(v44) < base.Ui32(int32(4)) {
				v100 = v44
				v102 = v60
				v103 = v61
			} else {
				v68 = v59
				v70 = v60
				v71 = v61
				for {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(4))), 0, 4)))
					v75 = int32(-1028477379)
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
					v81 = int32(17)
					v83 = int32(668265263)
					v89 = base.I32_rotl(v74*v75+base.I32_rotl(v77*v75+v70, v81)*v83, v81) * v83
					v90 = int32(8)
					v91 = v71 + v90
					v93 = v68 - v90
					if base.Ui32(int32(3)) < base.Ui32(v93) {
						v68 = v93
						v70 = v89
						v71 = v91
						continue
					} else {
						break
					}
					break
				}
				v100 = v93
				v102 = v89
				v103 = v91
			}
		}
		if v100 == int32(0) {
			v163 = v102
		} else {
			if v100&int32(1) == int32(0) {
				v122 = v103
				v123 = v102
				v124 = v100
			} else {
				v110 = int32(1)
				v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
				v122 = v103 + v110
				v123 = base.I32_rotl(v112*int32(374761393)+v102, int32(11)) * int32(-1640531535)
				v124 = v100 - v110
			}
			if v100 == int32(1) {
				v163 = v123
			} else {
				v130 = v122
				v132 = v124
				v133 = v123
				for {
					v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(1))), 0, 1))))
					v138 = int32(374761393)
					v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
					v144 = int32(11)
					v146 = int32(-1640531535)
					v152 = base.I32_rotl(v137*v138+base.I32_rotl(v140*v138+v133, v144)*v146, v144) * v146
					v153 = int32(2)
					v156 = v132 - v153
					if v156 != 0 {
						v130 = v130 + v153
						v132 = v156
						v133 = v152
						continue
					} else {
						break
					}
					break
				}
				v163 = v152
			}
		}
		v165 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v165)
		v171 = (int32(base.Ui32(v163)>>(uint(int32(15))%32)) ^ v163) * int32(-2048144777)
		v176 = (int32(base.Ui32(v171)>>(uint(int32(13))%32)) ^ v171) * int32(-1028477379)
		v179 = int32(base.Ui32(v176)>>(uint(int32(16))%32)) ^ v176
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(v179)
		v185 = v179
	}
	v190 = int32(0)
	if l1&int32(3) == v190 {
		if l1 == int32(0) {
			v608 = v185 + int32(374761393)
		} else {
			if base.Ui32(int32(16)) <= base.Ui32(l2) {
				v208 = v185 - int32(2048144777)
				v209 = v185 + int32(606290984)
				v210 = l1
				v211 = v185
				v212 = v185 + int32(1640531535)
				for {
					v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
					v217 = int32(-2048144777)
					v220 = int32(13)
					v222 = int32(-1640531535)
					v223 = base.I32_rotl(v216*v217+v209, v220) * v222
					v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(12))), 0, 4)))
					v233 = base.I32_rotl(v226*v217+v212, v220) * v222
					v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(8))), 0, 4)))
					v243 = base.I32_rotl(v236*v217+v211, v220) * v222
					v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(4))), 0, 4)))
					v253 = base.I32_rotl(v246*v217+v208, v220) * v222
					v255 = v210 + int32(16)
					if base.Ui32(v255) < base.Ui32(l1+l2-int32(15)) {
						v208 = v253
						v209 = v223
						v210 = v255
						v211 = v243
						v212 = v233
						continue
					} else {
						break
					}
					break
				}
				v274 = v255
				v275 = base.I32_rotl(v253, int32(7)) + base.I32_rotl(v223, int32(1)) + base.I32_rotl(v243, int32(12)) + base.I32_rotl(v233, int32(18))
				v276 = v233
				v280 = l2 & int32(15)
			} else {
				v274 = l1
				v275 = v185 + int32(374761393)
				v276 = v190
				v280 = l2
			}
			v281 = v275 + l2
			if base.Ui32(v280) < base.Ui32(int32(4)) {
				v544 = v280
				v547 = v281
				v548 = v274
			} else {
				v284 = int32(4)
				v285 = v280 - v284
				if v285&v284 == int32(0) {
					v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
					v299 = v274 + int32(4)
					v300 = v285
					v301 = v299
					v302 = base.I32_rotl(v290*int32(-1028477379)+v281, int32(17)) * int32(668265263)
					v303 = v299
				} else {
					v300 = v280
					v301 = v274
					v302 = v281
					v303 = v276
				}
				if base.Ui32(v285) < base.Ui32(int32(4)) {
					v544 = v285
					v547 = v302
					v548 = v303
				} else {
					v306 = v300
					v309 = v302
					v310 = v301
					for {
						v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(4))), 0, 4)))
						v317 = int32(-1028477379)
						v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
						v323 = int32(17)
						v325 = int32(668265263)
						v331 = base.I32_rotl(v316*v317+base.I32_rotl(v319*v317+v309, v323)*v325, v323) * v325
						v332 = int32(8)
						v333 = v310 + v332
						v335 = v306 - v332
						if base.Ui32(int32(3)) < base.Ui32(v335) {
							v306 = v335
							v309 = v331
							v310 = v333
							continue
						} else {
							break
						}
						break
					}
					v544 = v335
					v547 = v331
					v548 = v333
				}
			}
			if v544 == int32(0) {
				v608 = v547
			} else {
				if v544&int32(1) == int32(0) {
					v570 = v544
					v571 = v547
					v572 = v548
				} else {
					v558 = int32(1)
					v560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 1))))
					v570 = v544 - v558
					v571 = base.I32_rotl(v560*int32(374761393)+v547, int32(11)) * int32(-1640531535)
					v572 = v548 + v558
				}
				if v544 == int32(1) {
					v608 = v571
				} else {
					v576 = v570
					v577 = v572
					v578 = v571
					for {
						v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577+int32(1))), 0, 1))))
						v586 = int32(374761393)
						v588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 1))))
						v592 = int32(11)
						v594 = int32(-1640531535)
						v600 = base.I32_rotl(v585*v586+base.I32_rotl(v588*v586+v578, v592)*v594, v592) * v594
						v601 = int32(2)
						v604 = v576 - v601
						if v604 != 0 {
							v576 = v604
							v577 = v577 + v601
							v578 = v600
							continue
						} else {
							break
						}
						break
					}
					v608 = v600
				}
			}
		}
	} else {
		if l1 == int32(0) {
			v608 = v185 + int32(374761393)
		} else {
			if base.Ui32(int32(16)) <= base.Ui32(l2) {
				v351 = v185 - int32(2048144777)
				v352 = v185 + int32(606290984)
				v353 = l1
				v354 = v185
				v355 = v185 + int32(1640531535)
				for {
					v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4)))
					v360 = int32(-2048144777)
					v363 = int32(13)
					v365 = int32(-1640531535)
					v366 = base.I32_rotl(v359*v360+v352, v363) * v365
					v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(12))), 0, 4)))
					v376 = base.I32_rotl(v369*v360+v355, v363) * v365
					v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(8))), 0, 4)))
					v386 = base.I32_rotl(v379*v360+v354, v363) * v365
					v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(4))), 0, 4)))
					v396 = base.I32_rotl(v389*v360+v351, v363) * v365
					v398 = v353 + int32(16)
					if base.Ui32(v398) < base.Ui32(l1+l2-int32(15)) {
						v351 = v396
						v352 = v366
						v353 = v398
						v354 = v386
						v355 = v376
						continue
					} else {
						break
					}
					break
				}
				v417 = v398
				v418 = base.I32_rotl(v396, int32(7)) + base.I32_rotl(v366, int32(1)) + base.I32_rotl(v386, int32(12)) + base.I32_rotl(v376, int32(18))
				v419 = v376
				v423 = l2 & int32(15)
			} else {
				v417 = l1
				v418 = v185 + int32(374761393)
				v419 = v190
				v423 = l2
			}
			v424 = v418 + l2
			if base.Ui32(v423) < base.Ui32(int32(4)) {
				v483 = v423
				v486 = v424
				v487 = v417
			} else {
				v427 = int32(4)
				v428 = v423 - v427
				if v428&v427 == int32(0) {
					v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
					v442 = v417 + int32(4)
					v443 = v428
					v444 = v442
					v445 = base.I32_rotl(v433*int32(-1028477379)+v424, int32(17)) * int32(668265263)
					v446 = v442
				} else {
					v443 = v423
					v444 = v417
					v445 = v424
					v446 = v419
				}
				if base.Ui32(v428) < base.Ui32(int32(4)) {
					v483 = v428
					v486 = v445
					v487 = v446
				} else {
					v449 = v443
					v452 = v445
					v453 = v444
					for {
						v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453+int32(4))), 0, 4)))
						v460 = int32(-1028477379)
						v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 4)))
						v466 = int32(17)
						v468 = int32(668265263)
						v474 = base.I32_rotl(v459*v460+base.I32_rotl(v462*v460+v452, v466)*v468, v466) * v468
						v475 = int32(8)
						v476 = v453 + v475
						v478 = v449 - v475
						if base.Ui32(int32(3)) < base.Ui32(v478) {
							v449 = v478
							v452 = v474
							v453 = v476
							continue
						} else {
							break
						}
						break
					}
					v483 = v478
					v486 = v474
					v487 = v476
				}
			}
			if v483 == int32(0) {
				v608 = v486
			} else {
				if v483&int32(1) == int32(0) {
					v509 = v483
					v510 = v486
					v511 = v487
				} else {
					v497 = int32(1)
					v499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 1))))
					v509 = v483 - v497
					v510 = base.I32_rotl(v499*int32(374761393)+v486, int32(11)) * int32(-1640531535)
					v511 = v487 + v497
				}
				if v483 == int32(1) {
					v608 = v510
				} else {
					v515 = v509
					v516 = v511
					v517 = v510
					for {
						v524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+int32(1))), 0, 1))))
						v525 = int32(374761393)
						v527 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 1))))
						v531 = int32(11)
						v533 = int32(-1640531535)
						v539 = base.I32_rotl(v524*v525+base.I32_rotl(v527*v525+v517, v531)*v533, v531) * v533
						v540 = int32(2)
						v543 = v515 - v540
						if v543 != 0 {
							v515 = v543
							v516 = v516 + v540
							v517 = v539
							continue
						} else {
							break
						}
						break
					}
					v608 = v539
				}
			}
		}
	}
	v617 = (int32(base.Ui32(v608)>>(uint(int32(15))%32)) ^ v608) * int32(-2048144777)
	v622 = (int32(base.Ui32(v617)>>(uint(int32(13))%32)) ^ v617) * int32(-1028477379)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(int32(base.Ui32(v622)>>(uint(int32(16))%32)) ^ v622)
	return
}
