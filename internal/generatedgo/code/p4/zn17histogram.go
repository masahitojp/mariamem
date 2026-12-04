package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Histogram_json_hb14create_builderEP5Fieldjy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 float64
	_ = v64
	var v68 int64
	_ = v68
	var v73 int32
	_ = v73
	var v80 float64
	_ = v80
	var v85 float64
	_ = v85
	var v91 float64
	_ = v91
	var v99 float64
	_ = v99
	var v103 float64
	_ = v103
	var v106 float64
	_ = v106
	var v109 float64
	_ = v109
	var v110 int64
	_ = v110
	var v113 int64
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int64
	_ = v142
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int64
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int64
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	v7 = m.G0
	v8 = m.G1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
	v13 = F_thd_alloc(m, v11, int32(224))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v13 != 0 {
			v23 = m.G0
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = l1
			v29, v29__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v13, int32(32), v29, v29__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 192, 4))) = int32(18521900)
			v34 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = v34
			v36 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 94, 1))) = uint8(v36)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 2))) = uint16(v36)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 4))) = v34
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(17031140)
			base.Simd_p_v128_store(m, v13, int32(196), v29, v29__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 212, 2))) = uint16(v34)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 216, 8))) = int64(4294967295)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 180, 4))) = v13 + int32(100)
			v56 = v13 + int32(88)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 188, 4))) = v56
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v64 = base.F64_add(base.F64_div(base.F64_convert_i64_u(l3), base.F64_convert_i32_u(v60)), float64(0.5))
			v68 = base.I64_reinterpret_f64(v64)
			v73 = base.I32_wrap_i64(int64(base.Ui64(v68)>>(uint(int64(52))%64))) & int32(2047)
			if base.Ui32(v73) <= base.Ui32(int32(1074)) {
				if base.Ui32(v73) <= base.Ui32(int32(1021)) {
					v109 = base.F64_mul(v64, float64(0))
				} else {
					v80 = base.F64_abs(v64)
					v85 = base.F64_sub(base.F64_add(base.F64_add(v80, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), v80)
					if base.F64_gt(v85, float64(0.5)) != 0 {
						v99 = base.F64_add(base.F64_add(v80, v85), float64(-1))
					} else {
						v91 = base.F64_add(v80, v85)
						if base.F64_le(v85, float64(-0.5)) == int32(0) {
							v99 = v91
						} else {
							v99 = base.F64_add(v91, float64(1))
						}
					}
					if v68 < int64(0) {
						v103 = base.F64_neg(v99)
					} else {
						v103 = v99
					}
					v106 = v103
					v109 = v106
				}
			} else {
				v106 = v64
				v109 = v106
			}
			v110 = base.I64_trunc_sat_f64_s(v109)
			if base.Ui64(v110) <= base.Ui64(int64(1)) {
				v113 = int64(1)
			} else {
				v113 = v110
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 8))) = v113
			v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v116 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = v116
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = v116
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = v115
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 8))) = int64(0)
			v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 240, 4)))
			v125 = m.T0[v124].(func(*base.Module, int32) int32)(m, l1)
			mBase = m.M
			v126 = m.ExcPending
			if v126 != 0 {
				v268 = int32(m.ExcTag)
				v269 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v23
				v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))))
				if v272 == int32(1) {
					v275 = m.G0
					v276 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))) = uint8(v276)
					v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 108, 4)))
					F_my_free(m, v278)
					mBase = m.M
					v280 = m.ExcPending
					if v280 != 0 {
						m.ExcPending = 0
						m.G0 = v275
						F__ZSt9terminatev(m)
						mBase = m.M
						v286 = m.ExcPending
						if v286 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v268)
							m.ExcVals[0] = uint64(v269)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v268)
						m.ExcVals[0] = uint64(v269)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 1))) = uint8(base.B2i32(v125 == int32(16)))
				F__ZN11Json_writer12start_objectEv(m, v56)
				mBase = m.M
				v131 = m.ExcPending
				if v131 != 0 {
					v268 = int32(m.ExcTag)
					v269 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v23
					v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))))
					if v272 == int32(1) {
						v275 = m.G0
						v276 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))) = uint8(v276)
						v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 108, 4)))
						F_my_free(m, v278)
						mBase = m.M
						v280 = m.ExcPending
						if v280 != 0 {
							m.ExcPending = 0
							m.G0 = v275
							F__ZSt9terminatev(m)
							mBase = m.M
							v286 = m.ExcPending
							if v286 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v268)
								m.ExcVals[0] = uint64(v269)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v268)
							m.ExcVals[0] = uint64(v269)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v132 = m.G0
					v134 = v132 - int32(192)
					m.G0 = v134
					v136 = m.G1
					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+int32(372))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16, 4))) = int32(0)
					v142 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 7416, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 8))) = v142
					v148 = F__ZN8DatetimeC2EP3THDRK10my_timeval(m, v134+int32(28), v139, v134+int32(8))
					mBase = m.M
					v149 = m.ExcPending
					if v149 != 0 {
						v268 = int32(m.ExcTag)
						v269 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v23
						v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))))
						if v272 == int32(1) {
							v275 = m.G0
							v276 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))) = uint8(v276)
							v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 108, 4)))
							F_my_free(m, v278)
							mBase = m.M
							v280 = m.ExcPending
							if v280 != 0 {
								m.ExcPending = 0
								m.G0 = v275
								F__ZSt9terminatev(m)
								mBase = m.M
								v286 = m.ExcPending
								if v286 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v268)
									m.ExcVals[0] = uint64(v269)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v268)
								m.ExcVals[0] = uint64(v269)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 32, 4)))
						if v150 == int32(1) {
							v154 = v134 - int32(-64)
							v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 2))))
							v159 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 1))) = uint8(v159)
							v161 = int32(100)
							v162 = base.I32_div_u_s(v158, v161)
							v165 = int32(1)
							v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162&int32(255)<<(uint(v165)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 2))) = uint16(v167)
							v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v158-v162*v161)&int32(65535)<<(uint(v165)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 2, 2))) = uint16(v176)
							v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 7, 1))) = uint8(v159)
							v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178<<(uint(v165)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 5, 2))) = uint16(v183)
							v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 8, 1))))
							v186 = int32(32)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 10, 1))) = uint8(v186)
							v190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185<<(uint(v165)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 2))) = uint16(v190)
							v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 12, 1))))
							v193 = int32(58)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 13, 1))) = uint8(v193)
							v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192<<(uint(v165)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 11, 2))) = uint16(v197)
							v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 16, 1))))
							v207 = int32(58)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 1))) = uint8(v207)
							v209 = int32(1)
							v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206<<(uint(v209)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 14, 2))) = uint16(v211)
							v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 20, 1))))
							v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213<<(uint(v209)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 17, 2))) = uint16(v216)
							v234 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(19))), 0, 1))) = uint8(v234)
						} else {
						}
						v238 = v13 + int32(88)
						v240 = F__ZN11Json_writer10add_memberEPKc(m, v238, int32(8610818))
						mBase = m.M
						v241 = m.ExcPending
						if v241 != 0 {
							v268 = int32(m.ExcTag)
							v269 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v23
							v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))))
							if v272 == int32(1) {
								v275 = m.G0
								v276 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))) = uint8(v276)
								v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 108, 4)))
								F_my_free(m, v278)
								mBase = m.M
								v280 = m.ExcPending
								if v280 != 0 {
									m.ExcPending = 0
									m.G0 = v275
									F__ZSt9terminatev(m)
									mBase = m.M
									v286 = m.ExcPending
									if v286 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v268)
										m.ExcVals[0] = uint64(v269)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v268)
									m.ExcVals[0] = uint64(v269)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v242 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))))
							F__ZN11Json_writer7add_ullEy(m, v240, v242)
							mBase = m.M
							v244 = m.ExcPending
							if v244 != 0 {
								v268 = int32(m.ExcTag)
								v269 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v23
								v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))))
								if v272 == int32(1) {
									v275 = m.G0
									v276 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))) = uint8(v276)
									v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 108, 4)))
									F_my_free(m, v278)
									mBase = m.M
									v280 = m.ExcPending
									if v280 != 0 {
										m.ExcPending = 0
										m.G0 = v275
										F__ZSt9terminatev(m)
										mBase = m.M
										v286 = m.ExcPending
										if v286 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v268)
											m.ExcVals[0] = uint64(v269)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v268)
										m.ExcVals[0] = uint64(v269)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v246 = F__ZN11Json_writer10add_memberEPKc(m, v238, int32(8457104))
								mBase = m.M
								v247 = m.ExcPending
								if v247 != 0 {
									v268 = int32(m.ExcTag)
									v269 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v23
									v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))))
									if v272 == int32(1) {
										v275 = m.G0
										v276 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))) = uint8(v276)
										v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 108, 4)))
										F_my_free(m, v278)
										mBase = m.M
										v280 = m.ExcPending
										if v280 != 0 {
											m.ExcPending = 0
											m.G0 = v275
											F__ZSt9terminatev(m)
											mBase = m.M
											v286 = m.ExcPending
											if v286 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v268)
												m.ExcVals[0] = uint64(v269)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v268)
											m.ExcVals[0] = uint64(v269)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									F__ZN11Json_writer7add_strEPKc(m, v246, v134-int32(-64))
									mBase = m.M
									v251 = m.ExcPending
									if v251 != 0 {
										v268 = int32(m.ExcTag)
										v269 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v23
										v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))))
										if v272 == int32(1) {
											v275 = m.G0
											v276 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))) = uint8(v276)
											v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 108, 4)))
											F_my_free(m, v278)
											mBase = m.M
											v280 = m.ExcPending
											if v280 != 0 {
												m.ExcPending = 0
												m.G0 = v275
												F__ZSt9terminatev(m)
												mBase = m.M
												v286 = m.ExcPending
												if v286 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v268)
													m.ExcVals[0] = uint64(v269)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v268)
												m.ExcVals[0] = uint64(v269)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										v253 = F__ZN11Json_writer10add_memberEPKc(m, v238, int32(8417932))
										mBase = m.M
										v254 = m.ExcPending
										if v254 != 0 {
											v268 = int32(m.ExcTag)
											v269 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v23
											v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))))
											if v272 == int32(1) {
												v275 = m.G0
												v276 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))) = uint8(v276)
												v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 108, 4)))
												F_my_free(m, v278)
												mBase = m.M
												v280 = m.ExcPending
												if v280 != 0 {
													m.ExcPending = 0
													m.G0 = v275
													F__ZSt9terminatev(m)
													mBase = m.M
													v286 = m.ExcPending
													if v286 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v268)
														m.ExcVals[0] = uint64(v269)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												{
													m.ExcTag = uint32(v268)
													m.ExcVals[0] = uint64(v269)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											F__ZN11Json_writer7add_strEPKc(m, v253, int32(27402688))
											mBase = m.M
											v257 = m.ExcPending
											if v257 != 0 {
												v268 = int32(m.ExcTag)
												v269 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v23
												v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))))
												if v272 == int32(1) {
													v275 = m.G0
													v276 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))) = uint8(v276)
													v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 108, 4)))
													F_my_free(m, v278)
													mBase = m.M
													v280 = m.ExcPending
													if v280 != 0 {
														m.ExcPending = 0
														m.G0 = v275
														F__ZSt9terminatev(m)
														mBase = m.M
														v286 = m.ExcPending
														if v286 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v268)
															m.ExcVals[0] = uint64(v269)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													{
														m.ExcTag = uint32(v268)
														m.ExcVals[0] = uint64(v269)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												m.G0 = v134 + int32(192)
												v262 = F__ZN11Json_writer10add_memberEPKc(m, v56, int32(8707861))
												mBase = m.M
												v263 = m.ExcPending
												if v263 != 0 {
													v268 = int32(m.ExcTag)
													v269 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v23
													v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))))
													if v272 == int32(1) {
														v275 = m.G0
														v276 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))) = uint8(v276)
														v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 108, 4)))
														F_my_free(m, v278)
														mBase = m.M
														v280 = m.ExcPending
														if v280 != 0 {
															m.ExcPending = 0
															m.G0 = v275
															F__ZSt9terminatev(m)
															mBase = m.M
															v286 = m.ExcPending
															if v286 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															{
																m.ExcTag = uint32(v268)
																m.ExcVals[0] = uint64(v269)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														{
															m.ExcTag = uint32(v268)
															m.ExcVals[0] = uint64(v269)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													F__ZN11Json_writer11start_arrayEv(m, v262)
													mBase = m.M
													v265 = m.ExcPending
													if v265 != 0 {
														v268 = int32(m.ExcTag)
														v269 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v23
														v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))))
														if v272 == int32(1) {
															v275 = m.G0
															v276 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 124, 1))) = uint8(v276)
															v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 108, 4)))
															F_my_free(m, v278)
															mBase = m.M
															v280 = m.ExcPending
															if v280 != 0 {
																m.ExcPending = 0
																m.G0 = v275
																F__ZSt9terminatev(m)
																mBase = m.M
																v286 = m.ExcPending
																if v286 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v268)
																	m.ExcVals[0] = uint64(v269)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															{
																m.ExcTag = uint32(v268)
																m.ExcVals[0] = uint64(v269)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														return v13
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
		} else {
			return v13
		}
	}
}
func F__ZN17Histogram_json_hb17range_selectivityEP5FieldP12st_key_rangeS3_d(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) float64 {
	mBase := m.M
	_ = mBase
	var v8 float64
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v41 int32
	_ = v41
	var v45 float64
	_ = v45
	var v50 float64
	_ = v50
	var v51 float64
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v63 float64
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 float64
	_ = v66
	var v67 int32
	_ = v67
	var v72 float64
	_ = v72
	var v78 float64
	_ = v78
	var v80 float64
	_ = v80
	var v88 float64
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int64
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v146 float64
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 float64
	_ = v153
	var v158 float64
	_ = v158
	var v159 float64
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 float64
	_ = v162
	var v168 float64
	_ = v168
	var v174 float64
	_ = v174
	var v176 float64
	_ = v176
	var v190 float64
	_ = v190
	var v195 float64
	_ = v195
	v8 = float64(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	if l2 == int32(0) {
		v88 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l3 != 0 {
		goto L29
	} else {
		goto L30
	}
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v21 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v22 != 0 {
		v88 = v8
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v26 = base.B2i32(v21 != int32(0))
	v27 = v20 + v26
	v30 = F__ZN17Histogram_json_hb11find_bucketEPK5FieldPKhPi(m, l0, l1, v27, v16+int32(12))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L5
L7:
	;
	return float64(0)
L8:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v37 = v34 + v30<<(uint(int32(5))%32)
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 8)))
	if v38 == int64(1) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v72 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v30<<(uint(int32(5))%32))), 16, 8)))
	if v30 != 0 {
		goto L26
	} else {
		goto L27
	}
L10:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	if v41 < int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v30 == (v53-v34)>>(uint(int32(5))%32)-int32(1) {
		goto L22
	} else {
		goto L23
	}
L13:
	;
	v66 = float64(0)
	v67 = v34
	goto L9
L14:
	;
	goto L15
L15:
	;
	v45 = float64(1)
	if v24 != int32(3) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v50 = float64(0)
	goto L18
L17:
	;
	v50 = v45
	goto L18
L18:
	;
	if v41 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v51 = v45
	goto L21
L20:
	;
	v51 = v50
	goto L21
L21:
	;
	v66 = v51
	v67 = v34
	goto L9
L22:
	;
	v60 = l0
	goto L24
L23:
	;
	v60 = v37
	goto L24
L24:
	;
	v63 = F__ZL20position_in_intervalP5FieldPKhjRKNSt3__212basic_stringIcNS3_11char_traitsIcEENS3_9allocatorIcEEEESB_(m, l1, v27, v23-v26, v37, v60+int32(32))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L7
	} else {
		goto L25
	}
L25:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v66 = v63
	v67 = v65
	goto L9
L26:
	;
	v78 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v30<<(uint(int32(5))%32)-int32(16))), 0, 8)))
	v80 = v78
	goto L28
L27:
	;
	v80 = float64(0)
	goto L28
L28:
	;
	v88 = base.F64_add(base.F64_mul(v66, base.F64_sub(v72, v80)), v80)
	goto L1
L29:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v97 = base.B2i32(v95 != int32(0))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v99 = v97 + v98
	v102 = F__ZN17Histogram_json_hb11find_bucketEPK5FieldPKhPi(m, l0, l1, v99, v16+int32(8))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L7
	} else {
		goto L32
	}
L30:
	;
	v190 = float64(1)
	goto L31
L31:
	;
	m.G0 = v16 + int32(16)
	if base.F64_lt(v190, v88) != 0 {
		goto L57
	} else {
		goto L58
	}
L32:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v104 != 0 {
		v110 = v104
		goto L37
	} else {
		goto L38
	}
L33:
	;
	v168 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v161<<(uint(int32(5))%32))), 16, 8)))
	if v161 != 0 {
		goto L54
	} else {
		goto L55
	}
L34:
	;
	v153 = float64(1)
	if v94 == int32(3) {
		goto L48
	} else {
		goto L49
	}
L35:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v132 == (v136-v131)>>(uint(int32(5))%32)-int32(1) {
		goto L44
	} else {
		goto L45
	}
L36:
	;
	v121 = int32(1)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v124 = v102 - v121
	v127 = v122 + v124<<(uint(int32(5))%32)
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 24, 8)))
	if v128 == int64(1) {
		v149 = v122
		v150 = v124
		v151 = v121
		goto L34
	} else {
		goto L43
	}
L37:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v114 = v111 + v102<<(uint(int32(5))%32)
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 24, 8)))
	if v115 != int64(1) {
		v131 = v111
		v132 = v102
		v134 = v114
		goto L35
	} else {
		goto L41
	}
L38:
	;
	if v94 == int32(3) {
		v110 = v104
		goto L37
	} else {
		goto L39
	}
L39:
	;
	if int32(0) < v102 {
		goto L36
	} else {
		goto L40
	}
L40:
	;
	v110 = int32(-1)
	goto L37
L41:
	;
	if int32(0) <= v110 {
		v149 = v111
		v150 = v102
		v151 = v110
		goto L34
	} else {
		goto L42
	}
L42:
	;
	v160 = v111
	v161 = v102
	v162 = float64(0)
	goto L33
L43:
	;
	v131 = v122
	v132 = v124
	v134 = v127
	goto L35
L44:
	;
	v143 = l0
	goto L46
L45:
	;
	v143 = v134
	goto L46
L46:
	;
	v146 = F__ZL20position_in_intervalP5FieldPKhjRKNSt3__212basic_stringIcNS3_11char_traitsIcEENS3_9allocatorIcEEEESB_(m, l1, v99, v93-v97, v134, v143+int32(32))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L7
	} else {
		goto L47
	}
L47:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v160 = v148
	v161 = v132
	v162 = v146
	goto L33
L48:
	;
	v158 = v153
	goto L50
L49:
	;
	v158 = float64(0)
	goto L50
L50:
	;
	if v151 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v159 = v153
	goto L53
L52:
	;
	v159 = v158
	goto L53
L53:
	;
	v160 = v149
	v161 = v150
	v162 = v159
	goto L33
L54:
	;
	v174 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v161<<(uint(int32(5))%32)-int32(16))), 0, 8)))
	v176 = v174
	goto L56
L55:
	;
	v176 = float64(0)
	goto L56
L56:
	;
	v190 = base.F64_add(base.F64_mul(v162, base.F64_sub(v168, v176)), v176)
	goto L31
L57:
	;
	v195 = v88
	goto L59
L58:
	;
	v195 = v190
	goto L59
L59:
	;
	return base.F64_sub(v195, v88)
}
