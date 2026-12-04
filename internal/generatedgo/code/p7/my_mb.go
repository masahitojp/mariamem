package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_copy_fix_mb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v108 int32
	_ = v108
	if base.Ui32(l4) < base.Ui32(l2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = l4
	goto L3
L2:
	;
	v14 = l2
	goto L3
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l3, l3+v14, l5, l6)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v23 = v22 - l3
	if v23 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	if v29 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	if v23 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	base.MemoryCopy(m, l1, l3, v23)
	goto L6
L9:
	;
	v30 = l3 + v23
	v31 = l1 + v23
	if l5 == v18 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v108 = v23
	goto L11
L11:
	;
	return v108
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v88
	v108 = v23 - v31 + v83
	goto L11
L13:
	;
	v83 = v31
	v88 = v30
	goto L12
L14:
	;
	goto L15
L15:
	;
	v33 = l3 + l4
	v34 = l1 + l2
	v38 = v31
	v40 = v18 - l5
	v43 = v30
	goto L16
L16:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 88, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32, int32, int32) int32)(m, l0, v43, v33)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L4
	} else {
		goto L19
	}
L17:
	;
	v83 = v75
	v88 = v78
	goto L12
L18:
	;
	v78 = v76 + v43
	v80 = v40 + int32(1)
	if v80 != 0 {
		v38 = v75
		v40 = v80
		v43 = v78
		goto L16
	} else {
		goto L36
	}
L19:
	;
	if int32(0) < v50 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v54 = v38 + v50
	if base.Ui32(v34) < base.Ui32(v54) {
		v83 = v38
		v88 = v43
		goto L12
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if v50 != 0 {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	if v50 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v75 = v54
	v76 = v50
	goto L18
L25:
	;
	goto L26
L26:
	;
	base.MemoryCopy(m, v38, v43, v50)
	v75 = v54
	v76 = v50
	goto L18
L27:
	;
	v61 = base.B2i32(base.Ui32(v33) <= base.Ui32(v43))
	goto L29
L28:
	;
	v61 = int32(0)
	goto L29
L29:
	;
	if v61 != 0 {
		v83 = v38
		v88 = v43
		goto L12
	} else {
		goto L30
	}
L30:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	if v62 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v43
	goto L33
L32:
	;
	goto L33
L33:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 4)))
	v69 = m.T0[v68].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(63), v38, v34)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L4
	} else {
		goto L34
	}
L34:
	;
	if v69 <= int32(0) {
		v83 = v38
		v88 = v43
		goto L12
	} else {
		goto L35
	}
L35:
	;
	v75 = v38 + v69
	v76 = int32(1)
	goto L18
L36:
	;
	goto L17
}
func F_my_mb_ctype_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	if base.Ui32(l3) <= base.Ui32(l2) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
		return int32(-101)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v11)), 1, 1))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v13
		return int32(1)
	}
}
func F_my_mb_ctype_mb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v9+int32(12), l2, l3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 <= int32(0) {
			v38 = v5
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			if base.Ui32(int32(65535)) < base.Ui32(v21) {
				v38 = v5
			} else {
				v29 = int32(base.Ui32(v21)>>(uint(int32(5))%32))&int32(134217720) + int32(13659824)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
				if v30 != 0 {
					v34 = v30 + v21&int32(255)
				} else {
					v34 = v29
				}
				v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
				v38 = v35
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v38
		m.G0 = v9 + int32(16)
		return v15
	}
}
func F_my_mb_wc_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v93 int32
	_ = v93
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	v5 = int32(0)
	if base.Ui32(l3) <= base.Ui32(l2) {
		v128 = int32(-101)
	} else {
		v11 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v13 = v11 & int32(255)
		if int32(0) <= v11 {
			v113 = v13
			v115 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v113
			v120 = v115
			v128 = v120
		} else {
			if base.Ui32(v11) < base.Ui32(int32(-62)) {
				v120 = v5
				v128 = v120
			} else {
				if base.Ui32(v11) <= base.Ui32(int32(-33)) {
					if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
						v128 = int32(-102)
					} else {
						v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
						v29 = (v25 ^ int32(-128)) & int32(255)
						if base.Ui32(int32(63)) < base.Ui32(v29) {
							v120 = v5
						} else {
							v113 = v13<<(uint(int32(6))%32)&int32(1984) | v29
							v115 = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v113
							v120 = v115
						}
						v128 = v120
					}
				} else {
					if base.Ui32(v11) <= base.Ui32(int32(-17)) {
						if base.Ui32(l3) < base.Ui32(l2+int32(3)) {
							v128 = int32(-103)
						} else {
							v44 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
							if int32(-65) < v44 {
								v120 = v5
							} else {
								v47 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
								if int32(-65) < v47 {
									v120 = v5
								} else {
									if base.B2i32(v11 == int32(-32))&base.B2i32(base.Ui32(v44) < base.Ui32(int32(-96))) != 0 {
										v120 = v5
									} else {
										v55 = int32(63)
										v113 = v47&v55 | (v13<<(uint(int32(12))%32)&int32(61440) | v44&v55<<(uint(int32(6))%32))
										v115 = int32(3)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v113
										v120 = v115
									}
								}
							}
							v128 = v120
						}
					} else {
						if base.Ui32(int32(-12)) < base.Ui32(v11) {
							v120 = v5
							v128 = v120
						} else {
							if base.Ui32(l3) < base.Ui32(l2+int32(4)) {
								v128 = int32(-104)
							} else {
								v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
								if int32(-65) < v74 {
									v120 = v5
								} else {
									v77 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
									if int32(-65) < v77 {
										v120 = v5
									} else {
										v80 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
										if int32(-65) < v80 {
											v120 = v5
										} else {
											if base.B2i32(v11 == int32(-16))&base.B2i32(base.Ui32(v74) < base.Ui32(int32(-112))) != 0 {
												v120 = v5
											} else {
												if base.B2i32(v11 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v74)) != 0 {
													v120 = v5
												} else {
													v93 = int32(63)
													v113 = v80&v93 | (v13<<(uint(int32(18))%32)&int32(1835008) | v74&v93<<(uint(int32(12))%32) | v77&v93<<(uint(int32(6))%32))
													v115 = int32(4)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v113
													v120 = v115
												}
											}
										}
									}
								}
								v128 = v120
							}
						}
					}
				}
			}
		}
	}
	return v128
}
