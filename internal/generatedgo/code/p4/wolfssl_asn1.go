package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ASN1_INTEGER_get0_data(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v203 int32
	_ = v203
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 == v2 {
		v233 = v2
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v12 == int32(0) {
			v233 = v2
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			if v15 <= int32(0) {
				v233 = v2
			} else {
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
				if v18 != int32(2) {
					v233 = v12
				} else {
					v21 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v21
					v23 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v23
					v26 = v8 + int32(12)
					v28 = v8 + int32(8)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v23
					v40 = int32(-132)
					v42 = v37 + v21
					if base.Ui32(v15) < base.Ui32(v42) {
						v203 = v40
						v221 = v203
					} else {
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v37)), 0, 1))))
						v46 = base.I32_extend8_s(v45)
						if int32(0) <= v46 {
							v181 = v45
							v184 = v42
							if base.Ui32(v15) < base.Ui32(v181+v184) {
								v203 = int32(-132)
								v221 = v203
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v184
								if v181 == int32(0) {
									v221 = int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v181
									v203 = v181
									v221 = v203
								}
							}
						} else {
							v50 = v45 & int32(127)
							if v46 != int32(-128) {
								if v50 == int32(1) {
									v70 = v37 + int32(2)
									if base.Ui32(v15) < base.Ui32(v70) {
										v203 = v40
										v221 = v203
									} else {
										v72 = int32(128)
										v73 = v70
										v74 = int32(3)
										v75 = v45 & v74
										if base.Ui32(v74) <= base.Ui32(v50-int32(1)) {
											v82 = v45 & int32(124)
											v85 = v37 + v82 + int32(1)
											v90 = v82
											for {
												v99 = v90 - int32(4)
												if v99 != 0 {
													v90 = v99
													continue
												} else {
													break
												}
												break
											}
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v85-int32(4))), 0, 4)))
											v109 = int32(8)
											v113 = int32(base.Ui32((v103^base.I32_rotr(v103, int32(16)))&int32(-16711936))>>(uint(v109)%32)) ^ base.I32_rotr(v103, v109)
											if v75 == int32(0) {
												v153 = v113
											} else {
												v120 = v113
												v123 = v85
												v133 = v120
												v134 = v12 + v123
												v135 = v75
												for {
													v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
													v144 = v141 | v133<<(uint(int32(8))%32)
													v145 = int32(1)
													v148 = v135 - v145
													if v148 != 0 {
														v133 = v144
														v134 = v134 + v145
														v135 = v148
														continue
													} else {
														break
													}
													break
												}
												v153 = v144
											}
										} else {
											v120 = int32(0)
											v123 = v42
											v133 = v120
											v134 = v12 + v123
											v135 = v75
											for {
												v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
												v144 = v141 | v133<<(uint(int32(8))%32)
												v145 = int32(1)
												v148 = v135 - v145
												if v148 != 0 {
													v133 = v144
													v134 = v134 + v145
													v135 = v148
													continue
												} else {
													break
												}
												break
											}
											v153 = v144
										}
										v165 = v153
										v168 = v73
										v171 = v72
										v173 = int32(-140)
										if v165 < int32(0) {
											v203 = v173
											v221 = v203
										} else {
											if base.Ui32(v165) < base.Ui32(v171) {
												v203 = v173
												v221 = v203
											} else {
												v181 = v165
												v184 = v168
												if base.Ui32(v15) < base.Ui32(v181+v184) {
													v203 = int32(-132)
													v221 = v203
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v184
													if v181 == int32(0) {
														v221 = int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v181
														v203 = v181
														v221 = v203
													}
												}
											}
										}
									}
								} else {
									if base.Ui32(int32(4)) < base.Ui32(v50) {
										v221 = int32(-140)
									} else {
										v64 = int32(1) << (uint(v50<<(uint(int32(3))%32)-int32(8)) % 32)
										v65 = v42 + v50
										if base.Ui32(v15) < base.Ui32(v65) {
											v203 = v40
											v221 = v203
										} else {
											if v50 != 0 {
												v72 = v64
												v73 = v65
												v74 = int32(3)
												v75 = v45 & v74
												if base.Ui32(v74) <= base.Ui32(v50-int32(1)) {
													v82 = v45 & int32(124)
													v85 = v37 + v82 + int32(1)
													v90 = v82
													for {
														v99 = v90 - int32(4)
														if v99 != 0 {
															v90 = v99
															continue
														} else {
															break
														}
														break
													}
													v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v85-int32(4))), 0, 4)))
													v109 = int32(8)
													v113 = int32(base.Ui32((v103^base.I32_rotr(v103, int32(16)))&int32(-16711936))>>(uint(v109)%32)) ^ base.I32_rotr(v103, v109)
													if v75 == int32(0) {
														v153 = v113
													} else {
														v120 = v113
														v123 = v85
														v133 = v120
														v134 = v12 + v123
														v135 = v75
														for {
															v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
															v144 = v141 | v133<<(uint(int32(8))%32)
															v145 = int32(1)
															v148 = v135 - v145
															if v148 != 0 {
																v133 = v144
																v134 = v134 + v145
																v135 = v148
																continue
															} else {
																break
															}
															break
														}
														v153 = v144
													}
												} else {
													v120 = int32(0)
													v123 = v42
													v133 = v120
													v134 = v12 + v123
													v135 = v75
													for {
														v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
														v144 = v141 | v133<<(uint(int32(8))%32)
														v145 = int32(1)
														v148 = v135 - v145
														if v148 != 0 {
															v133 = v144
															v134 = v134 + v145
															v135 = v148
															continue
														} else {
															break
														}
														break
													}
													v153 = v144
												}
												v165 = v153
												v168 = v73
												v171 = v72
											} else {
												v165 = int32(0)
												v168 = v42
												v171 = v64
											}
											v173 = int32(-140)
											if v165 < int32(0) {
												v203 = v173
												v221 = v203
											} else {
												if base.Ui32(v165) < base.Ui32(v171) {
													v203 = v173
													v221 = v203
												} else {
													v181 = v165
													v184 = v168
													if base.Ui32(v15) < base.Ui32(v181+v184) {
														v203 = int32(-132)
														v221 = v203
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v184
														if v181 == int32(0) {
															v221 = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v181
															v203 = v181
															v221 = v203
														}
													}
												}
											}
										}
									}
								}
							} else {
								v64 = v23
								v65 = v42 + v50
								if base.Ui32(v15) < base.Ui32(v65) {
									v203 = v40
									v221 = v203
								} else {
									if v50 != 0 {
										v72 = v64
										v73 = v65
										v74 = int32(3)
										v75 = v45 & v74
										if base.Ui32(v74) <= base.Ui32(v50-int32(1)) {
											v82 = v45 & int32(124)
											v85 = v37 + v82 + int32(1)
											v90 = v82
											for {
												v99 = v90 - int32(4)
												if v99 != 0 {
													v90 = v99
													continue
												} else {
													break
												}
												break
											}
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v85-int32(4))), 0, 4)))
											v109 = int32(8)
											v113 = int32(base.Ui32((v103^base.I32_rotr(v103, int32(16)))&int32(-16711936))>>(uint(v109)%32)) ^ base.I32_rotr(v103, v109)
											if v75 == int32(0) {
												v153 = v113
											} else {
												v120 = v113
												v123 = v85
												v133 = v120
												v134 = v12 + v123
												v135 = v75
												for {
													v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
													v144 = v141 | v133<<(uint(int32(8))%32)
													v145 = int32(1)
													v148 = v135 - v145
													if v148 != 0 {
														v133 = v144
														v134 = v134 + v145
														v135 = v148
														continue
													} else {
														break
													}
													break
												}
												v153 = v144
											}
										} else {
											v120 = int32(0)
											v123 = v42
											v133 = v120
											v134 = v12 + v123
											v135 = v75
											for {
												v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
												v144 = v141 | v133<<(uint(int32(8))%32)
												v145 = int32(1)
												v148 = v135 - v145
												if v148 != 0 {
													v133 = v144
													v134 = v134 + v145
													v135 = v148
													continue
												} else {
													break
												}
												break
											}
											v153 = v144
										}
										v165 = v153
										v168 = v73
										v171 = v72
									} else {
										v165 = int32(0)
										v168 = v42
										v171 = v64
									}
									v173 = int32(-140)
									if v165 < int32(0) {
										v203 = v173
										v221 = v203
									} else {
										if base.Ui32(v165) < base.Ui32(v171) {
											v203 = v173
											v221 = v203
										} else {
											v181 = v165
											v184 = v168
											if base.Ui32(v15) < base.Ui32(v181+v184) {
												v203 = int32(-132)
												v221 = v203
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v184
												if v181 == int32(0) {
													v221 = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v181
													v203 = v181
													v221 = v203
												}
											}
										}
									}
								}
							}
						}
					}
					if int32(0) <= v221 {
						v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						if v224 == v225+v226 {
							v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v233 = v231 + v225
						} else {
							v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v233 = v230
						}
					} else {
						v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v233 = v230
					}
				}
			}
		}
	}
	m.G0 = v8 + int32(16)
	return v233
}
func F_wolfSSL_ASN1_OBJECT_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	if l0 == int32(0) {
		return
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
		if v6&int32(2) != 0 {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v9 != 0 {
				F_wolfSSL_Free(m, v9)
				mBase = m.M
				v11 = m.ExcPending
				if v11 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
					if v15 != 0 {
						v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))))
						if v16&int32(1) == int32(0) {
							F_wolfSSL_Free(m, v15)
							mBase = m.M
							v28 = m.ExcPending
							if v28 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(0)
								v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
								if v32&int32(1) == int32(0) {
									return
								} else {
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v38 = m.ExcPending
									if v38 != 0 {
										return
									} else {
										return
									}
								}
							}
						} else {
							v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
							if v21 == int32(0) {
								F_wolfSSL_Free(m, v15)
								mBase = m.M
								v28 = m.ExcPending
								if v28 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(0)
									v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
									if v32&int32(1) == int32(0) {
										return
									} else {
										F_wolfSSL_Free(m, l0)
										mBase = m.M
										v38 = m.ExcPending
										if v38 != 0 {
											return
										} else {
											return
										}
									}
								}
							} else {
								F_wolfSSL_Free(m, v21)
								mBase = m.M
								v25 = m.ExcPending
								if v25 != 0 {
									return
								} else {
									F_wolfSSL_Free(m, v15)
									mBase = m.M
									v28 = m.ExcPending
									if v28 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(0)
										v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
										if v32&int32(1) == int32(0) {
											return
										} else {
											F_wolfSSL_Free(m, l0)
											mBase = m.M
											v38 = m.ExcPending
											if v38 != 0 {
												return
											} else {
												return
											}
										}
									}
								}
							}
						}
					} else {
						v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
						if v32&int32(1) == int32(0) {
							return
						} else {
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v38 = m.ExcPending
							if v38 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
				if v15 != 0 {
					v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))))
					if v16&int32(1) == int32(0) {
						F_wolfSSL_Free(m, v15)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(0)
							v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
							if v32&int32(1) == int32(0) {
								return
							} else {
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v38 = m.ExcPending
								if v38 != 0 {
									return
								} else {
									return
								}
							}
						}
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
						if v21 == int32(0) {
							F_wolfSSL_Free(m, v15)
							mBase = m.M
							v28 = m.ExcPending
							if v28 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(0)
								v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
								if v32&int32(1) == int32(0) {
									return
								} else {
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v38 = m.ExcPending
									if v38 != 0 {
										return
									} else {
										return
									}
								}
							}
						} else {
							F_wolfSSL_Free(m, v21)
							mBase = m.M
							v25 = m.ExcPending
							if v25 != 0 {
								return
							} else {
								F_wolfSSL_Free(m, v15)
								mBase = m.M
								v28 = m.ExcPending
								if v28 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(0)
									v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
									if v32&int32(1) == int32(0) {
										return
									} else {
										F_wolfSSL_Free(m, l0)
										mBase = m.M
										v38 = m.ExcPending
										if v38 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						}
					}
				} else {
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
					if v32&int32(1) == int32(0) {
						return
					} else {
						F_wolfSSL_Free(m, l0)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
			if v15 != 0 {
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))))
				if v16&int32(1) == int32(0) {
					F_wolfSSL_Free(m, v15)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(0)
						v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
						if v32&int32(1) == int32(0) {
							return
						} else {
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v38 = m.ExcPending
							if v38 != 0 {
								return
							} else {
								return
							}
						}
					}
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
					if v21 == int32(0) {
						F_wolfSSL_Free(m, v15)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(0)
							v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
							if v32&int32(1) == int32(0) {
								return
							} else {
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v38 = m.ExcPending
								if v38 != 0 {
									return
								} else {
									return
								}
							}
						}
					} else {
						F_wolfSSL_Free(m, v21)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return
						} else {
							F_wolfSSL_Free(m, v15)
							mBase = m.M
							v28 = m.ExcPending
							if v28 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(0)
								v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
								if v32&int32(1) == int32(0) {
									return
								} else {
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v38 = m.ExcPending
									if v38 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					}
				}
			} else {
				v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
				if v32&int32(1) == int32(0) {
					return
				} else {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	}
}
func F_wolfSSL_ASN1_STRING_canon(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	v9 = int32(-173)
	if l0 == int32(0) {
		v216 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v216
L2:
	;
	if l1 == int32(0) {
		v216 = v9
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	if base.B2i32(v14 != int32(4096))&base.B2i32(v14 != int32(19)) == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(4096)
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
	if v24&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v212 = F_wolfSSL_ASN1_STRING_copy(m, l0, l1)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L13
	} else {
		goto L60
	}
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if v27 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	if v35 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	F_wolfSSL_Free(m, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	goto L9
L13:
	;
	return int32(0)
L14:
	;
	goto L12
L15:
	;
	if v42 != 0 {
		goto L21
	} else {
		goto L22
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(-1)
	return int32(0)
L17:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	if v38 < int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v42 = v38 + int32(1)
	v43 = F_wolfSSL_Malloc(m, v42)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	if v43 != 0 {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	base.MemoryCopy(m, v43, v35, v42)
	goto L23
L22:
	;
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v43
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
	v57 = v55 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v57)
	if v38 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	F_wolfSSL_Free(m, v198)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L13
	} else {
		goto L59
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
	v198 = v43
	goto L24
L26:
	;
	v63 = v38 + v43
	v64 = v38
	goto L27
L27:
	;
	v71 = v63 - int32(1)
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
	if base.Ui32(v72-int32(9)) < base.Ui32(int32(5)) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L25
L29:
	;
	v180 = int32(1)
	if v180 < v64 {
		v63 = v71
		v64 = v64 - v180
		goto L27
	} else {
		goto L58
	}
L30:
	;
	if v72 == int32(32) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v83 = int32(0)
	goto L32
L32:
	;
	v88 = v83 + v43
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	if base.B2i32(base.Ui32(int32(5)) <= base.Ui32(v89-int32(9)))&base.B2i32(v89 != int32(32)) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v101 = v64 - v83
	if v101 <= int32(0) {
		goto L25
	} else {
		goto L37
	}
L34:
	;
	v83 = v83 + int32(1)
	goto L32
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	v106 = v88
	v107 = int32(0)
	v110 = v43
	v111 = v89
	goto L38
L38:
	;
	if int32(0) <= base.I32_extend8_s(v111) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v170 - v175
	if v175 == v170 {
		v198 = v175
		goto L24
	} else {
		goto L57
	}
L40:
	;
	v169 = int32(1)
	v170 = v110 + v169
	v172 = v163 + v169
	if v172 < v101 {
		goto L54
	} else {
		goto L55
	}
L41:
	;
	if base.B2i32(base.Ui32(int32(5)) <= base.Ui32(v111-int32(9)))&base.B2i32(v111 != int32(32)) == int32(0) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v157 = v111
	goto L43
L43:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v157)
	v162 = v106 + int32(1)
	v163 = v107
	goto L40
L44:
	;
	v125 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v125)
	v130 = v106 + int32(1)
	v131 = v107
	goto L47
L45:
	;
	goto L46
L46:
	;
	if base.Ui32(v111-int32(65)) < base.Ui32(int32(26)) {
		goto L51
	} else {
		goto L52
	}
L47:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	if base.B2i32(base.Ui32(int32(5)) <= base.Ui32(v137-int32(9)))&base.B2i32(v137 != int32(32)) != 0 {
		v162 = v130
		v163 = v131
		goto L40
	} else {
		goto L49
	}
L49:
	;
	v145 = int32(1)
	v130 = v130 + v145
	v131 = v131 + v145
	goto L47
L50:
	;
	v157 = v155
	goto L43
L51:
	;
	v155 = v111 | int32(32)
	goto L53
L52:
	;
	v155 = v111
	goto L53
L53:
	;
	goto L50
L54:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))))
	v106 = v162
	v107 = v172
	v110 = v170
	v111 = v174
	goto L38
L55:
	;
	goto L56
L56:
	;
	goto L39
L57:
	;
	v216 = int32(1)
	goto L1
L58:
	;
	goto L28
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
	v208 = v206 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v208)
	return int32(1)
L60:
	;
	v216 = v212
	goto L1
}
func F_wolfSSL_ASN1_STRING_copy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	v3 = int32(0)
	v7, v7__h = 0x0, 0x0
	if l0 == v3 {
		v77 = v3
		return v77
	} else {
		if l1 == int32(0) {
			v77 = v3
			return v77
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
			if v14 != 0 {
				v15 = v12
			} else {
				v15 = int32(1)
			}
			if v15 == int32(0) {
				v77 = v3
				return v77
			} else {
				if v14 < int32(0) {
					v20 = F_strlen(m, v12)
					mBase = m.M
					if v20 < int32(0) {
						v77 = v3
						return v77
					} else {
						v23 = v20
						v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
						if v24&int32(1) != 0 {
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
							if v27 != 0 {
								F_wolfSSL_Free(m, v27)
								mBase = m.M
								v31 = m.ExcPending
								if v31 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
									if base.Ui32(int32(64)) <= base.Ui32(v23) {
										v39 = F_wolfSSL_Malloc(m, v23+int32(1))
										mBase = m.M
										v40 = m.ExcPending
										if v40 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v39
											v42 = int32(0)
											if v39 == v42 {
												v77 = v42
											} else {
												v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
												v62 = v39
												v63 = v45 | int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v63)
												if v12 != 0 {
													if v23 != 0 {
														base.MemoryCopy(m, v62, v12, v23)
													} else {
													}
													v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
													v68 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v23)), 0, 1))) = uint8(v68)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v23
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v71
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v73
												v77 = int32(1)
											}
											return v77
										}
									} else {
										v48, v48__h = 0x0, 0x0
										base.Simd_p_v128_store(m, l0, int32(48), v48, v48__h)
										base.Simd_p_v128_store(m, l0, int32(32), v7, v7__h)
										base.Simd_p_v128_store(m, l0, int32(16), v7, v7__h)
										base.Simd_p_v128_store(m, l0, int32(0), v7, v7__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l0
										v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
										v62 = l0
										v63 = v58 & int32(-2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v63)
										if v12 != 0 {
											if v23 != 0 {
												base.MemoryCopy(m, v62, v12, v23)
											} else {
											}
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
											v68 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v23)), 0, 1))) = uint8(v68)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v23
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v71
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v73
										v77 = int32(1)
										return v77
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
								if base.Ui32(int32(64)) <= base.Ui32(v23) {
									v39 = F_wolfSSL_Malloc(m, v23+int32(1))
									mBase = m.M
									v40 = m.ExcPending
									if v40 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v39
										v42 = int32(0)
										if v39 == v42 {
											v77 = v42
										} else {
											v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
											v62 = v39
											v63 = v45 | int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v63)
											if v12 != 0 {
												if v23 != 0 {
													base.MemoryCopy(m, v62, v12, v23)
												} else {
												}
												v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
												v68 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v23)), 0, 1))) = uint8(v68)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v23
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v71
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v73
											v77 = int32(1)
										}
										return v77
									}
								} else {
									v48, v48__h = 0x0, 0x0
									base.Simd_p_v128_store(m, l0, int32(48), v48, v48__h)
									base.Simd_p_v128_store(m, l0, int32(32), v7, v7__h)
									base.Simd_p_v128_store(m, l0, int32(16), v7, v7__h)
									base.Simd_p_v128_store(m, l0, int32(0), v7, v7__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l0
									v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
									v62 = l0
									v63 = v58 & int32(-2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v63)
									if v12 != 0 {
										if v23 != 0 {
											base.MemoryCopy(m, v62, v12, v23)
										} else {
										}
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
										v68 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v23)), 0, 1))) = uint8(v68)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v23
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v71
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v73
									v77 = int32(1)
									return v77
								}
							}
						} else {
							if base.Ui32(int32(64)) <= base.Ui32(v23) {
								v39 = F_wolfSSL_Malloc(m, v23+int32(1))
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v39
									v42 = int32(0)
									if v39 == v42 {
										v77 = v42
									} else {
										v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
										v62 = v39
										v63 = v45 | int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v63)
										if v12 != 0 {
											if v23 != 0 {
												base.MemoryCopy(m, v62, v12, v23)
											} else {
											}
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
											v68 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v23)), 0, 1))) = uint8(v68)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v23
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v71
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v73
										v77 = int32(1)
									}
									return v77
								}
							} else {
								v48, v48__h = 0x0, 0x0
								base.Simd_p_v128_store(m, l0, int32(48), v48, v48__h)
								base.Simd_p_v128_store(m, l0, int32(32), v7, v7__h)
								base.Simd_p_v128_store(m, l0, int32(16), v7, v7__h)
								base.Simd_p_v128_store(m, l0, int32(0), v7, v7__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l0
								v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
								v62 = l0
								v63 = v58 & int32(-2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v63)
								if v12 != 0 {
									if v23 != 0 {
										base.MemoryCopy(m, v62, v12, v23)
									} else {
									}
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
									v68 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v23)), 0, 1))) = uint8(v68)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v23
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v71
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v73
								v77 = int32(1)
								return v77
							}
						}
					}
				} else {
					v23 = v14
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
					if v24&int32(1) != 0 {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
						if v27 != 0 {
							F_wolfSSL_Free(m, v27)
							mBase = m.M
							v31 = m.ExcPending
							if v31 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
								if base.Ui32(int32(64)) <= base.Ui32(v23) {
									v39 = F_wolfSSL_Malloc(m, v23+int32(1))
									mBase = m.M
									v40 = m.ExcPending
									if v40 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v39
										v42 = int32(0)
										if v39 == v42 {
											v77 = v42
										} else {
											v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
											v62 = v39
											v63 = v45 | int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v63)
											if v12 != 0 {
												if v23 != 0 {
													base.MemoryCopy(m, v62, v12, v23)
												} else {
												}
												v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
												v68 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v23)), 0, 1))) = uint8(v68)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v23
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v71
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v73
											v77 = int32(1)
										}
										return v77
									}
								} else {
									v48, v48__h = 0x0, 0x0
									base.Simd_p_v128_store(m, l0, int32(48), v48, v48__h)
									base.Simd_p_v128_store(m, l0, int32(32), v7, v7__h)
									base.Simd_p_v128_store(m, l0, int32(16), v7, v7__h)
									base.Simd_p_v128_store(m, l0, int32(0), v7, v7__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l0
									v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
									v62 = l0
									v63 = v58 & int32(-2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v63)
									if v12 != 0 {
										if v23 != 0 {
											base.MemoryCopy(m, v62, v12, v23)
										} else {
										}
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
										v68 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v23)), 0, 1))) = uint8(v68)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v23
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v71
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v73
									v77 = int32(1)
									return v77
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
							if base.Ui32(int32(64)) <= base.Ui32(v23) {
								v39 = F_wolfSSL_Malloc(m, v23+int32(1))
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v39
									v42 = int32(0)
									if v39 == v42 {
										v77 = v42
									} else {
										v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
										v62 = v39
										v63 = v45 | int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v63)
										if v12 != 0 {
											if v23 != 0 {
												base.MemoryCopy(m, v62, v12, v23)
											} else {
											}
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
											v68 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v23)), 0, 1))) = uint8(v68)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v23
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v71
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v73
										v77 = int32(1)
									}
									return v77
								}
							} else {
								v48, v48__h = 0x0, 0x0
								base.Simd_p_v128_store(m, l0, int32(48), v48, v48__h)
								base.Simd_p_v128_store(m, l0, int32(32), v7, v7__h)
								base.Simd_p_v128_store(m, l0, int32(16), v7, v7__h)
								base.Simd_p_v128_store(m, l0, int32(0), v7, v7__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l0
								v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
								v62 = l0
								v63 = v58 & int32(-2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v63)
								if v12 != 0 {
									if v23 != 0 {
										base.MemoryCopy(m, v62, v12, v23)
									} else {
									}
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
									v68 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v23)), 0, 1))) = uint8(v68)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v23
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v71
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v73
								v77 = int32(1)
								return v77
							}
						}
					} else {
						if base.Ui32(int32(64)) <= base.Ui32(v23) {
							v39 = F_wolfSSL_Malloc(m, v23+int32(1))
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v39
								v42 = int32(0)
								if v39 == v42 {
									v77 = v42
								} else {
									v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
									v62 = v39
									v63 = v45 | int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v63)
									if v12 != 0 {
										if v23 != 0 {
											base.MemoryCopy(m, v62, v12, v23)
										} else {
										}
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
										v68 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v23)), 0, 1))) = uint8(v68)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v23
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v71
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v73
									v77 = int32(1)
								}
								return v77
							}
						} else {
							v48, v48__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l0, int32(48), v48, v48__h)
							base.Simd_p_v128_store(m, l0, int32(32), v7, v7__h)
							base.Simd_p_v128_store(m, l0, int32(16), v7, v7__h)
							base.Simd_p_v128_store(m, l0, int32(0), v7, v7__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l0
							v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
							v62 = l0
							v63 = v58 & int32(-2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v63)
							if v12 != 0 {
								if v23 != 0 {
									base.MemoryCopy(m, v62, v12, v23)
								} else {
								}
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
								v68 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v23)), 0, 1))) = uint8(v68)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v23
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v71
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v73
							v77 = int32(1)
							return v77
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_ASN1_STRING_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
		if v3 <= int32(0) {
			F_wolfSSL_Free(m, l0)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				return
			}
		} else {
			v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
			if v6&int32(1) == int32(0) {
				F_wolfSSL_Free(m, l0)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return
				} else {
					return
				}
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
				if v11 == int32(0) {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v18 = m.ExcPending
					if v18 != 0 {
						return
					} else {
						return
					}
				} else {
					F_wolfSSL_Free(m, v11)
					mBase = m.M
					v15 = m.ExcPending
					if v15 != 0 {
						return
					} else {
						F_wolfSSL_Free(m, l0)
						mBase = m.M
						v18 = m.ExcPending
						if v18 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		}
	} else {
		return
	}
}
func F_wolfSSL_ASN1_STRING_set(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	v4 = int32(0)
	v6, v6__h = 0x0, 0x0
	if l0 == v4 {
		v68 = v4
		return v68
	} else {
		if l2 != 0 {
			v10 = l1
		} else {
			v10 = int32(1)
		}
		if v10 == int32(0) {
			v68 = v4
			return v68
		} else {
			if l2 < int32(0) {
				v15 = F_strlen(m, l1)
				mBase = m.M
				if v15 < int32(0) {
					v68 = v4
					return v68
				} else {
					v18 = v15
					v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
					if v19&int32(1) != 0 {
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
						if v22 != 0 {
							F_wolfSSL_Free(m, v22)
							mBase = m.M
							v26 = m.ExcPending
							if v26 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
								if base.Ui32(int32(64)) <= base.Ui32(v18) {
									v34 = F_wolfSSL_Malloc(m, v18+int32(1))
									mBase = m.M
									v35 = m.ExcPending
									if v35 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v34
										v37 = int32(0)
										if v34 == v37 {
											v68 = v37
										} else {
											v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
											v57 = v34
											v58 = v40 | int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v58)
											if l1 != 0 {
												if v18 != 0 {
													base.MemoryCopy(m, v57, l1, v18)
												} else {
												}
												v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
												v63 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v18)), 0, 1))) = uint8(v63)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v18
											v68 = int32(1)
										}
										return v68
									}
								} else {
									v43, v43__h = 0x0, 0x0
									base.Simd_p_v128_store(m, l0, int32(48), v43, v43__h)
									base.Simd_p_v128_store(m, l0, int32(32), v6, v6__h)
									base.Simd_p_v128_store(m, l0, int32(16), v6, v6__h)
									base.Simd_p_v128_store(m, l0, int32(0), v6, v6__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l0
									v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
									v57 = l0
									v58 = v53 & int32(-2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v58)
									if l1 != 0 {
										if v18 != 0 {
											base.MemoryCopy(m, v57, l1, v18)
										} else {
										}
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
										v63 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v18)), 0, 1))) = uint8(v63)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v18
									v68 = int32(1)
									return v68
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
							if base.Ui32(int32(64)) <= base.Ui32(v18) {
								v34 = F_wolfSSL_Malloc(m, v18+int32(1))
								mBase = m.M
								v35 = m.ExcPending
								if v35 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v34
									v37 = int32(0)
									if v34 == v37 {
										v68 = v37
									} else {
										v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
										v57 = v34
										v58 = v40 | int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v58)
										if l1 != 0 {
											if v18 != 0 {
												base.MemoryCopy(m, v57, l1, v18)
											} else {
											}
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
											v63 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v18)), 0, 1))) = uint8(v63)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v18
										v68 = int32(1)
									}
									return v68
								}
							} else {
								v43, v43__h = 0x0, 0x0
								base.Simd_p_v128_store(m, l0, int32(48), v43, v43__h)
								base.Simd_p_v128_store(m, l0, int32(32), v6, v6__h)
								base.Simd_p_v128_store(m, l0, int32(16), v6, v6__h)
								base.Simd_p_v128_store(m, l0, int32(0), v6, v6__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l0
								v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
								v57 = l0
								v58 = v53 & int32(-2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v58)
								if l1 != 0 {
									if v18 != 0 {
										base.MemoryCopy(m, v57, l1, v18)
									} else {
									}
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
									v63 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v18)), 0, 1))) = uint8(v63)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v18
								v68 = int32(1)
								return v68
							}
						}
					} else {
						if base.Ui32(int32(64)) <= base.Ui32(v18) {
							v34 = F_wolfSSL_Malloc(m, v18+int32(1))
							mBase = m.M
							v35 = m.ExcPending
							if v35 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v34
								v37 = int32(0)
								if v34 == v37 {
									v68 = v37
								} else {
									v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
									v57 = v34
									v58 = v40 | int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v58)
									if l1 != 0 {
										if v18 != 0 {
											base.MemoryCopy(m, v57, l1, v18)
										} else {
										}
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
										v63 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v18)), 0, 1))) = uint8(v63)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v18
									v68 = int32(1)
								}
								return v68
							}
						} else {
							v43, v43__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l0, int32(48), v43, v43__h)
							base.Simd_p_v128_store(m, l0, int32(32), v6, v6__h)
							base.Simd_p_v128_store(m, l0, int32(16), v6, v6__h)
							base.Simd_p_v128_store(m, l0, int32(0), v6, v6__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l0
							v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
							v57 = l0
							v58 = v53 & int32(-2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v58)
							if l1 != 0 {
								if v18 != 0 {
									base.MemoryCopy(m, v57, l1, v18)
								} else {
								}
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
								v63 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v18)), 0, 1))) = uint8(v63)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v18
							v68 = int32(1)
							return v68
						}
					}
				}
			} else {
				v18 = l2
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
				if v19&int32(1) != 0 {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
					if v22 != 0 {
						F_wolfSSL_Free(m, v22)
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
							if base.Ui32(int32(64)) <= base.Ui32(v18) {
								v34 = F_wolfSSL_Malloc(m, v18+int32(1))
								mBase = m.M
								v35 = m.ExcPending
								if v35 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v34
									v37 = int32(0)
									if v34 == v37 {
										v68 = v37
									} else {
										v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
										v57 = v34
										v58 = v40 | int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v58)
										if l1 != 0 {
											if v18 != 0 {
												base.MemoryCopy(m, v57, l1, v18)
											} else {
											}
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
											v63 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v18)), 0, 1))) = uint8(v63)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v18
										v68 = int32(1)
									}
									return v68
								}
							} else {
								v43, v43__h = 0x0, 0x0
								base.Simd_p_v128_store(m, l0, int32(48), v43, v43__h)
								base.Simd_p_v128_store(m, l0, int32(32), v6, v6__h)
								base.Simd_p_v128_store(m, l0, int32(16), v6, v6__h)
								base.Simd_p_v128_store(m, l0, int32(0), v6, v6__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l0
								v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
								v57 = l0
								v58 = v53 & int32(-2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v58)
								if l1 != 0 {
									if v18 != 0 {
										base.MemoryCopy(m, v57, l1, v18)
									} else {
									}
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
									v63 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v18)), 0, 1))) = uint8(v63)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v18
								v68 = int32(1)
								return v68
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
						if base.Ui32(int32(64)) <= base.Ui32(v18) {
							v34 = F_wolfSSL_Malloc(m, v18+int32(1))
							mBase = m.M
							v35 = m.ExcPending
							if v35 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v34
								v37 = int32(0)
								if v34 == v37 {
									v68 = v37
								} else {
									v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
									v57 = v34
									v58 = v40 | int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v58)
									if l1 != 0 {
										if v18 != 0 {
											base.MemoryCopy(m, v57, l1, v18)
										} else {
										}
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
										v63 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v18)), 0, 1))) = uint8(v63)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v18
									v68 = int32(1)
								}
								return v68
							}
						} else {
							v43, v43__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l0, int32(48), v43, v43__h)
							base.Simd_p_v128_store(m, l0, int32(32), v6, v6__h)
							base.Simd_p_v128_store(m, l0, int32(16), v6, v6__h)
							base.Simd_p_v128_store(m, l0, int32(0), v6, v6__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l0
							v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
							v57 = l0
							v58 = v53 & int32(-2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v58)
							if l1 != 0 {
								if v18 != 0 {
									base.MemoryCopy(m, v57, l1, v18)
								} else {
								}
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
								v63 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v18)), 0, 1))) = uint8(v63)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v18
							v68 = int32(1)
							return v68
						}
					}
				} else {
					if base.Ui32(int32(64)) <= base.Ui32(v18) {
						v34 = F_wolfSSL_Malloc(m, v18+int32(1))
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v34
							v37 = int32(0)
							if v34 == v37 {
								v68 = v37
							} else {
								v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
								v57 = v34
								v58 = v40 | int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v58)
								if l1 != 0 {
									if v18 != 0 {
										base.MemoryCopy(m, v57, l1, v18)
									} else {
									}
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
									v63 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v18)), 0, 1))) = uint8(v63)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v18
								v68 = int32(1)
							}
							return v68
						}
					} else {
						v43, v43__h = 0x0, 0x0
						base.Simd_p_v128_store(m, l0, int32(48), v43, v43__h)
						base.Simd_p_v128_store(m, l0, int32(32), v6, v6__h)
						base.Simd_p_v128_store(m, l0, int32(16), v6, v6__h)
						base.Simd_p_v128_store(m, l0, int32(0), v6, v6__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l0
						v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
						v57 = l0
						v58 = v53 & int32(-2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v58)
						if l1 != 0 {
							if v18 != 0 {
								base.MemoryCopy(m, v57, l1, v18)
							} else {
							}
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
							v63 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v18)), 0, 1))) = uint8(v63)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v18
						v68 = int32(1)
						return v68
					}
				}
			}
		}
	}
}
func F_wolfSSL_ASN1_UTCTIME_print(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v34 int32
	_ = v34
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	if l0 == v3 {
		v47 = v3
		m.G0 = v8 + int32(32)
		return v47
	} else {
		if l1 == int32(0) {
			v47 = v3
			m.G0 = v8 + int32(32)
			return v47
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			if v14 != int32(23) {
				v47 = v3
				m.G0 = v8 + int32(32)
				return v47
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				if v17 <= int32(25) {
					v23 = F_GetTimeString(m, l1, int32(23), v8, int32(25), v17)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						if v23 != 0 {
							v39 = int32(1)
						} else {
							v28 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v28)
							v31 = int32(15930088)
							v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15930088, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v32
							v34 = int32(8)
							v35, v35__h = base.Simd_p_fx119(m, v31, v34, v8)
							v39 = v28
						}
						v41 = F_strlen(m, v8)
						mBase = m.M
						v42 = F_wolfSSL_BIO_write(m, l0, v8, v41)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							if v42 == v41 {
								v45 = v39
							} else {
								v45 = int32(0)
							}
							v47 = v45
							m.G0 = v8 + int32(32)
							return v47
						}
					}
				} else {
					v28 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v28)
					v31 = int32(15930088)
					v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15930088, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v32
					v34 = int32(8)
					v35, v35__h = base.Simd_p_fx119(m, v31, v34, v8)
					v39 = v28
					v41 = F_strlen(m, v8)
					mBase = m.M
					v42 = F_wolfSSL_BIO_write(m, l0, v8, v41)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						return int32(0)
					} else {
						if v42 == v41 {
							v45 = v39
						} else {
							v45 = int32(0)
						}
						v47 = v45
						m.G0 = v8 + int32(32)
						return v47
					}
				}
			}
		}
	}
}
func F_wolfSSL_ASN1_UTCTIME_set(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	v3 = int32(0)
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = l1
	if l0 == v3 {
		v15 = F_wolfSSL_Malloc(m, int32(40))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v15 == int32(0) {
				v44 = v3
				m.G0 = v9 + int32(16)
				return v44
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 8))) = int64(0)
				v23, v23__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v15, int32(16), v23, v23__h)
				base.Simd_p_v128_store(m, v15, int32(0), v6, v6__h)
				v28 = v15
				v32 = F_GetFormattedTime(m, v9+int32(8), v28, int32(32))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4))) = v32
					if v32 != int32(13) {
						v37 = int32(0)
						if l0 == v28 {
							v44 = v37
							m.G0 = v9 + int32(16)
							return v44
						} else {
							F_wolfSSL_Free(m, v28)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return int32(0)
							} else {
								v44 = v37
								m.G0 = v9 + int32(16)
								return v44
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 4))) = int32(23)
						v44 = v28
						m.G0 = v9 + int32(16)
						return v44
					}
				}
			}
		}
	} else {
		v28 = l0
		v32 = F_GetFormattedTime(m, v9+int32(8), v28, int32(32))
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4))) = v32
			if v32 != int32(13) {
				v37 = int32(0)
				if l0 == v28 {
					v44 = v37
					m.G0 = v9 + int32(16)
					return v44
				} else {
					F_wolfSSL_Free(m, v28)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						v44 = v37
						m.G0 = v9 + int32(16)
						return v44
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 4))) = int32(23)
				v44 = v28
				m.G0 = v9 + int32(16)
				return v44
			}
		}
	}
}
