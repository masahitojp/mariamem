package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___pthread_join(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v255 int64
	_ = v255
	var v258 int32
	_ = v258
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(1)
	v12 = v8 + int32(12)
	goto L2
L1:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	if v27 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v16 = m.G1
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4)))
	if v12 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L1
L5:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v20
	goto L7
L6:
	;
	goto L7
L7:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 1))) = uint8(v10)
	goto L4
L8:
	;
	v30 = int32(0)
	goto L12
L9:
	;
	goto L10
L10:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v46 != 0 {
		goto L21
	} else {
		goto L22
	}
L11:
	;
	goto L10
L12:
	;
	v35 = m.G1
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(4))), 0, 4)))
	goto L16
L14:
	;
	goto L11
L16:
	;
	goto L17
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 1))) = uint8(v30)
	goto L14
L18:
	;
	m.G0 = v8 + int32(16)
	return v258
L19:
	;
	v165 = base.AtomicFence(m)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18888808, 0, 4)))
	if v167 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	v48 = l0 + int32(28)
	v52 = v46
	goto L24
L22:
	;
	goto L23
L23:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	if base.Ui32(v144) <= base.Ui32(int32(2)) {
		goto L60
	} else {
		goto L61
	}
L24:
	;
	if int32(3) <= v52 {
		goto L20
	} else {
		goto L26
	}
L25:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	if base.Ui32(v124) <= base.Ui32(int32(2)) {
		goto L51
	} else {
		goto L52
	}
L26:
	;
	v60 = m.G0
	v62 = v60 - int32(16)
	m.G0 = v62
	goto L30
L27:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if v117 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L28:
	;
	m.G0 = v62 + int32(16)
	goto L27
L30:
	;
	goto L31
L31:
	;
	v100 = F___wasilibc_futex_wait_wasix(m, v48, v52, int64(-1))
	mBase = m.M
	v101 = int32(0) - v100
	if v100&int32(-17) == int32(-27) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v107 = v101
	goto L42
L41:
	;
	v107 = int32(0)
	goto L42
L42:
	;
	if v100 != int32(-73) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v110 = v107
	goto L45
L44:
	;
	v110 = v101
	goto L45
L45:
	;
	goto L28
L46:
	;
	goto L25
L47:
	;
	if v110 == int32(73) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	if v110 != int32(28) {
		v52 = v117
		goto L24
	} else {
		goto L49
	}
L49:
	;
	goto L46
L50:
	;
	if v110 == int32(28) {
		v258 = v110
		goto L18
	} else {
		goto L57
	}
L51:
	;
	v129 = m.G1
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(4))), 0, 4)))
	goto L55
L52:
	;
	goto L53
L53:
	;
	goto L50
L55:
	;
	goto L56
L56:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 36, 1))) = uint8(v124)
	goto L53
L57:
	;
	if v110 == int32(73) {
		v258 = v110
		goto L18
	} else {
		goto L58
	}
L58:
	;
	goto L19
L59:
	;
	goto L19
L60:
	;
	v149 = m.G1
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(4))), 0, 4)))
	goto L64
L61:
	;
	goto L62
L62:
	;
	goto L59
L64:
	;
	goto L65
L65:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 36, 1))) = uint8(v144)
	goto L62
L66:
	;
	v241 = int32(0)
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v242 == v241 {
		v258 = v241
		goto L18
	} else {
		goto L100
	}
L67:
	;
	v170 = int32(18888808)
	v171 = int32(18889924)
	v177 = int32(-100)
	goto L72
L68:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889924, 0, 4)))
	if v235 == int32(0) {
		goto L66
	} else {
		goto L99
	}
L69:
	;
	goto L68
L70:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18888808, 0, 4)))
	if v167 == v206 {
		goto L89
	} else {
		goto L90
	}
L71:
	;
	goto L86
L72:
	;
	goto L74
L73:
	;
	goto L71
L74:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889924, 0, 4)))
	if v178 != 0 {
		goto L71
	} else {
		goto L77
	}
L76:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18888808, 0, 4)))
	if v179 != v167 {
		goto L69
	} else {
		goto L78
	}
L77:
	;
	goto L76
L78:
	;
	v181 = base.AtomicFence(m)
	goto L79
L79:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889924, 0, 4)))
	if v182 != 0 {
		goto L71
	} else {
		goto L82
	}
L81:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18888808, 0, 4)))
	if v183 != v167 {
		goto L69
	} else {
		goto L83
	}
L82:
	;
	goto L81
L83:
	;
	v185 = base.AtomicFence(m)
	v187 = v177 + int32(2)
	if v187 != 0 {
		v177 = v187
		goto L72
	} else {
		goto L84
	}
L84:
	;
	goto L73
L86:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889924, 0, 4)))
	v198 = base.AtomicRmwCmpxchg32(m, v171, int32(0), v194, v194+int32(1))
	if v194 != v198 {
		goto L86
	} else {
		goto L88
	}
L87:
	;
	goto L70
L88:
	;
	goto L87
L89:
	;
	goto L92
L90:
	;
	goto L91
L91:
	;
	goto L95
L92:
	;
	v213 = F___wasilibc_futex_wait_wasix(m, v170, v167, int64(-1))
	mBase = m.M
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18888808, 0, 4)))
	if v214 == v167 {
		goto L92
	} else {
		goto L94
	}
L93:
	;
	goto L91
L94:
	;
	goto L93
L95:
	;
	goto L96
L96:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889924, 0, 4)))
	v228 = base.AtomicRmwCmpxchg32(m, v171, int32(0), v224, v224-int32(1))
	if v224 != v228 {
		goto L96
	} else {
		goto L98
	}
L97:
	;
	goto L69
L98:
	;
	goto L97
L99:
	;
	F___wasilibc_futex_wake_wasix(m, int32(18888808), int32(1))
	mBase = m.M
	goto L66
L100:
	;
	if v242 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v258 = v241
	goto L18
L102:
	;
	F_dlfree(m, v242)
	mBase = m.M
	goto L101
L103:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v248 == int32(0) {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v252 = F_malloc_usable_size(m, v242)
	mBase = m.M
	v255 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v252))
	goto L102
}
func F___pthread_mutex_unlock(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	v2 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = v9 & int32(128)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v14 = v9 & int32(15)
	if v14 == v2 {
		v62 = v2
		v63 = v2
		v66 = l0 + int32(4)
		for {
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
			v77 = base.AtomicRmwCmpxchg32(m, v66, int32(0), v75, v62)
			if v75 != v77 {
				continue
			} else {
				break
			}
			break
		}
		if v14 == int32(0) {
		} else {
			if v11 == int32(0) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 4))) = int32(0)
			}
		}
		v85 = int32(0)
		if base.B2i32(v12 == v85)&base.B2i32(v85 <= v75) != 0 {
			v95 = v85
		} else {
			F___wasilibc_futex_wake_wasix(m, v66, int32(1))
			mBase = m.M
			v95 = v85
		}
		return v95
	} else {
		v18 = m.G1
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(4))), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v22 != v23&int32(1073741823) {
			v95 = int32(63)
			return v95
		} else {
			if v9&int32(3) != int32(1) {
				if v11 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = l0 + int32(16)
				} else {
				}
				v51 = v23 << (uint(int32(1)) % 32) & (v9 << (uint(int32(29)) % 32)) >> (uint(int32(31)) % 32) & int32(2147483646)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v53
				if v53 == v21+int32(72) {
					v62 = v51
					v63 = v21
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53-int32(4))), 0, 4))) = v52
					v62 = v51
					v63 = v21
				}
				v66 = l0 + int32(4)
				for {
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
					v77 = base.AtomicRmwCmpxchg32(m, v66, int32(0), v75, v62)
					if v75 != v77 {
						continue
					} else {
						break
					}
					break
				}
				if v14 == int32(0) {
				} else {
					if v11 == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 4))) = int32(0)
					}
				}
				v85 = int32(0)
				if base.B2i32(v12 == v85)&base.B2i32(v85 <= v75) != 0 {
					v95 = v85
				} else {
					F___wasilibc_futex_wake_wasix(m, v66, int32(1))
					mBase = m.M
					v95 = v85
				}
				return v95
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v31 == int32(0) {
					if v11 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = l0 + int32(16)
					} else {
					}
					v51 = v23 << (uint(int32(1)) % 32) & (v9 << (uint(int32(29)) % 32)) >> (uint(int32(31)) % 32) & int32(2147483646)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v53
					if v53 == v21+int32(72) {
						v62 = v51
						v63 = v21
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53-int32(4))), 0, 4))) = v52
						v62 = v51
						v63 = v21
					}
					v66 = l0 + int32(4)
					for {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
						v77 = base.AtomicRmwCmpxchg32(m, v66, int32(0), v75, v62)
						if v75 != v77 {
							continue
						} else {
							break
						}
						break
					}
					if v14 == int32(0) {
					} else {
						if v11 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 80, 4))) = int32(0)
						}
					}
					v85 = int32(0)
					if base.B2i32(v12 == v85)&base.B2i32(v85 <= v75) != 0 {
						v95 = v85
					} else {
						F___wasilibc_futex_wake_wasix(m, v66, int32(1))
						mBase = m.M
						v95 = v85
					}
					return v95
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v31 - int32(1)
					return int32(0)
				}
			}
		}
	}
}
func F___pthread_rwlock_rdlock(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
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
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	goto L5
L1:
	;
	return
L2:
	;
	if v24 != int32(10) {
		goto L1
	} else {
		goto L9
	}
L3:
	;
	v24 = v22
	goto L2
L4:
	;
	v22 = int32(10)
	goto L3
L5:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	switch v10&int32(2147483647) - int32(2147483646) {
	case 0:
		v22 = int32(6)
		goto L3
	case 1:
		goto L4
	default:
		goto L7
	}
L6:
	;
	v24 = int32(0)
	goto L2
L7:
	;
	v18 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v10, v10+int32(1))
	if v18 != v10 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v29 = int32(-100)
	goto L10
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v31 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L21
L12:
	;
	goto L11
L13:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v34 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v35 = base.AtomicFence(m)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v36 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v39 != 0 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v40 = base.AtomicFence(m)
	v42 = v29 + int32(2)
	if v42 != 0 {
		v29 = v42
		goto L10
	} else {
		goto L17
	}
L17:
	;
	goto L12
L18:
	;
	if v64 != int32(10) {
		goto L1
	} else {
		goto L25
	}
L19:
	;
	v64 = v62
	goto L18
L20:
	;
	v62 = int32(10)
	goto L19
L21:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	switch v50&int32(2147483647) - int32(2147483646) {
	case 0:
		v62 = int32(6)
		goto L19
	case 1:
		goto L20
	default:
		goto L23
	}
L22:
	;
	v64 = int32(0)
	goto L18
L23:
	;
	v58 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v50, v50+int32(1))
	if v58 != v50 {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	goto L26
L26:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v71 = int32(2147483647)
	if v70&v71 != v71 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L1
L28:
	;
	goto L48
L29:
	;
	goto L30
L30:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v82 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v78, v78+int32(1))
	if v78 != v82 {
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v84 = int32(-1)
	v85 = int32(0)
	v86 = base.AtomicRmwCmpxchg32(m, l0, v85, v70, v84)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v90 = m.G0
	v92 = v90 - int32(32)
	m.G0 = v92
	F___pthread_setcancelstate(m, int32(1), v92+int32(12))
	mBase = m.M
	v100 = F___wasilibc_futex_wait_wasix(m, l0, v84, int64(-1))
	mBase = m.M
	v101 = v85 - v100
	if v100&int32(-17) == int32(-27) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L31
L33:
	;
	goto L40
L34:
	;
	v107 = v101
	goto L36
L35:
	;
	v107 = v85
	goto L36
L36:
	;
	if v100 != int32(-73) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v110 = v107
	goto L39
L38:
	;
	v110 = v101
	goto L39
L39:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4)))
	F___pthread_setcancelstate(m, v111, int32(0))
	mBase = m.M
	m.G0 = v92 + int32(32)
	goto L33
L40:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v124 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v120, v120-int32(1))
	if v120 != v124 {
		goto L40
	} else {
		goto L42
	}
L41:
	;
	if v110 == int32(0) {
		goto L28
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	if v110 != int32(27) {
		goto L1
	} else {
		goto L44
	}
L44:
	;
	goto L28
L45:
	;
	if v153 == int32(10) {
		goto L26
	} else {
		goto L52
	}
L46:
	;
	v153 = v151
	goto L45
L47:
	;
	v151 = int32(10)
	goto L46
L48:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	switch v139&int32(2147483647) - int32(2147483646) {
	case 0:
		v151 = int32(6)
		goto L46
	case 1:
		goto L47
	default:
		goto L50
	}
L49:
	;
	v153 = int32(0)
	goto L45
L50:
	;
	v147 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v139, v139+int32(1))
	if v147 != v139 {
		goto L48
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	goto L27
}
func F___pthread_rwlock_wrlock(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	v2 = int32(0)
	v9 = base.AtomicRmwCmpxchg32(m, l0, v2, v2, int32(2147483647))
	if v9 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return
L2:
	;
	if v10 != int32(10) {
		goto L1
	} else {
		goto L6
	}
L3:
	;
	v10 = int32(10)
	goto L5
L4:
	;
	v10 = v2
	goto L5
L5:
	;
	goto L2
L6:
	;
	v15 = int32(-100)
	goto L7
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v17 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v31 = int32(0)
	v35 = base.AtomicRmwCmpxchg32(m, l0, v31, v31, int32(2147483647))
	if v35 != 0 {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	goto L8
L10:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v20 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v21 = base.AtomicFence(m)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v22 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v25 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v26 = base.AtomicFence(m)
	v28 = v15 + int32(2)
	if v28 != 0 {
		v15 = v28
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	if v36 != int32(10) {
		goto L1
	} else {
		goto L19
	}
L16:
	;
	v36 = int32(10)
	goto L18
L17:
	;
	v36 = v31
	goto L18
L18:
	;
	goto L15
L19:
	;
	goto L20
L20:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v42 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L1
L22:
	;
	v104 = int32(0)
	v108 = base.AtomicRmwCmpxchg32(m, l0, v104, v104, int32(2147483647))
	if v108 != 0 {
		goto L40
	} else {
		goto L41
	}
L23:
	;
	goto L24
L24:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v52 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v48, v48+int32(1))
	if v48 != v52 {
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v55 = v42 | int32(-2147483648)
	v56 = int32(0)
	v57 = base.AtomicRmwCmpxchg32(m, l0, v56, v42, v55)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v60 = m.G0
	v62 = v60 - int32(32)
	m.G0 = v62
	F___pthread_setcancelstate(m, int32(1), v62+int32(12))
	mBase = m.M
	v70 = F___wasilibc_futex_wait_wasix(m, l0, v55, int64(-1))
	mBase = m.M
	v71 = v56 - v70
	if v70&int32(-17) == int32(-27) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L25
L27:
	;
	goto L34
L28:
	;
	v77 = v71
	goto L30
L29:
	;
	v77 = v56
	goto L30
L30:
	;
	if v70 != int32(-73) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v80 = v77
	goto L33
L32:
	;
	v80 = v71
	goto L33
L33:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4)))
	F___pthread_setcancelstate(m, v81, int32(0))
	mBase = m.M
	m.G0 = v62 + int32(32)
	goto L27
L34:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v94 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v90, v90-int32(1))
	if v90 != v94 {
		goto L34
	} else {
		goto L36
	}
L35:
	;
	if v80 == int32(0) {
		goto L22
	} else {
		goto L37
	}
L36:
	;
	goto L35
L37:
	;
	if v80 != int32(27) {
		goto L1
	} else {
		goto L38
	}
L38:
	;
	goto L22
L39:
	;
	if v109 == int32(10) {
		goto L20
	} else {
		goto L43
	}
L40:
	;
	v109 = int32(10)
	goto L42
L41:
	;
	v109 = v104
	goto L42
L42:
	;
	goto L39
L43:
	;
	goto L21
}
func F___pthread_setcancelstate(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v1 = l0
	if base.Ui32(v1) <= base.Ui32(int32(2)) {
		v6 = m.G1
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(4))), 0, 4)))
		if l1 != 0 {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v10
		} else {
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 1))) = uint8(v1)
	} else {
	}
	return
}
func F_pthread_cond_broadcast(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v3 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v7
	v18 = int32(32)
	v19 = l0 + v18
	v23 = base.AtomicRmwCmpxchg32(m, l0, v18, v7, int32(1))
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v168 != 0 {
		goto L50
	} else {
		goto L51
	}
L4:
	;
	return int32(0)
L5:
	;
	v27 = base.AtomicRmwCmpxchg32(m, v19, int32(0), int32(1), int32(2))
	goto L8
L6:
	;
	goto L7
L7:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	goto L12
L8:
	;
	v35 = int32(0)
	v36 = int32(2)
	F___wait(m, v19, v35, v36)
	mBase = m.M
	v41 = base.AtomicRmwCmpxchg32(m, v19, v35, v35, v36)
	if v41 != 0 {
		goto L8
	} else {
		goto L10
	}
L9:
	;
	goto L7
L10:
	;
	goto L9
L11:
	;
	if v90 != 0 {
		goto L26
	} else {
		goto L27
	}
L12:
	;
	if v49 == int32(0) {
		v86 = v49
		v89 = v7
		v90 = base.B2i32(v49 != int32(0))
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v57 = int32(-1)
	v58 = v49
	v61 = v7
	goto L14
L14:
	;
	v66 = base.AtomicRmwCmpxchg32(m, v58, int32(8), int32(0), int32(1))
	if v66 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v86 = v79
	v89 = v78
	v90 = v81
	goto L11
L16:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v80 = int32(0)
	v81 = base.B2i32(v79 != v80)
	if v77 == v80 {
		v86 = v79
		v89 = v78
		v90 = v81
		goto L11
	} else {
		goto L23
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4))) = v14 + int32(12)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v70 + int32(1)
	v77 = v57
	v78 = v61
	goto L16
L18:
	;
	goto L19
L19:
	;
	if v61 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v74 = v61
	goto L22
L21:
	;
	v74 = v58
	goto L22
L22:
	;
	v77 = v57 - int32(1)
	v78 = v74
	goto L16
L23:
	;
	if v79 != 0 {
		v57 = v77
		v58 = v79
		v61 = v78
		goto L14
	} else {
		goto L24
	}
L24:
	;
	goto L15
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v86
	goto L32
L26:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	if v91 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	goto L25
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = int32(0)
	goto L31
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4))) = int32(0)
	goto L25
L32:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v108 = int32(0)
	v110 = base.AtomicRmwCmpxchg32(m, v19, v108, v107, v108)
	if v107 != v110 {
		goto L32
	} else {
		goto L34
	}
L33:
	;
	if v107 == int32(2) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L33
L35:
	;
	F___wasilibc_futex_wake_wasix(m, v19, int32(1))
	mBase = m.M
	goto L37
L36:
	;
	goto L37
L37:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v116 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v120 = v116
	goto L41
L39:
	;
	goto L40
L40:
	;
	if v89 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	F___wait(m, v14+int32(12), int32(0), v120)
	mBase = m.M
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v128 != 0 {
		v120 = v128
		goto L41
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	goto L42
L44:
	;
	m.G0 = v14 + int32(16)
	goto L4
L45:
	;
	v139 = v89 + int32(12)
	goto L46
L46:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v148 = int32(0)
	v150 = base.AtomicRmwCmpxchg32(m, v139, v148, v147, v148)
	if v147 != v150 {
		goto L46
	} else {
		goto L48
	}
L47:
	;
	if v147 != int32(2) {
		goto L44
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	F___wasilibc_futex_wake_wasix(m, v139, int32(1))
	mBase = m.M
	goto L44
L50:
	;
	v170 = l0 + int32(8)
	goto L53
L51:
	;
	goto L52
L52:
	;
	return int32(0)
L53:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v177 = base.AtomicRmwCmpxchg32(m, v170, int32(0), v173, v173+int32(1))
	if v173 != v177 {
		goto L53
	} else {
		goto L55
	}
L54:
	;
	F___wasilibc_futex_wake_wasix(m, v170, int32(2147483647))
	mBase = m.M
	goto L52
L55:
	;
	goto L54
}
func F_pthread_setspecific(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	v4 = m.G1
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(4))), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4)))
	v11 = v8 + l0<<(uint(int32(2))%32)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if l1 != v12 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l1
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 38, 1))))
		v17 = v15 | int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 38, 1))) = uint8(v17)
	} else {
	}
	return int32(0)
}
