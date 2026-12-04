package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__pcre2_find_bracket_8(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v7 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v106
L2:
	;
	v10 = l0
	v13 = v7
	goto L5
L3:
	;
	goto L4
L4:
	;
	v106 = int32(0)
	goto L1
L5:
	;
	if v13&int32(254) == int32(112) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L4
L7:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	if v98 != 0 {
		v10 = v95
		v13 = v98
		goto L5
	} else {
		goto L34
	}
L8:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 1))))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1, 1))))
	v95 = v20 + (v10 + v21<<(uint(int32(8))%32))
	goto L7
L9:
	;
	goto L10
L10:
	;
	v27 = v13 & int32(255)
	if v27 == int32(120) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 5, 1))))
	v95 = v30 + (v10 + v31<<(uint(int32(8))%32))
	goto L7
L12:
	;
	goto L13
L13:
	;
	if int32(126) <= base.I32_extend8_s(v13) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if l2 < int32(0) {
		v106 = v10
		goto L1
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	switch v27 - int32(85) {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11:
		goto L22
	case 6, 7, 8, 12:
		goto L21
	default:
		goto L18
	case 54, 55, 59, 60:
		goto L23
	case 71, 73, 75, 77, 79:
		goto L20
	}
L17:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16075232, 1))))
	v95 = v10 + v39
	goto L7
L18:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16075232, 1))))
	v77 = v10 + v76
	if l1 == int32(0) {
		v95 = v77
		goto L7
	} else {
		goto L31
	}
L19:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16075232, 1))))
	v95 = v73 + (v10 + v72)
	goto L7
L20:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1, 1))))
	v72 = v71
	goto L19
L21:
	;
	v61 = int32(2)
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 3, 1))))
	if base.Ui32((v63-int32(15))&int32(255)) < base.Ui32(v61) {
		goto L28
	} else {
		goto L29
	}
L22:
	;
	v51 = int32(2)
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1, 1))))
	if base.Ui32((v53-int32(15))&int32(255)) < base.Ui32(v51) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 3, 1))))
	if v43|v44<<(uint(int32(8))%32) == l2 {
		v106 = v10
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16075232, 1))))
	v95 = v10 + v49
	goto L7
L25:
	;
	v60 = v51
	goto L27
L26:
	;
	v60 = int32(0)
	goto L27
L27:
	;
	v72 = v60
	goto L19
L28:
	;
	v70 = v61
	goto L30
L29:
	;
	v70 = int32(0)
	goto L30
L30:
	;
	v72 = v70
	goto L19
L31:
	;
	if base.Ui32(int32(55)) < base.Ui32((v13-int32(29))&int32(255)) {
		v95 = v77
		goto L7
	} else {
		goto L32
	}
L32:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77-int32(1))), 0, 1))))
	if base.Ui32(v88) < base.Ui32(int32(192)) {
		v95 = v77
		goto L7
	} else {
		goto L33
	}
L33:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88&int32(63))), 16075680, 1))))
	v95 = v77 + v93
	goto L7
L34:
	;
	goto L6
}
func F__pcre2_is_newline_8(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v32 int32
	_ = v32
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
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
	var v91 int32
	_ = v91
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if l4 == int32(0) {
		v111 = v11
	} else {
		if base.Ui32(v11) < base.Ui32(int32(192)) {
			v111 = v11
		} else {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
			v18 = v16 & int32(63)
			if v11&int32(32) == int32(0) {
				v111 = v11<<(uint(int32(6))%32)&int32(1984) | v18
			} else {
				if v11&int32(16) == int32(0) {
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
					v111 = v32&int32(63) | (v11<<(uint(int32(12))%32)&int32(61440) | v18<<(uint(int32(6))%32))
				} else {
					if v11&int32(8) == int32(0) {
						v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
						v48 = int32(63)
						v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
						v111 = v47&v48 | (v11<<(uint(int32(18))%32)&int32(1835008) | v18<<(uint(int32(12))%32) | v57&v48<<(uint(int32(6))%32))
					} else {
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
						v65 = int32(63)
						v66 = v64 & v65
						v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
						v69 = v67 & v65
						v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
						v72 = v70 & v65
						if v11&int32(4) == int32(0) {
							v111 = v11<<(uint(int32(24))%32)&int32(50331648) | v18<<(uint(int32(18))%32) | v72<<(uint(int32(12))%32) | v69<<(uint(int32(6))%32) | v66
						} else {
							v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
							v111 = v91&int32(63) | (v11<<(uint(int32(30))%32)&int32(1073741824) | v18<<(uint(int32(24))%32) | v72<<(uint(int32(18))%32) | v69<<(uint(int32(12))%32) | v66<<(uint(int32(6))%32))
						}
					}
				}
			}
		}
	}
	if l1 == int32(2) {
		v118 = int32(1)
		switch v111 - int32(10) {
		case 0:
			v155 = v118
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v155
			v160 = int32(1)
		default:
			v160 = int32(0)
		case 3:
			if base.Ui32(l2-int32(1)) <= base.Ui32(l0) {
				v155 = v118
			} else {
				v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
				if v127 == int32(10) {
					v130 = int32(2)
				} else {
					v130 = int32(1)
				}
				v155 = v130
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v155
			v160 = int32(1)
		}
		return v160
	} else {
		v131 = int32(1)
		switch v111 - int32(10) {
		case 0, 1, 2:
			v155 = v131
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v155
			v160 = int32(1)
			return v160
		case 3:
			if base.Ui32(l2-int32(1)) <= base.Ui32(l0) {
				v155 = v131
			} else {
				v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
				if v147 == int32(10) {
					v150 = int32(2)
				} else {
					v150 = int32(1)
				}
				v155 = v150
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v155
			v160 = int32(1)
			return v160
		default:
			if base.Ui32(v111-int32(8232)) < base.Ui32(int32(2)) {
				v155 = int32(3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v155
				v160 = int32(1)
				return v160
			} else {
				if v111 == int32(133) {
					if l4 != 0 {
						v153 = int32(2)
					} else {
						v153 = int32(1)
					}
					v155 = v153
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v155
					v160 = int32(1)
					return v160
				} else {
					return int32(0)
				}
			}
		}
	}
}
func F_pcre2_match_data_free_8(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v3 != 0 {
			v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			m.T0[v5].(func(*base.Module, int32, int32))(m, v3, v4)
			mBase = m.M
			v7 = m.ExcPending
			if v7 != 0 {
				return
			} else {
				v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 53, 1))))
				if v8&int32(1) != 0 {
					v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					m.T0[v13].(func(*base.Module, int32, int32))(m, v11, v12)
					mBase = m.M
					v15 = m.ExcPending
					if v15 != 0 {
						return
					} else {
						v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						m.T0[v17].(func(*base.Module, int32, int32))(m, l0, v16)
						mBase = m.M
						v19 = m.ExcPending
						if v19 != 0 {
							return
						} else {
							return
						}
					}
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					m.T0[v17].(func(*base.Module, int32, int32))(m, l0, v16)
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return
					} else {
						return
					}
				}
			}
		} else {
			v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 53, 1))))
			if v8&int32(1) != 0 {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				m.T0[v13].(func(*base.Module, int32, int32))(m, v11, v12)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					m.T0[v17].(func(*base.Module, int32, int32))(m, l0, v16)
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				m.T0[v17].(func(*base.Module, int32, int32))(m, l0, v16)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return
				} else {
					return
				}
			}
		}
	} else {
		return
	}
}
