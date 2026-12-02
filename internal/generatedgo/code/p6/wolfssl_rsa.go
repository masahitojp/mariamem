package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_RSA_LoadDer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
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
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v5
	if l0 == v5 {
		v128 = int32(-1)
		m.G0 = v9 + int32(16)
		return v128
	} else {
		if l2 <= int32(0) {
			v128 = int32(-1)
			m.G0 = v9 + int32(16)
			return v128
		} else {
			if l1 == int32(0) {
				v128 = int32(-1)
				m.G0 = v9 + int32(16)
				return v128
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				if v19 != 0 {
					v21 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))) = uint16(v21)
					v28 = F_ToTraditionalInline_ex2(m, l1, v9+int32(12), l2, v9+int32(8), v21)
					mBase = m.M
					if int32(0) <= v28 {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))) = uint16(v31)
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						if l3 == int32(1) {
							if v36 == int32(0) {
								v45 = int32(-173)
							} else {
								v44 = F__RsaPrivateKeyDecode(m, l1, v9+int32(12), v36, l2)
								mBase = m.M
								v45 = v44
							}
							if int32(0) <= v45 {
								v115 = F_SetRsaExternal(m, l0)
								mBase = m.M
								v118 = m.ExcPending
								if v118 != 0 {
									return int32(0)
								} else {
									if v115 == int32(0) {
										v128 = int32(-1)
									} else {
										v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
										v122 = int32(1)
										v123 = v121 | v122
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v123)
										v128 = v122
									}
									m.G0 = v9 + int32(16)
									return v128
								}
							} else {
								v128 = int32(-1)
								m.G0 = v9 + int32(16)
								return v128
							}
						} else {
							v51 = int32(0)
							v54 = m.G0
							v56 = v54 - int32(16)
							m.G0 = v56
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4))) = v51
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = v51
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v51
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v51
							if v36 == v51 {
								v106 = int32(-173)
							} else {
								v75 = F_wc_RsaPublicKeyDecode_ex(m, l1, v9+int32(12), l2, v56+int32(12), v56+int32(4), v56+int32(8), v56)
								mBase = m.M
								if v75 != 0 {
									v106 = v75
								} else {
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
									if v76 == int32(0) {
										v106 = int32(-173)
									} else {
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
										if v81 == int32(0) {
											v106 = int32(-173)
										} else {
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16488, 4))) = int32(0)
											v88 = F_sp_init(m, v36)
											mBase = m.M
											if v88 != 0 {
												v106 = int32(-110)
											} else {
												v90 = int32(-142)
												v91 = F_sp_read_unsigned_bin(m, v36, v76, v85)
												mBase = m.M
												if v91 != 0 {
													v101 = v36
													v102 = v90
													F_sp_clear(m, v101)
													mBase = m.M
													v106 = v102
												} else {
													v93 = v36 + int32(2060)
													v94 = F_sp_init(m, v93)
													mBase = m.M
													if v94 != 0 {
														v101 = v36
														v102 = int32(-110)
														F_sp_clear(m, v101)
														mBase = m.M
														v106 = v102
													} else {
														v96 = F_sp_read_unsigned_bin(m, v93, v81, v84)
														mBase = m.M
														if v96 == int32(0) {
															v106 = int32(0)
														} else {
															F_sp_clear(m, v36)
															mBase = m.M
															v101 = v93
															v102 = v90
															F_sp_clear(m, v101)
															mBase = m.M
															v106 = v102
														}
													}
												}
											}
										}
									}
								}
							}
							m.G0 = v56 + int32(16)
							if v106 < int32(0) {
								v128 = int32(-1)
								m.G0 = v9 + int32(16)
								return v128
							} else {
								v115 = F_SetRsaExternal(m, l0)
								mBase = m.M
								v118 = m.ExcPending
								if v118 != 0 {
									return int32(0)
								} else {
									if v115 == int32(0) {
										v128 = int32(-1)
									} else {
										v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
										v122 = int32(1)
										v123 = v121 | v122
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v123)
										v128 = v122
									}
									m.G0 = v9 + int32(16)
									return v128
								}
							}
						}
					} else {
						if v28 == int32(-140) {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
							if l3 == int32(1) {
								if v36 == int32(0) {
									v45 = int32(-173)
								} else {
									v44 = F__RsaPrivateKeyDecode(m, l1, v9+int32(12), v36, l2)
									mBase = m.M
									v45 = v44
								}
								if int32(0) <= v45 {
									v115 = F_SetRsaExternal(m, l0)
									mBase = m.M
									v118 = m.ExcPending
									if v118 != 0 {
										return int32(0)
									} else {
										if v115 == int32(0) {
											v128 = int32(-1)
										} else {
											v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
											v122 = int32(1)
											v123 = v121 | v122
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v123)
											v128 = v122
										}
										m.G0 = v9 + int32(16)
										return v128
									}
								} else {
									v128 = int32(-1)
									m.G0 = v9 + int32(16)
									return v128
								}
							} else {
								v51 = int32(0)
								v54 = m.G0
								v56 = v54 - int32(16)
								m.G0 = v56
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4))) = v51
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = v51
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v51
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v51
								if v36 == v51 {
									v106 = int32(-173)
								} else {
									v75 = F_wc_RsaPublicKeyDecode_ex(m, l1, v9+int32(12), l2, v56+int32(12), v56+int32(4), v56+int32(8), v56)
									mBase = m.M
									if v75 != 0 {
										v106 = v75
									} else {
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
										if v76 == int32(0) {
											v106 = int32(-173)
										} else {
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
											if v81 == int32(0) {
												v106 = int32(-173)
											} else {
												v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
												v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16488, 4))) = int32(0)
												v88 = F_sp_init(m, v36)
												mBase = m.M
												if v88 != 0 {
													v106 = int32(-110)
												} else {
													v90 = int32(-142)
													v91 = F_sp_read_unsigned_bin(m, v36, v76, v85)
													mBase = m.M
													if v91 != 0 {
														v101 = v36
														v102 = v90
														F_sp_clear(m, v101)
														mBase = m.M
														v106 = v102
													} else {
														v93 = v36 + int32(2060)
														v94 = F_sp_init(m, v93)
														mBase = m.M
														if v94 != 0 {
															v101 = v36
															v102 = int32(-110)
															F_sp_clear(m, v101)
															mBase = m.M
															v106 = v102
														} else {
															v96 = F_sp_read_unsigned_bin(m, v93, v81, v84)
															mBase = m.M
															if v96 == int32(0) {
																v106 = int32(0)
															} else {
																F_sp_clear(m, v36)
																mBase = m.M
																v101 = v93
																v102 = v90
																F_sp_clear(m, v101)
																mBase = m.M
																v106 = v102
															}
														}
													}
												}
											}
										}
									}
								}
								m.G0 = v56 + int32(16)
								if v106 < int32(0) {
									v128 = int32(-1)
									m.G0 = v9 + int32(16)
									return v128
								} else {
									v115 = F_SetRsaExternal(m, l0)
									mBase = m.M
									v118 = m.ExcPending
									if v118 != 0 {
										return int32(0)
									} else {
										if v115 == int32(0) {
											v128 = int32(-1)
										} else {
											v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
											v122 = int32(1)
											v123 = v121 | v122
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v123)
											v128 = v122
										}
										m.G0 = v9 + int32(16)
										return v128
									}
								}
							}
						} else {
							v128 = int32(-1)
							m.G0 = v9 + int32(16)
							return v128
						}
					}
				} else {
					v128 = int32(-1)
					m.G0 = v9 + int32(16)
					return v128
				}
			}
		}
	}
}
func F_wolfSSL_RSA_get_method(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		return v6
	}
}
func F_wolfSSL_RSA_sign_generic_padding(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F_wolfSSL_RSA_sign_mgf(m, l0, l1, l2, l3, l4, l5, l6, l7, l0, int32(-1))
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_wolfSSL_RSA_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	v2 = int32(0)
	if l0 == v2 {
		v125 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v125
L2:
	;
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	if v5&int32(1) == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if l0 != 0 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	goto L5
L5:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v119 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L6:
	;
	if v116 != int32(1) {
		v125 = v2
		goto L1
	} else {
		goto L59
	}
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v15 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v12 != 0 {
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v116 = int32(-1)
	goto L6
L11:
	;
	goto L10
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16488, 4))) = int32(0)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v43 != 0 {
		goto L21
	} else {
		goto L22
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16488, 4))) = int32(0)
	v116 = int32(-1)
	goto L6
L14:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v25 == int32(0) {
		goto L12
	} else {
		goto L18
	}
L15:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	if v18 == int32(0) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v21 = F_sp_copy(m, v18, v12)
	mBase = m.M
	if v21 == int32(0) {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v28 == int32(0) {
		goto L13
	} else {
		goto L19
	}
L19:
	;
	v33 = F_sp_copy(m, v28, v12+int32(2060))
	mBase = m.M
	if v33 == int32(0) {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	goto L13
L21:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if v44 != 0 {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	goto L23
L23:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v54 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16488, 4))) = int32(1)
	goto L23
L25:
	;
	v47 = F_sp_copy(m, v44, v12+int32(4120))
	mBase = m.M
	if v47 == int32(0) {
		goto L24
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v116 = int32(-1)
	goto L6
L28:
	;
	goto L27
L29:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v65 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	if v57 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v60 = F_sp_copy(m, v57, v12+int32(6180))
	mBase = m.M
	if v60 == int32(0) {
		goto L29
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v116 = int32(-1)
	goto L6
L34:
	;
	goto L33
L35:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v76 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L36:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	if v68 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v71 = F_sp_copy(m, v68, v12+int32(8240))
	mBase = m.M
	if v71 == int32(0) {
		goto L35
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v116 = int32(-1)
	goto L6
L40:
	;
	goto L39
L41:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v87 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L42:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	if v79 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v82 = F_sp_copy(m, v79, v12+int32(10300))
	mBase = m.M
	if v82 == int32(0) {
		goto L41
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v116 = int32(-1)
	goto L6
L46:
	;
	goto L45
L47:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v98 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L48:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
	if v90 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v93 = F_sp_copy(m, v90, v12+int32(12360))
	mBase = m.M
	if v93 == int32(0) {
		goto L47
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v116 = int32(-1)
	goto L6
L52:
	;
	goto L51
L53:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	v110 = int32(1)
	v111 = v109 | v110
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v111)
	v116 = v110
	goto L6
L54:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	if v101 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v104 = F_sp_copy(m, v101, v12+int32(14420))
	mBase = m.M
	if v104 == int32(0) {
		goto L53
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v116 = int32(-1)
	goto L6
L58:
	;
	goto L57
L59:
	;
	goto L5
L60:
	;
	v125 = v124
	goto L1
L61:
	;
	v124 = int32(-173)
	goto L60
L62:
	;
	goto L63
L63:
	;
	v123 = F_sp_unsigned_bin_size(m, v119)
	mBase = m.M
	v124 = v123
	goto L60
}
