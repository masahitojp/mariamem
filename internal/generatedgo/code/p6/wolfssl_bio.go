package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BIO_ctrl_pending(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	v2 = int32(0)
	if l0 == v2 {
		v81 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v81
L2:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v7 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if base.Ui32(int32(1)) < base.Ui32((v26-int32(7))&int32(255)) {
		v48 = l0
		v50 = v26
		goto L11
	} else {
		goto L12
	}
L4:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 276, 4)))
	if v10 == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v14 = int32(0)
	v16 = m.T0[v10].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(10), v14, v14)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	v20 = int32(0)
	if v20 < v16 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v23 = v16
	goto L10
L9:
	;
	v23 = v20
	goto L10
L10:
	;
	return v23
L11:
	;
	switch v50&int32(255) - int32(3) {
	case 0:
		goto L20
	case 1:
		goto L19
	case 2:
		goto L18
	default:
		v81 = v2
		goto L1
	}
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v33 == int32(0) {
		v48 = l0
		v50 = v26
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v37 = v33
	goto L14
L14:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 1))))
	if base.Ui32((v40-int32(7))&int32(255)) <= base.Ui32(int32(1)) {
		v48 = v37
		v50 = v40
		goto L11
	} else {
		goto L16
	}
L15:
	;
	v48 = v37
	v50 = v40
	goto L11
L16:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	if v47 != 0 {
		v37 = v47
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4)))
	if v65 == int32(0) {
		v81 = v2
		goto L1
	} else {
		goto L22
	}
L19:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 48, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 60, 4)))
	return v61 - v62
L20:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 24, 4)))
	if v56 == int32(0) {
		v81 = v2
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 316, 4)))
	return v59
L22:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 60, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 56, 4)))
	if v69 <= int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v81 = v69 - v68
	goto L1
L24:
	;
	if v68 < v69 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 48, 4)))
	return v73 + (v69 - v68)
}
func F_wolfSSL_BIO_f_buffer(m *base.Module) int32 {
	return int32(18530004)
}
func F_wolfSSL_BIO_free(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	if l0 == int32(0) {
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
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v10 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v147
L5:
	;
	v11 = int32(1)
	v12 = int32(0)
	v16 = m.T0[v10].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, v11, v12, v12, v12, v11)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v23 = int32(1)
	v25 = l0 + int32(104)
	v28 = base.AtomicRmwSub32(m, v25, int32(0), v23)
	if v28 != v23 {
		v147 = v23
		goto L4
	} else {
		goto L11
	}
L8:
	;
	return int32(0)
L9:
	;
	if v16 <= int32(0) {
		v147 = v16
		goto L4
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	v31 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v33 == v31 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v42 != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 284, 4)))
	if v36 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v39 = m.T0[v36].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	goto L12
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = int32(0)
	goto L18
L17:
	;
	goto L18
L18:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v45 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	F_wolfSSL_Free(m, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L8
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
	if v48&int32(2) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L21
L23:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v75 != int32(6) {
		goto L32
	} else {
		goto L33
	}
L24:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v53 == int32(3) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v70 == int32(-1) {
		goto L23
	} else {
		goto L31
	}
L26:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v56 == int32(0) {
		goto L23
	} else {
		goto L29
	}
L27:
	;
	v65 = v53
	goto L28
L28:
	;
	switch v65&int32(255) - int32(2) {
	case 0, 7:
		goto L25
	default:
		goto L23
	}
L29:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 120, 4)))
	F_FreeSSL(m, v56, v60)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L8
	} else {
		goto L30
	}
L30:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	v65 = v63
	goto L28
L31:
	;
	v73 = F___wrap_close(m, v70)
	mBase = m.M
	goto L23
L32:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
	if v91&int32(2) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L33:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
	if v78&int32(2) == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v83 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v84 = F_fclose(m, v83)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L8
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v86 == int32(-1) {
		goto L32
	} else {
		goto L39
	}
L38:
	;
	goto L32
L39:
	;
	v89 = F___wrap_close(m, v86)
	mBase = m.M
	goto L32
L40:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v133 != int32(8) {
		goto L57
	} else {
		goto L58
	}
L41:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v96 != int32(4) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v118 != 0 {
		goto L52
	} else {
		goto L53
	}
L43:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v113 == int32(0) {
		goto L40
	} else {
		goto L51
	}
L44:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v99 == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v102 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	if v103 == v99 {
		v117 = v102
		v118 = v103
		goto L42
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	F_wolfSSL_Free(m, v99)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L8
	} else {
		goto L50
	}
L49:
	;
	goto L48
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
	goto L43
L51:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v117 = v113
	v118 = v116
	goto L42
L52:
	;
	F_wolfSSL_Free(m, v118)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L8
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 8))) = int64(0)
	F_wolfSSL_Free(m, v117)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L8
	} else {
		goto L56
	}
L55:
	;
	goto L54
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	goto L40
L57:
	;
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L8
	} else {
		goto L62
	}
L58:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v136 == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v139 = F_wolfSSL_EVP_MD_CTX_cleanup(m, v136)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L8
	} else {
		goto L60
	}
L60:
	;
	F_wolfSSL_Free(m, v136)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L8
	} else {
		goto L61
	}
L61:
	;
	goto L57
L62:
	;
	v147 = v23
	goto L4
}
func F_wolfSSL_BIO_make_bio_pair(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = int32(0)
	if l0 == v3 {
		v37 = v3
		return v37
	} else {
		if l1 == int32(0) {
			v37 = v3
			return v37
		} else {
			v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
			if v8 != int32(5) {
				v37 = v3
				return v37
			} else {
				v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 1))))
				if v11 != int32(5) {
					v37 = v3
					return v37
				} else {
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v14 != 0 {
						v37 = v3
						return v37
					} else {
						v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						if v15 != 0 {
							v37 = v3
							return v37
						} else {
							v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							if v16 == int32(0) {
								v20 = F_wolfSSL_BIO_set_write_buf_size(m, l0, int32(17000))
								mBase = m.M
								v23 = m.ExcPending
								if v23 != 0 {
									return int32(0)
								} else {
									if v20 == int32(0) {
										v37 = v3
										return v37
									} else {
										v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
										if v26 == int32(0) {
											v30 = F_wolfSSL_BIO_set_write_buf_size(m, l1, int32(17000))
											mBase = m.M
											v31 = m.ExcPending
											if v31 != 0 {
												return int32(0)
											} else {
												if v30 == int32(0) {
													v37 = v3
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l1
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l0
													v37 = int32(1)
												}
												return v37
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l0
											v37 = int32(1)
											return v37
										}
									}
								}
							} else {
								v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
								if v26 == int32(0) {
									v30 = F_wolfSSL_BIO_set_write_buf_size(m, l1, int32(17000))
									mBase = m.M
									v31 = m.ExcPending
									if v31 != 0 {
										return int32(0)
									} else {
										if v30 == int32(0) {
											v37 = v3
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l0
											v37 = int32(1)
										}
										return v37
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l0
									v37 = int32(1)
									return v37
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_BIO_meth_set_ctrl(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_BIO_meth_set_destroy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_BIO_nwrite(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int64
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	v4 = int32(0)
	if l0 == v4 {
		v76 = v4
		return v76
	} else {
		if l1 == int32(0) {
			v76 = v4
			return v76
		} else {
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
			if v13 != int32(5) {
				v76 = v4
				return v76
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v16 == int32(0) {
					return int32(-2)
				} else {
					if l2 == int32(0) {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v23 + v24
						return int32(0)
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						if v30 < v29 {
							v50 = v30
							v52 = v29 - v30
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v54 + v50
							if l2 < v52 {
								v58 = l2
							} else {
								v58 = v52
							}
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
							v60 = v58 + v59
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v60
							v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v62 + base.I64_extend_i32_u(v58)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							if v60 != v66 {
								v76 = v58
							} else {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
								if v68 <= int32(0) {
									v76 = v58
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
									v76 = v58
								}
							}
						} else {
							v33 = int32(-1)
							if base.B2i32(v29 == v30)&base.B2i32(int32(0) < v29) != 0 {
								v76 = v33
							} else {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
								v39 = v38 - v30
								if int32(0) < v39 {
									v50 = v30
									v52 = v39
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v54 + v50
									if l2 < v52 {
										v58 = l2
									} else {
										v58 = v52
									}
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
									v60 = v58 + v59
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v60
									v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v62 + base.I64_extend_i32_u(v58)
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
									if v60 != v66 {
										v76 = v58
									} else {
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
										if v68 <= int32(0) {
											v76 = v58
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
											v76 = v58
										}
									}
								} else {
									if v29 == int32(0) {
										v76 = v33
									} else {
										v44 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v44
										if v44 < v29 {
											v49 = v29
										} else {
											v49 = v38
										}
										v50 = v44
										v52 = v49
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v54 + v50
										if l2 < v52 {
											v58 = l2
										} else {
											v58 = v52
										}
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
										v60 = v58 + v59
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v60
										v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v62 + base.I64_extend_i32_u(v58)
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
										if v60 != v66 {
											v76 = v58
										} else {
											v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
											if v68 <= int32(0) {
												v76 = v58
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
												v76 = v58
											}
										}
									}
								}
							}
						}
						return v76
					}
				}
			}
		}
	}
}
func F_wolfSSL_BIO_s_file(m *base.Module) int32 {
	return int32(18530588)
}
func F_wolfSSL_BIO_set_fd(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = l1
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
		v12 = v5&int32(253) | l2<<(uint(int32(1))%32)&int32(2)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))) = uint8(v12)
	} else {
	}
	return int32(1)
}
func F_wolfSSL_BIO_set_mem_eof_return(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	v3 = int32(0)
	if l0 == v3 {
		v11 = v3
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
		if v6 != int32(4) {
			v11 = v3
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = l1
			v11 = int32(1)
		}
	}
	return v11
}
func F_wolfSSL_BIO_set_nbio(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	if l0 == int32(0) {
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
		switch v11 - int32(2) {
		case 0, 7:
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
			v15 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v15
			v20 = F_fcntl(m, v14, int32(3), v7+int32(16))
			mBase = m.M
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
			if l1 != 0 {
				v26 = int32(4)
			} else {
				v26 = v15
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v20&int32(-5) | v26
			v30 = F_fcntl(m, v21, int32(4), v7)
			mBase = m.M
		default:
		}
	}
	m.G0 = v7 + int32(32)
	return int32(1)
}
func F_wolfSSL_BIO_set_ssl(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	if l0 == int32(0) {
		return base.B2i32(l0 != int32(0))
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
		v14 = v7&int32(253) | l2<<(uint(int32(1))%32)&int32(2)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))) = uint8(v14)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v16 == int32(0) {
			return base.B2i32(l0 != int32(0))
		} else {
			F_ssl_set_bio(m, l1, v16, v16)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				return base.B2i32(l0 != int32(0))
			}
		}
	}
}
