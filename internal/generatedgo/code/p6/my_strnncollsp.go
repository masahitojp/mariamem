package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncollsp_eucjpms_japanese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	v12 = l3 + l4
	v13 = l1 + l2
	v15 = l1
	v17 = l3
	for {
		v25 = int32(32)
		v28 = base.B2i32(base.Ui32(v13) <= base.Ui32(v15))
		if base.Ui32(v13) <= base.Ui32(v15) {
			v100 = v25
			v102 = int32(0)
		} else {
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
			v30 = base.I32_extend8_s(v29)
			if int32(0) <= v30 {
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 14605872, 1))))
				v100 = v33
				v102 = int32(1)
			} else {
				v36 = v15 + int32(2)
				if base.Ui32(v13) < base.Ui32(v36) {
					v100 = v29 | int32(16711680)
					v102 = int32(1)
				} else {
					if v30 == int32(-114) {
						v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
						if base.Ui32((v40+int32(95))&int32(255)) < base.Ui32(int32(63)) {
							v60 = v40
							v100 = v60&int32(255)<<(uint(int32(8))%32) | v29<<(uint(int32(16))%32)
							v102 = int32(2)
						} else {
							v100 = v29 | int32(16711680)
							v102 = int32(1)
						}
					} else {
						if base.Ui32((v30+int32(1))&int32(255)) < base.Ui32(int32(162)) {
							if base.Ui32(v13) < base.Ui32(v15+int32(3)) {
								v100 = v29 | int32(16711680)
								v102 = int32(1)
							} else {
								if v30 != int32(-113) {
									v100 = v29 | int32(16711680)
									v102 = int32(1)
								} else {
									v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
									if base.Ui32((v74+int32(1))&int32(255)) < base.Ui32(int32(162)) {
										v100 = v29 | int32(16711680)
										v102 = int32(1)
									} else {
										v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
										if base.Ui32((v81+int32(1))&int32(255)) < base.Ui32(int32(162)) {
											v100 = v29 | int32(16711680)
											v102 = int32(1)
										} else {
											v100 = v74<<(uint(int32(8))%32) | v81 | int32(9371648)
											v102 = int32(3)
										}
									}
								}
							}
						} else {
							v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
							if base.Ui32((v53+int32(1))&int32(255)) < base.Ui32(int32(162)) {
								v100 = v29 | int32(16711680)
								v102 = int32(1)
							} else {
								v60 = v53
								v100 = v60&int32(255)<<(uint(int32(8))%32) | v29<<(uint(int32(16))%32)
								v102 = int32(2)
							}
						}
					}
				}
			}
		}
		v104 = base.B2i32(base.Ui32(v12) <= base.Ui32(v17))
		if base.Ui32(v12) <= base.Ui32(v17) {
			v176 = v25
			v178 = int32(0)
		} else {
			v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
			v106 = base.I32_extend8_s(v105)
			if int32(0) <= v106 {
				v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 14605872, 1))))
				v176 = v109
				v178 = int32(1)
			} else {
				v112 = v17 + int32(2)
				if base.Ui32(v12) < base.Ui32(v112) {
					v176 = v105 | int32(16711680)
					v178 = int32(1)
				} else {
					if v106 == int32(-114) {
						v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
						if base.Ui32((v116+int32(95))&int32(255)) < base.Ui32(int32(63)) {
							v136 = v116
							v176 = v136&int32(255)<<(uint(int32(8))%32) | v105<<(uint(int32(16))%32)
							v178 = int32(2)
						} else {
							v176 = v105 | int32(16711680)
							v178 = int32(1)
						}
					} else {
						if base.Ui32((v106+int32(1))&int32(255)) < base.Ui32(int32(162)) {
							if base.Ui32(v12) < base.Ui32(v17+int32(3)) {
								v176 = v105 | int32(16711680)
								v178 = int32(1)
							} else {
								if v106 != int32(-113) {
									v176 = v105 | int32(16711680)
									v178 = int32(1)
								} else {
									v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
									if base.Ui32((v150+int32(1))&int32(255)) < base.Ui32(int32(162)) {
										v176 = v105 | int32(16711680)
										v178 = int32(1)
									} else {
										v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
										if base.Ui32((v157+int32(1))&int32(255)) < base.Ui32(int32(162)) {
											v176 = v105 | int32(16711680)
											v178 = int32(1)
										} else {
											v176 = v150<<(uint(int32(8))%32) | v157 | int32(9371648)
											v178 = int32(3)
										}
									}
								}
							}
						} else {
							v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
							if base.Ui32((v129+int32(1))&int32(255)) < base.Ui32(int32(162)) {
								v176 = v105 | int32(16711680)
								v178 = int32(1)
							} else {
								v136 = v129
								v176 = v136&int32(255)<<(uint(int32(8))%32) | v105<<(uint(int32(16))%32)
								v178 = int32(2)
							}
						}
					}
				}
			}
		}
		if v28&v104 != 0 {
			break
		} else {
			if v100 != v176 {
				break
			} else {
				v15 = v15 + v102
				v17 = v178 + v17
				continue
			}
			break
		}
		break
	}
	return v100 - v176
}
func F_my_strnncollsp_euckr_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v124 int32
	_ = v124
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v164 int32
	_ = v164
	v13 = l3 + l4
	v14 = l1 + l2
	v16 = l1
	v18 = l3
	goto L1
L1:
	;
	v27 = int32(32)
	v30 = base.B2i32(base.Ui32(v14) <= base.Ui32(v16))
	if base.Ui32(v14) <= base.Ui32(v16) {
		v105 = v27
		v106 = int32(0)
		goto L4
	} else {
		goto L5
	}
L2:
	;
	return v164
L3:
	;
	goto L2
L4:
	;
	if base.Ui32(v13) <= base.Ui32(v18) {
		v150 = v27
		v151 = int32(0)
		goto L22
	} else {
		goto L23
	}
L5:
	;
	v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v33 = v31 & int32(255)
	if v31 < int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if base.Ui32(v14) < base.Ui32(v16+int32(2)) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v65 = v33
	goto L8
L8:
	;
	v67 = int32(1)
	v69 = v16 + int32(4)
	if base.Ui32(v14) < base.Ui32(v69) {
		v105 = v65
		v106 = v67
		goto L4
	} else {
		goto L17
	}
L9:
	;
	v65 = v33 | int32(65280)
	goto L8
L10:
	;
	if v33 == int32(128) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	if v33 == int32(255) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if base.Ui32((v43+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if base.Ui32((v43&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
		goto L9
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v105 = v33<<(uint(int32(8))%32) | v43
	v106 = int32(2)
	goto L4
L16:
	;
	goto L15
L17:
	;
	v72 = v18 + int32(4)
	if base.Ui32(v13) < base.Ui32(v72) {
		v105 = v65
		v106 = v67
		goto L4
	} else {
		goto L18
	}
L18:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v74&int32(-2139062144) != 0 {
		v105 = v65
		v106 = v67
		goto L4
	} else {
		goto L19
	}
L19:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v77&int32(-2139062144) != 0 {
		v105 = v65
		v106 = v67
		goto L4
	} else {
		goto L20
	}
L20:
	;
	if v74 == v77 {
		v16 = v69
		v18 = v72
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v81 = int32(16)
	v84 = int32(-16711936)
	v86 = int32(8)
	v90 = int32(base.Ui32((v77^base.I32_rotr(v77, v81))&v84)>>(uint(v86)%32)) ^ base.I32_rotr(v77, v86)
	v100 = int32(base.Ui32((v74^base.I32_rotr(v74, v81))&v84)>>(uint(v86)%32)) ^ base.I32_rotr(v74, v86)
	v164 = base.B2i32(base.Ui32(v100) < base.Ui32(v90)) - base.B2i32(base.Ui32(v90) < base.Ui32(v100))
	goto L3
L22:
	;
	v152 = v105 - v150
	if v152 != 0 {
		v164 = v152
		goto L3
	} else {
		goto L35
	}
L23:
	;
	v112 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v114 = v112 & int32(255)
	if v112 < int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	if base.Ui32(v13) < base.Ui32(v18+int32(2)) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v147 = v114
	goto L26
L26:
	;
	v150 = v147
	v151 = int32(1)
	goto L22
L27:
	;
	v147 = v114 | int32(65280)
	goto L26
L28:
	;
	if v114 == int32(128) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	if v114 == int32(255) {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if base.Ui32((v124+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if base.Ui32((v124&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
		goto L27
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v150 = v114<<(uint(int32(8))%32) | v124
	v151 = int32(2)
	goto L22
L34:
	;
	goto L33
L35:
	;
	if base.Ui32(v18) < base.Ui32(v13) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v16 = v16 + v106
	v18 = v151 + v18
	goto L1
L37:
	;
	if v30 == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	return int32(0)
}
func F_my_strnncollsp_euckr_korean_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	for {
		v23 = int32(32)
		v26 = base.B2i32(base.Ui32(v12) <= base.Ui32(v14))
		if base.Ui32(v12) <= base.Ui32(v14) {
			v66 = v23
			v67 = int32(0)
		} else {
			v27 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
			v29 = v27 & int32(255)
			if int32(0) <= v27 {
				v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 15156208, 1))))
				v63 = v32
				v66 = v63
				v67 = int32(1)
			} else {
				if base.Ui32(v12) < base.Ui32(v14+int32(2)) {
					v63 = v29 | int32(65280)
					v66 = v63
					v67 = int32(1)
				} else {
					if v29 == int32(128) {
						v63 = v29 | int32(65280)
						v66 = v63
						v67 = int32(1)
					} else {
						if v29 == int32(255) {
							v63 = v29 | int32(65280)
							v66 = v63
							v67 = int32(1)
						} else {
							v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
							if base.Ui32((v40+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
								if base.Ui32((v40&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
									v63 = v29 | int32(65280)
									v66 = v63
									v67 = int32(1)
								} else {
									v66 = v29<<(uint(int32(8))%32) | v40
									v67 = int32(2)
								}
							} else {
								v66 = v29<<(uint(int32(8))%32) | v40
								v67 = int32(2)
							}
						}
					}
				}
			}
		}
		v69 = base.B2i32(base.Ui32(v11) <= base.Ui32(v16))
		if base.Ui32(v11) <= base.Ui32(v16) {
			v108 = v23
			v110 = int32(0)
		} else {
			v70 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			v72 = v70 & int32(255)
			if int32(0) <= v70 {
				v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 15156208, 1))))
				v106 = v75
				v108 = v106
				v110 = int32(1)
			} else {
				if base.Ui32(v11) < base.Ui32(v16+int32(2)) {
					v106 = v72 | int32(65280)
					v108 = v106
					v110 = int32(1)
				} else {
					if v72 == int32(128) {
						v106 = v72 | int32(65280)
						v108 = v106
						v110 = int32(1)
					} else {
						if v72 == int32(255) {
							v106 = v72 | int32(65280)
							v108 = v106
							v110 = int32(1)
						} else {
							v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
							if base.Ui32((v83+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
								if base.Ui32((v83&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
									v106 = v72 | int32(65280)
									v108 = v106
									v110 = int32(1)
								} else {
									v108 = v72<<(uint(int32(8))%32) | v83
									v110 = int32(2)
								}
							} else {
								v108 = v72<<(uint(int32(8))%32) | v83
								v110 = int32(2)
							}
						}
					}
				}
			}
		}
		if v26&v69 != 0 {
			break
		} else {
			if v66 != v108 {
				break
			} else {
				v14 = v67 + v14
				v16 = v16 + v110
				continue
			}
			break
		}
		break
	}
	return v66 - v108
}
func F_my_strnncollsp_gb2312_chinese_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	v9 = l3 + l4
	v10 = l1 + l2
	v12 = l1
	v14 = l3
	goto L1
L1:
	;
	if base.Ui32(v12) < base.Ui32(v10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	return v103
L3:
	;
	goto L2
L4:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v63 = base.I32_extend8_s(v62)
	if int32(0) <= v63 {
		goto L21
	} else {
		goto L22
	}
L5:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v21 = base.I32_extend8_s(v20)
	if int32(0) <= v21 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	goto L7
L7:
	;
	v56 = int32(0)
	if base.Ui32(v9) <= base.Ui32(v14) {
		v103 = v56
		goto L3
	} else {
		goto L18
	}
L8:
	;
	if base.Ui32(v14) < base.Ui32(v9) {
		v60 = v51
		v61 = v52
		goto L4
	} else {
		goto L17
	}
L9:
	;
	v51 = v49
	v52 = int32(1)
	goto L8
L10:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 15302928, 1))))
	v49 = v24
	goto L9
L11:
	;
	goto L12
L12:
	;
	if base.Ui32(v10) < base.Ui32(v12+int32(2)) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v49 = v20 | int32(65280)
	goto L9
L14:
	;
	if base.Ui32(int32(86)) < base.Ui32((v21+int32(95))&int32(255)) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	if base.Ui32((v34+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v51 = v20<<(uint(int32(8))%32) | v34
	v52 = int32(2)
	goto L8
L17:
	;
	v103 = int32(1)
	goto L3
L18:
	;
	v60 = int32(32)
	v61 = v56
	goto L4
L19:
	;
	if v61 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L20:
	;
	v93 = v91
	v95 = int32(1)
	goto L19
L21:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 15302928, 1))))
	v91 = v66
	goto L20
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(v9) < base.Ui32(v14+int32(2)) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v91 = v62 | int32(65280)
	goto L20
L25:
	;
	if base.Ui32(int32(86)) < base.Ui32((v63+int32(95))&int32(255)) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if base.Ui32((v76+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	v93 = v62<<(uint(int32(8))%32) | v76
	v95 = int32(2)
	goto L19
L28:
	;
	return int32(-1)
L29:
	;
	goto L30
L30:
	;
	v100 = v60 - v93
	if v100 != 0 {
		v103 = v100
		goto L3
	} else {
		goto L31
	}
L31:
	;
	v12 = v12 + v61
	v14 = v14 + v95
	goto L1
}
func F_my_strnncollsp_nchars_8bit_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	if base.Ui32(l2) < base.Ui32(l5) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v13 == v11 {
		goto L18
	} else {
		goto L19
	}
L2:
	;
	v11 = l2
	goto L4
L3:
	;
	v11 = l5
	goto L4
L4:
	;
	if base.Ui32(l4) < base.Ui32(l5) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v13 = l4
	goto L7
L6:
	;
	v13 = l5
	goto L7
L7:
	;
	if base.Ui32(v11) < base.Ui32(v13) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v15 = v11
	goto L10
L9:
	;
	v15 = v13
	goto L10
L10:
	;
	if v15 == int32(0) {
		v39 = l1
		v41 = l3
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v20 = l1
	v22 = l3
	goto L12
L12:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v28 == v29 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	return v28 - v29
L14:
	;
	v31 = int32(1)
	v32 = v22 + v31
	v34 = v20 + v31
	if base.Ui32(v34) < base.Ui32(l1+v15) {
		v20 = v34
		v22 = v32
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	v39 = v34
	v41 = v32
	goto L1
L18:
	;
	return int32(0)
L19:
	;
	if base.Ui32(l2) < base.Ui32(v13) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if v13 == v15 {
		goto L18
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if v15 == v11 {
		goto L18
	} else {
		goto L33
	}
L23:
	;
	v54 = v41
	v56 = v15 - v13
	goto L24
L24:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	if base.Ui32(v60) < base.Ui32(int32(32)) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L18
L26:
	;
	return int32(1)
L27:
	;
	goto L28
L28:
	;
	if v60 != int32(32) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	return int32(-1)
L30:
	;
	goto L31
L31:
	;
	v69 = int32(1)
	v72 = v56 + v69
	if v72 != 0 {
		v54 = v54 + v69
		v56 = v72
		goto L24
	} else {
		goto L32
	}
L32:
	;
	goto L25
L33:
	;
	v76 = v39
	v80 = v15 - v11
	goto L34
L34:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	if base.Ui32(v84) < base.Ui32(int32(32)) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L18
L36:
	;
	return int32(-1)
L37:
	;
	goto L38
L38:
	;
	if v84 != int32(32) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	return int32(1)
L40:
	;
	goto L41
L41:
	;
	v93 = int32(1)
	v96 = v80 + v93
	if v96 != 0 {
		v76 = v76 + v93
		v80 = v96
		goto L34
	} else {
		goto L42
	}
L42:
	;
	goto L35
}
func F_my_strnncollsp_nchars_euckr_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	if l5 == int32(0) {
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
	v15 = l3 + l4
	v16 = l1 + l2
	v18 = l1
	v20 = l3
	v22 = l5
	goto L4
L4:
	;
	v27 = int32(32)
	v30 = base.B2i32(base.Ui32(v16) <= base.Ui32(v18))
	if base.Ui32(v16) <= base.Ui32(v18) {
		v69 = v27
		v70 = int32(0)
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v123
L6:
	;
	if base.Ui32(v15) <= base.Ui32(v20) {
		v110 = v27
		v112 = int32(0)
		goto L19
	} else {
		goto L20
	}
L7:
	;
	v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v33 = v31 & int32(255)
	if v31 < int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	if base.Ui32(v16) < base.Ui32(v18+int32(2)) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v66 = v33
	goto L10
L10:
	;
	v69 = v66
	v70 = int32(1)
	goto L6
L11:
	;
	v66 = v33 | int32(65280)
	goto L10
L12:
	;
	if v33 == int32(128) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if v33 == int32(255) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if base.Ui32((v43+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if base.Ui32((v43&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
		goto L11
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v69 = v33<<(uint(int32(8))%32) | v43
	v70 = int32(2)
	goto L6
L18:
	;
	goto L17
L19:
	;
	v113 = v69 - v110
	if v113 != 0 {
		v123 = v113
		goto L32
	} else {
		goto L33
	}
L20:
	;
	v73 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v75 = v73 & int32(255)
	if v73 < int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if base.Ui32(v15) < base.Ui32(v20+int32(2)) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v107 = v75
	goto L23
L23:
	;
	v110 = v107
	v112 = int32(1)
	goto L19
L24:
	;
	v107 = v75 | int32(65280)
	goto L23
L25:
	;
	if v75 == int32(128) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	if v75 == int32(255) {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if base.Ui32((v85+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	if base.Ui32((v85&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
		goto L24
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v110 = v75<<(uint(int32(8))%32) | v85
	v112 = int32(2)
	goto L19
L31:
	;
	goto L30
L32:
	;
	goto L5
L33:
	;
	v114 = int32(0)
	if v30&base.B2i32(base.Ui32(v15) <= base.Ui32(v20)) != 0 {
		v123 = v114
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v120 = v22 - int32(1)
	if v120 != 0 {
		v18 = v70 + v18
		v20 = v20 + v112
		v22 = v120
		goto L4
	} else {
		goto L35
	}
L35:
	;
	v123 = v114
	goto L32
}
func F_my_strnncollsp_nchars_utf16_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	if l5 == int32(0) {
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
	v17 = l3 + l4
	v18 = l1 + l2
	v20 = l1
	v22 = l3
	v24 = l5
	goto L4
L4:
	;
	v31 = int32(0)
	v32 = int32(32)
	v35 = base.B2i32(base.Ui32(v18) <= base.Ui32(v20))
	if base.Ui32(v18) <= base.Ui32(v20) {
		v76 = v31
		v79 = v32
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v133
L6:
	;
	if base.Ui32(v17) <= base.Ui32(v22) {
		v120 = v32
		v121 = v31
		goto L17
	} else {
		goto L18
	}
L7:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v38 = v20 + int32(2)
	if base.Ui32(v18) < base.Ui32(v38) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v76 = int32(1)
	v79 = v36 | int32(16711680)
	goto L6
L9:
	;
	if v36&int32(248) != int32(216) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	v45 = int32(2)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36<<(uint(v45)%32))), 18127264, 4)))
	if v51 == int32(0) {
		v76 = v45
		v79 = v36<<(uint(int32(8))%32) | v44
		goto L6
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	if base.Ui32(v18) < base.Ui32(v20+int32(4)) {
		goto L8
	} else {
		goto L14
	}
L13:
	;
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v44<<(uint(int32(1))%32))), 0, 2))))
	v76 = v45
	v79 = v57
	goto L6
L14:
	;
	if v36&int32(220) != int32(216) {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if v65&int32(252) != int32(220) {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v76 = int32(4)
	v79 = int32(65533)
	goto L6
L17:
	;
	v124 = v79 - v120
	if v124 != 0 {
		v133 = v124
		goto L30
	} else {
		goto L31
	}
L18:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v83 = v22 + int32(2)
	if base.Ui32(v17) < base.Ui32(v83) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v120 = v81 | int32(16711680)
	v121 = int32(1)
	goto L17
L20:
	;
	if v81&int32(248) != int32(216) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	v90 = int32(2)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81<<(uint(v90)%32))), 18127264, 4)))
	if v93 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(v17) < base.Ui32(v22+int32(4)) {
		goto L19
	} else {
		goto L27
	}
L24:
	;
	v120 = v81<<(uint(int32(8))%32) | v89
	v121 = v90
	goto L17
L25:
	;
	goto L26
L26:
	;
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v89<<(uint(int32(1))%32))), 0, 2))))
	v120 = v102
	v121 = v90
	goto L17
L27:
	;
	if v81&int32(220) != int32(216) {
		goto L19
	} else {
		goto L28
	}
L28:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	if v110&int32(252) != int32(220) {
		goto L19
	} else {
		goto L29
	}
L29:
	;
	v120 = int32(65533)
	v121 = int32(4)
	goto L17
L30:
	;
	goto L5
L31:
	;
	v125 = int32(0)
	if v35&base.B2i32(base.Ui32(v17) <= base.Ui32(v22)) != 0 {
		v133 = v125
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v131 = v24 - int32(1)
	if v131 != 0 {
		v20 = v20 + v76
		v22 = v22 + v121
		v24 = v131
		goto L4
	} else {
		goto L33
	}
L33:
	;
	v133 = v125
	goto L30
}
func F_my_strnncollsp_nchars_utf8mb3_general_mysql500_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v155 int32
	_ = v155
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	if l5 == int32(0) {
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
	v17 = l3 + l4
	v18 = l1 + l2
	v20 = l1
	v22 = l3
	v24 = l5
	goto L4
L4:
	;
	v31 = int32(32)
	v34 = base.B2i32(base.Ui32(v18) <= base.Ui32(v20))
	if base.Ui32(v18) <= base.Ui32(v20) {
		v118 = v31
		v120 = int32(0)
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v219
L6:
	;
	if base.Ui32(v17) <= base.Ui32(v22) {
		v205 = int32(0)
		v206 = v31
		goto L23
	} else {
		goto L24
	}
L7:
	;
	v35 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v37 = v35 & int32(255)
	if int32(0) <= v35 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v40 = int32(1)
	v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37<<(uint(v40)%32))), 8971088, 2))))
	v118 = v43
	v120 = v40
	goto L6
L9:
	;
	goto L10
L10:
	;
	if base.Ui32(v35) < base.Ui32(int32(-62)) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v118 = v37 | int32(16711680)
	v120 = int32(1)
	goto L6
L12:
	;
	v47 = v20 + int32(2)
	if base.Ui32(v18) < base.Ui32(v47) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v35) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if base.Ui32(v18) < base.Ui32(v20+int32(3)) {
		goto L11
	} else {
		goto L17
	}
L15:
	;
	v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if int32(-65) < v51 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35&int32(28))), 18128288, 4)))
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+(v51&int32(63)|v35<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v118 = v67
	v120 = int32(2)
	goto L6
L17:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v35) {
		goto L11
	} else {
		goto L18
	}
L18:
	;
	v75 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if int32(-65) < v75 {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	v78 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	if int32(-65) < v78 {
		goto L11
	} else {
		goto L20
	}
L20:
	;
	if base.B2i32(base.Ui32(v75) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v35) <= base.Ui32(int32(-32))) != 0 {
		goto L11
	} else {
		goto L21
	}
L21:
	;
	v86 = int32(63)
	v88 = int32(6)
	v94 = v75&v86<<(uint(v88)%32) | v35&int32(15)<<(uint(int32(12))%32)
	v97 = v94 | v78&v86
	v98 = int32(3)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v94)>>(uint(v88)%32))&int32(1020))), 18128288, 4)))
	if v103 == int32(0) {
		v118 = v97
		v120 = v98
		goto L6
	} else {
		goto L22
	}
L22:
	;
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v97&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v118 = v111
	v120 = v98
	goto L6
L23:
	;
	v209 = v118 - v206
	if v209 != 0 {
		v219 = v209
		goto L40
	} else {
		goto L41
	}
L24:
	;
	v123 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v125 = v123 & int32(255)
	if int32(0) <= v123 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v128 = int32(1)
	v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125<<(uint(v128)%32))), 8971088, 2))))
	v205 = v128
	v206 = v131
	goto L23
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(v123) < base.Ui32(int32(-62)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v205 = int32(1)
	v206 = v125 | int32(16711680)
	goto L23
L29:
	;
	v135 = v22 + int32(2)
	if base.Ui32(v17) < base.Ui32(v135) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v123) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if base.Ui32(v17) < base.Ui32(v22+int32(3)) {
		goto L28
	} else {
		goto L34
	}
L32:
	;
	v139 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	if int32(-65) < v139 {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123&int32(28))), 18128288, 4)))
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+(v139&int32(63)|v123<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v205 = int32(2)
	v206 = v155
	goto L23
L34:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v123) {
		goto L28
	} else {
		goto L35
	}
L35:
	;
	v163 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	if int32(-65) < v163 {
		goto L28
	} else {
		goto L36
	}
L36:
	;
	v166 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	if int32(-65) < v166 {
		goto L28
	} else {
		goto L37
	}
L37:
	;
	if base.B2i32(base.Ui32(v163) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v123) <= base.Ui32(int32(-32))) != 0 {
		goto L28
	} else {
		goto L38
	}
L38:
	;
	v174 = int32(63)
	v176 = int32(6)
	v182 = v163&v174<<(uint(v176)%32) | v123&int32(15)<<(uint(int32(12))%32)
	v185 = v182 | v166&v174
	v186 = int32(3)
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v182)>>(uint(v176)%32))&int32(1020))), 18128288, 4)))
	if v191 == int32(0) {
		v205 = v186
		v206 = v185
		goto L23
	} else {
		goto L39
	}
L39:
	;
	v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v185&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v205 = v186
	v206 = v199
	goto L23
L40:
	;
	goto L5
L41:
	;
	v210 = int32(0)
	if v34&base.B2i32(base.Ui32(v17) <= base.Ui32(v22)) != 0 {
		v219 = v210
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v216 = v24 - int32(1)
	if v216 != 0 {
		v20 = v20 + v120
		v22 = v205 + v22
		v24 = v216
		goto L4
	} else {
		goto L43
	}
L43:
	;
	v219 = v210
	goto L40
}
func F_my_strnncollsp_nchars_utf8mb4_general1400_as_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v234 int32
	_ = v234
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v437 int32
	_ = v437
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v460 int32
	_ = v460
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v486 int32
	_ = v486
	var v503 int32
	_ = v503
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	if l5 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v503
L2:
	;
	v14 = l3 + l4
	v15 = l1 + l2
	v17 = l1
	v19 = l3
	v21 = l5
	goto L5
L3:
	;
	goto L4
L4:
	;
	v503 = int32(0)
	goto L1
L5:
	;
	v26 = v12 + int32(12)
	if base.Ui32(v15) <= base.Ui32(v17) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L4
L7:
	;
	v252 = v12 + int32(8)
	if base.Ui32(v14) <= base.Ui32(v19) {
		goto L46
	} else {
		goto L47
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(32)
	v250 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v37 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v39 = v37 & int32(255)
	if int32(0) <= v37 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v234
	v250 = int32(1)
	goto L7
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v43) < base.Ui32(v39) {
		v234 = v39
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	if base.Ui32(v37) < base.Ui32(int32(-62)) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v47 == int32(0) {
		v234 = v39
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v39<<(uint(int32(3))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v53
	v250 = int32(1)
	goto L7
L17:
	;
	v234 = v39 | int32(16711680)
	goto L11
L18:
	;
	v59 = v17 + int32(2)
	if base.Ui32(v15) < base.Ui32(v59) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v37) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v98 = v17 + int32(3)
	if base.Ui32(v15) < base.Ui32(v98) {
		goto L17
	} else {
		goto L26
	}
L21:
	;
	v63 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if int32(-65) < v63 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v71 = v37 & int32(31)
	v74 = v63&int32(255) ^ int32(128) | v71<<(uint(int32(6))%32)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v76) < base.Ui32(v74) {
		v92 = v74
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v92
	v250 = int32(2)
	goto L7
L24:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v71&int32(28))), 0, 4)))
	if v83 == int32(0) {
		v92 = v74
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v74&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v92 = v91
	goto L23
L26:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v37) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	if base.Ui32(v15) < base.Ui32(v17+int32(4)) {
		goto L17
	} else {
		goto L35
	}
L28:
	;
	v102 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if int32(-65) < v102 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v105 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	if int32(-65) < v105 {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	if base.B2i32(base.Ui32(v102) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v37) <= base.Ui32(int32(-32))) != 0 {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	v113 = int32(255)
	v115 = int32(128)
	v123 = (v102&v113^v115)<<(uint(int32(6))%32) | v37&int32(15)<<(uint(int32(12))%32)
	v128 = v123 | (v105&v113 ^ v115)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v130) < base.Ui32(v128) {
		v149 = v128
		goto L32
	} else {
		goto L33
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v149
	v250 = int32(3)
	goto L7
L33:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+int32(base.Ui32(v123)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v139 == int32(0) {
		v149 = v128
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+v128&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v149 = v147
	goto L32
L35:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v37) {
		goto L17
	} else {
		goto L36
	}
L36:
	;
	v159 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if int32(-65) < v159 {
		goto L17
	} else {
		goto L37
	}
L37:
	;
	v162 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	if int32(-65) < v162 {
		goto L17
	} else {
		goto L38
	}
L38:
	;
	v165 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	if int32(-65) < v165 {
		goto L17
	} else {
		goto L39
	}
L39:
	;
	if base.B2i32(base.Ui32(v159) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v37) <= base.Ui32(int32(-16))) != 0 {
		goto L17
	} else {
		goto L40
	}
L40:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v159))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v37)) != 0 {
		goto L17
	} else {
		goto L41
	}
L41:
	;
	v178 = int32(255)
	v180 = int32(128)
	v195 = (v159&v178^v180)<<(uint(int32(12))%32) | v37&int32(7)<<(uint(int32(18))%32) | (v162&v178^v180)<<(uint(int32(6))%32)
	v200 = v195 | (v165&v178 ^ v180)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v202) < base.Ui32(v200) {
		v221 = v200
		goto L42
	} else {
		goto L43
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v221
	v250 = int32(4)
	goto L7
L43:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(base.Ui32(v195)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
	if v211 == int32(0) {
		v221 = v200
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v200&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v221 = v219
	goto L42
L45:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v479 = v477 - v478
	if v479 != 0 {
		v503 = v479
		goto L1
	} else {
		goto L83
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(32)
	v476 = int32(0)
	goto L45
L47:
	;
	goto L48
L48:
	;
	v263 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v265 = v263 & int32(255)
	if int32(0) <= v263 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = v460
	v476 = int32(1)
	goto L45
L50:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v269) < base.Ui32(v265) {
		v460 = v265
		goto L49
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	if base.Ui32(v263) < base.Ui32(int32(-62)) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	if v273 == int32(0) {
		v460 = v265
		goto L49
	} else {
		goto L54
	}
L54:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273+v265<<(uint(int32(3))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = v279
	v476 = int32(1)
	goto L45
L55:
	;
	v460 = v265 | int32(16711680)
	goto L49
L56:
	;
	v285 = v19 + int32(2)
	if base.Ui32(v14) < base.Ui32(v285) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v263) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v324 = v19 + int32(3)
	if base.Ui32(v14) < base.Ui32(v324) {
		goto L55
	} else {
		goto L64
	}
L59:
	;
	v289 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v289 {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v297 = v263 & int32(31)
	v300 = v289&int32(255) ^ int32(128) | v297<<(uint(int32(6))%32)
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v302) < base.Ui32(v300) {
		v318 = v300
		goto L61
	} else {
		goto L62
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = v318
	v476 = int32(2)
	goto L45
L62:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305+v297&int32(28))), 0, 4)))
	if v309 == int32(0) {
		v318 = v300
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v300&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v318 = v317
	goto L61
L64:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v263) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	if base.Ui32(v14) < base.Ui32(v19+int32(4)) {
		goto L55
	} else {
		goto L73
	}
L66:
	;
	v328 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v328 {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v331 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 1))))
	if int32(-65) < v331 {
		goto L65
	} else {
		goto L68
	}
L68:
	;
	if base.B2i32(base.Ui32(v328) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v263) <= base.Ui32(int32(-32))) != 0 {
		goto L65
	} else {
		goto L69
	}
L69:
	;
	v339 = int32(255)
	v341 = int32(128)
	v349 = (v328&v339^v341)<<(uint(int32(6))%32) | v263&int32(15)<<(uint(int32(12))%32)
	v354 = v349 | (v331&v339 ^ v341)
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v356) < base.Ui32(v354) {
		v375 = v354
		goto L70
	} else {
		goto L71
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = v375
	v476 = int32(3)
	goto L45
L71:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359+int32(base.Ui32(v349)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v365 == int32(0) {
		v375 = v354
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+v354&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v375 = v373
	goto L70
L73:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v263) {
		goto L55
	} else {
		goto L74
	}
L74:
	;
	v385 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v385 {
		goto L55
	} else {
		goto L75
	}
L75:
	;
	v388 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 1))))
	if int32(-65) < v388 {
		goto L55
	} else {
		goto L76
	}
L76:
	;
	v391 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))))
	if int32(-65) < v391 {
		goto L55
	} else {
		goto L77
	}
L77:
	;
	if base.B2i32(base.Ui32(v385) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v263) <= base.Ui32(int32(-16))) != 0 {
		goto L55
	} else {
		goto L78
	}
L78:
	;
	if base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v385))&base.B2i32(base.Ui32(int32(-12)) <= base.Ui32(v263)) != 0 {
		goto L55
	} else {
		goto L79
	}
L79:
	;
	v404 = int32(255)
	v406 = int32(128)
	v421 = (v385&v404^v406)<<(uint(int32(12))%32) | v263&int32(7)<<(uint(int32(18))%32) | (v388&v404^v406)<<(uint(int32(6))%32)
	v426 = v421 | (v391&v404 ^ v406)
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100688, 0, 4)))
	if base.Ui32(v428) < base.Ui32(v426) {
		v447 = v426
		goto L80
	} else {
		goto L81
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = v447
	v476 = int32(4)
	goto L45
L81:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9100692, 0, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431+int32(base.Ui32(v421)>>(uint(int32(6))%32))&int32(32764))), 0, 4)))
	if v437 == int32(0) {
		v447 = v426
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437+v426&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v447 = v445
	goto L80
L83:
	;
	if v476|v250 == int32(0) {
		v503 = v479
		goto L1
	} else {
		goto L84
	}
L84:
	;
	v486 = v21 - int32(1)
	if v486 != 0 {
		v17 = v17 + v250
		v19 = v476 + v19
		v21 = v486
		goto L5
	} else {
		goto L85
	}
L85:
	;
	goto L6
}
func F_my_strnncollsp_utf16le_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	v9 = l3 + l4
	v10 = l1 + l2
	v12 = l1
	v14 = l3
	goto L1
L1:
	;
	if base.Ui32(v12) < base.Ui32(v10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	return v136
L3:
	;
	goto L2
L4:
	;
	if base.Ui32(v9) < base.Ui32(v14+int32(2)) {
		goto L20
	} else {
		goto L21
	}
L5:
	;
	if base.Ui32(v10) < base.Ui32(v12+int32(2)) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v73 = int32(0)
	if base.Ui32(v9) <= base.Ui32(v14) {
		v136 = v73
		goto L3
	} else {
		goto L18
	}
L8:
	;
	if base.Ui32(v14) < base.Ui32(v9) {
		v77 = v67
		v78 = v69
		goto L4
	} else {
		goto L17
	}
L9:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v67 = v63 | int32(16711680)
	v69 = int32(1)
	goto L8
L10:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	if v23&int32(248) != int32(216) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v67 = v28 | v23<<(uint(int32(8))%32)
	v69 = int32(2)
	goto L8
L12:
	;
	goto L13
L13:
	;
	if base.Ui32(v10) < base.Ui32(v12+int32(4)) {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	if v23&int32(220) != int32(216) {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 1))))
	if v40&int32(252) != int32(220) {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 1))))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v67 = v45 | (v23<<(uint(int32(18))%32)|v40<<(uint(int32(8))%32))&int32(787200) | v54<<(uint(int32(10))%32) + int32(65536)
	v69 = int32(4)
	goto L8
L17:
	;
	v136 = int32(1)
	goto L3
L18:
	;
	v77 = int32(32)
	v78 = v73
	goto L4
L19:
	;
	if v78 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L20:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v126 = v122 | int32(16711680)
	v128 = int32(1)
	goto L19
L21:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if v82&int32(248) != int32(216) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v126 = v87 | v82<<(uint(int32(8))%32)
	v128 = int32(2)
	goto L19
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v9) < base.Ui32(v14+int32(4)) {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	if v82&int32(220) != int32(216) {
		goto L20
	} else {
		goto L26
	}
L26:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3, 1))))
	if v99&int32(252) != int32(220) {
		goto L20
	} else {
		goto L27
	}
L27:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2, 1))))
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v126 = v104 | (v82<<(uint(int32(18))%32)|v99<<(uint(int32(8))%32))&int32(787200) | v113<<(uint(int32(10))%32) + int32(65536)
	v128 = int32(4)
	goto L19
L28:
	;
	return int32(-1)
L29:
	;
	goto L30
L30:
	;
	v133 = v77 - v126
	if v133 != 0 {
		v136 = v133
		goto L3
	} else {
		goto L31
	}
L31:
	;
	v12 = v12 + v78
	v14 = v14 + v128
	goto L1
}
func F_my_strnncollsp_utf32_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	v13 = l3 + l4
	v14 = l1 + l2
	v16 = l1
	v18 = l3
	for {
		v27 = int32(0)
		v28 = int32(32)
		v31 = base.B2i32(base.Ui32(v14) <= base.Ui32(v16))
		if base.Ui32(v14) <= base.Ui32(v16) {
			v62 = v27
			v63 = v28
		} else {
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			if base.Ui32(v14) < base.Ui32(v16+int32(4)) {
				v62 = int32(1)
				v63 = v32 | int32(16711680)
			} else {
				if v32 != 0 {
					v62 = int32(1)
					v63 = v32 | int32(16711680)
				} else {
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
					if base.Ui32(int32(16)) < base.Ui32(v36) {
						v62 = int32(1)
						v63 = v32 | int32(16711680)
					} else {
						v39 = int32(4)
						if v36 != 0 {
							v62 = v39
							v63 = int32(65533)
						} else {
							v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3, 1))))
							v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 1))))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42<<(uint(int32(2))%32))), 18127264, 4)))
							if v45 == int32(0) {
								v62 = v39
								v63 = v42<<(uint(int32(8))%32) | v41
							} else {
								v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v41<<(uint(int32(1))%32))), 0, 2))))
								v62 = v39
								v63 = v54
							}
						}
					}
				}
			}
		}
		v64 = base.B2i32(base.Ui32(v13) <= base.Ui32(v18))
		if base.Ui32(v13) <= base.Ui32(v18) {
			v92 = v28
			v94 = v27
		} else {
			v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
			if base.Ui32(v13) < base.Ui32(v18+int32(4)) {
				v92 = v65 | int32(16711680)
				v94 = int32(1)
			} else {
				if v65 != 0 {
					v92 = v65 | int32(16711680)
					v94 = int32(1)
				} else {
					v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
					if base.Ui32(int32(16)) < base.Ui32(v69) {
						v92 = v65 | int32(16711680)
						v94 = int32(1)
					} else {
						v72 = int32(4)
						if v69 != 0 {
							v92 = int32(65533)
							v94 = v72
						} else {
							v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))))
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))))
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75<<(uint(int32(2))%32))), 18127264, 4)))
							if v78 == int32(0) {
								v92 = v75<<(uint(int32(8))%32) | v74
								v94 = v72
							} else {
								v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v74<<(uint(int32(1))%32))), 0, 2))))
								v92 = v87
								v94 = v72
							}
						}
					}
				}
			}
		}
		if v64&v31 != 0 {
			break
		} else {
			if v63 != v92 {
				break
			} else {
				v16 = v16 + v62
				v18 = v18 + v94
				continue
			}
			break
		}
		break
	}
	return v63 - v92
}
func F_my_strnncollsp_utf8mb3_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v217 int32
	_ = v217
	v14 = l3 + l4
	v15 = l1 + l2
	v17 = l1
	v19 = l3
	goto L1
L1:
	;
	v29 = int32(32)
	v30 = int32(0)
	v33 = base.B2i32(base.Ui32(v15) <= base.Ui32(v17))
	if base.Ui32(v15) <= base.Ui32(v17) {
		v134 = v29
		v135 = v30
		goto L4
	} else {
		goto L5
	}
L2:
	;
	return v217
L3:
	;
	goto L2
L4:
	;
	if base.Ui32(v14) <= base.Ui32(v19) {
		v201 = v29
		v204 = v30
		goto L25
	} else {
		goto L26
	}
L5:
	;
	v34 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v36 = v34 & int32(255)
	if v34 < int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if base.Ui32(v34) < base.Ui32(int32(-62)) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v94 = v36
	goto L8
L8:
	;
	v96 = int32(1)
	v98 = v17 + int32(4)
	if base.Ui32(v15) < base.Ui32(v98) {
		v134 = v94
		v135 = v96
		goto L4
	} else {
		goto L20
	}
L9:
	;
	v94 = v36 | int32(16711680)
	goto L8
L10:
	;
	v42 = v17 + int32(2)
	if base.Ui32(v15) < base.Ui32(v42) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v34) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if base.Ui32(v15) < base.Ui32(v17+int32(3)) {
		goto L9
	} else {
		goto L15
	}
L13:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	v50 = (v46 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v50) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v134 = v36<<(uint(int32(6))%32)&int32(1984) | v50
	v135 = int32(2)
	goto L4
L15:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v34) {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v65 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if int32(-65) < v65 {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v68 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if int32(-65) < v68 {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	if base.B2i32(base.Ui32(v65) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v34) <= base.Ui32(int32(-32))) != 0 {
		goto L9
	} else {
		goto L19
	}
L19:
	;
	v76 = int32(63)
	v134 = v68&v76 | (v65&v76<<(uint(int32(6))%32) | v34&int32(15)<<(uint(int32(12))%32))
	v135 = int32(3)
	goto L4
L20:
	;
	v101 = v19 + int32(4)
	if base.Ui32(v14) < base.Ui32(v101) {
		v134 = v94
		v135 = v96
		goto L4
	} else {
		goto L21
	}
L21:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v103&int32(-2139062144) != 0 {
		v134 = v94
		v135 = v96
		goto L4
	} else {
		goto L22
	}
L22:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v106&int32(-2139062144) != 0 {
		v134 = v94
		v135 = v96
		goto L4
	} else {
		goto L23
	}
L23:
	;
	if v103 == v106 {
		v17 = v98
		v19 = v101
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v110 = int32(16)
	v113 = int32(-16711936)
	v115 = int32(8)
	v119 = int32(base.Ui32((v106^base.I32_rotr(v106, v110))&v113)>>(uint(v115)%32)) ^ base.I32_rotr(v106, v115)
	v129 = int32(base.Ui32((v103^base.I32_rotr(v103, v110))&v113)>>(uint(v115)%32)) ^ base.I32_rotr(v103, v115)
	v217 = base.B2i32(base.Ui32(v129) < base.Ui32(v119)) - base.B2i32(base.Ui32(v119) < base.Ui32(v129))
	goto L3
L25:
	;
	v205 = v134 - v201
	if v205 != 0 {
		v217 = v205
		goto L3
	} else {
		goto L39
	}
L26:
	;
	v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v142 = v140 & int32(255)
	v143 = int32(1)
	if int32(0) <= v140 {
		v201 = v142
		v204 = v143
		goto L25
	} else {
		goto L27
	}
L27:
	;
	if base.Ui32(v140) < base.Ui32(int32(-62)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v201 = v142 | int32(16711680)
	v204 = v143
	goto L25
L29:
	;
	v149 = v19 + int32(2)
	if base.Ui32(v14) < base.Ui32(v149) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v140) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if base.Ui32(v14) < base.Ui32(v19+int32(3)) {
		goto L28
	} else {
		goto L34
	}
L32:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	v157 = (v153 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v157) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v201 = v142<<(uint(int32(6))%32)&int32(1984) | v157
	v204 = int32(2)
	goto L25
L34:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v140) {
		goto L28
	} else {
		goto L35
	}
L35:
	;
	v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if int32(-65) < v172 {
		goto L28
	} else {
		goto L36
	}
L36:
	;
	v175 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	if int32(-65) < v175 {
		goto L28
	} else {
		goto L37
	}
L37:
	;
	if base.B2i32(base.Ui32(v172) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v140) <= base.Ui32(int32(-32))) != 0 {
		goto L28
	} else {
		goto L38
	}
L38:
	;
	v183 = int32(63)
	v201 = v175&v183 | (v172&v183<<(uint(int32(6))%32) | v140&int32(15)<<(uint(int32(12))%32))
	v204 = int32(3)
	goto L25
L39:
	;
	if base.Ui32(v19) < base.Ui32(v14) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v17 = v17 + v135
	v19 = v19 + v204
	goto L1
L41:
	;
	if v33 == int32(0) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	return int32(0)
}
func F_my_strnncollsp_utf8mb3_general_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v152 int32
	_ = v152
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	goto L1
L1:
	;
	if base.Ui32(v14) < base.Ui32(v12) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	return v214
L3:
	;
	goto L2
L4:
	;
	v120 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v122 = v120 & int32(255)
	if int32(0) <= v120 {
		goto L27
	} else {
		goto L28
	}
L5:
	;
	v24 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v26 = v24 & int32(255)
	if int32(0) <= v24 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v113 = int32(0)
	if base.Ui32(v11) <= base.Ui32(v16) {
		v214 = v113
		goto L3
	} else {
		goto L25
	}
L8:
	;
	if base.Ui32(v16) < base.Ui32(v11) {
		v118 = v108
		v119 = v109
		goto L4
	} else {
		goto L24
	}
L9:
	;
	v29 = int32(1)
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26<<(uint(v29)%32))), 8964432, 2))))
	v108 = v29
	v109 = v32
	goto L8
L10:
	;
	goto L11
L11:
	;
	if base.Ui32(v24) < base.Ui32(int32(-62)) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v108 = int32(1)
	v109 = v26 | int32(16711680)
	goto L8
L13:
	;
	v36 = v14 + int32(2)
	if base.Ui32(v12) < base.Ui32(v36) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v24) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if base.Ui32(v12) < base.Ui32(v14+int32(3)) {
		goto L12
	} else {
		goto L18
	}
L16:
	;
	v40 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if int32(-65) < v40 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24&int32(28))), 18127264, 4)))
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+(v40&int32(63)|v24<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v108 = int32(2)
	v109 = v56
	goto L8
L18:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v24) {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if int32(-65) < v64 {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	v67 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	if int32(-65) < v67 {
		goto L12
	} else {
		goto L21
	}
L21:
	;
	if base.B2i32(base.Ui32(v64) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v24) <= base.Ui32(int32(-32))) != 0 {
		goto L12
	} else {
		goto L22
	}
L22:
	;
	v79 = int32(63)
	v81 = int32(6)
	v83 = v26<<(uint(int32(12))%32)&int32(61440) | v64&v79<<(uint(v81)%32)
	v86 = v83 | v67&v79
	v87 = int32(3)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v83)>>(uint(v81)%32))&int32(1020))), 18127264, 4)))
	if v92 == int32(0) {
		v108 = v87
		v109 = v86
		goto L8
	} else {
		goto L23
	}
L23:
	;
	v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v86&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v108 = v87
	v109 = v100
	goto L8
L24:
	;
	v214 = int32(1)
	goto L3
L25:
	;
	v118 = v113
	v119 = int32(32)
	goto L4
L26:
	;
	if v118 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L27:
	;
	v125 = int32(1)
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122<<(uint(v125)%32))), 8964432, 2))))
	v203 = v128
	v204 = v125
	goto L26
L28:
	;
	goto L29
L29:
	;
	if base.Ui32(v120) < base.Ui32(int32(-62)) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v203 = v122 | int32(16711680)
	v204 = int32(1)
	goto L26
L31:
	;
	v132 = v16 + int32(2)
	if base.Ui32(v11) < base.Ui32(v132) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v120) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	if base.Ui32(v11) < base.Ui32(v16+int32(3)) {
		goto L30
	} else {
		goto L36
	}
L34:
	;
	v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if int32(-65) < v136 {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120&int32(28))), 18127264, 4)))
	v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+(v136&int32(63)|v120<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v203 = v152
	v204 = int32(2)
	goto L26
L36:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v120) {
		goto L30
	} else {
		goto L37
	}
L37:
	;
	v160 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if int32(-65) < v160 {
		goto L30
	} else {
		goto L38
	}
L38:
	;
	v163 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
	if int32(-65) < v163 {
		goto L30
	} else {
		goto L39
	}
L39:
	;
	if base.B2i32(base.Ui32(v160) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v120) <= base.Ui32(int32(-32))) != 0 {
		goto L30
	} else {
		goto L40
	}
L40:
	;
	v175 = int32(63)
	v177 = int32(6)
	v179 = v122<<(uint(int32(12))%32)&int32(61440) | v160&v175<<(uint(v177)%32)
	v182 = v179 | v163&v175
	v183 = int32(3)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v179)>>(uint(v177)%32))&int32(1020))), 18127264, 4)))
	if v188 == int32(0) {
		v203 = v182
		v204 = v183
		goto L26
	} else {
		goto L41
	}
L41:
	;
	v196 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+v182&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v203 = v196
	v204 = v183
	goto L26
L42:
	;
	return int32(-1)
L43:
	;
	goto L44
L44:
	;
	v210 = v119 - v203
	if v210 != 0 {
		v214 = v210
		goto L3
	} else {
		goto L45
	}
L45:
	;
	v14 = v14 + v118
	v16 = v16 + v204
	goto L1
}
