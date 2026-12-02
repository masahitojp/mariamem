package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK13Field_decimal13get_copy_funcEPK5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	v4 = int32(1967)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 244, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 244, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l1)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			if v7 != v13 {
				v52 = v4
				return v52
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 444, 4)))
				v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 444, 4)))
					v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l1)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						if v18 != v22 {
							v52 = v4
							return v52
						} else {
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 152, 4)))
							v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v28 = m.ExcPending
							if v28 != 0 {
								return int32(0)
							} else {
								v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 152, 4)))
								v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, l1)
								mBase = m.M
								v32 = m.ExcPending
								if v32 != 0 {
									return int32(0)
								} else {
									if v27 != v31 {
										v52 = v4
										return v52
									} else {
										v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
										v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 139, 1))))
										if v34 != v35 {
											v52 = v4
											return v52
										} else {
											v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
											if v37 != int32(1) {
												v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
												v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 2))))
												if v47 != v48 {
													v52 = v4
													return v52
												} else {
													v50 = F__ZNK5Field23get_identical_copy_funcEv(m, l0)
													mBase = m.M
													v51 = m.ExcPending
													if v51 != 0 {
														return int32(0)
													} else {
														v52 = v50
														return v52
													}
												}
											} else {
												v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 138, 1))))
												if v40 != 0 {
													v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
													v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 2))))
													if v47 != v48 {
														v52 = v4
														return v52
													} else {
														v50 = F__ZNK5Field23get_identical_copy_funcEv(m, l0)
														mBase = m.M
														v51 = m.ExcPending
														if v51 != 0 {
															return int32(0)
														} else {
															v52 = v50
															return v52
														}
													}
												} else {
													v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 212, 4)))
													v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, l0)
													mBase = m.M
													v44 = m.ExcPending
													if v44 != 0 {
														return int32(0)
													} else {
														if v43 == int32(0) {
															v52 = v4
															return v52
														} else {
															v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
															v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 2))))
															if v47 != v48 {
																v52 = v4
																return v52
															} else {
																v50 = F__ZNK5Field23get_identical_copy_funcEv(m, l0)
																mBase = m.M
																v51 = m.ExcPending
																if v51 != 0 {
																	return int32(0)
																} else {
																	v52 = v50
																	return v52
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
func F__ZNK13Field_decimal3cmpEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	v4 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v9 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519764, 0, 4)))
	v17 = v15 + int32(1)
	v19 = l1
	v20 = l2
	v21 = v9
	v24 = v4
	goto L7
L4:
	;
	return v100
L5:
	;
	if v27 == int32(45) {
		goto L19
	} else {
		goto L20
	}
L6:
	;
	if v26 != int32(45) {
		goto L5
	} else {
		goto L18
	}
L7:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v26 == v27 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	return int32(0)
L9:
	;
	if v26 == int32(45) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v17)), 0, 1))))
	if v30&int32(8) != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v17)), 0, 1))))
	if v38&int32(8) != 0 {
		goto L9
	} else {
		goto L13
	}
L12:
	;
	switch v26 - int32(43) {
	case 0, 5:
		goto L11
	default:
		goto L5
	case 2:
		v100 = int32(-1)
		goto L4
	}
L13:
	;
	switch v27 - int32(43) {
	case 0, 5:
		goto L9
	default:
		goto L6
	}
L14:
	;
	v47 = int32(-2)
	goto L16
L15:
	;
	v47 = v24
	goto L16
L16:
	;
	v48 = int32(1)
	v53 = v21 - v48
	if v53 != 0 {
		v19 = v19 + v48
		v20 = v20 + v48
		v21 = v53
		v24 = v47
		goto L7
	} else {
		goto L17
	}
L17:
	;
	goto L8
L18:
	;
	return int32(-1)
L19:
	;
	return int32(1)
L20:
	;
	goto L21
L21:
	;
	if v21 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	return int32(0)
L23:
	;
	goto L24
L24:
	;
	v70 = int32(0)
	v73 = v21
	goto L25
L25:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v19)), 0, 1))))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v20)), 0, 1))))
	if v79 == v81 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if base.Ui32(v79) < base.Ui32(v81) {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	v83 = int32(1)
	v87 = v73 - v83
	if v87 != 0 {
		v70 = v70 + v83
		v73 = v87
		goto L25
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	goto L26
L30:
	;
	v100 = int32(0)
	goto L4
L31:
	;
	v91 = int32(-1)
	goto L33
L32:
	;
	v91 = int32(1)
	goto L33
L33:
	;
	v100 = v91 ^ v24
	goto L4
}
func F__ZNK13Field_longstr18rpl_conv_type_fromERK11Conv_sourcePK14Relay_log_infoRK10Conv_param(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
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
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108, v108__h uint64
	_, _ = v108, v108__h
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v15)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 == int32(141) {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 248, 4)))
			v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
				v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v48)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return int32(0)
				} else {
					if v46 == v51 {
						v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
						if v81 == int32(0) {
							v143 = int32(0)
							m.G0 = v13 + int32(16)
							return v143
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
							v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 160, 4)))
							v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v81, l2, v88, v13+int32(12))
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								return int32(0)
							} else {
								if v93 == int32(0) {
									v143 = int32(4)
								} else {
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
									if v99 < int32(0) {
										v102 = int32(2)
									} else {
										v102 = int32(3)
									}
									if v99 != 0 {
										v104 = v102
									} else {
										v104 = int32(0)
									}
									v143 = v104
								}
								m.G0 = v13 + int32(16)
								return v143
							}
						}
					} else {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v105 = v54
						v108, v108__h = base.Simd_p_i32x4_splat(v105)
						v111, v111__h = 0xffff0000ffff, 0xffff0000ffff
						__sv1, __sv1__h = base.Simd_p_fx341(m, v108, v108__h, 0x11e6040011e6034, 0x11e6058011e604c, v111, v111__h, 0x11e5ff8011e6064, 0x11e6010011e6004)
						if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 288, 4)))
							v123 = m.T0[v122].(func(*base.Module, int32, int32) int32)(m, v105, l1)
							mBase = m.M
							v124 = m.ExcPending
							if v124 != 0 {
								return int32(0)
							} else {
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 236, 4)))
								v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, l0)
								mBase = m.M
								v128 = m.ExcPending
								if v128 != 0 {
									return int32(0)
								} else {
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 480, 4)))
									v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, l0)
									mBase = m.M
									v135 = m.ExcPending
									if v135 != 0 {
										return int32(0)
									} else {
										if base.Ui32(v134) < base.Ui32(v123) {
											v137 = int32(3)
										} else {
											v137 = int32(0)
										}
										if base.Ui32(v123) < base.Ui32(v134) {
											v139 = int32(2)
										} else {
											v139 = v137
										}
										if v139 != 0 {
											v141 = v139
										} else {
											v141 = int32(2)
										}
										v143 = v141
										m.G0 = v13 + int32(16)
										return v143
									}
								}
							}
						} else {
							if v105 == int32(18767912) {
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 288, 4)))
								v123 = m.T0[v122].(func(*base.Module, int32, int32) int32)(m, v105, l1)
								mBase = m.M
								v124 = m.ExcPending
								if v124 != 0 {
									return int32(0)
								} else {
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 236, 4)))
									v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, l0)
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return int32(0)
									} else {
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 480, 4)))
										v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, l0)
										mBase = m.M
										v135 = m.ExcPending
										if v135 != 0 {
											return int32(0)
										} else {
											if base.Ui32(v134) < base.Ui32(v123) {
												v137 = int32(3)
											} else {
												v137 = int32(0)
											}
											if base.Ui32(v123) < base.Ui32(v134) {
												v139 = int32(2)
											} else {
												v139 = v137
											}
											if v139 != 0 {
												v141 = v139
											} else {
												v141 = int32(2)
											}
											v143 = v141
											m.G0 = v13 + int32(16)
											return v143
										}
									}
								}
							} else {
								v143 = int32(4)
								m.G0 = v13 + int32(16)
								return v143
							}
						}
					}
				}
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4)))
			v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v24)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				if v27 == int32(140) {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 248, 4)))
					v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
						v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v48)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							if v46 == v51 {
								v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
								if v81 == int32(0) {
									v143 = int32(0)
									m.G0 = v13 + int32(16)
									return v143
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
									v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 160, 4)))
									v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v81, l2, v88, v13+int32(12))
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return int32(0)
									} else {
										if v93 == int32(0) {
											v143 = int32(4)
										} else {
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
											if v99 < int32(0) {
												v102 = int32(2)
											} else {
												v102 = int32(3)
											}
											if v99 != 0 {
												v104 = v102
											} else {
												v104 = int32(0)
											}
											v143 = v104
										}
										m.G0 = v13 + int32(16)
										return v143
									}
								}
							} else {
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v105 = v54
								v108, v108__h = base.Simd_p_i32x4_splat(v105)
								v111, v111__h = 0xffff0000ffff, 0xffff0000ffff
								__sv2, __sv2__h = base.Simd_p_fx341(m, v108, v108__h, 0x11e6040011e6034, 0x11e6058011e604c, v111, v111__h, 0x11e5ff8011e6064, 0x11e6010011e6004)
								if base.Simd_p_v128_any_true(__sv2, __sv2__h) != 0 {
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 288, 4)))
									v123 = m.T0[v122].(func(*base.Module, int32, int32) int32)(m, v105, l1)
									mBase = m.M
									v124 = m.ExcPending
									if v124 != 0 {
										return int32(0)
									} else {
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 236, 4)))
										v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, l0)
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 480, 4)))
											v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, l0)
											mBase = m.M
											v135 = m.ExcPending
											if v135 != 0 {
												return int32(0)
											} else {
												if base.Ui32(v134) < base.Ui32(v123) {
													v137 = int32(3)
												} else {
													v137 = int32(0)
												}
												if base.Ui32(v123) < base.Ui32(v134) {
													v139 = int32(2)
												} else {
													v139 = v137
												}
												if v139 != 0 {
													v141 = v139
												} else {
													v141 = int32(2)
												}
												v143 = v141
												m.G0 = v13 + int32(16)
												return v143
											}
										}
									}
								} else {
									if v105 == int32(18767912) {
										v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 288, 4)))
										v123 = m.T0[v122].(func(*base.Module, int32, int32) int32)(m, v105, l1)
										mBase = m.M
										v124 = m.ExcPending
										if v124 != 0 {
											return int32(0)
										} else {
											v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 236, 4)))
											v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, l0)
											mBase = m.M
											v128 = m.ExcPending
											if v128 != 0 {
												return int32(0)
											} else {
												v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 480, 4)))
												v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, l0)
												mBase = m.M
												v135 = m.ExcPending
												if v135 != 0 {
													return int32(0)
												} else {
													if base.Ui32(v134) < base.Ui32(v123) {
														v137 = int32(3)
													} else {
														v137 = int32(0)
													}
													if base.Ui32(v123) < base.Ui32(v134) {
														v139 = int32(2)
													} else {
														v139 = v137
													}
													if v139 != 0 {
														v141 = v139
													} else {
														v141 = int32(2)
													}
													v143 = v141
													m.G0 = v13 + int32(16)
													return v143
												}
											}
										}
									} else {
										v143 = int32(4)
										m.G0 = v13 + int32(16)
										return v143
									}
								}
							}
						}
					}
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 248, 4)))
					v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						if v33 == int32(141) {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 248, 4)))
							v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
								v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v48)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									if v46 == v51 {
										v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
										if v81 == int32(0) {
											v143 = int32(0)
											m.G0 = v13 + int32(16)
											return v143
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
											v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 160, 4)))
											v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v81, l2, v88, v13+int32(12))
											mBase = m.M
											v94 = m.ExcPending
											if v94 != 0 {
												return int32(0)
											} else {
												if v93 == int32(0) {
													v143 = int32(4)
												} else {
													v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
													if v99 < int32(0) {
														v102 = int32(2)
													} else {
														v102 = int32(3)
													}
													if v99 != 0 {
														v104 = v102
													} else {
														v104 = int32(0)
													}
													v143 = v104
												}
												m.G0 = v13 + int32(16)
												return v143
											}
										}
									} else {
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v105 = v54
										v108, v108__h = base.Simd_p_i32x4_splat(v105)
										v111, v111__h = 0xffff0000ffff, 0xffff0000ffff
										__sv3, __sv3__h = base.Simd_p_fx341(m, v108, v108__h, 0x11e6040011e6034, 0x11e6058011e604c, v111, v111__h, 0x11e5ff8011e6064, 0x11e6010011e6004)
										if base.Simd_p_v128_any_true(__sv3, __sv3__h) != 0 {
											v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 288, 4)))
											v123 = m.T0[v122].(func(*base.Module, int32, int32) int32)(m, v105, l1)
											mBase = m.M
											v124 = m.ExcPending
											if v124 != 0 {
												return int32(0)
											} else {
												v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 236, 4)))
												v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, l0)
												mBase = m.M
												v128 = m.ExcPending
												if v128 != 0 {
													return int32(0)
												} else {
													v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 480, 4)))
													v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, l0)
													mBase = m.M
													v135 = m.ExcPending
													if v135 != 0 {
														return int32(0)
													} else {
														if base.Ui32(v134) < base.Ui32(v123) {
															v137 = int32(3)
														} else {
															v137 = int32(0)
														}
														if base.Ui32(v123) < base.Ui32(v134) {
															v139 = int32(2)
														} else {
															v139 = v137
														}
														if v139 != 0 {
															v141 = v139
														} else {
															v141 = int32(2)
														}
														v143 = v141
														m.G0 = v13 + int32(16)
														return v143
													}
												}
											}
										} else {
											if v105 == int32(18767912) {
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 288, 4)))
												v123 = m.T0[v122].(func(*base.Module, int32, int32) int32)(m, v105, l1)
												mBase = m.M
												v124 = m.ExcPending
												if v124 != 0 {
													return int32(0)
												} else {
													v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 236, 4)))
													v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, l0)
													mBase = m.M
													v128 = m.ExcPending
													if v128 != 0 {
														return int32(0)
													} else {
														v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 480, 4)))
														v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, l0)
														mBase = m.M
														v135 = m.ExcPending
														if v135 != 0 {
															return int32(0)
														} else {
															if base.Ui32(v134) < base.Ui32(v123) {
																v137 = int32(3)
															} else {
																v137 = int32(0)
															}
															if base.Ui32(v123) < base.Ui32(v134) {
																v139 = int32(2)
															} else {
																v139 = v137
															}
															if v139 != 0 {
																v141 = v139
															} else {
																v141 = int32(2)
															}
															v143 = v141
															m.G0 = v13 + int32(16)
															return v143
														}
													}
												}
											} else {
												v143 = int32(4)
												m.G0 = v13 + int32(16)
												return v143
											}
										}
									}
								}
							}
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 248, 4)))
							v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return int32(0)
							} else {
								if v39 != int32(140) {
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 236, 4)))
									v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, l0)
									mBase = m.M
									v58 = m.ExcPending
									if v58 != 0 {
										return int32(0)
									} else {
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
										v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v57)
										mBase = m.M
										v62 = m.ExcPending
										if v62 != 0 {
											return int32(0)
										} else {
											v63 = F__ZN24Type_handler_json_common15type_collectionEv(m)
											mBase = m.M
											v64 = m.ExcPending
											if v64 != 0 {
												return int32(0)
											} else {
												v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 236, 4)))
												v67 = m.T0[v66].(func(*base.Module, int32) int32)(m, l0)
												mBase = m.M
												v68 = m.ExcPending
												if v68 != 0 {
													return int32(0)
												} else {
													if v61 != v63 {
														v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														if v67 == v70 {
															v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
															if v81 == int32(0) {
																v143 = int32(0)
																m.G0 = v13 + int32(16)
																return v143
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
																v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
																v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 160, 4)))
																v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v81, l2, v88, v13+int32(12))
																mBase = m.M
																v94 = m.ExcPending
																if v94 != 0 {
																	return int32(0)
																} else {
																	if v93 == int32(0) {
																		v143 = int32(4)
																	} else {
																		v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
																		if v99 < int32(0) {
																			v102 = int32(2)
																		} else {
																			v102 = int32(3)
																		}
																		if v99 != 0 {
																			v104 = v102
																		} else {
																			v104 = int32(0)
																		}
																		v143 = v104
																	}
																	m.G0 = v13 + int32(16)
																	return v143
																}
															}
														} else {
															v105 = v70
															v108, v108__h = base.Simd_p_i32x4_splat(v105)
															v111, v111__h = 0xffff0000ffff, 0xffff0000ffff
															__sv4, __sv4__h = base.Simd_p_fx341(m, v108, v108__h, 0x11e6040011e6034, 0x11e6058011e604c, v111, v111__h, 0x11e5ff8011e6064, 0x11e6010011e6004)
															if base.Simd_p_v128_any_true(__sv4, __sv4__h) != 0 {
																v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
																v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 288, 4)))
																v123 = m.T0[v122].(func(*base.Module, int32, int32) int32)(m, v105, l1)
																mBase = m.M
																v124 = m.ExcPending
																if v124 != 0 {
																	return int32(0)
																} else {
																	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 236, 4)))
																	v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, l0)
																	mBase = m.M
																	v128 = m.ExcPending
																	if v128 != 0 {
																		return int32(0)
																	} else {
																		v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																		v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 480, 4)))
																		v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, l0)
																		mBase = m.M
																		v135 = m.ExcPending
																		if v135 != 0 {
																			return int32(0)
																		} else {
																			if base.Ui32(v134) < base.Ui32(v123) {
																				v137 = int32(3)
																			} else {
																				v137 = int32(0)
																			}
																			if base.Ui32(v123) < base.Ui32(v134) {
																				v139 = int32(2)
																			} else {
																				v139 = v137
																			}
																			if v139 != 0 {
																				v141 = v139
																			} else {
																				v141 = int32(2)
																			}
																			v143 = v141
																			m.G0 = v13 + int32(16)
																			return v143
																		}
																	}
																}
															} else {
																if v105 == int32(18767912) {
																	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
																	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 288, 4)))
																	v123 = m.T0[v122].(func(*base.Module, int32, int32) int32)(m, v105, l1)
																	mBase = m.M
																	v124 = m.ExcPending
																	if v124 != 0 {
																		return int32(0)
																	} else {
																		v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																		v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 236, 4)))
																		v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, l0)
																		mBase = m.M
																		v128 = m.ExcPending
																		if v128 != 0 {
																			return int32(0)
																		} else {
																			v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																			v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 480, 4)))
																			v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, l0)
																			mBase = m.M
																			v135 = m.ExcPending
																			if v135 != 0 {
																				return int32(0)
																			} else {
																				if base.Ui32(v134) < base.Ui32(v123) {
																					v137 = int32(3)
																				} else {
																					v137 = int32(0)
																				}
																				if base.Ui32(v123) < base.Ui32(v134) {
																					v139 = int32(2)
																				} else {
																					v139 = v137
																				}
																				if v139 != 0 {
																					v141 = v139
																				} else {
																					v141 = int32(2)
																				}
																				v143 = v141
																				m.G0 = v13 + int32(16)
																				return v143
																			}
																		}
																	}
																} else {
																	v143 = int32(4)
																	m.G0 = v13 + int32(16)
																	return v143
																}
															}
														}
													} else {
														v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
														v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 108, 4)))
														v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v67)
														mBase = m.M
														v75 = m.ExcPending
														if v75 != 0 {
															return int32(0)
														} else {
															v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															if v74 != v76 {
																v105 = v76
																v108, v108__h = base.Simd_p_i32x4_splat(v105)
																v111, v111__h = 0xffff0000ffff, 0xffff0000ffff
																__sv5, __sv5__h = base.Simd_p_fx341(m, v108, v108__h, 0x11e6040011e6034, 0x11e6058011e604c, v111, v111__h, 0x11e5ff8011e6064, 0x11e6010011e6004)
																if base.Simd_p_v128_any_true(__sv5, __sv5__h) != 0 {
																	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
																	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 288, 4)))
																	v123 = m.T0[v122].(func(*base.Module, int32, int32) int32)(m, v105, l1)
																	mBase = m.M
																	v124 = m.ExcPending
																	if v124 != 0 {
																		return int32(0)
																	} else {
																		v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																		v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 236, 4)))
																		v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, l0)
																		mBase = m.M
																		v128 = m.ExcPending
																		if v128 != 0 {
																			return int32(0)
																		} else {
																			v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																			v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 480, 4)))
																			v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, l0)
																			mBase = m.M
																			v135 = m.ExcPending
																			if v135 != 0 {
																				return int32(0)
																			} else {
																				if base.Ui32(v134) < base.Ui32(v123) {
																					v137 = int32(3)
																				} else {
																					v137 = int32(0)
																				}
																				if base.Ui32(v123) < base.Ui32(v134) {
																					v139 = int32(2)
																				} else {
																					v139 = v137
																				}
																				if v139 != 0 {
																					v141 = v139
																				} else {
																					v141 = int32(2)
																				}
																				v143 = v141
																				m.G0 = v13 + int32(16)
																				return v143
																			}
																		}
																	}
																} else {
																	if v105 == int32(18767912) {
																		v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
																		v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 288, 4)))
																		v123 = m.T0[v122].(func(*base.Module, int32, int32) int32)(m, v105, l1)
																		mBase = m.M
																		v124 = m.ExcPending
																		if v124 != 0 {
																			return int32(0)
																		} else {
																			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																			v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 236, 4)))
																			v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, l0)
																			mBase = m.M
																			v128 = m.ExcPending
																			if v128 != 0 {
																				return int32(0)
																			} else {
																				v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																				v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 480, 4)))
																				v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, l0)
																				mBase = m.M
																				v135 = m.ExcPending
																				if v135 != 0 {
																					return int32(0)
																				} else {
																					if base.Ui32(v134) < base.Ui32(v123) {
																						v137 = int32(3)
																					} else {
																						v137 = int32(0)
																					}
																					if base.Ui32(v123) < base.Ui32(v134) {
																						v139 = int32(2)
																					} else {
																						v139 = v137
																					}
																					if v139 != 0 {
																						v141 = v139
																					} else {
																						v141 = int32(2)
																					}
																					v143 = v141
																					m.G0 = v13 + int32(16)
																					return v143
																				}
																			}
																		}
																	} else {
																		v143 = int32(4)
																		m.G0 = v13 + int32(16)
																		return v143
																	}
																}
															} else {
																v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
																if v81 == int32(0) {
																	v143 = int32(0)
																	m.G0 = v13 + int32(16)
																	return v143
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
																	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
																	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 160, 4)))
																	v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v81, l2, v88, v13+int32(12))
																	mBase = m.M
																	v94 = m.ExcPending
																	if v94 != 0 {
																		return int32(0)
																	} else {
																		if v93 == int32(0) {
																			v143 = int32(4)
																		} else {
																			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
																			if v99 < int32(0) {
																				v102 = int32(2)
																			} else {
																				v102 = int32(3)
																			}
																			if v99 != 0 {
																				v104 = v102
																			} else {
																				v104 = int32(0)
																			}
																			v143 = v104
																		}
																		m.G0 = v13 + int32(16)
																		return v143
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
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 248, 4)))
									v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, l0)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return int32(0)
									} else {
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
										v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
										v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v48)
										mBase = m.M
										v52 = m.ExcPending
										if v52 != 0 {
											return int32(0)
										} else {
											if v46 == v51 {
												v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
												if v81 == int32(0) {
													v143 = int32(0)
													m.G0 = v13 + int32(16)
													return v143
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
													v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
													v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 160, 4)))
													v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v81, l2, v88, v13+int32(12))
													mBase = m.M
													v94 = m.ExcPending
													if v94 != 0 {
														return int32(0)
													} else {
														if v93 == int32(0) {
															v143 = int32(4)
														} else {
															v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
															if v99 < int32(0) {
																v102 = int32(2)
															} else {
																v102 = int32(3)
															}
															if v99 != 0 {
																v104 = v102
															} else {
																v104 = int32(0)
															}
															v143 = v104
														}
														m.G0 = v13 + int32(16)
														return v143
													}
												}
											} else {
												v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												v105 = v54
												v108, v108__h = base.Simd_p_i32x4_splat(v105)
												v111, v111__h = 0xffff0000ffff, 0xffff0000ffff
												__sv6, __sv6__h = base.Simd_p_fx341(m, v108, v108__h, 0x11e6040011e6034, 0x11e6058011e604c, v111, v111__h, 0x11e5ff8011e6064, 0x11e6010011e6004)
												if base.Simd_p_v128_any_true(__sv6, __sv6__h) != 0 {
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
													v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 288, 4)))
													v123 = m.T0[v122].(func(*base.Module, int32, int32) int32)(m, v105, l1)
													mBase = m.M
													v124 = m.ExcPending
													if v124 != 0 {
														return int32(0)
													} else {
														v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 236, 4)))
														v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, l0)
														mBase = m.M
														v128 = m.ExcPending
														if v128 != 0 {
															return int32(0)
														} else {
															v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 480, 4)))
															v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, l0)
															mBase = m.M
															v135 = m.ExcPending
															if v135 != 0 {
																return int32(0)
															} else {
																if base.Ui32(v134) < base.Ui32(v123) {
																	v137 = int32(3)
																} else {
																	v137 = int32(0)
																}
																if base.Ui32(v123) < base.Ui32(v134) {
																	v139 = int32(2)
																} else {
																	v139 = v137
																}
																if v139 != 0 {
																	v141 = v139
																} else {
																	v141 = int32(2)
																}
																v143 = v141
																m.G0 = v13 + int32(16)
																return v143
															}
														}
													}
												} else {
													if v105 == int32(18767912) {
														v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
														v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 288, 4)))
														v123 = m.T0[v122].(func(*base.Module, int32, int32) int32)(m, v105, l1)
														mBase = m.M
														v124 = m.ExcPending
														if v124 != 0 {
															return int32(0)
														} else {
															v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 236, 4)))
															v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, l0)
															mBase = m.M
															v128 = m.ExcPending
															if v128 != 0 {
																return int32(0)
															} else {
																v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 480, 4)))
																v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, l0)
																mBase = m.M
																v135 = m.ExcPending
																if v135 != 0 {
																	return int32(0)
																} else {
																	if base.Ui32(v134) < base.Ui32(v123) {
																		v137 = int32(3)
																	} else {
																		v137 = int32(0)
																	}
																	if base.Ui32(v123) < base.Ui32(v134) {
																		v139 = int32(2)
																	} else {
																		v139 = v137
																	}
																	if v139 != 0 {
																		v141 = v139
																	} else {
																		v141 = int32(2)
																	}
																	v143 = v141
																	m.G0 = v13 + int32(16)
																	return v143
																}
															}
														}
													} else {
														v143 = int32(4)
														m.G0 = v13 + int32(16)
														return v143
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
func F__ZNK13Field_longstr37cmp_to_string_with_stricter_collationEPK14Item_bool_funcPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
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
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 236, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 116, 4)))
		v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v13)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v19
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4)))
			v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 116, 4)))
				v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, v26)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					v32 = F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler(m, v9+int32(12), v30)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						if v32 != 0 {
							v91 = int32(1)
							m.G0 = v9 + int32(16)
							return v91
						} else {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 236, 4)))
							v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return int32(0)
							} else {
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 116, 4)))
								v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v39)
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return int32(0)
								} else {
									if v36 != v43 {
										v91 = int32(1)
										m.G0 = v9 + int32(16)
										return v91
									} else {
										v46 = int32(0)
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 444, 4)))
										v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, l0)
										mBase = m.M
										v50 = m.ExcPending
										if v50 != 0 {
											return int32(0)
										} else {
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 888, 4)))
											v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, l1)
											mBase = m.M
											v54 = m.ExcPending
											if v54 != 0 {
												return int32(0)
											} else {
												if v49 == v53 {
													v91 = v46
													m.G0 = v9 + int32(16)
													return v91
												} else {
													v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 108, 4)))
													v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 60, 4)))
													v58 = m.T0[v57].(func(*base.Module, int32, int32) int32)(m, v49, v53)
													mBase = m.M
													v59 = m.ExcPending
													if v59 != 0 {
														return int32(0)
													} else {
														if v58 != 0 {
															v91 = v46
															m.G0 = v9 + int32(16)
															return v91
														} else {
															v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 888, 4)))
															v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, l1)
															mBase = m.M
															v63 = m.ExcPending
															if v63 != 0 {
																return int32(0)
															} else {
																v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 1))))
																if v64&int32(16) != 0 {
																	v91 = v46
																	m.G0 = v9 + int32(16)
																	return v91
																} else {
																	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 888, 4)))
																	v69 = m.T0[v68].(func(*base.Module, int32) int32)(m, l1)
																	mBase = m.M
																	v70 = m.ExcPending
																	if v70 != 0 {
																		return int32(0)
																	} else {
																		v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 444, 4)))
																		v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, l0)
																		mBase = m.M
																		v74 = m.ExcPending
																		if v74 != 0 {
																			return int32(0)
																		} else {
																			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
																			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 32, 4)))
																			v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1868, 1))))
																			if base.B2i32(v73 == int32(18482912))&base.B2i32(v69 == int32(18484480))&int32(base.Ui32(v84&int32(32))>>(uint(int32(5))%32)) != 0 {
																				v90 = int32(0)
																			} else {
																				v90 = int32(2)
																			}
																			v91 = v90
																			m.G0 = v9 + int32(16)
																			return v91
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
}
func F__ZNK13Field_xmltype8sql_typeER6String(m *base.Module, l0 int32, l1 int32) {
	var v6 int32
	_ = v6
	F__ZN6String9set_asciiEPKcm(m, l1, int32(8630675), int32(7))
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		return
	}
}
