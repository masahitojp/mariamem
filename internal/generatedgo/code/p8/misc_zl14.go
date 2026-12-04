package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL14check_log_pathP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(688)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v10 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(688)
	return v194
L2:
	;
	v194 = v4
	goto L1
L3:
	;
	goto L4
L4:
	;
	v13 = int32(1)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v14 == int32(0) {
		v194 = v13
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	if base.Ui32(int32(513)) <= base.Ui32(v17) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v20
	F_my_error(m, int32(1680), int32(0), v8)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v30 = F_unpack_filename(m, v8+int32(176), v14)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L9
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	v194 = v13
	goto L1
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 4))) = v30
	if v30 == int32(0) {
		v194 = v13
		goto L1
	} else {
		goto L12
	}
L12:
	;
	if base.Ui32(int32(6)) <= base.Ui32(v30) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v37 = v8 + v30
	v39 = v37 + int32(170)
	v40 = int32(8609203)
	v41 = int32(0)
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	if v44 == v41 {
		v67 = v40
		v69 = v41
		goto L17
	} else {
		goto L18
	}
L14:
	;
	goto L15
L15:
	;
	v120 = F_my_stat(m, v8+int32(176), v8+int32(24), int32(0))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L9
	} else {
		goto L42
	}
L16:
	;
	if v71-v73 == int32(0) {
		v194 = v13
		goto L1
	} else {
		goto L28
	}
L17:
	;
	v71 = F_tolower(m, v69)
	mBase = m.M
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	v73 = F_tolower(m, v72)
	mBase = m.M
	goto L16
L18:
	;
	v49 = v37 + int32(171)
	v50 = v40
	v51 = v44
	goto L19
L19:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if v54 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v67 = v62
	v69 = v41
	goto L17
L21:
	;
	v67 = v50
	v69 = v51
	goto L17
L22:
	;
	goto L23
L23:
	;
	if v51 == v54 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v61 = int32(1)
	v62 = v50 + v61
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if v63 != 0 {
		v49 = v49 + v61
		v50 = v62
		v51 = v63
		goto L19
	} else {
		goto L27
	}
L25:
	;
	v58 = F_tolower(m, v51)
	mBase = m.M
	v59 = F_tolower(m, v54)
	mBase = m.M
	if v58 == v59 {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v67 = v50
	v69 = v51
	goto L17
L27:
	;
	goto L20
L28:
	;
	v77 = int32(8583961)
	v78 = int32(0)
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	if v81 == v78 {
		v104 = v77
		v106 = v78
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v108-v110 == int32(0) {
		v194 = v13
		goto L1
	} else {
		goto L41
	}
L30:
	;
	v108 = F_tolower(m, v106)
	mBase = m.M
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
	v110 = F_tolower(m, v109)
	mBase = m.M
	goto L29
L31:
	;
	v86 = v37 + int32(171)
	v87 = v77
	v88 = v81
	goto L32
L32:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	if v91 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v104 = v99
	v106 = v78
	goto L30
L34:
	;
	v104 = v87
	v106 = v88
	goto L30
L35:
	;
	goto L36
L36:
	;
	if v88 == v91 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v98 = int32(1)
	v99 = v87 + v98
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v100 != 0 {
		v86 = v86 + v98
		v87 = v99
		v88 = v100
		goto L32
	} else {
		goto L40
	}
L38:
	;
	v95 = F_tolower(m, v88)
	mBase = m.M
	v96 = F_tolower(m, v91)
	mBase = m.M
	if v95 == v96 {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v104 = v87
	v106 = v88
	goto L30
L40:
	;
	goto L33
L41:
	;
	goto L15
L42:
	;
	if v120 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4)))
	v194 = base.B2i32(v122&int32(57472) != int32(32896))
	goto L1
L44:
	;
	goto L45
L45:
	;
	v128 = v8 + int32(176)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v140 = v129 - int32(1)
	v142 = v129
	goto L48
L46:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 4)))
	if base.Ui32(int32(256)) <= base.Ui32(v170-v171) {
		goto L64
	} else {
		goto L65
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(172))), 0, 4))) = v167 - v128
	goto L46
L48:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	if v143 != int32(47) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	if v157 == int32(47) {
		goto L61
	} else {
		goto L62
	}
L50:
	;
	goto L49
L51:
	;
	v140 = v158
	v142 = v142 + int32(1)
	goto L48
L52:
	;
	if v143 != 0 {
		v158 = v140
		goto L51
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v158 = v142
	goto L51
L55:
	;
	v146 = int32(510)
	v149 = v140 - v129 + int32(1)
	if v146 <= v149 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v152 = v146
	goto L58
L57:
	;
	v152 = v149
	goto L58
L58:
	;
	v153 = F_strmake(m, v128, v129, v152)
	mBase = m.M
	if v153 == v128 {
		v167 = v128
		goto L47
	} else {
		goto L59
	}
L59:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(1))), 0, 1))))
	if v157 != 0 {
		goto L50
	} else {
		goto L60
	}
L60:
	;
	v167 = v153
	goto L47
L61:
	;
	v167 = v153
	goto L47
L62:
	;
	goto L63
L63:
	;
	v163 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 2))) = uint16(v163)
	v167 = v153 + int32(1)
	goto L47
L64:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v175
	F_my_error(m, int32(1680), int32(0), v8+int32(16))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L9
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	if v171 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v194 = v13
	goto L1
L68:
	;
	v194 = int32(0)
	goto L1
L69:
	;
	goto L70
L70:
	;
	v189 = F_access(m, v8+int32(176), int32(2))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L9
	} else {
		goto L71
	}
L71:
	;
	v194 = base.B2i32(v189 != int32(0))
	goto L1
}
func F__ZL14cmp_file_namesPKvS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406120, 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = F_strlen(m, v7)
	mBase = m.M
	v9 = F_strlen(m, v4)
	mBase = m.M
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 108, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v6, v7, v8, v4, v9, int32(0))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		return v13
	}
}
func F__ZL14create_handlerP10handlertonP11TABLE_SHAREP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int64
	_ = v22
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v61, v61__h uint64
	_, _ = v61, v61__h
	v4, v4__h = 0x0, 0x0
	v6 = m.G0
	v8 = F_alloc_root(m, l2, int32(1304))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 136, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 124, 4))) = v18
			v22 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 8))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4))) = v8
			base.MemoryFill(m, v8+int32(144), v18, int32(68))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 232, 8))) = v22
			v40, v40__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v8, int32(216), v40, v40__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 368, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 352, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 332, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 252, 8))) = v22
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 248, 1))) = uint8(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 240, 8))) = int64(8192)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 372, 1))) = uint8(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1064, 8))) = v22
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 392, 8))) = int64(34359738432)
			v61, v61__h = 0xffffffffffffffff, 0x4000000040
			base.Simd_p_v128_store(m, v8, int32(376), v61, v61__h)
			base.Simd_p_v128_store(m, v8, int32(400), v4, v4__h)
			base.Simd_p_v128_store(m, v8, int32(416), v4, v4__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1080, 1))) = uint8(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1084, 4))) = v18
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1088, 1))) = uint8(v18)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1072, 8))) = int64(64)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1120, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1112, 8))) = v22
			base.Simd_p_v128_store(m, v8, int32(1096), v4, v4__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1136, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1144, 8))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1152, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1128, 8))) = v22
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1212, 8))) = int64(2)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1208, 2))) = uint16(v18)
			base.MemoryFill(m, v8+int32(432), v18, int32(632))
			base.Simd_p_v128_store(m, v8, int32(1224), v4, v4__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1296, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16882076)
		} else {
		}
		return v8
	}
}
func F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int64
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v41 int64
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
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
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v342 int32
	_ = v342
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	v13 = m.G0
	v15 = v13 - int32(672)
	m.G0 = v15
	v17 = int32(48)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v17)), 0, 4)))
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4))) = v19
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = uint32(v20)
	v27 = int64(base.Ui64(v20) >> (uint(int64(32)) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = uint32(v27)
	v32 = F_fprintf(m, l0, int32(8924676), v15+v17)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m, l0, v34, v37)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 8))) = v41
	v46 = F_fprintf(m, l0, int32(8426487), v15+int32(32))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	switch v49&int32(7) - int32(2) {
	case 0:
		v60 = int32(8739157)
		goto L5
	case 1:
		goto L6
	default:
		goto L7
	}
L5:
	;
	v63 = F_fwrite(m, v60, int32(12), int32(1), l0)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L1
	} else {
		goto L9
	}
L6:
	;
	v60 = int32(8721679)
	goto L5
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8704429), int32(5351))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L9:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if v65&int32(512) != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v71 = F_fwrite(m, int32(8700123), int32(21), int32(1), l0)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L1
	} else {
		goto L13
	}
L11:
	;
	v74 = v65
	goto L12
L12:
	;
	if v74&int32(1024) != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v74 = v73
	goto L12
L14:
	;
	v80 = F_fwrite(m, int32(8541273), int32(22), int32(1), l0)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L1
	} else {
		goto L17
	}
L15:
	;
	v83 = v74
	goto L16
L16:
	;
	if v83&int32(2048) != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v83 = v82
	goto L16
L18:
	;
	v89 = F_fwrite(m, int32(8548093), int32(17), int32(1), l0)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L1
	} else {
		goto L21
	}
L19:
	;
	v92 = v83
	goto L20
L20:
	;
	if v92&int32(256) != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v92 = v91
	goto L20
L22:
	;
	v98 = F_fwrite(m, int32(8601909), int32(8), int32(1), l0)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L1
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	F_fputc(m, int32(10), l0)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L1
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	v103 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 668, 4))) = v103
	v105 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 2))) = uint16(v105)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 688, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4))) = v103
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v103)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v103
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 712, 4))) = v103
	v124 = l2 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 176, 4))) = v124
	v127 = l2 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 164, 4))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 4))) = v124
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v133 = v131 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v133)
	goto L27
L27:
	;
	v135 = F__Z16buf_page_try_get9page_id_tP5mtr_t(m, v20, l2)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(48))), 0, 4)))
	if v139 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	F__ZN5mtr_t6commitEv(m, l2)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L1
	} else {
		goto L77
	}
L30:
	;
	v143 = l1 - int32(-64)
	if v135 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v152 = int32(0)
	v154 = v139
	v155 = v15 - int32(-64)
	goto L34
L32:
	;
	goto L33
L33:
	;
	v330 = int32(0)
	v332 = v139
	goto L69
L34:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+int32(base.Ui32(v152)>>(uint(int32(3))%32)))), 0, 1))))
	if int32(base.Ui32(v164)>>(uint(v152&int32(7))%32))&int32(1) != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L29
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v152
	v174 = F_fprintf(m, l0, int32(8428334), v15+int32(16))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L1
	} else {
		goto L39
	}
L37:
	;
	v318 = v154
	v319 = v155
	goto L38
L38:
	;
	v322 = v152 + int32(1)
	if base.Ui32(v322) < base.Ui32(v318) {
		v152 = v322
		v154 = v318
		v155 = v319
		goto L34
	} else {
		goto L68
	}
L39:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 168, 4)))
	v180 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 42, 1))))
	if v180 < int32(0) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 32, 4)))
	v307 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v297, v298, v155, int32(base.Ui32(v299)>>(uint(int32(20))%32))&int32(1023), int32(-1), v15+int32(668))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L1
	} else {
		goto L64
	}
L41:
	;
	v297 = v290
	goto L40
L42:
	;
	v184 = v176 + int32(99)
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+int32(95))), 0, 2))))
	v188 = int32(8)
	v196 = int32(base.Ui32((v187<<(uint(v188)%32)|int32(base.Ui32(v187)>>(uint(v188)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v152 == v196 {
		v290 = v184
		goto L41
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+int32(96))), 0, 2))))
	v242 = int32(8)
	v250 = int32(base.Ui32((v241<<(uint(v242)%32)|int32(base.Ui32(v241)>>(uint(v242)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v250 == v152 {
		goto L55
	} else {
		goto L56
	}
L45:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v204 = v196
	v205 = v184
	goto L46
L46:
	;
	if v204 == int32(1) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v290 = v224
	goto L41
L48:
	;
	v297 = int32(0)
	goto L40
L49:
	;
	goto L50
L50:
	;
	v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205-int32(2))), 0, 2))))
	v213 = int32(8)
	if v212 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v223 = (v199 - int32(1)) & (v205 + (v212<<(uint(v213)%32)|int32(base.Ui32(v212)>>(uint(v213)%32)))&int32(65535))
	goto L53
L52:
	;
	v223 = int32(0)
	goto L53
L53:
	;
	v224 = v176 + v223
	v227 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224-int32(4))), 0, 2))))
	v228 = int32(8)
	v236 = int32(base.Ui32((v227<<(uint(v228)%32)|int32(base.Ui32(v227)>>(uint(v228)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v152 != v236 {
		v204 = v236
		v205 = v224
		goto L46
	} else {
		goto L54
	}
L54:
	;
	goto L47
L55:
	;
	v297 = v176 + int32(101)
	goto L40
L56:
	;
	goto L57
L57:
	;
	v256 = v250
	v258 = int32(101)
	goto L58
L58:
	;
	if v256 == int32(1) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v290 = v273
	goto L41
L60:
	;
	v297 = int32(0)
	goto L40
L61:
	;
	goto L62
L62:
	;
	v265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+v258-int32(2))), 0, 2))))
	v266 = int32(8)
	v272 = (v265<<(uint(v266)%32) | int32(base.Ui32(v265)>>(uint(v266)%32))) & int32(65535)
	v273 = v176 + v272
	v276 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273-int32(5))), 0, 2))))
	v285 = int32(base.Ui32((v276<<(uint(v266)%32)|int32(base.Ui32(v276)>>(uint(v266)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v152 != v285 {
		v256 = v285
		v258 = v272
		goto L58
	} else {
		goto L63
	}
L63:
	;
	goto L59
L64:
	;
	F_fputc(m, int32(32), l0)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L1
	} else {
		goto L65
	}
L65:
	;
	F__Z13rec_print_newP8_IO_FILEPKhPKt(m, l0, v297, v307)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L1
	} else {
		goto L66
	}
L66:
	;
	F_fputc(m, int32(10), l0)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L1
	} else {
		goto L67
	}
L67:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(48))), 0, 4)))
	v318 = v317
	v319 = v307
	goto L38
L68:
	;
	goto L35
L69:
	;
	v342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+int32(base.Ui32(v330)>>(uint(int32(3))%32)))), 0, 1))))
	if int32(base.Ui32(v342)>>(uint(v330&int32(7))%32))&int32(1) != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L29
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v330
	v350 = F_fprintf(m, l0, int32(8428334), v15)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L1
	} else {
		goto L74
	}
L72:
	;
	v356 = v332
	goto L73
L73:
	;
	v358 = v330 + int32(1)
	if base.Ui32(v358) < base.Ui32(v356) {
		v330 = v358
		v332 = v356
		goto L69
	} else {
		goto L76
	}
L74:
	;
	F_fputc(m, int32(10), l0)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L1
	} else {
		goto L75
	}
L75:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(48))), 0, 4)))
	v356 = v355
	goto L73
L76:
	;
	goto L70
L77:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 668, 4)))
	if v374 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	m.G0 = v15 + int32(672)
	return
L79:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 8, 4)))
	if v377 == int32(0) {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v380 = v377
	goto L81
L81:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v374, v380)
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L1
	} else {
		goto L83
	}
L82:
	;
	goto L78
L83:
	;
	if v392 != 0 {
		v380 = v392
		goto L81
	} else {
		goto L84
	}
L84:
	;
	goto L82
}
func F__ZL14print_keypartsP3THDP6st_keyj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if l2 != 0 {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v20 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 1))) = uint8(v20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16764744)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v24
	if v24 == v20 {
		v36 = v20
		goto L1
	} else {
		goto L7
	}
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v10 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v13 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 1))) = uint8(v13)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16764744)
	v36 = v13
	goto L1
L6:
	;
	goto L5
L7:
	;
	v31 = F__ZN11Json_writer10add_memberEPKc(m, v24, int32(8461555))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return
L9:
	;
	F__ZN11Json_writer11start_arrayEv(m, v24)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v36 = v24
	goto L1
L11:
	;
	v38 = l1
	v39 = l2
	goto L14
L12:
	;
	goto L13
L13:
	;
	if v36 != 0 {
		goto L25
	} else {
		goto L26
	}
L14:
	;
	if v36 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	goto L19
L17:
	;
	goto L18
L18:
	;
	v58 = v39 - int32(1)
	if v58 != 0 {
		v38 = v38 + int32(28)
		v39 = v58
		goto L14
	} else {
		goto L24
	}
L19:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 24, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4)))
	F__ZN11Json_writer7add_strEPKcm(m, v36, v43, v44)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L18
L21:
	;
	v47 = int32(m.ExcTag)
	v48 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	v51 = F__ZN17Json_writer_arrayD2Ev(m, v8)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L8
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	{
		m.ExcTag = uint32(v47)
		m.ExcVals[0] = uint64(v48)
		m.ExcPending = 1
	}
	goto L8
L24:
	;
	goto L15
L25:
	;
	goto L28
L26:
	;
	goto L27
L27:
	;
	m.G0 = v8 + int32(16)
	return
L28:
	;
	F__ZN11Json_writer9end_arrayEv(m, v36)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L27
L30:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L8
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL14yy_fatal_errorPKcPv_1(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = l0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	v11 = F_fprintf(m, v9, int32(8936394), v5)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8701598), int32(1814))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
