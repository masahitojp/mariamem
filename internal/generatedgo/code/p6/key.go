package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_AllocKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	v6 = int32(-173)
	if l0 == int32(0) {
		v180 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v180
L2:
	;
	if l2 == int32(0) {
		v180 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v11 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(-192)
L5:
	;
	goto L6
L6:
	;
	switch l1 - int32(10) {
	case 0:
		v22 = int32(16508)
		goto L7
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		v180 = v6
		goto L1
	case 5:
		goto L9
	case 27:
		goto L8
	default:
		goto L10
	}
L7:
	;
	v23 = F_wolfSSL_Malloc(m, v22)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v22 = int32(8272)
	goto L7
L9:
	;
	v22 = int32(6188)
	goto L7
L10:
	;
	if l1 != int32(70) {
		v180 = v6
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v22 = int32(104)
	goto L7
L12:
	;
	return int32(0)
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v23
	if v23 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(-125)
L15:
	;
	goto L16
L16:
	;
	switch l1 - int32(10) {
	case 0:
		goto L21
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		v180 = v6
		goto L1
	case 5:
		goto L18
	case 27:
		goto L20
	default:
		goto L19
	}
L17:
	;
	if v136 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L18:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	if v23 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L19:
	;
	if l1 != int32(70) {
		v180 = v6
		goto L1
	} else {
		goto L36
	}
L20:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	if v23 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L21:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	if v23 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v136 = v76
	goto L17
L23:
	;
	v76 = int32(-173)
	goto L22
L24:
	;
	goto L25
L25:
	;
	v40 = int32(0)
	base.MemoryFill(m, v23, v40, int32(16508))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16480, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16488, 4))) = int32(-1)
	v47 = v23 + int32(2060)
	v52 = F_sp_init_multi(m, v23, v47, v40, v40, v40, v40)
	mBase = m.M
	if v52 != 0 {
		v71 = v52
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v76 = v71
	goto L22
L27:
	;
	v53 = int32(0)
	v66 = F_sp_init_multi(m, v23+int32(4120), v23+int32(6180), v23+int32(8240), v23+int32(10300), v23+int32(12360), v23+int32(14420))
	mBase = m.M
	if v66 == v53 {
		v71 = v53
		goto L26
	} else {
		goto L28
	}
L28:
	;
	F_sp_clear(m, v23)
	mBase = m.M
	F_sp_clear(m, v47)
	mBase = m.M
	v71 = v66
	goto L26
L29:
	;
	v136 = v99
	goto L17
L30:
	;
	v99 = int32(-173)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v82 = int32(0)
	base.MemoryFill(m, v23, v82, int32(8272))
	v95 = F_sp_init_multi(m, v23+int32(6208), v23+int32(24), v23+int32(2084), v23+int32(4144), v82, v82)
	mBase = m.M
	if v95 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v99 = int32(-125)
	goto L29
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = v77
	v99 = int32(0)
	goto L29
L36:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	if v23 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	return int32(0)
L38:
	;
	goto L37
L39:
	;
	goto L40
L40:
	;
	base.MemoryFill(m, v23, int32(0), int32(100))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 100, 4))) = v102
	goto L37
L41:
	;
	v136 = v135
	goto L17
L42:
	;
	v135 = int32(-173)
	goto L41
L43:
	;
	goto L44
L44:
	;
	v120 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 6184, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 6180, 4))) = v115
	v130 = F_sp_init_multi(m, v23, v23+int32(2060), v23+int32(4120), v120, v120, v120)
	mBase = m.M
	if v130 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v135 = int32(-125)
	goto L41
L46:
	;
	goto L47
L47:
	;
	v132 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 6184, 4))) = v132
	v135 = v132
	goto L41
L48:
	;
	return int32(0)
L49:
	;
	goto L50
L50:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v141 == int32(0) {
		v180 = v136
		goto L1
	} else {
		goto L51
	}
L51:
	;
	switch l1 - int32(10) {
	case 0:
		goto L57
	default:
		v172 = v141
		goto L53
	case 5:
		goto L55
	case 27:
		goto L56
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v180 = v136
	goto L1
L53:
	;
	F_wolfSSL_Free(m, v172)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L12
	} else {
		goto L68
	}
L54:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v169 == int32(0) {
		goto L52
	} else {
		goto L67
	}
L55:
	;
	if v141 != 0 {
		goto L64
	} else {
		goto L65
	}
L56:
	;
	if v141 != 0 {
		goto L60
	} else {
		goto L61
	}
L57:
	;
	v146 = F_wc_FreeRsaKey(m, v141)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L12
	} else {
		goto L58
	}
L58:
	;
	goto L54
L59:
	;
	goto L54
L60:
	;
	F_sp_clear(m, v141+int32(24))
	mBase = m.M
	F_sp_clear(m, v141+int32(2084))
	mBase = m.M
	F_sp_clear(m, v141+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v141+int32(6208))
	mBase = m.M
	goto L62
L61:
	;
	goto L62
L62:
	;
	goto L59
L63:
	;
	goto L54
L64:
	;
	F_sp_clear(m, v141)
	mBase = m.M
	F_sp_clear(m, v141+int32(2060))
	mBase = m.M
	F_sp_clear(m, v141+int32(4120))
	mBase = m.M
	goto L66
L65:
	;
	goto L66
L66:
	;
	goto L63
L67:
	;
	v172 = v169
	goto L53
L68:
	;
	goto L52
}
func F_cmp_key_rowid_part_id(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	v9 = int32(2)
	v10 = l1 + v9
	v12 = l2 + v9
	v13 = F_key_rec_cmp(m, l0+int32(1336), v10, v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v31 = v13
			return v31
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1680, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 536, 4)))
			v23 = m.T0[v22].(func(*base.Module, int32, int32, int32) int32)(m, v17, v10+v18, v18+v12)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				if v23 != 0 {
					v31 = v23
				} else {
					v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
					v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
					v31 = base.B2i32(base.Ui32(v26) < base.Ui32(v25)) - base.B2i32(base.Ui32(v25) < base.Ui32(v26))
				}
				return v31
			}
		}
	}
}
func F_get_key_cache_statistics(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	if v5 != 0 {
		v7 = l0 + int32(76)
		v8 = F___pthread_mutex_lock(m, v7)
		mBase = m.M
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
		m.T0[v11].(func(*base.Module, int32, int32, int32))(m, v9, l1, l2)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			v14 = F___pthread_mutex_unlock(m, v7)
			mBase = m.M
			return
		}
	} else {
		return
	}
}
func F_get_key_table_stats(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4
	return l0
}
func F_skip_key(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v5 != int32(92) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = l0 + int32(8)
	goto L6
L2:
	;
	v8 = F_json_handle_esc(m, l0)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v8 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	return int32(1)
L6:
	;
	v22 = F_json_read_keyname_chr(m, l0)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L3
	} else {
		goto L8
	}
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v26 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	if v22 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	return int32(1)
L11:
	;
	goto L12
L12:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v31 = v29
	goto L13
L13:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32) int32)(m, v34, v17, v31, v35)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L3
	} else {
		goto L16
	}
L14:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64<<(uint(int32(2))%32)+int32(15990016))), 0, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L3
	} else {
		goto L27
	}
L15:
	;
	goto L14
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v37
	if v37 <= int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v44) < base.Ui32(v45) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v48) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v47 = int32(14)
	goto L22
L21:
	;
	v47 = int32(0)
	goto L22
L22:
	;
	v64 = v47
	goto L15
L23:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v51 + v37
	v64 = int32(12)
	goto L15
L24:
	;
	goto L25
L25:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v56 = v55 + v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v56
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48<<(uint(int32(2))%32))), 15989504, 4)))
	if v60 == int32(16) {
		v31 = v56
		goto L13
	} else {
		goto L26
	}
L26:
	;
	v64 = v60
	goto L15
L27:
	;
	return v70
}
func F_sort_key_write_1(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v163, v163__h uint64
	_, _ = v163, v163__h
	var v165, v165__h uint64
	_, _ = v165, v165__h
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v201 int64
	_ = v201
	var v208 int32
	_ = v208
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v339 int32
	_ = v339
	var v340, v340__h uint64
	_, _ = v340, v340__h
	var v342, v342__h uint64
	_, _ = v342, v342__h
	var v348 int32
	_ = v348
	var v355 int32
	_ = v355
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v378 int64
	_ = v378
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v413 int64
	_ = v413
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v423 int64
	_ = v423
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v519 int64
	_ = v519
	var v520 int64
	_ = v520
	var v522 int64
	_ = v522
	var v524 int64
	_ = v524
	var v527 int64
	_ = v527
	var v529 int64
	_ = v529
	var v531 int64
	_ = v531
	var v533 int64
	_ = v533
	var v555 int64
	_ = v555
	var v564 int64
	_ = v564
	var v572 int64
	_ = v572
	var v578 int64
	_ = v578
	var v584 int64
	_ = v584
	var v594 int64
	_ = v594
	var v605 int64
	_ = v605
	var v617 int64
	_ = v617
	var v622 int32
	_ = v622
	var v628 int32
	_ = v628
	var v635 int64
	_ = v635
	var v636 int64
	_ = v636
	var v640 int64
	_ = v640
	var v644 int64
	_ = v644
	var v648 int64
	_ = v648
	var v649 int64
	_ = v649
	var v653 int64
	_ = v653
	var v657 int64
	_ = v657
	var v658 int64
	_ = v658
	var v663 int64
	_ = v663
	var v664 int32
	_ = v664
	var v667 int64
	_ = v667
	var v669 int64
	_ = v669
	var v670 int32
	_ = v670
	var v672 int64
	_ = v672
	var v680 int32
	_ = v680
	var v681 int64
	_ = v681
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v696 int32
	_ = v696
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v714 int32
	_ = v714
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v728 int32
	_ = v728
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v744 int32
	_ = v744
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v771 int32
	_ = v771
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v781 int64
	_ = v781
	var v782 int64
	_ = v782
	var v784 int64
	_ = v784
	var v786 int64
	_ = v786
	var v789 int64
	_ = v789
	var v791 int64
	_ = v791
	var v793 int64
	_ = v793
	var v795 int64
	_ = v795
	var v817 int64
	_ = v817
	var v826 int64
	_ = v826
	var v834 int64
	_ = v834
	var v840 int64
	_ = v840
	var v846 int64
	_ = v846
	var v856 int64
	_ = v856
	var v867 int64
	_ = v867
	var v879 int64
	_ = v879
	var v884 int32
	_ = v884
	var v890 int32
	_ = v890
	var v897 int64
	_ = v897
	var v898 int64
	_ = v898
	var v902 int64
	_ = v902
	var v906 int64
	_ = v906
	var v910 int64
	_ = v910
	var v911 int64
	_ = v911
	var v915 int64
	_ = v915
	var v919 int64
	_ = v919
	var v920 int64
	_ = v920
	var v925 int64
	_ = v925
	var v926 int32
	_ = v926
	var v929 int64
	_ = v929
	var v931 int64
	_ = v931
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v942 int32
	_ = v942
	var v943 int64
	_ = v943
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v959 int64
	_ = v959
	var v967 int32
	_ = v967
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v982 int32
	_ = v982
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v988 int64
	_ = v988
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1006 int32
	_ = v1006
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018 int64
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1042 int32
	_ = v1042
	var v1045 int32
	_ = v1045
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1064 int32
	_ = v1064
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1078 int32
	_ = v1078
	var v1080 int32
	_ = v1080
	var v1081 int64
	_ = v1081
	var v1109 int32
	_ = v1109
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1115 int32
	_ = v1115
	v12 = m.G0
	v14 = v12 - int32(96)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1048, 4)))
	if v19 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v14 + int32(96)
	return v1115
L2:
	;
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4)))
	v1111 = F_sort_insert_key_1(m, l0, v1109, l1, int64(-1))
	mBase = m.M
	v1112 = m.ExcPending
	if v1112 != 0 {
		goto L8
	} else {
		goto L208
	}
L3:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4)))
	v412 = l0 + v407<<(uint(int32(3))%32) + int32(616)
	v413 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 8))) = v413 + int64(1)
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v418 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 6, 2))))
	if v418&int32(1) == int32(0) {
		goto L2
	} else {
		goto L91
	}
L4:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4)))
	v394 = F_ha_key_cmp(m, v386, v387+int32(8), l1, int32(2416), int32(65537), v14+int32(88))
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L8
	} else {
		goto L90
	}
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	v27 = F_ha_key_cmp(m, v20, v18+int32(8), l1, int32(2416), int32(131137), v14+int32(88))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 101548, 4)))
	if v222 != int32(2) {
		goto L2
	} else {
		goto L51
	}
L8:
	;
	return int32(0)
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 101548, 4)))
	switch v31 {
	case 0:
		goto L4
	default:
		goto L3
	case 2:
		goto L10
	}
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4)))
	v40 = F_ha_key_cmp(m, v32, v33+int32(8), l1, int32(2416), int32(65537), v14-int32(-64))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
	v43 = int32(24)
	v47 = v32 + v42*v43 - v43
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 4)))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))))
	if v53 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v220
	goto L3
L13:
	;
	if v32 == v140 {
		goto L12
	} else {
		goto L40
	}
L14:
	;
	v54 = v47
	v55 = l1 + v48
	v56 = v53
	goto L17
L15:
	;
	v130 = v47
	goto L16
L16:
	;
	v140 = v130
	goto L13
L17:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(21))), 0, 1))))
	if v61 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v130 = v126
	goto L16
L19:
	;
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(16))), 0, 2))))
	v74 = v69 + v73
	switch v56 - int32(1) {
	case 0, 1, 18:
		goto L30
	case 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13:
		goto L27
	case 6:
		goto L28
	case 14, 15, 16, 17:
		goto L29
	default:
		v123 = v70
		goto L26
	}
L20:
	;
	v69 = v55
	v70 = v55
	goto L19
L21:
	;
	goto L22
L22:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	if v64 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v140 = v54
	goto L13
L24:
	;
	goto L25
L25:
	;
	v68 = v55 + int32(1)
	v69 = v68
	v70 = v68
	goto L19
L26:
	;
	v126 = v54 + int32(24)
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(44))), 0, 1))))
	if v129 != 0 {
		v54 = v126
		v55 = v123
		v56 = v129
		goto L17
	} else {
		goto L39
	}
L27:
	;
	v123 = v74
	goto L26
L28:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(14))), 0, 1))))
	if v114&int32(1) == int32(0) {
		v123 = v74
		goto L26
	} else {
		goto L38
	}
L29:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if v98 != int32(255) {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(14))), 0, 1))))
	if v79&int32(1) == int32(0) {
		v123 = v74
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if v84 != int32(255) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v94 = v84
	v95 = int32(1)
	goto L34
L33:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 2, 1))))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 1, 1))))
	v94 = v88 | v89<<(uint(int32(8))%32)
	v95 = int32(3)
	goto L34
L34:
	;
	v123 = v69 + v95 + v94
	goto L26
L35:
	;
	v108 = v98
	v109 = int32(1)
	goto L37
L36:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 2, 1))))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 1, 1))))
	v108 = v102 | v103<<(uint(int32(8))%32)
	v109 = int32(3)
	goto L37
L37:
	;
	v123 = v69 + v109 + v108
	goto L26
L38:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	v123 = v69 + v119 + int32(1)
	goto L26
L39:
	;
	goto L18
L40:
	;
	v144 = base.I32_div_s(v140-v32, int32(24))
	if base.Ui32(int32(2)) <= base.Ui32(v144) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v150 = v144 & int32(-2)
	v153 = l0 + int32(888)
	v154 = v150
	goto L44
L42:
	;
	v181 = int32(0)
	goto L43
L43:
	;
	v192 = v181<<(uint(int32(3))%32) + l0 + int32(888)
	v193 = v144 - v181
	goto L48
L44:
	;
	v162 = int32(0)
	base.Simd_p_fx101(m, v153, 0x1, 0x1)
	v171 = v154 - int32(2)
	if v171 != 0 {
		v153 = v153 + int32(16)
		v154 = v171
		goto L44
	} else {
		goto L46
	}
L45:
	;
	if v150 == v144 {
		goto L12
	} else {
		goto L47
	}
L46:
	;
	goto L45
L47:
	;
	v181 = v150
	goto L43
L48:
	;
	v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 8))) = v201 + int64(1)
	v208 = v193 - int32(1)
	if v208 != 0 {
		v192 = v192 + int32(8)
		v193 = v208
		goto L48
	} else {
		goto L50
	}
L49:
	;
	goto L12
L50:
	;
	goto L49
L51:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 20, 1))))
	if v229 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if v316 == v225 {
		goto L2
	} else {
		goto L79
	}
L53:
	;
	v230 = v225
	v231 = l1
	v232 = v229
	goto L56
L54:
	;
	v306 = v225
	goto L55
L55:
	;
	v316 = v306
	goto L52
L56:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+int32(21))), 0, 1))))
	if v237 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	v306 = v302
	goto L55
L58:
	;
	v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+int32(16))), 0, 2))))
	v250 = v245 + v249
	switch v232 - int32(1) {
	case 0, 1, 18:
		goto L69
	case 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13:
		goto L66
	case 6:
		goto L67
	case 14, 15, 16, 17:
		goto L68
	default:
		v299 = v246
		goto L65
	}
L59:
	;
	v245 = v231
	v246 = v231
	goto L58
L60:
	;
	goto L61
L61:
	;
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))))
	if v240 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v316 = v230
	goto L52
L63:
	;
	goto L64
L64:
	;
	v244 = v231 + int32(1)
	v245 = v244
	v246 = v244
	goto L58
L65:
	;
	v302 = v230 + int32(24)
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+int32(44))), 0, 1))))
	if v305 != 0 {
		v230 = v302
		v231 = v299
		v232 = v305
		goto L56
	} else {
		goto L78
	}
L66:
	;
	v299 = v250
	goto L65
L67:
	;
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+int32(14))), 0, 1))))
	if v290&int32(1) == int32(0) {
		v299 = v250
		goto L65
	} else {
		goto L77
	}
L68:
	;
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
	if v274 != int32(255) {
		goto L74
	} else {
		goto L75
	}
L69:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+int32(14))), 0, 1))))
	if v255&int32(1) == int32(0) {
		v299 = v250
		goto L65
	} else {
		goto L70
	}
L70:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
	if v260 != int32(255) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v270 = v260
	v271 = int32(1)
	goto L73
L72:
	;
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 2, 1))))
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 1, 1))))
	v270 = v264 | v265<<(uint(int32(8))%32)
	v271 = int32(3)
	goto L73
L73:
	;
	v299 = v245 + v271 + v270
	goto L65
L74:
	;
	v284 = v274
	v285 = int32(1)
	goto L76
L75:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 2, 1))))
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 1, 1))))
	v284 = v278 | v279<<(uint(int32(8))%32)
	v285 = int32(3)
	goto L76
L76:
	;
	v299 = v245 + v285 + v284
	goto L65
L77:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
	v299 = v245 + v295 + int32(1)
	goto L65
L78:
	;
	goto L57
L79:
	;
	v321 = base.I32_div_s(v316-v225, int32(24))
	if base.Ui32(int32(2)) <= base.Ui32(v321) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v327 = v321 & int32(-2)
	v330 = l0 + int32(888)
	v331 = v327
	goto L83
L81:
	;
	v355 = int32(0)
	goto L82
L82:
	;
	v369 = v355<<(uint(int32(3))%32) + l0 + int32(888)
	v370 = v321 - v355
	goto L87
L83:
	;
	v339 = int32(0)
	base.Simd_p_fx101(m, v330, 0x1, 0x1)
	v348 = v331 - int32(2)
	if v348 != 0 {
		v330 = v330 + int32(16)
		v331 = v348
		goto L83
	} else {
		goto L85
	}
L84:
	;
	if v327 == v321 {
		goto L2
	} else {
		goto L86
	}
L85:
	;
	goto L84
L86:
	;
	v355 = v327
	goto L82
L87:
	;
	v378 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 8))) = v378 + int64(1)
	v385 = v370 - int32(1)
	if v385 != 0 {
		v369 = v369 + int32(8)
		v370 = v385
		goto L87
	} else {
		goto L89
	}
L88:
	;
	goto L2
L89:
	;
	goto L88
L90:
	;
	goto L3
L91:
	;
	if v27 != 0 {
		goto L2
	} else {
		goto L92
	}
L92:
	;
	v423 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 8))) = v423 + int64(1)
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4)))
	v428 = int32(0)
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 6, 1))))
	if v434&int32(40) == v428 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 576, 4)))
	v516 = v509 + l1 - (v428 + v514)
	switch v514 - int32(2) {
	case 0:
		goto L118
	case 1:
		goto L119
	case 2:
		goto L120
	case 3:
		goto L121
	case 4:
		goto L122
	case 5:
		goto L123
	case 6:
		goto L124
	default:
		v663 = int64(0)
		goto L117
	}
L94:
	;
	v439 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 14, 2))))
	v509 = v439
	goto L93
L95:
	;
	goto L96
L96:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 32, 4)))
	v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 20, 1))))
	if v441 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v500 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 16, 2))))
	v509 = v500 + (v497 - l1)
	goto L93
L98:
	;
	v496 = v440
	v497 = l1
	goto L97
L99:
	;
	goto L100
L100:
	;
	v446 = v440
	v447 = l1
	goto L101
L101:
	;
	v452 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446+int32(14))), 0, 2))))
	if v452&int32(16) == int32(0) {
		goto L105
	} else {
		goto L106
	}
L102:
	;
	v496 = v490
	v497 = v488
	goto L97
L103:
	;
	v490 = v446 + int32(24)
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446+int32(44))), 0, 1))))
	if v493 != 0 {
		v446 = v490
		v447 = v488
		goto L101
	} else {
		goto L115
	}
L104:
	;
	if v452&int32(41) != 0 {
		goto L109
	} else {
		goto L110
	}
L105:
	;
	v462 = v447
	goto L104
L106:
	;
	goto L107
L107:
	;
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))))
	v459 = v447 + int32(1)
	if v457 == int32(0) {
		v488 = v459
		goto L103
	} else {
		goto L108
	}
L108:
	;
	v462 = v459
	goto L104
L109:
	;
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 1))))
	if v466 != int32(255) {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	goto L111
L111:
	;
	v482 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446+int32(16))), 0, 2))))
	v488 = v462 + v482
	goto L103
L112:
	;
	v476 = v466
	v477 = int32(1)
	goto L114
L113:
	;
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 2, 1))))
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 1, 1))))
	v476 = v470 | v471<<(uint(int32(8))%32)
	v477 = int32(3)
	goto L114
L114:
	;
	v488 = v462 + v477 + v476
	goto L103
L115:
	;
	goto L102
L116:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 224, 8))) = v669
	v672 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2808, 8)))
	if v672&int64(206158430208) == int64(68719476736) {
		goto L128
	} else {
		goto L129
	}
L117:
	;
	v664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 560, 1))))
	if v664&int32(5) != 0 {
		goto L125
	} else {
		goto L126
	}
L118:
	;
	v657 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 1, 1))))
	v658 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 1))))
	v663 = v657 | v658<<(uint(int64(8))%64)
	goto L117
L119:
	;
	v648 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 2, 1))))
	v649 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 1, 1))))
	v653 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 1))))
	v663 = v648 | v649<<(uint(int64(8))%64) | v653<<(uint(int64(16))%64)
	goto L117
L120:
	;
	v635 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 3, 1))))
	v636 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 2, 1))))
	v640 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 1, 1))))
	v644 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 1))))
	v663 = v635 | v636<<(uint(int64(8))%64) | v640<<(uint(int64(16))%64) | v644<<(uint(int64(24))%64)
	goto L117
L121:
	;
	v617 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 1))))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+int32(1))), 0, 4)))
	v628 = int32(8)
	v663 = v617<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v622^base.I32_rotr(v622, int32(16)))&int32(-16711936))>>(uint(v628)%32))^base.I32_rotr(v622, v628))
	goto L117
L122:
	;
	v584 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4))))
	v594 = int64(8)
	v605 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+int32(4))), 0, 2))))
	v663 = v584<<(uint(int64(40))%64)&int64(280375465082880) | v584<<(uint(int64(24))%64)&int64(1095216660480) | (v584<<(uint(v594)%64)&int64(4278190080) | int64(base.Ui64(v584)>>(uint(v594)%64))&int64(16711680) | (v605<<(uint(v594)%64)&int64(65280) | int64(base.Ui64(v605<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	goto L117
L123:
	;
	v555 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4))))
	v564 = int64(16)
	v572 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 4, 2))))
	v578 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 6, 1))))
	v663 = v555<<(uint(int64(48))%64)&int64(71776119061217280) | (v555<<(uint(int64(32))%64)&int64(280375465082880) | v555<<(uint(v564)%64)&int64(1095216660480)) | (v555&int64(4278190080) | v572<<(uint(v564)%64)&int64(16711680) | (v578 | v572&int64(65280)))
	goto L117
L124:
	;
	v519 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 8)))
	v520 = int64(56)
	v522 = int64(65280)
	v524 = int64(40)
	v527 = int64(16711680)
	v529 = int64(24)
	v531 = int64(4278190080)
	v533 = int64(8)
	v663 = v519<<(uint(v520)%64) | v519&v522<<(uint(v524)%64) | (v519&v527<<(uint(v529)%64) | v519&v531<<(uint(v533)%64)) | (int64(base.Ui64(v519)>>(uint(v533)%64))&v531 | int64(base.Ui64(v519)>>(uint(v529)%64))&v527 | (int64(base.Ui64(v519)>>(uint(v524)%64))&v522 | int64(base.Ui64(v519)>>(uint(v520)%64))))
	goto L117
L125:
	;
	v669 = v663
	goto L127
L126:
	;
	v667 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 272, 4))))
	v669 = v663 * v667
	goto L127
L127:
	;
	goto L116
L128:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2808, 8))) = v672 | int64(137438953472)
	goto L130
L129:
	;
	goto L130
L130:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4)))
	v681 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 224, 8)))
	v683 = v14 - int32(-64)
	v685 = F_longlong10_to_str(m, v681, v683, int32(-10))
	mBase = m.M
	goto L131
L131:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4)))
	v687 = int32(0)
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4)))
	v691 = v689 + int32(8)
	v696 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 6, 1))))
	if v696&int32(40) == v687 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 0, 4)))
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 576, 4)))
	v778 = v771 + v691 - (v687 + v776)
	switch v776 - int32(2) {
	case 0:
		goto L157
	case 1:
		goto L158
	case 2:
		goto L159
	case 3:
		goto L160
	case 4:
		goto L161
	case 5:
		goto L162
	case 6:
		goto L163
	default:
		v925 = int64(0)
		goto L156
	}
L133:
	;
	v701 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 14, 2))))
	v771 = v701
	goto L132
L134:
	;
	goto L135
L135:
	;
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 32, 4)))
	v703 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 20, 1))))
	if v703 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	v762 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 16, 2))))
	v771 = v762 + (v759 - v691)
	goto L132
L137:
	;
	v758 = v702
	v759 = v691
	goto L136
L138:
	;
	goto L139
L139:
	;
	v708 = v702
	v709 = v691
	goto L140
L140:
	;
	v714 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+int32(14))), 0, 2))))
	if v714&int32(16) == int32(0) {
		goto L144
	} else {
		goto L145
	}
L141:
	;
	v758 = v752
	v759 = v750
	goto L136
L142:
	;
	v752 = v708 + int32(24)
	v755 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+int32(44))), 0, 1))))
	if v755 != 0 {
		v708 = v752
		v709 = v750
		goto L140
	} else {
		goto L154
	}
L143:
	;
	if v714&int32(41) != 0 {
		goto L148
	} else {
		goto L149
	}
L144:
	;
	v724 = v709
	goto L143
L145:
	;
	goto L146
L146:
	;
	v719 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 0, 1))))
	v721 = v709 + int32(1)
	if v719 == int32(0) {
		v750 = v721
		goto L142
	} else {
		goto L147
	}
L147:
	;
	v724 = v721
	goto L143
L148:
	;
	v728 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 1))))
	if v728 != int32(255) {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	goto L150
L150:
	;
	v744 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+int32(16))), 0, 2))))
	v750 = v724 + v744
	goto L142
L151:
	;
	v738 = v728
	v739 = int32(1)
	goto L153
L152:
	;
	v732 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 2, 1))))
	v733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 1, 1))))
	v738 = v732 | v733<<(uint(int32(8))%32)
	v739 = int32(3)
	goto L153
L153:
	;
	v750 = v724 + v739 + v738
	goto L142
L154:
	;
	goto L141
L155:
	;
	v933 = v14 + int32(32)
	v935 = F_longlong10_to_str(m, v931, v933, int32(-10))
	mBase = m.M
	goto L167
L156:
	;
	v926 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 560, 1))))
	if v926&int32(5) != 0 {
		goto L164
	} else {
		goto L165
	}
L157:
	;
	v919 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 1, 1))))
	v920 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 0, 1))))
	v925 = v919 | v920<<(uint(int64(8))%64)
	goto L156
L158:
	;
	v910 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 2, 1))))
	v911 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 1, 1))))
	v915 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 0, 1))))
	v925 = v910 | v911<<(uint(int64(8))%64) | v915<<(uint(int64(16))%64)
	goto L156
L159:
	;
	v897 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 3, 1))))
	v898 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 2, 1))))
	v902 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 1, 1))))
	v906 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 0, 1))))
	v925 = v897 | v898<<(uint(int64(8))%64) | v902<<(uint(int64(16))%64) | v906<<(uint(int64(24))%64)
	goto L156
L160:
	;
	v879 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 0, 1))))
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778+int32(1))), 0, 4)))
	v890 = int32(8)
	v925 = v879<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v884^base.I32_rotr(v884, int32(16)))&int32(-16711936))>>(uint(v890)%32))^base.I32_rotr(v884, v890))
	goto L156
L161:
	;
	v846 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 0, 4))))
	v856 = int64(8)
	v867 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778+int32(4))), 0, 2))))
	v925 = v846<<(uint(int64(40))%64)&int64(280375465082880) | v846<<(uint(int64(24))%64)&int64(1095216660480) | (v846<<(uint(v856)%64)&int64(4278190080) | int64(base.Ui64(v846)>>(uint(v856)%64))&int64(16711680) | (v867<<(uint(v856)%64)&int64(65280) | int64(base.Ui64(v867<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	goto L156
L162:
	;
	v817 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 0, 4))))
	v826 = int64(16)
	v834 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 4, 2))))
	v840 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 6, 1))))
	v925 = v817<<(uint(int64(48))%64)&int64(71776119061217280) | (v817<<(uint(int64(32))%64)&int64(280375465082880) | v817<<(uint(v826)%64)&int64(1095216660480)) | (v817&int64(4278190080) | v834<<(uint(v826)%64)&int64(16711680) | (v840 | v834&int64(65280)))
	goto L156
L163:
	;
	v781 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 0, 8)))
	v782 = int64(56)
	v784 = int64(65280)
	v786 = int64(40)
	v789 = int64(16711680)
	v791 = int64(24)
	v793 = int64(4278190080)
	v795 = int64(8)
	v925 = v781<<(uint(v782)%64) | v781&v784<<(uint(v786)%64) | (v781&v789<<(uint(v791)%64) | v781&v793<<(uint(v795)%64)) | (int64(base.Ui64(v781)>>(uint(v795)%64))&v793 | int64(base.Ui64(v781)>>(uint(v791)%64))&v789 | (int64(base.Ui64(v781)>>(uint(v786)%64))&v784 | int64(base.Ui64(v781)>>(uint(v782)%64))))
	goto L156
L164:
	;
	v931 = v925
	goto L166
L165:
	;
	v929 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 272, 4))))
	v931 = v925 * v929
	goto L166
L166:
	;
	goto L155
L167:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v933
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v683
	F_mi_check_print_warning(m, v17, int32(8504703), v14+int32(16))
	mBase = m.M
	v942 = m.ExcPending
	if v942 != 0 {
		goto L8
	} else {
		goto L168
	}
L168:
	;
	v943 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2808, 8))) = v943 | int64(1048576)
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 4)))
	v948 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 2811, 1))))
	if v948&int32(16) != 0 {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8963616, 0, 4)))
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	F__mi_print_key(m, v952, v953, l1, int32(2416))
	mBase = m.M
	v956 = m.ExcPending
	if v956 != 0 {
		goto L8
	} else {
		goto L172
	}
L170:
	;
	goto L171
L171:
	;
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 84, 4)))
	v959 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 2808, 8)))
	if v959&int64(36864) == int64(32768) {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	goto L171
L173:
	;
	F_mi_check_print_error(m, v958, int32(8537422), int32(0))
	mBase = m.M
	v967 = m.ExcPending
	if v967 != 0 {
		goto L8
	} else {
		goto L176
	}
L174:
	;
	goto L175
L175:
	;
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 80, 4)))
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 4)))
	v971 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 560, 1))))
	if v971&int32(4) != 0 {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	v1115 = int32(1)
	goto L1
L177:
	;
	F_mi_check_print_error(m, v958, int32(8451335), int32(0))
	mBase = m.M
	v977 = m.ExcPending
	if v977 != 0 {
		goto L8
	} else {
		goto L180
	}
L178:
	;
	goto L179
L179:
	;
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 292, 4)))
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 500, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 292, 4))) = v980
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 136, 4)))
	if v982 == int32(0) {
		goto L182
	} else {
		goto L183
	}
L180:
	;
	v1115 = int32(1)
	goto L1
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 292, 4))) = v979
	v1115 = int32(1)
	goto L1
L182:
	;
	v1064 = int32(1)
	v1068 = F_my_b_flush_io_cache(m, v969+int32(376), v1064)
	mBase = m.M
	v1069 = m.ExcPending
	if v1069 != 0 {
		goto L8
	} else {
		goto L203
	}
L183:
	;
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 324, 4)))
	v986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 168, 4)))
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v988 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 224, 8)))
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 512, 4)))
	v991 = m.T0[v990].(func(*base.Module, int32, int32, int64, int32) int32)(m, v969, v987, v988, int32(0))
	mBase = m.M
	v992 = m.ExcPending
	if v992 != 0 {
		goto L8
	} else {
		goto L185
	}
L184:
	;
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 136, 4)))
	if v1001 != 0 {
		goto L189
	} else {
		goto L190
	}
L185:
	;
	if v991 == int32(0) {
		goto L184
	} else {
		goto L186
	}
L186:
	;
	if v991 == int32(134) {
		goto L184
	} else {
		goto L187
	}
L187:
	;
	F_mi_check_print_error(m, v958, int32(8669272), int32(0))
	mBase = m.M
	v1000 = m.ExcPending
	if v1000 != 0 {
		goto L8
	} else {
		goto L188
	}
L188:
	;
	goto L181
L189:
	;
	v1002 = v985 + v986
	v1006 = int32(1)
	goto L192
L190:
	;
	goto L191
L191:
	;
	v1042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1226, 1))))
	if v1042 == int32(0) {
		goto L182
	} else {
		goto L201
	}
L192:
	;
	v1016 = v1006 - int32(1)
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v1018 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 224, 8)))
	v1019 = F__mi_make_key(m, v969, v1016, v1002, v1017, v1018)
	mBase = m.M
	v1020 = m.ExcPending
	if v1020 != 0 {
		goto L8
	} else {
		goto L194
	}
L193:
	;
	goto L191
L194:
	;
	v1021 = F__mi_ck_delete(m, v969, v1016, v1002, v1019)
	mBase = m.M
	v1022 = m.ExcPending
	if v1022 != 0 {
		goto L8
	} else {
		goto L195
	}
L195:
	;
	if v1021 != 0 {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v1006
	F_mi_check_print_error(m, v958, int32(8669226), v14)
	mBase = m.M
	v1026 = m.ExcPending
	if v1026 != 0 {
		goto L8
	} else {
		goto L199
	}
L197:
	;
	goto L198
L198:
	;
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 136, 4)))
	if base.Ui32(v1006) < base.Ui32(v1027) {
		v1006 = v1006 + int32(1)
		goto L192
	} else {
		goto L200
	}
L199:
	;
	goto L181
L200:
	;
	goto L193
L201:
	;
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v1046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 4)))
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 520, 4)))
	v1048 = m.T0[v1047].(func(*base.Module, int32, int32) int32)(m, v969, v1045)
	mBase = m.M
	v1049 = m.ExcPending
	if v1049 != 0 {
		goto L8
	} else {
		goto L202
	}
L202:
	;
	v1050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 748, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 748, 4))) = v1050 - v1048
	goto L182
L203:
	;
	if v1068 == int32(0) {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 4)))
	v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 508, 4)))
	v1074 = m.T0[v1073].(func(*base.Module, int32) int32)(m, v969)
	mBase = m.M
	v1075 = m.ExcPending
	if v1075 != 0 {
		goto L8
	} else {
		goto L207
	}
L205:
	;
	v1078 = v1064
	goto L206
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 292, 4))) = v979
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 4, 4)))
	v1081 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1080)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1080)), 0, 8))) = v1081 - int64(1)
	v1115 = v1078
	goto L1
L207:
	;
	v1078 = base.B2i32(v1074 != int32(0))
	goto L206
L208:
	;
	v1115 = v1111
	goto L1
}
func F_write_merge_key_varlen_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int64
	_ = v147
	var v159 int32
	_ = v159
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	if l4 != int64(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v159
L2:
	;
	v21 = l2
	v26 = int64(1)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v159 = int32(0)
	goto L1
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(544))), 0, 4)))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 6, 1))))
	if v33&int32(40) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L4
L7:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v108)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	if base.Ui32(v111+int32(2)) <= base.Ui32(v110) {
		goto L31
	} else {
		goto L32
	}
L8:
	;
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 14, 2))))
	v108 = v38
	goto L7
L9:
	;
	goto L10
L10:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4)))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 1))))
	if v40 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 2))))
	v108 = v99 + (v96 - v21)
	goto L7
L12:
	;
	v95 = v39
	v96 = v21
	goto L11
L13:
	;
	goto L14
L14:
	;
	v45 = v39
	v46 = v21
	goto L15
L15:
	;
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(14))), 0, 2))))
	if v51&int32(16) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v95 = v89
	v96 = v87
	goto L11
L17:
	;
	v89 = v45 + int32(24)
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(44))), 0, 1))))
	if v92 != 0 {
		v45 = v89
		v46 = v87
		goto L15
	} else {
		goto L29
	}
L18:
	;
	if v51&int32(41) != 0 {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v61 = v46
	goto L18
L20:
	;
	goto L21
L21:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	v58 = v46 + int32(1)
	if v56 == int32(0) {
		v87 = v58
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v61 = v58
	goto L18
L23:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	if v65 != int32(255) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(16))), 0, 2))))
	v87 = v61 + v81
	goto L17
L26:
	;
	v75 = v65
	v76 = int32(1)
	goto L28
L27:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 2, 1))))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1, 1))))
	v75 = v69 | v70<<(uint(int32(8))%32)
	v76 = int32(3)
	goto L28
L28:
	;
	v87 = v61 + v76 + v75
	goto L17
L29:
	;
	goto L16
L30:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v133 = v129 & int32(65535)
	if base.Ui32(v130+v133) <= base.Ui32(v131) {
		goto L38
	} else {
		goto L39
	}
L31:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 2))) = uint16(v108)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v118 = v116 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v118
	v129 = v108
	v130 = v118
	goto L30
L32:
	;
	goto L33
L33:
	;
	v123 = F__my_b_write(m, l1, v12+int32(14), int32(2))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	return int32(0)
L35:
	;
	if v123 != 0 {
		v159 = v123
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))))
	v129 = v128
	v130 = v127
	goto L30
L37:
	;
	v147 = v26 + int64(1)
	if base.Ui64(v147) <= base.Ui64(l4) {
		v21 = v21 + l3
		v26 = v147
		goto L5
	} else {
		goto L47
	}
L38:
	;
	if v133 == int32(0) {
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v142 = F__my_b_write(m, l1, v21, v133)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L34
	} else {
		goto L45
	}
L41:
	;
	if v133 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	base.MemoryCopy(m, v130, v21, v133)
	goto L44
L43:
	;
	goto L44
L44:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v139 + v133
	goto L37
L45:
	;
	if v142 != 0 {
		v159 = v142
		goto L1
	} else {
		goto L46
	}
L46:
	;
	goto L37
L47:
	;
	goto L6
}
