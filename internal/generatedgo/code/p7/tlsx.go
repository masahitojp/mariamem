package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_TLSX_WriteRequest(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(0)
	if l0 == v5 {
		v213 = v5
	} else {
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
		if v18 == int32(3) {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
			if v22 != 0 {
				v24 = int32(1)
			} else {
				v24 = int32(0)
			}
		} else {
			v24 = int32(0)
		}
		if v24 == int32(0) {
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			v30 = base.B2i32(v27 != int32(254))
		} else {
			v30 = v5
		}
		if l1 == int32(0) {
			v213 = v5
		} else {
			if v30 != 0 {
				v213 = v5
			} else {
				v33 = int32(2)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))) = uint16(v33)
				if l2 == int32(1) {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v37 != 0 {
						v40 = v37
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 116, 4)))
						v40 = v39
					}
					v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2, 2))))
					if v41 == int32(0) {
						v44 = int32(32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 17, 1))) = uint8(v44)
					} else {
					}
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
					if v47 == int32(3) {
						v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
						if base.Ui32(int32(2)) < base.Ui32(v51) {
							v55 = int32(1)
						} else {
							v55 = int32(0)
						}
					} else {
						v55 = int32(0)
					}
					if v55 == int32(0) {
						v58 = int32(8)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 1))) = uint8(v58)
						v61 = int32(136)
					} else {
						v61 = int32(128)
					}
					v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 2))) = uint16(v62)
					v67 = v10 + int32(14)
					v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
					v69 = int32(3)
					v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 1, 1))))
					if base.B2i32(v68 == v69)&base.B2i32(base.Ui32(v69) < base.Ui32(v71)) == int32(0) {
						v77 = int32(8)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 22, 1))) = uint8(v77)
					} else {
					}
					v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(494))), 0, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 2))) = uint16(v79)
					v82 = v10 + int32(12)
					v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
					v84 = int32(3)
					v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 1, 1))))
					if base.B2i32(v83 == v84)&base.B2i32(base.Ui32(v84) < base.Ui32(v86)) == int32(0) {
						v121 = v61
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 1))) = uint8(v121)
					} else {
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
						if v92 != 0 {
						} else {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 68, 4)))
							if v94 == int32(0) {
								v121 = v61
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 1))) = uint8(v121)
							} else {
							}
						}
					}
				} else {
					if l2 != int32(13) {
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(-1)
						v101 = int32(255)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v101)
						v103 = int32(223)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 17, 1))) = uint8(v103)
						v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
						if v105&int32(3) == int32(0) {
							v110 = int32(127)
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4528, 4)))
							if v111 != 0 {
								v121 = v110
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 1))) = uint8(v121)
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 64, 4)))
								if v113 != 0 {
									v121 = v110
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 1))) = uint8(v121)
								} else {
									v115 = int32(127)
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
									if v116 != 0 {
										v121 = v115
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 1))) = uint8(v121)
									} else {
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 68, 4)))
										if v118 == int32(0) {
										} else {
											v121 = v115
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 1))) = uint8(v121)
										}
									}
								}
							}
						} else {
							v115 = int32(127)
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
							if v116 != 0 {
								v121 = v115
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 1))) = uint8(v121)
							} else {
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 68, 4)))
								if v118 == int32(0) {
								} else {
									v121 = v115
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 1))) = uint8(v121)
								}
							}
						}
					}
				}
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
				if v126 != 0 {
					v133 = F_TLSX_Write(m, v126, l1+int32(2), v10+int32(16), l2, v10+int32(30))
					mBase = m.M
					if v133 != 0 {
						v213 = v133
					} else {
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v135 == int32(0) {
							if l2 != int32(1) {
								v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
								v193 = v151
								v195 = v193 - int32(2)
								v196 = int32(8)
								v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v202)
								v204 = v193
							} else {
								v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
								if v152&int32(64) == int32(0) {
									v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
									v188 = v186
								} else {
									v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10, 2))) = uint16(v157)
									v160 = v10 + int32(10)
									v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
									v162 = int32(3)
									v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 1, 1))))
									if base.B2i32(v161 == v162)&base.B2i32(base.Ui32(v162) < base.Ui32(v164)) != 0 {
										v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
										if v168&int32(64) == int32(0) {
											v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
											v188 = v186
										} else {
											v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
											v175 = int32(5888)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v173)), 0, 2))) = uint16(v175)
											v182 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+(v173+int32(2))&int32(65535))), 0, 2))) = uint16(v182)
											v188 = v173 + int32(4)
										}
									} else {
										v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
										v175 = int32(5888)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v173)), 0, 2))) = uint16(v175)
										v182 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+(v173+int32(2))&int32(65535))), 0, 2))) = uint16(v182)
										v188 = v173 + int32(4)
									}
								}
								if base.Ui32(v188&int32(65535)) < base.Ui32(int32(3)) {
									v204 = v188
								} else {
									v193 = v188
									v195 = v193 - int32(2)
									v196 = int32(8)
									v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v202)
									v204 = v193
								}
							}
							v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v206 + v204&int32(65535)
							v213 = int32(0)
						} else {
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 344, 4)))
							if v138 == int32(0) {
								if l2 != int32(1) {
									v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
									v193 = v151
									v195 = v193 - int32(2)
									v196 = int32(8)
									v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v202)
									v204 = v193
								} else {
									v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
									if v152&int32(64) == int32(0) {
										v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
										v188 = v186
									} else {
										v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10, 2))) = uint16(v157)
										v160 = v10 + int32(10)
										v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
										v162 = int32(3)
										v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 1, 1))))
										if base.B2i32(v161 == v162)&base.B2i32(base.Ui32(v162) < base.Ui32(v164)) != 0 {
											v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
											if v168&int32(64) == int32(0) {
												v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
												v188 = v186
											} else {
												v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
												v175 = int32(5888)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v173)), 0, 2))) = uint16(v175)
												v182 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+(v173+int32(2))&int32(65535))), 0, 2))) = uint16(v182)
												v188 = v173 + int32(4)
											}
										} else {
											v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
											v175 = int32(5888)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v173)), 0, 2))) = uint16(v175)
											v182 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+(v173+int32(2))&int32(65535))), 0, 2))) = uint16(v182)
											v188 = v173 + int32(4)
										}
									}
									if base.Ui32(v188&int32(65535)) < base.Ui32(int32(3)) {
										v204 = v188
									} else {
										v193 = v188
										v195 = v193 - int32(2)
										v196 = int32(8)
										v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v202)
										v204 = v193
									}
								}
								v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v206 + v204&int32(65535)
								v213 = int32(0)
							} else {
								v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
								v147 = F_TLSX_Write(m, v138, l1+v141, v10+int32(16), l2, v10+int32(30))
								mBase = m.M
								if v147 != 0 {
									v213 = v147
								} else {
									if l2 != int32(1) {
										v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
										v193 = v151
										v195 = v193 - int32(2)
										v196 = int32(8)
										v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v202)
										v204 = v193
									} else {
										v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
										if v152&int32(64) == int32(0) {
											v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
											v188 = v186
										} else {
											v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10, 2))) = uint16(v157)
											v160 = v10 + int32(10)
											v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
											v162 = int32(3)
											v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 1, 1))))
											if base.B2i32(v161 == v162)&base.B2i32(base.Ui32(v162) < base.Ui32(v164)) != 0 {
												v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
												if v168&int32(64) == int32(0) {
													v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
													v188 = v186
												} else {
													v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
													v175 = int32(5888)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v173)), 0, 2))) = uint16(v175)
													v182 = int32(0)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+(v173+int32(2))&int32(65535))), 0, 2))) = uint16(v182)
													v188 = v173 + int32(4)
												}
											} else {
												v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
												v175 = int32(5888)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v173)), 0, 2))) = uint16(v175)
												v182 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+(v173+int32(2))&int32(65535))), 0, 2))) = uint16(v182)
												v188 = v173 + int32(4)
											}
										}
										if base.Ui32(v188&int32(65535)) < base.Ui32(int32(3)) {
											v204 = v188
										} else {
											v193 = v188
											v195 = v193 - int32(2)
											v196 = int32(8)
											v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v202)
											v204 = v193
										}
									}
									v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v206 + v204&int32(65535)
									v213 = int32(0)
								}
							}
						}
					}
				} else {
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v135 == int32(0) {
						if l2 != int32(1) {
							v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
							v193 = v151
							v195 = v193 - int32(2)
							v196 = int32(8)
							v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v202)
							v204 = v193
						} else {
							v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
							if v152&int32(64) == int32(0) {
								v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
								v188 = v186
							} else {
								v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10, 2))) = uint16(v157)
								v160 = v10 + int32(10)
								v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
								v162 = int32(3)
								v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 1, 1))))
								if base.B2i32(v161 == v162)&base.B2i32(base.Ui32(v162) < base.Ui32(v164)) != 0 {
									v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
									if v168&int32(64) == int32(0) {
										v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
										v188 = v186
									} else {
										v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
										v175 = int32(5888)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v173)), 0, 2))) = uint16(v175)
										v182 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+(v173+int32(2))&int32(65535))), 0, 2))) = uint16(v182)
										v188 = v173 + int32(4)
									}
								} else {
									v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
									v175 = int32(5888)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v173)), 0, 2))) = uint16(v175)
									v182 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+(v173+int32(2))&int32(65535))), 0, 2))) = uint16(v182)
									v188 = v173 + int32(4)
								}
							}
							if base.Ui32(v188&int32(65535)) < base.Ui32(int32(3)) {
								v204 = v188
							} else {
								v193 = v188
								v195 = v193 - int32(2)
								v196 = int32(8)
								v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v202)
								v204 = v193
							}
						}
						v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v206 + v204&int32(65535)
						v213 = int32(0)
					} else {
						v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 344, 4)))
						if v138 == int32(0) {
							if l2 != int32(1) {
								v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
								v193 = v151
								v195 = v193 - int32(2)
								v196 = int32(8)
								v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v202)
								v204 = v193
							} else {
								v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
								if v152&int32(64) == int32(0) {
									v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
									v188 = v186
								} else {
									v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10, 2))) = uint16(v157)
									v160 = v10 + int32(10)
									v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
									v162 = int32(3)
									v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 1, 1))))
									if base.B2i32(v161 == v162)&base.B2i32(base.Ui32(v162) < base.Ui32(v164)) != 0 {
										v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
										if v168&int32(64) == int32(0) {
											v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
											v188 = v186
										} else {
											v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
											v175 = int32(5888)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v173)), 0, 2))) = uint16(v175)
											v182 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+(v173+int32(2))&int32(65535))), 0, 2))) = uint16(v182)
											v188 = v173 + int32(4)
										}
									} else {
										v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
										v175 = int32(5888)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v173)), 0, 2))) = uint16(v175)
										v182 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+(v173+int32(2))&int32(65535))), 0, 2))) = uint16(v182)
										v188 = v173 + int32(4)
									}
								}
								if base.Ui32(v188&int32(65535)) < base.Ui32(int32(3)) {
									v204 = v188
								} else {
									v193 = v188
									v195 = v193 - int32(2)
									v196 = int32(8)
									v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v202)
									v204 = v193
								}
							}
							v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v206 + v204&int32(65535)
							v213 = int32(0)
						} else {
							v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
							v147 = F_TLSX_Write(m, v138, l1+v141, v10+int32(16), l2, v10+int32(30))
							mBase = m.M
							if v147 != 0 {
								v213 = v147
							} else {
								if l2 != int32(1) {
									v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
									v193 = v151
									v195 = v193 - int32(2)
									v196 = int32(8)
									v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v202)
									v204 = v193
								} else {
									v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
									if v152&int32(64) == int32(0) {
										v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
										v188 = v186
									} else {
										v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10, 2))) = uint16(v157)
										v160 = v10 + int32(10)
										v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
										v162 = int32(3)
										v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 1, 1))))
										if base.B2i32(v161 == v162)&base.B2i32(base.Ui32(v162) < base.Ui32(v164)) != 0 {
											v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
											if v168&int32(64) == int32(0) {
												v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
												v188 = v186
											} else {
												v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
												v175 = int32(5888)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v173)), 0, 2))) = uint16(v175)
												v182 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+(v173+int32(2))&int32(65535))), 0, 2))) = uint16(v182)
												v188 = v173 + int32(4)
											}
										} else {
											v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
											v175 = int32(5888)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v173)), 0, 2))) = uint16(v175)
											v182 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+(v173+int32(2))&int32(65535))), 0, 2))) = uint16(v182)
											v188 = v173 + int32(4)
										}
									}
									if base.Ui32(v188&int32(65535)) < base.Ui32(int32(3)) {
										v204 = v188
									} else {
										v193 = v188
										v195 = v193 - int32(2)
										v196 = int32(8)
										v202 = v195<<(uint(v196)%32) | int32(base.Ui32(v195&int32(65280))>>(uint(v196)%32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v202)
										v204 = v193
									}
								}
								v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v206 + v204&int32(65535)
								v213 = int32(0)
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v10 + int32(32)
	return v213
}
