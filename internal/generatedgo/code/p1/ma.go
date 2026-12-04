package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ma_block_start_trans_no_versioning(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v2 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 52, 1))))
	v7 = v5 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 52, 1))) = uint8(v7)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 8))) = v12
	base.Simd_p_fx270(m, v11, v9)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v27 != 0 {
		v34 = v2
		return base.I32_extend8_s(v34)
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396192, 0, 4)))
		v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			v34 = v30
			return base.I32_extend8_s(v34)
		}
	}
}
func F__ma_ck_real_delete(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v111 int64
	_ = v111
	var v112 int64
	_ = v112
	var v121 int64
	_ = v121
	var v129 int64
	_ = v129
	var v135 int64
	_ = v135
	var v143 int64
	_ = v143
	var v144 int64
	_ = v144
	var v154 int64
	_ = v154
	var v165 int64
	_ = v165
	var v179 int64
	_ = v179
	var v180 int64
	_ = v180
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v200 int64
	_ = v200
	var v201 int64
	_ = v201
	var v202 int64
	_ = v202
	var v206 int64
	_ = v206
	var v210 int64
	_ = v210
	var v216 int64
	_ = v216
	var v217 int64
	_ = v217
	var v218 int64
	_ = v218
	var v222 int64
	_ = v222
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int64
	_ = v241
	var v244 int64
	_ = v244
	var v246 int64
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	v11 = m.G0
	v13 = v11 + int32(-64)
	m.G0 = v13
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	if v15 == int64(-1) {
		F__ma_set_fatal_error(m, l0, int32(126))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v265 = int32(1)
			m.G0 = v13 - int32(-64)
			return v265
		}
	} else {
		v24 = int32(1)
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
		v29 = v11 + int32(-4) - v28
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 56, 2))))
		v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 46, 2))))
		v35 = v31<<(uint(v24)%32) + v34
		if base.Ui32(v29) <= base.Ui32(v35+int32(32768)) {
			v54 = F_my_malloc(m, v35, int32(65552))
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return int32(0)
			} else {
				if v54 == int32(0) {
					v265 = v24
					m.G0 = v13 - int32(-64)
					return v265
				} else {
					v58 = v54
					v59 = int32(0)
					v64 = F__ma_fetch_keypage(m, v11+int32(-56), l0, v30, v15, int32(4), v58)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						if v64 != 0 {
							v261 = int32(1)
							if v59 != 0 {
								v265 = v261
								m.G0 = v13 - int32(-64)
								return v265
							} else {
								F_my_free(m, v58)
								mBase = m.M
								v264 = m.ExcPending
								if v264 != 0 {
									return int32(0)
								} else {
									v265 = v261
									m.G0 = v13 - int32(-64)
									return v265
								}
							}
						} else {
							v68 = int32(4)
							v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 1))))
							if v69 == v68 {
								v72 = int32(131137)
							} else {
								v72 = v68
							}
							v75 = F_d_search_2(m, l0, l1, v72, v11+int32(-56))
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								return int32(0)
							} else {
								if v75 == int32(0) {
									v261 = int32(0)
									if v59 != 0 {
										v265 = v261
										m.G0 = v13 - int32(-64)
										return v265
									} else {
										F_my_free(m, v58)
										mBase = m.M
										v264 = m.ExcPending
										if v264 != 0 {
											return int32(0)
										} else {
											v265 = v261
											m.G0 = v13 - int32(-64)
											return v265
										}
									}
								} else {
									if v75 < int32(0) {
										v261 = int32(1)
										if v59 != 0 {
											v265 = v261
											m.G0 = v13 - int32(-64)
											return v265
										} else {
											F_my_free(m, v58)
											mBase = m.M
											v264 = m.ExcPending
											if v264 != 0 {
												return int32(0)
											} else {
												v265 = v261
												m.G0 = v13 - int32(-64)
												return v265
											}
										}
									} else {
										if v75 == int32(2) {
											v84 = F__ma_enlarge_root(m, l0, l1, l2)
											mBase = m.M
											v85 = m.ExcPending
											if v85 != 0 {
												return int32(0)
											} else {
												v261 = base.B2i32(v84 != int32(0))
												if v59 != 0 {
													v265 = v261
													m.G0 = v13 - int32(-64)
													return v265
												} else {
													F_my_free(m, v58)
													mBase = m.M
													v264 = m.ExcPending
													if v264 != 0 {
														return int32(0)
													} else {
														v265 = v261
														m.G0 = v13 - int32(-64)
														return v265
													}
												}
											}
										} else {
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
											v94 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v90<<(uint(int32(4))%32))), 12, 1))) = uint8(v94)
											v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1380, 4)))
											if base.Ui32(v96) <= base.Ui32(v97+v98+v94) {
												if v97 != 0 {
													v106 = v98 + v58 + v97 - v97
													switch v97 - int32(1) {
													case 0:
														v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
														v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
														v241 = base.I64_extend_i32_u(v237 * v238)
														v244 = v241
													case 1:
														v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
														v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 1))))
														v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
														v244 = base.I64_extend_i32_u(v228 * (v229 | v230<<(uint(int32(8))%32)))
													case 2:
														v216 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
														v217 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))))
														v218 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 1))))
														v222 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
														v244 = v216 * (v217 | v218<<(uint(int64(8))%64) | v222<<(uint(int64(16))%64))
													case 3:
														v200 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
														v201 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 3, 1))))
														v202 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))))
														v206 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 1))))
														v210 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
														v244 = v200 * (v201 | v202<<(uint(int64(8))%64) | v206<<(uint(int64(16))%64) | v210<<(uint(int64(24))%64))
													case 4:
														v179 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
														v180 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
														v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(1))), 0, 4)))
														v191 = int32(8)
														v244 = v179 * (v180<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v185^base.I32_rotr(v185, int32(16)))&int32(-16711936))>>(uint(v191)%32))^base.I32_rotr(v185, v191)))
													case 5:
														v143 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
														v144 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))))
														v154 = int64(8)
														v165 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(4))), 0, 2))))
														v244 = v143 * (v144<<(uint(int64(40))%64)&int64(280375465082880) | v144<<(uint(int64(24))%64)&int64(1095216660480) | (v144<<(uint(v154)%64)&int64(4278190080) | int64(base.Ui64(v144)>>(uint(v154)%64))&int64(16711680) | (v165<<(uint(v154)%64)&int64(65280) | int64(base.Ui64(v165<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
													case 6:
														v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
														v112 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))))
														v121 = int64(16)
														v129 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 2))))
														v135 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 6, 1))))
														v244 = v111 * (v112<<(uint(int64(48))%64)&int64(71776119061217280) | (v112<<(uint(int64(32))%64)&int64(280375465082880) | v112<<(uint(v121)%64)&int64(1095216660480)) | (v112&int64(4278190080) | v129<<(uint(v121)%64)&int64(16711680) | (v135 | v129&int64(65280))))
													default:
														v241 = int64(-1)
														v244 = v241
													}
													v246 = v244
												} else {
													v246 = int64(-1)
												}
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v246
												v249 = F__ma_dispose(m, l0, v15, int32(0))
												mBase = m.M
												v250 = m.ExcPending
												if v250 != 0 {
													return int32(0)
												} else {
													v261 = base.B2i32(v249 != int32(0))
													if v59 != 0 {
														v265 = v261
														m.G0 = v13 - int32(-64)
														return v265
													} else {
														F_my_free(m, v58)
														mBase = m.M
														v264 = m.ExcPending
														if v264 != 0 {
															return int32(0)
														} else {
															v265 = v261
															m.G0 = v13 - int32(-64)
															return v265
														}
													}
												}
											} else {
												v257 = F__ma_write_keypage(m, v11+int32(-56), int32(2), int32(3))
												mBase = m.M
												v258 = m.ExcPending
												if v258 != 0 {
													return int32(0)
												} else {
													v261 = base.B2i32(v257 != int32(0))
													if v59 != 0 {
														v265 = v261
														m.G0 = v13 - int32(-64)
														return v265
													} else {
														F_my_free(m, v58)
														mBase = m.M
														v264 = m.ExcPending
														if v264 != 0 {
															return int32(0)
														} else {
															v265 = v261
															m.G0 = v13 - int32(-64)
															return v265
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
		} else {
			if base.B2i32(base.Ui32(int32(4096)) < base.Ui32(v35))&base.B2i32(base.Ui32(v29) <= base.Ui32(v35+int32(65536))) != 0 {
				v54 = F_my_malloc(m, v35, int32(65552))
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return int32(0)
				} else {
					if v54 == int32(0) {
						v265 = v24
						m.G0 = v13 - int32(-64)
						return v265
					} else {
						v58 = v54
						v59 = int32(0)
						v64 = F__ma_fetch_keypage(m, v11+int32(-56), l0, v30, v15, int32(4), v58)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							if v64 != 0 {
								v261 = int32(1)
								if v59 != 0 {
									v265 = v261
									m.G0 = v13 - int32(-64)
									return v265
								} else {
									F_my_free(m, v58)
									mBase = m.M
									v264 = m.ExcPending
									if v264 != 0 {
										return int32(0)
									} else {
										v265 = v261
										m.G0 = v13 - int32(-64)
										return v265
									}
								}
							} else {
								v68 = int32(4)
								v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 1))))
								if v69 == v68 {
									v72 = int32(131137)
								} else {
									v72 = v68
								}
								v75 = F_d_search_2(m, l0, l1, v72, v11+int32(-56))
								mBase = m.M
								v76 = m.ExcPending
								if v76 != 0 {
									return int32(0)
								} else {
									if v75 == int32(0) {
										v261 = int32(0)
										if v59 != 0 {
											v265 = v261
											m.G0 = v13 - int32(-64)
											return v265
										} else {
											F_my_free(m, v58)
											mBase = m.M
											v264 = m.ExcPending
											if v264 != 0 {
												return int32(0)
											} else {
												v265 = v261
												m.G0 = v13 - int32(-64)
												return v265
											}
										}
									} else {
										if v75 < int32(0) {
											v261 = int32(1)
											if v59 != 0 {
												v265 = v261
												m.G0 = v13 - int32(-64)
												return v265
											} else {
												F_my_free(m, v58)
												mBase = m.M
												v264 = m.ExcPending
												if v264 != 0 {
													return int32(0)
												} else {
													v265 = v261
													m.G0 = v13 - int32(-64)
													return v265
												}
											}
										} else {
											if v75 == int32(2) {
												v84 = F__ma_enlarge_root(m, l0, l1, l2)
												mBase = m.M
												v85 = m.ExcPending
												if v85 != 0 {
													return int32(0)
												} else {
													v261 = base.B2i32(v84 != int32(0))
													if v59 != 0 {
														v265 = v261
														m.G0 = v13 - int32(-64)
														return v265
													} else {
														F_my_free(m, v58)
														mBase = m.M
														v264 = m.ExcPending
														if v264 != 0 {
															return int32(0)
														} else {
															v265 = v261
															m.G0 = v13 - int32(-64)
															return v265
														}
													}
												}
											} else {
												v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
												v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
												v94 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v90<<(uint(int32(4))%32))), 12, 1))) = uint8(v94)
												v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
												v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1380, 4)))
												if base.Ui32(v96) <= base.Ui32(v97+v98+v94) {
													if v97 != 0 {
														v106 = v98 + v58 + v97 - v97
														switch v97 - int32(1) {
														case 0:
															v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
															v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
															v241 = base.I64_extend_i32_u(v237 * v238)
															v244 = v241
														case 1:
															v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
															v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 1))))
															v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
															v244 = base.I64_extend_i32_u(v228 * (v229 | v230<<(uint(int32(8))%32)))
														case 2:
															v216 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
															v217 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))))
															v218 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 1))))
															v222 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
															v244 = v216 * (v217 | v218<<(uint(int64(8))%64) | v222<<(uint(int64(16))%64))
														case 3:
															v200 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
															v201 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 3, 1))))
															v202 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))))
															v206 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 1))))
															v210 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
															v244 = v200 * (v201 | v202<<(uint(int64(8))%64) | v206<<(uint(int64(16))%64) | v210<<(uint(int64(24))%64))
														case 4:
															v179 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
															v180 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
															v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(1))), 0, 4)))
															v191 = int32(8)
															v244 = v179 * (v180<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v185^base.I32_rotr(v185, int32(16)))&int32(-16711936))>>(uint(v191)%32))^base.I32_rotr(v185, v191)))
														case 5:
															v143 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
															v144 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))))
															v154 = int64(8)
															v165 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(4))), 0, 2))))
															v244 = v143 * (v144<<(uint(int64(40))%64)&int64(280375465082880) | v144<<(uint(int64(24))%64)&int64(1095216660480) | (v144<<(uint(v154)%64)&int64(4278190080) | int64(base.Ui64(v144)>>(uint(v154)%64))&int64(16711680) | (v165<<(uint(v154)%64)&int64(65280) | int64(base.Ui64(v165<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
														case 6:
															v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
															v112 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))))
															v121 = int64(16)
															v129 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 2))))
															v135 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 6, 1))))
															v244 = v111 * (v112<<(uint(int64(48))%64)&int64(71776119061217280) | (v112<<(uint(int64(32))%64)&int64(280375465082880) | v112<<(uint(v121)%64)&int64(1095216660480)) | (v112&int64(4278190080) | v129<<(uint(v121)%64)&int64(16711680) | (v135 | v129&int64(65280))))
														default:
															v241 = int64(-1)
															v244 = v241
														}
														v246 = v244
													} else {
														v246 = int64(-1)
													}
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v246
													v249 = F__ma_dispose(m, l0, v15, int32(0))
													mBase = m.M
													v250 = m.ExcPending
													if v250 != 0 {
														return int32(0)
													} else {
														v261 = base.B2i32(v249 != int32(0))
														if v59 != 0 {
															v265 = v261
															m.G0 = v13 - int32(-64)
															return v265
														} else {
															F_my_free(m, v58)
															mBase = m.M
															v264 = m.ExcPending
															if v264 != 0 {
																return int32(0)
															} else {
																v265 = v261
																m.G0 = v13 - int32(-64)
																return v265
															}
														}
													}
												} else {
													v257 = F__ma_write_keypage(m, v11+int32(-56), int32(2), int32(3))
													mBase = m.M
													v258 = m.ExcPending
													if v258 != 0 {
														return int32(0)
													} else {
														v261 = base.B2i32(v257 != int32(0))
														if v59 != 0 {
															v265 = v261
															m.G0 = v13 - int32(-64)
															return v265
														} else {
															F_my_free(m, v58)
															mBase = m.M
															v264 = m.ExcPending
															if v264 != 0 {
																return int32(0)
															} else {
																v265 = v261
																m.G0 = v13 - int32(-64)
																return v265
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
			} else {
				v49 = v13 - (v35+int32(15))&int32(524272)
				m.G0 = v49
				v58 = v49
				v59 = int32(1)
				v64 = F__ma_fetch_keypage(m, v11+int32(-56), l0, v30, v15, int32(4), v58)
				mBase = m.M
				v65 = m.ExcPending
				if v65 != 0 {
					return int32(0)
				} else {
					if v64 != 0 {
						v261 = int32(1)
						if v59 != 0 {
							v265 = v261
							m.G0 = v13 - int32(-64)
							return v265
						} else {
							F_my_free(m, v58)
							mBase = m.M
							v264 = m.ExcPending
							if v264 != 0 {
								return int32(0)
							} else {
								v265 = v261
								m.G0 = v13 - int32(-64)
								return v265
							}
						}
					} else {
						v68 = int32(4)
						v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 1))))
						if v69 == v68 {
							v72 = int32(131137)
						} else {
							v72 = v68
						}
						v75 = F_d_search_2(m, l0, l1, v72, v11+int32(-56))
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							return int32(0)
						} else {
							if v75 == int32(0) {
								v261 = int32(0)
								if v59 != 0 {
									v265 = v261
									m.G0 = v13 - int32(-64)
									return v265
								} else {
									F_my_free(m, v58)
									mBase = m.M
									v264 = m.ExcPending
									if v264 != 0 {
										return int32(0)
									} else {
										v265 = v261
										m.G0 = v13 - int32(-64)
										return v265
									}
								}
							} else {
								if v75 < int32(0) {
									v261 = int32(1)
									if v59 != 0 {
										v265 = v261
										m.G0 = v13 - int32(-64)
										return v265
									} else {
										F_my_free(m, v58)
										mBase = m.M
										v264 = m.ExcPending
										if v264 != 0 {
											return int32(0)
										} else {
											v265 = v261
											m.G0 = v13 - int32(-64)
											return v265
										}
									}
								} else {
									if v75 == int32(2) {
										v84 = F__ma_enlarge_root(m, l0, l1, l2)
										mBase = m.M
										v85 = m.ExcPending
										if v85 != 0 {
											return int32(0)
										} else {
											v261 = base.B2i32(v84 != int32(0))
											if v59 != 0 {
												v265 = v261
												m.G0 = v13 - int32(-64)
												return v265
											} else {
												F_my_free(m, v58)
												mBase = m.M
												v264 = m.ExcPending
												if v264 != 0 {
													return int32(0)
												} else {
													v265 = v261
													m.G0 = v13 - int32(-64)
													return v265
												}
											}
										}
									} else {
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
										v94 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v90<<(uint(int32(4))%32))), 12, 1))) = uint8(v94)
										v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1380, 4)))
										if base.Ui32(v96) <= base.Ui32(v97+v98+v94) {
											if v97 != 0 {
												v106 = v98 + v58 + v97 - v97
												switch v97 - int32(1) {
												case 0:
													v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
													v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
													v241 = base.I64_extend_i32_u(v237 * v238)
													v244 = v241
												case 1:
													v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
													v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 1))))
													v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
													v244 = base.I64_extend_i32_u(v228 * (v229 | v230<<(uint(int32(8))%32)))
												case 2:
													v216 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
													v217 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))))
													v218 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 1))))
													v222 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
													v244 = v216 * (v217 | v218<<(uint(int64(8))%64) | v222<<(uint(int64(16))%64))
												case 3:
													v200 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
													v201 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 3, 1))))
													v202 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))))
													v206 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 1))))
													v210 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
													v244 = v200 * (v201 | v202<<(uint(int64(8))%64) | v206<<(uint(int64(16))%64) | v210<<(uint(int64(24))%64))
												case 4:
													v179 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
													v180 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
													v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(1))), 0, 4)))
													v191 = int32(8)
													v244 = v179 * (v180<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v185^base.I32_rotr(v185, int32(16)))&int32(-16711936))>>(uint(v191)%32))^base.I32_rotr(v185, v191)))
												case 5:
													v143 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
													v144 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))))
													v154 = int64(8)
													v165 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(4))), 0, 2))))
													v244 = v143 * (v144<<(uint(int64(40))%64)&int64(280375465082880) | v144<<(uint(int64(24))%64)&int64(1095216660480) | (v144<<(uint(v154)%64)&int64(4278190080) | int64(base.Ui64(v144)>>(uint(v154)%64))&int64(16711680) | (v165<<(uint(v154)%64)&int64(65280) | int64(base.Ui64(v165<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
												case 6:
													v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
													v112 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))))
													v121 = int64(16)
													v129 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 2))))
													v135 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 6, 1))))
													v244 = v111 * (v112<<(uint(int64(48))%64)&int64(71776119061217280) | (v112<<(uint(int64(32))%64)&int64(280375465082880) | v112<<(uint(v121)%64)&int64(1095216660480)) | (v112&int64(4278190080) | v129<<(uint(v121)%64)&int64(16711680) | (v135 | v129&int64(65280))))
												default:
													v241 = int64(-1)
													v244 = v241
												}
												v246 = v244
											} else {
												v246 = int64(-1)
											}
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v246
											v249 = F__ma_dispose(m, l0, v15, int32(0))
											mBase = m.M
											v250 = m.ExcPending
											if v250 != 0 {
												return int32(0)
											} else {
												v261 = base.B2i32(v249 != int32(0))
												if v59 != 0 {
													v265 = v261
													m.G0 = v13 - int32(-64)
													return v265
												} else {
													F_my_free(m, v58)
													mBase = m.M
													v264 = m.ExcPending
													if v264 != 0 {
														return int32(0)
													} else {
														v265 = v261
														m.G0 = v13 - int32(-64)
														return v265
													}
												}
											}
										} else {
											v257 = F__ma_write_keypage(m, v11+int32(-56), int32(2), int32(3))
											mBase = m.M
											v258 = m.ExcPending
											if v258 != 0 {
												return int32(0)
											} else {
												v261 = base.B2i32(v257 != int32(0))
												if v59 != 0 {
													v265 = v261
													m.G0 = v13 - int32(-64)
													return v265
												} else {
													F_my_free(m, v58)
													mBase = m.M
													v264 = m.ExcPending
													if v264 != 0 {
														return int32(0)
													} else {
														v265 = v261
														m.G0 = v13 - int32(-64)
														return v265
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
func F__ma_copy_nontrans_state_information(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int64
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 24, 8))) = v4
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 72, 4))) = v8
	return
}
func F__ma_def_scan_remember_pos(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v3
	return int32(0)
}
func F__ma_def_scan_restore_pos(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = l1
	return int32(0)
}
func F__ma_init_block_record(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v21 int32
	_ = v21
	var v36 int32
	_ = v36
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v115 int32
	_ = v115
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	v12 = m.G0
	v14 = v12 - int32(96)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1376, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 860, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 872, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 900, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 904, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(88))), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(80))), 0, 4))) = l0 + int32(640)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(72))), 0, 4))) = l0 + int32(544)
	v36 = int32(-64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14-v36)), 0, 4))) = l0 + int32(288)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(56))), 0, 4))) = l0 + int32(292)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(48))), 0, 4))) = l0 + int32(284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(44))), 0, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(40))), 0, 4))) = l0 + int32(280)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(32))), 0, 4))) = l0 + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(24))), 0, 4))) = l0 + int32(160)
	v69 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v69)), 0, 4))) = l0 + int32(164)
	v76 = int32(2)
	v77 = v20 << (uint(v76) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(60))), 0, 4))) = v77
	v82 = v19 + v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(52))), 0, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(20))), 0, 4))) = v77
	v89 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(76))), 0, 4))) = v18<<(uint(v89)%32) - v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(36))), 0, 4))) = v20<<(uint(v89)%32) + v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(84))), 0, 4))) = v19 + v18<<(uint(v76)%32) + int32(5)
	v115 = (v18-v20)<<(uint(v76)%32) + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(68))), 0, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(28))), 0, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = l0 + int32(156)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l0 + int32(152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v82
	v128 = int32(1)
	v130 = v17 | v69
	v131 = F_my_multi_malloc(m, v130, v14)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		return int32(0)
	} else {
		if v131 == int32(0) {
			v200 = v128
			m.G0 = v14 + int32(96)
			return v200
		} else {
			v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
			v138 = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v137 + v138
			v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v141 + v138
			v145 = int32(0)
			v147 = l0 + int32(484)
			v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1464, 4)))
			v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2128, 4)))
			v156 = base.I32_div_u_s(int32(1048576), v151-v152-int32(12))
			v160 = int32(base.Ui32(v156)>>(uint(int32(7))%32)) + int32(5)
			v162 = F_init_dynamic_array2(m, v145, v147, int32(24), v145, v160, int32(64), v130)
			mBase = m.M
			v163 = m.ExcPending
			if v163 != 0 {
				return int32(0)
			} else {
				if v162 != 0 {
					v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
					F_my_free(m, v187)
					mBase = m.M
					v189 = m.ExcPending
					if v189 != 0 {
						return int32(0)
					} else {
						F_delete_dynamic(m, v147)
						mBase = m.M
						v191 = m.ExcPending
						if v191 != 0 {
							return int32(0)
						} else {
							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
							F_my_free(m, v192)
							mBase = m.M
							v194 = m.ExcPending
							if v194 != 0 {
								return int32(0)
							} else {
								v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4)))
								F_my_free(m, v195)
								mBase = m.M
								v197 = m.ExcPending
								if v197 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = int32(-1)
									v200 = v128
									m.G0 = v14 + int32(96)
									return v200
								}
							}
						}
					}
				} else {
					v165 = v160 * int32(7)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v165
					v167 = F_my_malloc(m, v165, v130)
					mBase = m.M
					v168 = m.ExcPending
					if v168 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v167
						if v167 == int32(0) {
							v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
							F_my_free(m, v187)
							mBase = m.M
							v189 = m.ExcPending
							if v189 != 0 {
								return int32(0)
							} else {
								F_delete_dynamic(m, v147)
								mBase = m.M
								v191 = m.ExcPending
								if v191 != 0 {
									return int32(0)
								} else {
									v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
									F_my_free(m, v192)
									mBase = m.M
									v194 = m.ExcPending
									if v194 != 0 {
										return int32(0)
									} else {
										v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4)))
										F_my_free(m, v195)
										mBase = m.M
										v197 = m.ExcPending
										if v197 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = int32(-1)
											v200 = v128
											m.G0 = v14 + int32(96)
											return v200
										}
									}
								}
							}
						} else {
							v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1472, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4))) = v172
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 940, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4))) = v174
							v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
							v177 = int32(12)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v176 + v177
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = v180 + v177
							v200 = int32(0)
							m.G0 = v14 + int32(96)
							return v200
						}
					}
				}
			}
		}
	}
}
func F__ma_mmap_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1539, 1))))
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v173
L2:
	;
	v10 = v7 + int32(2080)
	v13 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v13 != int32(10) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v82 = v7
	goto L4
L4:
	;
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 1808, 8)))
	if base.Ui64(l3+base.I64_extend_i32_u(l2)) <= base.Ui64(v83) {
		goto L30
	} else {
		goto L31
	}
L5:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v82 = v81
	goto L4
L6:
	;
	goto L5
L7:
	;
	v18 = int32(-100)
	goto L8
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v20 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v33 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v33 != int32(10) {
		goto L6
	} else {
		goto L16
	}
L10:
	;
	goto L9
L11:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v23 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v24 = base.AtomicFence(m)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v25 == int32(0) {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v28 != 0 {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v29 = base.AtomicFence(m)
	v31 = v18 + int32(2)
	if v31 != 0 {
		v18 = v31
		goto L8
	} else {
		goto L15
	}
L15:
	;
	goto L10
L16:
	;
	goto L17
L17:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v40 = int32(2147483647)
	if v39&v40 != v40 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L6
L19:
	;
	v75 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v75 == int32(10) {
		goto L17
	} else {
		goto L29
	}
L20:
	;
	goto L21
L21:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v51 = base.AtomicRmwCmpxchg32(m, v10, int32(4), v47, v47+int32(1))
	if v47 != v51 {
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v53 = int32(-1)
	v55 = base.AtomicRmwCmpxchg32(m, v10, int32(0), v39, v53)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v58 = F___timedwait(m, v10, v53)
	mBase = m.M
	goto L24
L23:
	;
	goto L22
L24:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v66 = base.AtomicRmwCmpxchg32(m, v10, int32(4), v62, v62-int32(1))
	if v62 != v66 {
		goto L24
	} else {
		goto L26
	}
L25:
	;
	if v58 == int32(0) {
		goto L19
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	if v58 != int32(27) {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	goto L19
L29:
	;
	goto L18
L30:
	;
	if l2 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 1539, 1))))
	if v132 != 0 {
		goto L50
	} else {
		goto L51
	}
L33:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 1188, 4)))
	base.MemoryCopy(m, l1, v87+base.I32_wrap_i64(l3), l2)
	goto L35
L34:
	;
	goto L35
L35:
	;
	v91 = int32(0)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 1539, 1))))
	if v93 == v91 {
		v173 = v91
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v97 = v92 + int32(2080)
	goto L38
L37:
	;
	return int32(0)
L38:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v109 = int32(1)
	v113 = v108 & int32(2147483647)
	if v113 != v109 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v120 != 0 {
		goto L47
	} else {
		goto L48
	}
L40:
	;
	v116 = v108 - v109
	goto L42
L41:
	;
	v116 = int32(0)
	goto L42
L42:
	;
	if v113 != int32(2147483647) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v120 = v116
	goto L45
L44:
	;
	v120 = int32(0)
	goto L45
L45:
	;
	v122 = base.AtomicRmwCmpxchg32(m, v97, int32(0), v108, v120)
	if v122 != v108 {
		goto L38
	} else {
		goto L46
	}
L46:
	;
	goto L39
L47:
	;
	goto L37
L48:
	;
	v124 = int32(0)
	if base.B2i32(v107 == v124)&base.B2i32(v124 <= v108) != 0 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	F___wasilibc_futex_wake_wasix(m, v97, v113)
	mBase = m.M
	goto L47
L50:
	;
	v134 = v82 + int32(2080)
	goto L54
L51:
	;
	goto L52
L52:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v168 = F_my_pread(m, v167, l1, l2, l3, l4)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L66
	} else {
		goto L67
	}
L53:
	;
	goto L52
L54:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v146 = int32(1)
	v150 = v145 & int32(2147483647)
	if v150 != v146 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v157 != 0 {
		goto L63
	} else {
		goto L64
	}
L56:
	;
	v153 = v145 - v146
	goto L58
L57:
	;
	v153 = int32(0)
	goto L58
L58:
	;
	if v150 != int32(2147483647) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v157 = v153
	goto L61
L60:
	;
	v157 = int32(0)
	goto L61
L61:
	;
	v159 = base.AtomicRmwCmpxchg32(m, v134, int32(0), v145, v157)
	if v159 != v145 {
		goto L54
	} else {
		goto L62
	}
L62:
	;
	goto L55
L63:
	;
	goto L53
L64:
	;
	v161 = int32(0)
	if base.B2i32(v144 == v161)&base.B2i32(v161 <= v145) != 0 {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	F___wasilibc_futex_wake_wasix(m, v134, v150)
	mBase = m.M
	goto L63
L66:
	;
	return int32(0)
L67:
	;
	v173 = v168
	goto L1
}
func F__ma_once_init_block_record(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	var v24 int64
	_ = v24
	var v27 int64
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v99, v99__h uint64
	_, _ = v99, v99__h
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int64
	_ = v172
	var v175 int32
	_ = v175
	var v180 int64
	_ = v180
	var v184 int64
	_ = v184
	var v188 int64
	_ = v188
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int64
	_ = v208
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v228 int64
	_ = v228
	var v232 int64
	_ = v232
	var v236 int64
	_ = v236
	var v240 int64
	_ = v240
	var v244 int64
	_ = v244
	var v248 int64
	_ = v248
	var v251 int64
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v261 int64
	_ = v261
	var v264 int32
	_ = v264
	var v270 int64
	_ = v270
	var v271 int64
	_ = v271
	var v272 int64
	_ = v272
	var v273 int64
	_ = v273
	var v279 int32
	_ = v279
	var v288 int32
	_ = v288
	var v289 int64
	_ = v289
	var v290 int64
	_ = v290
	var v291 int64
	_ = v291
	var v295 int32
	_ = v295
	var v306 int32
	_ = v306
	var v307 int64
	_ = v307
	var v309 int64
	_ = v309
	var v310 int64
	_ = v310
	var v312 int64
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v320 int64
	_ = v320
	var v324 int64
	_ = v324
	var v329 int64
	_ = v329
	var v332 int64
	_ = v332
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v15 = int64(1)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
	v24 = int64(base.Ui64(v15<<(uint(base.I64_extend_i32_u(v16<<(uint(int32(3))%32)-int32(8)))%64)) >> (uint(v15) % 64))
	if v24 == int64(0) {
		v27 = int64(-1)
	} else {
		v27 = v24
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v27
	v30 = v12 + int32(8)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1376, 4)))
	v34 = v32 | int32(16)
	v35 = F_my_malloc(m, v31, v34)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1828, 4))) = v35
		if v35 == int32(0) {
			v306 = int32(1)
			v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
			v309 = v307 + int64(1)
			v310 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4))))
			v312 = int64(0)
			v313 = m.G0
			v314 = int32(16)
			v315 = v313 - v314
			m.G0 = v315
			F___multi3(m, v315, v309, v312, v310, v312)
			mBase = m.M
			v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 8, 8)))
			m.G0 = v315 + v314
			v324 = int64(-1)
			if v320 != v312 {
				v329 = v324
			} else {
				v329 = v309 * v310
			}
			if v309 == int64(0) {
				v332 = v324
			} else {
				v332 = v329
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 8))) = v332
			m.G0 = v12 + int32(16)
			return v306
		} else {
			v43 = int32(1)
			v44 = int32(0)
			v51 = F_init_dynamic_array2(m, v44, l0+int32(2052), int32(16), v44, v43, v43, v34)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return int32(0)
			} else {
				if v51 != 0 {
					v295 = v43
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4))) = l1
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2044, 4))) = v54
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1916, 4))) = v56
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1824, 4))) = l0
					v60 = l0 + int32(1880)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 32, 4))) = int32(0)
					v63 = int32(1188)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 28, 4))) = v63
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4))) = int32(1189)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4))) = v63
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4))) = int32(1190)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))) = v63
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1908, 4))) = int32(1212)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 4))) = int32(1213)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1912, 4))) = l0
					v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1529, 1))))
					if v80 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1900, 4))) = int32(1214)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1896, 4))) = int32(1215)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1896, 4))) = int32(1216)
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1356, 4)))
						if v89&int32(2048) != 0 {
							v92 = int32(1217)
						} else {
							v92 = int32(1218)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1900, 4))) = v92
						v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1543, 1))))
						if v94 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1908, 4))) = int32(1219)
						}
					}
					v99, v99__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l0, int32(1864), v99, v99__h)
					v102 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2028, 4))) = v102
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2016, 4))) = v102
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
					v110 = v106 - v107 - int32(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2000, 4))) = v110
					v112 = int32(4)
					v114 = int32(6)
					v115 = base.I32_div_u_s(v106-v112, v114)
					v117 = v115 * v114
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2036, 4))) = v117
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2032, 4))) = v117
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2048, 4))) = v115<<(uint(v112)%32) | int32(1)
					v127 = int32(100)
					v128 = base.I32_div_u_s(v110*int32(80), v127)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2024, 4))) = v110 - v128
					v134 = base.I32_div_u_s(v110*int32(40), v127)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2020, 4))) = v110 - v134
					v140 = base.I32_div_u_s(v110*int32(90), v127)
					v141 = v110 - v140
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2012, 4))) = v141
					v146 = base.I32_div_u_s(v110*int32(60), v127)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2008, 4))) = v110 - v146
					v152 = base.I32_div_u_s(v110*int32(30), v127)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2004, 4))) = v110 - v152
					v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
					if base.Ui32(v155) <= base.Ui32(v141) {
						v157 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1850, 1))) = uint8(v157)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1944, 4))) = int32(0)
					v167 = m.G0
					v169 = v167 - int32(32)
					v171 = v169 + int32(16)
					v172 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 8))) = v172
					v175 = v169 + int32(24)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 8))) = v172
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 8))) = v172
					v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1920))), 0, 8))) = v180
					v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1928))), 0, 8))) = v184
					v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1936))), 0, 8))) = v188
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1996, 4))) = int32(0)
					v203 = m.G0
					v205 = v203 - int32(48)
					v207 = v205 + int32(8)
					v208 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 8))) = v208
					v211 = v205 + int32(16)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 8))) = v208
					v215 = v205 + int32(24)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 8))) = v208
					v219 = v205 + int32(32)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 8))) = v208
					v223 = v205 + int32(40)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 8))) = v208
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 8))) = v208
					v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1948))), 0, 8))) = v228
					v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1956))), 0, 8))) = v232
					v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1964))), 0, 8))) = v236
					v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1972))), 0, 8))) = v240
					v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1980))), 0, 8))) = v244
					v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1988))), 0, 8))) = v248
					v251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8)))
					v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1828, 4)))
					if v252 != 0 {
						v253 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1848, 1))) = uint8(v253)
						v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2036, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2032, 4))) = v255
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1860, 4))) = v255
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1852, 4))) = v255
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1856, 4))) = v255
						v261 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2048, 4))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1832, 8))) = int64(0) - v261
						v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
						if v264 != 0 {
							base.MemoryFill(m, v252, int32(255), v264)
						} else {
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8))) = int64(0)
					} else {
					}
					v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
					v271 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2048, 4))))
					v272 = base.I64_rem_u_s(v270, v271)
					v273 = v270 - v272
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1840, 8))) = v273
					v279 = base.I32_div_u_s(base.I32_wrap_i64(v272)*int32(3), int32(48))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2040, 4))) = v279 * int32(6)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8))) = v273 + base.I64_extend_i32_u(v279<<(uint(int32(4))%32))
					v288 = int32(0)
					v289 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
					v290 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4))))
					v291 = base.I64_div_u_s(v289, v290)
					if base.Ui64(v291) < base.Ui64(v251) {
						v295 = v288
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8))) = v251
						v295 = v288
					}
				}
				v306 = v295
				v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
				v309 = v307 + int64(1)
				v310 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4))))
				v312 = int64(0)
				v313 = m.G0
				v314 = int32(16)
				v315 = v313 - v314
				m.G0 = v315
				F___multi3(m, v315, v309, v312, v310, v312)
				mBase = m.M
				v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 8, 8)))
				m.G0 = v315 + v314
				v324 = int64(-1)
				if v320 != v312 {
					v329 = v324
				} else {
					v329 = v309 * v310
				}
				if v309 == int64(0) {
					v332 = v324
				} else {
					v332 = v329
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 8))) = v332
				m.G0 = v12 + int32(16)
				return v306
			}
		}
	}
}
func F__ma_once_init_pack_row(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v387 int32
	_ = v387
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v500 int32
	_ = v500
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v548 int32
	_ = v548
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v567 int32
	_ = v567
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v608 int32
	_ = v608
	var v614 int32
	_ = v614
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v630 int32
	_ = v630
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v642 int32
	_ = v642
	var v646 int32
	_ = v646
	var v652 int32
	_ = v652
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v668 int32
	_ = v668
	var v675 int32
	_ = v675
	var v679 int32
	_ = v679
	var v685 int32
	_ = v685
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v701 int32
	_ = v701
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v713 int32
	_ = v713
	var v717 int32
	_ = v717
	var v723 int32
	_ = v723
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v792 int32
	_ = v792
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v826 int32
	_ = v826
	var v830 int32
	_ = v830
	var v836 int32
	_ = v836
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v878 int32
	_ = v878
	var v883 int32
	_ = v883
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v898 int32
	_ = v898
	var v901 int32
	_ = v901
	var v907 int32
	_ = v907
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v922 int32
	_ = v922
	var v925 int32
	_ = v925
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v943 int32
	_ = v943
	var v947 int32
	_ = v947
	var v953 int32
	_ = v953
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v968 int32
	_ = v968
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1006 int32
	_ = v1006
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1017 int32
	_ = v1017
	var v1021 int32
	_ = v1021
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1051 int32
	_ = v1051
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1059 int32
	_ = v1059
	var v1063 int32
	_ = v1063
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1080 int32
	_ = v1080
	var v1084 int32
	_ = v1084
	var v1090 int32
	_ = v1090
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1099 int32
	_ = v1099
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1113 int32
	_ = v1113
	var v1116 int32
	_ = v1116
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1135 int32
	_ = v1135
	var v1139 int32
	_ = v1139
	var v1145 int32
	_ = v1145
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1154 int32
	_ = v1154
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1166 int32
	_ = v1166
	var v1168 int32
	_ = v1168
	var v1171 int32
	_ = v1171
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1178 int32
	_ = v1178
	var v1181 int32
	_ = v1181
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1188 int32
	_ = v1188
	var v1192 int32
	_ = v1192
	var v1220 int32
	_ = v1220
	var v1224 int32
	_ = v1224
	var v1231 int32
	_ = v1231
	var v1233 int32
	_ = v1233
	var v1238 int32
	_ = v1238
	var v1239 int32
	_ = v1239
	var v1242 int32
	_ = v1242
	var v1251 int32
	_ = v1251
	var v1253 int32
	_ = v1253
	var v1255 int32
	_ = v1255
	var v1257 int32
	_ = v1257
	var v1260 int32
	_ = v1260
	var v1266 int32
	_ = v1266
	var v1273 int32
	_ = v1273
	var v1275 int32
	_ = v1275
	var v1283 int32
	_ = v1283
	var v1289 int32
	_ = v1289
	var v1295 int32
	_ = v1295
	var v1296 int32
	_ = v1296
	var v1298 int32
	_ = v1298
	var v1299 int32
	_ = v1299
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1307 int32
	_ = v1307
	var v1313 int32
	_ = v1313
	var v1320 int32
	_ = v1320
	var v1334 int32
	_ = v1334
	var v1335 int32
	_ = v1335
	var v1338 int32
	_ = v1338
	var v1339 int32
	_ = v1339
	var v1340 int32
	_ = v1340
	var v1344 int32
	_ = v1344
	var v1346 int32
	_ = v1346
	var v1353 int32
	_ = v1353
	var v1358 int32
	_ = v1358
	var v1382 int32
	_ = v1382
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1389 int32
	_ = v1389
	var v1392 int32
	_ = v1392
	var v1393 int32
	_ = v1393
	var v1396 int32
	_ = v1396
	var v1399 int32
	_ = v1399
	var v1400 int32
	_ = v1400
	var v1403 int32
	_ = v1403
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1411 int32
	_ = v1411
	var v1421 int32
	_ = v1421
	var v1448 int32
	_ = v1448
	var v1449 int32
	_ = v1449
	var v1477 int32
	_ = v1477
	var v1478 int32
	_ = v1478
	var v1479 int32
	_ = v1479
	var v1485 int32
	_ = v1485
	var v1516 int32
	_ = v1516
	var v1517 int32
	_ = v1517
	var v1522 int32
	_ = v1522
	var v1524 int32
	_ = v1524
	var v1550 int32
	_ = v1550
	var v1551 int32
	_ = v1551
	var v1553 int32
	_ = v1553
	var v1554 int32
	_ = v1554
	var v1555 int32
	_ = v1555
	var v1558 int32
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1560 int32
	_ = v1560
	var v1563 int32
	_ = v1563
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1569 int32
	_ = v1569
	var v1571 int32
	_ = v1571
	var v1573 int32
	_ = v1573
	var v1576 int32
	_ = v1576
	var v1577 int32
	_ = v1577
	var v1585 int32
	_ = v1585
	var v1586 int32
	_ = v1586
	var v1618 int32
	_ = v1618
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1624 int32
	_ = v1624
	var v1625 int32
	_ = v1625
	var v1627 int32
	_ = v1627
	var v1628 int32
	_ = v1628
	var v1694 int32
	_ = v1694
	var v1725 int32
	_ = v1725
	var v1727 int32
	_ = v1727
	var v1758 int32
	_ = v1758
	var v1760 int32
	_ = v1760
	var v1779 int32
	_ = v1779
	v3 = int32(0)
	v31 = m.G0
	v33 = v31 - int32(48)
	m.G0 = v33
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1356, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1356, 4))) = v35 | int32(65536)
	v39 = int32(4)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545244, 0, 4)))
	if base.Ui32(v39) <= base.Ui32(v41) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v51 = m.G1
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(368))), 0, 4)))
	goto L6
L2:
	;
	if base.Ui32(v41) < base.Ui32(int32(10)) {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	v47 = v39
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545244, 0, 4))) = v47
	goto L1
L5:
	;
	v47 = int32(9)
	goto L4
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(0)
	v59 = F_my_read(m, l1, v33, int32(32), int32(4))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	m.G0 = v33 + int32(48)
	return v1779
L8:
	;
	return int32(0)
L9:
	;
	if v59 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v63 = int32(1)
	v64 = m.G1
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(368))), 0, 4)))
	goto L13
L11:
	;
	goto L12
L12:
	;
	v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 2))))
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 18545240, 0, 2))))
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2, 1))))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18545242, 0, 1))))
	if v75^v77|(v79^v81) != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v68 != 0 {
		v1779 = v63
		goto L7
	} else {
		goto L14
	}
L14:
	;
	v69 = m.G1
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(368))), 0, 4)))
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(137)
	v1779 = v63
	goto L7
L16:
	;
	F__ma_set_fatal_error_with_share(m, l0, int32(127))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L8
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1144, 1))) = uint8(v88)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1136, 4))) = v90
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4))) = v92
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1364, 4))) = v94
	v97 = v94 + int32(7)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
	if base.Ui32(v98) < base.Ui32(v97) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v1779 = int32(1)
	goto L7
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4))) = v97
	goto L22
L21:
	;
	goto L22
L22:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 26, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1140, 4))) = v101
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 27, 1))))
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 2))))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4)))
	v107 = v35 & int32(32769)
	if v107 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1372, 4))) = v103
	goto L25
L24:
	;
	goto L25
L25:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v114 = v104 * int32(12)
	v117 = F_my_malloc(m, v114+v105, int32(16))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L8
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4))) = v117
	v120 = int32(1)
	if v117 == int32(0) {
		v1779 = v120
		goto L7
	} else {
		goto L27
	}
L27:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545244, 0, 4)))
	v126 = int32(1)
	v130 = (v104<<(uint(v124)%32) + v112<<(uint(v126)%32)) << (uint(v126) % 32)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1136, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 952, 4)))
	v138 = F_my_malloc(m, v130+(v131+v132)+int32(992), int32(48))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L8
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4))) = v138
	if v138 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v141 = v138 + v130
	v143 = v141 + int32(1024)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1136, 4)))
	v148 = F_my_read(m, l1, v143, v144-int32(32), int32(4))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L8
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v1758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	F_my_free(m, v1758)
	mBase = m.M
	v1760 = m.ExcPending
	if v1760 != 0 {
		goto L8
	} else {
		goto L282
	}
L32:
	;
	if v148 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1136, 4)))
	v155 = v143 + v152 - int32(32)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 860, 4)))
	if v156 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L35
L35:
	;
	v1725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4)))
	F_my_free(m, v1725)
	mBase = m.M
	v1727 = m.ExcPending
	if v1727 != 0 {
		goto L8
	} else {
		goto L281
	}
L36:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4)))
	if v104 != 0 {
		goto L118
	} else {
		goto L119
	}
L37:
	;
	v159 = int32(0)
	v492 = v159
	v494 = v143
	v500 = v3
	v521 = v159
	goto L36
L38:
	;
	goto L39
L39:
	;
	v162 = int32(1)
	if v104 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v169 = int32(33) - base.I32_clz(int32(base.Ui32(v104-v162)>>(uint(v162)%32)))
	goto L42
L41:
	;
	v169 = v162
	goto L42
L42:
	;
	v174 = int32(0)
	v178 = v174
	v179 = v174
	v180 = v143
	v182 = v174
	v186 = v3
	v192 = v3
	goto L43
L43:
	;
	if base.Ui32(v179) <= base.Ui32(int32(4)) {
		goto L49
	} else {
		goto L50
	}
L44:
	;
	v492 = v404
	v494 = v406
	v500 = v409
	v521 = v405 & int32(-8)
	goto L36
L45:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360+v182+int32(28))), 0, 4))) = v359
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4)))
	if base.Ui32(v169) <= base.Ui32(v352) {
		goto L69
	} else {
		goto L70
	}
L46:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302<<(uint(int32(2))%32))), 16003888, 4)))
	if base.Ui32(v155) <= base.Ui32(v292) {
		goto L65
	} else {
		goto L66
	}
L47:
	;
	v316 = v313 - int32(5)
	v352 = v316
	v353 = v309
	v355 = v311
	v358 = v314
	v359 = int32(base.Ui32(v311)>>(uint(v316)%32)) & int32(31)
	goto L45
L48:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4)))
	v302 = v293 - int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+v182+int32(32))), 0, 4))) = int32(base.Ui32(v295)>>(uint(v302)%32)) & int32(63)
	if base.Ui32(v302) < base.Ui32(int32(5)) {
		goto L46
	} else {
		goto L63
	}
L49:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179<<(uint(int32(2))%32))), 16003888, 4)))
	if base.Ui32(v155) <= base.Ui32(v180) {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	goto L51
L51:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4)))
	v249 = int32(5)
	v250 = v179 - v249
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v182+int32(24))), 0, 4))) = int32(base.Ui32(v178)>>(uint(v250)%32)) & int32(31)
	if base.Ui32(v249) < base.Ui32(v250) {
		goto L56
	} else {
		goto L57
	}
L52:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4)))
	v241 = v179 + int32(27)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+v182+int32(24))), 0, 4))) = v178&v211<<(uint(int32(5)-v179)%32) + int32(base.Ui32(v230)>>(uint(v241)%32))
	v292 = v228
	v293 = v241
	v295 = v230
	v296 = v231
	goto L48
L53:
	;
	v228 = v180
	v230 = int32(0)
	v231 = int32(1)
	goto L52
L54:
	;
	goto L55
L55:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v221 = int32(8)
	v228 = v180 + int32(4)
	v230 = int32(base.Ui32((v215^base.I32_rotr(v215, int32(16)))&int32(-16711936))>>(uint(v221)%32)) ^ base.I32_rotr(v215, v221)
	v231 = v186
	goto L52
L56:
	;
	v292 = v180
	v293 = v250
	v295 = v178
	v296 = v186
	goto L48
L57:
	;
	goto L58
L58:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250<<(uint(int32(2))%32))), 16003888, 4)))
	if base.Ui32(v155) <= base.Ui32(v180) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4)))
	v288 = v179 + int32(21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+v182+int32(32))), 0, 4))) = v178&v259<<(uint(int32(11)-v179)%32) + int32(base.Ui32(v277)>>(uint(v288)%32))
	v309 = v276
	v311 = v277
	v313 = v288
	v314 = v278
	goto L47
L60:
	;
	v276 = v180
	v277 = int32(0)
	v278 = int32(1)
	goto L59
L61:
	;
	goto L62
L62:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v269 = int32(8)
	v276 = v180 + int32(4)
	v277 = int32(base.Ui32((v263^base.I32_rotr(v263, int32(16)))&int32(-16711936))>>(uint(v269)%32)) ^ base.I32_rotr(v263, v269)
	v278 = v186
	goto L59
L63:
	;
	v309 = v292
	v311 = v295
	v313 = v302
	v314 = v296
	goto L47
L64:
	;
	v348 = v293 + int32(21)
	v352 = v348
	v353 = v340
	v355 = v341
	v358 = v342
	v359 = v322&v295<<(uint(int32(11)-v293)%32) + int32(base.Ui32(v341)>>(uint(v348)%32))
	goto L45
L65:
	;
	v340 = v292
	v341 = int32(0)
	v342 = int32(1)
	goto L64
L66:
	;
	goto L67
L67:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v332 = int32(8)
	v340 = v292 + int32(4)
	v341 = int32(base.Ui32((v326^base.I32_rotr(v326, int32(16)))&int32(-16711936))>>(uint(v332)%32)) ^ base.I32_rotr(v326, v332)
	v342 = v296
	goto L64
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366+v182+int32(36))), 0, 4))) = v365 + v410*int32(12)
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4)))
	v417 = v416 + v182
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+int32(24))), 0, 4)))
	switch v420 {
	case 0:
		goto L84
	case 1:
		goto L83
	case 2:
		goto L82
	case 3:
		goto L85
	case 4:
		goto L79
	case 5:
		v478 = int32(1191)
		goto L76
	case 6:
		goto L81
	case 7, 9:
		goto L80
	case 8:
		goto L78
	default:
		goto L77
	}
L69:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169<<(uint(int32(2))%32)+int32(16003888))), 0, 4)))
	v372 = v352 - v169
	v404 = v355
	v405 = v372
	v406 = v353
	v409 = v358
	v410 = v371 & int32(base.Ui32(v355)>>(uint(v372)%32))
	goto L68
L70:
	;
	goto L71
L71:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352<<(uint(int32(2))%32))), 16003888, 4)))
	if base.Ui32(v155) <= base.Ui32(v353) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v398 = v169 - v352
	v399 = int32(32) - v398
	v404 = v394
	v405 = v399
	v406 = v395
	v409 = v396
	v410 = int32(base.Ui32(v394)>>(uint(v399)%32)) | v355&v377<<(uint(v398)%32)
	goto L68
L73:
	;
	v394 = int32(0)
	v395 = v353
	v396 = int32(1)
	goto L72
L74:
	;
	goto L75
L75:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4)))
	v387 = int32(8)
	v394 = int32(base.Ui32((v381^base.I32_rotr(v381, int32(16)))&int32(-16711936))>>(uint(v387)%32)) ^ base.I32_rotr(v381, v387)
	v395 = v353 + int32(4)
	v396 = v358
	goto L72
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+int32(20))), 0, 4))) = v478
	v486 = v192 + int32(1)
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 860, 4)))
	if base.Ui32(v486) < base.Ui32(v487) {
		v178 = v404
		v179 = v405
		v180 = v406
		v182 = v182 + int32(40)
		v186 = v409
		v192 = v486
		goto L43
	} else {
		goto L116
	}
L77:
	;
	v478 = int32(0)
	goto L76
L78:
	;
	v473 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+int32(8))), 0, 2))))
	if base.Ui32(v473) < base.Ui32(int32(257)) {
		goto L113
	} else {
		goto L114
	}
L79:
	;
	v478 = int32(1207)
	goto L76
L80:
	;
	v478 = int32(1206)
	goto L76
L81:
	;
	v478 = int32(1205)
	goto L76
L82:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+int32(32))), 0, 4)))
	v457 = v455 & int32(1)
	if v455&int32(2) != 0 {
		goto L104
	} else {
		goto L105
	}
L83:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+int32(32))), 0, 4)))
	v444 = v442 & int32(1)
	if v442&int32(2) != 0 {
		goto L95
	} else {
		goto L96
	}
L84:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+int32(32))), 0, 4)))
	if v431&int32(2) != 0 {
		goto L89
	} else {
		goto L90
	}
L85:
	;
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+int32(32))), 0, 1))))
	if v425&int32(4) != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v428 = int32(1192)
	goto L88
L87:
	;
	v428 = int32(1193)
	goto L88
L88:
	;
	v478 = v428
	goto L76
L89:
	;
	v478 = int32(1194)
	goto L76
L90:
	;
	goto L91
L91:
	;
	if v431&int32(4) != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v439 = int32(1195)
	goto L94
L93:
	;
	v439 = int32(1196)
	goto L94
L94:
	;
	v478 = v439
	goto L76
L95:
	;
	if v444 != 0 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	goto L97
L97:
	;
	if v444 != 0 {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	v449 = int32(1197)
	goto L100
L99:
	;
	v449 = int32(1198)
	goto L100
L100:
	;
	v478 = v449
	goto L76
L101:
	;
	v452 = int32(1199)
	goto L103
L102:
	;
	v452 = int32(1200)
	goto L103
L103:
	;
	v478 = v452
	goto L76
L104:
	;
	if v457 != 0 {
		goto L107
	} else {
		goto L108
	}
L105:
	;
	goto L106
L106:
	;
	if v457 != 0 {
		goto L110
	} else {
		goto L111
	}
L107:
	;
	v462 = int32(1201)
	goto L109
L108:
	;
	v462 = int32(1202)
	goto L109
L109:
	;
	v478 = v462
	goto L76
L110:
	;
	v465 = int32(1203)
	goto L112
L111:
	;
	v465 = int32(1204)
	goto L112
L112:
	;
	v478 = v465
	goto L76
L113:
	;
	v476 = int32(1208)
	goto L115
L114:
	;
	v476 = int32(1209)
	goto L115
L115:
	;
	v478 = v476
	goto L76
L116:
	;
	goto L44
L117:
	;
	F__ma_set_fatal_error_with_share(m, l0, int32(127))
	mBase = m.M
	v1694 = m.ExcPending
	if v1694 != 0 {
		goto L8
	} else {
		goto L280
	}
L118:
	;
	v525 = v492
	v527 = v494
	v529 = v521
	v533 = v500
	v540 = v522
	v543 = v117 + v114
	v548 = v3
	goto L121
L119:
	;
	v1307 = v494
	v1313 = v500
	v1320 = v522
	v1334 = v522
	goto L120
L120:
	;
	v1335 = int32(0)
	v1338 = F_my_realloc(m, v1334, v1320-v1334, v1335)
	mBase = m.M
	v1339 = m.ExcPending
	if v1339 != 0 {
		goto L8
	} else {
		goto L253
	}
L121:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	v557 = v554 + v548*int32(12)
	if v529 != 0 {
		goto L144
	} else {
		goto L145
	}
L122:
	;
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4)))
	v1307 = v1295
	v1313 = v1192
	v1320 = v1299
	v1334 = v1303
	goto L120
L123:
	;
	v1002 = v990 + v991<<(uint(int32(2))%32) - int32(4)
	if base.Ui32(v990) < base.Ui32(v1002) {
		goto L191
	} else {
		goto L192
	}
L124:
	;
	if base.Ui32(int32(256)) < base.Ui32(v976) {
		goto L117
	} else {
		goto L190
	}
L125:
	;
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895<<(uint(int32(2))%32))), 16003888, 4)))
	if base.Ui32(v155) <= base.Ui32(v888) {
		goto L187
	} else {
		goto L188
	}
L126:
	;
	v937 = v929 - int32(5)
	v971 = v925
	v972 = v937
	v973 = v927
	v976 = v930
	v977 = v931
	v979 = v933
	v981 = v935
	v982 = int32(base.Ui32(v925)>>(uint(v937)%32)) & int32(31)
	goto L124
L127:
	;
	v922 = v868 + int32(18)
	v925 = v914
	v927 = v915
	v929 = v922
	v930 = v878
	v931 = v870&v883<<(uint(int32(14)-v868)%32) + int32(base.Ui32(v914)>>(uint(v922)%32))
	v933 = v916
	v935 = v873
	goto L126
L128:
	;
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 0, 4)))
	v907 = int32(8)
	v914 = int32(base.Ui32((v901^base.I32_rotr(v901, int32(16)))&int32(-16711936))>>(uint(v907)%32)) ^ base.I32_rotr(v901, v907)
	v915 = v869 + int32(4)
	v916 = v872
	goto L127
L129:
	;
	v894 = int32(5)
	v895 = v891 - v894
	v898 = int32(base.Ui32(v889)>>(uint(v895)%32)) & int32(31)
	if base.Ui32(v895) < base.Ui32(v894) {
		goto L125
	} else {
		goto L185
	}
L130:
	;
	v875 = v868 - int32(9)
	v878 = int32(base.Ui32(v870)>>(uint(v875)%32)) & int32(511)
	if base.Ui32(int32(4)) < base.Ui32(v875) {
		v888 = v869
		v889 = v870
		v890 = v878
		v891 = v875
		v892 = v872
		v893 = v873
		goto L129
	} else {
		goto L183
	}
L131:
	;
	v865 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 4, 4))) = v865
	v986 = v854
	v987 = v855
	v988 = v856
	v990 = v540
	v991 = v859
	v992 = v860
	v994 = v862
	v995 = v863
	v996 = v864
	v997 = v865
	goto L123
L132:
	;
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780<<(uint(int32(2))%32))), 16003888, 4)))
	if base.Ui32(v155) <= base.Ui32(v773) {
		goto L180
	} else {
		goto L181
	}
L133:
	;
	v820 = v811 - int32(5)
	v854 = v810
	v855 = v820
	v856 = v812
	v859 = v815
	v860 = v816
	v862 = v817
	v863 = v818
	v864 = int32(base.Ui32(v810)>>(uint(v820)%32)) & int32(31)
	goto L131
L134:
	;
	v807 = v762 + int32(27)
	v810 = v799
	v811 = v807
	v812 = v800
	v815 = v763
	v816 = v761&v768<<(uint(int32(5)-v762)%32) + int32(base.Ui32(v799)>>(uint(v807)%32))
	v817 = v801
	v818 = v765
	goto L133
L135:
	;
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 0, 4)))
	v792 = int32(8)
	v799 = int32(base.Ui32((v786^base.I32_rotr(v786, int32(16)))&int32(-16711936))>>(uint(v792)%32)) ^ base.I32_rotr(v786, v792)
	v800 = v760 + int32(4)
	v801 = v764
	goto L134
L136:
	;
	v779 = int32(5)
	v780 = v775 - v779
	v783 = int32(base.Ui32(v774)>>(uint(v780)%32)) & int32(31)
	if base.Ui32(v780) < base.Ui32(v779) {
		goto L132
	} else {
		goto L178
	}
L137:
	;
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762<<(uint(int32(2))%32))), 16003888, 4)))
	if base.Ui32(v760) < base.Ui32(v155) {
		goto L135
	} else {
		goto L177
	}
L138:
	;
	v752 = v746 - int32(16)
	v755 = int32(base.Ui32(v748)>>(uint(v752)%32)) & int32(65535)
	if base.Ui32(int32(4)) < base.Ui32(v752) {
		v773 = v747
		v774 = v748
		v775 = v752
		v776 = v749
		v777 = v750
		v778 = v755
		goto L136
	} else {
		goto L176
	}
L139:
	;
	v760 = v588
	v761 = v586
	v762 = int32(0)
	v763 = int32(base.Ui32(v586)>>(uint(int32(16))%32)) & int32(32767)
	v764 = v533
	v765 = v581
	goto L137
L140:
	;
	if base.Ui32(v559) <= base.Ui32(int32(14)) {
		goto L162
	} else {
		goto L163
	}
L141:
	;
	v634 = v529 - int32(9)
	v637 = int32(base.Ui32(v525)>>(uint(v634)%32)) & int32(255)
	if base.Ui32(int32(8)) < base.Ui32(v634) {
		goto L155
	} else {
		goto L156
	}
L142:
	;
	v630 = v529 + int32(23)
	v868 = v630
	v869 = v622
	v870 = v623
	v872 = v624
	v873 = v525&v567<<(uint(int32(9)-v529)%32) + int32(base.Ui32(v623)>>(uint(v630)%32))
	goto L130
L143:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4)))
	v614 = int32(8)
	v622 = v527 + int32(4)
	v623 = int32(base.Ui32((v608^base.I32_rotr(v608, int32(16)))&int32(-16711936))>>(uint(v614)%32)) ^ base.I32_rotr(v608, v614)
	v624 = v533
	goto L142
L144:
	;
	v558 = int32(1)
	v559 = v529 - v558
	if int32(base.Ui32(v525)>>(uint(v559)%32))&v558 != 0 {
		goto L140
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	if base.Ui32(v155) <= base.Ui32(v527) {
		goto L151
	} else {
		goto L152
	}
L147:
	;
	if base.Ui32(int32(7)) < base.Ui32(v559) {
		goto L141
	} else {
		goto L148
	}
L148:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559<<(uint(int32(2))%32))), 16003888, 4)))
	if base.Ui32(v527) < base.Ui32(v155) {
		goto L143
	} else {
		goto L149
	}
L149:
	;
	v622 = v527
	v623 = int32(0)
	v624 = int32(1)
	goto L142
L150:
	;
	v599 = int32(9)
	v925 = v596
	v927 = v592
	v929 = v599
	v930 = int32(base.Ui32(v596)>>(uint(int32(14))%32)) & int32(511)
	v931 = int32(base.Ui32(v596)>>(uint(v599)%32)) & int32(31)
	v933 = v594
	v935 = int32(base.Ui32(v596) >> (uint(int32(23)) % 32))
	goto L126
L151:
	;
	v592 = v527
	v594 = int32(1)
	v596 = int32(0)
	goto L150
L152:
	;
	goto L153
L153:
	;
	v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 1))))
	v576 = v574 << (uint(int32(24)) % 32)
	v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 3, 1))))
	v578 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 2, 1))))
	v581 = v577 | v578<<(uint(int32(8))%32)
	v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 1, 1))))
	v586 = v576 | (v581 | v582<<(uint(int32(16))%32))
	v588 = v527 + int32(4)
	if v576 < int32(0) {
		goto L139
	} else {
		goto L154
	}
L154:
	;
	v592 = v588
	v594 = v533
	v596 = v586
	goto L150
L155:
	;
	v868 = v634
	v869 = v527
	v870 = v525
	v872 = v533
	v873 = v637
	goto L130
L156:
	;
	goto L157
L157:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634<<(uint(int32(2))%32))), 16003888, 4)))
	if base.Ui32(v155) <= base.Ui32(v527) {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	v668 = v529 + int32(14)
	v888 = v659
	v889 = v660
	v890 = v525&v642<<(uint(int32(18)-v529)%32) + int32(base.Ui32(v660)>>(uint(v668)%32))
	v891 = v668
	v892 = v662
	v893 = v637
	goto L129
L159:
	;
	v659 = v527
	v660 = int32(0)
	v662 = int32(1)
	goto L158
L160:
	;
	goto L161
L161:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4)))
	v652 = int32(8)
	v659 = v527 + int32(4)
	v660 = int32(base.Ui32((v646^base.I32_rotr(v646, int32(16)))&int32(-16711936))>>(uint(v652)%32)) ^ base.I32_rotr(v646, v652)
	v662 = v533
	goto L158
L162:
	;
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559<<(uint(int32(2))%32))), 16003888, 4)))
	if base.Ui32(v155) <= base.Ui32(v527) {
		goto L166
	} else {
		goto L167
	}
L163:
	;
	goto L164
L164:
	;
	v705 = v529 - int32(16)
	v708 = int32(base.Ui32(v525)>>(uint(v705)%32)) & int32(32767)
	if base.Ui32(int32(15)) < base.Ui32(v705) {
		goto L169
	} else {
		goto L170
	}
L165:
	;
	v697 = int32(16)
	v701 = v529 | v697
	v746 = v701
	v747 = v693
	v748 = v694
	v749 = v525&v675<<(uint(v697-v529)%32) + int32(base.Ui32(v694)>>(uint(v701)%32))
	v750 = v695
	goto L138
L166:
	;
	v693 = v527
	v694 = int32(0)
	v695 = int32(1)
	goto L165
L167:
	;
	goto L168
L168:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4)))
	v685 = int32(8)
	v693 = v527 + int32(4)
	v694 = int32(base.Ui32((v679^base.I32_rotr(v679, int32(16)))&int32(-16711936))>>(uint(v685)%32)) ^ base.I32_rotr(v679, v685)
	v695 = v533
	goto L165
L169:
	;
	v746 = v705
	v747 = v527
	v748 = v525
	v749 = v708
	v750 = v533
	goto L138
L170:
	;
	goto L171
L171:
	;
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705<<(uint(int32(2))%32))), 16003888, 4)))
	if base.Ui32(v155) <= base.Ui32(v527) {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	v773 = v730
	v774 = v731
	v775 = v529
	v776 = v708
	v777 = v732
	v778 = v525&v713<<(uint(int32(1))%32)<<(uint(v529^int32(-1))%32) | int32(base.Ui32(v731)>>(uint(v529)%32))
	goto L136
L173:
	;
	v730 = v527
	v731 = int32(0)
	v732 = int32(1)
	goto L172
L174:
	;
	goto L175
L175:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4)))
	v723 = int32(8)
	v730 = v527 + int32(4)
	v731 = int32(base.Ui32((v717^base.I32_rotr(v717, int32(16)))&int32(-16711936))>>(uint(v723)%32)) ^ base.I32_rotr(v717, v723)
	v732 = v533
	goto L172
L176:
	;
	v760 = v747
	v761 = v748
	v762 = v752
	v763 = v749
	v764 = v750
	v765 = v755
	goto L137
L177:
	;
	v799 = int32(0)
	v800 = v760
	v801 = int32(1)
	goto L134
L178:
	;
	v810 = v774
	v811 = v780
	v812 = v773
	v815 = v776
	v816 = v783
	v817 = v777
	v818 = v778
	goto L133
L179:
	;
	v851 = v775 + int32(22)
	v854 = v843
	v855 = v851
	v856 = v844
	v859 = v776
	v860 = v783
	v862 = v845
	v863 = v778
	v864 = v774&v826<<(uint(int32(10)-v775)%32) + int32(base.Ui32(v843)>>(uint(v851)%32))
	goto L131
L180:
	;
	v843 = int32(0)
	v844 = v773
	v845 = int32(1)
	goto L179
L181:
	;
	goto L182
L182:
	;
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 0, 4)))
	v836 = int32(8)
	v843 = int32(base.Ui32((v830^base.I32_rotr(v830, int32(16)))&int32(-16711936))>>(uint(v836)%32)) ^ base.I32_rotr(v830, v836)
	v844 = v773 + int32(4)
	v845 = v777
	goto L179
L183:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875<<(uint(int32(2))%32))), 16003888, 4)))
	if base.Ui32(v869) < base.Ui32(v155) {
		goto L128
	} else {
		goto L184
	}
L184:
	;
	v914 = int32(0)
	v915 = v869
	v916 = int32(1)
	goto L127
L185:
	;
	v925 = v889
	v927 = v888
	v929 = v895
	v930 = v890
	v931 = v898
	v933 = v892
	v935 = v893
	goto L126
L186:
	;
	v968 = v891 + int32(22)
	v971 = v960
	v972 = v968
	v973 = v961
	v976 = v890
	v977 = v898
	v979 = v962
	v981 = v893
	v982 = v889&v943<<(uint(int32(10)-v891)%32) + int32(base.Ui32(v960)>>(uint(v968)%32))
	goto L124
L187:
	;
	v960 = int32(0)
	v961 = v888
	v962 = int32(1)
	goto L186
L188:
	;
	goto L189
L189:
	;
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 0, 4)))
	v953 = int32(8)
	v960 = int32(base.Ui32((v947^base.I32_rotr(v947, int32(16)))&int32(-16711936))>>(uint(v953)%32)) ^ base.I32_rotr(v947, v953)
	v961 = v888 + int32(4)
	v962 = v892
	goto L186
L190:
	;
	v986 = v971
	v987 = v972
	v988 = v973
	v990 = v141
	v991 = v976
	v992 = v977
	v994 = v979
	v995 = int32(0)
	v996 = v982
	v997 = v981
	goto L123
L191:
	;
	v1004 = int32(2)
	v1006 = int32(16003888)
	v1013 = v986
	v1014 = v987
	v1015 = v988
	v1017 = v990
	v1021 = v994
	goto L194
L192:
	;
	v1184 = v986
	v1185 = v987
	v1186 = v988
	v1188 = v990
	v1192 = v994
	goto L193
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 8, 4))) = v543
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 4))) = v540
	if v995 == int32(0) {
		goto L227
	} else {
		goto L228
	}
L194:
	;
	if v1014 != 0 {
		goto L199
	} else {
		goto L200
	}
L195:
	;
	v1184 = v1173
	v1185 = v1174
	v1186 = v1175
	v1188 = v1181
	v1192 = v1178
	goto L193
L196:
	;
	v1181 = v1017 + int32(2)
	if base.Ui32(v1181) < base.Ui32(v1002) {
		v1013 = v1173
		v1014 = v1174
		v1015 = v1175
		v1017 = v1181
		v1021 = v1178
		goto L194
	} else {
		goto L225
	}
L197:
	;
	if base.Ui32(v992) <= base.Ui32(v1124) {
		goto L218
	} else {
		goto L219
	}
L198:
	;
	if base.Ui32(v996) <= base.Ui32(v1070) {
		goto L208
	} else {
		goto L209
	}
L199:
	;
	v1042 = int32(1)
	v1043 = v1014 - v1042
	if int32(base.Ui32(v1013)>>(uint(v1043)%32))&v1042 != 0 {
		v1069 = v1013
		v1070 = v1043
		v1071 = v1015
		goto L198
	} else {
		goto L202
	}
L200:
	;
	goto L201
L201:
	;
	if base.Ui32(v155) <= base.Ui32(v1015) {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	v1124 = v1043
	v1125 = v1015
	v1126 = v1013
	v1127 = v1021
	goto L197
L203:
	;
	v1124 = int32(31)
	v1125 = v1015
	v1126 = int32(0)
	v1127 = int32(1)
	goto L197
L204:
	;
	goto L205
L205:
	;
	v1051 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 0, 1))))
	v1053 = v1051 << (uint(int32(24)) % 32)
	v1054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 3, 1))))
	v1055 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 2, 1))))
	v1059 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 1, 1))))
	v1063 = v1053 | (v1054 | v1055<<(uint(int32(8))%32) | v1059<<(uint(int32(16))%32))
	v1065 = v1015 + int32(4)
	v1066 = int32(31)
	if v1053 < int32(0) {
		v1069 = v1063
		v1070 = v1066
		v1071 = v1065
		goto L198
	} else {
		goto L206
	}
L206:
	;
	v1124 = v1066
	v1125 = v1065
	v1126 = v1063
	v1127 = v1021
	goto L197
L207:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 2))) = uint16(v1113)
	v1116 = v1113 & int32(65535)
	if v1116 == int32(0) {
		goto L117
	} else {
		goto L215
	}
L208:
	;
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996<<(uint(v1004)%32)+v1006)), 0, 4)))
	v1075 = v1070 - v996
	v1107 = v1075
	v1108 = v1071
	v1110 = v1069
	v1111 = v1021
	v1113 = v1074 & int32(base.Ui32(v1069)>>(uint(v1075)%32))
	goto L207
L209:
	;
	goto L210
L210:
	;
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070<<(uint(int32(2))%32))), 16003888, 4)))
	if base.Ui32(v155) <= base.Ui32(v1071) {
		goto L212
	} else {
		goto L213
	}
L211:
	;
	v1101 = v996 - v1070
	v1102 = int32(32) - v1101
	v1107 = v1102
	v1108 = v1097
	v1110 = v1098
	v1111 = v1099
	v1113 = int32(base.Ui32(v1098)>>(uint(v1102)%32)) | v1069&v1080<<(uint(v1101)%32)
	goto L207
L212:
	;
	v1097 = v1071
	v1098 = int32(0)
	v1099 = int32(1)
	goto L211
L213:
	;
	goto L214
L214:
	;
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 0, 4)))
	v1090 = int32(8)
	v1097 = v1071 + int32(4)
	v1098 = int32(base.Ui32((v1084^base.I32_rotr(v1084, int32(16)))&int32(-16711936))>>(uint(v1090)%32)) ^ base.I32_rotr(v1084, v1090)
	v1099 = v1021
	goto L211
L215:
	;
	if base.Ui32(v1002) <= base.Ui32(v1017+v1116<<(uint(int32(1))%32)) {
		goto L117
	} else {
		goto L216
	}
L216:
	;
	v1173 = v1110
	v1174 = v1107
	v1175 = v1108
	v1178 = v1111
	goto L196
L217:
	;
	v1171 = v1168 + v997 ^ int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 2))) = uint16(v1171)
	v1173 = v1162
	v1174 = v1163
	v1175 = v1164
	v1178 = v1166
	goto L196
L218:
	;
	v1129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992<<(uint(v1004)%32)+v1006)), 0, 4)))
	v1130 = v1124 - v992
	v1162 = v1126
	v1163 = v1130
	v1164 = v1125
	v1166 = v1127
	v1168 = v1129 & int32(base.Ui32(v1126)>>(uint(v1130)%32))
	goto L217
L219:
	;
	goto L220
L220:
	;
	v1135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124<<(uint(int32(2))%32))), 16003888, 4)))
	if base.Ui32(v155) <= base.Ui32(v1125) {
		goto L222
	} else {
		goto L223
	}
L221:
	;
	v1156 = v992 - v1124
	v1157 = int32(32) - v1156
	v1162 = v1152
	v1163 = v1157
	v1164 = v1153
	v1166 = v1154
	v1168 = int32(base.Ui32(v1152)>>(uint(v1157)%32)) | v1126&v1135<<(uint(v1156)%32)
	goto L217
L222:
	;
	v1152 = int32(0)
	v1153 = v1125
	v1154 = int32(1)
	goto L221
L223:
	;
	goto L224
L224:
	;
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1125)), 0, 4)))
	v1145 = int32(8)
	v1152 = int32(base.Ui32((v1139^base.I32_rotr(v1139, int32(16)))&int32(-16711936))>>(uint(v1145)%32)) ^ base.I32_rotr(v1139, v1145)
	v1153 = v1125 + int32(4)
	v1154 = v1127
	goto L221
L225:
	;
	goto L195
L226:
	;
	v1301 = v548 + int32(1)
	if v1301 != v104 {
		v525 = v1184
		v527 = v1295
		v529 = v1296
		v533 = v1192
		v540 = v1299
		v543 = v1298
		v548 = v1301
		goto L121
	} else {
		goto L252
	}
L227:
	;
	v1220 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 2))))
	if v1220 < int32(0) {
		goto L232
	} else {
		goto L233
	}
L228:
	;
	goto L229
L229:
	;
	v1289 = v1186 - int32(base.Ui32(v1185)>>(uint(int32(3))%32))
	if v995 != 0 {
		goto L249
	} else {
		goto L250
	}
L230:
	;
	if base.Ui32(int32(511)) < base.Ui32(v1266) {
		goto L117
	} else {
		goto L245
	}
L231:
	;
	v1266 = v1260
	goto L230
L232:
	;
	v1238 = int32(1)
	goto L234
L233:
	;
	v1224 = int32(512)
	if v1220 == int32(0) {
		v1260 = v1224
		goto L231
	} else {
		goto L235
	}
L234:
	;
	v1239 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 2, 2))))
	if v1239 < int32(0) {
		goto L237
	} else {
		goto L238
	}
L235:
	;
	v1231 = v141 + v1220<<(uint(int32(1))%32)&int32(65534)
	if base.Ui32(v1188) < base.Ui32(v1231) {
		v1260 = v1224
		goto L231
	} else {
		goto L236
	}
L236:
	;
	v1233 = F_find_longest_bitstream_2(m, v1231, v1188)
	mBase = m.M
	v1238 = v1233 + int32(1)
	goto L234
L237:
	;
	v1266 = v1238
	goto L230
L238:
	;
	goto L239
L239:
	;
	v1242 = int32(512)
	if v1239 == int32(0) {
		v1260 = v1242
		goto L231
	} else {
		goto L240
	}
L240:
	;
	v1251 = v141 + int32(2) + v1239<<(uint(int32(1))%32)&int32(65534)
	if base.Ui32(v1188) < base.Ui32(v1251) {
		v1260 = v1242
		goto L231
	} else {
		goto L241
	}
L241:
	;
	v1253 = F_find_longest_bitstream_2(m, v1251, v1188)
	mBase = m.M
	v1255 = v1253 + int32(1)
	if base.Ui32(v1255) < base.Ui32(v1238) {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v1257 = v1238
	goto L244
L243:
	;
	v1257 = v1255
	goto L244
L244:
	;
	v1260 = v1257
	goto L231
L245:
	;
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545244, 0, 4)))
	if base.Ui32(v1266) < base.Ui32(v1273) {
		goto L246
	} else {
		goto L247
	}
L246:
	;
	v1275 = v1266
	goto L248
L247:
	;
	v1275 = v1273
	goto L248
L248:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 44, 4))) = int32(1) << (uint(v1275) % 32)
	F_make_quick_table_2(m, v540, v141, v33+int32(44), int32(0), v1275, v1275)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 4, 4))) = v1275
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 44, 4)))
	v1295 = v1186
	v1296 = v1185 & int32(-8)
	v1298 = v543
	v1299 = v540 + v1283<<(uint(int32(1))%32)
	goto L226
L249:
	;
	base.MemoryCopy(m, v543, v1289, v995)
	goto L251
L250:
	;
	goto L251
L251:
	;
	v1295 = v1289 + v995
	v1296 = int32(0)
	v1298 = v995 + v543
	v1299 = v1002
	goto L226
L252:
	;
	goto L122
L253:
	;
	v1340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4))) = v1338
	if v104 == int32(0) {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	if v107 != 0 {
		goto L266
	} else {
		goto L267
	}
L255:
	;
	v1344 = v1338 - v1340
	v1346 = v104 & int32(3)
	if base.Ui32(int32(4)) <= base.Ui32(v104) {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	v1353 = int32(36)
	v1358 = v1335
	goto L259
L257:
	;
	v1421 = v1335
	goto L258
L258:
	;
	v1448 = v1421 * int32(12)
	v1449 = v1346
	goto L263
L259:
	;
	v1382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	v1385 = v1382 + v1353 - int32(36)
	v1386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1385)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1385)), 0, 4))) = v1386 + v1344
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	v1392 = v1389 + v1353 - int32(24)
	v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1392)), 0, 4))) = v1393 + v1344
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	v1399 = v1396 + v1353 - int32(12)
	v1400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1399)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1399)), 0, 4))) = v1400 + v1344
	v1403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	v1404 = v1403 + v1353
	v1405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1404)), 0, 4))) = v1405 + v1344
	v1411 = v1358 + int32(4)
	if v104&int32(65532) != v1411 {
		v1353 = v1353 + int32(48)
		v1358 = v1411
		goto L259
	} else {
		goto L261
	}
L260:
	;
	if v1346 == int32(0) {
		goto L254
	} else {
		goto L262
	}
L261:
	;
	goto L260
L262:
	;
	v1421 = v1411
	goto L258
L263:
	;
	v1477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	v1478 = v1477 + v1448
	v1479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1478)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1478)), 0, 4))) = v1479 + v1344
	v1485 = v1449 - int32(1)
	if v1485 != 0 {
		v1448 = v1448 + int32(12)
		v1449 = v1485
		goto L263
	} else {
		goto L265
	}
L264:
	;
	goto L254
L265:
	;
	goto L264
L266:
	;
	if v1313 != 0 {
		goto L117
	} else {
		goto L278
	}
L267:
	;
	v1516 = v103 - v111
	v1517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
	if v1517 != 0 {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	v1522 = int32(40)
	v1524 = int32(0)
	goto L271
L269:
	;
	goto L270
L270:
	;
	v1618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
	if v1618 == int32(0) {
		goto L266
	} else {
		goto L277
	}
L271:
	;
	v1550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1120, 4)))
	v1551 = v1550 + v1522
	v1553 = v1551 + int32(10)
	v1554 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 0, 2))))
	v1555 = v1554 + v1516
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 0, 2))) = uint16(v1555)
	v1558 = v1551 + int32(12)
	v1559 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1558)), 0, 2))))
	v1560 = v1559 + v1516
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1558)), 0, 2))) = uint16(v1560)
	v1563 = v1551 + int32(14)
	v1564 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1563)), 0, 2))))
	v1565 = v1564 + v1516
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1563)), 0, 2))) = uint16(v1565)
	v1569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1551+int32(32))), 0, 4)))
	v1571 = int32(4)
	v1573 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1551+v1571)), 0, 1))))
	if v1573 != v1571 {
		goto L273
	} else {
		goto L274
	}
L272:
	;
	goto L270
L273:
	;
	v1576 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1551)), 0, 2))))
	v1577 = v1576
	goto L275
L274:
	;
	v1577 = int32(2)
	goto L275
L275:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1569+v1577*int32(24))), 16, 2))) = uint16(v103)
	v1585 = v1524 + int32(1)
	v1586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
	if base.Ui32(v1585) < base.Ui32(v1586) {
		v1522 = v1522 + int32(116)
		v1524 = v1585
		goto L271
	} else {
		goto L276
	}
L276:
	;
	goto L272
L277:
	;
	v1621 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1054, 2))))
	v1622 = v1621 + v1516
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1054, 2))) = uint16(v1622)
	v1624 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 2))))
	v1625 = v1624 + v1516
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 2))) = uint16(v1625)
	v1627 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1058, 2))))
	v1628 = v1627 + v1516
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1058, 2))) = uint16(v1628)
	goto L266
L278:
	;
	if base.Ui32(v1307) < base.Ui32(v155) {
		goto L117
	} else {
		goto L279
	}
L279:
	;
	v1779 = int32(0)
	goto L7
L280:
	;
	goto L35
L281:
	;
	goto L31
L282:
	;
	v1779 = v120
	goto L7
}
func F__ma_read_key_record(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1460, 4)))
	if v6 == int32(0) {
		v10 = F__ma_writeinfo(m, l0, int32(0))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if l2 != int64(-1) {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
				if int32(0) <= v16 {
					v20 = F__ma_put_key_in_record(m, l0, v16, int32(1), l1)
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						return int32(0)
					} else {
						if v20 != 0 {
							F__ma_set_fatal_error(m, l0, int32(126))
							mBase = m.M
							v24 = m.ExcPending
							if v24 != 0 {
								return int32(0)
							} else {
								return int32(-1)
							}
						} else {
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v27 | int32(2)
							return int32(0)
						}
					}
				} else {
					v33 = m.G1
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(124)
					return int32(-1)
				}
			} else {
				return int32(-1)
			}
		}
	} else {
		if l2 != int64(-1) {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
			if int32(0) <= v16 {
				v20 = F__ma_put_key_in_record(m, l0, v16, int32(1), l1)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					if v20 != 0 {
						F__ma_set_fatal_error(m, l0, int32(126))
						mBase = m.M
						v24 = m.ExcPending
						if v24 != 0 {
							return int32(0)
						} else {
							return int32(-1)
						}
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v27 | int32(2)
						return int32(0)
					}
				}
			} else {
				v33 = m.G1
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(124)
				return int32(-1)
			}
		} else {
			return int32(-1)
		}
	}
}
func F__ma_report_error(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(int32(65)) <= base.Ui32(v11) {
		v23 = v10
		v24 = v10 - int32(1)
		for {
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
			if v26 != int32(47) {
			} else {
				v32 = v23
				v23 = v23 + int32(1)
				v24 = v32
				continue
			}
			if v26 != 0 {
				v32 = v24
				v23 = v23 + int32(1)
				v24 = v32
				continue
			} else {
				break
			}
			break
		}
		v31 = v24 - v10 + int32(1)
		if base.Ui32(int32(64)) < base.Ui32(v11-v31) {
			v39 = v11 + v10 + int32(-64)
		} else {
			v39 = v10 + v31
		}
		v41 = v39
	} else {
		v41 = v10
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l0
	F_my_printf_error(m, l0, int32(8905763), int32(64), v8)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		return
	} else {
		m.G0 = v8 + int32(16)
		return
	}
}
func F__ma_reset_state(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1000, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1544, 1))))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 64, 8))) = v12
	v24 = int32(16)
	base.Simd_p_fx269(m, v5, v6)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1000, 4)))
	v28 = v26 + v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v28
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if v31 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v33 = v31
	goto L7
L5:
	;
	goto L6
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1000, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(0)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1000, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8))) = int64(0)
	goto L1
L7:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	F_my_free(m, v33)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	return
L10:
	;
	if v36 != 0 {
		v33 = v36
		goto L7
	} else {
		goto L11
	}
L11:
	;
	goto L8
}
func F__ma_restore_status(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1113, 1))) = uint8(v2)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v4 + int32(24)
	return
}
func F__ma_search_first(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int64
	_ = v47
	var v48 int64
	_ = v48
	var v57 int64
	_ = v57
	var v65 int64
	_ = v65
	var v71 int64
	_ = v71
	var v79 int64
	_ = v79
	var v80 int64
	_ = v80
	var v90 int64
	_ = v90
	var v101 int64
	_ = v101
	var v115 int64
	_ = v115
	var v116 int64
	_ = v116
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v136 int64
	_ = v136
	var v137 int64
	_ = v137
	var v138 int64
	_ = v138
	var v142 int64
	_ = v142
	var v146 int64
	_ = v146
	var v152 int64
	_ = v152
	var v153 int64
	_ = v153
	var v154 int64
	_ = v154
	var v158 int64
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int64
	_ = v177
	var v180 int64
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v206 int64
	_ = v206
	var v208 int32
	_ = v208
	var v211 int64
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v236 int64
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int64
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int64
	_ = v256
	var v259 int64
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int64
	_ = v264
	var v265 int32
	_ = v265
	var v276 int32
	_ = v276
	var v277 int64
	_ = v277
	var v278 int32
	_ = v278
	var v284 int64
	_ = v284
	var v287 int64
	_ = v287
	var v288 int64
	_ = v288
	var v290 int64
	_ = v290
	var v291 int64
	_ = v291
	var v299 int64
	_ = v299
	var v303 int64
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v310 int64
	_ = v310
	var v315 int64
	_ = v315
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int64
	_ = v333
	var v341 int32
	_ = v341
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v13 = int64(-1)
	if l2 != v13 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v11 - int32(-64)
	return v341
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v332)), 0, 8))) = v333
	v341 = v331
	goto L1
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = l2
	goto L6
L4:
	;
	goto L5
L5:
	;
	v319 = m.G1
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319+int32(368))), 0, 4)))
	goto L46
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	v29 = F__ma_fetch_keypage(m, v9+int32(-56), l0, l1, v19, int32(0), v28)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v184 = l0 + int32(352)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	v189 = m.T0[v188].(func(*base.Module, int32, int32, int32, int32) int32)(m, v184, v185, v35, v9+int32(-4))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L8
	} else {
		goto L23
	}
L8:
	;
	return int32(0)
L9:
	;
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v331 = int32(-1)
	v332 = int32(112)
	v333 = v13
	goto L2
L11:
	;
	goto L12
L12:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1380, 4)))
	v39 = v35 + (v36 + v37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4))) = v39
	v42 = v39 - v35
	switch v35 - int32(1) {
	case 0:
		goto L15
	case 1:
		goto L16
	case 2:
		goto L17
	case 3:
		goto L18
	case 4:
		goto L19
	case 5:
		goto L20
	case 6:
		goto L21
	default:
		v177 = int64(-1)
		goto L14
	}
L13:
	;
	if v180 != int64(-1) {
		v19 = v180
		goto L6
	} else {
		goto L22
	}
L14:
	;
	v180 = v177
	goto L13
L15:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v177 = base.I64_extend_i32_u(v173 * v174)
	goto L14
L16:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v180 = base.I64_extend_i32_u(v164 * (v165 | v166<<(uint(int32(8))%32)))
	goto L13
L17:
	;
	v152 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v153 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))))
	v154 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	v158 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v180 = v152 * (v153 | v154<<(uint(int64(8))%64) | v158<<(uint(int64(16))%64))
	goto L13
L18:
	;
	v136 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v137 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 3, 1))))
	v138 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))))
	v142 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	v146 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v180 = v136 * (v137 | v138<<(uint(int64(8))%64) | v142<<(uint(int64(16))%64) | v146<<(uint(int64(24))%64))
	goto L13
L19:
	;
	v115 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v116 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(1))), 0, 4)))
	v127 = int32(8)
	v180 = v115 * (v116<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v121^base.I32_rotr(v121, int32(16)))&int32(-16711936))>>(uint(v127)%32))^base.I32_rotr(v121, v127)))
	goto L13
L20:
	;
	v79 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v80 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))))
	v90 = int64(8)
	v101 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(4))), 0, 2))))
	v180 = v79 * (v80<<(uint(int64(40))%64)&int64(280375465082880) | v80<<(uint(int64(24))%64)&int64(1095216660480) | (v80<<(uint(v90)%64)&int64(4278190080) | int64(base.Ui64(v80)>>(uint(v90)%64))&int64(16711680) | (v101<<(uint(v90)%64)&int64(65280) | int64(base.Ui64(v101<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
	goto L13
L21:
	;
	v47 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v48 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))))
	v57 = int64(16)
	v65 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 2))))
	v71 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 6, 1))))
	v180 = v47 * (v48<<(uint(int64(48))%64)&int64(71776119061217280) | (v48<<(uint(int64(32))%64)&int64(280375465082880) | v48<<(uint(v57)%64)&int64(1095216660480)) | (v48&int64(4278190080) | v65<<(uint(v57)%64)&int64(16711680) | (v71 | v65&int64(65280))))
	goto L13
L22:
	;
	goto L7
L23:
	;
	if v189 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v341 = int32(-1)
	goto L1
L25:
	;
	goto L26
L26:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4))) = v194
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v196
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4))) = v198 + v199 - int32(1)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v204
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 8))) = v206
	v208 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 2))) = uint16(v208)
	v211 = F__ma_row_pos_from_key(m, v184)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v211
	v213 = int32(144)
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 370, 1))))
	if v214&int32(24) == v208 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v331 = v208
	v332 = v213
	v333 = int64(0)
	goto L2
L28:
	;
	goto L29
L29:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 1372, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	v226 = v222 + (v223 + v224)
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))))
	if base.Ui32(v232) <= base.Ui32(int32(242)) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v331 = v208
	v332 = v213
	v333 = v315 + int64(base.Ui64(v310)>>(uint(int64(1))%64))
	goto L2
L31:
	;
	v315 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 224, 8)))
	goto L30
L32:
	;
	v310 = base.I64_extend_i32_u(v232)
	goto L31
L33:
	;
	goto L34
L34:
	;
	v236 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 1, 1))))
	v238 = v232 - int32(250)
	if v238 == int32(0) {
		v310 = v236
		goto L31
	} else {
		goto L35
	}
L35:
	;
	v242 = v226 + int32(2)
	v244 = v238 & int32(3)
	if v244 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v246 = v242
	v247 = v236
	v248 = v238
	v250 = v244
	goto L39
L37:
	;
	v263 = v242
	v264 = v236
	v265 = v238
	goto L38
L38:
	;
	if base.Ui32((v232+int32(5))&int32(255)) < base.Ui32(int32(3)) {
		v310 = v264
		goto L31
	} else {
		goto L42
	}
L39:
	;
	v252 = int32(1)
	v253 = v248 - v252
	v255 = v246 + v252
	v256 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))))
	v259 = v256 | v247<<(uint(int64(8))%64)
	v261 = v250 - v252
	if v261 != 0 {
		v246 = v255
		v247 = v259
		v248 = v253
		v250 = v261
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v263 = v255
	v264 = v259
	v265 = v253
	goto L38
L41:
	;
	goto L40
L42:
	;
	v276 = v263
	v277 = v264
	v278 = v265
	goto L43
L43:
	;
	v284 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+int32(3))), 0, 1))))
	v287 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+int32(1))), 0, 1))))
	v288 = int64(16)
	v290 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))))
	v291 = int64(8)
	v299 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+int32(2))), 0, 1))))
	v303 = v284 | ((v287|(v277<<(uint(v288)%64)|v290<<(uint(v291)%64)))<<(uint(v288)%64) | v299<<(uint(v291)%64))
	v304 = int32(4)
	v307 = v278 - v304
	if v307 != 0 {
		v276 = v276 + v304
		v277 = v303
		v278 = v307
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v310 = v303
	goto L31
L45:
	;
	goto L44
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))) = int32(120)
	v331 = int32(-1)
	v332 = int32(112)
	v333 = v13
	goto L2
}
func F__ma_skip_pack_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))))
	if v11 != 0 {
		v15 = l3
		v16 = v10
		for {
			v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(14))), 0, 2))))
			if v22&int32(2) != 0 {
				v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
				v26 = base.I32_extend8_s(v25)
				v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(16))), 0, 2))))
				if base.Ui32(int32(127)) <= base.Ui32(v29) {
					v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
					v44 = v15 + int32(2)
					v45 = v34 | v25<<(uint(int32(8))%32)&int32(32512)
				} else {
					v44 = v15 + int32(1)
					v45 = v26 & int32(127)
				}
				if v26 < int32(0) {
					if v45 == int32(0) {
						v107 = v44
					} else {
						v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
						if v50 != int32(255) {
							v60 = v50
							v61 = int32(1)
						} else {
							v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2, 1))))
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1, 1))))
							v60 = v54 | v55<<(uint(int32(8))%32)
							v61 = int32(3)
						}
						v107 = v61 + v44 + v60
					}
				} else {
					v107 = v45 + v44 - int32(base.Ui32(v22)>>(uint(int32(4))%32))&base.B2i32(v45 != int32(0))
				}
			} else {
				if v22&int32(16) == int32(0) {
					v80 = v15
					if v22&int32(41) != 0 {
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
						if v84 != int32(255) {
							v94 = v84
							v95 = int32(1)
						} else {
							v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 2, 1))))
							v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 1, 1))))
							v94 = v88 | v89<<(uint(int32(8))%32)
							v95 = int32(3)
						}
						v107 = v95 + v80 + v94
					} else {
						v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(16))), 0, 2))))
						v107 = v80 + v100
					}
				} else {
					v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
					v77 = v15 + int32(1)
					if v75 == int32(0) {
						v107 = v77
					} else {
						v80 = v77
						if v22&int32(41) != 0 {
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
							if v84 != int32(255) {
								v94 = v84
								v95 = int32(1)
							} else {
								v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 2, 1))))
								v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 1, 1))))
								v94 = v88 | v89<<(uint(int32(8))%32)
								v95 = int32(3)
							}
							v107 = v95 + v80 + v94
						} else {
							v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(16))), 0, 2))))
							v107 = v80 + v100
						}
					}
				}
			}
			v109 = v16 + int32(24)
			v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(44))), 0, 1))))
			if v112 != 0 {
				v15 = v107
				v16 = v109
				continue
			} else {
				break
			}
			break
		}
		v116 = v107
		v117 = v109
	} else {
		v116 = l3
		v117 = v10
	}
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 2))))
	v122 = v116 + v121
	if l1&int32(2) == int32(0) {
		v142 = v122
	} else {
		v127 = int32(1)
		v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122-v127)), 0, 1))))
		if v129&v127 == int32(0) {
			v142 = v122
		} else {
			v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
			if base.Ui32(v135) < base.Ui32(int32(243)) {
				v140 = int32(1)
			} else {
				v140 = v135 - int32(248)
			}
			v142 = v122 + v140
		}
	}
	return v142 + l2
}
func F__ma_sp_make_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 float64
	_ = v108
	var v116 int32
	_ = v116
	var v119 int64
	_ = v119
	var v120 int64
	_ = v120
	var v122 int64
	_ = v122
	var v124 int64
	_ = v124
	var v127 int64
	_ = v127
	var v129 int64
	_ = v129
	var v131 int64
	_ = v131
	var v133 int64
	_ = v133
	var v157 float64
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v201 int64
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v211 int64
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v226 int64
	_ = v226
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int64
	_ = v241
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281, v281__h uint64
	_, _ = v281, v281__h
	var v284, v284__h uint64
	_, _ = v284, v284__h
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	v16 = m.G0
	v18 = v16 - int32(48)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1120, 4)))
	v24 = v21 + l2*int32(116)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 72, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25-int32(20))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l3
	v31 = v25 - int32(2)
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	v33 = l4 + v28
	switch v32 - int32(1) {
	case 0:
		v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
		v49 = v37
	case 1:
		v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 2))))
		v49 = v38
	case 2:
		v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 2))))
		v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(2))), 0, 1))))
		v49 = v39 | v42<<(uint(int32(16))%32)
	case 3:
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
		v47 = v46
		v49 = v47
	default:
		v47 = int32(0)
		v49 = v47
	}
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v50)), 0, 4)))
	if v52 == int32(0) {
		v55 = m.G1
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(368))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = int32(158)
		v371 = int32(0)
		m.G0 = v18 + int32(48)
		return v371
	} else {
		v62, v62__h = 0x7fefffffffffffff, 0xffefffffffffffff
		base.Simd_p_v128_store(m, v18, int32(16), v62, v62__h)
		v66 = int32(0)
		base.Simd_p_v128_store(m, v18, v66, v62, v62__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v52 + int32(4)
		v75 = F_sp_get_geometry_mbr_2(m, v18+int32(44), v52+v49, v18, int32(1))
		mBase = m.M
		v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 72, 4)))
		v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 20, 1))))
		if v77 == v66 {
			v168 = l3
			v172 = int32(0)
		} else {
			v87 = l3
			v91 = int32(0)
			v93 = v76 + int32(44)
			for {
				v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93-int32(28))), 0, 2))))
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93-int32(40))), 0, 4)))
				v108 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v104&int32(-8))), 0, 8)))
				if base.F64_ne(v108, v108) != 0 {
					if v101 == int32(0) {
					} else {
						base.MemoryFill(m, v87, int32(0), v101)
					}
				} else {
					v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93-int32(30))), 0, 1))))
					if v116&int32(64) != 0 {
						v119 = base.I64_reinterpret_f64(v108)
						v120 = int64(56)
						v122 = int64(65280)
						v124 = int64(40)
						v127 = int64(16711680)
						v129 = int64(24)
						v131 = int64(4278190080)
						v133 = int64(8)
						v157 = base.F64_reinterpret_i64(v119<<(uint(v120)%64) | v119&v122<<(uint(v124)%64) | (v119&v127<<(uint(v129)%64) | v119&v131<<(uint(v133)%64)) | (int64(base.Ui64(v119)>>(uint(v133)%64))&v131 | int64(base.Ui64(v119)>>(uint(v129)%64))&v127 | (int64(base.Ui64(v119)>>(uint(v124)%64))&v122 | int64(base.Ui64(v119)>>(uint(v120)%64)))))
					} else {
						v157 = v108
					}
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8))) = v157
				}
				v162 = v101 + v91
				v163 = v87 + v101
				v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
				if v164 != 0 {
					v87 = v163
					v91 = v162
					v93 = v93 + int32(24)
					continue
				} else {
					break
				}
				break
			}
			v168 = v163
			v172 = v162
		}
		v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		F__ma_dpointer(m, v180, v168, l5)
		mBase = m.M
		v184 = m.ExcPending
		if v184 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v172
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v24
			v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 1372, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v188
			if l6 == int64(0) {
				v371 = l1
			} else {
				v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4)))
				if v194&int32(1) == int32(0) {
					v371 = l1
				} else {
					v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 224, 8)))
					v202 = v188 + v168
					v203 = int32(1)
					v204 = v202 - v203
					v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 1))))
					v207 = v205 | v203
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 1))) = uint8(v207)
					v211 = (l6 - v201) << (uint(int64(1)) % 64)
					if base.Ui64(int64(243)) <= base.Ui64(v211) {
						v214 = m.G0
						v216 = v214 - int32(16)
						v220 = v216 + int32(8)
						v222 = int32(1)
						v226 = v211
						for {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))) = uint8(v226)
							v236 = int32(1)
							v239 = v220 + v236
							v241 = int64(base.Ui64(v226) >> (uint(int64(8)) % 64))
							if v241 != int64(0) {
								v220 = v239
								v222 = v222 + v236
								v226 = v241
								continue
							} else {
								break
							}
							break
						}
						v246 = v239 - (v216 + int32(8))
						v248 = v246 - int32(7)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))) = uint8(v248)
						if base.Ui32(v246) < base.Ui32(int32(16)) {
							v293 = v239
							v295 = v202
							v308 = v295 + int32(1)
							v310 = v293
							for {
								v323 = int32(1)
								v324 = v310 - v323
								v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 1))) = uint8(v325)
								if v324 != v216+int32(8) {
									v308 = v308 + v323
									v310 = v324
									continue
								} else {
									break
								}
								break
							}
						} else {
							v255 = int32(-16)
							v259 = v246 & v255
							v269 = v202 + int32(1)
							v273 = int32(0)
							for {
								v277 = int32(16)
								v278 = v273 - v277
								v280 = int32(0)
								base.Simd_p_fx278(m, v278, v239, v269, 0x0, 0x0)
								if int32(0)-v222&v255 != v278 {
									v269 = v269 + v277
									v273 = v278
									continue
								} else {
									break
								}
								break
							}
							if v246 == v259 {
							} else {
								v293 = v239 - v259
								v295 = v202 + v259
								v308 = v295 + int32(1)
								v310 = v293
								for {
									v323 = int32(1)
									v324 = v310 - v323
									v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 1))) = uint8(v325)
									if v324 != v216+int32(8) {
										v308 = v308 + v323
										v310 = v324
										continue
									} else {
										break
									}
									break
								}
							}
						}
						v366 = v246 + int32(1)
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))) = uint8(v211)
						v366 = int32(1)
					}
					v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v366 + v367
					v371 = l1
				}
			}
			m.G0 = v18 + int32(48)
			return v371
		}
	}
}
func F__ma_store_bin_pack_key(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v7 = v5 - v6
	if base.Ui32(v6) <= base.Ui32(int32(254)) {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v6)
		v25 = l1 + int32(1)
	} else {
		v13 = int32(255)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v13)
		v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 2))))
		v16 = int32(8)
		v20 = v15<<(uint(v16)%32) | int32(base.Ui32(v15)>>(uint(v16)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 2))) = uint16(v20)
		v25 = l1 + int32(3)
	}
	if v7 != 0 {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
		base.MemoryCopy(m, v25, v26+v27, v7)
	} else {
	}
	v30 = v25 + v7
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v31 == int32(0) {
		v61 = v30
	} else {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
		if base.Ui32(v34) <= base.Ui32(int32(254)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v34)
			v52 = v30 + int32(1)
		} else {
			v40 = int32(255)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v40)
			v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))))
			v43 = int32(8)
			v47 = v42<<(uint(v43)%32) | int32(base.Ui32(v42)>>(uint(v43)%32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1, 2))) = uint16(v47)
			v52 = v30 + int32(3)
		}
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
		if v53 == int32(0) {
			v61 = v52
		} else {
			if v53 != 0 {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				base.MemoryCopy(m, v52, v56, v53)
			} else {
			}
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
			v61 = v52 + v58
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4))) = v61 - l1
	return
}
func F__ma_update_status(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v4 == l0+int32(24) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 48, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 8))) = v9
		v21 = int32(24)
		base.Simd_p_fx92(m, v4, v8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v8 + v21
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1164, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1328, 4)))
		m.T0[v28].(func(*base.Module, int32))(m, v27)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return
		} else {
			v33 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1113, 1))) = uint8(v33)
			return
		}
	} else {
		v33 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1113, 1))) = uint8(v33)
		return
	}
}
func F_ma_checkpoint_end(m *base.Module) {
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
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18545417, 0, 1))))
	if v2 != 0 {
		v3 = int32(18545412)
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545412, 8, 4)))
		v5 = F___pthread_mutex_lock(m, v4)
		mBase = m.M
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18545412, 4, 1))))
		if v6 == int32(0) {
			v9 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18545412, 4, 1))) = uint8(v9)
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545412, 12, 4)))
			v12 = F_pthread_cond_broadcast(m, v11)
			mBase = m.M
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545412, 8, 4)))
			v14 = F___pthread_mutex_unlock(m, v13)
			mBase = m.M
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545412, 0, 4)))
			v16 = F___pthread_join(m, v15)
			mBase = m.M
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545412, 8, 4)))
			v18 = F___pthread_mutex_unlock(m, v17)
			mBase = m.M
		}
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545412, 8, 4)))
		v20 = F_pthread_mutex_destroy(m, v19)
		mBase = m.M
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545412, 12, 4)))
		v22 = F_pthread_cond_destroy(m, v21)
		mBase = m.M
		v23 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18545412, 5, 1))) = uint8(v23)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396444, 0, 4)))
		F_my_free(m, v26)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396448, 0, 4)))
			F_my_free(m, v30)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return
			} else {
				v34 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396444, 0, 4))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396448, 0, 4))) = v34
				return
			}
		}
	} else {
		return
	}
}
func F_ma_crypt_get_index_page_header_space(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 992, 1))))
	if v4 != 0 {
		v5 = int32(4)
	} else {
		v5 = int32(11)
	}
	return v5
}
func F_ma_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	v11 = m.G0
	v13 = v11 - int32(48)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4))) = l4
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752080, 0, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v19
		if v19 == int32(-1) {
			v26 = m.G1
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(368))), 0, 4)))
			v30 = int32(192)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v30
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1180, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v33
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v32
			F_my_printf_error(m, v30, int32(8915450), int32(4160), v13)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v76 = int32(1)
				m.G0 = v13 + int32(48)
				return v76
			}
		} else {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
			v44 = F_encryption_scheme_encrypt(m, l2, l4, l3, v13+int32(44), l1, v19, v43, l5, l6)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				if v44 == int32(0) {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4)))
					if v48 == l4 {
						v76 = int32(0)
						m.G0 = v13 + int32(48)
						return v76
					} else {
						if v44 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4))) = int32(0)
						} else {
						}
						v52 = m.G1
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(368))), 0, 4)))
						v56 = int32(192)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v56
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1180, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v58
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v44
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v61
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = l4
						F_my_printf_error(m, v56, int32(8431831), int32(4160), v13+int32(16))
						mBase = m.M
						v70 = m.ExcPending
						if v70 != 0 {
							return int32(0)
						} else {
							v76 = int32(1)
							m.G0 = v13 + int32(48)
							return v76
						}
					}
				} else {
					if v44 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4))) = int32(0)
					} else {
					}
					v52 = m.G1
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(368))), 0, 4)))
					v56 = int32(192)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v56
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1180, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v58
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v44
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v61
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = l4
					F_my_printf_error(m, v56, int32(8431831), int32(4160), v13+int32(16))
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						return int32(0)
					} else {
						v76 = int32(1)
						m.G0 = v13 + int32(48)
						return v76
					}
				}
			}
		}
	}
}
