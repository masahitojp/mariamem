package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BN_add(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	v4 = int32(0)
	if l0 == v4 {
		v26 = v4
	} else {
		if l1 == int32(0) {
			v26 = v4
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v9 == int32(0) {
				v26 = v4
			} else {
				if l2 == int32(0) {
					v26 = v4
				} else {
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					if v14 == int32(0) {
						v26 = v4
					} else {
						v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						if v17 == int32(0) {
							v26 = v4
						} else {
							v20 = F_sp_add(m, v14, v17, v9)
							mBase = m.M
							v26 = base.B2i32(v20 == int32(0))
						}
					}
				}
			}
		}
	}
	return v26
}
func F_wolfSSL_BN_bin2bn(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v163 int64
	_ = v163
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int64
	_ = v196
	var v197 int64
	_ = v197
	var v199 int64
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int64
	_ = v206
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	v4 = int32(0)
	if l1 < v4 {
		v258 = int32(0)
		return v258
	} else {
		if l2 == int32(0) {
			v12 = F_wolfSSL_Malloc(m, int32(2068))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				if v12 == int32(0) {
					v258 = int32(0)
					return v258
				} else {
					v18 = int32(0)
					base.MemoryFill(m, v12, v18, int32(2068))
					v22 = v12 + int32(8)
					if v22 == v18 {
					} else {
						v26 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v26)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v26
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v26)
						v32 = int32(513)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))) = uint16(v32)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v22
					v40 = v12
					v41 = v22
					v42 = v12
					if l0 == int32(0) {
						if v41 != 0 {
							v260 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v260)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = v260
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 1))) = uint8(v260)
						} else {
						}
						return v40
					} else {
						v51 = m.G0
						v53 = v51 - int32(16)
						v54 = int32(-98)
						if v41 == int32(0) {
							v237 = v54
						} else {
							if l1 != 0 {
								v58 = l0
							} else {
								v58 = int32(1)
							}
							if v58 == int32(0) {
								v237 = v54
							} else {
								v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 2))))
								if base.Ui32(v61<<(uint(int32(2))%32)) < base.Ui32(l1) {
									v237 = v54
								} else {
									v66 = l1 + int32(3)
									v68 = int32(base.Ui32(v66) >> (uint(int32(2)) % 32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v68)
									v71 = l1 - int32(1)
									if base.Ui32(int32(4)) <= base.Ui32(l1) {
										v79 = v66
										v83 = v41 + int32(8)
										for {
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v79-int32(7))), 0, 4)))
											v94 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(base.Ui32((v88^base.I32_rotr(v88, int32(16)))&int32(-16711936))>>(uint(v94)%32)) ^ base.I32_rotr(v88, v94)
											v100 = int32(4)
											v103 = v79 - v100
											if base.Ui32(int32(6)) < base.Ui32(v103) {
												v79 = v103
												v83 = v83 + v100
												continue
											} else {
												break
											}
											break
										}
										v113 = v103 - int32(4)
									} else {
										v113 = v71
									}
									v117 = int32(0)
									if v117 <= v113 {
										v121 = v41 + int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v68<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
										switch v113 - int32(1) {
										case 0:
											v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v121-int32(2))), 0, 1))) = uint8(v139)
										case 1:
											v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v121-int32(3))), 0, 1))) = uint8(v134)
											v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v121-int32(2))), 0, 1))) = uint8(v139)
										default:
										}
										v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v71)), 0, 1))) = uint8(v142)
										v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))))
										v146 = v144
									} else {
										v146 = v68
									}
									v147 = int32(65535)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))) = uint16(v147)
									v150 = v146 & v147
									if v150 == int32(0) {
										v230 = v117
									} else {
										if v146&int32(1) != 0 {
											v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
											v159 = v150 - int32(1)
											v163 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(8)+v159<<(uint(int32(2))%32))), 0, 4))))
											v169 = v155 & base.I32_wrap_i64(int64(base.Ui64(v163-int64(1))>>(uint(int64(32))%64)))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))) = uint16(v169)
											v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
											v173 = v159
											v174 = v171 + v146
										} else {
											v173 = v150
											v174 = v146
										}
										if v146&int32(65535) == int32(1) {
											v230 = v174
										} else {
											v179 = int32(2)
											v187 = v41 + v173<<(uint(v179)%32)
											v189 = v173 + v179
											v191 = v174
											for {
												v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
												v196 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(4))), 0, 4))))
												v197 = int64(1)
												v199 = int64(32)
												v202 = v193 & base.I32_wrap_i64(int64(base.Ui64(v196-v197)>>(uint(v199)%64)))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))) = uint16(v202)
												v204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
												v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
												v206 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))))
												v212 = v205 & base.I32_wrap_i64(int64(base.Ui64(v206-v197)>>(uint(v199)%64)))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))) = uint16(v212)
												v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
												v218 = v216 + (v204 + v191)
												v219 = int32(2)
												v220 = v189 - v219
												if v219 < v220 {
													v187 = v187 - int32(8)
													v189 = v220
													v191 = v218
													continue
												} else {
													break
												}
												break
											}
											v230 = v218
										}
									}
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v230)
									v237 = int32(0)
								}
							}
						}
						if v237 == int32(0) {
							v258 = v40
							return v258
						} else {
							if v42 == int32(0) {
								v258 = int32(0)
								return v258
							} else {
								v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
								F_wolfSSL_Free(m, v42)
								mBase = m.M
								v249 = m.ExcPending
								if v249 != 0 {
									return int32(0)
								} else {
									v258 = int32(0)
									return v258
								}
							}
						}
					}
				}
			}
		} else {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			if v37 == int32(0) {
				v258 = v4
				return v258
			} else {
				v40 = l2
				v41 = v37
				v42 = v4
				if l0 == int32(0) {
					if v41 != 0 {
						v260 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v260)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = v260
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 1))) = uint8(v260)
					} else {
					}
					return v40
				} else {
					v51 = m.G0
					v53 = v51 - int32(16)
					v54 = int32(-98)
					if v41 == int32(0) {
						v237 = v54
					} else {
						if l1 != 0 {
							v58 = l0
						} else {
							v58 = int32(1)
						}
						if v58 == int32(0) {
							v237 = v54
						} else {
							v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 2))))
							if base.Ui32(v61<<(uint(int32(2))%32)) < base.Ui32(l1) {
								v237 = v54
							} else {
								v66 = l1 + int32(3)
								v68 = int32(base.Ui32(v66) >> (uint(int32(2)) % 32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v68)
								v71 = l1 - int32(1)
								if base.Ui32(int32(4)) <= base.Ui32(l1) {
									v79 = v66
									v83 = v41 + int32(8)
									for {
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v79-int32(7))), 0, 4)))
										v94 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(base.Ui32((v88^base.I32_rotr(v88, int32(16)))&int32(-16711936))>>(uint(v94)%32)) ^ base.I32_rotr(v88, v94)
										v100 = int32(4)
										v103 = v79 - v100
										if base.Ui32(int32(6)) < base.Ui32(v103) {
											v79 = v103
											v83 = v83 + v100
											continue
										} else {
											break
										}
										break
									}
									v113 = v103 - int32(4)
								} else {
									v113 = v71
								}
								v117 = int32(0)
								if v117 <= v113 {
									v121 = v41 + int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v68<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
									switch v113 - int32(1) {
									case 0:
										v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v121-int32(2))), 0, 1))) = uint8(v139)
									case 1:
										v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v121-int32(3))), 0, 1))) = uint8(v134)
										v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v121-int32(2))), 0, 1))) = uint8(v139)
									default:
									}
									v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v71)), 0, 1))) = uint8(v142)
									v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))))
									v146 = v144
								} else {
									v146 = v68
								}
								v147 = int32(65535)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))) = uint16(v147)
								v150 = v146 & v147
								if v150 == int32(0) {
									v230 = v117
								} else {
									if v146&int32(1) != 0 {
										v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
										v159 = v150 - int32(1)
										v163 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(8)+v159<<(uint(int32(2))%32))), 0, 4))))
										v169 = v155 & base.I32_wrap_i64(int64(base.Ui64(v163-int64(1))>>(uint(int64(32))%64)))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))) = uint16(v169)
										v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
										v173 = v159
										v174 = v171 + v146
									} else {
										v173 = v150
										v174 = v146
									}
									if v146&int32(65535) == int32(1) {
										v230 = v174
									} else {
										v179 = int32(2)
										v187 = v41 + v173<<(uint(v179)%32)
										v189 = v173 + v179
										v191 = v174
										for {
											v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
											v196 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(4))), 0, 4))))
											v197 = int64(1)
											v199 = int64(32)
											v202 = v193 & base.I32_wrap_i64(int64(base.Ui64(v196-v197)>>(uint(v199)%64)))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))) = uint16(v202)
											v204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
											v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
											v206 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))))
											v212 = v205 & base.I32_wrap_i64(int64(base.Ui64(v206-v197)>>(uint(v199)%64)))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))) = uint16(v212)
											v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 14, 2))))
											v218 = v216 + (v204 + v191)
											v219 = int32(2)
											v220 = v189 - v219
											if v219 < v220 {
												v187 = v187 - int32(8)
												v189 = v220
												v191 = v218
												continue
											} else {
												break
											}
											break
										}
										v230 = v218
									}
								}
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v230)
								v237 = int32(0)
							}
						}
					}
					if v237 == int32(0) {
						v258 = v40
						return v258
					} else {
						if v42 == int32(0) {
							v258 = int32(0)
							return v258
						} else {
							v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
							F_wolfSSL_Free(m, v42)
							mBase = m.M
							v249 = m.ExcPending
							if v249 != 0 {
								return int32(0)
							} else {
								v258 = int32(0)
								return v258
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_BN_is_odd(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	v2 = int32(0)
	if l0 == v2 {
		v15 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v5 == int32(0) {
			v15 = v2
		} else {
			v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 2))))
			if v8 == int32(0) {
				v15 = v2
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
				v15 = v11 & int32(1)
			}
		}
	}
	return v15
}
func F_wolfSSL_BN_is_prime_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v5
	v13 = int32(-1)
	if l0 == v5 {
		v73 = v13
		v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
		m.G0 = v9 + int32(32)
		if v76 == int32(1) {
			v83 = v73
		} else {
			v83 = int32(0)
		}
		if v73 != int32(-1) {
			v86 = v83
		} else {
			v86 = v73
		}
		return v86
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v16 == int32(0) {
			v73 = v13
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			m.G0 = v9 + int32(32)
			if v76 == int32(1) {
				v83 = v73
			} else {
				v83 = int32(0)
			}
			if v73 != int32(-1) {
				v86 = v83
			} else {
				v86 = v73
			}
			return v86
		} else {
			v20 = v9 + int32(16)
			v23 = F_wc_InitRng(m, v20)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				if v23 == int32(0) {
					v62 = v20
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v68 = F_sp_prime_is_prime_ex(m, v65, l1, v9+int32(12), v62)
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						if v68 != 0 {
							v70 = int32(-1)
						} else {
							v70 = int32(1)
						}
						if v23 != 0 {
							v73 = v70
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							m.G0 = v9 + int32(32)
							if v76 == int32(1) {
								v83 = v73
							} else {
								v83 = int32(0)
							}
							if v73 != int32(-1) {
								v86 = v83
							} else {
								v86 = v73
							}
							return v86
						} else {
							v71 = F_wc_FreeRng(m, v62)
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								v73 = v70
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								m.G0 = v9 + int32(32)
								if v76 == int32(1) {
									v83 = v73
								} else {
									v83 = int32(0)
								}
								if v73 != int32(-1) {
									v86 = v83
								} else {
									v86 = v73
								}
								return v86
							}
						}
					}
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
					if v33 != 0 {
						v62 = int32(18995684)
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v68 = F_sp_prime_is_prime_ex(m, v65, l1, v9+int32(12), v62)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							if v68 != 0 {
								v70 = int32(-1)
							} else {
								v70 = int32(1)
							}
							if v23 != 0 {
								v73 = v70
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								m.G0 = v9 + int32(32)
								if v76 == int32(1) {
									v83 = v73
								} else {
									v83 = int32(0)
								}
								if v73 != int32(-1) {
									v86 = v83
								} else {
									v86 = v73
								}
								return v86
							} else {
								v71 = F_wc_FreeRng(m, v62)
								mBase = m.M
								v72 = m.ExcPending
								if v72 != 0 {
									return int32(0)
								} else {
									v73 = v70
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									m.G0 = v9 + int32(32)
									if v76 == int32(1) {
										v83 = v73
									} else {
										v83 = int32(0)
									}
									if v73 != int32(-1) {
										v86 = v83
									} else {
										v86 = v73
									}
									return v86
								}
							}
						}
					} else {
						v37 = F___pthread_mutex_lock(m, int32(18995844))
						mBase = m.M
						if v37 != 0 {
							v38 = int32(-106)
						} else {
							v38 = int32(0)
						}
						if v38 == int32(0) {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
							if v42 != 0 {
								v52 = F___pthread_mutex_unlock(m, int32(18995844))
								mBase = m.M
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
								if v56 == int32(0) {
									v73 = int32(-1)
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									m.G0 = v9 + int32(32)
									if v76 == int32(1) {
										v83 = v73
									} else {
										v83 = int32(0)
									}
									if v73 != int32(-1) {
										v86 = v83
									} else {
										v86 = v73
									}
									return v86
								} else {
									v62 = int32(18995684)
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v68 = F_sp_prime_is_prime_ex(m, v65, l1, v9+int32(12), v62)
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										return int32(0)
									} else {
										if v68 != 0 {
											v70 = int32(-1)
										} else {
											v70 = int32(1)
										}
										if v23 != 0 {
											v73 = v70
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
											m.G0 = v9 + int32(32)
											if v76 == int32(1) {
												v83 = v73
											} else {
												v83 = int32(0)
											}
											if v73 != int32(-1) {
												v86 = v83
											} else {
												v86 = v73
											}
											return v86
										} else {
											v71 = F_wc_FreeRng(m, v62)
											mBase = m.M
											v72 = m.ExcPending
											if v72 != 0 {
												return int32(0)
											} else {
												v73 = v70
												v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
												m.G0 = v9 + int32(32)
												if v76 == int32(1) {
													v83 = v73
												} else {
													v83 = int32(0)
												}
												if v73 != int32(-1) {
													v86 = v83
												} else {
													v86 = v73
												}
												return v86
											}
										}
									}
								}
							} else {
								v44 = F_wc_InitRng(m, int32(18995684))
								mBase = m.M
								v45 = m.ExcPending
								if v45 != 0 {
									return int32(0)
								} else {
									if v44 != 0 {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = int32(1)
									}
									v52 = F___pthread_mutex_unlock(m, int32(18995844))
									mBase = m.M
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
									if v56 == int32(0) {
										v73 = int32(-1)
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										m.G0 = v9 + int32(32)
										if v76 == int32(1) {
											v83 = v73
										} else {
											v83 = int32(0)
										}
										if v73 != int32(-1) {
											v86 = v83
										} else {
											v86 = v73
										}
										return v86
									} else {
										v62 = int32(18995684)
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v68 = F_sp_prime_is_prime_ex(m, v65, l1, v9+int32(12), v62)
										mBase = m.M
										v69 = m.ExcPending
										if v69 != 0 {
											return int32(0)
										} else {
											if v68 != 0 {
												v70 = int32(-1)
											} else {
												v70 = int32(1)
											}
											if v23 != 0 {
												v73 = v70
												v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
												m.G0 = v9 + int32(32)
												if v76 == int32(1) {
													v83 = v73
												} else {
													v83 = int32(0)
												}
												if v73 != int32(-1) {
													v86 = v83
												} else {
													v86 = v73
												}
												return v86
											} else {
												v71 = F_wc_FreeRng(m, v62)
												mBase = m.M
												v72 = m.ExcPending
												if v72 != 0 {
													return int32(0)
												} else {
													v73 = v70
													v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
													m.G0 = v9 + int32(32)
													if v76 == int32(1) {
														v83 = v73
													} else {
														v83 = int32(0)
													}
													if v73 != int32(-1) {
														v86 = v83
													} else {
														v86 = v73
													}
													return v86
												}
											}
										}
									}
								}
							}
						} else {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
							if v56 == int32(0) {
								v73 = int32(-1)
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								m.G0 = v9 + int32(32)
								if v76 == int32(1) {
									v83 = v73
								} else {
									v83 = int32(0)
								}
								if v73 != int32(-1) {
									v86 = v83
								} else {
									v86 = v73
								}
								return v86
							} else {
								v62 = int32(18995684)
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v68 = F_sp_prime_is_prime_ex(m, v65, l1, v9+int32(12), v62)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									if v68 != 0 {
										v70 = int32(-1)
									} else {
										v70 = int32(1)
									}
									if v23 != 0 {
										v73 = v70
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										m.G0 = v9 + int32(32)
										if v76 == int32(1) {
											v83 = v73
										} else {
											v83 = int32(0)
										}
										if v73 != int32(-1) {
											v86 = v83
										} else {
											v86 = v73
										}
										return v86
									} else {
										v71 = F_wc_FreeRng(m, v62)
										mBase = m.M
										v72 = m.ExcPending
										if v72 != 0 {
											return int32(0)
										} else {
											v73 = v70
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
											m.G0 = v9 + int32(32)
											if v76 == int32(1) {
												v83 = v73
											} else {
												v83 = int32(0)
											}
											if v73 != int32(-1) {
												v86 = v83
											} else {
												v86 = v73
											}
											return v86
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
func F_wolfSSL_BN_lshift(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v203, v203__h uint64
	_, _ = v203, v203__h
	var v205, v205__h uint64
	_, _ = v205, v205__h
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v227 int32
	_ = v227
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v304 int32
	_ = v304
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v331 int32
	_ = v331
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	v4 = int32(0)
	if l0 == v4 {
		v357 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v357
L2:
	;
	if l1 == int32(0) {
		v357 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v9 == int32(0) {
		v357 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l2 < int32(0) {
		v357 = v4
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v14 == int32(0) {
		v357 = v4
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v17 = int32(0)
	v28 = int32(-98)
	if l2 < v17 {
		v331 = v28
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v357 = base.B2i32(v352 == int32(0))
	goto L1
L8:
	;
	v352 = v331
	goto L7
L9:
	;
	if v14 == int32(0) {
		v331 = v28
		goto L8
	} else {
		goto L10
	}
L10:
	;
	if v9 == int32(0) {
		v331 = v28
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))))
	if v35 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2, 2))))
	if base.Ui32(v112<<(uint(int32(5))%32)) < base.Ui32(l2+v101) {
		v331 = v28
		goto L8
	} else {
		goto L28
	}
L13:
	;
	v101 = v17
	goto L12
L14:
	;
	goto L15
L15:
	;
	v50 = v35<<(uint(int32(2))%32) + v14 + int32(4)
	v51 = v35 << (uint(int32(5)) % 32)
	v55 = v35 + int32(1)
	goto L17
L16:
	;
	if base.Ui32(v61) <= base.Ui32(int32(65535)) {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v61 != 0 {
		goto L16
	} else {
		goto L19
	}
L18:
	;
	v101 = int32(0)
	goto L12
L19:
	;
	v67 = v55 - int32(1)
	if int32(2) <= v67 {
		v50 = v50 - int32(4)
		v51 = v51 - int32(32)
		v55 = v67
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v101 = v51 - base.I32_clz(v61)
	goto L12
L22:
	;
	goto L23
L23:
	;
	if v61 < int32(0) {
		v101 = v51
		goto L12
	} else {
		goto L24
	}
L24:
	;
	v81 = v51
	v83 = v61
	goto L25
L25:
	;
	v91 = int32(1)
	v92 = v81 - v91
	v94 = v83 << (uint(v91) % 32)
	if int32(0) <= v94 {
		v81 = v92
		v83 = v94
		goto L25
	} else {
		goto L27
	}
L26:
	;
	v101 = v92
	goto L12
L27:
	;
	goto L26
L28:
	;
	if v14 != v9 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v140 = v138 & int32(65535)
	if v140 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L30:
	;
	if base.Ui32(v112) < base.Ui32(v35) {
		v331 = v28
		goto L8
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	v138 = v136
	goto L29
L33:
	;
	if v35 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v132)
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 1))) = uint8(v134)
	v138 = v132
	goto L29
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(0)
	goto L34
L36:
	;
	goto L37
L37:
	;
	v123 = v35 << (uint(int32(2)) % 32)
	if v123 == int32(0) {
		goto L34
	} else {
		goto L38
	}
L38:
	;
	v126 = int32(8)
	base.MemoryCopy(m, v9+v126, v14+v126, v123)
	goto L34
L39:
	;
	v352 = int32(0)
	goto L7
L40:
	;
	goto L41
L41:
	;
	v147 = int32(base.Ui32(l2)>>(uint(int32(5))%32)) & int32(2047)
	if base.Ui32(v112) <= base.Ui32(v147+v140) {
		v331 = v28
		goto L8
	} else {
		goto L42
	}
L42:
	;
	v151 = l2 & int32(31)
	if v151 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v313 = v304 + v147
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v313)
	v315 = int32(0)
	v317 = v147 << (uint(int32(2)) % 32)
	if v317 == v315 {
		v331 = v315
		goto L8
	} else {
		goto L63
	}
L44:
	;
	v153 = v9 + int32(8)
	v155 = v140 - int32(1)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+v155<<(uint(int32(2))%32))), 0, 4)))
	v161 = int32(32) - v151
	v162 = int32(base.Ui32(v159) >> (uint(v161) % 32))
	if v155 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L46
L46:
	;
	if v147 == int32(0) {
		v304 = v138
		goto L43
	} else {
		goto L61
	}
L47:
	;
	v275 = v153 + v147<<(uint(int32(2))%32)
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4))) = v276 << (uint(v151) % 32)
	if v162 == int32(0) {
		v304 = v138
		goto L43
	} else {
		goto L60
	}
L48:
	;
	if base.Ui32(v138&int32(65535)) < base.Ui32(int32(5)) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v227 = int32(2)
	v237 = v217<<(uint(v227)%32) + v9 + int32(8)
	v238 = v217
	goto L57
L50:
	;
	v217 = v155
	goto L49
L51:
	;
	goto L52
L52:
	;
	v169 = int32(2)
	v179 = v155 & int32(-4)
	v183 = v140<<(uint(v169)%32) + v9 - int32(12)
	v188 = v179
	goto L53
L53:
	;
	v195 = int32(4)
	v197 = int32(0)
	base.Simd_p_fx246(m, v183, v161, v151, v147<<(uint(v169)%32)+v183+v195)
	v211 = v188 - v195
	if v211 != 0 {
		v183 = v183 - int32(16)
		v188 = v211
		goto L53
	} else {
		goto L55
	}
L54:
	;
	if v155 == v179 {
		goto L47
	} else {
		goto L56
	}
L55:
	;
	goto L54
L56:
	;
	v217 = v155 & int32(3)
	goto L49
L57:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	v252 = v237 - int32(4)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147<<(uint(v227)%32)+v237)), 0, 4))) = v249<<(uint(v151)%32) | int32(base.Ui32(v253)>>(uint(v161)%32))
	v258 = v238 - int32(1)
	if v258 != 0 {
		v237 = v252
		v238 = v258
		goto L57
	} else {
		goto L59
	}
L58:
	;
	goto L47
L59:
	;
	goto L58
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+v140<<(uint(int32(2))%32))), 0, 4))) = v162
	v304 = v138 + int32(1)
	goto L43
L61:
	;
	v290 = v140 << (uint(int32(2)) % 32)
	if v290 == int32(0) {
		v304 = v138
		goto L43
	} else {
		goto L62
	}
L62:
	;
	v294 = v9 + int32(8)
	base.MemoryCopy(m, v294+v147<<(uint(int32(2))%32), v294, v290)
	v304 = v138
	goto L43
L63:
	;
	base.MemoryFill(m, v9+int32(8), int32(0), v317)
	v331 = v315
	goto L8
}
func F_wolfSSL_BN_mod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	v5 = int32(0)
	if l0 == v5 {
		v58 = v5
	} else {
		if l1 == int32(0) {
			v58 = v5
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v10 == int32(0) {
				v58 = v5
			} else {
				if l2 == int32(0) {
					v58 = v5
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					if v15 == int32(0) {
						v58 = v5
					} else {
						v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						if v18 == int32(0) {
							v58 = v5
						} else {
							v23 = int32(-98)
							if v15 == int32(0) {
								v48 = v23
								v52 = v48
							} else {
								if v18 == int32(0) {
									v48 = v23
									v52 = v48
								} else {
									if v10 == int32(0) {
										v48 = v23
										v52 = v48
									} else {
										v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
										if v18 == v10 {
											if base.Ui32(int32(512)) < base.Ui32(v30) {
												v48 = v23
											} else {
												v47 = F__sp_mod(m, v15, v18, v10)
												mBase = m.M
												v48 = v47
											}
											v52 = v48
										} else {
											if base.Ui32(int32(512)) < base.Ui32(v30) {
												if base.Ui32(int32(512)) < base.Ui32(v30) {
													v48 = v23
												} else {
													v47 = F__sp_mod(m, v15, v18, v10)
													mBase = m.M
													v48 = v47
												}
												v52 = v48
											} else {
												v35 = F_sp_div_2(m, v15, v18, int32(0), v10)
												mBase = m.M
												if v35 != 0 {
													v48 = v35
													v52 = v48
												} else {
													v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
													if v36 == int32(0) {
														v52 = int32(0)
													} else {
														v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))))
														v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 1))))
														if v41 == v42 {
															v48 = int32(0)
															v52 = v48
														} else {
															v44 = F_sp_add(m, v10, v18, v10)
															mBase = m.M
															v52 = v44
														}
													}
												}
											}
										}
									}
								}
							}
							v58 = base.B2i32(v52 == int32(0))
						}
					}
				}
			}
		}
	}
	return v58
}
func F_wolfSSL_BN_num_bytes(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	v2 = int32(0)
	if l0 == v2 {
		v70 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v70
L2:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v5 == int32(0) {
		v70 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v8 = int32(0)
	if v5 == v8 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v70 = v68
	goto L1
L5:
	;
	v68 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 2))))
	if v14 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v68 = (v58 + int32(7)) >> (uint(int32(3)) % 32)
	goto L4
L9:
	;
	v58 = v8
	goto L8
L10:
	;
	goto L11
L11:
	;
	v26 = v14<<(uint(int32(2))%32) + v5 + int32(4)
	v28 = v14 << (uint(int32(5)) % 32)
	v29 = v14 + int32(1)
	goto L13
L12:
	;
	if base.Ui32(v30) <= base.Ui32(int32(65535)) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if v30 != 0 {
		goto L12
	} else {
		goto L15
	}
L14:
	;
	v58 = int32(0)
	goto L8
L15:
	;
	v36 = v29 - int32(1)
	if int32(2) <= v36 {
		v26 = v26 - int32(4)
		v28 = v28 - int32(32)
		v29 = v36
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v58 = v28 - base.I32_clz(v30)
	goto L8
L18:
	;
	goto L19
L19:
	;
	if v30 < int32(0) {
		v58 = v28
		goto L8
	} else {
		goto L20
	}
L20:
	;
	v47 = v30
	v48 = v28
	goto L21
L21:
	;
	v50 = int32(1)
	v51 = v48 - v50
	v53 = v47 << (uint(v50) % 32)
	if int32(0) <= v53 {
		v47 = v53
		v48 = v51
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v58 = v51
	goto L8
L23:
	;
	goto L22
}
func F_wolfSSL_BN_to_ASN1_INTEGER(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v298 int32
	_ = v298
	var v308 int32
	_ = v308
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v467 int32
	_ = v467
	var v477 int32
	_ = v477
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v507 int32
	_ = v507
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v529 int32
	_ = v529
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v551 int32
	_ = v551
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v604 int32
	_ = v604
	var v610 int32
	_ = v610
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v642 int32
	_ = v642
	var v659 int32
	_ = v659
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v686 int32
	_ = v686
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v702 int32
	_ = v702
	var v707 int32
	_ = v707
	var v713 int32
	_ = v713
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v730 int32
	_ = v730
	var v732 int32
	_ = v732
	var v739 int32
	_ = v739
	var v745 int32
	_ = v745
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v777 int32
	_ = v777
	var v782 int32
	_ = v782
	var v793 int32
	_ = v793
	var v804 int32
	_ = v804
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	v3 = int32(0)
	v10, v10__h = 0x0, 0x0
	if l0 == v3 {
		v855 = v3
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4))) = v487 + v561
	return v35
L2:
	;
	return v855
L3:
	;
	if l1 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v17 = F_wolfSSL_Malloc(m, int32(44))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v35 = l1
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4))) = int32(2)
	v38 = int32(1)
	v39 = int32(0)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v40 == v39 {
		v185 = v38
		v188 = v39
		goto L10
	} else {
		goto L11
	}
L7:
	;
	return int32(0)
L8:
	;
	if v17 == int32(0) {
		v855 = v3
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v23, v23__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v17, int32(16), v23, v23__h)
	v26 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v26
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v17, v26, v10, v10__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = v17
	v35 = v17
	goto L6
L10:
	;
	v190 = int32(0)
	v197 = base.B2i32(v188&int32(7) == v190) & base.B2i32(v190 < v188)
	if v197 != 0 {
		goto L61
	} else {
		goto L62
	}
L11:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 1))))
	if v43 != int32(1) {
		v57 = v40
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v59 = int32(0)
	if v57 == v59 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	if v46 == int32(0) {
		v57 = v40
		goto L12
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4))) = int32(258)
	v51 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 1))) = uint8(v51)
	v53 = int32(0)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v54 == v53 {
		v185 = v38
		v188 = v53
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v57 = v54
	goto L12
L16:
	;
	if base.Ui32(v119) <= base.Ui32(int32(1)) {
		goto L36
	} else {
		goto L37
	}
L17:
	;
	v119 = int32(0)
	goto L16
L18:
	;
	goto L19
L19:
	;
	v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
	if v65 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v119 = (v109 + int32(7)) >> (uint(int32(3)) % 32)
	goto L16
L21:
	;
	v109 = v59
	goto L20
L22:
	;
	goto L23
L23:
	;
	v77 = v65<<(uint(int32(2))%32) + v57 + int32(4)
	v79 = v65 << (uint(int32(5)) % 32)
	v80 = v65 + int32(1)
	goto L25
L24:
	;
	if base.Ui32(v81) <= base.Ui32(int32(65535)) {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if v81 != 0 {
		goto L24
	} else {
		goto L27
	}
L26:
	;
	v109 = int32(0)
	goto L20
L27:
	;
	v87 = v80 - int32(1)
	if int32(2) <= v87 {
		v77 = v77 - int32(4)
		v79 = v79 - int32(32)
		v80 = v87
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v109 = v79 - base.I32_clz(v81)
	goto L20
L30:
	;
	goto L31
L31:
	;
	if v81 < int32(0) {
		v109 = v79
		goto L20
	} else {
		goto L32
	}
L32:
	;
	v98 = v81
	v99 = v79
	goto L33
L33:
	;
	v101 = int32(1)
	v102 = v99 - v101
	v104 = v98 << (uint(v101) % 32)
	if int32(0) <= v104 {
		v98 = v104
		v99 = v102
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v109 = v102
	goto L20
L35:
	;
	goto L34
L36:
	;
	v122 = int32(1)
	goto L38
L37:
	;
	v122 = v119
	goto L38
L38:
	;
	v123 = int32(0)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v124 == v123 {
		v185 = v122
		v188 = v123
		goto L10
	} else {
		goto L39
	}
L39:
	;
	if v124 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v185 = v122
	v188 = v184
	goto L10
L41:
	;
	v184 = int32(0)
	goto L40
L42:
	;
	goto L43
L43:
	;
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 2))))
	if v133 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v184 = int32(0)
	goto L40
L45:
	;
	goto L46
L46:
	;
	v146 = v133<<(uint(int32(2))%32) + v124 + int32(4)
	v148 = v133 << (uint(int32(5)) % 32)
	v149 = v133 + int32(1)
	goto L48
L47:
	;
	if base.Ui32(v150) <= base.Ui32(int32(65535)) {
		goto L52
	} else {
		goto L53
	}
L48:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	if v150 != 0 {
		goto L47
	} else {
		goto L50
	}
L49:
	;
	v184 = int32(0)
	goto L40
L50:
	;
	v156 = v149 - int32(1)
	if int32(2) <= v156 {
		v146 = v146 - int32(4)
		v148 = v148 - int32(32)
		v149 = v156
		goto L48
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	v184 = v148 - base.I32_clz(v150)
	goto L40
L53:
	;
	goto L54
L54:
	;
	if int32(0) <= v150 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v167 = v150
	v168 = v148
	goto L58
L56:
	;
	v178 = v148
	goto L57
L57:
	;
	v184 = v178
	goto L40
L58:
	;
	v170 = int32(1)
	v171 = v168 - v170
	v173 = v167 << (uint(v170) % 32)
	if int32(0) <= v173 {
		v167 = v173
		v168 = v171
		goto L58
	} else {
		goto L60
	}
L59:
	;
	v178 = v171
	goto L57
L60:
	;
	goto L59
L61:
	;
	v198 = int32(128)
	goto L63
L62:
	;
	v198 = v190
	goto L63
L63:
	;
	goto L71
L64:
	;
	v319 = v318 + v185
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 1))))
	if v320&int32(1) == int32(0) {
		goto L95
	} else {
		goto L96
	}
L65:
	;
	v318 = v308
	goto L64
L66:
	;
	v308 = v298 + int32(2)
	goto L65
L69:
	;
	if int32(0) <= v206 {
		v308 = int32(2)
		goto L65
	} else {
		goto L92
	}
L70:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v209) {
		v245 = int32(4)
		goto L76
	} else {
		goto L77
	}
L71:
	;
	v206 = base.I32_extend8_s(v198)
	v209 = v185 + int32(base.Ui32(v198)>>(uint(int32(7))%32))
	if base.Ui32(v209) < base.Ui32(int32(128)) {
		goto L69
	} else {
		goto L74
	}
L74:
	;
	goto L70
L76:
	;
	goto L83
L77:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v209) {
		v245 = int32(3)
		goto L76
	} else {
		goto L78
	}
L78:
	;
	if base.Ui32(v209) < base.Ui32(int32(256)) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v244 = int32(1)
	goto L81
L80:
	;
	v244 = int32(2)
	goto L81
L81:
	;
	v245 = v244
	goto L76
L83:
	;
	goto L84
L84:
	;
	if int32(0) <= v206 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v318 = v245 + int32(2)
	goto L64
L90:
	;
	goto L91
L91:
	;
	v298 = v245 + int32(1)
	goto L66
L92:
	;
	v298 = int32(1)
	goto L66
L94:
	;
	if v335&int32(1) != 0 {
		v355 = int32(0)
		goto L101
	} else {
		goto L102
	}
L95:
	;
	v334 = v35
	v335 = v320
	goto L94
L96:
	;
	goto L97
L97:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
	if v319 <= v325 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v334 = v35
	v335 = v320
	goto L94
L99:
	;
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4))) = int32(20)
	v330 = v320 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 1))) = uint8(v330)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))) = v35
	v334 = v332
	v335 = v330
	goto L94
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4))) = int32(0)
	if v35 == v334 {
		goto L106
	} else {
		goto L107
	}
L102:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
	if v319 <= v340 {
		v355 = int32(0)
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v343 = F_wolfSSL_Malloc(m, v319)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L7
	} else {
		goto L104
	}
L104:
	;
	if v343 == int32(0) {
		v355 = int32(1)
		goto L101
	} else {
		goto L105
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4))) = v319
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))) = v343
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 1))))
	v351 = v349 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 1))) = uint8(v351)
	v355 = int32(0)
	goto L101
L106:
	;
	if v355 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L107:
	;
	if v334 == int32(0) {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	F_wolfSSL_Free(m, v334)
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L7
	} else {
		goto L109
	}
L109:
	;
	goto L106
L110:
	;
	if v197 != 0 {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	goto L112
L112:
	;
	v838 = int32(0)
	if l1 == v35 {
		v855 = v838
		goto L2
	} else {
		goto L224
	}
L113:
	;
	v367 = int32(128)
	goto L115
L114:
	;
	v367 = int32(0)
	goto L115
L115:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	v369 = int32(0)
	if v368 == v369 {
		goto L123
	} else {
		goto L124
	}
L116:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	v489 = v487 + v488
	if v188 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L117:
	;
	v487 = v477
	goto L116
L118:
	;
	v477 = v467 + int32(2)
	goto L117
L119:
	;
	v462 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368+v458)), 0, 1))) = uint8(v462)
	v467 = v457
	goto L118
L120:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 1))) = uint8(v392)
	if int32(0) <= v389 {
		v477 = v383
		goto L117
	} else {
		goto L145
	}
L121:
	;
	if int32(0) <= v375 {
		v477 = int32(2)
		goto L117
	} else {
		goto L144
	}
L122:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v397) {
		v414 = int32(4)
		goto L128
	} else {
		goto L129
	}
L123:
	;
	v375 = base.I32_extend8_s(v367)
	v378 = v185 + int32(base.Ui32(v367)>>(uint(int32(7))%32))
	if base.Ui32(v378) < base.Ui32(int32(128)) {
		goto L121
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v383 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 1))) = uint8(v383)
	v386 = int32(1)
	v388 = v368 + v386
	v389 = base.I32_extend8_s(v367)
	v392 = v185 + int32(base.Ui32(v367)>>(uint(int32(7))%32))
	if base.Ui32(v392) <= base.Ui32(int32(127)) {
		goto L120
	} else {
		goto L127
	}
L126:
	;
	v397 = v378
	v401 = v369
	v402 = base.B2i32(int32(0) <= v375)
	goto L122
L127:
	;
	v397 = v392
	v401 = v388
	v402 = base.B2i32(int32(0) <= v389)
	goto L122
L128:
	;
	if v368 != 0 {
		goto L134
	} else {
		goto L135
	}
L129:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v397) {
		v414 = int32(3)
		goto L128
	} else {
		goto L130
	}
L130:
	;
	if base.Ui32(v397) < base.Ui32(int32(256)) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v413 = int32(1)
	goto L133
L132:
	;
	v413 = int32(2)
	goto L133
L133:
	;
	v414 = v413
	goto L128
L134:
	;
	v416 = v414 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))) = uint8(v416)
	v420 = v414
	v422 = int32(1)
	goto L137
L135:
	;
	goto L136
L136:
	;
	if v402 != 0 {
		goto L141
	} else {
		goto L142
	}
L137:
	;
	v427 = int32(255)
	v433 = int32(base.Ui32(v397) >> (uint(v420&v427<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v401)), 0, 1))) = uint8(v433)
	v435 = int32(1)
	v436 = v422 + v435
	v438 = v420 - v435
	if v438&v427 != 0 {
		v420 = v438
		v422 = v436
		goto L137
	} else {
		goto L139
	}
L138:
	;
	v442 = v422 + int32(2)
	if v402 != 0 {
		v477 = v442
		goto L117
	} else {
		goto L140
	}
L139:
	;
	goto L138
L140:
	;
	v457 = v436
	v458 = v442
	goto L119
L141:
	;
	v487 = v414 + int32(2)
	goto L116
L142:
	;
	goto L143
L143:
	;
	v467 = v414 + int32(1)
	goto L118
L144:
	;
	v467 = int32(1)
	goto L118
L145:
	;
	v457 = v386
	v458 = v383
	goto L119
L146:
	;
	v492 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 1))) = uint8(v492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4))) = v185 + v487
	return v35
L147:
	;
	goto L148
L148:
	;
	v497 = int32(-1)
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v498 == int32(0) {
		v829 = v497
		goto L149
	} else {
		goto L150
	}
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4))) = v829 + v487
	goto L112
L150:
	;
	v501 = int32(0)
	if v498 == v501 {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	if v488 != 0 {
		goto L171
	} else {
		goto L172
	}
L152:
	;
	v561 = int32(0)
	goto L151
L153:
	;
	goto L154
L154:
	;
	v507 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 2))))
	if v507 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v561 = (v551 + int32(7)) >> (uint(int32(3)) % 32)
	goto L151
L156:
	;
	v551 = v501
	goto L155
L157:
	;
	goto L158
L158:
	;
	v519 = v507<<(uint(int32(2))%32) + v498 + int32(4)
	v521 = v507 << (uint(int32(5)) % 32)
	v522 = v507 + int32(1)
	goto L160
L159:
	;
	if base.Ui32(v523) <= base.Ui32(int32(65535)) {
		goto L164
	} else {
		goto L165
	}
L160:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 4)))
	if v523 != 0 {
		goto L159
	} else {
		goto L162
	}
L161:
	;
	v551 = int32(0)
	goto L155
L162:
	;
	v529 = v522 - int32(1)
	if int32(2) <= v529 {
		v519 = v519 - int32(4)
		v521 = v521 - int32(32)
		v522 = v529
		goto L160
	} else {
		goto L163
	}
L163:
	;
	goto L161
L164:
	;
	v551 = v521 - base.I32_clz(v523)
	goto L155
L165:
	;
	goto L166
L166:
	;
	if v523 < int32(0) {
		v551 = v521
		goto L155
	} else {
		goto L167
	}
L167:
	;
	v540 = v523
	v541 = v521
	goto L168
L168:
	;
	v543 = int32(1)
	v544 = v541 - v543
	v546 = v540 << (uint(v543) % 32)
	if int32(0) <= v546 {
		v540 = v546
		v541 = v544
		goto L168
	} else {
		goto L170
	}
L169:
	;
	v551 = v544
	goto L155
L170:
	;
	goto L169
L171:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v563 = int32(0)
	v575 = int32(-98)
	if v562 == v563 {
		v804 = v575
		goto L175
	} else {
		goto L176
	}
L172:
	;
	goto L173
L173:
	;
	if int32(0) <= v561 {
		goto L1
	} else {
		goto L223
	}
L174:
	;
	if v826 != 0 {
		v829 = v497
		goto L149
	} else {
		goto L222
	}
L175:
	;
	v826 = v804
	goto L174
L176:
	;
	v578 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 2))))
	if v578 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	if v489 == int32(0) {
		v804 = v575
		goto L175
	} else {
		goto L193
	}
L178:
	;
	v642 = v563
	goto L177
L179:
	;
	goto L180
L180:
	;
	v592 = v578 << (uint(int32(5)) % 32)
	v593 = v578 + int32(1)
	v594 = v578<<(uint(int32(2))%32) + v562 + int32(4)
	goto L182
L181:
	;
	if base.Ui32(v604) <= base.Ui32(int32(65535)) {
		goto L186
	} else {
		goto L187
	}
L182:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 4)))
	if v604 != 0 {
		goto L181
	} else {
		goto L184
	}
L183:
	;
	v642 = int32(0)
	goto L177
L184:
	;
	v610 = v593 - int32(1)
	if int32(2) <= v610 {
		v592 = v592 - int32(32)
		v593 = v610
		v594 = v594 - int32(4)
		goto L182
	} else {
		goto L185
	}
L185:
	;
	goto L183
L186:
	;
	v642 = v592 - base.I32_clz(v604)
	goto L177
L187:
	;
	goto L188
L188:
	;
	if v604 < int32(0) {
		v642 = v592
		goto L177
	} else {
		goto L189
	}
L189:
	;
	v622 = v592
	v625 = v604
	goto L190
L190:
	;
	v634 = int32(1)
	v635 = v622 - v634
	v637 = v625 << (uint(v634) % 32)
	if int32(0) <= v637 {
		v622 = v635
		v625 = v637
		goto L190
	} else {
		goto L192
	}
L191:
	;
	v642 = v635
	goto L177
L192:
	;
	goto L191
L193:
	;
	v659 = (v642 + int32(7)) >> (uint(int32(3)) % 32)
	if v659 < int32(0) {
		v804 = v575
		goto L175
	} else {
		goto L194
	}
L194:
	;
	if v659 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L195:
	;
	v793 = int32(0)
	if v782 == v793 {
		v804 = v793
		goto L175
	} else {
		goto L221
	}
L196:
	;
	if v659 != 0 {
		v782 = v659
		goto L195
	} else {
		goto L220
	}
L197:
	;
	if v578 == int32(0) {
		goto L196
	} else {
		goto L198
	}
L198:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489+v659-int32(1))), 0, 1))) = uint8(v670)
	v673 = int32(base.Ui32(v670) >> (uint(int32(8)) % 32))
	v674 = int32(2)
	v677 = int32(base.Ui32(v659+v674) >> (uint(v674) % 32))
	if v677 != 0 {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	v769 = int32(-98)
	if v759 != 0 {
		goto L214
	} else {
		goto L215
	}
L200:
	;
	v686 = int32(0)
	v690 = v686
	v692 = v673
	v693 = v670
	v694 = v686
	v696 = int32(-1)
	v697 = v489 - int32(5)
	goto L203
L201:
	;
	v745 = v673
	goto L202
L202:
	;
	v759 = v745
	v761 = v677
	goto L199
L203:
	;
	v702 = v659 + v697
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702+int32(3))), 0, 1))) = uint8(v692)
	v707 = int32(base.Ui32(v693) >> (uint(int32(16)) % 32))
	if v690 == v659-int32(2) {
		v759 = v707
		v761 = v694
		goto L199
	} else {
		goto L205
	}
L204:
	;
	v745 = v739
	goto L202
L205:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702+int32(2))), 0, 1))) = uint8(v707)
	v713 = int32(base.Ui32(v693) >> (uint(int32(24)) % 32))
	if base.Ui32(v659+v696) < base.Ui32(int32(3)) {
		v759 = v713
		v761 = v694
		goto L199
	} else {
		goto L206
	}
L206:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702+int32(1))), 0, 1))) = uint8(v713)
	if v690 == v659-int32(4) {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v759 = int32(0)
	v761 = v694
	goto L199
L208:
	;
	goto L209
L209:
	;
	v723 = v694 + int32(1)
	v724 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 2))))
	if base.Ui32(v724) <= base.Ui32(v723) {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v782 = v659 - v690 - int32(4)
	goto L195
L211:
	;
	goto L212
L212:
	;
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690+(v562+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 1))) = uint8(v730)
	v732 = int32(4)
	v739 = int32(base.Ui32(v730) >> (uint(int32(8)) % 32))
	if v723 != v677 {
		v690 = v690 + v732
		v692 = v739
		v693 = v730
		v694 = v723
		v696 = v696 - v732
		v697 = v697 - v732
		goto L203
	} else {
		goto L213
	}
L213:
	;
	goto L204
L214:
	;
	v772 = v769
	goto L216
L215:
	;
	v772 = int32(0)
	goto L216
L216:
	;
	v773 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 2))))
	if base.Ui32(v761) < base.Ui32(v773-int32(1)) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v777 = v769
	goto L219
L218:
	;
	v777 = v772
	goto L219
L219:
	;
	v826 = v777
	goto L174
L220:
	;
	v826 = int32(0)
	goto L174
L221:
	;
	base.MemoryFill(m, v489, int32(0), v782)
	v804 = v793
	goto L175
L222:
	;
	goto L173
L223:
	;
	v829 = v561
	goto L149
L224:
	;
	v840 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 1))))
	if v840&int32(1) == int32(0) {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	F_wolfSSL_Free(m, v35)
	mBase = m.M
	v852 = m.ExcPending
	if v852 != 0 {
		goto L7
	} else {
		goto L229
	}
L226:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	if v845 == int32(0) {
		goto L225
	} else {
		goto L227
	}
L227:
	;
	F_wolfSSL_Free(m, v845)
	mBase = m.M
	v849 = m.ExcPending
	if v849 != 0 {
		goto L7
	} else {
		goto L228
	}
L228:
	;
	goto L225
L229:
	;
	v855 = v838
	goto L2
}
func F_wolfSSL_BN_ucmp(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v280 int32
	_ = v280
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v8 = v6
	goto L3
L2:
	;
	v8 = int32(0)
	goto L3
L3:
	;
	v10 = base.B2i32(v8 == int32(0))
	if l0 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v8 == int32(0) {
		v328 = int32(1)
		goto L10
	} else {
		goto L11
	}
L5:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v11 != 0 {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	return v10 - int32(1)
L8:
	;
	goto L7
L9:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	F_wolfSSL_Free(m, v101)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L13
	} else {
		goto L134
	}
L10:
	;
	return v328
L11:
	;
	v17 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if l1 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L13:
	;
	return int32(0)
L14:
	;
	if v17 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v21 = int32(0)
	base.MemoryFill(m, v17, v21, int32(2068))
	v25 = v17 + int32(8)
	if v25 == v21 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L17
L17:
	;
	v92 = int32(0)
	goto L12
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v25
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v40 != 0 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	goto L18
L20:
	;
	goto L21
L21:
	;
	v29 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))) = uint16(v29)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v29
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))) = uint8(v29)
	v35 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2, 2))) = uint16(v35)
	goto L18
L22:
	;
	v41 = int32(0)
	v50 = base.B2i32(v40 == v41) | base.B2i32(v25 == v41)
	if v50 != 0 {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	goto L24
L24:
	;
	F_wolfSSL_Free(m, v17)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L13
	} else {
		goto L46
	}
L25:
	;
	goto L24
L26:
	;
	if v78 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L27:
	;
	v51 = int32(-98)
	goto L29
L28:
	;
	v51 = v41
	goto L29
L29:
	;
	v53 = base.B2i32(v40 == v25)
	if v40 == v25 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v54 = v51
	goto L32
L31:
	;
	v54 = int32(-98)
	goto L32
L32:
	;
	if v40 == v25 {
		v78 = v54
		goto L33
	} else {
		goto L34
	}
L33:
	;
	goto L26
L34:
	;
	if v50 != 0 {
		v78 = v54
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2, 2))))
	if base.Ui32(v57) < base.Ui32(v56) {
		v78 = int32(-98)
		goto L33
	} else {
		goto L36
	}
L36:
	;
	if v56 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))) = uint16(v73)
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))) = uint8(v75)
	v78 = int32(0)
	goto L33
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = int32(0)
	goto L37
L39:
	;
	goto L40
L40:
	;
	v64 = v56 << (uint(int32(2)) % 32)
	if v64 == int32(0) {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	base.MemoryCopy(m, v17+int32(16), v40+int32(8), v64)
	goto L37
L42:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v82
	v92 = v17
	goto L12
L43:
	;
	goto L44
L44:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	goto L25
L46:
	;
	goto L17
L47:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v186
	if v92 == int32(0) {
		goto L9
	} else {
		goto L82
	}
L48:
	;
	if v92 == int32(0) {
		v328 = int32(-1)
		goto L10
	} else {
		goto L80
	}
L49:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v97 == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v101 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L13
	} else {
		goto L51
	}
L51:
	;
	if v101 == int32(0) {
		goto L48
	} else {
		goto L52
	}
L52:
	;
	v105 = int32(0)
	base.MemoryFill(m, v101, v105, int32(2068))
	v109 = v101 + int32(8)
	if v109 == v105 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(4))), 0, 4))) = v109
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v126 != 0 {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	goto L53
L55:
	;
	goto L56
L56:
	;
	v113 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))) = uint16(v113)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4))) = v113
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))) = uint8(v113)
	v119 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2, 2))) = uint16(v119)
	goto L53
L57:
	;
	v127 = int32(0)
	v136 = base.B2i32(v126 == v127) | base.B2i32(v109 == v127)
	if v136 != 0 {
		goto L62
	} else {
		goto L63
	}
L58:
	;
	goto L59
L59:
	;
	F_wolfSSL_Free(m, v101)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L13
	} else {
		goto L79
	}
L60:
	;
	goto L59
L61:
	;
	if v164 == int32(0) {
		goto L47
	} else {
		goto L77
	}
L62:
	;
	v137 = int32(-98)
	goto L64
L63:
	;
	v137 = v127
	goto L64
L64:
	;
	v139 = base.B2i32(v126 == v109)
	if v126 == v109 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v140 = v137
	goto L67
L66:
	;
	v140 = int32(-98)
	goto L67
L67:
	;
	if v126 == v109 {
		v164 = v140
		goto L68
	} else {
		goto L69
	}
L68:
	;
	goto L61
L69:
	;
	if v136 != 0 {
		v164 = v140
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 2))))
	v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2, 2))))
	if base.Ui32(v143) < base.Ui32(v142) {
		v164 = int32(-98)
		goto L68
	} else {
		goto L71
	}
L71:
	;
	if v142 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))) = uint16(v159)
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))) = uint8(v161)
	v164 = int32(0)
	goto L68
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4))) = int32(0)
	goto L72
L74:
	;
	goto L75
L75:
	;
	v150 = v142 << (uint(int32(2)) % 32)
	if v150 == int32(0) {
		goto L72
	} else {
		goto L76
	}
L76:
	;
	base.MemoryCopy(m, v101+int32(16), v126+int32(8), v150)
	goto L72
L77:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(4))), 0, 4)))
	goto L60
L79:
	;
	goto L48
L80:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	F_wolfSSL_Free(m, v92)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L13
	} else {
		goto L81
	}
L81:
	;
	return int32(-1)
L82:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(4))), 0, 4)))
	if v192 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(4))), 0, 4)))
	if v205 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L84:
	;
	v202 = int32(0)
	goto L83
L85:
	;
	goto L86
L86:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 1))))
	if v196 != int32(1) {
		v202 = v192
		goto L83
	} else {
		goto L87
	}
L87:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(4))), 0, 4)))
	v202 = v201
	goto L83
L88:
	;
	F_wolfSSL_Free(m, v92)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L13
	} else {
		goto L132
	}
L89:
	;
	if v202 != 0 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	goto L91
L91:
	;
	if v202 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L92:
	;
	v210 = int32(-1)
	goto L94
L93:
	;
	v210 = int32(0)
	goto L94
L94:
	;
	v317 = v210
	goto L88
L95:
	;
	v317 = v315
	goto L88
L96:
	;
	v315 = int32(1)
	goto L95
L97:
	;
	goto L98
L98:
	;
	if v205 == v202 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	if v303 == int32(1) {
		goto L125
	} else {
		goto L126
	}
L100:
	;
	v303 = int32(0)
	goto L99
L101:
	;
	goto L102
L102:
	;
	v223 = int32(-1)
	if v205 == int32(0) {
		v292 = v223
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v303 = v292
	goto L99
L104:
	;
	if v202 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v303 = int32(1)
	goto L99
L106:
	;
	goto L107
L107:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 1))))
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 1))))
	if base.Ui32(v230) < base.Ui32(v229) {
		v292 = v223
		goto L103
	} else {
		goto L108
	}
L108:
	;
	v232 = int32(1)
	if base.Ui32(v229) < base.Ui32(v230) {
		v292 = v232
		goto L103
	} else {
		goto L109
	}
L109:
	;
	v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 2))))
	v235 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 2))))
	if base.Ui32(v235) < base.Ui32(v234) {
		v280 = v232
		goto L110
	} else {
		goto L111
	}
L110:
	;
	if v229 == int32(1) {
		goto L122
	} else {
		goto L123
	}
L111:
	;
	if base.Ui32(v234) < base.Ui32(v235) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v280 = int32(-1)
	goto L110
L113:
	;
	v238 = int32(0)
	if v234 == v238 {
		v280 = v238
		goto L110
	} else {
		goto L114
	}
L114:
	;
	v246 = v234<<(uint(int32(2))%32) + int32(4)
	v249 = v205 + v246
	v250 = v202 + v246
	v255 = v234 + int32(1)
	goto L115
L115:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	if base.Ui32(v257) < base.Ui32(v256) {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	v280 = v238
	goto L110
L117:
	;
	v280 = int32(1)
	goto L110
L118:
	;
	goto L119
L119:
	;
	if base.Ui32(v256) < base.Ui32(v257) {
		goto L112
	} else {
		goto L120
	}
L120:
	;
	v261 = int32(4)
	v266 = v255 - int32(1)
	if int32(2) <= v266 {
		v249 = v249 - v261
		v250 = v250 - v261
		v255 = v266
		goto L115
	} else {
		goto L121
	}
L121:
	;
	goto L116
L122:
	;
	v288 = int32(0) - v280
	goto L124
L123:
	;
	v288 = v280
	goto L124
L124:
	;
	v292 = v288
	goto L103
L125:
	;
	v306 = int32(1)
	goto L127
L126:
	;
	v306 = int32(-1)
	goto L127
L127:
	;
	if v303 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v308 = v306
	goto L130
L129:
	;
	v308 = int32(0)
	goto L130
L130:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(4))), 0, 4)))
	if v311 == int32(0) {
		v317 = v308
		goto L88
	} else {
		goto L131
	}
L131:
	;
	v315 = v308
	goto L95
L132:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(4))), 0, 4)))
	F_wolfSSL_Free(m, v101)
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L13
	} else {
		goto L133
	}
L133:
	;
	v328 = v317
	goto L10
L134:
	;
	return int32(-1)
}
