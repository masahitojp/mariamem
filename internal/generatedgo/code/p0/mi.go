package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__mi_calc_blob_length(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	switch l0 - int32(1) {
	case 0:
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		return v6
	case 1:
		v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
		return v8
	case 2:
		v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(2))), 0, 1))))
		return v10 | v13<<(uint(int32(16))%32)
	case 3:
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v19 = v18
		return v19
	default:
		v19 = int32(0)
		return v19
	}
}
func F__mi_check_index(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v28 int64
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	if l1 == int32(-1) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
		v8 = v7
	} else {
		v8 = l1
	}
	if v8 < int32(0) {
		v11 = m.G1
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(368))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(124)
		return int32(-1)
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 152, 8)))
		if base.I32_wrap_i64(int64(base.Ui64(v20)>>(uint(base.I64_extend_i32_u(v8))%64)))&int32(1) == int32(0) {
			v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8)))
			v29 = m.G1
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(368))), 0, 4)))
			if v28 == int64(0) {
				v37 = int32(137)
			} else {
				v37 = int32(124)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v37
			return int32(-1)
		} else {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
			if v8 != v41 {
				v43 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v43)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = v8
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v46&int32(1025) | int32(48)
			} else {
			}
			v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
			if v52&int32(16) != 0 {
				v59 = F_my_b_flush_io_cache(m, l0+int32(376), int32(1))
				mBase = m.M
				v62 = m.ExcPending
				if v62 != 0 {
					return int32(0)
				} else {
					if v59 != 0 {
						v64 = int32(-1)
					} else {
						v64 = v8
					}
					return v64
				}
			} else {
				v64 = v8
				return v64
			}
		}
	}
}
func F__mi_ck_real_write_btree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	if v7 != int64(-1) {
		v11 = int32(0)
		v16 = F_w_search_1(m, l0, l1, int32(4), l2, v11, v7, v11, v11, int64(0), int32(1))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16 <= int32(0) {
				v25 = v16
				return v25
			} else {
				v23 = F__mi_enlarge_root(m, l0, l1, l2, l3)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					v25 = v23
					return v25
				}
			}
		}
	} else {
		v23 = F__mi_enlarge_root(m, l0, l1, l2, l3)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v25 = v23
			return v25
		}
	}
}
func F__mi_ck_write_btree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v121 int64
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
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
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int64
	_ = v158
	var v166 int64
	_ = v166
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 128, 4)))
	v18 = v15 + l1<<(uint(int32(3))%32)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 420, 4)))
	v23 = v20 + l1*int32(68)
	v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 6, 2))))
	if v24&int32(512) != 0 {
		v40 = int32(8)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
	if v41 != int64(-1) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	if v24&int32(2048) != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v31 = int32(163905)
	goto L5
L4:
	;
	v31 = int32(131137)
	goto L5
L5:
	;
	if v24&int32(1) != 0 {
		v40 = v31
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v35 = int32(4)
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 1))))
	if v36 == v35 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v39 = int32(131137)
	goto L9
L8:
	;
	v39 = v35
	goto L9
L9:
	;
	v40 = v39
	goto L1
L10:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v58 != 0 {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	v44 = int32(0)
	v48 = F_w_search_1(m, l0, v23, v40, l2, l3, v41, v44, v44, int64(0), int32(1))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v55 = F__mi_enlarge_root(m, l0, v23, l2, v18)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L14
	} else {
		goto L17
	}
L14:
	;
	return int32(0)
L15:
	;
	if v48 <= int32(0) {
		v57 = v48
		goto L10
	} else {
		goto L16
	}
L16:
	;
	goto L13
L17:
	;
	v57 = v55
	goto L10
L18:
	;
	if v57 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v243 = v57
	goto L20
L20:
	;
	return v243
L21:
	;
	v222 = v57
	v231 = v58
	goto L23
L22:
	;
	v59 = m.G0
	v61 = v59 - int32(16)
	m.G0 = v61
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 362, 2))))
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 366, 2))))
	v68 = base.I32_div_s(v64-int32(2), v67)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	if base.Ui32(v68) < base.Ui32(v70) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	F_delete_dynamic(m, v231)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L14
	} else {
		goto L53
	}
L24:
	;
	v72 = v68
	goto L26
L25:
	;
	v72 = v70
	goto L26
L26:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v73 != int32(255) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v86 = v67 * v72
	v88 = v63 + int32(352)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	goto L31
L28:
	;
	v85 = v73 + int32(1)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	v85 = v78 | v79<<(uint(int32(8))%32) + int32(3)
	goto L27
L31:
	;
	v103 = F__mi_ck_delete(m, l0, l1, l2, v85)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L14
	} else {
		goto L33
	}
L32:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v109 = v86 + int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1, 1))) = uint8(v109)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v113 = int32(base.Ui32(v109) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))) = uint8(v113)
	if v86 != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	if v103 == int32(0) {
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	base.MemoryCopy(m, v115+int32(2), v89, v86)
	goto L37
L36:
	;
	goto L37
L37:
	;
	v119 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 2))) = uint16(v119)
	v121 = F__mi_new(m, l0, v88)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L14
	} else {
		goto L38
	}
L38:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 8))) = v121
	v124 = int32(-1)
	if v121 == int64(-1) {
		v211 = v124
		goto L39
	} else {
		goto L40
	}
L39:
	;
	m.G0 = v61 + int32(16)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v222 = v211
	v231 = v217
	goto L23
L40:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v128 = F__mi_write_keypage(m, l0, v88, v121, v127)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L14
	} else {
		goto L41
	}
L41:
	;
	if v128 != 0 {
		v211 = v124
		goto L39
	} else {
		goto L42
	}
L42:
	;
	v130 = v86 + v89
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 4)))
	v135 = v131 + v132*v133
	if base.Ui32(v130) < base.Ui32(v135) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v140 = v130
	goto L46
L44:
	;
	v166 = v121
	v171 = v132
	goto L45
L45:
	;
	v172 = l2 + v85
	v174 = int32(0) - v171
	v180 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = int32(base.Ui32((v174^base.I32_rotr(v174, int32(16)))&int32(-16711936))>>(uint(v180)%32)) ^ base.I32_rotr(v174, v180)
	F__mi_dpointer(m, l0, v172+int32(4), v166)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L14
	} else {
		goto L51
	}
L46:
	;
	v152 = F__mi_ck_real_write_btree(m, l0, v88, v140, v61+int32(8))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L14
	} else {
		goto L48
	}
L47:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 8)))
	v166 = v158
	v171 = v157
	goto L45
L48:
	;
	if v152 != 0 {
		v211 = v124
		goto L39
	} else {
		goto L49
	}
L49:
	;
	v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 366, 2))))
	v155 = v140 + v154
	if base.Ui32(v155) < base.Ui32(v135) {
		v140 = v155
		goto L46
	} else {
		goto L50
	}
L50:
	;
	goto L47
L51:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 420, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 128, 4)))
	v199 = F__mi_ck_real_write_btree(m, l0, v191+l1*int32(68), l2, v195+l1<<(uint(int32(3))%32))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L14
	} else {
		goto L52
	}
L52:
	;
	v211 = v199
	goto L39
L53:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	F_my_free(m, v234)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L14
	} else {
		goto L54
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = int32(0)
	v243 = v222
	goto L20
}
func F__mi_delete_static_record(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v10 + int64(1)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 272, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = v15 + v17
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 7, 1))) = uint8(v2)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 8)))
	F__mi_dpointer(m, l0, v7+int32(8), v25)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 88, 8))) = v31
		v33 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = v33
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 576, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 536, 4)))
		v43 = m.T0[v42].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v7+int32(7), v38+v33, v31, int32(4))
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			m.G0 = v7 + int32(16)
			return base.B2i32(v43 != int32(0))
		}
	}
}
func F__mi_dpos(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v15 int64
	_ = v15
	var v17 int64
	_ = v17
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v48 int64
	_ = v48
	var v57 int64
	_ = v57
	var v65 int64
	_ = v65
	var v71 int64
	_ = v71
	var v77 int64
	_ = v77
	var v87 int64
	_ = v87
	var v98 int64
	_ = v98
	var v110 int64
	_ = v110
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v128 int64
	_ = v128
	var v129 int64
	_ = v129
	var v133 int64
	_ = v133
	var v137 int64
	_ = v137
	var v141 int64
	_ = v141
	var v142 int64
	_ = v142
	var v146 int64
	_ = v146
	var v150 int64
	_ = v150
	var v151 int64
	_ = v151
	var v156 int64
	_ = v156
	var v157 int32
	_ = v157
	var v160 int64
	_ = v160
	var v162 int64
	_ = v162
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 576, 4)))
	v9 = l2 - (l1 + v7)
	switch v7 - int32(2) {
	case 0:
		v150 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1, 1))))
		v151 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
		v156 = v150 | v151<<(uint(int64(8))%64)
	case 1:
		v141 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2, 1))))
		v142 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1, 1))))
		v146 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
		v156 = v141 | v142<<(uint(int64(8))%64) | v146<<(uint(int64(16))%64)
	case 2:
		v128 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 3, 1))))
		v129 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2, 1))))
		v133 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1, 1))))
		v137 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
		v156 = v128 | v129<<(uint(int64(8))%64) | v133<<(uint(int64(16))%64) | v137<<(uint(int64(24))%64)
	case 3:
		v110 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
		v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(1))), 0, 4)))
		v121 = int32(8)
		v156 = v110<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v115^base.I32_rotr(v115, int32(16)))&int32(-16711936))>>(uint(v121)%32))^base.I32_rotr(v115, v121))
	case 4:
		v77 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))))
		v87 = int64(8)
		v98 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(4))), 0, 2))))
		v156 = v77<<(uint(int64(40))%64)&int64(280375465082880) | v77<<(uint(int64(24))%64)&int64(1095216660480) | (v77<<(uint(v87)%64)&int64(4278190080) | int64(base.Ui64(v77)>>(uint(v87)%64))&int64(16711680) | (v98<<(uint(v87)%64)&int64(65280) | int64(base.Ui64(v98<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	case 5:
		v48 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))))
		v57 = int64(16)
		v65 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 2))))
		v71 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 6, 1))))
		v156 = v48<<(uint(int64(48))%64)&int64(71776119061217280) | (v48<<(uint(int64(32))%64)&int64(280375465082880) | v48<<(uint(v57)%64)&int64(1095216660480)) | (v48&int64(4278190080) | v65<<(uint(v57)%64)&int64(16711680) | (v71 | v65&int64(65280)))
	case 6:
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
		v13 = int64(56)
		v15 = int64(65280)
		v17 = int64(40)
		v20 = int64(16711680)
		v22 = int64(24)
		v24 = int64(4278190080)
		v26 = int64(8)
		v156 = v12<<(uint(v13)%64) | v12&v15<<(uint(v17)%64) | (v12&v20<<(uint(v22)%64) | v12&v24<<(uint(v26)%64)) | (int64(base.Ui64(v12)>>(uint(v26)%64))&v24 | int64(base.Ui64(v12)>>(uint(v22)%64))&v20 | (int64(base.Ui64(v12)>>(uint(v17)%64))&v15 | int64(base.Ui64(v12)>>(uint(v13)%64))))
	default:
		v156 = int64(0)
	}
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 560, 1))))
	if v157&int32(5) != 0 {
		v162 = v156
	} else {
		v160 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 272, 4))))
		v162 = v156 * v160
	}
	return v162
}
func F__mi_ft_store(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 float64
	_ = v72
	var v74 int32
	_ = v74
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v114 int32
	_ = v114
	v6 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(272)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v16 == v6 {
		v114 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(272)
	return v114
L2:
	;
	v20 = v14 | int32(6)
	if l4 != int64(-1) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v114 = int32(1)
	goto L1
L4:
	;
	v58 = l3 + int32(24)
	v61 = v16
	goto L18
L5:
	;
	goto L4
L6:
	;
	goto L7
L7:
	;
	v30 = l3 + int32(24)
	v33 = v16
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(0)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30-int32(8))), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 2))) = uint16(v42)
	if v42 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v114 = v6
	goto L1
L10:
	;
	base.MemoryCopy(m, v20, v33, v42)
	goto L12
L11:
	;
	goto L12
L12:
	;
	v46 = F__mi_make_key(m, l0, l1, l2, v14, int64(-1))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	v50 = F__mi_ck_write(m, l0, l1, l2, v46)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v50 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v52 != 0 {
		v30 = v30 + int32(24)
		v33 = v52
		goto L8
	} else {
		goto L17
	}
L17:
	;
	goto L9
L18:
	;
	v66 = int32(8)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58-v66)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 2))) = uint16(v68)
	v70 = int32(16)
	v72 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58-v70)), 0, 8)))
	v74 = base.I32_reinterpret_f32(base.F32_demote_f64(v72))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(base.Ui32((v74^base.I32_rotr(v74, v70))&int32(-16711936))>>(uint(v66)%32)) ^ base.I32_rotr(v74, v66)
	if v68 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v114 = v6
	goto L1
L20:
	;
	base.MemoryCopy(m, v20, v61, v68)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v87 = F__mi_make_key(m, l0, l1, l2, v14, l4)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L13
	} else {
		goto L23
	}
L23:
	;
	v89 = F__mi_ck_write(m, l0, l1, l2, v87)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L13
	} else {
		goto L24
	}
L24:
	;
	if v89 != 0 {
		goto L3
	} else {
		goto L25
	}
L25:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v91 != 0 {
		v58 = v58 + int32(24)
		v61 = v91
		goto L18
	} else {
		goto L26
	}
L26:
	;
	goto L19
}
func F__mi_get_binary_pack_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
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
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	if v16 != int32(255) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v26 = v16
	v27 = int32(1)
	goto L3
L2:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 1))))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	v26 = v20 | v21<<(uint(int32(8))%32)
	v27 = int32(3)
	goto L3
L3:
	;
	v28 = v27 + v15
	v30 = v15 + int32(1209)
	if v26 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 464, 4)))
	F_mi_report_error(m, int32(126), v203)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L70
	} else {
		goto L71
	}
L5:
	;
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 2))))
	if base.Ui32(v31) < base.Ui32(v26) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	v34 = v28
	v35 = v30
	goto L7
L7:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 1))))
	if v37 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v34 = l3
	v35 = l3 + v26
	goto L7
L9:
	;
	v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 16, 2))))
	v169 = l1 + v168
	v170 = v161 - v158
	if base.Ui32(v170) <= base.Ui32(v169) {
		goto L60
	} else {
		goto L61
	}
L10:
	;
	v158 = v34
	v160 = l3
	v161 = v35
	v162 = v36
	goto L9
L11:
	;
	goto L12
L12:
	;
	v44 = v34
	v46 = l3
	v47 = v35
	v49 = v36
	goto L13
L13:
	;
	v55 = v49 + int32(14)
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 2))))
	if v56&int32(16) != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v158 = v141
	v160 = v148
	v161 = v144
	v162 = v152
	goto L9
L15:
	;
	v152 = v49 + int32(24)
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(44))), 0, 1))))
	if v153 != 0 {
		v44 = v141
		v46 = v148
		v47 = v144
		v49 = v152
		goto L13
	} else {
		goto L58
	}
L16:
	;
	v130 = v126 - v123
	if base.Ui32(v130) <= base.Ui32(v124) {
		goto L52
	} else {
		goto L53
	}
L17:
	;
	v59 = base.B2i32(v44 == v47)
	if v44 == v47 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v71 = v44
	v73 = v46
	v74 = v47
	v76 = v56
	goto L19
L19:
	;
	if v76&int32(41) != 0 {
		goto L27
	} else {
		goto L28
	}
L20:
	;
	v60 = v28
	goto L22
L21:
	;
	v60 = v44
	goto L22
L22:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v61)
	if v44 == v47 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v63 = v30
	goto L25
L24:
	;
	v63 = v47
	goto L25
L25:
	;
	v64 = int32(1)
	v65 = v60 + v64
	v67 = v46 + v64
	if v61 == int32(0) {
		v141 = v65
		v144 = v63
		v148 = v67
		goto L15
	} else {
		goto L26
	}
L26:
	;
	v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 2))))
	v71 = v65
	v73 = v67
	v74 = v63
	v76 = v70
	goto L19
L27:
	;
	v79 = base.B2i32(v71 == v74)
	if v71 == v74 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(16))), 0, 2))))
	v123 = v71
	v124 = v122
	v125 = v73
	v126 = v74
	goto L16
L30:
	;
	v80 = v28
	goto L32
L31:
	;
	v80 = v71
	goto L32
L32:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v81)
	if v71 == v74 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v83 = v30
	goto L35
L34:
	;
	v83 = v74
	goto L35
L35:
	;
	v85 = v80 + int32(1)
	if v81 != int32(255) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v109 = v85
	v110 = v81
	v111 = v83
	v115 = v73 + int32(1)
	goto L38
L37:
	;
	v90 = base.B2i32(v85 == v83)
	if v85 == v83 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(16))), 0, 2))))
	if base.Ui32(v110) <= base.Ui32(v118) {
		v123 = v109
		v124 = v110
		v125 = v115
		v126 = v111
		goto L16
	} else {
		goto L51
	}
L39:
	;
	v91 = v28
	goto L41
L40:
	;
	v91 = v85
	goto L41
L41:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1, 1))) = uint8(v92)
	v95 = v91 + int32(1)
	if v85 == v83 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v96 = v30
	goto L44
L43:
	;
	v96 = v83
	goto L44
L44:
	;
	v97 = base.B2i32(v95 == v96)
	if v95 == v96 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v98 = v28
	goto L47
L46:
	;
	v98 = v95
	goto L47
L47:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 2, 1))) = uint8(v99)
	if v95 == v96 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v101 = v30
	goto L50
L49:
	;
	v101 = v96
	goto L50
L50:
	;
	v109 = v98 + int32(1)
	v110 = v99 | v92<<(uint(int32(8))%32)
	v111 = v101
	v115 = v73 + int32(3)
	goto L38
L51:
	;
	goto L4
L52:
	;
	v134 = v28
	v135 = v124 - v130
	v136 = v125 + v130
	v137 = v30
	goto L54
L53:
	;
	v134 = v123
	v135 = v124
	v136 = v125
	v137 = v126
	goto L54
L54:
	;
	if v135 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	base.MemoryCopy(m, v136, v134, v135)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v141 = v134 + v135
	v144 = v137
	v148 = v135 + v136
	goto L15
L58:
	;
	goto L14
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v181
	v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 16, 2))))
	return v183 + (v160 - l3)
L60:
	;
	v172 = v169 - v170
	if v172 != 0 {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L62
L62:
	;
	if v161 != v30 {
		goto L4
	} else {
		goto L66
	}
L63:
	;
	base.MemoryCopy(m, v160+v170, v28, v172)
	goto L65
L64:
	;
	goto L65
L65:
	;
	v181 = v169 + v28 - v170
	goto L59
L66:
	;
	if v169 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	base.MemoryCopy(m, v160, v158, v169)
	goto L69
L68:
	;
	goto L69
L69:
	;
	v181 = v158 + v169
	goto L59
L70:
	;
	return int32(0)
L71:
	;
	v208 = m.G1
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+int32(368))), 0, 4)))
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = int32(126)
	return int32(0)
}
func F__mi_kpos(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int64
	_ = v8
	var v15 int64
	_ = v15
	var v23 int64
	_ = v23
	var v29 int64
	_ = v29
	var v38 int64
	_ = v38
	var v48 int64
	_ = v48
	var v59 int64
	_ = v59
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v90 int64
	_ = v90
	var v95 int64
	_ = v95
	var v98 int64
	_ = v98
	var v102 int64
	_ = v102
	var v106 int64
	_ = v106
	var v111 int64
	_ = v111
	var v114 int64
	_ = v114
	var v118 int64
	_ = v118
	var v123 int64
	_ = v123
	var v126 int64
	_ = v126
	var v131 int64
	_ = v131
	var v134 int64
	_ = v134
	v4 = l1 - l0
	switch l0 - int32(1) {
	case 0:
		v131 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		v134 = v131 << (uint(int64(10)) % 64)
		return v134
	case 1:
		v123 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		v126 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1, 1))))
		return v123<<(uint(int64(18))%64) | v126<<(uint(int64(10))%64)
	case 2:
		v111 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1, 1))))
		v114 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2, 1))))
		v118 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		return v111<<(uint(int64(18))%64) | v114<<(uint(int64(10))%64) | v118<<(uint(int64(26))%64)
	case 3:
		v95 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2, 1))))
		v98 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 3, 1))))
		v102 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1, 1))))
		v106 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		return v95<<(uint(int64(18))%64) | v98<<(uint(int64(10))%64) | v102<<(uint(int64(26))%64) | v106<<(uint(int64(34))%64)
	case 4:
		v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(1))), 0, 4)))
		v82 = int32(8)
		v90 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		return base.I64_extend_i32_u(int32(base.Ui32((v76^base.I32_rotr(v76, int32(16)))&int32(-16711936))>>(uint(v82)%32))^base.I32_rotr(v76, v82))<<(uint(int64(10))%64) | v90<<(uint(int64(42))%64)
	case 5:
		v38 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))))
		v48 = int64(8)
		v59 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(4))), 0, 2))))
		return (v38<<(uint(int64(40))%64)&int64(280375465082880) | v38<<(uint(int64(24))%64)&int64(1095216660480) | (v38<<(uint(v48)%64)&int64(4278190080) | int64(base.Ui64(v38)>>(uint(v48)%64))&int64(16711680) | (v59<<(uint(v48)%64)&int64(65280) | int64(base.Ui64(v59<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	case 6:
		v8 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))))
		v15 = int64(16)
		v23 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 2))))
		v29 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 6, 1))))
		return (v8<<(uint(int64(48))%64) | (v8<<(uint(int64(32))%64)&int64(280375465082880) | v8<<(uint(v15)%64)&int64(1095216660480)) | (v8&int64(4278190080) | v23<<(uint(v15)%64)&int64(16711680) | (v29 | v23&int64(65280)))) << (uint(int64(10)) % 64)
	default:
		v134 = int64(-1)
		return v134
	}
}
func F__mi_update_dynamic_record(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v5 = F__mi_rec_pack(m, l0, v4, l2)
	mBase = m.M
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v7 = F_update_dynamic_record_1(m, l0, l1, v6, v5)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__mi_update_static_record(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 268, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 536, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, l2, v7, l1, int32(4))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return base.B2i32(v10 != int32(0))
	}
}
func F_mi_check_status(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int64
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 88, 8)))
	if v4 == int64(-1) {
		return int32(0)
	} else {
		v9 = int32(1)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544312, 0, 4)))
		if v11 != int32(2) {
			v20 = v9
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 616, 4)))
			if v14 == int32(0) {
				v20 = v9
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 612, 4)))
				v20 = base.B2i32(v17 != int32(1))
			}
		}
		return v20
	}
}
func F_mi_mmap_pwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 644, 1))))
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v179
L2:
	;
	v10 = v7 + int32(804)
	v13 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v13 != int32(10) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v82 = v7
	goto L4
L4:
	;
	v83 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 796, 4))))
	if base.Ui64(l3+base.I64_extend_i32_u(l2)) <= base.Ui64(v83) {
		goto L30
	} else {
		goto L31
	}
L5:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v82 = v81
	goto L4
L6:
	;
	goto L5
L7:
	;
	v18 = int32(-100)
	goto L8
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v20 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v33 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v33 != int32(10) {
		goto L6
	} else {
		goto L16
	}
L10:
	;
	goto L9
L11:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v23 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v24 = base.AtomicFence(m)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v25 == int32(0) {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v28 != 0 {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v29 = base.AtomicFence(m)
	v31 = v18 + int32(2)
	if v31 != 0 {
		v18 = v31
		goto L8
	} else {
		goto L15
	}
L15:
	;
	goto L10
L16:
	;
	goto L17
L17:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v40 = int32(2147483647)
	if v39&v40 != v40 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L6
L19:
	;
	v75 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v75 == int32(10) {
		goto L17
	} else {
		goto L29
	}
L20:
	;
	goto L21
L21:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v51 = base.AtomicRmwCmpxchg32(m, v10, int32(4), v47, v47+int32(1))
	if v47 != v51 {
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v53 = int32(-1)
	v55 = base.AtomicRmwCmpxchg32(m, v10, int32(0), v39, v53)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v58 = F___timedwait(m, v10, v53)
	mBase = m.M
	goto L24
L23:
	;
	goto L22
L24:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v66 = base.AtomicRmwCmpxchg32(m, v10, int32(4), v62, v62-int32(1))
	if v62 != v66 {
		goto L24
	} else {
		goto L26
	}
L25:
	;
	if v58 == int32(0) {
		goto L19
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	if v58 != int32(27) {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	goto L19
L29:
	;
	goto L18
L30:
	;
	if l2 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 800, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 800, 4))) = v132 + int32(1)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 644, 1))))
	if v137 != 0 {
		goto L50
	} else {
		goto L51
	}
L33:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 468, 4)))
	base.MemoryCopy(m, v87+base.I32_wrap_i64(l3), l1, l2)
	goto L35
L34:
	;
	goto L35
L35:
	;
	v91 = int32(0)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 644, 1))))
	if v93 == v91 {
		v179 = v91
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v97 = v92 + int32(804)
	goto L38
L37:
	;
	return int32(0)
L38:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v109 = int32(1)
	v113 = v108 & int32(2147483647)
	if v113 != v109 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v120 != 0 {
		goto L47
	} else {
		goto L48
	}
L40:
	;
	v116 = v108 - v109
	goto L42
L41:
	;
	v116 = int32(0)
	goto L42
L42:
	;
	if v113 != int32(2147483647) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v120 = v116
	goto L45
L44:
	;
	v120 = int32(0)
	goto L45
L45:
	;
	v122 = base.AtomicRmwCmpxchg32(m, v97, int32(0), v108, v120)
	if v122 != v108 {
		goto L38
	} else {
		goto L46
	}
L46:
	;
	goto L39
L47:
	;
	goto L37
L48:
	;
	v124 = int32(0)
	if base.B2i32(v107 == v124)&base.B2i32(v124 <= v108) != 0 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	F___wasilibc_futex_wake_wasix(m, v97, v113)
	mBase = m.M
	goto L47
L50:
	;
	v139 = v136 + int32(804)
	goto L54
L51:
	;
	goto L52
L52:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v173 = F_my_pwrite(m, v172, l1, l2, l3, l4)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L66
	} else {
		goto L67
	}
L53:
	;
	goto L52
L54:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v151 = int32(1)
	v155 = v150 & int32(2147483647)
	if v155 != v151 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v162 != 0 {
		goto L63
	} else {
		goto L64
	}
L56:
	;
	v158 = v150 - v151
	goto L58
L57:
	;
	v158 = int32(0)
	goto L58
L58:
	;
	if v155 != int32(2147483647) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v162 = v158
	goto L61
L60:
	;
	v162 = int32(0)
	goto L61
L61:
	;
	v164 = base.AtomicRmwCmpxchg32(m, v139, int32(0), v150, v162)
	if v164 != v150 {
		goto L54
	} else {
		goto L62
	}
L62:
	;
	goto L55
L63:
	;
	goto L53
L64:
	;
	v166 = int32(0)
	if base.B2i32(v149 == v166)&base.B2i32(v166 <= v150) != 0 {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	F___wasilibc_futex_wake_wasix(m, v139, v155)
	mBase = m.M
	goto L63
L66:
	;
	return int32(0)
L67:
	;
	v179 = v173
	goto L1
}
func F_mi_rnext_same(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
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
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v137 int64
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v349 int32
	_ = v349
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v515 int32
	_ = v515
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v598 int32
	_ = v598
	var v609 int32
	_ = v609
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v643 int32
	_ = v643
	var v654 int32
	_ = v654
	var v665 int32
	_ = v665
	var v688 int64
	_ = v688
	var v689 int64
	_ = v689
	var v691 int64
	_ = v691
	var v693 int64
	_ = v693
	var v696 int64
	_ = v696
	var v698 int64
	_ = v698
	var v700 int64
	_ = v700
	var v702 int64
	_ = v702
	var v724 int64
	_ = v724
	var v760 int64
	_ = v760
	var v796 int64
	_ = v796
	var v844 int64
	_ = v844
	var v845 int64
	_ = v845
	var v847 int64
	_ = v847
	var v849 int64
	_ = v849
	var v852 int64
	_ = v852
	var v854 int64
	_ = v854
	var v856 int64
	_ = v856
	var v858 int64
	_ = v858
	var v880 int64
	_ = v880
	var v916 int64
	_ = v916
	var v952 int64
	_ = v952
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1004 int32
	_ = v1004
	var v1006 int32
	_ = v1006
	var v1012 int32
	_ = v1012
	var v1024 int32
	_ = v1024
	var v1036 int32
	_ = v1036
	var v1070 int64
	_ = v1070
	var v1071 int64
	_ = v1071
	var v1073 int64
	_ = v1073
	var v1075 int64
	_ = v1075
	var v1078 int64
	_ = v1078
	var v1080 int64
	_ = v1080
	var v1082 int64
	_ = v1082
	var v1084 int64
	_ = v1084
	var v1107 int64
	_ = v1107
	var v1144 int64
	_ = v1144
	var v1181 int64
	_ = v1181
	var v1265 int32
	_ = v1265
	var v1267 int32
	_ = v1267
	var v1270 int32
	_ = v1270
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1392 int32
	_ = v1392
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1401 int32
	_ = v1401
	var v1404 int64
	_ = v1404
	var v1405 int64
	_ = v1405
	var v1407 int64
	_ = v1407
	var v1409 int64
	_ = v1409
	var v1412 int64
	_ = v1412
	var v1414 int64
	_ = v1414
	var v1416 int64
	_ = v1416
	var v1418 int64
	_ = v1418
	var v1440 int64
	_ = v1440
	var v1449 int64
	_ = v1449
	var v1457 int64
	_ = v1457
	var v1463 int64
	_ = v1463
	var v1469 int64
	_ = v1469
	var v1479 int64
	_ = v1479
	var v1490 int64
	_ = v1490
	var v1502 int64
	_ = v1502
	var v1507 int32
	_ = v1507
	var v1513 int32
	_ = v1513
	var v1520 int64
	_ = v1520
	var v1521 int64
	_ = v1521
	var v1525 int64
	_ = v1525
	var v1529 int64
	_ = v1529
	var v1533 int64
	_ = v1533
	var v1534 int64
	_ = v1534
	var v1538 int64
	_ = v1538
	var v1542 int64
	_ = v1542
	var v1543 int64
	_ = v1543
	var v1548 int64
	_ = v1548
	var v1549 int32
	_ = v1549
	var v1552 int64
	_ = v1552
	var v1554 int64
	_ = v1554
	var v1556 int32
	_ = v1556
	var v1557 int32
	_ = v1557
	var v1559 int32
	_ = v1559
	var v1563 int32
	_ = v1563
	var v1566 int32
	_ = v1566
	var v1568 int32
	_ = v1568
	var v1572 int32
	_ = v1572
	var v1578 int32
	_ = v1578
	var v1582 int64
	_ = v1582
	var v1585 int32
	_ = v1585
	var v1588 int32
	_ = v1588
	var v1593 int32
	_ = v1593
	var v1594 int32
	_ = v1594
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1608 int32
	_ = v1608
	var v1611 int32
	_ = v1611
	var v1612 int32
	_ = v1612
	var v1621 int32
	_ = v1621
	var v1636 int32
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1639 int32
	_ = v1639
	var v1640 int32
	_ = v1640
	var v1641 int32
	_ = v1641
	var v1642 int32
	_ = v1642
	var v1644 int32
	_ = v1644
	var v1645 int32
	_ = v1645
	var v1647 int64
	_ = v1647
	var v1648 int32
	_ = v1648
	var v1649 int32
	_ = v1649
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1653 int32
	_ = v1653
	var v1657 int32
	_ = v1657
	var v1658 int32
	_ = v1658
	var v1659 int64
	_ = v1659
	var v1660 int32
	_ = v1660
	var v1661 int64
	_ = v1661
	var v1663 int32
	_ = v1663
	var v1666 int32
	_ = v1666
	var v1669 int32
	_ = v1669
	var v1670 int32
	_ = v1670
	var v1671 int32
	_ = v1671
	var v1679 int32
	_ = v1679
	var v1684 int32
	_ = v1684
	var v1687 int32
	_ = v1687
	var v1696 int32
	_ = v1696
	var v1702 int32
	_ = v1702
	var v1705 int32
	_ = v1705
	var v1706 int32
	_ = v1706
	var v1721 int32
	_ = v1721
	var v1722 int32
	_ = v1722
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1732 int32
	_ = v1732
	var v1742 int32
	_ = v1742
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1748 int32
	_ = v1748
	var v1751 int32
	_ = v1751
	var v1755 int32
	_ = v1755
	var v1757 int32
	_ = v1757
	var v1759 int32
	_ = v1759
	var v1765 int32
	_ = v1765
	var v1778 int32
	_ = v1778
	var v1779 int32
	_ = v1779
	var v1783 int32
	_ = v1783
	var v1784 int32
	_ = v1784
	var v1785 int32
	_ = v1785
	var v1788 int32
	_ = v1788
	var v1789 int32
	_ = v1789
	var v1792 int32
	_ = v1792
	var v1795 int32
	_ = v1795
	var v1800 int32
	_ = v1800
	var v1801 int32
	_ = v1801
	var v1805 int32
	_ = v1805
	var v1806 int32
	_ = v1806
	var v1808 int64
	_ = v1808
	var v1811 int32
	_ = v1811
	var v1814 int32
	_ = v1814
	var v1815 int32
	_ = v1815
	var v1816 int64
	_ = v1816
	var v1817 int32
	_ = v1817
	var v1818 int32
	_ = v1818
	var v1819 int32
	_ = v1819
	var v1820 int32
	_ = v1820
	var v1825 int32
	_ = v1825
	var v1828 int32
	_ = v1828
	var v1829 int32
	_ = v1829
	var v1832 int32
	_ = v1832
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
	if int32(0) <= v14 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v1832
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 420, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v29 == int32(2) {
		goto L11
	} else {
		goto L12
	}
L3:
	;
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	if v17 != int64(-1) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v21 = m.G1
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(368))), 0, 4)))
	goto L7
L6:
	;
	goto L5
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(124)
	v1832 = int32(124)
	goto L1
L8:
	;
	v1727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1728 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 644, 1))))
	if v1728 != 0 {
		goto L435
	} else {
		goto L436
	}
L9:
	;
	v1721 = int32(0)
	v1722 = int32(1)
	goto L8
L10:
	;
	v1702 = m.G1
	v1705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702+int32(368))), 0, 4)))
	goto L434
L11:
	;
	v34 = F__mi_readinfo(m, l0, int32(0), int32(1))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v39 = v27
	goto L13
L13:
	;
	v42 = v28 + v14*int32(68)
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 644, 1))))
	if v43 != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	return int32(0)
L15:
	;
	if v34 != 0 {
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v39 = v38
	goto L13
L17:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 792, 4)))
	v47 = v44 + v14*int32(36)
	v50 = F___pthread_rwlock_tryrdlock(m, v47)
	mBase = m.M
	if v50 != int32(10) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	goto L19
L19:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 1))))
	if v118 == int32(2) {
		goto L48
	} else {
		goto L49
	}
L20:
	;
	goto L19
L21:
	;
	goto L20
L22:
	;
	v55 = int32(-100)
	goto L23
L23:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v57 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v70 = F___pthread_rwlock_tryrdlock(m, v47)
	mBase = m.M
	if v70 != int32(10) {
		goto L21
	} else {
		goto L31
	}
L25:
	;
	goto L24
L26:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	if v60 != 0 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v61 = base.AtomicFence(m)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v62 == int32(0) {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	if v65 != 0 {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v66 = base.AtomicFence(m)
	v68 = v55 + int32(2)
	if v68 != 0 {
		v55 = v68
		goto L23
	} else {
		goto L30
	}
L30:
	;
	goto L25
L31:
	;
	goto L32
L32:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v77 = int32(2147483647)
	if v76&v77 != v77 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L21
L34:
	;
	v112 = F___pthread_rwlock_tryrdlock(m, v47)
	mBase = m.M
	if v112 == int32(10) {
		goto L32
	} else {
		goto L44
	}
L35:
	;
	goto L36
L36:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v88 = base.AtomicRmwCmpxchg32(m, v47, int32(4), v84, v84+int32(1))
	if v84 != v88 {
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v90 = int32(-1)
	v92 = base.AtomicRmwCmpxchg32(m, v47, int32(0), v76, v90)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	v95 = F___timedwait(m, v47, v90)
	mBase = m.M
	goto L39
L38:
	;
	goto L37
L39:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v103 = base.AtomicRmwCmpxchg32(m, v47, int32(4), v99, v99-int32(1))
	if v99 != v103 {
		goto L39
	} else {
		goto L41
	}
L40:
	;
	if v95 == int32(0) {
		goto L34
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	if v95 != int32(27) {
		goto L21
	} else {
		goto L43
	}
L43:
	;
	goto L34
L44:
	;
	goto L33
L45:
	;
	v1721 = int32(1)
	v1722 = v1696
	goto L8
L46:
	;
	v1684 = m.G1
	v1687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1684+int32(368))), 0, 4)))
	goto L433
L47:
	;
	v1679 = int32(1)
	goto L46
L48:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121<<(uint(int32(2))%32))), 18544352, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 420, 4)))
	v129 = v126 + v14*int32(68)
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 1))))
	if v130&int32(8) != 0 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	goto L50
L50:
	;
	v1605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 309, 1))))
	if v1605&int32(16) != 0 {
		goto L410
	} else {
		goto L411
	}
L51:
	;
	if v1604 != 0 {
		goto L47
	} else {
		goto L409
	}
L52:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 128, 4)))
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v14<<(uint(int32(3))%32))), 0, 8)))
	if v137 == int64(-1) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))))
	if v160 != 0 {
		v1572 = v125
		goto L63
	} else {
		goto L64
	}
L55:
	;
	v140 = m.G1
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+int32(368))), 0, 4)))
	goto L58
L56:
	;
	goto L57
L57:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v148 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 14, 2))))
	if v148 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(137)
	v1604 = int32(-1)
	goto L51
L59:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	base.MemoryCopy(m, v149, v150, v148)
	goto L61
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = v147
	v155 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v155)
	v158 = F_rtree_find_req(m, l0, v129, v137, int32(0))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L14
	} else {
		goto L62
	}
L62:
	;
	v1604 = v158
	goto L51
L63:
	;
	v1578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1572)), 128, 4)))
	v1582 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1578+v14<<(uint(int32(3))%32))), 0, 8)))
	if v1582 == int64(-1) {
		goto L404
	} else {
		goto L405
	}
L64:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if base.Ui32(v162) <= base.Ui32(v161) {
		v1572 = v125
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v168 = v161
	goto L66
L66:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 32, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	if v175 <= int32(0) {
		goto L70
	} else {
		goto L71
	}
L67:
	;
	v1568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1572 = v1568
	goto L63
L68:
	;
	v1391 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 14, 2))))
	v1392 = v168 + v1391
	if v1390 == int32(0) {
		goto L382
	} else {
		goto L383
	}
L69:
	;
	goto L68
L70:
	;
	v1390 = int32(0)
	goto L69
L71:
	;
	v218 = v173
	v219 = v174
	v220 = v168
	v221 = v175
	goto L72
L72:
	;
	v252 = int32(1)
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+int32(20))), 0, 1))))
	switch v255 {
	case 0:
		goto L74
	default:
		v1390 = v252
		goto L69
	case 2:
		goto L86
	case 3:
		goto L85
	case 4:
		goto L81
	case 5:
		goto L77
	case 6:
		goto L76
	case 8:
		goto L84
	case 9:
		goto L80
	case 10:
		goto L79
	case 11:
		goto L78
	case 12:
		goto L83
	case 13:
		goto L82
	case 14:
		goto L87
	}
L73:
	;
	goto L70
L74:
	;
	goto L73
L75:
	;
	v1265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+int32(16))), 0, 2))))
	v1267 = v1265 << (uint(int32(1)) % 32)
	v1270 = v221 - v1267
	if int32(0) < v1270 {
		v218 = v218 + int32(48)
		v219 = v219 + v1267
		v220 = v220 + v1267
		v221 = v1270
		goto L72
	} else {
		goto L374
	}
L76:
	;
	v1070 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 8, 8)))
	v1071 = int64(56)
	v1073 = int64(65280)
	v1075 = int64(40)
	v1078 = int64(16711680)
	v1080 = int64(24)
	v1082 = int64(4278190080)
	v1084 = int64(8)
	v1107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 8)))
	v1144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 8)))
	v1181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 8)))
	goto L351
L77:
	;
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
	v1001 = int32(16)
	v1004 = int32(-16711936)
	v1006 = int32(8)
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	goto L328
L78:
	;
	v844 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 8, 8)))
	v845 = int64(56)
	v847 = int64(65280)
	v849 = int64(40)
	v852 = int64(16711680)
	v854 = int64(24)
	v856 = int64(4278190080)
	v858 = int64(8)
	v880 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 8)))
	v916 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 8)))
	v952 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 8)))
	goto L305
L79:
	;
	v688 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 8, 8)))
	v689 = int64(56)
	v691 = int64(65280)
	v693 = int64(40)
	v696 = int64(16711680)
	v698 = int64(24)
	v700 = int64(4278190080)
	v702 = int64(8)
	v724 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 8)))
	v760 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 8)))
	v796 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 8)))
	goto L282
L80:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
	v633 = int32(16)
	v636 = int32(-16711936)
	v638 = int32(8)
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	goto L259
L81:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
	v577 = int32(16)
	v580 = int32(-16711936)
	v582 = int32(8)
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	goto L236
L82:
	;
	v528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 5, 1))))
	v529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 1))))
	v530 = int32(8)
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 3, 1))))
	v534 = int32(16)
	v537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 5, 1))))
	v538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 1))))
	v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 3, 1))))
	v546 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 2, 1))))
	v547 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 1, 1))))
	v551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 2, 1))))
	v556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 1, 1))))
	v560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))))
	goto L213
L83:
	;
	v444 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 1, 1))))
	v446 = v444 << (uint(int32(8)) % 32)
	v447 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))))
	v451 = v447 & int32(255) << (uint(int32(16)) % 32)
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 2, 1))))
	if v447 < int32(0) {
		goto L178
	} else {
		goto L179
	}
L84:
	;
	v368 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 2, 2))))
	v369 = int32(8)
	v374 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 2, 2))))
	v380 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 2))))
	v386 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 2))))
	goto L155
L85:
	;
	v328 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 2, 2))))
	v329 = int32(8)
	v335 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 2, 2))))
	v342 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 2))))
	v349 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 2))))
	goto L132
L86:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v276 = int32(1)
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))))
	goto L110
L87:
	;
	v256 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v257 = int32(1)
	v260 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))))
	goto L88
L88:
	;
	if base.I32_extend8_s(v260+v257) < v256 {
		v1390 = v252
		goto L69
	} else {
		goto L91
	}
L91:
	;
	if v260 <= base.I32_extend8_s(v256+v257) {
		goto L75
	} else {
		goto L92
	}
L92:
	;
	v1390 = v252
	goto L69
L110:
	;
	v281 = int32(255)
	if base.Ui32((v278+v276)&v281) < base.Ui32(v275&v281) {
		v1390 = v252
		goto L69
	} else {
		goto L113
	}
L113:
	;
	v286 = int32(255)
	if base.Ui32(v278&v286) <= base.Ui32((v275+v276)&v286) {
		goto L75
	} else {
		goto L114
	}
L114:
	;
	v1390 = v252
	goto L69
L132:
	;
	if base.I32_extend16_s(v328<<(uint(v329)%32)|int32(base.Ui32(v328)>>(uint(v329)%32))) < base.I32_extend16_s(v349<<(uint(v329)%32)|int32(base.Ui32(v349)>>(uint(v329)%32))) {
		v1390 = v252
		goto L69
	} else {
		goto L135
	}
L135:
	;
	if base.I32_extend16_s(v342<<(uint(v329)%32)|int32(base.Ui32(v342)>>(uint(v329)%32))) <= base.I32_extend16_s(v335<<(uint(v329)%32)|int32(base.Ui32(v335)>>(uint(v329)%32))) {
		goto L75
	} else {
		goto L136
	}
L136:
	;
	v1390 = v252
	goto L69
L155:
	;
	v392 = int32(65535)
	if base.Ui32((v368<<(uint(v369)%32)|int32(base.Ui32(v368)>>(uint(v369)%32)))&v392) < base.Ui32((v386<<(uint(v369)%32)|int32(base.Ui32(v386)>>(uint(v369)%32)))&v392) {
		v1390 = v252
		goto L69
	} else {
		goto L158
	}
L158:
	;
	v397 = int32(65535)
	if base.Ui32((v380<<(uint(v369)%32)|int32(base.Ui32(v380)>>(uint(v369)%32)))&v397) <= base.Ui32((v374<<(uint(v369)%32)|int32(base.Ui32(v374)>>(uint(v369)%32)))&v397) {
		goto L75
	} else {
		goto L159
	}
L159:
	;
	v1390 = v252
	goto L69
L178:
	;
	v461 = v446 | v452 | v451 | int32(-16777216)
	goto L180
L179:
	;
	v461 = v452 | v451 | v446
	goto L180
L180:
	;
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 1, 1))))
	v464 = v462 << (uint(int32(8)) % 32)
	v465 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v469 = v465 & int32(255) << (uint(int32(16)) % 32)
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 2, 1))))
	if v465 < int32(0) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v479 = v464 | v470 | v469 | int32(-16777216)
	goto L183
L182:
	;
	v479 = v470 | v469 | v464
	goto L183
L183:
	;
	v480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 1))))
	v482 = v480 << (uint(int32(8)) % 32)
	v483 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 3, 1))))
	v487 = v483 & int32(255) << (uint(int32(16)) % 32)
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 5, 1))))
	if v483 < int32(0) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v497 = v482 | v488 | v487 | int32(-16777216)
	goto L186
L185:
	;
	v497 = v488 | v487 | v482
	goto L186
L186:
	;
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 1))))
	v500 = v498 << (uint(int32(8)) % 32)
	v501 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 3, 1))))
	v505 = v501 & int32(255) << (uint(int32(16)) % 32)
	v506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 5, 1))))
	if v501 < int32(0) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v515 = v500 | v506 | v505 | int32(-16777216)
	goto L189
L188:
	;
	v515 = v506 | v505 | v500
	goto L189
L189:
	;
	goto L190
L190:
	;
	if v515 < v461 {
		v1390 = v252
		goto L69
	} else {
		goto L193
	}
L193:
	;
	if v479 <= v497 {
		goto L75
	} else {
		goto L194
	}
L194:
	;
	v1390 = v252
	goto L69
L213:
	;
	if base.Ui32(v528|v529<<(uint(v530)%32)|v533<<(uint(v534)%32)) < base.Ui32(v555|v556<<(uint(v530)%32)|v560<<(uint(v534)%32)) {
		v1390 = v252
		goto L69
	} else {
		goto L216
	}
L216:
	;
	if base.Ui32(v546|v547<<(uint(v530)%32)|v551<<(uint(v534)%32)) <= base.Ui32(v537|v538<<(uint(v530)%32)|v542<<(uint(v534)%32)) {
		goto L75
	} else {
		goto L217
	}
L217:
	;
	v1390 = v252
	goto L69
L236:
	;
	if int32(base.Ui32((v576^base.I32_rotr(v576, v577))&v580)>>(uint(v582)%32))^base.I32_rotr(v576, v582) < int32(base.Ui32((v609^base.I32_rotr(v609, v577))&v580)>>(uint(v582)%32))^base.I32_rotr(v609, v582) {
		v1390 = v252
		goto L69
	} else {
		goto L239
	}
L239:
	;
	if int32(base.Ui32((v598^base.I32_rotr(v598, v577))&v580)>>(uint(v582)%32))^base.I32_rotr(v598, v582) <= int32(base.Ui32((v587^base.I32_rotr(v587, v577))&v580)>>(uint(v582)%32))^base.I32_rotr(v587, v582) {
		goto L75
	} else {
		goto L240
	}
L240:
	;
	v1390 = v252
	goto L69
L259:
	;
	if base.Ui32(int32(base.Ui32((v632^base.I32_rotr(v632, v633))&v636)>>(uint(v638)%32))^base.I32_rotr(v632, v638)) < base.Ui32(int32(base.Ui32((v665^base.I32_rotr(v665, v633))&v636)>>(uint(v638)%32))^base.I32_rotr(v665, v638)) {
		v1390 = v252
		goto L69
	} else {
		goto L262
	}
L262:
	;
	if base.Ui32(int32(base.Ui32((v654^base.I32_rotr(v654, v633))&v636)>>(uint(v638)%32))^base.I32_rotr(v654, v638)) <= base.Ui32(int32(base.Ui32((v643^base.I32_rotr(v643, v633))&v636)>>(uint(v638)%32))^base.I32_rotr(v643, v638)) {
		goto L75
	} else {
		goto L263
	}
L263:
	;
	v1390 = v252
	goto L69
L282:
	;
	if v688<<(uint(v689)%64)|v688&v691<<(uint(v693)%64)|(v688&v696<<(uint(v698)%64)|v688&v700<<(uint(v702)%64))|(int64(base.Ui64(v688)>>(uint(v702)%64))&v700|int64(base.Ui64(v688)>>(uint(v698)%64))&v696|(int64(base.Ui64(v688)>>(uint(v693)%64))&v691|int64(base.Ui64(v688)>>(uint(v689)%64)))) < v796<<(uint(v689)%64)|v796&v691<<(uint(v693)%64)|(v796&v696<<(uint(v698)%64)|v796&v700<<(uint(v702)%64))|(int64(base.Ui64(v796)>>(uint(v702)%64))&v700|int64(base.Ui64(v796)>>(uint(v698)%64))&v696|(int64(base.Ui64(v796)>>(uint(v693)%64))&v691|int64(base.Ui64(v796)>>(uint(v689)%64)))) {
		v1390 = v252
		goto L69
	} else {
		goto L285
	}
L285:
	;
	if v760<<(uint(v689)%64)|v760&v691<<(uint(v693)%64)|(v760&v696<<(uint(v698)%64)|v760&v700<<(uint(v702)%64))|(int64(base.Ui64(v760)>>(uint(v702)%64))&v700|int64(base.Ui64(v760)>>(uint(v698)%64))&v696|(int64(base.Ui64(v760)>>(uint(v693)%64))&v691|int64(base.Ui64(v760)>>(uint(v689)%64)))) <= v724<<(uint(v689)%64)|v724&v691<<(uint(v693)%64)|(v724&v696<<(uint(v698)%64)|v724&v700<<(uint(v702)%64))|(int64(base.Ui64(v724)>>(uint(v702)%64))&v700|int64(base.Ui64(v724)>>(uint(v698)%64))&v696|(int64(base.Ui64(v724)>>(uint(v693)%64))&v691|int64(base.Ui64(v724)>>(uint(v689)%64)))) {
		goto L75
	} else {
		goto L286
	}
L286:
	;
	v1390 = v252
	goto L69
L305:
	;
	if base.Ui64(v844<<(uint(v845)%64)|v844&v847<<(uint(v849)%64)|(v844&v852<<(uint(v854)%64)|v844&v856<<(uint(v858)%64))|(int64(base.Ui64(v844)>>(uint(v858)%64))&v856|int64(base.Ui64(v844)>>(uint(v854)%64))&v852|(int64(base.Ui64(v844)>>(uint(v849)%64))&v847|int64(base.Ui64(v844)>>(uint(v845)%64))))) < base.Ui64(v952<<(uint(v845)%64)|v952&v847<<(uint(v849)%64)|(v952&v852<<(uint(v854)%64)|v952&v856<<(uint(v858)%64))|(int64(base.Ui64(v952)>>(uint(v858)%64))&v856|int64(base.Ui64(v952)>>(uint(v854)%64))&v852|(int64(base.Ui64(v952)>>(uint(v849)%64))&v847|int64(base.Ui64(v952)>>(uint(v845)%64))))) {
		v1390 = v252
		goto L69
	} else {
		goto L308
	}
L308:
	;
	if base.Ui64(v916<<(uint(v845)%64)|v916&v847<<(uint(v849)%64)|(v916&v852<<(uint(v854)%64)|v916&v856<<(uint(v858)%64))|(int64(base.Ui64(v916)>>(uint(v858)%64))&v856|int64(base.Ui64(v916)>>(uint(v854)%64))&v852|(int64(base.Ui64(v916)>>(uint(v849)%64))&v847|int64(base.Ui64(v916)>>(uint(v845)%64))))) <= base.Ui64(v880<<(uint(v845)%64)|v880&v847<<(uint(v849)%64)|(v880&v852<<(uint(v854)%64)|v880&v856<<(uint(v858)%64))|(int64(base.Ui64(v880)>>(uint(v858)%64))&v856|int64(base.Ui64(v880)>>(uint(v854)%64))&v852|(int64(base.Ui64(v880)>>(uint(v849)%64))&v847|int64(base.Ui64(v880)>>(uint(v845)%64))))) {
		goto L75
	} else {
		goto L309
	}
L309:
	;
	v1390 = v252
	goto L69
L328:
	;
	if base.F32_lt(base.F32_reinterpret_i32(int32(base.Ui32((v1000^base.I32_rotr(v1000, v1001))&v1004)>>(uint(v1006)%32))^base.I32_rotr(v1000, v1006)), base.F32_reinterpret_i32(int32(base.Ui32((v1036^base.I32_rotr(v1036, v1001))&v1004)>>(uint(v1006)%32))^base.I32_rotr(v1036, v1006))) != 0 {
		v1390 = v252
		goto L69
	} else {
		goto L331
	}
L331:
	;
	if base.F32_lt(base.F32_reinterpret_i32(int32(base.Ui32((v1012^base.I32_rotr(v1012, v1001))&v1004)>>(uint(v1006)%32))^base.I32_rotr(v1012, v1006)), base.F32_reinterpret_i32(int32(base.Ui32((v1024^base.I32_rotr(v1024, v1001))&v1004)>>(uint(v1006)%32))^base.I32_rotr(v1024, v1006))) == int32(0) {
		goto L75
	} else {
		goto L332
	}
L332:
	;
	v1390 = v252
	goto L69
L351:
	;
	if base.F64_lt(base.F64_reinterpret_i64(v1070<<(uint(v1071)%64)|v1070&v1073<<(uint(v1075)%64)|(v1070&v1078<<(uint(v1080)%64)|v1070&v1082<<(uint(v1084)%64))|(int64(base.Ui64(v1070)>>(uint(v1084)%64))&v1082|int64(base.Ui64(v1070)>>(uint(v1080)%64))&v1078|(int64(base.Ui64(v1070)>>(uint(v1075)%64))&v1073|int64(base.Ui64(v1070)>>(uint(v1071)%64))))), base.F64_reinterpret_i64(v1181<<(uint(v1071)%64)|v1181&v1073<<(uint(v1075)%64)|(v1181&v1078<<(uint(v1080)%64)|v1181&v1082<<(uint(v1084)%64))|(int64(base.Ui64(v1181)>>(uint(v1084)%64))&v1082|int64(base.Ui64(v1181)>>(uint(v1080)%64))&v1078|(int64(base.Ui64(v1181)>>(uint(v1075)%64))&v1073|int64(base.Ui64(v1181)>>(uint(v1071)%64)))))) != 0 {
		v1390 = v252
		goto L69
	} else {
		goto L354
	}
L354:
	;
	if base.F64_lt(base.F64_reinterpret_i64(v1107<<(uint(v1071)%64)|v1107&v1073<<(uint(v1075)%64)|(v1107&v1078<<(uint(v1080)%64)|v1107&v1082<<(uint(v1084)%64))|(int64(base.Ui64(v1107)>>(uint(v1084)%64))&v1082|int64(base.Ui64(v1107)>>(uint(v1080)%64))&v1078|(int64(base.Ui64(v1107)>>(uint(v1075)%64))&v1073|int64(base.Ui64(v1107)>>(uint(v1071)%64))))), base.F64_reinterpret_i64(v1144<<(uint(v1071)%64)|v1144&v1073<<(uint(v1075)%64)|(v1144&v1078<<(uint(v1080)%64)|v1144&v1082<<(uint(v1084)%64))|(int64(base.Ui64(v1144)>>(uint(v1084)%64))&v1082|int64(base.Ui64(v1144)>>(uint(v1080)%64))&v1078|(int64(base.Ui64(v1144)>>(uint(v1075)%64))&v1073|int64(base.Ui64(v1144)>>(uint(v1071)%64)))))) == int32(0) {
		goto L75
	} else {
		goto L355
	}
L355:
	;
	v1390 = v252
	goto L69
L374:
	;
	goto L70
L382:
	;
	v1398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 576, 4)))
	v1401 = v1392 - (int32(0) + v1399)
	switch v1399 - int32(2) {
	case 0:
		goto L387
	case 1:
		goto L388
	case 2:
		goto L389
	case 3:
		goto L390
	case 4:
		goto L391
	case 5:
		goto L392
	case 6:
		goto L393
	default:
		v1548 = int64(0)
		goto L386
	}
L383:
	;
	goto L384
L384:
	;
	v1566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if base.Ui32(v1392) < base.Ui32(v1566) {
		v168 = v1392
		goto L66
	} else {
		goto L403
	}
L385:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v1554
	v1556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v1556 != 0 {
		goto L397
	} else {
		goto L398
	}
L386:
	;
	v1549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 560, 1))))
	if v1549&int32(5) != 0 {
		goto L394
	} else {
		goto L395
	}
L387:
	;
	v1542 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 1, 1))))
	v1543 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 0, 1))))
	v1548 = v1542 | v1543<<(uint(int64(8))%64)
	goto L386
L388:
	;
	v1533 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 2, 1))))
	v1534 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 1, 1))))
	v1538 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 0, 1))))
	v1548 = v1533 | v1534<<(uint(int64(8))%64) | v1538<<(uint(int64(16))%64)
	goto L386
L389:
	;
	v1520 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 3, 1))))
	v1521 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 2, 1))))
	v1525 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 1, 1))))
	v1529 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 0, 1))))
	v1548 = v1520 | v1521<<(uint(int64(8))%64) | v1525<<(uint(int64(16))%64) | v1529<<(uint(int64(24))%64)
	goto L386
L390:
	;
	v1502 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 0, 1))))
	v1507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401+int32(1))), 0, 4)))
	v1513 = int32(8)
	v1548 = v1502<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v1507^base.I32_rotr(v1507, int32(16)))&int32(-16711936))>>(uint(v1513)%32))^base.I32_rotr(v1507, v1513))
	goto L386
L391:
	;
	v1469 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 0, 4))))
	v1479 = int64(8)
	v1490 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401+int32(4))), 0, 2))))
	v1548 = v1469<<(uint(int64(40))%64)&int64(280375465082880) | v1469<<(uint(int64(24))%64)&int64(1095216660480) | (v1469<<(uint(v1479)%64)&int64(4278190080) | int64(base.Ui64(v1469)>>(uint(v1479)%64))&int64(16711680) | (v1490<<(uint(v1479)%64)&int64(65280) | int64(base.Ui64(v1490<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	goto L386
L392:
	;
	v1440 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 0, 4))))
	v1449 = int64(16)
	v1457 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 4, 2))))
	v1463 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 6, 1))))
	v1548 = v1440<<(uint(int64(48))%64)&int64(71776119061217280) | (v1440<<(uint(int64(32))%64)&int64(280375465082880) | v1440<<(uint(v1449)%64)&int64(1095216660480)) | (v1440&int64(4278190080) | v1457<<(uint(v1449)%64)&int64(16711680) | (v1463 | v1457&int64(65280)))
	goto L386
L393:
	;
	v1404 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 0, 8)))
	v1405 = int64(56)
	v1407 = int64(65280)
	v1409 = int64(40)
	v1412 = int64(16711680)
	v1414 = int64(24)
	v1416 = int64(4278190080)
	v1418 = int64(8)
	v1548 = v1404<<(uint(v1405)%64) | v1404&v1407<<(uint(v1409)%64) | (v1404&v1412<<(uint(v1414)%64) | v1404&v1416<<(uint(v1418)%64)) | (int64(base.Ui64(v1404)>>(uint(v1418)%64))&v1416 | int64(base.Ui64(v1404)>>(uint(v1414)%64))&v1412 | (int64(base.Ui64(v1404)>>(uint(v1409)%64))&v1407 | int64(base.Ui64(v1404)>>(uint(v1405)%64))))
	goto L386
L394:
	;
	v1554 = v1548
	goto L396
L395:
	;
	v1552 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 272, 4))))
	v1554 = v1548 * v1552
	goto L396
L396:
	;
	goto L385
L397:
	;
	v1557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	base.MemoryCopy(m, v1557, v168, v1556)
	goto L399
L398:
	;
	goto L399
L399:
	;
	v1559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if base.Ui32(v1392) < base.Ui32(v1559) {
		goto L400
	} else {
		goto L401
	}
L400:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v1392
	v1604 = int32(0)
	goto L51
L401:
	;
	goto L402
L402:
	;
	v1563 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v1563)
	v1604 = int32(0)
	goto L51
L403:
	;
	goto L67
L404:
	;
	v1585 = m.G1
	v1588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1585+int32(368))), 0, 4)))
	goto L407
L405:
	;
	goto L406
L406:
	;
	v1593 = F_rtree_find_req(m, l0, v129, v1582, int32(0))
	mBase = m.M
	v1594 = m.ExcPending
	if v1594 != 0 {
		goto L14
	} else {
		goto L408
	}
L407:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1588)), 0, 4))) = int32(137)
	v1604 = int32(-1)
	goto L51
L408:
	;
	v1604 = v1593
	goto L51
L409:
	;
	goto L9
L410:
	;
	v1621 = int32(1)
	goto L413
L411:
	;
	v1608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	if v1608 == int32(0) {
		goto L410
	} else {
		goto L412
	}
L412:
	;
	v1611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v1612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	base.MemoryCopy(m, v1611, v1612, v1608)
	goto L410
L413:
	;
	goto L415
L414:
	;
	v1721 = v1669
	v1722 = v1670
	goto L8
L415:
	;
	v1636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v1637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if base.Ui32(v1637) <= base.Ui32(v1636) {
		goto L417
	} else {
		goto L418
	}
L416:
	;
	v1663 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 551, 1))))
	if v1663 == int32(0) {
		goto L427
	} else {
		goto L428
	}
L417:
	;
	v1639 = F_mi_yield_and_check_if_killed(m, l0, v14)
	mBase = m.M
	v1640 = m.ExcPending
	if v1640 != 0 {
		goto L14
	} else {
		goto L420
	}
L418:
	;
	goto L419
L419:
	;
	v1641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v1642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v1644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1644)), 128, 4)))
	v1647 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1645+v14<<(uint(int32(3))%32))), 0, 8)))
	v1648 = F__mi_search_next(m, l0, v42, v1641, v1642, int32(8), v1647)
	mBase = m.M
	v1649 = m.ExcPending
	if v1649 != 0 {
		goto L14
	} else {
		goto L422
	}
L420:
	;
	if v1639 != 0 {
		v1696 = v1621
		goto L45
	} else {
		goto L421
	}
L421:
	;
	goto L419
L422:
	;
	if v1648 != 0 {
		v1696 = v1621
		goto L45
	} else {
		goto L423
	}
L423:
	;
	v1650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4)))
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v1652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v1653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v1657 = F_ha_key_cmp(m, v1650, v1651, v1652, v1653, int32(1), v12+int32(8))
	mBase = m.M
	v1658 = m.ExcPending
	if v1658 != 0 {
		goto L14
	} else {
		goto L424
	}
L424:
	;
	if v1657 != 0 {
		v1679 = v1621
		goto L46
	} else {
		goto L425
	}
L425:
	;
	v1659 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	v1660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1661 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660)), 40, 8)))
	if base.Ui64(v1661) <= base.Ui64(v1659) {
		goto L415
	} else {
		goto L426
	}
L426:
	;
	goto L416
L427:
	;
	v1666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	if v1666 == int32(0) {
		goto L9
	} else {
		goto L430
	}
L428:
	;
	goto L429
L429:
	;
	v1669 = int32(0)
	v1670 = F_mi_check_index_tuple_real(m, l0, v14, l1)
	mBase = m.M
	v1671 = m.ExcPending
	if v1671 != 0 {
		goto L14
	} else {
		goto L431
	}
L430:
	;
	goto L429
L431:
	;
	if v1670 == int32(0) {
		v1621 = v1669
		goto L413
	} else {
		goto L432
	}
L432:
	;
	goto L414
L433:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687)), 0, 4))) = int32(137)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
	v1696 = v1679
	goto L45
L434:
	;
	v1706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1705)), 0, 4)))
	v1832 = v1706
	goto L1
L435:
	;
	v1729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 792, 4)))
	v1732 = v1729 + v14*int32(36)
	goto L439
L436:
	;
	goto L437
L437:
	;
	v1765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v1765&int32(1025) | int32(4112)
	if (v1721^int32(-1))&base.B2i32(v1722 == int32(1)) == int32(0) {
		goto L452
	} else {
		goto L453
	}
L438:
	;
	goto L437
L439:
	;
	v1742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1732)), 4, 4)))
	v1743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1732)), 0, 4)))
	v1744 = int32(1)
	v1748 = v1743 & int32(2147483647)
	if v1748 != v1744 {
		goto L441
	} else {
		goto L442
	}
L440:
	;
	if v1755 != 0 {
		goto L448
	} else {
		goto L449
	}
L441:
	;
	v1751 = v1743 - v1744
	goto L443
L442:
	;
	v1751 = int32(0)
	goto L443
L443:
	;
	if v1748 != int32(2147483647) {
		goto L444
	} else {
		goto L445
	}
L444:
	;
	v1755 = v1751
	goto L446
L445:
	;
	v1755 = int32(0)
	goto L446
L446:
	;
	v1757 = base.AtomicRmwCmpxchg32(m, v1732, int32(0), v1743, v1755)
	if v1757 != v1743 {
		goto L439
	} else {
		goto L447
	}
L447:
	;
	goto L440
L448:
	;
	goto L438
L449:
	;
	v1759 = int32(0)
	if base.B2i32(v1742 == v1759)&base.B2i32(v1759 <= v1743) != 0 {
		goto L448
	} else {
		goto L450
	}
L450:
	;
	F___wasilibc_futex_wake_wasix(m, v1732, v1748)
	mBase = m.M
	goto L448
L451:
	;
	v1825 = m.G1
	v1828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1825+int32(368))), 0, 4)))
	goto L473
L452:
	;
	v1778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1778)), 620, 4)))
	if v1779 == int32(0) {
		goto L455
	} else {
		goto L456
	}
L453:
	;
	goto L454
L454:
	;
	if l1 == int32(0) {
		goto L462
	} else {
		goto L463
	}
L455:
	;
	v1783 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v1784 = m.ExcPending
	if v1784 != 0 {
		goto L14
	} else {
		goto L458
	}
L456:
	;
	goto L457
L457:
	;
	v1785 = m.G1
	v1788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1785+int32(368))), 0, 4)))
	goto L459
L458:
	;
	goto L457
L459:
	;
	v1789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1788)), 0, 4)))
	if v1789 != int32(120) {
		goto L451
	} else {
		goto L460
	}
L460:
	;
	v1792 = m.G1
	v1795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1792+int32(368))), 0, 4)))
	goto L461
L461:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1795)), 0, 4))) = int32(137)
	goto L451
L462:
	;
	v1800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800)), 620, 4)))
	if v1801 == int32(0) {
		goto L465
	} else {
		goto L466
	}
L463:
	;
	goto L464
L464:
	;
	v1816 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	v1817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v1818 = m.T0[v1817].(func(*base.Module, int32, int64, int32) int32)(m, l0, v1816, l1)
	mBase = m.M
	v1819 = m.ExcPending
	if v1819 != 0 {
		goto L14
	} else {
		goto L471
	}
L465:
	;
	v1805 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v1806 = m.ExcPending
	if v1806 != 0 {
		goto L14
	} else {
		goto L468
	}
L466:
	;
	goto L467
L467:
	;
	v1808 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	if v1808 != int64(-1) {
		v1832 = int32(0)
		goto L1
	} else {
		goto L469
	}
L468:
	;
	goto L467
L469:
	;
	v1811 = m.G1
	v1814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1811+int32(368))), 0, 4)))
	goto L470
L470:
	;
	v1815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1814)), 0, 4)))
	v1832 = v1815
	goto L1
L471:
	;
	if v1818 != 0 {
		goto L451
	} else {
		goto L472
	}
L472:
	;
	v1820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v1820 | int32(2)
	v1832 = int32(0)
	goto L1
L473:
	;
	v1829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 0, 4)))
	v1832 = v1829
	goto L1
}
