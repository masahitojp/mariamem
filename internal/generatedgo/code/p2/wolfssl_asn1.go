package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ASN1_INTEGER_to_BN(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v199 int32
	_ = v199
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v3
	if l0 == v3 {
		v238 = v3
		m.G0 = v8 + int32(16)
		return v238
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
		if v17 != int32(2) {
			v238 = v3
			m.G0 = v8 + int32(16)
			return v238
		} else {
			v21 = v8 + int32(12)
			v23 = v8 + int32(8)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			v25 = int32(0)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v25
			v36 = int32(-132)
			v38 = v33 + int32(1)
			if base.Ui32(v24) < base.Ui32(v38) {
				v199 = v36
				v217 = v199
			} else {
				v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v33)), 0, 1))))
				v42 = base.I32_extend8_s(v41)
				if int32(0) <= v42 {
					v177 = v41
					v180 = v38
					if base.Ui32(v24) < base.Ui32(v177+v180) {
						v199 = int32(-132)
						v217 = v199
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v180
						if v177 == int32(0) {
							v217 = int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v177
							v199 = v177
							v217 = v199
						}
					}
				} else {
					v46 = v41 & int32(127)
					if v42 != int32(-128) {
						if v46 == int32(1) {
							v66 = v33 + int32(2)
							if base.Ui32(v24) < base.Ui32(v66) {
								v199 = v36
								v217 = v199
							} else {
								v68 = int32(128)
								v69 = v66
								v70 = int32(3)
								v71 = v41 & v70
								if base.Ui32(v70) <= base.Ui32(v46-int32(1)) {
									v78 = v41 & int32(124)
									v81 = v33 + v78 + int32(1)
									v86 = v78
									for {
										v95 = v86 - int32(4)
										if v95 != 0 {
											v86 = v95
											continue
										} else {
											break
										}
										break
									}
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v81-int32(4))), 0, 4)))
									v105 = int32(8)
									v109 = int32(base.Ui32((v99^base.I32_rotr(v99, int32(16)))&int32(-16711936))>>(uint(v105)%32)) ^ base.I32_rotr(v99, v105)
									if v71 == int32(0) {
										v149 = v109
									} else {
										v116 = v109
										v119 = v81
										v129 = v116
										v130 = v16 + v119
										v131 = v71
										for {
											v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
											v140 = v137 | v129<<(uint(int32(8))%32)
											v141 = int32(1)
											v144 = v131 - v141
											if v144 != 0 {
												v129 = v140
												v130 = v130 + v141
												v131 = v144
												continue
											} else {
												break
											}
											break
										}
										v149 = v140
									}
								} else {
									v116 = int32(0)
									v119 = v38
									v129 = v116
									v130 = v16 + v119
									v131 = v71
									for {
										v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
										v140 = v137 | v129<<(uint(int32(8))%32)
										v141 = int32(1)
										v144 = v131 - v141
										if v144 != 0 {
											v129 = v140
											v130 = v130 + v141
											v131 = v144
											continue
										} else {
											break
										}
										break
									}
									v149 = v140
								}
								v161 = v149
								v164 = v69
								v167 = v68
								v169 = int32(-140)
								if v161 < int32(0) {
									v199 = v169
									v217 = v199
								} else {
									if base.Ui32(v161) < base.Ui32(v167) {
										v199 = v169
										v217 = v199
									} else {
										v177 = v161
										v180 = v164
										if base.Ui32(v24) < base.Ui32(v177+v180) {
											v199 = int32(-132)
											v217 = v199
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v180
											if v177 == int32(0) {
												v217 = int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v177
												v199 = v177
												v217 = v199
											}
										}
									}
								}
							}
						} else {
							if base.Ui32(int32(4)) < base.Ui32(v46) {
								v217 = int32(-140)
							} else {
								v60 = int32(1) << (uint(v46<<(uint(int32(3))%32)-int32(8)) % 32)
								v61 = v38 + v46
								if base.Ui32(v24) < base.Ui32(v61) {
									v199 = v36
									v217 = v199
								} else {
									if v46 != 0 {
										v68 = v60
										v69 = v61
										v70 = int32(3)
										v71 = v41 & v70
										if base.Ui32(v70) <= base.Ui32(v46-int32(1)) {
											v78 = v41 & int32(124)
											v81 = v33 + v78 + int32(1)
											v86 = v78
											for {
												v95 = v86 - int32(4)
												if v95 != 0 {
													v86 = v95
													continue
												} else {
													break
												}
												break
											}
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v81-int32(4))), 0, 4)))
											v105 = int32(8)
											v109 = int32(base.Ui32((v99^base.I32_rotr(v99, int32(16)))&int32(-16711936))>>(uint(v105)%32)) ^ base.I32_rotr(v99, v105)
											if v71 == int32(0) {
												v149 = v109
											} else {
												v116 = v109
												v119 = v81
												v129 = v116
												v130 = v16 + v119
												v131 = v71
												for {
													v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
													v140 = v137 | v129<<(uint(int32(8))%32)
													v141 = int32(1)
													v144 = v131 - v141
													if v144 != 0 {
														v129 = v140
														v130 = v130 + v141
														v131 = v144
														continue
													} else {
														break
													}
													break
												}
												v149 = v140
											}
										} else {
											v116 = int32(0)
											v119 = v38
											v129 = v116
											v130 = v16 + v119
											v131 = v71
											for {
												v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
												v140 = v137 | v129<<(uint(int32(8))%32)
												v141 = int32(1)
												v144 = v131 - v141
												if v144 != 0 {
													v129 = v140
													v130 = v130 + v141
													v131 = v144
													continue
												} else {
													break
												}
												break
											}
											v149 = v140
										}
										v161 = v149
										v164 = v69
										v167 = v68
									} else {
										v161 = int32(0)
										v164 = v38
										v167 = v60
									}
									v169 = int32(-140)
									if v161 < int32(0) {
										v199 = v169
										v217 = v199
									} else {
										if base.Ui32(v161) < base.Ui32(v167) {
											v199 = v169
											v217 = v199
										} else {
											v177 = v161
											v180 = v164
											if base.Ui32(v24) < base.Ui32(v177+v180) {
												v199 = int32(-132)
												v217 = v199
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v180
												if v177 == int32(0) {
													v217 = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v177
													v199 = v177
													v217 = v199
												}
											}
										}
									}
								}
							}
						}
					} else {
						v60 = v25
						v61 = v38 + v46
						if base.Ui32(v24) < base.Ui32(v61) {
							v199 = v36
							v217 = v199
						} else {
							if v46 != 0 {
								v68 = v60
								v69 = v61
								v70 = int32(3)
								v71 = v41 & v70
								if base.Ui32(v70) <= base.Ui32(v46-int32(1)) {
									v78 = v41 & int32(124)
									v81 = v33 + v78 + int32(1)
									v86 = v78
									for {
										v95 = v86 - int32(4)
										if v95 != 0 {
											v86 = v95
											continue
										} else {
											break
										}
										break
									}
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v81-int32(4))), 0, 4)))
									v105 = int32(8)
									v109 = int32(base.Ui32((v99^base.I32_rotr(v99, int32(16)))&int32(-16711936))>>(uint(v105)%32)) ^ base.I32_rotr(v99, v105)
									if v71 == int32(0) {
										v149 = v109
									} else {
										v116 = v109
										v119 = v81
										v129 = v116
										v130 = v16 + v119
										v131 = v71
										for {
											v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
											v140 = v137 | v129<<(uint(int32(8))%32)
											v141 = int32(1)
											v144 = v131 - v141
											if v144 != 0 {
												v129 = v140
												v130 = v130 + v141
												v131 = v144
												continue
											} else {
												break
											}
											break
										}
										v149 = v140
									}
								} else {
									v116 = int32(0)
									v119 = v38
									v129 = v116
									v130 = v16 + v119
									v131 = v71
									for {
										v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
										v140 = v137 | v129<<(uint(int32(8))%32)
										v141 = int32(1)
										v144 = v131 - v141
										if v144 != 0 {
											v129 = v140
											v130 = v130 + v141
											v131 = v144
											continue
										} else {
											break
										}
										break
									}
									v149 = v140
								}
								v161 = v149
								v164 = v69
								v167 = v68
							} else {
								v161 = int32(0)
								v164 = v38
								v167 = v60
							}
							v169 = int32(-140)
							if v161 < int32(0) {
								v199 = v169
								v217 = v199
							} else {
								if base.Ui32(v161) < base.Ui32(v167) {
									v199 = v169
									v217 = v199
								} else {
									v177 = v161
									v180 = v164
									if base.Ui32(v24) < base.Ui32(v177+v180) {
										v199 = int32(-132)
										v217 = v199
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v180
										if v177 == int32(0) {
											v217 = int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v177
											v199 = v177
											v217 = v199
										}
									}
								}
							}
						}
					}
				}
			}
			if v217 <= int32(0) {
				v238 = v3
				m.G0 = v8 + int32(16)
				return v238
			} else {
				v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
				v224 = F_wolfSSL_BN_bin2bn(m, v220+v221, v223, l1)
				mBase = m.M
				v227 = m.ExcPending
				if v227 != 0 {
					return int32(0)
				} else {
					if v224 == int32(0) {
						v238 = v3
					} else {
						v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+int32(4))), 0, 4)))
						if v232 != 0 {
							v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))) = uint8(base.B2i32(v233 != int32(0)))
						} else {
						}
						v238 = v224
					}
					m.G0 = v8 + int32(16)
					return v238
				}
			}
		}
	}
}
func F_wolfSSL_ASN1_STRING_print_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	if l0 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	v216 = int32(0)
	if v216 <= v206 {
		goto L58
	} else {
		goto L59
	}
L2:
	;
	v206 = int32(-1)
	v208 = v4
	v211 = v4
	goto L1
L3:
	;
	v16 = int32(-1)
	if l1 == int32(0) {
		v206 = v16
		v208 = v4
		v211 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l2&int32(64) != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(68))), 0, 4)))
	if v23&int32(-9) == int32(258) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v58 = v16
	v59 = v4
	goto L7
L7:
	;
	if l2&int32(128) != 0 {
		goto L20
	} else {
		goto L21
	}
L8:
	;
	v30 = v23 & int32(10)
	goto L10
L9:
	;
	v30 = v23
	goto L10
L10:
	;
	if base.Ui32(int32(30)) < base.Ui32(v30) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v40 = int32(8875811)
	goto L13
L12:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30<<(uint(int32(2))%32)+int32(18526912))), 0, 4)))
	v40 = v39
	goto L13
L13:
	;
	v41 = F_strlen(m, v40)
	mBase = m.M
	v42 = int32(-1)
	v43 = F_wolfSSL_BIO_write(m, l0, v40, v41)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(0)
L15:
	;
	if v43 != v41 {
		v206 = v42
		v208 = v4
		v211 = v4
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v50 = F_wolfSSL_BIO_write(m, l0, int32(8809481), int32(1))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	if v50 != int32(1) {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v55 = v41 + int32(1)
	if v55 == int32(0) {
		v206 = v42
		v208 = v4
		v211 = v4
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v58 = v42
	v59 = v55
	goto L7
L20:
	;
	v63 = int32(1)
	v66 = F_wolfSSL_BIO_write(m, l0, int32(8913755), v63)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L14
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if l2&int32(1) != 0 {
		goto L40
	} else {
		goto L41
	}
L23:
	;
	if v66 != int32(1) {
		v206 = v58
		v208 = v63
		v211 = v59
		goto L1
	} else {
		goto L24
	}
L24:
	;
	if l2&int32(512) != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v73 = int32(15929504)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v75 = int32(15)
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v74&v75)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 13, 1))) = uint8(v78)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v80&v75)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))) = uint8(v84)
	v86 = int32(4)
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(base.Ui32(v74)>>(uint(v86)%32))&v75)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v91)
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(base.Ui32(v80)>>(uint(v86)%32))&v75)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 1))) = uint8(v98)
	v104 = F_wolfSSL_BIO_write(m, l0, v12+int32(12), v86)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L14
	} else {
		goto L28
	}
L26:
	;
	v109 = int32(1)
	goto L27
L27:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	if v111 <= int32(0) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	if v104 != int32(4) {
		v206 = v58
		v208 = v63
		v211 = v59
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v109 = int32(5)
	goto L27
L30:
	;
	v206 = v109
	v208 = v63
	v211 = v59
	goto L1
L31:
	;
	goto L32
L32:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	v119 = v114
	v121 = v109
	goto L33
L33:
	;
	v127 = int32(15929504)
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v128&int32(15))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 13, 1))) = uint8(v132)
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(base.Ui32(v128)>>(uint(int32(4))%32)))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v137)
	v142 = F_wolfSSL_BIO_write(m, l0, v12+int32(12), int32(2))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L14
	} else {
		goto L35
	}
L34:
	;
	v206 = v148
	v208 = v63
	v211 = v59
	goto L1
L35:
	;
	if v142 != int32(2) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v206 = int32(-1)
	v208 = v63
	v211 = v59
	goto L1
L37:
	;
	goto L38
L38:
	;
	v148 = v121 + int32(2)
	v150 = v119 + int32(1)
	if base.Ui32(v150) <= base.Ui32(v114+v111-int32(1)) {
		v119 = v150
		v121 = v148
		goto L33
	} else {
		goto L39
	}
L39:
	;
	goto L34
L40:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(76))), 0, 4)))
	v159 = v156
	v161 = int32(0)
	goto L43
L41:
	;
	goto L42
L42:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v196 = F_wolfSSL_BIO_write(m, l0, v194, v195)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L14
	} else {
		goto L57
	}
L43:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	switch v167 - int32(43) {
	case 0, 16, 17, 19, 49:
		goto L46
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 18, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		v181 = v161
		goto L45
	default:
		goto L47
	}
L45:
	;
	v183 = int32(1)
	v185 = F_wolfSSL_BIO_write(m, l0, v159, v183)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L14
	} else {
		goto L53
	}
L46:
	;
	v171 = int32(1)
	v174 = F_wolfSSL_BIO_write(m, l0, int32(8717050), v171)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L14
	} else {
		goto L49
	}
L47:
	;
	if v167 != 0 {
		v181 = v161
		goto L45
	} else {
		goto L48
	}
L48:
	;
	v206 = v161
	v208 = int32(1)
	v211 = v59
	goto L1
L49:
	;
	if v174 != int32(1) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v206 = int32(-1)
	v208 = v171
	v211 = v59
	goto L1
L51:
	;
	goto L52
L52:
	;
	v181 = v161 + int32(1)
	goto L45
L53:
	;
	if v185 != int32(1) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v206 = int32(-1)
	v208 = v183
	v211 = v59
	goto L1
L55:
	;
	v190 = int32(1)
	v159 = v159 + v190
	v161 = v181 + v190
	goto L43
L57:
	;
	v206 = v195
	v208 = base.B2i32(v196 == v195)
	v211 = v59
	goto L1
L58:
	;
	v219 = v206 + v211
	goto L60
L59:
	;
	v219 = v216
	goto L60
L60:
	;
	if v208 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v221 = v219
	goto L63
L62:
	;
	v221 = int32(0)
	goto L63
L63:
	;
	return v221
}
func F_wolfSSL_ASN1_TIME_check(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	if l0 == v2 {
		v22 = v2
		m.G0 = v7 + int32(32)
		return v22
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if int32(25) < v11 {
			v22 = v2
			m.G0 = v7 + int32(32)
			return v22
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			v16 = F_GetTimeString(m, l0, v14, v7, int32(25), v11)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				v22 = base.B2i32(v16 != int32(0))
				m.G0 = v7 + int32(32)
				return v22
			}
		}
	}
}
func F_wolfSSL_ASN1_TIME_to_generalizedtime(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	v3 = int32(0)
	v5, v5__h = 0x0, 0x0
	if l0 == v3 {
		v65 = v3
		return v65
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		if base.Ui32(int32(1)) < base.Ui32(v8-int32(23)) {
			v65 = v3
			return v65
		} else {
			if l1 != 0 {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				if v13 != 0 {
					v29 = v13
					v30 = int32(24)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4))) = v30
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					if v32 == v30 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))) = int32(16)
						v37 = int32(0)
						v38, v38__h = base.Simd_p_fx119(m, l0, v37, v29)
					} else {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))) = v41 + int32(2)
						v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
						v49 = base.B2i32(base.Ui32(int32(52)) < base.Ui32(v47))
						if base.Ui32(int32(52)) < base.Ui32(v47) {
							v50 = int32(57)
						} else {
							v50 = int32(48)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))) = uint8(v50)
						if base.Ui32(int32(52)) < base.Ui32(v47) {
							v54 = int32(49)
						} else {
							v54 = int32(50)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(v54)
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						if v56 == int32(0) {
						} else {
							base.MemoryCopy(m, v29+int32(2), l0, v56)
						}
					}
					if l1 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v29
					} else {
					}
					v65 = v29
					return v65
				} else {
					v16 = F_wolfSSL_Malloc(m, int32(40))
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return int32(0)
					} else {
						if v16 == int32(0) {
							v65 = v3
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8))) = int64(0)
							v24, v24__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v16, int32(16), v24, v24__h)
							base.Simd_p_v128_store(m, v16, int32(0), v5, v5__h)
							v29 = v16
							v30 = int32(24)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4))) = v30
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
							if v32 == v30 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))) = int32(16)
								v37 = int32(0)
								v38, v38__h = base.Simd_p_fx119(m, l0, v37, v29)
							} else {
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))) = v41 + int32(2)
								v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
								v49 = base.B2i32(base.Ui32(int32(52)) < base.Ui32(v47))
								if base.Ui32(int32(52)) < base.Ui32(v47) {
									v50 = int32(57)
								} else {
									v50 = int32(48)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))) = uint8(v50)
								if base.Ui32(int32(52)) < base.Ui32(v47) {
									v54 = int32(49)
								} else {
									v54 = int32(50)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(v54)
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								if v56 == int32(0) {
								} else {
									base.MemoryCopy(m, v29+int32(2), l0, v56)
								}
							}
							if l1 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v29
							} else {
							}
							v65 = v29
						}
						return v65
					}
				}
			} else {
				v16 = F_wolfSSL_Malloc(m, int32(40))
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					if v16 == int32(0) {
						v65 = v3
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8))) = int64(0)
						v24, v24__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v16, int32(16), v24, v24__h)
						base.Simd_p_v128_store(m, v16, int32(0), v5, v5__h)
						v29 = v16
						v30 = int32(24)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4))) = v30
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						if v32 == v30 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))) = int32(16)
							v37 = int32(0)
							v38, v38__h = base.Simd_p_fx119(m, l0, v37, v29)
						} else {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))) = v41 + int32(2)
							v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
							v49 = base.B2i32(base.Ui32(int32(52)) < base.Ui32(v47))
							if base.Ui32(int32(52)) < base.Ui32(v47) {
								v50 = int32(57)
							} else {
								v50 = int32(48)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))) = uint8(v50)
							if base.Ui32(int32(52)) < base.Ui32(v47) {
								v54 = int32(49)
							} else {
								v54 = int32(50)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(v54)
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							if v56 == int32(0) {
							} else {
								base.MemoryCopy(m, v29+int32(2), l0, v56)
							}
						}
						if l1 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v29
						} else {
						}
						v65 = v29
					}
					return v65
				}
			}
		}
	}
}
