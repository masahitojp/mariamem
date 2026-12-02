package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ToTraditionalInline_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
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
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(288)
	m.G0 = v10
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 31, 1))) = uint8(v6)
	v14 = int32(-173)
	if l0 == v6 {
		v248 = v14
	} else {
		if l1 == int32(0) {
			v248 = v14
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v19
			v22 = v10 + int32(32)
			v23 = int32(0)
			base.MemoryFill(m, v22, v23, int32(252))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4))) = int32(3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4))) = int32(2)
			v30 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 1))) = uint8(v30)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = v10 + int32(31)
			v42 = F_GetASN_Items(m, int32(15938368), v22, int32(9), v30, l0, v10+int32(24), l2)
			mBase = m.M
			v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 31, 1))))
			if base.Ui32(v30) < base.Ui32(v45) {
				v48 = int32(-140)
			} else {
				v48 = v23
			}
			if v42 != 0 {
				v49 = v42
			} else {
				v49 = v48
			}
			if v49 != 0 {
				v248 = v49
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 136, 4)))
				if v42 != 0 {
					v52 = int32(9)
				} else {
					v52 = v51
				}
				if v52 <= int32(2058777634) {
					switch v52 - int32(2025223203) {
					case 0:
						v66 = int32(-140)
						v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 197, 1))))
						if v67 == int32(0) {
							v248 = v66
						} else {
							v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 169, 1))))
							if v70 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
								v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v242 - l0
								v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 240, 4)))
								v248 = v245
							} else {
								v248 = v66
							}
						}
					case 1, 2, 3, 4:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
						v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 236, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v242 - l0
						v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 240, 4)))
						v248 = v245
					case 5:
						v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 225, 1))))
						if v74 == int32(0) {
							v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 197, 1))))
							if v79 != 0 {
								v80 = int32(-140)
							} else {
								v80 = int32(0)
							}
							if v80 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
								v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v242 - l0
								v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 240, 4)))
								v248 = v245
							} else {
								v248 = v80
							}
						} else {
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 200, 4)))
							v84 = l0 + v83
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 208, 4)))
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 204, 4)))
							v88 = v85 + (v86 - v84)
							v90 = v10 + int32(20)
							v92 = v10 + int32(16)
							v94 = v10 + int32(12)
							v98 = m.G0
							v100 = v98 - int32(448)
							m.G0 = v100
							if v84 == int32(0) {
								v218 = int32(-173)
							} else {
								if v88 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(4)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(26)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = int32(20)
									v218 = int32(0)
								} else {
									v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
									if v113 != int32(48) {
										v116 = int32(-140)
										if v113 != int32(5) {
											v218 = v116
										} else {
											if v88 == int32(1) {
												v218 = v116
											} else {
												v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 1, 1))))
												if v121 != 0 {
													v218 = v116
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(4)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(26)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = int32(20)
													v218 = int32(0)
												}
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(4)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(26)
										v132 = int32(20)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 14, 2))) = uint16(v132)
										v135 = v100 + int32(16)
										v136 = int32(0)
										base.MemoryFill(m, v135, v136, int32(420))
										v139 = int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 376, 1))) = uint8(v139)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 284, 4))) = v136
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 228, 4))) = int32(21)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 116, 4))) = v136
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4))) = v136
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 360, 4))) = v100 + int32(14)
										v159 = F_GetASN_Items(m, int32(15940272), v135, int32(15), int32(1), v84, v100+int32(8), v88)
										mBase = m.M
										if v159 != 0 {
											v180 = v159
										} else {
											v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 125, 1))))
											if v160 == int32(0) {
												v180 = v159
											} else {
												v163 = int32(-140)
												v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 120, 4)))
												v166 = v164 - int32(2092137208)
												if base.Ui32(int32(6)) < base.Ui32(v166) {
													v180 = v163
												} else {
													if int32(base.Ui32(int32(75))>>(uint(v166)%32))&int32(1) == int32(0) {
														v180 = v163
													} else {
														v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(15940988))), 0, 1))))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v177
														v180 = int32(0)
													}
												}
											}
										}
										v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 232, 4)))
										if v183 != int32(2025223210) {
											v186 = int32(-140)
										} else {
											v186 = v180
										}
										v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 237, 1))))
										if v187 != 0 {
											v188 = v186
										} else {
											v188 = v180
										}
										if v180 != 0 {
											v189 = v180
										} else {
											v189 = v188
										}
										if v189 != 0 {
											if v189 != 0 {
												v218 = v189
											} else {
												v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 14, 2))))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = v211
												v218 = int32(0)
											}
										} else {
											v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 293, 1))))
											if v190 == int32(0) {
												if v189 != 0 {
													v218 = v189
												} else {
													v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 14, 2))))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = v211
													v218 = int32(0)
												}
											} else {
												v193 = int32(-140)
												v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 288, 4)))
												v196 = v194 - int32(2092137208)
												if base.Ui32(int32(6)) < base.Ui32(v196) {
													v218 = v193
												} else {
													if int32(base.Ui32(int32(75))>>(uint(v196)%32))&int32(1) == int32(0) {
														v218 = v193
													} else {
														v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+int32(15940996))), 0, 1))))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v207
														v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 14, 2))))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = v211
														v218 = int32(0)
													}
												}
											}
										}
									}
								}
							}
							m.G0 = v100 + int32(448)
							if v218 != 0 {
								v248 = int32(-140)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
								v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v242 - l0
								v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 240, 4)))
								v248 = v245
							}
						}
					default:
						if v52 != int32(826901527) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
							v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 236, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v242 - l0
							v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 240, 4)))
							v248 = v245
						} else {
							v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 197, 1))))
							if v227 != 0 {
								v228 = int32(-140)
							} else {
								v228 = int32(0)
							}
							if l4 != 0 {
								v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v229
							} else {
							}
							if v228 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
								v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v242 - l0
								v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 240, 4)))
								v248 = v245
							} else {
								v248 = v228
							}
						}
					}
				} else {
					if v52 == int32(2058777635) {
						v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 197, 1))))
						v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 169, 1))))
						if v233|v234 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
							v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 236, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v242 - l0
							v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 240, 4)))
							v248 = v245
						} else {
							v248 = int32(-140)
						}
					} else {
						if v52 != int32(2140104148) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
							v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 236, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v242 - l0
							v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 240, 4)))
							v248 = v245
						} else {
							v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 197, 1))))
							v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 169, 1))))
							if v61|v62 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
								v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v242 - l0
								v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 240, 4)))
								v248 = v245
							} else {
								v248 = int32(-140)
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v10 + int32(288)
	return v248
}
func F_ToTraditional_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v4
	if l0 == v4 {
		v147 = int32(-173)
	} else {
		v16 = v8 + int32(12)
		v17 = int32(0)
		v20 = m.G0
		v22 = v20 - int32(288)
		m.G0 = v22
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 31, 1))) = uint8(v17)
		v26 = int32(-173)
		if l0 == v17 {
			v133 = v26
		} else {
			if v16 == int32(0) {
				v133 = v26
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v31
				v34 = v22 + int32(32)
				v35 = int32(0)
				base.MemoryFill(m, v34, v35, int32(252))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 160, 4))) = int32(3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4))) = int32(2)
				v42 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 1))) = uint8(v42)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 4))) = v22 + int32(31)
				v54 = F_GetASN_Items(m, int32(15938368), v34, int32(9), v42, l0, v22+int32(24), l1)
				mBase = m.M
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 31, 1))))
				if base.Ui32(v42) < base.Ui32(v57) {
					v60 = int32(-140)
				} else {
					v60 = v35
				}
				if v54 != 0 {
					v61 = v54
				} else {
					v61 = v60
				}
				if v61 != 0 {
					v133 = v61
				} else {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 136, 4)))
					if v54 != 0 {
						v64 = int32(9)
					} else {
						v64 = v63
					}
					if v64 <= int32(2058777634) {
						switch v64 - int32(2025223203) {
						case 0:
							v78 = int32(-140)
							v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 197, 1))))
							if v79 == int32(0) {
								v133 = v78
							} else {
								v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 169, 1))))
								if v82 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v64
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 236, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v127 - l0
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 240, 4)))
									v133 = v130
								} else {
									v133 = v78
								}
							}
						case 1, 2, 3, 4:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v64
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 236, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v127 - l0
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 240, 4)))
							v133 = v130
						case 5:
							v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 225, 1))))
							if v86 == int32(0) {
								v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 197, 1))))
								if v91 != 0 {
									v92 = int32(-140)
								} else {
									v92 = int32(0)
								}
								if v92 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v64
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 236, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v127 - l0
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 240, 4)))
									v133 = v130
								} else {
									v133 = v92
								}
							} else {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 200, 4)))
								v96 = l0 + v95
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 208, 4)))
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 204, 4)))
								v107 = F_DecodeRsaPssParams(m, v96, v97+(v98-v96), v22+int32(20), v22+int32(16), v22+int32(12))
								mBase = m.M
								if v107 != 0 {
									v133 = int32(-140)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v64
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 236, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v127 - l0
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 240, 4)))
									v133 = v130
								}
							}
						default:
							if v64 != int32(826901527) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v64
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v127 - l0
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 240, 4)))
								v133 = v130
							} else {
								v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 197, 1))))
								if v112 != 0 {
									v113 = int32(-140)
								} else {
									v113 = int32(0)
								}
								if v113 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v64
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 236, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v127 - l0
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 240, 4)))
									v133 = v130
								} else {
									v133 = v113
								}
							}
						}
					} else {
						if v64 == int32(2058777635) {
							v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 197, 1))))
							v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 169, 1))))
							if v118|v119 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v64
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v127 - l0
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 240, 4)))
								v133 = v130
							} else {
								v133 = int32(-140)
							}
						} else {
							if v64 != int32(2140104148) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v64
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v127 - l0
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 240, 4)))
								v133 = v130
							} else {
								v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 197, 1))))
								v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 169, 1))))
								if v73|v74 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v64
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 236, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v127 - l0
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 240, 4)))
									v133 = v130
								} else {
									v133 = int32(-140)
								}
							}
						}
					}
				}
			}
		}
		m.G0 = v22 + int32(288)
		if v133 < int32(0) {
			v147 = v133
		} else {
			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			if base.Ui32(l1) < base.Ui32(v139+v133) {
				v147 = int32(-132)
			} else {
				if v133 == int32(0) {
					v147 = v133
				} else {
					base.MemoryCopy(m, l0, l0+v139, v133)
					v147 = v133
				}
			}
		}
	}
	m.G0 = v8 + int32(16)
	return v147
}
func F_Transform_1(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v190 int32
	_ = v190
	var v199 int32
	_ = v199
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v257 int32
	_ = v257
	var v270 int32
	_ = v270
	var v279 int32
	_ = v279
	var v288 int32
	_ = v288
	var v297 int32
	_ = v297
	var v310 int32
	_ = v310
	var v319 int32
	_ = v319
	var v328 int32
	_ = v328
	var v337 int32
	_ = v337
	var v349 int32
	_ = v349
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v411 int32
	_ = v411
	var v422 int32
	_ = v422
	var v430 int32
	_ = v430
	var v440 int32
	_ = v440
	var v447 int32
	_ = v447
	var v458 int32
	_ = v458
	var v466 int32
	_ = v466
	var v476 int32
	_ = v476
	var v483 int32
	_ = v483
	var v494 int32
	_ = v494
	var v504 int32
	_ = v504
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v565 int32
	_ = v565
	var v579 int32
	_ = v579
	var v589 int32
	_ = v589
	var v599 int32
	_ = v599
	var v609 int32
	_ = v609
	var v623 int32
	_ = v623
	var v633 int32
	_ = v633
	var v643 int32
	_ = v643
	var v653 int32
	_ = v653
	var v666 int32
	_ = v666
	var v679 int32
	_ = v679
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v47 = int32(7)
	v49 = base.I32_rotl(v31+v36+(v38&(v39^v40)^v39)-int32(680876936), v47) + v38
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v62 = int32(12)
	v64 = base.I32_rotl(v34+v39+(v49&(v38^v40)^v40)-int32(389564586), v62) + v49
	v71 = int32(17)
	v73 = base.I32_rotl(v40+v53+(v64&(v49^v38)^v38)+int32(606105819), v71) + v64
	v80 = int32(22)
	v82 = base.I32_rotl(v38+v51+(v73&(v49^v64)^v49)-int32(1044525330), v80) + v73
	v91 = base.I32_rotl(v28+v49+(v82&(v64^v73)^v64)-int32(176418897), v47) + v82
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v106 = base.I32_rotl(v64+v35+(v91&(v82^v73)^v73)+int32(1200080426), v62) + v91
	v115 = base.I32_rotl(v95+v73+(v106&(v82^v91)^v82)-int32(1473231341), v71) + v106
	v124 = base.I32_rotl(v93+v82+(v115&(v106^v91)^v91)-int32(45705983), v80) + v115
	v133 = base.I32_rotl(v29+v91+(v124&(v115^v106)^v106)+int32(1770035416), v47) + v124
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v148 = base.I32_rotl(v106+v32+(v133&(v115^v124)^v115)-int32(1958414417), v62) + v133
	v157 = base.I32_rotl(v137+v115+(v148&(v124^v133)^v124)-int32(42063), v71) + v148
	v166 = base.I32_rotl(v135+v124+(v157&(v148^v133)^v133)-int32(1990404162), v80) + v157
	v175 = base.I32_rotl(v30+v133+(v166&(v148^v157)^v148)+int32(1804603682), v47) + v166
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v190 = base.I32_rotl(v148+v33+(v175&(v157^v166)^v157)-int32(40341101), v62) + v175
	v199 = base.I32_rotl(v179+v157+(v190&(v166^v175)^v166)-int32(1502002290), v71) + v190
	v208 = base.I32_rotl(v177+v166+(v199&(v175^v190)^v175)+int32(1236535329), v80) + v199
	v215 = int32(5)
	v217 = base.I32_rotl(v34+v175+((v208^v199)&v190^v199)-int32(165796510), v215) + v208
	v228 = int32(9)
	v230 = base.I32_rotl(v190+v95+((v208^v217)&v199^v208)-int32(1069501632), v228) + v217
	v237 = int32(14)
	v239 = base.I32_rotl(v199+v135+((v230^v217)&v208^v217)+int32(643717713), v237) + v230
	v246 = int32(20)
	v248 = base.I32_rotl(v208+v31+((v239^v230)&v217^v230)-int32(373897302), v246) + v239
	v257 = base.I32_rotl(v35+v217+((v248^v239)&v230^v239)-int32(701558691), v215) + v248
	v270 = base.I32_rotl(v230+v137+((v248^v257)&v239^v248)+int32(38016083), v228) + v257
	v279 = base.I32_rotl(v239+v177+((v270^v257)&v248^v257)-int32(660478335), v237) + v270
	v288 = base.I32_rotl(v248+v28+((v279^v270)&v257^v270)-int32(405537848), v246) + v279
	v297 = base.I32_rotl(v32+v257+((v288^v279)&v270^v279)+int32(568446438), v215) + v288
	v310 = base.I32_rotl(v270+v179+((v288^v297)&v279^v288)-int32(1019803690), v228) + v297
	v319 = base.I32_rotl(v279+v51+((v310^v297)&v288^v297)-int32(187363961), v237) + v310
	v328 = base.I32_rotl(v288+v29+((v319^v310)&v297^v310)+int32(1163531501), v246) + v319
	v337 = base.I32_rotl(v33+v297+((v328^v319)&v310^v319)-int32(1444681467), v215) + v328
	v349 = base.I32_rotl(v310+v53+((v328^v337)&v319^v328)-int32(51403784), v228) + v337
	v358 = base.I32_rotl(v319+v93+((v349^v337)&v328^v337)+int32(1735328473), v237) + v349
	v359 = v358 ^ v349
	v368 = base.I32_rotl(v328+v30+(v359&v337^v349)-int32(1926607734), v246) + v358
	v373 = int32(4)
	v375 = base.I32_rotl(v35+v337+(v359^v368)-int32(378558), v373) + v368
	v384 = int32(11)
	v386 = base.I32_rotl(v349+v29+(v368^v358^v375)-int32(2022574463), v384) + v375
	v392 = int32(16)
	v394 = base.I32_rotl(v358+v135+(v386^(v368^v375))+int32(1839030562), v392) + v386
	v402 = int32(23)
	v404 = base.I32_rotl(v368+v179+(v386^v375^v394)-int32(35309556), v402) + v394
	v411 = base.I32_rotl(v34+v375+(v394^v386^v404)-int32(1530992060), v373) + v404
	v422 = base.I32_rotl(v386+v28+(v404^v394^v411)+int32(1272893353), v384) + v411
	v430 = base.I32_rotl(v394+v93+(v422^(v404^v411))-int32(155497632), v392) + v422
	v440 = base.I32_rotl(v404+v137+(v422^v411^v430)-int32(1094730640), v402) + v430
	v447 = base.I32_rotl(v33+v411+(v430^v422^v440)+int32(681279174), v373) + v440
	v458 = base.I32_rotl(v422+v31+(v440^v430^v447)-int32(358537222), v384) + v447
	v466 = base.I32_rotl(v430+v51+(v458^(v440^v447))-int32(722521979), v392) + v458
	v476 = base.I32_rotl(v440+v95+(v458^v447^v466)+int32(76029189), v402) + v466
	v483 = base.I32_rotl(v32+v447+(v466^v458^v476)-int32(640364487), v373) + v476
	v494 = base.I32_rotl(v458+v30+(v476^v466^v483)-int32(421815835), v384) + v483
	v504 = base.I32_rotl(v466+v177+(v476^v483^v494)+int32(530742520), v392) + v494
	v511 = base.I32_rotl(v476+v53+(v494^v483^v504)-int32(995338651), v402) + v504
	v512 = int32(-1)
	v519 = int32(6)
	v521 = base.I32_rotl(v31+v483+(v511|(v494^v512)^v504)-int32(198630844), v519) + v511
	v533 = int32(10)
	v535 = base.I32_rotl(v494+v93+(v521|(v504^v512)^v511)+int32(1126891415), v533) + v521
	v543 = int32(15)
	v545 = base.I32_rotl(v504+v179+(v535|(v511^v512)^v521)-int32(1416354905), v543) + v535
	v553 = int32(21)
	v555 = base.I32_rotl(v511+v35+(v545|(v521^v512)^v535)-int32(57434055), v553) + v545
	v565 = base.I32_rotl(v30+v521+(v555|(v535^v512)^v545)+int32(1700485571), v519) + v555
	v579 = base.I32_rotl(v535+v51+(v565|(v545^v512)^v555)-int32(1894986606), v533) + v565
	v589 = base.I32_rotl(v545+v137+(v579|(v555^v512)^v565)-int32(1051523), v543) + v579
	v599 = base.I32_rotl(v555+v34+(v589|(v565^v512)^v579)-int32(2054922799), v553) + v589
	v609 = base.I32_rotl(v29+v565+(v599|(v579^v512)^v589)+int32(1873313359), v519) + v599
	v623 = base.I32_rotl(v579+v177+(v609|(v589^v512)^v599)-int32(30611744), v533) + v609
	v633 = base.I32_rotl(v589+v95+(v623|(v599^v512)^v609)-int32(1560198380), v543) + v623
	v643 = base.I32_rotl(v599+v33+(v633|(v609^v512)^v623)+int32(1309151649), v553) + v633
	v653 = base.I32_rotl(v28+v609+(v643|(v623^v512)^v633)-int32(145523070), v519) + v643
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v653 + v36
	v666 = base.I32_rotl(v623+v135+(v653|(v633^v512)^v643)-int32(1120210379), v533) + v653
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v39 + v666
	v679 = base.I32_rotl(v633+v53+(v666|(v643^v512)^v653)+int32(718787259), v543) + v666
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v40 + v679
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v679 + v38 + base.I32_rotl(v643+v32+(v679|(v653^v512)^v666)-int32(343485551), v553)
	return
}
func F___trunctfsf2(m *base.Module, l0 int64, l1 int64) float32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v31 int64
	_ = v31
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int64
	_ = v86
	var v88 int32
	_ = v88
	var v99 int64
	_ = v99
	var v107 int64
	_ = v107
	var v108 int64
	_ = v108
	var v126 int64
	_ = v126
	var v130 int64
	_ = v130
	var v131 int64
	_ = v131
	var v135 int64
	_ = v135
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v141 int64
	_ = v141
	var v142 int64
	_ = v142
	var v144 int64
	_ = v144
	var v148 int64
	_ = v148
	var v152 int64
	_ = v152
	var v153 int64
	_ = v153
	var v157 int32
	_ = v157
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v15 = l1 & int64(281474976710655)
	v19 = int64(base.Ui64(l1)>>(uint(int64(48))%64)) & int64(32767)
	v20 = base.I32_wrap_i64(v19)
	if base.Ui32(v20-int32(16257)) <= base.Ui32(int32(253)) {
		v27 = base.I32_wrap_i64(int64(base.Ui64(v15) >> (uint(int64(25)) % 64)))
		v31 = l1 & int64(33554431)
		v32 = int64(16777216)
		if v31 == v32 {
			v36 = base.B2i32(l0 == int64(0))
		} else {
			v36 = base.B2i32(base.Ui64(v31) < base.Ui64(v32))
		}
		if v36 == int32(0) {
			v49 = v27 + int32(1)
		} else {
			if l0|(v31^int64(16777216)) != int64(0) {
				v49 = v27
			} else {
				v49 = v27&int32(1) + v27
			}
		}
		v52 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v49))
		if base.Ui32(int32(8388607)) < base.Ui32(v49) {
			v53 = int32(0)
		} else {
			v53 = v49
		}
		if base.Ui32(int32(8388607)) < base.Ui32(v49) {
			v56 = int32(-16255)
		} else {
			v56 = int32(-16256)
		}
		v177 = v53
		v179 = v56 + v20
	} else {
		if l0|v15 == int64(0) {
			if base.Ui32(int32(16510)) < base.Ui32(v20) {
				v177 = int32(0)
				v179 = int32(255)
			} else {
				v75 = base.B2i32(v19 == int64(0))
				if v19 == int64(0) {
					v76 = int32(16256)
				} else {
					v76 = int32(16257)
				}
				v77 = v76 - v20
				if int32(112) < v77 {
					v80 = int32(0)
					v177 = v80
					v179 = v80
				} else {
					v83 = v12 + int32(16)
					if v19 == int64(0) {
						v86 = v15
					} else {
						v86 = v15 | int64(281474976710656)
					}
					v88 = int32(128) - v77
					if v88&int32(64) != 0 {
						v107 = int64(0)
						v108 = l0 << (uint(base.I64_extend_i32_u(v88+int32(-64))) % 64)
					} else {
						if v88 == int32(0) {
							v107 = l0
							v108 = v86
						} else {
							v99 = base.I64_extend_i32_u(v88)
							v107 = l0 << (uint(v99) % 64)
							v108 = v86<<(uint(v99)%64) | int64(base.Ui64(l0)>>(uint(base.I64_extend_i32_u(int32(64)-v88))%64))
						}
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8))) = v107
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 8))) = v108
					if v77&int32(64) != 0 {
						v130 = int64(base.Ui64(v86) >> (uint(base.I64_extend_i32_u(v77+int32(-64))) % 64))
						v131 = int64(0)
					} else {
						if v77 == int32(0) {
							v130 = l0
							v131 = v86
						} else {
							v126 = base.I64_extend_i32_u(v77)
							v130 = v86<<(uint(base.I64_extend_i32_u(int32(64)-v77))%64) | int64(base.Ui64(l0)>>(uint(v126)%64))
							v131 = int64(base.Ui64(v86) >> (uint(v126) % 64))
						}
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v130
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v131
					v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
					v138 = base.I32_wrap_i64(int64(base.Ui64(v135) >> (uint(int64(25)) % 64)))
					v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
					v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8)))
					v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
					v144 = int64(0)
					v148 = v139 | base.I64_extend_i32_u(base.B2i32(v20 != v76)&base.B2i32(v141|v142 != v144))
					v152 = v135 & int64(33554431)
					v153 = int64(16777216)
					if v152 == v153 {
						v157 = base.B2i32(v148 == v144)
					} else {
						v157 = base.B2i32(base.Ui64(v152) < base.Ui64(v153))
					}
					if v157 == int32(0) {
						v170 = v138 + int32(1)
					} else {
						if v148|(v152^int64(16777216)) != int64(0) {
							v170 = v138
						} else {
							v170 = v138&int32(1) + v138
						}
					}
					v174 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v170))
					if base.Ui32(int32(8388607)) < base.Ui32(v170) {
						v175 = v170 ^ int32(8388608)
					} else {
						v175 = v170
					}
					v177 = v175
					v179 = v174
				}
			}
		} else {
			if v19 != int64(32767) {
				if base.Ui32(int32(16510)) < base.Ui32(v20) {
					v177 = int32(0)
					v179 = int32(255)
				} else {
					v75 = base.B2i32(v19 == int64(0))
					if v19 == int64(0) {
						v76 = int32(16256)
					} else {
						v76 = int32(16257)
					}
					v77 = v76 - v20
					if int32(112) < v77 {
						v80 = int32(0)
						v177 = v80
						v179 = v80
					} else {
						v83 = v12 + int32(16)
						if v19 == int64(0) {
							v86 = v15
						} else {
							v86 = v15 | int64(281474976710656)
						}
						v88 = int32(128) - v77
						if v88&int32(64) != 0 {
							v107 = int64(0)
							v108 = l0 << (uint(base.I64_extend_i32_u(v88+int32(-64))) % 64)
						} else {
							if v88 == int32(0) {
								v107 = l0
								v108 = v86
							} else {
								v99 = base.I64_extend_i32_u(v88)
								v107 = l0 << (uint(v99) % 64)
								v108 = v86<<(uint(v99)%64) | int64(base.Ui64(l0)>>(uint(base.I64_extend_i32_u(int32(64)-v88))%64))
							}
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8))) = v107
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 8))) = v108
						if v77&int32(64) != 0 {
							v130 = int64(base.Ui64(v86) >> (uint(base.I64_extend_i32_u(v77+int32(-64))) % 64))
							v131 = int64(0)
						} else {
							if v77 == int32(0) {
								v130 = l0
								v131 = v86
							} else {
								v126 = base.I64_extend_i32_u(v77)
								v130 = v86<<(uint(base.I64_extend_i32_u(int32(64)-v77))%64) | int64(base.Ui64(l0)>>(uint(v126)%64))
								v131 = int64(base.Ui64(v86) >> (uint(v126) % 64))
							}
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v130
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v131
						v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
						v138 = base.I32_wrap_i64(int64(base.Ui64(v135) >> (uint(int64(25)) % 64)))
						v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
						v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8)))
						v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
						v144 = int64(0)
						v148 = v139 | base.I64_extend_i32_u(base.B2i32(v20 != v76)&base.B2i32(v141|v142 != v144))
						v152 = v135 & int64(33554431)
						v153 = int64(16777216)
						if v152 == v153 {
							v157 = base.B2i32(v148 == v144)
						} else {
							v157 = base.B2i32(base.Ui64(v152) < base.Ui64(v153))
						}
						if v157 == int32(0) {
							v170 = v138 + int32(1)
						} else {
							if v148|(v152^int64(16777216)) != int64(0) {
								v170 = v138
							} else {
								v170 = v138&int32(1) + v138
							}
						}
						v174 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v170))
						if base.Ui32(int32(8388607)) < base.Ui32(v170) {
							v175 = v170 ^ int32(8388608)
						} else {
							v175 = v170
						}
						v177 = v175
						v179 = v174
					}
				}
			} else {
				v177 = base.I32_wrap_i64(int64(base.Ui64(v15)>>(uint(int64(25))%64))) | int32(4194304)
				v179 = int32(255)
			}
		}
	}
	m.G0 = v12 + int32(32)
	return base.F32_reinterpret_i32(base.I32_wrap_i64(int64(base.Ui64(l1)>>(uint(int64(32))%64)))&int32(-2147483648) | v179<<(uint(int32(23))%32) | v177)
}
func F_trn_get_hash_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(8)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	return v6 + int32(56)
}
