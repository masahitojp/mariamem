package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_bitmap_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v3 != 0 {
		v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
		if v4 != 0 {
			F_my_free(m, v3)
			mBase = m.M
			v6 = m.ExcPending
			if v6 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
				return
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
			return
		}
	} else {
		return
	}
}
func F_my_casefold_multiply_1(m *base.Module, l0 int32) int32 {
	return int32(1)
}
func F_my_casefold_multiply_utf8mbx(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v2 = int32(2)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v7 == int32(9100688) {
		v10 = v2
	} else {
		v10 = int32(1)
	}
	if v7 == int32(9100672) {
		v13 = v2
	} else {
		v13 = v10
	}
	if v7 == int32(9100704) {
		v16 = v2
	} else {
		v16 = v13
	}
	if v7 == int32(9100640) {
		v19 = v2
	} else {
		v19 = v16
	}
	return v19
}
func F_my_charset_repertoire(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
	if v4&int32(16) != 0 {
		v7 = int32(223)
	} else {
		v7 = int32(255)
	}
	return v7
}
func F_my_coll_parser_scan_shift_sequence(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int64
	_ = v37
	var v39 int32
	_ = v39
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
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
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v226 int32
	_ = v226
	v2 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(96)
	m.G0 = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
	v15, v15__h = 0x0, 0x0
	v16 = int32(88)
	base.Simd_p_v128_store(m, l0, v16, v15, v15__h)
	v19 = l0 + v16
	v22 = F_my_coll_parser_scan_character_list(m, l0, v19, int32(6), int32(8553536))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		if v22 == int32(0) {
			v226 = v2
			m.G0 = v11 + int32(96)
			return v226
		} else {
			v28 = int32(8)
			v31 = l0 + int32(48)
			base.MemoryCopy(m, v11+v28, v31, int32(88))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			switch v34 - v28 {
			case 0:
				v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v37
				v39 = int32(24)
				base.Simd_p_fx1(m, l0)
				F_my_coll_lexem_next(m, l0+v39)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					v49 = F_my_coll_parser_scan_character_list(m, l0, v31, int32(10), int32(8560948))
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						if v49 != 0 {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
							if base.Ui32(v72) < base.Ui32(v73) {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4)))
								v90 = v72
								v91 = v75
								v92 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4))) = v90 + v92
								v96 = int32(88)
								base.MemoryCopy(m, v91+v90*v96, v31, v96)
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
								if v101 == int32(0) {
								} else {
									if base.Ui32(int32(127)) < base.Ui32(v101) {
									} else {
										v106 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v106)
										if base.Ui32(v101-int32(48)) <= base.Ui32(int32(9)) {
											v112 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v112)
										} else {
											if base.Ui32(int32(1)) < base.Ui32(v101-int32(45)) {
											} else {
												v118 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v118)
											}
										}
									}
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
									if v120 == int32(0) {
									} else {
										if base.Ui32(int32(127)) < base.Ui32(v120) {
										} else {
											v125 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v125)
											if base.Ui32(int32(10)) <= base.Ui32(v120-int32(48)) {
												if base.Ui32(int32(1)) < base.Ui32(v120-int32(45)) {
												} else {
													v135 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v135)
												}
											} else {
												v137 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v137)
											}
										}
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
										if v139 == int32(0) {
										} else {
											if base.Ui32(int32(127)) < base.Ui32(v139) {
											} else {
												v144 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v144)
												if base.Ui32(int32(10)) <= base.Ui32(v139-int32(48)) {
													if base.Ui32(int32(1)) < base.Ui32(v139-int32(45)) {
													} else {
														v154 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v154)
													}
												} else {
													v156 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v156)
												}
											}
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
											if v158 == int32(0) {
											} else {
												if base.Ui32(int32(127)) < base.Ui32(v158) {
												} else {
													v163 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v163)
													if base.Ui32(int32(10)) <= base.Ui32(v158-int32(48)) {
														if base.Ui32(int32(1)) < base.Ui32(v158-int32(45)) {
														} else {
															v173 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v173)
														}
													} else {
														v175 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v175)
													}
												}
												v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
												if v177 == int32(0) {
												} else {
													if base.Ui32(int32(127)) < base.Ui32(v177) {
													} else {
														v182 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v182)
														if base.Ui32(int32(10)) <= base.Ui32(v177-int32(48)) {
															if base.Ui32(int32(1)) < base.Ui32(v177-int32(45)) {
															} else {
																v192 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v192)
															}
														} else {
															v194 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v194)
														}
													}
													v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
													if base.Ui32(v196-int32(128)) < base.Ui32(int32(-127)) {
													} else {
														v201 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v201)
														if base.Ui32(int32(10)) <= base.Ui32(v196-int32(48)) {
															if base.Ui32(int32(1)) < base.Ui32(v196-int32(45)) {
															} else {
																v211 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v211)
															}
														} else {
															v213 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v213)
														}
													}
												}
											}
										}
									}
								}
								base.MemoryCopy(m, v31, v11+int32(8), int32(88))
								v226 = v92
								m.G0 = v11 + int32(96)
								return v226
							} else {
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 24, 4)))
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 136, 4)))
								v79 = v72 + int32(129)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4))) = v79
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4)))
								v84 = m.T0[v77].(func(*base.Module, int32, int32) int32)(m, v81, v79*int32(88))
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4))) = v84
									if v84 == int32(0) {
										v226 = v2
									} else {
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4)))
										v90 = v89
										v91 = v84
										v92 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4))) = v90 + v92
										v96 = int32(88)
										base.MemoryCopy(m, v91+v90*v96, v31, v96)
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
										if v101 == int32(0) {
										} else {
											if base.Ui32(int32(127)) < base.Ui32(v101) {
											} else {
												v106 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v106)
												if base.Ui32(v101-int32(48)) <= base.Ui32(int32(9)) {
													v112 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v112)
												} else {
													if base.Ui32(int32(1)) < base.Ui32(v101-int32(45)) {
													} else {
														v118 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v118)
													}
												}
											}
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
											if v120 == int32(0) {
											} else {
												if base.Ui32(int32(127)) < base.Ui32(v120) {
												} else {
													v125 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v125)
													if base.Ui32(int32(10)) <= base.Ui32(v120-int32(48)) {
														if base.Ui32(int32(1)) < base.Ui32(v120-int32(45)) {
														} else {
															v135 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v135)
														}
													} else {
														v137 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v137)
													}
												}
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
												if v139 == int32(0) {
												} else {
													if base.Ui32(int32(127)) < base.Ui32(v139) {
													} else {
														v144 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v144)
														if base.Ui32(int32(10)) <= base.Ui32(v139-int32(48)) {
															if base.Ui32(int32(1)) < base.Ui32(v139-int32(45)) {
															} else {
																v154 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v154)
															}
														} else {
															v156 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v156)
														}
													}
													v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
													if v158 == int32(0) {
													} else {
														if base.Ui32(int32(127)) < base.Ui32(v158) {
														} else {
															v163 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v163)
															if base.Ui32(int32(10)) <= base.Ui32(v158-int32(48)) {
																if base.Ui32(int32(1)) < base.Ui32(v158-int32(45)) {
																} else {
																	v173 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v173)
																}
															} else {
																v175 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v175)
															}
														}
														v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
														if v177 == int32(0) {
														} else {
															if base.Ui32(int32(127)) < base.Ui32(v177) {
															} else {
																v182 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v182)
																if base.Ui32(int32(10)) <= base.Ui32(v177-int32(48)) {
																	if base.Ui32(int32(1)) < base.Ui32(v177-int32(45)) {
																	} else {
																		v192 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v192)
																	}
																} else {
																	v194 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v194)
																}
															}
															v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
															if base.Ui32(v196-int32(128)) < base.Ui32(int32(-127)) {
															} else {
																v201 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v201)
																if base.Ui32(int32(10)) <= base.Ui32(v196-int32(48)) {
																	if base.Ui32(int32(1)) < base.Ui32(v196-int32(45)) {
																	} else {
																		v211 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v211)
																	}
																} else {
																	v213 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v213)
																}
															}
														}
													}
												}
											}
										}
										base.MemoryCopy(m, v31, v11+int32(8), int32(88))
										v226 = v92
									}
									m.G0 = v11 + int32(96)
									return v226
								}
							}
						} else {
							v226 = v2
							m.G0 = v11 + int32(96)
							return v226
						}
					}
				}
			case 1:
				v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v51
				v53 = int32(24)
				base.Simd_p_fx1(m, l0)
				F_my_coll_lexem_next(m, l0+v53)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					return int32(0)
				} else {
					v61 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))) = uint8(v61)
					v67 = F_my_coll_parser_scan_character_list(m, l0, l0+int32(92), v61, int32(8432565))
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						return int32(0)
					} else {
						if v67 == int32(0) {
							v226 = v2
							m.G0 = v11 + int32(96)
							return v226
						} else {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
							if base.Ui32(v72) < base.Ui32(v73) {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4)))
								v90 = v72
								v91 = v75
								v92 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4))) = v90 + v92
								v96 = int32(88)
								base.MemoryCopy(m, v91+v90*v96, v31, v96)
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
								if v101 == int32(0) {
								} else {
									if base.Ui32(int32(127)) < base.Ui32(v101) {
									} else {
										v106 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v106)
										if base.Ui32(v101-int32(48)) <= base.Ui32(int32(9)) {
											v112 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v112)
										} else {
											if base.Ui32(int32(1)) < base.Ui32(v101-int32(45)) {
											} else {
												v118 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v118)
											}
										}
									}
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
									if v120 == int32(0) {
									} else {
										if base.Ui32(int32(127)) < base.Ui32(v120) {
										} else {
											v125 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v125)
											if base.Ui32(int32(10)) <= base.Ui32(v120-int32(48)) {
												if base.Ui32(int32(1)) < base.Ui32(v120-int32(45)) {
												} else {
													v135 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v135)
												}
											} else {
												v137 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v137)
											}
										}
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
										if v139 == int32(0) {
										} else {
											if base.Ui32(int32(127)) < base.Ui32(v139) {
											} else {
												v144 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v144)
												if base.Ui32(int32(10)) <= base.Ui32(v139-int32(48)) {
													if base.Ui32(int32(1)) < base.Ui32(v139-int32(45)) {
													} else {
														v154 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v154)
													}
												} else {
													v156 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v156)
												}
											}
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
											if v158 == int32(0) {
											} else {
												if base.Ui32(int32(127)) < base.Ui32(v158) {
												} else {
													v163 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v163)
													if base.Ui32(int32(10)) <= base.Ui32(v158-int32(48)) {
														if base.Ui32(int32(1)) < base.Ui32(v158-int32(45)) {
														} else {
															v173 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v173)
														}
													} else {
														v175 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v175)
													}
												}
												v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
												if v177 == int32(0) {
												} else {
													if base.Ui32(int32(127)) < base.Ui32(v177) {
													} else {
														v182 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v182)
														if base.Ui32(int32(10)) <= base.Ui32(v177-int32(48)) {
															if base.Ui32(int32(1)) < base.Ui32(v177-int32(45)) {
															} else {
																v192 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v192)
															}
														} else {
															v194 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v194)
														}
													}
													v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
													if base.Ui32(v196-int32(128)) < base.Ui32(int32(-127)) {
													} else {
														v201 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v201)
														if base.Ui32(int32(10)) <= base.Ui32(v196-int32(48)) {
															if base.Ui32(int32(1)) < base.Ui32(v196-int32(45)) {
															} else {
																v211 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v211)
															}
														} else {
															v213 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v213)
														}
													}
												}
											}
										}
									}
								}
								base.MemoryCopy(m, v31, v11+int32(8), int32(88))
								v226 = v92
								m.G0 = v11 + int32(96)
								return v226
							} else {
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 24, 4)))
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 136, 4)))
								v79 = v72 + int32(129)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4))) = v79
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4)))
								v84 = m.T0[v77].(func(*base.Module, int32, int32) int32)(m, v81, v79*int32(88))
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4))) = v84
									if v84 == int32(0) {
										v226 = v2
									} else {
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4)))
										v90 = v89
										v91 = v84
										v92 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4))) = v90 + v92
										v96 = int32(88)
										base.MemoryCopy(m, v91+v90*v96, v31, v96)
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
										if v101 == int32(0) {
										} else {
											if base.Ui32(int32(127)) < base.Ui32(v101) {
											} else {
												v106 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v106)
												if base.Ui32(v101-int32(48)) <= base.Ui32(int32(9)) {
													v112 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v112)
												} else {
													if base.Ui32(int32(1)) < base.Ui32(v101-int32(45)) {
													} else {
														v118 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v118)
													}
												}
											}
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
											if v120 == int32(0) {
											} else {
												if base.Ui32(int32(127)) < base.Ui32(v120) {
												} else {
													v125 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v125)
													if base.Ui32(int32(10)) <= base.Ui32(v120-int32(48)) {
														if base.Ui32(int32(1)) < base.Ui32(v120-int32(45)) {
														} else {
															v135 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v135)
														}
													} else {
														v137 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v137)
													}
												}
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
												if v139 == int32(0) {
												} else {
													if base.Ui32(int32(127)) < base.Ui32(v139) {
													} else {
														v144 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v144)
														if base.Ui32(int32(10)) <= base.Ui32(v139-int32(48)) {
															if base.Ui32(int32(1)) < base.Ui32(v139-int32(45)) {
															} else {
																v154 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v154)
															}
														} else {
															v156 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v156)
														}
													}
													v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
													if v158 == int32(0) {
													} else {
														if base.Ui32(int32(127)) < base.Ui32(v158) {
														} else {
															v163 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v163)
															if base.Ui32(int32(10)) <= base.Ui32(v158-int32(48)) {
																if base.Ui32(int32(1)) < base.Ui32(v158-int32(45)) {
																} else {
																	v173 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v173)
																}
															} else {
																v175 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v175)
															}
														}
														v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
														if v177 == int32(0) {
														} else {
															if base.Ui32(int32(127)) < base.Ui32(v177) {
															} else {
																v182 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v182)
																if base.Ui32(int32(10)) <= base.Ui32(v177-int32(48)) {
																	if base.Ui32(int32(1)) < base.Ui32(v177-int32(45)) {
																	} else {
																		v192 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v192)
																	}
																} else {
																	v194 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v194)
																}
															}
															v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
															if base.Ui32(v196-int32(128)) < base.Ui32(int32(-127)) {
															} else {
																v201 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v201)
																if base.Ui32(int32(10)) <= base.Ui32(v196-int32(48)) {
																	if base.Ui32(int32(1)) < base.Ui32(v196-int32(45)) {
																	} else {
																		v211 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v211)
																	}
																} else {
																	v213 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v213)
																}
															}
														}
													}
												}
											}
										}
										base.MemoryCopy(m, v31, v11+int32(8), int32(88))
										v226 = v92
									}
									m.G0 = v11 + int32(96)
									return v226
								}
							}
						}
					}
				}
			default:
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4)))
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
				if base.Ui32(v72) < base.Ui32(v73) {
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4)))
					v90 = v72
					v91 = v75
					v92 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4))) = v90 + v92
					v96 = int32(88)
					base.MemoryCopy(m, v91+v90*v96, v31, v96)
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
					if v101 == int32(0) {
					} else {
						if base.Ui32(int32(127)) < base.Ui32(v101) {
						} else {
							v106 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v106)
							if base.Ui32(v101-int32(48)) <= base.Ui32(int32(9)) {
								v112 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v112)
							} else {
								if base.Ui32(int32(1)) < base.Ui32(v101-int32(45)) {
								} else {
									v118 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v118)
								}
							}
						}
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
						if v120 == int32(0) {
						} else {
							if base.Ui32(int32(127)) < base.Ui32(v120) {
							} else {
								v125 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v125)
								if base.Ui32(int32(10)) <= base.Ui32(v120-int32(48)) {
									if base.Ui32(int32(1)) < base.Ui32(v120-int32(45)) {
									} else {
										v135 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v135)
									}
								} else {
									v137 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v137)
								}
							}
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
							if v139 == int32(0) {
							} else {
								if base.Ui32(int32(127)) < base.Ui32(v139) {
								} else {
									v144 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v144)
									if base.Ui32(int32(10)) <= base.Ui32(v139-int32(48)) {
										if base.Ui32(int32(1)) < base.Ui32(v139-int32(45)) {
										} else {
											v154 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v154)
										}
									} else {
										v156 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v156)
									}
								}
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
								if v158 == int32(0) {
								} else {
									if base.Ui32(int32(127)) < base.Ui32(v158) {
									} else {
										v163 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v163)
										if base.Ui32(int32(10)) <= base.Ui32(v158-int32(48)) {
											if base.Ui32(int32(1)) < base.Ui32(v158-int32(45)) {
											} else {
												v173 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v173)
											}
										} else {
											v175 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v175)
										}
									}
									v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
									if v177 == int32(0) {
									} else {
										if base.Ui32(int32(127)) < base.Ui32(v177) {
										} else {
											v182 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v182)
											if base.Ui32(int32(10)) <= base.Ui32(v177-int32(48)) {
												if base.Ui32(int32(1)) < base.Ui32(v177-int32(45)) {
												} else {
													v192 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v192)
												}
											} else {
												v194 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v194)
											}
										}
										v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
										if base.Ui32(v196-int32(128)) < base.Ui32(int32(-127)) {
										} else {
											v201 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v201)
											if base.Ui32(int32(10)) <= base.Ui32(v196-int32(48)) {
												if base.Ui32(int32(1)) < base.Ui32(v196-int32(45)) {
												} else {
													v211 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v211)
												}
											} else {
												v213 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v213)
											}
										}
									}
								}
							}
						}
					}
					base.MemoryCopy(m, v31, v11+int32(8), int32(88))
					v226 = v92
					m.G0 = v11 + int32(96)
					return v226
				} else {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 24, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 136, 4)))
					v79 = v72 + int32(129)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4))) = v79
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4)))
					v84 = m.T0[v77].(func(*base.Module, int32, int32) int32)(m, v81, v79*int32(88))
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4))) = v84
						if v84 == int32(0) {
							v226 = v2
						} else {
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4)))
							v90 = v89
							v91 = v84
							v92 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4))) = v90 + v92
							v96 = int32(88)
							base.MemoryCopy(m, v91+v90*v96, v31, v96)
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
							if v101 == int32(0) {
							} else {
								if base.Ui32(int32(127)) < base.Ui32(v101) {
								} else {
									v106 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v106)
									if base.Ui32(v101-int32(48)) <= base.Ui32(int32(9)) {
										v112 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v112)
									} else {
										if base.Ui32(int32(1)) < base.Ui32(v101-int32(45)) {
										} else {
											v118 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v118)
										}
									}
								}
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
								if v120 == int32(0) {
								} else {
									if base.Ui32(int32(127)) < base.Ui32(v120) {
									} else {
										v125 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v125)
										if base.Ui32(int32(10)) <= base.Ui32(v120-int32(48)) {
											if base.Ui32(int32(1)) < base.Ui32(v120-int32(45)) {
											} else {
												v135 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v135)
											}
										} else {
											v137 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v137)
										}
									}
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
									if v139 == int32(0) {
									} else {
										if base.Ui32(int32(127)) < base.Ui32(v139) {
										} else {
											v144 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v144)
											if base.Ui32(int32(10)) <= base.Ui32(v139-int32(48)) {
												if base.Ui32(int32(1)) < base.Ui32(v139-int32(45)) {
												} else {
													v154 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v154)
												}
											} else {
												v156 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v156)
											}
										}
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
										if v158 == int32(0) {
										} else {
											if base.Ui32(int32(127)) < base.Ui32(v158) {
											} else {
												v163 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v163)
												if base.Ui32(int32(10)) <= base.Ui32(v158-int32(48)) {
													if base.Ui32(int32(1)) < base.Ui32(v158-int32(45)) {
													} else {
														v173 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v173)
													}
												} else {
													v175 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v175)
												}
											}
											v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
											if v177 == int32(0) {
											} else {
												if base.Ui32(int32(127)) < base.Ui32(v177) {
												} else {
													v182 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v182)
													if base.Ui32(int32(10)) <= base.Ui32(v177-int32(48)) {
														if base.Ui32(int32(1)) < base.Ui32(v177-int32(45)) {
														} else {
															v192 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v192)
														}
													} else {
														v194 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v194)
													}
												}
												v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
												if base.Ui32(v196-int32(128)) < base.Ui32(int32(-127)) {
												} else {
													v201 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 32, 1))) = uint8(v201)
													if base.Ui32(int32(10)) <= base.Ui32(v196-int32(48)) {
														if base.Ui32(int32(1)) < base.Ui32(v196-int32(45)) {
														} else {
															v211 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 1))) = uint8(v211)
														}
													} else {
														v213 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 33, 1))) = uint8(v213)
													}
												}
											}
										}
									}
								}
							}
							base.MemoryCopy(m, v31, v11+int32(8), int32(88))
							v226 = v92
						}
						m.G0 = v11 + int32(96)
						return v226
					}
				}
			}
		}
	}
}
func F_my_crc32c(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int64
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v36 int64
	_ = v36
	var v39 int64
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v60 int64
	_ = v60
	var v64 int32
	_ = v64
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v69 int64
	_ = v69
	var v74 int64
	_ = v74
	var v81 int64
	_ = v81
	var v82 int64
	_ = v82
	var v87 int64
	_ = v87
	var v94 int64
	_ = v94
	var v95 int64
	_ = v95
	var v100 int64
	_ = v100
	var v107 int64
	_ = v107
	var v108 int64
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int64
	_ = v115
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v245 int64
	_ = v245
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v319 int32
	_ = v319
	var v320 int64
	_ = v320
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int64
	_ = v332
	var v333 int32
	_ = v333
	var v335 int64
	_ = v335
	var v342 int64
	_ = v342
	var v345 int64
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int64
	_ = v353
	var v359 int32
	_ = v359
	var v362 int64
	_ = v362
	var v365 int64
	_ = v365
	var v366 int64
	_ = v366
	var v370 int32
	_ = v370
	var v372 int64
	_ = v372
	var v373 int64
	_ = v373
	var v375 int64
	_ = v375
	var v380 int64
	_ = v380
	var v387 int64
	_ = v387
	var v388 int64
	_ = v388
	var v393 int64
	_ = v393
	var v400 int64
	_ = v400
	var v401 int64
	_ = v401
	var v406 int64
	_ = v406
	var v413 int64
	_ = v413
	var v414 int64
	_ = v414
	var v416 int32
	_ = v416
	var v421 int64
	_ = v421
	v9 = base.I64_extend_i32_u(l0 ^ int32(-1))
	v10 = l1 + l2
	v14 = (l1 + int32(15)) & int32(-16)
	if base.Ui32(v10) < base.Ui32(v14) {
		v114 = l1
		v115 = v9
	} else {
		if l1 == v14 {
			v114 = l1
			v115 = v9
		} else {
			v17 = int32(0)
			v20 = (v17 - l1) & int32(3)
			if v20 == v17 {
				v44 = l1
				v47 = v9
			} else {
				v23 = l1
				v26 = v9
				v27 = v20
				for {
					v29 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
					v36 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v29^v26&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
					v39 = v36 ^ int64(base.Ui64(v26)>>(uint(int64(8))%64))
					v40 = int32(1)
					v41 = v23 + v40
					v43 = v27 - v40
					if v43 != 0 {
						v23 = v41
						v26 = v39
						v27 = v43
						continue
					} else {
						break
					}
					break
				}
				v44 = v41
				v47 = v39
			}
			if base.Ui32(int32(-4)) < base.Ui32(l1-v14) {
				v114 = v14
				v115 = v47
			} else {
				v53 = v44
				v56 = v47
				for {
					v59 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
					v60 = int64(255)
					v64 = int32(2)
					v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v59^v56&v60)<<(uint(v64)%32))), 16320896, 4))))
					v67 = int64(8)
					v69 = v66 ^ int64(base.Ui64(v56)>>(uint(v67)%64))
					v74 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(1))), 0, 1))))
					v81 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v74^v69&v60)<<(uint(v64)%32))), 16320896, 4))))
					v82 = int64(base.Ui64(v69)>>(uint(v67)%64)) ^ v81
					v87 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v64)), 0, 1))))
					v94 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v87^v82&v60)<<(uint(v64)%32))), 16320896, 4))))
					v95 = int64(base.Ui64(v82)>>(uint(v67)%64)) ^ v94
					v100 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(3))), 0, 1))))
					v107 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v100^v95&v60)<<(uint(v64)%32))), 16320896, 4))))
					v108 = int64(base.Ui64(v95)>>(uint(v67)%64)) ^ v107
					v110 = v53 + int32(4)
					if v110 != v14 {
						v53 = v110
						v56 = v108
						continue
					} else {
						break
					}
					break
				}
				v114 = v14
				v115 = v108
			}
		}
	}
	v118 = v10 - v114
	if int32(16) <= v118 {
		v123 = base.I32_wrap_i64(v115)
		v125 = v114
		v127 = v10 - v114
		for {
			v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(12))), 0, 4)))
			v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(8))), 0, 4)))
			v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(4))), 0, 4)))
			v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
			v139 = v138 ^ v123
			v140 = int32(6)
			v142 = int32(1020)
			v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v139)>>(uint(v140)%32))&v142)), 16322944, 4)))
			v145 = int32(255)
			v147 = int32(2)
			v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139&v145<<(uint(v147)%32))), 16321920, 4)))
			v151 = int32(14)
			v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v139)>>(uint(v151)%32))&v142)), 16323968, 4)))
			v157 = int32(22)
			v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v139)>>(uint(v157)%32))&v142)), 16320896, 4)))
			v163 = v137 ^ (v144 ^ v149 ^ v155 ^ v161)
			v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v163)>>(uint(v140)%32))&v142)), 16322944, 4)))
			v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163&v145<<(uint(v147)%32))), 16321920, 4)))
			v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v163)>>(uint(v151)%32))&v142)), 16323968, 4)))
			v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v163)>>(uint(v157)%32))&v142)), 16320896, 4)))
			v187 = v134 ^ (v168 ^ v173 ^ v179 ^ v185)
			v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v187)>>(uint(v140)%32))&v142)), 16322944, 4)))
			v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187&v145<<(uint(v147)%32))), 16321920, 4)))
			v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v187)>>(uint(v151)%32))&v142)), 16323968, 4)))
			v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v187)>>(uint(v157)%32))&v142)), 16320896, 4)))
			v211 = v131 ^ (v192 ^ v197 ^ v203 ^ v209)
			v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v211)>>(uint(v140)%32))&v142)), 16322944, 4)))
			v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211&v145<<(uint(v147)%32))), 16321920, 4)))
			v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v211)>>(uint(v151)%32))&v142)), 16323968, 4)))
			v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v211)>>(uint(v157)%32))&v142)), 16320896, 4)))
			v234 = v216 ^ v221 ^ v227 ^ v233
			v235 = int32(16)
			v236 = v125 + v235
			v238 = v127 - v235
			if int32(15) < v238 {
				v123 = v234
				v125 = v236
				v127 = v238
				continue
			} else {
				break
			}
			break
		}
		v244 = v236
		v245 = base.I64_extend_i32_u(v234)
		v246 = v238
	} else {
		v244 = v114
		v245 = v115
		v246 = v118
	}
	if int32(8) <= v246 {
		v252 = base.I32_wrap_i64(v245)
		v254 = v244
		v256 = v10 - v244
		for {
			v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254+int32(4))), 0, 4)))
			v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
			v262 = v261 ^ v252
			v263 = int32(6)
			v265 = int32(1020)
			v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v262)>>(uint(v263)%32))&v265)), 16322944, 4)))
			v268 = int32(255)
			v270 = int32(2)
			v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262&v268<<(uint(v270)%32))), 16321920, 4)))
			v274 = int32(14)
			v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v262)>>(uint(v274)%32))&v265)), 16323968, 4)))
			v280 = int32(22)
			v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v262)>>(uint(v280)%32))&v265)), 16320896, 4)))
			v286 = v260 ^ (v267 ^ v272 ^ v278 ^ v284)
			v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v286)>>(uint(v263)%32))&v265)), 16322944, 4)))
			v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286&v268<<(uint(v270)%32))), 16321920, 4)))
			v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v286)>>(uint(v274)%32))&v265)), 16323968, 4)))
			v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v286)>>(uint(v280)%32))&v265)), 16320896, 4)))
			v309 = v291 ^ v296 ^ v302 ^ v308
			v310 = int32(8)
			v311 = v254 + v310
			v313 = v256 - v310
			if int32(7) < v313 {
				v252 = v309
				v254 = v311
				v256 = v313
				continue
			} else {
				break
			}
			break
		}
		v319 = v311
		v320 = base.I64_extend_i32_u(v309)
	} else {
		v319 = v244
		v320 = v245
	}
	if v319 == v10 {
		v421 = v320
	} else {
		v326 = (v10 - v319) & int32(3)
		if v326 == int32(0) {
			v350 = v319
			v353 = v320
		} else {
			v329 = v319
			v332 = v320
			v333 = v326
			for {
				v335 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 1))))
				v342 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v335^v332&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
				v345 = v342 ^ int64(base.Ui64(v332)>>(uint(int64(8))%64))
				v346 = int32(1)
				v347 = v329 + v346
				v349 = v333 - v346
				if v349 != 0 {
					v329 = v347
					v332 = v345
					v333 = v349
					continue
				} else {
					break
				}
				break
			}
			v350 = v347
			v353 = v345
		}
		if base.Ui32(int32(-4)) < base.Ui32(v319-v10) {
			v421 = v353
		} else {
			v359 = v350
			v362 = v353
			for {
				v365 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))))
				v366 = int64(255)
				v370 = int32(2)
				v372 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v365^v362&v366)<<(uint(v370)%32))), 16320896, 4))))
				v373 = int64(8)
				v375 = v372 ^ int64(base.Ui64(v362)>>(uint(v373)%64))
				v380 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359+int32(1))), 0, 1))))
				v387 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v380^v375&v366)<<(uint(v370)%32))), 16320896, 4))))
				v388 = int64(base.Ui64(v375)>>(uint(v373)%64)) ^ v387
				v393 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359+v370)), 0, 1))))
				v400 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v393^v388&v366)<<(uint(v370)%32))), 16320896, 4))))
				v401 = int64(base.Ui64(v388)>>(uint(v373)%64)) ^ v400
				v406 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359+int32(3))), 0, 1))))
				v413 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v406^v401&v366)<<(uint(v370)%32))), 16320896, 4))))
				v414 = int64(base.Ui64(v401)>>(uint(v373)%64)) ^ v413
				v416 = v359 + int32(4)
				if v416 != v10 {
					v359 = v416
					v362 = v414
					continue
				} else {
					break
				}
				break
			}
			v421 = v414
		}
	}
	return base.I32_wrap_i64(v421) ^ int32(-1)
}
func F_my_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126856, 0, 4)))
	if l1 != 0 {
		v12 = l1
	} else {
		v12 = v11
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v12
	v16 = F___wrap_open(m, l0, l2|int32(1073745920), v8)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if l3&int32(32768) == int32(0) {
		} else {
		}
		v28 = F_my_register_filename(m, v16, l0, int32(2), int32(1), l3)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			m.G0 = v8 + int32(16)
			return v28
		}
	}
}
func F_my_dir(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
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
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int64
	_ = v329
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	v13 = m.G0
	v15 = v13 - int32(704)
	m.G0 = v15
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = l0
	goto L3
L2:
	;
	v21 = int32(8861934)
	goto L3
L3:
	;
	goto L6
L4:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40-int32(1))), 0, 1))))
	if v46 != int32(47) {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	goto L4
L6:
	;
	v26 = v15 + int32(176)
	v27 = v21
	v28 = int32(513)
	goto L7
L7:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v30)
	if v30 == int32(0) {
		v40 = v26
		goto L5
	} else {
		goto L9
	}
L8:
	;
	v40 = v35
	goto L5
L9:
	;
	v34 = int32(1)
	v35 = v26 + v34
	v39 = v28 - v34
	if v39 != 0 {
		v26 = v35
		v27 = v27 + v34
		v28 = v39
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v49 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))) = uint16(v49)
	v53 = v40 + int32(1)
	goto L13
L12:
	;
	v53 = v40
	goto L13
L13:
	;
	v56 = F_opendir(m, v15+int32(176))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	m.G0 = v15 + int32(704)
	return v404
L15:
	;
	v384 = int32(0)
	if l1&int32(24) == v384 {
		v404 = v384
		goto L14
	} else {
		goto L112
	}
L16:
	;
	return int32(0)
L17:
	;
	if v56 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v62 = m.G1
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v64 = m.G1
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(368))), 0, 4)))
	goto L21
L19:
	;
	goto L20
L20:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893380, 0, 4)))
	v74 = F_my_malloc(m, int32(72), l1|int32(32))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L16
	} else {
		goto L22
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v63
	goto L15
L22:
	;
	if v74 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893380, 0, 4)))
	v78 = int32(8)
	v79 = v74 + v78
	v84 = F_init_dynamic_array2(m, v77, v79, v78, int32(0), int32(1024), int32(8192), l1)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L16
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
	F___wrap_free(m, v366)
	mBase = m.M
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 32, 4)))
	F___wrap_free(m, v368)
	mBase = m.M
	F___wrap_free(m, v56)
	mBase = m.M
	v371 = F___wrap_close(m, v365)
	mBase = m.M
	goto L111
L26:
	;
	F_delete_dynamic(m, v79)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L16
	} else {
		goto L108
	}
L27:
	;
	if v84 != 0 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893380, 0, 4)))
	v89 = v74 + int32(36)
	v90 = int32(32768)
	F_init_alloc_root(m, v87, v89, v90, v90, l1)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L16
	} else {
		goto L29
	}
L29:
	;
	v94 = F_readdir(m, v56)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L16
	} else {
		goto L31
	}
L30:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
	F___wrap_free(m, v315)
	mBase = m.M
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 32, 4)))
	F___wrap_free(m, v317)
	mBase = m.M
	F___wrap_free(m, v56)
	mBase = m.M
	v320 = F___wrap_close(m, v314)
	mBase = m.M
	goto L103
L31:
	;
	if v94 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v98 = m.G1
	if l1&int32(16384) == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v105 = v94
	goto L36
L34:
	;
	goto L35
L35:
	;
	if l1&int32(24) != 0 {
		goto L50
	} else {
		goto L51
	}
L36:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 9, 1))))
	if v115 != int32(46) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v142 = F_readdir(m, v56)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L16
	} else {
		goto L48
	}
L39:
	;
	v129 = F_strdup_root(m, v89, v105+int32(9))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L16
	} else {
		goto L44
	}
L40:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 10, 1))))
	if v118 == int32(0) {
		goto L38
	} else {
		goto L41
	}
L41:
	;
	if v118 != int32(46) {
		goto L39
	} else {
		goto L42
	}
L42:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 11, 1))))
	if v123 == int32(0) {
		goto L38
	} else {
		goto L43
	}
L43:
	;
	goto L39
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 696, 4))) = v129
	if v129 == int32(0) {
		goto L26
	} else {
		goto L45
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 700, 4))) = int32(0)
	v138 = F_insert_dynamic(m, v79, v15+int32(696))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L16
	} else {
		goto L46
	}
L46:
	;
	if v138 != 0 {
		goto L26
	} else {
		goto L47
	}
L47:
	;
	goto L38
L48:
	;
	if v142 != 0 {
		v105 = v142
		goto L36
	} else {
		goto L49
	}
L49:
	;
	goto L30
L50:
	;
	v148 = v94
	goto L53
L51:
	;
	goto L52
L52:
	;
	v233 = v94
	goto L79
L53:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 9, 1))))
	if v158 != int32(46) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v229 = F_readdir(m, v56)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L16
	} else {
		goto L77
	}
L56:
	;
	base.MemoryFill(m, v15+int32(32), int32(0), int32(144))
	v176 = v148 + int32(9)
	v177 = F___stpcpy(m, v53, v176)
	mBase = m.M
	goto L61
L57:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 10, 1))))
	if v161 == int32(0) {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	if v161 != int32(46) {
		goto L56
	} else {
		goto L59
	}
L59:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 11, 1))))
	if v166 == int32(0) {
		goto L55
	} else {
		goto L60
	}
L60:
	;
	goto L56
L61:
	;
	v182 = F_stat(m, v15+int32(176), v15+int32(32))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L16
	} else {
		goto L62
	}
L62:
	;
	if v182 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v185 = m.G1
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(368))), 0, 4)))
	goto L66
L64:
	;
	goto L65
L65:
	;
	v208 = F_access(m, v15+int32(176), int32(4))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L16
	} else {
		goto L69
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = v184
	v190 = m.G1
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+int32(368))), 0, 4)))
	goto L67
L67:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v15 + int32(176)
	F_my_error(m, int32(13), int32(4), v15+int32(16))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L16
	} else {
		goto L68
	}
L68:
	;
	goto L55
L69:
	;
	if v208 != 0 {
		goto L55
	} else {
		goto L70
	}
L70:
	;
	v210 = F_strdup_root(m, v89, v176)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L16
	} else {
		goto L71
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 696, 4))) = v210
	if v210 == int32(0) {
		goto L26
	} else {
		goto L72
	}
L72:
	;
	v218 = F_memdup_root(m, v89, v15+int32(32), int32(144))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L16
	} else {
		goto L73
	}
L73:
	;
	if v218 == int32(0) {
		goto L26
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 700, 4))) = v218
	v225 = F_insert_dynamic(m, v79, v15+int32(696))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L16
	} else {
		goto L75
	}
L75:
	;
	if v225 != 0 {
		goto L26
	} else {
		goto L76
	}
L76:
	;
	goto L55
L77:
	;
	if v229 != 0 {
		v148 = v229
		goto L53
	} else {
		goto L78
	}
L78:
	;
	goto L30
L79:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 9, 1))))
	if v243 != int32(46) {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	goto L30
L81:
	;
	v299 = F_readdir(m, v56)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L16
	} else {
		goto L101
	}
L82:
	;
	base.MemoryFill(m, v15+int32(32), int32(0), int32(144))
	v261 = v233 + int32(9)
	v262 = F___stpcpy(m, v53, v261)
	mBase = m.M
	goto L87
L83:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 10, 1))))
	if v246 == int32(0) {
		goto L81
	} else {
		goto L84
	}
L84:
	;
	if v246 != int32(46) {
		goto L82
	} else {
		goto L85
	}
L85:
	;
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 11, 1))))
	if v251 == int32(0) {
		goto L81
	} else {
		goto L86
	}
L86:
	;
	goto L82
L87:
	;
	v267 = F_stat(m, v15+int32(176), v15+int32(32))
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L16
	} else {
		goto L88
	}
L88:
	;
	if v267 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v270 = m.G1
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+int32(368))), 0, 4)))
	goto L92
L90:
	;
	goto L91
L91:
	;
	v278 = F_access(m, v15+int32(176), int32(4))
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L16
	} else {
		goto L93
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = v269
	goto L81
L93:
	;
	if v278 != 0 {
		goto L81
	} else {
		goto L94
	}
L94:
	;
	v280 = F_strdup_root(m, v89, v261)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L16
	} else {
		goto L95
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 696, 4))) = v280
	if v280 == int32(0) {
		goto L26
	} else {
		goto L96
	}
L96:
	;
	v288 = F_memdup_root(m, v89, v15+int32(32), int32(144))
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L16
	} else {
		goto L97
	}
L97:
	;
	if v288 == int32(0) {
		goto L26
	} else {
		goto L98
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 700, 4))) = v288
	v295 = F_insert_dynamic(m, v79, v15+int32(696))
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L16
	} else {
		goto L99
	}
L99:
	;
	if v295 != 0 {
		goto L26
	} else {
		goto L100
	}
L100:
	;
	goto L81
L101:
	;
	if v299 != 0 {
		v233 = v299
		goto L79
	} else {
		goto L102
	}
L102:
	;
	goto L80
L103:
	;
	if l1&int32(8192) != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4)))
	F_my_qsort(m, v323, v324, v325, int32(662))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L16
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v329 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = v329
	v404 = v74
	goto L14
L107:
	;
	goto L106
L108:
	;
	F_free_root(m, v74+int32(36), int32(0))
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L16
	} else {
		goto L109
	}
L109:
	;
	F_my_free(m, v74)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L16
	} else {
		goto L110
	}
L110:
	;
	goto L25
L111:
	;
	goto L15
L112:
	;
	v389 = m.G1
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+int32(368))), 0, 4)))
	goto L113
L113:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v393
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = l0
	F_my_error(m, int32(12), int32(4), v15)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L16
	} else {
		goto L114
	}
L114:
	;
	v404 = v384
	goto L14
}
func F_my_fill_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	if l2 != 0 {
		base.MemoryFill(m, l1, l3, l2)
	} else {
	}
	return
}
func F_my_fill_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	v4 = l3
	if base.Ui32(l2) < base.Ui32(int32(2)) {
	} else {
		v13 = int32(base.Ui32(v4) >> (uint(int32(8)) % 32))
		v15 = l2 - int32(2)
		if base.Ui32(v15) < base.Ui32(int32(30)) {
			v50 = l1
			v52 = l2
			v59 = v50
			v61 = v52
			for {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v13)
				v69 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v69)), 0, 1))) = uint8(v4)
				v72 = int32(2)
				v75 = v61 - v72
				if base.Ui32(v69) < base.Ui32(v75) {
					v59 = v59 + v72
					v61 = v75
					continue
				} else {
					break
				}
				break
			}
		} else {
			v21, v21__h = base.Simd_p_fx208(m, v13, v4)
			v22 = int32(1)
			v25 = int32(base.Ui32(v15)>>(uint(v22)%32)) + v22
			v27 = v25 & int32(-16)
			v29 = v27 << (uint(v22) % 32)
			v33 = l1
			v39 = v27
			for {
				base.Simd_p_v128_store(m, v33, int32(0), v21, v21__h)
				v43 = int32(16)
				base.Simd_p_v128_store(m, v33, v43, v21, v21__h)
				v48 = v39 - v43
				if v48 != 0 {
					v33 = v33 + int32(32)
					v39 = v48
					continue
				} else {
					break
				}
				break
			}
			if v27 == v25 {
			} else {
				v50 = v29 + l1
				v52 = l2 - v29
				v59 = v50
				v61 = v52
				for {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v13)
					v69 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v69)), 0, 1))) = uint8(v4)
					v72 = int32(2)
					v75 = v61 - v72
					if base.Ui32(v69) < base.Ui32(v75) {
						v59 = v59 + v72
						v61 = v75
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	return
}
func F_my_get_ptr(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v7 int64
	_ = v7
	var v9 int64
	_ = v9
	var v11 int64
	_ = v11
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v43 int64
	_ = v43
	var v52 int64
	_ = v52
	var v60 int64
	_ = v60
	var v66 int64
	_ = v66
	var v73 int64
	_ = v73
	var v83 int64
	_ = v83
	var v94 int64
	_ = v94
	var v107 int64
	_ = v107
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v126 int64
	_ = v126
	var v127 int64
	_ = v127
	var v131 int64
	_ = v131
	var v135 int64
	_ = v135
	var v140 int64
	_ = v140
	var v141 int64
	_ = v141
	var v145 int64
	_ = v145
	var v150 int64
	_ = v150
	var v151 int64
	_ = v151
	var v156 int64
	_ = v156
	var v157 int64
	_ = v157
	switch l1 - int32(1) {
	case 0:
		v156 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
		v157 = v156
		return v157
	case 1:
		v150 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
		v151 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
		return v150 | v151<<(uint(int64(8))%64)
	case 2:
		v140 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
		v141 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
		v145 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
		return v140 | v141<<(uint(int64(8))%64) | v145<<(uint(int64(16))%64)
	case 3:
		v126 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
		v127 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
		v131 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
		v135 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
		return v126 | v127<<(uint(int64(8))%64) | v131<<(uint(int64(16))%64) | v135<<(uint(int64(24))%64)
	case 4:
		v107 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
		v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1))), 0, 4)))
		v118 = int32(8)
		return v107<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v112^base.I32_rotr(v112, int32(16)))&int32(-16711936))>>(uint(v118)%32))^base.I32_rotr(v112, v118))
	case 5:
		v73 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
		v83 = int64(8)
		v94 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 2))))
		return v73<<(uint(int64(40))%64)&int64(280375465082880) | v73<<(uint(int64(24))%64)&int64(1095216660480) | (v73<<(uint(v83)%64)&int64(4278190080) | int64(base.Ui64(v73)>>(uint(v83)%64))&int64(16711680) | (v94<<(uint(v83)%64)&int64(65280) | int64(base.Ui64(v94<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	case 6:
		v43 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
		v52 = int64(16)
		v60 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
		v66 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
		return v43<<(uint(int64(48))%64)&int64(71776119061217280) | (v43<<(uint(int64(32))%64)&int64(280375465082880) | v43<<(uint(v52)%64)&int64(1095216660480)) | (v43&int64(4278190080) | v60<<(uint(v52)%64)&int64(16711680) | (v66 | v60&int64(65280)))
	case 7:
		v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		v7 = int64(56)
		v9 = int64(65280)
		v11 = int64(40)
		v14 = int64(16711680)
		v16 = int64(24)
		v18 = int64(4278190080)
		v20 = int64(8)
		return v6<<(uint(v7)%64) | v6&v9<<(uint(v11)%64) | (v6&v14<<(uint(v16)%64) | v6&v18<<(uint(v20)%64)) | (int64(base.Ui64(v6)>>(uint(v20)%64))&v18 | int64(base.Ui64(v6)>>(uint(v16)%64))&v14 | (int64(base.Ui64(v6)>>(uint(v11)%64))&v9 | int64(base.Ui64(v6)>>(uint(v7)%64))))
	default:
		v157 = int64(0)
		return v157
	}
}
func F_my_getwd(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l1 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v7 + int32(16)
	return v88
L2:
	;
	v88 = int32(-1)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18891776, 0, 1))))
	if v13 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v16 = l1 - int32(1)
	if v16 != 0 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	goto L7
L7:
	;
	if l1 == int32(1) {
		goto L17
	} else {
		goto L18
	}
L8:
	;
	v88 = v3
	goto L1
L9:
	;
	goto L8
L10:
	;
	v18 = l0
	v19 = int32(18891776)
	v20 = v16
	goto L13
L11:
	;
	v32 = l0
	goto L12
L12:
	;
	v36 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v36)
	goto L9
L13:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v22)
	if v22 == int32(0) {
		goto L9
	} else {
		goto L15
	}
L14:
	;
	v32 = v27
	goto L12
L15:
	;
	v26 = int32(1)
	v27 = v18 + v26
	v31 = v20 - v26
	if v31 != 0 {
		v18 = v27
		v19 = v19 + v26
		v20 = v31
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v88 = int32(-1)
	goto L1
L18:
	;
	goto L19
L19:
	;
	v47 = F_getcwd(m, l0, l1-int32(2))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	return int32(0)
L21:
	;
	v51 = F_strlen(m, l0)
	mBase = m.M
	v52 = v51 + l0
	goto L22
L22:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52-int32(1))), 0, 1))))
	if v55 != int32(47) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v58 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))) = uint16(v58)
	goto L25
L24:
	;
	goto L25
L25:
	;
	goto L28
L26:
	;
	v88 = v3
	goto L1
L27:
	;
	goto L26
L28:
	;
	v63 = int32(18891776)
	v64 = l0
	v65 = int32(511)
	goto L31
L30:
	;
	v81 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v81)
	goto L27
L31:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v67)
	if v67 == int32(0) {
		goto L27
	} else {
		goto L33
	}
L32:
	;
	goto L30
L33:
	;
	v71 = int32(1)
	v72 = v63 + v71
	v76 = v65 - v71
	if v76 != 0 {
		v63 = v72
		v64 = v64 + v71
		v65 = v76
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
}
func F_my_large_free(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = F___wrap_munmap(m, l0, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		if v8 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = l1
			v12 = m.G1
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v13
			F_my_error(m, int32(36), int32(128), v6)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519720, 0, 4)))
				m.T0[v24].(func(*base.Module, int64, int32))(m, int64(0)-base.I64_extend_i32_u(l1), int32(0))
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return
				} else {
					m.G0 = v6 + int32(16)
					return
				}
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519720, 0, 4)))
			m.T0[v24].(func(*base.Module, int64, int32))(m, int64(0)-base.I64_extend_i32_u(l1), int32(0))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return
			} else {
				m.G0 = v6 + int32(16)
				return
			}
		}
	}
}
func F_my_lengthsp_binary(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return l2
}
func F_my_make_scrambled_password_2(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v10 = m.G0
	v11 = int32(112)
	v12 = v10 - v11
	m.G0 = v12
	v15 = v12 + int32(12)
	v16 = F_wc_InitSha(m, v15)
	mBase = m.M
	v19 = F_wc_ShaUpdate(m, v15, l1, l2)
	mBase = m.M
	v22 = F_wc_ShaFinal(m, v15, l0)
	mBase = m.M
	m.G0 = v12 + v11
	v28 = m.G0
	v29 = int32(112)
	v30 = v28 - v29
	m.G0 = v30
	v33 = v30 + int32(12)
	v34 = F_wc_InitSha(m, v33)
	mBase = m.M
	v37 = F_wc_ShaUpdate(m, v33, l0, int32(20))
	mBase = m.M
	v40 = F_wc_ShaFinal(m, v33, v7)
	mBase = m.M
	m.G0 = v30 + v29
	v44 = int32(42)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v44)
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
	v47 = int32(15)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v49)
	v51 = int32(4)
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v46)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v53)
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1, 1))))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v58)
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v55)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v62)
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 1))))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v67)
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v64)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))) = uint8(v71)
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 3, 1))))
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v76)
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v73)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 1))) = uint8(v80)
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))))
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v85)
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v82)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))) = uint8(v89)
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 5, 1))))
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v94)
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v91)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v98)
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 6, 1))))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v103)
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v100)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v107)
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 7, 1))))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v112)
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v109)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 15, 1))) = uint8(v116)
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 1))))
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))) = uint8(v121)
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v118)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))) = uint8(v125)
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 9, 1))))
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v130)
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v127)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))) = uint8(v134)
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10, 1))))
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 1))) = uint8(v139)
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v136)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))) = uint8(v143)
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 11, 1))))
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v148)
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v145)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))) = uint8(v152)
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))))
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 1))) = uint8(v157)
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v154)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))) = uint8(v161)
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 13, 1))))
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v166)
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v163)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))) = uint8(v170)
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 14, 1))))
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 30, 1))) = uint8(v175)
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v172)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 29, 1))) = uint8(v179)
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))))
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v184)
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v181)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 31, 1))) = uint8(v188)
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))))
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 1))) = uint8(v193)
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v190)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 33, 1))) = uint8(v197)
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 17, 1))))
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))) = uint8(v202)
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v199)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 35, 1))) = uint8(v206)
	v208 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 1))) = uint8(v208)
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 18, 1))))
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 38, 1))) = uint8(v213)
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v210)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))) = uint8(v217)
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 19, 1))))
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219&v47)), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v222)
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v219)>>(uint(v51)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))) = uint8(v226)
	m.G0 = v7 + int32(32)
	return
}
func F_my_min_str_8bit_simple(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	if base.Ui32(l2) < base.Ui32(l3) {
		v6 = l2
	} else {
		v6 = l3
	}
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		base.MemoryFill(m, l1, v7, v6)
	} else {
	}
	return v6
}
func F_my_min_str_mb_simple(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v21 int32
	_ = v21
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v51 int32
	_ = v51
	var v65 int32
	_ = v65
	v5 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v10 = l1 + l2
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v9, l1, v10)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if l3 == int32(0) {
		v65 = v5
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return v65
L4:
	;
	if v13 <= int32(0) {
		v65 = v5
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v21 = l1 + v13
	if l3 == int32(1) {
		v51 = v21
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v65 = v51 - l1
	goto L3
L7:
	;
	if base.Ui32(l2) < base.Ui32(v13<<(uint(int32(1))%32)) {
		v51 = v21
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v31 = l1
	v34 = l3 - int32(2)
	goto L9
L9:
	;
	v39 = v31 + v13
	if v13 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v51 = v13 + v39
	goto L6
L11:
	;
	base.MemoryCopy(m, v39, l1, v13)
	goto L13
L12:
	;
	goto L13
L13:
	;
	if base.Ui32(v31+v13*int32(3)) <= base.Ui32(v10) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if v34 != int32(0) {
		v31 = v39
		v34 = v34 - int32(1)
		goto L9
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L10
L17:
	;
	goto L16
}
func F_my_net_read_packet_reallen(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v381 int32
	_ = v381
	v4 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v4
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v19 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v381
L2:
	;
	v24 = F__ZL12my_real_readP6st_netPmc(m, l0, v15+int32(12), l1)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v83 != 0 {
		goto L18
	} else {
		goto L19
	}
L5:
	;
	return int32(0)
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v24 == int32(16777215) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v36 = v4
	goto L10
L8:
	;
	v64 = v24
	goto L9
L9:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v74 = v73 + v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v74
	v76 = int32(-1)
	if v64 == v76 {
		v381 = v76
		goto L1
	} else {
		goto L17
	}
L10:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v44 = int32(16777215)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v43 + v44
	v48 = v36 + v44
	v52 = F__ZL12my_real_readP6st_netPmc(m, l0, v15+int32(12), int32(0))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L5
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v28
	if v52 != int32(-1) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	if v52 == int32(16777215) {
		v36 = v48
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v60 = v52 + v48
	goto L16
L15:
	;
	v60 = v52
	goto L16
L16:
	;
	v64 = v60
	goto L9
L17:
	;
	v80 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v74)), 0, 1))) = uint8(v80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v64
	v381 = v64
	goto L1
L18:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v85 = v84 - v83
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 77, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v86)), 0, 1))) = uint8(v88)
	v90 = v84
	v91 = v85
	goto L20
L19:
	;
	v90 = v4
	v91 = v4
	goto L20
L20:
	;
	v92 = v90 - v91
	if base.Ui32(v92) < base.Ui32(int32(4)) {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v351
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v351 - v352
	v363 = int32(4)
	v364 = v349 + v355 + v363
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v364
	v369 = v352 - (v349 + v356) - v363
	v370 = v364 + v369
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 77, 1))) = uint8(v371)
	v373 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 1))) = uint8(v373)
	v381 = v369
	goto L1
L22:
	;
	v349 = v344
	v351 = v336
	v352 = v337 + int32(4)
	v355 = v340
	v356 = v341
	goto L21
L23:
	;
	v336 = v322
	v337 = v164
	v340 = v327
	v341 = v168
	v344 = int32(0)
	goto L22
L24:
	;
	v304 = int32(1157)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v304
	v306 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v306)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401184, 0, 4)))
	if base.Ui32(int32(3)) < base.Ui32(v312) {
		goto L80
	} else {
		goto L81
	}
L25:
	;
	v160 = v150
	v162 = v151
	v164 = v158
	v168 = v155
	goto L51
L26:
	;
	if v91 != 0 {
		goto L41
	} else {
		goto L42
	}
L27:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v96 = v95 + v91
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(2))), 0, 1))))
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 2))))
	v103 = v99<<(uint(int32(16))%32) | v102
	if v103 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v336 = v90
	v337 = v91
	v340 = v95
	v341 = v4
	v344 = v91
	goto L22
L29:
	;
	goto L30
L30:
	;
	v107 = v103 + int32(4)
	if base.Ui32(v92) < base.Ui32(v107) {
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v109 = v91 + v107
	if v103 != int32(16777215) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v349 = v91
	v351 = v90
	v352 = v109
	v355 = v95
	v356 = int32(0)
	goto L21
L33:
	;
	goto L34
L34:
	;
	v113 = int32(4)
	if v91 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v150 = l1
	v151 = v90
	v155 = v113
	v158 = v109
	goto L25
L36:
	;
	goto L37
L37:
	;
	if v92 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	base.MemoryCopy(m, v95, v96, v92)
	goto L40
L39:
	;
	goto L40
L40:
	;
	v150 = l1
	v151 = v92
	v155 = v113
	v158 = int32(16777219)
	goto L25
L41:
	;
	if v92 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v126 = v90
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v126
	v128 = int32(-1)
	v131 = F__ZL12my_real_readP6st_netPmc(m, l0, v15+int32(12), l1)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L5
	} else {
		goto L47
	}
L44:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	base.MemoryCopy(m, v122, v122+v91, v92)
	goto L46
L45:
	;
	goto L46
L46:
	;
	v126 = v92
	goto L43
L47:
	;
	if v131 == int32(-1) {
		v381 = v128
		goto L1
	} else {
		goto L48
	}
L48:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v140 = F_my_uncompress(m, v135+v136, v131, v15+int32(12))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L5
	} else {
		goto L49
	}
L49:
	;
	if v140 != 0 {
		v298 = v128
		goto L24
	} else {
		goto L50
	}
L50:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v142 + v131
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v147 = int32(0)
	v150 = v147
	v151 = v145 + v126
	v155 = v147
	v158 = v147
	goto L25
L51:
	;
	v171 = v162 - v164
	if base.Ui32(int32(4)) <= base.Ui32(v171) {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v290 = int32(0)
	v349 = v290
	v351 = v283
	v352 = v285
	v355 = v289
	v356 = v290
	goto L21
L53:
	;
	if v168 != 0 {
		goto L73
	} else {
		goto L74
	}
L54:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v175 = v174 + v164
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+int32(2))), 0, 1))))
	v181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 2))))
	v182 = v178<<(uint(int32(16))%32) | v181
	if v182 == int32(0) {
		v322 = v162
		v327 = v174
		goto L23
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v162
	v192 = int32(-1)
	v196 = F__ZL12my_real_readP6st_netPmc(m, l0, v15+int32(12), base.I32_extend8_s(v160))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L5
	} else {
		goto L59
	}
L57:
	;
	v186 = v182 + int32(4)
	if base.Ui32(v186) <= base.Ui32(v171) {
		v267 = v160
		v269 = v162
		v270 = v171
		v272 = v182
		v274 = v186
		v276 = v175
		goto L53
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	if v196 == int32(-1) {
		v381 = v192
		goto L1
	} else {
		goto L60
	}
L60:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v205 = F_my_uncompress(m, v200+v201, v196, v15+int32(12))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L5
	} else {
		goto L61
	}
L61:
	;
	if v205 != 0 {
		v298 = v192
		goto L24
	} else {
		goto L62
	}
L62:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v207 + v196
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v215 = v210 + v162
	goto L63
L63:
	;
	v224 = v215 - v164
	if base.Ui32(v224) < base.Ui32(int32(4)) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v215
	v246 = int32(-1)
	v250 = F__ZL12my_real_readP6st_netPmc(m, l0, v15+int32(12), int32(0))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L5
	} else {
		goto L69
	}
L66:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v228 = v227 + v164
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(2))), 0, 1))))
	v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 2))))
	v235 = v231<<(uint(int32(16))%32) | v234
	if v235 == int32(0) {
		v322 = v215
		v327 = v227
		goto L23
	} else {
		goto L67
	}
L67:
	;
	v239 = v235 + int32(4)
	if base.Ui32(v224) < base.Ui32(v239) {
		goto L65
	} else {
		goto L68
	}
L68:
	;
	v267 = int32(0)
	v269 = v215
	v270 = v224
	v272 = v235
	v274 = v239
	v276 = v228
	goto L53
L69:
	;
	if v250 == int32(-1) {
		v381 = v246
		goto L1
	} else {
		goto L70
	}
L70:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v259 = F_my_uncompress(m, v254+v255, v250, v15+int32(12))
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L5
	} else {
		goto L71
	}
L71:
	;
	if v259 != 0 {
		v298 = v246
		goto L24
	} else {
		goto L72
	}
L72:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v261 + v250
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v215 = v264 + v215
	goto L63
L73:
	;
	if v270 != 0 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	v283 = v269
	v284 = v274
	goto L75
L75:
	;
	v285 = v164 + v284
	if v272 == int32(16777215) {
		v160 = v267
		v162 = v283
		v164 = v285
		v168 = int32(4)
		goto L51
	} else {
		goto L79
	}
L76:
	;
	base.MemoryCopy(m, v276, v276+int32(4), v270)
	goto L78
L77:
	;
	goto L78
L78:
	;
	v283 = v269 - int32(4)
	v284 = v272
	goto L75
L79:
	;
	goto L52
L80:
	;
	v315 = int32(64)
	goto L82
L81:
	;
	v315 = int32(0)
	goto L82
L82:
	;
	F_my_error(m, v304, v315, int32(0))
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L5
	} else {
		goto L83
	}
L83:
	;
	v381 = v298
	goto L1
}
func F_my_once_alloc_c(m *base.Module, l0 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_my_once_alloc(m, l0, int32(16))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F_my_random_bytes(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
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
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	v8 = F_wolfSSL_RAND_bytes(m, l0, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 == int32(1) {
			v335 = int32(0)
			return v335
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18969472, 0, 4)))
			v16 = int32(2)
			v17 = v15 << (uint(v16) % 32)
			v20 = int32(624)
			v21 = base.I32_rem_u_s(v15+int32(397), v20)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21<<(uint(v16)%32))), 18966976, 4)))
			v27 = int32(1)
			v30 = base.I32_rem_u_s(v15+v27, v20)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30<<(uint(v16)%32))), 18966976, 4)))
			if v33&v27 != 0 {
				v36 = int32(-1727483681)
			} else {
				v36 = int32(0)
			}
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 18966976, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 18966976, 4))) = v24 ^ v36 ^ int32(base.Ui32(v33&int32(2147483646)|v40&int32(-2147483648))>>(uint(int32(1))%32))
			v48 = int32(18969472)
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18969472, 0, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49<<(uint(int32(2))%32))), 18966976, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18969472, 0, 4))) = v30
			if int32(4) <= l1 {
				v62 = int32(base.Ui32(v52)>>(uint(int32(11))%32)) ^ v52
				v67 = v62<<(uint(int32(7))%32)&int32(-1658038656) ^ v62
				v72 = v67<<(uint(int32(15))%32)&int32(-272236544) ^ v67
				v76 = l0
				v78 = int32(base.Ui32(v72)>>(uint(int32(18))%32)) ^ v72
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = v78
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18969472, 0, 4)))
					v86 = int32(2)
					v87 = v85 << (uint(v86) % 32)
					v90 = int32(624)
					v91 = base.I32_rem_u_s(v85+int32(397), v90)
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91<<(uint(v86)%32))), 18966976, 4)))
					v97 = int32(1)
					v100 = base.I32_rem_u_s(v85+v97, v90)
					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100<<(uint(v86)%32))), 18966976, 4)))
					if v103&v97 != 0 {
						v106 = int32(-1727483681)
					} else {
						v106 = int32(0)
					}
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 18966976, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 18966976, 4))) = v94 ^ v106 ^ int32(base.Ui32(v103&int32(2147483646)|v110&int32(-2147483648))>>(uint(int32(1))%32))
					v118 = int32(18969472)
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18969472, 0, 4)))
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(int32(2))%32))), 18966976, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18969472, 0, 4))) = v100
					v127 = v122 ^ int32(base.Ui32(v122)>>(uint(int32(11))%32))
					v132 = v127<<(uint(int32(7))%32)&int32(-1658038656) ^ v127
					v137 = v132<<(uint(int32(15))%32)&int32(-272236544) ^ v132
					v142 = v76 + int32(4)
					if base.Ui32(v142) < base.Ui32(l0+l1-int32(3)) {
						v76 = v142
						v78 = int32(base.Ui32(v137)>>(uint(int32(18))%32)) ^ v137
						continue
					} else {
						break
					}
					break
				}
				v144 = v142
				v147 = v100
			} else {
				v144 = l0
				v147 = v30
			}
			v151 = int32(-101)
			v153 = base.I32_rem_s(l1, int32(4))
			switch v153 - int32(1) {
			case 0:
				v156 = int32(2)
				v157 = v147 << (uint(v156) % 32)
				v160 = int32(624)
				v161 = base.I32_rem_u_s(v147+int32(397), v160)
				v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161<<(uint(v156)%32))), 18966976, 4)))
				v167 = int32(1)
				v170 = base.I32_rem_u_s(v147+v167, v160)
				v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170<<(uint(v156)%32))), 18966976, 4)))
				if v173&v167 != 0 {
					v176 = int32(-1727483681)
				} else {
					v176 = int32(0)
				}
				v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 18966976, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 18966976, 4))) = v164 ^ v176 ^ int32(base.Ui32(v173&int32(2147483646)|v180&int32(-2147483648))>>(uint(int32(1))%32))
				v188 = int32(18969472)
				v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18969472, 0, 4)))
				v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189<<(uint(int32(2))%32))), 18966976, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18969472, 0, 4))) = v170
				v197 = v192 ^ int32(base.Ui32(v192)>>(uint(int32(11))%32))
				v202 = v197<<(uint(int32(7))%32)&int32(-1658038656) ^ v197
				v210 = int32(base.Ui32(v202<<(uint(int32(15))%32)&int32(63176704)^v202)>>(uint(int32(18))%32)) ^ v202
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v210)
				return int32(-101)
			case 1:
				v214 = int32(2)
				v215 = v147 << (uint(v214) % 32)
				v218 = int32(624)
				v219 = base.I32_rem_u_s(v147+int32(397), v218)
				v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219<<(uint(v214)%32))), 18966976, 4)))
				v224 = int32(0)
				v226 = v147 + int32(1)
				if v226 != v218 {
					v230 = v226
				} else {
					v230 = v224
				}
				v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230<<(uint(int32(2))%32))), 18966976, 4)))
				if v233&int32(1) != 0 {
					v236 = int32(-1727483681)
				} else {
					v236 = v224
				}
				v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 18966976, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 18966976, 4))) = v222 ^ v236 ^ int32(base.Ui32(v233&int32(2147483646)|v240&int32(-2147483648))>>(uint(int32(1))%32))
				v248 = int32(18969472)
				v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18969472, 0, 4)))
				v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249<<(uint(int32(2))%32))), 18966976, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18969472, 0, 4))) = v230
				v257 = v252 ^ int32(base.Ui32(v252)>>(uint(int32(11))%32))
				v262 = v257<<(uint(int32(7))%32)&int32(-1658038656) ^ v257
				v270 = int32(base.Ui32(v262<<(uint(int32(15))%32)&int32(-272367616)^v262)>>(uint(int32(18))%32)) ^ v262
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 2))) = uint16(v270)
				return int32(-101)
			case 2:
				v274 = int32(2)
				v275 = v147 << (uint(v274) % 32)
				v278 = int32(624)
				v279 = base.I32_rem_u_s(v147+int32(397), v278)
				v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279<<(uint(v274)%32))), 18966976, 4)))
				v285 = int32(1)
				v288 = base.I32_rem_u_s(v147+v285, v278)
				v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288<<(uint(v274)%32))), 18966976, 4)))
				if v291&v285 != 0 {
					v294 = int32(-1727483681)
				} else {
					v294 = int32(0)
				}
				v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 18966976, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 18966976, 4))) = v282 ^ v294 ^ int32(base.Ui32(v291&int32(2147483646)|v298&int32(-2147483648))>>(uint(int32(1))%32))
				v306 = int32(18969472)
				v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18969472, 0, 4)))
				v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307<<(uint(int32(2))%32))), 18966976, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18969472, 0, 4))) = v288
				v315 = v310 ^ int32(base.Ui32(v310)>>(uint(int32(11))%32))
				v320 = v315<<(uint(int32(7))%32)&int32(-1658038656) ^ v315
				v325 = v320<<(uint(int32(15))%32)&int32(-272236544) ^ v320
				v327 = int32(base.Ui32(v325) >> (uint(int32(16)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 2, 1))) = uint8(v327)
				v331 = int32(base.Ui32(v325)>>(uint(int32(18))%32)) ^ v320
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 2))) = uint16(v331)
				v335 = v151
				return v335
			default:
				v335 = v151
				return v335
			}
		}
	}
}
func F_my_realloc_c(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893404, 0, 4)))
	v7 = F_my_realloc(m, l0, l1, int32(80))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_my_sha1_input(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v4 int32
	_ = v4
	v4 = F_wc_ShaUpdate(m, l0, l1, l2)
	return
}
func F_my_sha256_init(m *base.Module, l0 int32) {
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v11, v11__h uint64
	_, _ = v11, v11__h
	if l0 == int32(0) {
	} else {
		v5, v5__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
		base.Simd_p_v128_store(m, l0, int32(16), v5, v5__h)
		v8, v8__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
		base.Simd_p_v128_store(m, l0, int32(0), v8, v8__h)
		v11, v11__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(96), v11, v11__h)
	}
	return
}
func F_my_sha384_result(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14 int32
	_ = v14
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18 int32
	_ = v18
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v37, v37__h uint64
	_, _ = v37, v37__h
	if l0 == int32(0) {
	} else {
		if l1 == int32(0) {
		} else {
			v9 = F_Sha512Final(m, l0)
			mBase = m.M
			if v9 != 0 {
			} else {
				v10 = int32(32)
				v14 = int32(16)
				v18 = int32(0)
				v22, v22__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
				v25, v25__h = 0x67332667ffc00b31, 0x8eb44a8768581511
				v28, v28__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
				v31, v31__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
				base.Simd_p_fx290(m, l0, l1, v22, v22__h, v25, v25__h, v28, v28__h, v31, v31__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v18
				v37, v37__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(200), v37, v37__h)
			}
		}
	}
	return
}
func F_my_strntod_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 float64
	_ = v12
	var v15 int32
	_ = v15
	if l2 == int32(2147483647) {
		v9 = int32(65535)
	} else {
		v9 = l2
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = l1 + v9
	v12 = F_my_strtod(m, l1, l3, l4)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return float64(0)
	} else {
		return v12
	}
}
func F_my_strntoul_mb2_or_mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v193 int32
	_ = v193
	var v212 int32
	_ = v212
	v7 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v7
	v27 = l1 + l2
	v28 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v19+int32(12), l1, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v19 + int32(16)
	return v212
L2:
	;
	if l4 != 0 {
		goto L52
	} else {
		goto L53
	}
L3:
	;
	return int32(0)
L4:
	;
	if v28 <= int32(0) {
		v175 = l1
		v176 = v28
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v35 = l1
	v36 = v28
	v47 = v7
	goto L6
L6:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	switch v50 - int32(9) {
	case 0, 23, 34:
		v55 = v47
		goto L9
	default:
		goto L8
	case 36:
		goto L10
	}
L7:
	;
	v64 = base.I32_div_u_s(int32(-1), l3)
	v67 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v19+int32(12), v35, v27)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L3
	} else {
		goto L17
	}
L8:
	;
	goto L7
L9:
	;
	v58 = v35 + v36
	v59 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v19+int32(12), v58, v27)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L3
	} else {
		goto L11
	}
L10:
	;
	v55 = base.B2i32(v47 == int32(0))
	goto L9
L11:
	;
	if int32(0) < v59 {
		v35 = v58
		v36 = v59
		v47 = v55
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v175 = v58
	v176 = v59
	goto L2
L13:
	;
	if v157 != 0 {
		goto L46
	} else {
		goto L47
	}
L14:
	;
	if l4 != 0 {
		goto L43
	} else {
		goto L44
	}
L15:
	;
	if l4 != 0 {
		goto L39
	} else {
		goto L40
	}
L16:
	;
	if v127 == int32(0) {
		goto L14
	} else {
		goto L38
	}
L17:
	;
	if v67 <= int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v127 = v67
	v131 = v7
	v133 = v7
	v134 = v35
	goto L16
L19:
	;
	goto L20
L20:
	;
	v76 = v67
	v80 = v7
	v82 = v7
	v83 = v35
	goto L21
L21:
	;
	v90 = v76 + v83
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v93 = v91 - int32(48)
	if base.Ui32(v93) < base.Ui32(int32(10)) {
		v108 = v93
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v127 = v121
	v131 = v117
	v133 = v118
	v134 = v90
	goto L16
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v108
	if l3 <= v108 {
		v151 = v82
		v152 = v90
		v157 = v80
		goto L15
	} else {
		goto L29
	}
L24:
	;
	if base.Ui32(v91-int32(65)) <= base.Ui32(int32(25)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v108 = v91 - int32(55)
	goto L23
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(int32(25)) < base.Ui32(v91-int32(97)) {
		v151 = v82
		v152 = v90
		v157 = v80
		goto L15
	} else {
		goto L28
	}
L28:
	;
	v108 = v91 - int32(87)
	goto L23
L29:
	;
	v111 = int32(1)
	if base.Ui32(v64) < base.Ui32(v82) {
		v117 = v111
		v118 = v82
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v121 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v19+int32(12), v90, v27)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L3
	} else {
		goto L36
	}
L31:
	;
	if v82 == v64 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	if base.Ui32(l3*v64^int32(-1)) < base.Ui32(v108) {
		v117 = v111
		v118 = v64
		goto L30
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v117 = v80
	v118 = v108 + l3*v82
	goto L30
L35:
	;
	goto L34
L36:
	;
	if int32(0) < v121 {
		v76 = v121
		v80 = v117
		v82 = v118
		v83 = v90
		goto L21
	} else {
		goto L37
	}
L37:
	;
	goto L22
L38:
	;
	v151 = v133
	v152 = v134
	v157 = v131
	goto L15
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v152
	goto L41
L40:
	;
	goto L41
L41:
	;
	if v35 != v152 {
		goto L13
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(18)
	v212 = int32(0)
	goto L1
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v134
	goto L45
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(25)
	v212 = int32(0)
	goto L1
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(68)
	v212 = int32(-1)
	goto L1
L47:
	;
	goto L48
L48:
	;
	if v47 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v173 = int32(0) - v151
	goto L51
L50:
	;
	v173 = v151
	goto L51
L51:
	;
	v212 = v173
	goto L1
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v175
	goto L54
L53:
	;
	goto L54
L54:
	;
	if v176 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v193 = int32(18)
	goto L57
L56:
	;
	v193 = int32(25)
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v193
	v212 = int32(0)
	goto L1
}
func F_my_strntoull_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	var v153 int64
	_ = v153
	var v155 int32
	_ = v155
	var v160 int64
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v173 int64
	_ = v173
	var v174 int32
	_ = v174
	var v184 int32
	_ = v184
	var v197 int64
	_ = v197
	var v200 int64
	_ = v200
	v7 = int32(0)
	v8 = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v7
	v21 = l1 + l2
	if l2 == v7 {
		v61 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v61 == v21 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v33 = l1
	goto L3
L3:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(1)+v45)), 0, 1))))
	if v47&int32(8) == int32(0) {
		v61 = v33
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v61 = v53
	goto L1
L5:
	;
	v53 = v33 + int32(1)
	if base.Ui32(v53) < base.Ui32(v21) {
		v33 = v53
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(18)
	if l4 != 0 {
		goto L46
	} else {
		goto L47
	}
L8:
	;
	v75 = base.I64_extend_i32_u(l3)
	v76 = base.I64_div_u_s(int64(-1), v75)
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	v83 = v61 + (base.B2i32(v77 == int32(45)) | base.B2i32(v77 == int32(43)))
	if v21 == v83 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v174 == v83 {
		goto L7
	} else {
		goto L33
	}
L10:
	;
	v173 = v8
	v174 = v21
	v184 = int32(1)
	goto L9
L11:
	;
	goto L12
L12:
	;
	if int32(36) < l3 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v94 = int32(-61)
	goto L15
L14:
	;
	v94 = int32(-87)
	goto L15
L15:
	;
	v101 = int32(0)
	v105 = v83
	v106 = v8
	goto L17
L16:
	;
	v173 = v160
	v174 = v163
	v184 = base.B2i32(v161 == int32(0))
	goto L9
L17:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	v119 = v117 - int32(48)
	if base.Ui32(v119&int32(255)) < base.Ui32(int32(10)) {
		v139 = v119
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v160 = v153
	v161 = v152
	v163 = v61 + (l1 + l2 - v61)
	goto L16
L19:
	;
	v141 = v139 & int32(255)
	if l3 <= v141 {
		v160 = v106
		v161 = v101
		v163 = v105
		goto L16
	} else {
		goto L25
	}
L20:
	;
	if base.Ui32((v117-int32(65))&int32(255)) <= base.Ui32(int32(25)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v139 = v117 - int32(55)
	goto L19
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(int32(25)) < base.Ui32((v117-int32(97))&int32(255)) {
		v160 = v106
		v161 = v101
		v163 = v105
		goto L16
	} else {
		goto L24
	}
L24:
	;
	v139 = v117 + v94
	goto L19
L25:
	;
	v143 = int32(1)
	if base.Ui64(v76) < base.Ui64(v106) {
		v152 = v143
		v153 = v106
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v155 = v105 + int32(1)
	if v155 != v21 {
		v101 = v152
		v105 = v155
		v106 = v153
		goto L17
	} else {
		goto L32
	}
L27:
	;
	if v106 == v76 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	if base.Ui32(base.I32_wrap_i64(v76*v75)^int32(-1)) < base.Ui32(v141) {
		v152 = v143
		v153 = v76
		goto L26
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v152 = v101
	v153 = v106*v75 + base.I64_extend_i32_u(v139)&int64(255)
	goto L26
L31:
	;
	goto L30
L32:
	;
	goto L18
L33:
	;
	if l4 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v174
	goto L36
L35:
	;
	goto L36
L36:
	;
	if v184 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(68)
	return int64(-1)
L38:
	;
	goto L39
L39:
	;
	if v173 != int64(-9223372036854775807-1) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v197 = int64(0) - v173
	goto L42
L41:
	;
	v197 = v173
	goto L42
L42:
	;
	if v77 == int32(45) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v200 = v197
	goto L45
L44:
	;
	v200 = v173
	goto L45
L45:
	;
	return v200
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l1
	goto L48
L47:
	;
	goto L48
L48:
	;
	return int64(0)
}
func F_my_strxfrm_pad_desc_and_reverse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v97, v97__h uint64
	_, _ = v97, v97__h
	var v98, v98__h uint64
	_, _ = v98, v98__h
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v114 int32
	_ = v114
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v176 int32
	_ = v176
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v195, v195__h uint64
	_, _ = v195, v195__h
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v199, v199__h uint64
	_, _ = v199, v199__h
	var v203, v203__h uint64
	_, _ = v203, v203__h
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	v8 = int32(0)
	if l5 == v8 {
		v35 = l3
		v38 = v8
		v40 = l6 & int32(65536)
		if l6&int32(256) != 0 {
			if v40 != 0 {
				v44 = v35 - int32(1)
				if base.Ui32(v44) < base.Ui32(l2) {
				} else {
					v51 = l2
					v54 = v44
					for {
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
						v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
						v63 = int32(-1)
						v64 = v62 ^ v63
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v64)
						v67 = v61 ^ v63
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v67)
						v69 = int32(1)
						v70 = v51 + v69
						v72 = v54 - v69
						if base.Ui32(v70) <= base.Ui32(v72) {
							v51 = v70
							v54 = v72
							continue
						} else {
							break
						}
						break
					}
				}
			} else {
				if base.Ui32(v35) <= base.Ui32(l2) {
				} else {
					v75 = v35 - l2
					if base.Ui32(int32(16)) <= base.Ui32(v75) {
						v79 = v75 & int32(-16)
						v86 = l2
						v88 = v79
						for {
							v96 = int32(0)
							v97, v97__h, v98, v98__h = base.Simd_p_fx207(m, v86, v96)
							v101 = int32(16)
							v104 = v88 - v101
							if v104 != 0 {
								v86 = v86 + v101
								v88 = v104
								continue
							} else {
								break
							}
							break
						}
						if v75 == v79 {
						} else {
							v114 = l2 + v79
							v129 = v114
							for {
								v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
								v138 = v136 ^ int32(-1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v138)
								v141 = v129 + int32(1)
								if v141 != v35 {
									v129 = v141
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						v114 = l2
						v129 = v114
						for {
							v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
							v138 = v136 ^ int32(-1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v138)
							v141 = v129 + int32(1)
							if v141 != v35 {
								v129 = v141
								continue
							} else {
								break
							}
							break
						}
					}
				}
			}
		} else {
			if v40 == int32(0) {
			} else {
				v146 = v35 - int32(1)
				if base.Ui32(v146) <= base.Ui32(l2) {
				} else {
					v151 = v35 - int32(2)
					v153 = l2 + int32(1)
					if base.Ui32(v153) < base.Ui32(v151) {
						v155 = v151
					} else {
						v155 = v153
					}
					v156 = l2 ^ int32(-1) + v155
					v158 = base.B2i32(v156 != int32(0))
					v160 = int32(1)
					v162 = int32(base.Ui32(v156-v158)>>(uint(v160)%32)) + v158
					v164 = v162 + v160
					if base.Ui32(v164) < base.Ui32(int32(32)) {
						v218 = l2
						v221 = v146
						v233 = v218
						v236 = v221
						for {
							v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
							v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
							v247 = int32(1)
							v248 = v233 + v247
							v250 = v236 - v247
							if base.Ui32(v248) < base.Ui32(v250) {
								v233 = v248
								v236 = v250
								continue
							} else {
								break
							}
							break
						}
					} else {
						if base.Ui32(v35) <= base.Ui32(l2) {
							v176 = v164 & int32(-16)
							v186 = v35 - int32(16)
							v188 = l2
							v189 = v176
							for {
								v194 = int32(0)
								v198, v198__h = 0x8090a0b0c0d0e0f, 0x1020304050607
								v195, v195__h, v197, v197__h, v199, v199__h, v203, v203__h = base.Simd_p_fx6(m, v186, v194, v188, v198, v198__h)
								v206 = int32(16)
								v211 = v189 - v206
								if v211 != 0 {
									v186 = v186 - v206
									v188 = v188 + v206
									v189 = v211
									continue
								} else {
									break
								}
								break
							}
							if v176 == v164 {
							} else {
								v218 = l2 + v176
								v221 = v146 - v176
								v233 = v218
								v236 = v221
								for {
									v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
									v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
									v247 = int32(1)
									v248 = v233 + v247
									v250 = v236 - v247
									if base.Ui32(v248) < base.Ui32(v250) {
										v233 = v248
										v236 = v250
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							if base.Ui32(v153+v162) <= base.Ui32(v35+(v162^int32(-1))) {
								v176 = v164 & int32(-16)
								v186 = v35 - int32(16)
								v188 = l2
								v189 = v176
								for {
									v194 = int32(0)
									v198, v198__h = 0x8090a0b0c0d0e0f, 0x1020304050607
									v195, v195__h, v197, v197__h, v199, v199__h, v203, v203__h = base.Simd_p_fx6(m, v186, v194, v188, v198, v198__h)
									v206 = int32(16)
									v211 = v189 - v206
									if v211 != 0 {
										v186 = v186 - v206
										v188 = v188 + v206
										v189 = v211
										continue
									} else {
										break
									}
									break
								}
								if v176 == v164 {
								} else {
									v218 = l2 + v176
									v221 = v146 - v176
									v233 = v218
									v236 = v221
									for {
										v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
										v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
										v247 = int32(1)
										v248 = v233 + v247
										v250 = v236 - v247
										if base.Ui32(v248) < base.Ui32(v250) {
											v233 = v248
											v236 = v250
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								v218 = l2
								v221 = v146
								v233 = v218
								v236 = v221
								for {
									v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
									v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
									v247 = int32(1)
									v248 = v233 + v247
									v250 = v236 - v247
									if base.Ui32(v248) < base.Ui32(v250) {
										v233 = v248
										v236 = v250
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
				}
			}
		}
		if l6&int32(128) == int32(0) {
			v278 = v35
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v278 - l2
			return
		} else {
			if base.Ui32(l4) <= base.Ui32(v35) {
				v278 = v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v278 - l2
				return
			} else {
				v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 1))))
				v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
				v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 52, 4)))
				m.T0[v275].(func(*base.Module, int32, int32, int32, int32))(m, l1, v35, l4-v35, v273)
				mBase = m.M
				v277 = m.ExcPending
				if v277 != 0 {
					return
				} else {
					v278 = l4
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v278 - l2
					return
				}
			}
		}
	} else {
		if l6&int32(64) == int32(0) {
			v35 = l3
			v38 = v8
			v40 = l6 & int32(65536)
			if l6&int32(256) != 0 {
				if v40 != 0 {
					v44 = v35 - int32(1)
					if base.Ui32(v44) < base.Ui32(l2) {
					} else {
						v51 = l2
						v54 = v44
						for {
							v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
							v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
							v63 = int32(-1)
							v64 = v62 ^ v63
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v64)
							v67 = v61 ^ v63
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v67)
							v69 = int32(1)
							v70 = v51 + v69
							v72 = v54 - v69
							if base.Ui32(v70) <= base.Ui32(v72) {
								v51 = v70
								v54 = v72
								continue
							} else {
								break
							}
							break
						}
					}
				} else {
					if base.Ui32(v35) <= base.Ui32(l2) {
					} else {
						v75 = v35 - l2
						if base.Ui32(int32(16)) <= base.Ui32(v75) {
							v79 = v75 & int32(-16)
							v86 = l2
							v88 = v79
							for {
								v96 = int32(0)
								v97, v97__h, v98, v98__h = base.Simd_p_fx207(m, v86, v96)
								v101 = int32(16)
								v104 = v88 - v101
								if v104 != 0 {
									v86 = v86 + v101
									v88 = v104
									continue
								} else {
									break
								}
								break
							}
							if v75 == v79 {
							} else {
								v114 = l2 + v79
								v129 = v114
								for {
									v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
									v138 = v136 ^ int32(-1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v138)
									v141 = v129 + int32(1)
									if v141 != v35 {
										v129 = v141
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v114 = l2
							v129 = v114
							for {
								v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
								v138 = v136 ^ int32(-1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v138)
								v141 = v129 + int32(1)
								if v141 != v35 {
									v129 = v141
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
			} else {
				if v40 == int32(0) {
				} else {
					v146 = v35 - int32(1)
					if base.Ui32(v146) <= base.Ui32(l2) {
					} else {
						v151 = v35 - int32(2)
						v153 = l2 + int32(1)
						if base.Ui32(v153) < base.Ui32(v151) {
							v155 = v151
						} else {
							v155 = v153
						}
						v156 = l2 ^ int32(-1) + v155
						v158 = base.B2i32(v156 != int32(0))
						v160 = int32(1)
						v162 = int32(base.Ui32(v156-v158)>>(uint(v160)%32)) + v158
						v164 = v162 + v160
						if base.Ui32(v164) < base.Ui32(int32(32)) {
							v218 = l2
							v221 = v146
							v233 = v218
							v236 = v221
							for {
								v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
								v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
								v247 = int32(1)
								v248 = v233 + v247
								v250 = v236 - v247
								if base.Ui32(v248) < base.Ui32(v250) {
									v233 = v248
									v236 = v250
									continue
								} else {
									break
								}
								break
							}
						} else {
							if base.Ui32(v35) <= base.Ui32(l2) {
								v176 = v164 & int32(-16)
								v186 = v35 - int32(16)
								v188 = l2
								v189 = v176
								for {
									v194 = int32(0)
									v198, v198__h = 0x8090a0b0c0d0e0f, 0x1020304050607
									v195, v195__h, v197, v197__h, v199, v199__h, v203, v203__h = base.Simd_p_fx6(m, v186, v194, v188, v198, v198__h)
									v206 = int32(16)
									v211 = v189 - v206
									if v211 != 0 {
										v186 = v186 - v206
										v188 = v188 + v206
										v189 = v211
										continue
									} else {
										break
									}
									break
								}
								if v176 == v164 {
								} else {
									v218 = l2 + v176
									v221 = v146 - v176
									v233 = v218
									v236 = v221
									for {
										v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
										v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
										v247 = int32(1)
										v248 = v233 + v247
										v250 = v236 - v247
										if base.Ui32(v248) < base.Ui32(v250) {
											v233 = v248
											v236 = v250
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								if base.Ui32(v153+v162) <= base.Ui32(v35+(v162^int32(-1))) {
									v176 = v164 & int32(-16)
									v186 = v35 - int32(16)
									v188 = l2
									v189 = v176
									for {
										v194 = int32(0)
										v198, v198__h = 0x8090a0b0c0d0e0f, 0x1020304050607
										v195, v195__h, v197, v197__h, v199, v199__h, v203, v203__h = base.Simd_p_fx6(m, v186, v194, v188, v198, v198__h)
										v206 = int32(16)
										v211 = v189 - v206
										if v211 != 0 {
											v186 = v186 - v206
											v188 = v188 + v206
											v189 = v211
											continue
										} else {
											break
										}
										break
									}
									if v176 == v164 {
									} else {
										v218 = l2 + v176
										v221 = v146 - v176
										v233 = v218
										v236 = v221
										for {
											v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
											v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
											v247 = int32(1)
											v248 = v233 + v247
											v250 = v236 - v247
											if base.Ui32(v248) < base.Ui32(v250) {
												v233 = v248
												v236 = v250
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									v218 = l2
									v221 = v146
									v233 = v218
									v236 = v221
									for {
										v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
										v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
										v247 = int32(1)
										v248 = v233 + v247
										v250 = v236 - v247
										if base.Ui32(v248) < base.Ui32(v250) {
											v233 = v248
											v236 = v250
											continue
										} else {
											break
										}
										break
									}
								}
							}
						}
					}
				}
			}
			if l6&int32(128) == int32(0) {
				v278 = v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v278 - l2
				return
			} else {
				if base.Ui32(l4) <= base.Ui32(v35) {
					v278 = v35
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v278 - l2
					return
				} else {
					v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 1))))
					v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
					v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 52, 4)))
					m.T0[v275].(func(*base.Module, int32, int32, int32, int32))(m, l1, v35, l4-v35, v273)
					mBase = m.M
					v277 = m.ExcPending
					if v277 != 0 {
						return
					} else {
						v278 = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v278 - l2
						return
					}
				}
			}
		} else {
			v22 = l4 - l3
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
			v24 = v23 * l5
			v25 = base.B2i32(base.Ui32(v22) < base.Ui32(v24))
			if base.Ui32(v22) < base.Ui32(v24) {
				v26 = v22
			} else {
				v26 = v24
			}
			if v26 == int32(0) {
				v35 = l3
				v38 = v25
				v40 = l6 & int32(65536)
				if l6&int32(256) != 0 {
					if v40 != 0 {
						v44 = v35 - int32(1)
						if base.Ui32(v44) < base.Ui32(l2) {
						} else {
							v51 = l2
							v54 = v44
							for {
								v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
								v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
								v63 = int32(-1)
								v64 = v62 ^ v63
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v64)
								v67 = v61 ^ v63
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v67)
								v69 = int32(1)
								v70 = v51 + v69
								v72 = v54 - v69
								if base.Ui32(v70) <= base.Ui32(v72) {
									v51 = v70
									v54 = v72
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						if base.Ui32(v35) <= base.Ui32(l2) {
						} else {
							v75 = v35 - l2
							if base.Ui32(int32(16)) <= base.Ui32(v75) {
								v79 = v75 & int32(-16)
								v86 = l2
								v88 = v79
								for {
									v96 = int32(0)
									v97, v97__h, v98, v98__h = base.Simd_p_fx207(m, v86, v96)
									v101 = int32(16)
									v104 = v88 - v101
									if v104 != 0 {
										v86 = v86 + v101
										v88 = v104
										continue
									} else {
										break
									}
									break
								}
								if v75 == v79 {
								} else {
									v114 = l2 + v79
									v129 = v114
									for {
										v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
										v138 = v136 ^ int32(-1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v138)
										v141 = v129 + int32(1)
										if v141 != v35 {
											v129 = v141
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								v114 = l2
								v129 = v114
								for {
									v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
									v138 = v136 ^ int32(-1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v138)
									v141 = v129 + int32(1)
									if v141 != v35 {
										v129 = v141
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
				} else {
					if v40 == int32(0) {
					} else {
						v146 = v35 - int32(1)
						if base.Ui32(v146) <= base.Ui32(l2) {
						} else {
							v151 = v35 - int32(2)
							v153 = l2 + int32(1)
							if base.Ui32(v153) < base.Ui32(v151) {
								v155 = v151
							} else {
								v155 = v153
							}
							v156 = l2 ^ int32(-1) + v155
							v158 = base.B2i32(v156 != int32(0))
							v160 = int32(1)
							v162 = int32(base.Ui32(v156-v158)>>(uint(v160)%32)) + v158
							v164 = v162 + v160
							if base.Ui32(v164) < base.Ui32(int32(32)) {
								v218 = l2
								v221 = v146
								v233 = v218
								v236 = v221
								for {
									v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
									v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
									v247 = int32(1)
									v248 = v233 + v247
									v250 = v236 - v247
									if base.Ui32(v248) < base.Ui32(v250) {
										v233 = v248
										v236 = v250
										continue
									} else {
										break
									}
									break
								}
							} else {
								if base.Ui32(v35) <= base.Ui32(l2) {
									v176 = v164 & int32(-16)
									v186 = v35 - int32(16)
									v188 = l2
									v189 = v176
									for {
										v194 = int32(0)
										v198, v198__h = 0x8090a0b0c0d0e0f, 0x1020304050607
										v195, v195__h, v197, v197__h, v199, v199__h, v203, v203__h = base.Simd_p_fx6(m, v186, v194, v188, v198, v198__h)
										v206 = int32(16)
										v211 = v189 - v206
										if v211 != 0 {
											v186 = v186 - v206
											v188 = v188 + v206
											v189 = v211
											continue
										} else {
											break
										}
										break
									}
									if v176 == v164 {
									} else {
										v218 = l2 + v176
										v221 = v146 - v176
										v233 = v218
										v236 = v221
										for {
											v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
											v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
											v247 = int32(1)
											v248 = v233 + v247
											v250 = v236 - v247
											if base.Ui32(v248) < base.Ui32(v250) {
												v233 = v248
												v236 = v250
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									if base.Ui32(v153+v162) <= base.Ui32(v35+(v162^int32(-1))) {
										v176 = v164 & int32(-16)
										v186 = v35 - int32(16)
										v188 = l2
										v189 = v176
										for {
											v194 = int32(0)
											v198, v198__h = 0x8090a0b0c0d0e0f, 0x1020304050607
											v195, v195__h, v197, v197__h, v199, v199__h, v203, v203__h = base.Simd_p_fx6(m, v186, v194, v188, v198, v198__h)
											v206 = int32(16)
											v211 = v189 - v206
											if v211 != 0 {
												v186 = v186 - v206
												v188 = v188 + v206
												v189 = v211
												continue
											} else {
												break
											}
											break
										}
										if v176 == v164 {
										} else {
											v218 = l2 + v176
											v221 = v146 - v176
											v233 = v218
											v236 = v221
											for {
												v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
												v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
												v247 = int32(1)
												v248 = v233 + v247
												v250 = v236 - v247
												if base.Ui32(v248) < base.Ui32(v250) {
													v233 = v248
													v236 = v250
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										v218 = l2
										v221 = v146
										v233 = v218
										v236 = v221
										for {
											v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
											v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
											v247 = int32(1)
											v248 = v233 + v247
											v250 = v236 - v247
											if base.Ui32(v248) < base.Ui32(v250) {
												v233 = v248
												v236 = v250
												continue
											} else {
												break
											}
											break
										}
									}
								}
							}
						}
					}
				}
				if l6&int32(128) == int32(0) {
					v278 = v35
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v278 - l2
					return
				} else {
					if base.Ui32(l4) <= base.Ui32(v35) {
						v278 = v35
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v278 - l2
						return
					} else {
						v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 1))))
						v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
						v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 52, 4)))
						m.T0[v275].(func(*base.Module, int32, int32, int32, int32))(m, l1, v35, l4-v35, v273)
						mBase = m.M
						v277 = m.ExcPending
						if v277 != 0 {
							return
						} else {
							v278 = l4
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v278 - l2
							return
						}
					}
				}
			} else {
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 1))))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 52, 4)))
				m.T0[v31].(func(*base.Module, int32, int32, int32, int32))(m, l1, l3, v26, v29)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return
				} else {
					v35 = l3 + v26
					v38 = v25
					v40 = l6 & int32(65536)
					if l6&int32(256) != 0 {
						if v40 != 0 {
							v44 = v35 - int32(1)
							if base.Ui32(v44) < base.Ui32(l2) {
							} else {
								v51 = l2
								v54 = v44
								for {
									v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
									v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
									v63 = int32(-1)
									v64 = v62 ^ v63
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v64)
									v67 = v61 ^ v63
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v67)
									v69 = int32(1)
									v70 = v51 + v69
									v72 = v54 - v69
									if base.Ui32(v70) <= base.Ui32(v72) {
										v51 = v70
										v54 = v72
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							if base.Ui32(v35) <= base.Ui32(l2) {
							} else {
								v75 = v35 - l2
								if base.Ui32(int32(16)) <= base.Ui32(v75) {
									v79 = v75 & int32(-16)
									v86 = l2
									v88 = v79
									for {
										v96 = int32(0)
										v97, v97__h, v98, v98__h = base.Simd_p_fx207(m, v86, v96)
										v101 = int32(16)
										v104 = v88 - v101
										if v104 != 0 {
											v86 = v86 + v101
											v88 = v104
											continue
										} else {
											break
										}
										break
									}
									if v75 == v79 {
									} else {
										v114 = l2 + v79
										v129 = v114
										for {
											v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
											v138 = v136 ^ int32(-1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v138)
											v141 = v129 + int32(1)
											if v141 != v35 {
												v129 = v141
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									v114 = l2
									v129 = v114
									for {
										v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
										v138 = v136 ^ int32(-1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v138)
										v141 = v129 + int32(1)
										if v141 != v35 {
											v129 = v141
											continue
										} else {
											break
										}
										break
									}
								}
							}
						}
					} else {
						if v40 == int32(0) {
						} else {
							v146 = v35 - int32(1)
							if base.Ui32(v146) <= base.Ui32(l2) {
							} else {
								v151 = v35 - int32(2)
								v153 = l2 + int32(1)
								if base.Ui32(v153) < base.Ui32(v151) {
									v155 = v151
								} else {
									v155 = v153
								}
								v156 = l2 ^ int32(-1) + v155
								v158 = base.B2i32(v156 != int32(0))
								v160 = int32(1)
								v162 = int32(base.Ui32(v156-v158)>>(uint(v160)%32)) + v158
								v164 = v162 + v160
								if base.Ui32(v164) < base.Ui32(int32(32)) {
									v218 = l2
									v221 = v146
									v233 = v218
									v236 = v221
									for {
										v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
										v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
										v247 = int32(1)
										v248 = v233 + v247
										v250 = v236 - v247
										if base.Ui32(v248) < base.Ui32(v250) {
											v233 = v248
											v236 = v250
											continue
										} else {
											break
										}
										break
									}
								} else {
									if base.Ui32(v35) <= base.Ui32(l2) {
										v176 = v164 & int32(-16)
										v186 = v35 - int32(16)
										v188 = l2
										v189 = v176
										for {
											v194 = int32(0)
											v198, v198__h = 0x8090a0b0c0d0e0f, 0x1020304050607
											v195, v195__h, v197, v197__h, v199, v199__h, v203, v203__h = base.Simd_p_fx6(m, v186, v194, v188, v198, v198__h)
											v206 = int32(16)
											v211 = v189 - v206
											if v211 != 0 {
												v186 = v186 - v206
												v188 = v188 + v206
												v189 = v211
												continue
											} else {
												break
											}
											break
										}
										if v176 == v164 {
										} else {
											v218 = l2 + v176
											v221 = v146 - v176
											v233 = v218
											v236 = v221
											for {
												v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
												v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
												v247 = int32(1)
												v248 = v233 + v247
												v250 = v236 - v247
												if base.Ui32(v248) < base.Ui32(v250) {
													v233 = v248
													v236 = v250
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										if base.Ui32(v153+v162) <= base.Ui32(v35+(v162^int32(-1))) {
											v176 = v164 & int32(-16)
											v186 = v35 - int32(16)
											v188 = l2
											v189 = v176
											for {
												v194 = int32(0)
												v198, v198__h = 0x8090a0b0c0d0e0f, 0x1020304050607
												v195, v195__h, v197, v197__h, v199, v199__h, v203, v203__h = base.Simd_p_fx6(m, v186, v194, v188, v198, v198__h)
												v206 = int32(16)
												v211 = v189 - v206
												if v211 != 0 {
													v186 = v186 - v206
													v188 = v188 + v206
													v189 = v211
													continue
												} else {
													break
												}
												break
											}
											if v176 == v164 {
											} else {
												v218 = l2 + v176
												v221 = v146 - v176
												v233 = v218
												v236 = v221
												for {
													v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
													v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
													v247 = int32(1)
													v248 = v233 + v247
													v250 = v236 - v247
													if base.Ui32(v248) < base.Ui32(v250) {
														v233 = v248
														v236 = v250
														continue
													} else {
														break
													}
													break
												}
											}
										} else {
											v218 = l2
											v221 = v146
											v233 = v218
											v236 = v221
											for {
												v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
												v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v244)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v243)
												v247 = int32(1)
												v248 = v233 + v247
												v250 = v236 - v247
												if base.Ui32(v248) < base.Ui32(v250) {
													v233 = v248
													v236 = v250
													continue
												} else {
													break
												}
												break
											}
										}
									}
								}
							}
						}
					}
					if l6&int32(128) == int32(0) {
						v278 = v35
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v278 - l2
						return
					} else {
						if base.Ui32(l4) <= base.Ui32(v35) {
							v278 = v35
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v278 - l2
							return
						} else {
							v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 1))))
							v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
							v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 52, 4)))
							m.T0[v275].(func(*base.Module, int32, int32, int32, int32))(m, l1, v35, l4-v35, v273)
							mBase = m.M
							v277 = m.ExcPending
							if v277 != 0 {
								return
							} else {
								v278 = l4
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v278 - l2
								return
							}
						}
					}
				}
			}
		}
	}
}
func F_my_strxfrm_pad_nweights_unicode_be2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	if base.Ui32(l2) <= base.Ui32(l1) {
		v41 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v41 - l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = base.B2i32(base.Ui32(l2-l1) < base.Ui32(l3<<(uint(int32(1))%32)))
	return
L2:
	;
	if l3 == int32(0) {
		v41 = l1
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = l1
	v20 = l3 - int32(1)
	goto L4
L4:
	;
	v22 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v22)
	v25 = v19 + int32(1)
	if base.Ui32(v25) < base.Ui32(l2) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v41 = v31
	goto L1
L6:
	;
	v27 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))) = uint8(v27)
	v31 = v19 + int32(2)
	goto L8
L7:
	;
	v31 = v25
	goto L8
L8:
	;
	if base.Ui32(l2) <= base.Ui32(v31) {
		v41 = v31
		goto L1
	} else {
		goto L9
	}
L9:
	;
	if v20 != int32(0) {
		v19 = v31
		v20 = v20 - int32(1)
		goto L4
	} else {
		goto L10
	}
L10:
	;
	goto L5
}
func F_my_timer_cycles(m *base.Module) int64 {
	return int64(0)
}
func F_my_vsnprintf_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v259 int32
	_ = v259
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
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v379 int32
	_ = v379
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v444 int32
	_ = v444
	var v451 int32
	_ = v451
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v503 int32
	_ = v503
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v529 int32
	_ = v529
	var v534 int32
	_ = v534
	var v541 int32
	_ = v541
	var v542 float64
	_ = v542
	var v548 int32
	_ = v548
	var v554 int32
	_ = v554
	var v555 int64
	_ = v555
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v574 int64
	_ = v574
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v689 int32
	_ = v689
	var v694 int32
	_ = v694
	var v702 int64
	_ = v702
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v715 int32
	_ = v715
	var v719 int64
	_ = v719
	var v725 int32
	_ = v725
	var v730 int32
	_ = v730
	var v734 float64
	_ = v734
	var v737 int32
	_ = v737
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v774 int32
	_ = v774
	var v778 int64
	_ = v778
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v824 int32
	_ = v824
	var v832 int32
	_ = v832
	var v836 int64
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v844 int64
	_ = v844
	var v847 int32
	_ = v847
	var v852 int32
	_ = v852
	var v854 int64
	_ = v854
	var v859 int32
	_ = v859
	var v865 int64
	_ = v865
	var v868 int32
	_ = v868
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v881 int32
	_ = v881
	var v883 int32
	_ = v883
	var v889 int32
	_ = v889
	var v896 int32
	_ = v896
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v917 int32
	_ = v917
	var v922 int32
	_ = v922
	var v928 int32
	_ = v928
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v934 int32
	_ = v934
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v948 int32
	_ = v948
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v961 int32
	_ = v961
	var v963 int32
	_ = v963
	var v966 int32
	_ = v966
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	var v982 int32
	_ = v982
	var v987 int32
	_ = v987
	var v989 int32
	_ = v989
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	var v1006 int32
	_ = v1006
	var v1009 int32
	_ = v1009
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1022 int32
	_ = v1022
	var v1024 int32
	_ = v1024
	var v1026 int32
	_ = v1026
	var v1030 int32
	_ = v1030
	var v1034 int32
	_ = v1034
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1039 int32
	_ = v1039
	var v1045 int32
	_ = v1045
	var v1048 int32
	_ = v1048
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1058 int32
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1065 int32
	_ = v1065
	var v1073 int32
	_ = v1073
	var v1075 int32
	_ = v1075
	var v1077 int32
	_ = v1077
	var v1080 int32
	_ = v1080
	var v1086 int32
	_ = v1086
	var v1090 int32
	_ = v1090
	var v1098 int32
	_ = v1098
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1116 int32
	_ = v1116
	var v1118 int32
	_ = v1118
	var v1121 int32
	_ = v1121
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1144 int32
	_ = v1144
	var v1148 int32
	_ = v1148
	var v1152 int32
	_ = v1152
	var v1154 int32
	_ = v1154
	var v1157 int32
	_ = v1157
	var v1160 int32
	_ = v1160
	var v1162 int32
	_ = v1162
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1175 int32
	_ = v1175
	var v1184 int32
	_ = v1184
	var v1190 int32
	_ = v1190
	var v1193 int32
	_ = v1193
	var v1195 int32
	_ = v1195
	var v1201 int32
	_ = v1201
	var v1208 int32
	_ = v1208
	var v1219 int32
	_ = v1219
	var v1225 int32
	_ = v1225
	var v1226 int32
	_ = v1226
	var v1229 int32
	_ = v1229
	var v1231 int32
	_ = v1231
	var v1234 int32
	_ = v1234
	var v1240 int32
	_ = v1240
	var v1242 int32
	_ = v1242
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1255 int32
	_ = v1255
	var v1257 int32
	_ = v1257
	var v1274 int32
	_ = v1274
	var v1275 int32
	_ = v1275
	var v1277 int32
	_ = v1277
	var v1278 int32
	_ = v1278
	var v1280 int32
	_ = v1280
	var v1285 int32
	_ = v1285
	var v1289 int32
	_ = v1289
	var v1291 int32
	_ = v1291
	var v1303 int32
	_ = v1303
	var v1305 int32
	_ = v1305
	var v1307 int32
	_ = v1307
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1323 int32
	_ = v1323
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1327 int32
	_ = v1327
	var v1329 int32
	_ = v1329
	var v1344 int32
	_ = v1344
	var v1349 int32
	_ = v1349
	var v1353 int32
	_ = v1353
	var v1354 int32
	_ = v1354
	var v1356 int32
	_ = v1356
	var v1364 int32
	_ = v1364
	var v1369 int32
	_ = v1369
	var v1371 int32
	_ = v1371
	var v1384 int32
	_ = v1384
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1389 int32
	_ = v1389
	var v1395 int32
	_ = v1395
	var v1400 int32
	_ = v1400
	var v1413 int32
	_ = v1413
	var v1418 int32
	_ = v1418
	var v1428 int32
	_ = v1428
	var v1429 int32
	_ = v1429
	var v1431 int32
	_ = v1431
	var v1434 int32
	_ = v1434
	var v1441 int32
	_ = v1441
	var v1443 int32
	_ = v1443
	var v1444 int32
	_ = v1444
	var v1445 int32
	_ = v1445
	var v1446 int32
	_ = v1446
	var v1448 int32
	_ = v1448
	var v1449 int32
	_ = v1449
	var v1451 int32
	_ = v1451
	var v1457 int32
	_ = v1457
	var v1458 int32
	_ = v1458
	var v1459 int32
	_ = v1459
	var v1461 int32
	_ = v1461
	var v1465 int32
	_ = v1465
	var v1474 int32
	_ = v1474
	var v1480 int32
	_ = v1480
	var v1481 int32
	_ = v1481
	var v1482 int32
	_ = v1482
	var v1483 int32
	_ = v1483
	var v1484 int32
	_ = v1484
	var v1486 int32
	_ = v1486
	var v1487 int32
	_ = v1487
	var v1491 int32
	_ = v1491
	var v1494 int32
	_ = v1494
	var v1497 int32
	_ = v1497
	var v1500 int32
	_ = v1500
	var v1502 int32
	_ = v1502
	var v1506 int32
	_ = v1506
	var v1508 int32
	_ = v1508
	var v1509 float64
	_ = v1509
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1519 int32
	_ = v1519
	var v1520 int32
	_ = v1520
	var v1529 int32
	_ = v1529
	var v1532 int64
	_ = v1532
	var v1534 int32
	_ = v1534
	var v1535 int32
	_ = v1535
	var v1540 int32
	_ = v1540
	var v1542 int64
	_ = v1542
	var v1545 int32
	_ = v1545
	var v1550 int32
	_ = v1550
	var v1552 int32
	_ = v1552
	var v1553 int32
	_ = v1553
	var v1556 int32
	_ = v1556
	var v1562 int32
	_ = v1562
	var v1564 int32
	_ = v1564
	var v1569 int32
	_ = v1569
	var v1577 int32
	_ = v1577
	var v1581 int64
	_ = v1581
	var v1582 int32
	_ = v1582
	var v1583 int32
	_ = v1583
	var v1586 int32
	_ = v1586
	var v1589 int64
	_ = v1589
	var v1592 int32
	_ = v1592
	var v1597 int32
	_ = v1597
	var v1599 int64
	_ = v1599
	var v1604 int32
	_ = v1604
	var v1610 int64
	_ = v1610
	var v1613 int32
	_ = v1613
	var v1620 int32
	_ = v1620
	var v1621 int32
	_ = v1621
	var v1626 int32
	_ = v1626
	var v1628 int32
	_ = v1628
	var v1634 int32
	_ = v1634
	var v1641 int32
	_ = v1641
	var v1649 int32
	_ = v1649
	var v1650 int32
	_ = v1650
	var v1654 int32
	_ = v1654
	var v1655 int32
	_ = v1655
	var v1656 int32
	_ = v1656
	var v1662 int32
	_ = v1662
	var v1667 int32
	_ = v1667
	var v1675 int32
	_ = v1675
	var v1677 int32
	_ = v1677
	var v1678 int32
	_ = v1678
	var v1680 int32
	_ = v1680
	var v1683 int32
	_ = v1683
	var v1689 int32
	_ = v1689
	var v1690 int32
	_ = v1690
	var v1691 int32
	_ = v1691
	var v1699 int32
	_ = v1699
	var v1708 int32
	_ = v1708
	var v1710 int32
	_ = v1710
	var v1712 int32
	_ = v1712
	var v1714 int32
	_ = v1714
	var v1717 int32
	_ = v1717
	var v1721 int32
	_ = v1721
	var v1722 int32
	_ = v1722
	var v1724 int32
	_ = v1724
	var v1733 int32
	_ = v1733
	var v1738 int32
	_ = v1738
	var v1740 int32
	_ = v1740
	var v1746 int32
	_ = v1746
	var v1747 int32
	_ = v1747
	var v1749 int32
	_ = v1749
	var v1755 int32
	_ = v1755
	var v1759 int32
	_ = v1759
	var v1761 int32
	_ = v1761
	var v1763 int32
	_ = v1763
	var v1767 int32
	_ = v1767
	var v1771 int32
	_ = v1771
	var v1773 int32
	_ = v1773
	var v1774 int32
	_ = v1774
	var v1776 int32
	_ = v1776
	var v1782 int32
	_ = v1782
	var v1785 int32
	_ = v1785
	var v1789 int32
	_ = v1789
	var v1790 int32
	_ = v1790
	var v1791 int32
	_ = v1791
	var v1795 int32
	_ = v1795
	var v1798 int32
	_ = v1798
	var v1799 int32
	_ = v1799
	var v1802 int32
	_ = v1802
	var v1810 int32
	_ = v1810
	var v1812 int32
	_ = v1812
	var v1814 int32
	_ = v1814
	var v1817 int32
	_ = v1817
	var v1823 int32
	_ = v1823
	var v1827 int32
	_ = v1827
	var v1836 int32
	_ = v1836
	var v1838 int32
	_ = v1838
	var v1845 int32
	_ = v1845
	var v1850 int32
	_ = v1850
	var v1851 int32
	_ = v1851
	var v1852 int32
	_ = v1852
	var v1877 int32
	_ = v1877
	var v1884 int32
	_ = v1884
	v19 = m.G0
	v21 = v19 - int32(2176)
	m.G0 = v21
	v25 = l1 + l2 - int32(1)
	v29 = l3
	v30 = l4
	v31 = l1
	goto L2
L1:
	;
	m.G0 = v21 + int32(2176)
	return v1884 - l1
L2:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	if v44 != int32(37) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v1877 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v1877)
	v1884 = v31
	goto L1
L4:
	;
	goto L3
L5:
	;
	if v44 == int32(0) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v58 = v56 + int32(1)
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v59)), 0, 1))))
	if v61&int32(4) != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	if v31 == v25 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v44)
	v51 = int32(1)
	v29 = v29 + v51
	v31 = v31 + v51
	goto L2
L10:
	;
	if v1329&int32(255) != int32(46) {
		goto L290
	} else {
		goto L291
	}
L11:
	;
	v64 = int32(0)
	v68 = v64
	v69 = v29
	v72 = v64
	v74 = v59
	goto L14
L12:
	;
	goto L13
L13:
	;
	v1225 = base.B2i32(v59 == int32(45))
	if v59 == int32(45) {
		goto L268
	} else {
		goto L269
	}
L14:
	;
	v91 = base.I32_extend8_s(v74) + v72*int32(10) - int32(48)
	if v91 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v97 != int32(36) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v92 = v68
	goto L18
L17:
	;
	v92 = v68 | int32(4)
	goto L18
L18:
	;
	v94 = v69 + int32(1)
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(2))), 0, 1))))
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v97)), 0, 1))))
	if v99&int32(4) != 0 {
		v68 = v92
		v69 = v94
		v72 = v91
		v74 = v97
		goto L14
	} else {
		goto L19
	}
L19:
	;
	goto L15
L20:
	;
	v1323 = v92
	v1324 = v69 + int32(2)
	v1325 = v30
	v1327 = v91
	v1329 = v97
	goto L10
L21:
	;
	goto L22
L22:
	;
	v110 = v94
	v113 = v91
	v117 = v91
	v122 = int32(0)
	goto L23
L23:
	;
	v129 = v21 + int32(256) + v122*int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4))) = int32(0)
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 2, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 8))) = int64(0)
	v139 = v110 + int32(2) + base.B2i32(v132 == int32(45))
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	if v140 == int32(42) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v301&int32(255) == int32(46) {
		goto L51
	} else {
		goto L52
	}
L26:
	;
	v143 = int32(0)
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 1, 1))))
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v144)), 0, 1))))
	if v146&int32(4) != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v230 = int32(0)
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v140)), 0, 1))))
	if v232&int32(4) != 0 {
		goto L41
	} else {
		goto L42
	}
L29:
	;
	v152 = v139
	v153 = v143
	v159 = v144
	v164 = int32(0)
	goto L32
L30:
	;
	v195 = v139
	v196 = v143
	v211 = int32(1)
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4))) = v211
	v214 = v196 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v214
	v220 = v21 + int32(1152) + v214<<(uint(int32(5))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4))) = int32(0)
	v223 = int32(100)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))) = uint8(v223)
	if base.Ui32(v196) < base.Ui32(v113) {
		goto L38
	} else {
		goto L39
	}
L32:
	;
	v173 = base.I32_extend8_s(v159) + v153*int32(10) - int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v173
	if v173 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v195 = v184
	v196 = v173
	v211 = v180 | int32(1)
	goto L31
L34:
	;
	v178 = v164 | int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4))) = v178
	v180 = v178
	goto L36
L35:
	;
	v180 = v164
	goto L36
L36:
	;
	v184 = v152 + int32(1)
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+int32(2))), 0, 1))))
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v185)), 0, 1))))
	if v187&int32(4) != 0 {
		v152 = v184
		v153 = v173
		v159 = v185
		v164 = v180
		goto L32
	} else {
		goto L37
	}
L37:
	;
	goto L33
L38:
	;
	v226 = v113
	goto L40
L39:
	;
	v226 = v196
	goto L40
L40:
	;
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 2, 1))))
	v298 = v226
	v301 = v227
	v306 = v211
	v310 = v195 + int32(2)
	goto L25
L41:
	;
	v238 = v139
	v239 = int32(0)
	v245 = v140
	v250 = v230
	goto L44
L42:
	;
	v276 = v139
	v283 = v140
	v288 = v230
	goto L43
L43:
	;
	v298 = v113
	v301 = v283
	v306 = v288
	v310 = v276
	goto L25
L44:
	;
	v259 = base.I32_extend8_s(v245) + v239*int32(10) - int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v259
	if v259 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v276 = v268
	v283 = v269
	v288 = v266
	goto L43
L46:
	;
	v264 = v250 | int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4))) = v264
	v266 = v264
	goto L48
L47:
	;
	v266 = v250
	goto L48
L48:
	;
	v268 = v238 + int32(1)
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v269)), 0, 1))))
	if v271&int32(4) != 0 {
		v238 = v268
		v239 = v259
		v245 = v269
		v250 = v266
		goto L44
	} else {
		goto L49
	}
L49:
	;
	goto L45
L50:
	;
	v459 = v117 - int32(1)
	v462 = v21 + int32(1152) + v459<<(uint(int32(5))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 4, 4))) = int32(0)
	v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))))
	switch v465 - int32(108) {
	case 0:
		goto L74
	default:
		v477 = v451
		goto L72
	case 14:
		goto L73
	}
L51:
	;
	v316 = v310 + int32(1)
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 1, 1))))
	if v317 == int32(42) {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4))) = int32(65535)
	v444 = v298
	v451 = v310
	goto L50
L54:
	;
	v320 = int32(0)
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 2, 1))))
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v321)), 0, 1))))
	if v323&int32(4) != 0 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L56
L56:
	;
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317+v58)), 0, 1))))
	if v398&int32(4) == int32(0) {
		goto L66
	} else {
		goto L67
	}
L57:
	;
	v328 = v316
	v329 = v320
	v335 = v321
	goto L60
L58:
	;
	v362 = v316
	v363 = v320
	goto L59
L59:
	;
	v379 = v363 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4))) = v379
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4))) = v306 | int32(2)
	v388 = v21 + int32(1152) + v379<<(uint(int32(5))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 4, 4))) = int32(0)
	v391 = int32(100)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 1))) = uint8(v391)
	if base.Ui32(v363) < base.Ui32(v298) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	v349 = base.I32_extend8_s(v335) + v329*int32(10) - int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4))) = v349
	v352 = v328 + int32(1)
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+int32(2))), 0, 1))))
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v355)), 0, 1))))
	if v357&int32(4) != 0 {
		v328 = v352
		v329 = v349
		v335 = v355
		goto L60
	} else {
		goto L62
	}
L61:
	;
	v362 = v352
	v363 = v349
	goto L59
L62:
	;
	goto L61
L63:
	;
	v394 = v298
	goto L65
L64:
	;
	v394 = v363
	goto L65
L65:
	;
	v444 = v394
	v451 = v362 + int32(2)
	goto L50
L66:
	;
	v444 = v298
	v451 = v316
	goto L50
L67:
	;
	goto L68
L68:
	;
	v406 = v316
	v407 = v317
	v413 = int32(0)
	goto L69
L69:
	;
	v427 = base.I32_extend8_s(v407) + v413*int32(10) - int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4))) = v427
	v430 = v406 + int32(1)
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 1))))
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v431)), 0, 1))))
	if v433&int32(4) != 0 {
		v406 = v430
		v407 = v431
		v413 = v427
		goto L69
	} else {
		goto L71
	}
L70:
	;
	v444 = v298
	v451 = v430
	goto L50
L71:
	;
	goto L70
L72:
	;
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 1))) = uint8(v478)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v478)
	v482 = v477 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 20, 4))) = v482
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4))) = v459
	v488 = v482
	goto L77
L73:
	;
	v477 = v451 + int32(1)
	goto L72
L74:
	;
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 1, 1))))
	if v468 != int32(108) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 4, 4))) = int32(1)
	v477 = v451 + int32(2)
	goto L72
L76:
	;
	v1154 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 24, 4))) = v488 - v1154
	v1157 = int32(0)
	v1160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488+v1154)), 0, 1))))
	v1162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v1160)), 0, 1))))
	if v1162&int32(4) != 0 {
		goto L259
	} else {
		goto L260
	}
L77:
	;
	v503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 1))))
	if v503 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 24, 4))) = v488
	if v444 != 0 {
		goto L83
	} else {
		goto L84
	}
L79:
	;
	if v503 == int32(37) {
		goto L76
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	goto L78
L82:
	;
	v488 = v488 + int32(1)
	goto L77
L83:
	;
	v513 = v21 + int32(1152)
	v515 = v30
	v517 = v444
	goto L86
L84:
	;
	goto L85
L85:
	;
	v609 = v21 + int32(256)
	v612 = v31
	v615 = int32(0)
	goto L100
L86:
	;
	v529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))))
	switch v529 - int32(88) {
	case 0, 12, 17, 23, 24, 29, 32:
		goto L91
	default:
		v579 = v515
		goto L88
	case 11:
		goto L90
	case 14, 15:
		goto L92
	case 27:
		goto L93
	}
L87:
	;
	goto L85
L88:
	;
	v585 = v517 - int32(1)
	if v585 != 0 {
		v513 = v513 + int32(32)
		v515 = v579
		v517 = v585
		goto L86
	} else {
		goto L99
	}
L89:
	;
	v579 = v515 + int32(4)
	goto L88
L90:
	;
	v574 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513+int32(16))), 0, 8))) = v574
	goto L89
L91:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513+int32(4))), 0, 4)))
	if v548 != 0 {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	v541 = (v515 + int32(7)) & int32(-8)
	v542 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513+int32(24))), 0, 8))) = v542
	v579 = v541 + int32(8)
	goto L88
L93:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513+int32(8))), 0, 4))) = v534
	goto L89
L94:
	;
	v554 = (v515 + int32(7)) & int32(-8)
	v555 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513+int32(16))), 0, 8))) = v555
	v579 = v554 + int32(8)
	goto L88
L95:
	;
	goto L96
L96:
	;
	v560 = v515 + int32(4)
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 4)))
	switch v529 - int32(100) {
	case 0, 5:
		goto L98
	default:
		goto L97
	}
L97:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513+int32(16))), 0, 8))) = base.I64_extend_i32_u(v561)
	v579 = v560
	goto L88
L98:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513+int32(16))), 0, 8))) = base.I64_extend_i32_s(v561)
	v579 = v560
	goto L88
L99:
	;
	goto L87
L100:
	;
	v625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 0, 1))))
	v626 = base.I32_extend8_s(v625)
	switch v625 - int32(88) {
	case 0, 12, 17, 23, 24, 29, 32:
		goto L103
	default:
		v1098 = v612
		goto L102
	case 11:
		goto L105
	case 14, 15:
		goto L104
	case 27:
		goto L106
	}
L101:
	;
	v1152 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1148)), 0, 1))) = uint8(v1152)
	v1884 = v1148
	goto L1
L102:
	;
	if v1098 != v25 {
		goto L245
	} else {
		goto L246
	}
L103:
	;
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(4))), 0, 4)))
	v778 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(1152)+v774<<(uint(int32(5))%32))), 16, 8)))
	if v626 != int32(105) {
		goto L149
	} else {
		goto L150
	}
L104:
	;
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(12))), 0, 4)))
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(4))), 0, 4)))
	v734 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(1152)+v730<<(uint(int32(5))%32))), 24, 8)))
	v737 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(16))), 0, 1))))
	if v737&int32(2) != 0 {
		goto L132
	} else {
		goto L133
	}
L105:
	;
	if v612 == v25 {
		v1098 = v612
		goto L102
	} else {
		goto L131
	}
L106:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(4))), 0, 4)))
	v634 = int32(1)
	v635 = int32(0)
	v639 = v609 + int32(20)
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4)))
	v641 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 0, 1))))
	switch v641 - int32(66) {
	case 0:
		goto L112
	default:
		v657 = v634
		v658 = v635
		v660 = v635
		goto L107
	case 15:
		v651 = v634
		v652 = v635
		v653 = v634
		goto L108
	case 17:
		goto L110
	case 18:
		goto L111
	}
L107:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(12))), 0, 4)))
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(16))), 0, 4)))
	if v669&int32(2) != 0 {
		goto L113
	} else {
		goto L114
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4))) = v640 + int32(1)
	v657 = v653
	v658 = v651
	v660 = v652
	goto L107
L109:
	;
	v651 = v650
	v652 = v635
	v653 = v649
	goto L108
L110:
	;
	v649 = v634
	v650 = int32(0)
	goto L109
L111:
	;
	v651 = int32(0)
	v652 = int32(1)
	v653 = v634
	goto L108
L112:
	;
	v644 = int32(0)
	v649 = v644
	v650 = v644
	goto L109
L113:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(1152)+v666<<(uint(int32(5))%32))), 16, 4)))
	v678 = v677
	goto L115
L114:
	;
	v678 = v666
	goto L115
L115:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(1152)+v631<<(uint(int32(5))%32))), 8, 4)))
	if v657 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	if base.Ui32(v25) < base.Ui32(v612+v678+int32(1)) {
		goto L119
	} else {
		goto L120
	}
L117:
	;
	goto L118
L118:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(8))), 0, 4)))
	if v669&int32(1) != 0 {
		goto L125
	} else {
		goto L126
	}
L119:
	;
	v689 = v612 ^ int32(-1) + v25
	goto L121
L120:
	;
	v689 = v678
	goto L121
L121:
	;
	if v689 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	base.MemoryCopy(m, v612, v679, v689)
	goto L124
L123:
	;
	goto L124
L124:
	;
	v1098 = v689 + v612
	goto L102
L125:
	;
	v702 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(1152)+v694<<(uint(int32(5))%32))), 16, 8)))
	v703 = F_process_str_arg(m, l0, v612, v25, v702, v678, v679, v658, v660)
	mBase = m.M
	v706 = m.ExcPending
	if v706 != 0 {
		goto L128
	} else {
		goto L129
	}
L126:
	;
	goto L127
L127:
	;
	v708 = F_process_str_arg(m, l0, v612, v25, base.I64_extend_i32_u(v694), v678, v679, v658, v660)
	mBase = m.M
	v709 = m.ExcPending
	if v709 != 0 {
		goto L128
	} else {
		goto L130
	}
L128:
	;
	return int32(0)
L129:
	;
	v1098 = v703
	goto L102
L130:
	;
	v1098 = v708
	goto L102
L131:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(4))), 0, 4)))
	v719 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(1152)+v715<<(uint(int32(5))%32))), 16, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 0, 1))) = uint8(v719)
	v1098 = v612 + int32(1)
	goto L102
L132:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(1152)+v725<<(uint(int32(5))%32))), 16, 4)))
	v746 = v745
	goto L134
L133:
	;
	v746 = v725
	goto L134
L134:
	;
	v748 = int32(30)
	if base.Ui32(v748) <= base.Ui32(v746) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v751 = v748
	goto L137
L136:
	;
	v751 = v746
	goto L137
L137:
	;
	if v746 == int32(65535) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v754 = int32(6)
	goto L140
L139:
	;
	v754 = v751
	goto L140
L140:
	;
	v757 = v612 ^ int32(-1) + v25
	if base.Ui32(v754) < base.Ui32(v757) {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v759 = v754
	goto L143
L142:
	;
	v759 = v757
	goto L143
L143:
	;
	if v626 == int32(102) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v762 = F_my_fcvt(m, v734, v759, v612)
	mBase = m.M
	v763 = m.ExcPending
	if v763 != 0 {
		goto L128
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	v767 = F_my_gcvt(m, v734, int32(1), v759, v612, int32(0))
	mBase = m.M
	v768 = m.ExcPending
	if v768 != 0 {
		goto L128
	} else {
		goto L148
	}
L147:
	;
	v1098 = v762 + v612
	goto L102
L148:
	;
	v1098 = v767 + v612
	goto L102
L149:
	;
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(8))), 0, 4)))
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(16))), 0, 4)))
	if v1009&int32(1) != 0 {
		goto L207
	} else {
		goto L208
	}
L150:
	;
	v782 = v609 + int32(20)
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 0, 4)))
	v784 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 0, 1))))
	if v784 != int32(69) {
		goto L149
	} else {
		goto L151
	}
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 0, 4))) = v783 + int32(1)
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(12))), 0, 4)))
	v795 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(16))), 0, 1))))
	if v795&int32(2) != 0 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(1152)+v792<<(uint(int32(5))%32))), 16, 4)))
	v804 = v803
	goto L154
L153:
	;
	v804 = v792
	goto L154
L154:
	;
	v805 = v804 + v612
	if base.Ui32(v805) < base.Ui32(v25) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v807 = v805
	goto L157
L156:
	;
	v807 = v25
	goto L157
L157:
	;
	v808 = v807 - v612
	if base.Ui32(v808) < base.Ui32(int32(16)) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v811 = v21
	goto L160
L159:
	;
	v811 = v612
	goto L160
L160:
	;
	v817 = m.G0
	v819 = v817 - int32(80)
	if int64(0) <= v778 {
		goto L164
	} else {
		goto L165
	}
L161:
	;
	v922 = v917 - v811
	if base.Ui32(v922) <= base.Ui32(v808) {
		goto L182
	} else {
		goto L183
	}
L162:
	;
	goto L161
L163:
	;
	v838 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 64, 1))) = uint8(v838)
	v841 = v819 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v836) {
		goto L169
	} else {
		goto L170
	}
L164:
	;
	if v778 != int64(0) {
		v836 = v778
		v837 = v811
		goto L163
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	v824 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 1))) = uint8(v824)
	v836 = int64(0) - v778
	v837 = v811 + int32(1)
	goto L163
L167:
	;
	v832 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 2))) = uint16(v832)
	v917 = v811 + int32(1)
	goto L162
L168:
	;
	v904 = v837 - int32(1)
	v905 = v896
	goto L179
L169:
	;
	v844 = v836
	v847 = v841
	goto L172
L170:
	;
	v865 = v836
	v868 = v841
	goto L171
L171:
	;
	v875 = base.I32_wrap_i64(v865)
	v876 = v868
	goto L176
L172:
	;
	v852 = v847 - int32(1)
	v854 = base.I64_div_u_s(v844, int64(10))
	v859 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v844+v854*int64(4294967286)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 0, 1))) = uint8(v859)
	if base.Ui64(int64(21474836479)) < base.Ui64(v844) {
		v844 = v854
		v847 = v852
		goto L172
	} else {
		goto L174
	}
L173:
	;
	if base.Ui64(v844) < base.Ui64(int64(10)) {
		v896 = v852
		goto L168
	} else {
		goto L175
	}
L174:
	;
	goto L173
L175:
	;
	v865 = v854
	v868 = v852
	goto L171
L176:
	;
	v881 = v876 - int32(1)
	v883 = base.I32_div_u_s(v875, int32(10))
	v889 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v883*int32(246)+v875)&int32(255))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 0, 1))) = uint8(v889)
	if base.Ui32(int32(9)) < base.Ui32(v875) {
		v875 = v883
		v876 = v881
		goto L176
	} else {
		goto L178
	}
L177:
	;
	v896 = v881
	goto L168
L178:
	;
	goto L177
L179:
	;
	v909 = int32(1)
	v910 = v904 + v909
	v911 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 0, 1))) = uint8(v911)
	if v911 != 0 {
		v904 = v910
		v905 = v905 + v909
		goto L179
	} else {
		goto L181
	}
L180:
	;
	v917 = v910
	goto L162
L181:
	;
	goto L180
L182:
	;
	if v811 != v21 {
		goto L185
	} else {
		goto L186
	}
L183:
	;
	v930 = v612
	v931 = v808
	goto L184
L184:
	;
	if v931 < int32(3) {
		v1098 = v930
		goto L102
	} else {
		goto L188
	}
L185:
	;
	v928 = v922 + v612
	v930 = v928
	v931 = v807 - v928
	goto L184
L186:
	;
	if v922 == int32(0) {
		goto L185
	} else {
		goto L187
	}
L187:
	;
	base.MemoryCopy(m, v612, v811, v922)
	goto L185
L188:
	;
	v934 = int32(8736)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v930)), 0, 2))) = uint16(v934)
	v939 = base.I32_wrap_i64(v778)
	v940 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v940)
	if v939 <= v940 {
		goto L191
	} else {
		goto L192
	}
L189:
	;
	v995 = F_process_str_arg(m, l0, v930+int32(2), v807, int64(0), v804, v21, int32(0), int32(1))
	mBase = m.M
	v996 = m.ExcPending
	if v996 != 0 {
		goto L128
	} else {
		goto L205
	}
L190:
	;
	goto L189
L191:
	;
	if v939 != 0 {
		goto L194
	} else {
		goto L195
	}
L192:
	;
	if base.Ui32(v939-int32(120)) <= base.Ui32(int32(82)) {
		goto L198
	} else {
		goto L199
	}
L193:
	;
	v989 = F_strmake(m, v21, v987, int32(255))
	mBase = m.M
	goto L190
L194:
	;
	v948 = int32(8873501)
	goto L196
L195:
	;
	v948 = int32(8873461)
	goto L196
L196:
	;
	v987 = v948
	goto L193
L197:
	;
	v982 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	if v982 != 0 {
		goto L190
	} else {
		goto L204
	}
L198:
	;
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939<<(uint(int32(2))%32)+int32(15917552))), 0, 4)))
	v959 = F_strmake(m, v21, v957, int32(255))
	mBase = m.M
	goto L197
L199:
	;
	goto L200
L200:
	;
	v961 = F_strerror_r(m, v939, v21, int32(256))
	mBase = m.M
	v963 = F_strstr(m, v21, int32(8521720))
	mBase = m.M
	if v963 == int32(0) {
		goto L197
	} else {
		goto L201
	}
L201:
	;
	v966 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 13, 1))))
	if v966 != int32(58) {
		goto L197
	} else {
		goto L202
	}
L202:
	;
	v970 = v963 + int32(14)
	v971 = F_strlen(m, v970)
	mBase = m.M
	v973 = v971 + int32(1)
	if v973 == int32(0) {
		goto L197
	} else {
		goto L203
	}
L203:
	;
	base.MemoryCopy(m, v963+int32(13), v970, v973)
	goto L197
L204:
	;
	v987 = int32(8521706)
	goto L193
L205:
	;
	if base.Ui32(v807) <= base.Ui32(v995) {
		v1098 = v995
		goto L102
	} else {
		goto L206
	}
L206:
	;
	v998 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 0, 1))) = uint8(v998)
	v1098 = v995 + int32(1)
	goto L102
L207:
	;
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(1152)+v1006<<(uint(int32(5))%32))), 16, 4)))
	v1018 = v1017
	goto L209
L208:
	;
	v1018 = v1006
	goto L209
L209:
	;
	v1022 = m.G0
	v1024 = v1022 - int32(32)
	m.G0 = v1024
	v1026 = v25 - v612
	if base.B2i32(base.Ui32(v1026) < base.Ui32(int32(16)))|v1018 != 0 {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	v1098 = v1090
	goto L102
L211:
	;
	v1030 = v1024
	goto L213
L212:
	;
	v1030 = v612
	goto L213
L213:
	;
	switch v626 - int32(100) {
	case 0, 5:
		goto L219
	default:
		goto L215
	case 11:
		goto L216
	case 12:
		goto L217
	case 17:
		goto L218
	}
L214:
	;
	v1054 = v1053 - v1030
	if base.Ui32(v1054) <= base.Ui32(v1026) {
		goto L220
	} else {
		goto L221
	}
L215:
	;
	v1052 = F_ll2str(m, v778, v1030, int32(16), base.B2i32(v626 == int32(88)))
	mBase = m.M
	v1053 = v1052
	goto L214
L216:
	;
	v1048 = F_ll2str(m, v778, v1030, int32(8), int32(0))
	mBase = m.M
	v1053 = v1048
	goto L214
L217:
	;
	v1037 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 1))) = uint8(v1037)
	v1039 = int32(120)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 1, 1))) = uint8(v1039)
	v1045 = F_ll2str(m, v778, v1030+int32(2), int32(16), int32(0))
	mBase = m.M
	v1053 = v1045
	goto L214
L218:
	;
	v1036 = F_longlong10_to_str(m, v778, v1030, int32(10))
	mBase = m.M
	v1053 = v1036
	goto L214
L219:
	;
	v1034 = F_longlong10_to_str(m, v778, v1030, int32(-10))
	mBase = m.M
	v1053 = v1034
	goto L214
L220:
	;
	if v1030 != v1024 {
		v1086 = v612
		goto L223
	} else {
		goto L224
	}
L221:
	;
	v1090 = v612
	goto L222
L222:
	;
	m.G0 = v1024 + int32(32)
	goto L210
L223:
	;
	v1090 = v1086 + v1054
	goto L222
L224:
	;
	if base.Ui32(v1018) < base.Ui32(v1026) {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	v1058 = v1018
	goto L227
L226:
	;
	v1058 = v1026
	goto L227
L227:
	;
	if base.Ui32(v1054) < base.Ui32(v1058) {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v1061 = v1009 & int32(4)
	v1062 = v1058 - v1054
	if v1062 != 0 {
		goto L231
	} else {
		goto L232
	}
L229:
	;
	v1080 = v612
	goto L230
L230:
	;
	if v1054 == int32(0) {
		v1086 = v1080
		goto L223
	} else {
		goto L244
	}
L231:
	;
	if v1061 != 0 {
		goto L234
	} else {
		goto L235
	}
L232:
	;
	goto L233
L233:
	;
	if v626 != int32(112) {
		goto L237
	} else {
		goto L238
	}
L234:
	;
	v1065 = int32(48)
	goto L236
L235:
	;
	v1065 = int32(32)
	goto L236
L236:
	;
	base.MemoryFill(m, v612, v1065, v1062)
	goto L233
L237:
	;
	v1080 = v612 + v1062
	goto L230
L238:
	;
	if v1061 == int32(0) {
		goto L237
	} else {
		goto L239
	}
L239:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v1062) {
		goto L241
	} else {
		goto L242
	}
L240:
	;
	v1077 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 1, 1))) = uint8(v1077)
	goto L237
L241:
	;
	v1073 = int32(120)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 1, 1))) = uint8(v1073)
	goto L240
L242:
	;
	goto L243
L243:
	;
	v1075 = int32(120)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 1))) = uint8(v1075)
	goto L240
L244:
	;
	base.MemoryCopy(m, v1080, v1030, v1054)
	v1086 = v1080
	goto L223
L245:
	;
	v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(20))), 0, 4)))
	v1114 = v25 - v1098
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(24))), 0, 4)))
	v1116 = v1115 - v1113
	if v1114 < v1116 {
		goto L248
	} else {
		goto L249
	}
L246:
	;
	v1148 = v1098
	goto L247
L247:
	;
	goto L101
L248:
	;
	v1118 = v1114
	goto L250
L249:
	;
	v1118 = v1116
	goto L250
L250:
	;
	v1121 = v1118 + base.B2i32(base.Ui32(v1118+v1098) < base.Ui32(v25))
	if v1121 == int32(0) {
		v1139 = v1098
		goto L252
	} else {
		goto L253
	}
L251:
	;
	v1144 = v615 + int32(1)
	if base.Ui32(v1144) <= base.Ui32(v122) {
		v609 = v609 + int32(28)
		v612 = v1139
		v615 = v1144
		goto L100
	} else {
		goto L258
	}
L252:
	;
	goto L251
L253:
	;
	v1125 = v1098
	v1126 = v1113
	v1127 = v1121
	goto L254
L254:
	;
	v1129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1125)), 0, 1))) = uint8(v1129)
	if v1129 == int32(0) {
		v1139 = v1125
		goto L252
	} else {
		goto L256
	}
L255:
	;
	v1139 = v1134
	goto L252
L256:
	;
	v1133 = int32(1)
	v1134 = v1125 + v1133
	v1138 = v1127 - v1133
	if v1138 != 0 {
		v1125 = v1134
		v1126 = v1126 + v1133
		v1127 = v1138
		goto L254
	} else {
		goto L257
	}
L257:
	;
	goto L255
L258:
	;
	v1148 = v1139
	goto L247
L259:
	;
	v1167 = v1160
	v1168 = v488
	v1175 = v1157
	goto L262
L260:
	;
	v1201 = v488
	v1208 = v1157
	goto L261
L261:
	;
	if base.Ui32(v1208) < base.Ui32(v444) {
		goto L265
	} else {
		goto L266
	}
L262:
	;
	v1184 = v1168 + int32(1)
	v1190 = base.I32_extend8_s(v1167) + v1175*int32(10) - int32(48)
	v1193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1168+int32(2))), 0, 1))))
	v1195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v1193)), 0, 1))))
	if v1195&int32(4) != 0 {
		v1167 = v1193
		v1168 = v1184
		v1175 = v1190
		goto L262
	} else {
		goto L264
	}
L263:
	;
	v1201 = v1184
	v1208 = v1190
	goto L261
L264:
	;
	goto L263
L265:
	;
	v1219 = v444
	goto L267
L266:
	;
	v1219 = v1208
	goto L267
L267:
	;
	v110 = v1201
	v113 = v1219
	v117 = v1208
	v122 = v122 + int32(1)
	goto L23
L268:
	;
	v1226 = v29 + int32(2)
	goto L270
L269:
	;
	v1226 = v29 + int32(1)
	goto L270
L270:
	;
	if v59 == int32(45) {
		goto L272
	} else {
		goto L273
	}
L271:
	;
	v1320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 0, 1))))
	v1323 = v1303
	v1324 = v1319
	v1325 = v1305
	v1327 = v1307
	v1329 = v1320
	goto L10
L272:
	;
	v1229 = int32(2)
	goto L274
L273:
	;
	v1229 = int32(1)
	goto L274
L274:
	;
	v1231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v1229)), 0, 1))))
	if v1231 == int32(42) {
		goto L275
	} else {
		goto L276
	}
L275:
	;
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v1303 = int32(0)
	v1305 = v30 + int32(4)
	v1307 = v1234
	v1319 = v1226 + int32(1)
	goto L271
L276:
	;
	goto L277
L277:
	;
	v1240 = int32(0)
	v1242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231+v58)), 0, 1))))
	if v1242&int32(4) == v1240 {
		goto L279
	} else {
		goto L280
	}
L278:
	;
	v1303 = v1285
	v1305 = v30
	v1307 = v1289
	v1319 = v1291
	goto L271
L279:
	;
	v1285 = int32(0)
	v1289 = v1240
	v1291 = v1226
	goto L278
L280:
	;
	goto L281
L281:
	;
	v1251 = int32(0)
	v1252 = v1231
	v1255 = v1240
	v1257 = v1226
	goto L282
L282:
	;
	v1274 = base.I32_extend8_s(v1252) + v1255*int32(10) - int32(48)
	if v1274 != 0 {
		goto L284
	} else {
		goto L285
	}
L283:
	;
	v1285 = v1275
	v1289 = v1274
	v1291 = v1277
	goto L278
L284:
	;
	v1275 = v1251
	goto L286
L285:
	;
	v1275 = v1251 | int32(4)
	goto L286
L286:
	;
	v1277 = v1257 + int32(1)
	v1278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1277)), 0, 1))))
	v1280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v1278)), 0, 1))))
	if v1280&int32(4) != 0 {
		v1251 = v1275
		v1252 = v1278
		v1255 = v1274
		v1257 = v1277
		goto L282
	} else {
		goto L287
	}
L287:
	;
	goto L283
L288:
	;
	v1429 = int32(1)
	v1431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1413)), 0, 1))))
	switch v1431 - int32(108) {
	case 0:
		goto L302
	default:
		v1446 = v1413
		v1448 = v1431
		v1449 = v1429
		goto L300
	case 14:
		v1441 = v1429
		v1443 = v1429
		goto L301
	}
L289:
	;
	v1413 = v1395
	v1418 = v1400
	v1428 = v1325
	goto L288
L290:
	;
	v1395 = v1324
	v1400 = int32(65535)
	goto L289
L291:
	;
	goto L292
L292:
	;
	v1344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1324)), 1, 1))))
	if v1344 == int32(42) {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	v1349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 0, 4)))
	v1413 = v1324 + int32(2)
	v1418 = v1349
	v1428 = v1325 + int32(4)
	goto L288
L294:
	;
	goto L295
L295:
	;
	v1353 = v1324 + int32(1)
	v1354 = int32(0)
	v1356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v1344)), 0, 1))))
	if v1356&int32(4) == v1354 {
		v1395 = v1353
		v1400 = v1354
		goto L289
	} else {
		goto L296
	}
L296:
	;
	v1364 = v1353
	v1369 = v1354
	v1371 = v1344
	goto L297
L297:
	;
	v1384 = base.I32_extend8_s(v1371) + v1369*int32(10) - int32(48)
	v1386 = v1364 + int32(1)
	v1387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1386)), 0, 1))))
	v1389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v1387)), 0, 1))))
	if v1389&int32(4) != 0 {
		v1364 = v1386
		v1369 = v1384
		v1371 = v1387
		goto L297
	} else {
		goto L299
	}
L298:
	;
	v1395 = v1386
	v1400 = v1384
	goto L289
L299:
	;
	goto L298
L300:
	;
	v1451 = v1448 & int32(255)
	switch v1451 - int32(88) {
	case 0, 12, 17, 23, 24, 29, 32:
		goto L309
	default:
		goto L307
	case 11:
		goto L308
	case 14, 15:
		goto L310
	case 27:
		goto L311
	}
L301:
	;
	v1444 = v1413 + v1443
	v1445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1444)), 0, 1))))
	v1446 = v1444
	v1448 = v1445
	v1449 = v1441
	goto L300
L302:
	;
	v1434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1413)), 1, 1))))
	if v1434 != int32(108) {
		goto L303
	} else {
		goto L304
	}
L303:
	;
	v1446 = v1413 + int32(1)
	v1448 = v1434
	v1449 = v1429
	goto L300
L304:
	;
	goto L305
L305:
	;
	v1441 = int32(0)
	v1443 = int32(2)
	goto L301
L306:
	;
	v29 = v1850 + int32(1)
	v30 = v1851
	v31 = v1852
	goto L2
L307:
	;
	if base.Ui32(v25) <= base.Ui32(v31) {
		goto L4
	} else {
		goto L436
	}
L308:
	;
	if v31 == v25 {
		goto L307
	} else {
		goto L435
	}
L309:
	;
	if v1449 == int32(0) {
		goto L340
	} else {
		goto L341
	}
L310:
	;
	v1491 = int32(30)
	if base.Ui32(v1491) <= base.Ui32(v1418) {
		goto L325
	} else {
		goto L326
	}
L311:
	;
	v1457 = v1428 + int32(4)
	v1458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1428)), 0, 4)))
	v1459 = int32(0)
	v1461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1446)), 1, 1))))
	switch v1461 - int32(66) {
	case 0:
		goto L315
	default:
		v1482 = v1459
		v1483 = v1446
		v1484 = v1459
		goto L312
	case 15:
		goto L314
	case 17:
		v1465 = v1459
		goto L316
	case 18:
		goto L317
	}
L312:
	;
	v1486 = F_process_str_arg(m, l0, v31, v25, base.I64_extend_i32_u(v1327), v1418, v1458, v1482, v1484)
	mBase = m.M
	v1487 = m.ExcPending
	if v1487 != 0 {
		goto L128
	} else {
		goto L324
	}
L313:
	;
	v1482 = v1481
	v1483 = v1446 + int32(1)
	v1484 = v1480
	goto L312
L314:
	;
	v1480 = v1459
	v1481 = int32(1)
	goto L313
L315:
	;
	if base.Ui32(v25) < base.Ui32(v31+v1418+int32(1)) {
		goto L318
	} else {
		goto L319
	}
L316:
	;
	v1480 = v1465
	v1481 = int32(0)
	goto L313
L317:
	;
	v1465 = int32(1)
	goto L316
L318:
	;
	v1474 = v31 ^ int32(-1) + v25
	goto L320
L319:
	;
	v1474 = v1418
	goto L320
L320:
	;
	if v1474 != 0 {
		goto L321
	} else {
		goto L322
	}
L321:
	;
	base.MemoryCopy(m, v31, v1458, v1474)
	goto L323
L322:
	;
	goto L323
L323:
	;
	v29 = v1446 + int32(2)
	v30 = v1457
	v31 = v1474 + v31
	goto L2
L324:
	;
	v29 = v1483 + int32(1)
	v30 = v1457
	v31 = v1486
	goto L2
L325:
	;
	v1494 = v1491
	goto L327
L326:
	;
	v1494 = v1418
	goto L327
L327:
	;
	if v1418 == int32(65535) {
		goto L328
	} else {
		goto L329
	}
L328:
	;
	v1497 = int32(6)
	goto L330
L329:
	;
	v1497 = v1494
	goto L330
L330:
	;
	v1500 = v31 ^ int32(-1) + v25
	if base.Ui32(v1497) < base.Ui32(v1500) {
		goto L331
	} else {
		goto L332
	}
L331:
	;
	v1502 = v1497
	goto L333
L332:
	;
	v1502 = v1500
	goto L333
L333:
	;
	v1506 = (v1428 + int32(7)) & int32(-8)
	v1508 = v1506 + int32(8)
	v1509 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1506)), 0, 8)))
	if v1451 == int32(102) {
		goto L334
	} else {
		goto L335
	}
L334:
	;
	v1512 = F_my_fcvt(m, v1509, v1502, v31)
	mBase = m.M
	v1513 = m.ExcPending
	if v1513 != 0 {
		goto L128
	} else {
		goto L337
	}
L335:
	;
	goto L336
L336:
	;
	v1519 = F_my_gcvt(m, v1509, int32(1), v1502, v31, int32(0))
	mBase = m.M
	v1520 = m.ExcPending
	if v1520 != 0 {
		goto L128
	} else {
		goto L338
	}
L337:
	;
	v29 = v1446 + int32(1)
	v30 = v1508
	v31 = v1512 + v31
	goto L2
L338:
	;
	v29 = v1446 + int32(1)
	v30 = v1508
	v31 = v1519 + v31
	goto L2
L339:
	;
	if v1451 != int32(105) {
		goto L345
	} else {
		goto L346
	}
L340:
	;
	v1529 = (v1428 + int32(7)) & int32(-8)
	v1532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1529)), 0, 8)))
	v1540 = v1529 + int32(8)
	v1542 = v1532
	goto L339
L341:
	;
	goto L342
L342:
	;
	v1534 = v1428 + int32(4)
	v1535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1428)), 0, 4)))
	switch v1451 - int32(100) {
	case 0, 5:
		goto L344
	default:
		goto L343
	}
L343:
	;
	v1540 = v1534
	v1542 = base.I64_extend_i32_u(v1535)
	goto L339
L344:
	;
	v1540 = v1534
	v1542 = base.I64_extend_i32_s(v1535)
	goto L339
L345:
	;
	v1755 = base.I32_extend8_s(v1448)
	v1759 = m.G0
	v1761 = v1759 - int32(32)
	m.G0 = v1761
	v1763 = v25 - v31
	if base.B2i32(base.Ui32(v1763) < base.Ui32(int32(16)))|v1327 != 0 {
		goto L401
	} else {
		goto L402
	}
L346:
	;
	v1545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1446)), 1, 1))))
	if v1545 != int32(69) {
		goto L345
	} else {
		goto L347
	}
L347:
	;
	v1550 = v31 + v1418
	if base.Ui32(v1550) < base.Ui32(v25) {
		goto L348
	} else {
		goto L349
	}
L348:
	;
	v1552 = v1550
	goto L350
L349:
	;
	v1552 = v25
	goto L350
L350:
	;
	v1553 = v1552 - v31
	if base.Ui32(v1553) < base.Ui32(int32(16)) {
		goto L351
	} else {
		goto L352
	}
L351:
	;
	v1556 = v21 + int32(1152)
	goto L353
L352:
	;
	v1556 = v31
	goto L353
L353:
	;
	v1562 = m.G0
	v1564 = v1562 - int32(80)
	if int64(0) <= v1542 {
		goto L357
	} else {
		goto L358
	}
L354:
	;
	v1667 = v1662 - v1556
	if base.Ui32(v1667) <= base.Ui32(v1553) {
		goto L375
	} else {
		goto L376
	}
L355:
	;
	goto L354
L356:
	;
	v1583 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 64, 1))) = uint8(v1583)
	v1586 = v1564 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v1581) {
		goto L362
	} else {
		goto L363
	}
L357:
	;
	if v1542 != int64(0) {
		v1581 = v1542
		v1582 = v1556
		goto L356
	} else {
		goto L360
	}
L358:
	;
	goto L359
L359:
	;
	v1569 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1556)), 0, 1))) = uint8(v1569)
	v1581 = int64(0) - v1542
	v1582 = v1556 + int32(1)
	goto L356
L360:
	;
	v1577 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1556)), 0, 2))) = uint16(v1577)
	v1662 = v1556 + int32(1)
	goto L355
L361:
	;
	v1649 = v1582 - int32(1)
	v1650 = v1641
	goto L372
L362:
	;
	v1589 = v1581
	v1592 = v1586
	goto L365
L363:
	;
	v1610 = v1581
	v1613 = v1586
	goto L364
L364:
	;
	v1620 = base.I32_wrap_i64(v1610)
	v1621 = v1613
	goto L369
L365:
	;
	v1597 = v1592 - int32(1)
	v1599 = base.I64_div_u_s(v1589, int64(10))
	v1604 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1589+v1599*int64(4294967286)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1597)), 0, 1))) = uint8(v1604)
	if base.Ui64(int64(21474836479)) < base.Ui64(v1589) {
		v1589 = v1599
		v1592 = v1597
		goto L365
	} else {
		goto L367
	}
L366:
	;
	if base.Ui64(v1589) < base.Ui64(int64(10)) {
		v1641 = v1597
		goto L361
	} else {
		goto L368
	}
L367:
	;
	goto L366
L368:
	;
	v1610 = v1599
	v1613 = v1597
	goto L364
L369:
	;
	v1626 = v1621 - int32(1)
	v1628 = base.I32_div_u_s(v1620, int32(10))
	v1634 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v1628*int32(246)+v1620)&int32(255))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1626)), 0, 1))) = uint8(v1634)
	if base.Ui32(int32(9)) < base.Ui32(v1620) {
		v1620 = v1628
		v1621 = v1626
		goto L369
	} else {
		goto L371
	}
L370:
	;
	v1641 = v1626
	goto L361
L371:
	;
	goto L370
L372:
	;
	v1654 = int32(1)
	v1655 = v1649 + v1654
	v1656 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1650)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1655)), 0, 1))) = uint8(v1656)
	if v1656 != 0 {
		v1649 = v1655
		v1650 = v1650 + v1654
		goto L372
	} else {
		goto L374
	}
L373:
	;
	v1662 = v1655
	goto L355
L374:
	;
	goto L373
L375:
	;
	if v1556 != v21+int32(1152) {
		goto L378
	} else {
		goto L379
	}
L376:
	;
	v1677 = v1553
	v1678 = v31
	goto L377
L377:
	;
	v1680 = v1446 + int32(1)
	if v1677 < int32(3) {
		v1850 = v1680
		v1851 = v1540
		v1852 = v1678
		goto L306
	} else {
		goto L381
	}
L378:
	;
	v1675 = v31 + v1667
	v1677 = v1552 - v1675
	v1678 = v1675
	goto L377
L379:
	;
	if v1667 == int32(0) {
		goto L378
	} else {
		goto L380
	}
L380:
	;
	base.MemoryCopy(m, v31, v1556, v1667)
	goto L378
L381:
	;
	v1683 = int32(8736)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1678)), 0, 2))) = uint16(v1683)
	v1689 = v21 + int32(1152)
	v1690 = base.I32_wrap_i64(v1542)
	v1691 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1689)), 0, 1))) = uint8(v1691)
	if v1690 <= v1691 {
		goto L384
	} else {
		goto L385
	}
L382:
	;
	v1746 = F_process_str_arg(m, l0, v1678+int32(2), v1552, int64(0), v1418, v1689, int32(0), int32(1))
	mBase = m.M
	v1747 = m.ExcPending
	if v1747 != 0 {
		goto L128
	} else {
		goto L398
	}
L383:
	;
	goto L382
L384:
	;
	if v1690 != 0 {
		goto L387
	} else {
		goto L388
	}
L385:
	;
	if base.Ui32(v1690-int32(120)) <= base.Ui32(int32(82)) {
		goto L391
	} else {
		goto L392
	}
L386:
	;
	v1740 = F_strmake(m, v1689, v1738, int32(255))
	mBase = m.M
	goto L383
L387:
	;
	v1699 = int32(8873501)
	goto L389
L388:
	;
	v1699 = int32(8873461)
	goto L389
L389:
	;
	v1738 = v1699
	goto L386
L390:
	;
	v1733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1689)), 0, 1))))
	if v1733 != 0 {
		goto L383
	} else {
		goto L397
	}
L391:
	;
	v1708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1690<<(uint(int32(2))%32)+int32(15917552))), 0, 4)))
	v1710 = F_strmake(m, v1689, v1708, int32(255))
	mBase = m.M
	goto L390
L392:
	;
	goto L393
L393:
	;
	v1712 = F_strerror_r(m, v1690, v1689, int32(256))
	mBase = m.M
	v1714 = F_strstr(m, v1689, int32(8521720))
	mBase = m.M
	if v1714 == int32(0) {
		goto L390
	} else {
		goto L394
	}
L394:
	;
	v1717 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1714)), 13, 1))))
	if v1717 != int32(58) {
		goto L390
	} else {
		goto L395
	}
L395:
	;
	v1721 = v1714 + int32(14)
	v1722 = F_strlen(m, v1721)
	mBase = m.M
	v1724 = v1722 + int32(1)
	if v1724 == int32(0) {
		goto L390
	} else {
		goto L396
	}
L396:
	;
	base.MemoryCopy(m, v1714+int32(13), v1721, v1724)
	goto L390
L397:
	;
	v1738 = int32(8521706)
	goto L386
L398:
	;
	if base.Ui32(v1552) <= base.Ui32(v1746) {
		v1850 = v1680
		v1851 = v1540
		v1852 = v1746
		goto L306
	} else {
		goto L399
	}
L399:
	;
	v1749 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1746)), 0, 1))) = uint8(v1749)
	v29 = v1446 + int32(2)
	v30 = v1540
	v31 = v1746 + int32(1)
	goto L2
L400:
	;
	v29 = v1446 + int32(1)
	v30 = v1540
	v31 = v1827
	goto L2
L401:
	;
	v1767 = v1761
	goto L403
L402:
	;
	v1767 = v31
	goto L403
L403:
	;
	switch v1755 - int32(100) {
	case 0, 5:
		goto L409
	default:
		goto L405
	case 11:
		goto L406
	case 12:
		goto L407
	case 17:
		goto L408
	}
L404:
	;
	v1791 = v1790 - v1767
	if base.Ui32(v1791) <= base.Ui32(v1763) {
		goto L410
	} else {
		goto L411
	}
L405:
	;
	v1789 = F_ll2str(m, v1542, v1767, int32(16), base.B2i32(v1755 == int32(88)))
	mBase = m.M
	v1790 = v1789
	goto L404
L406:
	;
	v1785 = F_ll2str(m, v1542, v1767, int32(8), int32(0))
	mBase = m.M
	v1790 = v1785
	goto L404
L407:
	;
	v1774 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1767)), 0, 1))) = uint8(v1774)
	v1776 = int32(120)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1767)), 1, 1))) = uint8(v1776)
	v1782 = F_ll2str(m, v1542, v1767+int32(2), int32(16), int32(0))
	mBase = m.M
	v1790 = v1782
	goto L404
L408:
	;
	v1773 = F_longlong10_to_str(m, v1542, v1767, int32(10))
	mBase = m.M
	v1790 = v1773
	goto L404
L409:
	;
	v1771 = F_longlong10_to_str(m, v1542, v1767, int32(-10))
	mBase = m.M
	v1790 = v1771
	goto L404
L410:
	;
	if v1767 != v1761 {
		v1823 = v31
		goto L413
	} else {
		goto L414
	}
L411:
	;
	v1827 = v31
	goto L412
L412:
	;
	m.G0 = v1761 + int32(32)
	goto L400
L413:
	;
	v1827 = v1823 + v1791
	goto L412
L414:
	;
	if base.Ui32(v1327) < base.Ui32(v1763) {
		goto L415
	} else {
		goto L416
	}
L415:
	;
	v1795 = v1327
	goto L417
L416:
	;
	v1795 = v1763
	goto L417
L417:
	;
	if base.Ui32(v1791) < base.Ui32(v1795) {
		goto L418
	} else {
		goto L419
	}
L418:
	;
	v1798 = v1323 & int32(4)
	v1799 = v1795 - v1791
	if v1799 != 0 {
		goto L421
	} else {
		goto L422
	}
L419:
	;
	v1817 = v31
	goto L420
L420:
	;
	if v1791 == int32(0) {
		v1823 = v1817
		goto L413
	} else {
		goto L434
	}
L421:
	;
	if v1798 != 0 {
		goto L424
	} else {
		goto L425
	}
L422:
	;
	goto L423
L423:
	;
	if v1755 != int32(112) {
		goto L427
	} else {
		goto L428
	}
L424:
	;
	v1802 = int32(48)
	goto L426
L425:
	;
	v1802 = int32(32)
	goto L426
L426:
	;
	base.MemoryFill(m, v31, v1802, v1799)
	goto L423
L427:
	;
	v1817 = v31 + v1799
	goto L420
L428:
	;
	if v1798 == int32(0) {
		goto L427
	} else {
		goto L429
	}
L429:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v1799) {
		goto L431
	} else {
		goto L432
	}
L430:
	;
	v1814 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1767)), 1, 1))) = uint8(v1814)
	goto L427
L431:
	;
	v1810 = int32(120)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))) = uint8(v1810)
	goto L430
L432:
	;
	goto L433
L433:
	;
	v1812 = int32(120)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1767)), 0, 1))) = uint8(v1812)
	goto L430
L434:
	;
	base.MemoryCopy(m, v1817, v1767, v1791)
	v1823 = v1817
	goto L413
L435:
	;
	v1836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1428)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v1836)
	v1838 = int32(1)
	v29 = v1446 + v1838
	v30 = v1428 + int32(4)
	v31 = v31 + v1838
	goto L2
L436:
	;
	v1845 = int32(37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v1845)
	v1850 = v1446
	v1851 = v1428
	v1852 = v31 + int32(1)
	goto L306
}
