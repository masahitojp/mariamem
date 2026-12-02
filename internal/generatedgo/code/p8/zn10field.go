package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10Field_blob11sort_stringEPhj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h, __sv27, __sv27__h, __sv28, __sv28__h, __sv29, __sv29__h, __sv30, __sv30__h, __sv31, __sv31__h, __sv32, __sv32__h, __sv33, __sv33__h, __sv34, __sv34__h, __sv35, __sv35__h, __sv36, __sv36__h, __sv37, __sv37__h, __sv38, __sv38__h, __sv39, __sv39__h, __sv40, __sv40__h, __sv41, __sv41__h, __sv42, __sv42__h, __sv43, __sv43__h, __sv44, __sv44__h, __sv45, __sv45__h, __sv46, __sv46__h, __sv47, __sv47__h, __sv48, __sv48__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h, __sv27, __sv27__h, __sv28, __sv28__h, __sv29, __sv29__h, __sv30, __sv30__h, __sv31, __sv31__h, __sv32, __sv32__h, __sv33, __sv33__h, __sv34, __sv34__h, __sv35, __sv35__h, __sv36, __sv36__h, __sv37, __sv37__h, __sv38, __sv38__h, __sv39, __sv39__h, __sv40, __sv40__h, __sv41, __sv41__h, __sv42, __sv42__h, __sv43, __sv43__h, __sv44, __sv44__h, __sv45, __sv45__h, __sv46, __sv46__h, __sv47, __sv47__h, __sv48, __sv48__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13, v13__h uint64
	_, _ = v13, v13__h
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v127 int32
	_ = v127
	var v131 int64
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v160 int32
	_ = v160
	var v182 int32
	_ = v182
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int64
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int64
	_ = v247
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = int32(18519724)
	v13, v13__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v9, int32(28), v13, v13__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 2))) = uint16(v4)
	v19 = v9 + int32(24)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32, int32) int32)(m, l0, v19, v19)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		v227 = int32(m.ExcTag)
		v228 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
		if v231 == int32(1) {
			v234 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v234)
			v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
			F_my_free(m, v236)
			mBase = m.M
			v238 = m.ExcPending
			if v238 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v244 = m.ExcPending
				if v244 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v227)
					m.ExcVals[0] = uint64(v228)
					m.ExcPending = 1
				}
				return
			}
		} else {
			{
				m.ExcTag = uint32(v227)
				m.ExcVals[0] = uint64(v228)
				m.ExcPending = 1
			}
			return
		}
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
		if v27 != 0 {
			if v26 == int32(18519724) {
				v35 = base.I64_extend_i32_u(v27)
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
				v37 = l2 - v36
				v38 = l1 + v37
				switch v36 - int32(1) {
				case 0:
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v35)
				case 1:
					v42 = base.I32_wrap_i64(v35)
					v43 = int32(8)
					v49 = v42<<(uint(v43)%32) | int32(base.Ui32(v42&int32(65280))>>(uint(v43)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v49)
				case 2:
					v52 = int64(base.Ui64(v35) >> (uint(int64(16)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v52)
					v54 = base.I32_wrap_i64(v35)
					v55 = int32(8)
					v61 = v54<<(uint(v55)%32) | int32(base.Ui32(v54&int32(65280))>>(uint(v55)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 2))) = uint16(v61)
				case 3:
					v63 = base.I32_wrap_i64(v35)
					v77 = int32(0)
					__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v63) >> (uint(int32(24)) % 32)))
					__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v63)>>(uint(int32(16))%32)))
					__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v63)>>(uint(int32(8))%32)))
					__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v63)
					base.Simd_p_v128_store32_lane(m, v38, v77, v77, __sv1, __sv1__h)
				case 4:
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))) = uint8(v35)
					v85 = base.I32_wrap_i64(v35)
					v98 = int32(0)
					__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v35) >> (uint(int64(32)) % 64))))
					__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), int32(base.Ui32(v85)>>(uint(int32(24))%32)))
					__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v85)>>(uint(int32(16))%32)))
					__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v85)>>(uint(int32(8))%32)))
					base.Simd_p_v128_store32_lane(m, v38, v98, v98, __sv5, __sv5__h)
				case 5:
					v101 = base.I32_wrap_i64(v35)
					v102 = int32(8)
					v108 = v101<<(uint(v102)%32) | int32(base.Ui32(v101&int32(65280))>>(uint(v102)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 2))) = uint16(v108)
					v127 = int32(0)
					__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v35) >> (uint(int64(40)) % 64))))
					__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(int64(32))%64))))
					__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), int32(base.Ui32(v101)>>(uint(int32(24))%32)))
					__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v101)>>(uint(int32(16))%32)))
					base.Simd_p_v128_store32_lane(m, v38, v127, v127, __sv9, __sv9__h)
				case 6:
					v131 = int64(base.Ui64(v35) >> (uint(int64(16)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))) = uint8(v131)
					v133 = base.I32_wrap_i64(v35)
					v134 = int32(8)
					v140 = v133<<(uint(v134)%32) | int32(base.Ui32(v133&int32(65280))>>(uint(v134)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 5, 2))) = uint16(v140)
					v160 = int32(0)
					__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v35) >> (uint(int64(48)) % 64))))
					__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(int64(40))%64))))
					__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(int64(32))%64))))
					__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), int32(base.Ui32(v133)>>(uint(int32(24))%32)))
					base.Simd_p_v128_store32_lane(m, v38, v160, v160, __sv13, __sv13__h)
				case 7:
					v182 = base.I32_wrap_i64(v35)
					v197 = int32(0)
					__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v35) >> (uint(int64(56)) % 64))))
					__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(int64(48))%64))))
					__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(int64(40))%64))))
					__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(int64(32))%64))))
					__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v182)>>(uint(int32(24))%32)))
					__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v182)>>(uint(int32(16))%32)))
					__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v182)>>(uint(int32(8))%32)))
					__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v182)
					base.Simd_p_v128_store64_lane(m, v38, v197, v197, __sv17, __sv17__h)
				default:
				}
				v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				v203 = v37
				v204 = v202
			} else {
				v203 = l2
				v204 = v26
			}
			v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
			v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 108, 4)))
			v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 16, 4)))
			m.T0[v210].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, v9+int32(12), v204, l1, v203, v203, v207, v27, int32(192))
			mBase = m.M
			v212 = m.ExcPending
			if v212 != 0 {
				v227 = int32(m.ExcTag)
				v228 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
				if v231 == int32(1) {
					v234 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v234)
					v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
					F_my_free(m, v236)
					mBase = m.M
					v238 = m.ExcPending
					if v238 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v244 = m.ExcPending
						if v244 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v227)
							m.ExcVals[0] = uint64(v228)
							m.ExcPending = 1
						}
						return
					}
				} else {
					{
						m.ExcTag = uint32(v227)
						m.ExcVals[0] = uint64(v228)
						m.ExcPending = 1
					}
					return
				}
			} else {
				v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
				if v213&int32(2) == int32(0) {
				} else {
					v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v218 != 0 {
						v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 32, 4)))
						v246 = v219
					} else {
						v220 = m.G1
						v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(372))), 0, 4)))
						v246 = v223
					}
					v247 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 16536, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 16536, 8))) = v247 + int64(1)
				}
				v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
				if v254 == int32(1) {
					v257 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v257)
					v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
					F_my_free(m, v259)
					mBase = m.M
					v261 = m.ExcPending
					if v261 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v267 = m.ExcPending
						if v267 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v9 + int32(48)
						return
					}
				} else {
					m.G0 = v9 + int32(48)
					return
				}
			}
		} else {
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 100, 1))))
			if v28 != 0 {
				if v26 == int32(18519724) {
					v35 = base.I64_extend_i32_u(v27)
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					v37 = l2 - v36
					v38 = l1 + v37
					switch v36 - int32(1) {
					case 0:
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v35)
					case 1:
						v42 = base.I32_wrap_i64(v35)
						v43 = int32(8)
						v49 = v42<<(uint(v43)%32) | int32(base.Ui32(v42&int32(65280))>>(uint(v43)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v49)
					case 2:
						v52 = int64(base.Ui64(v35) >> (uint(int64(16)) % 64))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v52)
						v54 = base.I32_wrap_i64(v35)
						v55 = int32(8)
						v61 = v54<<(uint(v55)%32) | int32(base.Ui32(v54&int32(65280))>>(uint(v55)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 2))) = uint16(v61)
					case 3:
						v63 = base.I32_wrap_i64(v35)
						v77 = int32(0)
						__sv28, __sv28__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v63) >> (uint(int32(24)) % 32)))
						__sv27, __sv27__h = base.Simd_p_i8x16_replace_lane(__sv28, __sv28__h, int32(1), int32(base.Ui32(v63)>>(uint(int32(16))%32)))
						__sv26, __sv26__h = base.Simd_p_i8x16_replace_lane(__sv27, __sv27__h, int32(2), int32(base.Ui32(v63)>>(uint(int32(8))%32)))
						__sv25, __sv25__h = base.Simd_p_i8x16_replace_lane(__sv26, __sv26__h, int32(3), v63)
						base.Simd_p_v128_store32_lane(m, v38, v77, v77, __sv25, __sv25__h)
					case 4:
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))) = uint8(v35)
						v85 = base.I32_wrap_i64(v35)
						v98 = int32(0)
						__sv32, __sv32__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v35) >> (uint(int64(32)) % 64))))
						__sv31, __sv31__h = base.Simd_p_i8x16_replace_lane(__sv32, __sv32__h, int32(1), int32(base.Ui32(v85)>>(uint(int32(24))%32)))
						__sv30, __sv30__h = base.Simd_p_i8x16_replace_lane(__sv31, __sv31__h, int32(2), int32(base.Ui32(v85)>>(uint(int32(16))%32)))
						__sv29, __sv29__h = base.Simd_p_i8x16_replace_lane(__sv30, __sv30__h, int32(3), int32(base.Ui32(v85)>>(uint(int32(8))%32)))
						base.Simd_p_v128_store32_lane(m, v38, v98, v98, __sv29, __sv29__h)
					case 5:
						v101 = base.I32_wrap_i64(v35)
						v102 = int32(8)
						v108 = v101<<(uint(v102)%32) | int32(base.Ui32(v101&int32(65280))>>(uint(v102)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 2))) = uint16(v108)
						v127 = int32(0)
						__sv36, __sv36__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v35) >> (uint(int64(40)) % 64))))
						__sv35, __sv35__h = base.Simd_p_i8x16_replace_lane(__sv36, __sv36__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(int64(32))%64))))
						__sv34, __sv34__h = base.Simd_p_i8x16_replace_lane(__sv35, __sv35__h, int32(2), int32(base.Ui32(v101)>>(uint(int32(24))%32)))
						__sv33, __sv33__h = base.Simd_p_i8x16_replace_lane(__sv34, __sv34__h, int32(3), int32(base.Ui32(v101)>>(uint(int32(16))%32)))
						base.Simd_p_v128_store32_lane(m, v38, v127, v127, __sv33, __sv33__h)
					case 6:
						v131 = int64(base.Ui64(v35) >> (uint(int64(16)) % 64))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))) = uint8(v131)
						v133 = base.I32_wrap_i64(v35)
						v134 = int32(8)
						v140 = v133<<(uint(v134)%32) | int32(base.Ui32(v133&int32(65280))>>(uint(v134)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 5, 2))) = uint16(v140)
						v160 = int32(0)
						__sv40, __sv40__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v35) >> (uint(int64(48)) % 64))))
						__sv39, __sv39__h = base.Simd_p_i8x16_replace_lane(__sv40, __sv40__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(int64(40))%64))))
						__sv38, __sv38__h = base.Simd_p_i8x16_replace_lane(__sv39, __sv39__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(int64(32))%64))))
						__sv37, __sv37__h = base.Simd_p_i8x16_replace_lane(__sv38, __sv38__h, int32(3), int32(base.Ui32(v133)>>(uint(int32(24))%32)))
						base.Simd_p_v128_store32_lane(m, v38, v160, v160, __sv37, __sv37__h)
					case 7:
						v182 = base.I32_wrap_i64(v35)
						v197 = int32(0)
						__sv48, __sv48__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v35) >> (uint(int64(56)) % 64))))
						__sv47, __sv47__h = base.Simd_p_i8x16_replace_lane(__sv48, __sv48__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(int64(48))%64))))
						__sv46, __sv46__h = base.Simd_p_i8x16_replace_lane(__sv47, __sv47__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(int64(40))%64))))
						__sv45, __sv45__h = base.Simd_p_i8x16_replace_lane(__sv46, __sv46__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(int64(32))%64))))
						__sv44, __sv44__h = base.Simd_p_i8x16_replace_lane(__sv45, __sv45__h, int32(4), int32(base.Ui32(v182)>>(uint(int32(24))%32)))
						__sv43, __sv43__h = base.Simd_p_i8x16_replace_lane(__sv44, __sv44__h, int32(5), int32(base.Ui32(v182)>>(uint(int32(16))%32)))
						__sv42, __sv42__h = base.Simd_p_i8x16_replace_lane(__sv43, __sv43__h, int32(6), int32(base.Ui32(v182)>>(uint(int32(8))%32)))
						__sv41, __sv41__h = base.Simd_p_i8x16_replace_lane(__sv42, __sv42__h, int32(7), v182)
						base.Simd_p_v128_store64_lane(m, v38, v197, v197, __sv41, __sv41__h)
					default:
					}
					v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
					v203 = v37
					v204 = v202
				} else {
					v203 = l2
					v204 = v26
				}
				v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
				v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 108, 4)))
				v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 16, 4)))
				m.T0[v210].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, v9+int32(12), v204, l1, v203, v203, v207, v27, int32(192))
				mBase = m.M
				v212 = m.ExcPending
				if v212 != 0 {
					v227 = int32(m.ExcTag)
					v228 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
					if v231 == int32(1) {
						v234 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v234)
						v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
						F_my_free(m, v236)
						mBase = m.M
						v238 = m.ExcPending
						if v238 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v244 = m.ExcPending
							if v244 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v227)
								m.ExcVals[0] = uint64(v228)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v227)
							m.ExcVals[0] = uint64(v228)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
					if v213&int32(2) == int32(0) {
					} else {
						v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v218 != 0 {
							v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 32, 4)))
							v246 = v219
						} else {
							v220 = m.G1
							v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(372))), 0, 4)))
							v246 = v223
						}
						v247 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 16536, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 16536, 8))) = v247 + int64(1)
					}
					v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
					if v254 == int32(1) {
						v257 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v257)
						v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
						F_my_free(m, v259)
						mBase = m.M
						v261 = m.ExcPending
						if v261 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v267 = m.ExcPending
							if v267 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v9 + int32(48)
							return
						}
					} else {
						m.G0 = v9 + int32(48)
						return
					}
				}
			} else {
				if l2 == int32(0) {
				} else {
					base.MemoryFill(m, l1, int32(0), l2)
				}
				v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
				if v254 == int32(1) {
					v257 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v257)
					v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
					F_my_free(m, v259)
					mBase = m.M
					v261 = m.ExcPending
					if v261 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v267 = m.ExcPending
						if v267 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v9 + int32(48)
						return
					}
				} else {
					m.G0 = v9 + int32(48)
					return
				}
			}
		}
	}
}
func F__ZN10Field_blob12do_conv_blobEPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v6 = l0 + int32(44)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32, int32) int32)(m, v4, v6, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32) int32)(m, v11, v12, v13, v14)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN10Field_blob13hash_not_nullEP6Hasher(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v19 int64
	_ = v19
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v8)), 0, 4)))
	if v10 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		switch v8 - int32(1) {
		case 0:
			v14 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
			v25 = v14
		case 1:
			v15 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
			v25 = v15
		case 2:
			v16 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
			v19 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(2))), 0, 1))))
			v25 = v16 | v19<<(uint(int64(16))%64)
		case 3:
			v23 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))))
			v25 = v23
		default:
			v25 = int64(0)
		case 7:
			v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8)))
			v25 = v24
		}
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 108, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
		m.T0[v28].(func(*base.Module, int32, int32, int32, int32))(m, l1, v11, v10, base.I32_wrap_i64(v25))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN10Field_enum11sort_stringEPhj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v13 int64
	_ = v13
	var v17 int64
	_ = v17
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	switch v7 {
	case 0:
	case 1:
		v8 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
		v19 = v8
		v25 = int32(0)
		v26 = l1 + v7 - int32(1)
		v27 = v19
		for {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v27)
			v30 = int32(1)
			v35 = v25 + v30
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if base.Ui32(v35) < base.Ui32(v36) {
				v25 = v35
				v26 = v26 - v30
				v27 = int64(base.Ui64(v27) >> (uint(int64(8)) % 64))
				continue
			} else {
				break
			}
			break
		}
	case 2:
		v9 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
		v19 = v9
		v25 = int32(0)
		v26 = l1 + v7 - int32(1)
		v27 = v19
		for {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v27)
			v30 = int32(1)
			v35 = v25 + v30
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if base.Ui32(v35) < base.Ui32(v36) {
				v25 = v35
				v26 = v26 - v30
				v27 = int64(base.Ui64(v27) >> (uint(int64(8)) % 64))
				continue
			} else {
				break
			}
			break
		}
	case 3:
		v10 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
		v13 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(2))), 0, 1))))
		v19 = v10 | v13<<(uint(int64(16))%64)
		v25 = int32(0)
		v26 = l1 + v7 - int32(1)
		v27 = v19
		for {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v27)
			v30 = int32(1)
			v35 = v25 + v30
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if base.Ui32(v35) < base.Ui32(v36) {
				v25 = v35
				v26 = v26 - v30
				v27 = int64(base.Ui64(v27) >> (uint(int64(8)) % 64))
				continue
			} else {
				break
			}
			break
		}
	case 4:
		v17 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))))
		v19 = v17
		v25 = int32(0)
		v26 = l1 + v7 - int32(1)
		v27 = v19
		for {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v27)
			v30 = int32(1)
			v35 = v25 + v30
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if base.Ui32(v35) < base.Ui32(v36) {
				v25 = v35
				v26 = v26 - v30
				v27 = int64(base.Ui64(v27) >> (uint(int64(8)) % 64))
				continue
			} else {
				break
			}
			break
		}
	default:
		v19 = int64(0)
		v25 = int32(0)
		v26 = l1 + v7 - int32(1)
		v27 = v19
		for {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v27)
			v30 = int32(1)
			v35 = v25 + v30
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if base.Ui32(v35) < base.Ui32(v36) {
				v25 = v35
				v26 = v26 - v30
				v27 = int64(base.Ui64(v27) >> (uint(int64(8)) % 64))
				continue
			} else {
				break
			}
			break
		}
	case 8:
		v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8)))
		v19 = v18
		v25 = int32(0)
		v26 = l1 + v7 - int32(1)
		v27 = v19
		for {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v27)
			v30 = int32(1)
			v35 = v25 + v30
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if base.Ui32(v35) < base.Ui32(v36) {
				v25 = v35
				v26 = v26 - v30
				v27 = int64(base.Ui64(v27) >> (uint(int64(8)) % 64))
				continue
			} else {
				break
			}
			break
		}
	}
	return
}
func F__ZN10Field_geom5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4)))
		v11 = v6
	} else {
		v7 = m.G1
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(372))), 0, 4)))
		v11 = v10
	}
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2516, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1664, 4)))
	F_my_message(m, int32(1416), v14, int32(0))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		return int32(-1)
	}
}
func F__ZN10Field_null7val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
	return l2
}
func F__ZN10Field_tiny7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int64
	_ = v4
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
	if v7 != 0 {
		v8 = v4 & int64(255)
	} else {
		v8 = v4
	}
	return v8
}
