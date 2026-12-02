package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__210to_wstringEd(m *base.Module, l0 int32, l1 float64) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v165 int64
	_ = v165
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v14 = F__Znwm(m, int32(88))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = int32(-2147483626)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v14
	v19 = int32(0)
	base.MemoryFill(m, v14, v19, int32(84))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4))) = v19
	v24 = int32(21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v24
	v31 = int32(128)
	v32 = v14
	v33 = v24
	goto L3
L3:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = l1
	goto L11
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+v110<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
	v31 = v230
	v32 = v229
	v33 = v110
	goto L3
L6:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	if base.I32_extend8_s(v199) < int32(0) {
		goto L69
	} else {
		goto L70
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v115
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
	v199 = v198
	goto L6
L8:
	;
	if v112 < int32(0) {
		goto L66
	} else {
		goto L67
	}
L9:
	;
	v163 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v46<<(uint(int32(2))%32))), 0, 4))) = v163
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v165
	v170 = v11 + int32(24)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4))) = v171
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4))) = v163
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = int64(0)
	v178 = v11 + int32(16)
	v179 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 11, 1))))
	if v179 < v163 {
		goto L63
	} else {
		goto L64
	}
L10:
	;
	v155 = v46 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))) = uint8(v155)
	v157 = v85
	goto L9
L11:
	;
	if base.I32_extend8_s(v31) < int32(0) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v141 = int32(m.ExcTag)
	v142 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v146 = v11 + int32(16)
	v147 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 11, 1))))
	if v147 < int32(0) {
		goto L59
	} else {
		goto L60
	}
L14:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	v112 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
	v114 = base.B2i32(v112 < int32(0))
	if v112 < int32(0) {
		goto L47
	} else {
		goto L48
	}
L15:
	;
	v42 = v32
	goto L17
L16:
	;
	v42 = v11 + int32(16)
	goto L17
L17:
	;
	v46 = F_swprintf(m, v42, v33+int32(1), int32(8961736), v11)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	if int32(0) <= v46 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if base.Ui32(v33) < base.Ui32(v46) {
		v110 = v46
		goto L14
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v106 = int32(1)
	v110 = v33<<(uint(v106)%32) | v106
	goto L14
L22:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	v52 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
	v54 = base.B2i32(v52 < int32(0))
	if v52 < int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v55 = v51
	goto L25
L24:
	;
	v55 = v52
	goto L25
L25:
	;
	if base.Ui32(v55) < base.Ui32(v46) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	v60 = int32(1)
	if v52 < int32(0) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L28
L28:
	;
	if v52 < int32(0) {
		goto L44
	} else {
		goto L45
	}
L29:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	if base.I32_extend8_s(v78) < int32(0) {
		goto L37
	} else {
		goto L38
	}
L30:
	;
	v63 = v57&int32(2147483647) - v60
	goto L32
L31:
	;
	v63 = v60
	goto L32
L32:
	;
	v65 = v46 - v55
	if base.Ui32(v65) <= base.Ui32(v63-v55) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v78 = int32(base.Ui32(v57) >> (uint(int32(24)) % 32))
	goto L29
L34:
	;
	goto L35
L35:
	;
	v72 = int32(0)
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m, v11+int32(16), v63, v46-v63, v55, v55, v72, v72)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L13
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v55
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
	v78 = v77
	goto L29
L37:
	;
	v85 = v79
	goto L39
L38:
	;
	v85 = v11 + int32(16)
	goto L39
L39:
	;
	v87 = v65 << (uint(int32(2)) % 32)
	if v87 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	base.MemoryFill(m, v85+v55<<(uint(int32(2))%32), int32(0), v87)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v93 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
	if int32(0) <= v93 {
		goto L10
	} else {
		goto L43
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v46
	v157 = v85
	goto L9
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v46
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	v157 = v100
	goto L9
L45:
	;
	goto L46
L46:
	;
	v102 = v46 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))) = uint8(v102)
	v157 = v11 + int32(16)
	goto L9
L47:
	;
	v115 = v111
	goto L49
L48:
	;
	v115 = v112
	goto L49
L49:
	;
	if base.Ui32(v110) <= base.Ui32(v115) {
		goto L8
	} else {
		goto L50
	}
L50:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	v120 = int32(1)
	if v112 < int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v123 = v117&int32(2147483647) - v120
	goto L53
L52:
	;
	v123 = v120
	goto L53
L53:
	;
	v125 = v110 - v115
	if base.Ui32(v125) <= base.Ui32(v123-v115) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v199 = int32(base.Ui32(v117) >> (uint(int32(24)) % 32))
	goto L6
L55:
	;
	goto L56
L56:
	;
	v132 = int32(0)
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m, v11+int32(16), v123, v110-v123, v115, v115, v132, v132)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L13
	} else {
		goto L57
	}
L57:
	;
	goto L7
L58:
	;
	{
		m.ExcTag = uint32(v141)
		m.ExcVals[0] = uint64(v142)
		m.ExcPending = 1
	}
	goto L1
L59:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	F___wrap_free(m, v151)
	mBase = m.M
	goto L61
L60:
	;
	goto L61
L61:
	;
	goto L58
L62:
	;
	m.G0 = v11 + int32(32)
	return
L63:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	F___wrap_free(m, v183)
	mBase = m.M
	goto L65
L64:
	;
	goto L65
L65:
	;
	goto L62
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v110
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	v221 = v191
	goto L5
L67:
	;
	goto L68
L68:
	;
	v193 = v110 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))) = uint8(v193)
	v221 = v11 + int32(16)
	goto L5
L69:
	;
	v206 = v200
	goto L71
L70:
	;
	v206 = v11 + int32(16)
	goto L71
L71:
	;
	v208 = v125 << (uint(int32(2)) % 32)
	if v208 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	base.MemoryFill(m, v206+v115<<(uint(int32(2))%32), int32(0), v208)
	goto L74
L73:
	;
	goto L74
L74:
	;
	v214 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
	if v214 < int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v110
	v221 = v206
	goto L5
L76:
	;
	goto L77
L77:
	;
	v219 = v110 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))) = uint8(v219)
	v221 = v206
	goto L5
}
func F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager4openERK5FrameEUlvE_EEENS3_ISB_EEED2B8ne200100Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	if v3 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 12, 4)))
		if v6 == int32(0) {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = int32(0)
			if v18 != 0 {
				v21 = F__ZNSt3__215__thread_structD2Ev(m, v18)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return
				} else {
					if v21 == int32(0) {
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v26 == int32(0) {
						} else {
							v30 = F_malloc_usable_size(m, v21)
							mBase = m.M
							v33 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v30))
						}
					}
					F_dlfree(m, v21)
					mBase = m.M
					if v3 == int32(0) {
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v38 == int32(0) {
						} else {
							v42 = F_malloc_usable_size(m, v3)
							mBase = m.M
							v45 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v42))
						}
					}
					F_dlfree(m, v3)
					mBase = m.M
					return
				}
			} else {
				if v3 == int32(0) {
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v38 == int32(0) {
					} else {
						v42 = F_malloc_usable_size(m, v3)
						mBase = m.M
						v45 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v42))
					}
				}
				F_dlfree(m, v3)
				mBase = m.M
				return
			}
		} else {
			v11 = base.AtomicRmwAdd32(m, v6, int32(4), int32(-1))
			if v11 != 0 {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = int32(0)
				if v18 != 0 {
					v21 = F__ZNSt3__215__thread_structD2Ev(m, v18)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return
					} else {
						if v21 == int32(0) {
						} else {
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v26 == int32(0) {
							} else {
								v30 = F_malloc_usable_size(m, v21)
								mBase = m.M
								v33 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v30))
							}
						}
						F_dlfree(m, v21)
						mBase = m.M
						if v3 == int32(0) {
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v38 == int32(0) {
							} else {
								v42 = F_malloc_usable_size(m, v3)
								mBase = m.M
								v45 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v42))
							}
						}
						F_dlfree(m, v3)
						mBase = m.M
						return
					}
				} else {
					if v3 == int32(0) {
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v38 == int32(0) {
						} else {
							v42 = F_malloc_usable_size(m, v3)
							mBase = m.M
							v45 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v42))
						}
					}
					F_dlfree(m, v3)
					mBase = m.M
					return
				}
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
				m.T0[v13].(func(*base.Module, int32))(m, v6)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return
				} else {
					F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v6)
					mBase = m.M
					v17 = m.ExcPending
					if v17 != 0 {
						return
					} else {
						v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = int32(0)
						if v18 != 0 {
							v21 = F__ZNSt3__215__thread_structD2Ev(m, v18)
							mBase = m.M
							v22 = m.ExcPending
							if v22 != 0 {
								return
							} else {
								if v21 == int32(0) {
								} else {
									v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v26 == int32(0) {
									} else {
										v30 = F_malloc_usable_size(m, v21)
										mBase = m.M
										v33 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v30))
									}
								}
								F_dlfree(m, v21)
								mBase = m.M
								if v3 == int32(0) {
								} else {
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v38 == int32(0) {
									} else {
										v42 = F_malloc_usable_size(m, v3)
										mBase = m.M
										v45 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v42))
									}
								}
								F_dlfree(m, v3)
								mBase = m.M
								return
							}
						} else {
							if v3 == int32(0) {
							} else {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v38 == int32(0) {
								} else {
									v42 = F_malloc_usable_size(m, v3)
									mBase = m.M
									v45 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v42))
								}
							}
							F_dlfree(m, v3)
							mBase = m.M
							return
						}
					}
				}
			}
		}
	} else {
		return
	}
}
func F__ZNSt3__211timed_mutex4lockEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 1))) = uint8(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = l0
	v11 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	if v11 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v6 + int32(16)
	return
L2:
	;
	goto L15
L3:
	;
	goto L10
L4:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
	if v14 != 0 {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	F__ZNSt3__220__throw_system_errorEiPKc(m, v11, int32(8684474))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v15 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v15)
	goto L2
L8:
	;
	return
L9:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L10:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, l0+int32(24), v6+int32(8))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L8
	} else {
		goto L12
	}
L11:
	;
	v30 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v30)
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 1))))
	if v32 != v30 {
		goto L1
	} else {
		goto L14
	}
L12:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
	if v29 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	goto L2
L15:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
	v39 = F___pthread_mutex_unlock(m, v38)
	mBase = m.M
	goto L16
L16:
	;
	goto L1
}
func F__ZNSt3__211timed_mutexD2Ev(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v4 = m.G0
	v5 = F___pthread_mutex_lock(m, l0)
	if v5 == int32(0) {
		v19 = F___pthread_mutex_unlock(m, l0)
		v25 = F__ZNSt3__218condition_variableD2Ev(m, l0+int32(24))
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v27 = F__ZNSt3__25mutexD2Ev(m, l0)
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				return v27
			}
		}
	} else {
		F__ZNSt3__220__throw_system_errorEiPKc(m, v5, int32(8684474))
		v10 = m.ExcPending
		if v10 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__215future_categoryEv(m *base.Module) int32 {
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	v3 = base.AtomicLoad32_8u(m, int32(18890704), int32(0))
	if v3&int32(1) != 0 {
		return int32(18126704)
	} else {
		v7 = F___cxa_guard_acquire(m, int32(18890704))
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				return int32(18126704)
			} else {
				F___cxa_guard_release(m, int32(18890704))
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					return int32(18126704)
				}
			}
		}
	}
}
func F__ZNSt3__215numpunct_bynameIcE6__initEPKc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v143 int32
	_ = v143
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v9 == int32(67) {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
		if v12 == int32(0) {
			m.G0 = v7 + int32(32)
			return
		} else {
			v15 = F___newlocale(m, l1)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = v15
				if v15 == int32(0) {
					v22 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v7+int32(4), l1)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						v136 = int32(m.ExcTag)
						v137 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
						mBase = m.M
						v143 = m.ExcPending
						if v143 != 0 {
						} else {
							{
								m.ExcTag = uint32(v136)
								m.ExcVals[0] = uint64(v137)
								m.ExcPending = 1
							}
						}
						return
					} else {
						F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m, v7+int32(16), int32(8918305), v22)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							v60 = int32(m.ExcTag)
							v61 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 11, 1))))
							if v64 < int32(0) {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
								if v68 == int32(0) {
								} else {
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v72 == int32(0) {
									} else {
										v76 = F_malloc_usable_size(m, v68)
										mBase = m.M
										v79 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v76))
									}
								}
								F_dlfree(m, v68)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v60)
								m.ExcVals[0] = uint64(v61)
								m.ExcPending = 1
							}
							v136 = int32(m.ExcTag)
							v137 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
							mBase = m.M
							v143 = m.ExcPending
							if v143 != 0 {
							} else {
								{
									m.ExcTag = uint32(v136)
									m.ExcVals[0] = uint64(v137)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
							v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 27, 1))))
							if v32 < int32(0) {
								v35 = v29
							} else {
								v35 = v7 + int32(16)
							}
							F__ZNSt3__221__throw_runtime_errorEPKc(m, v35)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								v38 = int32(m.ExcTag)
								v39 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v42 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 27, 1))))
								if v42 < int32(0) {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
									if v46 == int32(0) {
									} else {
										v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v50 == int32(0) {
										} else {
											v54 = F_malloc_usable_size(m, v46)
											mBase = m.M
											v57 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v54))
										}
									}
									F_dlfree(m, v46)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v38)
									m.ExcVals[0] = uint64(v39)
									m.ExcPending = 1
								}
								v60 = int32(m.ExcTag)
								v61 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 11, 1))))
								if v64 < int32(0) {
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
									if v68 == int32(0) {
									} else {
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v72 == int32(0) {
										} else {
											v76 = F_malloc_usable_size(m, v68)
											mBase = m.M
											v79 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v76))
										}
									}
									F_dlfree(m, v68)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v60)
									m.ExcVals[0] = uint64(v61)
									m.ExcPending = 1
								}
								v136 = int32(m.ExcTag)
								v137 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
								mBase = m.M
								v143 = m.ExcPending
								if v143 != 0 {
								} else {
									{
										m.ExcTag = uint32(v136)
										m.ExcVals[0] = uint64(v137)
										m.ExcPending = 1
									}
								}
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				} else {
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
					if v15 != 0 {
						if v15 == int32(-1) {
							v89 = int32(18769992)
						} else {
							v89 = v15
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v89
					} else {
					}
					v91 = int32(-1)
					if v84 != 0 {
						v93 = v84
					} else {
						v93 = v91
					}
					if v93 == int32(18769992) {
						v96 = v91
					} else {
						v96 = v93
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v96
					if v96 != 0 {
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
						if v96 != 0 {
							if v96 == int32(-1) {
								v105 = int32(18769992)
							} else {
								v105 = v96
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v105
						} else {
						}
					} else {
					}
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499600, 0, 4)))
					v120 = F__ZNSt3__2L30checked_string_to_char_convertERcPKcP15__locale_struct(m, l0+int32(8), v119, v15)
					mBase = m.M
					v121 = m.ExcPending
					if v121 != 0 {
						v136 = int32(m.ExcTag)
						v137 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
						mBase = m.M
						v143 = m.ExcPending
						if v143 != 0 {
						} else {
							{
								m.ExcTag = uint32(v136)
								m.ExcVals[0] = uint64(v137)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499604, 0, 4)))
						v126 = F__ZNSt3__2L30checked_string_to_char_convertERcPKcP15__locale_struct(m, l0+int32(9), v125, v15)
						mBase = m.M
						v127 = m.ExcPending
						if v127 != 0 {
							v136 = int32(m.ExcTag)
							v137 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
							mBase = m.M
							v143 = m.ExcPending
							if v143 != 0 {
							} else {
								{
									m.ExcTag = uint32(v136)
									m.ExcVals[0] = uint64(v137)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499608, 0, 4)))
							v132 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, l0+int32(12), v131)
							mBase = m.M
							v133 = m.ExcPending
							if v133 != 0 {
								v136 = int32(m.ExcTag)
								v137 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
								mBase = m.M
								v143 = m.ExcPending
								if v143 != 0 {
								} else {
									{
										m.ExcTag = uint32(v136)
										m.ExcVals[0] = uint64(v137)
										m.ExcPending = 1
									}
								}
								return
							} else {
								if base.B2i32(v15 != int32(0))&base.B2i32(v15 != int32(8960504))&base.B2i32(v15 != int32(8960528))&base.B2i32(v15 != int32(27462128))&base.B2i32(v15 != int32(27462152)) != 0 {
									F_dlfree(m, v15)
									mBase = m.M
								} else {
								}
								m.G0 = v7 + int32(32)
								return
							}
						}
					}
				}
			}
		}
	} else {
		v15 = F___newlocale(m, l1)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = v15
			if v15 == int32(0) {
				v22 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v7+int32(4), l1)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					v136 = int32(m.ExcTag)
					v137 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
					mBase = m.M
					v143 = m.ExcPending
					if v143 != 0 {
					} else {
						{
							m.ExcTag = uint32(v136)
							m.ExcVals[0] = uint64(v137)
							m.ExcPending = 1
						}
					}
					return
				} else {
					F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m, v7+int32(16), int32(8918305), v22)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						v60 = int32(m.ExcTag)
						v61 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 11, 1))))
						if v64 < int32(0) {
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
							if v68 == int32(0) {
							} else {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v72 == int32(0) {
								} else {
									v76 = F_malloc_usable_size(m, v68)
									mBase = m.M
									v79 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v76))
								}
							}
							F_dlfree(m, v68)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v60)
							m.ExcVals[0] = uint64(v61)
							m.ExcPending = 1
						}
						v136 = int32(m.ExcTag)
						v137 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
						mBase = m.M
						v143 = m.ExcPending
						if v143 != 0 {
						} else {
							{
								m.ExcTag = uint32(v136)
								m.ExcVals[0] = uint64(v137)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
						v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 27, 1))))
						if v32 < int32(0) {
							v35 = v29
						} else {
							v35 = v7 + int32(16)
						}
						F__ZNSt3__221__throw_runtime_errorEPKc(m, v35)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							v38 = int32(m.ExcTag)
							v39 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v42 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 27, 1))))
							if v42 < int32(0) {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
								if v46 == int32(0) {
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v50 == int32(0) {
									} else {
										v54 = F_malloc_usable_size(m, v46)
										mBase = m.M
										v57 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v54))
									}
								}
								F_dlfree(m, v46)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v38)
								m.ExcVals[0] = uint64(v39)
								m.ExcPending = 1
							}
							v60 = int32(m.ExcTag)
							v61 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 11, 1))))
							if v64 < int32(0) {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
								if v68 == int32(0) {
								} else {
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v72 == int32(0) {
									} else {
										v76 = F_malloc_usable_size(m, v68)
										mBase = m.M
										v79 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v76))
									}
								}
								F_dlfree(m, v68)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v60)
								m.ExcVals[0] = uint64(v61)
								m.ExcPending = 1
							}
							v136 = int32(m.ExcTag)
							v137 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
							mBase = m.M
							v143 = m.ExcPending
							if v143 != 0 {
							} else {
								{
									m.ExcTag = uint32(v136)
									m.ExcVals[0] = uint64(v137)
									m.ExcPending = 1
								}
							}
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			} else {
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
				if v15 != 0 {
					if v15 == int32(-1) {
						v89 = int32(18769992)
					} else {
						v89 = v15
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v89
				} else {
				}
				v91 = int32(-1)
				if v84 != 0 {
					v93 = v84
				} else {
					v93 = v91
				}
				if v93 == int32(18769992) {
					v96 = v91
				} else {
					v96 = v93
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v96
				if v96 != 0 {
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
					if v96 != 0 {
						if v96 == int32(-1) {
							v105 = int32(18769992)
						} else {
							v105 = v96
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v105
					} else {
					}
				} else {
				}
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499600, 0, 4)))
				v120 = F__ZNSt3__2L30checked_string_to_char_convertERcPKcP15__locale_struct(m, l0+int32(8), v119, v15)
				mBase = m.M
				v121 = m.ExcPending
				if v121 != 0 {
					v136 = int32(m.ExcTag)
					v137 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
					mBase = m.M
					v143 = m.ExcPending
					if v143 != 0 {
					} else {
						{
							m.ExcTag = uint32(v136)
							m.ExcVals[0] = uint64(v137)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499604, 0, 4)))
					v126 = F__ZNSt3__2L30checked_string_to_char_convertERcPKcP15__locale_struct(m, l0+int32(9), v125, v15)
					mBase = m.M
					v127 = m.ExcPending
					if v127 != 0 {
						v136 = int32(m.ExcTag)
						v137 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
						mBase = m.M
						v143 = m.ExcPending
						if v143 != 0 {
						} else {
							{
								m.ExcTag = uint32(v136)
								m.ExcVals[0] = uint64(v137)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499608, 0, 4)))
						v132 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, l0+int32(12), v131)
						mBase = m.M
						v133 = m.ExcPending
						if v133 != 0 {
							v136 = int32(m.ExcTag)
							v137 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
							mBase = m.M
							v143 = m.ExcPending
							if v143 != 0 {
							} else {
								{
									m.ExcTag = uint32(v136)
									m.ExcVals[0] = uint64(v137)
									m.ExcPending = 1
								}
							}
							return
						} else {
							if base.B2i32(v15 != int32(0))&base.B2i32(v15 != int32(8960504))&base.B2i32(v15 != int32(8960528))&base.B2i32(v15 != int32(27462128))&base.B2i32(v15 != int32(27462152)) != 0 {
								F_dlfree(m, v15)
								mBase = m.M
							} else {
							}
							m.G0 = v7 + int32(32)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__215numpunct_bynameIcEC2EPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v5 = m.G0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(0)
	v8 = int32(11310)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(20))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16501452)
	F__ZNSt3__215numpunct_bynameIcE6__initEPKc(m, l0, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		v21 = int32(m.ExcTag)
		v22 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v5
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16501328)
		v27 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
		if v27 < int32(0) {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			F___wrap_free(m, v31)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v21)
			m.ExcVals[0] = uint64(v22)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		return l0
	}
}
func F__ZNSt3__218basic_stringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEaSEOS5_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v13
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = int32(12)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-v18)), 0, 4)))
	v21 = l0 + v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22-v18)), 0, 4)))
	v26 = l1 + v25
	F__ZNSt3__28ios_base4swapERS0_(m, v21, v26)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4))) = v32
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 4))) = v31
		v35 = int32(80)
		v36 = v21 + v35
		v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
		v39 = v26 + v35
		v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v40)
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 4)))
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 4))) = v43
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4))) = v42
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v37)
		v47 = int32(12)
		v51 = F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEEaSEOS5_(m, l0+v47, l1+v47)
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			return int32(0)
		} else {
			m.G0 = v11 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__221__thread_specific_ptrINS_15__thread_structEE16__at_thread_exitEPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	if l0 != 0 {
		v2 = F__ZNSt3__215__thread_structD2Ev(m, l0)
		mBase = m.M
		v3 = m.ExcPending
		if v3 != 0 {
			return
		} else {
			if l0 == int32(0) {
			} else {
				v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v7 == int32(0) {
				} else {
					v11 = F_malloc_usable_size(m, l0)
					mBase = m.M
					v14 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v11))
				}
			}
			F_dlfree(m, l0)
			mBase = m.M
			return
		}
	} else {
		return
	}
}
func F__ZNSt3__23setIP5trx_tNS_4lessIS2_EENS_9allocatorIS2_EEE7emplaceB8ne200100IJRS2_EEENS_4pairINS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEbEEDpOT_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v8 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v173)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v170
	return
L2:
	;
	v34 = F__Znwm(m, int32(20))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L16
	} else {
		goto L17
	}
L3:
	;
	v12 = l1 + int32(4)
	v29 = v12
	v32 = v12
	goto L2
L4:
	;
	goto L5
L5:
	;
	v16 = v8
	goto L6
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if base.Ui32(v7) < base.Ui32(v19) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v29 = v16
	v32 = v16 + int32(4)
	goto L2
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v21 != 0 {
		v16 = v21
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	if base.Ui32(v7) <= base.Ui32(v19) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v29 = v16
	v32 = v16
	goto L2
L12:
	;
	v170 = v16
	v173 = int32(0)
	goto L1
L13:
	;
	goto L14
L14:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v24 != 0 {
		v16 = v24
		goto L6
	} else {
		goto L15
	}
L15:
	;
	goto L7
L16:
	;
	return
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = v29
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v34
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v42 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v42
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v45 = v44
	goto L20
L19:
	;
	v45 = v34
	goto L20
L20:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v50 = base.B2i32(v46 == v45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 1))) = uint8(v50)
	if v46 == v45 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v163 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v162 + v163
	v170 = v34
	v173 = v163
	goto L1
L22:
	;
	goto L21
L23:
	;
	v53 = v45
	goto L24
L24:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 1))))
	if v58 != 0 {
		goto L22
	} else {
		goto L26
	}
L25:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if v118 != v53 {
		goto L57
	} else {
		goto L58
	}
L26:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	if v60 == v57 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L25
L28:
	;
	if v46 != v59 {
		v53 = v59
		goto L24
	} else {
		goto L55
	}
L29:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	if v62 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	if v60 == int32(0) {
		goto L27
	} else {
		goto L53
	}
L32:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if v72 == v53 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 1))))
	if v65 != 0 {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v66 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 1))) = uint8(v66)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 1))) = uint8(base.B2i32(v46 == v59))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 1))) = uint8(v66)
	goto L28
L35:
	;
	v91 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 1))) = uint8(v91)
	v93 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 1))) = uint8(v93)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v96
	if v96 != 0 {
		goto L46
	} else {
		goto L47
	}
L36:
	;
	v89 = v57
	v90 = v59
	goto L35
L37:
	;
	goto L38
L38:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4))) = v75
	if v75 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4))) = v57
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
	v79 = v78
	goto L41
L40:
	;
	v79 = v59
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v79
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	if v81 == v57 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4))) = v74
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	v89 = v74
	v90 = v87
	goto L35
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v74
	goto L42
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = v74
	goto L42
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4))) = v90
	goto L48
L47:
	;
	goto L48
L48:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4))) = v99
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	if v101 == v90 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))) = v95
	goto L21
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v95
	goto L49
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v95
	goto L49
L53:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 1))))
	if v109 != 0 {
		goto L27
	} else {
		goto L54
	}
L54:
	;
	v110 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 1))) = uint8(v110)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 1))) = uint8(base.B2i32(v46 == v59))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 1))) = uint8(v110)
	goto L28
L55:
	;
	goto L22
L56:
	;
	v136 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 12, 1))) = uint8(v136)
	v138 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 12, 1))) = uint8(v138)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4))) = v141
	if v141 != 0 {
		goto L67
	} else {
		goto L68
	}
L57:
	;
	v134 = v57
	v135 = v59
	goto L56
L58:
	;
	goto L59
L59:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v120
	if v120 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4))) = v57
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
	v124 = v123
	goto L62
L61:
	;
	v124 = v59
	goto L62
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4))) = v124
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	if v126 == v57 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4))) = v118
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4)))
	v134 = v118
	v135 = v132
	goto L56
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = v118
	goto L63
L65:
	;
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = v118
	goto L63
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4))) = v135
	goto L69
L68:
	;
	goto L69
L69:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 8, 4))) = v144
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	if v146 == v135 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4))) = v140
	goto L22
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v140
	goto L70
L72:
	;
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v140
	goto L70
}
func F__ZNSt3__24stoiERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPmi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(1768911987)
	v13 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v13)
	v17 = F__ZNSt3__212_GLOBAL__N_117as_integer_helperIlNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPFlPKcPPciEEET_RKS7_RKT0_PmiT1_(m, v7+int32(4), l0, l1, l2)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		v19 = int32(m.ExcTag)
		v20 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v24 = v7 + int32(4)
		v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 11, 1))))
		if v25 < int32(0) {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			F___wrap_free(m, v29)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v19)
			m.ExcVals[0] = uint64(v20)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v35 = v7 + int32(4)
		v36 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 11, 1))))
		if v36 < int32(0) {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
			F___wrap_free(m, v40)
			mBase = m.M
		} else {
		}
		m.G0 = v7 + int32(16)
		return v17
	}
}
func F__ZNSt3__24stoiERKNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPmi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(1768911987)
	v13 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v13)
	v17 = F__ZNSt3__212_GLOBAL__N_117as_integer_helperIlNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPFlPKwPPwiEEET_RKNS2_IcNS3_IcEENS5_IcEEEERKT0_PmiT1_(m, v7+int32(4), l0, l1, l2)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		v19 = int32(m.ExcTag)
		v20 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v24 = v7 + int32(4)
		v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 11, 1))))
		if v25 < int32(0) {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			F___wrap_free(m, v29)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v19)
			m.ExcVals[0] = uint64(v20)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v35 = v7 + int32(4)
		v36 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 11, 1))))
		if v36 < int32(0) {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
			F___wrap_free(m, v40)
			mBase = m.M
		} else {
		}
		m.G0 = v7 + int32(16)
		return v17
	}
}
func F__ZNSt3__24stolERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPmi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(1819243635)
	v13 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v13)
	v17 = F__ZNSt3__212_GLOBAL__N_117as_integer_helperIlNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPFlPKcPPciEEET_RKS7_RKT0_PmiT1_(m, v7+int32(4), l0, l1, l2)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		v19 = int32(m.ExcTag)
		v20 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v24 = v7 + int32(4)
		v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 11, 1))))
		if v25 < int32(0) {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			F___wrap_free(m, v29)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v19)
			m.ExcVals[0] = uint64(v20)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v35 = v7 + int32(4)
		v36 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 11, 1))))
		if v36 < int32(0) {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
			F___wrap_free(m, v40)
			mBase = m.M
		} else {
		}
		m.G0 = v7 + int32(16)
		return v17
	}
}
func F__ZNSt3__25arrayINS_10shared_ptrI7SessionEELm16EED2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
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
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	if v3 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v15 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v8 = base.AtomicRmwAdd32(m, v3, int32(4), int32(-1))
	if v8 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	m.T0[v10].(func(*base.Module, int32))(m, v3)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v3)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	goto L1
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v27 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v20 = base.AtomicRmwAdd32(m, v15, int32(4), int32(-1))
	if v20 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	m.T0[v22].(func(*base.Module, int32))(m, v15)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v15)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v39 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v32 = base.AtomicRmwAdd32(m, v27, int32(4), int32(-1))
	if v32 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	m.T0[v34].(func(*base.Module, int32))(m, v27)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v27)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L4
	} else {
		goto L16
	}
L16:
	;
	goto L12
L17:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v51 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	v44 = base.AtomicRmwAdd32(m, v39, int32(4), int32(-1))
	if v44 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
	m.T0[v46].(func(*base.Module, int32))(m, v39)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v39)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	goto L17
L22:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v63 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	v56 = base.AtomicRmwAdd32(m, v51, int32(4), int32(-1))
	if v56 != 0 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
	m.T0[v58].(func(*base.Module, int32))(m, v51)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v51)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L4
	} else {
		goto L26
	}
L26:
	;
	goto L22
L27:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if v75 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	v68 = base.AtomicRmwAdd32(m, v63, int32(4), int32(-1))
	if v68 != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4)))
	m.T0[v70].(func(*base.Module, int32))(m, v63)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L4
	} else {
		goto L30
	}
L30:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v63)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L4
	} else {
		goto L31
	}
L31:
	;
	goto L27
L32:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v87 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	v80 = base.AtomicRmwAdd32(m, v75, int32(4), int32(-1))
	if v80 != 0 {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
	m.T0[v82].(func(*base.Module, int32))(m, v75)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L4
	} else {
		goto L35
	}
L35:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v75)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	goto L32
L37:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v99 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L38:
	;
	v92 = base.AtomicRmwAdd32(m, v87, int32(4), int32(-1))
	if v92 != 0 {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4)))
	m.T0[v94].(func(*base.Module, int32))(m, v87)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L4
	} else {
		goto L40
	}
L40:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v87)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L4
	} else {
		goto L41
	}
L41:
	;
	goto L37
L42:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v111 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	v104 = base.AtomicRmwAdd32(m, v99, int32(4), int32(-1))
	if v104 != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	m.T0[v106].(func(*base.Module, int32))(m, v99)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L4
	} else {
		goto L45
	}
L45:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v99)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L4
	} else {
		goto L46
	}
L46:
	;
	goto L42
L47:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v123 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L48:
	;
	v116 = base.AtomicRmwAdd32(m, v111, int32(4), int32(-1))
	if v116 != 0 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	m.T0[v118].(func(*base.Module, int32))(m, v111)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L4
	} else {
		goto L50
	}
L50:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v111)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L4
	} else {
		goto L51
	}
L51:
	;
	goto L47
L52:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v135 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	v128 = base.AtomicRmwAdd32(m, v123, int32(4), int32(-1))
	if v128 != 0 {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
	m.T0[v130].(func(*base.Module, int32))(m, v123)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L4
	} else {
		goto L55
	}
L55:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v123)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L4
	} else {
		goto L56
	}
L56:
	;
	goto L52
L57:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v147 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L58:
	;
	v140 = base.AtomicRmwAdd32(m, v135, int32(4), int32(-1))
	if v140 != 0 {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4)))
	m.T0[v142].(func(*base.Module, int32))(m, v135)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L4
	} else {
		goto L60
	}
L60:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v135)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L4
	} else {
		goto L61
	}
L61:
	;
	goto L57
L62:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v159 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L63:
	;
	v152 = base.AtomicRmwAdd32(m, v147, int32(4), int32(-1))
	if v152 != 0 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4)))
	m.T0[v154].(func(*base.Module, int32))(m, v147)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L4
	} else {
		goto L65
	}
L65:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v147)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L4
	} else {
		goto L66
	}
L66:
	;
	goto L62
L67:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v171 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	v164 = base.AtomicRmwAdd32(m, v159, int32(4), int32(-1))
	if v164 != 0 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
	m.T0[v166].(func(*base.Module, int32))(m, v159)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L4
	} else {
		goto L70
	}
L70:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v159)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L4
	} else {
		goto L71
	}
L71:
	;
	goto L67
L72:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v183 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L73:
	;
	v176 = base.AtomicRmwAdd32(m, v171, int32(4), int32(-1))
	if v176 != 0 {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 4)))
	m.T0[v178].(func(*base.Module, int32))(m, v171)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L4
	} else {
		goto L75
	}
L75:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v171)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L4
	} else {
		goto L76
	}
L76:
	;
	goto L72
L77:
	;
	return
L78:
	;
	v188 = base.AtomicRmwAdd32(m, v183, int32(4), int32(-1))
	if v188 != 0 {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 8, 4)))
	m.T0[v190].(func(*base.Module, int32))(m, v183)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L4
	} else {
		goto L80
	}
L80:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v183)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L4
	} else {
		goto L81
	}
L81:
	;
	goto L77
}
func F__ZNSt3__25dequeIhNS_9allocatorIhEEED2B8ne200100Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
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
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int64
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int64
	_ = v104
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = (v8 - v9) >> (uint(int32(2)) % 32)
	if base.Ui32(int32(3)) <= base.Ui32(v12) {
		v16 = v9
		for {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			if v20 == int32(0) {
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v24 == int32(0) {
				} else {
					v28 = F_malloc_usable_size(m, v20)
					mBase = m.M
					v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
				}
			}
			F_dlfree(m, v20)
			mBase = m.M
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v35 = v33 + int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v35
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v39 = int32(2)
			v40 = (v37 - v35) >> (uint(v39) % 32)
			if base.Ui32(v39) < base.Ui32(v40) {
				v16 = v35
				continue
			} else {
				break
			}
			break
		}
		v44 = v35
		v45 = v37
		v46 = v40
	} else {
		v44 = v9
		v45 = v8
		v46 = v12
	}
	switch v46 - int32(1) {
	case 0:
		v52 = int32(2048)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v52
	case 1:
		v52 = int32(4096)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v52
	default:
	}
	if v44 == v45 {
	} else {
		v57 = v44
		for {
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
			if v61 == int32(0) {
			} else {
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v65 == int32(0) {
				} else {
					v69 = F_malloc_usable_size(m, v61)
					mBase = m.M
					v72 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v69))
				}
			}
			F_dlfree(m, v61)
			mBase = m.M
			v75 = v57 + int32(4)
			if v75 != v45 {
				v57 = v75
				continue
			} else {
				break
			}
			break
		}
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v77 == v78 {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v78 + (v77-v78+int32(3))&int32(-4)
		}
	}
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v92 != 0 {
		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v92 == int32(0) {
		} else {
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v97 == int32(0) {
			} else {
				v101 = F_malloc_usable_size(m, v92)
				mBase = m.M
				v104 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v101))
			}
		}
		F_dlfree(m, v92)
		mBase = m.M
	} else {
	}
	return
}
func F__ZNSt3__25mutex6unlockEv(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	v4 = F___pthread_mutex_unlock(m, l0)
	return
}
func F__ZNSt3__25stoulERKNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPmi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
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
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v110 int64
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int64
	_ = v179
	var v181 int32
	_ = v181
	var v186 int64
	_ = v186
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int64
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int64
	_ = v260
	var v262 int32
	_ = v262
	var v267 int64
	_ = v267
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int64
	_ = v279
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v298 int32
	_ = v298
	var v299 int64
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8573339, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(4))), 0, 1))) = uint8(v18)
	v20 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))) = uint8(v20)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 5, 1))) = uint8(v4)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8573335, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v4
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v30 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v30 < v4 {
		v33 = v29
	} else {
		v33 = l0
	}
	v34 = m.G1
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v36 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v36
	v39 = v13 + int32(12)
	v40 = m.G0
	v42 = v40 - int32(208)
	m.G0 = v42
	base.MemoryFill(m, v42+int32(8), v36, int32(136))
	v51 = int32(4)
	v52 = v42 + int32(144) | v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4))) = int32(60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = int32(64)
	v70 = v33 - v51
	for {
		v75 = v70 + int32(4)
		v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
		if v76 == int32(0) {
			v83 = int32(0)
		} else {
			v80 = F_wcschr(m, v76)
			mBase = m.M
			v83 = base.B2i32(v80 != int32(0))
		}
		if v83 != 0 {
			v70 = v75
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 4))) = v75
	v86 = v42 + int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 104, 8))) = int64(0)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 112, 8))) = base.I64_extend_i32_s(v91 - v92)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 100, 4))) = v96
	v110 = F___intscan(m, v42+int32(8), l2, int32(1), int64(4294967295))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		v298 = int32(m.ExcTag)
		v299 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v13
		v302 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
		if v302 < int32(0) {
			v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
			v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			F___wrap_free(m, v306)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v298)
			m.ExcVals[0] = uint64(v299)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		if v39 != 0 {
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 120, 4)))
			v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
			v116 = v112 + (v113 - v114)
			if v116 != 0 {
				v120 = v75 + v116<<(uint(int32(2))%32)
			} else {
				v120 = v33
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v120
		} else {
		}
		m.G0 = v42 + int32(208)
		v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v35
		if v127 == int32(68) {
			v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
			v132 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
			if v132 < int32(0) {
				v135 = v131
			} else {
				v135 = v132
			}
			v137 = v135 + int32(14)
			if base.Ui32(int32(2147483640)) <= base.Ui32(v137) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v141 = m.ExcPending
				if v141 != 0 {
					v298 = int32(m.ExcTag)
					v299 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v13
					v302 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
					if v302 < int32(0) {
						v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
						v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
						F___wrap_free(m, v306)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v298)
						m.ExcVals[0] = uint64(v299)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if base.Ui32(v137) <= base.Ui32(int32(10)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(24))), 0, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))) = uint8(v137)
					v166 = v13 + int32(16)
					if v135 == int32(0) {
						v175 = v166
					} else {
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
						if v132 < int32(0) {
							v173 = v170
						} else {
							v173 = v13
						}
						base.MemoryCopy(m, v166, v173, v135)
						v175 = v166
					}
					v177 = v135 + v175
					v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652387, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 8))) = v179
					v181 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 14, 1))) = uint8(v181)
					v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652393, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+int32(6))), 0, 8))) = v186
					v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
					v191 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
					if v191 < int32(0) {
						v194 = v188
					} else {
						v194 = v13 + int32(16)
					}
					F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v194)
					mBase = m.M
					v196 = m.ExcPending
					if v196 != 0 {
						v197 = int32(m.ExcTag)
						v198 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v202 = v13 + int32(16)
						v203 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 11, 1))))
						if v203 < int32(0) {
							v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 8, 4)))
							v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
							F___wrap_free(m, v207)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v197)
							m.ExcVals[0] = uint64(v198)
							m.ExcPending = 1
						}
						v298 = int32(m.ExcTag)
						v299 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v302 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
						if v302 < int32(0) {
							v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
							v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							F___wrap_free(m, v306)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v298)
							m.ExcVals[0] = uint64(v299)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v156 = v137 | int32(7) + int32(1)
					v157 = F__Znwm(m, v156)
					mBase = m.M
					v158 = m.ExcPending
					if v158 != 0 {
						v298 = int32(m.ExcTag)
						v299 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v302 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
						if v302 < int32(0) {
							v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
							v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							F___wrap_free(m, v306)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v298)
							m.ExcVals[0] = uint64(v299)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v137
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v157
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v156 | int32(-2147483648)
						if v135 == int32(0) {
							v175 = v157
						} else {
							v166 = v157
							if v135 == int32(0) {
								v175 = v166
							} else {
								v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								if v132 < int32(0) {
									v173 = v170
								} else {
									v173 = v13
								}
								base.MemoryCopy(m, v166, v173, v135)
								v175 = v166
							}
						}
						v177 = v135 + v175
						v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652387, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 8))) = v179
						v181 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 14, 1))) = uint8(v181)
						v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652393, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+int32(6))), 0, 8))) = v186
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
						v191 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
						if v191 < int32(0) {
							v194 = v188
						} else {
							v194 = v13 + int32(16)
						}
						F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v194)
						mBase = m.M
						v196 = m.ExcPending
						if v196 != 0 {
							v197 = int32(m.ExcTag)
							v198 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v202 = v13 + int32(16)
							v203 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 11, 1))))
							if v203 < int32(0) {
								v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 8, 4)))
								v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
								F___wrap_free(m, v207)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v197)
								m.ExcVals[0] = uint64(v198)
								m.ExcPending = 1
							}
							v298 = int32(m.ExcTag)
							v299 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v302 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
							if v302 < int32(0) {
								v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								F___wrap_free(m, v306)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v298)
								m.ExcVals[0] = uint64(v299)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			}
		} else {
			v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
			if v210 != v33 {
				if l1 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = (v210 - v33) >> (uint(int32(2)) % 32)
				} else {
				}
				v315 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
				if v315 < int32(0) {
					v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
					v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					F___wrap_free(m, v319)
					mBase = m.M
				} else {
				}
				m.G0 = v13 + int32(32)
				return base.I32_wrap_i64(v110)
			} else {
				v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
				v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
				if v213 < int32(0) {
					v216 = v212
				} else {
					v216 = v213
				}
				v218 = v216 + int32(15)
				if base.Ui32(int32(2147483640)) <= base.Ui32(v218) {
					F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v222 = m.ExcPending
					if v222 != 0 {
						v298 = int32(m.ExcTag)
						v299 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v302 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
						if v302 < int32(0) {
							v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
							v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							F___wrap_free(m, v306)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v298)
							m.ExcVals[0] = uint64(v299)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if base.Ui32(v218) <= base.Ui32(int32(10)) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(24))), 0, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))) = uint8(v218)
						v247 = v13 + int32(16)
						if v216 == int32(0) {
							v256 = v247
						} else {
							v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							if v213 < int32(0) {
								v254 = v251
							} else {
								v254 = v13
							}
							base.MemoryCopy(m, v247, v254, v216)
							v256 = v247
						}
						v258 = v216 + v256
						v260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559966, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 8))) = v260
						v262 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 15, 1))) = uint8(v262)
						v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559973, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+int32(7))), 0, 8))) = v267
						v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
						v272 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
						if v272 < int32(0) {
							v275 = v269
						} else {
							v275 = v13 + int32(16)
						}
						F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v275)
						mBase = m.M
						v277 = m.ExcPending
						if v277 != 0 {
							v278 = int32(m.ExcTag)
							v279 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v283 = v13 + int32(16)
							v284 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 11, 1))))
							if v284 < int32(0) {
								v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4)))
								v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
								F___wrap_free(m, v288)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v278)
								m.ExcVals[0] = uint64(v279)
								m.ExcPending = 1
							}
							v298 = int32(m.ExcTag)
							v299 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v302 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
							if v302 < int32(0) {
								v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								F___wrap_free(m, v306)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v298)
								m.ExcVals[0] = uint64(v299)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v237 = v218 | int32(7) + int32(1)
						v238 = F__Znwm(m, v237)
						mBase = m.M
						v239 = m.ExcPending
						if v239 != 0 {
							v298 = int32(m.ExcTag)
							v299 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v302 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
							if v302 < int32(0) {
								v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								F___wrap_free(m, v306)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v298)
								m.ExcVals[0] = uint64(v299)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v218
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v238
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v237 | int32(-2147483648)
							if v216 == int32(0) {
								v256 = v238
							} else {
								v247 = v238
								if v216 == int32(0) {
									v256 = v247
								} else {
									v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
									if v213 < int32(0) {
										v254 = v251
									} else {
										v254 = v13
									}
									base.MemoryCopy(m, v247, v254, v216)
									v256 = v247
								}
							}
							v258 = v216 + v256
							v260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559966, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 8))) = v260
							v262 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 15, 1))) = uint8(v262)
							v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559973, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+int32(7))), 0, 8))) = v267
							v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
							v272 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
							if v272 < int32(0) {
								v275 = v269
							} else {
								v275 = v13 + int32(16)
							}
							F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v275)
							mBase = m.M
							v277 = m.ExcPending
							if v277 != 0 {
								v278 = int32(m.ExcTag)
								v279 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								v283 = v13 + int32(16)
								v284 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 11, 1))))
								if v284 < int32(0) {
									v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4)))
									v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
									F___wrap_free(m, v288)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v278)
									m.ExcVals[0] = uint64(v279)
									m.ExcPending = 1
								}
								v298 = int32(m.ExcTag)
								v299 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								v302 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
								if v302 < int32(0) {
									v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
									v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
									F___wrap_free(m, v306)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v298)
									m.ExcVals[0] = uint64(v299)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__26localeC2EPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int64
	_ = v67
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int64
	_ = v105
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v126 int64
	_ = v126
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l1 != 0 {
		v13 = F__Znwm(m, int32(156))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			v82 = v3
			v84 = int32(m.ExcTag)
			v85 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			if l1 == int32(0) {
			} else {
				v90 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))))
				if int32(0) <= v90 {
				} else {
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
					if v94 == int32(0) {
					} else {
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v98 == int32(0) {
						} else {
							v102 = F_malloc_usable_size(m, v94)
							mBase = m.M
							v105 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v102))
						}
					}
					F_dlfree(m, v94)
					mBase = m.M
				}
			}
			{
				m.ExcTag = uint32(v84)
				m.ExcVals[0] = uint64(v85)
				m.ExcPending = 1
			}
			v110 = v82
			v112 = int32(m.ExcTag)
			v113 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			if l1 != 0 {
				if v110 == int32(0) {
				} else {
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v119 == int32(0) {
					} else {
						v123 = F_malloc_usable_size(m, v110)
						mBase = m.M
						v126 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v123))
					}
				}
				F_dlfree(m, v110)
				mBase = m.M
			} else {
			}
			{
				m.ExcTag = uint32(v112)
				m.ExcVals[0] = uint64(v113)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			v15 = F_strlen(m, l1)
			mBase = m.M
			if base.Ui32(int32(2147483640)) <= base.Ui32(v15) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					v110 = v13
					v112 = int32(m.ExcTag)
					v113 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					if l1 != 0 {
						if v110 == int32(0) {
						} else {
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v119 == int32(0) {
							} else {
								v123 = F_malloc_usable_size(m, v110)
								mBase = m.M
								v126 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v123))
							}
						}
						F_dlfree(m, v110)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v112)
						m.ExcVals[0] = uint64(v113)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if base.Ui32(int32(11)) <= base.Ui32(v15) {
					v25 = v15 | int32(7) + int32(1)
					v26 = F__Znwm(m, v25)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						v110 = v13
						v112 = int32(m.ExcTag)
						v113 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						if l1 != 0 {
							if v110 == int32(0) {
							} else {
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v119 == int32(0) {
								} else {
									v123 = F_malloc_usable_size(m, v110)
									mBase = m.M
									v126 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v123))
								}
							}
							F_dlfree(m, v110)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v112)
							m.ExcVals[0] = uint64(v113)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v26
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v15
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v25 | int32(-2147483648)
						v38 = v26
						if v15 == int32(0) {
							v43 = v38
						} else {
							base.MemoryCopy(m, v38, l1, v15)
							v43 = v38
						}
						v46 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v43)), 0, 1))) = uint8(v46)
						v50 = F__ZNSt3__26locale5__impC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m, v13, v10+int32(4))
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							v82 = v13
							v84 = int32(m.ExcTag)
							v85 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							if l1 == int32(0) {
							} else {
								v90 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))))
								if int32(0) <= v90 {
								} else {
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
									if v94 == int32(0) {
									} else {
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v98 == int32(0) {
										} else {
											v102 = F_malloc_usable_size(m, v94)
											mBase = m.M
											v105 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v102))
										}
									}
									F_dlfree(m, v94)
									mBase = m.M
								}
							}
							{
								m.ExcTag = uint32(v84)
								m.ExcVals[0] = uint64(v85)
								m.ExcPending = 1
							}
							v110 = v82
							v112 = int32(m.ExcTag)
							v113 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							if l1 != 0 {
								if v110 == int32(0) {
								} else {
									v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v119 == int32(0) {
									} else {
										v123 = F_malloc_usable_size(m, v110)
										mBase = m.M
										v126 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v123))
									}
								}
								F_dlfree(m, v110)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v112)
								m.ExcVals[0] = uint64(v113)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							v52 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))))
							if v52 < int32(0) {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
								if v56 == int32(0) {
								} else {
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v60 == int32(0) {
									} else {
										v64 = F_malloc_usable_size(m, v56)
										mBase = m.M
										v67 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v64))
									}
								}
								F_dlfree(m, v56)
								mBase = m.M
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
							v72 = base.AtomicRmwAdd32(m, v50, int32(4), int32(1))
							m.G0 = v10 + int32(16)
							return l0
						}
					}
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v15)
					v35 = v10 + int32(4)
					if v15 == int32(0) {
						v43 = v35
					} else {
						v38 = v35
						if v15 == int32(0) {
							v43 = v38
						} else {
							base.MemoryCopy(m, v38, l1, v15)
							v43 = v38
						}
					}
					v46 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v43)), 0, 1))) = uint8(v46)
					v50 = F__ZNSt3__26locale5__impC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m, v13, v10+int32(4))
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						v82 = v13
						v84 = int32(m.ExcTag)
						v85 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						if l1 == int32(0) {
						} else {
							v90 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))))
							if int32(0) <= v90 {
							} else {
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
								if v94 == int32(0) {
								} else {
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v98 == int32(0) {
									} else {
										v102 = F_malloc_usable_size(m, v94)
										mBase = m.M
										v105 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v102))
									}
								}
								F_dlfree(m, v94)
								mBase = m.M
							}
						}
						{
							m.ExcTag = uint32(v84)
							m.ExcVals[0] = uint64(v85)
							m.ExcPending = 1
						}
						v110 = v82
						v112 = int32(m.ExcTag)
						v113 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						if l1 != 0 {
							if v110 == int32(0) {
							} else {
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v119 == int32(0) {
								} else {
									v123 = F_malloc_usable_size(m, v110)
									mBase = m.M
									v126 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v123))
								}
							}
							F_dlfree(m, v110)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v112)
							m.ExcVals[0] = uint64(v113)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						v52 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))))
						if v52 < int32(0) {
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
							if v56 == int32(0) {
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v60 == int32(0) {
								} else {
									v64 = F_malloc_usable_size(m, v56)
									mBase = m.M
									v67 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v64))
								}
							}
							F_dlfree(m, v56)
							mBase = m.M
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
						v72 = base.AtomicRmwAdd32(m, v50, int32(4), int32(1))
						m.G0 = v10 + int32(16)
						return l0
					}
				}
			}
		}
	} else {
		F__ZNSt3__221__throw_runtime_errorEPKc(m, int32(8575114))
		mBase = m.M
		v79 = m.ExcPending
		if v79 != 0 {
			v82 = v3
			v84 = int32(m.ExcTag)
			v85 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			if l1 == int32(0) {
			} else {
				v90 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))))
				if int32(0) <= v90 {
				} else {
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
					if v94 == int32(0) {
					} else {
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v98 == int32(0) {
						} else {
							v102 = F_malloc_usable_size(m, v94)
							mBase = m.M
							v105 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v102))
						}
					}
					F_dlfree(m, v94)
					mBase = m.M
				}
			}
			{
				m.ExcTag = uint32(v84)
				m.ExcVals[0] = uint64(v85)
				m.ExcPending = 1
			}
			v110 = v82
			v112 = int32(m.ExcTag)
			v113 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			if l1 != 0 {
				if v110 == int32(0) {
				} else {
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v119 == int32(0) {
					} else {
						v123 = F_malloc_usable_size(m, v110)
						mBase = m.M
						v126 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v123))
					}
				}
				F_dlfree(m, v110)
				mBase = m.M
			} else {
			}
			{
				m.ExcTag = uint32(v112)
				m.ExcVals[0] = uint64(v113)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__26vectorI12node_visit_t12ut_allocatorIS1_Lb1EEE9push_backB8ne200100ERKS1_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v15 int32
	_ = v15
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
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
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v46 int32
	_ = v46
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v71 int32
	_ = v71
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v101 int64
	_ = v101
	var v105 int32
	_ = v105
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v8) < base.Ui32(v9) {
		v11 = int32(16)
		v15 = int32(0)
		base.Simd_p_fx42(m, l1, v8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v8 + int32(32)
		return
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v23 = v8 - v22
		v27 = v23>>(uint(int32(5))%32) + int32(1)
		if base.Ui32(v27) < base.Ui32(int32(134217728)) {
			v31 = v9 - v22
			v33 = v31 >> (uint(int32(4)) % 32)
			if base.Ui32(v27) < base.Ui32(v33) {
				v35 = v33
			} else {
				v35 = v27
			}
			if base.Ui32(int32(2147483616)) <= base.Ui32(v31) {
				v38 = int32(134217727)
			} else {
				v38 = v35
			}
			v39 = F__ZN12ut_allocatorI12node_visit_tLb1EE8allocateEmPKS0_jbb(m, v38)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return
			} else {
				v41 = v39 + v23
				v42 = int32(16)
				v46 = int32(0)
				base.Simd_p_fx42(m, l1, v41)
				v54 = v41 + int32(32)
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v58 = v41 + (v55 - v56)
				if v55 != v56 {
					v61 = v58
					v62 = v55
					for {
						v67 = int32(16)
						v71 = int32(0)
						base.Simd_p_fx42(m, v62, v61)
						v75 = int32(32)
						v78 = v62 + v75
						if v78 != v56 {
							v61 = v61 + v75
							v62 = v78
							continue
						} else {
							break
						}
						break
					}
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v83 = v80
				} else {
					v83 = v55
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v39 + v38<<(uint(int32(5))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v54
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v58
				if v83 != 0 {
					if v83 == int32(0) {
					} else {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v94 == int32(0) {
						} else {
							v98 = F_malloc_usable_size(m, v83)
							mBase = m.M
							v101 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v98))
						}
					}
					F_dlfree(m, v83)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v54
				return
			}
		} else {
			F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v105 = m.ExcPending
			if v105 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNSt3__27codecvtIwc11__mbstate_tEC2EPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int64
	_ = v54
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16501280)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2 - int32(1)
	v14 = F___newlocale(m, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		v80 = int32(m.ExcTag)
		v81 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		{
			m.ExcTag = uint32(v80)
			m.ExcVals[0] = uint64(v81)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v14
		if v14 != 0 {
			m.G0 = v7 + int32(32)
			return l0
		} else {
			v19 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v7+int32(8), l1)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				v80 = int32(m.ExcTag)
				v81 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				{
					m.ExcTag = uint32(v80)
					m.ExcVals[0] = uint64(v81)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m, v7+int32(20), int32(8918031), v19)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 11, 1))))
					if v61 < int32(0) {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
						if v65 == int32(0) {
						} else {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v69 == int32(0) {
							} else {
								v73 = F_malloc_usable_size(m, v65)
								mBase = m.M
								v76 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v73))
							}
						}
						F_dlfree(m, v65)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v57)
						m.ExcVals[0] = uint64(v58)
						m.ExcPending = 1
					}
					v80 = int32(m.ExcTag)
					v81 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					{
						m.ExcTag = uint32(v80)
						m.ExcVals[0] = uint64(v81)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
					v29 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))))
					if v29 < int32(0) {
						v32 = v26
					} else {
						v32 = v7 + int32(20)
					}
					F__ZNSt3__221__throw_runtime_errorEPKc(m, v32)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						v35 = int32(m.ExcTag)
						v36 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v39 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))))
						if v39 < int32(0) {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
							if v43 == int32(0) {
							} else {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v47 == int32(0) {
								} else {
									v51 = F_malloc_usable_size(m, v43)
									mBase = m.M
									v54 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v51))
								}
							}
							F_dlfree(m, v43)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v35)
							m.ExcVals[0] = uint64(v36)
							m.ExcPending = 1
						}
						v57 = int32(m.ExcTag)
						v58 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 11, 1))))
						if v61 < int32(0) {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
							if v65 == int32(0) {
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v69 == int32(0) {
								} else {
									v73 = F_malloc_usable_size(m, v65)
									mBase = m.M
									v76 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v73))
								}
							}
							F_dlfree(m, v65)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
						v80 = int32(m.ExcTag)
						v81 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						{
							m.ExcTag = uint32(v80)
							m.ExcVals[0] = uint64(v81)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__27codecvtIwc11__mbstate_tED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v63 int32
	_ = v63
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16501280)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v11&int32(1) != 0 {
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
		if v8 == v37 {
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if base.B2i32(v39 != int32(0))&base.B2i32(v39 != int32(8960504))&base.B2i32(v39 != int32(8960528))&base.B2i32(v39 != int32(27462128))&base.B2i32(v39 != int32(27462152)) != 0 {
				F_dlfree(m, v39)
				mBase = m.M
			} else {
			}
		}
		return l0
	} else {
		v15 = F___cxa_guard_acquire(m, int32(27462348))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v15 == int32(0) {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
				if v8 == v37 {
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if base.B2i32(v39 != int32(0))&base.B2i32(v39 != int32(8960504))&base.B2i32(v39 != int32(8960528))&base.B2i32(v39 != int32(27462128))&base.B2i32(v39 != int32(27462152)) != 0 {
						F_dlfree(m, v39)
						mBase = m.M
					} else {
					}
				}
				return l0
			} else {
				v20 = F___newlocale(m, int32(8796173))
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					v22 = int32(m.ExcTag)
					v23 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v5
					F___cxa_guard_abort(m, int32(27462348))
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
					} else {
						{
							m.ExcTag = uint32(v22)
							m.ExcVals[0] = uint64(v23)
							m.ExcPending = 1
						}
					}
					m.ExcPending = 0
					m.G0 = v5
					F__ZSt9terminatev(m)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v20
					F___cxa_guard_release(m, int32(27462348))
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						m.ExcPending = 0
						m.G0 = v5
						F__ZSt9terminatev(m)
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
						if v8 == v37 {
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if base.B2i32(v39 != int32(0))&base.B2i32(v39 != int32(8960504))&base.B2i32(v39 != int32(8960528))&base.B2i32(v39 != int32(27462128))&base.B2i32(v39 != int32(27462152)) != 0 {
								F_dlfree(m, v39)
								mBase = m.M
							} else {
							}
						}
						return l0
					}
				}
			}
		}
	}
}
func F__ZNSt3__28numpunctIwED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16501368)
	v4 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))))
	if v4 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		F___wrap_free(m, v8)
		mBase = m.M
	} else {
	}
	if l0 == int32(0) {
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
		if v13 == int32(0) {
		} else {
			v17 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v20 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v17))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}
func F__ZNSt3__29basic_iosIcNS_11char_traitsIcEEE7copyfmtERKS3_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	if l0 != l1 {
		F__ZNSt3__28ios_base16__call_callbacksENS0_5eventE(m, l0, int32(0))
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return int32(0)
		} else {
			F__ZNSt3__28ios_base7copyfmtERKS0_(m, l0, l1)
			mBase = m.M
			v10 = m.ExcPending
			if v10 != 0 {
				return int32(0)
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v11
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v13
				v15 = int32(80)
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v15)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v15)), 0, 1))) = uint8(v19)
				F__ZNSt3__28ios_base16__call_callbacksENS0_5eventE(m, l0, int32(2))
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v24
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					F__ZNSt3__28ios_base5clearEj(m, l0, v26)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						return l0
					}
				}
			}
		}
	} else {
		return l0
	}
}
func F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var __phi80 int32
	_ = __phi80
	var v85 int32
	_ = v85
	var __phi85 int32
	_ = __phi85
	var v95 int32
	_ = v95
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var __phi122 int32
	_ = __phi122
	var v123 int32
	_ = v123
	var __phi123 int32
	_ = __phi123
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v161 int32
	_ = v161
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v23 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v23 < int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v29 = int32(0)
	goto L3
L3:
	;
	switch l3 {
	case 0:
		goto L10
	case 1:
		goto L9
	default:
		goto L8
	}
L4:
	;
	v26 = v22
	goto L6
L5:
	;
	v26 = v23
	goto L6
L6:
	;
	v29 = base.B2i32(v26 == int32(4))
	goto L3
L7:
	;
	m.G0 = v20 + int32(16)
	return
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(67109634)
	goto L7
L9:
	;
	switch l5 {
	case 0:
		goto L114
	case 1:
		goto L113
	case 2:
		goto L112
	case 3:
		goto L111
	case 4:
		goto L110
	default:
		goto L8
	}
L10:
	;
	if v29 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v31 = v20 + int32(8)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v33 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	v35 = base.B2i32(v33 < int32(0))
	if v33 < int32(0) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	goto L13
L13:
	;
	switch l5 {
	case 0:
		goto L63
	case 1:
		goto L62
	case 2:
		goto L61
	case 3:
		goto L60
	case 4:
		goto L59
	default:
		goto L8
	}
L14:
	;
	goto L13
L15:
	;
	v36 = v32
	goto L17
L16:
	;
	v36 = l1
	goto L17
L17:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v33 < int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v38 = v37
	goto L20
L19:
	;
	v38 = v33
	goto L20
L20:
	;
	v41 = v36 + v38<<(uint(int32(2))%32)
	v43 = v36 + int32(12)
	if v43 == v36 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v41
	goto L14
L22:
	;
	goto L23
L23:
	;
	if v43 == v41 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v36
	goto L14
L25:
	;
	goto L26
L26:
	;
	v51 = v36 + int32(4)
	if v43 == v51 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v187
	goto L14
L28:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v54 = v41 - v43
	if v54 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	if v41 == v36+int32(16) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	base.MemoryCopy(m, v36, v51, v54)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v56 = v54 + v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v53
	v187 = v56
	goto L27
L34:
	;
	v62 = v41 - int32(4)
	v63 = v62 - v36
	v64 = v41 - v63
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v62 == v36 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v71 = v43 - v36
	v72 = int32(2)
	v73 = v71 >> (uint(v72) % 32)
	v74 = v41 - v43
	v76 = v74 >> (uint(v72) % 32)
	if v73 != v76 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v65
	v187 = v64
	goto L27
L38:
	;
	if v63 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	base.MemoryCopy(m, v64, v36, v63)
	goto L37
L40:
	;
	__phi80 = v73
	__phi85 = v76
	v80 = __phi80
	v85 = __phi85
	goto L43
L41:
	;
	goto L42
L42:
	;
	v161 = int32(0)
	goto L55
L43:
	;
	v95 = base.I32_rem_s(v80, v85)
	if v95 != 0 {
		__phi80 = v85
		__phi85 = v95
		v80 = __phi80
		v85 = __phi85
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v110 = v36 + v85<<(uint(int32(2))%32)
	goto L46
L45:
	;
	goto L44
L46:
	;
	v117 = v110 - int32(4)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	__phi122 = v117 + v71
	__phi123 = v117
	v122 = __phi122
	v123 = __phi123
	goto L48
L47:
	;
	v187 = v36 + v74
	goto L27
L48:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = v137
	v141 = int32(2)
	v142 = (v41 - v122) >> (uint(v141) % 32)
	if v73 < v142 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = v119
	if v36 != v117 {
		v110 = v117
		goto L46
	} else {
		goto L54
	}
L50:
	;
	v148 = v122 + v71
	goto L52
L51:
	;
	v148 = v36 + (v73-v142)<<(uint(v141)%32)
	goto L52
L52:
	;
	if v148 != v117 {
		__phi122 = v148
		__phi123 = v122
		v122 = __phi122
		v123 = __phi123
		goto L48
	} else {
		goto L53
	}
L53:
	;
	goto L49
L54:
	;
	goto L47
L55:
	;
	v171 = v161 + v36
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v173 = v43 + v161
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = v172
	if v171+int32(4) == v43 {
		v187 = v43
		goto L27
	} else {
		goto L57
	}
L56:
	;
	v187 = v43
	goto L27
L57:
	;
	v180 = int32(4)
	if v173+v180 != v41 {
		v161 = v161 + v180
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	v319 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v319)
	v321 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v321)
	switch l4 {
	case 0:
		goto L102
	case 1:
		goto L101
	case 2:
		goto L100
	default:
		goto L8
	}
L60:
	;
	v295 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v295)
	v297 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v297)
	switch l4 {
	case 0:
		goto L92
	case 1:
		goto L91
	case 2:
		goto L90
	default:
		goto L8
	}
L61:
	;
	v269 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v269)
	v271 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v271)
	switch l4 {
	case 0:
		goto L80
	case 1:
		goto L79
	case 2:
		goto L78
	default:
		goto L8
	}
L62:
	;
	v245 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v245)
	v247 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v247)
	switch l4 {
	case 0:
		goto L70
	case 1:
		goto L69
	case 2:
		goto L68
	default:
		goto L8
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(33555459)
	switch l4 {
	case 0, 2:
		goto L7
	case 1:
		goto L64
	default:
		goto L8
	}
L64:
	;
	if v29 != 0 {
		goto L7
	} else {
		goto L65
	}
L65:
	;
	v243 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmmw(m, l1, int32(0), int32(1), int32(32))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	return
L67:
	;
	goto L7
L68:
	;
	v258 = int32(1025)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v258)
	if v29 == int32(0) {
		goto L7
	} else {
		goto L73
	}
L69:
	;
	v251 = int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v251)
	if v29 != 0 {
		goto L7
	} else {
		goto L71
	}
L70:
	;
	v249 = int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v249)
	goto L7
L71:
	;
	v256 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmmw(m, l1, int32(0), int32(1), int32(32))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L66
	} else {
		goto L72
	}
L72:
	;
	goto L7
L73:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v263 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v263 < int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v266 = v262
	goto L76
L75:
	;
	v266 = l1
	goto L76
L76:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE5eraseB8ne200100ENS_11__wrap_iterIPKwEE(m, l1, v266)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L66
	} else {
		goto L77
	}
L77:
	;
	goto L7
L78:
	;
	v284 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v284)
	if v29 == int32(0) {
		goto L7
	} else {
		goto L85
	}
L79:
	;
	if v29 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v273 = int32(512)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v273)
	goto L7
L81:
	;
	v280 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmmw(m, l1, int32(0), int32(1), int32(32))
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L66
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v282 = int32(512)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v282)
	goto L7
L84:
	;
	goto L83
L85:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v289 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v289 < int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v292 = v288
	goto L88
L87:
	;
	v292 = l1
	goto L88
L88:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE5eraseB8ne200100ENS_11__wrap_iterIPKwEE(m, l1, v292)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L66
	} else {
		goto L89
	}
L89:
	;
	goto L7
L90:
	;
	v312 = int32(3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v312)
	if v29 != 0 {
		goto L7
	} else {
		goto L98
	}
L91:
	;
	v301 = int32(769)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v301)
	if v29 == int32(0) {
		goto L7
	} else {
		goto L93
	}
L92:
	;
	v299 = int32(768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v299)
	goto L7
L93:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v306 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v306 < int32(0) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v309 = v305
	goto L96
L95:
	;
	v309 = l1
	goto L96
L96:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE5eraseB8ne200100ENS_11__wrap_iterIPKwEE(m, l1, v309)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L66
	} else {
		goto L97
	}
L97:
	;
	goto L7
L98:
	;
	v317 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmmw(m, l1, int32(0), int32(1), int32(32))
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L66
	} else {
		goto L99
	}
L99:
	;
	goto L7
L100:
	;
	v332 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v332)
	if v29 == int32(0) {
		goto L7
	} else {
		goto L105
	}
L101:
	;
	v325 = int32(512)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v325)
	if v29 != 0 {
		goto L7
	} else {
		goto L103
	}
L102:
	;
	v323 = int32(512)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v323)
	goto L7
L103:
	;
	v330 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmmw(m, l1, int32(0), int32(1), int32(32))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L66
	} else {
		goto L104
	}
L104:
	;
	goto L7
L105:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v337 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v337 < int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v340 = v336
	goto L108
L107:
	;
	v340 = l1
	goto L108
L108:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE5eraseB8ne200100ENS_11__wrap_iterIPKwEE(m, l1, v340)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L66
	} else {
		goto L109
	}
L109:
	;
	goto L7
L110:
	;
	v455 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v455)
	v457 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v457)
	switch l4 {
	case 0:
		goto L159
	case 1:
		goto L158
	case 2:
		goto L157
	default:
		goto L8
	}
L111:
	;
	v420 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v420)
	v422 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v422)
	switch l4 {
	case 0:
		goto L146
	case 1:
		goto L145
	case 2:
		goto L144
	default:
		goto L8
	}
L112:
	;
	v385 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v385)
	v387 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v387)
	switch l4 {
	case 0:
		goto L133
	case 1:
		goto L132
	case 2:
		goto L131
	default:
		goto L8
	}
L113:
	;
	v350 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v350)
	v352 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v352)
	switch l4 {
	case 0:
		goto L120
	case 1:
		goto L119
	case 2:
		goto L118
	default:
		goto L8
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(67109379)
	switch l4 {
	case 0, 2:
		goto L7
	case 1:
		goto L115
	default:
		goto L8
	}
L115:
	;
	if v29 != 0 {
		goto L7
	} else {
		goto L116
	}
L116:
	;
	v348 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmmw(m, l1, int32(0), int32(1), int32(32))
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L66
	} else {
		goto L117
	}
L117:
	;
	goto L7
L118:
	;
	v361 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v361)
	if v29 == int32(0) {
		goto L7
	} else {
		goto L123
	}
L119:
	;
	v356 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v356)
	if v29 != 0 {
		goto L7
	} else {
		goto L121
	}
L120:
	;
	v354 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v354)
	goto L7
L121:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9push_backEw(m, l1, int32(32))
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L66
	} else {
		goto L122
	}
L122:
	;
	goto L7
L123:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v366 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v366 < int32(0) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v369 = v365
	goto L126
L125:
	;
	v369 = v366
	goto L126
L126:
	;
	v371 = v369 - int32(1)
	if v366 < int32(0) {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v371<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	goto L7
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v371
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v379 = v375
	goto L127
L129:
	;
	goto L130
L130:
	;
	v377 = v371 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))) = uint8(v377)
	v379 = l1
	goto L127
L131:
	;
	v396 = int32(260)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v396)
	if v29 == int32(0) {
		goto L7
	} else {
		goto L136
	}
L132:
	;
	v391 = int32(1024)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v391)
	if v29 != 0 {
		goto L7
	} else {
		goto L134
	}
L133:
	;
	v389 = int32(1024)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v389)
	goto L7
L134:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9push_backEw(m, l1, int32(32))
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L66
	} else {
		goto L135
	}
L135:
	;
	goto L7
L136:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v401 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v401 < int32(0) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v404 = v400
	goto L139
L138:
	;
	v404 = v401
	goto L139
L139:
	;
	v406 = v404 - int32(1)
	if v401 < int32(0) {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414+v406<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	goto L7
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v406
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v414 = v410
	goto L140
L142:
	;
	goto L143
L143:
	;
	v412 = v406 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))) = uint8(v412)
	v414 = l1
	goto L140
L144:
	;
	v431 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v431)
	if v29 == int32(0) {
		goto L7
	} else {
		goto L149
	}
L145:
	;
	v426 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v426)
	if v29 != 0 {
		goto L7
	} else {
		goto L147
	}
L146:
	;
	v424 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v424)
	goto L7
L147:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9push_backEw(m, l1, int32(32))
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L66
	} else {
		goto L148
	}
L148:
	;
	goto L7
L149:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v436 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v436 < int32(0) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v439 = v435
	goto L152
L151:
	;
	v439 = v436
	goto L152
L152:
	;
	v441 = v439 - int32(1)
	if v436 < int32(0) {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449+v441<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	goto L7
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v441
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v449 = v445
	goto L153
L155:
	;
	goto L156
L156:
	;
	v447 = v441 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))) = uint8(v447)
	v449 = l1
	goto L153
L157:
	;
	v485 = int32(768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v485)
	if v29 != 0 {
		goto L7
	} else {
		goto L168
	}
L158:
	;
	v461 = int32(259)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v461)
	if v29 == int32(0) {
		goto L7
	} else {
		goto L160
	}
L159:
	;
	v459 = int32(3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 2))) = uint16(v459)
	goto L7
L160:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v466 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v466 < int32(0) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v469 = v465
	goto L163
L162:
	;
	v469 = v466
	goto L163
L163:
	;
	v471 = v469 - int32(1)
	if v466 < int32(0) {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479+v471<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	goto L7
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v471
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v479 = v475
	goto L164
L166:
	;
	goto L167
L167:
	;
	v477 = v471 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))) = uint8(v477)
	v479 = l1
	goto L164
L168:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9push_backEw(m, l1, int32(32))
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L66
	} else {
		goto L169
	}
L169:
	;
	goto L7
}
func F__ZNSt3__2L12utf8_to_ucs4EPKhS1_RS1_PjS3_RS3_mNS_12codecvt_modeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v158 int32
	_ = v158
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v227 int32
	_ = v227
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0
	if l1-l0 < int32(3) {
		v34 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v34) < base.Ui32(l1) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	if l7&int32(4) == int32(0) {
		v34 = l0
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v22 != int32(239) {
		v34 = l0
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v25 != int32(187) {
		v34 = l0
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if v28 != int32(191) {
		v34 = l0
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v32 = l0 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v32
	v34 = v32
	goto L1
L7:
	;
	return v227
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v37 = v34
	v40 = v36
	goto L11
L9:
	;
	goto L10
L10:
	;
	v227 = int32(0)
	goto L7
L11:
	;
	v49 = int32(1)
	if base.Ui32(l4) <= base.Ui32(v40) {
		v227 = v49
		goto L7
	} else {
		goto L13
	}
L12:
	;
	goto L10
L13:
	;
	v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	v53 = v51 & int32(255)
	if int32(0) <= v51 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v196
	v201 = v37 + v199
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v201
	v204 = v40 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v204
	if base.Ui32(v201) < base.Ui32(l1) {
		v37 = v201
		v40 = v204
		goto L11
	} else {
		goto L64
	}
L15:
	;
	if base.Ui32(v53) <= base.Ui32(l6) {
		v196 = v53
		v199 = int32(1)
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if base.Ui32(v51) < base.Ui32(int32(-62)) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	return int32(2)
L19:
	;
	return int32(2)
L20:
	;
	goto L21
L21:
	;
	if base.Ui32(v51) <= base.Ui32(int32(-33)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	if l1-v37 < int32(2) {
		v227 = v49
		goto L7
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v51) <= base.Ui32(int32(-17)) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v69 = int32(2)
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1, 1))))
	if v70&int32(192) != int32(128) {
		v227 = v69
		goto L7
	} else {
		goto L26
	}
L26:
	;
	v82 = v70&int32(63) | v53<<(uint(int32(6))%32)&int32(1984)
	if base.Ui32(v82) <= base.Ui32(l6) {
		v196 = v82
		v199 = int32(2)
		goto L14
	} else {
		goto L27
	}
L27:
	;
	v227 = v69
	goto L7
L28:
	;
	v86 = l1 - v37
	if v86 < int32(2) {
		v227 = v49
		goto L7
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v51) {
		goto L44
	} else {
		goto L45
	}
L31:
	;
	v89 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1, 1))))
	switch v53 - int32(224) {
	case 0:
		goto L35
	default:
		goto L33
	case 13:
		goto L34
	}
L32:
	;
	if v86 == int32(2) {
		v227 = v49
		goto L7
	} else {
		goto L39
	}
L33:
	;
	if v89 <= int32(-65) {
		goto L32
	} else {
		goto L38
	}
L34:
	;
	if v89 < int32(-96) {
		goto L32
	} else {
		goto L37
	}
L35:
	;
	if v89&int32(-32) == int32(-96) {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	return int32(2)
L37:
	;
	return int32(2)
L38:
	;
	return int32(2)
L39:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2, 1))))
	if v108&int32(192) != int32(128) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	return int32(2)
L41:
	;
	goto L42
L42:
	;
	v116 = int32(63)
	v127 = v108&v116 | (v53<<(uint(int32(12))%32)&int32(61440) | v89&v116<<(uint(int32(6))%32))
	if base.Ui32(l6) < base.Ui32(v127) {
		v227 = int32(2)
		goto L7
	} else {
		goto L43
	}
L43:
	;
	v196 = v127
	v199 = int32(3)
	goto L14
L44:
	;
	return int32(2)
L45:
	;
	goto L46
L46:
	;
	v134 = l1 - v37
	if v134 < int32(2) {
		v227 = v49
		goto L7
	} else {
		goto L47
	}
L47:
	;
	v137 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1, 1))))
	switch v53 - int32(240) {
	case 0:
		goto L51
	default:
		goto L49
	case 4:
		goto L50
	}
L48:
	;
	if v134 == int32(2) {
		v227 = v49
		goto L7
	} else {
		goto L55
	}
L49:
	;
	if v137 <= int32(-65) {
		goto L48
	} else {
		goto L54
	}
L50:
	;
	if v137 < int32(-112) {
		goto L48
	} else {
		goto L53
	}
L51:
	;
	if base.Ui32((v137+int32(112))&int32(255)) < base.Ui32(int32(48)) {
		goto L48
	} else {
		goto L52
	}
L52:
	;
	return int32(2)
L53:
	;
	return int32(2)
L54:
	;
	return int32(2)
L55:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2, 1))))
	if v158&int32(192) != int32(128) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	return int32(2)
L57:
	;
	goto L58
L58:
	;
	if v134 == int32(3) {
		v227 = v49
		goto L7
	} else {
		goto L59
	}
L59:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 3, 1))))
	if v167&int32(192) != int32(128) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	return int32(2)
L61:
	;
	goto L62
L62:
	;
	v175 = int32(63)
	v191 = v167&v175 | (v158<<(uint(int32(6))%32)&int32(4032) | (v53<<(uint(int32(18))%32)&int32(1835008) | v137&v175<<(uint(int32(12))%32)))
	if base.Ui32(l6) < base.Ui32(v191) {
		v227 = int32(2)
		goto L7
	} else {
		goto L63
	}
L63:
	;
	v196 = v191
	v199 = int32(4)
	goto L14
L64:
	;
	goto L12
}
func F__ZNSt3__2L13utf8_to_utf16EPKhS1_RS1_PjS3_RS3_mNS_12codecvt_modeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v71 int32
	_ = v71
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v132 int32
	_ = v132
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v165 int32
	_ = v165
	var v174 int32
	_ = v174
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v269 int32
	_ = v269
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0
	if l1-l0 < int32(3) {
		v35 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v35) < base.Ui32(l1) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	if l7&int32(4) == int32(0) {
		v35 = l0
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v23 != int32(239) {
		v35 = l0
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v26 != int32(187) {
		v35 = l0
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if v29 != int32(191) {
		v35 = l0
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v33 = l0 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v33
	v35 = v33
	goto L1
L7:
	;
	return v269
L8:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v38 = v35
	v41 = v37
	goto L11
L9:
	;
	goto L10
L10:
	;
	v269 = int32(0)
	goto L7
L11:
	;
	v51 = int32(1)
	if base.Ui32(l4) <= base.Ui32(v41) {
		v269 = v51
		goto L7
	} else {
		goto L13
	}
L12:
	;
	goto L10
L13:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if base.Ui32(l6) < base.Ui32(v53) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(2)
L15:
	;
	goto L16
L16:
	;
	if int32(0) <= base.I32_extend8_s(v53) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v241 = v232 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v241
	v243 = v38 + v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v243
	if base.Ui32(v243) < base.Ui32(l1) {
		v38 = v243
		v41 = v241
		goto L11
	} else {
		goto L69
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v53
	v232 = v41
	v239 = int32(1)
	goto L17
L19:
	;
	goto L20
L20:
	;
	if base.Ui32(v53) < base.Ui32(int32(194)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	return int32(2)
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(v53) <= base.Ui32(int32(223)) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	if l1-v38 < int32(2) {
		v269 = v51
		goto L7
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	if base.Ui32(v53) <= base.Ui32(int32(239)) {
		goto L32
	} else {
		goto L33
	}
L27:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	if v71&int32(192) != int32(128) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(2)
L29:
	;
	goto L30
L30:
	;
	v85 = v71&int32(63) | v53<<(uint(int32(6))%32)&int32(1984)
	if base.Ui32(l6) < base.Ui32(v85) {
		v269 = int32(2)
		goto L7
	} else {
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v85
	v232 = v41
	v239 = int32(2)
	goto L17
L32:
	;
	v91 = l1 - v38
	if v91 < int32(2) {
		v269 = v51
		goto L7
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	if base.Ui32(int32(244)) < base.Ui32(v53) {
		goto L48
	} else {
		goto L49
	}
L35:
	;
	v94 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	switch v53 - int32(224) {
	case 0:
		goto L39
	default:
		goto L37
	case 13:
		goto L38
	}
L36:
	;
	if v91 == int32(2) {
		v269 = v51
		goto L7
	} else {
		goto L43
	}
L37:
	;
	if v94 <= int32(-65) {
		goto L36
	} else {
		goto L42
	}
L38:
	;
	if v94 < int32(-96) {
		goto L36
	} else {
		goto L41
	}
L39:
	;
	if v94&int32(-32) == int32(-96) {
		goto L36
	} else {
		goto L40
	}
L40:
	;
	return int32(2)
L41:
	;
	return int32(2)
L42:
	;
	return int32(2)
L43:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))))
	if v113&int32(192) != int32(128) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	return int32(2)
L45:
	;
	goto L46
L46:
	;
	v121 = int32(63)
	v132 = v113&v121 | (v53<<(uint(int32(12))%32)&int32(61440) | v94&v121<<(uint(int32(6))%32))
	if base.Ui32(l6) < base.Ui32(v132) {
		v269 = int32(2)
		goto L7
	} else {
		goto L47
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v132
	v232 = v41
	v239 = int32(3)
	goto L17
L48:
	;
	return int32(2)
L49:
	;
	goto L50
L50:
	;
	v140 = l1 - v38
	if v140 < int32(2) {
		v269 = v51
		goto L7
	} else {
		goto L51
	}
L51:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	v144 = base.I32_extend8_s(v143)
	switch v53 - int32(240) {
	case 0:
		goto L55
	default:
		goto L53
	case 4:
		goto L54
	}
L52:
	;
	if v140 == int32(2) {
		v269 = v51
		goto L7
	} else {
		goto L59
	}
L53:
	;
	if v144 <= int32(-65) {
		goto L52
	} else {
		goto L58
	}
L54:
	;
	if v144 < int32(-112) {
		goto L52
	} else {
		goto L57
	}
L55:
	;
	if base.Ui32((v144+int32(112))&int32(255)) < base.Ui32(int32(48)) {
		goto L52
	} else {
		goto L56
	}
L56:
	;
	return int32(2)
L57:
	;
	return int32(2)
L58:
	;
	return int32(2)
L59:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))))
	if v165&int32(192) != int32(128) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	return int32(2)
L61:
	;
	goto L62
L62:
	;
	if v140 == int32(3) {
		v269 = v51
		goto L7
	} else {
		goto L63
	}
L63:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 3, 1))))
	if v174&int32(192) != int32(128) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	return int32(2)
L65:
	;
	goto L66
L66:
	;
	if l4-v41 < int32(5) {
		v269 = v51
		goto L7
	} else {
		goto L67
	}
L67:
	;
	v186 = v174 & int32(63)
	v188 = v165 << (uint(int32(6)) % 32)
	v196 = v53 & int32(7)
	if base.Ui32(l6) < base.Ui32(v186|(v188&int32(4032)|(v143<<(uint(int32(12))%32)&int32(258048)|v196<<(uint(int32(18))%32)))) {
		v269 = int32(2)
		goto L7
	} else {
		goto L68
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v188&int32(960) | v186 | int32(56320)
	v209 = int32(4)
	v214 = v143 << (uint(int32(2)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = int32(base.Ui32(v165)>>(uint(v209)%32))&int32(3) | (v214&int32(192) | v196<<(uint(int32(8))%32) | v214&int32(60)) + int32(-64) | int32(55296)
	v232 = v41 + v209
	v239 = v209
	goto L17
L69:
	;
	goto L12
}
func F__ZNSt3__2L13utf8_to_utf16EPKhS1_RS1_PtS3_RS3_mNS_12codecvt_modeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v71 int32
	_ = v71
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v165 int32
	_ = v165
	var v174 int32
	_ = v174
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v269 int32
	_ = v269
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0
	if l1-l0 < int32(3) {
		v35 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v35) < base.Ui32(l1) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	if l7&int32(4) == int32(0) {
		v35 = l0
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v23 != int32(239) {
		v35 = l0
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v26 != int32(187) {
		v35 = l0
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if v29 != int32(191) {
		v35 = l0
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v33 = l0 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v33
	v35 = v33
	goto L1
L7:
	;
	return v269
L8:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v38 = v35
	v41 = v37
	goto L11
L9:
	;
	goto L10
L10:
	;
	v269 = int32(0)
	goto L7
L11:
	;
	v51 = int32(1)
	if base.Ui32(l4) <= base.Ui32(v41) {
		v269 = v51
		goto L7
	} else {
		goto L13
	}
L12:
	;
	goto L10
L13:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if base.Ui32(l6) < base.Ui32(v53) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(2)
L15:
	;
	goto L16
L16:
	;
	if int32(0) <= base.I32_extend8_s(v53) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v241 = v232 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v241
	v243 = v38 + v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v243
	if base.Ui32(v243) < base.Ui32(l1) {
		v38 = v243
		v41 = v241
		goto L11
	} else {
		goto L69
	}
L18:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v53)
	v232 = v41
	v239 = int32(1)
	goto L17
L19:
	;
	goto L20
L20:
	;
	if base.Ui32(v53) < base.Ui32(int32(194)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	return int32(2)
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(v53) <= base.Ui32(int32(223)) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	if l1-v38 < int32(2) {
		v269 = v51
		goto L7
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	if base.Ui32(v53) <= base.Ui32(int32(239)) {
		goto L32
	} else {
		goto L33
	}
L27:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	if v71&int32(192) != int32(128) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(2)
L29:
	;
	goto L30
L30:
	;
	v85 = v71&int32(63) | v53<<(uint(int32(6))%32)&int32(1984)
	if base.Ui32(l6) < base.Ui32(v85) {
		v269 = int32(2)
		goto L7
	} else {
		goto L31
	}
L31:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v85)
	v232 = v41
	v239 = int32(2)
	goto L17
L32:
	;
	v91 = l1 - v38
	if v91 < int32(2) {
		v269 = v51
		goto L7
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	if base.Ui32(int32(244)) < base.Ui32(v53) {
		goto L48
	} else {
		goto L49
	}
L35:
	;
	v94 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	switch v53 - int32(224) {
	case 0:
		goto L39
	default:
		goto L37
	case 13:
		goto L38
	}
L36:
	;
	if v91 == int32(2) {
		v269 = v51
		goto L7
	} else {
		goto L43
	}
L37:
	;
	if v94 <= int32(-65) {
		goto L36
	} else {
		goto L42
	}
L38:
	;
	if v94 < int32(-96) {
		goto L36
	} else {
		goto L41
	}
L39:
	;
	if v94&int32(-32) == int32(-96) {
		goto L36
	} else {
		goto L40
	}
L40:
	;
	return int32(2)
L41:
	;
	return int32(2)
L42:
	;
	return int32(2)
L43:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))))
	if v113&int32(192) != int32(128) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	return int32(2)
L45:
	;
	goto L46
L46:
	;
	v121 = int32(63)
	v130 = v113&v121 | (v94&v121<<(uint(int32(6))%32) | v53<<(uint(int32(12))%32))
	if base.Ui32(l6) < base.Ui32(v130&int32(65535)) {
		v269 = int32(2)
		goto L7
	} else {
		goto L47
	}
L47:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v130)
	v232 = v41
	v239 = int32(3)
	goto L17
L48:
	;
	return int32(2)
L49:
	;
	goto L50
L50:
	;
	v140 = l1 - v38
	if v140 < int32(2) {
		v269 = v51
		goto L7
	} else {
		goto L51
	}
L51:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	v144 = base.I32_extend8_s(v143)
	switch v53 - int32(240) {
	case 0:
		goto L55
	default:
		goto L53
	case 4:
		goto L54
	}
L52:
	;
	if v140 == int32(2) {
		v269 = v51
		goto L7
	} else {
		goto L59
	}
L53:
	;
	if v144 <= int32(-65) {
		goto L52
	} else {
		goto L58
	}
L54:
	;
	if v144 < int32(-112) {
		goto L52
	} else {
		goto L57
	}
L55:
	;
	if base.Ui32((v144+int32(112))&int32(255)) < base.Ui32(int32(48)) {
		goto L52
	} else {
		goto L56
	}
L56:
	;
	return int32(2)
L57:
	;
	return int32(2)
L58:
	;
	return int32(2)
L59:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))))
	if v165&int32(192) != int32(128) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	return int32(2)
L61:
	;
	goto L62
L62:
	;
	if v140 == int32(3) {
		v269 = v51
		goto L7
	} else {
		goto L63
	}
L63:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 3, 1))))
	if v174&int32(192) != int32(128) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	return int32(2)
L65:
	;
	goto L66
L66:
	;
	if l4-v41 < int32(3) {
		v269 = v51
		goto L7
	} else {
		goto L67
	}
L67:
	;
	v186 = v174 & int32(63)
	v188 = v165 << (uint(int32(6)) % 32)
	v196 = v53 & int32(7)
	if base.Ui32(l6) < base.Ui32(v186|(v188&int32(4032)|(v143<<(uint(int32(12))%32)&int32(258048)|v196<<(uint(int32(18))%32)))) {
		v269 = int32(2)
		goto L7
	} else {
		goto L68
	}
L68:
	;
	v207 = v186 | v188&int32(960) | int32(56320)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 2))) = uint16(v207)
	v209 = int32(4)
	v213 = int32(2)
	v214 = v143 << (uint(v213) % 32)
	v227 = int32(base.Ui32(v165)>>(uint(v209)%32))&int32(3) | (v214&int32(192) | v196<<(uint(int32(8))%32) | v214&int32(60)) + int32(16320) | int32(55296)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v227)
	v232 = v41 + v213
	v239 = v209
	goto L17
L69:
	;
	goto L12
}
func F__ZNSt3__2L20utf8_to_utf16_lengthEPKhS1_mmNS_12codecvt_modeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v59 int32
	_ = v59
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v95 int32
	_ = v95
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v141 int32
	_ = v141
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	if l1-l0 < int32(3) {
		v31 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(l1) <= base.Ui32(v31) {
		v177 = v31
		goto L9
	} else {
		goto L10
	}
L2:
	;
	if l4&int32(4) == int32(0) {
		v31 = l0
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v18 != int32(239) {
		v31 = l0
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v21 != int32(187) {
		v31 = l0
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if v26 == int32(191) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v29 = int32(3)
	goto L8
L7:
	;
	v29 = int32(0)
	goto L8
L8:
	;
	v31 = l0 + v29
	goto L1
L9:
	;
	return v177 - l0
L10:
	;
	if l2 == int32(0) {
		v177 = v31
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v40 = v31
	v42 = int32(0)
	goto L12
L12:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if base.Ui32(l3) < base.Ui32(v45) {
		v177 = v40
		goto L9
	} else {
		goto L14
	}
L13:
	;
	v177 = v167
	goto L9
L14:
	;
	if int32(0) <= base.I32_extend8_s(v45) {
		v164 = v42
		v167 = v40 + int32(1)
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if base.Ui32(l1) <= base.Ui32(v167) {
		v177 = v167
		goto L9
	} else {
		goto L50
	}
L16:
	;
	if base.Ui32(v45) < base.Ui32(int32(194)) {
		v177 = v40
		goto L9
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v45) <= base.Ui32(int32(223)) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	if l1-v40 < int32(2) {
		v177 = v40
		goto L9
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	if base.Ui32(v45) <= base.Ui32(int32(239)) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 1))))
	if v59&int32(192) != int32(128) {
		v177 = v40
		goto L9
	} else {
		goto L22
	}
L22:
	;
	if base.Ui32(l3) < base.Ui32(v59&int32(63)|v45<<(uint(int32(6))%32)&int32(1984)) {
		v177 = v40
		goto L9
	} else {
		goto L23
	}
L23:
	;
	v164 = v42
	v167 = v40 + int32(2)
	goto L15
L24:
	;
	if l1-v40 < int32(3) {
		v177 = v40
		goto L9
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	if base.Ui32(int32(244)) < base.Ui32(v45) {
		v177 = v40
		goto L9
	} else {
		goto L37
	}
L27:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2, 1))))
	v80 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 1))))
	switch v45 - int32(224) {
	case 0:
		goto L31
	default:
		goto L29
	case 13:
		goto L30
	}
L28:
	;
	if v79&int32(192) != int32(128) {
		v177 = v40
		goto L9
	} else {
		goto L35
	}
L29:
	;
	if int32(-65) < v80 {
		v177 = v40
		goto L9
	} else {
		goto L34
	}
L30:
	;
	if v80 < int32(-96) {
		goto L28
	} else {
		goto L33
	}
L31:
	;
	if v80&int32(-32) == int32(-96) {
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v177 = v40
	goto L9
L33:
	;
	v177 = v40
	goto L9
L34:
	;
	goto L28
L35:
	;
	v95 = int32(63)
	if base.Ui32(l3) < base.Ui32(v79&v95|(v45<<(uint(int32(12))%32)&int32(61440)|v80&v95<<(uint(int32(6))%32))) {
		v177 = v40
		goto L9
	} else {
		goto L36
	}
L36:
	;
	v164 = v42
	v167 = v40 + int32(3)
	goto L15
L37:
	;
	if l1-v40 < int32(4) {
		v177 = v40
		goto L9
	} else {
		goto L38
	}
L38:
	;
	if base.Ui32(l2-v42) < base.Ui32(int32(2)) {
		v177 = v40
		goto L9
	} else {
		goto L39
	}
L39:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 3, 1))))
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2, 1))))
	v120 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 1))))
	switch v45 - int32(240) {
	case 0:
		goto L43
	default:
		goto L41
	case 4:
		goto L42
	}
L40:
	;
	if v119&int32(192) != int32(128) {
		v177 = v40
		goto L9
	} else {
		goto L47
	}
L41:
	;
	if int32(-65) < v120 {
		v177 = v40
		goto L9
	} else {
		goto L46
	}
L42:
	;
	if v120 < int32(-112) {
		goto L40
	} else {
		goto L45
	}
L43:
	;
	if base.Ui32((v120+int32(112))&int32(255)) < base.Ui32(int32(48)) {
		goto L40
	} else {
		goto L44
	}
L44:
	;
	v177 = v40
	goto L9
L45:
	;
	v177 = v40
	goto L9
L46:
	;
	goto L40
L47:
	;
	if v118&int32(192) != int32(128) {
		v177 = v40
		goto L9
	} else {
		goto L48
	}
L48:
	;
	v141 = int32(63)
	if base.Ui32(l3) < base.Ui32(v118&v141|(v119<<(uint(int32(6))%32)&int32(4032)|(v45<<(uint(int32(18))%32)&int32(1835008)|v120&v141<<(uint(int32(12))%32)))) {
		v177 = v40
		goto L9
	} else {
		goto L49
	}
L49:
	;
	v164 = v42 + int32(1)
	v167 = v40 + int32(4)
	goto L15
L50:
	;
	v170 = v164 + int32(1)
	if base.Ui32(v170) < base.Ui32(l2) {
		v40 = v167
		v42 = v170
		goto L12
	} else {
		goto L51
	}
L51:
	;
	goto L13
}
func F__ZNSt3__2L22utf16be_to_ucs4_lengthEPKhS1_mmNS_12codecvt_modeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v92 int32
	_ = v92
	var v103 int32
	_ = v103
	if l1-l0 < int32(2) {
		v28 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v30 = l1 - int32(1)
	if base.Ui32(v30) <= base.Ui32(v28) {
		v103 = v28
		goto L8
	} else {
		goto L9
	}
L2:
	;
	if l4&int32(4) == int32(0) {
		v28 = l0
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v18 != int32(254) {
		v28 = l0
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v23 == int32(255) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v26 = int32(2)
	goto L7
L6:
	;
	v26 = int32(0)
	goto L7
L7:
	;
	v28 = l0 + v26
	goto L1
L8:
	;
	return v103 - l0
L9:
	;
	if l2 == int32(0) {
		v103 = v28
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v39 = int32(1)
	v40 = v28
	goto L11
L11:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	v47 = v45 << (uint(int32(8)) % 32)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 1))))
	v49 = v47 | v48
	v51 = v47 & int32(64512)
	if v51 != int32(55296) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v103 = v92
	goto L8
L13:
	;
	if base.Ui32(v30) <= base.Ui32(v92) {
		v103 = v92
		goto L8
	} else {
		goto L25
	}
L14:
	;
	if v51 == int32(56320) {
		v103 = v40
		goto L8
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	if l1-v40 < int32(4) {
		v103 = v40
		goto L8
	} else {
		goto L22
	}
L17:
	;
	v58 = base.B2i32(base.Ui32(l3) < base.Ui32(v49))
	if base.Ui32(l3) < base.Ui32(v49) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v59 = int32(0)
	goto L20
L19:
	;
	v59 = int32(2)
	goto L20
L20:
	;
	v60 = v40 + v59
	if v58 == int32(0) {
		v92 = v60
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v103 = v60
	goto L8
L22:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2, 1))))
	if v66&int32(252) != int32(220) {
		v103 = v40
		goto L8
	} else {
		goto L23
	}
L23:
	;
	v71 = int32(10)
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 3, 1))))
	if base.Ui32(l3) < base.Ui32(v49<<(uint(v71)%32)&int32(983040)|v48<<(uint(v71)%32)&int32(64512)|(v80|v66<<(uint(int32(8))%32)&int32(768))+int32(65536)) {
		v103 = v40
		goto L8
	} else {
		goto L24
	}
L24:
	;
	v92 = v40 + int32(4)
	goto L13
L25:
	;
	if base.Ui32(v39) < base.Ui32(l2) {
		v39 = v39 + int32(1)
		v40 = v92
		goto L11
	} else {
		goto L26
	}
L26:
	;
	goto L12
}
