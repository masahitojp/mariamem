package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_3des_iv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v20 int64
	_ = v20
	if l0 == int32(0) {
		return
	} else {
		if l2 == int32(0) {
			return
		} else {
			if l1 != 0 {
				v10 = l0 + int32(32)
				if v10 == int32(0) {
				} else {
					if l2 != 0 {
						v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						v16 = v14
					} else {
						v16 = int64(0)
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 384, 8))) = v16
				}
				return
			} else {
				v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v20
				return
			}
		}
	}
}
func F_wolfSSL_AUTHORITY_KEYID_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 64, 4)))
	if v6 <= int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v23 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	F_wolfSSL_Free(m, v5)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L11
	} else {
		goto L13
	}
L8:
	;
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 84, 1))))
	if v9&int32(1) == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 76, 4)))
	if v14 == int32(0) {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	F_wolfSSL_Free(m, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return
L12:
	;
	goto L7
L13:
	;
	goto L6
L14:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v61 != 0 {
		goto L33
	} else {
		goto L34
	}
L15:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 1))))
	if v26&int32(2) != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v29 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4)))
	if v35 != 0 {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	F_wolfSSL_Free(m, v29)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L11
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = int32(0)
	goto L18
L22:
	;
	goto L21
L23:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 1))))
	if v36&int32(1) == int32(0) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 1))))
	if v52&int32(1) == int32(0) {
		goto L14
	} else {
		goto L31
	}
L26:
	;
	F_wolfSSL_Free(m, v35)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L11
	} else {
		goto L30
	}
L27:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	if v41 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	F_wolfSSL_Free(m, v41)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L11
	} else {
		goto L29
	}
L29:
	;
	goto L26
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 4))) = int32(0)
	goto L25
L31:
	;
	F_wolfSSL_Free(m, v23)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L11
	} else {
		goto L32
	}
L32:
	;
	goto L14
L33:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 1))))
	if v62&int32(1) == int32(0) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L11
	} else {
		goto L41
	}
L36:
	;
	F_wolfSSL_Free(m, v61)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L11
	} else {
		goto L40
	}
L37:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4)))
	if v67 == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	F_wolfSSL_Free(m, v67)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L11
	} else {
		goto L39
	}
L39:
	;
	goto L36
L40:
	;
	goto L35
L41:
	;
	goto L3
}
func F_wolfSSL_BASIC_CONSTRAINTS_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	if l0 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v4 != 0 {
			v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 1))))
			if v5&int32(1) == int32(0) {
				F_wolfSSL_Free(m, v4)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return
				} else {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 24, 4)))
				if v10 == int32(0) {
					F_wolfSSL_Free(m, v4)
					mBase = m.M
					v17 = m.ExcPending
					if v17 != 0 {
						return
					} else {
						F_wolfSSL_Free(m, l0)
						mBase = m.M
						v20 = m.ExcPending
						if v20 != 0 {
							return
						} else {
							return
						}
					}
				} else {
					F_wolfSSL_Free(m, v10)
					mBase = m.M
					v14 = m.ExcPending
					if v14 != 0 {
						return
					} else {
						F_wolfSSL_Free(m, v4)
						mBase = m.M
						v17 = m.ExcPending
						if v17 != 0 {
							return
						} else {
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v20 = m.ExcPending
							if v20 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			}
		} else {
			F_wolfSSL_Free(m, l0)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}
func F_wolfSSL_CRYPTO_cts128_decrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	v7 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	if l4 == v7 {
		v79 = v7
		m.G0 = v12 + int32(32)
		return v79
	} else {
		if l3 == int32(0) {
			v79 = v7
			m.G0 = v12 + int32(32)
			return v79
		} else {
			if l0 == int32(0) {
				v79 = v7
				m.G0 = v12 + int32(32)
				return v79
			} else {
				if l1 == int32(0) {
					v79 = v7
					m.G0 = v12 + int32(32)
					return v79
				} else {
					if base.Ui32(l2) < base.Ui32(int32(17)) {
						v79 = v7
						m.G0 = v12 + int32(32)
						return v79
					} else {
						if l5 == int32(0) {
							v79 = v7
							m.G0 = v12 + int32(32)
							return v79
						} else {
							v27 = l2 & int32(15)
							if v27 != 0 {
								v29 = v27
							} else {
								v29 = int32(16)
							}
							v32 = l2 - v29 - int32(16)
							if v32 != 0 {
								m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, l1, v32, l3, l4, int32(1))
								v37 = m.ExcPending
								if v37 != 0 {
									return int32(0)
								} else {
									v40 = l0 + v32
									v41 = l1 + v32
									v42, v42__h = 0x0, 0x0
									v43 = int32(16)
									base.Simd_p_v128_store(m, v12, v43, v42, v42__h)
									m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v40, v12, v43, l3, v12+v43, int32(1))
									v50 = m.ExcPending
									if v50 != 0 {
										return int32(0)
									} else {
										v51 = int32(0)
										v52 = base.B2i32(v29 == v51)
										if v52 == v51 {
											base.MemoryCopy(m, v12, v40+int32(16), v29)
										} else {
										}
										m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v12, v41, int32(16), l3, l4, int32(1))
										v61 = m.ExcPending
										if v61 != 0 {
											return int32(0)
										} else {
											v62 = int32(16)
											v63 = v12 + v62
											m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v63, v63, v62, l3, l4, int32(1))
											v69 = m.ExcPending
											if v69 != 0 {
												return int32(0)
											} else {
												if v52 == int32(0) {
													v72 = int32(16)
													base.MemoryCopy(m, v41+v72, v12+v72, v29)
												} else {
												}
												v79 = l2
												m.G0 = v12 + int32(32)
												return v79
											}
										}
									}
								}
							} else {
								v40 = l0
								v41 = l1
								v42, v42__h = 0x0, 0x0
								v43 = int32(16)
								base.Simd_p_v128_store(m, v12, v43, v42, v42__h)
								m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v40, v12, v43, l3, v12+v43, int32(1))
								v50 = m.ExcPending
								if v50 != 0 {
									return int32(0)
								} else {
									v51 = int32(0)
									v52 = base.B2i32(v29 == v51)
									if v52 == v51 {
										base.MemoryCopy(m, v12, v40+int32(16), v29)
									} else {
									}
									m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v12, v41, int32(16), l3, l4, int32(1))
									v61 = m.ExcPending
									if v61 != 0 {
										return int32(0)
									} else {
										v62 = int32(16)
										v63 = v12 + v62
										m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v63, v63, v62, l3, l4, int32(1))
										v69 = m.ExcPending
										if v69 != 0 {
											return int32(0)
										} else {
											if v52 == int32(0) {
												v72 = int32(16)
												base.MemoryCopy(m, v41+v72, v12+v72, v29)
											} else {
											}
											v79 = l2
											m.G0 = v12 + int32(32)
											return v79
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
func F_wolfSSL_CRYPTO_cts128_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	v7 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	if l4 == v7 {
		v60 = v7
		m.G0 = v13 + int32(16)
		return v60
	} else {
		if l3 == int32(0) {
			v60 = v7
			m.G0 = v13 + int32(16)
			return v60
		} else {
			if l0 == int32(0) {
				v60 = v7
				m.G0 = v13 + int32(16)
				return v60
			} else {
				if l1 == int32(0) {
					v60 = v7
					m.G0 = v13 + int32(16)
					return v60
				} else {
					if base.Ui32(l2) < base.Ui32(int32(17)) {
						v60 = v7
						m.G0 = v13 + int32(16)
						return v60
					} else {
						if l5 == int32(0) {
							v60 = v7
							m.G0 = v13 + int32(16)
							return v60
						} else {
							v28 = l2 & int32(15)
							if v28 != 0 {
								v30 = v28
							} else {
								v30 = int32(16)
							}
							v31 = l2 - v30
							m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, l1, v31, l3, l4, int32(0))
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								v37 = int32(0)
								v38 = base.B2i32(v30 == v37)
								if v38 == v37 {
									base.MemoryCopy(m, v13, l0+v31, v30)
								} else {
								}
								v44 = int32(16) - v30
								if v44 != 0 {
									base.MemoryFill(m, v30+v13, int32(0), v44)
								} else {
								}
								v48 = l1 + v31
								v50 = v48 - int32(16)
								if v38 == int32(0) {
									base.MemoryCopy(m, v48, v50, v30)
								} else {
								}
								m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v13, v50, int32(16), l3, l4, int32(0))
								v57 = m.ExcPending
								if v57 != 0 {
									return int32(0)
								} else {
									v60 = l2
									m.G0 = v13 + int32(16)
									return v60
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_CertManagerLoadCABufferType(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v121 int32
	_ = v121
	var v124, v124__h uint64
	_, _ = v124, v124__h
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int64
	_ = v197
	var v198 int64
	_ = v198
	var v199 int32
	_ = v199
	var v215 int32
	_ = v215
	var v218 int64
	_ = v218
	var v221 int64
	_ = v221
	var v228 int32
	_ = v228
	var v236 int32
	_ = v236
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v288 int32
	_ = v288
	var v296 int32
	_ = v296
	var v304 int32
	_ = v304
	v7 = l6
	v8 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v8
	v21 = int32(-1)
	if l0 == v8 {
		v304 = v21
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v304
L2:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v25 = F_wolfTLSv1_client_method_ex(m, v24)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
	if v31 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	if v25 == int32(0) {
		v304 = v21
		goto L1
	} else {
		goto L11
	}
L6:
	;
	v32 = F_wolfSSL_Init(m)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	if v32 == int32(1) {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	if v25 == int32(0) {
		v304 = v21
		goto L1
	} else {
		goto L9
	}
L9:
	;
	F_wolfSSL_Free(m, v25)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v304 = v21
	goto L1
L11:
	;
	v43 = F_wolfSSL_Malloc(m, int32(364))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L3
	} else {
		goto L15
	}
L12:
	;
	F_FreeSSL_Ctx(m, v43)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L3
	} else {
		goto L78
	}
L13:
	;
	F_FreeDecodedCert(m, v95)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L3
	} else {
		goto L74
	}
L14:
	;
	F_WOLFSSL_ERROR_LINE(m, v108, int32(8631822), int32(613), int32(8706785), int32(0))
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L3
	} else {
		goto L73
	}
L15:
	;
	if v43 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v45 = F_InitSSL_Ctx(m, v43, v25, v29)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L3
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	F_wolfSSL_Free(m, v25)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L3
	} else {
		goto L72
	}
L19:
	;
	if v45 < int32(0) {
		v288 = v21
		goto L12
	} else {
		goto L20
	}
L20:
	;
	v49 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 212, 4))) = v49
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 125, 2))))
	v53 = v51 & int32(65520)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 125, 2))) = uint16(v53)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 104, 4)))
	if v55 == v49 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 104, 4))) = l0
	v86 = F_wolfSSL_CTX_load_verify_buffer_ex(m, v43, l1, l2, l3, l4, l5)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L3
	} else {
		goto L34
	}
L22:
	;
	v59 = v55 + int32(128)
	v60 = int32(1)
	v62 = base.AtomicRmwSub32(m, v59, int32(0), v60)
	if v62 != v60 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 48, 4)))
	if v65 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	F_FreeCRL(m, v65, int32(1))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L3
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 44, 4)))
	F_FreeSignerTable(m, v55, int32(11), v70)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L3
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	v77 = F_pthread_mutex_destroy(m, v55+int32(92))
	mBase = m.M
	goto L30
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(0)
	F_wolfSSL_Free(m, v55)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L3
	} else {
		goto L33
	}
L30:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	goto L21
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 104, 4))) = int32(0)
	if v7 == int32(1) {
		v288 = v86
		goto L12
	} else {
		goto L35
	}
L35:
	;
	if v86 != int32(1) {
		v288 = v86
		goto L12
	} else {
		goto L36
	}
L36:
	;
	v95 = F_wolfSSL_Malloc(m, int32(1420))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L3
	} else {
		goto L37
	}
L37:
	;
	if v95 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v288 = int32(-1)
	goto L12
L39:
	;
	goto L40
L40:
	;
	if l3 == int32(1) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v102 = int32(0)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v108 = F_PemToDer(m, l1, l2, v102, v17+int32(12), v105, v102, v102)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L3
	} else {
		goto L44
	}
L42:
	;
	v113 = l1
	v114 = l2
	goto L43
L43:
	;
	base.MemoryFill(m, v95, int32(0), int32(1420))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v120, v120__h = 0x0, 0x0
	if v95 != 0 {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	if v108 != 0 {
		goto L14
	} else {
		goto L45
	}
L45:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	v113 = v112
	v114 = v111
	goto L43
L46:
	;
	v156 = int32(0)
	v159 = F_ParseCert(m, v95, v156, v156, v156)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L3
	} else {
		goto L50
	}
L47:
	;
	v121 = int32(0)
	base.MemoryFill(m, v95, v121, int32(1420))
	v124, v124__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v95, int32(1272), v124, v124__h)
	v127 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1148, 1))) = uint8(v127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1136, 1))) = uint8(v127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1124, 1))) = uint8(v127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1112, 1))) = uint8(v127)
	v135 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1100, 1))) = uint8(v135)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1088, 1))) = uint8(v127)
	v139 = int32(127)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1006, 2))) = uint16(v139)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 856, 4))) = v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 852, 4))) = v114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 844, 4))) = v113
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 116, 1))) = uint8(v127)
	base.Simd_p_v128_store(m, v95, int32(1256), v120, v120__h)
	base.Simd_p_v128_store(m, v95, int32(1288), v120, v120__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1304, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1252, 4))) = v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1276, 4))) = int32(-2)
	goto L49
L48:
	;
	goto L49
L49:
	;
	goto L46
L50:
	;
	if v159 != 0 {
		v263 = int32(-1)
		goto L13
	} else {
		goto L51
	}
L51:
	;
	if base.Ui32(v7-int32(5)) < base.Ui32(int32(-4)) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v263 = int32(0)
	goto L13
L53:
	;
	goto L54
L54:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 943, 1))))
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 942, 1))))
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 941, 1))))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 940, 1))))
	v170 = int32(0)
	v172 = l0 + int32(92)
	v175 = F___pthread_mutex_lock(m, v172)
	mBase = m.M
	goto L56
L55:
	;
	if v175 != 0 {
		v263 = v170
		goto L13
	} else {
		goto L59
	}
L56:
	;
	goto L58
L58:
	;
	goto L55
L59:
	;
	v187 = base.I32_rem_u_s(v168<<(uint(int32(16))%32)|v169<<(uint(int32(24))%32)|v167<<(uint(int32(8))%32)|v166, int32(11))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v187<<(uint(int32(2))%32))), 0, 4)))
	if v191 == int32(0) {
		v236 = v170
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v245 = F___pthread_mutex_unlock(m, v172)
	mBase = m.M
	goto L69
L61:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(956))), 0, 4)))
	v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 940, 8)))
	v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 948, 8)))
	v199 = v191
	goto L62
L62:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+int32(92))), 0, 4)))
	v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 76, 8)))
	v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 84, 8)))
	if base.I64_extend_i32_u(v196^v215)|(v197^v218)|(v198^v221) == int64(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v236 = v170
	goto L60
L64:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 116, 1))) = uint8(v7)
	v236 = int32(1)
	goto L60
L65:
	;
	goto L66
L66:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 120, 4)))
	if v228 != 0 {
		v199 = v228
		goto L62
	} else {
		goto L67
	}
L67:
	;
	goto L63
L68:
	;
	v263 = v236
	goto L13
L69:
	;
	goto L71
L71:
	;
	goto L68
L72:
	;
	v304 = v21
	goto L1
L73:
	;
	v263 = int32(-1)
	goto L13
L74:
	;
	F_wolfSSL_Free(m, v95)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L3
	} else {
		goto L75
	}
L75:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if v274 == int32(0) {
		v288 = v263
		goto L12
	} else {
		goto L76
	}
L76:
	;
	F_FreeDer(m, v17+int32(12))
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L3
	} else {
		goto L77
	}
L77:
	;
	v288 = v263
	goto L12
L78:
	;
	v304 = v288
	goto L1
}
func F_wolfSSL_CertManagerNew_ex(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	v6 = F_wolfSSL_Malloc(m, int32(132))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 == int32(0) {
			return int32(0)
		} else {
			v14 = int32(0)
			base.MemoryFill(m, v6, v14, int32(132))
			v18 = v6 + int32(128)
			v20 = v6 + int32(92)
			v24 = F_pthread_mutex_init(m, v20, v14)
			mBase = m.M
			if v24 != 0 {
				v25 = int32(-106)
			} else {
				v25 = v14
			}
			if v25 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 118, 4))) = int32(1835136)
				return v6
			} else {
				v34 = int32(1)
				v36 = base.AtomicRmwSub32(m, v18, int32(0), v34)
				if v36 == v34 {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 4)))
					if v39 != 0 {
						F_FreeCRL(m, v39, int32(1))
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 4)))
							F_FreeSignerTable(m, v6, int32(11), v44)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return int32(0)
							} else {
								v49 = F_pthread_mutex_destroy(m, v20)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(0)
								F_wolfSSL_Free(m, v6)
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							}
						}
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 4)))
						F_FreeSignerTable(m, v6, int32(11), v44)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							v49 = F_pthread_mutex_destroy(m, v20)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(0)
							F_wolfSSL_Free(m, v6)
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						}
					}
				} else {
					return int32(0)
				}
			}
		}
	}
}
func F_wolfSSL_CertManagerUnloadCAs(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8 = l0 + int32(92)
		v11 = F___pthread_mutex_lock(m, v8)
		mBase = m.M
		if v11 != 0 {
			return int32(-106)
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			F_FreeSignerTable(m, l0, int32(11), v16)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v23 = F___pthread_mutex_unlock(m, v8)
				mBase = m.M
				return int32(1)
			}
		}
	}
}
func F_wolfSSL_DisableCRL(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	v4 = int32(-173)
	if l0 == int32(0) {
		v30 = v4
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
		if v7 != 0 {
			v19 = v7 + int32(4)
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 328, 4)))
			if v11 != 0 {
				v16 = v11 + int32(4)
			} else {
				v16 = v10 + int32(104)
			}
			v19 = v16
		}
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		if v20 == int32(0) {
			v30 = v4
		} else {
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 116, 1))))
			v25 = v23 & int32(252)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 116, 1))) = uint8(v25)
			v30 = int32(1)
		}
	}
	return v30
}
func F_wolfSSL_ECPoint_d2i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	v5 = int32(0)
	if l0 == v5 {
		v293 = v5
		return v293
	} else {
		if l2 == int32(0) {
			v293 = v5
			return v293
		} else {
			if l3 == int32(0) {
				v293 = v5
				return v293
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
				if v13 == int32(0) {
					v293 = v5
					return v293
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v20 = int32(-170)
					if v16 < int32(0) {
						v88 = v20
						v96 = v88
					} else {
						if l0 == int32(0) {
							v88 = v20
							v96 = v88
						} else {
							if v13 == int32(0) {
								v88 = v20
								v96 = v88
							} else {
								if base.Ui32(int32(4)) < base.Ui32(v16) {
									v88 = v20
									v96 = v88
								} else {
									if l1&int32(1) == int32(0) {
										v88 = v20
										v96 = v88
									} else {
										F_sp_clear(m, v13)
										mBase = m.M
										v35 = v13 + int32(2060)
										F_sp_clear(m, v35)
										mBase = m.M
										v38 = v13 + int32(4120)
										F_sp_clear(m, v38)
										mBase = m.M
										v40 = int32(0)
										v43 = F_sp_init_multi(m, v13, v35, v38, v40, v40, v40)
										mBase = m.M
										if v43 != 0 {
											v96 = int32(-125)
										} else {
											v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
											if base.Ui32((v48-int32(5))&int32(255)) < base.Ui32(int32(253)) {
												v55 = int32(-140)
											} else {
												v55 = int32(0)
											}
											if v48&int32(254) == int32(2) {
												v60 = int32(-174)
											} else {
												v60 = v55
											}
											if v60 != 0 {
												v82 = v60
												F_sp_clear(m, v13)
												mBase = m.M
												F_sp_clear(m, v35)
												mBase = m.M
												F_sp_clear(m, v38)
												mBase = m.M
												v88 = v82
												v96 = v88
											} else {
												v62 = int32(1)
												v65 = int32(base.Ui32(l1-v62) >> (uint(v62) % 32))
												v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16*int32(52)+int32(18537440))), 0, 4)))
												if v65 != v70 {
													v82 = int32(-170)
													F_sp_clear(m, v13)
													mBase = m.M
													F_sp_clear(m, v35)
													mBase = m.M
													F_sp_clear(m, v38)
													mBase = m.M
													v88 = v82
													v96 = v88
												} else {
													v73 = l0 + int32(1)
													v74 = F_sp_read_unsigned_bin(m, v13, v73, v65)
													mBase = m.M
													if v74 != 0 {
														v82 = v74
														F_sp_clear(m, v13)
														mBase = m.M
														F_sp_clear(m, v35)
														mBase = m.M
														F_sp_clear(m, v38)
														mBase = m.M
														v88 = v82
														v96 = v88
													} else {
														v76 = F_sp_read_unsigned_bin(m, v35, v65+v73, v65)
														mBase = m.M
														if v76 != 0 {
															v82 = v76
															F_sp_clear(m, v13)
															mBase = m.M
															F_sp_clear(m, v35)
															mBase = m.M
															F_sp_clear(m, v38)
															mBase = m.M
															v88 = v82
															v96 = v88
														} else {
															v78 = F_sp_set(m, v38, int32(1))
															mBase = m.M
															if v78 != 0 {
																v82 = v78
																F_sp_clear(m, v13)
																mBase = m.M
																F_sp_clear(m, v35)
																mBase = m.M
																F_sp_clear(m, v38)
																mBase = m.M
																v88 = v82
																v96 = v88
															} else {
																v96 = int32(0)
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
					if v96 != 0 {
						v293 = v5
						return v293
					} else {
						v97 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v97)
						v99 = F_ec_point_external_set(m, l3)
						mBase = m.M
						v102 = m.ExcPending
						if v102 != 0 {
							return int32(0)
						} else {
							if v99 != int32(1) {
								v293 = v5
								return v293
							} else {
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
								if v105 == int32(0) {
									v144 = F_wolfSSL_Malloc(m, int32(2068))
									mBase = m.M
									v145 = m.ExcPending
									if v145 != 0 {
										return int32(0)
									} else {
										if v144 != 0 {
											v146 = int32(0)
											base.MemoryFill(m, v144, v146, int32(2068))
											v150 = v144 + int32(8)
											if v150 == v146 {
											} else {
												v154 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 2))) = uint16(v154)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 8, 4))) = v154
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 1))) = uint8(v154)
												v160 = int32(513)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 2, 2))) = uint16(v160)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v150
										} else {
										}
										v167 = F_wolfSSL_Malloc(m, int32(2068))
										mBase = m.M
										v168 = m.ExcPending
										if v168 != 0 {
											return int32(0)
										} else {
											if v167 == int32(0) {
												v171 = int32(0)
												v264 = v171
												v265 = v144
												v268 = v171
												if v265 == int32(0) {
													v278 = v264
													v280 = v268
													if v278 == int32(0) {
														v293 = v280
														return v293
													} else {
														v284 = v278
														v286 = v280
														v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
														F_wolfSSL_Free(m, v284)
														mBase = m.M
														v290 = m.ExcPending
														if v290 != 0 {
															return int32(0)
														} else {
															v293 = v286
															return v293
														}
													}
												} else {
													v271 = v264
													v272 = v265
													v273 = v268
													v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
													F_wolfSSL_Free(m, v272)
													mBase = m.M
													v277 = m.ExcPending
													if v277 != 0 {
														return int32(0)
													} else {
														v278 = v271
														v280 = v273
														if v278 == int32(0) {
															v293 = v280
															return v293
														} else {
															v284 = v278
															v286 = v280
															v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
															F_wolfSSL_Free(m, v284)
															mBase = m.M
															v290 = m.ExcPending
															if v290 != 0 {
																return int32(0)
															} else {
																v293 = v286
																return v293
															}
														}
													}
												}
											} else {
												v173 = int32(0)
												base.MemoryFill(m, v167, v173, int32(2068))
												v178 = v167 + int32(8)
												if v178 == v173 {
												} else {
													v182 = int32(0)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 2))) = uint16(v182)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4))) = v182
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 1))) = uint8(v182)
													v188 = int32(513)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 2, 2))) = uint16(v188)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4))) = v178
												if v144 == int32(0) {
													v284 = v167
													v286 = v173
													v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
													F_wolfSSL_Free(m, v284)
													mBase = m.M
													v290 = m.ExcPending
													if v290 != 0 {
														return int32(0)
													} else {
														v293 = v286
														return v293
													}
												} else {
													v195 = F_wolfSSL_EC_POINT_get_affine_coordinates_GFp(m, l2, l3, v144, v167, l3)
													mBase = m.M
													v196 = m.ExcPending
													if v196 != 0 {
														return int32(0)
													} else {
														if v195 == int32(0) {
															v271 = v167
															v272 = v144
															v273 = v173
															v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
															F_wolfSSL_Free(m, v272)
															mBase = m.M
															v277 = m.ExcPending
															if v277 != 0 {
																return int32(0)
															} else {
																v278 = v271
																v280 = v273
																if v278 == int32(0) {
																	v293 = v280
																	return v293
																} else {
																	v284 = v278
																	v286 = v280
																	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
																	F_wolfSSL_Free(m, v284)
																	mBase = m.M
																	v290 = m.ExcPending
																	if v290 != 0 {
																		return int32(0)
																	} else {
																		v293 = v286
																		return v293
																	}
																}
															}
														} else {
															v200 = F_wolfSSL_EC_POINT_set_affine_coordinates_GFp(m, l2, l3, v144, v167, int32(0))
															mBase = m.M
															v201 = m.ExcPending
															if v201 != 0 {
																return int32(0)
															} else {
																if v200 == int32(0) {
																	v271 = v167
																	v272 = v144
																	v273 = v173
																	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
																	F_wolfSSL_Free(m, v272)
																	mBase = m.M
																	v277 = m.ExcPending
																	if v277 != 0 {
																		return int32(0)
																	} else {
																		v278 = v271
																		v280 = v273
																		if v278 == int32(0) {
																			v293 = v280
																			return v293
																		} else {
																			v284 = v278
																			v286 = v280
																			v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
																			F_wolfSSL_Free(m, v284)
																			mBase = m.M
																			v290 = m.ExcPending
																			if v290 != 0 {
																				return int32(0)
																			} else {
																				v293 = v286
																				return v293
																			}
																		}
																	}
																} else {
																	v204 = v167
																	v205 = v144
																	v208 = int32(0)
																	if l2 == v208 {
																		v259 = v208
																		v263 = v259
																	} else {
																		if l3 == int32(0) {
																			v259 = v208
																			v263 = v259
																		} else {
																			v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))))
																			if v214 == int32(0) {
																				v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																				if v217 == int32(0) {
																					v259 = v208
																					v263 = v259
																				} else {
																					v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																					if v220 != 0 {
																						v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
																						if v221 == int32(0) {
																							v246 = int32(0)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																							v263 = v246
																						} else {
																							v224 = F_sp_copy(m, v221, v217)
																							mBase = m.M
																							if v224 != 0 {
																								v246 = int32(0)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																								v263 = v246
																							} else {
																								v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																								if v226 != 0 {
																									v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
																									if v227 == int32(0) {
																										v246 = int32(0)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																										v263 = v246
																									} else {
																										v232 = F_sp_copy(m, v227, v217+int32(2060))
																										mBase = m.M
																										if v232 != 0 {
																											v246 = int32(0)
																											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																											v263 = v246
																										} else {
																											v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																											if v234 == int32(0) {
																												v250 = int32(1)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																												v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																												v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																												v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																												mBase = m.M
																												v259 = base.B2i32(v256 == int32(0))
																												v263 = v259
																											} else {
																												v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																												if v237 == int32(0) {
																													v246 = int32(0)
																													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																													v263 = v246
																												} else {
																													v242 = F_sp_copy(m, v237, v217+int32(4120))
																													mBase = m.M
																													if v242 == int32(0) {
																														v250 = int32(1)
																														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																														v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																														v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																														v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																														mBase = m.M
																														v259 = base.B2i32(v256 == int32(0))
																														v263 = v259
																													} else {
																														v246 = int32(0)
																														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																														v263 = v246
																													}
																												}
																											}
																										}
																									}
																								} else {
																									v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																									if v234 == int32(0) {
																										v250 = int32(1)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																										v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																										v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																										v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																										mBase = m.M
																										v259 = base.B2i32(v256 == int32(0))
																										v263 = v259
																									} else {
																										v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																										if v237 == int32(0) {
																											v246 = int32(0)
																											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																											v263 = v246
																										} else {
																											v242 = F_sp_copy(m, v237, v217+int32(4120))
																											mBase = m.M
																											if v242 == int32(0) {
																												v250 = int32(1)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																												v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																												v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																												v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																												mBase = m.M
																												v259 = base.B2i32(v256 == int32(0))
																												v263 = v259
																											} else {
																												v246 = int32(0)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																												v263 = v246
																											}
																										}
																									}
																								}
																							}
																						}
																					} else {
																						v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																						if v226 != 0 {
																							v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
																							if v227 == int32(0) {
																								v246 = int32(0)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																								v263 = v246
																							} else {
																								v232 = F_sp_copy(m, v227, v217+int32(2060))
																								mBase = m.M
																								if v232 != 0 {
																									v246 = int32(0)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																									v263 = v246
																								} else {
																									v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																									if v234 == int32(0) {
																										v250 = int32(1)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																										v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																										v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																										v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																										mBase = m.M
																										v259 = base.B2i32(v256 == int32(0))
																										v263 = v259
																									} else {
																										v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																										if v237 == int32(0) {
																											v246 = int32(0)
																											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																											v263 = v246
																										} else {
																											v242 = F_sp_copy(m, v237, v217+int32(4120))
																											mBase = m.M
																											if v242 == int32(0) {
																												v250 = int32(1)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																												v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																												v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																												v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																												mBase = m.M
																												v259 = base.B2i32(v256 == int32(0))
																												v263 = v259
																											} else {
																												v246 = int32(0)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																												v263 = v246
																											}
																										}
																									}
																								}
																							}
																						} else {
																							v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																							if v234 == int32(0) {
																								v250 = int32(1)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																								v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																								v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																								v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																								mBase = m.M
																								v259 = base.B2i32(v256 == int32(0))
																								v263 = v259
																							} else {
																								v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																								if v237 == int32(0) {
																									v246 = int32(0)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																									v263 = v246
																								} else {
																									v242 = F_sp_copy(m, v237, v217+int32(4120))
																									mBase = m.M
																									if v242 == int32(0) {
																										v250 = int32(1)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																										v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																										v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																										v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																										mBase = m.M
																										v259 = base.B2i32(v256 == int32(0))
																										v263 = v259
																									} else {
																										v246 = int32(0)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																										v263 = v246
																									}
																								}
																							}
																						}
																					}
																				}
																			} else {
																				v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																				v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																				v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																				mBase = m.M
																				v259 = base.B2i32(v256 == int32(0))
																				v263 = v259
																			}
																		}
																	}
																	v264 = v204
																	v265 = v205
																	v268 = v263
																	if v265 == int32(0) {
																		v278 = v264
																		v280 = v268
																		if v278 == int32(0) {
																			v293 = v280
																			return v293
																		} else {
																			v284 = v278
																			v286 = v280
																			v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
																			F_wolfSSL_Free(m, v284)
																			mBase = m.M
																			v290 = m.ExcPending
																			if v290 != 0 {
																				return int32(0)
																			} else {
																				v293 = v286
																				return v293
																			}
																		}
																	} else {
																		v271 = v264
																		v272 = v265
																		v273 = v268
																		v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
																		F_wolfSSL_Free(m, v272)
																		mBase = m.M
																		v277 = m.ExcPending
																		if v277 != 0 {
																			return int32(0)
																		} else {
																			v278 = v271
																			v280 = v273
																			if v278 == int32(0) {
																				v293 = v280
																				return v293
																			} else {
																				v284 = v278
																				v286 = v280
																				v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
																				F_wolfSSL_Free(m, v284)
																				mBase = m.M
																				v290 = m.ExcPending
																				if v290 != 0 {
																					return int32(0)
																				} else {
																					v293 = v286
																					return v293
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
								} else {
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
									if v108 == int32(0) {
										v144 = F_wolfSSL_Malloc(m, int32(2068))
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											return int32(0)
										} else {
											if v144 != 0 {
												v146 = int32(0)
												base.MemoryFill(m, v144, v146, int32(2068))
												v150 = v144 + int32(8)
												if v150 == v146 {
												} else {
													v154 = int32(0)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 2))) = uint16(v154)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 8, 4))) = v154
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 1))) = uint8(v154)
													v160 = int32(513)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 2, 2))) = uint16(v160)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v150
											} else {
											}
											v167 = F_wolfSSL_Malloc(m, int32(2068))
											mBase = m.M
											v168 = m.ExcPending
											if v168 != 0 {
												return int32(0)
											} else {
												if v167 == int32(0) {
													v171 = int32(0)
													v264 = v171
													v265 = v144
													v268 = v171
													if v265 == int32(0) {
														v278 = v264
														v280 = v268
														if v278 == int32(0) {
															v293 = v280
															return v293
														} else {
															v284 = v278
															v286 = v280
															v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
															F_wolfSSL_Free(m, v284)
															mBase = m.M
															v290 = m.ExcPending
															if v290 != 0 {
																return int32(0)
															} else {
																v293 = v286
																return v293
															}
														}
													} else {
														v271 = v264
														v272 = v265
														v273 = v268
														v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
														F_wolfSSL_Free(m, v272)
														mBase = m.M
														v277 = m.ExcPending
														if v277 != 0 {
															return int32(0)
														} else {
															v278 = v271
															v280 = v273
															if v278 == int32(0) {
																v293 = v280
																return v293
															} else {
																v284 = v278
																v286 = v280
																v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
																F_wolfSSL_Free(m, v284)
																mBase = m.M
																v290 = m.ExcPending
																if v290 != 0 {
																	return int32(0)
																} else {
																	v293 = v286
																	return v293
																}
															}
														}
													}
												} else {
													v173 = int32(0)
													base.MemoryFill(m, v167, v173, int32(2068))
													v178 = v167 + int32(8)
													if v178 == v173 {
													} else {
														v182 = int32(0)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 2))) = uint16(v182)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4))) = v182
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 1))) = uint8(v182)
														v188 = int32(513)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 2, 2))) = uint16(v188)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4))) = v178
													if v144 == int32(0) {
														v284 = v167
														v286 = v173
														v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
														F_wolfSSL_Free(m, v284)
														mBase = m.M
														v290 = m.ExcPending
														if v290 != 0 {
															return int32(0)
														} else {
															v293 = v286
															return v293
														}
													} else {
														v195 = F_wolfSSL_EC_POINT_get_affine_coordinates_GFp(m, l2, l3, v144, v167, l3)
														mBase = m.M
														v196 = m.ExcPending
														if v196 != 0 {
															return int32(0)
														} else {
															if v195 == int32(0) {
																v271 = v167
																v272 = v144
																v273 = v173
																v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
																F_wolfSSL_Free(m, v272)
																mBase = m.M
																v277 = m.ExcPending
																if v277 != 0 {
																	return int32(0)
																} else {
																	v278 = v271
																	v280 = v273
																	if v278 == int32(0) {
																		v293 = v280
																		return v293
																	} else {
																		v284 = v278
																		v286 = v280
																		v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
																		F_wolfSSL_Free(m, v284)
																		mBase = m.M
																		v290 = m.ExcPending
																		if v290 != 0 {
																			return int32(0)
																		} else {
																			v293 = v286
																			return v293
																		}
																	}
																}
															} else {
																v200 = F_wolfSSL_EC_POINT_set_affine_coordinates_GFp(m, l2, l3, v144, v167, int32(0))
																mBase = m.M
																v201 = m.ExcPending
																if v201 != 0 {
																	return int32(0)
																} else {
																	if v200 == int32(0) {
																		v271 = v167
																		v272 = v144
																		v273 = v173
																		v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
																		F_wolfSSL_Free(m, v272)
																		mBase = m.M
																		v277 = m.ExcPending
																		if v277 != 0 {
																			return int32(0)
																		} else {
																			v278 = v271
																			v280 = v273
																			if v278 == int32(0) {
																				v293 = v280
																				return v293
																			} else {
																				v284 = v278
																				v286 = v280
																				v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
																				F_wolfSSL_Free(m, v284)
																				mBase = m.M
																				v290 = m.ExcPending
																				if v290 != 0 {
																					return int32(0)
																				} else {
																					v293 = v286
																					return v293
																				}
																			}
																		}
																	} else {
																		v204 = v167
																		v205 = v144
																		v208 = int32(0)
																		if l2 == v208 {
																			v259 = v208
																			v263 = v259
																		} else {
																			if l3 == int32(0) {
																				v259 = v208
																				v263 = v259
																			} else {
																				v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))))
																				if v214 == int32(0) {
																					v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																					if v217 == int32(0) {
																						v259 = v208
																						v263 = v259
																					} else {
																						v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																						if v220 != 0 {
																							v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
																							if v221 == int32(0) {
																								v246 = int32(0)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																								v263 = v246
																							} else {
																								v224 = F_sp_copy(m, v221, v217)
																								mBase = m.M
																								if v224 != 0 {
																									v246 = int32(0)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																									v263 = v246
																								} else {
																									v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																									if v226 != 0 {
																										v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
																										if v227 == int32(0) {
																											v246 = int32(0)
																											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																											v263 = v246
																										} else {
																											v232 = F_sp_copy(m, v227, v217+int32(2060))
																											mBase = m.M
																											if v232 != 0 {
																												v246 = int32(0)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																												v263 = v246
																											} else {
																												v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																												if v234 == int32(0) {
																													v250 = int32(1)
																													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																													v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																													v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																													v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																													mBase = m.M
																													v259 = base.B2i32(v256 == int32(0))
																													v263 = v259
																												} else {
																													v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																													if v237 == int32(0) {
																														v246 = int32(0)
																														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																														v263 = v246
																													} else {
																														v242 = F_sp_copy(m, v237, v217+int32(4120))
																														mBase = m.M
																														if v242 == int32(0) {
																															v250 = int32(1)
																															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																															v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																															v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																															v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																															mBase = m.M
																															v259 = base.B2i32(v256 == int32(0))
																															v263 = v259
																														} else {
																															v246 = int32(0)
																															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																															v263 = v246
																														}
																													}
																												}
																											}
																										}
																									} else {
																										v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																										if v234 == int32(0) {
																											v250 = int32(1)
																											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																											v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																											v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																											v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																											mBase = m.M
																											v259 = base.B2i32(v256 == int32(0))
																											v263 = v259
																										} else {
																											v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																											if v237 == int32(0) {
																												v246 = int32(0)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																												v263 = v246
																											} else {
																												v242 = F_sp_copy(m, v237, v217+int32(4120))
																												mBase = m.M
																												if v242 == int32(0) {
																													v250 = int32(1)
																													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																													v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																													v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																													v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																													mBase = m.M
																													v259 = base.B2i32(v256 == int32(0))
																													v263 = v259
																												} else {
																													v246 = int32(0)
																													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																													v263 = v246
																												}
																											}
																										}
																									}
																								}
																							}
																						} else {
																							v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																							if v226 != 0 {
																								v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
																								if v227 == int32(0) {
																									v246 = int32(0)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																									v263 = v246
																								} else {
																									v232 = F_sp_copy(m, v227, v217+int32(2060))
																									mBase = m.M
																									if v232 != 0 {
																										v246 = int32(0)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																										v263 = v246
																									} else {
																										v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																										if v234 == int32(0) {
																											v250 = int32(1)
																											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																											v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																											v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																											v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																											mBase = m.M
																											v259 = base.B2i32(v256 == int32(0))
																											v263 = v259
																										} else {
																											v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																											if v237 == int32(0) {
																												v246 = int32(0)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																												v263 = v246
																											} else {
																												v242 = F_sp_copy(m, v237, v217+int32(4120))
																												mBase = m.M
																												if v242 == int32(0) {
																													v250 = int32(1)
																													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																													v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																													v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																													v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																													mBase = m.M
																													v259 = base.B2i32(v256 == int32(0))
																													v263 = v259
																												} else {
																													v246 = int32(0)
																													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																													v263 = v246
																												}
																											}
																										}
																									}
																								}
																							} else {
																								v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																								if v234 == int32(0) {
																									v250 = int32(1)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																									v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																									v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																									v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																									mBase = m.M
																									v259 = base.B2i32(v256 == int32(0))
																									v263 = v259
																								} else {
																									v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																									if v237 == int32(0) {
																										v246 = int32(0)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																										v263 = v246
																									} else {
																										v242 = F_sp_copy(m, v237, v217+int32(4120))
																										mBase = m.M
																										if v242 == int32(0) {
																											v250 = int32(1)
																											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																											v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																											v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																											v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																											mBase = m.M
																											v259 = base.B2i32(v256 == int32(0))
																											v263 = v259
																										} else {
																											v246 = int32(0)
																											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																											v263 = v246
																										}
																									}
																								}
																							}
																						}
																					}
																				} else {
																					v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																					v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																					v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																					mBase = m.M
																					v259 = base.B2i32(v256 == int32(0))
																					v263 = v259
																				}
																			}
																		}
																		v264 = v204
																		v265 = v205
																		v268 = v263
																		if v265 == int32(0) {
																			v278 = v264
																			v280 = v268
																			if v278 == int32(0) {
																				v293 = v280
																				return v293
																			} else {
																				v284 = v278
																				v286 = v280
																				v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
																				F_wolfSSL_Free(m, v284)
																				mBase = m.M
																				v290 = m.ExcPending
																				if v290 != 0 {
																					return int32(0)
																				} else {
																					v293 = v286
																					return v293
																				}
																			}
																		} else {
																			v271 = v264
																			v272 = v265
																			v273 = v268
																			v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
																			F_wolfSSL_Free(m, v272)
																			mBase = m.M
																			v277 = m.ExcPending
																			if v277 != 0 {
																				return int32(0)
																			} else {
																				v278 = v271
																				v280 = v273
																				if v278 == int32(0) {
																					v293 = v280
																					return v293
																				} else {
																					v284 = v278
																					v286 = v280
																					v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
																					F_wolfSSL_Free(m, v284)
																					mBase = m.M
																					v290 = m.ExcPending
																					if v290 != 0 {
																						return int32(0)
																					} else {
																						v293 = v286
																						return v293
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
									} else {
										v111 = int32(1)
										v113 = int32(-1)
										if v108 == int32(0) {
											v136 = v113
											v139 = v136
										} else {
											v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 1))))
											if v116 == int32(1) {
												v136 = v113
												v139 = v136
											} else {
												v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 2))))
												if base.Ui32(int32(1)) < base.Ui32(v119) {
													v139 = int32(1)
												} else {
													if v119 == int32(0) {
														v139 = int32(-1)
													} else {
														v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 4)))
														if base.Ui32(v111) < base.Ui32(v129) {
															v136 = int32(1)
														} else {
															if base.Ui32(v129) < base.Ui32(v111) {
																v134 = int32(-1)
															} else {
																v134 = int32(0)
															}
															v136 = v134
														}
														v139 = v136
													}
												}
											}
										}
										if v139 != 0 {
											v144 = F_wolfSSL_Malloc(m, int32(2068))
											mBase = m.M
											v145 = m.ExcPending
											if v145 != 0 {
												return int32(0)
											} else {
												if v144 != 0 {
													v146 = int32(0)
													base.MemoryFill(m, v144, v146, int32(2068))
													v150 = v144 + int32(8)
													if v150 == v146 {
													} else {
														v154 = int32(0)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 2))) = uint16(v154)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 8, 4))) = v154
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 1))) = uint8(v154)
														v160 = int32(513)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 2, 2))) = uint16(v160)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v150
												} else {
												}
												v167 = F_wolfSSL_Malloc(m, int32(2068))
												mBase = m.M
												v168 = m.ExcPending
												if v168 != 0 {
													return int32(0)
												} else {
													if v167 == int32(0) {
														v171 = int32(0)
														v264 = v171
														v265 = v144
														v268 = v171
														if v265 == int32(0) {
															v278 = v264
															v280 = v268
															if v278 == int32(0) {
																v293 = v280
																return v293
															} else {
																v284 = v278
																v286 = v280
																v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
																F_wolfSSL_Free(m, v284)
																mBase = m.M
																v290 = m.ExcPending
																if v290 != 0 {
																	return int32(0)
																} else {
																	v293 = v286
																	return v293
																}
															}
														} else {
															v271 = v264
															v272 = v265
															v273 = v268
															v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
															F_wolfSSL_Free(m, v272)
															mBase = m.M
															v277 = m.ExcPending
															if v277 != 0 {
																return int32(0)
															} else {
																v278 = v271
																v280 = v273
																if v278 == int32(0) {
																	v293 = v280
																	return v293
																} else {
																	v284 = v278
																	v286 = v280
																	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
																	F_wolfSSL_Free(m, v284)
																	mBase = m.M
																	v290 = m.ExcPending
																	if v290 != 0 {
																		return int32(0)
																	} else {
																		v293 = v286
																		return v293
																	}
																}
															}
														}
													} else {
														v173 = int32(0)
														base.MemoryFill(m, v167, v173, int32(2068))
														v178 = v167 + int32(8)
														if v178 == v173 {
														} else {
															v182 = int32(0)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 2))) = uint16(v182)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4))) = v182
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 1))) = uint8(v182)
															v188 = int32(513)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 2, 2))) = uint16(v188)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4))) = v178
														if v144 == int32(0) {
															v284 = v167
															v286 = v173
															v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
															F_wolfSSL_Free(m, v284)
															mBase = m.M
															v290 = m.ExcPending
															if v290 != 0 {
																return int32(0)
															} else {
																v293 = v286
																return v293
															}
														} else {
															v195 = F_wolfSSL_EC_POINT_get_affine_coordinates_GFp(m, l2, l3, v144, v167, l3)
															mBase = m.M
															v196 = m.ExcPending
															if v196 != 0 {
																return int32(0)
															} else {
																if v195 == int32(0) {
																	v271 = v167
																	v272 = v144
																	v273 = v173
																	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
																	F_wolfSSL_Free(m, v272)
																	mBase = m.M
																	v277 = m.ExcPending
																	if v277 != 0 {
																		return int32(0)
																	} else {
																		v278 = v271
																		v280 = v273
																		if v278 == int32(0) {
																			v293 = v280
																			return v293
																		} else {
																			v284 = v278
																			v286 = v280
																			v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
																			F_wolfSSL_Free(m, v284)
																			mBase = m.M
																			v290 = m.ExcPending
																			if v290 != 0 {
																				return int32(0)
																			} else {
																				v293 = v286
																				return v293
																			}
																		}
																	}
																} else {
																	v200 = F_wolfSSL_EC_POINT_set_affine_coordinates_GFp(m, l2, l3, v144, v167, int32(0))
																	mBase = m.M
																	v201 = m.ExcPending
																	if v201 != 0 {
																		return int32(0)
																	} else {
																		if v200 == int32(0) {
																			v271 = v167
																			v272 = v144
																			v273 = v173
																			v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
																			F_wolfSSL_Free(m, v272)
																			mBase = m.M
																			v277 = m.ExcPending
																			if v277 != 0 {
																				return int32(0)
																			} else {
																				v278 = v271
																				v280 = v273
																				if v278 == int32(0) {
																					v293 = v280
																					return v293
																				} else {
																					v284 = v278
																					v286 = v280
																					v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
																					F_wolfSSL_Free(m, v284)
																					mBase = m.M
																					v290 = m.ExcPending
																					if v290 != 0 {
																						return int32(0)
																					} else {
																						v293 = v286
																						return v293
																					}
																				}
																			}
																		} else {
																			v204 = v167
																			v205 = v144
																			v208 = int32(0)
																			if l2 == v208 {
																				v259 = v208
																				v263 = v259
																			} else {
																				if l3 == int32(0) {
																					v259 = v208
																					v263 = v259
																				} else {
																					v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))))
																					if v214 == int32(0) {
																						v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																						if v217 == int32(0) {
																							v259 = v208
																							v263 = v259
																						} else {
																							v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																							if v220 != 0 {
																								v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
																								if v221 == int32(0) {
																									v246 = int32(0)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																									v263 = v246
																								} else {
																									v224 = F_sp_copy(m, v221, v217)
																									mBase = m.M
																									if v224 != 0 {
																										v246 = int32(0)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																										v263 = v246
																									} else {
																										v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																										if v226 != 0 {
																											v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
																											if v227 == int32(0) {
																												v246 = int32(0)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																												v263 = v246
																											} else {
																												v232 = F_sp_copy(m, v227, v217+int32(2060))
																												mBase = m.M
																												if v232 != 0 {
																													v246 = int32(0)
																													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																													v263 = v246
																												} else {
																													v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																													if v234 == int32(0) {
																														v250 = int32(1)
																														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																														v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																														v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																														v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																														mBase = m.M
																														v259 = base.B2i32(v256 == int32(0))
																														v263 = v259
																													} else {
																														v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																														if v237 == int32(0) {
																															v246 = int32(0)
																															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																															v263 = v246
																														} else {
																															v242 = F_sp_copy(m, v237, v217+int32(4120))
																															mBase = m.M
																															if v242 == int32(0) {
																																v250 = int32(1)
																																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																																v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																																v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																																v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																																mBase = m.M
																																v259 = base.B2i32(v256 == int32(0))
																																v263 = v259
																															} else {
																																v246 = int32(0)
																																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																																v263 = v246
																															}
																														}
																													}
																												}
																											}
																										} else {
																											v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																											if v234 == int32(0) {
																												v250 = int32(1)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																												v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																												v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																												v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																												mBase = m.M
																												v259 = base.B2i32(v256 == int32(0))
																												v263 = v259
																											} else {
																												v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																												if v237 == int32(0) {
																													v246 = int32(0)
																													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																													v263 = v246
																												} else {
																													v242 = F_sp_copy(m, v237, v217+int32(4120))
																													mBase = m.M
																													if v242 == int32(0) {
																														v250 = int32(1)
																														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																														v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																														v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																														v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																														mBase = m.M
																														v259 = base.B2i32(v256 == int32(0))
																														v263 = v259
																													} else {
																														v246 = int32(0)
																														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																														v263 = v246
																													}
																												}
																											}
																										}
																									}
																								}
																							} else {
																								v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																								if v226 != 0 {
																									v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
																									if v227 == int32(0) {
																										v246 = int32(0)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																										v263 = v246
																									} else {
																										v232 = F_sp_copy(m, v227, v217+int32(2060))
																										mBase = m.M
																										if v232 != 0 {
																											v246 = int32(0)
																											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																											v263 = v246
																										} else {
																											v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																											if v234 == int32(0) {
																												v250 = int32(1)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																												v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																												v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																												v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																												mBase = m.M
																												v259 = base.B2i32(v256 == int32(0))
																												v263 = v259
																											} else {
																												v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																												if v237 == int32(0) {
																													v246 = int32(0)
																													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																													v263 = v246
																												} else {
																													v242 = F_sp_copy(m, v237, v217+int32(4120))
																													mBase = m.M
																													if v242 == int32(0) {
																														v250 = int32(1)
																														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																														v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																														v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																														v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																														mBase = m.M
																														v259 = base.B2i32(v256 == int32(0))
																														v263 = v259
																													} else {
																														v246 = int32(0)
																														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																														v263 = v246
																													}
																												}
																											}
																										}
																									}
																								} else {
																									v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																									if v234 == int32(0) {
																										v250 = int32(1)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																										v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																										v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																										v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																										mBase = m.M
																										v259 = base.B2i32(v256 == int32(0))
																										v263 = v259
																									} else {
																										v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																										if v237 == int32(0) {
																											v246 = int32(0)
																											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																											v263 = v246
																										} else {
																											v242 = F_sp_copy(m, v237, v217+int32(4120))
																											mBase = m.M
																											if v242 == int32(0) {
																												v250 = int32(1)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																												v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																												v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																												v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																												mBase = m.M
																												v259 = base.B2i32(v256 == int32(0))
																												v263 = v259
																											} else {
																												v246 = int32(0)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																												v263 = v246
																											}
																										}
																									}
																								}
																							}
																						}
																					} else {
																						v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																						v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																						v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																						mBase = m.M
																						v259 = base.B2i32(v256 == int32(0))
																						v263 = v259
																					}
																				}
																			}
																			v264 = v204
																			v265 = v205
																			v268 = v263
																			if v265 == int32(0) {
																				v278 = v264
																				v280 = v268
																				if v278 == int32(0) {
																					v293 = v280
																					return v293
																				} else {
																					v284 = v278
																					v286 = v280
																					v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
																					F_wolfSSL_Free(m, v284)
																					mBase = m.M
																					v290 = m.ExcPending
																					if v290 != 0 {
																						return int32(0)
																					} else {
																						v293 = v286
																						return v293
																					}
																				}
																			} else {
																				v271 = v264
																				v272 = v265
																				v273 = v268
																				v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
																				F_wolfSSL_Free(m, v272)
																				mBase = m.M
																				v277 = m.ExcPending
																				if v277 != 0 {
																					return int32(0)
																				} else {
																					v278 = v271
																					v280 = v273
																					if v278 == int32(0) {
																						v293 = v280
																						return v293
																					} else {
																						v284 = v278
																						v286 = v280
																						v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
																						F_wolfSSL_Free(m, v284)
																						mBase = m.M
																						v290 = m.ExcPending
																						if v290 != 0 {
																							return int32(0)
																						} else {
																							v293 = v286
																							return v293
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
										} else {
											v140 = int32(0)
											v204 = v140
											v205 = v140
											v208 = int32(0)
											if l2 == v208 {
												v259 = v208
												v263 = v259
											} else {
												if l3 == int32(0) {
													v259 = v208
													v263 = v259
												} else {
													v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))))
													if v214 == int32(0) {
														v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
														if v217 == int32(0) {
															v259 = v208
															v263 = v259
														} else {
															v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
															if v220 != 0 {
																v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
																if v221 == int32(0) {
																	v246 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																	v263 = v246
																} else {
																	v224 = F_sp_copy(m, v221, v217)
																	mBase = m.M
																	if v224 != 0 {
																		v246 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																		v263 = v246
																	} else {
																		v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																		if v226 != 0 {
																			v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
																			if v227 == int32(0) {
																				v246 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																				v263 = v246
																			} else {
																				v232 = F_sp_copy(m, v227, v217+int32(2060))
																				mBase = m.M
																				if v232 != 0 {
																					v246 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																					v263 = v246
																				} else {
																					v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																					if v234 == int32(0) {
																						v250 = int32(1)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																						v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																						v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																						v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																						mBase = m.M
																						v259 = base.B2i32(v256 == int32(0))
																						v263 = v259
																					} else {
																						v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																						if v237 == int32(0) {
																							v246 = int32(0)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																							v263 = v246
																						} else {
																							v242 = F_sp_copy(m, v237, v217+int32(4120))
																							mBase = m.M
																							if v242 == int32(0) {
																								v250 = int32(1)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																								v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																								v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																								v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																								mBase = m.M
																								v259 = base.B2i32(v256 == int32(0))
																								v263 = v259
																							} else {
																								v246 = int32(0)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																								v263 = v246
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																			if v234 == int32(0) {
																				v250 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																				v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																				v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																				v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																				mBase = m.M
																				v259 = base.B2i32(v256 == int32(0))
																				v263 = v259
																			} else {
																				v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																				if v237 == int32(0) {
																					v246 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																					v263 = v246
																				} else {
																					v242 = F_sp_copy(m, v237, v217+int32(4120))
																					mBase = m.M
																					if v242 == int32(0) {
																						v250 = int32(1)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																						v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																						v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																						v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																						mBase = m.M
																						v259 = base.B2i32(v256 == int32(0))
																						v263 = v259
																					} else {
																						v246 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																						v263 = v246
																					}
																				}
																			}
																		}
																	}
																}
															} else {
																v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
																if v226 != 0 {
																	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
																	if v227 == int32(0) {
																		v246 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																		v263 = v246
																	} else {
																		v232 = F_sp_copy(m, v227, v217+int32(2060))
																		mBase = m.M
																		if v232 != 0 {
																			v246 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																			v263 = v246
																		} else {
																			v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																			if v234 == int32(0) {
																				v250 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																				v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																				v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																				v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																				mBase = m.M
																				v259 = base.B2i32(v256 == int32(0))
																				v263 = v259
																			} else {
																				v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																				if v237 == int32(0) {
																					v246 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																					v263 = v246
																				} else {
																					v242 = F_sp_copy(m, v237, v217+int32(4120))
																					mBase = m.M
																					if v242 == int32(0) {
																						v250 = int32(1)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																						v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																						v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																						v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																						mBase = m.M
																						v259 = base.B2i32(v256 == int32(0))
																						v263 = v259
																					} else {
																						v246 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																						v263 = v246
																					}
																				}
																			}
																		}
																	}
																} else {
																	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
																	if v234 == int32(0) {
																		v250 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																		v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																		v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																		v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																		mBase = m.M
																		v259 = base.B2i32(v256 == int32(0))
																		v263 = v259
																	} else {
																		v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
																		if v237 == int32(0) {
																			v246 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																			v263 = v246
																		} else {
																			v242 = F_sp_copy(m, v237, v217+int32(4120))
																			mBase = m.M
																			if v242 == int32(0) {
																				v250 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v250)
																				v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
																				v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																				v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
																				mBase = m.M
																				v259 = base.B2i32(v256 == int32(0))
																				v263 = v259
																			} else {
																				v246 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v246)
																				v263 = v246
																			}
																		}
																	}
																}
															}
														}
													} else {
														v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
														v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														v256 = F_wc_ecc_point_is_on_curve(m, v254, v255)
														mBase = m.M
														v259 = base.B2i32(v256 == int32(0))
														v263 = v259
													}
												}
											}
											v264 = v204
											v265 = v205
											v268 = v263
											if v265 == int32(0) {
												v278 = v264
												v280 = v268
												if v278 == int32(0) {
													v293 = v280
													return v293
												} else {
													v284 = v278
													v286 = v280
													v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
													F_wolfSSL_Free(m, v284)
													mBase = m.M
													v290 = m.ExcPending
													if v290 != 0 {
														return int32(0)
													} else {
														v293 = v286
														return v293
													}
												}
											} else {
												v271 = v264
												v272 = v265
												v273 = v268
												v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
												F_wolfSSL_Free(m, v272)
												mBase = m.M
												v277 = m.ExcPending
												if v277 != 0 {
													return int32(0)
												} else {
													v278 = v271
													v280 = v273
													if v278 == int32(0) {
														v293 = v280
														return v293
													} else {
														v284 = v278
														v286 = v280
														v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
														F_wolfSSL_Free(m, v284)
														mBase = m.M
														v290 = m.ExcPending
														if v290 != 0 {
															return int32(0)
														} else {
															v293 = v286
															return v293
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
		}
	}
}
func F_wolfSSL_FreeSession(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116, v116__h uint64
	_, _ = v116, v116__h
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152, v152__h uint64
	_, _ = v152, v152__h
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	if l1 == v3 {
		v74 = v3
	} else {
		if base.Ui32(l1) < base.Ui32(int32(18980256)) {
			v74 = l1
		} else {
			if base.Ui32(int32(18997856)) <= base.Ui32(l1) {
				v74 = l1
			} else {
				v19 = F_wc_LockMutex(m, int32(18980224))
				mBase = m.M
				if v19 != 0 {
					v74 = v3
				} else {
					v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
					if base.Ui32(int32(10)) < base.Ui32(v20) {
						v68 = v3
					} else {
						v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
						if base.Ui32(int32(2)) < base.Ui32(v23) {
							v68 = v3
						} else {
							v26 = base.AtomicFence(m)
							v28 = F_wc_LockMutex(m, int32(18972976))
							mBase = m.M
							if v28 != 0 {
								v68 = v3
							} else {
								v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
								v30 = base.AtomicFence(m)
								v37 = v20*int32(656) + int32(18973008) + v29*int32(216)
								v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 108, 1))))
								if v38 == int32(0) {
									v63 = v3
								} else {
									v46 = F_wc_Md5Hash(m, v37+int32(76), int32(32), v10)
									mBase = m.M
									if v46 != 0 {
										v63 = v3
									} else {
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
										v55 = int32(8)
										if v48 == int32(base.Ui32((v49^base.I32_rotr(v49, int32(16)))&int32(-16711936))>>(uint(v55)%32))^base.I32_rotr(v49, v55) {
											v61 = v37 + int32(8)
										} else {
											v61 = int32(0)
										}
										v63 = v61
									}
								}
								v66 = F_wc_UnLockMutex(m, int32(18972976))
								mBase = m.M
								v68 = v63
							}
						}
					}
					v72 = F_wc_UnLockMutex(m, int32(18980224))
					mBase = m.M
					v74 = v68
				}
			}
		}
	}
	m.G0 = v10 - int32(-64)
	if v74 == int32(0) {
		return
	} else {
		v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
		if int32(0) < v82 {
			v86 = v74 + int32(8)
			v87 = int32(1)
			v89 = base.AtomicRmwSub32(m, v86, int32(0), v87)
			if v89 != v87 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = int32(0)
				v95 = int32(3)
				v96 = base.AtomicFence(m)
				v98 = v74 + int32(101)
				if v98&v95 != 0 {
					v101 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 101, 1))) = uint8(v101)
					v104 = v74 + int32(102)
					if v104&int32(3) == v101 {
						v130 = v104
						v131 = v95
					} else {
						v109 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 102, 1))) = uint8(v109)
						v112 = v74 + int32(103)
						if v112&int32(3) != 0 {
							v125 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 103, 1))) = uint8(v125)
							v130 = v74 + int32(104)
							v131 = int32(1)
						} else {
							v130 = v112
							v131 = int32(2)
						}
					}
					v132 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 40, 4))) = v132
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 32, 8))) = int64(0)
					v136, v136__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v130, int32(16), v136, v136__h)
					base.Simd_p_v128_store(m, v130, v132, v136, v136__h)
					if v131 == v132 {
					} else {
						base.MemoryFill(m, v130+int32(44), int32(0), v131)
					}
				} else {
					v116, v116__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v98, int32(32), v116, v116__h)
					base.Simd_p_v128_store(m, v98, int32(16), v116, v116__h)
					base.Simd_p_v128_store(m, v98, int32(0), v116, v116__h)
				}
				v150 = base.AtomicFence(m)
				v151 = base.AtomicFence(m)
				v152, v152__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v74, int32(84), v152, v152__h)
				base.Simd_p_v128_store(m, v74, int32(68), v152, v152__h)
				v158 = base.AtomicFence(m)
				v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
				if v159 != int32(3) {
					return
				} else {
					F_wolfSSL_Free(m, v74)
					mBase = m.M
					v163 = m.ExcPending
					if v163 != 0 {
						return
					} else {
						return
					}
				}
			}
		} else {
			v95 = int32(3)
			v96 = base.AtomicFence(m)
			v98 = v74 + int32(101)
			if v98&v95 != 0 {
				v101 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 101, 1))) = uint8(v101)
				v104 = v74 + int32(102)
				if v104&int32(3) == v101 {
					v130 = v104
					v131 = v95
				} else {
					v109 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 102, 1))) = uint8(v109)
					v112 = v74 + int32(103)
					if v112&int32(3) != 0 {
						v125 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 103, 1))) = uint8(v125)
						v130 = v74 + int32(104)
						v131 = int32(1)
					} else {
						v130 = v112
						v131 = int32(2)
					}
				}
				v132 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 40, 4))) = v132
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 32, 8))) = int64(0)
				v136, v136__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v130, int32(16), v136, v136__h)
				base.Simd_p_v128_store(m, v130, v132, v136, v136__h)
				if v131 == v132 {
				} else {
					base.MemoryFill(m, v130+int32(44), int32(0), v131)
				}
			} else {
				v116, v116__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v98, int32(32), v116, v116__h)
				base.Simd_p_v128_store(m, v98, int32(16), v116, v116__h)
				base.Simd_p_v128_store(m, v98, int32(0), v116, v116__h)
			}
			v150 = base.AtomicFence(m)
			v151 = base.AtomicFence(m)
			v152, v152__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v74, int32(84), v152, v152__h)
			base.Simd_p_v128_store(m, v74, int32(68), v152, v152__h)
			v158 = base.AtomicFence(m)
			v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
			if v159 != int32(3) {
				return
			} else {
				F_wolfSSL_Free(m, v74)
				mBase = m.M
				v163 = m.ExcPending
				if v163 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}
func F_wolfSSL_GetIOWriteCtx(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		return v6
	}
}
func F_wolfSSL_GetOutputSize(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(-173)
	if l0 == int32(0) {
		v44 = v10
		m.G0 = v8 + int32(16)
		return v44
	} else {
		if l1 < int32(0) {
			v44 = v10
			m.G0 = v8 + int32(16)
			return v44
		} else {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
			if v15 != int32(16) {
				v44 = v10
				m.G0 = v8 + int32(16)
				return v44
			} else {
				if l0 != 0 {
					v22 = int32(16384)
				} else {
					v22 = int32(-173)
				}
				if base.Ui32(v22) < base.Ui32(int32(16385)) {
					v25 = int32(-1)
				} else {
					v25 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v25
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				v28 = v22 & v27
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				v34 = v28 | (v29^int32(-1))&int32(16384)
				if v28 < int32(0) {
					v44 = v34
					m.G0 = v8 + int32(16)
					return v44
				} else {
					if base.Ui32(v34) < base.Ui32(l1) {
						v44 = int32(-412)
						m.G0 = v8 + int32(16)
						return v44
					} else {
						v40 = F_wolfssl_local_GetRecordSize(m, l0, l1, int32(1))
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							v44 = v40
							m.G0 = v8 + int32(16)
							return v44
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_MD5_Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v83 int32
	_ = v83
	var v84, v84__h uint64
	_, _ = v84, v84__h
	var v87 int32
	_ = v87
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v91 int32
	_ = v91
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v121 int32
	_ = v121
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(-173)
	if l0 == int32(0) {
		v121 = v13
	} else {
		if l2 != 0 {
			v17 = l1
		} else {
			v17 = int32(1)
		}
		if v17 == int32(0) {
			v121 = v13
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if base.Ui32(int32(63)) < base.Ui32(v21) {
				v121 = int32(-132)
			} else {
				v24 = int32(0)
				if l1|l2 == v24 {
					v121 = v24
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v29 = v28 + l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v29
					if base.Ui32(v29) < base.Ui32(v28) {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v32 + int32(1)
					} else {
					}
					v37 = l0 + int32(12)
					if v21 == int32(0) {
						v65 = l1
						v66 = l2
					} else {
						v43 = int32(64) - v21
						if base.Ui32(v43) <= base.Ui32(l2) {
							v45 = int32(-1)
						} else {
							v45 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v45
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
						v53 = v47&v43 | l2&(v49^int32(-1))
						if v53 != 0 {
							base.MemoryCopy(m, v37+v21, l1, v53)
						} else {
						}
						v56 = v53 + v21
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v56
						v58 = l2 - v53
						v59 = l1 + v53
						if v56 != int32(64) {
							v65 = v59
							v66 = v58
						} else {
							F_Transform_1(m, l0, v37)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
							v65 = v59
							v66 = v58
						}
					}
					if base.Ui32(int32(64)) <= base.Ui32(v66) {
						v72 = v65
						v73 = v66
						for {
							v79 = int32(48)
							v83 = int32(32)
							v87 = int32(16)
							v91 = int32(0)
							base.Simd_p_fx23(m, v72, v37)
							F_Transform_1(m, l0, v37)
							mBase = m.M
							v96 = int32(-64)
							v97 = v72 - v96
							v99 = v73 + v96
							if base.Ui32(int32(63)) < base.Ui32(v99) {
								v72 = v97
								v73 = v99
								continue
							} else {
								break
							}
							break
						}
						v103 = v97
						v104 = v99
					} else {
						v103 = v65
						v104 = v66
					}
					if v104 == int32(0) {
						v121 = v24
					} else {
						if v104 != 0 {
							base.MemoryCopy(m, v37, v103, v104)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v104
						v121 = v24
					}
				}
			}
		}
	}
	m.G0 = v11 + int32(16)
	return base.B2i32(v121 == int32(0))
}
func F_wolfSSL_PKCS5_PBKDF2_HMAC_SHA1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	if l0 == int32(0) {
		v17 = int32(8953159)
		v18 = int32(0)
	} else {
		if l1 != int32(-1) {
			v17 = l0
			v18 = l1
		} else {
			v16 = F_strlen(m, l0)
			v17 = l0
			v18 = v16
		}
	}
	v22 = F_wc_PBKDF2_ex(m, l6, v17, v18, l2, l3, l4, l5, int32(4), int32(0), int32(-2))
	return base.B2i32(v22 == int32(0))
}
func F_wolfSSL_Realloc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998132, 0, 4)))
	if v5 != 0 {
		v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			return v6
		}
	} else {
		v11 = F___wrap_realloc(m, l0, l1)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v11
		}
	}
}
func F_wolfSSL_SHA1_Transform(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	v3 = F_wolfSSL_SHA_Transform(m, l0, l1)
	return v3
}
func F_wolfSSL_SHA224_Final(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	var v70 int32
	_ = v70
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	var v97 int32
	_ = v97
	var v98, v98__h uint64
	_, _ = v98, v98__h
	var v106, v106__h uint64
	_, _ = v106, v106__h
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v141 int32
	_ = v141
	v4 = int32(-173)
	if l1 == int32(0) {
		v112 = v4
	} else {
		if l0 == int32(0) {
			v112 = v4
		} else {
			v9 = F_Sha256Final(m, l1)
			mBase = m.M
			if v9 != 0 {
				v112 = v9
			} else {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v11 = int32(16)
				v14 = int32(-16711936)
				v16 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(base.Ui32((v10^base.I32_rotr(v10, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v10, v16)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(base.Ui32((v22^base.I32_rotr(v22, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v22, v16)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(base.Ui32((v34^base.I32_rotr(v34, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v34, v16)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(base.Ui32((v46^base.I32_rotr(v46, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v46, v16)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(base.Ui32((v58^base.I32_rotr(v58, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v58, v16)
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(base.Ui32((v70^base.I32_rotr(v70, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v70, v16)
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				v92 = int32(base.Ui32((v82^base.I32_rotr(v82, v11))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(v82, v16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v92
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v92
				v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v95
				v97 = int32(0)
				base.Simd_p_fx0(m, l1, l0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4))) = v97
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = int64(0)
				v106, v106__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
				base.Simd_p_v128_store(m, l1, v97, v106, v106__h)
				v109, v109__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
				base.Simd_p_v128_store(m, l1, v11, v109, v109__h)
				v112 = v97
			}
		}
	}
	if l1 != 0 {
		v115 = base.AtomicFence(m)
		v117 = l1 & int32(3)
		if v117 == int32(0) {
			base.MemoryFill(m, l1, int32(0), int32(112))
		} else {
			v124 = int32(4) - v117
			if v124 != 0 {
				base.MemoryFill(m, l1, int32(0), v124)
			} else {
			}
			v127 = l1 + v124
			v128 = int32(0)
			base.MemoryFill(m, v127, v128, int32(108))
			if v117 == v128 {
			} else {
				if v117 == int32(0) {
				} else {
					base.MemoryFill(m, v127+int32(108), int32(0), v117)
				}
			}
		}
		v141 = base.AtomicFence(m)
	} else {
	}
	return base.B2i32(v112 == int32(0))
}
func F_wolfSSL_SetHsDoneCb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_SetTmpDH(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v6 int32
	_ = v6
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	v6 = int32(0)
	if l0 == v6 {
		v41 = v6
		return v41
	} else {
		if l1 == int32(0) {
			v41 = v6
			return v41
		} else {
			if l3 == int32(0) {
				v41 = v6
				return v41
			} else {
				v16 = int32(-125)
				v17 = F_wolfSSL_Malloc(m, l2)
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					v21 = F_wolfSSL_Malloc(m, l4)
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						if v17 == int32(0) {
							v31 = v16
							v32 = int32(1)
							if v31 == v32 {
								v41 = v32
								return v41
							} else {
								if v17 != 0 {
									F_wolfSSL_Free(m, v17)
									v36 = m.ExcPending
									if v36 != 0 {
										return int32(0)
									} else {
										if v21 != 0 {
											F_wolfSSL_Free(m, v21)
											v38 = m.ExcPending
											if v38 != 0 {
												return int32(0)
											} else {
												v41 = v31
												return v41
											}
										} else {
											v41 = v31
											return v41
										}
									}
								} else {
									if v21 != 0 {
										F_wolfSSL_Free(m, v21)
										v38 = m.ExcPending
										if v38 != 0 {
											return int32(0)
										} else {
											v41 = v31
											return v41
										}
									} else {
										v41 = v31
										return v41
									}
								}
							}
						} else {
							if v21 == int32(0) {
								v31 = v16
								v32 = int32(1)
								if v31 == v32 {
									v41 = v32
									return v41
								} else {
									if v17 != 0 {
										F_wolfSSL_Free(m, v17)
										v36 = m.ExcPending
										if v36 != 0 {
											return int32(0)
										} else {
											if v21 != 0 {
												F_wolfSSL_Free(m, v21)
												v38 = m.ExcPending
												if v38 != 0 {
													return int32(0)
												} else {
													v41 = v31
													return v41
												}
											} else {
												v41 = v31
												return v41
											}
										}
									} else {
										if v21 != 0 {
											F_wolfSSL_Free(m, v21)
											v38 = m.ExcPending
											if v38 != 0 {
												return int32(0)
											} else {
												v41 = v31
												return v41
											}
										} else {
											v41 = v31
											return v41
										}
									}
								}
							} else {
								if l2 != 0 {
									base.MemoryCopy(m, v17, l1, l2)
								} else {
								}
								if l4 != 0 {
									base.MemoryCopy(m, v21, l3, l4)
								} else {
								}
								v29 = F_wolfssl_set_tmp_dh(m, l0, v17, l2, v21, l4)
								v30 = m.ExcPending
								if v30 != 0 {
									return int32(0)
								} else {
									v31 = v29
									v32 = int32(1)
									if v31 == v32 {
										v41 = v32
										return v41
									} else {
										if v17 != 0 {
											F_wolfSSL_Free(m, v17)
											v36 = m.ExcPending
											if v36 != 0 {
												return int32(0)
											} else {
												if v21 != 0 {
													F_wolfSSL_Free(m, v21)
													v38 = m.ExcPending
													if v38 != 0 {
														return int32(0)
													} else {
														v41 = v31
														return v41
													}
												} else {
													v41 = v31
													return v41
												}
											}
										} else {
											if v21 != 0 {
												F_wolfSSL_Free(m, v21)
												v38 = m.ExcPending
												if v38 != 0 {
													return int32(0)
												} else {
													v41 = v31
													return v41
												}
											} else {
												v41 = v31
												return v41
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
func F_wolfSSL_SetVersion(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v465 int32
	_ = v465
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v525 int32
	_ = v525
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(-173)
	if l0 == int32(0) {
		v525 = v12
		m.G0 = v10 + int32(16)
		return v525
	} else {
		switch l1 - int32(1) {
		case 0:
			v19 = int32(259)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(14))), 0, 2))) = uint16(v19)
			v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))) = uint16(v21)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v41 & int32(-16385)
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
			v47 = F_AllocateSuites(m, l0)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				if v47 != 0 {
					v525 = int32(0)
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
					v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 2))) = uint16(v54)
					v56 = int32(1)
					v58 = v10 + int32(6)
					v64 = int32(base.Ui32(v52)>>(uint(int32(30))%32)) & v56
					v66 = int32(base.Ui32(v52) >> (uint(int32(31)) % 32))
					v70 = int32(base.Ui32(v52)>>(uint(int32(29))%32)) & v56
					if v51 == int32(0) {
					} else {
						v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 348, 1))))
						if v95&int32(1) != 0 {
						} else {
							v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
							v99 = int32(3)
							v100 = base.B2i32(v98 == v99)
							v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 1))))
							v104 = v100 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v101))
							if base.B2i32(base.Ui32(v99) < base.Ui32(v101))&v100 != 0 {
								v108 = int32(531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 2))) = uint16(v108)
								v115 = int32(275)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 6, 2))) = uint16(v115)
								v120 = int32(787)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(8))), 0, 2))) = uint16(v120)
								v128 = int32(1)
								v130 = int32(6)
							} else {
								v128 = int32(1)
								v130 = int32(0)
							}
							v131 = int32(0)
							v140 = base.B2i32(v70 != v131) & v104
							if v140 == v131 {
								v159 = v130
								v162 = v131
							} else {
								v144 = v51 + int32(4)
								v146 = int32(11456)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v130)), 0, 2))) = uint16(v146)
								v149 = v130 + int32(2)
								if v128 == int32(0) {
									v159 = v149
									v162 = int32(0)
								} else {
									v154 = int32(11200)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v144)), 0, 2))) = uint16(v154)
									v159 = v130 + int32(4)
									v162 = int32(1)
								}
							}
							v163 = int32(0)
							v165 = int32(1) & (base.B2i32(v53&v56 == v131) | base.B2i32(int32(base.Ui32(v52)>>(uint(int32(8))%32))&int32(3) != v131))
							v169 = (v165 | base.B2i32(v66 != v163)) & v104
							if v169 == v163 {
								v185 = v159
								v187 = v131
							} else {
								v173 = int32(12480)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v159)), 4, 2))) = uint16(v173)
								v176 = v159 + int32(2)
								if v128 == int32(0) {
									v185 = v176
									v187 = v131
								} else {
									v180 = int32(12224)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v176)), 4, 2))) = uint16(v180)
									v185 = v159 + int32(4)
									v187 = int32(1)
								}
							}
							v188 = v104 & v165
							v189 = int32(0)
							v194 = v165 & (base.B2i32(v64 != v189) & v104)
							if v194 == v189 {
								v213 = v185
								v216 = v189
							} else {
								v198 = v51 + int32(4)
								v200 = int32(40704)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v185)), 0, 2))) = uint16(v200)
								v203 = v185 + int32(2)
								if v128 == int32(0) {
									v213 = v203
									v216 = int32(0)
								} else {
									v208 = int32(40448)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+v198)), 0, 2))) = uint16(v208)
									v213 = v185 + int32(4)
									v216 = int32(1)
								}
							}
							v219 = int32(1) & v188
							if v219 == int32(0) {
								v237 = v213
								v239 = v189
							} else {
								v223 = v51 + int32(4)
								v225 = int32(40192)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+v213)), 0, 2))) = uint16(v225)
								v228 = v213 + int32(2)
								if v128 == int32(0) {
									v237 = v228
									v239 = v189
								} else {
									v232 = int32(39936)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v223)), 0, 2))) = uint16(v232)
									v237 = v213 + int32(4)
									v239 = int32(1)
								}
							}
							if v140 != 0 {
								v242 = int32(43468)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v237)), 4, 2))) = uint16(v242)
								v246 = v237 + int32(2)
							} else {
								v246 = v237
							}
							if v169 != 0 {
								v248 = int32(43212)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v246)), 4, 2))) = uint16(v248)
								v252 = v246 + int32(2)
							} else {
								v252 = v246
							}
							if v188 != 0 {
								v254 = int32(43724)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v252)), 4, 2))) = uint16(v254)
								v258 = v252 + int32(2)
							} else {
								v258 = v252
							}
							if v187 != 0 {
								v260 = int32(10176)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v258)), 4, 2))) = uint16(v260)
								v264 = v258 + int32(2)
							} else {
								v264 = v258
							}
							if v162 != 0 {
								v266 = int32(9152)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v264)), 4, 2))) = uint16(v266)
								v270 = v264 + int32(2)
							} else {
								v270 = v264
							}
							if v169 != 0 {
								v274 = int32(10432)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v270)), 4, 2))) = uint16(v274)
								v278 = v270 + int32(2)
							} else {
								v278 = v270
							}
							v279 = base.B2i32(v101 != int32(0)) & v100
							if v140 != 0 {
								v281 = int32(9408)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v278)), 4, 2))) = uint16(v281)
								v285 = v278 + int32(2)
							} else {
								v285 = v278
							}
							v288 = base.B2i32(v70 != int32(0)) & v279
							v291 = v288 & int32(1)
							if v291 != 0 {
								v293 = int32(2752)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v285)), 4, 2))) = uint16(v293)
								v297 = v285 + int32(2)
							} else {
								v297 = v285
							}
							if v128&v288 == int32(0) {
								v308 = v297
							} else {
								v304 = int32(2496)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v297)), 4, 2))) = uint16(v304)
								v308 = v297 + int32(2)
							}
							if v291 != 0 {
								v312 = int32(2240)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v308&int32(65535))), 4, 2))) = uint16(v312)
								v316 = v308 + int32(2)
							} else {
								v316 = v308
							}
							v320 = (v165 | base.B2i32(v66 != int32(0))) & v279
							v323 = v320 & int32(1)
							if v323 != 0 {
								v327 = int32(5312)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v316&int32(65535))), 4, 2))) = uint16(v327)
								v331 = v316 + int32(2)
							} else {
								v331 = v316
							}
							if v320&v128 == int32(0) {
								v344 = v331
							} else {
								v340 = int32(5056)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v331&int32(65535))), 4, 2))) = uint16(v340)
								v344 = v331 + int32(2)
							}
							if v323 != 0 {
								v348 = int32(4800)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v344&int32(65535))), 4, 2))) = uint16(v348)
								v352 = v344 + int32(2)
							} else {
								v352 = v344
							}
							if v194 != 0 {
								v356 = int32(27392)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v352&int32(65535))), 4, 2))) = uint16(v356)
								v360 = v352 + int32(2)
							} else {
								v360 = v352
							}
							if v216 != 0 {
								v364 = int32(26368)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v360&int32(65535))), 4, 2))) = uint16(v364)
								v368 = v360 + int32(2)
							} else {
								v368 = v360
							}
							v372 = v165 & (base.B2i32(v64 != int32(0)) & v279)
							v375 = v372 & int32(1)
							if v375 != 0 {
								v379 = int32(14592)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v368&int32(65535))), 4, 2))) = uint16(v379)
								v383 = v368 + int32(2)
							} else {
								v383 = v368
							}
							if v372&v128 == int32(0) {
								v396 = v383
							} else {
								v392 = int32(13056)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v383&int32(65535))), 4, 2))) = uint16(v392)
								v396 = v383 + int32(2)
							}
							if v375 != 0 {
								v400 = int32(5632)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v396&int32(65535))), 4, 2))) = uint16(v400)
								v404 = v396 + int32(2)
							} else {
								v404 = v396
							}
							if v219 != 0 {
								v408 = int32(15616)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v404&int32(65535))), 4, 2))) = uint16(v408)
								v412 = v404 + int32(2)
							} else {
								v412 = v404
							}
							if v239 != 0 {
								v417 = int32(15360)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v412&int32(65535))), 4, 2))) = uint16(v417)
								v421 = v412 + int32(2)
							} else {
								v421 = v412
							}
							v424 = int32(1) & (v165 & v279)
							if v424 == int32(0) {
								v436 = v421
							} else {
								v432 = int32(13568)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v421&int32(65535))), 4, 2))) = uint16(v432)
								v436 = v421 + int32(2)
							}
							if v424&v128 == int32(0) {
								v449 = v436
							} else {
								v445 = int32(12032)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v436&int32(65535))), 4, 2))) = uint16(v445)
								v449 = v436 + int32(2)
							}
							if v140 != 0 {
								v453 = int32(5324)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v449&int32(65535))), 4, 2))) = uint16(v453)
								v457 = v449 + int32(2)
							} else {
								v457 = v449
							}
							if v169 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v457&int32(65535))), 4, 4))) = int32(365695948)
								v465 = v457 + int32(4)
							} else {
								v465 = v457
							}
							if int32(1)&v165 == int32(0) {
								v480 = v465
							} else {
								v476 = int32(2560)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v465&int32(65535))), 4, 2))) = uint16(v476)
								v480 = v465 + int32(2)
							}
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v480)
							v482 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))))
							if v482 != 0 {
							} else {
								v483 = int32(1800)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 312, 2))) = uint16(v483)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 304, 8))) = int64(216739047832617734)
								if v104 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 322, 4))) = int32(151520264)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 314, 8))) = int64(722833272295917064)
									v495 = int32(22)
								} else {
									v495 = int32(10)
								}
								v496 = v495 + (v51 + int32(304))
								v497 = int32(258)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 8, 2))) = uint16(v497)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 8))) = int64(72903135676662022)
								v502 = v495 + int32(10)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))) = uint16(v502)
							}
						}
					}
					v525 = v56
				}
				m.G0 = v10 + int32(16)
				return v525
			}
		case 1:
			v25 = int32(515)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(12))), 0, 2))) = uint16(v25)
			v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))) = uint16(v27)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v41 & int32(-16385)
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
			v47 = F_AllocateSuites(m, l0)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				if v47 != 0 {
					v525 = int32(0)
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
					v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 2))) = uint16(v54)
					v56 = int32(1)
					v58 = v10 + int32(6)
					v64 = int32(base.Ui32(v52)>>(uint(int32(30))%32)) & v56
					v66 = int32(base.Ui32(v52) >> (uint(int32(31)) % 32))
					v70 = int32(base.Ui32(v52)>>(uint(int32(29))%32)) & v56
					if v51 == int32(0) {
					} else {
						v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 348, 1))))
						if v95&int32(1) != 0 {
						} else {
							v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
							v99 = int32(3)
							v100 = base.B2i32(v98 == v99)
							v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 1))))
							v104 = v100 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v101))
							if base.B2i32(base.Ui32(v99) < base.Ui32(v101))&v100 != 0 {
								v108 = int32(531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 2))) = uint16(v108)
								v115 = int32(275)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 6, 2))) = uint16(v115)
								v120 = int32(787)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(8))), 0, 2))) = uint16(v120)
								v128 = int32(1)
								v130 = int32(6)
							} else {
								v128 = int32(1)
								v130 = int32(0)
							}
							v131 = int32(0)
							v140 = base.B2i32(v70 != v131) & v104
							if v140 == v131 {
								v159 = v130
								v162 = v131
							} else {
								v144 = v51 + int32(4)
								v146 = int32(11456)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v130)), 0, 2))) = uint16(v146)
								v149 = v130 + int32(2)
								if v128 == int32(0) {
									v159 = v149
									v162 = int32(0)
								} else {
									v154 = int32(11200)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v144)), 0, 2))) = uint16(v154)
									v159 = v130 + int32(4)
									v162 = int32(1)
								}
							}
							v163 = int32(0)
							v165 = int32(1) & (base.B2i32(v53&v56 == v131) | base.B2i32(int32(base.Ui32(v52)>>(uint(int32(8))%32))&int32(3) != v131))
							v169 = (v165 | base.B2i32(v66 != v163)) & v104
							if v169 == v163 {
								v185 = v159
								v187 = v131
							} else {
								v173 = int32(12480)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v159)), 4, 2))) = uint16(v173)
								v176 = v159 + int32(2)
								if v128 == int32(0) {
									v185 = v176
									v187 = v131
								} else {
									v180 = int32(12224)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v176)), 4, 2))) = uint16(v180)
									v185 = v159 + int32(4)
									v187 = int32(1)
								}
							}
							v188 = v104 & v165
							v189 = int32(0)
							v194 = v165 & (base.B2i32(v64 != v189) & v104)
							if v194 == v189 {
								v213 = v185
								v216 = v189
							} else {
								v198 = v51 + int32(4)
								v200 = int32(40704)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v185)), 0, 2))) = uint16(v200)
								v203 = v185 + int32(2)
								if v128 == int32(0) {
									v213 = v203
									v216 = int32(0)
								} else {
									v208 = int32(40448)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+v198)), 0, 2))) = uint16(v208)
									v213 = v185 + int32(4)
									v216 = int32(1)
								}
							}
							v219 = int32(1) & v188
							if v219 == int32(0) {
								v237 = v213
								v239 = v189
							} else {
								v223 = v51 + int32(4)
								v225 = int32(40192)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+v213)), 0, 2))) = uint16(v225)
								v228 = v213 + int32(2)
								if v128 == int32(0) {
									v237 = v228
									v239 = v189
								} else {
									v232 = int32(39936)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v223)), 0, 2))) = uint16(v232)
									v237 = v213 + int32(4)
									v239 = int32(1)
								}
							}
							if v140 != 0 {
								v242 = int32(43468)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v237)), 4, 2))) = uint16(v242)
								v246 = v237 + int32(2)
							} else {
								v246 = v237
							}
							if v169 != 0 {
								v248 = int32(43212)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v246)), 4, 2))) = uint16(v248)
								v252 = v246 + int32(2)
							} else {
								v252 = v246
							}
							if v188 != 0 {
								v254 = int32(43724)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v252)), 4, 2))) = uint16(v254)
								v258 = v252 + int32(2)
							} else {
								v258 = v252
							}
							if v187 != 0 {
								v260 = int32(10176)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v258)), 4, 2))) = uint16(v260)
								v264 = v258 + int32(2)
							} else {
								v264 = v258
							}
							if v162 != 0 {
								v266 = int32(9152)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v264)), 4, 2))) = uint16(v266)
								v270 = v264 + int32(2)
							} else {
								v270 = v264
							}
							if v169 != 0 {
								v274 = int32(10432)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v270)), 4, 2))) = uint16(v274)
								v278 = v270 + int32(2)
							} else {
								v278 = v270
							}
							v279 = base.B2i32(v101 != int32(0)) & v100
							if v140 != 0 {
								v281 = int32(9408)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v278)), 4, 2))) = uint16(v281)
								v285 = v278 + int32(2)
							} else {
								v285 = v278
							}
							v288 = base.B2i32(v70 != int32(0)) & v279
							v291 = v288 & int32(1)
							if v291 != 0 {
								v293 = int32(2752)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v285)), 4, 2))) = uint16(v293)
								v297 = v285 + int32(2)
							} else {
								v297 = v285
							}
							if v128&v288 == int32(0) {
								v308 = v297
							} else {
								v304 = int32(2496)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v297)), 4, 2))) = uint16(v304)
								v308 = v297 + int32(2)
							}
							if v291 != 0 {
								v312 = int32(2240)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v308&int32(65535))), 4, 2))) = uint16(v312)
								v316 = v308 + int32(2)
							} else {
								v316 = v308
							}
							v320 = (v165 | base.B2i32(v66 != int32(0))) & v279
							v323 = v320 & int32(1)
							if v323 != 0 {
								v327 = int32(5312)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v316&int32(65535))), 4, 2))) = uint16(v327)
								v331 = v316 + int32(2)
							} else {
								v331 = v316
							}
							if v320&v128 == int32(0) {
								v344 = v331
							} else {
								v340 = int32(5056)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v331&int32(65535))), 4, 2))) = uint16(v340)
								v344 = v331 + int32(2)
							}
							if v323 != 0 {
								v348 = int32(4800)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v344&int32(65535))), 4, 2))) = uint16(v348)
								v352 = v344 + int32(2)
							} else {
								v352 = v344
							}
							if v194 != 0 {
								v356 = int32(27392)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v352&int32(65535))), 4, 2))) = uint16(v356)
								v360 = v352 + int32(2)
							} else {
								v360 = v352
							}
							if v216 != 0 {
								v364 = int32(26368)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v360&int32(65535))), 4, 2))) = uint16(v364)
								v368 = v360 + int32(2)
							} else {
								v368 = v360
							}
							v372 = v165 & (base.B2i32(v64 != int32(0)) & v279)
							v375 = v372 & int32(1)
							if v375 != 0 {
								v379 = int32(14592)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v368&int32(65535))), 4, 2))) = uint16(v379)
								v383 = v368 + int32(2)
							} else {
								v383 = v368
							}
							if v372&v128 == int32(0) {
								v396 = v383
							} else {
								v392 = int32(13056)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v383&int32(65535))), 4, 2))) = uint16(v392)
								v396 = v383 + int32(2)
							}
							if v375 != 0 {
								v400 = int32(5632)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v396&int32(65535))), 4, 2))) = uint16(v400)
								v404 = v396 + int32(2)
							} else {
								v404 = v396
							}
							if v219 != 0 {
								v408 = int32(15616)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v404&int32(65535))), 4, 2))) = uint16(v408)
								v412 = v404 + int32(2)
							} else {
								v412 = v404
							}
							if v239 != 0 {
								v417 = int32(15360)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v412&int32(65535))), 4, 2))) = uint16(v417)
								v421 = v412 + int32(2)
							} else {
								v421 = v412
							}
							v424 = int32(1) & (v165 & v279)
							if v424 == int32(0) {
								v436 = v421
							} else {
								v432 = int32(13568)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v421&int32(65535))), 4, 2))) = uint16(v432)
								v436 = v421 + int32(2)
							}
							if v424&v128 == int32(0) {
								v449 = v436
							} else {
								v445 = int32(12032)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v436&int32(65535))), 4, 2))) = uint16(v445)
								v449 = v436 + int32(2)
							}
							if v140 != 0 {
								v453 = int32(5324)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v449&int32(65535))), 4, 2))) = uint16(v453)
								v457 = v449 + int32(2)
							} else {
								v457 = v449
							}
							if v169 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v457&int32(65535))), 4, 4))) = int32(365695948)
								v465 = v457 + int32(4)
							} else {
								v465 = v457
							}
							if int32(1)&v165 == int32(0) {
								v480 = v465
							} else {
								v476 = int32(2560)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v465&int32(65535))), 4, 2))) = uint16(v476)
								v480 = v465 + int32(2)
							}
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v480)
							v482 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))))
							if v482 != 0 {
							} else {
								v483 = int32(1800)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 312, 2))) = uint16(v483)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 304, 8))) = int64(216739047832617734)
								if v104 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 322, 4))) = int32(151520264)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 314, 8))) = int64(722833272295917064)
									v495 = int32(22)
								} else {
									v495 = int32(10)
								}
								v496 = v495 + (v51 + int32(304))
								v497 = int32(258)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 8, 2))) = uint16(v497)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 8))) = int64(72903135676662022)
								v502 = v495 + int32(10)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))) = uint16(v502)
							}
						}
					}
					v525 = v56
				}
				m.G0 = v10 + int32(16)
				return v525
			}
		case 2:
			v31 = int32(771)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(10))), 0, 2))) = uint16(v31)
			v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))) = uint16(v33)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v41 & int32(-16385)
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
			v47 = F_AllocateSuites(m, l0)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				if v47 != 0 {
					v525 = int32(0)
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
					v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 2))) = uint16(v54)
					v56 = int32(1)
					v58 = v10 + int32(6)
					v64 = int32(base.Ui32(v52)>>(uint(int32(30))%32)) & v56
					v66 = int32(base.Ui32(v52) >> (uint(int32(31)) % 32))
					v70 = int32(base.Ui32(v52)>>(uint(int32(29))%32)) & v56
					if v51 == int32(0) {
					} else {
						v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 348, 1))))
						if v95&int32(1) != 0 {
						} else {
							v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
							v99 = int32(3)
							v100 = base.B2i32(v98 == v99)
							v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 1))))
							v104 = v100 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v101))
							if base.B2i32(base.Ui32(v99) < base.Ui32(v101))&v100 != 0 {
								v108 = int32(531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 2))) = uint16(v108)
								v115 = int32(275)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 6, 2))) = uint16(v115)
								v120 = int32(787)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(8))), 0, 2))) = uint16(v120)
								v128 = int32(1)
								v130 = int32(6)
							} else {
								v128 = int32(1)
								v130 = int32(0)
							}
							v131 = int32(0)
							v140 = base.B2i32(v70 != v131) & v104
							if v140 == v131 {
								v159 = v130
								v162 = v131
							} else {
								v144 = v51 + int32(4)
								v146 = int32(11456)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v130)), 0, 2))) = uint16(v146)
								v149 = v130 + int32(2)
								if v128 == int32(0) {
									v159 = v149
									v162 = int32(0)
								} else {
									v154 = int32(11200)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v144)), 0, 2))) = uint16(v154)
									v159 = v130 + int32(4)
									v162 = int32(1)
								}
							}
							v163 = int32(0)
							v165 = int32(1) & (base.B2i32(v53&v56 == v131) | base.B2i32(int32(base.Ui32(v52)>>(uint(int32(8))%32))&int32(3) != v131))
							v169 = (v165 | base.B2i32(v66 != v163)) & v104
							if v169 == v163 {
								v185 = v159
								v187 = v131
							} else {
								v173 = int32(12480)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v159)), 4, 2))) = uint16(v173)
								v176 = v159 + int32(2)
								if v128 == int32(0) {
									v185 = v176
									v187 = v131
								} else {
									v180 = int32(12224)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v176)), 4, 2))) = uint16(v180)
									v185 = v159 + int32(4)
									v187 = int32(1)
								}
							}
							v188 = v104 & v165
							v189 = int32(0)
							v194 = v165 & (base.B2i32(v64 != v189) & v104)
							if v194 == v189 {
								v213 = v185
								v216 = v189
							} else {
								v198 = v51 + int32(4)
								v200 = int32(40704)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v185)), 0, 2))) = uint16(v200)
								v203 = v185 + int32(2)
								if v128 == int32(0) {
									v213 = v203
									v216 = int32(0)
								} else {
									v208 = int32(40448)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+v198)), 0, 2))) = uint16(v208)
									v213 = v185 + int32(4)
									v216 = int32(1)
								}
							}
							v219 = int32(1) & v188
							if v219 == int32(0) {
								v237 = v213
								v239 = v189
							} else {
								v223 = v51 + int32(4)
								v225 = int32(40192)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+v213)), 0, 2))) = uint16(v225)
								v228 = v213 + int32(2)
								if v128 == int32(0) {
									v237 = v228
									v239 = v189
								} else {
									v232 = int32(39936)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v223)), 0, 2))) = uint16(v232)
									v237 = v213 + int32(4)
									v239 = int32(1)
								}
							}
							if v140 != 0 {
								v242 = int32(43468)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v237)), 4, 2))) = uint16(v242)
								v246 = v237 + int32(2)
							} else {
								v246 = v237
							}
							if v169 != 0 {
								v248 = int32(43212)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v246)), 4, 2))) = uint16(v248)
								v252 = v246 + int32(2)
							} else {
								v252 = v246
							}
							if v188 != 0 {
								v254 = int32(43724)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v252)), 4, 2))) = uint16(v254)
								v258 = v252 + int32(2)
							} else {
								v258 = v252
							}
							if v187 != 0 {
								v260 = int32(10176)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v258)), 4, 2))) = uint16(v260)
								v264 = v258 + int32(2)
							} else {
								v264 = v258
							}
							if v162 != 0 {
								v266 = int32(9152)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v264)), 4, 2))) = uint16(v266)
								v270 = v264 + int32(2)
							} else {
								v270 = v264
							}
							if v169 != 0 {
								v274 = int32(10432)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v270)), 4, 2))) = uint16(v274)
								v278 = v270 + int32(2)
							} else {
								v278 = v270
							}
							v279 = base.B2i32(v101 != int32(0)) & v100
							if v140 != 0 {
								v281 = int32(9408)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v278)), 4, 2))) = uint16(v281)
								v285 = v278 + int32(2)
							} else {
								v285 = v278
							}
							v288 = base.B2i32(v70 != int32(0)) & v279
							v291 = v288 & int32(1)
							if v291 != 0 {
								v293 = int32(2752)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v285)), 4, 2))) = uint16(v293)
								v297 = v285 + int32(2)
							} else {
								v297 = v285
							}
							if v128&v288 == int32(0) {
								v308 = v297
							} else {
								v304 = int32(2496)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v297)), 4, 2))) = uint16(v304)
								v308 = v297 + int32(2)
							}
							if v291 != 0 {
								v312 = int32(2240)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v308&int32(65535))), 4, 2))) = uint16(v312)
								v316 = v308 + int32(2)
							} else {
								v316 = v308
							}
							v320 = (v165 | base.B2i32(v66 != int32(0))) & v279
							v323 = v320 & int32(1)
							if v323 != 0 {
								v327 = int32(5312)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v316&int32(65535))), 4, 2))) = uint16(v327)
								v331 = v316 + int32(2)
							} else {
								v331 = v316
							}
							if v320&v128 == int32(0) {
								v344 = v331
							} else {
								v340 = int32(5056)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v331&int32(65535))), 4, 2))) = uint16(v340)
								v344 = v331 + int32(2)
							}
							if v323 != 0 {
								v348 = int32(4800)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v344&int32(65535))), 4, 2))) = uint16(v348)
								v352 = v344 + int32(2)
							} else {
								v352 = v344
							}
							if v194 != 0 {
								v356 = int32(27392)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v352&int32(65535))), 4, 2))) = uint16(v356)
								v360 = v352 + int32(2)
							} else {
								v360 = v352
							}
							if v216 != 0 {
								v364 = int32(26368)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v360&int32(65535))), 4, 2))) = uint16(v364)
								v368 = v360 + int32(2)
							} else {
								v368 = v360
							}
							v372 = v165 & (base.B2i32(v64 != int32(0)) & v279)
							v375 = v372 & int32(1)
							if v375 != 0 {
								v379 = int32(14592)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v368&int32(65535))), 4, 2))) = uint16(v379)
								v383 = v368 + int32(2)
							} else {
								v383 = v368
							}
							if v372&v128 == int32(0) {
								v396 = v383
							} else {
								v392 = int32(13056)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v383&int32(65535))), 4, 2))) = uint16(v392)
								v396 = v383 + int32(2)
							}
							if v375 != 0 {
								v400 = int32(5632)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v396&int32(65535))), 4, 2))) = uint16(v400)
								v404 = v396 + int32(2)
							} else {
								v404 = v396
							}
							if v219 != 0 {
								v408 = int32(15616)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v404&int32(65535))), 4, 2))) = uint16(v408)
								v412 = v404 + int32(2)
							} else {
								v412 = v404
							}
							if v239 != 0 {
								v417 = int32(15360)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v412&int32(65535))), 4, 2))) = uint16(v417)
								v421 = v412 + int32(2)
							} else {
								v421 = v412
							}
							v424 = int32(1) & (v165 & v279)
							if v424 == int32(0) {
								v436 = v421
							} else {
								v432 = int32(13568)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v421&int32(65535))), 4, 2))) = uint16(v432)
								v436 = v421 + int32(2)
							}
							if v424&v128 == int32(0) {
								v449 = v436
							} else {
								v445 = int32(12032)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v436&int32(65535))), 4, 2))) = uint16(v445)
								v449 = v436 + int32(2)
							}
							if v140 != 0 {
								v453 = int32(5324)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v449&int32(65535))), 4, 2))) = uint16(v453)
								v457 = v449 + int32(2)
							} else {
								v457 = v449
							}
							if v169 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v457&int32(65535))), 4, 4))) = int32(365695948)
								v465 = v457 + int32(4)
							} else {
								v465 = v457
							}
							if int32(1)&v165 == int32(0) {
								v480 = v465
							} else {
								v476 = int32(2560)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v465&int32(65535))), 4, 2))) = uint16(v476)
								v480 = v465 + int32(2)
							}
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v480)
							v482 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))))
							if v482 != 0 {
							} else {
								v483 = int32(1800)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 312, 2))) = uint16(v483)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 304, 8))) = int64(216739047832617734)
								if v104 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 322, 4))) = int32(151520264)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 314, 8))) = int64(722833272295917064)
									v495 = int32(22)
								} else {
									v495 = int32(10)
								}
								v496 = v495 + (v51 + int32(304))
								v497 = int32(258)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 8, 2))) = uint16(v497)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 8))) = int64(72903135676662022)
								v502 = v495 + int32(10)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))) = uint16(v502)
							}
						}
					}
					v525 = v56
				}
				m.G0 = v10 + int32(16)
				return v525
			}
		case 3:
			v37 = int32(1027)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 2))) = uint16(v37)
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))) = uint16(v39)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v41 & int32(-16385)
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
			v47 = F_AllocateSuites(m, l0)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				if v47 != 0 {
					v525 = int32(0)
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
					v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 2))) = uint16(v54)
					v56 = int32(1)
					v58 = v10 + int32(6)
					v64 = int32(base.Ui32(v52)>>(uint(int32(30))%32)) & v56
					v66 = int32(base.Ui32(v52) >> (uint(int32(31)) % 32))
					v70 = int32(base.Ui32(v52)>>(uint(int32(29))%32)) & v56
					if v51 == int32(0) {
					} else {
						v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 348, 1))))
						if v95&int32(1) != 0 {
						} else {
							v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
							v99 = int32(3)
							v100 = base.B2i32(v98 == v99)
							v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 1))))
							v104 = v100 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v101))
							if base.B2i32(base.Ui32(v99) < base.Ui32(v101))&v100 != 0 {
								v108 = int32(531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 2))) = uint16(v108)
								v115 = int32(275)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 6, 2))) = uint16(v115)
								v120 = int32(787)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(8))), 0, 2))) = uint16(v120)
								v128 = int32(1)
								v130 = int32(6)
							} else {
								v128 = int32(1)
								v130 = int32(0)
							}
							v131 = int32(0)
							v140 = base.B2i32(v70 != v131) & v104
							if v140 == v131 {
								v159 = v130
								v162 = v131
							} else {
								v144 = v51 + int32(4)
								v146 = int32(11456)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v130)), 0, 2))) = uint16(v146)
								v149 = v130 + int32(2)
								if v128 == int32(0) {
									v159 = v149
									v162 = int32(0)
								} else {
									v154 = int32(11200)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v144)), 0, 2))) = uint16(v154)
									v159 = v130 + int32(4)
									v162 = int32(1)
								}
							}
							v163 = int32(0)
							v165 = int32(1) & (base.B2i32(v53&v56 == v131) | base.B2i32(int32(base.Ui32(v52)>>(uint(int32(8))%32))&int32(3) != v131))
							v169 = (v165 | base.B2i32(v66 != v163)) & v104
							if v169 == v163 {
								v185 = v159
								v187 = v131
							} else {
								v173 = int32(12480)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v159)), 4, 2))) = uint16(v173)
								v176 = v159 + int32(2)
								if v128 == int32(0) {
									v185 = v176
									v187 = v131
								} else {
									v180 = int32(12224)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v176)), 4, 2))) = uint16(v180)
									v185 = v159 + int32(4)
									v187 = int32(1)
								}
							}
							v188 = v104 & v165
							v189 = int32(0)
							v194 = v165 & (base.B2i32(v64 != v189) & v104)
							if v194 == v189 {
								v213 = v185
								v216 = v189
							} else {
								v198 = v51 + int32(4)
								v200 = int32(40704)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v185)), 0, 2))) = uint16(v200)
								v203 = v185 + int32(2)
								if v128 == int32(0) {
									v213 = v203
									v216 = int32(0)
								} else {
									v208 = int32(40448)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+v198)), 0, 2))) = uint16(v208)
									v213 = v185 + int32(4)
									v216 = int32(1)
								}
							}
							v219 = int32(1) & v188
							if v219 == int32(0) {
								v237 = v213
								v239 = v189
							} else {
								v223 = v51 + int32(4)
								v225 = int32(40192)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+v213)), 0, 2))) = uint16(v225)
								v228 = v213 + int32(2)
								if v128 == int32(0) {
									v237 = v228
									v239 = v189
								} else {
									v232 = int32(39936)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v223)), 0, 2))) = uint16(v232)
									v237 = v213 + int32(4)
									v239 = int32(1)
								}
							}
							if v140 != 0 {
								v242 = int32(43468)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v237)), 4, 2))) = uint16(v242)
								v246 = v237 + int32(2)
							} else {
								v246 = v237
							}
							if v169 != 0 {
								v248 = int32(43212)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v246)), 4, 2))) = uint16(v248)
								v252 = v246 + int32(2)
							} else {
								v252 = v246
							}
							if v188 != 0 {
								v254 = int32(43724)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v252)), 4, 2))) = uint16(v254)
								v258 = v252 + int32(2)
							} else {
								v258 = v252
							}
							if v187 != 0 {
								v260 = int32(10176)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v258)), 4, 2))) = uint16(v260)
								v264 = v258 + int32(2)
							} else {
								v264 = v258
							}
							if v162 != 0 {
								v266 = int32(9152)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v264)), 4, 2))) = uint16(v266)
								v270 = v264 + int32(2)
							} else {
								v270 = v264
							}
							if v169 != 0 {
								v274 = int32(10432)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v270)), 4, 2))) = uint16(v274)
								v278 = v270 + int32(2)
							} else {
								v278 = v270
							}
							v279 = base.B2i32(v101 != int32(0)) & v100
							if v140 != 0 {
								v281 = int32(9408)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v278)), 4, 2))) = uint16(v281)
								v285 = v278 + int32(2)
							} else {
								v285 = v278
							}
							v288 = base.B2i32(v70 != int32(0)) & v279
							v291 = v288 & int32(1)
							if v291 != 0 {
								v293 = int32(2752)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v285)), 4, 2))) = uint16(v293)
								v297 = v285 + int32(2)
							} else {
								v297 = v285
							}
							if v128&v288 == int32(0) {
								v308 = v297
							} else {
								v304 = int32(2496)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v297)), 4, 2))) = uint16(v304)
								v308 = v297 + int32(2)
							}
							if v291 != 0 {
								v312 = int32(2240)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v308&int32(65535))), 4, 2))) = uint16(v312)
								v316 = v308 + int32(2)
							} else {
								v316 = v308
							}
							v320 = (v165 | base.B2i32(v66 != int32(0))) & v279
							v323 = v320 & int32(1)
							if v323 != 0 {
								v327 = int32(5312)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v316&int32(65535))), 4, 2))) = uint16(v327)
								v331 = v316 + int32(2)
							} else {
								v331 = v316
							}
							if v320&v128 == int32(0) {
								v344 = v331
							} else {
								v340 = int32(5056)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v331&int32(65535))), 4, 2))) = uint16(v340)
								v344 = v331 + int32(2)
							}
							if v323 != 0 {
								v348 = int32(4800)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v344&int32(65535))), 4, 2))) = uint16(v348)
								v352 = v344 + int32(2)
							} else {
								v352 = v344
							}
							if v194 != 0 {
								v356 = int32(27392)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v352&int32(65535))), 4, 2))) = uint16(v356)
								v360 = v352 + int32(2)
							} else {
								v360 = v352
							}
							if v216 != 0 {
								v364 = int32(26368)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v360&int32(65535))), 4, 2))) = uint16(v364)
								v368 = v360 + int32(2)
							} else {
								v368 = v360
							}
							v372 = v165 & (base.B2i32(v64 != int32(0)) & v279)
							v375 = v372 & int32(1)
							if v375 != 0 {
								v379 = int32(14592)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v368&int32(65535))), 4, 2))) = uint16(v379)
								v383 = v368 + int32(2)
							} else {
								v383 = v368
							}
							if v372&v128 == int32(0) {
								v396 = v383
							} else {
								v392 = int32(13056)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v383&int32(65535))), 4, 2))) = uint16(v392)
								v396 = v383 + int32(2)
							}
							if v375 != 0 {
								v400 = int32(5632)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v396&int32(65535))), 4, 2))) = uint16(v400)
								v404 = v396 + int32(2)
							} else {
								v404 = v396
							}
							if v219 != 0 {
								v408 = int32(15616)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v404&int32(65535))), 4, 2))) = uint16(v408)
								v412 = v404 + int32(2)
							} else {
								v412 = v404
							}
							if v239 != 0 {
								v417 = int32(15360)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v412&int32(65535))), 4, 2))) = uint16(v417)
								v421 = v412 + int32(2)
							} else {
								v421 = v412
							}
							v424 = int32(1) & (v165 & v279)
							if v424 == int32(0) {
								v436 = v421
							} else {
								v432 = int32(13568)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v421&int32(65535))), 4, 2))) = uint16(v432)
								v436 = v421 + int32(2)
							}
							if v424&v128 == int32(0) {
								v449 = v436
							} else {
								v445 = int32(12032)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v436&int32(65535))), 4, 2))) = uint16(v445)
								v449 = v436 + int32(2)
							}
							if v140 != 0 {
								v453 = int32(5324)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v449&int32(65535))), 4, 2))) = uint16(v453)
								v457 = v449 + int32(2)
							} else {
								v457 = v449
							}
							if v169 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v457&int32(65535))), 4, 4))) = int32(365695948)
								v465 = v457 + int32(4)
							} else {
								v465 = v457
							}
							if int32(1)&v165 == int32(0) {
								v480 = v465
							} else {
								v476 = int32(2560)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v465&int32(65535))), 4, 2))) = uint16(v476)
								v480 = v465 + int32(2)
							}
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v480)
							v482 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))))
							if v482 != 0 {
							} else {
								v483 = int32(1800)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 312, 2))) = uint16(v483)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 304, 8))) = int64(216739047832617734)
								if v104 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 322, 4))) = int32(151520264)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 314, 8))) = int64(722833272295917064)
									v495 = int32(22)
								} else {
									v495 = int32(10)
								}
								v496 = v495 + (v51 + int32(304))
								v497 = int32(258)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 8, 2))) = uint16(v497)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 8))) = int64(72903135676662022)
								v502 = v495 + int32(10)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))) = uint16(v502)
							}
						}
					}
					v525 = v56
				}
				m.G0 = v10 + int32(16)
				return v525
			}
		default:
			v525 = v12
			m.G0 = v10 + int32(16)
			return v525
		}
	}
}
func F_wolfSSL_add_client_CA(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v3 = int32(0)
	if l0 == v3 {
		v27 = v3
		return v27
	} else {
		if l1 == int32(0) {
			v27 = v3
			return v27
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4528, 4)))
			if v8 == int32(0) {
				v12 = F_wolfSSL_Malloc(m, int32(24))
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					if v12 == int32(0) {
						v29 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4528, 4))) = v29
						return v29
					} else {
						v18, v18__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v12, int32(0), v18, v18__h)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = int64(38654705664)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4528, 4))) = v12
						v24 = v12
						v25 = F_add_to_ca_names_list(m, v24, l1)
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							v27 = v25
							return v27
						}
					}
				}
			} else {
				v24 = v8
				v25 = F_add_to_ca_names_list(m, v24, l1)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					v27 = v25
					return v27
				}
			}
		}
	}
}
func F_wolfSSL_c2i_ASN1_OBJECT(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v269 int32
	_ = v269
	v3 = l2
	v4 = int32(0)
	if l1 == v4 {
		v269 = v4
		return v269
	} else {
		if v3 <= int32(0) {
			v269 = v4
			return v269
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v13 == int32(0) {
				v269 = v4
				return v269
			} else {
				v17 = F_wolfSSL_Malloc(m, int32(176))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					if v17 == int32(0) {
						v269 = v4
						return v269
					} else {
						v23 = int32(0)
						base.MemoryFill(m, v17, v23, int32(176))
						v26 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))) = uint8(v26)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 168, 4))) = v17 + int32(80)
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v32 == v23 {
							v120 = v26
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4)))
							if v122 != 0 {
								v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 32, 1))))
								if v123&int32(1) == int32(0) {
									F_wolfSSL_Free(m, v122)
									mBase = m.M
									v135 = m.ExcPending
									if v135 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4))) = int32(0)
										v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
										v140 = v138
										v141 = int32(0)
										if v140&int32(1) == v141 {
											v269 = v141
											return v269
										} else {
											F_wolfSSL_Free(m, v17)
											mBase = m.M
											v147 = m.ExcPending
											if v147 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										}
									}
								} else {
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 24, 4)))
									if v128 == int32(0) {
										F_wolfSSL_Free(m, v122)
										mBase = m.M
										v135 = m.ExcPending
										if v135 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4))) = int32(0)
											v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
											v140 = v138
											v141 = int32(0)
											if v140&int32(1) == v141 {
												v269 = v141
												return v269
											} else {
												F_wolfSSL_Free(m, v17)
												mBase = m.M
												v147 = m.ExcPending
												if v147 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											}
										}
									} else {
										F_wolfSSL_Free(m, v128)
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v122)
											mBase = m.M
											v135 = m.ExcPending
											if v135 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4))) = int32(0)
												v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
												v140 = v138
												v141 = int32(0)
												if v140&int32(1) == v141 {
													v269 = v141
													return v269
												} else {
													F_wolfSSL_Free(m, v17)
													mBase = m.M
													v147 = m.ExcPending
													if v147 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												}
											}
										}
									}
								}
							} else {
								v140 = v120
								v141 = int32(0)
								if v140&int32(1) == v141 {
									v269 = v141
									return v269
								} else {
									F_wolfSSL_Free(m, v17)
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										return int32(0)
									} else {
										return int32(0)
									}
								}
							}
						} else {
							if base.Ui32(v3) < base.Ui32(int32(128)) {
								v92 = int32(1)
							} else {
								if base.Ui32(int32(16777215)) < base.Ui32(v3) {
									v66 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v3) {
										v66 = int32(3)
									} else {
										if base.Ui32(v3) < base.Ui32(int32(256)) {
											v65 = int32(1)
										} else {
											v65 = int32(2)
										}
										v66 = v65
									}
								}
								v92 = v66 + int32(1)
							}
							v98 = v92 + int32(1)
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
							if v99 != 0 {
								F_wolfSSL_Free(m, v99)
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = int32(0)
									v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
									v106 = v104 & int32(253)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))) = uint8(v106)
									v108 = v3 + v98
									v109 = F_wolfSSL_Malloc(m, v108)
									mBase = m.M
									v110 = m.ExcPending
									if v110 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v109
										if v109 != 0 {
											v150 = int32(6)
											v151 = int32(0)
											if v109 == v151 {
												if base.Ui32(v3) < base.Ui32(int32(128)) {
												} else {
													v167 = int32(1)
													v168 = v151
													if base.Ui32(int32(16777215)) < base.Ui32(v3) {
														v180 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v3) {
															v180 = int32(3)
														} else {
															if base.Ui32(v3) < base.Ui32(int32(256)) {
																v179 = int32(1)
															} else {
																v179 = int32(2)
															}
															v180 = v179
														}
													}
													if v109 != 0 {
														v182 = v180 | int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))) = uint8(v182)
														v184 = v167
														v187 = v180
														for {
															v190 = int32(255)
															v196 = int32(base.Ui32(v3) >> (uint(v187&v190<<(uint(int32(3))%32)-int32(8)) % 32))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+v168)), 0, 1))) = uint8(v196)
															v198 = int32(1)
															v201 = v187 - v198
															if v201&v190 != 0 {
																v184 = v184 + v198
																v187 = v201
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
												}
											} else {
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v150)
												v159 = int32(1)
												v161 = v109 + v159
												if base.Ui32(int32(127)) < base.Ui32(v3) {
													v167 = v159
													v168 = v161
													if base.Ui32(int32(16777215)) < base.Ui32(v3) {
														v180 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v3) {
															v180 = int32(3)
														} else {
															if base.Ui32(v3) < base.Ui32(int32(256)) {
																v179 = int32(1)
															} else {
																v179 = int32(2)
															}
															v180 = v179
														}
													}
													if v109 != 0 {
														v182 = v180 | int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))) = uint8(v182)
														v184 = v167
														v187 = v180
														for {
															v190 = int32(255)
															v196 = int32(base.Ui32(v3) >> (uint(v187&v190<<(uint(int32(3))%32)-int32(8)) % 32))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+v168)), 0, 1))) = uint8(v196)
															v198 = int32(1)
															v201 = v187 - v198
															if v201&v190 != 0 {
																v184 = v184 + v198
																v187 = v201
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
												} else {
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v3)
												}
											}
											if v3 != 0 {
												v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
												base.MemoryCopy(m, v213+v98, v32, v3)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4))) = v108
											v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
											v219 = v217 | int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))) = uint8(v219)
											v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v221 + v3
											if l0 != 0 {
												v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												if v224 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
													v269 = v17
													return v269
												} else {
													v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
													if v227&int32(2) != 0 {
														v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4)))
														if v230 != 0 {
															F_wolfSSL_Free(m, v230)
															mBase = m.M
															v232 = m.ExcPending
															if v232 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4))) = int32(0)
																v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4)))
																if v236 != 0 {
																	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 32, 1))))
																	if v237&int32(1) == int32(0) {
																		F_wolfSSL_Free(m, v236)
																		mBase = m.M
																		v249 = m.ExcPending
																		if v249 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																			v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																			if v253&int32(1) == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																				v269 = v17
																				return v269
																			} else {
																				F_wolfSSL_Free(m, v224)
																				mBase = m.M
																				v259 = m.ExcPending
																				if v259 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																					v269 = v17
																					return v269
																				}
																			}
																		}
																	} else {
																		v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 24, 4)))
																		if v242 == int32(0) {
																			F_wolfSSL_Free(m, v236)
																			mBase = m.M
																			v249 = m.ExcPending
																			if v249 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																				v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																				if v253&int32(1) == int32(0) {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																					v269 = v17
																					return v269
																				} else {
																					F_wolfSSL_Free(m, v224)
																					mBase = m.M
																					v259 = m.ExcPending
																					if v259 != 0 {
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																						v269 = v17
																						return v269
																					}
																				}
																			}
																		} else {
																			F_wolfSSL_Free(m, v242)
																			mBase = m.M
																			v246 = m.ExcPending
																			if v246 != 0 {
																				return int32(0)
																			} else {
																				F_wolfSSL_Free(m, v236)
																				mBase = m.M
																				v249 = m.ExcPending
																				if v249 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																					v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																					if v253&int32(1) == int32(0) {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																						v269 = v17
																						return v269
																					} else {
																						F_wolfSSL_Free(m, v224)
																						mBase = m.M
																						v259 = m.ExcPending
																						if v259 != 0 {
																							return int32(0)
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																							v269 = v17
																							return v269
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																	if v253&int32(1) == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																		v269 = v17
																		return v269
																	} else {
																		F_wolfSSL_Free(m, v224)
																		mBase = m.M
																		v259 = m.ExcPending
																		if v259 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																			v269 = v17
																			return v269
																		}
																	}
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4))) = int32(0)
															v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4)))
															if v236 != 0 {
																v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 32, 1))))
																if v237&int32(1) == int32(0) {
																	F_wolfSSL_Free(m, v236)
																	mBase = m.M
																	v249 = m.ExcPending
																	if v249 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																		v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																		if v253&int32(1) == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																			v269 = v17
																			return v269
																		} else {
																			F_wolfSSL_Free(m, v224)
																			mBase = m.M
																			v259 = m.ExcPending
																			if v259 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																				v269 = v17
																				return v269
																			}
																		}
																	}
																} else {
																	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 24, 4)))
																	if v242 == int32(0) {
																		F_wolfSSL_Free(m, v236)
																		mBase = m.M
																		v249 = m.ExcPending
																		if v249 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																			v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																			if v253&int32(1) == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																				v269 = v17
																				return v269
																			} else {
																				F_wolfSSL_Free(m, v224)
																				mBase = m.M
																				v259 = m.ExcPending
																				if v259 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																					v269 = v17
																					return v269
																				}
																			}
																		}
																	} else {
																		F_wolfSSL_Free(m, v242)
																		mBase = m.M
																		v246 = m.ExcPending
																		if v246 != 0 {
																			return int32(0)
																		} else {
																			F_wolfSSL_Free(m, v236)
																			mBase = m.M
																			v249 = m.ExcPending
																			if v249 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																				v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																				if v253&int32(1) == int32(0) {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																					v269 = v17
																					return v269
																				} else {
																					F_wolfSSL_Free(m, v224)
																					mBase = m.M
																					v259 = m.ExcPending
																					if v259 != 0 {
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																						v269 = v17
																						return v269
																					}
																				}
																			}
																		}
																	}
																}
															} else {
																v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																if v253&int32(1) == int32(0) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																	v269 = v17
																	return v269
																} else {
																	F_wolfSSL_Free(m, v224)
																	mBase = m.M
																	v259 = m.ExcPending
																	if v259 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																		v269 = v17
																		return v269
																	}
																}
															}
														}
													} else {
														v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4)))
														if v236 != 0 {
															v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 32, 1))))
															if v237&int32(1) == int32(0) {
																F_wolfSSL_Free(m, v236)
																mBase = m.M
																v249 = m.ExcPending
																if v249 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																	if v253&int32(1) == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																		v269 = v17
																		return v269
																	} else {
																		F_wolfSSL_Free(m, v224)
																		mBase = m.M
																		v259 = m.ExcPending
																		if v259 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																			v269 = v17
																			return v269
																		}
																	}
																}
															} else {
																v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 24, 4)))
																if v242 == int32(0) {
																	F_wolfSSL_Free(m, v236)
																	mBase = m.M
																	v249 = m.ExcPending
																	if v249 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																		v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																		if v253&int32(1) == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																			v269 = v17
																			return v269
																		} else {
																			F_wolfSSL_Free(m, v224)
																			mBase = m.M
																			v259 = m.ExcPending
																			if v259 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																				v269 = v17
																				return v269
																			}
																		}
																	}
																} else {
																	F_wolfSSL_Free(m, v242)
																	mBase = m.M
																	v246 = m.ExcPending
																	if v246 != 0 {
																		return int32(0)
																	} else {
																		F_wolfSSL_Free(m, v236)
																		mBase = m.M
																		v249 = m.ExcPending
																		if v249 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																			v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																			if v253&int32(1) == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																				v269 = v17
																				return v269
																			} else {
																				F_wolfSSL_Free(m, v224)
																				mBase = m.M
																				v259 = m.ExcPending
																				if v259 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																					v269 = v17
																					return v269
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
															if v253&int32(1) == int32(0) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																v269 = v17
																return v269
															} else {
																F_wolfSSL_Free(m, v224)
																mBase = m.M
																v259 = m.ExcPending
																if v259 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																	v269 = v17
																	return v269
																}
															}
														}
													}
												}
											} else {
												v269 = v17
												return v269
											}
										} else {
											v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
											if v112&int32(2) == int32(0) {
												v120 = v112
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = int32(0)
												v120 = v112
											}
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4)))
											if v122 != 0 {
												v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 32, 1))))
												if v123&int32(1) == int32(0) {
													F_wolfSSL_Free(m, v122)
													mBase = m.M
													v135 = m.ExcPending
													if v135 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4))) = int32(0)
														v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
														v140 = v138
														v141 = int32(0)
														if v140&int32(1) == v141 {
															v269 = v141
															return v269
														} else {
															F_wolfSSL_Free(m, v17)
															mBase = m.M
															v147 = m.ExcPending
															if v147 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														}
													}
												} else {
													v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 24, 4)))
													if v128 == int32(0) {
														F_wolfSSL_Free(m, v122)
														mBase = m.M
														v135 = m.ExcPending
														if v135 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4))) = int32(0)
															v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
															v140 = v138
															v141 = int32(0)
															if v140&int32(1) == v141 {
																v269 = v141
																return v269
															} else {
																F_wolfSSL_Free(m, v17)
																mBase = m.M
																v147 = m.ExcPending
																if v147 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															}
														}
													} else {
														F_wolfSSL_Free(m, v128)
														mBase = m.M
														v132 = m.ExcPending
														if v132 != 0 {
															return int32(0)
														} else {
															F_wolfSSL_Free(m, v122)
															mBase = m.M
															v135 = m.ExcPending
															if v135 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4))) = int32(0)
																v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
																v140 = v138
																v141 = int32(0)
																if v140&int32(1) == v141 {
																	v269 = v141
																	return v269
																} else {
																	F_wolfSSL_Free(m, v17)
																	mBase = m.M
																	v147 = m.ExcPending
																	if v147 != 0 {
																		return int32(0)
																	} else {
																		return int32(0)
																	}
																}
															}
														}
													}
												}
											} else {
												v140 = v120
												v141 = int32(0)
												if v140&int32(1) == v141 {
													v269 = v141
													return v269
												} else {
													F_wolfSSL_Free(m, v17)
													mBase = m.M
													v147 = m.ExcPending
													if v147 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												}
											}
										}
									}
								}
							} else {
								v108 = v3 + v98
								v109 = F_wolfSSL_Malloc(m, v108)
								mBase = m.M
								v110 = m.ExcPending
								if v110 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v109
									if v109 != 0 {
										v150 = int32(6)
										v151 = int32(0)
										if v109 == v151 {
											if base.Ui32(v3) < base.Ui32(int32(128)) {
											} else {
												v167 = int32(1)
												v168 = v151
												if base.Ui32(int32(16777215)) < base.Ui32(v3) {
													v180 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v3) {
														v180 = int32(3)
													} else {
														if base.Ui32(v3) < base.Ui32(int32(256)) {
															v179 = int32(1)
														} else {
															v179 = int32(2)
														}
														v180 = v179
													}
												}
												if v109 != 0 {
													v182 = v180 | int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))) = uint8(v182)
													v184 = v167
													v187 = v180
													for {
														v190 = int32(255)
														v196 = int32(base.Ui32(v3) >> (uint(v187&v190<<(uint(int32(3))%32)-int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+v168)), 0, 1))) = uint8(v196)
														v198 = int32(1)
														v201 = v187 - v198
														if v201&v190 != 0 {
															v184 = v184 + v198
															v187 = v201
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v150)
											v159 = int32(1)
											v161 = v109 + v159
											if base.Ui32(int32(127)) < base.Ui32(v3) {
												v167 = v159
												v168 = v161
												if base.Ui32(int32(16777215)) < base.Ui32(v3) {
													v180 = int32(4)
												} else {
													if base.Ui32(int32(65535)) < base.Ui32(v3) {
														v180 = int32(3)
													} else {
														if base.Ui32(v3) < base.Ui32(int32(256)) {
															v179 = int32(1)
														} else {
															v179 = int32(2)
														}
														v180 = v179
													}
												}
												if v109 != 0 {
													v182 = v180 | int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))) = uint8(v182)
													v184 = v167
													v187 = v180
													for {
														v190 = int32(255)
														v196 = int32(base.Ui32(v3) >> (uint(v187&v190<<(uint(int32(3))%32)-int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+v168)), 0, 1))) = uint8(v196)
														v198 = int32(1)
														v201 = v187 - v198
														if v201&v190 != 0 {
															v184 = v184 + v198
															v187 = v201
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
											} else {
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v3)
											}
										}
										if v3 != 0 {
											v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
											base.MemoryCopy(m, v213+v98, v32, v3)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4))) = v108
										v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
										v219 = v217 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))) = uint8(v219)
										v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v221 + v3
										if l0 != 0 {
											v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											if v224 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
												v269 = v17
												return v269
											} else {
												v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
												if v227&int32(2) != 0 {
													v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4)))
													if v230 != 0 {
														F_wolfSSL_Free(m, v230)
														mBase = m.M
														v232 = m.ExcPending
														if v232 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4))) = int32(0)
															v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4)))
															if v236 != 0 {
																v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 32, 1))))
																if v237&int32(1) == int32(0) {
																	F_wolfSSL_Free(m, v236)
																	mBase = m.M
																	v249 = m.ExcPending
																	if v249 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																		v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																		if v253&int32(1) == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																			v269 = v17
																			return v269
																		} else {
																			F_wolfSSL_Free(m, v224)
																			mBase = m.M
																			v259 = m.ExcPending
																			if v259 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																				v269 = v17
																				return v269
																			}
																		}
																	}
																} else {
																	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 24, 4)))
																	if v242 == int32(0) {
																		F_wolfSSL_Free(m, v236)
																		mBase = m.M
																		v249 = m.ExcPending
																		if v249 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																			v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																			if v253&int32(1) == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																				v269 = v17
																				return v269
																			} else {
																				F_wolfSSL_Free(m, v224)
																				mBase = m.M
																				v259 = m.ExcPending
																				if v259 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																					v269 = v17
																					return v269
																				}
																			}
																		}
																	} else {
																		F_wolfSSL_Free(m, v242)
																		mBase = m.M
																		v246 = m.ExcPending
																		if v246 != 0 {
																			return int32(0)
																		} else {
																			F_wolfSSL_Free(m, v236)
																			mBase = m.M
																			v249 = m.ExcPending
																			if v249 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																				v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																				if v253&int32(1) == int32(0) {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																					v269 = v17
																					return v269
																				} else {
																					F_wolfSSL_Free(m, v224)
																					mBase = m.M
																					v259 = m.ExcPending
																					if v259 != 0 {
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																						v269 = v17
																						return v269
																					}
																				}
																			}
																		}
																	}
																}
															} else {
																v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																if v253&int32(1) == int32(0) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																	v269 = v17
																	return v269
																} else {
																	F_wolfSSL_Free(m, v224)
																	mBase = m.M
																	v259 = m.ExcPending
																	if v259 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																		v269 = v17
																		return v269
																	}
																}
															}
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4))) = int32(0)
														v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4)))
														if v236 != 0 {
															v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 32, 1))))
															if v237&int32(1) == int32(0) {
																F_wolfSSL_Free(m, v236)
																mBase = m.M
																v249 = m.ExcPending
																if v249 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																	if v253&int32(1) == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																		v269 = v17
																		return v269
																	} else {
																		F_wolfSSL_Free(m, v224)
																		mBase = m.M
																		v259 = m.ExcPending
																		if v259 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																			v269 = v17
																			return v269
																		}
																	}
																}
															} else {
																v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 24, 4)))
																if v242 == int32(0) {
																	F_wolfSSL_Free(m, v236)
																	mBase = m.M
																	v249 = m.ExcPending
																	if v249 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																		v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																		if v253&int32(1) == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																			v269 = v17
																			return v269
																		} else {
																			F_wolfSSL_Free(m, v224)
																			mBase = m.M
																			v259 = m.ExcPending
																			if v259 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																				v269 = v17
																				return v269
																			}
																		}
																	}
																} else {
																	F_wolfSSL_Free(m, v242)
																	mBase = m.M
																	v246 = m.ExcPending
																	if v246 != 0 {
																		return int32(0)
																	} else {
																		F_wolfSSL_Free(m, v236)
																		mBase = m.M
																		v249 = m.ExcPending
																		if v249 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																			v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																			if v253&int32(1) == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																				v269 = v17
																				return v269
																			} else {
																				F_wolfSSL_Free(m, v224)
																				mBase = m.M
																				v259 = m.ExcPending
																				if v259 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																					v269 = v17
																					return v269
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
															if v253&int32(1) == int32(0) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																v269 = v17
																return v269
															} else {
																F_wolfSSL_Free(m, v224)
																mBase = m.M
																v259 = m.ExcPending
																if v259 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																	v269 = v17
																	return v269
																}
															}
														}
													}
												} else {
													v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4)))
													if v236 != 0 {
														v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 32, 1))))
														if v237&int32(1) == int32(0) {
															F_wolfSSL_Free(m, v236)
															mBase = m.M
															v249 = m.ExcPending
															if v249 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																if v253&int32(1) == int32(0) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																	v269 = v17
																	return v269
																} else {
																	F_wolfSSL_Free(m, v224)
																	mBase = m.M
																	v259 = m.ExcPending
																	if v259 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																		v269 = v17
																		return v269
																	}
																}
															}
														} else {
															v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 24, 4)))
															if v242 == int32(0) {
																F_wolfSSL_Free(m, v236)
																mBase = m.M
																v249 = m.ExcPending
																if v249 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																	if v253&int32(1) == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																		v269 = v17
																		return v269
																	} else {
																		F_wolfSSL_Free(m, v224)
																		mBase = m.M
																		v259 = m.ExcPending
																		if v259 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																			v269 = v17
																			return v269
																		}
																	}
																}
															} else {
																F_wolfSSL_Free(m, v242)
																mBase = m.M
																v246 = m.ExcPending
																if v246 != 0 {
																	return int32(0)
																} else {
																	F_wolfSSL_Free(m, v236)
																	mBase = m.M
																	v249 = m.ExcPending
																	if v249 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 4))) = int32(0)
																		v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
																		if v253&int32(1) == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																			v269 = v17
																			return v269
																		} else {
																			F_wolfSSL_Free(m, v224)
																			mBase = m.M
																			v259 = m.ExcPending
																			if v259 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																				v269 = v17
																				return v269
																			}
																		}
																	}
																}
															}
														}
													} else {
														v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 72, 1))))
														if v253&int32(1) == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
															v269 = v17
															return v269
														} else {
															F_wolfSSL_Free(m, v224)
															mBase = m.M
															v259 = m.ExcPending
															if v259 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
																v269 = v17
																return v269
															}
														}
													}
												}
											}
										} else {
											v269 = v17
											return v269
										}
									} else {
										v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
										if v112&int32(2) == int32(0) {
											v120 = v112
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = int32(0)
											v120 = v112
										}
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4)))
										if v122 != 0 {
											v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 32, 1))))
											if v123&int32(1) == int32(0) {
												F_wolfSSL_Free(m, v122)
												mBase = m.M
												v135 = m.ExcPending
												if v135 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4))) = int32(0)
													v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
													v140 = v138
													v141 = int32(0)
													if v140&int32(1) == v141 {
														v269 = v141
														return v269
													} else {
														F_wolfSSL_Free(m, v17)
														mBase = m.M
														v147 = m.ExcPending
														if v147 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													}
												}
											} else {
												v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 24, 4)))
												if v128 == int32(0) {
													F_wolfSSL_Free(m, v122)
													mBase = m.M
													v135 = m.ExcPending
													if v135 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4))) = int32(0)
														v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
														v140 = v138
														v141 = int32(0)
														if v140&int32(1) == v141 {
															v269 = v141
															return v269
														} else {
															F_wolfSSL_Free(m, v17)
															mBase = m.M
															v147 = m.ExcPending
															if v147 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														}
													}
												} else {
													F_wolfSSL_Free(m, v128)
													mBase = m.M
													v132 = m.ExcPending
													if v132 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_Free(m, v122)
														mBase = m.M
														v135 = m.ExcPending
														if v135 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4))) = int32(0)
															v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
															v140 = v138
															v141 = int32(0)
															if v140&int32(1) == v141 {
																v269 = v141
																return v269
															} else {
																F_wolfSSL_Free(m, v17)
																mBase = m.M
																v147 = m.ExcPending
																if v147 != 0 {
																	return int32(0)
																} else {
																	return int32(0)
																}
															}
														}
													}
												}
											}
										} else {
											v140 = v120
											v141 = int32(0)
											if v140&int32(1) == v141 {
												v269 = v141
												return v269
											} else {
												F_wolfSSL_Free(m, v17)
												mBase = m.M
												v147 = m.ExcPending
												if v147 != 0 {
													return int32(0)
												} else {
													return int32(0)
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
}
func F_wolfSSL_get_fd(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-1)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
		return v6
	}
}
func F_wolfSSL_get_keyblock_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		return int32(-1)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
		v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
		v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
		return (v6 + (v7 + v8)) << (uint(int32(1)) % 32)
	}
}
func F_wolfSSL_get_verify_mode(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v23 int32
	_ = v23
	v2 = int32(0)
	if l0 == v2 {
		v23 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
		if v5&int32(2048) != 0 {
			v23 = v2
		} else {
			v23 = int32(base.Ui32(v5)>>(uint(int32(9))%32))&int32(16) | (int32(base.Ui32(v5)>>(uint(int32(10))%32))&int32(1) | int32(base.Ui32(v5)>>(uint(int32(11))%32))&int32(2))
		}
	}
	return v23
}
func F_wolfSSL_get_version(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	if l0 == int32(0) {
		return int32(8544668)
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
		if v8 != int32(3) {
			return int32(8544668)
		} else {
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
			if base.Ui32(int32(4)) < base.Ui32(v14) {
				return int32(8544668)
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14<<(uint(int32(2))%32)+int32(18536404))), 0, 4)))
				return v24
			}
		}
	}
}
func F_wolfSSL_i2o_ECPublicKey(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	v3 = int32(0)
	if l0 == v3 {
		v53 = v3
		return v53
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
		if v8&int32(2) == int32(0) {
			v13 = F_SetECKeyExternal(m, l0)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v13 != int32(1) {
					v53 = v3
					return v53
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v22 = int32(0)
					v24 = F_wolfSSL_EC_POINT_point2oct(m, v19, v20, int32(4), v22, v22, l0)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						if l1 == int32(0) {
							v53 = v24
							return v53
						} else {
							if v24 == int32(0) {
								v53 = v24
								return v53
							} else {
								v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v30 != 0 {
									v35 = v30
									v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v39 = F_wolfSSL_EC_POINT_point2oct(m, v36, v37, int32(4), v35, v24, l0)
									mBase = m.M
									v40 = m.ExcPending
									if v40 != 0 {
										return int32(0)
									} else {
										v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v39 != 0 {
											if v41 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v35
												return v24
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v41 + v24
												return v24
											}
										} else {
											v49 = int32(0)
											if v41 != 0 {
												v53 = v49
												return v53
											} else {
												F_wolfSSL_Free(m, v35)
												mBase = m.M
												v51 = m.ExcPending
												if v51 != 0 {
													return int32(0)
												} else {
													v53 = v49
													return v53
												}
											}
										}
									}
								} else {
									v31 = F_wolfSSL_Malloc(m, v24)
									mBase = m.M
									v32 = m.ExcPending
									if v32 != 0 {
										return int32(0)
									} else {
										if v31 != 0 {
											v35 = v31
											v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v39 = F_wolfSSL_EC_POINT_point2oct(m, v36, v37, int32(4), v35, v24, l0)
											mBase = m.M
											v40 = m.ExcPending
											if v40 != 0 {
												return int32(0)
											} else {
												v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												if v39 != 0 {
													if v41 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v35
														return v24
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v41 + v24
														return v24
													}
												} else {
													v49 = int32(0)
													if v41 != 0 {
														v53 = v49
														return v53
													} else {
														F_wolfSSL_Free(m, v35)
														mBase = m.M
														v51 = m.ExcPending
														if v51 != 0 {
															return int32(0)
														} else {
															v53 = v49
															return v53
														}
													}
												}
											}
										} else {
											return int32(0)
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v22 = int32(0)
			v24 = F_wolfSSL_EC_POINT_point2oct(m, v19, v20, int32(4), v22, v22, l0)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				if l1 == int32(0) {
					v53 = v24
					return v53
				} else {
					if v24 == int32(0) {
						v53 = v24
						return v53
					} else {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v30 != 0 {
							v35 = v30
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v39 = F_wolfSSL_EC_POINT_point2oct(m, v36, v37, int32(4), v35, v24, l0)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return int32(0)
							} else {
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v39 != 0 {
									if v41 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v35
										return v24
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v41 + v24
										return v24
									}
								} else {
									v49 = int32(0)
									if v41 != 0 {
										v53 = v49
										return v53
									} else {
										F_wolfSSL_Free(m, v35)
										mBase = m.M
										v51 = m.ExcPending
										if v51 != 0 {
											return int32(0)
										} else {
											v53 = v49
											return v53
										}
									}
								}
							}
						} else {
							v31 = F_wolfSSL_Malloc(m, v24)
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return int32(0)
							} else {
								if v31 != 0 {
									v35 = v31
									v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v39 = F_wolfSSL_EC_POINT_point2oct(m, v36, v37, int32(4), v35, v24, l0)
									mBase = m.M
									v40 = m.ExcPending
									if v40 != 0 {
										return int32(0)
									} else {
										v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v39 != 0 {
											if v41 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v35
												return v24
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v41 + v24
												return v24
											}
										} else {
											v49 = int32(0)
											if v41 != 0 {
												v53 = v49
												return v53
											} else {
												F_wolfSSL_Free(m, v35)
												mBase = m.M
												v51 = m.ExcPending
												if v51 != 0 {
													return int32(0)
												} else {
													v53 = v49
													return v53
												}
											}
										}
									}
								} else {
									return int32(0)
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_new(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	v2 = int32(0)
	if l0 == v2 {
		return v2
	} else {
		v7 = F_wolfSSL_Malloc(m, int32(4540))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				return v2
			} else {
				v14 = F_InitSSL(m, v7, l0, int32(0))
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					if int32(0) <= v14 {
						return v7
					} else {
						v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
						F_FreeSSL(m, v7, v19)
						mBase = m.M
						v21 = m.ExcPending
						if v21 != 0 {
							return int32(0)
						} else {
							return v2
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_pending(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
		return v6
	}
}
func F_wolfSSL_set1_verify_cert_store(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	v3 = int32(0)
	if l0 == v3 {
		v38 = v3
		return v38
	} else {
		if l1 == int32(0) {
			v38 = v3
			return v38
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
			if v9 != 0 {
				v17 = v9
			} else {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 328, 4)))
				if v11 != 0 {
					v14 = v11
				} else {
					v14 = v10 + int32(276)
				}
				v17 = v14
			}
			if v17 == l1 {
				return int32(1)
			} else {
				v21 = int32(1)
				v26 = base.AtomicRmwAdd32(m, l1+int32(32), int32(0), v21)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
				F_wolfSSL_X509_STORE_free(m, v27)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 328, 4)))
					if l1 != v34 {
						v36 = l1
					} else {
						v36 = int32(0)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4))) = v36
					v38 = v21
					return v38
				}
			}
		}
	}
}
func F_wolfSSL_set_client_CA_list(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4528, 4)))
	if v6 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4528, 4))) = l1
	goto L3
L5:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4)))
	if v6 == v10 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v12) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v42 = v6
	goto L19
L8:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v12)%32))&int32(1) == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12<<(uint(int32(2))%32)+int32(18536484))), 0, 4)))
	v28 = v6
	goto L10
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
	if v32 != int32(5) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L4
L12:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	m.T0[v25].(func(*base.Module, int32))(m, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	F_wolfSSL_Free(m, v28)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L15
	} else {
		goto L17
	}
L15:
	;
	return
L16:
	;
	goto L14
L17:
	;
	if v31 != 0 {
		v28 = v31
		goto L10
	} else {
		goto L18
	}
L18:
	;
	goto L11
L19:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	F_wolfSSL_Free(m, v42)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L15
	} else {
		goto L21
	}
L20:
	;
	goto L4
L21:
	;
	if v45 != 0 {
		v42 = v45
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
}
func F_wolfSSL_set_locking_callback(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998140, 0, 4))) = l0
	return
}
func F_wolfSSL_set_quiet_shutdown(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	if l1 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v3 | int32(256)
	} else {
	}
	return
}
func F_wolfSSL_set_rfd(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = l0 + int32(452)
	return int32(1)
}
func F_wolfSSL_set_shutdown(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
		v9 = base.I32_rotr(l1&int32(3), int32(8))
		v10 = int32(5)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v3&int32(-100663297) | int32(base.Ui32(v9<<(uint(v10)%32)&int32(1073741824)|v9<<(uint(int32(7))%32))>>(uint(v10)%32))
	} else {
	}
	return
}
func F_wolfSSL_want_read(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	return base.B2i32(v2 == int32(-323))
}
func F_wolfSSL_writev(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(1024)
	m.G0 = v16
	if l2 <= v4 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v16 + int32(1024)
	return v157
L2:
	;
	if l0 != 0 {
		goto L31
	} else {
		goto L32
	}
L3:
	;
	v126 = v4
	v129 = v16
	v132 = int32(1)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v26 = l1 + int32(4)
	v27 = v4
	v28 = l2
	goto L6
L6:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if base.Ui32(v27^int32(-1)) < base.Ui32(v36) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v47 = base.B2i32(base.Ui32(v43) < base.Ui32(int32(1025)))
	if base.Ui32(v43) < base.Ui32(int32(1025)) {
		v53 = v16
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v157 = int32(-132)
	goto L1
L9:
	;
	goto L10
L10:
	;
	v43 = v27 + v36
	v45 = v28 - int32(1)
	if v45 != 0 {
		v26 = v26 + int32(8)
		v27 = v43
		v28 = v45
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	v54 = int32(0)
	if l2 != int32(1) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v48 = F_wolfSSL_Malloc(m, v43)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(0)
L15:
	;
	if v48 != 0 {
		v53 = v48
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v157 = int32(-303)
	goto L1
L17:
	;
	v65 = l1
	v67 = v54
	v68 = v54
	goto L20
L18:
	;
	v105 = v54
	v106 = v54
	goto L19
L19:
	;
	v115 = l1 + v106<<(uint(int32(3))%32)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	if v116 == int32(0) {
		v126 = v43
		v129 = v53
		v132 = v47
		goto L2
	} else {
		goto L30
	}
L20:
	;
	v76 = v65 + int32(4)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	if v77 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if l2&int32(1) == int32(0) {
		v126 = v43
		v129 = v53
		v132 = v47
		goto L2
	} else {
		goto L29
	}
L22:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	base.MemoryCopy(m, v67+v53, v79, v77)
	goto L24
L23:
	;
	goto L24
L24:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v82 = v81 + v67
	v84 = v65 + int32(12)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	if v85 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(8))), 0, 4)))
	base.MemoryCopy(m, v82+v53, v89, v85)
	goto L27
L26:
	;
	goto L27
L27:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v92 = v91 + v82
	v96 = v68 + int32(2)
	if l2&int32(2147483646) != v96 {
		v65 = v65 + int32(16)
		v67 = v92
		v68 = v96
		goto L20
	} else {
		goto L28
	}
L28:
	;
	goto L21
L29:
	;
	v105 = v92
	v106 = v96
	goto L19
L30:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	base.MemoryCopy(m, v105+v53, v120, v116)
	v126 = v43
	v129 = v53
	v132 = v47
	goto L2
L31:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
	if v135 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v150 = int32(-173)
	goto L33
L33:
	;
	if v132 != 0 {
		v157 = v150
		goto L1
	} else {
		goto L39
	}
L34:
	;
	m.T0[v135].(func(*base.Module, int32, int32, int32))(m, l0, int32(8), int32(1))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L14
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v142 = F_SendData(m, l0, v129, v126)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L14
	} else {
		goto L38
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(8)
	goto L36
L38:
	;
	v150 = v142 | v142>>(uint(int32(31))%32)
	goto L33
L39:
	;
	F_wolfSSL_Free(m, v129)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L14
	} else {
		goto L40
	}
L40:
	;
	v157 = v150
	goto L1
}
func F_wolfssl_read_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	if l0 == int32(0) {
		return int32(-463)
	} else {
		v8 = F_ftell(m, l0)
		mBase = m.M
		if v8 < int32(0) {
			v11 = m.G1
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			if v12 != int32(70) {
				return int32(-463)
			} else {
				return int32(-462)
			}
		} else {
			v19 = F_fseek(m, l0, int32(0), int32(2))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				if v19 != 0 {
					return int32(-463)
				} else {
					v23 = F_ftell(m, l0)
					mBase = m.M
					v24 = v23 - v8
					if v24 < int32(0) {
						return int32(-463)
					} else {
						v28 = F_fseek(m, l0, v8, int32(0))
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							if v28 != 0 {
								return int32(-463)
							} else {
								if base.Ui32(v24-int32(4194305)) < base.Ui32(int32(-4194304)) {
									return int32(-463)
								} else {
									v34 = F_wolfSSL_Malloc(m, v24)
									mBase = m.M
									v35 = m.ExcPending
									if v35 != 0 {
										return int32(0)
									} else {
										if v34 == int32(0) {
											return int32(-125)
										} else {
											v41 = F_fread(m, v34, int32(1), v24, l0)
											mBase = m.M
											v42 = m.ExcPending
											if v42 != 0 {
												return int32(0)
											} else {
												if v41 == v24 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v24
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v34
													return int32(0)
												} else {
													F_wolfSSL_Free(m, v34)
													mBase = m.M
													v49 = m.ExcPending
													if v49 != 0 {
														return int32(0)
													} else {
														return int32(-463)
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
	}
}
