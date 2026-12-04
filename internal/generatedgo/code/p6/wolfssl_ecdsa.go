package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ECDSA_SIG_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	v5 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = int32(0)
			v12 = F_wolfSSL_Malloc(m, int32(2068))
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				if v12 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(0)
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
					if v72 == int32(0) {
						F_wolfSSL_Free(m, v5)
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							return int32(0)
						} else {
							return int32(0)
						}
					} else {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
						F_wolfSSL_Free(m, v72)
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							return int32(0)
						} else {
							F_wolfSSL_Free(m, v5)
							mBase = m.M
							v81 = m.ExcPending
							if v81 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						}
					}
				} else {
					v18 = int32(0)
					base.MemoryFill(m, v12, v18, int32(2068))
					v22 = v12 + int32(8)
					if v22 == v18 {
					} else {
						v26 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v26)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v26
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v26)
						v32 = int32(513)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))) = uint16(v32)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v22
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v12
					v39 = F_wolfSSL_Malloc(m, int32(2068))
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						if v39 != 0 {
							v41 = int32(0)
							base.MemoryFill(m, v39, v41, int32(2068))
							v45 = v39 + int32(8)
							if v45 == v41 {
							} else {
								v49 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 2))) = uint16(v49)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4))) = v49
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 1))) = uint8(v49)
								v55 = int32(513)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 2, 2))) = uint16(v55)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))) = v45
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v39
							return v5
						} else {
							v62 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v62
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
							if v64 == v62 {
								F_wolfSSL_Free(m, v5)
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
								F_wolfSSL_Free(m, v64)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
									if v72 == int32(0) {
										F_wolfSSL_Free(m, v5)
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
										F_wolfSSL_Free(m, v72)
										mBase = m.M
										v77 = m.ExcPending
										if v77 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v5)
											mBase = m.M
											v81 = m.ExcPending
											if v81 != 0 {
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
		} else {
			return int32(0)
		}
	}
}
func F_wolfSSL_ECDSA_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v134 int32
	_ = v134
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(2064)
	m.G0 = v7
	if l0 == v2 {
		v134 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v7 + int32(2064)
	return v134
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v11 == int32(0) {
		v134 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v14 < int32(0) {
		v134 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if v7 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v29 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v29 = int32(-98)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v20 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v20
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v20)
	v26 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 2))) = uint16(v26)
	v29 = v20
	goto L5
L9:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32*int32(52)+int32(18537440))), 24, 4)))
	v39 = F_sp_read_radix(m, v7, v37, int32(16))
	mBase = m.M
	if v39 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v121 = v29
	goto L11
L11:
	;
	if v121 <= int32(0) {
		v134 = v2
		goto L1
	} else {
		goto L43
	}
L12:
	;
	if v7 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v100 = v39
	goto L14
L14:
	;
	if v7 != 0 {
		goto L37
	} else {
		goto L38
	}
L15:
	;
	v100 = v99
	goto L14
L16:
	;
	v99 = int32(0)
	goto L15
L17:
	;
	goto L18
L18:
	;
	v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
	if v48 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v99 = int32(0)
	goto L15
L20:
	;
	goto L21
L21:
	;
	v61 = v48<<(uint(int32(2))%32) + v7 + int32(4)
	v63 = v48 << (uint(int32(5)) % 32)
	v64 = v48 + int32(1)
	goto L23
L22:
	;
	if base.Ui32(v65) <= base.Ui32(int32(65535)) {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v65 != 0 {
		goto L22
	} else {
		goto L25
	}
L24:
	;
	v99 = int32(0)
	goto L15
L25:
	;
	v71 = v64 - int32(1)
	if int32(2) <= v71 {
		v61 = v61 - int32(4)
		v63 = v63 - int32(32)
		v64 = v71
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v99 = v63 - base.I32_clz(v65)
	goto L15
L28:
	;
	goto L29
L29:
	;
	if int32(0) <= v65 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v82 = v65
	v83 = v63
	goto L33
L31:
	;
	v93 = v63
	goto L32
L32:
	;
	v99 = v93
	goto L15
L33:
	;
	v85 = int32(1)
	v86 = v83 - v85
	v88 = v82 << (uint(v85) % 32)
	if int32(0) <= v88 {
		v82 = v88
		v83 = v86
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v93 = v86
	goto L32
L35:
	;
	goto L34
L36:
	;
	v121 = v100
	goto L11
L37:
	;
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
	if v102 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	v114 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v114)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v114
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v114)
	goto L39
L41:
	;
	v106 = v102 << (uint(int32(2)) % 32)
	if v106 == int32(0) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	base.MemoryFill(m, v7+int32(8), int32(0), v106)
	goto L40
L43:
	;
	v134 = int32(base.Ui32(v121+int32(7))>>(uint(int32(2))%32))&int32(536870910) + int32(9)
	goto L1
}
func F_wolfSSL_ECDSA_verify(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	v7 = int32(0)
	v8 = m.G0
	v9 = int32(16)
	v10 = v8 - v9
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v7
	if base.Ui32(int32(48)) < base.Ui32(l2-v9) {
		v33 = v7
		m.G0 = v10 + int32(16)
		return v33
	} else {
		if l5 == int32(0) {
			v33 = v7
			m.G0 = v10 + int32(16)
			return v33
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
			v23 = F_wc_ecc_verify_hash(m, l3, l4, l1, l2, v10+int32(12), v22)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				v33 = base.B2i32(v23 == int32(0)) & base.B2i32(v29 == int32(1))
				m.G0 = v10 + int32(16)
				return v33
			}
		}
	}
}
