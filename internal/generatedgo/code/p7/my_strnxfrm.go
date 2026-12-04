package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnxfrm_8bit_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	if base.Ui32(l6) < base.Ui32(l3) {
		v16 = l6
	} else {
		v16 = l3
	}
	if base.Ui32(v16) < base.Ui32(l4) {
		v18 = v16
	} else {
		v18 = l4
	}
	if l2 == l5 {
	} else {
		if v18 == int32(0) {
		} else {
			if v18 == int32(0) {
			} else {
				base.MemoryCopy(m, l2, l5, v18)
			}
		}
	}
	F_my_strxfrm_pad_desc_and_reverse(m, v13+int32(4), l1, l2, l2+v18, l2+l3, l4-v18, l7)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return
	} else {
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
		if base.Ui32(v18) < base.Ui32(l6) {
			v37 = int32(2)
		} else {
			v37 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v33 | v37
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v32
		m.G0 = v13 + int32(16)
		return
	}
}
func F_my_strnxfrm_8bit_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v206, v206__h uint64
	_, _ = v206, v206__h
	var v208, v208__h uint64
	_, _ = v208, v208__h
	var v209, v209__h uint64
	_, _ = v209, v209__h
	var v210, v210__h uint64
	_, _ = v210, v210__h
	var v214, v214__h uint64
	_, _ = v214, v214__h
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	if base.Ui32(l6) < base.Ui32(l3) {
		v16 = l6
	} else {
		v16 = l3
	}
	if base.Ui32(v16) < base.Ui32(l4) {
		v18 = v16
	} else {
		v18 = l4
	}
	if l2 == l5 {
	} else {
		if v18 == int32(0) {
		} else {
			base.MemoryCopy(m, l2, l5, v18)
		}
	}
	v24 = v13 + int32(4)
	v25 = l2 + v18
	v26 = l2 + l3
	v27 = l4 - v18
	v28 = int32(0)
	if v27 == v28 {
		v51 = v25
		v54 = v28
	} else {
		if l7&int32(64) == int32(0) {
			v51 = v25
			v54 = v28
		} else {
			v41 = v26 - v25
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
			v43 = v42 * v27
			v44 = base.B2i32(base.Ui32(v41) < base.Ui32(v43))
			if base.Ui32(v41) < base.Ui32(v43) {
				v45 = v41
			} else {
				v45 = v43
			}
			if v45 == int32(0) {
				v51 = v25
				v54 = v44
			} else {
				if v45 != 0 {
					base.MemoryFill(m, v25, int32(0), v45)
				} else {
				}
				v51 = v25 + v45
				v54 = v44
			}
		}
	}
	v56 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		if v56 != 0 {
			v60 = v51 - int32(1)
			if base.Ui32(v60) < base.Ui32(l2) {
			} else {
				v67 = l2
				v69 = v60
				for {
					v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
					v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
					v78 = int32(-1)
					v79 = v77 ^ v78
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v79)
					v82 = v76 ^ v78
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v82)
					v84 = int32(1)
					v85 = v67 + v84
					v87 = v69 - v84
					if base.Ui32(v85) <= base.Ui32(v87) {
						v67 = v85
						v69 = v87
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			if base.Ui32(v51) <= base.Ui32(l2) {
			} else {
				v90 = v51 - l2
				if base.Ui32(int32(16)) <= base.Ui32(v90) {
					v94 = v90 & int32(-16)
					v97 = v94
					v101 = l2
					for {
						v110 = int32(0)
						base.Simd_p_fx3(m, v101)
						v115 = int32(16)
						v118 = v97 - v115
						if v118 != 0 {
							v97 = v118
							v101 = v101 + v115
							continue
						} else {
							break
						}
						break
					}
					if v90 == v94 {
					} else {
						v127 = l2 + v94
						v141 = v127
						for {
							v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
							v150 = v148 ^ int32(-1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))) = uint8(v150)
							v153 = v141 + int32(1)
							if v153 != v51 {
								v141 = v153
								continue
							} else {
								break
							}
							break
						}
					}
				} else {
					v127 = l2
					v141 = v127
					for {
						v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
						v150 = v148 ^ int32(-1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))) = uint8(v150)
						v153 = v141 + int32(1)
						if v153 != v51 {
							v141 = v153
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
		if v56 == int32(0) {
		} else {
			v158 = v51 - int32(1)
			if base.Ui32(v158) <= base.Ui32(l2) {
			} else {
				v163 = v51 - int32(2)
				v165 = l2 + int32(1)
				if base.Ui32(v165) < base.Ui32(v163) {
					v167 = v163
				} else {
					v167 = v165
				}
				v168 = l2 ^ int32(-1) + v167
				v170 = base.B2i32(v168 != int32(0))
				v172 = int32(1)
				v174 = int32(base.Ui32(v168-v170)>>(uint(v172)%32)) + v170
				v176 = v174 + v172
				if base.Ui32(v176) < base.Ui32(int32(32)) {
					v229 = l2
					v231 = v158
					v243 = v229
					v245 = v231
					for {
						v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
						v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v253)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v252)
						v256 = int32(1)
						v257 = v243 + v256
						v259 = v245 - v256
						if base.Ui32(v257) < base.Ui32(v259) {
							v243 = v257
							v245 = v259
							continue
						} else {
							break
						}
						break
					}
				} else {
					if base.Ui32(v51) <= base.Ui32(l2) {
						v188 = v176 & int32(-16)
						v192 = v51 - int32(16)
						v199 = l2
						v200 = v188
						for {
							v205 = int32(0)
							v209, v209__h = 0x8090a0b0c0d0e0f, 0x1020304050607
							v206, v206__h, v208, v208__h, v210, v210__h, v214, v214__h = base.Simd_p_fx6(m, v192, v205, v199, v209, v209__h)
							v217 = int32(16)
							v222 = v200 - v217
							if v222 != 0 {
								v192 = v192 - v217
								v199 = v199 + v217
								v200 = v222
								continue
							} else {
								break
							}
							break
						}
						if v188 == v176 {
						} else {
							v229 = l2 + v188
							v231 = v158 - v188
							v243 = v229
							v245 = v231
							for {
								v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
								v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v253)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v252)
								v256 = int32(1)
								v257 = v243 + v256
								v259 = v245 - v256
								if base.Ui32(v257) < base.Ui32(v259) {
									v243 = v257
									v245 = v259
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						if base.Ui32(v174+v165) <= base.Ui32(v51+(v174^int32(-1))) {
							v188 = v176 & int32(-16)
							v192 = v51 - int32(16)
							v199 = l2
							v200 = v188
							for {
								v205 = int32(0)
								v209, v209__h = 0x8090a0b0c0d0e0f, 0x1020304050607
								v206, v206__h, v208, v208__h, v210, v210__h, v214, v214__h = base.Simd_p_fx6(m, v192, v205, v199, v209, v209__h)
								v217 = int32(16)
								v222 = v200 - v217
								if v222 != 0 {
									v192 = v192 - v217
									v199 = v199 + v217
									v200 = v222
									continue
								} else {
									break
								}
								break
							}
							if v188 == v176 {
							} else {
								v229 = l2 + v188
								v231 = v158 - v188
								v243 = v229
								v245 = v231
								for {
									v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
									v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v253)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v252)
									v256 = int32(1)
									v257 = v243 + v256
									v259 = v245 - v256
									if base.Ui32(v257) < base.Ui32(v259) {
										v243 = v257
										v245 = v259
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v229 = l2
							v231 = v158
							v243 = v229
							v245 = v231
							for {
								v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
								v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v253)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v252)
								v256 = int32(1)
								v257 = v243 + v256
								v259 = v245 - v256
								if base.Ui32(v257) < base.Ui32(v259) {
									v243 = v257
									v245 = v259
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
	if l7&int32(128) == int32(0) {
		v283 = v51
	} else {
		if base.Ui32(v26) <= base.Ui32(v51) {
			v283 = v51
		} else {
			v280 = v26 - v51
			if v280 != 0 {
				base.MemoryFill(m, v51, int32(0), v280)
			} else {
			}
			v283 = v26
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v283 - l2
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if base.Ui32(v18) < base.Ui32(l6) {
		v295 = int32(2)
	} else {
		v295 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v291 | v295
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v290
	m.G0 = v13 + int32(16)
	return
}
func F_my_strnxfrm_gbk_chinese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	v9 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = l5 + l6
	v21 = l2 + l3
	if l3 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F_my_strxfrm_pad_desc_and_reverse(m, v18+int32(4), l1, l2, v177, v21, v175, l7)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L12
	} else {
		goto L42
	}
L2:
	;
	v174 = l5
	v175 = l4
	v177 = l2
	v181 = v9
	goto L1
L3:
	;
	goto L4
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if v24 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v28 = l5
	v29 = l4
	v31 = l2
	v35 = v9
	goto L8
L6:
	;
	goto L7
L7:
	;
	v102 = l5
	v103 = l4
	v105 = l2
	v109 = v9
	goto L25
L8:
	;
	if base.Ui32(v20) <= base.Ui32(v28) {
		v174 = v28
		v175 = v29
		v177 = v31
		v181 = v35
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v174 = v95
	v175 = v97
	v177 = v91
	v181 = v94
	goto L1
L10:
	;
	if v29 == int32(0) {
		v174 = v28
		v175 = v29
		v177 = v31
		v181 = v35
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 88, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32, int32) int32)(m, l1, v28, v20)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return
L13:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	if int32(2) <= v45 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v97 = v29 - int32(1)
	if base.Ui32(v91) < base.Ui32(v21) {
		v28 = v95
		v29 = v97
		v31 = v91
		v35 = v94
		goto L8
	} else {
		goto L24
	}
L15:
	;
	v52 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1, 1))))
	if v52 < int32(0) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v24)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v85)
	v87 = int32(1)
	v91 = v31 + v87
	v94 = v35
	v95 = v28 + v87
	goto L14
L18:
	;
	v55 = int32(-130)
	goto L20
L19:
	;
	v55 = int32(-128)
	goto L20
L20:
	;
	v58 = int32(1)
	v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v52&int32(255)<<(uint(v58)%32)+v47*int32(380)+int32(15475060))), 0, 2))))
	v70 = int32(base.Ui32(v66-int32(32512)) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v70)
	v73 = v31 + v58
	if base.Ui32(v73) < base.Ui32(v21) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))) = uint8(v66)
	v76 = int32(2)
	v91 = v31 + v76
	v94 = v35
	v95 = v28 + v76
	goto L14
L22:
	;
	goto L23
L23:
	;
	v80 = int32(2)
	v91 = v73
	v94 = v35 | v80
	v95 = v28 + v80
	goto L14
L24:
	;
	goto L9
L25:
	;
	if base.Ui32(v20) <= base.Ui32(v102) {
		v174 = v102
		v175 = v103
		v177 = v105
		v181 = v109
		goto L1
	} else {
		goto L27
	}
L26:
	;
	v174 = v167
	v175 = v169
	v177 = v163
	v181 = v166
	goto L1
L27:
	;
	if v103 == int32(0) {
		v174 = v102
		v175 = v103
		v177 = v105
		v181 = v109
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 88, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32, int32, int32) int32)(m, l1, v102, v20)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L12
	} else {
		goto L29
	}
L29:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	if v119 <= int32(1) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v169 = v103 - int32(1)
	if base.Ui32(v163) < base.Ui32(v21) {
		v102 = v167
		v103 = v169
		v105 = v163
		v109 = v166
		goto L25
	} else {
		goto L41
	}
L31:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v121)
	v125 = int32(1)
	v163 = v105 + v125
	v166 = v109
	v167 = v102 + v125
	goto L30
L32:
	;
	goto L33
L33:
	;
	v131 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 1, 1))))
	if v131 < int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v134 = int32(-130)
	goto L36
L35:
	;
	v134 = int32(-128)
	goto L36
L36:
	;
	v137 = int32(1)
	v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v131&int32(255)<<(uint(v137)%32)+v121*int32(380)+int32(15475060))), 0, 2))))
	v149 = int32(base.Ui32(v145-int32(32512)) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v149)
	v152 = v105 + v137
	if base.Ui32(v21) <= base.Ui32(v152) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v163 = v160
	v166 = v159
	v167 = v102 + int32(2)
	goto L30
L38:
	;
	v159 = v109 | int32(2)
	v160 = v152
	goto L37
L39:
	;
	goto L40
L40:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v145)
	v159 = v109
	v160 = v105 + int32(2)
	goto L37
L41:
	;
	goto L26
L42:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v174 - l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v191
	if base.Ui32(v174) < base.Ui32(v20) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v198 = int32(2)
	goto L45
L44:
	;
	v198 = int32(0)
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v190 | (v198 | v181)
	m.G0 = v18 + int32(16)
	return
}
func F_my_strnxfrm_gbk_chinese_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v270 int32
	_ = v270
	var v271, v271__h uint64
	_, _ = v271, v271__h
	var v272, v272__h uint64
	_, _ = v272, v272__h
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v287 int32
	_ = v287
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v366, v366__h uint64
	_, _ = v366, v366__h
	var v368, v368__h uint64
	_, _ = v368, v368__h
	var v369, v369__h uint64
	_, _ = v369, v369__h
	var v370, v370__h uint64
	_, _ = v370, v370__h
	var v374, v374__h uint64
	_, _ = v374, v374__h
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v458 int32
	_ = v458
	v9 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = l5 + l6
	v21 = l2 + l3
	if l3 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v187 = v18 + int32(4)
	v188 = int32(0)
	if v175 == v188 {
		v211 = v177
		v214 = v188
		goto L43
	} else {
		goto L44
	}
L2:
	;
	v174 = l5
	v175 = l4
	v177 = l2
	v181 = v9
	goto L1
L3:
	;
	goto L4
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if v24 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v28 = l5
	v29 = l4
	v31 = l2
	v35 = v9
	goto L8
L6:
	;
	goto L7
L7:
	;
	v102 = l5
	v103 = l4
	v105 = l2
	v109 = v9
	goto L25
L8:
	;
	if base.Ui32(v20) <= base.Ui32(v28) {
		v174 = v28
		v175 = v29
		v177 = v31
		v181 = v35
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v174 = v95
	v175 = v97
	v177 = v91
	v181 = v94
	goto L1
L10:
	;
	if v29 == int32(0) {
		v174 = v28
		v175 = v29
		v177 = v31
		v181 = v35
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 88, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32, int32) int32)(m, l1, v28, v20)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return
L13:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	if int32(2) <= v45 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v97 = v29 - int32(1)
	if base.Ui32(v91) < base.Ui32(v21) {
		v28 = v95
		v29 = v97
		v31 = v91
		v35 = v94
		goto L8
	} else {
		goto L24
	}
L15:
	;
	v52 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1, 1))))
	if v52 < int32(0) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v24)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v85)
	v87 = int32(1)
	v91 = v31 + v87
	v94 = v35
	v95 = v28 + v87
	goto L14
L18:
	;
	v55 = int32(-130)
	goto L20
L19:
	;
	v55 = int32(-128)
	goto L20
L20:
	;
	v58 = int32(1)
	v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v52&int32(255)<<(uint(v58)%32)+v47*int32(380)+int32(15475060))), 0, 2))))
	v70 = int32(base.Ui32(v66-int32(32512)) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v70)
	v73 = v31 + v58
	if base.Ui32(v73) < base.Ui32(v21) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))) = uint8(v66)
	v76 = int32(2)
	v91 = v31 + v76
	v94 = v35
	v95 = v28 + v76
	goto L14
L22:
	;
	goto L23
L23:
	;
	v80 = int32(2)
	v91 = v73
	v94 = v35 | v80
	v95 = v28 + v80
	goto L14
L24:
	;
	goto L9
L25:
	;
	if base.Ui32(v20) <= base.Ui32(v102) {
		v174 = v102
		v175 = v103
		v177 = v105
		v181 = v109
		goto L1
	} else {
		goto L27
	}
L26:
	;
	v174 = v167
	v175 = v169
	v177 = v163
	v181 = v166
	goto L1
L27:
	;
	if v103 == int32(0) {
		v174 = v102
		v175 = v103
		v177 = v105
		v181 = v109
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 88, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32, int32, int32) int32)(m, l1, v102, v20)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L12
	} else {
		goto L29
	}
L29:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	if v119 <= int32(1) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v169 = v103 - int32(1)
	if base.Ui32(v163) < base.Ui32(v21) {
		v102 = v167
		v103 = v169
		v105 = v163
		v109 = v166
		goto L25
	} else {
		goto L41
	}
L31:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v121)
	v125 = int32(1)
	v163 = v105 + v125
	v166 = v109
	v167 = v102 + v125
	goto L30
L32:
	;
	goto L33
L33:
	;
	v131 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 1, 1))))
	if v131 < int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v134 = int32(-130)
	goto L36
L35:
	;
	v134 = int32(-128)
	goto L36
L36:
	;
	v137 = int32(1)
	v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v131&int32(255)<<(uint(v137)%32)+v121*int32(380)+int32(15475060))), 0, 2))))
	v149 = int32(base.Ui32(v145-int32(32512)) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v149)
	v152 = v105 + v137
	if base.Ui32(v21) <= base.Ui32(v152) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v163 = v160
	v166 = v159
	v167 = v102 + int32(2)
	goto L30
L38:
	;
	v159 = v109 | int32(2)
	v160 = v152
	goto L37
L39:
	;
	goto L40
L40:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v145)
	v159 = v109
	v160 = v105 + int32(2)
	goto L37
L41:
	;
	goto L26
L42:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v174 - l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v451
	if base.Ui32(v174) < base.Ui32(v20) {
		goto L100
	} else {
		goto L101
	}
L43:
	;
	v216 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L54
	} else {
		goto L55
	}
L44:
	;
	if l7&int32(64) == int32(0) {
		v211 = v177
		v214 = v188
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v201 = v21 - v177
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v203 = v202 * v175
	v204 = base.B2i32(base.Ui32(v201) < base.Ui32(v203))
	if base.Ui32(v201) < base.Ui32(v203) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v205 = v201
	goto L48
L47:
	;
	v205 = v203
	goto L48
L48:
	;
	if v205 == int32(0) {
		v211 = v177
		v214 = v204
		goto L43
	} else {
		goto L49
	}
L49:
	;
	if v205 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	base.MemoryFill(m, v177, int32(0), v205)
	goto L52
L51:
	;
	goto L52
L52:
	;
	v211 = v177 + v205
	v214 = v204
	goto L43
L53:
	;
	if l7&int32(128) == int32(0) {
		v443 = v211
		goto L94
	} else {
		goto L95
	}
L54:
	;
	if v216 != 0 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L56
L56:
	;
	if v216 == int32(0) {
		goto L53
	} else {
		goto L75
	}
L57:
	;
	v220 = v211 - int32(1)
	if base.Ui32(v220) < base.Ui32(l2) {
		goto L53
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(v211) <= base.Ui32(l2) {
		goto L53
	} else {
		goto L64
	}
L60:
	;
	v227 = l2
	v229 = v220
	goto L61
L61:
	;
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 1))))
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))))
	v238 = int32(-1)
	v239 = v237 ^ v238
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 1))) = uint8(v239)
	v242 = v236 ^ v238
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))) = uint8(v242)
	v244 = int32(1)
	v245 = v227 + v244
	v247 = v229 - v244
	if base.Ui32(v245) <= base.Ui32(v247) {
		v227 = v245
		v229 = v247
		goto L61
	} else {
		goto L63
	}
L62:
	;
	goto L53
L63:
	;
	goto L62
L64:
	;
	v250 = v211 - l2
	if base.Ui32(int32(16)) <= base.Ui32(v250) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v254 = v250 & int32(-16)
	v257 = v254
	v261 = l2
	goto L68
L66:
	;
	v287 = l2
	goto L67
L67:
	;
	v301 = v287
	goto L72
L68:
	;
	v270 = int32(0)
	base.Simd_p_fx3(m, v261)
	v275 = int32(16)
	v278 = v257 - v275
	if v278 != 0 {
		v257 = v278
		v261 = v261 + v275
		goto L68
	} else {
		goto L70
	}
L69:
	;
	if v250 == v254 {
		goto L53
	} else {
		goto L71
	}
L70:
	;
	goto L69
L71:
	;
	v287 = l2 + v254
	goto L67
L72:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))))
	v310 = v308 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))) = uint8(v310)
	v313 = v301 + int32(1)
	if v313 != v211 {
		v301 = v313
		goto L72
	} else {
		goto L74
	}
L73:
	;
	goto L53
L74:
	;
	goto L73
L75:
	;
	v318 = v211 - int32(1)
	if base.Ui32(v318) <= base.Ui32(l2) {
		goto L53
	} else {
		goto L76
	}
L76:
	;
	v323 = v211 - int32(2)
	v325 = l2 + int32(1)
	if base.Ui32(v325) < base.Ui32(v323) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v403 = v389
	v405 = v391
	goto L91
L78:
	;
	v327 = v323
	goto L80
L79:
	;
	v327 = v325
	goto L80
L80:
	;
	v328 = l2 ^ int32(-1) + v327
	v330 = base.B2i32(v328 != int32(0))
	v332 = int32(1)
	v334 = int32(base.Ui32(v328-v330)>>(uint(v332)%32)) + v330
	v336 = v334 + v332
	if base.Ui32(v336) < base.Ui32(int32(32)) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v389 = l2
	v391 = v318
	goto L77
L82:
	;
	goto L83
L83:
	;
	if base.Ui32(v211) <= base.Ui32(l2) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v348 = v336 & int32(-16)
	v352 = v211 - int32(16)
	v359 = l2
	v360 = v348
	goto L87
L85:
	;
	if base.Ui32(v334+v325) <= base.Ui32(v211+(v334^int32(-1))) {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v389 = l2
	v391 = v318
	goto L77
L87:
	;
	v365 = int32(0)
	v369, v369__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v352, v359, v369, v369__h)
	v377 = int32(16)
	v382 = v360 - v377
	if v382 != 0 {
		v352 = v352 - v377
		v359 = v359 + v377
		v360 = v382
		goto L87
	} else {
		goto L89
	}
L88:
	;
	if v348 == v336 {
		goto L53
	} else {
		goto L90
	}
L89:
	;
	goto L88
L90:
	;
	v389 = l2 + v348
	v391 = v318 - v348
	goto L77
L91:
	;
	v412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))) = uint8(v413)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 1))) = uint8(v412)
	v416 = int32(1)
	v417 = v403 + v416
	v419 = v405 - v416
	if base.Ui32(v417) < base.Ui32(v419) {
		v403 = v417
		v405 = v419
		goto L91
	} else {
		goto L93
	}
L92:
	;
	goto L53
L93:
	;
	goto L92
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 4))) = v214
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v443 - l2
	goto L42
L95:
	;
	if base.Ui32(v21) <= base.Ui32(v211) {
		v443 = v211
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v440 = v21 - v211
	if v440 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	base.MemoryFill(m, v211, int32(0), v440)
	goto L99
L98:
	;
	goto L99
L99:
	;
	v443 = v21
	goto L94
L100:
	;
	v458 = int32(2)
	goto L102
L101:
	;
	v458 = int32(0)
	goto L102
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v450 | (v458 | v181)
	m.G0 = v18 + int32(16)
	return
}
func F_my_strnxfrm_internal_utf8mb3_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v174 int32
	_ = v174
	v7 = int32(0)
	if base.Ui32(l2) <= base.Ui32(l1) {
		v161 = l4
		v162 = l1
		v165 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v161 - l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162 - l1
	if base.Ui32(v161) < base.Ui32(l5) {
		goto L40
	} else {
		goto L41
	}
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v22 = v15
	v23 = l4
	v24 = l1
	v27 = v7
	goto L3
L3:
	;
	if v22 == int32(0) {
		v161 = v23
		v162 = v24
		v165 = v27
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v161 = v143
	v162 = v147
	v165 = v152
	goto L1
L5:
	;
	if base.Ui32(l5) <= base.Ui32(v23) {
		v161 = v23
		v162 = v24
		v165 = v27
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	v34 = v32 & int32(255)
	if int32(0) <= v32 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v150 = v148 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v150
	v152 = v144 | v27
	if base.Ui32(v147) < base.Ui32(l2) {
		v22 = v150
		v23 = v143
		v24 = v147
		v27 = v152
		goto L3
	} else {
		goto L39
	}
L8:
	;
	v143 = v136
	v144 = v137
	v147 = v24 + int32(2)
	goto L7
L9:
	;
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34<<(uint(int32(1))%32))), 8966560, 2))))
	v41 = int32(base.Ui32(v39) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v41)
	v43 = int32(2)
	if l2-v24 < v43 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	if base.Ui32(v32) < base.Ui32(int32(-62)) {
		v161 = v23
		v162 = v24
		v165 = v27
		goto L1
	} else {
		goto L18
	}
L12:
	;
	v48 = v43
	goto L14
L13:
	;
	v48 = int32(0)
	goto L14
L14:
	;
	v49 = int32(1)
	v50 = v23 + v49
	v52 = v24 + v49
	if base.Ui32(l2) <= base.Ui32(v52) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v143 = v50
	v144 = v48
	v147 = v52
	goto L7
L16:
	;
	goto L17
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))) = uint8(v39)
	v136 = v50
	v137 = v48
	goto L8
L18:
	;
	if base.Ui32(v32) <= base.Ui32(int32(-33)) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v108 = v107 + v23
	v110 = int32(base.Ui32(v104) >> (uint(int32(8)) % 32))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110<<(uint(int32(2))%32))), 18129440, 4)))
	if v113 != 0 {
		goto L30
	} else {
		goto L31
	}
L20:
	;
	if base.Ui32(l5) < base.Ui32(v23+int32(2)) {
		v161 = v23
		v162 = v24
		v165 = v27
		goto L1
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v32) {
		v161 = v23
		v162 = v24
		v165 = v27
		goto L1
	} else {
		goto L25
	}
L23:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
	v66 = (v62 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v66) {
		v161 = v23
		v162 = v24
		v165 = v27
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v104 = v34<<(uint(int32(6))%32)&int32(1984) | v66
	v107 = int32(2)
	goto L19
L25:
	;
	if base.Ui32(l5) < base.Ui32(v23+int32(3)) {
		v161 = v23
		v162 = v24
		v165 = v27
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v80 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
	if int32(-65) < v80 {
		v161 = v23
		v162 = v24
		v165 = v27
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v83 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2, 1))))
	if int32(-65) < v83 {
		v161 = v23
		v162 = v24
		v165 = v27
		goto L1
	} else {
		goto L28
	}
L28:
	;
	if base.B2i32(v32 == int32(-32))&base.B2i32(base.Ui32(v80) < base.Ui32(int32(-96))) != 0 {
		v161 = v23
		v162 = v24
		v165 = v27
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v91 = int32(63)
	v104 = v83&v91 | (v34<<(uint(int32(12))%32)&int32(61440) | v80&v91<<(uint(int32(6))%32))
	v107 = int32(3)
	goto L19
L30:
	;
	v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v104&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v122 = v119
	v123 = int32(base.Ui32(v119) >> (uint(int32(8)) % 32))
	goto L32
L31:
	;
	v122 = v104
	v123 = v110
	goto L32
L32:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v123)
	v125 = int32(2)
	if l2-v24 < v125 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v130 = v125
	goto L35
L34:
	;
	v130 = int32(0)
	goto L35
L35:
	;
	v132 = v24 + int32(1)
	if base.Ui32(l2) <= base.Ui32(v132) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v143 = v108
	v144 = v130
	v147 = v132
	goto L7
L37:
	;
	goto L38
L38:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))) = uint8(v122)
	v136 = v108
	v137 = v130
	goto L8
L39:
	;
	goto L4
L40:
	;
	v174 = int32(2)
	goto L42
L41:
	;
	v174 = int32(0)
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v174 | v165
	return
}
