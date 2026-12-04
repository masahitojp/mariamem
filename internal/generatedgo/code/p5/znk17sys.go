package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK17Sys_var_timestamp17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7420, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7416, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10536, 8))) = base.F64_add(base.F64_div(base.F64_convert_i32_u(v4), float64(1e+06)), base.F64_convert_i32_s(v8))
	return l1 + int32(10536)
}
func F__ZNK17Sys_var_vers_asof9value_ptrEP3THDR21vers_asof_timestamp_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int64
	_ = v99
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	switch v12 {
	case 0:
		v142 = int32(8728568)
		m.G0 = v9 - int32(-64)
		return v142
	case 1:
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v15 = F_alloc_root(m, v13, int32(30))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2524, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
			m.T0[v24].(func(*base.Module, int32, int32, int32))(m, v19, v7+int32(-36), v22)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4))) = v27
				if v15 == int32(0) {
					v142 = int32(0)
					m.G0 = v9 - int32(-64)
					return v142
				} else {
					v33 = v7 + int32(-36)
					v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 2))))
					v38 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 1))) = uint8(v38)
					v40 = int32(100)
					v41 = base.I32_div_u_s(v37, v40)
					v44 = int32(1)
					v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41&int32(255)<<(uint(v44)%32))), 16019760, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))) = uint16(v46)
					v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v37-v41*v40)&int32(65535)<<(uint(v44)%32))), 16019760, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 2))) = uint16(v55)
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 7, 1))) = uint8(v38)
					v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57<<(uint(v44)%32))), 16019760, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 5, 2))) = uint16(v62)
					v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 1))))
					v65 = int32(32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10, 1))) = uint8(v65)
					v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64<<(uint(v44)%32))), 16019760, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 2))) = uint16(v69)
					v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 1))))
					v72 = int32(58)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 13, 1))) = uint8(v72)
					v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71<<(uint(v44)%32))), 16019760, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 11, 2))) = uint16(v76)
					v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 1))))
					v86 = int32(58)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 1))) = uint8(v86)
					v88 = int32(1)
					v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85<<(uint(v88)%32))), 16019760, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 14, 2))) = uint16(v90)
					v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 1))))
					v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92<<(uint(v88)%32))), 16019760, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 17, 2))) = uint16(v95)
					v97 = int32(46)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 19, 1))) = uint8(v97)
					v99 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 4))))
					v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 0, 18550368, 8)))
					v105 = base.I64_div_s(v99, v104)
					v109 = F_fmt_usec(m, base.I32_wrap_i64(v105), v15+int32(20), int32(6))
					mBase = m.M
					v113 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v113)
					if v109-v15 != 0 {
						v142 = v15
						m.G0 = v9 - int32(-64)
						return v142
					} else {
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(8878732)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v116
						F_my_error(m, int32(1231), int32(0), v7+int32(-48))
						mBase = m.M
						v125 = m.ExcPending
						if v125 != 0 {
							return int32(0)
						} else {
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v128 = F_strdup_root(m, v126, int32(8634769))
							mBase = m.M
							v129 = m.ExcPending
							if v129 != 0 {
								return int32(0)
							} else {
								v142 = v128
								m.G0 = v9 - int32(-64)
								return v142
							}
						}
					}
				}
			}
		}
	default:
		v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(8878685)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v130
		F_my_error(m, int32(1231), int32(0), v9)
		mBase = m.M
		v137 = m.ExcPending
		if v137 != 0 {
			return int32(0)
		} else {
			v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v140 = F_strdup_root(m, v138, int32(8631683))
			mBase = m.M
			v141 = m.ExcPending
			if v141 != 0 {
				return int32(0)
			} else {
				v142 = v140
				m.G0 = v9 - int32(-64)
				return v142
			}
		}
	}
}
func F__ZNK17sys_var_pluginvar12do_value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int64
	_ = v14
	var v18 int64
	_ = v18
	var v22 int64
	_ = v22
	var v28 int64
	_ = v28
	var v32 float64
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int64
	_ = v121
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if l2 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	switch v89&int32(127) - int32(6) {
	case 0:
		goto L34
	case 1:
		goto L33
	default:
		v139 = v87
		goto L32
	}
L2:
	;
	if v9&int32(256) != 0 {
		goto L10
	} else {
		goto L11
	}
L3:
	;
	switch v9&int32(127) - int32(1) {
	case 0:
		goto L9
	case 1:
		goto L8
	case 2, 5:
		goto L7
	case 3, 6:
		goto L6
	case 4:
		goto L5
	case 7:
		goto L4
	default:
		goto L2
	}
L4:
	;
	v32 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10536, 8))) = v32
	v87 = l1 + int32(10536)
	goto L1
L5:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10536, 4))) = uint32(v28)
	v87 = l1 + int32(10536)
	goto L1
L6:
	;
	v87 = l0 + int32(56)
	goto L1
L7:
	;
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10536, 4))) = uint32(v22)
	v87 = l1 + int32(10536)
	goto L1
L8:
	;
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10536, 4))) = uint32(v18)
	v87 = l1 + int32(10536)
	goto L1
L9:
	;
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10536, 1))) = uint8(v14)
	v87 = l1 + int32(10536)
	goto L1
L10:
	;
	v38 = int32(27402860)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
	if l1 == int32(0) {
		v81 = v38
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
	v87 = v84
	goto L1
L13:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v87 = v82 + v39
	goto L1
L14:
	;
	if l2 == int32(2) {
		v81 = v38
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v45 = l1 + int32(1804)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1804, 4)))
	if v46 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1808, 4)))
	if base.Ui32(v39) <= base.Ui32(v47) {
		v81 = v45
		goto L13
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v49 = int32(27406960)
	v50 = F___pthread_mutex_lock(m, v49)
	mBase = m.M
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v51 + int32(1)
	v55 = F___pthread_mutex_unlock(m, v49)
	mBase = m.M
	goto L20
L19:
	;
	goto L18
L20:
	;
	F__Z30sync_dynamic_session_variablesP3THDb(m, l1, int32(0))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	return int32(0)
L22:
	;
	v61 = int32(27406960)
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
	if v63 != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v81 = v45
	goto L13
L24:
	;
	v80 = F___pthread_mutex_unlock(m, v61)
	mBase = m.M
	goto L23
L25:
	;
	v78 = F_pthread_cond_signal(m, int32(27406984))
	mBase = m.M
	goto L24
L26:
	;
	v64 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v64)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
	if v66 != 0 {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v67 = F___pthread_mutex_lock(m, v61)
	mBase = m.M
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
	v70 = v68 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v70
	if v70 != 0 {
		goto L24
	} else {
		goto L30
	}
L29:
	;
	goto L24
L30:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
	if v72 == int32(0) {
		goto L24
	} else {
		goto L31
	}
L31:
	;
	goto L25
L32:
	;
	return v139
L33:
	;
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8)))
	v124 = v89 & int32(383)
	switch v124 - int32(6) {
	case 0:
		v131 = int32(28)
		goto L44
	case 1:
		goto L46
	default:
		goto L47
	}
L34:
	;
	v95 = v89 & int32(383)
	switch v95 - int32(6) {
	case 0:
		goto L38
	case 1:
		goto L37
	default:
		goto L39
	}
L35:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v108 = int32(8800708)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	if base.Ui32(v109) <= base.Ui32(v106) {
		v119 = v108
		goto L41
	} else {
		goto L42
	}
L36:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 36, 4)))
	v105 = v104
	goto L35
L37:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 4)))
	v105 = v103
	goto L35
L38:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 28, 4)))
	v105 = v101
	goto L35
L39:
	;
	switch v95 - int32(262) {
	case 0:
		goto L37
	case 1:
		goto L36
	default:
		v105 = int32(0)
		goto L35
	}
L40:
	;
	return v119
L41:
	;
	goto L40
L42:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	if v111 == int32(0) {
		v119 = v108
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v106<<(uint(int32(2))%32))), 0, 4)))
	v119 = v117
	goto L41
L44:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v88)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
	v136 = F__Z13set_to_stringP3THDP25st_mysql_const_lex_stringyPPKc(m, l1, int32(0), v121, v135)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L21
	} else {
		goto L49
	}
L45:
	;
	v131 = int32(36)
	goto L44
L46:
	;
	v131 = int32(32)
	goto L44
L47:
	;
	if v124-int32(263) != 0 {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	goto L45
L49:
	;
	v139 = v136
	goto L32
}
