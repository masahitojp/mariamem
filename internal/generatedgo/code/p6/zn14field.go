package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Field_longlong7val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v8 = v6 + int32(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4)))
	v12 = v10 * int32(22)
	if base.Ui32(v12) < base.Ui32(v8) {
		v14 = v8
	} else {
		v14 = v12
	}
	v16 = l1 + int32(4)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v14) <= base.Ui32(v17) {
		v20 = v17
	} else {
		v20 = int32(0)
	}
	if v20 == int32(0) {
		v23 = F__ZN13Binary_string10real_allocEm(m, v16, v14)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
			if v31 != 0 {
				v32 = int32(10)
			} else {
				v32 = int32(-10)
			}
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 8)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 4)))
			v38 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32, int64) int32)(m, int32(18522012), v28, v14, v32, v34)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v38
				v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
				if v41 != int32(1) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
					return l1
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
					v45 = v44 - v38
					if v45 <= int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
						return l1
					} else {
						v50 = F__ZN13Binary_string11realloc_rawEm(m, v16, v44+int32(1))
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							if v50 != 0 {
							} else {
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v54 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v44)), 0, 1))) = uint8(v54)
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
								v58 = v56 + v57
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								v60 = v56 + v59
								if v59 == v54 {
								} else {
									if base.Ui32(v59) < base.Ui32(int32(16)) {
										v102 = v58
										v103 = v60
										v107 = v59
										v113 = v107 & int32(3)
										if v113 != 0 {
											v116 = v102
											v117 = v103
											v119 = v113
											for {
												v124 = int32(1)
												v125 = v116 - v124
												v127 = v117 - v124
												v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v128)
												v131 = v119 - v124
												if v131 != 0 {
													v116 = v125
													v117 = v127
													v119 = v131
													continue
												} else {
													break
												}
												break
											}
											v132 = v125
											v133 = v127
											v137 = v107 & int32(-4)
										} else {
											v132 = v102
											v133 = v103
											v137 = v107
										}
										if base.Ui32(v107-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v142 = int32(4)
											v149 = v132 - v142
											v150 = v133 - v142
											v151 = v137
											for {
												v154 = int32(3)
												v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v154)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v154)), 0, 1))) = uint8(v158)
												v160 = int32(2)
												v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v160)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v160)), 0, 1))) = uint8(v164)
												v166 = int32(1)
												v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v166)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v166)), 0, 1))) = uint8(v170)
												v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))) = uint8(v172)
												v174 = int32(4)
												v179 = v151 - v174
												if v179 != 0 {
													v149 = v149 - v174
													v150 = v150 - v174
													v151 = v179
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										if base.Ui32(int32(-16)) < base.Ui32(v58-v60) {
											v102 = v58
											v103 = v60
											v107 = v59
											v113 = v107 & int32(3)
											if v113 != 0 {
												v116 = v102
												v117 = v103
												v119 = v113
												for {
													v124 = int32(1)
													v125 = v116 - v124
													v127 = v117 - v124
													v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v128)
													v131 = v119 - v124
													if v131 != 0 {
														v116 = v125
														v117 = v127
														v119 = v131
														continue
													} else {
														break
													}
													break
												}
												v132 = v125
												v133 = v127
												v137 = v107 & int32(-4)
											} else {
												v132 = v102
												v133 = v103
												v137 = v107
											}
											if base.Ui32(v107-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v142 = int32(4)
												v149 = v132 - v142
												v150 = v133 - v142
												v151 = v137
												for {
													v154 = int32(3)
													v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v154)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v154)), 0, 1))) = uint8(v158)
													v160 = int32(2)
													v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v160)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v160)), 0, 1))) = uint8(v164)
													v166 = int32(1)
													v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v166)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v166)), 0, 1))) = uint8(v170)
													v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))) = uint8(v172)
													v174 = int32(4)
													v179 = v151 - v174
													if v179 != 0 {
														v149 = v149 - v174
														v150 = v150 - v174
														v151 = v179
														continue
													} else {
														break
													}
													break
												}
											}
										} else {
											v73 = int32(16)
											v80 = v59 & int32(-16)
											v86 = v60 - v73
											v87 = v58 - v73
											v90 = v80
											for {
												v91 = int32(0)
												v92, v92__h = base.Simd_p_fx119(m, v86, v91, v87)
												v95 = int32(16)
												v100 = v90 - v95
												if v100 != 0 {
													v86 = v86 - v95
													v87 = v87 - v95
													v90 = v100
													continue
												} else {
													break
												}
												break
											}
											if v59 == v80 {
											} else {
												v102 = v58 - v80
												v103 = v60 - v80
												v107 = v59 & int32(15)
												v113 = v107 & int32(3)
												if v113 != 0 {
													v116 = v102
													v117 = v103
													v119 = v113
													for {
														v124 = int32(1)
														v125 = v116 - v124
														v127 = v117 - v124
														v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v128)
														v131 = v119 - v124
														if v131 != 0 {
															v116 = v125
															v117 = v127
															v119 = v131
															continue
														} else {
															break
														}
														break
													}
													v132 = v125
													v133 = v127
													v137 = v107 & int32(-4)
												} else {
													v132 = v102
													v133 = v103
													v137 = v107
												}
												if base.Ui32(v107-int32(1)) < base.Ui32(int32(3)) {
												} else {
													v142 = int32(4)
													v149 = v132 - v142
													v150 = v133 - v142
													v151 = v137
													for {
														v154 = int32(3)
														v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v154)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v154)), 0, 1))) = uint8(v158)
														v160 = int32(2)
														v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v160)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v160)), 0, 1))) = uint8(v164)
														v166 = int32(1)
														v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v166)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v166)), 0, 1))) = uint8(v170)
														v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))) = uint8(v172)
														v174 = int32(4)
														v179 = v151 - v174
														if v179 != 0 {
															v149 = v149 - v174
															v150 = v150 - v174
															v151 = v179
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
								if v45 != 0 {
									v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									base.MemoryFill(m, v188, int32(48), v45)
								} else {
								}
								v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v191
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
							return l1
						}
					}
				}
			}
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
		if v31 != 0 {
			v32 = int32(10)
		} else {
			v32 = int32(-10)
		}
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 8)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 4)))
		v38 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32, int64) int32)(m, int32(18522012), v28, v14, v32, v34)
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v38
			v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
			if v41 != int32(1) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
				return l1
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				v45 = v44 - v38
				if v45 <= int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
					return l1
				} else {
					v50 = F__ZN13Binary_string11realloc_rawEm(m, v16, v44+int32(1))
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						if v50 != 0 {
						} else {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v54 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v44)), 0, 1))) = uint8(v54)
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
							v58 = v56 + v57
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v60 = v56 + v59
							if v59 == v54 {
							} else {
								if base.Ui32(v59) < base.Ui32(int32(16)) {
									v102 = v58
									v103 = v60
									v107 = v59
									v113 = v107 & int32(3)
									if v113 != 0 {
										v116 = v102
										v117 = v103
										v119 = v113
										for {
											v124 = int32(1)
											v125 = v116 - v124
											v127 = v117 - v124
											v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v128)
											v131 = v119 - v124
											if v131 != 0 {
												v116 = v125
												v117 = v127
												v119 = v131
												continue
											} else {
												break
											}
											break
										}
										v132 = v125
										v133 = v127
										v137 = v107 & int32(-4)
									} else {
										v132 = v102
										v133 = v103
										v137 = v107
									}
									if base.Ui32(v107-int32(1)) < base.Ui32(int32(3)) {
									} else {
										v142 = int32(4)
										v149 = v132 - v142
										v150 = v133 - v142
										v151 = v137
										for {
											v154 = int32(3)
											v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v154)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v154)), 0, 1))) = uint8(v158)
											v160 = int32(2)
											v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v160)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v160)), 0, 1))) = uint8(v164)
											v166 = int32(1)
											v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v166)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v166)), 0, 1))) = uint8(v170)
											v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))) = uint8(v172)
											v174 = int32(4)
											v179 = v151 - v174
											if v179 != 0 {
												v149 = v149 - v174
												v150 = v150 - v174
												v151 = v179
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									if base.Ui32(int32(-16)) < base.Ui32(v58-v60) {
										v102 = v58
										v103 = v60
										v107 = v59
										v113 = v107 & int32(3)
										if v113 != 0 {
											v116 = v102
											v117 = v103
											v119 = v113
											for {
												v124 = int32(1)
												v125 = v116 - v124
												v127 = v117 - v124
												v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v128)
												v131 = v119 - v124
												if v131 != 0 {
													v116 = v125
													v117 = v127
													v119 = v131
													continue
												} else {
													break
												}
												break
											}
											v132 = v125
											v133 = v127
											v137 = v107 & int32(-4)
										} else {
											v132 = v102
											v133 = v103
											v137 = v107
										}
										if base.Ui32(v107-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v142 = int32(4)
											v149 = v132 - v142
											v150 = v133 - v142
											v151 = v137
											for {
												v154 = int32(3)
												v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v154)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v154)), 0, 1))) = uint8(v158)
												v160 = int32(2)
												v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v160)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v160)), 0, 1))) = uint8(v164)
												v166 = int32(1)
												v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v166)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v166)), 0, 1))) = uint8(v170)
												v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))) = uint8(v172)
												v174 = int32(4)
												v179 = v151 - v174
												if v179 != 0 {
													v149 = v149 - v174
													v150 = v150 - v174
													v151 = v179
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										v73 = int32(16)
										v80 = v59 & int32(-16)
										v86 = v60 - v73
										v87 = v58 - v73
										v90 = v80
										for {
											v91 = int32(0)
											v92, v92__h = base.Simd_p_fx119(m, v86, v91, v87)
											v95 = int32(16)
											v100 = v90 - v95
											if v100 != 0 {
												v86 = v86 - v95
												v87 = v87 - v95
												v90 = v100
												continue
											} else {
												break
											}
											break
										}
										if v59 == v80 {
										} else {
											v102 = v58 - v80
											v103 = v60 - v80
											v107 = v59 & int32(15)
											v113 = v107 & int32(3)
											if v113 != 0 {
												v116 = v102
												v117 = v103
												v119 = v113
												for {
													v124 = int32(1)
													v125 = v116 - v124
													v127 = v117 - v124
													v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v128)
													v131 = v119 - v124
													if v131 != 0 {
														v116 = v125
														v117 = v127
														v119 = v131
														continue
													} else {
														break
													}
													break
												}
												v132 = v125
												v133 = v127
												v137 = v107 & int32(-4)
											} else {
												v132 = v102
												v133 = v103
												v137 = v107
											}
											if base.Ui32(v107-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v142 = int32(4)
												v149 = v132 - v142
												v150 = v133 - v142
												v151 = v137
												for {
													v154 = int32(3)
													v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v154)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v154)), 0, 1))) = uint8(v158)
													v160 = int32(2)
													v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v160)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v160)), 0, 1))) = uint8(v164)
													v166 = int32(1)
													v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v166)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v166)), 0, 1))) = uint8(v170)
													v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))) = uint8(v172)
													v174 = int32(4)
													v179 = v151 - v174
													if v179 != 0 {
														v149 = v149 - v174
														v150 = v150 - v174
														v151 = v179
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
							if v45 != 0 {
								v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								base.MemoryFill(m, v188, int32(48), v45)
							} else {
							}
							v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v191
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
						return l1
					}
				}
			}
		}
	}
}
func F__ZN14Field_temporal13save_in_fieldEP5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 428, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32, int32) int32)(m, l0, v6+int32(12), int32(0))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 192, 4)))
			v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, l1)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v31 = v19
				m.G0 = v6 + int32(48)
				return v31
			}
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 304, 4)))
			v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4)))
				v29 = m.T0[v28].(func(*base.Module, int32, int32, int32) int32)(m, l1, v6+int32(12), v25)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					v31 = v29
					m.G0 = v6 + int32(48)
					return v31
				}
			}
		}
	}
}
func F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	v6 = m.G0
	v7 = int32(16)
	v8 = v6 - v7
	m.G0 = v8
	if l1&int32(31) == v7 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v14 == int32(0) {
			v17 = m.G1
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(372))), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v21 == int32(0) {
				v26 = m.G1
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(372))), 0, 4)))
				v31 = v29
			} else {
				v24 = v21
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
				v31 = v25
			}
		} else {
			v24 = v14
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
			v31 = v25
		}
		v32 = int32(3)
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10364, 4)))
		if v33 < int32(2) {
			v71 = v32
			m.G0 = v8 + int32(16)
			return v71
		} else {
			v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10072, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10072, 8))) = v36 + int64(1)
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 2516, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1060, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16248, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 688, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v46
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v43
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v31, int32(0), int32(1265), v42, v8)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				return int32(0)
			} else {
				v71 = v32
				m.G0 = v8 + int32(16)
				return v71
			}
		}
	} else {
		if l1&int32(1) != 0 {
			F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m, l0, int32(1265), l2, l3)
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return int32(0)
			} else {
				if l1&int32(2) != 0 {
					F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m, l0, int32(1264), l2, l3)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						if l1 != 0 {
							v67 = int32(2)
						} else {
							v67 = int32(0)
						}
						v71 = v67
						m.G0 = v8 + int32(16)
						return v71
					}
				} else {
					if l1 != 0 {
						v67 = int32(2)
					} else {
						v67 = int32(0)
					}
					v71 = v67
					m.G0 = v8 + int32(16)
					return v71
				}
			}
		} else {
			if l1&int32(2) != 0 {
				F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m, l0, int32(1264), l2, l3)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					if l1 != 0 {
						v67 = int32(2)
					} else {
						v67 = int32(0)
					}
					v71 = v67
					m.G0 = v8 + int32(16)
					return v71
				}
			} else {
				if l1 != 0 {
					v67 = int32(2)
				} else {
					v67 = int32(0)
				}
				v71 = v67
				m.G0 = v8 + int32(16)
				return v71
			}
		}
	}
}
