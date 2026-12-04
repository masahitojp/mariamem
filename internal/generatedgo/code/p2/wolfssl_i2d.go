package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_i2d_ECPKParameters(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v3
	v15 = int32(-1)
	if l0 == v3 {
		v213 = v15
		m.G0 = v9 + int32(16)
		return v213
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if base.B2i32(base.Ui32(v18+int32(1)) < base.Ui32(int32(6))) == int32(0) {
			v213 = v15
			m.G0 = v9 + int32(16)
			return v213
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v25 < int32(0) {
				v213 = v15
				m.G0 = v9 + int32(16)
				return v213
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v30 = v9 + int32(12)
				v32 = v9 + int32(8)
				if v28 <= int32(2131000839) {
					if v28 == int32(0) {
						v60 = int32(-173)
					} else {
						if v28 != int32(1229554967) {
							if v28 != int32(1246332183) {
								v60 = int32(-174)
							} else {
								v53 = int32(18537492)
								if v32 != 0 {
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 40, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v54
								} else {
								}
								if v30 != 0 {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 36, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v56
								} else {
								}
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
								v60 = v58
							}
						} else {
							v53 = int32(18537544)
							if v32 != 0 {
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 40, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v54
							} else {
							}
							if v30 != 0 {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 36, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v56
							} else {
							}
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
							v60 = v58
						}
					}
				} else {
					switch v28 - int32(2131000840) {
					case 0:
						v53 = int32(18537648)
						if v32 != 0 {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v54
						} else {
						}
						if v30 != 0 {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 36, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v56
						} else {
						}
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
						v60 = v58
					case 1:
						v53 = int32(18537596)
						if v32 != 0 {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v54
						} else {
						}
						if v30 != 0 {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 36, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v56
						} else {
						}
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
						v60 = v58
					case 2:
						v53 = int32(18537440)
						if v32 != 0 {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v54
						} else {
						}
						if v30 != 0 {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 36, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v56
						} else {
						}
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
						v60 = v58
					default:
						v60 = int32(-174)
					}
				}
				if v60 < int32(0) {
					v213 = v15
					m.G0 = v9 + int32(16)
					return v213
				} else {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
					if base.Ui32(v63) < base.Ui32(int32(128)) {
						v122 = int32(1)
					} else {
						if base.Ui32(int32(16777215)) < base.Ui32(v63) {
							v94 = int32(4)
						} else {
							if base.Ui32(int32(65535)) < base.Ui32(v63) {
								v94 = int32(3)
							} else {
								if base.Ui32(v63) < base.Ui32(int32(256)) {
									v93 = int32(1)
								} else {
									v93 = int32(2)
								}
								v94 = v93
							}
						}
						v122 = v94 + int32(1)
					}
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
					v128 = v122 + int32(1) + v127
					if l1 != 0 {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v129 != 0 {
							v137 = v129
							v138 = v127
							v139 = int32(0)
							if v137 == v139 {
								v144 = int32(1)
								if base.Ui32(v138) < base.Ui32(int32(128)) {
									v196 = v144
								} else {
									v155 = v144
									v156 = v139
									if base.Ui32(int32(16777215)) < base.Ui32(v138) {
										v168 = int32(4)
									} else {
										if base.Ui32(int32(65535)) < base.Ui32(v138) {
											v168 = int32(3)
										} else {
											if base.Ui32(v138) < base.Ui32(int32(256)) {
												v167 = int32(1)
											} else {
												v167 = int32(2)
											}
											v168 = v167
										}
									}
									if v137 != 0 {
										v170 = v168 | int32(128)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))) = uint8(v170)
										v174 = v155
										v175 = v168
										for {
											v178 = int32(255)
											v184 = int32(base.Ui32(v138) >> (uint(v175&v178<<(uint(int32(3))%32)-int32(8)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v156)), 0, 1))) = uint8(v184)
											v186 = int32(1)
											v187 = v174 + v186
											v189 = v175 - v186
											if v189&v178 != 0 {
												v174 = v187
												v175 = v189
												continue
											} else {
												break
											}
											break
										}
										v196 = v187
									} else {
										v196 = v168 + int32(1)
									}
								}
							} else {
								v147 = int32(6)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))) = uint8(v147)
								v149 = int32(1)
								v151 = v137 + v149
								if base.Ui32(int32(127)) < base.Ui32(v138) {
									v155 = v149
									v156 = v151
									if base.Ui32(int32(16777215)) < base.Ui32(v138) {
										v168 = int32(4)
									} else {
										if base.Ui32(int32(65535)) < base.Ui32(v138) {
											v168 = int32(3)
										} else {
											if base.Ui32(v138) < base.Ui32(int32(256)) {
												v167 = int32(1)
											} else {
												v167 = int32(2)
											}
											v168 = v167
										}
									}
									if v137 != 0 {
										v170 = v168 | int32(128)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))) = uint8(v170)
										v174 = v155
										v175 = v168
										for {
											v178 = int32(255)
											v184 = int32(base.Ui32(v138) >> (uint(v175&v178<<(uint(int32(3))%32)-int32(8)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v156)), 0, 1))) = uint8(v184)
											v186 = int32(1)
											v187 = v174 + v186
											v189 = v175 - v186
											if v189&v178 != 0 {
												v174 = v187
												v175 = v189
												continue
											} else {
												break
											}
											break
										}
										v196 = v187
									} else {
										v196 = v168 + int32(1)
									}
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v138)
									v196 = v149
								}
							}
							v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
							if v201 != 0 {
								v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								base.MemoryCopy(m, v196+int32(1)+v137, v203, v201)
							} else {
							}
							v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v205 != 0 {
								v207 = v205 + v128
							} else {
								v207 = v137
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v207
							v213 = v128
							m.G0 = v9 + int32(16)
							return v213
						} else {
							v130 = F_wolfSSL_Malloc(m, v128)
							mBase = m.M
							v133 = m.ExcPending
							if v133 != 0 {
								return int32(0)
							} else {
								if v130 == int32(0) {
									v213 = v15
								} else {
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
									v137 = v130
									v138 = v136
									v139 = int32(0)
									if v137 == v139 {
										v144 = int32(1)
										if base.Ui32(v138) < base.Ui32(int32(128)) {
											v196 = v144
										} else {
											v155 = v144
											v156 = v139
											if base.Ui32(int32(16777215)) < base.Ui32(v138) {
												v168 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v138) {
													v168 = int32(3)
												} else {
													if base.Ui32(v138) < base.Ui32(int32(256)) {
														v167 = int32(1)
													} else {
														v167 = int32(2)
													}
													v168 = v167
												}
											}
											if v137 != 0 {
												v170 = v168 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))) = uint8(v170)
												v174 = v155
												v175 = v168
												for {
													v178 = int32(255)
													v184 = int32(base.Ui32(v138) >> (uint(v175&v178<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v156)), 0, 1))) = uint8(v184)
													v186 = int32(1)
													v187 = v174 + v186
													v189 = v175 - v186
													if v189&v178 != 0 {
														v174 = v187
														v175 = v189
														continue
													} else {
														break
													}
													break
												}
												v196 = v187
											} else {
												v196 = v168 + int32(1)
											}
										}
									} else {
										v147 = int32(6)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))) = uint8(v147)
										v149 = int32(1)
										v151 = v137 + v149
										if base.Ui32(int32(127)) < base.Ui32(v138) {
											v155 = v149
											v156 = v151
											if base.Ui32(int32(16777215)) < base.Ui32(v138) {
												v168 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v138) {
													v168 = int32(3)
												} else {
													if base.Ui32(v138) < base.Ui32(int32(256)) {
														v167 = int32(1)
													} else {
														v167 = int32(2)
													}
													v168 = v167
												}
											}
											if v137 != 0 {
												v170 = v168 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))) = uint8(v170)
												v174 = v155
												v175 = v168
												for {
													v178 = int32(255)
													v184 = int32(base.Ui32(v138) >> (uint(v175&v178<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v156)), 0, 1))) = uint8(v184)
													v186 = int32(1)
													v187 = v174 + v186
													v189 = v175 - v186
													if v189&v178 != 0 {
														v174 = v187
														v175 = v189
														continue
													} else {
														break
													}
													break
												}
												v196 = v187
											} else {
												v196 = v168 + int32(1)
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))) = uint8(v138)
											v196 = v149
										}
									}
									v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
									if v201 != 0 {
										v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										base.MemoryCopy(m, v196+int32(1)+v137, v203, v201)
									} else {
									}
									v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if v205 != 0 {
										v207 = v205 + v128
									} else {
										v207 = v137
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v207
									v213 = v128
								}
								m.G0 = v9 + int32(16)
								return v213
							}
						}
					} else {
						v213 = v128
						m.G0 = v9 + int32(16)
						return v213
					}
				}
			}
		}
	}
}
func F_wolfSSL_i2d_PrivateKey(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	v7 = int32(-1)
	if l0 == int32(0) {
		v46 = v7
		return v46
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v10 == int32(0) {
			v46 = v7
			return v46
		} else {
			v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 2))))
			if v13 < v10 {
				v16 = v13
			} else {
				v16 = int32(0)
			}
			v17 = v10 - v16
			if l1 == int32(0) {
				v46 = v17
				return v46
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				if v21 == int32(0) {
					v24 = F_wolfSSL_Malloc(m, v17)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v24
						if v24 == int32(0) {
							v46 = v7
						} else {
							if v17 == int32(0) {
							} else {
								base.MemoryCopy(m, v24, v20+v16, v17)
							}
							v46 = v17
						}
						return v46
					}
				} else {
					if v17 != 0 {
						base.MemoryCopy(m, v21, v20+v16, v17)
					} else {
					}
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v37 + v17
					v46 = v17
					return v46
				}
			}
		}
	}
}
