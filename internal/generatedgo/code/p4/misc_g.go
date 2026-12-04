package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_GetASNHeader(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v193 int32
	_ = v193
	var v212 int32
	_ = v212
	v6 = int32(0)
	v15 = int32(-140)
	if l0 == v6 {
		v212 = v15
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v20 = v18 + int32(1)
		if base.Ui32(l4) < base.Ui32(v20) {
			v212 = v15
		} else {
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v18)), 0, 1))))
			if v23 != l1 {
				v212 = v15
			} else {
				v26 = v18 + int32(2)
				if base.Ui32(l4) < base.Ui32(v26) {
					v212 = v15
				} else {
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v20)), 0, 1))))
					v30 = base.I32_extend8_s(v29)
					if int32(0) <= v30 {
						v174 = v29
						v176 = v26
						if base.Ui32(l4) < base.Ui32(v174+v176) {
							v212 = v15
						} else {
							if v174 != 0 {
								if l1 != int32(6) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v174
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v176
									v212 = v174
								} else {
									if base.Ui32(v174) < base.Ui32(int32(3)) {
										v212 = v15
									} else {
										v193 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v176+v174-int32(1))), 0, 1))))
										if v193 < int32(0) {
											v212 = v15
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v174
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v176
											v212 = v174
										}
									}
								}
							} else {
								if l1 == int32(6) {
									v212 = v15
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v174
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v176
									v212 = v174
								}
							}
						}
					} else {
						v34 = v29 & int32(127)
						if v30 != int32(-128) {
							if v34 == int32(1) {
								v53 = v18 + int32(3)
								if base.Ui32(l4) < base.Ui32(v53) {
									v212 = v15
								} else {
									v55 = int32(128)
									v56 = v53
									v57 = int32(3)
									v58 = v29 & v57
									if base.Ui32(v57) <= base.Ui32(v34-int32(1)) {
										v65 = v29 & int32(124)
										v68 = v18 + v65 + int32(2)
										v74 = v65
										for {
											v84 = v74 - int32(4)
											if v84 != 0 {
												v74 = v84
												continue
											} else {
												break
											}
											break
										}
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v68-int32(4))), 0, 4)))
										v94 = int32(8)
										v98 = int32(base.Ui32((v88^base.I32_rotr(v88, int32(16)))&int32(-16711936))>>(uint(v94)%32)) ^ base.I32_rotr(v88, v94)
										if v58 == int32(0) {
											v143 = v98
										} else {
											v106 = v98
											v108 = v68
											v121 = v106
											v122 = l0 + v108
											v127 = v58
											for {
												v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
												v133 = v130 | v121<<(uint(int32(8))%32)
												v134 = int32(1)
												v137 = v127 - v134
												if v137 != 0 {
													v121 = v133
													v122 = v122 + v134
													v127 = v137
													continue
												} else {
													break
												}
												break
											}
											v143 = v133
										}
									} else {
										v106 = int32(0)
										v108 = v26
										v121 = v106
										v122 = l0 + v108
										v127 = v58
										for {
											v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
											v133 = v130 | v121<<(uint(int32(8))%32)
											v134 = int32(1)
											v137 = v127 - v134
											if v137 != 0 {
												v121 = v133
												v122 = v122 + v134
												v127 = v137
												continue
											} else {
												break
											}
											break
										}
										v143 = v133
									}
									v157 = v143
									v159 = v56
									v162 = v55
									if v157 < int32(0) {
										v212 = v15
									} else {
										if base.Ui32(v157) < base.Ui32(v162) {
											v212 = v15
										} else {
											v174 = v157
											v176 = v159
											if base.Ui32(l4) < base.Ui32(v174+v176) {
												v212 = v15
											} else {
												if v174 != 0 {
													if l1 != int32(6) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v174
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v176
														v212 = v174
													} else {
														if base.Ui32(v174) < base.Ui32(int32(3)) {
															v212 = v15
														} else {
															v193 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v176+v174-int32(1))), 0, 1))))
															if v193 < int32(0) {
																v212 = v15
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v174
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v176
																v212 = v174
															}
														}
													}
												} else {
													if l1 == int32(6) {
														v212 = v15
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v174
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v176
														v212 = v174
													}
												}
											}
										}
									}
								}
							} else {
								if base.Ui32(int32(4)) < base.Ui32(v34) {
									v212 = v15
								} else {
									v47 = int32(1) << (uint(v34<<(uint(int32(3))%32)-int32(8)) % 32)
									v48 = v26 + v34
									if base.Ui32(l4) < base.Ui32(v48) {
										v212 = v15
									} else {
										if v34 != 0 {
											v55 = v47
											v56 = v48
											v57 = int32(3)
											v58 = v29 & v57
											if base.Ui32(v57) <= base.Ui32(v34-int32(1)) {
												v65 = v29 & int32(124)
												v68 = v18 + v65 + int32(2)
												v74 = v65
												for {
													v84 = v74 - int32(4)
													if v84 != 0 {
														v74 = v84
														continue
													} else {
														break
													}
													break
												}
												v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v68-int32(4))), 0, 4)))
												v94 = int32(8)
												v98 = int32(base.Ui32((v88^base.I32_rotr(v88, int32(16)))&int32(-16711936))>>(uint(v94)%32)) ^ base.I32_rotr(v88, v94)
												if v58 == int32(0) {
													v143 = v98
												} else {
													v106 = v98
													v108 = v68
													v121 = v106
													v122 = l0 + v108
													v127 = v58
													for {
														v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
														v133 = v130 | v121<<(uint(int32(8))%32)
														v134 = int32(1)
														v137 = v127 - v134
														if v137 != 0 {
															v121 = v133
															v122 = v122 + v134
															v127 = v137
															continue
														} else {
															break
														}
														break
													}
													v143 = v133
												}
											} else {
												v106 = int32(0)
												v108 = v26
												v121 = v106
												v122 = l0 + v108
												v127 = v58
												for {
													v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
													v133 = v130 | v121<<(uint(int32(8))%32)
													v134 = int32(1)
													v137 = v127 - v134
													if v137 != 0 {
														v121 = v133
														v122 = v122 + v134
														v127 = v137
														continue
													} else {
														break
													}
													break
												}
												v143 = v133
											}
											v157 = v143
											v159 = v56
											v162 = v55
										} else {
											v157 = int32(0)
											v159 = v26
											v162 = v47
										}
										if v157 < int32(0) {
											v212 = v15
										} else {
											if base.Ui32(v157) < base.Ui32(v162) {
												v212 = v15
											} else {
												v174 = v157
												v176 = v159
												if base.Ui32(l4) < base.Ui32(v174+v176) {
													v212 = v15
												} else {
													if v174 != 0 {
														if l1 != int32(6) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v174
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v176
															v212 = v174
														} else {
															if base.Ui32(v174) < base.Ui32(int32(3)) {
																v212 = v15
															} else {
																v193 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v176+v174-int32(1))), 0, 1))))
																if v193 < int32(0) {
																	v212 = v15
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v174
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v176
																	v212 = v174
																}
															}
														}
													} else {
														if l1 == int32(6) {
															v212 = v15
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v174
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v176
															v212 = v174
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							v47 = v6
							v48 = v26 + v34
							if base.Ui32(l4) < base.Ui32(v48) {
								v212 = v15
							} else {
								if v34 != 0 {
									v55 = v47
									v56 = v48
									v57 = int32(3)
									v58 = v29 & v57
									if base.Ui32(v57) <= base.Ui32(v34-int32(1)) {
										v65 = v29 & int32(124)
										v68 = v18 + v65 + int32(2)
										v74 = v65
										for {
											v84 = v74 - int32(4)
											if v84 != 0 {
												v74 = v84
												continue
											} else {
												break
											}
											break
										}
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v68-int32(4))), 0, 4)))
										v94 = int32(8)
										v98 = int32(base.Ui32((v88^base.I32_rotr(v88, int32(16)))&int32(-16711936))>>(uint(v94)%32)) ^ base.I32_rotr(v88, v94)
										if v58 == int32(0) {
											v143 = v98
										} else {
											v106 = v98
											v108 = v68
											v121 = v106
											v122 = l0 + v108
											v127 = v58
											for {
												v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
												v133 = v130 | v121<<(uint(int32(8))%32)
												v134 = int32(1)
												v137 = v127 - v134
												if v137 != 0 {
													v121 = v133
													v122 = v122 + v134
													v127 = v137
													continue
												} else {
													break
												}
												break
											}
											v143 = v133
										}
									} else {
										v106 = int32(0)
										v108 = v26
										v121 = v106
										v122 = l0 + v108
										v127 = v58
										for {
											v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
											v133 = v130 | v121<<(uint(int32(8))%32)
											v134 = int32(1)
											v137 = v127 - v134
											if v137 != 0 {
												v121 = v133
												v122 = v122 + v134
												v127 = v137
												continue
											} else {
												break
											}
											break
										}
										v143 = v133
									}
									v157 = v143
									v159 = v56
									v162 = v55
								} else {
									v157 = int32(0)
									v159 = v26
									v162 = v47
								}
								if v157 < int32(0) {
									v212 = v15
								} else {
									if base.Ui32(v157) < base.Ui32(v162) {
										v212 = v15
									} else {
										v174 = v157
										v176 = v159
										if base.Ui32(l4) < base.Ui32(v174+v176) {
											v212 = v15
										} else {
											if v174 != 0 {
												if l1 != int32(6) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v174
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v176
													v212 = v174
												} else {
													if base.Ui32(v174) < base.Ui32(int32(3)) {
														v212 = v15
													} else {
														v193 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v176+v174-int32(1))), 0, 1))))
														if v193 < int32(0) {
															v212 = v15
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v174
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v176
															v212 = v174
														}
													}
												}
											} else {
												if l1 == int32(6) {
													v212 = v15
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v174
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v176
													v212 = v174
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
	return v212
}
func F_GetAlgoId(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v6 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(96)
	m.G0 = v9
	base.MemoryFill(m, v9, v6, int32(84))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = l3
	v18 = F_GetASN_Items(m, int32(15942384), v9, int32(3), v6, l0, l1, l4)
	mBase = m.M
	if v18 == v6 {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v21
	} else {
	}
	m.G0 = v9 + int32(96)
	return v18
}
func F_GetOutputBuffer(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	return v2 + (v3 + v4)
}
func F_ge_frombytes_negate_vartime(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v47 int64
	_ = v47
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v50 int64
	_ = v50
	var v51 int64
	_ = v51
	var v52 int64
	_ = v52
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v58 int64
	_ = v58
	var v59 int64
	_ = v59
	var v62 int64
	_ = v62
	var v66 int64
	_ = v66
	var v70 int64
	_ = v70
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v73 int64
	_ = v73
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v77 int64
	_ = v77
	var v78 int64
	_ = v78
	var v80 int64
	_ = v80
	var v82 int64
	_ = v82
	var v84 int64
	_ = v84
	var v87 int64
	_ = v87
	var v89 int64
	_ = v89
	var v90 int64
	_ = v90
	var v94 int64
	_ = v94
	var v97 int64
	_ = v97
	var v109 int64
	_ = v109
	var v111 int64
	_ = v111
	var v114 int64
	_ = v114
	var v119 int64
	_ = v119
	var v121 int64
	_ = v121
	var v124 int64
	_ = v124
	var v132 int64
	_ = v132
	var v134 int64
	_ = v134
	var v136 int64
	_ = v136
	var v139 int64
	_ = v139
	var v141 int64
	_ = v141
	var v144 int64
	_ = v144
	var v148 int64
	_ = v148
	var v165 int64
	_ = v165
	var v167 int64
	_ = v167
	var v170 int64
	_ = v170
	var v172 int64
	_ = v172
	var v175 int64
	_ = v175
	var v186 int64
	_ = v186
	var v191 int64
	_ = v191
	var v194 int64
	_ = v194
	var v201 int64
	_ = v201
	var v210 int64
	_ = v210
	var v212 int64
	_ = v212
	var v215 int64
	_ = v215
	var v219 int64
	_ = v219
	var v222 int32
	_ = v222
	var v223, v223__h uint64
	_, _ = v223, v223__h
	var v234 int32
	_ = v234
	var v250 int32
	_ = v250
	var v251, v251__h uint64
	_, _ = v251, v251__h
	var v253, v253__h uint64
	_, _ = v253, v253__h
	var v254 int32
	_ = v254
	var v255, v255__h uint64
	_, _ = v255, v255__h
	var v257, v257__h uint64
	_, _ = v257, v257__h
	var v258 int32
	_ = v258
	var v259, v259__h uint64
	_, _ = v259, v259__h
	var v261, v261__h uint64
	_, _ = v261, v261__h
	var v266, v266__h uint64
	_, _ = v266, v266__h
	var v269, v269__h uint64
	_, _ = v269, v269__h
	var v273 int32
	_ = v273
	var v280 int32
	_ = v280
	var v281, v281__h uint64
	_, _ = v281, v281__h
	var v283, v283__h uint64
	_, _ = v283, v283__h
	var v284 int32
	_ = v284
	var v285, v285__h uint64
	_, _ = v285, v285__h
	var v287, v287__h uint64
	_, _ = v287, v287__h
	var v288 int32
	_ = v288
	var v289, v289__h uint64
	_, _ = v289, v289__h
	var v291, v291__h uint64
	_, _ = v291, v291__h
	var v296, v296__h uint64
	_, _ = v296, v296__h
	var v299, v299__h uint64
	_, _ = v299, v299__h
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v321 int32
	_ = v321
	var v331 int32
	_ = v331
	var v348 int32
	_ = v348
	var v349, v349__h uint64
	_, _ = v349, v349__h
	var v351, v351__h uint64
	_, _ = v351, v351__h
	var v352 int32
	_ = v352
	var v353, v353__h uint64
	_, _ = v353, v353__h
	var v355, v355__h uint64
	_, _ = v355, v355__h
	var v356 int32
	_ = v356
	var v357, v357__h uint64
	_, _ = v357, v357__h
	var v359, v359__h uint64
	_, _ = v359, v359__h
	var v364, v364__h uint64
	_, _ = v364, v364__h
	var v367, v367__h uint64
	_, _ = v367, v367__h
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v482, v482__h uint64
	_, _ = v482, v482__h
	var v484, v484__h uint64
	_, _ = v484, v484__h
	var v485 int32
	_ = v485
	var v486, v486__h uint64
	_, _ = v486, v486__h
	var v488, v488__h uint64
	_, _ = v488, v488__h
	var v489 int32
	_ = v489
	var v490, v490__h uint64
	_, _ = v490, v490__h
	var v492, v492__h uint64
	_, _ = v492, v492__h
	var v497, v497__h uint64
	_, _ = v497, v497__h
	var v500, v500__h uint64
	_, _ = v500, v500__h
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v622 int32
	_ = v622
	var v628 int32
	_ = v628
	var v629, v629__h uint64
	_, _ = v629, v629__h
	var v630 int32
	_ = v630
	var v631, v631__h uint64
	_, _ = v631, v631__h
	var v632 int32
	_ = v632
	var v633, v633__h uint64
	_, _ = v633, v633__h
	var v638, v638__h uint64
	_, _ = v638, v638__h
	var v641, v641__h uint64
	_, _ = v641, v641__h
	var v648 int32
	_ = v648
	v6 = m.G0
	v8 = v6 - int32(240)
	m.G0 = v8
	v11 = l0 + int32(40)
	v37 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
	v38 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))))
	v39 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 30, 1))))
	v40 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 29, 1))))
	v41 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	v42 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
	v43 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	v44 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))))
	v45 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
	v46 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))))
	v47 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	v48 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	v49 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
	v50 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 15, 1))))
	v51 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 1))))
	v52 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 13, 1))))
	v53 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
	v54 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 27, 1))))
	v55 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 26, 1))))
	v56 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	v57 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	v58 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 23, 1))))
	v59 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
	v62 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
	v66 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 22, 1))))
	v70 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v71 = int64(16777216)
	v72 = v70 + v71
	v73 = int64(25)
	v75 = v59<<(uint(int64(15))%64) | v62<<(uint(int64(7))%64) | v66<<(uint(int64(23))%64) + int64(base.Ui64(v72)>>(uint(v73)%64))
	v76 = int64(33554432)
	v77 = v75 + v76
	v78 = int64(4227858432)
	v80 = v75 - v77&v78
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = uint32(v80)
	v82 = int64(13)
	v84 = int64(5)
	v87 = int64(21)
	v89 = v57<<(uint(v82)%64) | v58<<(uint(v84)%64) | v56<<(uint(v87)%64)
	v90 = int64(26)
	v94 = v89 + v71
	v97 = v89 + int64(base.Ui64(v77)>>(uint(v90)%64)) - v94&int64(1040187392)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = uint32(v97)
	v109 = v54<<(uint(int64(12))%64) | v55<<(uint(int64(4))%64) | v53<<(uint(int64(20))%64) + int64(base.Ui64(v94)>>(uint(v73)%64))
	v111 = v109 + v76
	v114 = v109 - v111&v78
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = uint32(v114)
	v119 = int64(10)
	v121 = int64(2)
	v124 = int64(18)
	v132 = int64(19)
	v134 = v48<<(uint(int64(11))%64) | v49<<(uint(int64(3))%64) | v47<<(uint(v132)%64)
	v136 = v134 + v71
	v139 = v51<<(uint(v119)%64) | v52<<(uint(v121)%64) | v50<<(uint(v124)%64) + int64(base.Ui64(v136)>>(uint(v73)%64))
	v141 = v139 + v76
	v144 = v70 - v72&int64(4261412864) + int64(base.Ui64(v141)>>(uint(v90)%64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = uint32(v144)
	v148 = v139 - v141&v78
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = uint32(v148)
	v165 = v42<<(uint(int64(14))%64) | v43<<(uint(int64(6))%64) | v41<<(uint(int64(22))%64)
	v167 = v165 + v71
	v170 = v45<<(uint(v82)%64) | v46<<(uint(v84)%64) | v44<<(uint(v87)%64) + int64(base.Ui64(v167)>>(uint(v73)%64))
	v172 = v170 + v76
	v175 = v170 - v172&v78
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = uint32(v175)
	v186 = v38<<(uint(v124)%64)&int64(33292288) | (v39<<(uint(v119)%64) | v40<<(uint(v121)%64))
	v191 = v186 + v71
	v194 = v186 + int64(base.Ui64(v111)>>(uint(v90)%64)) - v191&v76
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = uint32(v194)
	v201 = int64(base.Ui64(v172)>>(uint(v90)%64)) + v134 - v136&int64(234881024)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = uint32(v201)
	v210 = v37 + int64(base.Ui64(v191)>>(uint(v73)%64))*v132
	v212 = v210 + v76
	v215 = v165 - v167&int64(2113929216) + int64(base.Ui64(v212)>>(uint(v90)%64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = uint32(v215)
	v219 = v210 - v212&v78
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = uint32(v219)
	v222 = l0 + int32(80)
	v223, v223__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = int32(1)
	base.Simd_p_v128_store(m, v222, int32(4), v223, v223__h)
	base.Simd_p_v128_store(m, v222, int32(20), v223, v223__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 36, 4))) = int32(0)
	v234 = v8 + int32(192)
	F_fe_sq(m, v234, v11)
	mBase = m.M
	F_fe_mul(m, v8+int32(144), v234, int32(15957616))
	mBase = m.M
	v250 = int32(0)
	v251, v251__h = base.Simd_p_v128_load_rng(m, v222, v250, int32(0), int32(32))
	v253, v253__h = base.Simd_p_v128_load_rng(m, v234, v250, int32(0), int32(32))
	v254 = int32(16)
	v255, v255__h = base.Simd_p_v128_load_nc(m, v222, v254)
	v257, v257__h = base.Simd_p_v128_load_nc(m, v234, v254)
	v258 = int32(32)
	v259, v259__h = base.Simd_p_v128_load64_zero(m, v234, v258)
	v261, v261__h = base.Simd_p_v128_load64_zero(m, v222, v258)
	__sv1, __sv1__h = base.Simd_p_i32x4_sub(v259, v259__h, v261, v261__h)
	base.Simd_p_v128_store64_lane(m, v234, v258, v250, __sv1, __sv1__h)
	v273 = v8 + int32(144)
	v280 = int32(0)
	v284 = int32(16)
	v281, v281__h, v283, v283__h, v285, v285__h, v287, v287__h = base.Simd_p_fx635(m, v234, v222, v8, v257, v257__h, v255, v255__h, v253, v253__h, v251, v251__h)
	v288 = int32(32)
	v289, v289__h = base.Simd_p_v128_load64_zero(m, v222, v288)
	v291, v291__h = base.Simd_p_v128_load64_zero(m, v273, v288)
	__sv2, __sv2__h = base.Simd_p_i32x4_add(v289, v289__h, v291, v291__h)
	base.Simd_p_v128_store64_lane(m, v273, v288, v280, __sv2, __sv2__h)
	base.Simd_p_fx241(m, v273, v285, v285__h, v287, v287__h, v281, v281__h, v283, v283__h)
	v303 = v8 + int32(96)
	v305 = v8 + int32(144)
	F_fe_sq(m, v303, v305)
	mBase = m.M
	F_fe_mul(m, v303, v303, v305)
	mBase = m.M
	F_fe_sq(m, l0, v303)
	mBase = m.M
	F_fe_mul(m, l0, l0, v305)
	mBase = m.M
	v321 = v8 + int32(192)
	F_fe_mul(m, l0, l0, v321)
	mBase = m.M
	F_fe_pow22523(m, l0, l0)
	mBase = m.M
	F_fe_mul(m, l0, l0, v303)
	mBase = m.M
	F_fe_mul(m, l0, l0, v321)
	mBase = m.M
	v331 = v8 + int32(48)
	F_fe_sq(m, v331, l0)
	mBase = m.M
	F_fe_mul(m, v331, v331, v305)
	mBase = m.M
	v348 = int32(0)
	v349, v349__h = base.Simd_p_v128_load_rng(m, v321, v348, int32(-144), int32(176))
	v351, v351__h = base.Simd_p_v128_load_nc(m, v331, v348)
	v352 = int32(16)
	v353, v353__h = base.Simd_p_v128_load_nc(m, v321, v352)
	v355, v355__h = base.Simd_p_v128_load_nc(m, v331, v352)
	v356 = int32(32)
	v357, v357__h = base.Simd_p_v128_load64_zero(m, v331, v356)
	v359, v359__h = base.Simd_p_v128_load64_zero(m, v321, v356)
	__sv3, __sv3__h = base.Simd_p_i32x4_sub(v357, v357__h, v359, v359__h)
	base.Simd_p_v128_store64_lane(m, v8, v356, v348, __sv3, __sv3__h)
	base.Simd_p_fx517(m, v8, v355, v355__h, v353, v353__h, v351, v351__h, v349, v349__h)
	v402 = m.G0
	v403 = int32(32)
	v404 = v402 - v403
	m.G0 = v404
	F_fe_tobytes(m, v404, v8)
	mBase = m.M
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 1))))
	v408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 1, 1))))
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 2, 1))))
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 3, 1))))
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 4, 1))))
	v412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 5, 1))))
	v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 6, 1))))
	v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 7, 1))))
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 8, 1))))
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 9, 1))))
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 10, 1))))
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 11, 1))))
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 12, 1))))
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 13, 1))))
	v421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 14, 1))))
	v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 15, 1))))
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 16, 1))))
	v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 17, 1))))
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 18, 1))))
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 19, 1))))
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 20, 1))))
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 21, 1))))
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 22, 1))))
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 23, 1))))
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 24, 1))))
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 25, 1))))
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 26, 1))))
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 27, 1))))
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 28, 1))))
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 29, 1))))
	v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 30, 1))))
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 31, 1))))
	m.G0 = v404 + v403
	if v438|(v437|(v436|(v435|(v434|(v433|(v432|(v431|(v430|(v429|(v428|(v427|(v426|(v425|(v424|(v423|(v422|(v421|(v420|(v419|(v418|(v417|(v416|(v415|(v414|(v413|(v412|(v411|(v410|(v409|(v407|v408)))))))))))))))))))))))))))))) != 0 {
		v474 = v8 + int32(48)
		v476 = v8 + int32(192)
		v481 = int32(0)
		v482, v482__h = base.Simd_p_v128_load_rng(m, v476, v481, int32(-144), int32(176))
		v484, v484__h = base.Simd_p_v128_load_nc(m, v474, v481)
		v485 = int32(16)
		v486, v486__h = base.Simd_p_v128_load_nc(m, v476, v485)
		v488, v488__h = base.Simd_p_v128_load_nc(m, v474, v485)
		v489 = int32(32)
		v490, v490__h = base.Simd_p_v128_load64_zero(m, v476, v489)
		v492, v492__h = base.Simd_p_v128_load64_zero(m, v474, v489)
		__sv4, __sv4__h = base.Simd_p_i32x4_add(v490, v490__h, v492, v492__h)
		base.Simd_p_v128_store64_lane(m, v8, v489, v481, __sv4, __sv4__h)
		base.Simd_p_fx241(m, v8, v486, v486__h, v488, v488__h, v482, v482__h, v484, v484__h)
		v536 = m.G0
		v537 = int32(32)
		v538 = v536 - v537
		m.G0 = v538
		F_fe_tobytes(m, v538, v8)
		mBase = m.M
		v541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 0, 1))))
		v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 1, 1))))
		v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 2, 1))))
		v544 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 3, 1))))
		v545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 4, 1))))
		v546 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 5, 1))))
		v547 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 6, 1))))
		v548 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 7, 1))))
		v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 8, 1))))
		v550 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 9, 1))))
		v551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 10, 1))))
		v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 11, 1))))
		v553 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 12, 1))))
		v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 13, 1))))
		v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 14, 1))))
		v556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 15, 1))))
		v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 16, 1))))
		v558 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 17, 1))))
		v559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 18, 1))))
		v560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 19, 1))))
		v561 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 20, 1))))
		v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 21, 1))))
		v563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 22, 1))))
		v564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 23, 1))))
		v565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 24, 1))))
		v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 25, 1))))
		v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 26, 1))))
		v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 27, 1))))
		v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 28, 1))))
		v570 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 29, 1))))
		v571 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 30, 1))))
		v572 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 31, 1))))
		m.G0 = v538 + v537
		if v572|(v571|(v570|(v569|(v568|(v567|(v566|(v565|(v564|(v563|(v562|(v561|(v560|(v559|(v558|(v557|(v556|(v555|(v554|(v553|(v552|(v551|(v550|(v549|(v548|(v547|(v546|(v545|(v544|(v543|(v541|v542)))))))))))))))))))))))))))))) != 0 {
			v648 = int32(-1)
		} else {
			F_fe_mul(m, l0, l0, int32(15957664))
			mBase = m.M
			v611 = m.G0
			v612 = int32(32)
			v613 = v611 - v612
			m.G0 = v613
			F_fe_tobytes(m, v613, l0)
			mBase = m.M
			v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
			m.G0 = v613 + v612
			v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))))
			if v616&int32(1) == int32(base.Ui32(v622)>>(uint(int32(7))%32)) {
				v628 = int32(0)
				v629, v629__h = base.Simd_p_v128_load_rng(m, l0, v628, int32(0), int32(32))
				v630 = int32(16)
				v631, v631__h = base.Simd_p_v128_load_nc(m, l0, v630)
				v632 = int32(32)
				v633, v633__h = base.Simd_p_v128_load64_zero(m, l0, v632)
				__sv5, __sv5__h = base.Simd_p_i32x4_neg(v633, v633__h)
				base.Simd_p_v128_store64_lane(m, l0, v632, v628, __sv5, __sv5__h)
				v638, v638__h, v641, v641__h = base.Simd_p_fx636(m, l0, v630, v628, v631, v631__h, v629, v629__h)
			} else {
			}
			F_fe_mul(m, l0+int32(120), l0, v11)
			mBase = m.M
			v648 = int32(0)
		}
	} else {
		v611 = m.G0
		v612 = int32(32)
		v613 = v611 - v612
		m.G0 = v613
		F_fe_tobytes(m, v613, l0)
		mBase = m.M
		v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
		m.G0 = v613 + v612
		v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))))
		if v616&int32(1) == int32(base.Ui32(v622)>>(uint(int32(7))%32)) {
			v628 = int32(0)
			v629, v629__h = base.Simd_p_v128_load_rng(m, l0, v628, int32(0), int32(32))
			v630 = int32(16)
			v631, v631__h = base.Simd_p_v128_load_nc(m, l0, v630)
			v632 = int32(32)
			v633, v633__h = base.Simd_p_v128_load64_zero(m, l0, v632)
			__sv6, __sv6__h = base.Simd_p_i32x4_neg(v633, v633__h)
			base.Simd_p_v128_store64_lane(m, l0, v632, v628, __sv6, __sv6__h)
			v638, v638__h, v641, v641__h = base.Simd_p_fx636(m, l0, v630, v628, v631, v631__h, v629, v629__h)
		} else {
		}
		F_fe_mul(m, l0+int32(120), l0, v11)
		mBase = m.M
		v648 = int32(0)
	}
	m.G0 = v8 + int32(240)
	return v648
}
func F_get_charset(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v17 int32
	_ = v17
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
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	v6 = m.G0
	v8 = v6 - int32(576)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521860, 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if l0 == v12 {
		v183 = v11
		m.G0 = v8 + int32(576)
		return v183
	} else {
		F___pthread_once(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if base.Ui32(l0) <= base.Ui32(int32(4095)) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 188, 4))) = int32(663)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 184, 4))) = int32(664)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 180, 4))) = int32(665)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 176, 4))) = int32(666)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 196, 4))) = int32(667)
				v30 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 1))) = uint8(v30)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521856, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = v33
				v37 = F_get_internal_charset(m, v8+int32(48), l0, l1)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					v39 = v37
					if l1&int32(16) == int32(0) {
						v183 = v39
						m.G0 = v8 + int32(576)
						return v183
					} else {
						if v39 != 0 {
							v183 = v39
							m.G0 = v8 + int32(576)
							return v183
						} else {
							v45 = int32(48)
							v46 = v8 + v45
							v49 = m.G0
							v51 = v49 - v45
							m.G0 = v51
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919280, 0, 4)))
							if v54 != 0 {
								v56 = F_strmake(m, v46, v54, int32(511))
								mBase = m.M
							} else {
								v58 = F_test_if_hard_path(m, int32(8630498))
								mBase = m.M
								if v58 == int32(0) {
									v63 = F_is_prefix(m, int32(8630498), int32(8573876))
									mBase = m.M
									if v63 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(16))), 0, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))) = int32(8826264)
										v82 = int32(8827215)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4))) = v82
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = int32(8630498)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v82
										v89 = F_strxmov(m, v46, int32(8573876), v51)
										mBase = m.M
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 40, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 36, 4))) = int32(8826264)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 32, 4))) = int32(8827215)
										v75 = F_strxmov(m, v46, int32(8630498), v51+int32(32))
										mBase = m.M
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 40, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 36, 4))) = int32(8826264)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 32, 4))) = int32(8827215)
									v75 = F_strxmov(m, v46, int32(8630498), v51+int32(32))
									mBase = m.M
								}
							}
							v90 = F_convert_dirname(m, v46, v46)
							mBase = m.M
							m.G0 = v51 + int32(48)
							v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8574979, 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 2))) = uint16(v95)
							v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8574971, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v98
							v100 = int32(35)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v100)
							v105 = v8 + int32(16) | int32(1)
							v109 = m.G0
							v111 = v109 - int32(80)
							if l0&int32(10) < int32(0) {
								v115 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v115)
								v121 = int32(0) - l0
								v122 = v105 + int32(1)
							} else {
								v121 = l0
								v122 = v105
							}
							v123 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 64, 1))) = uint8(v123)
							v125 = int32(10)
							v126 = base.I32_div_u_s(v121, v125)
							v131 = v126*int32(246) + v121 + int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 63, 1))) = uint8(v131)
							v134 = v111 + int32(63)
							if base.Ui32(v125) <= base.Ui32(v121) {
								v139 = v126
								v140 = v134
								for {
									v143 = v140 - int32(1)
									v145 = base.I32_div_u_s(v139, int32(10))
									v150 = v145*int32(246) + v139 + int32(48)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))) = uint8(v150)
									if base.Ui32(int32(9)) < base.Ui32(v139) {
										v139 = v145
										v140 = v143
										continue
									} else {
										break
									}
									break
								}
								v157 = v143
							} else {
								v157 = v134
							}
							v163 = v122 - int32(1)
							v164 = v157
							for {
								v166 = int32(1)
								v167 = v163 + v166
								v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))) = uint8(v168)
								if v168 != 0 {
									v163 = v167
									v164 = v164 + v166
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v8 + int32(48)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v8 + int32(16)
							F_my_error(m, int32(22), int32(4), v8)
							mBase = m.M
							v181 = m.ExcPending
							if v181 != 0 {
								return int32(0)
							} else {
								v183 = int32(0)
								m.G0 = v8 + int32(576)
								return v183
							}
						}
					}
				}
			} else {
				v39 = int32(0)
				if l1&int32(16) == int32(0) {
					v183 = v39
					m.G0 = v8 + int32(576)
					return v183
				} else {
					if v39 != 0 {
						v183 = v39
						m.G0 = v8 + int32(576)
						return v183
					} else {
						v45 = int32(48)
						v46 = v8 + v45
						v49 = m.G0
						v51 = v49 - v45
						m.G0 = v51
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919280, 0, 4)))
						if v54 != 0 {
							v56 = F_strmake(m, v46, v54, int32(511))
							mBase = m.M
						} else {
							v58 = F_test_if_hard_path(m, int32(8630498))
							mBase = m.M
							if v58 == int32(0) {
								v63 = F_is_prefix(m, int32(8630498), int32(8573876))
								mBase = m.M
								if v63 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(16))), 0, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))) = int32(8826264)
									v82 = int32(8827215)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4))) = v82
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = int32(8630498)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v82
									v89 = F_strxmov(m, v46, int32(8573876), v51)
									mBase = m.M
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 40, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 36, 4))) = int32(8826264)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 32, 4))) = int32(8827215)
									v75 = F_strxmov(m, v46, int32(8630498), v51+int32(32))
									mBase = m.M
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 40, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 36, 4))) = int32(8826264)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 32, 4))) = int32(8827215)
								v75 = F_strxmov(m, v46, int32(8630498), v51+int32(32))
								mBase = m.M
							}
						}
						v90 = F_convert_dirname(m, v46, v46)
						mBase = m.M
						m.G0 = v51 + int32(48)
						v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8574979, 0, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 2))) = uint16(v95)
						v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8574971, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v98
						v100 = int32(35)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v100)
						v105 = v8 + int32(16) | int32(1)
						v109 = m.G0
						v111 = v109 - int32(80)
						if l0&int32(10) < int32(0) {
							v115 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v115)
							v121 = int32(0) - l0
							v122 = v105 + int32(1)
						} else {
							v121 = l0
							v122 = v105
						}
						v123 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 64, 1))) = uint8(v123)
						v125 = int32(10)
						v126 = base.I32_div_u_s(v121, v125)
						v131 = v126*int32(246) + v121 + int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 63, 1))) = uint8(v131)
						v134 = v111 + int32(63)
						if base.Ui32(v125) <= base.Ui32(v121) {
							v139 = v126
							v140 = v134
							for {
								v143 = v140 - int32(1)
								v145 = base.I32_div_u_s(v139, int32(10))
								v150 = v145*int32(246) + v139 + int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))) = uint8(v150)
								if base.Ui32(int32(9)) < base.Ui32(v139) {
									v139 = v145
									v140 = v143
									continue
								} else {
									break
								}
								break
							}
							v157 = v143
						} else {
							v157 = v134
						}
						v163 = v122 - int32(1)
						v164 = v157
						for {
							v166 = int32(1)
							v167 = v163 + v166
							v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))) = uint8(v168)
							if v168 != 0 {
								v163 = v167
								v164 = v164 + v166
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v8 + int32(48)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v8 + int32(16)
						F_my_error(m, int32(22), int32(4), v8)
						mBase = m.M
						v181 = m.ExcPending
						if v181 != 0 {
							return int32(0)
						} else {
							v183 = int32(0)
							m.G0 = v8 + int32(576)
							return v183
						}
					}
				}
			}
		}
	}
}
func F_get_chr_property_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v195 int32
	_ = v195
	var v211 int32
	_ = v211
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v291 int32
	_ = v291
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v329 int32
	_ = v329
	var v345 int32
	_ = v345
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v441 int32
	_ = v441
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v12
	v17 = l0 + int32(1)
	if base.Ui32(int32(64)) < base.Ui32((v12-int32(33))&int32(255)) {
		v83 = v12
		v84 = v17
		switch v83 - int32(6) {
		case 0, 1, 2, 3, 4, 5, 6, 7, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
			v481 = v84
			return v481
		default:
			v481 = int32(0)
			return v481
		case 9, 10:
			v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
			if v395 != int32(9) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v395
				v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 1, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v399
				return v84 + int32(2)
			} else {
				v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 1, 1))))
				v405 = int32(2)
				v406 = v404 << (uint(v405) % 32)
				v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 16082896, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v407
				v410 = v84 + v405
				if v407 == int32(-1) {
					if v83 == int32(16) {
						v441 = int32(29)
					} else {
						v441 = int32(31)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
					return v410
				} else {
					v414 = v406 + int32(16082896)
					v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v415
					if v415 == int32(-1) {
						if v83 == int32(16) {
							v441 = int32(29)
						} else {
							v441 = int32(31)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
						return v410
					} else {
						v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v419
						if v419 == int32(-1) {
							if v83 == int32(16) {
								v441 = int32(29)
							} else {
								v441 = int32(31)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
							return v410
						} else {
							v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4))) = v423
							if v423 == int32(-1) {
								if v83 == int32(16) {
									v441 = int32(29)
								} else {
									v441 = int32(31)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
								return v410
							} else {
								v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4))) = v427
								if v427 == int32(-1) {
									if v83 == int32(16) {
										v441 = int32(29)
									} else {
										v441 = int32(31)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
									return v410
								} else {
									v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4))) = v431
									if v431 != int32(-1) {
										v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 2, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v493
										v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 3, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v495
										return v410
									} else {
										if v83 == int32(16) {
											v441 = int32(29)
										} else {
											v441 = int32(31)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
										return v410
									}
								}
							}
						}
					}
				}
			}
		case 23, 25:
			v97 = v84
			v103 = v97 + int32(1)
			v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
			if l1 == int32(0) {
				v220 = v104
				v222 = v103
			} else {
				if base.Ui32(v104) < base.Ui32(int32(192)) {
					v220 = v104
					v222 = v103
				} else {
					if v104&int32(32) == int32(0) {
						v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 1, 1))))
						v220 = v104<<(uint(int32(6))%32)&int32(1984) | v117&int32(63)
						v222 = v97 + int32(2)
					} else {
						v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
						v125 = v123 & int32(63)
						if v104&int32(16) == int32(0) {
							v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
							v220 = v130&int32(63) | (v104<<(uint(int32(12))%32)&int32(61440) | v125<<(uint(int32(6))%32))
							v222 = v97 + int32(3)
						} else {
							if v104&int32(8) == int32(0) {
								v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 3, 1))))
								v148 = int32(63)
								v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
								v220 = v147&v148 | (v104<<(uint(int32(18))%32)&int32(1835008) | v125<<(uint(int32(12))%32) | v157&v148<<(uint(int32(6))%32))
								v222 = v97 + int32(4)
							} else {
								v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 1))))
								v167 = int32(63)
								v168 = v166 & v167
								v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 3, 1))))
								v171 = v169 & v167
								v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
								v174 = v172 & v167
								if v104&int32(4) == int32(0) {
									v220 = v104<<(uint(int32(24))%32)&int32(50331648) | v125<<(uint(int32(18))%32) | v174<<(uint(int32(12))%32) | v171<<(uint(int32(6))%32) | v168
									v222 = v97 + int32(5)
								} else {
									v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 5, 1))))
									v211 = int32(6)
									v220 = v195&int32(63) | (v104<<(uint(int32(30))%32)&int32(1073741824) | v125<<(uint(int32(24))%32) | v174<<(uint(int32(18))%32) | v171<<(uint(int32(12))%32) | v168<<(uint(v211)%32))
									v222 = v97 + v211
								}
							}
						}
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v220
			return v222
		case 24:
			v228 = int32(29)
			v230 = v84
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v228
			v237 = v230 + int32(1)
			v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
			if l1 == int32(0) {
				v352 = v238
				v356 = v237
			} else {
				if base.Ui32(v238) < base.Ui32(int32(192)) {
					v352 = v238
					v356 = v237
				} else {
					if v238&int32(32) == int32(0) {
						v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 1, 1))))
						v352 = v238<<(uint(int32(6))%32)&int32(1984) | v251&int32(63)
						v356 = v230 + int32(2)
					} else {
						v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
						v259 = v257 & int32(63)
						if v238&int32(16) == int32(0) {
							v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
							v352 = v264&int32(63) | (v238<<(uint(int32(12))%32)&int32(61440) | v259<<(uint(int32(6))%32))
							v356 = v230 + int32(3)
						} else {
							if v238&int32(8) == int32(0) {
								v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
								v282 = int32(63)
								v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
								v352 = v281&v282 | (v238<<(uint(int32(18))%32)&int32(1835008) | v259<<(uint(int32(12))%32) | v291&v282<<(uint(int32(6))%32))
								v356 = v230 + int32(4)
							} else {
								v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 1))))
								v301 = int32(63)
								v302 = v300 & v301
								v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
								v305 = v303 & v301
								v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
								v308 = v306 & v301
								if v238&int32(4) == int32(0) {
									v352 = v238<<(uint(int32(24))%32)&int32(50331648) | v259<<(uint(int32(18))%32) | v308<<(uint(int32(12))%32) | v305<<(uint(int32(6))%32) | v302
									v356 = v230 + int32(5)
								} else {
									v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 5, 1))))
									v345 = int32(6)
									v352 = v329&int32(63) | (v238<<(uint(int32(30))%32)&int32(1073741824) | v259<<(uint(int32(24))%32) | v308<<(uint(int32(18))%32) | v305<<(uint(int32(12))%32) | v302<<(uint(v345)%32))
									v356 = v230 + v345
								}
							}
						}
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v352
			if base.Ui32(int32(128)) <= base.Ui32(v352) {
				if l1|l2 != 0 {
					v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
					v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
					v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
					v386 = v384 + v352
				} else {
					if base.Ui32(int32(255)) < base.Ui32(v352) {
						v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
						v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
						v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
						v386 = v384 + v352
					} else {
						v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
						v386 = v364
					}
				}
			} else {
				v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
				v386 = v364
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v386
			if v386 == v352 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
				return v356
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = int32(-1)
				return v356
			}
		case 26:
			v228 = int32(31)
			v230 = v84
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v228
			v237 = v230 + int32(1)
			v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
			if l1 == int32(0) {
				v352 = v238
				v356 = v237
			} else {
				if base.Ui32(v238) < base.Ui32(int32(192)) {
					v352 = v238
					v356 = v237
				} else {
					if v238&int32(32) == int32(0) {
						v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 1, 1))))
						v352 = v238<<(uint(int32(6))%32)&int32(1984) | v251&int32(63)
						v356 = v230 + int32(2)
					} else {
						v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
						v259 = v257 & int32(63)
						if v238&int32(16) == int32(0) {
							v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
							v352 = v264&int32(63) | (v238<<(uint(int32(12))%32)&int32(61440) | v259<<(uint(int32(6))%32))
							v356 = v230 + int32(3)
						} else {
							if v238&int32(8) == int32(0) {
								v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
								v282 = int32(63)
								v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
								v352 = v281&v282 | (v238<<(uint(int32(18))%32)&int32(1835008) | v259<<(uint(int32(12))%32) | v291&v282<<(uint(int32(6))%32))
								v356 = v230 + int32(4)
							} else {
								v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 1))))
								v301 = int32(63)
								v302 = v300 & v301
								v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
								v305 = v303 & v301
								v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
								v308 = v306 & v301
								if v238&int32(4) == int32(0) {
									v352 = v238<<(uint(int32(24))%32)&int32(50331648) | v259<<(uint(int32(18))%32) | v308<<(uint(int32(12))%32) | v305<<(uint(int32(6))%32) | v302
									v356 = v230 + int32(5)
								} else {
									v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 5, 1))))
									v345 = int32(6)
									v352 = v329&int32(63) | (v238<<(uint(int32(30))%32)&int32(1073741824) | v259<<(uint(int32(24))%32) | v308<<(uint(int32(18))%32) | v305<<(uint(int32(12))%32) | v302<<(uint(v345)%32))
									v356 = v230 + v345
								}
							}
						}
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v352
			if base.Ui32(int32(128)) <= base.Ui32(v352) {
				if l1|l2 != 0 {
					v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
					v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
					v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
					v386 = v384 + v352
				} else {
					if base.Ui32(int32(255)) < base.Ui32(v352) {
						v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
						v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
						v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
						v386 = v384 + v352
					} else {
						v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
						v386 = v364
					}
				}
			} else {
				v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
				v386 = v364
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v386
			if v386 == v352 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
				return v356
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = int32(-1)
				return v356
			}
		case 104, 105, 106, 107:
			if v83&int32(254) == int32(112) {
				v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 1, 1))))
				v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
				v458 = v448 + (v84 + v449<<(uint(int32(8))%32)) - int32(1)
			} else {
				v458 = v84 + int32(32)
			}
			v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 1))))
			v461 = v459 - int32(98)
			if base.Ui32(int32(11)) < base.Ui32(v461) {
				v487 = v458
			} else {
				v465 = int32(1) << (uint(v461) % 32)
				if v465&int32(1331) != 0 {
					v483 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v483
					v487 = v458 + v483
				} else {
					if v465&int32(524) != 0 {
						v487 = v458 + int32(1)
					} else {
						v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 2, 1))))
						v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 1, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = base.B2i32(v472|v473 == int32(0))
						v487 = v458 + int32(5)
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v487 - v458
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v487 - v84
			return v487
		}
	} else {
		if base.Ui32(int32(84)) < base.Ui32(v12) {
			v38 = int32(85)
		} else {
			if base.Ui32(int32(71)) < base.Ui32(v12) {
				v38 = int32(72)
			} else {
				if base.Ui32(int32(58)) < base.Ui32(v12) {
					v38 = int32(59)
				} else {
					v34 = int32(46)
					if base.Ui32(v12) < base.Ui32(v34) {
						v37 = int32(33)
					} else {
						v37 = v34
					}
					v38 = v37
				}
			}
		}
		v41 = v12 - v38 + int32(33)
		v43 = v41 & int32(255)
		v45 = v43 - int32(39)
		if base.Ui32(int32(6)) < base.Ui32(v45) {
			v56 = v17
		} else {
			if int32(1)<<(uint(v45)%32)&int32(71) == int32(0) {
				v56 = v17
			} else {
				v56 = l0 + int32(3)
			}
		}
		v58 = v43 - int32(35)
		if base.Ui32(v58) <= base.Ui32(int32(6)) {
			if int32(1)<<(uint(v58)%32)&int32(67) != 0 {
				v70 = int32(0)
			} else {
				v70 = base.B2i32(v41&int32(255) != int32(43))
			}
		} else {
			v70 = base.B2i32(v41&int32(255) != int32(43))
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v70
		v72 = int32(29)
		switch v38 - int32(46) {
		case 0:
			v228 = v72
			v230 = v56
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v228
			v237 = v230 + int32(1)
			v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
			if l1 == int32(0) {
				v352 = v238
				v356 = v237
			} else {
				if base.Ui32(v238) < base.Ui32(int32(192)) {
					v352 = v238
					v356 = v237
				} else {
					if v238&int32(32) == int32(0) {
						v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 1, 1))))
						v352 = v238<<(uint(int32(6))%32)&int32(1984) | v251&int32(63)
						v356 = v230 + int32(2)
					} else {
						v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
						v259 = v257 & int32(63)
						if v238&int32(16) == int32(0) {
							v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
							v352 = v264&int32(63) | (v238<<(uint(int32(12))%32)&int32(61440) | v259<<(uint(int32(6))%32))
							v356 = v230 + int32(3)
						} else {
							if v238&int32(8) == int32(0) {
								v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
								v282 = int32(63)
								v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
								v352 = v281&v282 | (v238<<(uint(int32(18))%32)&int32(1835008) | v259<<(uint(int32(12))%32) | v291&v282<<(uint(int32(6))%32))
								v356 = v230 + int32(4)
							} else {
								v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 1))))
								v301 = int32(63)
								v302 = v300 & v301
								v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
								v305 = v303 & v301
								v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
								v308 = v306 & v301
								if v238&int32(4) == int32(0) {
									v352 = v238<<(uint(int32(24))%32)&int32(50331648) | v259<<(uint(int32(18))%32) | v308<<(uint(int32(12))%32) | v305<<(uint(int32(6))%32) | v302
									v356 = v230 + int32(5)
								} else {
									v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 5, 1))))
									v345 = int32(6)
									v352 = v329&int32(63) | (v238<<(uint(int32(30))%32)&int32(1073741824) | v259<<(uint(int32(24))%32) | v308<<(uint(int32(18))%32) | v305<<(uint(int32(12))%32) | v302<<(uint(v345)%32))
									v356 = v230 + v345
								}
							}
						}
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v352
			if base.Ui32(int32(128)) <= base.Ui32(v352) {
				if l1|l2 != 0 {
					v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
					v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
					v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
					v386 = v384 + v352
				} else {
					if base.Ui32(int32(255)) < base.Ui32(v352) {
						v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
						v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
						v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
						v386 = v384 + v352
					} else {
						v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
						v386 = v364
					}
				}
			} else {
				v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
				v386 = v364
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v386
			if v386 == v352 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
				return v356
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = int32(-1)
				return v356
			}
		case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
			v83 = v12
			v84 = v56
			switch v83 - int32(6) {
			case 0, 1, 2, 3, 4, 5, 6, 7, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
				v481 = v84
				return v481
			default:
				v481 = int32(0)
				return v481
			case 9, 10:
				v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
				if v395 != int32(9) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v395
					v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 1, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v399
					return v84 + int32(2)
				} else {
					v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 1, 1))))
					v405 = int32(2)
					v406 = v404 << (uint(v405) % 32)
					v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 16082896, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v407
					v410 = v84 + v405
					if v407 == int32(-1) {
						if v83 == int32(16) {
							v441 = int32(29)
						} else {
							v441 = int32(31)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
						return v410
					} else {
						v414 = v406 + int32(16082896)
						v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v415
						if v415 == int32(-1) {
							if v83 == int32(16) {
								v441 = int32(29)
							} else {
								v441 = int32(31)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
							return v410
						} else {
							v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v419
							if v419 == int32(-1) {
								if v83 == int32(16) {
									v441 = int32(29)
								} else {
									v441 = int32(31)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
								return v410
							} else {
								v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4))) = v423
								if v423 == int32(-1) {
									if v83 == int32(16) {
										v441 = int32(29)
									} else {
										v441 = int32(31)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
									return v410
								} else {
									v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4))) = v427
									if v427 == int32(-1) {
										if v83 == int32(16) {
											v441 = int32(29)
										} else {
											v441 = int32(31)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
										return v410
									} else {
										v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 20, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4))) = v431
										if v431 != int32(-1) {
											v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 2, 1))))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v493
											v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 3, 1))))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v495
											return v410
										} else {
											if v83 == int32(16) {
												v441 = int32(29)
											} else {
												v441 = int32(31)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
											return v410
										}
									}
								}
							}
						}
					}
				}
			case 23, 25:
				v97 = v84
				v103 = v97 + int32(1)
				v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
				if l1 == int32(0) {
					v220 = v104
					v222 = v103
				} else {
					if base.Ui32(v104) < base.Ui32(int32(192)) {
						v220 = v104
						v222 = v103
					} else {
						if v104&int32(32) == int32(0) {
							v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 1, 1))))
							v220 = v104<<(uint(int32(6))%32)&int32(1984) | v117&int32(63)
							v222 = v97 + int32(2)
						} else {
							v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
							v125 = v123 & int32(63)
							if v104&int32(16) == int32(0) {
								v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
								v220 = v130&int32(63) | (v104<<(uint(int32(12))%32)&int32(61440) | v125<<(uint(int32(6))%32))
								v222 = v97 + int32(3)
							} else {
								if v104&int32(8) == int32(0) {
									v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 3, 1))))
									v148 = int32(63)
									v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
									v220 = v147&v148 | (v104<<(uint(int32(18))%32)&int32(1835008) | v125<<(uint(int32(12))%32) | v157&v148<<(uint(int32(6))%32))
									v222 = v97 + int32(4)
								} else {
									v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 1))))
									v167 = int32(63)
									v168 = v166 & v167
									v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 3, 1))))
									v171 = v169 & v167
									v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
									v174 = v172 & v167
									if v104&int32(4) == int32(0) {
										v220 = v104<<(uint(int32(24))%32)&int32(50331648) | v125<<(uint(int32(18))%32) | v174<<(uint(int32(12))%32) | v171<<(uint(int32(6))%32) | v168
										v222 = v97 + int32(5)
									} else {
										v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 5, 1))))
										v211 = int32(6)
										v220 = v195&int32(63) | (v104<<(uint(int32(30))%32)&int32(1073741824) | v125<<(uint(int32(24))%32) | v174<<(uint(int32(18))%32) | v171<<(uint(int32(12))%32) | v168<<(uint(v211)%32))
										v222 = v97 + v211
									}
								}
							}
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v220
				return v222
			case 24:
				v228 = int32(29)
				v230 = v84
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v228
				v237 = v230 + int32(1)
				v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
				if l1 == int32(0) {
					v352 = v238
					v356 = v237
				} else {
					if base.Ui32(v238) < base.Ui32(int32(192)) {
						v352 = v238
						v356 = v237
					} else {
						if v238&int32(32) == int32(0) {
							v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 1, 1))))
							v352 = v238<<(uint(int32(6))%32)&int32(1984) | v251&int32(63)
							v356 = v230 + int32(2)
						} else {
							v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
							v259 = v257 & int32(63)
							if v238&int32(16) == int32(0) {
								v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
								v352 = v264&int32(63) | (v238<<(uint(int32(12))%32)&int32(61440) | v259<<(uint(int32(6))%32))
								v356 = v230 + int32(3)
							} else {
								if v238&int32(8) == int32(0) {
									v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
									v282 = int32(63)
									v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
									v352 = v281&v282 | (v238<<(uint(int32(18))%32)&int32(1835008) | v259<<(uint(int32(12))%32) | v291&v282<<(uint(int32(6))%32))
									v356 = v230 + int32(4)
								} else {
									v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 1))))
									v301 = int32(63)
									v302 = v300 & v301
									v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
									v305 = v303 & v301
									v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
									v308 = v306 & v301
									if v238&int32(4) == int32(0) {
										v352 = v238<<(uint(int32(24))%32)&int32(50331648) | v259<<(uint(int32(18))%32) | v308<<(uint(int32(12))%32) | v305<<(uint(int32(6))%32) | v302
										v356 = v230 + int32(5)
									} else {
										v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 5, 1))))
										v345 = int32(6)
										v352 = v329&int32(63) | (v238<<(uint(int32(30))%32)&int32(1073741824) | v259<<(uint(int32(24))%32) | v308<<(uint(int32(18))%32) | v305<<(uint(int32(12))%32) | v302<<(uint(v345)%32))
										v356 = v230 + v345
									}
								}
							}
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v352
				if base.Ui32(int32(128)) <= base.Ui32(v352) {
					if l1|l2 != 0 {
						v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
						v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
						v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
						v386 = v384 + v352
					} else {
						if base.Ui32(int32(255)) < base.Ui32(v352) {
							v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
							v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
							v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
							v386 = v384 + v352
						} else {
							v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
							v386 = v364
						}
					}
				} else {
					v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
					v386 = v364
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v386
				if v386 == v352 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
					return v356
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = int32(-1)
					return v356
				}
			case 26:
				v228 = int32(31)
				v230 = v84
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v228
				v237 = v230 + int32(1)
				v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
				if l1 == int32(0) {
					v352 = v238
					v356 = v237
				} else {
					if base.Ui32(v238) < base.Ui32(int32(192)) {
						v352 = v238
						v356 = v237
					} else {
						if v238&int32(32) == int32(0) {
							v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 1, 1))))
							v352 = v238<<(uint(int32(6))%32)&int32(1984) | v251&int32(63)
							v356 = v230 + int32(2)
						} else {
							v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
							v259 = v257 & int32(63)
							if v238&int32(16) == int32(0) {
								v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
								v352 = v264&int32(63) | (v238<<(uint(int32(12))%32)&int32(61440) | v259<<(uint(int32(6))%32))
								v356 = v230 + int32(3)
							} else {
								if v238&int32(8) == int32(0) {
									v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
									v282 = int32(63)
									v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
									v352 = v281&v282 | (v238<<(uint(int32(18))%32)&int32(1835008) | v259<<(uint(int32(12))%32) | v291&v282<<(uint(int32(6))%32))
									v356 = v230 + int32(4)
								} else {
									v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 1))))
									v301 = int32(63)
									v302 = v300 & v301
									v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
									v305 = v303 & v301
									v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
									v308 = v306 & v301
									if v238&int32(4) == int32(0) {
										v352 = v238<<(uint(int32(24))%32)&int32(50331648) | v259<<(uint(int32(18))%32) | v308<<(uint(int32(12))%32) | v305<<(uint(int32(6))%32) | v302
										v356 = v230 + int32(5)
									} else {
										v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 5, 1))))
										v345 = int32(6)
										v352 = v329&int32(63) | (v238<<(uint(int32(30))%32)&int32(1073741824) | v259<<(uint(int32(24))%32) | v308<<(uint(int32(18))%32) | v305<<(uint(int32(12))%32) | v302<<(uint(v345)%32))
										v356 = v230 + v345
									}
								}
							}
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v352
				if base.Ui32(int32(128)) <= base.Ui32(v352) {
					if l1|l2 != 0 {
						v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
						v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
						v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
						v386 = v384 + v352
					} else {
						if base.Ui32(int32(255)) < base.Ui32(v352) {
							v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
							v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
							v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
							v386 = v384 + v352
						} else {
							v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
							v386 = v364
						}
					}
				} else {
					v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
					v386 = v364
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v386
				if v386 == v352 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
					return v356
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = int32(-1)
					return v356
				}
			case 104, 105, 106, 107:
				if v83&int32(254) == int32(112) {
					v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 1, 1))))
					v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
					v458 = v448 + (v84 + v449<<(uint(int32(8))%32)) - int32(1)
				} else {
					v458 = v84 + int32(32)
				}
				v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 1))))
				v461 = v459 - int32(98)
				if base.Ui32(int32(11)) < base.Ui32(v461) {
					v487 = v458
				} else {
					v465 = int32(1) << (uint(v461) % 32)
					if v465&int32(1331) != 0 {
						v483 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v483
						v487 = v458 + v483
					} else {
						if v465&int32(524) != 0 {
							v487 = v458 + int32(1)
						} else {
							v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 2, 1))))
							v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 1, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = base.B2i32(v472|v473 == int32(0))
							v487 = v458 + int32(5)
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v487 - v458
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v487 - v84
				return v487
			}
		case 13:
			v93 = int32(31)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v93
			v97 = v56
			v103 = v97 + int32(1)
			v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
			if l1 == int32(0) {
				v220 = v104
				v222 = v103
			} else {
				if base.Ui32(v104) < base.Ui32(int32(192)) {
					v220 = v104
					v222 = v103
				} else {
					if v104&int32(32) == int32(0) {
						v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 1, 1))))
						v220 = v104<<(uint(int32(6))%32)&int32(1984) | v117&int32(63)
						v222 = v97 + int32(2)
					} else {
						v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
						v125 = v123 & int32(63)
						if v104&int32(16) == int32(0) {
							v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
							v220 = v130&int32(63) | (v104<<(uint(int32(12))%32)&int32(61440) | v125<<(uint(int32(6))%32))
							v222 = v97 + int32(3)
						} else {
							if v104&int32(8) == int32(0) {
								v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 3, 1))))
								v148 = int32(63)
								v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
								v220 = v147&v148 | (v104<<(uint(int32(18))%32)&int32(1835008) | v125<<(uint(int32(12))%32) | v157&v148<<(uint(int32(6))%32))
								v222 = v97 + int32(4)
							} else {
								v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 1))))
								v167 = int32(63)
								v168 = v166 & v167
								v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 3, 1))))
								v171 = v169 & v167
								v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
								v174 = v172 & v167
								if v104&int32(4) == int32(0) {
									v220 = v104<<(uint(int32(24))%32)&int32(50331648) | v125<<(uint(int32(18))%32) | v174<<(uint(int32(12))%32) | v171<<(uint(int32(6))%32) | v168
									v222 = v97 + int32(5)
								} else {
									v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 5, 1))))
									v211 = int32(6)
									v220 = v195&int32(63) | (v104<<(uint(int32(30))%32)&int32(1073741824) | v125<<(uint(int32(24))%32) | v174<<(uint(int32(18))%32) | v171<<(uint(int32(12))%32) | v168<<(uint(v211)%32))
									v222 = v97 + v211
								}
							}
						}
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v220
			return v222
		case 26:
			v228 = int32(31)
			v230 = v56
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v228
			v237 = v230 + int32(1)
			v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
			if l1 == int32(0) {
				v352 = v238
				v356 = v237
			} else {
				if base.Ui32(v238) < base.Ui32(int32(192)) {
					v352 = v238
					v356 = v237
				} else {
					if v238&int32(32) == int32(0) {
						v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 1, 1))))
						v352 = v238<<(uint(int32(6))%32)&int32(1984) | v251&int32(63)
						v356 = v230 + int32(2)
					} else {
						v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
						v259 = v257 & int32(63)
						if v238&int32(16) == int32(0) {
							v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
							v352 = v264&int32(63) | (v238<<(uint(int32(12))%32)&int32(61440) | v259<<(uint(int32(6))%32))
							v356 = v230 + int32(3)
						} else {
							if v238&int32(8) == int32(0) {
								v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
								v282 = int32(63)
								v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
								v352 = v281&v282 | (v238<<(uint(int32(18))%32)&int32(1835008) | v259<<(uint(int32(12))%32) | v291&v282<<(uint(int32(6))%32))
								v356 = v230 + int32(4)
							} else {
								v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 1))))
								v301 = int32(63)
								v302 = v300 & v301
								v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
								v305 = v303 & v301
								v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
								v308 = v306 & v301
								if v238&int32(4) == int32(0) {
									v352 = v238<<(uint(int32(24))%32)&int32(50331648) | v259<<(uint(int32(18))%32) | v308<<(uint(int32(12))%32) | v305<<(uint(int32(6))%32) | v302
									v356 = v230 + int32(5)
								} else {
									v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 5, 1))))
									v345 = int32(6)
									v352 = v329&int32(63) | (v238<<(uint(int32(30))%32)&int32(1073741824) | v259<<(uint(int32(24))%32) | v308<<(uint(int32(18))%32) | v305<<(uint(int32(12))%32) | v302<<(uint(v345)%32))
									v356 = v230 + v345
								}
							}
						}
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v352
			if base.Ui32(int32(128)) <= base.Ui32(v352) {
				if l1|l2 != 0 {
					v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
					v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
					v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
					v386 = v384 + v352
				} else {
					if base.Ui32(int32(255)) < base.Ui32(v352) {
						v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
						v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
						v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
						v386 = v384 + v352
					} else {
						v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
						v386 = v364
					}
				}
			} else {
				v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
				v386 = v364
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v386
			if v386 == v352 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
				return v356
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = int32(-1)
				return v356
			}
		case 39:
			v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v78
			v83 = v78
			v84 = v56 + int32(1)
			switch v83 - int32(6) {
			case 0, 1, 2, 3, 4, 5, 6, 7, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
				v481 = v84
				return v481
			default:
				v481 = int32(0)
				return v481
			case 9, 10:
				v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
				if v395 != int32(9) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v395
					v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 1, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v399
					return v84 + int32(2)
				} else {
					v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 1, 1))))
					v405 = int32(2)
					v406 = v404 << (uint(v405) % 32)
					v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 16082896, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v407
					v410 = v84 + v405
					if v407 == int32(-1) {
						if v83 == int32(16) {
							v441 = int32(29)
						} else {
							v441 = int32(31)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
						return v410
					} else {
						v414 = v406 + int32(16082896)
						v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v415
						if v415 == int32(-1) {
							if v83 == int32(16) {
								v441 = int32(29)
							} else {
								v441 = int32(31)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
							return v410
						} else {
							v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v419
							if v419 == int32(-1) {
								if v83 == int32(16) {
									v441 = int32(29)
								} else {
									v441 = int32(31)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
								return v410
							} else {
								v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4))) = v423
								if v423 == int32(-1) {
									if v83 == int32(16) {
										v441 = int32(29)
									} else {
										v441 = int32(31)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
									return v410
								} else {
									v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4))) = v427
									if v427 == int32(-1) {
										if v83 == int32(16) {
											v441 = int32(29)
										} else {
											v441 = int32(31)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
										return v410
									} else {
										v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 20, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4))) = v431
										if v431 != int32(-1) {
											v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 2, 1))))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v493
											v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 3, 1))))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v495
											return v410
										} else {
											if v83 == int32(16) {
												v441 = int32(29)
											} else {
												v441 = int32(31)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
											return v410
										}
									}
								}
							}
						}
					}
				}
			case 23, 25:
				v97 = v84
				v103 = v97 + int32(1)
				v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
				if l1 == int32(0) {
					v220 = v104
					v222 = v103
				} else {
					if base.Ui32(v104) < base.Ui32(int32(192)) {
						v220 = v104
						v222 = v103
					} else {
						if v104&int32(32) == int32(0) {
							v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 1, 1))))
							v220 = v104<<(uint(int32(6))%32)&int32(1984) | v117&int32(63)
							v222 = v97 + int32(2)
						} else {
							v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
							v125 = v123 & int32(63)
							if v104&int32(16) == int32(0) {
								v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
								v220 = v130&int32(63) | (v104<<(uint(int32(12))%32)&int32(61440) | v125<<(uint(int32(6))%32))
								v222 = v97 + int32(3)
							} else {
								if v104&int32(8) == int32(0) {
									v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 3, 1))))
									v148 = int32(63)
									v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
									v220 = v147&v148 | (v104<<(uint(int32(18))%32)&int32(1835008) | v125<<(uint(int32(12))%32) | v157&v148<<(uint(int32(6))%32))
									v222 = v97 + int32(4)
								} else {
									v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 1))))
									v167 = int32(63)
									v168 = v166 & v167
									v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 3, 1))))
									v171 = v169 & v167
									v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
									v174 = v172 & v167
									if v104&int32(4) == int32(0) {
										v220 = v104<<(uint(int32(24))%32)&int32(50331648) | v125<<(uint(int32(18))%32) | v174<<(uint(int32(12))%32) | v171<<(uint(int32(6))%32) | v168
										v222 = v97 + int32(5)
									} else {
										v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 5, 1))))
										v211 = int32(6)
										v220 = v195&int32(63) | (v104<<(uint(int32(30))%32)&int32(1073741824) | v125<<(uint(int32(24))%32) | v174<<(uint(int32(18))%32) | v171<<(uint(int32(12))%32) | v168<<(uint(v211)%32))
										v222 = v97 + v211
									}
								}
							}
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v220
				return v222
			case 24:
				v228 = int32(29)
				v230 = v84
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v228
				v237 = v230 + int32(1)
				v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
				if l1 == int32(0) {
					v352 = v238
					v356 = v237
				} else {
					if base.Ui32(v238) < base.Ui32(int32(192)) {
						v352 = v238
						v356 = v237
					} else {
						if v238&int32(32) == int32(0) {
							v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 1, 1))))
							v352 = v238<<(uint(int32(6))%32)&int32(1984) | v251&int32(63)
							v356 = v230 + int32(2)
						} else {
							v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
							v259 = v257 & int32(63)
							if v238&int32(16) == int32(0) {
								v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
								v352 = v264&int32(63) | (v238<<(uint(int32(12))%32)&int32(61440) | v259<<(uint(int32(6))%32))
								v356 = v230 + int32(3)
							} else {
								if v238&int32(8) == int32(0) {
									v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
									v282 = int32(63)
									v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
									v352 = v281&v282 | (v238<<(uint(int32(18))%32)&int32(1835008) | v259<<(uint(int32(12))%32) | v291&v282<<(uint(int32(6))%32))
									v356 = v230 + int32(4)
								} else {
									v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 1))))
									v301 = int32(63)
									v302 = v300 & v301
									v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
									v305 = v303 & v301
									v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
									v308 = v306 & v301
									if v238&int32(4) == int32(0) {
										v352 = v238<<(uint(int32(24))%32)&int32(50331648) | v259<<(uint(int32(18))%32) | v308<<(uint(int32(12))%32) | v305<<(uint(int32(6))%32) | v302
										v356 = v230 + int32(5)
									} else {
										v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 5, 1))))
										v345 = int32(6)
										v352 = v329&int32(63) | (v238<<(uint(int32(30))%32)&int32(1073741824) | v259<<(uint(int32(24))%32) | v308<<(uint(int32(18))%32) | v305<<(uint(int32(12))%32) | v302<<(uint(v345)%32))
										v356 = v230 + v345
									}
								}
							}
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v352
				if base.Ui32(int32(128)) <= base.Ui32(v352) {
					if l1|l2 != 0 {
						v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
						v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
						v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
						v386 = v384 + v352
					} else {
						if base.Ui32(int32(255)) < base.Ui32(v352) {
							v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
							v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
							v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
							v386 = v384 + v352
						} else {
							v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
							v386 = v364
						}
					}
				} else {
					v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
					v386 = v364
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v386
				if v386 == v352 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
					return v356
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = int32(-1)
					return v356
				}
			case 26:
				v228 = int32(31)
				v230 = v84
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v228
				v237 = v230 + int32(1)
				v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
				if l1 == int32(0) {
					v352 = v238
					v356 = v237
				} else {
					if base.Ui32(v238) < base.Ui32(int32(192)) {
						v352 = v238
						v356 = v237
					} else {
						if v238&int32(32) == int32(0) {
							v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 1, 1))))
							v352 = v238<<(uint(int32(6))%32)&int32(1984) | v251&int32(63)
							v356 = v230 + int32(2)
						} else {
							v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
							v259 = v257 & int32(63)
							if v238&int32(16) == int32(0) {
								v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
								v352 = v264&int32(63) | (v238<<(uint(int32(12))%32)&int32(61440) | v259<<(uint(int32(6))%32))
								v356 = v230 + int32(3)
							} else {
								if v238&int32(8) == int32(0) {
									v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
									v282 = int32(63)
									v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
									v352 = v281&v282 | (v238<<(uint(int32(18))%32)&int32(1835008) | v259<<(uint(int32(12))%32) | v291&v282<<(uint(int32(6))%32))
									v356 = v230 + int32(4)
								} else {
									v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 1))))
									v301 = int32(63)
									v302 = v300 & v301
									v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
									v305 = v303 & v301
									v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
									v308 = v306 & v301
									if v238&int32(4) == int32(0) {
										v352 = v238<<(uint(int32(24))%32)&int32(50331648) | v259<<(uint(int32(18))%32) | v308<<(uint(int32(12))%32) | v305<<(uint(int32(6))%32) | v302
										v356 = v230 + int32(5)
									} else {
										v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 5, 1))))
										v345 = int32(6)
										v352 = v329&int32(63) | (v238<<(uint(int32(30))%32)&int32(1073741824) | v259<<(uint(int32(24))%32) | v308<<(uint(int32(18))%32) | v305<<(uint(int32(12))%32) | v302<<(uint(v345)%32))
										v356 = v230 + v345
									}
								}
							}
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v352
				if base.Ui32(int32(128)) <= base.Ui32(v352) {
					if l1|l2 != 0 {
						v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
						v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
						v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
						v386 = v384 + v352
					} else {
						if base.Ui32(int32(255)) < base.Ui32(v352) {
							v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
							v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
							v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
							v386 = v384 + v352
						} else {
							v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
							v386 = v364
						}
					}
				} else {
					v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
					v386 = v364
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v386
				if v386 == v352 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
					return v356
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = int32(-1)
					return v356
				}
			case 104, 105, 106, 107:
				if v83&int32(254) == int32(112) {
					v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 1, 1))))
					v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
					v458 = v448 + (v84 + v449<<(uint(int32(8))%32)) - int32(1)
				} else {
					v458 = v84 + int32(32)
				}
				v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 1))))
				v461 = v459 - int32(98)
				if base.Ui32(int32(11)) < base.Ui32(v461) {
					v487 = v458
				} else {
					v465 = int32(1) << (uint(v461) % 32)
					if v465&int32(1331) != 0 {
						v483 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v483
						v487 = v458 + v483
					} else {
						if v465&int32(524) != 0 {
							v487 = v458 + int32(1)
						} else {
							v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 2, 1))))
							v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 1, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = base.B2i32(v472|v473 == int32(0))
							v487 = v458 + int32(5)
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v487 - v458
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v487 - v84
				return v487
			}
		default:
			if v38 != int32(33) {
				v83 = v12
				v84 = v56
				switch v83 - int32(6) {
				case 0, 1, 2, 3, 4, 5, 6, 7, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
					v481 = v84
					return v481
				default:
					v481 = int32(0)
					return v481
				case 9, 10:
					v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
					if v395 != int32(9) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v395
						v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 1, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v399
						return v84 + int32(2)
					} else {
						v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 1, 1))))
						v405 = int32(2)
						v406 = v404 << (uint(v405) % 32)
						v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 16082896, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v407
						v410 = v84 + v405
						if v407 == int32(-1) {
							if v83 == int32(16) {
								v441 = int32(29)
							} else {
								v441 = int32(31)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
							return v410
						} else {
							v414 = v406 + int32(16082896)
							v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v415
							if v415 == int32(-1) {
								if v83 == int32(16) {
									v441 = int32(29)
								} else {
									v441 = int32(31)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
								return v410
							} else {
								v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v419
								if v419 == int32(-1) {
									if v83 == int32(16) {
										v441 = int32(29)
									} else {
										v441 = int32(31)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
									return v410
								} else {
									v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4))) = v423
									if v423 == int32(-1) {
										if v83 == int32(16) {
											v441 = int32(29)
										} else {
											v441 = int32(31)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
										return v410
									} else {
										v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 16, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4))) = v427
										if v427 == int32(-1) {
											if v83 == int32(16) {
												v441 = int32(29)
											} else {
												v441 = int32(31)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
											return v410
										} else {
											v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4))) = v431
											if v431 != int32(-1) {
												v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 2, 1))))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v493
												v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 3, 1))))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v495
												return v410
											} else {
												if v83 == int32(16) {
													v441 = int32(29)
												} else {
													v441 = int32(31)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441
												return v410
											}
										}
									}
								}
							}
						}
					}
				case 23, 25:
					v97 = v84
					v103 = v97 + int32(1)
					v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
					if l1 == int32(0) {
						v220 = v104
						v222 = v103
					} else {
						if base.Ui32(v104) < base.Ui32(int32(192)) {
							v220 = v104
							v222 = v103
						} else {
							if v104&int32(32) == int32(0) {
								v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 1, 1))))
								v220 = v104<<(uint(int32(6))%32)&int32(1984) | v117&int32(63)
								v222 = v97 + int32(2)
							} else {
								v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
								v125 = v123 & int32(63)
								if v104&int32(16) == int32(0) {
									v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
									v220 = v130&int32(63) | (v104<<(uint(int32(12))%32)&int32(61440) | v125<<(uint(int32(6))%32))
									v222 = v97 + int32(3)
								} else {
									if v104&int32(8) == int32(0) {
										v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 3, 1))))
										v148 = int32(63)
										v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
										v220 = v147&v148 | (v104<<(uint(int32(18))%32)&int32(1835008) | v125<<(uint(int32(12))%32) | v157&v148<<(uint(int32(6))%32))
										v222 = v97 + int32(4)
									} else {
										v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 1))))
										v167 = int32(63)
										v168 = v166 & v167
										v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 3, 1))))
										v171 = v169 & v167
										v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
										v174 = v172 & v167
										if v104&int32(4) == int32(0) {
											v220 = v104<<(uint(int32(24))%32)&int32(50331648) | v125<<(uint(int32(18))%32) | v174<<(uint(int32(12))%32) | v171<<(uint(int32(6))%32) | v168
											v222 = v97 + int32(5)
										} else {
											v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 5, 1))))
											v211 = int32(6)
											v220 = v195&int32(63) | (v104<<(uint(int32(30))%32)&int32(1073741824) | v125<<(uint(int32(24))%32) | v174<<(uint(int32(18))%32) | v171<<(uint(int32(12))%32) | v168<<(uint(v211)%32))
											v222 = v97 + v211
										}
									}
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v220
					return v222
				case 24:
					v228 = int32(29)
					v230 = v84
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v228
					v237 = v230 + int32(1)
					v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
					if l1 == int32(0) {
						v352 = v238
						v356 = v237
					} else {
						if base.Ui32(v238) < base.Ui32(int32(192)) {
							v352 = v238
							v356 = v237
						} else {
							if v238&int32(32) == int32(0) {
								v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 1, 1))))
								v352 = v238<<(uint(int32(6))%32)&int32(1984) | v251&int32(63)
								v356 = v230 + int32(2)
							} else {
								v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
								v259 = v257 & int32(63)
								if v238&int32(16) == int32(0) {
									v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
									v352 = v264&int32(63) | (v238<<(uint(int32(12))%32)&int32(61440) | v259<<(uint(int32(6))%32))
									v356 = v230 + int32(3)
								} else {
									if v238&int32(8) == int32(0) {
										v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
										v282 = int32(63)
										v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
										v352 = v281&v282 | (v238<<(uint(int32(18))%32)&int32(1835008) | v259<<(uint(int32(12))%32) | v291&v282<<(uint(int32(6))%32))
										v356 = v230 + int32(4)
									} else {
										v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 1))))
										v301 = int32(63)
										v302 = v300 & v301
										v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
										v305 = v303 & v301
										v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
										v308 = v306 & v301
										if v238&int32(4) == int32(0) {
											v352 = v238<<(uint(int32(24))%32)&int32(50331648) | v259<<(uint(int32(18))%32) | v308<<(uint(int32(12))%32) | v305<<(uint(int32(6))%32) | v302
											v356 = v230 + int32(5)
										} else {
											v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 5, 1))))
											v345 = int32(6)
											v352 = v329&int32(63) | (v238<<(uint(int32(30))%32)&int32(1073741824) | v259<<(uint(int32(24))%32) | v308<<(uint(int32(18))%32) | v305<<(uint(int32(12))%32) | v302<<(uint(v345)%32))
											v356 = v230 + v345
										}
									}
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v352
					if base.Ui32(int32(128)) <= base.Ui32(v352) {
						if l1|l2 != 0 {
							v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
							v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
							v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
							v386 = v384 + v352
						} else {
							if base.Ui32(int32(255)) < base.Ui32(v352) {
								v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
								v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
								v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
								v386 = v384 + v352
							} else {
								v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
								v386 = v364
							}
						}
					} else {
						v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
						v386 = v364
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v386
					if v386 == v352 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
						return v356
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = int32(-1)
						return v356
					}
				case 26:
					v228 = int32(31)
					v230 = v84
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v228
					v237 = v230 + int32(1)
					v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
					if l1 == int32(0) {
						v352 = v238
						v356 = v237
					} else {
						if base.Ui32(v238) < base.Ui32(int32(192)) {
							v352 = v238
							v356 = v237
						} else {
							if v238&int32(32) == int32(0) {
								v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 1, 1))))
								v352 = v238<<(uint(int32(6))%32)&int32(1984) | v251&int32(63)
								v356 = v230 + int32(2)
							} else {
								v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
								v259 = v257 & int32(63)
								if v238&int32(16) == int32(0) {
									v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
									v352 = v264&int32(63) | (v238<<(uint(int32(12))%32)&int32(61440) | v259<<(uint(int32(6))%32))
									v356 = v230 + int32(3)
								} else {
									if v238&int32(8) == int32(0) {
										v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
										v282 = int32(63)
										v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
										v352 = v281&v282 | (v238<<(uint(int32(18))%32)&int32(1835008) | v259<<(uint(int32(12))%32) | v291&v282<<(uint(int32(6))%32))
										v356 = v230 + int32(4)
									} else {
										v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 1))))
										v301 = int32(63)
										v302 = v300 & v301
										v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
										v305 = v303 & v301
										v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 2, 1))))
										v308 = v306 & v301
										if v238&int32(4) == int32(0) {
											v352 = v238<<(uint(int32(24))%32)&int32(50331648) | v259<<(uint(int32(18))%32) | v308<<(uint(int32(12))%32) | v305<<(uint(int32(6))%32) | v302
											v356 = v230 + int32(5)
										} else {
											v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 5, 1))))
											v345 = int32(6)
											v352 = v329&int32(63) | (v238<<(uint(int32(30))%32)&int32(1073741824) | v259<<(uint(int32(24))%32) | v308<<(uint(int32(18))%32) | v305<<(uint(int32(12))%32) | v302<<(uint(v345)%32))
											v356 = v230 + v345
										}
									}
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v352
					if base.Ui32(int32(128)) <= base.Ui32(v352) {
						if l1|l2 != 0 {
							v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
							v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
							v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
							v386 = v384 + v352
						} else {
							if base.Ui32(int32(255)) < base.Ui32(v352) {
								v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v352)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
								v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(8))%32)+int32(16123664)+v352&int32(127)<<(uint(int32(1))%32))), 0, 2))))
								v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379*int32(12)+int32(16087488))), 4, 4)))
								v386 = v384 + v352
							} else {
								v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
								v386 = v364
							}
						}
					} else {
						v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v352)), 0, 1))))
						v386 = v364
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v386
					if v386 == v352 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
						return v356
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = int32(-1)
						return v356
					}
				case 104, 105, 106, 107:
					if v83&int32(254) == int32(112) {
						v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 1, 1))))
						v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
						v458 = v448 + (v84 + v449<<(uint(int32(8))%32)) - int32(1)
					} else {
						v458 = v84 + int32(32)
					}
					v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 1))))
					v461 = v459 - int32(98)
					if base.Ui32(int32(11)) < base.Ui32(v461) {
						v487 = v458
					} else {
						v465 = int32(1) << (uint(v461) % 32)
						if v465&int32(1331) != 0 {
							v483 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v483
							v487 = v458 + v483
						} else {
							if v465&int32(524) != 0 {
								v487 = v458 + int32(1)
							} else {
								v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 2, 1))))
								v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 1, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = base.B2i32(v472|v473 == int32(0))
								v487 = v458 + int32(5)
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v487 - v458
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v487 - v84
					return v487
				}
			} else {
				v93 = v72
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v93
				v97 = v56
				v103 = v97 + int32(1)
				v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
				if l1 == int32(0) {
					v220 = v104
					v222 = v103
				} else {
					if base.Ui32(v104) < base.Ui32(int32(192)) {
						v220 = v104
						v222 = v103
					} else {
						if v104&int32(32) == int32(0) {
							v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 1, 1))))
							v220 = v104<<(uint(int32(6))%32)&int32(1984) | v117&int32(63)
							v222 = v97 + int32(2)
						} else {
							v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
							v125 = v123 & int32(63)
							if v104&int32(16) == int32(0) {
								v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
								v220 = v130&int32(63) | (v104<<(uint(int32(12))%32)&int32(61440) | v125<<(uint(int32(6))%32))
								v222 = v97 + int32(3)
							} else {
								if v104&int32(8) == int32(0) {
									v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 3, 1))))
									v148 = int32(63)
									v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
									v220 = v147&v148 | (v104<<(uint(int32(18))%32)&int32(1835008) | v125<<(uint(int32(12))%32) | v157&v148<<(uint(int32(6))%32))
									v222 = v97 + int32(4)
								} else {
									v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 1))))
									v167 = int32(63)
									v168 = v166 & v167
									v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 3, 1))))
									v171 = v169 & v167
									v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))))
									v174 = v172 & v167
									if v104&int32(4) == int32(0) {
										v220 = v104<<(uint(int32(24))%32)&int32(50331648) | v125<<(uint(int32(18))%32) | v174<<(uint(int32(12))%32) | v171<<(uint(int32(6))%32) | v168
										v222 = v97 + int32(5)
									} else {
										v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 5, 1))))
										v211 = int32(6)
										v220 = v195&int32(63) | (v104<<(uint(int32(30))%32)&int32(1073741824) | v125<<(uint(int32(24))%32) | v174<<(uint(int32(18))%32) | v171<<(uint(int32(12))%32) | v168<<(uint(v211)%32))
										v222 = v97 + v211
									}
								}
							}
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(-1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v220
				return v222
			}
		}
	}
}
func F_get_date(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v23 int64
	_ = v23
	var v30 int64
	_ = v30
	var v33 int64
	_ = v33
	var v34 int64
	_ = v34
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v69 int32
	_ = v69
	var v73 int64
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int64
	_ = v122
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int64
	_ = v144
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	v7 = m.G0
	v9 = v7 - int32(128)
	m.G0 = v9
	if l3 == int64(0) {
		v16 = m.G0
		v17 = int32(16)
		v18 = v16 - v17
		m.G0 = v18
		v21 = F___clock_gettime(m, int32(0), v18)
		mBase = m.M
		v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
		v23 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))))
		m.G0 = v18 + v17
		v30 = base.I64_div_u_s(v23, int64(1000))
		v33 = base.I64_div_u_s(v22*int64(1000000)+v30, int64(1000000))
		v34 = v33
	} else {
		v34 = l3
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v34
	if l2&int32(8) != 0 {
		v41 = v9 + int32(72)
		v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(120))), 0, 8)))
		v43 = F___secs_to_tm(m, v42, v41)
		mBase = m.M
		if v43 < int32(0) {
			v46 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(61)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 40, 4))) = int32(15921811)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 8))) = int64(0)
		}
	} else {
		v58 = v9 + int32(72)
		v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(120))), 0, 8)))
		if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v60-int64(67908586878892801)) {
			v69 = int32(0)
			F___secs_to_zone(m, v9+int32(104), v9+int32(108), v69, v9+int32(112))
			mBase = m.M
			v73 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 36, 4))))
			v75 = F___secs_to_tm(m, v60+v73, v58)
			mBase = m.M
			if v69 <= v75 {
			} else {
				v78 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = int32(61)
			}
		} else {
			v78 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = int32(61)
		}
	}
	if l2&int32(2) != 0 {
		v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4))) = v83
		v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
		v87 = base.I32_rem_s(v85, int32(100))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4))) = v87
		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4))) = v89 + int32(1)
		v96 = F_snprintf(m, l0, l1, int32(8695713), v9+int32(48))
		mBase = m.M
		v97 = m.ExcPending
		if v97 != 0 {
			return
		} else {
			if l2&int32(1) != 0 {
				v119 = F_strlen(m, l0)
				mBase = m.M
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v120
				v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 8))) = base.I64_rotl(v122, int64(32))
				if l2&int32(16) != 0 {
					v132 = int32(8695738)
				} else {
					v132 = int32(8695794)
				}
				v135 = F_snprintf(m, l0+v119, l1-v119, v132, v9+int32(16))
				mBase = m.M
				v136 = m.ExcPending
				if v136 != 0 {
					return
				} else {
					m.G0 = v9 + int32(128)
					return
				}
			} else {
				if l2&int32(4) == int32(0) {
					m.G0 = v9 + int32(128)
					return
				} else {
					v141 = F_strlen(m, l0)
					mBase = m.M
					v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v142
					v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 8))) = base.I64_rotl(v144, int64(32))
					v151 = F_snprintf(m, l0+v141, l1-v141, int32(8695713), v9)
					mBase = m.M
					v152 = m.ExcPending
					if v152 != 0 {
						return
					} else {
						m.G0 = v9 + int32(128)
						return
					}
				}
			}
		}
	} else {
		v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v98
		v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v100 + int32(1900)
		v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v104 + int32(1)
		if l2&int32(16) != 0 {
			v112 = int32(8695809)
		} else {
			v112 = int32(8695823)
		}
		v115 = F_snprintf(m, l0, l1, v112, v9+int32(32))
		mBase = m.M
		v116 = m.ExcPending
		if v116 != 0 {
			return
		} else {
			if l2&int32(1) != 0 {
				v119 = F_strlen(m, l0)
				mBase = m.M
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v120
				v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 8))) = base.I64_rotl(v122, int64(32))
				if l2&int32(16) != 0 {
					v132 = int32(8695738)
				} else {
					v132 = int32(8695794)
				}
				v135 = F_snprintf(m, l0+v119, l1-v119, v132, v9+int32(16))
				mBase = m.M
				v136 = m.ExcPending
				if v136 != 0 {
					return
				} else {
					m.G0 = v9 + int32(128)
					return
				}
			} else {
				if l2&int32(4) == int32(0) {
					m.G0 = v9 + int32(128)
					return
				} else {
					v141 = F_strlen(m, l0)
					mBase = m.M
					v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v142
					v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 8))) = base.I64_rotl(v144, int64(32))
					v151 = F_snprintf(m, l0+v141, l1-v141, int32(8695713), v9)
					mBase = m.M
					v152 = m.ExcPending
					if v152 != 0 {
						return
					} else {
						m.G0 = v9 + int32(128)
						return
					}
				}
			}
		}
	}
}
