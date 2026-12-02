package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL10check_datePK13st_mysql_time16date_conv_mode_tPi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	v5 = int32(1)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v6 != 0 {
		v22 = v5
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v7 != 0 {
			v22 = v5
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v8 != 0 {
				v22 = v5
			} else {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				if v10 != int32(1) {
					v22 = int32(0)
				} else {
					v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v13 != 0 {
						v22 = int32(1)
					} else {
						v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v15 != 0 {
							v22 = int32(1)
						} else {
							v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							if v18 != 0 {
								v22 = int32(1)
							} else {
								v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								v22 = base.B2i32(v19 != int32(0))
							}
						}
					}
				}
			}
		}
	}
	v25 = base.I64_extend_i32_u(l1 & int32(58720256))
	v26 = int32(0)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v29 == int32(2) {
		v91 = v26
	} else {
		if v22 != 0 {
			if v25&int64(8388608) != int64(0) {
				v36 = int32(2)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v37 == int32(0) {
					v83 = v36
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
					v91 = int32(1)
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v40 == int32(0) {
						v83 = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
						v91 = int32(1)
					} else {
						v44 = int32(2)
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
						if v45 != 0 {
							v83 = v44
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
							v91 = int32(1)
						} else {
							if v25&int64(33554432) != int64(0) {
								v91 = v26
							} else {
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v50 == int32(0) {
									v91 = v26
								} else {
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(18548351))), 0, 1))))
									if base.Ui32(v53) <= base.Ui32(v56) {
										v91 = v26
									} else {
										if v50 != int32(2) {
											v83 = v44
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
											v91 = int32(1)
										} else {
											v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											if v60&int32(3) != 0 {
												v83 = v44
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
												v91 = int32(1)
											} else {
												v64 = base.I32_rem_u_s(v60, int32(100))
												if v64 == int32(0) {
													v68 = base.I32_rem_u_s(v60, int32(400))
													if v53 != int32(29) {
														v83 = v44
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
														v91 = int32(1)
													} else {
														if v60 == int32(0) {
															v83 = v44
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
															v91 = int32(1)
														} else {
															if v68 != 0 {
																v83 = v44
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
																v91 = int32(1)
															} else {
																v91 = v26
															}
														}
													}
												} else {
													if v53 != int32(29) {
														v83 = v44
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
														v91 = int32(1)
													} else {
														v91 = v26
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
				v44 = int32(2)
				v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
				if v45 != 0 {
					v83 = v44
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
					v91 = int32(1)
				} else {
					if v25&int64(33554432) != int64(0) {
						v91 = v26
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v50 == int32(0) {
							v91 = v26
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(18548351))), 0, 1))))
							if base.Ui32(v53) <= base.Ui32(v56) {
								v91 = v26
							} else {
								if v50 != int32(2) {
									v83 = v44
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
									v91 = int32(1)
								} else {
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									if v60&int32(3) != 0 {
										v83 = v44
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
										v91 = int32(1)
									} else {
										v64 = base.I32_rem_u_s(v60, int32(100))
										if v64 == int32(0) {
											v68 = base.I32_rem_u_s(v60, int32(400))
											if v53 != int32(29) {
												v83 = v44
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
												v91 = int32(1)
											} else {
												if v60 == int32(0) {
													v83 = v44
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
													v91 = int32(1)
												} else {
													if v68 != 0 {
														v83 = v44
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
														v91 = int32(1)
													} else {
														v91 = v26
													}
												}
											}
										} else {
											if v53 != int32(29) {
												v83 = v44
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
												v91 = int32(1)
											} else {
												v91 = v26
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
			if v25&int64(16777216) == int64(0) {
				v91 = v26
			} else {
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v83 = v79 | int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
				v91 = int32(1)
			}
		}
	}
	return base.B2i32(v91 != int32(0))
}
func F__ZL10cmp_doublePvPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 float64
	_ = v7
	var v8 float64
	_ = v8
	var v11 int32
	_ = v11
	v7 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v8 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	if base.F64_lt(v7, v8) != 0 {
		v11 = int32(-1)
	} else {
		v11 = base.F64_ne(v7, v8)
	}
	return v11
}
func F__ZL10do_field_1PK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 1))) = uint8(v4)
	return
}
func F__ZL10do_field_8PK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 1))) = uint8(v4)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1, 1))) = uint8(v8)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 1))) = uint8(v12)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3, 1))) = uint8(v16)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 1))) = uint8(v20)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 5, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 5, 1))) = uint8(v24)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 6, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 6, 1))) = uint8(v28)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 7, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 7, 1))) = uint8(v32)
	return
}
func F__ZL10drop_tableP10handlertonPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v13 = F_strlen(m, l1)
	mBase = m.M
	v20 = v13 + int32(1)
	goto L3
L1:
	;
	v34 = v32 + int32(1)
	v35 = F_strlen(m, v34)
	mBase = m.M
	v36 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 60, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4))) = v36
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-48))), 0, 4))) = v6 + int32(-40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-44))), 0, 4))) = v6 + int32(-12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v6 + int32(-24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v6 + int32(-4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v6 + int32(-32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v6 + int32(-8)
	v67 = F_sscanf(m, v34, int32(8570516), v8)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	goto L1
L3:
	;
	v22 = int32(0)
	if v20 == v22 {
		v32 = v22
		goto L2
	} else {
		goto L5
	}
L4:
	;
	v32 = v27
	goto L2
L5:
	;
	v26 = v20 - int32(1)
	v27 = v26 + l1
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	if v28 != int32(47) {
		v20 = v26
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 60, 4)))
	if v71 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	m.G0 = v8 - int32(-64)
	return v94
L10:
	;
	v94 = int32(44)
	goto L9
L11:
	;
	v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 5, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v74-int32(48)) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v80 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v71)), 0, 1))))
	if base.Ui32(int32(10)) <= base.Ui32(v80-int32(48)) {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	v85 = int32(0)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4)))
	if base.B2i32(v86 != v35)&base.B2i32(v88 != v35) == v85 {
		v94 = v85
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
}
func F__ZL10find_filesP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEPK12Lex_ident_dbPKcPKS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v165 int32
	_ = v165
	var v176 int32
	_ = v176
	v6 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v15 = v12 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = l1
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 1))) = uint8(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16071144)
	v22 = int32(8)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v23 == v6 {
		v33 = v22
		v34 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v33)), 0, 4))) = v34
	if l2 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v26 == int32(0) {
		v33 = v22
		v34 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v23
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v33 = int32(12)
	v34 = v23 + v30
	goto L1
L4:
	;
	m.G0 = v12 + int32(48)
	return v176
L5:
	;
	v39 = int32(65536)
	goto L7
L6:
	;
	v39 = int32(81920)
	goto L7
L7:
	;
	v40 = F_my_dir(m, l3, v39)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v40 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v46 = m.G1
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(368))), 0, 4)))
	goto L13
L11:
	;
	goto L12
L12:
	;
	if l2 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L13:
	;
	if l2 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v62 = m.G1
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(368))), 0, 4)))
	goto L18
L15:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v52 != int32(44) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v55
	F_my_error(m, int32(1049), int32(0), v12)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v176 = int32(2)
	goto L4
L18:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l3
	F_my_error(m, int32(1018), int32(0), v12+int32(16))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L8
	} else {
		goto L19
	}
L19:
	;
	v176 = int32(2)
	goto L4
L20:
	;
	F_my_dirend(m, v40)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L8
	} else {
		goto L45
	}
L21:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(48))), 0, 4)))
	v136 = int32(4)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v136)), 0, 4)))
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138<<(uint(int32(2))%32))), 27473744, 1))))
	if v141&v136 != 0 {
		goto L40
	} else {
		goto L41
	}
L22:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	if v78 == int32(0) {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v122 = F__Z23ha_discover_table_namesP3THDPK25st_mysql_const_lex_stringP9st_my_dirP21Discovered_table_listb(m, l0, l2, v40, v15, int32(0))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L8
	} else {
		goto L38
	}
L25:
	;
	v85 = int32(4)
	v86 = int32(0)
	goto L26
L26:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v93 = v92 + v85
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 24, 4)))
	if v95&int32(57344) != int32(16384) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L21
L28:
	;
	v118 = v86 + int32(1)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	if base.Ui32(v118) < base.Ui32(v119) {
		v85 = v85 + int32(8)
		v86 = v118
		goto L26
	} else {
		goto L37
	}
L29:
	;
	v101 = v93 - int32(4)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27477292, 0, 4)))
	if v103 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v106 = F_strlen(m, v105)
	mBase = m.M
	v107 = F_my_hash_search(m, int32(27477280), v105, v106)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L8
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v111 = F__ZN21Discovered_table_list8add_fileEPKc(m, v15, v110)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L8
	} else {
		goto L35
	}
L33:
	;
	if v107 != 0 {
		goto L28
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	if v111 != 0 {
		goto L20
	} else {
		goto L36
	}
L36:
	;
	goto L28
L37:
	;
	goto L27
L38:
	;
	if v122 != 0 {
		goto L20
	} else {
		goto L39
	}
L39:
	;
	goto L21
L40:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	F_my_qsort(m, v145, v146, int32(4), int32(3305))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L8
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	F_my_dirend(m, v40)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L8
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	v176 = int32(0)
	goto L4
L45:
	;
	v176 = int32(1)
	goto L4
}
func F__ZL10get_lengthjjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return l0&int32(-16) + int32(16)
}
func F__ZL10heap_panicP10handlerton17ha_panic_function(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	v4 = F___pthread_mutex_lock(m, int32(18966540))
	mBase = m.M
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748292, 0, 4)))
	if v6 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	v45 = F___pthread_mutex_unlock(m, int32(18966540))
	mBase = m.M
	return int32(0)
L2:
	;
	v39 = v25
	goto L28
L3:
	;
	v30 = v28
	goto L21
L4:
	;
	if l1 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748296, 0, 4)))
	if v25 == int32(0) {
		goto L1
	} else {
		goto L19
	}
L7:
	;
	v9 = v6
	goto L10
L8:
	;
	goto L9
L9:
	;
	v19 = v6
	goto L16
L10:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v13 = F_hp_close(m, v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748296, 0, 4)))
	if v18 != 0 {
		v28 = v18
		goto L3
	} else {
		goto L15
	}
L12:
	;
	return int32(0)
L13:
	;
	if v11 != 0 {
		v9 = v11
		goto L10
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	goto L1
L16:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v21 != 0 {
		v19 = v21
		goto L16
	} else {
		goto L18
	}
L17:
	;
	goto L6
L18:
	;
	goto L17
L19:
	;
	if l1 != 0 {
		goto L2
	} else {
		goto L20
	}
L20:
	;
	v28 = v25
	goto L3
L21:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 176, 4)))
	if v34 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L1
L23:
	;
	F_hp_free(m, v33)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L12
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	if v32 != 0 {
		v30 = v32
		goto L21
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	goto L22
L28:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	if v41 != 0 {
		v39 = v41
		goto L28
	} else {
		goto L30
	}
L29:
	;
	goto L1
L30:
	;
	goto L29
}
