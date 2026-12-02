package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_i2d_ASN1_UTF8STRING(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	v7 = int32(-1)
	if l0 == int32(0) {
		v169 = v7
		return v169
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
		if v10 == int32(0) {
			v169 = v7
			return v169
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			if v13 == int32(0) {
				v169 = v7
				return v169
			} else {
				if base.Ui32(v13) < base.Ui32(int32(128)) {
					v73 = int32(1)
				} else {
					if base.Ui32(int32(16777215)) < base.Ui32(v13) {
						v47 = int32(4)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v13) {
							v47 = int32(3)
						} else {
							if base.Ui32(v13) < base.Ui32(int32(256)) {
								v46 = int32(1)
							} else {
								v46 = int32(2)
							}
							v47 = v46
						}
					}
					v73 = v47 + int32(1)
				}
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
				v81 = v73 + int32(1) + v80
				if l1 != 0 {
					v82 = int32(12)
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v83 != 0 {
						v91 = v83
						v92 = v80
						v93 = int32(0)
						if v91 == v93 {
							v97 = int32(1)
							if base.Ui32(v92) < base.Ui32(int32(128)) {
								v148 = v97
							} else {
								v109 = v97
								v110 = v93
								if base.Ui32(int32(16777215)) < base.Ui32(v92) {
									v122 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v92) {
										v122 = int32(3)
									} else {
										if base.Ui32(v92) < base.Ui32(int32(256)) {
											v121 = int32(1)
										} else {
											v121 = int32(2)
										}
										v122 = v121
									}
								}
								if v91 != 0 {
									v124 = v122 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v124)
									v126 = v109
									v129 = v122
									for {
										v132 = int32(255)
										v138 = int32(base.Ui32(v92) >> (uint(v129&v132<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v110)), 0, 1))) = uint8(v138)
										v140 = int32(1)
										v141 = v126 + v140
										v143 = v129 - v140
										if v143&v132 != 0 {
											v126 = v141
											v129 = v143
											continue
										} else {
											break
										}
										break
									}
									v148 = v141
								} else {
									v148 = v122 + int32(1)
								}
							}
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v82)
							v101 = int32(1)
							v103 = v91 + v101
							if base.Ui32(int32(127)) < base.Ui32(v92) {
								v109 = v101
								v110 = v103
								if base.Ui32(int32(16777215)) < base.Ui32(v92) {
									v122 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v92) {
										v122 = int32(3)
									} else {
										if base.Ui32(v92) < base.Ui32(int32(256)) {
											v121 = int32(1)
										} else {
											v121 = int32(2)
										}
										v122 = v121
									}
								}
								if v91 != 0 {
									v124 = v122 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v124)
									v126 = v109
									v129 = v122
									for {
										v132 = int32(255)
										v138 = int32(base.Ui32(v92) >> (uint(v129&v132<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v110)), 0, 1))) = uint8(v138)
										v140 = int32(1)
										v141 = v126 + v140
										v143 = v129 - v140
										if v143&v132 != 0 {
											v126 = v141
											v129 = v143
											continue
										} else {
											break
										}
										break
									}
									v148 = v141
								} else {
									v148 = v122 + int32(1)
								}
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v92)
								v148 = v101
							}
						}
						v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
						if v155 != 0 {
							v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
							base.MemoryCopy(m, v148+int32(1)+v91, v157, v155)
						} else {
						}
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v159 != 0 {
							v161 = v159 + v81
						} else {
							v161 = v91
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v161
						v169 = v81
						return v169
					} else {
						v84 = F_wolfSSL_Malloc(m, v81)
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							return int32(0)
						} else {
							if v84 == int32(0) {
								v169 = v7
							} else {
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
								v91 = v84
								v92 = v90
								v93 = int32(0)
								if v91 == v93 {
									v97 = int32(1)
									if base.Ui32(v92) < base.Ui32(int32(128)) {
										v148 = v97
									} else {
										v109 = v97
										v110 = v93
										if base.Ui32(int32(16777215)) < base.Ui32(v92) {
											v122 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v92) {
												v122 = int32(3)
											} else {
												if base.Ui32(v92) < base.Ui32(int32(256)) {
													v121 = int32(1)
												} else {
													v121 = int32(2)
												}
												v122 = v121
											}
										}
										if v91 != 0 {
											v124 = v122 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v124)
											v126 = v109
											v129 = v122
											for {
												v132 = int32(255)
												v138 = int32(base.Ui32(v92) >> (uint(v129&v132<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v110)), 0, 1))) = uint8(v138)
												v140 = int32(1)
												v141 = v126 + v140
												v143 = v129 - v140
												if v143&v132 != 0 {
													v126 = v141
													v129 = v143
													continue
												} else {
													break
												}
												break
											}
											v148 = v141
										} else {
											v148 = v122 + int32(1)
										}
									}
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v82)
									v101 = int32(1)
									v103 = v91 + v101
									if base.Ui32(int32(127)) < base.Ui32(v92) {
										v109 = v101
										v110 = v103
										if base.Ui32(int32(16777215)) < base.Ui32(v92) {
											v122 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v92) {
												v122 = int32(3)
											} else {
												if base.Ui32(v92) < base.Ui32(int32(256)) {
													v121 = int32(1)
												} else {
													v121 = int32(2)
												}
												v122 = v121
											}
										}
										if v91 != 0 {
											v124 = v122 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v124)
											v126 = v109
											v129 = v122
											for {
												v132 = int32(255)
												v138 = int32(base.Ui32(v92) >> (uint(v129&v132<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v110)), 0, 1))) = uint8(v138)
												v140 = int32(1)
												v141 = v126 + v140
												v143 = v129 - v140
												if v143&v132 != 0 {
													v126 = v141
													v129 = v143
													continue
												} else {
													break
												}
												break
											}
											v148 = v141
										} else {
											v148 = v122 + int32(1)
										}
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v92)
										v148 = v101
									}
								}
								v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
								if v155 != 0 {
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
									base.MemoryCopy(m, v148+int32(1)+v91, v157, v155)
								} else {
								}
								v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v159 != 0 {
									v161 = v159 + v81
								} else {
									v161 = v91
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v161
								v169 = v81
							}
							return v169
						}
					}
				} else {
					v169 = v81
					return v169
				}
			}
		}
	}
}
func F_wolfSSL_i2d_ECDSA_SIG(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241, v241__h uint64
	_, _ = v241, v241__h
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v257 int32
	_ = v257
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 == v3 {
		v294 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return v294
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v17 = int32(0)
	if v16 == v17 {
		v40 = v17
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v44 = int32(0)
	if v43 == v44 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	goto L3
L5:
	;
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))))
	if v21 == int32(0) {
		v40 = v17
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v21<<(uint(int32(2))%32)+int32(4))), 0, 4)))
	v30 = v29
	goto L7
L7:
	;
	if base.Ui32(int32(255)) < base.Ui32(v30) {
		v30 = int32(base.Ui32(v30) >> (uint(int32(8)) % 32))
		goto L7
	} else {
		goto L9
	}
L8:
	;
	v40 = int32(base.Ui32(v30) >> (uint(int32(7)) % 32))
	goto L4
L9:
	;
	goto L8
L10:
	;
	v105 = v40 + v104
	if base.Ui32(v105) < base.Ui32(int32(256)) {
		goto L30
	} else {
		goto L31
	}
L11:
	;
	v104 = int32(0)
	goto L10
L12:
	;
	goto L13
L13:
	;
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 2))))
	if v50 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v104 = (v94 + int32(7)) >> (uint(int32(3)) % 32)
	goto L10
L15:
	;
	v94 = v44
	goto L14
L16:
	;
	goto L17
L17:
	;
	v62 = v50<<(uint(int32(2))%32) + v43 + int32(4)
	v64 = v50 << (uint(int32(5)) % 32)
	v65 = v50 + int32(1)
	goto L19
L18:
	;
	if base.Ui32(v66) <= base.Ui32(int32(65535)) {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v66 != 0 {
		goto L18
	} else {
		goto L21
	}
L20:
	;
	v94 = int32(0)
	goto L14
L21:
	;
	v72 = v65 - int32(1)
	if int32(2) <= v72 {
		v62 = v62 - int32(4)
		v64 = v64 - int32(32)
		v65 = v72
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v94 = v64 - base.I32_clz(v66)
	goto L14
L24:
	;
	goto L25
L25:
	;
	if v66 < int32(0) {
		v94 = v64
		goto L14
	} else {
		goto L26
	}
L26:
	;
	v83 = v66
	v84 = v64
	goto L27
L27:
	;
	v86 = int32(1)
	v87 = v84 - v86
	v89 = v83 << (uint(v86) % 32)
	if int32(0) <= v89 {
		v83 = v89
		v84 = v87
		goto L27
	} else {
		goto L29
	}
L28:
	;
	v94 = v87
	goto L14
L29:
	;
	goto L28
L30:
	;
	v111 = int32(3)
	goto L32
L31:
	;
	v111 = int32(4)
	goto L32
L32:
	;
	if base.Ui32(v105) < base.Ui32(int32(128)) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v114 = int32(2)
	goto L35
L34:
	;
	v114 = v111
	goto L35
L35:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4)))
	v118 = int32(0)
	if v117 == v118 {
		v141 = v118
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
	v145 = int32(0)
	if v144 == v145 {
		goto L44
	} else {
		goto L45
	}
L37:
	;
	goto L36
L38:
	;
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 2))))
	if v122 == int32(0) {
		v141 = v118
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v122<<(uint(int32(2))%32)+int32(4))), 0, 4)))
	v131 = v130
	goto L40
L40:
	;
	if base.Ui32(int32(255)) < base.Ui32(v131) {
		v131 = int32(base.Ui32(v131) >> (uint(int32(8)) % 32))
		goto L40
	} else {
		goto L42
	}
L41:
	;
	v141 = int32(base.Ui32(v131) >> (uint(int32(7)) % 32))
	goto L37
L42:
	;
	goto L41
L43:
	;
	v206 = v141 + v205
	if base.Ui32(v206) < base.Ui32(int32(256)) {
		goto L63
	} else {
		goto L64
	}
L44:
	;
	v205 = int32(0)
	goto L43
L45:
	;
	goto L46
L46:
	;
	v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 2))))
	if v151 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v205 = (v195 + int32(7)) >> (uint(int32(3)) % 32)
	goto L43
L48:
	;
	v195 = v145
	goto L47
L49:
	;
	goto L50
L50:
	;
	v163 = v151<<(uint(int32(2))%32) + v144 + int32(4)
	v165 = v151 << (uint(int32(5)) % 32)
	v166 = v151 + int32(1)
	goto L52
L51:
	;
	if base.Ui32(v167) <= base.Ui32(int32(65535)) {
		goto L56
	} else {
		goto L57
	}
L52:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	if v167 != 0 {
		goto L51
	} else {
		goto L54
	}
L53:
	;
	v195 = int32(0)
	goto L47
L54:
	;
	v173 = v166 - int32(1)
	if int32(2) <= v173 {
		v163 = v163 - int32(4)
		v165 = v165 - int32(32)
		v166 = v173
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	v195 = v165 - base.I32_clz(v167)
	goto L47
L57:
	;
	goto L58
L58:
	;
	if v167 < int32(0) {
		v195 = v165
		goto L47
	} else {
		goto L59
	}
L59:
	;
	v184 = v167
	v185 = v165
	goto L60
L60:
	;
	v187 = int32(1)
	v188 = v185 - v187
	v190 = v184 << (uint(v187) % 32)
	if int32(0) <= v190 {
		v184 = v190
		v185 = v188
		goto L60
	} else {
		goto L62
	}
L61:
	;
	v195 = v188
	goto L47
L62:
	;
	goto L61
L63:
	;
	v213 = int32(2)
	goto L65
L64:
	;
	v213 = int32(3)
	goto L65
L65:
	;
	if base.Ui32(v206) < base.Ui32(int32(128)) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v216 = int32(1)
	goto L68
L67:
	;
	v216 = v213
	goto L68
L68:
	;
	v219 = v105 + v114 + v206 + v216 + int32(1)
	if base.Ui32(v219) < base.Ui32(int32(256)) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v222 = int32(3)
	goto L71
L70:
	;
	v222 = int32(4)
	goto L71
L71:
	;
	if base.Ui32(v219) < base.Ui32(int32(128)) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v225 = int32(2)
	goto L74
L73:
	;
	v225 = v222
	goto L74
L74:
	;
	v226 = v225 + v219
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v226
	if l1 == int32(0) {
		v294 = v226
		goto L1
	} else {
		goto L75
	}
L75:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v230 == int32(0) {
		v294 = v226
		goto L1
	} else {
		goto L76
	}
L76:
	;
	v233 = int32(0)
	v234 = int32(12)
	v235 = v8 + v234
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 4, 4)))
	v241, v241__h = 0x0, 0x0
	v242 = m.G0
	v244 = v242 - int32(80)
	m.G0 = v244
	base.Simd_p_v128_store(m, v244, int32(40), v241, v241__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 72, 4))) = v233
	base.Simd_p_v128_store(m, v244, int32(56), v241, v241__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 8))) = int64(0)
	base.Simd_p_v128_store(m, v244, int32(24), v241, v241__h)
	v257 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 52, 1))) = uint8(v257)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 44, 4))) = v237
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 72, 1))) = uint8(v257)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 64, 4))) = v239
	v269 = F_SizeASN_Items(m, int32(15940024), v244+int32(16), int32(3), v244+v234)
	mBase = m.M
	if v269 != 0 {
		v285 = v269
		goto L78
	} else {
		goto L79
	}
L77:
	;
	if v285 != 0 {
		v294 = v233
		goto L1
	} else {
		goto L87
	}
L78:
	;
	m.G0 = v244 + int32(80)
	goto L77
L79:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 12, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	if base.Ui32(v271) < base.Ui32(v270) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v285 = int32(-132)
	goto L78
L81:
	;
	goto L82
L82:
	;
	v278 = F_SetASN_Items(m, int32(15940024), v244+int32(16), int32(3), v230)
	mBase = m.M
	if v278 < int32(0) {
		v285 = v278
		goto L78
	} else {
		goto L83
	}
L83:
	;
	if v278 != v270 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v285 = int32(-192)
	goto L78
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4))) = v270
	v285 = int32(0)
	goto L78
L87:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v290 + v291
	v294 = v290
	goto L1
}
func F_wolfSSL_i2d_X509_NAME(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v413 int32
	_ = v413
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(2320)
	m.G0 = v12
	if l0 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(2320)
	return v413
L2:
	;
	v413 = int32(-173)
	goto L1
L3:
	;
	goto L4
L4:
	;
	base.MemoryFill(m, v12, int32(0), int32(2304))
	v22 = l0 + int32(608)
	v27 = v3
	v29 = v3
	goto L5
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if int32(0) < v31 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v102 = v12 + int32(2314)
	v103 = int32(0)
	if v102 == v103 {
		goto L47
	} else {
		goto L48
	}
L7:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22-int32(8))), 0, 4)))
	if v36 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v93 = v29
	goto L9
L9:
	;
	v98 = v27 + int32(144)
	if v98 != int32(2304) {
		v22 = v22 + int32(20)
		v27 = v98
		v29 = v93
		goto L5
	} else {
		goto L43
	}
L10:
	;
	v413 = int32(-1)
	goto L1
L11:
	;
	goto L12
L12:
	;
	v40 = int32(19)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 68, 4)))
	if v43 == int32(4097) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v46 = v40
	goto L15
L14:
	;
	v46 = int32(12)
	goto L15
L15:
	;
	if v43 == int32(19) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v49 = v40
	goto L18
L17:
	;
	v49 = v46
	goto L18
L18:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 76, 4)))
	v52 = int32(4)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22-v52)), 0, 4)))
	switch v54 - v52 {
	case 0:
		goto L36
	case 1:
		goto L27
	case 2:
		goto L35
	case 3:
		goto L34
	case 4:
		goto L33
	case 5:
		goto L32
	case 6:
		goto L31
	case 7:
		goto L30
	case 8, 9, 12, 14, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 45:
		goto L20
	case 10:
		v76 = int32(3)
		goto L19
	case 11:
		goto L25
	case 13:
		goto L23
	case 21:
		goto L24
	case 44:
		goto L29
	case 46:
		goto L28
	default:
		goto L37
	}
L19:
	;
	v82 = F_EncodeName(m, v12+v27, v50, v49&int32(255), v76, int32(22))
	mBase = m.M
	goto L38
L20:
	;
	v76 = int32(255)
	goto L19
L21:
	;
	v76 = int32(19)
	goto L19
L22:
	;
	v76 = int32(20)
	goto L19
L23:
	;
	v76 = int32(17)
	goto L19
L24:
	;
	v76 = int32(25)
	goto L19
L25:
	;
	v76 = int32(15)
	goto L19
L26:
	;
	v76 = int32(18)
	goto L19
L27:
	;
	v76 = int32(5)
	goto L19
L28:
	;
	v76 = int32(151)
	goto L19
L29:
	;
	v76 = int32(152)
	goto L19
L30:
	;
	v76 = int32(11)
	goto L19
L31:
	;
	v76 = int32(10)
	goto L19
L32:
	;
	v76 = int32(9)
	goto L19
L33:
	;
	v76 = int32(8)
	goto L19
L34:
	;
	v76 = int32(7)
	goto L19
L35:
	;
	v76 = int32(6)
	goto L19
L36:
	;
	v76 = int32(4)
	goto L19
L37:
	;
	switch v54 - int32(458) {
	case 0:
		goto L26
	default:
		goto L20
	case 2:
		goto L22
	case 4:
		goto L21
	}
L38:
	;
	if v82 < int32(0) {
		v413 = int32(-1)
		goto L1
	} else {
		goto L39
	}
L39:
	;
	v85 = int32(0)
	if v85 <= v82 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v88 = v82
	goto L42
L41:
	;
	v88 = v85
	goto L42
L42:
	;
	v93 = v88 + v29
	goto L9
L43:
	;
	goto L6
L44:
	;
	v165 = v160 + int32(1) + v93
	if int32(360) < v165 {
		goto L64
	} else {
		goto L65
	}
L45:
	;
	goto L44
L46:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v93) {
		v132 = int32(4)
		goto L52
	} else {
		goto L53
	}
L47:
	;
	v108 = int32(1)
	if base.Ui32(v93) < base.Ui32(int32(128)) {
		v160 = v108
		goto L45
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v111 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v111)
	v113 = int32(1)
	v115 = v12 + int32(2315)
	if base.Ui32(int32(127)) < base.Ui32(v93) {
		v119 = v113
		v120 = v115
		goto L46
	} else {
		goto L51
	}
L50:
	;
	v119 = v108
	v120 = v103
	goto L46
L51:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v93)
	v160 = v113
	goto L45
L52:
	;
	if v102 != 0 {
		goto L58
	} else {
		goto L59
	}
L53:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v93) {
		v132 = int32(3)
		goto L52
	} else {
		goto L54
	}
L54:
	;
	if base.Ui32(v93) < base.Ui32(int32(256)) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v131 = int32(1)
	goto L57
L56:
	;
	v131 = int32(2)
	goto L57
L57:
	;
	v132 = v131
	goto L52
L58:
	;
	v134 = v132 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))) = uint8(v134)
	v138 = v119
	v139 = v132
	goto L61
L59:
	;
	goto L60
L60:
	;
	v160 = v132 + int32(1)
	goto L45
L61:
	;
	v142 = int32(255)
	v148 = int32(base.Ui32(v93) >> (uint(v139&v142<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v120)), 0, 1))) = uint8(v148)
	v150 = int32(1)
	v151 = v138 + v150
	v153 = v139 - v150
	if v153&v142 != 0 {
		v138 = v151
		v139 = v153
		goto L61
	} else {
		goto L63
	}
L62:
	;
	v160 = v151
	goto L45
L63:
	;
	goto L62
L64:
	;
	v413 = int32(-132)
	goto L1
L65:
	;
	goto L66
L66:
	;
	if l1 == int32(0) {
		v413 = v165
		goto L1
	} else {
		goto L67
	}
L67:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v171 != 0 {
		v178 = v171
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v179 = int32(0)
	if v178 == v179 {
		goto L76
	} else {
		goto L77
	}
L69:
	;
	v172 = F_wolfSSL_Malloc(m, v165)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	return int32(0)
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v172
	if v172 != 0 {
		v178 = v172
		goto L68
	} else {
		goto L72
	}
L72:
	;
	v413 = int32(-125)
	goto L1
L73:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v241 != 0 {
		goto L93
	} else {
		goto L94
	}
L74:
	;
	v240 = v236 + int32(1)
	goto L73
L75:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v93) {
		v208 = int32(4)
		goto L81
	} else {
		goto L82
	}
L76:
	;
	v184 = int32(1)
	if base.Ui32(v93) < base.Ui32(int32(128)) {
		v236 = v184
		goto L74
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v187 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))) = uint8(v187)
	v189 = int32(1)
	v191 = v178 + v189
	if base.Ui32(int32(127)) < base.Ui32(v93) {
		v195 = v189
		v196 = v191
		goto L75
	} else {
		goto L80
	}
L79:
	;
	v195 = v184
	v196 = v179
	goto L75
L80:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))) = uint8(v93)
	v236 = v189
	goto L74
L81:
	;
	if v178 != 0 {
		goto L87
	} else {
		goto L88
	}
L82:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v93) {
		v208 = int32(3)
		goto L81
	} else {
		goto L83
	}
L83:
	;
	if base.Ui32(v93) < base.Ui32(int32(256)) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v207 = int32(1)
	goto L86
L85:
	;
	v207 = int32(2)
	goto L86
L86:
	;
	v208 = v207
	goto L81
L87:
	;
	v210 = v208 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))) = uint8(v210)
	v214 = v195
	v215 = v208
	goto L90
L88:
	;
	goto L89
L89:
	;
	v236 = v208 + int32(1)
	goto L74
L90:
	;
	v218 = int32(255)
	v224 = int32(base.Ui32(v93) >> (uint(v215&v218<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+v196)), 0, 1))) = uint8(v224)
	v226 = int32(1)
	v227 = v214 + v226
	v229 = v215 - v226
	if v229&v218 != 0 {
		v214 = v227
		v215 = v229
		goto L90
	} else {
		goto L92
	}
L91:
	;
	v236 = v227
	goto L74
L92:
	;
	goto L91
L93:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v242 != 0 {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	v249 = v240
	goto L95
L95:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 4)))
	if v250 != 0 {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	base.MemoryCopy(m, v178+v240, v12+int32(16), v242)
	goto L98
L97:
	;
	goto L98
L98:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v249 = v247 + v240
	goto L95
L99:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4)))
	if v251 != 0 {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	v258 = v249
	goto L101
L101:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 300, 4)))
	if v260 != 0 {
		goto L105
	} else {
		goto L106
	}
L102:
	;
	base.MemoryCopy(m, v249+v178, v12+int32(160), v251)
	goto L104
L103:
	;
	goto L104
L104:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4)))
	v258 = v256 + v249
	goto L101
L105:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 292, 4)))
	if v261 != 0 {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	v268 = v258
	goto L107
L107:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 444, 4)))
	if v270 != 0 {
		goto L111
	} else {
		goto L112
	}
L108:
	;
	base.MemoryCopy(m, v258+v178, v12+int32(304), v261)
	goto L110
L109:
	;
	goto L110
L110:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 292, 4)))
	v268 = v266 + v258
	goto L107
L111:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 436, 4)))
	if v271 != 0 {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	v278 = v268
	goto L113
L113:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 588, 4)))
	if v280 != 0 {
		goto L117
	} else {
		goto L118
	}
L114:
	;
	base.MemoryCopy(m, v268+v178, v12+int32(448), v271)
	goto L116
L115:
	;
	goto L116
L116:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 436, 4)))
	v278 = v276 + v268
	goto L113
L117:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 4)))
	if v281 != 0 {
		goto L120
	} else {
		goto L121
	}
L118:
	;
	v288 = v278
	goto L119
L119:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 732, 4)))
	if v290 != 0 {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	base.MemoryCopy(m, v278+v178, v12+int32(592), v281)
	goto L122
L121:
	;
	goto L122
L122:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 4)))
	v288 = v286 + v278
	goto L119
L123:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 724, 4)))
	if v291 != 0 {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	v298 = v288
	goto L125
L125:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 876, 4)))
	if v300 != 0 {
		goto L129
	} else {
		goto L130
	}
L126:
	;
	base.MemoryCopy(m, v288+v178, v12+int32(736), v291)
	goto L128
L127:
	;
	goto L128
L128:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 724, 4)))
	v298 = v296 + v288
	goto L125
L129:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 868, 4)))
	if v301 != 0 {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	v308 = v298
	goto L131
L131:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1020, 4)))
	if v310 != 0 {
		goto L135
	} else {
		goto L136
	}
L132:
	;
	base.MemoryCopy(m, v298+v178, v12+int32(880), v301)
	goto L134
L133:
	;
	goto L134
L134:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 868, 4)))
	v308 = v306 + v298
	goto L131
L135:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1012, 4)))
	if v311 != 0 {
		goto L138
	} else {
		goto L139
	}
L136:
	;
	v318 = v308
	goto L137
L137:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1164, 4)))
	if v320 != 0 {
		goto L141
	} else {
		goto L142
	}
L138:
	;
	base.MemoryCopy(m, v308+v178, v12+int32(1024), v311)
	goto L140
L139:
	;
	goto L140
L140:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1012, 4)))
	v318 = v316 + v308
	goto L137
L141:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1156, 4)))
	if v321 != 0 {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	v328 = v318
	goto L143
L143:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1308, 4)))
	if v330 != 0 {
		goto L147
	} else {
		goto L148
	}
L144:
	;
	base.MemoryCopy(m, v318+v178, v12+int32(1168), v321)
	goto L146
L145:
	;
	goto L146
L146:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1156, 4)))
	v328 = v326 + v318
	goto L143
L147:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1300, 4)))
	if v331 != 0 {
		goto L150
	} else {
		goto L151
	}
L148:
	;
	v338 = v328
	goto L149
L149:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1452, 4)))
	if v340 != 0 {
		goto L153
	} else {
		goto L154
	}
L150:
	;
	base.MemoryCopy(m, v328+v178, v12+int32(1312), v331)
	goto L152
L151:
	;
	goto L152
L152:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1300, 4)))
	v338 = v336 + v328
	goto L149
L153:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1444, 4)))
	if v341 != 0 {
		goto L156
	} else {
		goto L157
	}
L154:
	;
	v348 = v338
	goto L155
L155:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1596, 4)))
	if v350 != 0 {
		goto L159
	} else {
		goto L160
	}
L156:
	;
	base.MemoryCopy(m, v338+v178, v12+int32(1456), v341)
	goto L158
L157:
	;
	goto L158
L158:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1444, 4)))
	v348 = v346 + v338
	goto L155
L159:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1588, 4)))
	if v351 != 0 {
		goto L162
	} else {
		goto L163
	}
L160:
	;
	v358 = v348
	goto L161
L161:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1740, 4)))
	if v360 != 0 {
		goto L165
	} else {
		goto L166
	}
L162:
	;
	base.MemoryCopy(m, v348+v178, v12+int32(1600), v351)
	goto L164
L163:
	;
	goto L164
L164:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1588, 4)))
	v358 = v356 + v348
	goto L161
L165:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1732, 4)))
	if v361 != 0 {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	v368 = v358
	goto L167
L167:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1884, 4)))
	if v370 != 0 {
		goto L171
	} else {
		goto L172
	}
L168:
	;
	base.MemoryCopy(m, v358+v178, v12+int32(1744), v361)
	goto L170
L169:
	;
	goto L170
L170:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1732, 4)))
	v368 = v366 + v358
	goto L167
L171:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1876, 4)))
	if v371 != 0 {
		goto L174
	} else {
		goto L175
	}
L172:
	;
	v378 = v368
	goto L173
L173:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2028, 4)))
	if v380 != 0 {
		goto L177
	} else {
		goto L178
	}
L174:
	;
	base.MemoryCopy(m, v368+v178, v12+int32(1888), v371)
	goto L176
L175:
	;
	goto L176
L176:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1876, 4)))
	v378 = v376 + v368
	goto L173
L177:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2020, 4)))
	if v381 != 0 {
		goto L180
	} else {
		goto L181
	}
L178:
	;
	v388 = v378
	goto L179
L179:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2172, 4)))
	if v390 == int32(0) {
		goto L183
	} else {
		goto L184
	}
L180:
	;
	base.MemoryCopy(m, v378+v178, v12+int32(2032), v381)
	goto L182
L181:
	;
	goto L182
L182:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2020, 4)))
	v388 = v386 + v378
	goto L179
L183:
	;
	v401 = v93 + v240
	if v171 == int32(0) {
		v413 = v401
		goto L1
	} else {
		goto L186
	}
L184:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2164, 4)))
	if v393 == int32(0) {
		goto L183
	} else {
		goto L185
	}
L185:
	;
	base.MemoryCopy(m, v388+v178, v12+int32(2176), v393)
	goto L183
L186:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v404 + v401
	v413 = v401
	goto L1
}
func F_wolfSSL_i2d_X509_bio(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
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
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(8208)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8204, 4))) = int32(8192)
	if l0 == v3 {
		v29 = v3
		m.G0 = v7 + int32(8208)
		return v29
	} else {
		if l1 == int32(0) {
			v29 = v3
			m.G0 = v7 + int32(8208)
			return v29
		} else {
			v18 = F_wolfssl_x509_make_der(m, l1, v7, v7+int32(8204), int32(1))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				if v18 != int32(1) {
					v29 = v3
					m.G0 = v7 + int32(8208)
					return v29
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8204, 4)))
					v25 = F_wolfSSL_BIO_write(m, l0, v7, v24)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						v29 = base.B2i32(v25 == v24)
						m.G0 = v7 + int32(8208)
						return v29
					}
				}
			}
		}
	}
}
