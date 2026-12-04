package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__210__function16__policy_invokerIFRN9Info_file10PersistentEPS2_EE11__call_implB8ne200100INS0_20__default_alloc_funcIZNS2_6Mem_fnC1I16Master_info_fileNS2_12String_valueILm512EEEEEMT_T0_EUlS5_E_S6_EEEES4_PKNS0_16__policy_storageES5_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	return l1 + v3
}
func F__ZNSt3__210__function16__policy_invokerIFvP16Master_info_fileEE11__call_implB8ne200100INS0_20__default_alloc_funcIZ10MYSQLparseP3THDE3_x24_0S4_EEEEvPKNS0_16__policy_storageES3_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1452, 1))) = uint8(v3)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1448, 4))) = v5
	return
}
func F__ZNSt3__210__stdinbufIwE9__getcharEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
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
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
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
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int64
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v210 int32
	_ = v210
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))))
	if v15 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(32)
	return v235
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if l1 == int32(0) {
		v235 = v18
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 53, 1))))
	if v25 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v21 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(-1)
	v235 = v18
	goto L1
L6:
	;
	v28 = int32(-1)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 72, 4)))
	if v30 < int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	v125 = int32(1)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v126 <= v125 {
		goto L49
	} else {
		goto L50
	}
L9:
	;
	if v114 == int32(-1) {
		v235 = v28
		goto L1
	} else {
		goto L42
	}
L10:
	;
	v33 = F___fgetwc_unlocked(m, v29)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v41 = m.G1
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(4))), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 72, 4)))
	if v45 == v46&int32(-1073741825) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	return int32(0)
L14:
	;
	v114 = v33
	goto L9
L15:
	;
	v96 = F___fgetwc_unlocked(m, v29)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L13
	} else {
		goto L31
	}
L16:
	;
	v95 = int32(0)
	goto L15
L17:
	;
	goto L18
L18:
	;
	v53 = v29 + int32(72)
	v54 = int32(0)
	v56 = base.AtomicRmwCmpxchg32(m, v53, v54, v54, v45)
	if v56 == v54 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v95 = int32(1)
	goto L15
L20:
	;
	v59 = int32(0)
	v61 = v45 | int32(1073741824)
	v63 = base.AtomicRmwCmpxchg32(m, v53, v59, v59, v61)
	if v63 == v59 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v66 = v63
	goto L22
L22:
	;
	if v66&int32(1073741824) != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	goto L19
L24:
	;
	v82 = int32(0)
	v84 = base.AtomicRmwCmpxchg32(m, v53, v82, v82, v61)
	if v84 != 0 {
		v66 = v84
		goto L22
	} else {
		goto L30
	}
L25:
	;
	F___wait(m, v53, int32(0), v78)
	mBase = m.M
	goto L24
L26:
	;
	v78 = v66
	goto L25
L27:
	;
	goto L28
L28:
	;
	v74 = v66 | int32(1073741824)
	v76 = base.AtomicRmwCmpxchg32(m, v53, int32(0), v66, v74)
	if v76 != v66 {
		goto L24
	} else {
		goto L29
	}
L29:
	;
	v78 = v74
	goto L25
L30:
	;
	goto L23
L31:
	;
	if v95 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v100 = v29 + int32(72)
	goto L36
L33:
	;
	goto L34
L34:
	;
	v114 = v96
	goto L9
L35:
	;
	goto L34
L36:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v104 = int32(0)
	v106 = base.AtomicRmwCmpxchg32(m, v100, v104, v103, v104)
	if v103 != v106 {
		goto L36
	} else {
		goto L38
	}
L37:
	;
	if v103&int32(1073741824) != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L37
L39:
	;
	F___wasilibc_futex_wake_wasix(m, v100, int32(1))
	mBase = m.M
	goto L41
L40:
	;
	goto L41
L41:
	;
	goto L35
L42:
	;
	if l1 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v235 = v114
	goto L1
L44:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v120 = F_ungetwc(m, v114, v119)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L13
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v114
	goto L43
L47:
	;
	if v120 != int32(-1) {
		goto L43
	} else {
		goto L48
	}
L48:
	;
	v235 = v28
	goto L1
L49:
	;
	v129 = v125
	goto L51
L50:
	;
	v129 = v126
	goto L51
L51:
	;
	v133 = int32(0)
	goto L52
L52:
	;
	v141 = int32(-1)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v143 = F_fgetc(m, v142)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L13
	} else {
		goto L54
	}
L53:
	;
	v160 = v129
	goto L58
L54:
	;
	if v143 == int32(-1) {
		v235 = v141
		goto L1
	} else {
		goto L55
	}
L55:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(24)+v133)), 0, 1))) = uint8(v143)
	v152 = v133 + int32(1)
	if v129 != v152 {
		v133 = v152
		goto L52
	} else {
		goto L56
	}
L56:
	;
	goto L53
L57:
	;
	if l1 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L58:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 8)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v170 = v13 + int32(24)
	v173 = v170 + v160
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 16, 4)))
	v182 = m.T0[v181].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v168, v166, v170, v173, v13+int32(16), v13+int32(20), v13+int32(24), v13+int32(12))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L13
	} else {
		goto L61
	}
L59:
	;
	v200 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v200
	goto L57
L60:
	;
	goto L59
L61:
	;
	if v182 != int32(1) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	switch v182 - int32(2) {
	case 0:
		v235 = v141
		goto L1
	case 1:
		goto L60
	default:
		goto L57
	}
L63:
	;
	goto L64
L64:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 8))) = v167
	if v160 == int32(8) {
		v235 = v141
		goto L1
	} else {
		goto L65
	}
L65:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v193 = F_fgetc(m, v192)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L13
	} else {
		goto L66
	}
L66:
	;
	if v193 == int32(-1) {
		v235 = v141
		goto L1
	} else {
		goto L67
	}
L67:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))) = uint8(v193)
	v160 = v160 + int32(1)
	goto L58
L68:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	v235 = v229
	goto L1
L69:
	;
	v210 = v160
	goto L72
L70:
	;
	goto L71
L71:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v227
	v235 = v227
	goto L1
L72:
	;
	if v210 <= int32(0) {
		goto L68
	} else {
		goto L74
	}
L73:
	;
	v235 = v141
	goto L1
L74:
	;
	v221 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+(v13+int32(23)))), 0, 1))))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v223 = F_ungetc(m, v221, v222)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L13
	} else {
		goto L75
	}
L75:
	;
	if v223 != int32(-1) {
		v210 = v210 - int32(1)
		goto L72
	} else {
		goto L76
	}
L76:
	;
	goto L73
}
func F__ZNSt3__210__stdinbufIwE9underflowEv(m *base.Module, l0 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZNSt3__210__stdinbufIwE9__getcharEb(m, l0, int32(0))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F__ZNSt3__210__time_putC2EPKc(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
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
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = F___newlocale(m, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9
		if v9 == int32(0) {
			v20 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v7+int32(8), l1)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				v56 = l0
				v57 = int32(m.ExcTag)
				v58 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 11, 1))))
				if v61 < int32(0) {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
					if v65 == int32(0) {
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v69 == int32(0) {
						} else {
							v73 = F_malloc_usable_size(m, v65)
							mBase = m.M
							v76 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v73))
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
				return int32(0)
			} else {
				F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m, v7+int32(20), int32(8919749), v20)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					v56 = v20
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 11, 1))))
					if v61 < int32(0) {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
						if v65 == int32(0) {
						} else {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v69 == int32(0) {
							} else {
								v73 = F_malloc_usable_size(m, v65)
								mBase = m.M
								v76 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v73))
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
					return int32(0)
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
					v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))))
					if v28 < int32(0) {
						v31 = v25
					} else {
						v31 = v7 + int32(20)
					}
					F__ZNSt3__221__throw_runtime_errorEPKc(m, v31)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						v34 = int32(m.ExcTag)
						v35 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v38 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))))
						if v38 < int32(0) {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
							if v42 == int32(0) {
							} else {
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v46 == int32(0) {
								} else {
									v50 = F_malloc_usable_size(m, v42)
									mBase = m.M
									v53 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v50))
								}
							}
							F_dlfree(m, v42)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v34)
							m.ExcVals[0] = uint64(v35)
							m.ExcPending = 1
						}
						v56 = v20
						v57 = int32(m.ExcTag)
						v58 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 11, 1))))
						if v61 < int32(0) {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
							if v65 == int32(0) {
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v69 == int32(0) {
								} else {
									v73 = F_malloc_usable_size(m, v65)
									mBase = m.M
									v76 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v73))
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
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			}
		} else {
			m.G0 = v7 + int32(32)
			return l0
		}
	}
}
