package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Sys_var_lexstring14session_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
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
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	v4 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v9 == v4 {
		v28 = v4
		v33 = l1 + int32(1800)
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v34)), 0, 4)))
		F_my_free(m, v36)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return int32(0)
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v39)), 0, 4))) = v28
			if v28 == int32(0) {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
				if v45 != 0 {
					v51 = int32(1)
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v46)), 4, 4))) = v48
					v51 = int32(0)
				}
			} else {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v46)), 4, 4))) = v48
				v51 = int32(0)
			}
			return v51
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412560, 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
		v18 = F_my_memdup(m, v9, v14+int32(1), int32(65552))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v18 == int32(0) {
				v28 = v4
			} else {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v14)), 0, 1))) = uint8(v25)
				v28 = v18
			}
			v33 = l1 + int32(1800)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v34)), 0, 4)))
			F_my_free(m, v36)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v39)), 0, 4))) = v28
				if v28 == int32(0) {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
					if v45 != 0 {
						v51 = int32(1)
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v46)), 4, 4))) = v48
						v51 = int32(0)
					}
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v46)), 4, 4))) = v48
					v51 = int32(0)
				}
				return v51
			}
		}
	}
}
func F__ZN17sys_var_pluginvar18session_is_defaultEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v112 int64
	_ = v112
	var v113 int64
	_ = v113
	var v116 int64
	_ = v116
	var v117 int64
	_ = v117
	var v120 int64
	_ = v120
	var v121 int64
	_ = v121
	var v124 int32
	_ = v124
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 float64
	_ = v170
	var v171 float64
	_ = v171
	var v174 int32
	_ = v174
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if v7&int32(256) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	switch v102&int32(127) - int32(1) {
	case 0:
		goto L48
	case 1:
		goto L47
	case 2, 5:
		goto L46
	case 3, 6:
		goto L45
	case 4:
		goto L44
	case 7:
		goto L43
	default:
		v174 = int32(0)
		goto L42
	}
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
	if l1 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
	v100 = v99
	v102 = v7
	goto L1
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400684, 0, 4)))
	v100 = v14 + v10
	v102 = v7
	goto L1
L6:
	;
	goto L7
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1804, 4)))
	if v16 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1804, 4)))
	if v63 != 0 {
		goto L27
	} else {
		goto L28
	}
L9:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1804, 4)))
	v60 = v6
	v61 = v7
	v62 = v57 + v10
	goto L8
L10:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1808, 4)))
	if base.Ui32(v10) <= base.Ui32(v17) {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v19 = int32(27404784)
	v20 = F___pthread_mutex_lock(m, v19)
	mBase = m.M
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v21 + int32(1)
	v25 = F___pthread_mutex_unlock(m, v19)
	mBase = m.M
	goto L14
L13:
	;
	goto L12
L14:
	;
	F__Z30sync_dynamic_session_variablesP3THDb(m, l1, int32(1))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	v31 = int32(27404784)
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))))
	if v33 != 0 {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1804, 4)))
	v52 = v51 + v10
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v54&int32(256) != 0 {
		v60 = v53
		v61 = v54
		v62 = v52
		goto L8
	} else {
		goto L26
	}
L18:
	;
	v50 = F___pthread_mutex_unlock(m, v31)
	mBase = m.M
	goto L17
L19:
	;
	v48 = F_pthread_cond_signal(m, int32(27404808))
	mBase = m.M
	goto L18
L20:
	;
	v34 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v34)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
	if v36 != 0 {
		goto L19
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v37 = F___pthread_mutex_lock(m, v31)
	mBase = m.M
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
	v40 = v38 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v40
	if v40 != 0 {
		goto L18
	} else {
		goto L24
	}
L23:
	;
	goto L18
L24:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
	if v42 == int32(0) {
		goto L18
	} else {
		goto L25
	}
L25:
	;
	goto L19
L26:
	;
	v100 = v52
	v102 = v54
	goto L1
L27:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1808, 4)))
	if base.Ui32(v64) <= base.Ui32(v65) {
		v100 = v62
		v102 = v61
		goto L1
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v67 = int32(27404784)
	v68 = F___pthread_mutex_lock(m, v67)
	mBase = m.M
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v69 + int32(1)
	v73 = F___pthread_mutex_unlock(m, v67)
	mBase = m.M
	goto L31
L30:
	;
	goto L29
L31:
	;
	F__Z30sync_dynamic_session_variablesP3THDb(m, l1, int32(0))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L15
	} else {
		goto L32
	}
L32:
	;
	v77 = int32(27404784)
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))))
	if v79 != 0 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v100 = v62
	v102 = v98
	goto L1
L34:
	;
	v96 = F___pthread_mutex_unlock(m, v77)
	mBase = m.M
	goto L33
L35:
	;
	v94 = F_pthread_cond_signal(m, int32(27404808))
	mBase = m.M
	goto L34
L36:
	;
	v80 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v80)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
	if v82 != 0 {
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v83 = F___pthread_mutex_lock(m, v77)
	mBase = m.M
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
	v86 = v84 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v86
	if v86 != 0 {
		goto L34
	} else {
		goto L40
	}
L39:
	;
	goto L34
L40:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
	if v88 == int32(0) {
		goto L34
	} else {
		goto L41
	}
L41:
	;
	goto L35
L42:
	;
	return v174
L43:
	;
	v170 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v171 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8)))
	v174 = base.F64_eq(v170, v171)
	goto L42
L44:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v124 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L45:
	;
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8)))
	return base.B2i32(v120 == v121)
L46:
	;
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v117 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))))
	return base.B2i32(v116 == v117)
L47:
	;
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v113 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))))
	return base.B2i32(v112 == v113)
L48:
	;
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v109 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	return base.B2i32(v108 == v109)
L49:
	;
	if v100 == int32(0) {
		v174 = int32(1)
		goto L42
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if v124 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	goto L51
L53:
	;
	return int32(0)
L54:
	;
	goto L55
L55:
	;
	v135 = int32(0)
	if v100 == v135 {
		v174 = v135
		goto L42
	} else {
		goto L56
	}
L56:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	if v141 == int32(0) {
		v164 = v140
		v165 = v141
		goto L58
	} else {
		goto L59
	}
L57:
	;
	return base.B2i32(v165-v164 != int32(0))
L58:
	;
	goto L57
L59:
	;
	if v140 != v141 {
		v164 = v140
		v165 = v141
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v145 = int32(1)
	v149 = v124 + v145
	v150 = v100 + v145
	goto L61
L61:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	if v154 == int32(0) {
		v164 = v153
		v165 = v154
		goto L58
	} else {
		goto L63
	}
L62:
	;
	v164 = v153
	v165 = v154
	goto L58
L63:
	;
	v157 = int32(1)
	if v153 == v154 {
		v149 = v149 + v157
		v150 = v150 + v157
		goto L61
	} else {
		goto L64
	}
L64:
	;
	goto L62
}
