package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12Field_double18init_for_tmp_tableEP5FieldP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	v4 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l2 + int32(168)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(4607182418800017408)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 240, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return
	} else {
		if v22 != int32(253) {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 240, 4)))
			v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, l1)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				if v28 != int32(15) {
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 668, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 668, 4))) = v33 | int32(1)
				}
				v38 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))) = uint8(v38)
				return
			}
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 668, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 668, 4))) = v33 | int32(1)
			v38 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))) = uint8(v38)
			return
		}
	}
}
func F__ZN12Field_double5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	var v6 float64
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	if l2 != 0 {
		v6 = base.F64_convert_i64_u(l1)
	} else {
		v6 = base.F64_convert_i64_s(l1)
	}
	v7 = F__ZN12Field_double5storeEd(m, l0, v6)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZN12Field_double7val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 float64
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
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
	var v59 int32
	_ = v59
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	v8 = l1 + int32(4)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(int32(349)) < base.Ui32(v11) {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
		if base.Ui32(int32(31)) <= base.Ui32(v28) {
			v34 = F_my_gcvt(m, v10, int32(1), int32(349), v27, int32(0))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v38 = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v38
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
				if v40 != int32(1) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
					return l1
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
					v44 = v43 - v38
					if v44 <= int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
						return l1
					} else {
						v49 = F__ZN13Binary_string11realloc_rawEm(m, v8, v43+int32(1))
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							if v49 != 0 {
							} else {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v53 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v43)), 0, 1))) = uint8(v53)
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
								v57 = v55 + v56
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								v59 = v55 + v58
								if v58 == v53 {
								} else {
									if base.Ui32(v58) < base.Ui32(int32(16)) {
										v101 = v57
										v102 = v59
										v106 = v58
										v112 = v106 & int32(3)
										if v112 != 0 {
											v115 = v101
											v116 = v102
											v118 = v112
											for {
												v123 = int32(1)
												v124 = v115 - v123
												v126 = v116 - v123
												v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v127)
												v130 = v118 - v123
												if v130 != 0 {
													v115 = v124
													v116 = v126
													v118 = v130
													continue
												} else {
													break
												}
												break
											}
											v131 = v124
											v132 = v126
											v136 = v106 & int32(-4)
										} else {
											v131 = v101
											v132 = v102
											v136 = v106
										}
										if base.Ui32(v106-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v141 = int32(4)
											v148 = v131 - v141
											v149 = v132 - v141
											v150 = v136
											for {
												v153 = int32(3)
												v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v153)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v153)), 0, 1))) = uint8(v157)
												v159 = int32(2)
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v159)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v159)), 0, 1))) = uint8(v163)
												v165 = int32(1)
												v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v165)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v165)), 0, 1))) = uint8(v169)
												v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v171)
												v173 = int32(4)
												v178 = v150 - v173
												if v178 != 0 {
													v148 = v148 - v173
													v149 = v149 - v173
													v150 = v178
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										if base.Ui32(int32(-16)) < base.Ui32(v57-v59) {
											v101 = v57
											v102 = v59
											v106 = v58
											v112 = v106 & int32(3)
											if v112 != 0 {
												v115 = v101
												v116 = v102
												v118 = v112
												for {
													v123 = int32(1)
													v124 = v115 - v123
													v126 = v116 - v123
													v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v127)
													v130 = v118 - v123
													if v130 != 0 {
														v115 = v124
														v116 = v126
														v118 = v130
														continue
													} else {
														break
													}
													break
												}
												v131 = v124
												v132 = v126
												v136 = v106 & int32(-4)
											} else {
												v131 = v101
												v132 = v102
												v136 = v106
											}
											if base.Ui32(v106-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v141 = int32(4)
												v148 = v131 - v141
												v149 = v132 - v141
												v150 = v136
												for {
													v153 = int32(3)
													v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v153)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v153)), 0, 1))) = uint8(v157)
													v159 = int32(2)
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v159)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v159)), 0, 1))) = uint8(v163)
													v165 = int32(1)
													v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v165)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v165)), 0, 1))) = uint8(v169)
													v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v171)
													v173 = int32(4)
													v178 = v150 - v173
													if v178 != 0 {
														v148 = v148 - v173
														v149 = v149 - v173
														v150 = v178
														continue
													} else {
														break
													}
													break
												}
											}
										} else {
											v72 = int32(16)
											v79 = v58 & int32(-16)
											v85 = v59 - v72
											v86 = v57 - v72
											v89 = v79
											for {
												v90 = int32(0)
												v91, v91__h = base.Simd_p_fx119(m, v85, v90, v86)
												v94 = int32(16)
												v99 = v89 - v94
												if v99 != 0 {
													v85 = v85 - v94
													v86 = v86 - v94
													v89 = v99
													continue
												} else {
													break
												}
												break
											}
											if v58 == v79 {
											} else {
												v101 = v57 - v79
												v102 = v59 - v79
												v106 = v58 & int32(15)
												v112 = v106 & int32(3)
												if v112 != 0 {
													v115 = v101
													v116 = v102
													v118 = v112
													for {
														v123 = int32(1)
														v124 = v115 - v123
														v126 = v116 - v123
														v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v127)
														v130 = v118 - v123
														if v130 != 0 {
															v115 = v124
															v116 = v126
															v118 = v130
															continue
														} else {
															break
														}
														break
													}
													v131 = v124
													v132 = v126
													v136 = v106 & int32(-4)
												} else {
													v131 = v101
													v132 = v102
													v136 = v106
												}
												if base.Ui32(v106-int32(1)) < base.Ui32(int32(3)) {
												} else {
													v141 = int32(4)
													v148 = v131 - v141
													v149 = v132 - v141
													v150 = v136
													for {
														v153 = int32(3)
														v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v153)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v153)), 0, 1))) = uint8(v157)
														v159 = int32(2)
														v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v159)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v159)), 0, 1))) = uint8(v163)
														v165 = int32(1)
														v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v165)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v165)), 0, 1))) = uint8(v169)
														v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v171)
														v173 = int32(4)
														v178 = v150 - v173
														if v178 != 0 {
															v148 = v148 - v173
															v149 = v149 - v173
															v150 = v178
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
								if v44 != 0 {
									v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									base.MemoryFill(m, v187, int32(48), v44)
								} else {
								}
								v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v190
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
							return l1
						}
					}
				}
			}
		} else {
			v36 = F_my_fcvt(m, v10, v28, v27)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				v38 = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v38
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
				if v40 != int32(1) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
					return l1
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
					v44 = v43 - v38
					if v44 <= int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
						return l1
					} else {
						v49 = F__ZN13Binary_string11realloc_rawEm(m, v8, v43+int32(1))
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							if v49 != 0 {
							} else {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v53 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v43)), 0, 1))) = uint8(v53)
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
								v57 = v55 + v56
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								v59 = v55 + v58
								if v58 == v53 {
								} else {
									if base.Ui32(v58) < base.Ui32(int32(16)) {
										v101 = v57
										v102 = v59
										v106 = v58
										v112 = v106 & int32(3)
										if v112 != 0 {
											v115 = v101
											v116 = v102
											v118 = v112
											for {
												v123 = int32(1)
												v124 = v115 - v123
												v126 = v116 - v123
												v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v127)
												v130 = v118 - v123
												if v130 != 0 {
													v115 = v124
													v116 = v126
													v118 = v130
													continue
												} else {
													break
												}
												break
											}
											v131 = v124
											v132 = v126
											v136 = v106 & int32(-4)
										} else {
											v131 = v101
											v132 = v102
											v136 = v106
										}
										if base.Ui32(v106-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v141 = int32(4)
											v148 = v131 - v141
											v149 = v132 - v141
											v150 = v136
											for {
												v153 = int32(3)
												v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v153)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v153)), 0, 1))) = uint8(v157)
												v159 = int32(2)
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v159)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v159)), 0, 1))) = uint8(v163)
												v165 = int32(1)
												v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v165)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v165)), 0, 1))) = uint8(v169)
												v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v171)
												v173 = int32(4)
												v178 = v150 - v173
												if v178 != 0 {
													v148 = v148 - v173
													v149 = v149 - v173
													v150 = v178
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										if base.Ui32(int32(-16)) < base.Ui32(v57-v59) {
											v101 = v57
											v102 = v59
											v106 = v58
											v112 = v106 & int32(3)
											if v112 != 0 {
												v115 = v101
												v116 = v102
												v118 = v112
												for {
													v123 = int32(1)
													v124 = v115 - v123
													v126 = v116 - v123
													v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v127)
													v130 = v118 - v123
													if v130 != 0 {
														v115 = v124
														v116 = v126
														v118 = v130
														continue
													} else {
														break
													}
													break
												}
												v131 = v124
												v132 = v126
												v136 = v106 & int32(-4)
											} else {
												v131 = v101
												v132 = v102
												v136 = v106
											}
											if base.Ui32(v106-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v141 = int32(4)
												v148 = v131 - v141
												v149 = v132 - v141
												v150 = v136
												for {
													v153 = int32(3)
													v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v153)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v153)), 0, 1))) = uint8(v157)
													v159 = int32(2)
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v159)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v159)), 0, 1))) = uint8(v163)
													v165 = int32(1)
													v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v165)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v165)), 0, 1))) = uint8(v169)
													v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v171)
													v173 = int32(4)
													v178 = v150 - v173
													if v178 != 0 {
														v148 = v148 - v173
														v149 = v149 - v173
														v150 = v178
														continue
													} else {
														break
													}
													break
												}
											}
										} else {
											v72 = int32(16)
											v79 = v58 & int32(-16)
											v85 = v59 - v72
											v86 = v57 - v72
											v89 = v79
											for {
												v90 = int32(0)
												v91, v91__h = base.Simd_p_fx119(m, v85, v90, v86)
												v94 = int32(16)
												v99 = v89 - v94
												if v99 != 0 {
													v85 = v85 - v94
													v86 = v86 - v94
													v89 = v99
													continue
												} else {
													break
												}
												break
											}
											if v58 == v79 {
											} else {
												v101 = v57 - v79
												v102 = v59 - v79
												v106 = v58 & int32(15)
												v112 = v106 & int32(3)
												if v112 != 0 {
													v115 = v101
													v116 = v102
													v118 = v112
													for {
														v123 = int32(1)
														v124 = v115 - v123
														v126 = v116 - v123
														v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v127)
														v130 = v118 - v123
														if v130 != 0 {
															v115 = v124
															v116 = v126
															v118 = v130
															continue
														} else {
															break
														}
														break
													}
													v131 = v124
													v132 = v126
													v136 = v106 & int32(-4)
												} else {
													v131 = v101
													v132 = v102
													v136 = v106
												}
												if base.Ui32(v106-int32(1)) < base.Ui32(int32(3)) {
												} else {
													v141 = int32(4)
													v148 = v131 - v141
													v149 = v132 - v141
													v150 = v136
													for {
														v153 = int32(3)
														v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v153)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v153)), 0, 1))) = uint8(v157)
														v159 = int32(2)
														v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v159)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v159)), 0, 1))) = uint8(v163)
														v165 = int32(1)
														v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v165)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v165)), 0, 1))) = uint8(v169)
														v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v171)
														v173 = int32(4)
														v178 = v150 - v173
														if v178 != 0 {
															v148 = v148 - v173
															v149 = v149 - v173
															v150 = v178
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
								if v44 != 0 {
									v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									base.MemoryFill(m, v187, int32(48), v44)
								} else {
								}
								v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v190
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
							return l1
						}
					}
				}
			}
		}
	} else {
		v15 = F__ZN13Binary_string10real_allocEm(m, v8, int32(350))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v15 == int32(0) {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
				if base.Ui32(int32(31)) <= base.Ui32(v28) {
					v34 = F_my_gcvt(m, v10, int32(1), int32(349), v27, int32(0))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						v38 = v34
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v38
						v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
						if v40 != int32(1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
							return l1
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
							v44 = v43 - v38
							if v44 <= int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
								return l1
							} else {
								v49 = F__ZN13Binary_string11realloc_rawEm(m, v8, v43+int32(1))
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									return int32(0)
								} else {
									if v49 != 0 {
									} else {
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v53 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v43)), 0, 1))) = uint8(v53)
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
										v57 = v55 + v56
										v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										v59 = v55 + v58
										if v58 == v53 {
										} else {
											if base.Ui32(v58) < base.Ui32(int32(16)) {
												v101 = v57
												v102 = v59
												v106 = v58
												v112 = v106 & int32(3)
												if v112 != 0 {
													v115 = v101
													v116 = v102
													v118 = v112
													for {
														v123 = int32(1)
														v124 = v115 - v123
														v126 = v116 - v123
														v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v127)
														v130 = v118 - v123
														if v130 != 0 {
															v115 = v124
															v116 = v126
															v118 = v130
															continue
														} else {
															break
														}
														break
													}
													v131 = v124
													v132 = v126
													v136 = v106 & int32(-4)
												} else {
													v131 = v101
													v132 = v102
													v136 = v106
												}
												if base.Ui32(v106-int32(1)) < base.Ui32(int32(3)) {
												} else {
													v141 = int32(4)
													v148 = v131 - v141
													v149 = v132 - v141
													v150 = v136
													for {
														v153 = int32(3)
														v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v153)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v153)), 0, 1))) = uint8(v157)
														v159 = int32(2)
														v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v159)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v159)), 0, 1))) = uint8(v163)
														v165 = int32(1)
														v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v165)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v165)), 0, 1))) = uint8(v169)
														v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v171)
														v173 = int32(4)
														v178 = v150 - v173
														if v178 != 0 {
															v148 = v148 - v173
															v149 = v149 - v173
															v150 = v178
															continue
														} else {
															break
														}
														break
													}
												}
											} else {
												if base.Ui32(int32(-16)) < base.Ui32(v57-v59) {
													v101 = v57
													v102 = v59
													v106 = v58
													v112 = v106 & int32(3)
													if v112 != 0 {
														v115 = v101
														v116 = v102
														v118 = v112
														for {
															v123 = int32(1)
															v124 = v115 - v123
															v126 = v116 - v123
															v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v127)
															v130 = v118 - v123
															if v130 != 0 {
																v115 = v124
																v116 = v126
																v118 = v130
																continue
															} else {
																break
															}
															break
														}
														v131 = v124
														v132 = v126
														v136 = v106 & int32(-4)
													} else {
														v131 = v101
														v132 = v102
														v136 = v106
													}
													if base.Ui32(v106-int32(1)) < base.Ui32(int32(3)) {
													} else {
														v141 = int32(4)
														v148 = v131 - v141
														v149 = v132 - v141
														v150 = v136
														for {
															v153 = int32(3)
															v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v153)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v153)), 0, 1))) = uint8(v157)
															v159 = int32(2)
															v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v159)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v159)), 0, 1))) = uint8(v163)
															v165 = int32(1)
															v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v165)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v165)), 0, 1))) = uint8(v169)
															v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v171)
															v173 = int32(4)
															v178 = v150 - v173
															if v178 != 0 {
																v148 = v148 - v173
																v149 = v149 - v173
																v150 = v178
																continue
															} else {
																break
															}
															break
														}
													}
												} else {
													v72 = int32(16)
													v79 = v58 & int32(-16)
													v85 = v59 - v72
													v86 = v57 - v72
													v89 = v79
													for {
														v90 = int32(0)
														v91, v91__h = base.Simd_p_fx119(m, v85, v90, v86)
														v94 = int32(16)
														v99 = v89 - v94
														if v99 != 0 {
															v85 = v85 - v94
															v86 = v86 - v94
															v89 = v99
															continue
														} else {
															break
														}
														break
													}
													if v58 == v79 {
													} else {
														v101 = v57 - v79
														v102 = v59 - v79
														v106 = v58 & int32(15)
														v112 = v106 & int32(3)
														if v112 != 0 {
															v115 = v101
															v116 = v102
															v118 = v112
															for {
																v123 = int32(1)
																v124 = v115 - v123
																v126 = v116 - v123
																v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v127)
																v130 = v118 - v123
																if v130 != 0 {
																	v115 = v124
																	v116 = v126
																	v118 = v130
																	continue
																} else {
																	break
																}
																break
															}
															v131 = v124
															v132 = v126
															v136 = v106 & int32(-4)
														} else {
															v131 = v101
															v132 = v102
															v136 = v106
														}
														if base.Ui32(v106-int32(1)) < base.Ui32(int32(3)) {
														} else {
															v141 = int32(4)
															v148 = v131 - v141
															v149 = v132 - v141
															v150 = v136
															for {
																v153 = int32(3)
																v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v153)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v153)), 0, 1))) = uint8(v157)
																v159 = int32(2)
																v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v159)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v159)), 0, 1))) = uint8(v163)
																v165 = int32(1)
																v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v165)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v165)), 0, 1))) = uint8(v169)
																v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v171)
																v173 = int32(4)
																v178 = v150 - v173
																if v178 != 0 {
																	v148 = v148 - v173
																	v149 = v149 - v173
																	v150 = v178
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
										if v44 != 0 {
											v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											base.MemoryFill(m, v187, int32(48), v44)
										} else {
										}
										v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v190
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
									return l1
								}
							}
						}
					}
				} else {
					v36 = F_my_fcvt(m, v10, v28, v27)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v38 = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v38
						v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
						if v40 != int32(1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
							return l1
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
							v44 = v43 - v38
							if v44 <= int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
								return l1
							} else {
								v49 = F__ZN13Binary_string11realloc_rawEm(m, v8, v43+int32(1))
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									return int32(0)
								} else {
									if v49 != 0 {
									} else {
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v53 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v43)), 0, 1))) = uint8(v53)
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
										v57 = v55 + v56
										v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										v59 = v55 + v58
										if v58 == v53 {
										} else {
											if base.Ui32(v58) < base.Ui32(int32(16)) {
												v101 = v57
												v102 = v59
												v106 = v58
												v112 = v106 & int32(3)
												if v112 != 0 {
													v115 = v101
													v116 = v102
													v118 = v112
													for {
														v123 = int32(1)
														v124 = v115 - v123
														v126 = v116 - v123
														v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v127)
														v130 = v118 - v123
														if v130 != 0 {
															v115 = v124
															v116 = v126
															v118 = v130
															continue
														} else {
															break
														}
														break
													}
													v131 = v124
													v132 = v126
													v136 = v106 & int32(-4)
												} else {
													v131 = v101
													v132 = v102
													v136 = v106
												}
												if base.Ui32(v106-int32(1)) < base.Ui32(int32(3)) {
												} else {
													v141 = int32(4)
													v148 = v131 - v141
													v149 = v132 - v141
													v150 = v136
													for {
														v153 = int32(3)
														v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v153)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v153)), 0, 1))) = uint8(v157)
														v159 = int32(2)
														v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v159)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v159)), 0, 1))) = uint8(v163)
														v165 = int32(1)
														v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v165)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v165)), 0, 1))) = uint8(v169)
														v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v171)
														v173 = int32(4)
														v178 = v150 - v173
														if v178 != 0 {
															v148 = v148 - v173
															v149 = v149 - v173
															v150 = v178
															continue
														} else {
															break
														}
														break
													}
												}
											} else {
												if base.Ui32(int32(-16)) < base.Ui32(v57-v59) {
													v101 = v57
													v102 = v59
													v106 = v58
													v112 = v106 & int32(3)
													if v112 != 0 {
														v115 = v101
														v116 = v102
														v118 = v112
														for {
															v123 = int32(1)
															v124 = v115 - v123
															v126 = v116 - v123
															v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v127)
															v130 = v118 - v123
															if v130 != 0 {
																v115 = v124
																v116 = v126
																v118 = v130
																continue
															} else {
																break
															}
															break
														}
														v131 = v124
														v132 = v126
														v136 = v106 & int32(-4)
													} else {
														v131 = v101
														v132 = v102
														v136 = v106
													}
													if base.Ui32(v106-int32(1)) < base.Ui32(int32(3)) {
													} else {
														v141 = int32(4)
														v148 = v131 - v141
														v149 = v132 - v141
														v150 = v136
														for {
															v153 = int32(3)
															v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v153)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v153)), 0, 1))) = uint8(v157)
															v159 = int32(2)
															v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v159)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v159)), 0, 1))) = uint8(v163)
															v165 = int32(1)
															v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v165)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v165)), 0, 1))) = uint8(v169)
															v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v171)
															v173 = int32(4)
															v178 = v150 - v173
															if v178 != 0 {
																v148 = v148 - v173
																v149 = v149 - v173
																v150 = v178
																continue
															} else {
																break
															}
															break
														}
													}
												} else {
													v72 = int32(16)
													v79 = v58 & int32(-16)
													v85 = v59 - v72
													v86 = v57 - v72
													v89 = v79
													for {
														v90 = int32(0)
														v91, v91__h = base.Simd_p_fx119(m, v85, v90, v86)
														v94 = int32(16)
														v99 = v89 - v94
														if v99 != 0 {
															v85 = v85 - v94
															v86 = v86 - v94
															v89 = v99
															continue
														} else {
															break
														}
														break
													}
													if v58 == v79 {
													} else {
														v101 = v57 - v79
														v102 = v59 - v79
														v106 = v58 & int32(15)
														v112 = v106 & int32(3)
														if v112 != 0 {
															v115 = v101
															v116 = v102
															v118 = v112
															for {
																v123 = int32(1)
																v124 = v115 - v123
																v126 = v116 - v123
																v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v127)
																v130 = v118 - v123
																if v130 != 0 {
																	v115 = v124
																	v116 = v126
																	v118 = v130
																	continue
																} else {
																	break
																}
																break
															}
															v131 = v124
															v132 = v126
															v136 = v106 & int32(-4)
														} else {
															v131 = v101
															v132 = v102
															v136 = v106
														}
														if base.Ui32(v106-int32(1)) < base.Ui32(int32(3)) {
														} else {
															v141 = int32(4)
															v148 = v131 - v141
															v149 = v132 - v141
															v150 = v136
															for {
																v153 = int32(3)
																v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v153)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v153)), 0, 1))) = uint8(v157)
																v159 = int32(2)
																v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v159)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v159)), 0, 1))) = uint8(v163)
																v165 = int32(1)
																v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v165)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v165)), 0, 1))) = uint8(v169)
																v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v171)
																v173 = int32(4)
																v178 = v150 - v173
																if v178 != 0 {
																	v148 = v148 - v173
																	v149 = v149 - v173
																	v150 = v178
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
										if v44 != 0 {
											v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											base.MemoryFill(m, v187, int32(48), v44)
										} else {
										}
										v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v190
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
									return l1
								}
							}
						}
					}
				}
			} else {
				v22 = int32(0)
				F_my_error(m, int32(1041), v22, v22)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					return l1
				}
			}
		}
	}
}
func F__ZN12Field_medium4sendEP8Protocol(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
	if v5 != int32(1) {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(2))), 0, 1))))
		v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
		v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
		if v28 == int32(1) {
			v41 = v26<<(uint(int32(16))%32) | v27
		} else {
			v36 = int32(8)
			v41 = (v26<<(uint(int32(24))%32) | v27<<(uint(v36)%32)) >> (uint(v36) % 32)
		}
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 72, 4)))
		v45 = m.T0[v44].(func(*base.Module, int32, int64) int32)(m, l1, base.I64_extend_i32_s(v41))
		mBase = m.M
		v46 = m.ExcPending
		if v46 != 0 {
			return int32(0)
		} else {
			return v45
		}
	} else {
		if l1 == int32(0) {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(2))), 0, 1))))
			v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
			if v28 == int32(1) {
				v41 = v26<<(uint(int32(16))%32) | v27
			} else {
				v36 = int32(8)
				v41 = (v26<<(uint(int32(24))%32) | v27<<(uint(v36)%32)) >> (uint(v36) % 32)
			}
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 72, 4)))
			v45 = m.T0[v44].(func(*base.Module, int32, int64) int32)(m, l1, base.I64_extend_i32_s(v41))
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return int32(0)
			} else {
				return v45
			}
		} else {
			v13 = F___dynamic_cast(m, l1, int32(16009956), int32(16010112), int32(0))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v13 == int32(0) {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(2))), 0, 1))))
					v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
					v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
					if v28 == int32(1) {
						v41 = v26<<(uint(int32(16))%32) | v27
					} else {
						v36 = int32(8)
						v41 = (v26<<(uint(int32(24))%32) | v27<<(uint(v36)%32)) >> (uint(v36) % 32)
					}
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 72, 4)))
					v45 = m.T0[v44].(func(*base.Module, int32, int64) int32)(m, l1, base.I64_extend_i32_s(v41))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						return v45
					}
				} else {
					v19 = F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t(m, l0, v13)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						return v19
					}
				}
			}
		}
	}
}
func F__ZN12Field_medium5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v24 int64
	_ = v24
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v16 = F__ZN9Field_num7get_intEPK15charset_info_stPKcmPxyxx(m, l0, l3, l1, l2, v9+int32(8), int64(16777215), int64(-8388608), int64(8388607))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))) = uint16(v21)
		v24 = int64(base.Ui64(v21) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))) = uint8(v24)
		m.G0 = v9 + int32(16)
		return v16
	}
}
func F__ZN12Field_string5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v19 int32
	_ = v19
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 4)))
	v15 = base.I32_div_u_s(v12, v14)
	v19 = F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj(m, l0, v11, v12, l3, l1, l2, v15, int32(0), v9+int32(12))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
		if base.Ui32(v24) < base.Ui32(v23) {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 100, 1))))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 104, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 52, 4)))
			m.T0[v32].(func(*base.Module, int32, int32, int32, int32))(m, v26, v27+v24, v23-v24, v30)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				m.G0 = v9 + int32(16)
				return v19
			}
		} else {
			m.G0 = v9 + int32(16)
			return v19
		}
	}
}
func F__ZN12Field_vector13store_decimalEPK10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	v4 = m.G0
	v6 = v4 - int32(528)
	m.G0 = v6
	base.MemoryFill(m, v6+int32(12), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 524, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(16060672)
	F__ZN12Field_vector18report_wrong_valueERK7ErrConv(m, l0, v6+int32(8))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		m.G0 = v6 + int32(528)
		return int32(1)
	}
}
func F__ZN12Field_vector5resetEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v5 = v3 + v4
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		base.MemoryFill(m, v6, int32(0), v5)
	} else {
	}
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v10 == int32(1) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v9)
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v9)
		return int32(0)
	}
}
func F__ZN12Field_vector5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	v4 = m.G0
	v6 = v4 - int32(528)
	m.G0 = v6
	base.MemoryFill(m, v6, int32(0), int32(516))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 520, 8))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16060452)
	F__ZN12Field_vector18report_wrong_valueERK7ErrConv(m, l0, v6)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		m.G0 = v6 + int32(528)
		return int32(1)
	}
}
