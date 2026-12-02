package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z17calc_group_bufferP15TMP_TABLE_PARAMP8st_order(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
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
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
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
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	v3 = int32(0)
	if l1 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v130
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v126 + v129
	return
L2:
	;
	v126 = v3
	v129 = v3
	v130 = v3
	goto L1
L3:
	;
	goto L4
L4:
	;
	v12 = l1
	v13 = v3
	v16 = v3
	v17 = v3
	goto L5
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v126 = v114
	v129 = v122
	v130 = v118
	goto L1
L7:
	;
	v117 = int32(1)
	v118 = v17 + v117
	v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 2))))
	v122 = v16 + v119&v117
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v123 != 0 {
		v12 = v123
		v13 = v114
		v16 = v122
		v17 = v118
		goto L5
	} else {
		goto L34
	}
L8:
	;
	return
L9:
	;
	if v23 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 240, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v23)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L8
	} else {
		goto L17
	}
L11:
	;
	goto L12
L12:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 92, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L8
	} else {
		goto L25
	}
L13:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 152, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v23)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L8
	} else {
		goto L19
	}
L14:
	;
	v114 = v13 + int32(8)
	goto L7
L15:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 92, 4)))
	v114 = v13 + v35 + int32(2)
	goto L7
L16:
	;
	switch v27 - int32(252) {
	case 0:
		goto L18
	case 1:
		goto L15
	default:
		goto L13
	}
L17:
	;
	switch v27 - int32(15) {
	case 0:
		goto L15
	case 1:
		goto L14
	default:
		goto L16
	}
L18:
	;
	v114 = v13 + int32(16777216)
	goto L7
L19:
	;
	v114 = v43 + v13
	goto L7
L20:
	;
	F_my_error(m, int32(1041), int32(4096), int32(0))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L8
	} else {
		goto L33
	}
L21:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 92, 4)))
	v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L8
	} else {
		goto L28
	}
L22:
	;
	v114 = v13 + int32(8)
	goto L7
L23:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 2))))
	v64 = (v56-base.B2i32(v57 != int32(0)))&int32(65535) - v57
	v65 = int32(9)
	v66 = base.I32_div_s(v64, v65)
	v67 = int32(-36)
	v69 = int32(2)
	v72 = int32(16035104)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66*v67+v64<<(uint(v69)%32)+v72)), 0, 4)))
	v76 = base.I32_div_u_s(v57, v65)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76*v67+v57<<(uint(v69)%32)+v72)), 0, 4)))
	goto L27
L24:
	;
	v114 = v13 + int32(8)
	goto L7
L25:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 56, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v48)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L8
	} else {
		goto L26
	}
L26:
	;
	switch v52 {
	case 0:
		goto L21
	case 1, 2:
		goto L24
	default:
		goto L20
	case 4:
		goto L23
	case 5:
		goto L22
	}
L27:
	;
	v114 = v74 + (v66+v76)<<(uint(v69)%32) + v88 + v13
	goto L7
L28:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 28, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32) int32)(m, v95)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L8
	} else {
		goto L29
	}
L29:
	;
	if v99 == int32(252) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v114 = v13 + int32(16777216)
	goto L7
L31:
	;
	goto L32
L32:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v114 = v13 + v105 + int32(2)
	goto L7
L33:
	;
	v114 = v13
	goto L7
L34:
	;
	goto L6
}
func F__Z17compare_longlong2PvPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v7 int64
	_ = v7
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	return base.B2i32(v7 < v6) - base.B2i32(v6 < v7)
}
func F__Z17dd_recreate_tableP3THDPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v24 int64
	_ = v24
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	v4 = int32(0)
	v5, v5__h = 0x0, 0x0
	v6 = m.G0
	v8 = v6 - int32(848)
	m.G0 = v8
	base.MemoryFill(m, v8+int32(520), v4, int32(216))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 740, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 736, 4))) = int32(8777238)
	base.Simd_p_v128_store(m, v8, int32(744), v5, v5__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 760, 1))) = uint8(v4)
	v24 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 764, 8))) = v24
	base.Simd_p_v128_store(m, v8, int32(772), v5, v5__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 788, 1))) = uint8(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 796, 8))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 792, 4))) = int32(-1)
	base.Simd_p_v128_store(m, v8, int32(804), v5, v5__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 820, 1))) = uint8(v4)
	base.Simd_p_v128_store(m, v8, int32(824), v5, v5__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 837, 8))) = v24
	v45 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v8, int32(512), l1, l2, int32(8951523), v4)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		return int32(0)
	} else {
		v51 = int32(0)
		v53 = F__Z15ha_create_tableP3THDPKcS2_S2_P14HA_CREATE_INFOP34st_mysql_const_unsigned_lex_stringb(m, l0, v8, l1, l2, v8+int32(520), v51, v51)
		mBase = m.M
		v54 = m.ExcPending
		if v54 != 0 {
			return int32(0)
		} else {
			m.G0 = v8 + int32(848)
			return base.B2i32(v53 != int32(0))
		}
	}
}
func F__Z17ddl_log_add_entryP16st_ddl_log_stateP23st_ddl_log_memory_entry(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	return
}
func F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34, v34__h uint64
	_, _ = v34, v34__h
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v90 int64
	_ = v90
	var v92 int64
	_ = v92
	var v94 int64
	_ = v94
	var v96 int64
	_ = v96
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int64
	_ = v154
	var v156 int64
	_ = v156
	var v158 int64
	_ = v158
	var v161 int64
	_ = v161
	var v163 int64
	_ = v163
	var v165 int64
	_ = v165
	var v167 int64
	_ = v167
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v248 int64
	_ = v248
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = int32(63)
	if l2 == int32(0) {
		v260 = v19
		m.G0 = v17 + int32(16)
		return v260
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
		if v22 == int32(2) {
			v260 = v19
			m.G0 = v17 + int32(16)
			return v260
		} else {
			if l1&int32(16) != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
				v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 8)))
				v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 2))) = uint16(v30)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v29
				v33 = int32(0)
				base.Simd_p_fx0(m, l5, l3)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
				v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 2))))
				v40 = int32(8)
				v45 = base.I32_extend16_s(v39<<(uint(v40)%32) | int32(base.Ui32(v39)>>(uint(v40)%32)))
				if v33 <= v45 {
					v53 = v38
					v55 = v53 - int32(30)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v55
					v57 = int32(26)
					v61 = int32(8)
					v63 = int32(16)
					v66 = int32(-16711936)
					v83 = int64(56)
					v85 = int64(65280)
					v87 = int64(40)
					v90 = int64(16711680)
					v92 = int64(24)
					v94 = int64(4278190080)
					v96 = int64(8)
					v118 = F_encryption_scheme_decrypt(m, l5+v57, v55, l3+v57, v17+v61, l2, int32(base.Ui32((v27^base.I32_rotr(v27, v63))&v66)>>(uint(v61)%32))^base.I32_rotr(v27, v61), l0, int32(base.Ui32((v28^base.I32_rotr(v28, v63))&v66)>>(uint(v61)%32))^base.I32_rotr(v28, v61), v29<<(uint(v83)%64)|v29&v85<<(uint(v87)%64)|(v29&v90<<(uint(v92)%64)|v29&v94<<(uint(v96)%64))|(int64(base.Ui64(v29)>>(uint(v96)%64))&v94|int64(base.Ui64(v29)>>(uint(v92)%64))&v90|(int64(base.Ui64(v29)>>(uint(v87)%64))&v85|int64(base.Ui64(v29)>>(uint(v83)%64)))))
					mBase = m.M
					v121 = m.ExcPending
					if v121 != 0 {
						return int32(0)
					} else {
						if v118 != 0 {
							v260 = v19
						} else {
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
							if v122 != v55 {
								v260 = v19
							} else {
								v124 = int32(0)
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
								v128 = int32(4)
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+l5-v128)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v126-v128)), 0, 4))) = v133
								v138 = base.AtomicRmwAdd32(m, int32(27668416), v124, int32(1))
								v260 = v124
							}
						}
						m.G0 = v17 + int32(16)
						return v260
					}
				} else {
					v51 = v45 & int32(32767) << (uint(int32(8)) % 32)
					if base.Ui32(v38) <= base.Ui32(v51) {
						v260 = v19
						m.G0 = v17 + int32(16)
						return v260
					} else {
						v53 = v51
						v55 = v53 - int32(30)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v55
						v57 = int32(26)
						v61 = int32(8)
						v63 = int32(16)
						v66 = int32(-16711936)
						v83 = int64(56)
						v85 = int64(65280)
						v87 = int64(40)
						v90 = int64(16711680)
						v92 = int64(24)
						v94 = int64(4278190080)
						v96 = int64(8)
						v118 = F_encryption_scheme_decrypt(m, l5+v57, v55, l3+v57, v17+v61, l2, int32(base.Ui32((v27^base.I32_rotr(v27, v63))&v66)>>(uint(v61)%32))^base.I32_rotr(v27, v61), l0, int32(base.Ui32((v28^base.I32_rotr(v28, v63))&v66)>>(uint(v61)%32))^base.I32_rotr(v28, v61), v29<<(uint(v83)%64)|v29&v85<<(uint(v87)%64)|(v29&v90<<(uint(v92)%64)|v29&v94<<(uint(v96)%64))|(int64(base.Ui64(v29)>>(uint(v96)%64))&v94|int64(base.Ui64(v29)>>(uint(v92)%64))&v90|(int64(base.Ui64(v29)>>(uint(v87)%64))&v85|int64(base.Ui64(v29)>>(uint(v83)%64)))))
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return int32(0)
						} else {
							if v118 != 0 {
								v260 = v19
							} else {
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
								if v122 != v55 {
									v260 = v19
								} else {
									v124 = int32(0)
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
									v128 = int32(4)
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+l5-v128)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v126-v128)), 0, 4))) = v133
									v138 = base.AtomicRmwAdd32(m, int32(27668416), v124, int32(1))
									v260 = v124
								}
							}
							m.G0 = v17 + int32(16)
							return v260
						}
					}
				}
			} else {
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 26, 4)))
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
				v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 34, 4)))
				v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 8)))
				v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 2))))
				if v145 == int32(6546) {
					v148 = int32(42)
				} else {
					v148 = int32(38)
				}
				if v148 != 0 {
					base.MemoryCopy(m, l3, l5, v148)
				} else {
				}
				v151 = int32(8)
				v152 = l4 - v148 - v151
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v152
				v154 = int64(56)
				v156 = int64(65280)
				v158 = int64(40)
				v161 = int64(16711680)
				v163 = int64(24)
				v165 = int64(4278190080)
				v167 = int64(8)
				v189 = int32(16)
				v192 = int32(-16711936)
				if v145 == int32(6546) {
					v223 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 38, 2))))
					v224 = int32(8)
					v232 = (v223<<(uint(v224)%32) | int32(base.Ui32(v223)>>(uint(v224)%32))) & int32(65535)
				} else {
					v232 = v152
				}
				v233 = int32(63)
				v236 = F_encryption_scheme_decrypt(m, l5+v148, v232, l3+v148, v17+int32(12), l2, int32(base.Ui32((v139^base.I32_rotr(v139, v189))&v192)>>(uint(v151)%32))^base.I32_rotr(v139, v151), int32(base.Ui32((v141^base.I32_rotr(v141, v189))&v192)>>(uint(v151)%32))^base.I32_rotr(v141, v151), int32(base.Ui32((v140^base.I32_rotr(v140, v189))&v192)>>(uint(v151)%32))^base.I32_rotr(v140, v151), v142<<(uint(v154)%64)|v142&v156<<(uint(v158)%64)|(v142&v161<<(uint(v163)%64)|v142&v165<<(uint(v167)%64))|(int64(base.Ui64(v142)>>(uint(v167)%64))&v165|int64(base.Ui64(v142)>>(uint(v163)%64))&v161|(int64(base.Ui64(v142)>>(uint(v158)%64))&v156|int64(base.Ui64(v142)>>(uint(v154)%64)))))
				mBase = m.M
				v237 = m.ExcPending
				if v237 != 0 {
					return int32(0)
				} else {
					if v236 != 0 {
						v260 = v233
					} else {
						v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
						if v238 != v232 {
							v260 = v233
						} else {
							if v145 != int32(6546) {
								v243 = int32(8)
								v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+l5-v243)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+l4-v243)), 0, 8))) = v248
							} else {
							}
							v252 = int32(0)
							v253 = base.AtomicRmwAdd32(m, int32(27668416), v252, int32(1))
							v260 = v252
						}
					}
					m.G0 = v17 + int32(16)
					return v260
				}
			}
		}
	}
}
func F__Z17find_schema_tableP3THDPK25st_mysql_const_lex_stringPb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v28 int64
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v54 int64
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v4)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18623456, 0, 4)))
	if v14 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v69
L2:
	;
	v19 = int32(18623456)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v52 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v52)
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(0)
	v61 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, l0, int32(11502), int32(4), int32(8), v9)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L7
	} else {
		goto L11
	}
L5:
	;
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	v25 = int64(32)
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v23), base.I32_wrap_i64(int64(base.Ui64(v23)>>(uint(v25)%64))), base.I32_wrap_i64(v28), base.I32_wrap_i64(int64(base.Ui64(v28)>>(uint(v25)%64))), int32(0))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	if v37 == int32(0) {
		v69 = v19
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v44 = v19 + int32(44)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	if v45 != 0 {
		v19 = v44
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	if v61 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v65 = v63
	goto L14
L13:
	;
	v65 = int32(0)
	goto L14
L14:
	;
	v69 = v65
	goto L1
}
func F__Z17localtime_to_TIMEP13st_mysql_timeP2tm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v3)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = base.I32_rem_s(v7+int32(1900), int32(10000))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v13 + int32(1)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v23
	return
}
func F__Z17mysql_lock_tablesP3THDPP5TABLEjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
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
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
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
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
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
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v300 int32
	_ = v300
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v367 int32
	_ = v367
	var v370 int64
	_ = v370
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v399 int32
	_ = v399
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v432 int32
	_ = v432
	var v439 int32
	_ = v439
	v5 = int32(0)
	v15 = m.G0
	v16 = int32(16)
	v17 = v15 - v16
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20<<(uint(int32(2))%32))), 27473744, 1))))
	if l2 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v439
L2:
	;
	v367 = int32(0)
	v370 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v380 = base.I32_wrap_i64(int64(base.Ui64(v370&int64(2097152))>>(uint(int64(21))%64))) | int32(base.Ui32(l3&int32(16384))>>(uint(int32(14))%32))
	if v380 != 0 {
		goto L93
	} else {
		goto L94
	}
L3:
	;
	v34 = int32(base.Ui32(l3&int32(16))>>(uint(int32(4))%32)) | int32(base.Ui32(v23&v16)>>(uint(int32(4))%32))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4)))
	if v36 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	v331 = v320 + int32(168)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 172, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 168, 4)))
	if v333 != 0 {
		goto L86
	} else {
		goto L87
	}
L5:
	;
	if v300 == int32(0) {
		goto L2
	} else {
		goto L81
	}
L6:
	;
	v265 = l1
	v266 = l2
	v267 = v5
	goto L74
L7:
	;
	v254 = int32(0)
	F_my_error(m, int32(1556), v254, v254)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L49
	} else {
		goto L73
	}
L8:
	;
	if v34 != 0 {
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	if l3&int32(8) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L11:
	;
	v44 = l1
	v46 = v5
	v47 = l2
	goto L12
L12:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 552, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	if v56 == int32(5) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v300 = v75
	goto L5
L14:
	;
	v79 = v47 - int32(1)
	if v79 != 0 {
		v44 = v44 + int32(4)
		v46 = v75
		v47 = v79
		goto L12
	} else {
		goto L22
	}
L15:
	;
	if int32(6) < v54 {
		goto L7
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if v54 < int32(7) {
		v75 = v46
		goto L14
	} else {
		goto L20
	}
L18:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	if v62 != int32(32) {
		v75 = v46
		goto L14
	} else {
		goto L19
	}
L19:
	;
	goto L7
L20:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 476, 1))))
	if v67&int32(16) != 0 {
		v320 = v53
		goto L4
	} else {
		goto L21
	}
L21:
	;
	v75 = v46 + base.B2i32(base.Ui32(v56-int32(3)) < base.Ui32(int32(2)))
	goto L14
L22:
	;
	goto L13
L23:
	;
	v92 = l1
	v93 = v5
	v95 = l2
	goto L26
L24:
	;
	goto L25
L25:
	;
	if v34 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L26:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 552, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	if v34|base.B2i32(v103 != int32(5)) == int32(0) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v300 = v128
	goto L5
L28:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 552, 4)))
	if v130 != 0 {
		goto L36
	} else {
		goto L37
	}
L29:
	;
	if int32(6) < v101 {
		goto L7
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	if v101 < int32(7) {
		v128 = v93
		v129 = int32(1)
		goto L28
	} else {
		goto L34
	}
L32:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
	if v112 == int32(32) {
		goto L7
	} else {
		goto L33
	}
L33:
	;
	v128 = v93
	v129 = int32(1)
	goto L28
L34:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 476, 1))))
	if v119&int32(16) != 0 {
		v320 = v100
		goto L4
	} else {
		goto L35
	}
L35:
	;
	v128 = v93 + base.B2i32(base.Ui32(v103-int32(3)) < base.Ui32(int32(2)))
	v129 = int32(0)
	goto L28
L36:
	;
	v163 = v95 - int32(1)
	if v163 != 0 {
		v92 = v92 + int32(4)
		v93 = v128
		v95 = v163
		goto L26
	} else {
		goto L51
	}
L37:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v131 != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	switch v36 - int32(1) {
	case 0:
		goto L40
	case 1:
		goto L42
	case 2:
		goto L41
	default:
		goto L36
	}
L39:
	;
	F__Z23mariadb_error_read_onlyv(m)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L49
	} else {
		goto L50
	}
L40:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1700, 1))))
	if v129|int32(base.Ui32(v149&int32(2))>>(uint(int32(1))%32)) != 0 {
		goto L36
	} else {
		goto L48
	}
L41:
	;
	if int32(3) < v101 {
		goto L39
	} else {
		goto L46
	}
L42:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 1700, 1))))
	if v133&int32(2) != 0 {
		goto L36
	} else {
		goto L43
	}
L43:
	;
	if int32(3) < v101 {
		goto L39
	} else {
		goto L44
	}
L44:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4)))
	if v139 != int32(32) {
		goto L36
	} else {
		goto L45
	}
L45:
	;
	goto L39
L46:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	if v145 == int32(32) {
		goto L39
	} else {
		goto L47
	}
L47:
	;
	goto L36
L48:
	;
	goto L39
L49:
	;
	return int32(0)
L50:
	;
	v439 = int32(0)
	goto L1
L51:
	;
	goto L27
L52:
	;
	v171 = l1
	v173 = v5
	v174 = l2
	goto L55
L53:
	;
	goto L54
L54:
	;
	v212 = l1
	v213 = l2
	v214 = v5
	goto L66
L55:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 552, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	if v183 == int32(5) {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	v300 = v202
	goto L5
L57:
	;
	v206 = v174 - int32(1)
	if v206 != 0 {
		v171 = v171 + int32(4)
		v173 = v202
		v174 = v206
		goto L55
	} else {
		goto L65
	}
L58:
	;
	if int32(6) < v181 {
		goto L7
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	if v181 < int32(7) {
		v202 = v173
		goto L57
	} else {
		goto L63
	}
L61:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 4)))
	if v189 != int32(32) {
		v202 = v173
		goto L57
	} else {
		goto L62
	}
L62:
	;
	goto L7
L63:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 476, 1))))
	if v194&int32(16) != 0 {
		v320 = v180
		goto L4
	} else {
		goto L64
	}
L64:
	;
	v202 = v173 + base.B2i32(base.Ui32(v183-int32(3)) < base.Ui32(int32(2)))
	goto L57
L65:
	;
	goto L56
L66:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 552, 4)))
	if int32(7) <= v222 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v300 = v235
	goto L5
L68:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 476, 1))))
	if v225&int32(16) != 0 {
		v320 = v221
		goto L4
	} else {
		goto L71
	}
L69:
	;
	v235 = v214
	goto L70
L70:
	;
	v239 = v213 - int32(1)
	if v239 != 0 {
		v212 = v212 + int32(4)
		v213 = v239
		v214 = v235
		goto L66
	} else {
		goto L72
	}
L71:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	v235 = v214 + base.B2i32(base.Ui32(v229-int32(3)) < base.Ui32(int32(2)))
	goto L70
L72:
	;
	goto L67
L73:
	;
	v439 = v254
	goto L1
L74:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 552, 4)))
	if int32(7) <= v275 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v300 = v288
	goto L5
L76:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 476, 1))))
	if v278&int32(16) != 0 {
		v320 = v274
		goto L4
	} else {
		goto L79
	}
L77:
	;
	v288 = v267
	goto L78
L78:
	;
	v292 = v266 - int32(1)
	if v292 != 0 {
		v265 = v265 + int32(4)
		v266 = v292
		v267 = v288
		goto L74
	} else {
		goto L80
	}
L79:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
	v288 = v267 + base.B2i32(base.Ui32(v282-int32(3)) < base.Ui32(int32(2)))
	goto L78
L80:
	;
	goto L75
L81:
	;
	if base.Ui32(l2) <= base.Ui32(v300) {
		goto L2
	} else {
		goto L82
	}
L82:
	;
	v310 = int32(0)
	F_my_error(m, int32(1428), v310, v310)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L49
	} else {
		goto L83
	}
L83:
	;
	v439 = v310
	goto L1
L84:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v346
	v348 = int32(0)
	F_my_error(m, int32(1036), v348, v17)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L49
	} else {
		goto L92
	}
L85:
	;
	v343 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332+v341)), 0, 1))) = uint8(v343)
	goto L84
L86:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 176, 4)))
	if base.Ui32(v332) < base.Ui32(v334) {
		v341 = v333
		goto L85
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v338 = F__ZN13Binary_string11realloc_rawEm(m, v331, v332+int32(1))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L49
	} else {
		goto L90
	}
L89:
	;
	goto L88
L90:
	;
	if v338 != 0 {
		goto L84
	} else {
		goto L91
	}
L91:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	v341 = v340
	goto L85
L92:
	;
	v439 = v348
	goto L1
L93:
	;
	v381 = int32(1)
	goto L95
L94:
	;
	v381 = int32(3)
	goto L95
L95:
	;
	v382 = F__Z13get_lock_dataP3THDPP5TABLEjj(m, l0, l1, l2, v381)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L49
	} else {
		goto L96
	}
L96:
	;
	if v382 == int32(0) {
		v439 = v367
		goto L1
	} else {
		goto L97
	}
L97:
	;
	v386 = F__Z17mysql_lock_tablesP3THDP13st_mysql_lockj(m, l0, v382, l3)
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L49
	} else {
		goto L98
	}
L98:
	;
	if v386 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v439 = v382
	goto L1
L100:
	;
	goto L101
L101:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 12, 4)))
	if v390 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 4, 4)))
	v399 = v391
	goto L105
L103:
	;
	goto L104
L104:
	;
	if v380 == int32(0) {
		v439 = v367
		goto L1
	} else {
		goto L108
	}
L105:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 32, 4))) = int32(0)
	v413 = v399 + int32(4)
	if base.Ui32(v413) < base.Ui32(v391+v390<<(uint(int32(2))%32)) {
		v399 = v413
		goto L105
	} else {
		goto L107
	}
L106:
	;
	goto L104
L107:
	;
	goto L106
L108:
	;
	F_my_free(m, v382)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L49
	} else {
		goto L109
	}
L109:
	;
	v439 = v367
	goto L1
}
func F__Z17opt_find_all_colsmP12dict_index_tP12ut_list_baseI10sym_node_tMS2_12ut_list_nodeIS2_EEP6plan_tPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v208 int32
	_ = v208
	var v219 int32
	_ = v219
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v362 int32
	_ = v362
	var v373 int32
	_ = v373
	var v386 int32
	_ = v386
	var v404 int32
	_ = v404
	if l4 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8569518), int32(8702247), int32(943))
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L10
	} else {
		goto L133
	}
L2:
	;
	return
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	switch v11 - int32(16) {
	case 0:
		goto L4
	default:
		goto L5
	case 2:
		goto L6
	}
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 68, 4)))
	if v35 != int32(96) {
		goto L2
	} else {
		goto L14
	}
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8758600), int32(8702247), int32(891))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L10
	} else {
		goto L13
	}
L6:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 44, 4)))
	if v14 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v21 = v14
	goto L8
L8:
	;
	F__Z17opt_find_all_colsmP12dict_index_tP12ut_list_baseI10sym_node_tMS2_12ut_list_nodeIS2_EEP6plan_tPv(m, l0, l1, l2, l3, v21)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L2
L10:
	;
	return
L11:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(8))), 0, 4)))
	if v29 != 0 {
		v21 = v29
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L14:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 80, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v38 != v39 {
		goto L2
	} else {
		goto L15
	}
L15:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v41 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
	v48 = v41
	goto L19
L17:
	;
	goto L18
L18:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v66 = l4 + v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4))) = int32(0)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v69
	if v69 != 0 {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 84, 4)))
	if v42 == v51 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L18
L21:
	;
	if l4 == v48 {
		goto L2
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 48, 4)))
	if v56 != 0 {
		v48 = v56
		goto L19
	} else {
		goto L25
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 36, 4))) = v48
	return
L25:
	;
	goto L20
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v65)), 4, 4))) = l4
	goto L28
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = l4
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v74 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = l4
	goto L31
L30:
	;
	goto L31
L31:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v78 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 52, 4))) = l0
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 92, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
	goto L34
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 56, 4))) = v232
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v234&int32(64) != 0 {
		goto L2
	} else {
		goto L80
	}
L34:
	;
	goto L35
L35:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 4)))
	goto L38
L36:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 24, 1))))
	if v103&int32(64) != 0 {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	goto L39
L39:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 52, 4)))
	v101 = v98 + v85*int32(20)
	goto L36
L40:
	;
	v232 = v219
	goto L32
L41:
	;
	v106 = int32(-1)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 28, 4)))
	v111 = int32(base.Ui32(v107)>>(uint(int32(20))%32)) & int32(1023)
	if v111 == int32(0) {
		v219 = v106
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(32))), 0, 4)))
	v139 = v137 & int32(1023)
	if v139 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L44:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 4)))
	v116 = int32(0)
	v119 = v114
	goto L45
L45:
	;
	v125 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(8))), 0, 2))))
	if v125&int32(4095) != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v219 = v106
	goto L40
L47:
	;
	v133 = v116 + int32(1)
	if v111 != v133 {
		v116 = v133
		v119 = v119 + int32(12)
		goto L45
	} else {
		goto L50
	}
L48:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	if v128 != v101 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v232 = v116
	goto L32
L50:
	;
	goto L46
L51:
	;
	v219 = int32(-1)
	goto L40
L52:
	;
	goto L54
L54:
	;
	goto L55
L55:
	;
	goto L64
L64:
	;
	goto L65
L65:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 4)))
	v190 = int32(0)
	v192 = v187
	goto L73
L73:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	if v196 == v101 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L51
L75:
	;
	v200 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(8))), 0, 2))))
	if v200&int32(4095) == int32(0) {
		v219 = v190
		goto L40
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v208 = v190 + int32(1)
	if v139 != v208 {
		v190 = v208
		v192 = v192 + int32(12)
		goto L73
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	goto L74
L80:
	;
	if l3 == int32(0) {
		goto L1
	} else {
		goto L81
	}
L81:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
	goto L84
L82:
	;
	if v386 == int32(-1) {
		goto L130
	} else {
		goto L131
	}
L84:
	;
	goto L85
L85:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	goto L88
L86:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v257&int32(64) != 0 {
		goto L91
	} else {
		goto L92
	}
L88:
	;
	goto L89
L89:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 52, 4)))
	v255 = v252 + v239*int32(20)
	goto L86
L90:
	;
	v386 = v373
	goto L82
L91:
	;
	v260 = int32(-1)
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v265 = int32(base.Ui32(v261)>>(uint(int32(20))%32)) & int32(1023)
	if v265 == int32(0) {
		v373 = v260
		goto L90
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
	v293 = v291 & int32(1023)
	if v293 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L94:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v270 = int32(0)
	v273 = v268
	goto L95
L95:
	;
	v279 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273+int32(8))), 0, 2))))
	if v279&int32(4095) != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v373 = v260
	goto L90
L97:
	;
	v287 = v270 + int32(1)
	if v265 != v287 {
		v270 = v287
		v273 = v273 + int32(12)
		goto L95
	} else {
		goto L100
	}
L98:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	if v282 != v255 {
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v386 = v270
	goto L82
L100:
	;
	goto L96
L101:
	;
	v373 = int32(-1)
	goto L90
L102:
	;
	goto L104
L104:
	;
	goto L105
L105:
	;
	goto L114
L114:
	;
	goto L115
L115:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v344 = int32(0)
	v346 = v341
	goto L123
L123:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4)))
	if v350 == v255 {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	goto L101
L125:
	;
	v354 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(8))), 0, 2))))
	if v354&int32(4095) == int32(0) {
		v373 = v344
		goto L90
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v362 = v344 + int32(1)
	if v293 != v362 {
		v344 = v362
		v346 = v346 + int32(12)
		goto L123
	} else {
		goto L129
	}
L128:
	;
	goto L127
L129:
	;
	goto L124
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 212, 4))) = int32(1)
	goto L132
L131:
	;
	goto L132
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 60, 4))) = v386
	goto L2
L133:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z17page_rec_next_getILb1EEPKhS1_S1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	v3 = int32(0)
	v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(2))), 0, 2))))
	if v7 == v3 {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
		v16 = int32(8)
		v24 = (v13 - int32(1)) & (l1 + (v7<<(uint(v16)%32)|int32(base.Ui32(v7)>>(uint(v16)%32)))&int32(65535))
		if base.Ui32(int32(112)) <= base.Ui32(v24) {
			v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 2))))
			v32 = int32(8)
			if base.Ui32(v24) <= base.Ui32((v31<<(uint(v32)%32)|int32(base.Ui32(v31)>>(uint(v32)%32)))&int32(65535)) {
				v40 = l0 + v24
			} else {
				v40 = int32(0)
			}
			v42 = v40
		} else {
			v42 = v3
		}
		return v42
	}
}
func F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	if l0 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 12, 4)))
	if base.Ui32(v123) <= base.Ui32(v122) {
		goto L30
	} else {
		goto L31
	}
L2:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(24))), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(36))), 0, 4)))
	v86 = v84 + int32(16)
	if base.Ui32(v81) < base.Ui32(v86) {
		goto L24
	} else {
		goto L25
	}
L3:
	;
	if v67 != 0 {
		v119 = v67
		goto L1
	} else {
		goto L23
	}
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 12, 0, 4)))
	v67 = v11
	goto L3
L5:
	;
	goto L6
L6:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v12 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4)))
	if v17 == int32(0) {
		v119 = v12
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v25 = v21
	v27 = v17
	goto L9
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	if v33 == int32(0) {
		v56 = v32
		v57 = v33
		goto L12
	} else {
		goto L13
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = l2
	return
L11:
	;
	if v57-v56 != 0 {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	goto L11
L13:
	;
	if v32 != v33 {
		v56 = v32
		v57 = v33
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v37 = int32(1)
	v41 = v29 + v37
	v42 = l1 + v37
	goto L15
L15:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if v46 == int32(0) {
		v56 = v45
		v57 = v46
		goto L12
	} else {
		goto L17
	}
L16:
	;
	v56 = v45
	v57 = v46
	goto L12
L17:
	;
	v49 = int32(1)
	if v45 == v46 {
		v41 = v41 + v49
		v42 = v42 + v49
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v61 = v27 - int32(1)
	if v61 != 0 {
		v25 = v25 + v20
		v27 = v61
		goto L9
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	goto L10
L22:
	;
	v67 = v12
	goto L3
L23:
	;
	goto L2
L24:
	;
	v89 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v77, int32(16))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v96 = v78
	v97 = v84
	v98 = v86
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(36))), 0, 4))) = v98
	v102 = v96 + v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4))) = int32(12419)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 12, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4))) = int32(12420)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = int32(12421)
	v110 = int32(8)
	v112 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v102, v110, v110)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L27
	} else {
		goto L29
	}
L27:
	;
	return
L28:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(36))), 0, 4)))
	v96 = v89
	v97 = v93
	v98 = v93 + int32(16)
	goto L26
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v112
	v119 = v112
	goto L1
L30:
	;
	F__Z16ib_vector_resizeP11ib_vector_t(m, v119)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L27
	} else {
		goto L33
	}
L31:
	;
	v128 = v122
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4))) = v128 + int32(1)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 16, 4)))
	v135 = v132 + v133*v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4))) = l2
	return
L33:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
	v128 = v127
	goto L32
}
func F__Z17thd_innodb_tmpdirP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18753592, 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18753600, 0, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32) int32)(m, l0, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		if v11 != 0 {
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
			if v13 != 0 {
				v14 = v11
			} else {
				v14 = int32(0)
			}
			v15 = v14
		} else {
			v15 = int32(0)
		}
		return v15
	}
}
func F__Z17trx_undo_add_pageP10trx_undo_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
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
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v125 int64
	_ = v125
	var v131 int64
	_ = v131
	var v134 int64
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v173 int32
	_ = v173
	var v177 int64
	_ = v177
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v205 int32
	_ = v205
	var v210 int64
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v278 int32
	_ = v278
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	goto L1
L1:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v20 = v18 + int32(4)
	v22 = int32(0)
	v26 = base.AtomicRmwCmpxchg32(m, v20, v22, v22, int32(2147483647))
	goto L5
L2:
	;
	if v26 != 0 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	goto L2
L5:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v20)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v35 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v37 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4))))
	v44 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v35|v37<<(uint(int64(32))%64), int32(2), int32(0), int32(10), l1, l2)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L11
	} else {
		goto L15
	}
L11:
	;
	return int32(0)
L12:
	;
	goto L10
L13:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L14:
	;
	goto L70
L15:
	;
	if v44 == int32(0) {
		v278 = v4
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v52 = base.AtomicLoad32_16u(m, v44, int32(30))
	if v52 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v89 = int32(1)
	v91 = F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj(m, v16+int32(12), v88, v89, v89, l1)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L11
	} else {
		goto L28
	}
L18:
	;
	v57 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	base.AtomicStore32_16(m, v44, int32(30), v57)
	goto L20
L19:
	;
	goto L20
L20:
	;
	v61 = base.AtomicLoad32_16u(m, v44, int32(178))
	if v61&int32(16) != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	goto L17
L22:
	;
	v66 = base.AtomicLoad32_16u(m, int32(18740034), int32(0))
	if v66 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v68 = base.AtomicLoad32_16u(m, v44, int32(30))
	if v68 == int32(0) {
		goto L21
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v81 = base.AtomicRmwOr32_16u(m, v44, int32(178), int32(16))
	goto L21
L26:
	;
	v73 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	if base.Ui32((v73-v68)&int32(65535)) <= base.Ui32(v66) {
		goto L21
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v91
	if v91 != 0 {
		v278 = v4
		goto L14
	} else {
		goto L29
	}
L29:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 168, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v98 = int32(1)
	v102 = F__Z28fseg_alloc_free_page_generalPhjhbP5mtr_tS1_P7dberr_t(m, v94+int32(60), v97+v98, int32(111), v98, l1, l1, l2)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L11
	} else {
		goto L30
	}
L30:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	if v104 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 84, 4)))
	if base.Ui32(v106) < base.Ui32(v104) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	if v102 == int32(0) {
		v278 = v4
		goto L14
	} else {
		goto L42
	}
L34:
	;
	goto L37
L35:
	;
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 84, 4))) = v106 - v104
	goto L33
L37:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8668937), int32(8595088), int32(487))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L11
	} else {
		goto L41
	}
L40:
	;
	goto L13
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = uint32(v125)
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v131) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v205&int32(1) == int32(0) {
		goto L61
	} else {
		goto L62
	}
L44:
	;
	v134 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v102, int32(16), 8))), uint64(v134))
	goto L43
L45:
	;
	goto L46
L46:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	v139 = v137 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v139)
	if v137&int32(3) == int32(1) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	goto L43
L48:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v145 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v153 = v150
	v154 = v145 << (uint(int32(3)) % 32)
	goto L50
L50:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	if v157 != v102 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L47
L52:
	;
	v189 = int32(8)
	v192 = v154 - v189
	if v192 != 0 {
		v153 = v153 + v189
		v154 = v192
		goto L50
	} else {
		goto L60
	}
L53:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(4))), 0, 4)))
	if v161&int32(6) == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	if v161&int32(16) != 0 {
		goto L47
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(4))), 0, 4))) = v161 | int32(16)
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v173&int32(8) != 0 {
		goto L47
	} else {
		goto L56
	}
L56:
	;
	v177 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v102, int32(16), 8)))))
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if base.Ui64(v177) < base.Ui64(int64(2)) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v185 = int32(8)
	goto L59
L58:
	;
	v185 = int32(0)
	goto L59
L59:
	;
	v186 = v178&int32(247) | v185
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v186)
	goto L43
L60:
	;
	goto L51
L61:
	;
	v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
	v211 = int32(1)
	v213 = F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm(m, l1, v210, v102, v211, v211)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L11
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 168, 4)))
	v227 = int32(512)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 2))) = uint16(v227)
	v229 = int32(0)
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 168, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 38, 2))) = uint16(v229)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 168, 4)))
	v234 = int32(14336)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 40, 2))) = uint16(v234)
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 168, 4)))
	v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 40, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 42, 2))) = uint16(v237)
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 168, 4)))
	v240 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 44, 4))) = v240
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 168, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 48, 2))) = uint16(v229)
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 50, 4))) = v240
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 168, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 54, 2))) = uint16(v229)
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v254 = v252 - int32(94)
	if v254 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v215 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))) = uint8(v215)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 516, 4))) = v213 - v217 - int32(7)
	v222 = int32(24)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))) = uint16(v222)
	goto L63
L65:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 168, 4)))
	base.MemoryFill(m, v255+int32(86), int32(0), v254)
	goto L67
L66:
	;
	goto L67
L67:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 76, 4)))
	v264 = F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m, v44, int32(70), v102, int32(44), v263, l1)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L11
	} else {
		goto L68
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v264
	if v264 != 0 {
		v278 = v229
		goto L14
	} else {
		goto L69
	}
L69:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v268 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v267 + v268
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 4))) = v271 + v268
	v278 = v102
	goto L14
L70:
	;
	goto L74
L71:
	;
	m.G0 = v16 + int32(16)
	return v278
L73:
	;
	goto L71
L74:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v292 = int32(1)
	v296 = v291 & int32(2147483647)
	if v296 != v292 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if v303 != 0 {
		goto L83
	} else {
		goto L84
	}
L76:
	;
	v299 = v291 - v292
	goto L78
L77:
	;
	v299 = int32(0)
	goto L78
L78:
	;
	if v296 != int32(2147483647) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v303 = v299
	goto L81
L80:
	;
	v303 = int32(0)
	goto L81
L81:
	;
	v305 = base.AtomicRmwCmpxchg32(m, v20, int32(0), v291, v303)
	if v305 != v291 {
		goto L74
	} else {
		goto L82
	}
L82:
	;
	goto L75
L83:
	;
	goto L73
L84:
	;
	v307 = int32(0)
	if base.B2i32(v290 == v307)&base.B2i32(v307 <= v291) != 0 {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	F___wasilibc_futex_wake_wasix(m, v20, v296)
	mBase = m.M
	goto L83
}
