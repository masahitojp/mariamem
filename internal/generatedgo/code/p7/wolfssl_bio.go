package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BIO_dump(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v207 int32
	_ = v207
	v4 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(128)
	m.G0 = v17
	if l0 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(128)
	return v207
L2:
	;
	v207 = v4
	goto L1
L3:
	;
	goto L4
L4:
	;
	v28 = v17 + int32(103)
	v30 = l1
	v31 = l2
	v36 = v4
	v37 = v4
	goto L5
L5:
	;
	if v30 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v207 = v195
	goto L1
L7:
	;
	v47 = F_wolfSSL_BIO_write(m, l0, int32(8761109), int32(5))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v53 = int32(1)
	if v31 <= v53 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	return int32(0)
L11:
	;
	v207 = v47
	goto L1
L12:
	;
	v56 = v53
	goto L14
L13:
	;
	v56 = v31
	goto L14
L14:
	;
	if int32(16) <= v56 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v59 = int32(16)
	goto L17
L16:
	;
	v59 = v56
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v37
	v68 = F_snprintf(m, v17+int32(48), int32(80), int32(8930814), v17+int32(32))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	v75 = int32(73)
	v77 = v17 + int32(48) | int32(7)
	v78 = int32(0)
	goto L19
L19:
	;
	if v78 < v31 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v117 = int32(8930977)
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8930977, 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2, 1))) = uint8(v118)
	v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8930977, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))) = uint16(v120)
	if v31 <= int32(0) {
		goto L32
	} else {
		goto L33
	}
L21:
	;
	if v75 == int32(52) {
		goto L27
	} else {
		goto L28
	}
L22:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v78)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v88
	v93 = F_snprintf(m, v77, v75, int32(8917724), v17+int32(16))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L10
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v97 = F_snprintf(m, v77, v75, int32(8930971), int32(0))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L10
	} else {
		goto L26
	}
L25:
	;
	goto L21
L26:
	;
	goto L21
L27:
	;
	v101 = int32(2)
	v107 = F_snprintf(m, v77+v101, v75-v101, int32(8864451), int32(0))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L10
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v109 = int32(3)
	v114 = v75 - v109
	if v114 != int32(25) {
		v75 = v114
		v77 = v77 + v109
		v78 = v78 + int32(1)
		goto L19
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	goto L20
L32:
	;
	v179 = int32(57)
	goto L34
L33:
	;
	v129 = int32(0)
	v131 = v17 + int32(105)
	v132 = v30
	goto L35
L34:
	;
	v181 = v17 + int32(48)
	v183 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+v181)), 0, 1))) = uint8(v183)
	v185 = int32(16)
	v193 = F_wolfSSL_BIO_write(m, l0, v181, v179+int32(1))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L10
	} else {
		goto L42
	}
L35:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
	if base.Ui32((v141-int32(127))&int32(255)) < base.Ui32(int32(161)) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v179 = int32(57) - v161
	goto L34
L37:
	;
	v148 = int32(46)
	goto L39
L38:
	;
	v148 = v141
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = base.I32_extend8_s(v148)
	v154 = F_snprintf(m, v131, v129+int32(23), int32(8707558), v17)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L10
	} else {
		goto L40
	}
L40:
	;
	v156 = int32(1)
	v161 = v129 - v156
	if int32(0)-v59 != v161 {
		v129 = v161
		v131 = v131 + v156
		v132 = v132 + v156
		goto L35
	} else {
		goto L41
	}
L41:
	;
	goto L36
L42:
	;
	v195 = v193 + v36
	v196 = int32(16)
	if v196 < v31 {
		v30 = v30 + v185
		v31 = v31 - v196
		v36 = v195
		v37 = v37 + v185
		goto L5
	} else {
		goto L43
	}
L43:
	;
	goto L6
}
func F_wolfSSL_BIO_get_mem_data(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	if l0 == int32(0) {
		return int32(-1)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v8 == int32(0) {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v22 != 0 {
				v23 = l0
				v25 = v22
				for {
					v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 80, 1))))
					if v26 == int32(4) {
						v29 = v25
					} else {
						v29 = v23
					}
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
					if v30 != 0 {
						v23 = v29
						v25 = v30
						continue
					} else {
						break
					}
					break
				}
				v31 = v29
			} else {
				v31 = l0
			}
			if l1 != 0 {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 60, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v34 + v35
			} else {
			}
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 48, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 60, 4)))
			return v38 - v39
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 276, 4)))
			if v11 == int32(0) {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v22 != 0 {
					v23 = l0
					v25 = v22
					for {
						v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 80, 1))))
						if v26 == int32(4) {
							v29 = v25
						} else {
							v29 = v23
						}
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
						if v30 != 0 {
							v23 = v29
							v25 = v30
							continue
						} else {
							break
						}
						break
					}
					v31 = v29
				} else {
					v31 = l0
				}
				if l1 != 0 {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 60, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v34 + v35
				} else {
				}
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 48, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 60, 4)))
				return v38 - v39
			} else {
				v16 = m.T0[v11].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(3), int32(0), l1)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					return v16
				}
			}
		}
	}
}
func F_wolfSSL_BIO_new_ssl(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	if l0 == int32(0) {
		v68 = int32(0)
		v70 = F_wolfSSL_BIO_free(m, v68)
		mBase = m.M
		v71 = m.ExcPending
		if v71 != 0 {
			return int32(0)
		} else {
			v72 = v68
			return v72
		}
	} else {
		v7 = F_wolfSSL_Malloc(m, int32(4540))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				v68 = int32(0)
				v70 = F_wolfSSL_BIO_free(m, v68)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					v72 = v68
					return v72
				}
			} else {
				v14 = F_InitSSL(m, v7, l0, int32(0))
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					if int32(0) <= v14 {
						v19 = F_wolfSSL_BIO_new(m, int32(18533056))
						mBase = m.M
						v20 = m.ExcPending
						if v20 != 0 {
							return int32(0)
						} else {
							if v19 != 0 {
								if l1 == int32(0) {
									F_wolfSSL_set_accept_state(m, v7)
									mBase = m.M
									v24 = m.ExcPending
									if v24 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v7
										v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))))
										v52 = v50 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))) = uint8(v52)
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
										if v54 == int32(0) {
											v72 = v19
											return v72
										} else {
											F_ssl_set_bio(m, v7, v54, v54)
											mBase = m.M
											v58 = m.ExcPending
											if v58 != 0 {
												return int32(0)
											} else {
												return v19
											}
										}
									}
								} else {
									v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 348, 4)))
									if v25 == int32(0) {
										v33 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 348, 4))) = v33
										v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 356, 4)))
										if v35 == v33 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 356, 4))) = int32(0)
											v46 = F_InitSSL_Side(m, v7, int32(1))
											mBase = m.M
											v47 = m.ExcPending
											if v47 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v7
												v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))))
												v52 = v50 | int32(2)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))) = uint8(v52)
												v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
												if v54 == int32(0) {
													v72 = v19
													return v72
												} else {
													F_ssl_set_bio(m, v7, v54, v54)
													mBase = m.M
													v58 = m.ExcPending
													if v58 != 0 {
														return int32(0)
													} else {
														return v19
													}
												}
											}
										} else {
											v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 347, 1))))
											if v38 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 356, 4))) = int32(0)
												v46 = F_InitSSL_Side(m, v7, int32(1))
												mBase = m.M
												v47 = m.ExcPending
												if v47 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v7
													v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))))
													v52 = v50 | int32(2)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))) = uint8(v52)
													v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
													if v54 == int32(0) {
														v72 = v19
														return v72
													} else {
														F_ssl_set_bio(m, v7, v54, v54)
														mBase = m.M
														v58 = m.ExcPending
														if v58 != 0 {
															return int32(0)
														} else {
															return v19
														}
													}
												}
											} else {
												F_wolfSSL_Free(m, v35)
												mBase = m.M
												v42 = m.ExcPending
												if v42 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 356, 4))) = int32(0)
													v46 = F_InitSSL_Side(m, v7, int32(1))
													mBase = m.M
													v47 = m.ExcPending
													if v47 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v7
														v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))))
														v52 = v50 | int32(2)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))) = uint8(v52)
														v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
														if v54 == int32(0) {
															v72 = v19
															return v72
														} else {
															F_ssl_set_bio(m, v7, v54, v54)
															mBase = m.M
															v58 = m.ExcPending
															if v58 != 0 {
																return int32(0)
															} else {
																return v19
															}
														}
													}
												}
											}
										}
									} else {
										v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 347, 1))))
										if v28 == int32(0) {
											v33 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 348, 4))) = v33
											v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 356, 4)))
											if v35 == v33 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 356, 4))) = int32(0)
												v46 = F_InitSSL_Side(m, v7, int32(1))
												mBase = m.M
												v47 = m.ExcPending
												if v47 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v7
													v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))))
													v52 = v50 | int32(2)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))) = uint8(v52)
													v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
													if v54 == int32(0) {
														v72 = v19
														return v72
													} else {
														F_ssl_set_bio(m, v7, v54, v54)
														mBase = m.M
														v58 = m.ExcPending
														if v58 != 0 {
															return int32(0)
														} else {
															return v19
														}
													}
												}
											} else {
												v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 347, 1))))
												if v38 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 356, 4))) = int32(0)
													v46 = F_InitSSL_Side(m, v7, int32(1))
													mBase = m.M
													v47 = m.ExcPending
													if v47 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v7
														v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))))
														v52 = v50 | int32(2)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))) = uint8(v52)
														v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
														if v54 == int32(0) {
															v72 = v19
															return v72
														} else {
															F_ssl_set_bio(m, v7, v54, v54)
															mBase = m.M
															v58 = m.ExcPending
															if v58 != 0 {
																return int32(0)
															} else {
																return v19
															}
														}
													}
												} else {
													F_wolfSSL_Free(m, v35)
													mBase = m.M
													v42 = m.ExcPending
													if v42 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 356, 4))) = int32(0)
														v46 = F_InitSSL_Side(m, v7, int32(1))
														mBase = m.M
														v47 = m.ExcPending
														if v47 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v7
															v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))))
															v52 = v50 | int32(2)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))) = uint8(v52)
															v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
															if v54 == int32(0) {
																v72 = v19
																return v72
															} else {
																F_ssl_set_bio(m, v7, v54, v54)
																mBase = m.M
																v58 = m.ExcPending
																if v58 != 0 {
																	return int32(0)
																} else {
																	return v19
																}
															}
														}
													}
												}
											}
										} else {
											F_wolfSSL_Free(m, v25)
											mBase = m.M
											v32 = m.ExcPending
											if v32 != 0 {
												return int32(0)
											} else {
												v33 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 348, 4))) = v33
												v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 356, 4)))
												if v35 == v33 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 356, 4))) = int32(0)
													v46 = F_InitSSL_Side(m, v7, int32(1))
													mBase = m.M
													v47 = m.ExcPending
													if v47 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v7
														v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))))
														v52 = v50 | int32(2)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))) = uint8(v52)
														v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
														if v54 == int32(0) {
															v72 = v19
															return v72
														} else {
															F_ssl_set_bio(m, v7, v54, v54)
															mBase = m.M
															v58 = m.ExcPending
															if v58 != 0 {
																return int32(0)
															} else {
																return v19
															}
														}
													}
												} else {
													v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 347, 1))))
													if v38 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 356, 4))) = int32(0)
														v46 = F_InitSSL_Side(m, v7, int32(1))
														mBase = m.M
														v47 = m.ExcPending
														if v47 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v7
															v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))))
															v52 = v50 | int32(2)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))) = uint8(v52)
															v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
															if v54 == int32(0) {
																v72 = v19
																return v72
															} else {
																F_ssl_set_bio(m, v7, v54, v54)
																mBase = m.M
																v58 = m.ExcPending
																if v58 != 0 {
																	return int32(0)
																} else {
																	return v19
																}
															}
														}
													} else {
														F_wolfSSL_Free(m, v35)
														mBase = m.M
														v42 = m.ExcPending
														if v42 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 356, 4))) = int32(0)
															v46 = F_InitSSL_Side(m, v7, int32(1))
															mBase = m.M
															v47 = m.ExcPending
															if v47 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v7
																v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))))
																v52 = v50 | int32(2)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 81, 1))) = uint8(v52)
																v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
																if v54 == int32(0) {
																	v72 = v19
																	return v72
																} else {
																	F_ssl_set_bio(m, v7, v54, v54)
																	mBase = m.M
																	v58 = m.ExcPending
																	if v58 != 0 {
																		return int32(0)
																	} else {
																		return v19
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
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
								v62 = v60
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 120, 4)))
								F_FreeSSL(m, v7, v63)
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									return int32(0)
								} else {
									v68 = int32(0)
									v70 = F_wolfSSL_BIO_free(m, v68)
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										return int32(0)
									} else {
										v72 = v68
										return v72
									}
								}
							}
						}
					} else {
						v62 = l0
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 120, 4)))
						F_FreeSSL(m, v7, v63)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							v68 = int32(0)
							v70 = F_wolfSSL_BIO_free(m, v68)
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								return int32(0)
							} else {
								v72 = v68
								return v72
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_BIO_number_written(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	if l0 == int32(0) {
		return int64(0)
	} else {
		v7 = l0
		v8 = int64(0)
		for {
			v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 8)))
			v10 = v9 + v8
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			if v11 != 0 {
				v7 = v11
				v8 = v10
				continue
			} else {
				break
			}
			break
		}
		return v10
	}
}
func F_wolfSSL_BIO_set_write_buf_size(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	v3 = int32(0)
	if l0 == v3 {
		return int32(0)
	} else {
		if l1 < int32(0) {
			v57 = v3
			return v57
		} else {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
			if v10 != int32(5) {
				v57 = v3
				return v57
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v13 != 0 {
					v57 = v3
					return v57
				} else {
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					if v14 != 0 {
						F_wolfSSL_Free(m, v14)
						mBase = m.M
						v18 = m.ExcPending
						if v18 != 0 {
							return int32(0)
						} else {
							v19 = F_wolfSSL_Malloc(m, l1)
							mBase = m.M
							v20 = m.ExcPending
							if v20 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v19
								if v19 == int32(0) {
									v24 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v24
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v24
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = int64(0)
									v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									if v31 == v24 {
										v57 = v24
									} else {
										v34 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v34
										v50 = v24
										v51 = v34
										v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v51
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = v51
										v57 = v50
									}
									return v57
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l1
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = int64(0)
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									if v41 == int32(0) {
										return int32(1)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v19
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
										v50 = int32(1)
										v51 = v48
										v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v51
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = v51
										v57 = v50
										return v57
									}
								}
							}
						}
					} else {
						v19 = F_wolfSSL_Malloc(m, l1)
						mBase = m.M
						v20 = m.ExcPending
						if v20 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v19
							if v19 == int32(0) {
								v24 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v24
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v24
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = int64(0)
								v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v31 == v24 {
									v57 = v24
								} else {
									v34 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v34
									v50 = v24
									v51 = v34
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v51
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = v51
									v57 = v50
								}
								return v57
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l1
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = int64(0)
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v41 == int32(0) {
									return int32(1)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v19
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
									v50 = int32(1)
									v51 = v48
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v51
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = v51
									v57 = v50
									return v57
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_BIO_write_filename(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	v3 = int32(0)
	if l0 == v3 {
		v36 = v3
		return v36
	} else {
		if l1 == int32(0) {
			v36 = v3
			return v36
		} else {
			v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
			if v9 != int32(6) {
				v36 = v3
				return v36
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				if v12 == int32(0) {
					v25 = F_fopen(m, l1, int32(8707566))
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v25
						if v25 == int32(0) {
							v36 = v3
						} else {
							v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
							v32 = v30 | int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))) = uint8(v32)
							v36 = int32(1)
						}
						return v36
					}
				} else {
					v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
					if v15&int32(2) == int32(0) {
						v25 = F_fopen(m, l1, int32(8707566))
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v25
							if v25 == int32(0) {
								v36 = v3
							} else {
								v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
								v32 = v30 | int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))) = uint8(v32)
								v36 = int32(1)
							}
							return v36
						}
					} else {
						v20 = F_fclose(m, v12)
						mBase = m.M
						v23 = m.ExcPending
						if v23 != 0 {
							return int32(0)
						} else {
							v25 = F_fopen(m, l1, int32(8707566))
							mBase = m.M
							v26 = m.ExcPending
							if v26 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v25
								if v25 == int32(0) {
									v36 = v3
								} else {
									v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
									v32 = v30 | int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))) = uint8(v32)
									v36 = int32(1)
								}
								return v36
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfssl_read_bio(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v260 int32
	_ = v260
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v305 int32
	_ = v305
	var v316 int32
	_ = v316
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v11 == int32(4) {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	return v316
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v305
	v316 = int32(0)
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v295
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1)
	v305 = v292
	goto L2
L4:
	;
	v277 = F_wolfSSL_Malloc(m, v179)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L13
	} else {
		goto L83
	}
L5:
	;
	if int32(0) <= v271 {
		v305 = v271
		goto L2
	} else {
		goto L82
	}
L6:
	;
	if v10 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	if v10 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L9:
	;
	if int32(0) < v66 {
		goto L24
	} else {
		goto L25
	}
L10:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v26 != 0 {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 276, 4)))
	if v16 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v21 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(3), int32(0), l1)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	v66 = v21
	goto L9
L15:
	;
	v31 = v26
	v32 = l0
	goto L18
L16:
	;
	v46 = l0
	goto L17
L17:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v50 + v51
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 60, 4)))
	v66 = v54 - v55
	goto L9
L18:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 1))))
	if v36 == int32(4) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v46 = v39
	goto L17
L20:
	;
	v39 = v31
	goto L22
L21:
	;
	v39 = v32
	goto L22
L22:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	if v40 != 0 {
		v31 = v40
		v32 = v39
		goto L18
	} else {
		goto L23
	}
L23:
	;
	goto L19
L24:
	;
	v73 = l0
	goto L28
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	v271 = v66
	goto L5
L27:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 60, 4))) = v83 + v66
	goto L26
L28:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 80, 1))))
	if v78 == int32(4) {
		v82 = v73
		goto L27
	} else {
		goto L30
	}
L29:
	;
	v82 = l0
	goto L27
L30:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 12, 4)))
	if v81 != 0 {
		v73 = v81
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	if v191&int32(255) == int32(6) {
		goto L58
	} else {
		goto L59
	}
L33:
	;
	if int32(0) < v179 {
		goto L4
	} else {
		goto L56
	}
L34:
	;
	if base.Ui32(int32(1)) < base.Ui32((v11-int32(7))&int32(255)) {
		v142 = l0
		v144 = v11
		goto L41
	} else {
		goto L42
	}
L35:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 276, 4)))
	if v99 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v103 = int32(0)
	v105 = m.T0[v99].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(10), v103, v103)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L13
	} else {
		goto L37
	}
L37:
	;
	v107 = int32(0)
	if v107 < v105 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v110 = v105
	goto L40
L39:
	;
	v110 = v107
	goto L40
L40:
	;
	v179 = v110
	goto L33
L41:
	;
	switch v144&int32(255) - int32(3) {
	case 0:
		goto L50
	case 1:
		goto L49
	case 2:
		goto L48
	default:
		v191 = v11
		goto L32
	}
L42:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v118 == int32(0) {
		v142 = l0
		v144 = v11
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v126 = v118
	goto L44
L44:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 80, 1))))
	if base.Ui32((v130-int32(7))&int32(255)) <= base.Ui32(int32(1)) {
		v142 = v126
		v144 = v130
		goto L41
	} else {
		goto L46
	}
L45:
	;
	v142 = v126
	v144 = v130
	goto L41
L46:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 12, 4)))
	if v137 != 0 {
		v126 = v137
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 4)))
	if v158 == int32(0) {
		v191 = v11
		goto L32
	} else {
		goto L52
	}
L49:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 48, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 60, 4)))
	v179 = v155 - v156
	goto L33
L50:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 24, 4)))
	if v151 == int32(0) {
		v191 = v11
		goto L32
	} else {
		goto L51
	}
L51:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 316, 4)))
	v179 = v154
	goto L33
L52:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 60, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 56, 4)))
	if v162 <= int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v179 = v162 - v161
	goto L33
L54:
	;
	if v161 < v162 {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 48, 4)))
	v179 = v166 + (v162 - v161)
	goto L33
L56:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	v191 = v182
	goto L32
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v271 = v260
	goto L5
L58:
	;
	v197 = F_wolfSSL_Malloc(m, int32(128))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L13
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	return int32(-174)
L61:
	;
	if v197 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v200 = F_wolfSSL_BIO_read(m, l0, v197, int32(128))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L13
	} else {
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	v260 = int32(-125)
	goto L57
L65:
	;
	F_wolfSSL_Free(m, v246)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L13
	} else {
		goto L81
	}
L66:
	;
	if v200 <= int32(0) {
		v244 = v200
		v246 = v197
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v209 = int32(0)
	v210 = v200
	v211 = v197
	v212 = v197
	goto L68
L68:
	;
	v214 = v209 + v210
	v216 = v214 & int32(127)
	if v216 != 0 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	if v233 == int32(0) {
		v292 = v214
		v295 = v230
		goto L3
	} else {
		goto L80
	}
L70:
	;
	v233 = F_wolfSSL_BIO_read(m, l0, v229, v232)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L13
	} else {
		goto L78
	}
L71:
	;
	v229 = v210 + v211
	v230 = v212
	v232 = int32(128) - v216
	goto L70
L72:
	;
	goto L73
L73:
	;
	v222 = F_wolfSSL_Realloc(m, v212, v214+int32(128))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L13
	} else {
		goto L74
	}
L74:
	;
	if v222 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v244 = int32(-125)
	v246 = v212
	goto L65
L76:
	;
	goto L77
L77:
	;
	v229 = v214 + v222
	v230 = v222
	v232 = int32(128)
	goto L70
L78:
	;
	if int32(0) < v233 {
		v209 = v214
		v210 = v233
		v211 = v229
		v212 = v230
		goto L68
	} else {
		goto L79
	}
L79:
	;
	goto L69
L80:
	;
	v244 = v233
	v246 = v230
	goto L65
L81:
	;
	v260 = v244
	goto L57
L82:
	;
	v316 = v271
	goto L1
L83:
	;
	if v277 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v279 = F_wolfSSL_BIO_read(m, l0, v277, v179)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L13
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	return int32(-125)
L87:
	;
	if v279 == v179 {
		v292 = v179
		v295 = v277
		goto L3
	} else {
		goto L88
	}
L88:
	;
	F_wolfSSL_Free(m, v277)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L13
	} else {
		goto L89
	}
L89:
	;
	goto L86
}
