package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL15cmp_table_namesPKvS0_(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522008, 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18521900), v5, v6, v8, v9, int32(0))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		return v14
	}
}
func F__ZL15emb_list_fieldsP8st_mysql(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	v4 = F__ZL21emb_read_query_resultP8st_mysql(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			v29 = int32(0)
			return v29
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4))) = int32(0)
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 692, 4))) = v12
			base.Simd_p_fx746(m, v9, l0)
			F_my_free(m, v9)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = int32(0)
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4)))
				v29 = v26
				return v29
			}
		}
	}
}
func F__ZL15i_s_cmpmem_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZL19i_s_cmpmem_fill_lowP3THDP10TABLE_LISTP4Itemm(m, l0, l1, int32(0))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZL15pack_expressionP6StringP19Virtual_column_infoj19enum_vcol_info_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	v3 = l2
	v4 = l3
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v16 = l0 + int32(4)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v19 = v17 + v18
	v22 = F__ZN13Binary_string11realloc_rawEm(m, v16, v19+int32(7))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		if v22 != 0 {
			v99 = int32(1)
			m.G0 = v12 + int32(16)
			return v99
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v30 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+(v19+int32(6)))), 0, 1))) = uint8(v30)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v32 + int32(1)
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v36)), 0, 1))) = uint8(v4)
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v40)), 0, 2))) = uint16(v3)
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v44 = int32(2)
			v45 = v43 + v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v45
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v45)), 0, 2))) = uint16(v30)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v53 = v51 + v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v53
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v51 + int32(3)
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v53)), 0, 1))) = uint8(v55)
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			if v62 == v30 {
			} else {
				if v62 == int32(0) {
				} else {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					base.MemoryCopy(m, v67+v68, v70, v62)
				}
			}
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v73 = v72 + v62
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v73
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v75, l0, int32(41625), int32(0))
			mBase = m.M
			v79 = m.ExcPending
			if v79 != 0 {
				return int32(0)
			} else {
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v81 = v80 - v73
				if base.Ui32(int32(65536)) <= base.Ui32(v81) {
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4<<(uint(int32(2))%32))), 16845456, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v86
					F_my_error(m, int32(4026), int32(0), v12)
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						return int32(0)
					} else {
						v99 = int32(1)
						m.G0 = v12 + int32(16)
						return v99
					}
				} else {
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v45)), 0, 2))) = uint16(v81)
					v99 = int32(0)
					m.G0 = v12 + int32(16)
					return v99
				}
			}
		}
	}
}
func F__ZL15uncompress_zlibP6StringPKhjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v44 int64
	_ = v44
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v53 int64
	_ = v53
	var v57 int64
	_ = v57
	var v61 int64
	_ = v61
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v79 int64
	_ = v79
	var v89 int64
	_ = v89
	var v100 int64
	_ = v100
	var v112 int64
	_ = v112
	var v121 int64
	_ = v121
	var v129 int64
	_ = v129
	var v135 int64
	_ = v135
	var v143 int64
	_ = v143
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int64
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v214 int32
	_ = v214
	v11 = m.G0
	v13 = v11 + int32(-64)
	m.G0 = v13
	v15 = int32(1)
	v17 = l2 - v15
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v20 = v18 & int32(7)
	if base.Ui32(v17) < base.Ui32(v20) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 - int32(-64)
	return v214
L2:
	;
	v23 = int32(0)
	F_my_error(m, int32(1259), v23, v23)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v29 = int32(1)
	v30 = l1 + v29
	switch v20 - v29 {
	case 0:
		goto L16
	case 1:
		goto L15
	case 2:
		goto L14
	case 3:
		goto L13
	case 4:
		goto L12
	case 5:
		goto L11
	case 6:
		goto L10
	default:
		v152 = int64(0)
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	v214 = v15
	goto L1
L7:
	;
	v214 = int32(1)
	goto L1
L8:
	;
	v153 = base.I32_wrap_i64(v152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v153
	v156 = l0 + int32(4)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v157 != 0 {
		goto L19
	} else {
		goto L20
	}
L9:
	;
	if base.Ui64(v143) <= base.Ui64(base.I64_extend_i32_u(l3)) {
		v152 = v143
		goto L8
	} else {
		goto L17
	}
L10:
	;
	v112 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 4))))
	v121 = int64(16)
	v129 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 2))))
	v135 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))))
	v143 = v112<<(uint(int64(48))%64)&int64(71776119061217280) | (v112<<(uint(int64(32))%64)&int64(280375465082880) | v112<<(uint(v121)%64)&int64(1095216660480)) | (v112&int64(4278190080) | v129<<(uint(v121)%64)&int64(16711680) | (v135 | v129&int64(65280)))
	goto L9
L11:
	;
	v79 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 4))))
	v89 = int64(8)
	v100 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(5))), 0, 2))))
	v143 = v79<<(uint(int64(40))%64)&int64(280375465082880) | v79<<(uint(int64(24))%64)&int64(1095216660480) | (v79<<(uint(v89)%64)&int64(4278190080) | int64(base.Ui64(v79)>>(uint(v89)%64))&int64(16711680) | (v100<<(uint(v89)%64)&int64(65280) | int64(base.Ui64(v100<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	goto L9
L12:
	;
	v61 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(2))), 0, 4)))
	v72 = int32(8)
	v143 = v61<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v66^base.I32_rotr(v66, int32(16)))&int32(-16711936))>>(uint(v72)%32))^base.I32_rotr(v66, v72))
	goto L9
L13:
	;
	v48 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	v49 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	v53 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v57 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v143 = v48 | v49<<(uint(int64(8))%64) | v53<<(uint(int64(16))%64) | v57<<(uint(int64(24))%64)
	goto L9
L14:
	;
	v39 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	v40 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v44 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v143 = v39 | v40<<(uint(int64(8))%64) | v44<<(uint(int64(16))%64)
	goto L9
L15:
	;
	v34 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v35 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v143 = v34 | v35<<(uint(int64(8))%64)
	goto L9
L16:
	;
	v33 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v143 = v33
	goto L9
L17:
	;
	v147 = int32(0)
	F_my_error(m, int32(1259), v147, v147)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	goto L7
L19:
	;
	v160 = base.B2i32(base.Ui32(v153) <= base.Ui32(v157))
	goto L21
L20:
	;
	v160 = int32(0)
	goto L21
L21:
	;
	if v160 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v164 = F__ZN13Binary_string10real_allocEm(m, v156, v153)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L5
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 8))) = int64(0)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v171
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v17 - v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v20 + v30
	if v18&int32(8) != 0 {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	if v164 != 0 {
		v214 = int32(1)
		goto L1
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v202 = int32(0)
	F_my_error(m, int32(1259), v202, v202)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L5
	} else {
		goto L37
	}
L28:
	;
	v183 = int32(-15)
	goto L30
L29:
	;
	v183 = int32(15)
	goto L30
L30:
	;
	v184 = F_inflateInit2_(m, v11+int32(-56), v183)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L5
	} else {
		goto L31
	}
L31:
	;
	if v184 != 0 {
		goto L27
	} else {
		goto L32
	}
L32:
	;
	v189 = F_inflate(m, v11+int32(-56), int32(4))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L5
	} else {
		goto L33
	}
L33:
	;
	v193 = F_inflateEnd(m, v11+int32(-56))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L5
	} else {
		goto L34
	}
L34:
	;
	if v193 != 0 {
		goto L27
	} else {
		goto L35
	}
L35:
	;
	if v189 != int32(1) {
		goto L27
	} else {
		goto L36
	}
L36:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v197
	v214 = int32(0)
	goto L1
L37:
	;
	goto L7
}
