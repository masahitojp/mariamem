package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncollsp_cp932_japanese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v58 int32
	_ = v58
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v113 int32
	_ = v113
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	for {
		v23 = int32(0)
		v24 = int32(8192)
		v27 = base.B2i32(base.Ui32(v12) <= base.Ui32(v14))
		if base.Ui32(v12) <= base.Ui32(v14) {
			v79 = v24
			v81 = v23
		} else {
			v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
			v30 = v28 & int32(255)
			if v28 < int32(0) {
				if base.Ui32(int32(62)) < base.Ui32((v28+int32(95))&int32(255)) {
					if base.Ui32(v12) < base.Ui32(v14+int32(2)) {
						v77 = v30 | int32(65280)
						v79 = v77
						v81 = int32(1)
					} else {
						if base.B2i32(v28 != int32(-128))&base.B2i32(base.Ui32(v28) < base.Ui32(int32(-96))) == int32(0) {
							if base.Ui32(int32(28)) < base.Ui32((v28+int32(32))&int32(255)) {
								v77 = v30 | int32(65280)
								v79 = v77
								v81 = int32(1)
							} else {
								v58 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
								if int32(-3) <= v58 {
									if base.Ui32(int32(62)) < base.Ui32((v58+int32(-64))&int32(255)) {
										v77 = v30 | int32(65280)
										v79 = v77
										v81 = int32(1)
									} else {
										v79 = v58&int32(255) | v30<<(uint(int32(8))%32)
										v81 = int32(2)
									}
								} else {
									v79 = v58&int32(255) | v30<<(uint(int32(8))%32)
									v81 = int32(2)
								}
							}
						} else {
							v58 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
							if int32(-3) <= v58 {
								if base.Ui32(int32(62)) < base.Ui32((v58+int32(-64))&int32(255)) {
									v77 = v30 | int32(65280)
									v79 = v77
									v81 = int32(1)
								} else {
									v79 = v58&int32(255) | v30<<(uint(int32(8))%32)
									v81 = int32(2)
								}
							} else {
								v79 = v58&int32(255) | v30<<(uint(int32(8))%32)
								v81 = int32(2)
							}
						}
					}
				} else {
					v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 13782976, 1))))
					v77 = v39 << (uint(int32(8)) % 32)
					v79 = v77
					v81 = int32(1)
				}
			} else {
				v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 13782976, 1))))
				v77 = v39 << (uint(int32(8)) % 32)
				v79 = v77
				v81 = int32(1)
			}
		}
		v82 = base.B2i32(base.Ui32(v11) <= base.Ui32(v16))
		if base.Ui32(v11) <= base.Ui32(v16) {
			v134 = v23
			v135 = v24
		} else {
			v83 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			v85 = v83 & int32(255)
			if v83 < int32(0) {
				if base.Ui32(int32(62)) < base.Ui32((v83+int32(95))&int32(255)) {
					if base.Ui32(v11) < base.Ui32(v16+int32(2)) {
						v132 = v85 | int32(65280)
						v134 = int32(1)
						v135 = v132
					} else {
						if base.B2i32(v83 != int32(-128))&base.B2i32(base.Ui32(v83) < base.Ui32(int32(-96))) == int32(0) {
							if base.Ui32(int32(28)) < base.Ui32((v83+int32(32))&int32(255)) {
								v132 = v85 | int32(65280)
								v134 = int32(1)
								v135 = v132
							} else {
								v113 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
								if int32(-3) <= v113 {
									if base.Ui32(int32(62)) < base.Ui32((v113+int32(-64))&int32(255)) {
										v132 = v85 | int32(65280)
										v134 = int32(1)
										v135 = v132
									} else {
										v134 = int32(2)
										v135 = v113&int32(255) | v85<<(uint(int32(8))%32)
									}
								} else {
									v134 = int32(2)
									v135 = v113&int32(255) | v85<<(uint(int32(8))%32)
								}
							}
						} else {
							v113 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
							if int32(-3) <= v113 {
								if base.Ui32(int32(62)) < base.Ui32((v113+int32(-64))&int32(255)) {
									v132 = v85 | int32(65280)
									v134 = int32(1)
									v135 = v132
								} else {
									v134 = int32(2)
									v135 = v113&int32(255) | v85<<(uint(int32(8))%32)
								}
							} else {
								v134 = int32(2)
								v135 = v113&int32(255) | v85<<(uint(int32(8))%32)
							}
						}
					}
				} else {
					v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 13782976, 1))))
					v132 = v94 << (uint(int32(8)) % 32)
					v134 = int32(1)
					v135 = v132
				}
			} else {
				v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 13782976, 1))))
				v132 = v94 << (uint(int32(8)) % 32)
				v134 = int32(1)
				v135 = v132
			}
		}
		if v27&v82 != 0 {
			break
		} else {
			if v79 != v135 {
				break
			} else {
				v14 = v14 + v81
				v16 = v134 + v16
				continue
			}
			break
		}
		break
	}
	return v79 - v135
}
func F_my_strnncollsp_cp932_japanese_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v50 int32
	_ = v50
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v113 int32
	_ = v113
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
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
	return v145
L3:
	;
	goto L2
L4:
	;
	v83 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v85 = v83 & int32(255)
	if v83 < int32(0) {
		goto L30
	} else {
		goto L31
	}
L5:
	;
	v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v22 = v20 & int32(255)
	if v20 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	goto L7
L7:
	;
	v77 = int32(0)
	if base.Ui32(v9) <= base.Ui32(v14) {
		v145 = v77
		goto L3
	} else {
		goto L26
	}
L8:
	;
	if base.Ui32(v14) < base.Ui32(v9) {
		v80 = v73
		v82 = v72
		goto L4
	} else {
		goto L25
	}
L9:
	;
	v72 = v69
	v73 = int32(1)
	goto L8
L10:
	;
	if base.Ui32(v10) < base.Ui32(v12+int32(2)) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	if base.Ui32(int32(62)) < base.Ui32((v20+int32(95))&int32(255)) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 13782976, 1))))
	v69 = v31 << (uint(int32(8)) % 32)
	goto L9
L14:
	;
	goto L13
L15:
	;
	v69 = v22 | int32(65280)
	goto L9
L16:
	;
	if base.B2i32(v20 != int32(-128))&base.B2i32(base.Ui32(v20) < base.Ui32(int32(-96))) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if base.Ui32(int32(28)) < base.Ui32((v20+int32(32))&int32(255)) {
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v50 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	if int32(-3) <= v50 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L19
L21:
	;
	if base.Ui32(int32(62)) < base.Ui32((v50+int32(-64))&int32(255)) {
		goto L15
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v72 = v50&int32(255) | v22<<(uint(int32(8))%32)
	v73 = int32(2)
	goto L8
L24:
	;
	goto L23
L25:
	;
	v145 = int32(1)
	goto L3
L26:
	;
	v80 = v77
	v82 = int32(8192)
	goto L4
L27:
	;
	if v80 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L28:
	;
	v134 = v132
	v135 = int32(1)
	goto L27
L29:
	;
	if base.Ui32(v9) < base.Ui32(v14+int32(2)) {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	if base.Ui32(int32(62)) < base.Ui32((v83+int32(95))&int32(255)) {
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 13782976, 1))))
	v132 = v94 << (uint(int32(8)) % 32)
	goto L28
L33:
	;
	goto L32
L34:
	;
	v132 = v85 | int32(65280)
	goto L28
L35:
	;
	if base.B2i32(v83 != int32(-128))&base.B2i32(base.Ui32(v83) < base.Ui32(int32(-96))) == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	if base.Ui32(int32(28)) < base.Ui32((v83+int32(32))&int32(255)) {
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v113 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if int32(-3) <= v113 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L38
L40:
	;
	if base.Ui32(int32(62)) < base.Ui32((v113+int32(-64))&int32(255)) {
		goto L34
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v134 = v113&int32(255) | v85<<(uint(int32(8))%32)
	v135 = int32(2)
	goto L27
L43:
	;
	goto L42
L44:
	;
	return int32(-1)
L45:
	;
	goto L46
L46:
	;
	v140 = v82 - v134
	if v140 != 0 {
		v145 = v140
		goto L3
	} else {
		goto L47
	}
L47:
	;
	v12 = v12 + v80
	v14 = v135 + v14
	goto L1
}
func F_my_strnncollsp_euckr_korean_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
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
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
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
	return v119
L3:
	;
	goto L2
L4:
	;
	v70 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v72 = v70 & int32(255)
	if int32(0) <= v70 {
		goto L25
	} else {
		goto L26
	}
L5:
	;
	v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v22 = v20 & int32(255)
	if int32(0) <= v20 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	goto L7
L7:
	;
	v64 = int32(0)
	if base.Ui32(v9) <= base.Ui32(v14) {
		v119 = v64
		goto L3
	} else {
		goto L22
	}
L8:
	;
	if base.Ui32(v14) < base.Ui32(v9) {
		v68 = v60
		v69 = v59
		goto L4
	} else {
		goto L21
	}
L9:
	;
	v59 = v56
	v60 = int32(1)
	goto L8
L10:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 15158336, 1))))
	v56 = v25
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
	v56 = v22 | int32(65280)
	goto L9
L14:
	;
	if v22 == int32(128) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v22 == int32(255) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	if base.Ui32((v33+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if base.Ui32((v33&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
		goto L13
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v59 = v22<<(uint(int32(8))%32) | v33
	v60 = int32(2)
	goto L8
L20:
	;
	goto L19
L21:
	;
	v119 = int32(1)
	goto L3
L22:
	;
	v68 = v64
	v69 = int32(32)
	goto L4
L23:
	;
	if v68 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L24:
	;
	v109 = v106
	v110 = int32(1)
	goto L23
L25:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 15158336, 1))))
	v106 = v75
	goto L24
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(v9) < base.Ui32(v14+int32(2)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v106 = v72 | int32(65280)
	goto L24
L29:
	;
	if v72 == int32(128) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	if v72 == int32(255) {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if base.Ui32((v83+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	if base.Ui32((v83&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
		goto L28
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v109 = v72<<(uint(int32(8))%32) | v83
	v110 = int32(2)
	goto L23
L35:
	;
	goto L34
L36:
	;
	return int32(-1)
L37:
	;
	goto L38
L38:
	;
	v115 = v69 - v109
	if v115 != 0 {
		v119 = v115
		goto L3
	} else {
		goto L39
	}
L39:
	;
	v12 = v12 + v68
	v14 = v110 + v14
	goto L1
}
func F_my_strnncollsp_gbk_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v36 int32
	_ = v36
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v124 int32
	_ = v124
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	goto L1
L1:
	;
	if base.Ui32(v14) < base.Ui32(v12) {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	return v159
L3:
	;
	goto L2
L4:
	;
	v112 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v114 = v112 & int32(255)
	if v112 < int32(0) {
		goto L28
	} else {
		goto L29
	}
L5:
	;
	if base.Ui32(v16) < base.Ui32(v11) {
		v107 = v98
		v109 = v100
		goto L4
	} else {
		goto L26
	}
L6:
	;
	v24 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v26 = v24 & int32(255)
	if v24 < int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v93 = int32(0)
	if base.Ui32(v11) <= base.Ui32(v16) {
		v159 = v93
		goto L3
	} else {
		goto L25
	}
L9:
	;
	if base.Ui32(v12) < base.Ui32(v14+int32(2)) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v55 = v26
	goto L11
L11:
	;
	v56 = int32(1)
	v58 = v14 + int32(4)
	if base.Ui32(v12) < base.Ui32(v58) {
		v98 = v56
		v100 = v55
		goto L5
	} else {
		goto L20
	}
L12:
	;
	v55 = v26 | int32(65280)
	goto L11
L13:
	;
	if v26 == int32(128) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	if v26 == int32(255) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v36 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if int32(-1) <= v36 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if base.Ui32((v36-int32(127))&int32(255)) < base.Ui32(int32(193)) {
		goto L12
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v98 = int32(2)
	v100 = v36&int32(255) | v26<<(uint(int32(8))%32)
	goto L5
L19:
	;
	goto L18
L20:
	;
	v61 = v16 + int32(4)
	if base.Ui32(v11) < base.Ui32(v61) {
		v98 = v56
		v100 = v55
		goto L5
	} else {
		goto L21
	}
L21:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v63&int32(-2139062144) != 0 {
		v98 = v56
		v100 = v55
		goto L5
	} else {
		goto L22
	}
L22:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v66&int32(-2139062144) != 0 {
		v98 = v56
		v100 = v55
		goto L5
	} else {
		goto L23
	}
L23:
	;
	if v63 == v66 {
		v14 = v58
		v16 = v61
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v70 = int32(16)
	v73 = int32(-16711936)
	v75 = int32(8)
	v79 = int32(base.Ui32((v66^base.I32_rotr(v66, v70))&v73)>>(uint(v75)%32)) ^ base.I32_rotr(v66, v75)
	v89 = int32(base.Ui32((v63^base.I32_rotr(v63, v70))&v73)>>(uint(v75)%32)) ^ base.I32_rotr(v63, v75)
	v159 = base.B2i32(base.Ui32(v89) < base.Ui32(v79)) - base.B2i32(base.Ui32(v79) < base.Ui32(v89))
	goto L3
L25:
	;
	v107 = v93
	v109 = int32(32)
	goto L4
L26:
	;
	return int32(1)
L27:
	;
	if v107 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L28:
	;
	if base.Ui32(v11) < base.Ui32(v16+int32(2)) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v143 = v114
	goto L30
L30:
	;
	v146 = v143
	v147 = int32(1)
	goto L27
L31:
	;
	v143 = v114 | int32(65280)
	goto L30
L32:
	;
	if v114 == int32(128) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	if v114 == int32(255) {
		goto L31
	} else {
		goto L34
	}
L34:
	;
	v124 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if int32(-1) <= v124 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	if base.Ui32((v124-int32(127))&int32(255)) < base.Ui32(int32(193)) {
		goto L31
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v146 = v124&int32(255) | v114<<(uint(int32(8))%32)
	v147 = int32(2)
	goto L27
L38:
	;
	goto L37
L39:
	;
	return int32(-1)
L40:
	;
	goto L41
L41:
	;
	v152 = v109 - v146
	if v152 != 0 {
		v159 = v152
		goto L3
	} else {
		goto L42
	}
L42:
	;
	v14 = v14 + v107
	v16 = v147 + v16
	goto L1
}
func F_my_strnncollsp_nchars_euckr_korean_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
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
		v70 = v27
		v71 = int32(0)
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v125
L6:
	;
	if base.Ui32(v15) <= base.Ui32(v20) {
		v112 = v27
		v114 = int32(0)
		goto L20
	} else {
		goto L21
	}
L7:
	;
	v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v33 = v31 & int32(255)
	if int32(0) <= v31 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v70 = v67
	v71 = int32(1)
	goto L6
L9:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 15158336, 1))))
	v67 = v36
	goto L8
L10:
	;
	goto L11
L11:
	;
	if base.Ui32(v16) < base.Ui32(v18+int32(2)) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v67 = v33 | int32(65280)
	goto L8
L13:
	;
	if v33 == int32(128) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	if v33 == int32(255) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if base.Ui32((v44+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if base.Ui32((v44&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
		goto L12
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v70 = v33<<(uint(int32(8))%32) | v44
	v71 = int32(2)
	goto L6
L19:
	;
	goto L18
L20:
	;
	v115 = v70 - v112
	if v115 != 0 {
		v125 = v115
		goto L34
	} else {
		goto L35
	}
L21:
	;
	v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v76 = v74 & int32(255)
	if int32(0) <= v74 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v112 = v110
	v114 = int32(1)
	goto L20
L23:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 15158336, 1))))
	v110 = v79
	goto L22
L24:
	;
	goto L25
L25:
	;
	if base.Ui32(v15) < base.Ui32(v20+int32(2)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v110 = v76 | int32(65280)
	goto L22
L27:
	;
	if v76 == int32(128) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	if v76 == int32(255) {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if base.Ui32((v87+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	if base.Ui32((v87&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
		goto L26
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v112 = v76<<(uint(int32(8))%32) | v87
	v114 = int32(2)
	goto L20
L33:
	;
	goto L32
L34:
	;
	goto L5
L35:
	;
	v116 = int32(0)
	if v30&base.B2i32(base.Ui32(v15) <= base.Ui32(v20)) != 0 {
		v125 = v116
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v122 = v22 - int32(1)
	if v122 != 0 {
		v18 = v71 + v18
		v20 = v20 + v114
		v22 = v122
		goto L4
	} else {
		goto L37
	}
L37:
	;
	v125 = v116
	goto L34
}
func F_my_strnncollsp_nchars_ucs2_general_mysql500_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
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
		v59 = v31
		v61 = v32
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v97
L6:
	;
	if base.Ui32(v17) <= base.Ui32(v22) {
		v84 = v32
		v86 = v31
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if base.Ui32(v20+int32(2)) <= base.Ui32(v18) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	v41 = int32(2)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36<<(uint(v41)%32))), 18130464, 4)))
	if v47 == int32(0) {
		v59 = v41
		v61 = v36<<(uint(int32(8))%32) | v40
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v59 = int32(1)
	v61 = v36 | int32(16711680)
	goto L6
L11:
	;
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v40<<(uint(int32(1))%32))), 0, 2))))
	v59 = v41
	v61 = v53
	goto L6
L12:
	;
	v88 = v61 - v84
	if v88 != 0 {
		v97 = v88
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if base.Ui32(v22+int32(2)) <= base.Ui32(v17) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	v68 = int32(2)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63<<(uint(v68)%32))), 18130464, 4)))
	if v71 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v84 = v63 | int32(16711680)
	v86 = int32(1)
	goto L12
L17:
	;
	v84 = v63<<(uint(int32(8))%32) | v67
	v86 = v68
	goto L12
L18:
	;
	goto L19
L19:
	;
	v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v67<<(uint(int32(1))%32))), 0, 2))))
	v84 = v80
	v86 = v68
	goto L12
L20:
	;
	goto L5
L21:
	;
	v89 = int32(0)
	if v35&base.B2i32(base.Ui32(v17) <= base.Ui32(v22)) != 0 {
		v97 = v89
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v95 = v24 - int32(1)
	if v95 != 0 {
		v20 = v20 + v59
		v22 = v22 + v86
		v24 = v95
		goto L4
	} else {
		goto L23
	}
L23:
	;
	v97 = v89
	goto L20
}
func F_my_strnncollsp_nchars_utf16le_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v39 int32
	_ = v39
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
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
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
		v79 = v31
		v81 = v32
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v137
L6:
	;
	if base.Ui32(v17) <= base.Ui32(v22) {
		v124 = v32
		v126 = v31
		goto L17
	} else {
		goto L18
	}
L7:
	;
	if base.Ui32(v18) < base.Ui32(v20+int32(2)) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v79 = int32(1)
	v81 = v74 | int32(16711680)
	goto L6
L9:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if v39&int32(248) != int32(216) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v45 = int32(2)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39<<(uint(v45)%32))), 18129440, 4)))
	if v51 == int32(0) {
		v79 = v45
		v81 = v39<<(uint(int32(8))%32) | v44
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
	v79 = v45
	v81 = v57
	goto L6
L14:
	;
	if v39&int32(220) != int32(216) {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))))
	if v65&int32(252) != int32(220) {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v79 = int32(4)
	v81 = int32(65533)
	goto L6
L17:
	;
	v128 = v81 - v124
	if v128 != 0 {
		v137 = v128
		goto L30
	} else {
		goto L31
	}
L18:
	;
	if base.Ui32(v17) < base.Ui32(v22+int32(2)) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v124 = v120 | int32(16711680)
	v126 = int32(1)
	goto L17
L20:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	if v86&int32(248) != int32(216) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v92 = int32(2)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86<<(uint(v92)%32))), 18129440, 4)))
	if v95 == int32(0) {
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
	v124 = v86<<(uint(int32(8))%32) | v91
	v126 = v92
	goto L17
L25:
	;
	goto L26
L26:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v91<<(uint(int32(1))%32))), 0, 2))))
	v124 = v104
	v126 = v92
	goto L17
L27:
	;
	if v86&int32(220) != int32(216) {
		goto L19
	} else {
		goto L28
	}
L28:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 3, 1))))
	if v112&int32(252) != int32(220) {
		goto L19
	} else {
		goto L29
	}
L29:
	;
	v124 = int32(65533)
	v126 = int32(4)
	goto L17
L30:
	;
	goto L5
L31:
	;
	v129 = int32(0)
	if v35&base.B2i32(base.Ui32(v17) <= base.Ui32(v22)) != 0 {
		v137 = v129
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v135 = v24 - int32(1)
	if v135 != 0 {
		v20 = v20 + v79
		v22 = v22 + v126
		v24 = v135
		goto L4
	} else {
		goto L33
	}
L33:
	;
	v137 = v129
	goto L30
}
func F_my_strnncollsp_tis620_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F_my_strnncoll_tis620(m, l4, l1, l2, l3, l4, int32(0))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_my_strnncollsp_utf16_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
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
	return v133
L3:
	;
	goto L2
L4:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v79 = v14 + int32(2)
	if base.Ui32(v9) < base.Ui32(v79) {
		goto L20
	} else {
		goto L21
	}
L5:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v22 = v12 + int32(2)
	if base.Ui32(v10) < base.Ui32(v22) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v71 = int32(0)
	if base.Ui32(v9) <= base.Ui32(v14) {
		v133 = v71
		goto L3
	} else {
		goto L18
	}
L8:
	;
	if base.Ui32(v14) < base.Ui32(v9) {
		v75 = v67
		v76 = v66
		goto L4
	} else {
		goto L17
	}
L9:
	;
	v66 = v20 | int32(16711680)
	v67 = int32(1)
	goto L8
L10:
	;
	if v20&int32(248) != int32(216) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	v66 = v28 | v20<<(uint(int32(8))%32)
	v67 = int32(2)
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
	if v20&int32(220) != int32(216) {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v40&int32(252) != int32(220) {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 1))))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	v66 = v45 | (v20<<(uint(int32(18))%32)|v40<<(uint(int32(8))%32))&int32(787200) | v54<<(uint(int32(10))%32) + int32(65536)
	v67 = int32(4)
	goto L8
L17:
	;
	v133 = int32(1)
	goto L3
L18:
	;
	v75 = v71
	v76 = int32(32)
	goto L4
L19:
	;
	if v75 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L20:
	;
	v123 = v77 | int32(16711680)
	v124 = int32(1)
	goto L19
L21:
	;
	if v77&int32(248) != int32(216) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	v123 = v85 | v77<<(uint(int32(8))%32)
	v124 = int32(2)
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
	if v77&int32(220) != int32(216) {
		goto L20
	} else {
		goto L26
	}
L26:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	if v97&int32(252) != int32(220) {
		goto L20
	} else {
		goto L27
	}
L27:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3, 1))))
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	v123 = v102 | (v77<<(uint(int32(18))%32)|v97<<(uint(int32(8))%32))&int32(787200) | v111<<(uint(int32(10))%32) + int32(65536)
	v124 = int32(4)
	goto L19
L28:
	;
	return int32(-1)
L29:
	;
	goto L30
L30:
	;
	v129 = v76 - v123
	if v129 != 0 {
		v133 = v129
		goto L3
	} else {
		goto L31
	}
L31:
	;
	v12 = v12 + v75
	v14 = v124 + v14
	goto L1
}
func F_my_strnncollsp_utf32_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	for {
		v23 = int32(0)
		v24 = int32(32)
		v27 = base.B2i32(base.Ui32(v12) <= base.Ui32(v14))
		if base.Ui32(v12) <= base.Ui32(v14) {
			v48 = v24
			v50 = v23
		} else {
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
			if base.Ui32(v12) < base.Ui32(v14+int32(4)) {
				v48 = v28 | int32(16711680)
				v50 = int32(1)
			} else {
				if v28 != 0 {
					v48 = v28 | int32(16711680)
					v50 = int32(1)
				} else {
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
					if base.Ui32(int32(16)) < base.Ui32(v32) {
						v48 = v28 | int32(16711680)
						v50 = int32(1)
					} else {
						v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3, 1))))
						v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2, 1))))
						v48 = v35 | (v36<<(uint(int32(8))%32) | v32<<(uint(int32(16))%32))
						v50 = int32(4)
					}
				}
			}
		}
		v51 = base.B2i32(base.Ui32(v11) <= base.Ui32(v16))
		if base.Ui32(v11) <= base.Ui32(v16) {
			v72 = v23
			v73 = v24
		} else {
			v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			if base.Ui32(v11) < base.Ui32(v16+int32(4)) {
				v72 = int32(1)
				v73 = v52 | int32(16711680)
			} else {
				if v52 != 0 {
					v72 = int32(1)
					v73 = v52 | int32(16711680)
				} else {
					v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
					if base.Ui32(int32(16)) < base.Ui32(v56) {
						v72 = int32(1)
						v73 = v52 | int32(16711680)
					} else {
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3, 1))))
						v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 1))))
						v72 = int32(4)
						v73 = v59 | (v60<<(uint(int32(8))%32) | v56<<(uint(int32(16))%32))
					}
				}
			}
		}
		if v27&v51 != 0 {
			break
		} else {
			if v48 != v73 {
				break
			} else {
				v14 = v14 + v50
				v16 = v72 + v16
				continue
			}
			break
		}
		break
	}
	return v48 - v73
}
func F_my_strnncollsp_utf8mb3_general1400_as_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	v16 = l3 + l4
	v17 = l1 + l2
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9102820, 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9102816, 0, 4)))
	v23 = l1
	v25 = l3
	for {
		v37 = int32(32)
		v40 = base.B2i32(base.Ui32(v17) <= base.Ui32(v23))
		if base.Ui32(v17) <= base.Ui32(v23) {
			v138 = v37
			v140 = int32(0)
		} else {
			v41 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
			v43 = v41 & int32(255)
			if int32(0) <= v41 {
				v46 = int32(1)
				if base.Ui32(v21) < base.Ui32(v43) {
					v138 = v43
					v140 = v46
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
					if v48 == int32(0) {
						v138 = v43
						v140 = v46
					} else {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v43<<(uint(int32(3))%32))), 0, 4)))
						v138 = v54
						v140 = v46
					}
				}
			} else {
				if base.Ui32(v41) < base.Ui32(int32(-62)) {
					v138 = v43 | int32(16711680)
					v140 = int32(1)
				} else {
					v58 = v23 + int32(2)
					if base.Ui32(v17) < base.Ui32(v58) {
						v138 = v43 | int32(16711680)
						v140 = int32(1)
					} else {
						if base.Ui32(int32(-33)) < base.Ui32(v41) {
							if base.Ui32(v17) < base.Ui32(v23+int32(3)) {
								v138 = v43 | int32(16711680)
								v140 = int32(1)
							} else {
								if base.Ui32(int32(-17)) < base.Ui32(v41) {
									v138 = v43 | int32(16711680)
									v140 = int32(1)
								} else {
									v92 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
									if int32(-65) < v92 {
										v138 = v43 | int32(16711680)
										v140 = int32(1)
									} else {
										v95 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
										if int32(-65) < v95 {
											v138 = v43 | int32(16711680)
											v140 = int32(1)
										} else {
											if base.B2i32(base.Ui32(v92) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v41) <= base.Ui32(int32(-32))) != 0 {
												v138 = v43 | int32(16711680)
												v140 = int32(1)
											} else {
												v103 = int32(3)
												v104 = int32(63)
												v112 = v92&v104<<(uint(int32(6))%32) | v41&int32(15)<<(uint(int32(12))%32)
												v115 = v112 | v95&v104
												if base.Ui32(v21) < base.Ui32(v115) {
													v138 = v115
													v140 = v103
												} else {
													v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(base.Ui32(v112)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
													if v122 == int32(0) {
														v138 = v115
														v140 = v103
													} else {
														v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v115&int32(255)<<(uint(int32(3))%32))), 0, 4)))
														v138 = v130
														v140 = v103
													}
												}
											}
										}
									}
								}
							}
						} else {
							v62 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
							if int32(-65) < v62 {
								if base.Ui32(v17) < base.Ui32(v23+int32(3)) {
									v138 = v43 | int32(16711680)
									v140 = int32(1)
								} else {
									if base.Ui32(int32(-17)) < base.Ui32(v41) {
										v138 = v43 | int32(16711680)
										v140 = int32(1)
									} else {
										v92 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
										if int32(-65) < v92 {
											v138 = v43 | int32(16711680)
											v140 = int32(1)
										} else {
											v95 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
											if int32(-65) < v95 {
												v138 = v43 | int32(16711680)
												v140 = int32(1)
											} else {
												if base.B2i32(base.Ui32(v92) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v41) <= base.Ui32(int32(-32))) != 0 {
													v138 = v43 | int32(16711680)
													v140 = int32(1)
												} else {
													v103 = int32(3)
													v104 = int32(63)
													v112 = v92&v104<<(uint(int32(6))%32) | v41&int32(15)<<(uint(int32(12))%32)
													v115 = v112 | v95&v104
													if base.Ui32(v21) < base.Ui32(v115) {
														v138 = v115
														v140 = v103
													} else {
														v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(base.Ui32(v112)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
														if v122 == int32(0) {
															v138 = v115
															v140 = v103
														} else {
															v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v115&int32(255)<<(uint(int32(3))%32))), 0, 4)))
															v138 = v130
															v140 = v103
														}
													}
												}
											}
										}
									}
								}
							} else {
								v65 = int32(2)
								v69 = v41 & int32(31)
								v72 = v62&int32(63) | v69<<(uint(int32(6))%32)
								if base.Ui32(v21) < base.Ui32(v72) {
									v138 = v72
									v140 = v65
								} else {
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v69&int32(28))), 0, 4)))
									if v77 == int32(0) {
										v138 = v72
										v140 = v65
									} else {
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v72&int32(255)<<(uint(int32(3))%32))), 0, 4)))
										v138 = v85
										v140 = v65
									}
								}
							}
						}
					}
				}
			}
		}
		v143 = base.B2i32(base.Ui32(v16) <= base.Ui32(v25))
		if base.Ui32(v16) <= base.Ui32(v25) {
			v240 = int32(0)
			v241 = v37
		} else {
			v144 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
			v146 = v144 & int32(255)
			if int32(0) <= v144 {
				v149 = int32(1)
				if base.Ui32(v21) < base.Ui32(v146) {
					v240 = v149
					v241 = v146
				} else {
					v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
					if v151 == int32(0) {
						v240 = v149
						v241 = v146
					} else {
						v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+v146<<(uint(int32(3))%32))), 0, 4)))
						v240 = v149
						v241 = v157
					}
				}
			} else {
				if base.Ui32(v144) < base.Ui32(int32(-62)) {
					v240 = int32(1)
					v241 = v146 | int32(16711680)
				} else {
					v161 = v25 + int32(2)
					if base.Ui32(v16) < base.Ui32(v161) {
						v240 = int32(1)
						v241 = v146 | int32(16711680)
					} else {
						if base.Ui32(int32(-33)) < base.Ui32(v144) {
							if base.Ui32(v16) < base.Ui32(v25+int32(3)) {
								v240 = int32(1)
								v241 = v146 | int32(16711680)
							} else {
								if base.Ui32(int32(-17)) < base.Ui32(v144) {
									v240 = int32(1)
									v241 = v146 | int32(16711680)
								} else {
									v195 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1, 1))))
									if int32(-65) < v195 {
										v240 = int32(1)
										v241 = v146 | int32(16711680)
									} else {
										v198 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
										if int32(-65) < v198 {
											v240 = int32(1)
											v241 = v146 | int32(16711680)
										} else {
											if base.B2i32(base.Ui32(v195) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v144) <= base.Ui32(int32(-32))) != 0 {
												v240 = int32(1)
												v241 = v146 | int32(16711680)
											} else {
												v206 = int32(3)
												v207 = int32(63)
												v215 = v195&v207<<(uint(int32(6))%32) | v144&int32(15)<<(uint(int32(12))%32)
												v218 = v215 | v198&v207
												if base.Ui32(v21) < base.Ui32(v218) {
													v240 = v206
													v241 = v218
												} else {
													v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(base.Ui32(v215)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
													if v225 == int32(0) {
														v240 = v206
														v241 = v218
													} else {
														v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+v218&int32(255)<<(uint(int32(3))%32))), 0, 4)))
														v240 = v206
														v241 = v233
													}
												}
											}
										}
									}
								}
							}
						} else {
							v165 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1, 1))))
							if int32(-65) < v165 {
								if base.Ui32(v16) < base.Ui32(v25+int32(3)) {
									v240 = int32(1)
									v241 = v146 | int32(16711680)
								} else {
									if base.Ui32(int32(-17)) < base.Ui32(v144) {
										v240 = int32(1)
										v241 = v146 | int32(16711680)
									} else {
										v195 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1, 1))))
										if int32(-65) < v195 {
											v240 = int32(1)
											v241 = v146 | int32(16711680)
										} else {
											v198 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
											if int32(-65) < v198 {
												v240 = int32(1)
												v241 = v146 | int32(16711680)
											} else {
												if base.B2i32(base.Ui32(v195) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v144) <= base.Ui32(int32(-32))) != 0 {
													v240 = int32(1)
													v241 = v146 | int32(16711680)
												} else {
													v206 = int32(3)
													v207 = int32(63)
													v215 = v195&v207<<(uint(int32(6))%32) | v144&int32(15)<<(uint(int32(12))%32)
													v218 = v215 | v198&v207
													if base.Ui32(v21) < base.Ui32(v218) {
														v240 = v206
														v241 = v218
													} else {
														v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(base.Ui32(v215)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
														if v225 == int32(0) {
															v240 = v206
															v241 = v218
														} else {
															v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+v218&int32(255)<<(uint(int32(3))%32))), 0, 4)))
															v240 = v206
															v241 = v233
														}
													}
												}
											}
										}
									}
								}
							} else {
								v168 = int32(2)
								v172 = v144 & int32(31)
								v175 = v165&int32(63) | v172<<(uint(int32(6))%32)
								if base.Ui32(v21) < base.Ui32(v175) {
									v240 = v168
									v241 = v175
								} else {
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v172&int32(28))), 0, 4)))
									if v180 == int32(0) {
										v240 = v168
										v241 = v175
									} else {
										v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v175&int32(255)<<(uint(int32(3))%32))), 0, 4)))
										v240 = v168
										v241 = v188
									}
								}
							}
						}
					}
				}
			}
		}
		if v143&v40 != 0 {
			break
		} else {
			if v138 != v241 {
				break
			} else {
				v23 = v23 + v140
				v25 = v240 + v25
				continue
			}
			break
		}
		break
	}
	return v138 - v241
}
