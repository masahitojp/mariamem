package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_WOLFSSL_CIPHER_mode(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	v2 = int32(0)
	if l0 == v2 {
		v96 = int32(0)
	} else {
		v7 = F_strcmp(m, l0, int32(15927349))
		mBase = m.M
		if v7 == int32(0) {
			v96 = int32(10)
		} else {
			v12 = F_strcmp(m, l0, int32(15927357))
			mBase = m.M
			if v12 == int32(0) {
				v96 = int32(12)
			} else {
				v17 = F_strcmp(m, l0, int32(15919744))
				mBase = m.M
				if v17 == int32(0) {
					v96 = int32(11)
				} else {
					v22 = F_strcmp(m, l0, int32(15919752))
					mBase = m.M
					if v22 == int32(0) {
						v96 = int32(13)
					} else {
						v27 = F_strcmp(m, l0, int32(15927313))
						mBase = m.M
						if v27 == int32(0) {
							v96 = int32(1)
						} else {
							v32 = F_strcmp(m, l0, int32(15927325))
							mBase = m.M
							if v32 == int32(0) {
								v96 = int32(2)
							} else {
								v37 = F_strcmp(m, l0, int32(15927337))
								mBase = m.M
								if v37 == int32(0) {
									v96 = int32(3)
								} else {
									v42 = F_strcmp(m, l0, int32(15919765))
									mBase = m.M
									if v42 == int32(0) {
										v96 = int32(21)
									} else {
										v47 = F_strcmp(m, l0, int32(15919777))
										mBase = m.M
										if v47 == int32(0) {
											v96 = int32(22)
										} else {
											v52 = F_strcmp(m, l0, int32(15919789))
											mBase = m.M
											if v52 == int32(0) {
												v96 = int32(23)
											} else {
												v57 = F_strcmp(m, l0, int32(15919801))
												mBase = m.M
												if v57 == int32(0) {
													v96 = int32(4)
												} else {
													v62 = F_strcmp(m, l0, int32(15919813))
													mBase = m.M
													if v62 == int32(0) {
														v96 = int32(5)
													} else {
														v67 = F_strcmp(m, l0, int32(15919825))
														mBase = m.M
														if v67 == int32(0) {
															v96 = int32(6)
														} else {
															v72 = F_strcmp(m, l0, int32(15919837))
															mBase = m.M
															if v72 == int32(0) {
																v96 = int32(7)
															} else {
																v77 = F_strcmp(m, l0, int32(15919849))
																mBase = m.M
																if v77 == int32(0) {
																	v96 = int32(8)
																} else {
																	v82 = F_strcmp(m, l0, int32(15919861))
																	mBase = m.M
																	if v82 == int32(0) {
																		v96 = int32(9)
																	} else {
																		v87 = F_strcmp(m, l0, int32(15919888))
																		mBase = m.M
																		if v87 == int32(0) {
																			v96 = int32(38)
																		} else {
																			v94 = F_strcmp(m, l0, int32(15919906))
																			mBase = m.M
																			if v94 != 0 {
																				v95 = int32(0)
																			} else {
																				v95 = int32(39)
																			}
																			v96 = v95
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
			}
		}
	}
	v98 = v96 - int32(1)
	if base.Ui32(v98) <= base.Ui32(int32(37)) {
		v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(15928128))), 0, 1))))
		v104 = v103
	} else {
		v104 = v2
	}
	return v104
}
func F_wolfSSL_get_cipher_suite_from_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	v6 = int32(-173)
	if l0 == int32(0) {
		v81 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v81
L2:
	;
	if l1 == int32(0) {
		v81 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v81 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(0) {
		v81 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v21 = F_strchr(m, l0, int32(58))
	mBase = m.M
	if v21 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v81 = v80
	goto L1
L7:
	;
	v32 = int32(-592)
	goto L12
L8:
	;
	v24 = v21 - l0
	goto L7
L9:
	;
	goto L10
L10:
	;
	v23 = F_strlen(m, l0)
	mBase = m.M
	v24 = v23
	goto L7
L11:
	;
	v80 = v77
	goto L6
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(18521424))), 0, 4)))
	v38 = F_strncmp(m, l0, v37, v24)
	mBase = m.M
	if v38 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v77 = int32(-173)
	goto L11
L14:
	;
	v73 = v32 + int32(16)
	if v73 != 0 {
		v32 = v73
		goto L12
	} else {
		goto L35
	}
L15:
	;
	if l1 != 0 {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v37)), 0, 1))))
	if v42 == int32(0) {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(18521428))), 0, 4)))
	v48 = F_strncmp(m, l0, v47, v24)
	mBase = m.M
	if v48 != 0 {
		goto L14
	} else {
		goto L20
	}
L19:
	;
	goto L18
L20:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v47)), 0, 1))))
	if v50 != 0 {
		goto L14
	} else {
		goto L21
	}
L21:
	;
	goto L15
L22:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(18521432))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v54)
	goto L24
L23:
	;
	goto L24
L24:
	;
	if l2 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(18521433))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v58)
	goto L27
L26:
	;
	goto L27
L27:
	;
	goto L29
L29:
	;
	goto L30
L30:
	;
	goto L32
L32:
	;
	goto L33
L33:
	;
	v66 = int32(0)
	if l3 == v66 {
		v77 = v66
		goto L11
	} else {
		goto L34
	}
L34:
	;
	v69 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v69
	v80 = v69
	goto L6
L35:
	;
	goto L13
}
func F_wolfSSL_set_cipher_list(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v3 = int32(0)
	if l0 == v3 {
		v16 = v3
		return v16
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v6 == int32(0) {
			v16 = v3
			return v16
		} else {
			v9 = F_AllocateSuites(m, l0)
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return int32(0)
			} else {
				if v9 != 0 {
					v16 = v3
				} else {
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v15 = F_wolfSSL_parse_cipher_list(m, int32(0), l0, v14, l1)
					mBase = m.M
					v16 = v15
				}
				return v16
			}
		}
	}
}
