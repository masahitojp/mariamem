package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ASN1_BIT_STRING_new(m *base.Module) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7, v7__h uint64
	_, _ = v7, v7__h
	v3 = F_wolfSSL_Malloc(m, int32(16))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			v7, v7__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v3, int32(0), v7, v7__h)
		} else {
		}
		return v3
	}
}
func F_wolfSSL_ASN1_INTEGER_cmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	v6 = int32(-1)
	if l0 == int32(0) {
		v61 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v61
L2:
	;
	if l1 == int32(0) {
		v61 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	if v12 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v24 != v25 {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	if v11&int32(255) != 0 {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	if v11&int32(255) == int32(0) {
		goto L4
	} else {
		goto L9
	}
L8:
	;
	return int32(-2)
L9:
	;
	return int32(1)
L10:
	;
	if v12 != 0 {
		goto L23
	} else {
		goto L24
	}
L11:
	;
	v57 = v24 - v25
	goto L10
L12:
	;
	goto L13
L13:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v30 = int32(0)
	if v24 == v30 {
		v54 = v30
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v57 = v54
	goto L10
L15:
	;
	goto L14
L16:
	;
	v35 = v28
	v36 = v29
	v37 = v24
	goto L17
L17:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	if v41 == v42 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v54 = v41 - v42
	goto L15
L19:
	;
	v44 = int32(1)
	v49 = v37 - v44
	if v49 != 0 {
		v35 = v35 + v44
		v36 = v36 + v44
		v37 = v49
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	goto L18
L22:
	;
	v54 = v30
	goto L15
L23:
	;
	v59 = int32(0) - v57
	goto L25
L24:
	;
	v59 = v57
	goto L25
L25:
	;
	v61 = v59
	goto L1
}
func F_wolfSSL_ASN1_INTEGER_set(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v34, v34__h uint64
	_, _ = v34, v34__h
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l0 == v3 {
		m.G0 = v9 + int32(16)
		return base.B2i32(l0 != int32(0))
	} else {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
		if v13&int32(1) == int32(0) {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 8))) = int64(0)
			v34, v34__h = 0x0, 0x0
			v35 = int32(0)
			base.Simd_p_v128_store(m, l0, v35, v34, v34__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(2)
			if l1 < v35 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(258)
				v43 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v43)
				v47 = int32(0) - l1
			} else {
				v47 = l1
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v47)
			v51 = int32(base.Ui32(v47) >> (uint(int32(8)) % 32))
			if v51 == int32(0) {
				v70 = int32(1)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 13, 1))) = uint8(v51)
				v57 = int32(base.Ui32(v47) >> (uint(int32(16)) % 32))
				if v57 == int32(0) {
					v70 = int32(2)
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v57)
					v63 = int32(base.Ui32(v47) >> (uint(int32(24)) % 32))
					if v63 == int32(0) {
						v70 = int32(3)
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v63)
						v70 = int32(4)
					}
				}
			}
			if l1 < int32(0) {
				v84 = int32(0)
				v85 = v3
			} else {
				v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v9+int32(11))), 0, 1))))
				v84 = int32(base.Ui32(v77) >> (uint(int32(7)) % 32))
				v85 = base.B2i32(base.I32_extend8_s(v77) < int32(0))
			}
			v86 = int32(2)
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))) = uint8(v86)
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v91 = v70 + v84
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1, 1))) = uint8(v91)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v91 + v86
			if v85 != 0 {
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v98 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))) = uint8(v98)
				v101 = int32(3)
			} else {
				v101 = v86
			}
			v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v106 = v9 + int32(12) + v70
			v107 = int32(1)
			v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-v107)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v101)), 0, 1))) = uint8(v109)
			if v70 == v107 {
			} else {
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v115 = int32(2)
				v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-v115)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v101)), 1, 1))) = uint8(v117)
				if v70 == v115 {
				} else {
					v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v123 = int32(3)
					v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-v123)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v101)), 2, 1))) = uint8(v125)
					if v70 == v123 {
					} else {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-int32(4))), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v101)), 3, 1))) = uint8(v133)
					}
				}
			}
			m.G0 = v9 + int32(16)
			return base.B2i32(l0 != int32(0))
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(20)
			v21 = v13 & int32(254)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v21)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l0
			if v23 == int32(0) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 8))) = int64(0)
				v34, v34__h = 0x0, 0x0
				v35 = int32(0)
				base.Simd_p_v128_store(m, l0, v35, v34, v34__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(2)
				if l1 < v35 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(258)
					v43 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v43)
					v47 = int32(0) - l1
				} else {
					v47 = l1
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v47)
				v51 = int32(base.Ui32(v47) >> (uint(int32(8)) % 32))
				if v51 == int32(0) {
					v70 = int32(1)
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 13, 1))) = uint8(v51)
					v57 = int32(base.Ui32(v47) >> (uint(int32(16)) % 32))
					if v57 == int32(0) {
						v70 = int32(2)
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v57)
						v63 = int32(base.Ui32(v47) >> (uint(int32(24)) % 32))
						if v63 == int32(0) {
							v70 = int32(3)
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v63)
							v70 = int32(4)
						}
					}
				}
				if l1 < int32(0) {
					v84 = int32(0)
					v85 = v3
				} else {
					v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v9+int32(11))), 0, 1))))
					v84 = int32(base.Ui32(v77) >> (uint(int32(7)) % 32))
					v85 = base.B2i32(base.I32_extend8_s(v77) < int32(0))
				}
				v86 = int32(2)
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))) = uint8(v86)
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v91 = v70 + v84
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1, 1))) = uint8(v91)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v91 + v86
				if v85 != 0 {
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v98 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))) = uint8(v98)
					v101 = int32(3)
				} else {
					v101 = v86
				}
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v106 = v9 + int32(12) + v70
				v107 = int32(1)
				v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-v107)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v101)), 0, 1))) = uint8(v109)
				if v70 == v107 {
				} else {
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v115 = int32(2)
					v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-v115)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v101)), 1, 1))) = uint8(v117)
					if v70 == v115 {
					} else {
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v123 = int32(3)
						v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-v123)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v101)), 2, 1))) = uint8(v125)
						if v70 == v123 {
						} else {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-int32(4))), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v101)), 3, 1))) = uint8(v133)
						}
					}
				}
				m.G0 = v9 + int32(16)
				return base.B2i32(l0 != int32(0))
			} else {
				F_wolfSSL_Free(m, v23)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 8))) = int64(0)
					v34, v34__h = 0x0, 0x0
					v35 = int32(0)
					base.Simd_p_v128_store(m, l0, v35, v34, v34__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(2)
					if l1 < v35 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(258)
						v43 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v43)
						v47 = int32(0) - l1
					} else {
						v47 = l1
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v47)
					v51 = int32(base.Ui32(v47) >> (uint(int32(8)) % 32))
					if v51 == int32(0) {
						v70 = int32(1)
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 13, 1))) = uint8(v51)
						v57 = int32(base.Ui32(v47) >> (uint(int32(16)) % 32))
						if v57 == int32(0) {
							v70 = int32(2)
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v57)
							v63 = int32(base.Ui32(v47) >> (uint(int32(24)) % 32))
							if v63 == int32(0) {
								v70 = int32(3)
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v63)
								v70 = int32(4)
							}
						}
					}
					if l1 < int32(0) {
						v84 = int32(0)
						v85 = v3
					} else {
						v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v9+int32(11))), 0, 1))))
						v84 = int32(base.Ui32(v77) >> (uint(int32(7)) % 32))
						v85 = base.B2i32(base.I32_extend8_s(v77) < int32(0))
					}
					v86 = int32(2)
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))) = uint8(v86)
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v91 = v70 + v84
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1, 1))) = uint8(v91)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v91 + v86
					if v85 != 0 {
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v98 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 2, 1))) = uint8(v98)
						v101 = int32(3)
					} else {
						v101 = v86
					}
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v106 = v9 + int32(12) + v70
					v107 = int32(1)
					v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-v107)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v101)), 0, 1))) = uint8(v109)
					if v70 == v107 {
					} else {
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v115 = int32(2)
						v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-v115)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v101)), 1, 1))) = uint8(v117)
						if v70 == v115 {
						} else {
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v123 = int32(3)
							v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-v123)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v101)), 2, 1))) = uint8(v125)
							if v70 == v123 {
							} else {
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-int32(4))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v101)), 3, 1))) = uint8(v133)
							}
						}
					}
					m.G0 = v9 + int32(16)
					return base.B2i32(l0 != int32(0))
				}
			}
		}
	}
}
func F_wolfSSL_ASN1_TYPE_free(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	if l0 != 0 {
		F_wolfssl_asn1_type_free_value(m, l0)
		v3 = m.ExcPending
		if v3 != 0 {
			return
		} else {
			F_wolfSSL_Free(m, l0)
			v5 = m.ExcPending
			if v5 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}
func F_wolfSSL_ASN1_TYPE_set(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	if l0 == int32(0) {
		return
	} else {
		if base.Ui32(int32(28)) < base.Ui32(l1) {
			return
		} else {
			if int32(1)<<(uint(l1)%32)&int32(299438192) == int32(0) {
				return
			} else {
				F_wolfssl_asn1_type_free_value(m, l0)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
					return
				}
			}
		}
	}
}
