package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_FreeKeyExchange(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F_wolfSSL_Free(m, v4)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if v9 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return
L5:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 8))) = int64(0)
	goto L3
L6:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	if v10&int32(8192) == int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v25 != 0 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	F_wolfSSL_Free(m, v9)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L4
	} else {
		goto L12
	}
L10:
	;
	v18 = v10
	goto L11
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v18 & int32(-8193)
	goto L8
L12:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v18 = v17
	goto L11
L13:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	switch v26 - int32(10) {
	case 0:
		goto L21
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		v89 = v25
		goto L17
	case 5:
		goto L19
	case 27:
		goto L20
	default:
		goto L22
	}
L14:
	;
	goto L15
L15:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
	if v97 != 0 {
		goto L48
	} else {
		goto L49
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = int32(0)
	goto L15
L17:
	;
	F_wolfSSL_Free(m, v89)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L4
	} else {
		goto L47
	}
L18:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v86 == int32(0) {
		goto L16
	} else {
		goto L46
	}
L19:
	;
	if v25 != 0 {
		goto L43
	} else {
		goto L44
	}
L20:
	;
	if v25 != 0 {
		goto L39
	} else {
		goto L40
	}
L21:
	;
	v63 = F_wc_FreeRsaKey(m, v25)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L4
	} else {
		goto L37
	}
L22:
	;
	if v26 != int32(70) {
		v89 = v25
		goto L17
	} else {
		goto L23
	}
L23:
	;
	if v25 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L18
L25:
	;
	v33 = base.AtomicFence(m)
	v35 = v25 & int32(3)
	if v35 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	v59 = base.AtomicFence(m)
	goto L27
L29:
	;
	base.MemoryFill(m, v25, int32(0), int32(104))
	goto L28
L30:
	;
	goto L31
L31:
	;
	v42 = int32(4) - v35
	if v42 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	base.MemoryFill(m, v25, int32(0), v42)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v45 = v25 + v42
	v46 = int32(0)
	base.MemoryFill(m, v45, v46, int32(100))
	if v35 == v46 {
		goto L28
	} else {
		goto L35
	}
L35:
	;
	if v35 == int32(0) {
		goto L28
	} else {
		goto L36
	}
L36:
	;
	base.MemoryFill(m, v45+int32(100), int32(0), v35)
	goto L28
L37:
	;
	goto L18
L38:
	;
	goto L18
L39:
	;
	F_sp_clear(m, v25+int32(24))
	mBase = m.M
	F_sp_clear(m, v25+int32(2084))
	mBase = m.M
	F_sp_clear(m, v25+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v25+int32(6208))
	mBase = m.M
	goto L41
L40:
	;
	goto L41
L41:
	;
	goto L38
L42:
	;
	goto L18
L43:
	;
	F_sp_clear(m, v25)
	mBase = m.M
	F_sp_clear(m, v25+int32(2060))
	mBase = m.M
	F_sp_clear(m, v25+int32(4120))
	mBase = m.M
	goto L45
L44:
	;
	goto L45
L45:
	;
	goto L42
L46:
	;
	v89 = v86
	goto L17
L47:
	;
	goto L16
L48:
	;
	if v97 != 0 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	goto L50
L50:
	;
	return
L51:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
	if v106 != 0 {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	F_sp_clear(m, v97)
	mBase = m.M
	F_sp_clear(m, v97+int32(2060))
	mBase = m.M
	F_sp_clear(m, v97+int32(4120))
	mBase = m.M
	goto L54
L53:
	;
	goto L54
L54:
	;
	goto L51
L55:
	;
	F_wolfSSL_Free(m, v106)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L4
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4))) = int32(0)
	goto L50
L58:
	;
	goto L57
}
func F_end_key_cache(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
		m.T0[v7].(func(*base.Module, int32, int32))(m, v4, int32(1))
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v10 != 0 {
				F_my_free(m, v10)
				mBase = m.M
				v12 = m.ExcPending
				if v12 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(76))), 0, 4)))
					v23 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))) = uint8(v23)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65, 1))) = uint8(v23)
					return
				}
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(76))), 0, 4)))
				v23 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))) = uint8(v23)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65, 1))) = uint8(v23)
				return
			}
		}
	} else {
		return
	}
}
func F_get_key_user_stats(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4
	return l0
}
func F_key_rec_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v17 = v15 - v16
	v18 = l2 - v17
	v19 = l1 - v17
	v20 = l0
	v23 = v12
	v26 = int32(0)
	goto L2
L1:
	;
	return v128
L2:
	;
	v31 = int32(1)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	if base.Ui32(v32) <= base.Ui32(v31) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v128 = int32(0)
	goto L1
L4:
	;
	v35 = v31
	goto L6
L5:
	;
	v35 = v32
	goto L6
L6:
	;
	v37 = v20 + int32(4)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 4)))
	v40 = v35
	v41 = v38
	v45 = v26
	goto L7
L7:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(24))), 0, 1))))
	v56 = v54 & int32(128)
	if v56 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v121 != 0 {
		v20 = v37
		v23 = v121
		v26 = v115
		goto L2
	} else {
		goto L39
	}
L9:
	;
	v57 = int32(-1)
	goto L11
L10:
	;
	v57 = int32(1)
	goto L11
L11:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(27))), 0, 1))))
	if v61 == int32(0) {
		v88 = v45
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v120 = v40 - int32(1)
	if v120 != 0 {
		v40 = v120
		v41 = v41 + int32(28)
		v45 = v115
		goto L7
	} else {
		goto L38
	}
L13:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(12))), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 444, 4)))
	v98 = m.T0[v97].(func(*base.Module, int32) int32)(m, v58)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L34
	} else {
		goto L35
	}
L14:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
	if v64 == int32(0) {
		v88 = v45
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v56 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v69 = int32(1)
	goto L18
L17:
	;
	v69 = int32(-1)
	goto L18
L18:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 102, 1))))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v18)), 0, 1))))
	v73 = v70 & v72
	if v73 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v74 = v45
	goto L21
L20:
	;
	v74 = v69
	goto L21
L21:
	;
	if v73 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v75 = v57
	goto L24
L23:
	;
	v75 = v45
	goto L24
L24:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v19)), 0, 1))))
	v78 = v77 & v70
	if v78 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v79 = v74
	goto L27
L26:
	;
	v79 = v75
	goto L27
L27:
	;
	if v73 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v82 = int32(10)
	goto L30
L29:
	;
	v82 = int32(1)
	goto L30
L30:
	;
	if v78 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v85 = v82
	goto L33
L32:
	;
	v85 = base.B2i32(v73 != int32(0))
	goto L33
L33:
	;
	switch v85 {
	case 0:
		v88 = v79
		goto L13
	default:
		v128 = v79
		goto L1
	case 10:
		v115 = v79
		goto L12
	}
L34:
	;
	return int32(0)
L35:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 88, 4)))
	v103 = base.I32_div_u_s(v95, v102)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 264, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32, int32, int32, int32) int32)(m, v58, v90+v19, v90+v18, v103)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	if v106 == int32(0) {
		v115 = v88
		goto L12
	} else {
		goto L37
	}
L37:
	;
	return v106 * v57
L38:
	;
	goto L8
L39:
	;
	goto L3
}
func F_setup_key_functions_1(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	v12 = base.B2i32(v10 == int32(2))
	if v10 == int32(2) {
		v13 = int32(872)
	} else {
		v13 = int32(873)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v13
	if v10 == int32(2) {
		v17 = int32(874)
	} else {
		v17 = int32(875)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v17
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 2))))
	if v19&int32(32) != 0 {
		v63 = int32(878)
		v64 = int32(879)
		v65 = int32(876)
		v66 = int32(877)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v64
		v69 = v63
		v70 = int32(48)
		v71 = v65
		v72 = v66
	} else {
		if v19&int32(8) == int32(0) {
			v63 = int32(882)
			v64 = int32(883)
			v65 = int32(880)
			v66 = int32(881)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v64
			v69 = v63
			v70 = int32(48)
			v71 = v65
			v72 = v66
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(884)
			v36 = int32(879)
			v37 = int32(44)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 14, 2))))
			if v39&int32(2) == int32(0) {
				v69 = v36
				v70 = v37
				v71 = int32(880)
				v72 = int32(885)
			} else {
				v46 = int32(886)
				v47 = int32(887)
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				if v48 == int32(0) {
					v69 = v36
					v70 = v37
					v71 = v46
					v72 = v47
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
					if v51&int32(64)|v39&int32(16) != 0 {
						v69 = v36
						v70 = v37
						v71 = v46
						v72 = v47
					} else {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 84, 4)))
						if base.Ui32(int32(1)) < base.Ui32(v59) {
							v62 = int32(879)
						} else {
							v62 = int32(888)
						}
						v69 = v62
						v70 = v37
						v71 = v46
						v72 = v47
					}
				}
			}
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v70)), 0, 4))) = v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v72
	return
}
func F_sort_insert_key_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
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
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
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
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v254 int64
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int64
	_ = v270
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v346 int64
	_ = v346
	var v347 int64
	_ = v347
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	v18 = m.G0
	v20 = v18 - int32(160)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4))) = v20 + int32(84)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 80, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 96, 4)))
	if v30 == l1 {
		v34 = int32(0)
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 888, 4)))
		v34 = v33
	}
	v36 = l1 + int32(8)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2348, 4)))
	if v38 == int32(0) {
		v41 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2348, 4))) = v41
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 100, 4)))
		if v44 == l1 {
			F__ma_check_print_error(m, v24, int32(8479027), int32(0))
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				v376 = v41
				m.G0 = v20 + int32(160)
				return v376
			}
		} else {
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v37 + v52
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
			if v56 != 0 {
				base.MemoryFill(m, v37, int32(0), v56)
			} else {
			}
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
			v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 45, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v59-int32(4))), 0, 1))) = uint8(v64)
			v78 = int32(0)
			v80 = v34 + v52
			if v34 != 0 {
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
				v85 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v81-int32(3))), 0, 1))) = uint8(v85)
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				F__ma_kpointer(m, v28, v87, l3)
				mBase = m.M
				v89 = m.ExcPending
				if v89 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4))) = v22
					v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 42, 1))))
					if v96&int32(40) == int32(0) {
						v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 50, 2))))
						v171 = v101
					} else {
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4)))
						v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 20, 1))))
						if v103 == int32(0) {
							v158 = v102
							v159 = l2
						} else {
							v108 = v102
							v109 = l2
							for {
								v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(14))), 0, 2))))
								if v114&int32(16) == int32(0) {
									v124 = v109
									if v114&int32(41) != 0 {
										v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
										if v128 != int32(255) {
											v138 = v128
											v139 = int32(1)
										} else {
											v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 2, 1))))
											v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1, 1))))
											v138 = v132 | v133<<(uint(int32(8))%32)
											v139 = int32(3)
										}
										v150 = v124 + v139 + v138
									} else {
										v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(16))), 0, 2))))
										v150 = v124 + v144
									}
								} else {
									v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
									v121 = v109 + int32(1)
									if v119 == int32(0) {
										v150 = v121
									} else {
										v124 = v121
										if v114&int32(41) != 0 {
											v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
											if v128 != int32(255) {
												v138 = v128
												v139 = int32(1)
											} else {
												v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 2, 1))))
												v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1, 1))))
												v138 = v132 | v133<<(uint(int32(8))%32)
												v139 = int32(3)
											}
											v150 = v124 + v139 + v138
										} else {
											v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(16))), 0, 2))))
											v150 = v124 + v144
										}
									}
								}
								v152 = v108 + int32(24)
								v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(44))), 0, 1))))
								if v155 != 0 {
									v108 = v152
									v109 = v150
									continue
								} else {
									break
								}
								break
							}
							v158 = v152
							v159 = v150
						}
						v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 2))))
						v171 = v162 + (v159 - l2)
					}
					v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1372, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 4))) = v172
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4))) = v171 - v172
					v176 = int32(0)
					v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4)))
					v183 = m.T0[v182].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v20+int32(60), v34, v176, v78, v78, v20+int32(100))
					mBase = m.M
					v184 = m.ExcPending
					if v184 != 0 {
						return int32(0)
					} else {
						v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 100, 4)))
						m.T0[v189].(func(*base.Module, int32, int32, int32))(m, v22, v185+v34, v20+int32(100))
						mBase = m.M
						v191 = m.ExcPending
						if v191 != 0 {
							return int32(0)
						} else {
							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
							v196 = v183 + v80
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v192-int32(1))), 0, 1))) = uint8(v196)
							v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
							v203 = int32(base.Ui32(v196) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v198-int32(2))), 0, 1))) = uint8(v203)
							v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v183 + v205
							v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1468, 4)))
							if base.Ui32(v196) <= base.Ui32(v208) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v36
								v212 = v20 + int32(8)
								v214 = v20 + int32(60)
								v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4)))
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
								v218 = v216 + v217
								if v218 != 0 {
									v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
									v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
									base.MemoryCopy(m, v219, v220, v218)
								} else {
								}
								v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4))) = v222
								v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4))) = v224
								v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 12, 4))) = v226
								v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 16, 4))) = v228
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2344, 4))) = v80
								v376 = v176
								m.G0 = v20 + int32(160)
								return v376
							} else {
								v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
								v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2344, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v231-int32(1))), 0, 1))) = uint8(v235)
								v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
								v242 = int32(base.Ui32(v235) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v237-int32(2))), 0, 1))) = uint8(v242)
								v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 46, 2))))
								v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2344, 4)))
								v246 = v244 - v245
								if v246 != 0 {
									base.MemoryFill(m, v245+v37, int32(0), v246)
								} else {
								}
								v250 = int32(1)
								v254 = F__ma_new(m, v28, int32(3), v20+int32(80))
								mBase = m.M
								v255 = m.ExcPending
								if v255 != 0 {
									return int32(0)
								} else {
									if v254 == int64(-1) {
										v376 = v250
										m.G0 = v20 + int32(160)
										return v376
									} else {
										v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1110, 1))))
										if v258 != 0 {
											v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1110, 1))))
											if v261 == int32(1) {
												v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
												v266 = v264 + int32(1700)
												v267 = F___pthread_mutex_lock(m, v266)
												mBase = m.M
												v268 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 1545, 1))) = uint8(v268)
												v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 1336, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 264, 8))) = v270
												v272 = F___pthread_mutex_unlock(m, v266)
												mBase = m.M
												v275 = F_pthread_cond_signal(m, v264+int32(1728))
												mBase = m.M
											} else {
											}
											v278 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1110, 1))) = uint8(v278)
										} else {
										}
										v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4)))
										v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 12, 1))))
										if v281 != 0 {
											v283 = v28 + int32(512)
											v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4)))
											if v285 == int32(0) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v285 - int32(1)
												v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
												v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 4)))
											}
											v298 = int32(8)
											v299 = v20 + v298
											v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 16, 8))) = v254
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 8, 4))) = v37
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 4, 4))) = v22
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4))) = v28
											v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1380, 4)))
											v307 = v37 + v306
											v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307-int32(2))), 0, 1))))
											v313 = int32(1)
											v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307-v313)), 0, 1))))
											v316 = v310<<(uint(v298)%32) | v315
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 28, 4))) = v316
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 24, 4))) = v316
											v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1380, 4)))
											v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v319-int32(3))), 0, 1))))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 36, 4))) = v323
											if v323&v313 != 0 {
												v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 888, 4)))
												v329 = v328
											} else {
												v329 = int32(0)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 32, 4))) = v329
											v335 = F__ma_write_keypage(m, v20+int32(8), int32(6), int32(3))
											mBase = m.M
											v336 = m.ExcPending
											if v336 != 0 {
												return int32(0)
											} else {
												if v335 == int32(0) {
													v367 = F_sort_insert_key_2(m, l0, l1+int32(2352), v36, v254)
													mBase = m.M
													v368 = m.ExcPending
													if v368 != 0 {
														return int32(0)
													} else {
														if v367 != 0 {
															v376 = v250
															m.G0 = v20 + int32(160)
															return v376
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2348, 4))) = int32(0)
															v371 = F_sort_insert_key_2(m, l0, l1, l2, l3)
															mBase = m.M
															v372 = m.ExcPending
															if v372 != 0 {
																return int32(0)
															} else {
																v376 = v371
																m.G0 = v20 + int32(160)
																return v376
															}
														}
													}
												} else {
													v376 = v250
													m.G0 = v20 + int32(160)
													return v376
												}
											}
										} else {
											v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 100852, 4)))
											v340 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 46, 2))))
											v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1396, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v37
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v29
											v346 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1464, 4))))
											v347 = base.I64_div_u_s(v254, v346)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = v347
											v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1408, 4)))
											v352 = m.T0[v351].(func(*base.Module, int32) int32)(m, v20+int32(8))
											mBase = m.M
											v353 = m.ExcPending
											if v353 != 0 {
												return int32(0)
											} else {
												v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
												v355 = F_my_pwrite(m, v341, v354, v340, v254, v339)
												mBase = m.M
												v356 = m.ExcPending
												if v356 != 0 {
													return int32(0)
												} else {
													v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1412, 4)))
													m.T0[v359].(func(*base.Module, int32, int32))(m, v355, v20+int32(8))
													mBase = m.M
													v361 = m.ExcPending
													if v361 != 0 {
														return int32(0)
													} else {
														if v355 != 0 {
															v376 = v250
															m.G0 = v20 + int32(160)
															return v376
														} else {
															v367 = F_sort_insert_key_2(m, l0, l1+int32(2352), v36, v254)
															mBase = m.M
															v368 = m.ExcPending
															if v368 != 0 {
																return int32(0)
															} else {
																if v367 != 0 {
																	v376 = v250
																	m.G0 = v20 + int32(160)
																	return v376
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2348, 4))) = int32(0)
																	v371 = F_sort_insert_key_2(m, l0, l1, l2, l3)
																	mBase = m.M
																	v372 = m.ExcPending
																	if v372 != 0 {
																		return int32(0)
																	} else {
																		v376 = v371
																		m.G0 = v20 + int32(160)
																		return v376
																	}
																}
															}
														}
													}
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
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4))) = v22
				v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 42, 1))))
				if v96&int32(40) == int32(0) {
					v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 50, 2))))
					v171 = v101
				} else {
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4)))
					v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 20, 1))))
					if v103 == int32(0) {
						v158 = v102
						v159 = l2
					} else {
						v108 = v102
						v109 = l2
						for {
							v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(14))), 0, 2))))
							if v114&int32(16) == int32(0) {
								v124 = v109
								if v114&int32(41) != 0 {
									v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
									if v128 != int32(255) {
										v138 = v128
										v139 = int32(1)
									} else {
										v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 2, 1))))
										v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1, 1))))
										v138 = v132 | v133<<(uint(int32(8))%32)
										v139 = int32(3)
									}
									v150 = v124 + v139 + v138
								} else {
									v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(16))), 0, 2))))
									v150 = v124 + v144
								}
							} else {
								v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
								v121 = v109 + int32(1)
								if v119 == int32(0) {
									v150 = v121
								} else {
									v124 = v121
									if v114&int32(41) != 0 {
										v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
										if v128 != int32(255) {
											v138 = v128
											v139 = int32(1)
										} else {
											v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 2, 1))))
											v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1, 1))))
											v138 = v132 | v133<<(uint(int32(8))%32)
											v139 = int32(3)
										}
										v150 = v124 + v139 + v138
									} else {
										v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(16))), 0, 2))))
										v150 = v124 + v144
									}
								}
							}
							v152 = v108 + int32(24)
							v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(44))), 0, 1))))
							if v155 != 0 {
								v108 = v152
								v109 = v150
								continue
							} else {
								break
							}
							break
						}
						v158 = v152
						v159 = v150
					}
					v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 2))))
					v171 = v162 + (v159 - l2)
				}
				v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1372, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 4))) = v172
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4))) = v171 - v172
				v176 = int32(0)
				v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4)))
				v183 = m.T0[v182].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v20+int32(60), v34, v176, v78, v78, v20+int32(100))
				mBase = m.M
				v184 = m.ExcPending
				if v184 != 0 {
					return int32(0)
				} else {
					v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 100, 4)))
					m.T0[v189].(func(*base.Module, int32, int32, int32))(m, v22, v185+v34, v20+int32(100))
					mBase = m.M
					v191 = m.ExcPending
					if v191 != 0 {
						return int32(0)
					} else {
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
						v196 = v183 + v80
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v192-int32(1))), 0, 1))) = uint8(v196)
						v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
						v203 = int32(base.Ui32(v196) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v198-int32(2))), 0, 1))) = uint8(v203)
						v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v183 + v205
						v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1468, 4)))
						if base.Ui32(v196) <= base.Ui32(v208) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v36
							v212 = v20 + int32(8)
							v214 = v20 + int32(60)
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4)))
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
							v218 = v216 + v217
							if v218 != 0 {
								v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
								v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
								base.MemoryCopy(m, v219, v220, v218)
							} else {
							}
							v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4))) = v222
							v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4))) = v224
							v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 12, 4))) = v226
							v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 16, 4))) = v228
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2344, 4))) = v80
							v376 = v176
							m.G0 = v20 + int32(160)
							return v376
						} else {
							v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
							v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2344, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v231-int32(1))), 0, 1))) = uint8(v235)
							v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
							v242 = int32(base.Ui32(v235) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v237-int32(2))), 0, 1))) = uint8(v242)
							v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 46, 2))))
							v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2344, 4)))
							v246 = v244 - v245
							if v246 != 0 {
								base.MemoryFill(m, v245+v37, int32(0), v246)
							} else {
							}
							v250 = int32(1)
							v254 = F__ma_new(m, v28, int32(3), v20+int32(80))
							mBase = m.M
							v255 = m.ExcPending
							if v255 != 0 {
								return int32(0)
							} else {
								if v254 == int64(-1) {
									v376 = v250
									m.G0 = v20 + int32(160)
									return v376
								} else {
									v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1110, 1))))
									if v258 != 0 {
										v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1110, 1))))
										if v261 == int32(1) {
											v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
											v266 = v264 + int32(1700)
											v267 = F___pthread_mutex_lock(m, v266)
											mBase = m.M
											v268 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 1545, 1))) = uint8(v268)
											v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 1336, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 264, 8))) = v270
											v272 = F___pthread_mutex_unlock(m, v266)
											mBase = m.M
											v275 = F_pthread_cond_signal(m, v264+int32(1728))
											mBase = m.M
										} else {
										}
										v278 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1110, 1))) = uint8(v278)
									} else {
									}
									v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4)))
									v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 12, 1))))
									if v281 != 0 {
										v283 = v28 + int32(512)
										v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4)))
										if v285 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v285 - int32(1)
											v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
											v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 4)))
										}
										v298 = int32(8)
										v299 = v20 + v298
										v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 16, 8))) = v254
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 8, 4))) = v37
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 4, 4))) = v22
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4))) = v28
										v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1380, 4)))
										v307 = v37 + v306
										v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307-int32(2))), 0, 1))))
										v313 = int32(1)
										v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307-v313)), 0, 1))))
										v316 = v310<<(uint(v298)%32) | v315
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 28, 4))) = v316
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 24, 4))) = v316
										v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1380, 4)))
										v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v319-int32(3))), 0, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 36, 4))) = v323
										if v323&v313 != 0 {
											v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 888, 4)))
											v329 = v328
										} else {
											v329 = int32(0)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 32, 4))) = v329
										v335 = F__ma_write_keypage(m, v20+int32(8), int32(6), int32(3))
										mBase = m.M
										v336 = m.ExcPending
										if v336 != 0 {
											return int32(0)
										} else {
											if v335 == int32(0) {
												v367 = F_sort_insert_key_2(m, l0, l1+int32(2352), v36, v254)
												mBase = m.M
												v368 = m.ExcPending
												if v368 != 0 {
													return int32(0)
												} else {
													if v367 != 0 {
														v376 = v250
														m.G0 = v20 + int32(160)
														return v376
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2348, 4))) = int32(0)
														v371 = F_sort_insert_key_2(m, l0, l1, l2, l3)
														mBase = m.M
														v372 = m.ExcPending
														if v372 != 0 {
															return int32(0)
														} else {
															v376 = v371
															m.G0 = v20 + int32(160)
															return v376
														}
													}
												}
											} else {
												v376 = v250
												m.G0 = v20 + int32(160)
												return v376
											}
										}
									} else {
										v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 100852, 4)))
										v340 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 46, 2))))
										v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1396, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v37
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v29
										v346 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1464, 4))))
										v347 = base.I64_div_u_s(v254, v346)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = v347
										v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1408, 4)))
										v352 = m.T0[v351].(func(*base.Module, int32) int32)(m, v20+int32(8))
										mBase = m.M
										v353 = m.ExcPending
										if v353 != 0 {
											return int32(0)
										} else {
											v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
											v355 = F_my_pwrite(m, v341, v354, v340, v254, v339)
											mBase = m.M
											v356 = m.ExcPending
											if v356 != 0 {
												return int32(0)
											} else {
												v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1412, 4)))
												m.T0[v359].(func(*base.Module, int32, int32))(m, v355, v20+int32(8))
												mBase = m.M
												v361 = m.ExcPending
												if v361 != 0 {
													return int32(0)
												} else {
													if v355 != 0 {
														v376 = v250
														m.G0 = v20 + int32(160)
														return v376
													} else {
														v367 = F_sort_insert_key_2(m, l0, l1+int32(2352), v36, v254)
														mBase = m.M
														v368 = m.ExcPending
														if v368 != 0 {
															return int32(0)
														} else {
															if v367 != 0 {
																v376 = v250
																m.G0 = v20 + int32(160)
																return v376
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2348, 4))) = int32(0)
																v371 = F_sort_insert_key_2(m, l0, l1, l2, l3)
																mBase = m.M
																v372 = m.ExcPending
																if v372 != 0 {
																	return int32(0)
																} else {
																	v376 = v371
																	m.G0 = v20 + int32(160)
																	return v376
																}
															}
														}
													}
												}
											}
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
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
		v68 = v37 + v67
		v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68-int32(2))), 0, 1))))
		v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68-int32(1))), 0, 1))))
		v78 = v36
		v80 = v71<<(uint(int32(8))%32) | v76
		if v34 != 0 {
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
			v85 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v81-int32(3))), 0, 1))) = uint8(v85)
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			F__ma_kpointer(m, v28, v87, l3)
			mBase = m.M
			v89 = m.ExcPending
			if v89 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4))) = v22
				v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 42, 1))))
				if v96&int32(40) == int32(0) {
					v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 50, 2))))
					v171 = v101
				} else {
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4)))
					v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 20, 1))))
					if v103 == int32(0) {
						v158 = v102
						v159 = l2
					} else {
						v108 = v102
						v109 = l2
						for {
							v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(14))), 0, 2))))
							if v114&int32(16) == int32(0) {
								v124 = v109
								if v114&int32(41) != 0 {
									v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
									if v128 != int32(255) {
										v138 = v128
										v139 = int32(1)
									} else {
										v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 2, 1))))
										v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1, 1))))
										v138 = v132 | v133<<(uint(int32(8))%32)
										v139 = int32(3)
									}
									v150 = v124 + v139 + v138
								} else {
									v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(16))), 0, 2))))
									v150 = v124 + v144
								}
							} else {
								v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
								v121 = v109 + int32(1)
								if v119 == int32(0) {
									v150 = v121
								} else {
									v124 = v121
									if v114&int32(41) != 0 {
										v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
										if v128 != int32(255) {
											v138 = v128
											v139 = int32(1)
										} else {
											v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 2, 1))))
											v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1, 1))))
											v138 = v132 | v133<<(uint(int32(8))%32)
											v139 = int32(3)
										}
										v150 = v124 + v139 + v138
									} else {
										v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(16))), 0, 2))))
										v150 = v124 + v144
									}
								}
							}
							v152 = v108 + int32(24)
							v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(44))), 0, 1))))
							if v155 != 0 {
								v108 = v152
								v109 = v150
								continue
							} else {
								break
							}
							break
						}
						v158 = v152
						v159 = v150
					}
					v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 2))))
					v171 = v162 + (v159 - l2)
				}
				v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1372, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 4))) = v172
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4))) = v171 - v172
				v176 = int32(0)
				v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4)))
				v183 = m.T0[v182].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v20+int32(60), v34, v176, v78, v78, v20+int32(100))
				mBase = m.M
				v184 = m.ExcPending
				if v184 != 0 {
					return int32(0)
				} else {
					v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 100, 4)))
					m.T0[v189].(func(*base.Module, int32, int32, int32))(m, v22, v185+v34, v20+int32(100))
					mBase = m.M
					v191 = m.ExcPending
					if v191 != 0 {
						return int32(0)
					} else {
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
						v196 = v183 + v80
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v192-int32(1))), 0, 1))) = uint8(v196)
						v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
						v203 = int32(base.Ui32(v196) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v198-int32(2))), 0, 1))) = uint8(v203)
						v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v183 + v205
						v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1468, 4)))
						if base.Ui32(v196) <= base.Ui32(v208) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v36
							v212 = v20 + int32(8)
							v214 = v20 + int32(60)
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4)))
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
							v218 = v216 + v217
							if v218 != 0 {
								v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
								v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
								base.MemoryCopy(m, v219, v220, v218)
							} else {
							}
							v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4))) = v222
							v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4))) = v224
							v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 12, 4))) = v226
							v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 16, 4))) = v228
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2344, 4))) = v80
							v376 = v176
							m.G0 = v20 + int32(160)
							return v376
						} else {
							v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
							v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2344, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v231-int32(1))), 0, 1))) = uint8(v235)
							v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
							v242 = int32(base.Ui32(v235) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v237-int32(2))), 0, 1))) = uint8(v242)
							v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 46, 2))))
							v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2344, 4)))
							v246 = v244 - v245
							if v246 != 0 {
								base.MemoryFill(m, v245+v37, int32(0), v246)
							} else {
							}
							v250 = int32(1)
							v254 = F__ma_new(m, v28, int32(3), v20+int32(80))
							mBase = m.M
							v255 = m.ExcPending
							if v255 != 0 {
								return int32(0)
							} else {
								if v254 == int64(-1) {
									v376 = v250
									m.G0 = v20 + int32(160)
									return v376
								} else {
									v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1110, 1))))
									if v258 != 0 {
										v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1110, 1))))
										if v261 == int32(1) {
											v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
											v266 = v264 + int32(1700)
											v267 = F___pthread_mutex_lock(m, v266)
											mBase = m.M
											v268 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 1545, 1))) = uint8(v268)
											v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 1336, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 264, 8))) = v270
											v272 = F___pthread_mutex_unlock(m, v266)
											mBase = m.M
											v275 = F_pthread_cond_signal(m, v264+int32(1728))
											mBase = m.M
										} else {
										}
										v278 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1110, 1))) = uint8(v278)
									} else {
									}
									v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4)))
									v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 12, 1))))
									if v281 != 0 {
										v283 = v28 + int32(512)
										v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4)))
										if v285 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v285 - int32(1)
											v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
											v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 4)))
										}
										v298 = int32(8)
										v299 = v20 + v298
										v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 16, 8))) = v254
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 8, 4))) = v37
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 4, 4))) = v22
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4))) = v28
										v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1380, 4)))
										v307 = v37 + v306
										v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307-int32(2))), 0, 1))))
										v313 = int32(1)
										v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307-v313)), 0, 1))))
										v316 = v310<<(uint(v298)%32) | v315
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 28, 4))) = v316
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 24, 4))) = v316
										v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1380, 4)))
										v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v319-int32(3))), 0, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 36, 4))) = v323
										if v323&v313 != 0 {
											v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 888, 4)))
											v329 = v328
										} else {
											v329 = int32(0)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 32, 4))) = v329
										v335 = F__ma_write_keypage(m, v20+int32(8), int32(6), int32(3))
										mBase = m.M
										v336 = m.ExcPending
										if v336 != 0 {
											return int32(0)
										} else {
											if v335 == int32(0) {
												v367 = F_sort_insert_key_2(m, l0, l1+int32(2352), v36, v254)
												mBase = m.M
												v368 = m.ExcPending
												if v368 != 0 {
													return int32(0)
												} else {
													if v367 != 0 {
														v376 = v250
														m.G0 = v20 + int32(160)
														return v376
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2348, 4))) = int32(0)
														v371 = F_sort_insert_key_2(m, l0, l1, l2, l3)
														mBase = m.M
														v372 = m.ExcPending
														if v372 != 0 {
															return int32(0)
														} else {
															v376 = v371
															m.G0 = v20 + int32(160)
															return v376
														}
													}
												}
											} else {
												v376 = v250
												m.G0 = v20 + int32(160)
												return v376
											}
										}
									} else {
										v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 100852, 4)))
										v340 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 46, 2))))
										v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1396, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v37
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v29
										v346 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1464, 4))))
										v347 = base.I64_div_u_s(v254, v346)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = v347
										v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1408, 4)))
										v352 = m.T0[v351].(func(*base.Module, int32) int32)(m, v20+int32(8))
										mBase = m.M
										v353 = m.ExcPending
										if v353 != 0 {
											return int32(0)
										} else {
											v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
											v355 = F_my_pwrite(m, v341, v354, v340, v254, v339)
											mBase = m.M
											v356 = m.ExcPending
											if v356 != 0 {
												return int32(0)
											} else {
												v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1412, 4)))
												m.T0[v359].(func(*base.Module, int32, int32))(m, v355, v20+int32(8))
												mBase = m.M
												v361 = m.ExcPending
												if v361 != 0 {
													return int32(0)
												} else {
													if v355 != 0 {
														v376 = v250
														m.G0 = v20 + int32(160)
														return v376
													} else {
														v367 = F_sort_insert_key_2(m, l0, l1+int32(2352), v36, v254)
														mBase = m.M
														v368 = m.ExcPending
														if v368 != 0 {
															return int32(0)
														} else {
															if v367 != 0 {
																v376 = v250
																m.G0 = v20 + int32(160)
																return v376
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2348, 4))) = int32(0)
																v371 = F_sort_insert_key_2(m, l0, l1, l2, l3)
																mBase = m.M
																v372 = m.ExcPending
																if v372 != 0 {
																	return int32(0)
																} else {
																	v376 = v371
																	m.G0 = v20 + int32(160)
																	return v376
																}
															}
														}
													}
												}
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4))) = v22
			v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 42, 1))))
			if v96&int32(40) == int32(0) {
				v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 50, 2))))
				v171 = v101
			} else {
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4)))
				v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 20, 1))))
				if v103 == int32(0) {
					v158 = v102
					v159 = l2
				} else {
					v108 = v102
					v109 = l2
					for {
						v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(14))), 0, 2))))
						if v114&int32(16) == int32(0) {
							v124 = v109
							if v114&int32(41) != 0 {
								v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
								if v128 != int32(255) {
									v138 = v128
									v139 = int32(1)
								} else {
									v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 2, 1))))
									v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1, 1))))
									v138 = v132 | v133<<(uint(int32(8))%32)
									v139 = int32(3)
								}
								v150 = v124 + v139 + v138
							} else {
								v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(16))), 0, 2))))
								v150 = v124 + v144
							}
						} else {
							v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
							v121 = v109 + int32(1)
							if v119 == int32(0) {
								v150 = v121
							} else {
								v124 = v121
								if v114&int32(41) != 0 {
									v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
									if v128 != int32(255) {
										v138 = v128
										v139 = int32(1)
									} else {
										v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 2, 1))))
										v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1, 1))))
										v138 = v132 | v133<<(uint(int32(8))%32)
										v139 = int32(3)
									}
									v150 = v124 + v139 + v138
								} else {
									v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(16))), 0, 2))))
									v150 = v124 + v144
								}
							}
						}
						v152 = v108 + int32(24)
						v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(44))), 0, 1))))
						if v155 != 0 {
							v108 = v152
							v109 = v150
							continue
						} else {
							break
						}
						break
					}
					v158 = v152
					v159 = v150
				}
				v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 2))))
				v171 = v162 + (v159 - l2)
			}
			v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1372, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 4))) = v172
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4))) = v171 - v172
			v176 = int32(0)
			v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4)))
			v183 = m.T0[v182].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v20+int32(60), v34, v176, v78, v78, v20+int32(100))
			mBase = m.M
			v184 = m.ExcPending
			if v184 != 0 {
				return int32(0)
			} else {
				v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 100, 4)))
				m.T0[v189].(func(*base.Module, int32, int32, int32))(m, v22, v185+v34, v20+int32(100))
				mBase = m.M
				v191 = m.ExcPending
				if v191 != 0 {
					return int32(0)
				} else {
					v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
					v196 = v183 + v80
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v192-int32(1))), 0, 1))) = uint8(v196)
					v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
					v203 = int32(base.Ui32(v196) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v198-int32(2))), 0, 1))) = uint8(v203)
					v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v183 + v205
					v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1468, 4)))
					if base.Ui32(v196) <= base.Ui32(v208) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v36
						v212 = v20 + int32(8)
						v214 = v20 + int32(60)
						v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4)))
						v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
						v218 = v216 + v217
						if v218 != 0 {
							v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
							v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
							base.MemoryCopy(m, v219, v220, v218)
						} else {
						}
						v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4))) = v222
						v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4))) = v224
						v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 12, 4))) = v226
						v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 16, 4))) = v228
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2344, 4))) = v80
						v376 = v176
						m.G0 = v20 + int32(160)
						return v376
					} else {
						v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
						v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2344, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v231-int32(1))), 0, 1))) = uint8(v235)
						v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1380, 4)))
						v242 = int32(base.Ui32(v235) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v237-int32(2))), 0, 1))) = uint8(v242)
						v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 46, 2))))
						v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2344, 4)))
						v246 = v244 - v245
						if v246 != 0 {
							base.MemoryFill(m, v245+v37, int32(0), v246)
						} else {
						}
						v250 = int32(1)
						v254 = F__ma_new(m, v28, int32(3), v20+int32(80))
						mBase = m.M
						v255 = m.ExcPending
						if v255 != 0 {
							return int32(0)
						} else {
							if v254 == int64(-1) {
								v376 = v250
								m.G0 = v20 + int32(160)
								return v376
							} else {
								v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1110, 1))))
								if v258 != 0 {
									v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1110, 1))))
									if v261 == int32(1) {
										v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
										v266 = v264 + int32(1700)
										v267 = F___pthread_mutex_lock(m, v266)
										mBase = m.M
										v268 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 1545, 1))) = uint8(v268)
										v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 1336, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 264, 8))) = v270
										v272 = F___pthread_mutex_unlock(m, v266)
										mBase = m.M
										v275 = F_pthread_cond_signal(m, v264+int32(1728))
										mBase = m.M
									} else {
									}
									v278 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1110, 1))) = uint8(v278)
								} else {
								}
								v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4)))
								v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 12, 1))))
								if v281 != 0 {
									v283 = v28 + int32(512)
									v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4)))
									if v285 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4))) = v285 - int32(1)
										v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
										v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 4)))
									}
									v298 = int32(8)
									v299 = v20 + v298
									v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 16, 8))) = v254
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 8, 4))) = v37
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 4, 4))) = v22
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4))) = v28
									v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1380, 4)))
									v307 = v37 + v306
									v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307-int32(2))), 0, 1))))
									v313 = int32(1)
									v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307-v313)), 0, 1))))
									v316 = v310<<(uint(v298)%32) | v315
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 28, 4))) = v316
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 24, 4))) = v316
									v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 1380, 4)))
									v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v319-int32(3))), 0, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 36, 4))) = v323
									if v323&v313 != 0 {
										v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 888, 4)))
										v329 = v328
									} else {
										v329 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 32, 4))) = v329
									v335 = F__ma_write_keypage(m, v20+int32(8), int32(6), int32(3))
									mBase = m.M
									v336 = m.ExcPending
									if v336 != 0 {
										return int32(0)
									} else {
										if v335 == int32(0) {
											v367 = F_sort_insert_key_2(m, l0, l1+int32(2352), v36, v254)
											mBase = m.M
											v368 = m.ExcPending
											if v368 != 0 {
												return int32(0)
											} else {
												if v367 != 0 {
													v376 = v250
													m.G0 = v20 + int32(160)
													return v376
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2348, 4))) = int32(0)
													v371 = F_sort_insert_key_2(m, l0, l1, l2, l3)
													mBase = m.M
													v372 = m.ExcPending
													if v372 != 0 {
														return int32(0)
													} else {
														v376 = v371
														m.G0 = v20 + int32(160)
														return v376
													}
												}
											}
										} else {
											v376 = v250
											m.G0 = v20 + int32(160)
											return v376
										}
									}
								} else {
									v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 100852, 4)))
									v340 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 46, 2))))
									v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1396, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v37
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v29
									v346 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1464, 4))))
									v347 = base.I64_div_u_s(v254, v346)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = v347
									v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1408, 4)))
									v352 = m.T0[v351].(func(*base.Module, int32) int32)(m, v20+int32(8))
									mBase = m.M
									v353 = m.ExcPending
									if v353 != 0 {
										return int32(0)
									} else {
										v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
										v355 = F_my_pwrite(m, v341, v354, v340, v254, v339)
										mBase = m.M
										v356 = m.ExcPending
										if v356 != 0 {
											return int32(0)
										} else {
											v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1412, 4)))
											m.T0[v359].(func(*base.Module, int32, int32))(m, v355, v20+int32(8))
											mBase = m.M
											v361 = m.ExcPending
											if v361 != 0 {
												return int32(0)
											} else {
												if v355 != 0 {
													v376 = v250
													m.G0 = v20 + int32(160)
													return v376
												} else {
													v367 = F_sort_insert_key_2(m, l0, l1+int32(2352), v36, v254)
													mBase = m.M
													v368 = m.ExcPending
													if v368 != 0 {
														return int32(0)
													} else {
														if v367 != 0 {
															v376 = v250
															m.G0 = v20 + int32(160)
															return v376
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2348, 4))) = int32(0)
															v371 = F_sort_insert_key_2(m, l0, l1, l2, l3)
															mBase = m.M
															v372 = m.ExcPending
															if v372 != 0 {
																return int32(0)
															} else {
																v376 = v371
																m.G0 = v20 + int32(160)
																return v376
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_write_key_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v99 int32
	_ = v99
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1208, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 2))) = uint16(v11)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(24))), 0, 4)))
	if v15 == int32(0) {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 612, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4)))
		if v22 == int32(0) {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			v47 = v26
		} else {
			v28 = v18 + int32(40)
			v29 = F___pthread_mutex_lock(m, v28)
			mBase = m.M
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v31<<(uint(int32(2))%32))), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4)))
			if v31 != v39 {
				v41 = v31 + int32(1)
			} else {
				v41 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v41
			v43 = F___pthread_mutex_unlock(m, v28)
			mBase = m.M
			v47 = v35
		}
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 88, 4)))
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 100852, 4)))
		v53 = F_open_cached_file(m, l2, v47, int32(8724628), int32(524288), v52)
		mBase = m.M
		v56 = m.ExcPending
		if v56 != 0 {
			return int32(0)
		} else {
			if v53 != 0 {
				v99 = int32(1)
				m.G0 = v9 + int32(16)
				return v99
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
				if base.Ui32(v58+int32(2)) <= base.Ui32(v57) {
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 2))) = uint16(v11)
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
					v65 = v63 + int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v65
					v74 = v11
					v75 = v65
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
					v78 = v74 & int32(65535)
					if base.Ui32(v75+v78) <= base.Ui32(v76) {
						if v78 == int32(0) {
						} else {
							if v78 != 0 {
								base.MemoryCopy(m, v75, l1, v78)
							} else {
							}
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v84 + v78
						}
						v99 = int32(0)
						m.G0 = v9 + int32(16)
						return v99
					} else {
						v87 = F__my_b_write(m, l2, l1, v78)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							return int32(0)
						} else {
							if v87 == int32(0) {
								v99 = int32(0)
							} else {
								v99 = int32(1)
							}
							m.G0 = v9 + int32(16)
							return v99
						}
					}
				} else {
					v70 = F__my_b_write(m, l2, v9+int32(14), int32(2))
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						return int32(0)
					} else {
						if v70 != 0 {
							v99 = int32(1)
							m.G0 = v9 + int32(16)
							return v99
						} else {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
							v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 2))))
							v74 = v73
							v75 = v72
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
							v78 = v74 & int32(65535)
							if base.Ui32(v75+v78) <= base.Ui32(v76) {
								if v78 == int32(0) {
								} else {
									if v78 != 0 {
										base.MemoryCopy(m, v75, l1, v78)
									} else {
									}
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v84 + v78
								}
								v99 = int32(0)
								m.G0 = v9 + int32(16)
								return v99
							} else {
								v87 = F__my_b_write(m, l2, l1, v78)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									if v87 == int32(0) {
										v99 = int32(0)
									} else {
										v99 = int32(1)
									}
									m.G0 = v9 + int32(16)
									return v99
								}
							}
						}
					}
				}
			}
		}
	} else {
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
		if base.Ui32(v58+int32(2)) <= base.Ui32(v57) {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 2))) = uint16(v11)
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
			v65 = v63 + int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v65
			v74 = v11
			v75 = v65
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
			v78 = v74 & int32(65535)
			if base.Ui32(v75+v78) <= base.Ui32(v76) {
				if v78 == int32(0) {
				} else {
					if v78 != 0 {
						base.MemoryCopy(m, v75, l1, v78)
					} else {
					}
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v84 + v78
				}
				v99 = int32(0)
				m.G0 = v9 + int32(16)
				return v99
			} else {
				v87 = F__my_b_write(m, l2, l1, v78)
				mBase = m.M
				v88 = m.ExcPending
				if v88 != 0 {
					return int32(0)
				} else {
					if v87 == int32(0) {
						v99 = int32(0)
					} else {
						v99 = int32(1)
					}
					m.G0 = v9 + int32(16)
					return v99
				}
			}
		} else {
			v70 = F__my_b_write(m, l2, v9+int32(14), int32(2))
			mBase = m.M
			v71 = m.ExcPending
			if v71 != 0 {
				return int32(0)
			} else {
				if v70 != 0 {
					v99 = int32(1)
					m.G0 = v9 + int32(16)
					return v99
				} else {
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
					v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 2))))
					v74 = v73
					v75 = v72
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
					v78 = v74 & int32(65535)
					if base.Ui32(v75+v78) <= base.Ui32(v76) {
						if v78 == int32(0) {
						} else {
							if v78 != 0 {
								base.MemoryCopy(m, v75, l1, v78)
							} else {
							}
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v84 + v78
						}
						v99 = int32(0)
						m.G0 = v9 + int32(16)
						return v99
					} else {
						v87 = F__my_b_write(m, l2, l1, v78)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							return int32(0)
						} else {
							if v87 == int32(0) {
								v99 = int32(0)
							} else {
								v99 = int32(1)
							}
							m.G0 = v9 + int32(16)
							return v99
						}
					}
				}
			}
		}
	}
}
func F_write_merge_key_varlen_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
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
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 42, 1))))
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
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 50, 2))))
	v108 = v38
	goto L7
L9:
	;
	goto L10
L10:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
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
