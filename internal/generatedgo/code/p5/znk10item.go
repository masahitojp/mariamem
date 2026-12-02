package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10Item_equal17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549968, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK10Item_field12type_handlerEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 236, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, v2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v5)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v11
		}
	}
}
func F__ZNK10Item_field22character_octet_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 488, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, v2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK10Item_param10const_itemEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 113, 1))))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	return (v2 ^ int32(1)) & base.B2i32(v5 != int32(0))
}
func F__ZNK10Item_param14clone_constantEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v103, v103__h uint64
	_, _ = v103, v103__h
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v119 int64
	_ = v119
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int64
	_ = v160
	var v161 int32
	_ = v161
	var v165 int64
	_ = v165
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int64
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 float64
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v218, v218__h uint64
	_, _ = v218, v218__h
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v234 int64
	_ = v234
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int64
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v292 int32
	_ = v292
	var v299, v299__h uint64
	_, _ = v299, v299__h
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v315 int64
	_ = v315
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v352 int64
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v363 int32
	_ = v363
	var v370, v370__h uint64
	_, _ = v370, v370__h
	var v377 int32
	_ = v377
	var v383 int32
	_ = v383
	var v386 int64
	_ = v386
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v453 int32
	_ = v453
	var v460, v460__h uint64
	_, _ = v460, v460__h
	var v467 int32
	_ = v467
	var v473 int32
	_ = v473
	var v476 int64
	_ = v476
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v499 int32
	_ = v499
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v520 int32
	_ = v520
	v3 = int32(0)
	v15 = m.G0
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	switch v16 - int32(1) {
	case 0:
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v34 = F_alloc_root(m, v32, int32(84))
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			m.ExcPending = 0
			m.G0 = v15
			F__ZSt9terminatev(m)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v34 == int32(0) {
				v520 = v3
				return v520
			} else {
				v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
				v444 = int32(18519724)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = v444
				v446 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10, 1))) = uint8(v446)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 2))) = uint16(v446)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = v446
				v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(16258368)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4))) = int32(6)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4))) = v444
				v460, v460__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v34, int32(32), v460, v460__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 48, 2))) = uint16(v446)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 68, 8))) = int64(-72057594037927932)
				v467 = int32(61)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 76, 1))) = uint8(v467)
				if v453&int32(4096) != 0 {
					v473 = int32(223)
				} else {
					v473 = int32(255)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4))) = v473
				v476 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 60, 8))) = v476
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 52, 8))) = v476
				v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4))) = v479
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v34
				v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
				v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 2320, 4)))
				if v483 == int32(0) {
				} else {
					v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 560, 4)))
					v487 = int32(1)
					if base.Ui32(v487) < base.Ui32(v486-v487) {
					} else {
						v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 512, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 512, 4))) = v491 + int32(1)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(16278920)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(16278044)
				v499 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 74, 1))) = uint8(v499)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = int32(0)
				if v443 != 0 {
					v504 = v443
				} else {
					v504 = int32(8760815)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 52, 4))) = v504
				v506 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 68, 2))))
				v508 = v506 | int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 68, 2))) = uint16(v508)
				v510 = F_strlen(m, v504)
				mBase = m.M
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 8))) = int64(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = int32(18519724)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 56, 4))) = v510
				return v34
			}
		}
	case 1, 2:
		v42 = m.G0
		v44 = v42 - int32(16)
		m.G0 = v44
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 56, 4)))
		v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v47)
		mBase = m.M
		v51 = m.ExcPending
		if v51 != 0 {
			return int32(0)
		} else {
			switch v50 {
			case 0:
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
				v68 = F_alloc_root(m, v46, int32(84))
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					m.ExcPending = 0
					m.G0 = v44
					F__ZSt9terminatev(m)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v68 == int32(0) {
						v428 = v68
						m.G0 = v44 + int32(16)
						v520 = v428
						return v520
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v64
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4))) = v65
						v81 = l0 + int32(52)
						v83 = v44 + int32(8)
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v86 = m.G0
						v87 = int32(18519724)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4))) = v87
						v89 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 10, 1))) = uint8(v89)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 2))) = uint16(v89)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4))) = v89
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = int32(16258368)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4))) = int32(6)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 4))) = v87
						v103, v103__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v68, int32(32), v103, v103__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 48, 2))) = uint16(v89)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 68, 8))) = int64(-72057594037927932)
						v110 = int32(61)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 76, 1))) = uint8(v110)
						if v96&int32(4096) != 0 {
							v116 = int32(223)
						} else {
							v116 = int32(255)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4))) = v116
						v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 60, 8))) = v119
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 52, 8))) = v119
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4))) = v122
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v68
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
						v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 2320, 4)))
						if v128 == int32(0) {
						} else {
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 560, 4)))
							v132 = int32(1)
							if base.Ui32(v132) < base.Ui32(v131-v132) {
							} else {
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 512, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 512, 4))) = v136 + int32(1)
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 80, 4))) = int32(16281836)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = int32(16280956)
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
						F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st(m, v68+int32(28), v144, v145, v66)
						mBase = m.M
						v147 = m.ExcPending
						if v147 != 0 {
							v180 = int32(m.ExcTag)
							v181 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v86
							v184 = F__ZN16Item_basic_valueD2Ev(m, v68)
							mBase = m.M
							v185 = m.ExcPending
							if v185 != 0 {
							} else {
								{
									m.ExcTag = uint32(v180)
									m.ExcVals[0] = uint64(v181)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 4)))
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 32, 4)))
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 36, 4)))
							v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 104, 4)))
							v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
							v154 = m.T0[v153].(func(*base.Module, int32, int32, int32) int32)(m, v148, v149, v149+v150)
							mBase = m.M
							v155 = m.ExcPending
							if v155 != 0 {
								v180 = int32(m.ExcTag)
								v181 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v86
								v184 = F__ZN16Item_basic_valueD2Ev(m, v68)
								mBase = m.M
								v185 = m.ExcPending
								if v185 != 0 {
								} else {
									{
										m.ExcTag = uint32(v180)
										m.ExcVals[0] = uint64(v181)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4))) = v85
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4))) = v84
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4))) = v158
								v160 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 88, 4))))
								v161 = int32(39)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 2))) = uint16(v161)
								v165 = v160 * base.I64_extend_i32_u(v154)
								if base.I32_wrap_i64(int64(base.Ui64(v165)>>(uint(int64(32))%64))) != 0 {
									v170 = int32(-1)
								} else {
									v170 = base.I32_wrap_i64(v165)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4))) = v170
								v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
								F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v68, l1, v172, v173, int32(18483136))
								mBase = m.M
								v176 = m.ExcPending
								if v176 != 0 {
									v180 = int32(m.ExcTag)
									v181 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v86
									v184 = F__ZN16Item_basic_valueD2Ev(m, v68)
									mBase = m.M
									v185 = m.ExcPending
									if v185 != 0 {
									} else {
										{
											m.ExcTag = uint32(v180)
											m.ExcVals[0] = uint64(v181)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v428 = v68
									m.G0 = v44 + int32(16)
									v520 = v428
									return v520
								}
							}
						}
					}
				}
			case 1:
				v188 = F_alloc_root(m, v46, int32(96))
				mBase = m.M
				v189 = m.ExcPending
				if v189 != 0 {
					m.ExcPending = 0
					m.G0 = v44
					F__ZSt9terminatev(m)
					mBase = m.M
					v195 = m.ExcPending
					if v195 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v188 == int32(0) {
						v428 = v3
					} else {
						v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
						v200 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
						v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						v202 = int32(18519724)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 12, 4))) = v202
						v204 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 10, 1))) = uint8(v204)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 2))) = uint16(v204)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 4))) = v204
						v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = int32(16258368)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 16, 4))) = int32(6)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 28, 4))) = v202
						v218, v218__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v188, int32(32), v218, v218__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 48, 2))) = uint16(v204)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 68, 8))) = int64(-72057594037927932)
						v225 = int32(61)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 76, 1))) = uint8(v225)
						if v211&int32(4096) != 0 {
							v231 = int32(223)
						} else {
							v231 = int32(255)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 20, 4))) = v231
						v234 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 60, 8))) = v234
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 52, 8))) = v234
						v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 24, 4))) = v237
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v188
						v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
						v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 2320, 4)))
						if v241 == int32(0) {
						} else {
							v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 560, 4)))
							v245 = int32(1)
							if base.Ui32(v245) < base.Ui32(v244-v245) {
							} else {
								v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 512, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 512, 4))) = v249 + int32(1)
							}
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 12, 4))) = int32(18519836)
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 88, 8))) = v200
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 80, 4))) = int32(16269372)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = int32(16268496)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 84, 4))) = v201
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 52, 4))) = v201
						if v201 != 0 {
							v264 = F_strlen(m, v201)
							mBase = m.M
							v265 = v264
						} else {
							v265 = v3
						}
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 2))) = uint16(v199)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 56, 4))) = v265
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 4))) = v198
						v428 = v188
					}
					m.G0 = v44 + int32(16)
					v520 = v428
					return v520
				}
			case 2:
				v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
				if v52 != int32(1) {
					v270 = F_alloc_root(m, v46, int32(96))
					mBase = m.M
					v271 = m.ExcPending
					if v271 != 0 {
						m.ExcPending = 0
						m.G0 = v44
						F__ZSt9terminatev(m)
						mBase = m.M
						v277 = m.ExcPending
						if v277 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v270 == int32(0) {
							v428 = v3
						} else {
							v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
							v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
							v283 = int32(18519724)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 12, 4))) = v283
							v285 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 10, 1))) = uint8(v285)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 8, 2))) = uint16(v285)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 4, 4))) = v285
							v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = int32(16258368)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 16, 4))) = int32(6)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 28, 4))) = v283
							v299, v299__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v270, int32(32), v299, v299__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 48, 2))) = uint16(v285)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 68, 8))) = int64(-72057594037927932)
							v306 = int32(61)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 76, 1))) = uint8(v306)
							if v292&int32(4096) != 0 {
								v312 = int32(223)
							} else {
								v312 = int32(255)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 20, 4))) = v312
							v315 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 60, 8))) = v315
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 52, 8))) = v315
							v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 24, 4))) = v318
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v270
							v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
							v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 2320, 4)))
							if v322 == int32(0) {
							} else {
								v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 560, 4)))
								v326 = int32(1)
								if base.Ui32(v326) < base.Ui32(v325-v326) {
								} else {
									v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 512, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 512, 4))) = v330 + int32(1)
								}
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 12, 4))) = int32(18519836)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 88, 8))) = v281
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 80, 4))) = int32(16265600)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = int32(16264724)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 52, 4))) = v282
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 4, 4))) = v280
							if v282 != 0 {
								v345 = F_strlen(m, v282)
								mBase = m.M
								v347 = v345
							} else {
								v347 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 56, 4))) = v347
							v428 = v270
						}
						m.G0 = v44 + int32(16)
						v520 = v428
						return v520
					}
				} else {
					v56 = F_alloc_root(m, v46, int32(96))
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						m.ExcPending = 0
						m.G0 = v44
						F__ZSt9terminatev(m)
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v56 == int32(0) {
							v428 = v3
						} else {
							v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v352 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
							v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
							v354 = int32(18519724)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4))) = v354
							v356 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10, 1))) = uint8(v356)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 2))) = uint16(v356)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v356
							v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(16258368)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4))) = int32(6)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 28, 4))) = v354
							v370, v370__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v56, int32(32), v370, v370__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 48, 2))) = uint16(v356)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 68, 8))) = int64(-72057594037927932)
							v377 = int32(61)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 76, 1))) = uint8(v377)
							if v363&int32(4096) != 0 {
								v383 = int32(223)
							} else {
								v383 = int32(255)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 4))) = v383
							v386 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 60, 8))) = v386
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 52, 8))) = v386
							v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 24, 4))) = v389
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v56
							v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
							v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 2320, 4)))
							if v393 == int32(0) {
							} else {
								v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 560, 4)))
								v397 = int32(1)
								if base.Ui32(v397) < base.Ui32(v396-v397) {
								} else {
									v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 512, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 512, 4))) = v401 + int32(1)
								}
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4))) = int32(18519836)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 88, 8))) = v352
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 80, 4))) = int32(16265600)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(16264724)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 52, 4))) = v353
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v351
							if v353 != 0 {
								v416 = F_strlen(m, v353)
								mBase = m.M
								v417 = v416
							} else {
								v417 = v3
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 80, 4))) = int32(16266520)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(16265644)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 56, 4))) = v417
							v423 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10, 1))) = uint8(v423)
							v428 = v56
						}
						m.G0 = v44 + int32(16)
						v520 = v428
						return v520
					}
				}
			default:
				v428 = v3
				m.G0 = v44 + int32(16)
				v520 = v428
				return v520
			}
		}
	case 3, 4:
		v20 = m.G1
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2516, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 128, 4)))
		F_my_message(m, int32(4032), v26, int32(0))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v34 = F_alloc_root(m, v32, int32(84))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				m.ExcPending = 0
				m.G0 = v15
				F__ZSt9terminatev(m)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v34 == int32(0) {
					v520 = v3
					return v520
				} else {
					v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					v444 = int32(18519724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = v444
					v446 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10, 1))) = uint8(v446)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 2))) = uint16(v446)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = v446
					v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(16258368)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4))) = int32(6)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4))) = v444
					v460, v460__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v34, int32(32), v460, v460__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 48, 2))) = uint16(v446)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 68, 8))) = int64(-72057594037927932)
					v467 = int32(61)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 76, 1))) = uint8(v467)
					if v453&int32(4096) != 0 {
						v473 = int32(223)
					} else {
						v473 = int32(255)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4))) = v473
					v476 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 60, 8))) = v476
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 52, 8))) = v476
					v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4))) = v479
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v34
					v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
					v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 2320, 4)))
					if v483 == int32(0) {
					} else {
						v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 560, 4)))
						v487 = int32(1)
						if base.Ui32(v487) < base.Ui32(v486-v487) {
						} else {
							v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 512, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 512, 4))) = v491 + int32(1)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = int32(16278920)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(16278044)
					v499 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 74, 1))) = uint8(v499)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = int32(0)
					if v443 != 0 {
						v504 = v443
					} else {
						v504 = int32(8760815)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 52, 4))) = v504
					v506 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 68, 2))))
					v508 = v506 | int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 68, 2))) = uint16(v508)
					v510 = F_strlen(m, v504)
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 8))) = int64(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = int32(18519724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 56, 4))) = v510
					return v34
				}
			}
		}
	default:
		v520 = v3
		return v520
	}
}
func F__ZNK10Item_param16basic_const_itemEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	v2 = int32(0)
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	switch v3 - int32(1) {
	case 0, 2:
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 113, 1))))
		v30 = v6 ^ int32(1)
		return v30 & int32(1)
	case 1:
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 113, 1))))
		if v9 != 0 {
			v30 = v2
			return v30 & int32(1)
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
			v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v10)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				v30 = base.B2i32(v13 != int32(5))
				return v30 & int32(1)
			}
		}
	case 3, 4:
		v20 = m.G1
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2516, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 128, 4)))
		F_my_message(m, int32(4032), v26, int32(0))
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			v30 = v2
			return v30 & int32(1)
		}
	default:
		v30 = v2
		return v30 & int32(1)
	}
}
func F__ZNK10Item_param20const_ptr_my_decimalEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	v2 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	switch v4 - int32(2) {
	case 0, 1:
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v22)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v25 != int32(4) {
				v41 = v2
				return v41
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 4)))
				v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v32)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					if v35 == int32(4) {
						v39 = l0 + int32(168)
					} else {
						v39 = int32(0)
					}
					v41 = v39
					return v41
				}
			}
		}
	case 2, 3:
		v8 = m.G1
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2516, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4)))
		F_my_message(m, int32(4032), v14, int32(0))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	default:
		v41 = v2
		return v41
	}
}
func F__ZNK10Item_param20const_ptr_mysql_timeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	v2 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	switch v4 - int32(2) {
	case 0, 1:
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v22)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v25 != int32(5) {
				v41 = v2
				return v41
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 4)))
				v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v32)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					if v35 == int32(5) {
						v39 = l0 + int32(128)
					} else {
						v39 = int32(0)
					}
					v41 = v39
					return v41
				}
			}
		}
	case 2, 3:
		v8 = m.G1
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2516, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4)))
		F_my_message(m, int32(4032), v14, int32(0))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	default:
		v41 = v2
		return v41
	}
}
func F__ZNK10Item_param23is_evaluable_expressionEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	return base.B2i32(base.Ui32(v2) < base.Ui32(int32(4)))
}
func F__ZNK10Item_param24is_order_clause_positionEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v3 == int32(2) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			v14 = v9
			return v14
		}
	} else {
		v14 = int32(0)
		return v14
	}
}
func F__ZNK10Item_param6PValue7val_intEPK19Type_std_attributes(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v20 int32
	_ = v20
	var v21 float64
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 float64
	_ = v25
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v155 int64
	_ = v155
	var v157 int64
	_ = v157
	var v160 int64
	_ = v160
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int64(0)
	} else {
		switch v15 {
		case 0:
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
			v67 = v10 + int32(14)
			v68 = m.G1
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(372))), 0, 4)))
			v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 10447, 1))))
			v73 = int32(1)
			v74 = v72 ^ v73
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v74)
			v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 10447, 1))))
			v78 = v76 ^ v73
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 1, 1))) = uint8(v78)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v63 + v64
			v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 2))))
			v84 = v10 + int32(16)
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 104, 4)))
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 76, 4)))
			v91 = m.T0[v90].(func(*base.Module, int32, int32, int32, int32) int64)(m, v65, v64, v84, v84|int32(4))
			mBase = m.M
			v92 = m.ExcPending
			if v92 != 0 {
				return int64(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v91
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 46, 2))) = uint16(v82)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 2))) = uint16(v82)
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(base.B2i32(int32(0) < v96))
				F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v10+int32(16), v71, v10+int32(12), int32(8744223), v65, v64, v63)
				mBase = m.M
				v106 = m.ExcPending
				if v106 != 0 {
					return int64(0)
				} else {
					v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
					v160 = v107
					m.G0 = v10 + int32(48)
					return v160
				}
			}
		case 1:
			v20 = v10 + int32(16)
			v21 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
			v23 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v23)
			v25 = base.F64_nearest(v21)
			if v22 != 0 {
				if base.F64_lt(v25, float64(0)) != 0 {
					v28 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v28)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = int64(0)
				} else {
					if base.F64_ge(v25, float64(1.8446744073709552e+19)) != 0 {
						v34 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v34)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = int64(-1)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = base.I64_trunc_sat_f64_u(v25)
					}
				}
			} else {
				if base.F64_le(v25, float64(-9.223372036854776e+18)) != 0 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = int64(-9223372036854775807 - 1)
					v45 = base.F64_lt(v25, float64(-9.223372036854776e+18))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v45)
				} else {
					if base.F64_ge(v25, float64(9.223372036854776e+18)) != 0 {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = int64(9223372036854775807)
						v52 = base.F64_gt(v25, float64(9.223372036854776e+18))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v52)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = base.I64_trunc_sat_f64_s(v25)
					}
				}
			}
			v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8)))
			v160 = v56
			m.G0 = v10 + int32(48)
			return v160
		case 2:
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			v160 = v57
			m.G0 = v10 + int32(48)
			return v160
		default:
			v160 = int64(0)
			m.G0 = v10 + int32(48)
			return v160
		case 4:
			v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
			v61 = F__ZNK10my_decimal11to_longlongEb(m, l0+int32(48), v60)
			mBase = m.M
			v62 = m.ExcPending
			if v62 != 0 {
				return int64(0)
			} else {
				v160 = v61
				m.G0 = v10 + int32(48)
				return v160
			}
		case 5:
			v109 = l0 + int32(8)
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4)))
			switch v111 {
			case 0:
				v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4)))
				v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
				v157 = base.I64_extend_i32_u(v135 + (v136*int32(100) + v139*int32(10000)))
			case 1:
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 20, 4)))
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 4)))
				v114 = int32(100)
				v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
				v117 = int32(10000)
				v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4)))
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
				v157 = base.I64_extend_i32_u(v112+(v113*v114+v116*v117)) + base.I64_extend_i32_u(v122+(v123*v114+v126*v117))*int64(1000000)
			case 2:
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 20, 4)))
				v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 4)))
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
				v155 = base.I64_extend_i32_u(v145 + (v146*int32(100) + v149*int32(10000)))
				v157 = v155
			default:
				v155 = int64(0)
				v157 = v155
			}
			v160 = v157
			m.G0 = v10 + int32(48)
			return v160
		}
	}
}
