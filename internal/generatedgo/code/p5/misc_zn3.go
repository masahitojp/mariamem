package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN31Multidelete_prelocking_strategy10handle_endEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if v7 != 0 {
		v36 = int32(0)
		return v36
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
		v11 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v11)
		v15 = F__Z20mysql_handle_derivedP3LEXj(m, v8, v11)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v15 != 0 {
				v36 = v11
				return v36
			} else {
				v20 = F__Z20mysql_handle_derivedP3LEXj(m, v8, int32(16))
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					if v20 != 0 {
						v36 = v11
						return v36
					} else {
						v23 = F__Z20mysql_handle_derivedP3LEXj(m, v8, int32(2))
						mBase = m.M
						v24 = m.ExcPending
						if v24 != 0 {
							return int32(0)
						} else {
							if v23 != 0 {
								v36 = v11
								return v36
							} else {
								v33 = F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb(m, l1, v10+int32(44), v10+int32(232), v9, v10+int32(280), int32(0), int32(1))
								mBase = m.M
								v34 = m.ExcPending
								if v34 != 0 {
									return int32(0)
								} else {
									v36 = v33
									return v36
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN33Create_func_regexp_replace_oracle12create_3_argEP3THDP4ItemS3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(256))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = F__ZN24Item_func_regexp_replaceC2EP3THDP4ItemS3_S3_(m, v9, l1, l2, l3, l4)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16355156)
				return v9
			}
		} else {
			return v9
		}
	}
}
func F__ZN33Item_nodeset_func_attributebyname10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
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
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4))) = v12 + v14
	v18 = base.I32_div_s(v14, int32(24))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, v21, l1, l0+int32(128))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v30 + v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(0)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	if base.Ui32(v37) < base.Ui32(v38) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v45 = v38
	v47 = v40
	v48 = v37
	goto L6
L4:
	;
	goto L5
L5:
	;
	return int32(0)
L6:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v53 = v51 + int32(1)
	if base.Ui32(v53) < base.Ui32(v47) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v56 = int32(24)
	v58 = v55 + v53*v56
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v61 = v51 * v56
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v63 = v61 + v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	if base.Ui32(v59) <= base.Ui32(v64) {
		v184 = v47
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v193 = v45
	v195 = v47
	goto L10
L10:
	;
	v200 = v48 + int32(12)
	if base.Ui32(v200) < base.Ui32(v193) {
		v45 = v193
		v47 = v195
		v48 = v200
		goto L6
	} else {
		goto L43
	}
L11:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	v193 = v188
	v195 = v184
	goto L10
L12:
	;
	v70 = v53
	v72 = v58
	v73 = v61 + int32(48)
	v77 = int32(0)
	goto L13
L13:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if v79 != v80 {
		v163 = v77
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v184 = v166
	goto L11
L15:
	;
	v165 = v70 + int32(1)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	if base.Ui32(v166) <= base.Ui32(v165) {
		v184 = v166
		goto L11
	} else {
		goto L41
	}
L16:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	if v82 != int32(1) {
		v163 = v77
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 4)))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	if v86 != int32(42) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4)))
	if v89 != v90-v91 {
		v163 = v77
		goto L15
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v127 = v125 + int32(12)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v128) <= base.Ui32(v127) {
		goto L33
	} else {
		goto L34
	}
L21:
	;
	v94 = int32(0)
	if v89 == v94 {
		v118 = v94
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v118 != 0 {
		v163 = v77
		goto L15
	} else {
		goto L31
	}
L23:
	;
	goto L22
L24:
	;
	v99 = v85
	v100 = v91
	v101 = v89
	goto L25
L25:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	if v105 == v106 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v118 = v105 - v106
	goto L23
L27:
	;
	v108 = int32(1)
	v113 = v101 - v108
	if v113 != 0 {
		v99 = v99 + v108
		v100 = v100 + v108
		v101 = v113
		goto L25
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	goto L26
L30:
	;
	v118 = v94
	goto L23
L31:
	;
	goto L20
L32:
	;
	v163 = v77 + int32(1)
	goto L15
L33:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v130) <= base.Ui32(int32(4095)) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v145 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+v127)), 0, 1))) = uint8(v145)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v149 = v147 + v148
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4))) = v145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = v70
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v154 + int32(12)
	goto L32
L36:
	;
	v136 = v130<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v136
	v138 = v136
	goto L38
L37:
	;
	v138 = v130
	goto L38
L38:
	;
	v140 = F__ZN13Binary_string11realloc_rawEm(m, l2, v127+v138)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L1
	} else {
		goto L39
	}
L39:
	;
	if v140 != 0 {
		goto L32
	} else {
		goto L40
	}
L40:
	;
	goto L35
L41:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v169 = int32(24)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v168)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	if base.Ui32(v176) < base.Ui32(v175) {
		v70 = v165
		v72 = v168 + v165*v169
		v73 = v73 + v169
		v77 = v163
		goto L13
	} else {
		goto L42
	}
L42:
	;
	goto L14
L43:
	;
	goto L7
}
func F__ZN34Create_func_concat_operator_oracle13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l3 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if int32(0) < v9 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v23 = F_alloc_root(m, v21, int32(152))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v23 == int32(0) {
					v48 = int32(0)
					m.G0 = v7 + int32(16)
					return v48
				} else {
					v34 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, v23, l1, l3)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 128, 4))) = int32(18521900)
						v38 = int32(39)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 2))) = uint16(v38)
						v40, v40__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v34, int32(132), v40, v40__h)
						v43 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 2))) = uint16(v43)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(16538936)
						v48 = v34
						m.G0 = v7 + int32(16)
						return v48
					}
				}
			}
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v12
			v14 = int32(0)
			F_my_error(m, int32(1582), v14, v7)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v48 = v14
				m.G0 = v7 + int32(16)
				return v48
			}
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v12
		v14 = int32(0)
		F_my_error(m, int32(1582), v14, v7)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v48 = v14
			m.G0 = v7 + int32(16)
			return v48
		}
	}
}
func F__ZN35Handle_old_incorrect_sql_modes_hook22process_unknown_stringERPKcPhP11st_mem_rootS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v25 int64
	_ = v25
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(l4) <= base.Ui32(v13+int32(14)) {
		v63 = v6
		m.G0 = v11 + int32(16)
		return v63
	} else {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 13, 1))))
		if v17 != int32(61) {
			v63 = v6
			m.G0 = v11 + int32(16)
			return v63
		} else {
			v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
			v25 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(8))), 0, 1))))
			if v20^int64(7306087011044847987)|(v25^int64(115)) != int64(0) {
				v63 = v6
				m.G0 = v11 + int32(16)
				return v63
			} else {
				v31 = m.G1
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(372))), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v35 + int32(14)
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 2516, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1820, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(8744440)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v42
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v34, int32(0), int32(1455), v41, v11)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return int32(0)
				} else {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v56 = F__Z24get_file_options_ulllistRPKcS0_S0_PhP11File_optionP11st_mem_root(m, v11+int32(12), l4, v54, l2, int32(18631336), l3)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						if v56 != 0 {
							v63 = v56
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v58 - int32(1)
							v63 = v56
						}
						m.G0 = v11 + int32(16)
						return v63
					}
				}
			}
		}
	}
}
func F__ZN36Sql_cmd_alter_table_repair_partition7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4280, 4))) = v5 | int32(64)
	v9 = F__ZN20Sql_cmd_repair_table7executeEP3THD(m, l0, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F__ZN37Sql_cmd_alter_table_analyze_partition7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4280, 4))) = v5 | int32(64)
	v9 = F__ZN21Sql_cmd_analyze_table7executeEP3THD(m, l0, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F__ZN38Item_splocal_assoc_array_element_field10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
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
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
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
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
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
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v12
	v16 = F__ZN3THD12get_variableERK16sp_rcontext_addr(m, l1, v10+int32(8))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 152, 4)))
		if v20 != 0 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			if v21 == int32(16886100) {
				v25 = v20
			} else {
				v25 = int32(0)
			}
		} else {
			v25 = int32(0)
		}
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 1))))
		if v27&int32(4) == int32(0) {
			v33 = l0 + int32(144)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 44, 4)))
			v36 = m.T0[v35].(func(*base.Module, int32, int32, int32) int32)(m, v26, l1, v33)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				if v36 != 0 {
					v118 = int32(1)
					m.G0 = v10 + int32(16)
					return v118
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
					v40 = v39
					v42 = int32(1)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 492, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
					v47 = F__ZN24Type_handler_assoc_array26check_subscript_expressionEPK12Type_handlerP4Item(m, v46, v40)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						if v47 != 0 {
							v118 = v42
							m.G0 = v10 + int32(16)
							return v118
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
							v52 = F__ZNK12Item_splocal12get_variableEP11sp_rcontext(m, l0, v51)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								v57 = F___dynamic_cast(m, v52, int32(16280060), int32(16774084), int32(-2))
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 28, 4)))
									v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v57)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return int32(0)
									} else {
										v65 = F__ZNK29Item_splocal_assoc_array_base17is_element_existsEP3THDPK15Field_compositeRK25st_mysql_const_lex_string(m, l0+int32(140), l1, v61, l0+int32(84))
										mBase = m.M
										v66 = m.ExcPending
										if v66 != 0 {
											return int32(0)
										} else {
											if v65 == int32(0) {
												v118 = v42
												m.G0 = v10 + int32(16)
												return v118
											} else {
												v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
												v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 624, 4)))
												v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v61)
												mBase = m.M
												v72 = m.ExcPending
												if v72 != 0 {
													return int32(0)
												} else {
													v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
													v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 4)))
													v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v71)
													mBase = m.M
													v76 = m.ExcPending
													if v76 != 0 {
														return int32(0)
													} else {
														v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
														v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 152, 4)))
														v79 = m.T0[v78].(func(*base.Module, int32) int32)(m, v75)
														mBase = m.M
														v80 = m.ExcPending
														if v80 != 0 {
															return int32(0)
														} else {
															if v79 != 0 {
																v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
																v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 712, 4)))
																v83 = m.T0[v82].(func(*base.Module, int32) int32)(m, v71)
																mBase = m.M
																v84 = m.ExcPending
																if v84 != 0 {
																	return int32(0)
																} else {
																	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
																	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 768, 4)))
																	v91 = m.T0[v90].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v79, l1, v83, l0+int32(128), l0+int32(136))
																	mBase = m.M
																	v92 = m.ExcPending
																	if v92 != 0 {
																		return int32(0)
																	} else {
																		if v91 == int32(0) {
																			v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
																			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
																			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 688, 4)))
																			v106 = m.T0[v105].(func(*base.Module, int32, int32) int32)(m, v71, v103)
																			mBase = m.M
																			v107 = m.ExcPending
																			if v107 != 0 {
																				return int32(0)
																			} else {
																				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
																				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 92, 4)))
																				v110 = m.T0[v109].(func(*base.Module, int32) int32)(m, v106)
																				mBase = m.M
																				v111 = m.ExcPending
																				if v111 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v110
																					v113 = F__ZN16Item_sp_variable20fix_fields_from_itemEP3THDPP4ItemPKS2_(m, l0, l1, v106)
																					mBase = m.M
																					v114 = m.ExcPending
																					if v114 != 0 {
																						return int32(0)
																					} else {
																						v118 = v113
																						m.G0 = v10 + int32(16)
																						return v118
																					}
																				}
																			}
																		} else {
																			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
																			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v96
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v95
																			F_my_error(m, int32(1054), int32(0), v10)
																			mBase = m.M
																			v102 = m.ExcPending
																			if v102 != 0 {
																				return int32(0)
																			} else {
																				v118 = v42
																				m.G0 = v10 + int32(16)
																				return v118
																			}
																		}
																	}
																}
															} else {
																v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
																v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v96
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v95
																F_my_error(m, int32(1054), int32(0), v10)
																mBase = m.M
																v102 = m.ExcPending
																if v102 != 0 {
																	return int32(0)
																} else {
																	v118 = v42
																	m.G0 = v10 + int32(16)
																	return v118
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
			v40 = v26
			v42 = int32(1)
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 492, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
			v47 = F__ZN24Type_handler_assoc_array26check_subscript_expressionEPK12Type_handlerP4Item(m, v46, v40)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int32(0)
			} else {
				if v47 != 0 {
					v118 = v42
					m.G0 = v10 + int32(16)
					return v118
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
					v52 = F__ZNK12Item_splocal12get_variableEP11sp_rcontext(m, l0, v51)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						v57 = F___dynamic_cast(m, v52, int32(16280060), int32(16774084), int32(-2))
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							return int32(0)
						} else {
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 28, 4)))
							v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v57)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								v65 = F__ZNK29Item_splocal_assoc_array_base17is_element_existsEP3THDPK15Field_compositeRK25st_mysql_const_lex_string(m, l0+int32(140), l1, v61, l0+int32(84))
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									if v65 == int32(0) {
										v118 = v42
										m.G0 = v10 + int32(16)
										return v118
									} else {
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 624, 4)))
										v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v61)
										mBase = m.M
										v72 = m.ExcPending
										if v72 != 0 {
											return int32(0)
										} else {
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 4)))
											v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v71)
											mBase = m.M
											v76 = m.ExcPending
											if v76 != 0 {
												return int32(0)
											} else {
												v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
												v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 152, 4)))
												v79 = m.T0[v78].(func(*base.Module, int32) int32)(m, v75)
												mBase = m.M
												v80 = m.ExcPending
												if v80 != 0 {
													return int32(0)
												} else {
													if v79 != 0 {
														v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
														v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 712, 4)))
														v83 = m.T0[v82].(func(*base.Module, int32) int32)(m, v71)
														mBase = m.M
														v84 = m.ExcPending
														if v84 != 0 {
															return int32(0)
														} else {
															v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
															v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 768, 4)))
															v91 = m.T0[v90].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v79, l1, v83, l0+int32(128), l0+int32(136))
															mBase = m.M
															v92 = m.ExcPending
															if v92 != 0 {
																return int32(0)
															} else {
																if v91 == int32(0) {
																	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
																	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
																	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 688, 4)))
																	v106 = m.T0[v105].(func(*base.Module, int32, int32) int32)(m, v71, v103)
																	mBase = m.M
																	v107 = m.ExcPending
																	if v107 != 0 {
																		return int32(0)
																	} else {
																		v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
																		v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 92, 4)))
																		v110 = m.T0[v109].(func(*base.Module, int32) int32)(m, v106)
																		mBase = m.M
																		v111 = m.ExcPending
																		if v111 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v110
																			v113 = F__ZN16Item_sp_variable20fix_fields_from_itemEP3THDPP4ItemPKS2_(m, l0, l1, v106)
																			mBase = m.M
																			v114 = m.ExcPending
																			if v114 != 0 {
																				return int32(0)
																			} else {
																				v118 = v113
																				m.G0 = v10 + int32(16)
																				return v118
																			}
																		}
																	}
																} else {
																	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
																	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v96
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v95
																	F_my_error(m, int32(1054), int32(0), v10)
																	mBase = m.M
																	v102 = m.ExcPending
																	if v102 != 0 {
																		return int32(0)
																	} else {
																		v118 = v42
																		m.G0 = v10 + int32(16)
																		return v118
																	}
																}
															}
														}
													} else {
														v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
														v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v96
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v95
														F_my_error(m, int32(1054), int32(0), v10)
														mBase = m.M
														v102 = m.ExcPending
														if v102 != 0 {
															return int32(0)
														} else {
															v118 = v42
															m.G0 = v10 + int32(16)
															return v118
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
func F__ZN38Json_schema_additional_and_unevaluated21validate_as_alternateEPK16st_json_engine_tPKhS4_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v6 = int32(1)
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	if v7 == v6 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l0+int32(32))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v18 = v14
			return v18
		}
	} else {
		v18 = v6
		return v18
	}
}
func F__ZN39Handle_old_incorrect_trigger_table_hook22process_unknown_stringERPKcPhP11st_mem_rootS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v26 int64
	_ = v26
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v156 int32
	_ = v156
	v6 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(l4) <= base.Ui32(v14+int32(16)) {
		v156 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(32)
	return v156
L2:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 15, 1))))
	if v18 != int32(61) {
		v156 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(5))), 0, 8)))
	if v21^int64(6877671075739169396)|(v26^int64(7308324466019234405)) != int64(0) {
		v156 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v32 = m.G1
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(372))), 0, 4)))
	goto L5
L5:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2516, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1820, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8744440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v40
	v44 = int32(0)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v35, v44, int32(1455), v39, v12+int32(16))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v54 = int32(0)
	v56 = v36 + int32(16)
	v57 = int32(10)
	v58 = F___strchrnul(m, v56, v57)
	mBase = m.M
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	if v60 == v57 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	if v134 != 0 {
		goto L32
	} else {
		goto L33
	}
L9:
	;
	if v64 == int32(0) {
		v134 = v54
		goto L8
	} else {
		goto L13
	}
L10:
	;
	v64 = v58
	goto L12
L11:
	;
	v64 = v54
	goto L12
L12:
	;
	goto L9
L13:
	;
	if base.Ui32(l4) <= base.Ui32(v64) {
		v134 = v54
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v71 = F_alloc_root(m, l3, v64-v56+int32(1))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v71
	if v71 == int32(0) {
		v134 = v54
		goto L8
	} else {
		goto L16
	}
L16:
	;
	if base.Ui32(v64) <= base.Ui32(v56) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v115 = v71
	v120 = v71
	goto L19
L18:
	;
	v77 = v56
	v81 = v71
	goto L20
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v115 - v120
	v123 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v123)
	v134 = v64 + int32(1)
	goto L8
L20:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if v86 != int32(92) {
		v102 = v77
		v103 = v86
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v115 = v106
	v120 = v110
	goto L19
L22:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v103)
	v105 = int32(1)
	v106 = v81 + v105
	v108 = v102 + v105
	if base.Ui32(v108) < base.Ui32(v64) {
		v77 = v108
		v81 = v106
		goto L20
	} else {
		goto L31
	}
L23:
	;
	v90 = v77 + int32(1)
	if base.Ui32(v64) <= base.Ui32(v90) {
		v134 = v54
		goto L8
	} else {
		goto L24
	}
L24:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	switch v92 - int32(39) {
	case 0:
		v102 = v90
		v103 = v92
		goto L22
	case 1, 2, 3, 4, 5, 6, 7, 8:
		v134 = v54
		goto L8
	case 9:
		goto L26
	default:
		goto L27
	}
L25:
	;
	v102 = v90
	v103 = int32(26)
	goto L22
L26:
	;
	v102 = v90
	v103 = int32(0)
	goto L22
L27:
	;
	switch v92 - int32(110) {
	case 0:
		goto L28
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		v134 = v54
		goto L8
	case 12:
		goto L25
	default:
		goto L29
	}
L28:
	;
	v102 = v90
	v103 = int32(10)
	goto L22
L29:
	;
	if v92 == int32(92) {
		v102 = v90
		v103 = v92
		goto L22
	} else {
		goto L30
	}
L30:
	;
	v134 = v54
	goto L8
L31:
	;
	goto L21
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v134 - int32(1)
	v156 = v44
	goto L1
L33:
	;
	goto L34
L34:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(8642996)
	F_my_error(m, int32(1343), int32(0), v12)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L6
	} else {
		goto L35
	}
L35:
	;
	v156 = int32(1)
	goto L1
}
func F__ZN3LEX13can_be_mergedEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	v2 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	if v5 != 0 {
		v38 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v38
L2:
	;
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 40, 1))))
	if v6&int32(2) != 0 {
		v38 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 1))))
	if v9&int32(1) != 0 {
		v38 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 332, 4)))
	if v12 != 0 {
		v38 = v2
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 108, 4)))
	if v13 != 0 {
		v38 = v2
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 496, 1))))
	if v14&int32(8) != 0 {
		v38 = v2
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 320, 4)))
	if v17 == int32(0) {
		v38 = v2
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 436, 4)))
	if v20 != 0 {
		v38 = v2
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 440, 4)))
	if v21 != 0 {
		v38 = v2
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4)))
	if v22 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v23 = v22
	goto L14
L12:
	;
	goto L13
L13:
	;
	v38 = int32(1)
	goto L1
L14:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1408, 4)))
	if v26 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 112, 4)))
	v28 = int32(2)
	if base.Ui32(v28) < base.Ui32(v27-v28) {
		v38 = v2
		goto L1
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v32 != 0 {
		v23 = v32
		goto L14
	} else {
		goto L20
	}
L19:
	;
	goto L18
L20:
	;
	goto L15
}
func F__ZN3LEX14add_alter_listE25st_mysql_const_lex_stringP19Virtual_column_infob(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v26 int64
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int64
	_ = v54
	v4 = l3
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	v12 = F_alloc_root(m, v10, int32(24))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v12 != 0 {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 1))) = uint8(v4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = int64(0)
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v26
			v29 = F_alloc_root(m, v10, int32(8))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v29 == int32(0) {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4200, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v12
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(18586424)
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4200, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v29
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4200, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4200, 4))) = v48
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4204, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4204, 4))) = v50 + int32(1)
				}
				v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4272, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4272, 8))) = v54 | int64(256)
				return base.B2i32(v12 == int32(0))
			}
		} else {
			return base.B2i32(v12 == int32(0))
		}
	}
}
func F__ZN3LEX17create_item_limitEP3THDPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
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
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v143, v143__h uint64
	_, _ = v143, v143__h
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v159 int64
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int64
	_ = v186
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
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
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v16 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v12+int32(24), l2)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			v234 = v4
			m.G0 = v12 + int32(32)
			return v234
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
			if v20 == int32(0) {
				v234 = v4
				m.G0 = v12 + int32(32)
				return v234
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
				if v23 == int32(0) {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					if v35 == int32(0) {
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v105
						v107 = int32(0)
						F_my_error(m, int32(1327), v107, v12)
						mBase = m.M
						v111 = m.ExcPending
						if v111 != 0 {
							return int32(0)
						} else {
							v234 = v107
							m.G0 = v12 + int32(32)
							return v234
						}
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 72, 4)))
						if v38 == int32(0) {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v105
							v107 = int32(0)
							F_my_error(m, int32(1327), v107, v12)
							mBase = m.M
							v111 = m.ExcPending
							if v111 != 0 {
								return int32(0)
							} else {
								v234 = v107
								m.G0 = v12 + int32(32)
								return v234
							}
						} else {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2328, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 228, 4)))
							if v42 == int32(0) {
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v105
								v107 = int32(0)
								F_my_error(m, int32(1327), v107, v12)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return int32(0)
								} else {
									v234 = v107
									m.G0 = v12 + int32(32)
									return v234
								}
							} else {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 224, 4)))
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
								if v46 == int32(0) {
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v105
									v107 = int32(0)
									F_my_error(m, int32(1327), v107, v12)
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return int32(0)
									} else {
										v234 = v107
										m.G0 = v12 + int32(32)
										return v234
									}
								} else {
									v52 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v46, v12+int32(24), int32(1))
									mBase = m.M
									v53 = m.ExcPending
									if v53 != 0 {
										return int32(0)
									} else {
										if v52 == int32(0) {
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v105
											v107 = int32(0)
											F_my_error(m, int32(1327), v107, v12)
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
												return int32(0)
											} else {
												v234 = v107
												m.G0 = v12 + int32(32)
												return v234
											}
										} else {
											v58 = v52
											v59 = int32(18561508)
											v60 = int32(0)
											v62 = v12 + int32(16)
											v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 9, 1))))
											v67 = base.B2i32(v65 != v60)
											v68 = v64 - v67
											v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
											v71 = v64 + v69 + v67
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 2340, 4)))
											if v73 != 0 {
												v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
												v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 32, 4)))
												v89 = v71 - v68
												v90 = v68 - v76
											} else {
												if v63 != 0 {
													v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 224, 4)))
													if v78 == int32(0) {
														v81 = int32(0)
														v89 = v81
														v90 = v81
													} else {
														v89 = v71 - v68
														v90 = v68 - v78
													}
												} else {
													v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
													v89 = v71 - v68
													v90 = v68 - v86
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4))) = v89
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v90
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											v95 = F_alloc_root(m, v93, int32(128))
											mBase = m.M
											v96 = m.ExcPending
											if v96 != 0 {
												m.ExcPending = 0
												m.G0 = v12
												F__ZSt9terminatev(m)
												mBase = m.M
												v102 = m.ExcPending
												if v102 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v95 == int32(0) {
													v234 = v60
													m.G0 = v12 + int32(32)
													return v234
												} else {
													v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
													v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 24, 4)))
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4)))
													if v120 != 0 {
														v121 = int32(0)
													} else {
														v121 = v119
													}
													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
													if v120 != 0 {
														v124 = int32(0)
													} else {
														v124 = v123
													}
													v126 = int32(0)
													v127 = int32(18521900)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4))) = v127
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10, 1))) = uint8(v126)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 2))) = uint16(v126)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v126
													v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(16260496)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 4))) = int32(6)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 28, 4))) = v127
													v143, v143__h = 0x0, 0x0
													base.Simd_p_v128_store(m, v95, int32(32), v143, v143__h)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 48, 2))) = uint16(v126)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 68, 8))) = int64(-72057594037927932)
													v150 = int32(61)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 76, 1))) = uint8(v150)
													if v136&int32(4096) != 0 {
														v156 = int32(223)
													} else {
														v156 = int32(255)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 20, 4))) = v156
													v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 60, 8))) = v159
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 52, 8))) = v159
													v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 24, 4))) = v162
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v95
													v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
													v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 2320, 4)))
													if v166 == int32(0) {
													} else {
														v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 560, 4)))
														v170 = int32(1)
														if base.Ui32(v170) < base.Ui32(v169-v170) {
														} else {
															v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 512, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 512, 4))) = v174 + int32(1)
														}
													}
													v178 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 80, 4))) = v178
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(16262224)
													v182 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 68, 2))))
													v184 = v182 & int32(-5)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 68, 2))) = uint16(v184)
													v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(24))), 0, 8)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 112, 4))) = v117
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 108, 1))) = uint8(v178)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 104, 4))) = v124
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 100, 4))) = v121
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 84, 8))) = v186
													v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
													if v117 == v196 {
														v198 = int32(17)
													} else {
														v198 = int32(4)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 124, 4))) = v198
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 120, 4))) = v116
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 116, 4))) = v59
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 96, 4))) = int32(16264000)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 92, 4))) = int32(16263964)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(16263088)
													v209 = v184 | int32(1)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 68, 2))) = uint16(v209)
													v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4))) = v211 & int32(-2049)
													v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
													v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 92, 4)))
													v217 = m.T0[v216].(func(*base.Module, int32) int32)(m, v95)
													mBase = m.M
													v218 = m.ExcPending
													if v218 != 0 {
														return int32(0)
													} else {
														v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
														v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 84, 4)))
														v221 = m.T0[v220].(func(*base.Module, int32) int32)(m, v217)
														mBase = m.M
														v222 = m.ExcPending
														if v222 != 0 {
															return int32(0)
														} else {
															if v221 == int32(0) {
																v226 = int32(0)
																F_my_error(m, int32(1691), v226, v226)
																mBase = m.M
																v229 = m.ExcPending
																if v229 != 0 {
																	return int32(0)
																} else {
																	v234 = v60
																	m.G0 = v12 + int32(32)
																	return v234
																}
															} else {
																v230 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 108, 1))) = uint8(v230)
																v234 = v95
																m.G0 = v12 + int32(32)
																return v234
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
					v29 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v23, v12+int32(24), int32(0))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return int32(0)
					} else {
						if v29 == int32(0) {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							if v35 == int32(0) {
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v105
								v107 = int32(0)
								F_my_error(m, int32(1327), v107, v12)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return int32(0)
								} else {
									v234 = v107
									m.G0 = v12 + int32(32)
									return v234
								}
							} else {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 72, 4)))
								if v38 == int32(0) {
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v105
									v107 = int32(0)
									F_my_error(m, int32(1327), v107, v12)
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return int32(0)
									} else {
										v234 = v107
										m.G0 = v12 + int32(32)
										return v234
									}
								} else {
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2328, 4)))
									v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 228, 4)))
									if v42 == int32(0) {
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v105
										v107 = int32(0)
										F_my_error(m, int32(1327), v107, v12)
										mBase = m.M
										v111 = m.ExcPending
										if v111 != 0 {
											return int32(0)
										} else {
											v234 = v107
											m.G0 = v12 + int32(32)
											return v234
										}
									} else {
										v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 224, 4)))
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
										if v46 == int32(0) {
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v105
											v107 = int32(0)
											F_my_error(m, int32(1327), v107, v12)
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
												return int32(0)
											} else {
												v234 = v107
												m.G0 = v12 + int32(32)
												return v234
											}
										} else {
											v52 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v46, v12+int32(24), int32(1))
											mBase = m.M
											v53 = m.ExcPending
											if v53 != 0 {
												return int32(0)
											} else {
												if v52 == int32(0) {
													v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v105
													v107 = int32(0)
													F_my_error(m, int32(1327), v107, v12)
													mBase = m.M
													v111 = m.ExcPending
													if v111 != 0 {
														return int32(0)
													} else {
														v234 = v107
														m.G0 = v12 + int32(32)
														return v234
													}
												} else {
													v58 = v52
													v59 = int32(18561508)
													v60 = int32(0)
													v62 = v12 + int32(16)
													v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
													v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 9, 1))))
													v67 = base.B2i32(v65 != v60)
													v68 = v64 - v67
													v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
													v71 = v64 + v69 + v67
													v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
													v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 2340, 4)))
													if v73 != 0 {
														v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
														v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 32, 4)))
														v89 = v71 - v68
														v90 = v68 - v76
													} else {
														if v63 != 0 {
															v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 224, 4)))
															if v78 == int32(0) {
																v81 = int32(0)
																v89 = v81
																v90 = v81
															} else {
																v89 = v71 - v68
																v90 = v68 - v78
															}
														} else {
															v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
															v89 = v71 - v68
															v90 = v68 - v86
														}
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4))) = v89
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v90
													v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
													v95 = F_alloc_root(m, v93, int32(128))
													mBase = m.M
													v96 = m.ExcPending
													if v96 != 0 {
														m.ExcPending = 0
														m.G0 = v12
														F__ZSt9terminatev(m)
														mBase = m.M
														v102 = m.ExcPending
														if v102 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v95 == int32(0) {
															v234 = v60
															m.G0 = v12 + int32(32)
															return v234
														} else {
															v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
															v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 24, 4)))
															v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
															v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4)))
															if v120 != 0 {
																v121 = int32(0)
															} else {
																v121 = v119
															}
															v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
															if v120 != 0 {
																v124 = int32(0)
															} else {
																v124 = v123
															}
															v126 = int32(0)
															v127 = int32(18521900)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4))) = v127
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10, 1))) = uint8(v126)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 2))) = uint16(v126)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v126
															v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(16260496)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 4))) = int32(6)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 28, 4))) = v127
															v143, v143__h = 0x0, 0x0
															base.Simd_p_v128_store(m, v95, int32(32), v143, v143__h)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 48, 2))) = uint16(v126)
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 68, 8))) = int64(-72057594037927932)
															v150 = int32(61)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 76, 1))) = uint8(v150)
															if v136&int32(4096) != 0 {
																v156 = int32(223)
															} else {
																v156 = int32(255)
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 20, 4))) = v156
															v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 60, 8))) = v159
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 52, 8))) = v159
															v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 24, 4))) = v162
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v95
															v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
															v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 2320, 4)))
															if v166 == int32(0) {
															} else {
																v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 560, 4)))
																v170 = int32(1)
																if base.Ui32(v170) < base.Ui32(v169-v170) {
																} else {
																	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 512, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 512, 4))) = v174 + int32(1)
																}
															}
															v178 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 80, 4))) = v178
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(16262224)
															v182 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 68, 2))))
															v184 = v182 & int32(-5)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 68, 2))) = uint16(v184)
															v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(24))), 0, 8)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 112, 4))) = v117
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 108, 1))) = uint8(v178)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 104, 4))) = v124
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 100, 4))) = v121
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 84, 8))) = v186
															v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
															if v117 == v196 {
																v198 = int32(17)
															} else {
																v198 = int32(4)
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 124, 4))) = v198
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 120, 4))) = v116
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 116, 4))) = v59
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 96, 4))) = int32(16264000)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 92, 4))) = int32(16263964)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(16263088)
															v209 = v184 | int32(1)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 68, 2))) = uint16(v209)
															v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4))) = v211 & int32(-2049)
															v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
															v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 92, 4)))
															v217 = m.T0[v216].(func(*base.Module, int32) int32)(m, v95)
															mBase = m.M
															v218 = m.ExcPending
															if v218 != 0 {
																return int32(0)
															} else {
																v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
																v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 84, 4)))
																v221 = m.T0[v220].(func(*base.Module, int32) int32)(m, v217)
																mBase = m.M
																v222 = m.ExcPending
																if v222 != 0 {
																	return int32(0)
																} else {
																	if v221 == int32(0) {
																		v226 = int32(0)
																		F_my_error(m, int32(1691), v226, v226)
																		mBase = m.M
																		v229 = m.ExcPending
																		if v229 != 0 {
																			return int32(0)
																		} else {
																			v234 = v60
																			m.G0 = v12 + int32(32)
																			return v234
																		}
																	} else {
																		v230 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 108, 1))) = uint8(v230)
																		v234 = v95
																		m.G0 = v12 + int32(32)
																		return v234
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
							v58 = v29
							v59 = int32(18561504)
							v60 = int32(0)
							v62 = v12 + int32(16)
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 9, 1))))
							v67 = base.B2i32(v65 != v60)
							v68 = v64 - v67
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v71 = v64 + v69 + v67
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 2340, 4)))
							if v73 != 0 {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 32, 4)))
								v89 = v71 - v68
								v90 = v68 - v76
							} else {
								if v63 != 0 {
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 224, 4)))
									if v78 == int32(0) {
										v81 = int32(0)
										v89 = v81
										v90 = v81
									} else {
										v89 = v71 - v68
										v90 = v68 - v78
									}
								} else {
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
									v89 = v71 - v68
									v90 = v68 - v86
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4))) = v89
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v90
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v95 = F_alloc_root(m, v93, int32(128))
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								m.ExcPending = 0
								m.G0 = v12
								F__ZSt9terminatev(m)
								mBase = m.M
								v102 = m.ExcPending
								if v102 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v95 == int32(0) {
									v234 = v60
									m.G0 = v12 + int32(32)
									return v234
								} else {
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 24, 4)))
									v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4)))
									if v120 != 0 {
										v121 = int32(0)
									} else {
										v121 = v119
									}
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
									if v120 != 0 {
										v124 = int32(0)
									} else {
										v124 = v123
									}
									v126 = int32(0)
									v127 = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4))) = v127
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10, 1))) = uint8(v126)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 2))) = uint16(v126)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v126
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(16260496)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 4))) = int32(6)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 28, 4))) = v127
									v143, v143__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v95, int32(32), v143, v143__h)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 48, 2))) = uint16(v126)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 68, 8))) = int64(-72057594037927932)
									v150 = int32(61)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 76, 1))) = uint8(v150)
									if v136&int32(4096) != 0 {
										v156 = int32(223)
									} else {
										v156 = int32(255)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 20, 4))) = v156
									v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 60, 8))) = v159
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 52, 8))) = v159
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 24, 4))) = v162
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v95
									v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
									v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 2320, 4)))
									if v166 == int32(0) {
									} else {
										v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 560, 4)))
										v170 = int32(1)
										if base.Ui32(v170) < base.Ui32(v169-v170) {
										} else {
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 512, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 512, 4))) = v174 + int32(1)
										}
									}
									v178 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 80, 4))) = v178
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(16262224)
									v182 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 68, 2))))
									v184 = v182 & int32(-5)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 68, 2))) = uint16(v184)
									v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(24))), 0, 8)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 112, 4))) = v117
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 108, 1))) = uint8(v178)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 104, 4))) = v124
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 100, 4))) = v121
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 84, 8))) = v186
									v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
									if v117 == v196 {
										v198 = int32(17)
									} else {
										v198 = int32(4)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 124, 4))) = v198
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 120, 4))) = v116
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 116, 4))) = v59
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 96, 4))) = int32(16264000)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 92, 4))) = int32(16263964)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(16263088)
									v209 = v184 | int32(1)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 68, 2))) = uint16(v209)
									v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4))) = v211 & int32(-2049)
									v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 92, 4)))
									v217 = m.T0[v216].(func(*base.Module, int32) int32)(m, v95)
									mBase = m.M
									v218 = m.ExcPending
									if v218 != 0 {
										return int32(0)
									} else {
										v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
										v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 84, 4)))
										v221 = m.T0[v220].(func(*base.Module, int32) int32)(m, v217)
										mBase = m.M
										v222 = m.ExcPending
										if v222 != 0 {
											return int32(0)
										} else {
											if v221 == int32(0) {
												v226 = int32(0)
												F_my_error(m, int32(1691), v226, v226)
												mBase = m.M
												v229 = m.ExcPending
												if v229 != 0 {
													return int32(0)
												} else {
													v234 = v60
													m.G0 = v12 + int32(32)
													return v234
												}
											} else {
												v230 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 108, 1))) = uint8(v230)
												v234 = v95
												m.G0 = v12 + int32(32)
												return v234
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
func F__ZN3LEX17make_fetch_targetEP3THDRK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int64
	_ = v71
	var v73 int32
	_ = v73
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	if v11 == int32(0) {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
		if v23 == int32(0) {
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v58
			v60 = int32(0)
			F_my_error(m, int32(1327), v60, v9)
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				return int32(0)
			} else {
				v73 = v60
				m.G0 = v9 + int32(16)
				return v73
			}
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 4)))
			if v26 == int32(0) {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v58
				v60 = int32(0)
				F_my_error(m, int32(1327), v60, v9)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					v73 = v60
					m.G0 = v9 + int32(16)
					return v73
				}
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2328, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 228, 4)))
				if v30 == int32(0) {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v58
					v60 = int32(0)
					F_my_error(m, int32(1327), v60, v9)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						v73 = v60
						m.G0 = v9 + int32(16)
						return v73
					}
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 224, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
					if v34 == int32(0) {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v58
						v60 = int32(0)
						F_my_error(m, int32(1327), v60, v9)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							v73 = v60
							m.G0 = v9 + int32(16)
							return v73
						}
					} else {
						v38 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v34, l2, int32(1))
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							if v38 == int32(0) {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v58
								v60 = int32(0)
								F_my_error(m, int32(1327), v60, v9)
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return int32(0)
								} else {
									v73 = v60
									m.G0 = v9 + int32(16)
									return v73
								}
							} else {
								v44 = v38
								v45 = int32(18561508)
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								v48 = F_alloc_root(m, v46, int32(16))
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v48 == int32(0) {
										v73 = int32(0)
									} else {
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v68
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v45
										v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 8))) = v71
										v73 = v48
									}
									m.G0 = v9 + int32(16)
									return v73
								}
							}
						}
					}
				}
			}
		}
	} else {
		v15 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v11, l2, int32(0))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v15 == int32(0) {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
				if v23 == int32(0) {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v58
					v60 = int32(0)
					F_my_error(m, int32(1327), v60, v9)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						v73 = v60
						m.G0 = v9 + int32(16)
						return v73
					}
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 4)))
					if v26 == int32(0) {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v58
						v60 = int32(0)
						F_my_error(m, int32(1327), v60, v9)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							v73 = v60
							m.G0 = v9 + int32(16)
							return v73
						}
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2328, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 228, 4)))
						if v30 == int32(0) {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v58
							v60 = int32(0)
							F_my_error(m, int32(1327), v60, v9)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								return int32(0)
							} else {
								v73 = v60
								m.G0 = v9 + int32(16)
								return v73
							}
						} else {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 224, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
							if v34 == int32(0) {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v58
								v60 = int32(0)
								F_my_error(m, int32(1327), v60, v9)
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return int32(0)
								} else {
									v73 = v60
									m.G0 = v9 + int32(16)
									return v73
								}
							} else {
								v38 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v34, l2, int32(1))
								mBase = m.M
								v39 = m.ExcPending
								if v39 != 0 {
									return int32(0)
								} else {
									if v38 == int32(0) {
										v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v58
										v60 = int32(0)
										F_my_error(m, int32(1327), v60, v9)
										mBase = m.M
										v64 = m.ExcPending
										if v64 != 0 {
											return int32(0)
										} else {
											v73 = v60
											m.G0 = v9 + int32(16)
											return v73
										}
									} else {
										v44 = v38
										v45 = int32(18561508)
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										v48 = F_alloc_root(m, v46, int32(16))
										mBase = m.M
										v49 = m.ExcPending
										if v49 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v55 = m.ExcPending
											if v55 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v48 == int32(0) {
												v73 = int32(0)
											} else {
												v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v68
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v45
												v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 8))) = v71
												v73 = v48
											}
											m.G0 = v9 + int32(16)
											return v73
										}
									}
								}
							}
						}
					}
				}
			} else {
				v44 = v15
				v45 = int32(18561504)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v48 = F_alloc_root(m, v46, int32(16))
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v48 == int32(0) {
						v73 = int32(0)
					} else {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v68
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v45
						v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 8))) = v71
						v73 = v48
					}
					m.G0 = v9 + int32(16)
					return v73
				}
			}
		}
	}
}
func F__ZN3LEX18unlink_first_tableEPb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v7 == int32(0) {
	} else {
		v11 = l0 + int32(8)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v12
		if v12 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v11
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v11
		}
		v16 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v16
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 324, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(base.B2i32(v19 != v16))
		if v19 == v16 {
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 52, 4))) = v26
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 4))) = v26
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 324, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 320, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 320, 4))) = v34 - int32(1)
			v38 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v38
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 324, 4)))
			if v41 == v38 {
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v44 == v41 {
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
					v48 = v41 + int32(4)
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v48 == v49 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v46
					} else {
					}
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v48 == v52 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v46
					} else {
					}
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v55
					if v55 != 0 {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = v57
					} else {
					}
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v59
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4))) = v48
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = v11
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v41
				}
			}
		}
	}
	return v7
}
func F__ZN3LEX23free_arena_for_set_stmtEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2740, 4)))
	if v3 != 0 {
		F__ZN11Query_arena10free_itemsEv(m, v3)
		mBase = m.M
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2740, 4)))
			if v6 != 0 {
				v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
				v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
				m.T0[v8].(func(*base.Module, int32))(m, v6)
				mBase = m.M
				v10 = m.ExcPending
				if v10 != 0 {
					return
				} else {
					v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2744, 4)))
					F_free_root(m, v11, int32(1))
					mBase = m.M
					v14 = m.ExcPending
					if v14 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2740, 4))) = int32(0)
						return
					}
				}
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2744, 4)))
				F_free_root(m, v11, int32(1))
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2740, 4))) = int32(0)
					return
				}
			}
		}
	} else {
		return
	}
}
func F__ZN3LEX24add_create_index_prepareEP11Table_ident(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v96 int64
	_ = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(2)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v7 = int32(0)
	v13 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v5, v6, l1, v7, int32(1), int32(6), int32(5), v7, v7)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v17 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4204, 4))) = v17
			v19 = int32(18586424)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4184, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4192, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4216, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4196, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4228, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4208, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4240, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4220, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4256, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4232, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4268, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4248, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4188, 4))) = l0 + int32(4184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4200, 4))) = l0 + int32(4196)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4212, 4))) = l0 + int32(4208)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4224, 4))) = l0 + int32(4220)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4236, 4))) = l0 + int32(4232)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4252, 4))) = l0 + int32(4248)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4316, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4264, 4))) = l0 + int32(4260)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4260, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4308, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4312, 4))) = l0 + int32(4308)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4328, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4320, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4324, 4))) = l0 + int32(4320)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4340, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4332, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4336, 4))) = l0 + int32(4332)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4352, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4344, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4348, 4))) = l0 + int32(4344)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4244, 4))) = v17
			v96 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4300, 8))) = v96
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4356, 8))) = int64(5)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4296, 4))) = l0 + int32(4292)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4292, 4))) = v19
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4280, 8))) = v96
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4516, 4))) = v17
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4272, 8))) = int64(8)
		} else {
		}
		return base.B2i32(v13 == int32(0))
	}
}
func F__ZN3LEX24reset_arena_for_set_stmtEP11Query_arena(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2740, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 20, 4))) = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 24, 4))) = v15
	return
}
func F__ZN3LEX25check_main_unit_semanticsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	v5 = int32(1)
	v9 = F__ZN18st_select_lex_unit14set_nest_levelEi(m, l0+int32(120), int32(0))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v33
L2:
	;
	return int32(0)
L3:
	;
	if v9 != 0 {
		v33 = v5
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v13 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v15 = v13
	goto L8
L6:
	;
	goto L7
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1552, 4)))
	if v25 != 0 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v18 = F__ZN13st_select_lex16check_parametersEPS_(m, v15, v13)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L2
	} else {
		goto L10
	}
L9:
	;
	goto L7
L10:
	;
	if v18 != 0 {
		v33 = v5
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v20 != 0 {
		v15 = v20
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	v26 = F__ZN13st_select_lex16check_parametersEPS_(m, v25, v13)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L2
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v28 = F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv(m, l0)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L2
	} else {
		goto L18
	}
L16:
	;
	if v26 != 0 {
		v33 = v5
		goto L1
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v33 = v28
	goto L1
}
func F__ZN3LEX25resolve_references_to_cteEP10TABLE_LISTPS1_P18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v173 int32
	_ = v173
	var v174 int64
	_ = v174
	var v176 int64
	_ = v176
	var v179 int64
	_ = v179
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int64
	_ = v221
	var v223 int64
	_ = v223
	var v226 int64
	_ = v226
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v283 int32
	_ = v283
	var v297 int32
	_ = v297
	var v298 int64
	_ = v298
	var v300 int64
	_ = v300
	var v303 int64
	_ = v303
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v327 int32
	_ = v327
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int64
	_ = v344
	var v346 int64
	_ = v346
	var v349 int64
	_ = v349
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v401 int32
	_ = v401
	var v411 int32
	_ = v411
	var v423 int32
	_ = v423
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v534 int32
	_ = v534
	var v549 int32
	_ = v549
	var v552 int64
	_ = v552
	var v555 int64
	_ = v555
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v574 int32
	_ = v574
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v623 int64
	_ = v623
	var v626 int64
	_ = v626
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v646 int32
	_ = v646
	var v659 int32
	_ = v659
	var v669 int32
	_ = v669
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v748 int32
	_ = v748
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v770 int32
	_ = v770
	var v771, v771__h uint64
	_, _ = v771, v771__h
	var v774 int32
	_ = v774
	var v775, v775__h uint64
	_, _ = v775, v775__h
	var v778 int32
	_ = v778
	var v779, v779__h uint64
	_, _ = v779, v779__h
	var v782 int32
	_ = v782
	var v783, v783__h uint64
	_, _ = v783, v783__h
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v806 int32
	_ = v806
	var v807, v807__h uint64
	_, _ = v807, v807__h
	var v808 int32
	_ = v808
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v841 int32
	_ = v841
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v846, v846__h uint64
	_, _ = v846, v846__h
	var v849 int64
	_ = v849
	var v851 int32
	_ = v851
	var v852, v852__h uint64
	_, _ = v852, v852__h
	var v855 int32
	_ = v855
	var v856, v856__h uint64
	_, _ = v856, v856__h
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v878 int64
	_ = v878
	var v882 int32
	_ = v882
	var v887 int32
	_ = v887
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v918 int32
	_ = v918
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v936 int32
	_ = v936
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v948 int32
	_ = v948
	var v951 int32
	_ = v951
	var v954 int32
	_ = v954
	var v959 int32
	_ = v959
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v969 int32
	_ = v969
	var v984 int32
	_ = v984
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v997 int32
	_ = v997
	var v1007 int32
	_ = v1007
	var v1027 int32
	_ = v1027
	var v1056 int32
	_ = v1056
	var v1062 int32
	_ = v1062
	var v1072 int32
	_ = v1072
	var v1087 int32
	_ = v1087
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1093 int32
	_ = v1093
	var v1099 int32
	_ = v1099
	var v1103 int32
	_ = v1103
	var v1107 int32
	_ = v1107
	var v1113 int32
	_ = v1113
	var v1118 int32
	_ = v1118
	var v1123 int32
	_ = v1123
	var v1127 int32
	_ = v1127
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1149 int32
	_ = v1149
	var v1153 int32
	_ = v1153
	var v1159 int32
	_ = v1159
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1202 int64
	_ = v1202
	var v1205 int64
	_ = v1205
	var v1210 int32
	_ = v1210
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3092, 4)))
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3096, 4)))
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v93 != l1 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v29 = v23
	v33 = v24
	goto L7
L5:
	;
	v54 = v23
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3100, 4))) = l0 + int32(3096)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3092, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(0)
	goto L3
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v33
	v47 = v33 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	if v49 != 0 {
		v29 = v47
		v33 = v49
		goto L7
	} else {
		goto L9
	}
L8:
	;
	v54 = v47
	goto L6
L9:
	;
	goto L8
L10:
	;
	v96 = l1
	goto L13
L11:
	;
	goto L12
L12:
	;
	return int32(0)
L13:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 180, 4)))
	if v114 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	v1233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v1233 != v1234 {
		v96 = v1233
		goto L13
	} else {
		goto L219
	}
L16:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 184, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4)))
	if v116 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 128, 1))))
	if v549 != int32(1) {
		goto L106
	} else {
		goto L107
	}
L18:
	;
	if v115 != 0 {
		v534 = v115
		goto L17
	} else {
		goto L21
	}
L19:
	;
	v465 = v115
	goto L20
L20:
	;
	if v465 != 0 {
		v534 = v465
		goto L17
	} else {
		goto L86
	}
L21:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 240, 4)))
	v129 = v119
	v130 = int32(0)
	goto L24
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 184, 4))) = v459
	v465 = v459
	goto L20
L23:
	;
	v436 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 481, 1))) = uint8(v436)
	v438 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 84, 1))) = uint8(v438)
	v459 = v423
	goto L22
L24:
	;
	v140 = int32(0)
	if v129 == v140 {
		v459 = v140
		goto L22
	} else {
		goto L26
	}
L25:
	;
	v459 = int32(0)
	goto L22
L26:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 1416, 4)))
	if v144 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 8, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 1424, 4)))
	if v264 != 0 {
		goto L52
	} else {
		goto L53
	}
L28:
	;
	if v144 == v130 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
	if v148 == int32(0) {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	if l3 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v159 = v148
	goto L34
L32:
	;
	goto L33
L33:
	;
	v204 = v148
	goto L43
L34:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 104, 4)))
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 8)))
	v176 = int64(32)
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 28, 8)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 4)))
	v188 = m.T0[v187].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v174), base.I32_wrap_i64(int64(base.Ui64(v174)>>(uint(v176)%64))), base.I32_wrap_i64(v179), base.I32_wrap_i64(int64(base.Ui64(v179)>>(uint(v176)%64))), int32(0))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	return int32(0)
L37:
	;
	if v188 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 661, 1))))
	if v194 != int32(1) {
		v423 = v159
		goto L23
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	if v197 != 0 {
		v159 = v197
		goto L34
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	goto L27
L43:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 124, 4)))
	if v217 == l3 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L27
L45:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4)))
	if v241 != 0 {
		v204 = v241
		goto L43
	} else {
		goto L50
	}
L46:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 104, 4)))
	v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 8)))
	v223 = int64(32)
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 28, 8)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4)))
	v235 = m.T0[v234].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v221), base.I32_wrap_i64(int64(base.Ui64(v221)>>(uint(v223)%64))), base.I32_wrap_i64(v226), base.I32_wrap_i64(int64(base.Ui64(v226)>>(uint(v223)%64))), int32(0))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L36
	} else {
		goto L47
	}
L47:
	;
	if v235 != 0 {
		goto L45
	} else {
		goto L48
	}
L48:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 661, 1))))
	if v237 != int32(1) {
		v423 = v204
		goto L23
	} else {
		goto L49
	}
L49:
	;
	goto L45
L50:
	;
	goto L44
L51:
	;
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 1480, 1))))
	if v411&int32(2) == int32(0) {
		v129 = v262
		v130 = v401
		goto L24
	} else {
		goto L85
	}
L52:
	;
	v265 = v264
	goto L54
L53:
	;
	v265 = v263
	goto L54
L54:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 1420, 4)))
	if v266 == int32(0) {
		v401 = v130
		goto L51
	} else {
		goto L55
	}
L55:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 8, 4)))
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 64, 1))))
	if v272 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v262 == int32(0) {
		v401 = v269
		goto L51
	} else {
		goto L80
	}
L57:
	;
	v273 = int32(0)
	goto L59
L58:
	;
	v273 = v266
	goto L59
L59:
	;
	if v270 == v273 {
		goto L56
	} else {
		goto L60
	}
L60:
	;
	if l3 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v283 = v270
	goto L64
L62:
	;
	goto L63
L63:
	;
	v327 = v270
	goto L72
L64:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 104, 4)))
	v298 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 8)))
	v300 = int64(32)
	v303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 28, 8)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 4, 4)))
	v312 = m.T0[v311].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v298), base.I32_wrap_i64(int64(base.Ui64(v298)>>(uint(v300)%64))), base.I32_wrap_i64(v303), base.I32_wrap_i64(int64(base.Ui64(v303)>>(uint(v300)%64))), int32(0))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L36
	} else {
		goto L66
	}
L66:
	;
	if v312 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 661, 1))))
	if v316 != int32(1) {
		v423 = v283
		goto L23
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4)))
	if v319 != v273 {
		v283 = v319
		goto L64
	} else {
		goto L71
	}
L70:
	;
	goto L69
L71:
	;
	goto L56
L72:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 124, 4)))
	if v340 == l3 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L56
L74:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	if v364 != v273 {
		v327 = v364
		goto L72
	} else {
		goto L79
	}
L75:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 104, 4)))
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 8)))
	v346 = int64(32)
	v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 28, 8)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 4, 4)))
	v358 = m.T0[v357].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v344), base.I32_wrap_i64(int64(base.Ui64(v344)>>(uint(v346)%64))), base.I32_wrap_i64(v349), base.I32_wrap_i64(int64(base.Ui64(v349)>>(uint(v346)%64))), int32(0))
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L36
	} else {
		goto L76
	}
L76:
	;
	if v358 != 0 {
		goto L74
	} else {
		goto L77
	}
L77:
	;
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 661, 1))))
	if v360 != int32(1) {
		v423 = v327
		goto L23
	} else {
		goto L78
	}
L78:
	;
	goto L74
L79:
	;
	goto L73
L80:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 8, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 1424, 4)))
	if v388 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v389 = v388
	goto L83
L82:
	;
	v389 = v387
	goto L83
L83:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 1420, 4)))
	if v390 != 0 {
		v401 = v269
		goto L51
	} else {
		goto L84
	}
L84:
	;
	v459 = int32(0)
	goto L22
L85:
	;
	goto L25
L86:
	;
	v480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 1))))
	if v480&int32(64) != 0 {
		goto L15
	} else {
		goto L87
	}
L87:
	;
	v484 = v96 + int32(20)
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 4)))
	if v485 != 0 {
		goto L15
	} else {
		goto L88
	}
L88:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 100, 4)))
	if v487 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v491 = m.G1
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491+int32(372))), 0, 4)))
	goto L92
L90:
	;
	goto L91
L91:
	;
	v503 = F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string(m, l0, v484)
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L36
	} else {
		goto L94
	}
L92:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 2516, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 184, 4)))
	F_my_message(m, int32(1046), v497, int32(0))
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L36
	} else {
		goto L93
	}
L93:
	;
	return int32(1)
L94:
	;
	if v503 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	return int32(1)
L96:
	;
	goto L97
L97:
	;
	v507 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 564, 1))))
	if v507&int32(8) == int32(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 28, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 560, 4)))
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v96+int32(756), int32(2), v515, v516, v517, int32(1), int32(8704976), int32(204))
	mBase = m.M
	v522 = m.ExcPending
	if v522 != 0 {
		goto L36
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 556, 4)))
	if int32(6) < v525 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	goto L100
L102:
	;
	v528 = int32(4)
	goto L104
L103:
	;
	v528 = int32(3)
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 756, 4))) = v528
	goto L15
L105:
	;
	v611 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 85, 1))))
	if v611 == int32(1) {
		goto L119
	} else {
		goto L120
	}
L106:
	;
	v596 = v534
	v600 = v534
	goto L105
L107:
	;
	goto L108
L108:
	;
	v552 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 200, 8)))
	if v552 == int64(0) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 132, 4))) = v559 + int32(1)
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 76, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 184, 4)))
	if v563 == v564 {
		v596 = v564
		v600 = v563
		goto L105
	} else {
		goto L112
	}
L110:
	;
	v555 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 56, 8)))
	if v555&v552 == int64(0) {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v596 = v534
	v600 = v534
	goto L105
L112:
	;
	v574 = v563
	goto L113
L113:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 132, 4))) = v585 + int32(1)
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 76, 4)))
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 184, 4)))
	if v589 != v590 {
		v574 = v589
		goto L113
	} else {
		goto L115
	}
L114:
	;
	v596 = v590
	v600 = v589
	goto L105
L115:
	;
	goto L114
L116:
	;
	v1198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 184, 4)))
	v1199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 128, 1))))
	if v1199 != int32(1) {
		goto L215
	} else {
		goto L216
	}
L117:
	;
	v1087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087)), 24, 4))) = int32(5)
	v1090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 240, 4)))
	v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 180, 4)))
	if v1091 != 0 {
		goto L203
	} else {
		goto L204
	}
L118:
	;
	v712 = m.G0
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 48, 4)))
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 2420, 4)))
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 2360, 4)))
	if v716 != 0 {
		goto L142
	} else {
		goto L143
	}
L119:
	;
	v614 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 128, 1))))
	if v614 != int32(1) {
		goto L118
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 180, 4))) = v617
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 240, 4)))
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 8, 4)))
	if v617 == v620 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	goto L121
L123:
	;
	v703 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 85, 1))) = uint8(v703)
	v705 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 224, 4))) = v705
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 24, 4))) = v705
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = int32(27473544)
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 180, 4)))
	if v711 != 0 {
		v1072 = v711
		goto L117
	} else {
		goto L140
	}
L124:
	;
	v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 128, 1))))
	if v622 != 0 {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v623 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 200, 8)))
	if v623 != int64(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v626 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 56, 8)))
	if v626&v623 != int64(0) {
		goto L123
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 4, 4)))
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 4))) = v631
	if v631 != 0 {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	goto L128
L130:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 4, 4))) = v633
	goto L132
L131:
	;
	goto L132
L132:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 12, 4)))
	if v635 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 4, 4))) = v669
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 4))) = v617
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 8, 4))) = v619
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 4))) = int32(0)
	goto L123
L134:
	;
	v669 = v619 + int32(12)
	goto L133
L135:
	;
	goto L136
L136:
	;
	v646 = v635
	goto L137
L137:
	;
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 4)))
	if v659 != 0 {
		v646 = v659
		goto L137
	} else {
		goto L139
	}
L138:
	;
	v669 = v646
	goto L133
L139:
	;
	goto L138
L140:
	;
	goto L116
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 180, 4))) = v1056
	if v1056 == int32(0) {
		goto L200
	} else {
		goto L201
	}
L142:
	;
	v717 = v716
	goto L144
L143:
	;
	v717 = v714
	goto L144
L144:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 2344, 4)))
	v720 = v718 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 2344, 4))) = v720
	if base.Ui32(int32(1001)) <= base.Ui32(v720) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v726 = int32(0)
	F_my_printf_error(m, int32(4003), int32(8463550), v726, v726)
	mBase = m.M
	v729 = m.ExcPending
	if v729 != 0 {
		goto L36
	} else {
		goto L148
	}
L146:
	;
	goto L147
L147:
	;
	goto L149
L148:
	;
	v1056 = int32(0)
	goto L141
L149:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 20, 4)))
	v733 = F_alloc_root(m, v731, int32(4808))
	mBase = m.M
	v734 = m.ExcPending
	if v734 != 0 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	v741 = int32(0)
	if v733 != 0 {
		goto L154
	} else {
		goto L155
	}
L151:
	;
	m.ExcPending = 0
	m.G0 = v712
	F__ZSt9terminatev(m)
	mBase = m.M
	v740 = m.ExcPending
	if v740 != 0 {
		goto L36
	} else {
		goto L153
	}
L152:
	;
	goto L150
L153:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L154:
	;
	v742 = F__ZN3LEXC2Ev(m, v733)
	mBase = m.M
	v743 = m.ExcPending
	if v743 != 0 {
		goto L36
	} else {
		goto L157
	}
L155:
	;
	v1027 = v741
	goto L156
L156:
	;
	v1056 = v1027
	goto L141
L157:
	;
	v744 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4800, 4))) = v744
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 0, 4))) = int32(16829072)
	v748 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4804, 4))) = v748
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4792, 4))) = v748
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4796, 4))) = v742 + int32(4792)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 48, 4))) = v742
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 88, 4)))
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 92, 4)))
	v758 = v756 + v757
	v759 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 0, 1))) = uint8(v744)
	F__Z9lex_startP3THD(m, v715)
	mBase = m.M
	v763 = m.ExcPending
	if v763 != 0 {
		goto L36
	} else {
		goto L158
	}
L158:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 2340, 4))) = v764
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4058, 4))) = v766 | int32(32)
	v770 = int32(20)
	v774 = int32(36)
	v778 = int32(52)
	v782 = int32(68)
	base.Simd_p_fx780(m, v714, v742)
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 96, 4))) = v786
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4058, 4))) = v766 | int32(96)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 100, 4))) = v788
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 2360, 4)))
	if v793 != 0 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v794 = v793
	goto L161
L160:
	;
	v794 = v714
	goto L161
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 2360, 4))) = v794
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 88, 4)))
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 92, 4)))
	v798 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 100, 1))))
	v799 = m.G0
	v801 = v799 - int32(192)
	m.G0 = v801
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 120, 8))) = int64(0)
	v806 = v801 + int32(128)
	v807, v807__h = 0x0, 0x0
	v808 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 48, 4))) = v808
	base.Simd_p_v128_store(m, v806, int32(32), v807, v807__h)
	base.Simd_p_v128_store(m, v806, int32(16), v807, v807__h)
	base.Simd_p_v128_store(m, v806, v808, v807, v807__h)
	goto L162
L162:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 180, 8))) = int64(12884901889)
	v820 = v801 + int32(120)
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 10560, 4)))
	goto L165
L163:
	;
	F__ZN10Yacc_stateD2Ev(m, v820)
	mBase = m.M
	v894 = m.ExcPending
	if v894 != 0 {
		goto L36
	} else {
		goto L182
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 10560, 4))) = v821
	v892 = base.B2i32(v887 != int32(0))
	goto L163
L165:
	;
	v825 = F__ZN16Lex_input_stream4initEP3THDPcm(m, v801+int32(4), v715, v796, v797)
	mBase = m.M
	v826 = m.ExcPending
	if v826 != 0 {
		goto L167
	} else {
		goto L168
	}
L166:
	;
	v887 = base.B2i32(v874 != int32(0))
	goto L164
L167:
	;
	v877 = int32(m.ExcTag)
	v878 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v801
	F__ZN10Yacc_stateD2Ev(m, v820)
	mBase = m.M
	v882 = m.ExcPending
	if v882 != 0 {
		goto L36
	} else {
		goto L181
	}
L168:
	;
	if v825 != 0 {
		v892 = int32(1)
		goto L163
	} else {
		goto L169
	}
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 10560, 4))) = v801 + int32(4)
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 2768, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 2768, 4))) = v830
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 2760, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 2760, 4))) = v832
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 2764, 4)))
	if v830 != 0 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v837 = v834
	goto L172
L171:
	;
	v837 = v742 + int32(2760)
	goto L172
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 2764, 4))) = v837
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 4396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4396, 4))) = v839
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 4400, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4400, 4))) = v841
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 4444, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4444, 4))) = v843
	v845 = int32(4456)
	base.Simd_p_fx781(m, v714, v742)
	v849 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 4448, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4448, 8))) = v849
	v851 = int32(4492)
	v855 = int32(4476)
	base.Simd_p_fx782(m, v714, v742)
	v859 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 96, 4))) = v859
	v861 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 88, 1))))
	if v798 != 0 {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v866 = int32(2)
	goto L175
L174:
	;
	v866 = v859
	goto L175
L175:
	;
	v867 = v861&int32(249) | v866
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 88, 1))) = uint8(v867)
	v869 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 1881, 1))))
	if v869&int32(2) != 0 {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v872 = F__Z8ORAparseP3THD(m, v715)
	mBase = m.M
	v873 = m.ExcPending
	if v873 != 0 {
		goto L167
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	v874 = F__Z10MYSQLparseP3THD(m, v715)
	mBase = m.M
	v875 = m.ExcPending
	if v875 != 0 {
		goto L167
	} else {
		goto L180
	}
L179:
	;
	v887 = v872
	goto L164
L180:
	;
	goto L166
L181:
	;
	{
		m.ExcTag = uint32(v877)
		m.ExcVals[0] = uint64(v878)
		m.ExcPending = 1
	}
	goto L36
L182:
	;
	m.G0 = v801 + int32(192)
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 88, 4)))
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 92, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898+v899)), 0, 1))) = uint8(v759)
	if v892 != 0 {
		v1007 = v741
		goto L183
	} else {
		goto L184
	}
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 48, 4))) = v714
	v1027 = v1007
	goto L156
L184:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 132, 4)))
	v904 = v742 + int32(120)
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 240, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 0, 4))) = v907
	if v907 != 0 {
		goto L186
	} else {
		goto L187
	}
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 132, 4))) = v902
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 1544, 4))) = v918
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4058, 4)))
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4058, 4))) = v920&int32(-65) | v923&int32(64)
	v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 8, 4)))
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 12, 4)))
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 124, 4)))
	v931 = F__ZN3LEX25resolve_references_to_cteEP10TABLE_LISTPS1_P18st_select_lex_unit(m, v742, v928, v929, v930)
	mBase = m.M
	v932 = m.ExcPending
	if v932 != 0 {
		goto L36
	} else {
		goto L189
	}
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v907)), 4, 4))) = v904
	goto L188
L187:
	;
	goto L188
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 4, 4))) = v905 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 12, 4))) = v904
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 8, 4))) = v905
	goto L185
L189:
	;
	if v931 != 0 {
		v1007 = v741
		goto L183
	} else {
		goto L190
	}
L190:
	;
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 8, 4)))
	if v933 == int32(0) {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 96, 4))) = v959
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 100, 4))) = v961
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 1540, 4))) = v596
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 2324, 4)))
	v969 = v964
	goto L196
L192:
	;
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 8, 4))) = v96 + int32(4)
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 104, 4)))
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v940)), 12, 4))) = v941
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 8, 4)))
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	if v944 != 0 {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 8, 4))) = v945
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 0, 4))) = v943
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 8, 4))) = v948
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v948)), 0, 4))) = v944
	goto L191
L194:
	;
	goto L195
L195:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 8, 4))) = v951
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 0, 4))) = v943
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 12, 4))) = v954
	goto L191
L196:
	;
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 16, 4)))
	if v984 != 0 {
		v969 = v984
		goto L196
	} else {
		goto L198
	}
L197:
	;
	v986 = v714 + int32(2324)
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 16, 4))) = v987
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987)), 20, 4))) = v969 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 20, 4))) = v986
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 2324, 4))) = v964
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4396, 4))) = int32(0)
	F__Z7lex_endP3LEX(m, v742)
	mBase = m.M
	v997 = m.ExcPending
	if v997 != 0 {
		goto L36
	} else {
		goto L199
	}
L198:
	;
	goto L197
L199:
	;
	v1007 = v904
	goto L183
L200:
	;
	return int32(1)
L201:
	;
	goto L202
L202:
	;
	v1062 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 224, 4))) = v1062
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 24, 4))) = v1062
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4))) = int32(27473544)
	v1072 = v1056
	goto L117
L203:
	;
	v1092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 512, 4)))
	v1093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 528, 4)))
	v1099 = v1091
	v1103 = v1092
	v1107 = v1093
	goto L206
L204:
	;
	goto L205
L205:
	;
	goto L116
L206:
	;
	v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1099)), 12, 4)))
	if v1113 != 0 {
		goto L208
	} else {
		goto L209
	}
L207:
	;
	goto L205
L208:
	;
	v1118 = v1113
	v1123 = v1103
	v1127 = v1107
	goto L211
L209:
	;
	v1149 = v1103
	v1153 = v1107
	goto L210
L210:
	;
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1099)), 0, 4)))
	if v1159 != 0 {
		v1099 = v1159
		v1103 = v1149
		v1107 = v1153
		goto L206
	} else {
		goto L214
	}
L211:
	;
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118)), 528, 4)))
	v1134 = v1127 + v1133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 528, 4))) = v1134
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118)), 512, 4)))
	v1137 = v1123 + v1136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 512, 4))) = v1137
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1118)), 0, 4)))
	if v1139 != 0 {
		v1118 = v1139
		v1123 = v1137
		v1127 = v1134
		goto L211
	} else {
		goto L213
	}
L212:
	;
	v1149 = v1137
	v1153 = v1134
	goto L210
L213:
	;
	goto L212
L214:
	;
	goto L207
L215:
	;
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 80, 4))) = v1210 + int32(1)
	goto L15
L216:
	;
	v1202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 200, 8)))
	if v1202 == int64(0) {
		goto L215
	} else {
		goto L217
	}
L217:
	;
	v1205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 56, 8)))
	if v1205&v1202 != int64(0) {
		goto L15
	} else {
		goto L218
	}
L218:
	;
	goto L215
L219:
	;
	goto L14
}
func F__ZN3LEX25sp_body_finalize_functionEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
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
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	v8 = m.G0
	v10 = v8 - int32(576)
	m.G0 = v10
	v12 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v15 = F__ZN7sp_head26is_not_allowed_in_functionEPKc(m, v13, int32(8550935))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 != 0 {
			v132 = v12
			m.G0 = v10 + int32(576)
			return v132
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4)))
			v22 = v20 & int32(16384)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 248, 4)))
			if v23 == int32(2) {
				if v22 == int32(0) {
					v32 = int32(4106)
					v33 = int32(0)
					F_my_error(m, v32, v33, v33)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						v38 = int32(1)
						if v38 != 0 {
							v132 = v12
							m.G0 = v10 + int32(576)
							return v132
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 80, 1))))
							if v40&int32(1) == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 572, 4))) = v39 + int32(20)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = int32(16437196)
								v50 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 1))) = uint8(v50)
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
								if v52 != 0 {
									v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 8)))
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v54
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(46)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v52
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = base.I64_rotl(v53, int64(32))
									v63 = v10 + int32(60)
									v68 = F_my_snprintf(m, v63, int32(512), int32(8505069), v10+int32(16))
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										return int32(0)
									} else {
										v71 = v63
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v71
										F_my_error(m, int32(1320), int32(0), v10)
										mBase = m.M
										v77 = m.ExcPending
										if v77 != 0 {
											return int32(0)
										} else {
											v132 = v12
											m.G0 = v10 + int32(576)
											return v132
										}
									}
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 4)))
									v71 = v70
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v71
									F_my_error(m, int32(1320), int32(0), v10)
									mBase = m.M
									v77 = m.ExcPending
									if v77 != 0 {
										return int32(0)
									} else {
										v132 = v12
										m.G0 = v10 + int32(576)
										return v132
									}
								}
							} else {
								v78 = F__ZN7sp_head21check_unresolved_gotoEv(m, v39)
								mBase = m.M
								v79 = m.ExcPending
								if v79 != 0 {
									return int32(0)
								} else {
									if v78 != 0 {
										v132 = v12
										m.G0 = v10 + int32(576)
										return v132
									} else {
										v80 = int32(0)
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
										if v85 < v80 {
											v88 = int32(52)
										} else {
											v88 = int32(56)
										}
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v88)), 0, 4)))
										F__ZN7sp_head12set_stmt_endEP3THDPKc(m, v81, l1, v90)
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return int32(0)
										} else {
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
											v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 464, 1))))
											if v95 == int32(1) {
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
												if l1 != 0 {
													v102 = l1 + int32(12)
												} else {
													v102 = int32(0)
												}
												F__ZN11Query_arena15set_query_arenaEPS_(m, v93, v102)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4))) = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v98
												v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 2320, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v107
												v109 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 464, 1))) = uint8(v109)
											} else {
											}
											v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
											v114 = v112 + int32(28)
											v115 = F__Z18is_native_functionP3THDPK25st_mysql_const_lex_string(m, l1, v114)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												return int32(0)
											} else {
												if v115 == int32(0) {
													v132 = v80
													m.G0 = v10 + int32(576)
													return v132
												} else {
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 2340, 4)))
													v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v122
													F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1585), v121, v10+int32(48))
													mBase = m.M
													v129 = m.ExcPending
													if v129 != 0 {
														return int32(0)
													} else {
														v132 = v80
														m.G0 = v10 + int32(576)
														return v132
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
					v38 = int32(0)
					if v38 != 0 {
						v132 = v12
						m.G0 = v10 + int32(576)
						return v132
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
						v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 80, 1))))
						if v40&int32(1) == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 572, 4))) = v39 + int32(20)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = int32(16437196)
							v50 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 1))) = uint8(v50)
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
							if v52 != 0 {
								v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 8)))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v54
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(46)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v52
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = base.I64_rotl(v53, int64(32))
								v63 = v10 + int32(60)
								v68 = F_my_snprintf(m, v63, int32(512), int32(8505069), v10+int32(16))
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									v71 = v63
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v71
									F_my_error(m, int32(1320), int32(0), v10)
									mBase = m.M
									v77 = m.ExcPending
									if v77 != 0 {
										return int32(0)
									} else {
										v132 = v12
										m.G0 = v10 + int32(576)
										return v132
									}
								}
							} else {
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 4)))
								v71 = v70
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v71
								F_my_error(m, int32(1320), int32(0), v10)
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									return int32(0)
								} else {
									v132 = v12
									m.G0 = v10 + int32(576)
									return v132
								}
							}
						} else {
							v78 = F__ZN7sp_head21check_unresolved_gotoEv(m, v39)
							mBase = m.M
							v79 = m.ExcPending
							if v79 != 0 {
								return int32(0)
							} else {
								if v78 != 0 {
									v132 = v12
									m.G0 = v10 + int32(576)
									return v132
								} else {
									v80 = int32(0)
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
									if v85 < v80 {
										v88 = int32(52)
									} else {
										v88 = int32(56)
									}
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v88)), 0, 4)))
									F__ZN7sp_head12set_stmt_endEP3THDPKc(m, v81, l1, v90)
									mBase = m.M
									v92 = m.ExcPending
									if v92 != 0 {
										return int32(0)
									} else {
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 464, 1))))
										if v95 == int32(1) {
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
											if l1 != 0 {
												v102 = l1 + int32(12)
											} else {
												v102 = int32(0)
											}
											F__ZN11Query_arena15set_query_arenaEPS_(m, v93, v102)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4))) = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v98
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 2320, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v107
											v109 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 464, 1))) = uint8(v109)
										} else {
										}
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
										v114 = v112 + int32(28)
										v115 = F__Z18is_native_functionP3THDPK25st_mysql_const_lex_string(m, l1, v114)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
											return int32(0)
										} else {
											if v115 == int32(0) {
												v132 = v80
												m.G0 = v10 + int32(576)
												return v132
											} else {
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 2340, 4)))
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v122
												F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1585), v121, v10+int32(48))
												mBase = m.M
												v129 = m.ExcPending
												if v129 != 0 {
													return int32(0)
												} else {
													v132 = v80
													m.G0 = v10 + int32(576)
													return v132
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
				if v22 != 0 {
					v32 = int32(4105)
					v33 = int32(0)
					F_my_error(m, v32, v33, v33)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						v38 = int32(1)
						if v38 != 0 {
							v132 = v12
							m.G0 = v10 + int32(576)
							return v132
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 80, 1))))
							if v40&int32(1) == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 572, 4))) = v39 + int32(20)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = int32(16437196)
								v50 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 1))) = uint8(v50)
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
								if v52 != 0 {
									v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 8)))
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v54
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(46)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v52
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = base.I64_rotl(v53, int64(32))
									v63 = v10 + int32(60)
									v68 = F_my_snprintf(m, v63, int32(512), int32(8505069), v10+int32(16))
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										return int32(0)
									} else {
										v71 = v63
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v71
										F_my_error(m, int32(1320), int32(0), v10)
										mBase = m.M
										v77 = m.ExcPending
										if v77 != 0 {
											return int32(0)
										} else {
											v132 = v12
											m.G0 = v10 + int32(576)
											return v132
										}
									}
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 4)))
									v71 = v70
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v71
									F_my_error(m, int32(1320), int32(0), v10)
									mBase = m.M
									v77 = m.ExcPending
									if v77 != 0 {
										return int32(0)
									} else {
										v132 = v12
										m.G0 = v10 + int32(576)
										return v132
									}
								}
							} else {
								v78 = F__ZN7sp_head21check_unresolved_gotoEv(m, v39)
								mBase = m.M
								v79 = m.ExcPending
								if v79 != 0 {
									return int32(0)
								} else {
									if v78 != 0 {
										v132 = v12
										m.G0 = v10 + int32(576)
										return v132
									} else {
										v80 = int32(0)
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
										if v85 < v80 {
											v88 = int32(52)
										} else {
											v88 = int32(56)
										}
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v88)), 0, 4)))
										F__ZN7sp_head12set_stmt_endEP3THDPKc(m, v81, l1, v90)
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return int32(0)
										} else {
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
											v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 464, 1))))
											if v95 == int32(1) {
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
												if l1 != 0 {
													v102 = l1 + int32(12)
												} else {
													v102 = int32(0)
												}
												F__ZN11Query_arena15set_query_arenaEPS_(m, v93, v102)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4))) = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v98
												v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 2320, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v107
												v109 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 464, 1))) = uint8(v109)
											} else {
											}
											v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
											v114 = v112 + int32(28)
											v115 = F__Z18is_native_functionP3THDPK25st_mysql_const_lex_string(m, l1, v114)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												return int32(0)
											} else {
												if v115 == int32(0) {
													v132 = v80
													m.G0 = v10 + int32(576)
													return v132
												} else {
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 2340, 4)))
													v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v122
													F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1585), v121, v10+int32(48))
													mBase = m.M
													v129 = m.ExcPending
													if v129 != 0 {
														return int32(0)
													} else {
														v132 = v80
														m.G0 = v10 + int32(576)
														return v132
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
					v38 = int32(0)
					if v38 != 0 {
						v132 = v12
						m.G0 = v10 + int32(576)
						return v132
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
						v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 80, 1))))
						if v40&int32(1) == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 572, 4))) = v39 + int32(20)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = int32(16437196)
							v50 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 1))) = uint8(v50)
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
							if v52 != 0 {
								v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 8)))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v54
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(46)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v52
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = base.I64_rotl(v53, int64(32))
								v63 = v10 + int32(60)
								v68 = F_my_snprintf(m, v63, int32(512), int32(8505069), v10+int32(16))
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									v71 = v63
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v71
									F_my_error(m, int32(1320), int32(0), v10)
									mBase = m.M
									v77 = m.ExcPending
									if v77 != 0 {
										return int32(0)
									} else {
										v132 = v12
										m.G0 = v10 + int32(576)
										return v132
									}
								}
							} else {
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 4)))
								v71 = v70
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v71
								F_my_error(m, int32(1320), int32(0), v10)
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									return int32(0)
								} else {
									v132 = v12
									m.G0 = v10 + int32(576)
									return v132
								}
							}
						} else {
							v78 = F__ZN7sp_head21check_unresolved_gotoEv(m, v39)
							mBase = m.M
							v79 = m.ExcPending
							if v79 != 0 {
								return int32(0)
							} else {
								if v78 != 0 {
									v132 = v12
									m.G0 = v10 + int32(576)
									return v132
								} else {
									v80 = int32(0)
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
									if v85 < v80 {
										v88 = int32(52)
									} else {
										v88 = int32(56)
									}
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v88)), 0, 4)))
									F__ZN7sp_head12set_stmt_endEP3THDPKc(m, v81, l1, v90)
									mBase = m.M
									v92 = m.ExcPending
									if v92 != 0 {
										return int32(0)
									} else {
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 464, 1))))
										if v95 == int32(1) {
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
											if l1 != 0 {
												v102 = l1 + int32(12)
											} else {
												v102 = int32(0)
											}
											F__ZN11Query_arena15set_query_arenaEPS_(m, v93, v102)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4))) = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v98
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 2320, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v107
											v109 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 464, 1))) = uint8(v109)
										} else {
										}
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
										v114 = v112 + int32(28)
										v115 = F__Z18is_native_functionP3THDPK25st_mysql_const_lex_string(m, l1, v114)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
											return int32(0)
										} else {
											if v115 == int32(0) {
												v132 = v80
												m.G0 = v10 + int32(576)
												return v132
											} else {
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 2340, 4)))
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v122
												F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1585), v121, v10+int32(48))
												mBase = m.M
												v129 = m.ExcPending
												if v129 != 0 {
													return int32(0)
												} else {
													v132 = v80
													m.G0 = v10 + int32(576)
													return v132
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
func F__ZN3LEX26sp_block_init_package_bodyEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2352, 4)))
	v11 = F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E(m, v4, l1, int32(16786528), v7, int32(1), v4+int32(200))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
		v16 = F__ZN11sp_pcontext12push_contextEP3THDP7sp_headNS_10enum_scopeE(m, v13, l1, v14, int32(2))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4))) = v16
			return
		}
	}
}
func F__ZN3LEX28create_item_query_expressionEP3THDP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4076, 4)))
	if v13 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v13
		v15 = int32(0)
		F_my_error(m, int32(1970), v15, v11)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v126 = v15
			m.G0 = v11 + int32(16)
			return v126
		}
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
		if v22 != 0 {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v22<<(uint(int32(2))%32)+int32(2800))), 0, 4)))
			if v28 != 0 {
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1620, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v29
				if v29 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = l2
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = l0 + int32(1620)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1620, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = l0 + int32(1608)
				v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1648, 1))))
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 1))))
				v41 = v39 | v40
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1648, 1))) = uint8(v41)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
				if v43 != 0 {
					v49 = v43
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 44, 4))) = l0 + int32(1652)
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						if v55 != 0 {
							v49 = v55
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2136, 4)))
				v70 = v64
				v72 = v65
				v73 = l2
				for {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 12, 4)))
					if v74 != 0 {
						v78 = v74
						v79 = v70
						v81 = v72
						for {
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 528, 4)))
							v84 = v83 + v81
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2136, 4))) = v84
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 512, 4)))
							v87 = v86 + v79
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 4))) = v87
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
							if v89 != 0 {
								v78 = v89
								v79 = v87
								v81 = v84
								continue
							} else {
								break
							}
							break
						}
						v94 = v87
						v96 = v84
					} else {
						v94 = v70
						v96 = v72
					}
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
					if v98 != 0 {
						v70 = v94
						v72 = v96
						v73 = v98
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1620, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v29
			if v29 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = l2
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = l0 + int32(1620)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1620, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = l0 + int32(1608)
			v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1648, 1))))
			v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 1))))
			v41 = v39 | v40
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1648, 1))) = uint8(v41)
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			if v43 != 0 {
				v49 = v43
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 44, 4))) = l0 + int32(1652)
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
					if v55 != 0 {
						v49 = v55
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2136, 4)))
			v70 = v64
			v72 = v65
			v73 = l2
			for {
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 12, 4)))
				if v74 != 0 {
					v78 = v74
					v79 = v70
					v81 = v72
					for {
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 528, 4)))
						v84 = v83 + v81
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2136, 4))) = v84
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 512, 4)))
						v87 = v86 + v79
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 4))) = v87
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
						if v89 != 0 {
							v78 = v89
							v79 = v87
							v81 = v84
							continue
						} else {
							break
						}
						break
					}
					v94 = v87
					v96 = v84
				} else {
					v94 = v70
					v96 = v72
				}
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
				if v98 != 0 {
					v70 = v94
					v72 = v96
					v73 = v98
					continue
				} else {
					break
				}
				break
			}
		}
		v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v109 = F_alloc_root(m, v107, int32(232))
		mBase = m.M
		v110 = m.ExcPending
		if v110 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			mBase = m.M
			v116 = m.ExcPending
			if v116 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v109 == int32(0) {
				v126 = int32(0)
				m.G0 = v11 + int32(16)
				return v126
			} else {
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
				v121 = F__ZN24Item_singlerow_subselectC2EP3THDP13st_select_lex(m, v109, l1, v120)
				mBase = m.M
				v122 = m.ExcPending
				if v122 != 0 {
					return int32(0)
				} else {
					v126 = v121
					m.G0 = v11 + int32(16)
					return v126
				}
			}
		}
	}
}
func F__ZN3LEX29stmt_uninstall_plugin_by_nameERK14DDL_options_stRK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = l0 + int32(3168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = int64(0)
	v16 = F_my_hrtime(m)
	mBase = m.M
	v18 = base.I64_div_u_s(v16, int64(1000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v22 = v20 | v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v22
	v24 = int32(18)
	v25 = v22 & v24
	if v25 == v24 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(8732235)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8785130)
		F_my_error(m, int32(1221), int32(0), v8)
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return int32(0)
		} else {
			m.G0 = v8 + int32(16)
			return base.B2i32(v25 == int32(18))
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(112)
		v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2404, 8))) = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2396, 8))) = v40
		m.G0 = v8 + int32(16)
		return base.B2i32(v25 == int32(18))
	}
}
func F__ZN3LEX29which_check_option_applicableEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v4 - int32(4) {
	case 0, 1, 2, 3, 26, 36, 37, 67, 68:
		v8 = int32(1)
	default:
		v8 = int32(0)
	}
	return v8
}
func F__ZN3LEX31push_select_for_ext_parens_tailEP18st_select_lex_unitb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v135 int32
	_ = v135
	v4 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if v8 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 4)))
		v10 = v9
	} else {
		v10 = v7
	}
	v11 = m.G0
	if l2 == int32(0) {
		v79 = v10
		v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
		if base.Ui32(int32(64)) <= base.Ui32(v82) {
			v86 = int32(0)
			F_my_error(m, int32(1473), v86, v86)
			mBase = m.M
			v89 = m.ExcPending
			if v89 != 0 {
				return int32(0)
			} else {
				return int32(0)
			}
		} else {
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
			v95 = F_alloc_root(m, v93, int32(8))
			mBase = m.M
			v96 = m.ExcPending
			if v96 != 0 {
				m.ExcPending = 0
				m.G0 = v11
				F__ZSt9terminatev(m)
				mBase = m.M
				v102 = m.ExcPending
				if v102 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v95 == int32(0) {
					return int32(0)
				} else {
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v79 + int32(44)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v107
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4)))
					if v112 == l0+int32(2792) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v95
					} else {
					}
					v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
					v118 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v117 + v118
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v95
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v79
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v123 + v118
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v117<<(uint(int32(2))%32))), 2804, 4))) = v79
					v135 = v79
					return v135
				}
			}
		}
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 496, 1))))
		if v14&int32(4) == int32(0) {
			v79 = v10
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
			if base.Ui32(int32(64)) <= base.Ui32(v82) {
				v86 = int32(0)
				F_my_error(m, int32(1473), v86, v86)
				mBase = m.M
				v89 = m.ExcPending
				if v89 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			} else {
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
				v95 = F_alloc_root(m, v93, int32(8))
				mBase = m.M
				v96 = m.ExcPending
				if v96 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v102 = m.ExcPending
					if v102 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v95 == int32(0) {
						return int32(0)
					} else {
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v79 + int32(44)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v107
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4)))
						if v112 == l0+int32(2792) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v95
						} else {
						}
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
						v118 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v117 + v118
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v95
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v79
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v123 + v118
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v117<<(uint(int32(2))%32))), 2804, 4))) = v79
						v135 = v79
						return v135
					}
				}
			}
		} else {
			v19 = F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit(m, l0, l1)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				if v19 == int32(0) {
					v135 = v4
					return v135
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
					if v25 == int32(0) {
						v28 = F__ZN3LEX10alloc_unitEv(m, l0)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							if v28 == int32(0) {
								v135 = v4
								return v135
							} else {
								v32 = v28
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4))) = v19
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v32 + int32(12)
								v38 = v19
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v32
									v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 1))))
									v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 1))))
									v46 = v44 | v45
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 1))) = uint8(v46)
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
									if v48 != 0 {
										v38 = v48
										continue
									} else {
										break
									}
									break
								}
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
								if v49 == int32(0) {
									v79 = v19
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
									if base.Ui32(int32(64)) <= base.Ui32(v82) {
										v86 = int32(0)
										F_my_error(m, int32(1473), v86, v86)
										mBase = m.M
										v89 = m.ExcPending
										if v89 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
										v95 = F_alloc_root(m, v93, int32(8))
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v102 = m.ExcPending
											if v102 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v95 == int32(0) {
												return int32(0)
											} else {
												v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v79 + int32(44)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v107
												v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4)))
												if v112 == l0+int32(2792) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v95
												} else {
												}
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
												v118 = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v117 + v118
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v95
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v79
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v123 + v118
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v117<<(uint(int32(2))%32))), 2804, 4))) = v79
												v135 = v79
												return v135
											}
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1440, 4))) = int32(0)
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
									if v55 != 0 {
										v57 = v55
										for {
											v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 41, 1))))
											if v62&int32(1) != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1440, 4))) = v57
											} else {
											}
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
											if v66 != 0 {
												v57 = v66
												continue
											} else {
												break
											}
											break
										}
									} else {
									}
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
									v74 = F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD(m, v32, v73)
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										if v74 != 0 {
											v135 = v4
											return v135
										} else {
											v79 = v19
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
											if base.Ui32(int32(64)) <= base.Ui32(v82) {
												v86 = int32(0)
												F_my_error(m, int32(1473), v86, v86)
												mBase = m.M
												v89 = m.ExcPending
												if v89 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											} else {
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
												v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
												v95 = F_alloc_root(m, v93, int32(8))
												mBase = m.M
												v96 = m.ExcPending
												if v96 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v102 = m.ExcPending
													if v102 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v95 == int32(0) {
														return int32(0)
													} else {
														v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v79 + int32(44)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v107
														v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4)))
														if v112 == l0+int32(2792) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v95
														} else {
														}
														v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
														v118 = int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v117 + v118
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v95
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v79
														v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v123 + v118
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v117<<(uint(int32(2))%32))), 2804, 4))) = v79
														v135 = v79
														return v135
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v32 = v25
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4))) = v19
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v32 + int32(12)
						v38 = v19
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v32
							v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 1))))
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 1))))
							v46 = v44 | v45
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 1))) = uint8(v46)
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
							if v48 != 0 {
								v38 = v48
								continue
							} else {
								break
							}
							break
						}
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
						if v49 == int32(0) {
							v79 = v19
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
							if base.Ui32(int32(64)) <= base.Ui32(v82) {
								v86 = int32(0)
								F_my_error(m, int32(1473), v86, v86)
								mBase = m.M
								v89 = m.ExcPending
								if v89 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
								v95 = F_alloc_root(m, v93, int32(8))
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v102 = m.ExcPending
									if v102 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v95 == int32(0) {
										return int32(0)
									} else {
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v79 + int32(44)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v107
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4)))
										if v112 == l0+int32(2792) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v95
										} else {
										}
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
										v118 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v117 + v118
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v95
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v79
										v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v123 + v118
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v117<<(uint(int32(2))%32))), 2804, 4))) = v79
										v135 = v79
										return v135
									}
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1440, 4))) = int32(0)
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
							if v55 != 0 {
								v57 = v55
								for {
									v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 41, 1))))
									if v62&int32(1) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1440, 4))) = v57
									} else {
									}
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
									if v66 != 0 {
										v57 = v66
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
							v74 = F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD(m, v32, v73)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return int32(0)
							} else {
								if v74 != 0 {
									v135 = v4
									return v135
								} else {
									v79 = v19
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
									if base.Ui32(int32(64)) <= base.Ui32(v82) {
										v86 = int32(0)
										F_my_error(m, int32(1473), v86, v86)
										mBase = m.M
										v89 = m.ExcPending
										if v89 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
										v95 = F_alloc_root(m, v93, int32(8))
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v102 = m.ExcPending
											if v102 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v95 == int32(0) {
												return int32(0)
											} else {
												v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v79 + int32(44)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v107
												v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4)))
												if v112 == l0+int32(2792) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v95
												} else {
												}
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
												v118 = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v117 + v118
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v95
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v79
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v123 + v118
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v117<<(uint(int32(2))%32))), 2804, 4))) = v79
												v135 = v79
												return v135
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
func F__ZN3LEX31sp_handler_declaration_finalizeEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v124, v124__h uint64
	_, _ = v124, v124__h
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 200, 4)))
	if v11 == int32(18586424) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v28 = int32(0)
	goto L3
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 200, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 208, 4)))
	v19 = v17 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 208, 4))) = v19
	if v19 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if l2 == int32(1) {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 204, 4))) = v10 + int32(200)
	goto L6
L5:
	;
	goto L6
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v28 = v26
	goto L3
L7:
	;
	return v159
L8:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	F__ZN7sp_head9backpatchEP8sp_label(m, v146, v28)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L17
	} else {
		goto L42
	}
L9:
	;
	if v33 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L10:
	;
	goto L13
L11:
	;
	goto L12
L12:
	;
	goto L19
L13:
	;
	v33 = F_alloc_root(m, v29, int32(60))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L9
L17:
	;
	return int32(0)
L18:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L19:
	;
	v44 = F_alloc_root(m, v29, int32(60))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v44 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L17
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L24:
	;
	return int32(1)
L25:
	;
	goto L26
L26:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 2352, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v59 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4))) = v59
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 2))) = uint16(v59)
	v67 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v67
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 8))) = int64(0)
	v72, v72__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v44, int32(40), v72, v72__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 4))) = int32(17033572)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(17033504)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 64, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 56, 4))) = v79 + v80
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v84 = F__ZN7sp_head9add_instrEP8sp_instr(m, v83, v44)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L17
	} else {
		goto L27
	}
L27:
	;
	if v84 != 0 {
		v159 = v67
		goto L7
	} else {
		goto L28
	}
L28:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v91 = v86
	goto L29
L29:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 200, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	if v97 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v102 = F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label(m, v87, l1, v44, v97)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L17
	} else {
		goto L35
	}
L31:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 36, 4)))
	if v100 != 0 {
		v91 = v100
		goto L29
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	goto L33
L35:
	;
	if v102 != 0 {
		v159 = v67
		goto L7
	} else {
		goto L36
	}
L36:
	;
	goto L8
L37:
	;
	return int32(1)
L38:
	;
	goto L39
L39:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 2352, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v111 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4))) = v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 28, 4))) = v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 4))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4))) = v111
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 2))) = uint16(v111)
	v119 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v119
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 8))) = int64(0)
	v124, v124__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v33, int32(40), v124, v124__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 36, 4))) = int32(17033572)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(17033504)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 64, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 4))) = v131 + v132
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v136 = F__ZN7sp_head9add_instrEP8sp_instr(m, v135, v33)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L17
	} else {
		goto L40
	}
L40:
	;
	if v136 != 0 {
		v159 = v119
		goto L7
	} else {
		goto L41
	}
L41:
	;
	goto L8
L42:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v150 = F__ZN11sp_pcontext11pop_contextEv(m, v149)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L17
	} else {
		goto L43
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4))) = v150
	v159 = int32(0)
	goto L7
}
func F__ZN3LEX33sp_variable_declarations_finalizeEP3THDiPK17Column_definitionP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	v9 = int32(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 348, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v10, l1, l0, l2, l3)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v46 = v9
			return v46
		} else {
			v17 = F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string(m, l0, l1, l2, l4, l5)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				if v17 != 0 {
					v46 = v9
					return v46
				} else {
					v19 = int32(0)
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4))) = v19
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2336, 4)))
					if v24 == int32(18586424) {
						v46 = v19
						return v46
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2336, 4))) = v27
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2344, 4)))
						v31 = v29 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2344, 4))) = v31
						if v31 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2340, 4))) = v23 + int32(2336)
						} else {
						}
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
						if v38 == int32(0) {
							v46 = v19
							return v46
						} else {
							v41 = F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m, l1, v38)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								v46 = v41
								return v46
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX34create_and_link_Item_trigger_fieldEP3THDPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v99 int64
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int64
	_ = v126
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v133 int64
	_ = v133
	var v135 int64
	_ = v135
	var v137 int64
	_ = v137
	var v143 int64
	_ = v143
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v178, v178__h uint64
	_, _ = v178, v178__h
	var v181 int64
	_ = v181
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	v4 = l3
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4492, 1))))
	v15 = v13 & int32(7)
	if v4 != 0 {
		if v4 == int32(0) {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v47 = F_alloc_root(m, v45, int32(224))
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				m.ExcPending = 0
				m.G0 = v11
				F__ZSt9terminatev(m)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v55 = int32(0)
				if v47 == v55 {
					v205 = v55
				} else {
					v58 = int32(0)
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
					v62 = int32(16786520)
					v66, v66__h = 0x0, 0x0
					v67 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = v67
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 10, 1))) = uint8(v58)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 2))) = uint16(v58)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v58
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16260496)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = int32(6)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4))) = v67
					base.Simd_p_v128_store(m, v47, int32(32), v66, v66__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 2))) = uint16(v58)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 8))) = int64(-72057594037927932)
					v90 = int32(61)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 76, 1))) = uint8(v90)
					if v76&int32(4096) != 0 {
						v96 = int32(223)
					} else {
						v96 = int32(255)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4))) = v96
					v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 60, 8))) = v99
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 52, 8))) = v99
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = v102
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v47
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2320, 4)))
					if v106 == int32(0) {
					} else {
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 560, 4)))
						v110 = int32(1)
						if base.Ui32(v110) < base.Ui32(v109-v110) {
						} else {
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 512, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 512, 4))) = v114 + int32(1)
						}
					}
					v118 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 80, 4))) = v118
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16261360)
					v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 2))))
					v124 = v122 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 2))) = uint16(v124)
					v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 84, 8))) = v126
					v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 8))) = v128
					v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 108, 4))) = v61
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 100, 8))) = v130
					v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 112, 8))) = v133
					v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 120, 8))) = v135
					v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 144, 4))) = int32(131071)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 136, 8))) = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 128, 8))) = v137
					v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 172, 4))) = v118
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 148, 4))) = int32(16266812)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16265924)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 52, 8))) = v143
					base.Simd_p_v128_store(m, v47, int32(152), v66, v66__h)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 168, 1))) = uint8(v118)
					v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 2320, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = int32(2)
					if v156 == v118 {
					} else {
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 560, 4)))
						if v161 == int32(1) {
						} else {
							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 528, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 528, 4))) = v164 + int32(1)
						}
					}
					v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 70, 2))))
					v170 = v168 | int32(4)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 70, 2))) = uint16(v170)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 176, 4))) = int32(16302036)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 148, 4))) = int32(16301996)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16301100)
					v178, v178__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v47, int32(180), v178, v178__h)
					v181 = int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 216, 8))) = v181
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 208, 8))) = v181
					v185 = int32(1)
					v187 = base.B2i32(v44 != v58) | (v4 ^ v185)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 200, 1))) = uint8(v187)
					v189 = int32(65535)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 198, 2))) = uint16(v189)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 196, 1))) = uint8(v4)
					v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2504, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2504, 4))) = v193 + v185
					v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2512, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v47
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2512, 4))) = v47 + int32(184)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 184, 4))) = int32(0)
					v205 = v47
				}
				m.G0 = v11 + int32(32)
				return v205
			}
		} else {
			if v15 != int32(4) {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v47 = F_alloc_root(m, v45, int32(224))
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v55 = int32(0)
					if v47 == v55 {
						v205 = v55
					} else {
						v58 = int32(0)
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
						v62 = int32(16786520)
						v66, v66__h = 0x0, 0x0
						v67 = int32(18521900)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = v67
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 10, 1))) = uint8(v58)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 2))) = uint16(v58)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v58
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16260496)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = int32(6)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4))) = v67
						base.Simd_p_v128_store(m, v47, int32(32), v66, v66__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 2))) = uint16(v58)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 8))) = int64(-72057594037927932)
						v90 = int32(61)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 76, 1))) = uint8(v90)
						if v76&int32(4096) != 0 {
							v96 = int32(223)
						} else {
							v96 = int32(255)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4))) = v96
						v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 60, 8))) = v99
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 52, 8))) = v99
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = v102
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v47
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2320, 4)))
						if v106 == int32(0) {
						} else {
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 560, 4)))
							v110 = int32(1)
							if base.Ui32(v110) < base.Ui32(v109-v110) {
							} else {
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 512, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 512, 4))) = v114 + int32(1)
							}
						}
						v118 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 80, 4))) = v118
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16261360)
						v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 2))))
						v124 = v122 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 2))) = uint16(v124)
						v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 84, 8))) = v126
						v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 8))) = v128
						v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 108, 4))) = v61
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 100, 8))) = v130
						v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 112, 8))) = v133
						v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 120, 8))) = v135
						v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 144, 4))) = int32(131071)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 136, 8))) = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 128, 8))) = v137
						v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 172, 4))) = v118
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 148, 4))) = int32(16266812)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16265924)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 52, 8))) = v143
						base.Simd_p_v128_store(m, v47, int32(152), v66, v66__h)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 168, 1))) = uint8(v118)
						v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 2320, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = int32(2)
						if v156 == v118 {
						} else {
							v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 560, 4)))
							if v161 == int32(1) {
							} else {
								v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 528, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 528, 4))) = v164 + int32(1)
							}
						}
						v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 70, 2))))
						v170 = v168 | int32(4)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 70, 2))) = uint16(v170)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 176, 4))) = int32(16302036)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 148, 4))) = int32(16301996)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16301100)
						v178, v178__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v47, int32(180), v178, v178__h)
						v181 = int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 216, 8))) = v181
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 208, 8))) = v181
						v185 = int32(1)
						v187 = base.B2i32(v44 != v58) | (v4 ^ v185)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 200, 1))) = uint8(v187)
						v189 = int32(65535)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 198, 2))) = uint16(v189)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 196, 1))) = uint8(v4)
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
						v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2504, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2504, 4))) = v193 + v185
						v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2512, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v47
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2512, 4))) = v47 + int32(184)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 184, 4))) = int32(0)
						v205 = v47
					}
					m.G0 = v11 + int32(32)
					return v205
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(8773723)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8722058)
				v39 = int32(0)
				F_my_error(m, int32(1363), v39, v11)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					v205 = v39
					m.G0 = v11 + int32(32)
					return v205
				}
			}
		}
	} else {
		if v15 != int32(1) {
			if v4 == int32(0) {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v47 = F_alloc_root(m, v45, int32(224))
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v55 = int32(0)
					if v47 == v55 {
						v205 = v55
					} else {
						v58 = int32(0)
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
						v62 = int32(16786520)
						v66, v66__h = 0x0, 0x0
						v67 = int32(18521900)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = v67
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 10, 1))) = uint8(v58)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 2))) = uint16(v58)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v58
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16260496)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = int32(6)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4))) = v67
						base.Simd_p_v128_store(m, v47, int32(32), v66, v66__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 2))) = uint16(v58)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 8))) = int64(-72057594037927932)
						v90 = int32(61)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 76, 1))) = uint8(v90)
						if v76&int32(4096) != 0 {
							v96 = int32(223)
						} else {
							v96 = int32(255)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4))) = v96
						v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 60, 8))) = v99
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 52, 8))) = v99
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = v102
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v47
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2320, 4)))
						if v106 == int32(0) {
						} else {
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 560, 4)))
							v110 = int32(1)
							if base.Ui32(v110) < base.Ui32(v109-v110) {
							} else {
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 512, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 512, 4))) = v114 + int32(1)
							}
						}
						v118 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 80, 4))) = v118
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16261360)
						v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 2))))
						v124 = v122 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 2))) = uint16(v124)
						v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 84, 8))) = v126
						v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 8))) = v128
						v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 108, 4))) = v61
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 100, 8))) = v130
						v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 112, 8))) = v133
						v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 120, 8))) = v135
						v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 144, 4))) = int32(131071)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 136, 8))) = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 128, 8))) = v137
						v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 172, 4))) = v118
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 148, 4))) = int32(16266812)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16265924)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 52, 8))) = v143
						base.Simd_p_v128_store(m, v47, int32(152), v66, v66__h)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 168, 1))) = uint8(v118)
						v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 2320, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = int32(2)
						if v156 == v118 {
						} else {
							v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 560, 4)))
							if v161 == int32(1) {
							} else {
								v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 528, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 528, 4))) = v164 + int32(1)
							}
						}
						v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 70, 2))))
						v170 = v168 | int32(4)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 70, 2))) = uint16(v170)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 176, 4))) = int32(16302036)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 148, 4))) = int32(16301996)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16301100)
						v178, v178__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v47, int32(180), v178, v178__h)
						v181 = int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 216, 8))) = v181
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 208, 8))) = v181
						v185 = int32(1)
						v187 = base.B2i32(v44 != v58) | (v4 ^ v185)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 200, 1))) = uint8(v187)
						v189 = int32(65535)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 198, 2))) = uint16(v189)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 196, 1))) = uint8(v4)
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
						v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2504, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2504, 4))) = v193 + v185
						v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2512, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v47
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2512, 4))) = v47 + int32(184)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 184, 4))) = int32(0)
						v205 = v47
					}
					m.G0 = v11 + int32(32)
					return v205
				}
			} else {
				if v15 != int32(4) {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v47 = F_alloc_root(m, v45, int32(224))
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v55 = int32(0)
						if v47 == v55 {
							v205 = v55
						} else {
							v58 = int32(0)
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
							v62 = int32(16786520)
							v66, v66__h = 0x0, 0x0
							v67 = int32(18521900)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = v67
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 10, 1))) = uint8(v58)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 2))) = uint16(v58)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v58
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16260496)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = int32(6)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4))) = v67
							base.Simd_p_v128_store(m, v47, int32(32), v66, v66__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 2))) = uint16(v58)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 8))) = int64(-72057594037927932)
							v90 = int32(61)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 76, 1))) = uint8(v90)
							if v76&int32(4096) != 0 {
								v96 = int32(223)
							} else {
								v96 = int32(255)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4))) = v96
							v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 60, 8))) = v99
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 52, 8))) = v99
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = v102
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v47
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2320, 4)))
							if v106 == int32(0) {
							} else {
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 560, 4)))
								v110 = int32(1)
								if base.Ui32(v110) < base.Ui32(v109-v110) {
								} else {
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 512, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 512, 4))) = v114 + int32(1)
								}
							}
							v118 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 80, 4))) = v118
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16261360)
							v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 2))))
							v124 = v122 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 2))) = uint16(v124)
							v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 84, 8))) = v126
							v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 8))) = v128
							v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 108, 4))) = v61
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 100, 8))) = v130
							v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 112, 8))) = v133
							v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 120, 8))) = v135
							v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 144, 4))) = int32(131071)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 136, 8))) = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 128, 8))) = v137
							v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 172, 4))) = v118
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 148, 4))) = int32(16266812)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16265924)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 52, 8))) = v143
							base.Simd_p_v128_store(m, v47, int32(152), v66, v66__h)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 168, 1))) = uint8(v118)
							v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 2320, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = int32(2)
							if v156 == v118 {
							} else {
								v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 560, 4)))
								if v161 == int32(1) {
								} else {
									v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 528, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 528, 4))) = v164 + int32(1)
								}
							}
							v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 70, 2))))
							v170 = v168 | int32(4)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 70, 2))) = uint16(v170)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 176, 4))) = int32(16302036)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 148, 4))) = int32(16301996)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16301100)
							v178, v178__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v47, int32(180), v178, v178__h)
							v181 = int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 216, 8))) = v181
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 208, 8))) = v181
							v185 = int32(1)
							v187 = base.B2i32(v44 != v58) | (v4 ^ v185)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 200, 1))) = uint8(v187)
							v189 = int32(65535)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 198, 2))) = uint16(v189)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 196, 1))) = uint8(v4)
							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2504, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2504, 4))) = v193 + v185
							v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2512, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v47
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 2512, 4))) = v47 + int32(184)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 184, 4))) = int32(0)
							v205 = v47
						}
						m.G0 = v11 + int32(32)
						return v205
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(8773723)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8722058)
					v39 = int32(0)
					F_my_error(m, int32(1363), v39, v11)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						return int32(0)
					} else {
						v205 = v39
						m.G0 = v11 + int32(32)
						return v205
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(8724877)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(8786913)
			v22 = int32(0)
			F_my_error(m, int32(1363), v22, v11+int32(16))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v205 = v22
				m.G0 = v11 + int32(32)
				return v205
			}
		}
	}
}
func F__ZN3LEX37sp_variable_declarations_row_finalizeEP3THDiP19Row_definition_listP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	v8 = int32(1)
	v9 = F__ZN22Type_handler_composite37sp_variable_declarations_row_finalizeEP3THDP3LEXiP19Row_definition_list(m, l1, l0, l2, l3)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 != 0 {
			v42 = v8
			return v42
		} else {
			v13 = F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string(m, l0, l1, l2, l4, l5)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				if v13 != 0 {
					v42 = v8
					return v42
				} else {
					v15 = int32(0)
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = v15
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2336, 4)))
					if v20 == int32(18586424) {
						v42 = v15
						return v42
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2336, 4))) = v23
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2344, 4)))
						v27 = v25 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2344, 4))) = v27
						if v27 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2340, 4))) = v19 + int32(2336)
						} else {
						}
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
						if v34 == int32(0) {
							v42 = v15
							return v42
						} else {
							v37 = F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m, l1, v34)
							mBase = m.M
							v38 = m.ExcPending
							if v38 != 0 {
								return int32(0)
							} else {
								v42 = v37
								return v42
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX44add_tail_to_query_expression_body_ext_parensEP18st_select_lex_unitP20Lex_order_limit_lockP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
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
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	if v7 == int32(0) {
		v14 = int32(0)
	} else {
		v12 = v7 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v12
		v14 = v12
	}
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
	if v15 == int32(18586424) {
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v18
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
		v22 = v20 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v22
		if v22 != 0 {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = l0 + int32(2792)
		}
	}
	if v14 == int32(0) {
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v30 & int32(-16777217)
		v42 = l0 + int32(1608)
	} else {
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v14<<(uint(int32(2))%32)+int32(2800))), 0, 4)))
		v42 = v41
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v42
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v44 != l1 {
		v121 = l3
		F__ZN20Lex_order_limit_lock6set_toEP13st_select_lex(m, l2, v121)
		mBase = m.M
		v125 = m.ExcPending
		if v125 != 0 {
			return int32(0)
		} else {
			v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
			v131 = v126
			return v131
		}
	} else {
		v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 496, 1))))
		if v46&int32(4) == int32(0) {
			v121 = l3
			F__ZN20Lex_order_limit_lock6set_toEP13st_select_lex(m, l2, v121)
			mBase = m.M
			v125 = m.ExcPending
			if v125 != 0 {
				return int32(0)
			} else {
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
				v131 = v126
				return v131
			}
		} else {
			v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 432, 1))))
			if v51 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l3 + int32(396)
				v121 = l3
				F__ZN20Lex_order_limit_lock6set_toEP13st_select_lex(m, l2, v121)
				mBase = m.M
				v125 = m.ExcPending
				if v125 != 0 {
					return int32(0)
				} else {
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
					v131 = v126
					return v131
				}
			} else {
				v57 = int32(0)
				if l1 == v57 {
					v131 = v57
					return v131
				} else {
					v60 = F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit(m, l0, l1)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return int32(0)
					} else {
						if v60 == int32(0) {
							v131 = v57
							return v131
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
							if v66 == int32(0) {
								v69 = F__ZN3LEX10alloc_unitEv(m, l0)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return int32(0)
								} else {
									if v69 == int32(0) {
										v131 = v57
										return v131
									} else {
										v73 = v69
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 12, 4))) = v60
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v73 + int32(12)
										v82 = v60
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4))) = v73
											v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 1))))
											v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 40, 1))))
											v87 = v85 | v86
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 1))) = uint8(v87)
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
											if v89 != 0 {
												v82 = v89
												continue
											} else {
												break
											}
											break
										}
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
										if v90 == int32(0) {
											v121 = v60
											F__ZN20Lex_order_limit_lock6set_toEP13st_select_lex(m, l2, v121)
											mBase = m.M
											v125 = m.ExcPending
											if v125 != 0 {
												return int32(0)
											} else {
												v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
												v131 = v126
												return v131
											}
										} else {
											v93 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1440, 4))) = v93
											v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 12, 4)))
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
											if v97 != 0 {
												v103 = v97
												for {
													v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 41, 1))))
													if v104&int32(1) != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1440, 4))) = v103
													} else {
													}
													v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
													if v108 != 0 {
														v103 = v108
														continue
													} else {
														break
													}
													break
												}
											} else {
											}
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
											v116 = F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD(m, v73, v115)
											mBase = m.M
											v117 = m.ExcPending
											if v117 != 0 {
												return int32(0)
											} else {
												if v116 != 0 {
													v131 = v93
													return v131
												} else {
													v121 = v60
													F__ZN20Lex_order_limit_lock6set_toEP13st_select_lex(m, l2, v121)
													mBase = m.M
													v125 = m.ExcPending
													if v125 != 0 {
														return int32(0)
													} else {
														v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
														v131 = v126
														return v131
													}
												}
											}
										}
									}
								}
							} else {
								v73 = v66
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 12, 4))) = v60
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v73 + int32(12)
								v82 = v60
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4))) = v73
									v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 1))))
									v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 40, 1))))
									v87 = v85 | v86
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 1))) = uint8(v87)
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
									if v89 != 0 {
										v82 = v89
										continue
									} else {
										break
									}
									break
								}
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
								if v90 == int32(0) {
									v121 = v60
									F__ZN20Lex_order_limit_lock6set_toEP13st_select_lex(m, l2, v121)
									mBase = m.M
									v125 = m.ExcPending
									if v125 != 0 {
										return int32(0)
									} else {
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
										v131 = v126
										return v131
									}
								} else {
									v93 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1440, 4))) = v93
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 12, 4)))
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
									if v97 != 0 {
										v103 = v97
										for {
											v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 41, 1))))
											if v104&int32(1) != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1440, 4))) = v103
											} else {
											}
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
											if v108 != 0 {
												v103 = v108
												continue
											} else {
												break
											}
											break
										}
									} else {
									}
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
									v116 = F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD(m, v73, v115)
									mBase = m.M
									v117 = m.ExcPending
									if v117 != 0 {
										return int32(0)
									} else {
										if v116 != 0 {
											v131 = v93
											return v131
										} else {
											v121 = v60
											F__ZN20Lex_order_limit_lock6set_toEP13st_select_lex(m, l2, v121)
											mBase = m.M
											v125 = m.ExcPending
											if v125 != 0 {
												return int32(0)
											} else {
												v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
												v131 = v126
												return v131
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
func F__ZN3LEX47add_primary_to_query_expression_body_ext_parensEP18st_select_lex_unitP13st_select_lex15sub_select_typeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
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
	var v105 int32
	_ = v105
	v6 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if v10 == v6 {
		v82 = v9
		v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		if v84 == int32(0) {
			v95 = l2
			v96 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v82, v95, l3, l4)
			mBase = m.M
			v97 = m.ExcPending
			if v97 != 0 {
				return int32(0)
			} else {
				v105 = v96
				return v105
			}
		} else {
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
			if v88 == int32(0) {
				v95 = l2
				v96 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v82, v95, l3, l4)
				mBase = m.M
				v97 = m.ExcPending
				if v97 != 0 {
					return int32(0)
				} else {
					v105 = v96
					return v105
				}
			} else {
				v91 = F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit(m, l0, v84)
				mBase = m.M
				v92 = m.ExcPending
				if v92 != 0 {
					return int32(0)
				} else {
					if v91 != 0 {
						v95 = v91
						v96 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v82, v95, l3, l4)
						mBase = m.M
						v97 = m.ExcPending
						if v97 != 0 {
							return int32(0)
						} else {
							v105 = v96
							return v105
						}
					} else {
						return int32(0)
					}
				}
			}
		}
	} else {
		v13 = F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit(m, l0, l1)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 == int32(0) {
				v105 = v6
				return v105
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
				if v19 == int32(0) {
					v22 = F__ZN3LEX10alloc_unitEv(m, l0)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						if v22 == int32(0) {
							v105 = v6
							return v105
						} else {
							v26 = v22
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v13
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v26 + int32(12)
							v32 = v13
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = v26
								v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 1))))
								v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 1))))
								v42 = v40 | v41
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 1))) = uint8(v42)
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
								if v44 != 0 {
									v32 = v44
									continue
								} else {
									break
								}
								break
							}
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							if v45 == int32(0) {
								v82 = v13
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
								if v84 == int32(0) {
									v95 = l2
									v96 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v82, v95, l3, l4)
									mBase = m.M
									v97 = m.ExcPending
									if v97 != 0 {
										return int32(0)
									} else {
										v105 = v96
										return v105
									}
								} else {
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
									if v88 == int32(0) {
										v95 = l2
										v96 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v82, v95, l3, l4)
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											return int32(0)
										} else {
											v105 = v96
											return v105
										}
									} else {
										v91 = F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit(m, l0, v84)
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return int32(0)
										} else {
											if v91 != 0 {
												v95 = v91
												v96 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v82, v95, l3, l4)
												mBase = m.M
												v97 = m.ExcPending
												if v97 != 0 {
													return int32(0)
												} else {
													v105 = v96
													return v105
												}
											} else {
												return int32(0)
											}
										}
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1440, 4))) = int32(0)
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
								if v51 != 0 {
									v53 = v51
									for {
										v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 41, 1))))
										if v60&int32(1) != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1440, 4))) = v53
										} else {
										}
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
										if v64 != 0 {
											v53 = v64
											continue
										} else {
											break
										}
										break
									}
								} else {
								}
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
								v74 = F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD(m, v26, v73)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									if v74 != 0 {
										v105 = v6
										return v105
									} else {
										v82 = v13
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
										if v84 == int32(0) {
											v95 = l2
											v96 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v82, v95, l3, l4)
											mBase = m.M
											v97 = m.ExcPending
											if v97 != 0 {
												return int32(0)
											} else {
												v105 = v96
												return v105
											}
										} else {
											v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
											if v88 == int32(0) {
												v95 = l2
												v96 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v82, v95, l3, l4)
												mBase = m.M
												v97 = m.ExcPending
												if v97 != 0 {
													return int32(0)
												} else {
													v105 = v96
													return v105
												}
											} else {
												v91 = F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit(m, l0, v84)
												mBase = m.M
												v92 = m.ExcPending
												if v92 != 0 {
													return int32(0)
												} else {
													if v91 != 0 {
														v95 = v91
														v96 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v82, v95, l3, l4)
														mBase = m.M
														v97 = m.ExcPending
														if v97 != 0 {
															return int32(0)
														} else {
															v105 = v96
															return v105
														}
													} else {
														return int32(0)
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
					v26 = v19
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v13
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v26 + int32(12)
					v32 = v13
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = v26
						v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 1))))
						v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 1))))
						v42 = v40 | v41
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 1))) = uint8(v42)
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						if v44 != 0 {
							v32 = v44
							continue
						} else {
							break
						}
						break
					}
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					if v45 == int32(0) {
						v82 = v13
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						if v84 == int32(0) {
							v95 = l2
							v96 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v82, v95, l3, l4)
							mBase = m.M
							v97 = m.ExcPending
							if v97 != 0 {
								return int32(0)
							} else {
								v105 = v96
								return v105
							}
						} else {
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
							if v88 == int32(0) {
								v95 = l2
								v96 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v82, v95, l3, l4)
								mBase = m.M
								v97 = m.ExcPending
								if v97 != 0 {
									return int32(0)
								} else {
									v105 = v96
									return v105
								}
							} else {
								v91 = F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit(m, l0, v84)
								mBase = m.M
								v92 = m.ExcPending
								if v92 != 0 {
									return int32(0)
								} else {
									if v91 != 0 {
										v95 = v91
										v96 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v82, v95, l3, l4)
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											return int32(0)
										} else {
											v105 = v96
											return v105
										}
									} else {
										return int32(0)
									}
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1440, 4))) = int32(0)
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
						if v51 != 0 {
							v53 = v51
							for {
								v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 41, 1))))
								if v60&int32(1) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1440, 4))) = v53
								} else {
								}
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
								if v64 != 0 {
									v53 = v64
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
						v74 = F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD(m, v26, v73)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							if v74 != 0 {
								v105 = v6
								return v105
							} else {
								v82 = v13
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
								if v84 == int32(0) {
									v95 = l2
									v96 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v82, v95, l3, l4)
									mBase = m.M
									v97 = m.ExcPending
									if v97 != 0 {
										return int32(0)
									} else {
										v105 = v96
										return v105
									}
								} else {
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
									if v88 == int32(0) {
										v95 = l2
										v96 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v82, v95, l3, l4)
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											return int32(0)
										} else {
											v105 = v96
											return v105
										}
									} else {
										v91 = F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit(m, l0, v84)
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return int32(0)
										} else {
											if v91 != 0 {
												v95 = v91
												v96 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v82, v95, l3, l4)
												mBase = m.M
												v97 = m.ExcPending
												if v97 != 0 {
													return int32(0)
												} else {
													v105 = v96
													return v105
												}
											} else {
												return int32(0)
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
func F__ZN3THD12get_rcontextERK16sp_rcontext_addr(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32) int32)(m, v3, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZN3THD13reset_globalsEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v2 = int32(0)
	v4 = l0 + int32(5244)
	v5 = F___pthread_mutex_lock(m, v4)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4))) = v2
	v8 = F___pthread_mutex_unlock(m, v4)
	mBase = m.M
	v10 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4))) = int32(0)
	return
}
func F__ZN3THD13store_globalsEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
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
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v77 int64
	_ = v77
	var v81 int64
	_ = v81
	var v85 int64
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int64
	_ = v165
	v4 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(372))), 0, 4))) = l0
	v8 = m.G1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(368))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4))) = v11
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 120, 8))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10320, 8)))
	if v16 == int64(0) {
		v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10320, 8))) = v19
		v23 = v15
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 8))) = v16
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
		v23 = v22
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10328, 4))) = int32(0)
	v26 = m.G1
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10308, 4))) = v29
	v32 = l0 + int32(5428)
	v34 = v23 + int32(108)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521872, 0, 4)))
	v37 = int32(0)
	v45 = m.G0
	v46 = int32(48)
	v47 = v45 - v46
	m.G0 = v47
	v49 = F___pthread_self_internal(m)
	mBase = m.M
	v50 = m.G0
	v52 = v50 - v46
	v54 = v52 + int32(16)
	v55 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 8))) = v55
	v58 = v52 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8))) = v55
	v62 = v52 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 8))) = v55
	v66 = v52 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v37
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 8))) = v55
	v72 = v47 + int32(4)
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8))) = v73
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(12))), 0, 8))) = v77
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(20))), 0, 8))) = v81
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(28))), 0, 8))) = v85
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(36))), 0, 4))) = v89
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4))) = base.B2i32(int32(2) < v91)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4))) = v95
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 48, 4)))
	v100 = base.B2i32(v98 == v37)
	if v98 == v37 {
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = v98
		v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 52, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v102
	}
	if v98 == v37 {
		v137 = v47 + int32(44)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v137
		v140 = v36 + int32(-8192)
		if base.Ui32(v140) <= base.Ui32(v36) {
			v143 = v140
		} else {
			v143 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v137 - v143
	} else {
		v112 = v47 + int32(4)
		v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 4)))
		if v113 == int32(0) {
			v122 = int32(28)
		} else {
			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(40))), 0, 4))) = v116
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(44))), 0, 4))) = v113 - v116
			v122 = int32(0)
		}
		if v122 == int32(0) {
			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 44, 4)))
			v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v125 + v126
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v125
			if v125 == int32(0) {
				v137 = v47 + int32(44)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v137
				v140 = v36 + int32(-8192)
				if base.Ui32(v140) <= base.Ui32(v36) {
					v143 = v140
				} else {
					v143 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v137 - v143
			} else {
			}
		} else {
			v137 = v47 + int32(44)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v137
			v140 = v36 + int32(-8192)
			if base.Ui32(v140) <= base.Ui32(v36) {
				v143 = v140
			} else {
				v143 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v137 - v143
		}
	}
	m.G0 = v47 + int32(48)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	if v154 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4))) = l0
	} else {
	}
	v157 = l0 + int32(5192)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	if v158 == int32(0) {
		v161 = F__my_thread_var(m)
		mBase = m.M
		v162 = v161
	} else {
		v162 = v158
	}
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = v163
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 120, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 8))) = v165
	return
}
func F__ZN3THD15raise_conditionEPK13Sql_condition(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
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
	var v25 int32
	_ = v25
	var v30 int64
	_ = v30
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 268, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v3
	if v17 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(32)
	return
L2:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1907, 1))))
	if v25&int32(128) == int32(0) {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 688, 4)))
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 8)))
	if v33 != v35 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1952, 8)))
	if v30 == int64(0) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	F__ZN12Warning_info5clearEy(m, v34, v33)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	if v16 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	return
L11:
	;
	goto L9
L12:
	;
	v40 = v16
	goto L14
L13:
	;
	v40 = int32(1105)
	goto L14
L14:
	;
	if v19 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v44 = int32(1000)
	v47 = base.I32_div_u_s(v40-v44, v44)
	v48 = int32(2)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v47<<(uint(v48)%32))), 0, 4)))
	v53 = base.I32_rem_u_s(v40, v44)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v53<<(uint(v48)%32))), 0, 4)))
	v58 = v57
	goto L17
L16:
	;
	v58 = v19
	goto L17
L17:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v59 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v68 = int32(0)
	v69 = int32(268)
	goto L22
L19:
	;
	v93 = l1
	goto L20
L20:
	;
	if v17 != int32(1) {
		v112 = v17
		goto L34
	} else {
		goto L35
	}
L21:
	;
	v93 = v92
	goto L20
L22:
	;
	v73 = int32(1)
	v74 = int32(base.Ui32(v68+v69) >> (uint(v73) % 32))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74*int32(12))), 18627920, 4)))
	v80 = base.B2i32(base.Ui32(v79) < base.Ui32(v40))
	if base.Ui32(v79) < base.Ui32(v40) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v86 = v81 * int32(12)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 18627920, 4)))
	if v40 == v87 {
		goto L31
	} else {
		goto L32
	}
L24:
	;
	v81 = v74 + v73
	goto L26
L25:
	;
	v81 = v68
	goto L26
L26:
	;
	if base.Ui32(v79) < base.Ui32(v40) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v82 = v69
	goto L29
L28:
	;
	v82 = v74
	goto L29
L29:
	;
	if v81 != v82 {
		v68 = v81
		v69 = v82
		goto L22
	} else {
		goto L30
	}
L30:
	;
	goto L23
L31:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(18627920))), 4, 4)))
	v92 = v91
	goto L33
L32:
	;
	v92 = int32(8822430)
	goto L33
L33:
	;
	goto L21
L34:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
	if v113 != 0 {
		v144 = v112
		goto L43
	} else {
		goto L44
	}
L35:
	;
	v96 = int32(1)
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))))
	if v97 != v96 {
		v112 = v96
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 28, 1))))
	if v101 == int32(1) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1882, 1))))
	if v104&int32(64) == int32(0) {
		v112 = v96
		goto L34
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v109 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v109
	v112 = v109
	goto L34
L40:
	;
	goto L39
L41:
	;
	if v227 == int32(0) {
		goto L1
	} else {
		goto L68
	}
L42:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v227 = v223
	goto L41
L43:
	;
	switch v144 {
	case 0, 1:
		goto L55
	case 2:
		goto L54
	default:
		goto L53
	}
L44:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v114 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = int32(0)
	v144 = v112
	goto L43
L46:
	;
	goto L47
L47:
	;
	v122 = v114
	goto L48
L48:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
	v136 = m.T0[v135].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v122, l0, v40, v93, v14+int32(8), v58, v14+int32(4))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L10
	} else {
		goto L50
	}
L49:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v144 = v139
	goto L43
L50:
	;
	if v136 != 0 {
		goto L42
	} else {
		goto L51
	}
L51:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
	if v138 != 0 {
		v122 = v138
		goto L48
	} else {
		goto L52
	}
L52:
	;
	goto L49
L53:
	;
	F__ZN11Query_cache5abortEP3THDP15Query_cache_tls(m, l0, l0+int32(568))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L10
	} else {
		goto L61
	}
L54:
	;
	v153 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v153)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 556, 4)))
	if v155 == int32(5) {
		goto L53
	} else {
		goto L56
	}
L55:
	;
	v151 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10461, 1))) = uint8(v151)
	goto L53
L56:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10064, 8))) = int64(-1)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 556, 4)))
	if v163 != int32(6) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L53
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v40
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v167
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 1))) = uint8(v169)
	v171 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 5, 1))) = uint8(v171)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(16))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v173
	v178 = F_strmake(m, v20+int32(18), v58, int32(511))
	mBase = m.M
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 80, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 556, 4))) = int32(5)
	goto L60
L59:
	;
	goto L60
L60:
	;
	goto L57
L61:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
	if v187 == int32(1) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	if v16 == int32(5) {
		goto L42
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 260, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 1))) = uint8(v196)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v40
	v202 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 17, 1))) = uint8(v202)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v204
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 688, 4)))
	v209 = F__ZN12Warning_info12push_warningEP3THDPK22Sql_condition_identityPKcm(m, v206, l0, v14+int32(12), v58, v194)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L10
	} else {
		goto L67
	}
L65:
	;
	if v16 == int32(1037) {
		goto L42
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v209
	v227 = v209
	goto L41
L68:
	;
	F__ZN13Sql_condition19copy_opt_attributesEPKS_(m, v227, l1)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L10
	} else {
		goto L69
	}
L69:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	goto L1
}
func F__ZN3THD19set_status_var_initEm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v26 int64
	_ = v26
	var v29 int64
	_ = v29
	if l1 != 0 {
		base.MemoryFill(m, l0+int32(2784), int32(0), l1)
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3888, 4))) = int32(1)
	v12 = m.G0
	v13 = int32(16)
	v14 = v12 - v13
	m.G0 = v14
	v17 = F___clock_gettime(m, int32(0), v14)
	mBase = m.M
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
	v19 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))))
	m.G0 = v14 + v13
	v26 = base.I64_div_u_s(v19, int64(1000))
	v29 = base.I64_div_u_s(v18*int64(1000000)+v26, int64(1000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3936, 8))) = v29
	return
}
func F__ZN3THD20open_temporary_tableEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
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
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v104 int64
	_ = v104
	var v112 int32
	_ = v112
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
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v213 int64
	_ = v213
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v285 int64
	_ = v285
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v315 int32
	_ = v315
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int64
	_ = v329
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v379 int64
	_ = v379
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	v9 = m.G0
	v11 = v9 - int32(416)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 616, 4)))
	if v13 == int32(2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(416)
	return v396
L2:
	;
	v396 = int32(0)
	goto L1
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v16 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if v19 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v138 = m.G0
	v140 = v138 - int32(400)
	m.G0 = v140
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v144 != 0 {
		goto L46
	} else {
		goto L47
	}
L6:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1448, 1))))
	if v22 != int32(1) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	if v25 == int32(0) {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v28 == int32(0) {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v33 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v34 = int32(388)
	goto L12
L11:
	;
	v34 = int32(28)
	goto L12
L12:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v34)), 0, 4)))
	if v33 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v41 = int32(380)
	goto L15
L14:
	;
	v41 = int32(20)
	goto L15
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v41)), 0, 4)))
	goto L18
L16:
	;
	goto L27
L17:
	;
	goto L16
L18:
	;
	v46 = v11 + int32(16)
	v47 = v43
	v48 = int32(192)
	goto L21
L20:
	;
	v64 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v64)
	v66 = v55
	goto L17
L21:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v50)
	if v50 == int32(0) {
		v66 = v46
		goto L17
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	v54 = int32(1)
	v55 = v46 + v54
	v59 = v48 - v54
	if v59 != 0 {
		v46 = v55
		v47 = v47 + v54
		v48 = v59
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+int32(1))), 0, 4))) = v100
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+int32(5))), 0, 4))) = uint32(v104)
	v112 = F__ZN3THD20find_temporary_tableEPKcjNS_21Temporary_table_stateE(m, l0, v11+int32(16), v94-v11-int32(7), int32(0))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L34
	} else {
		goto L35
	}
L26:
	;
	goto L25
L27:
	;
	v74 = v66 + int32(1)
	v75 = v36
	v76 = int32(192)
	goto L30
L29:
	;
	v92 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))) = uint8(v92)
	v94 = v83
	goto L26
L30:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v78)
	if v78 == int32(0) {
		v94 = v74
		goto L26
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	v82 = int32(1)
	v83 = v74 + v82
	v87 = v76 - v82
	if v87 != 0 {
		v74 = v83
		v75 = v75 + v82
		v76 = v87
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	return int32(0)
L35:
	;
	if v112 == int32(0) {
		goto L5
	} else {
		goto L36
	}
L36:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10676, 4)))
	if v118 == int32(0) {
		goto L5
	} else {
		goto L37
	}
L37:
	;
	v122 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v118, int32(88), 4)))))
	if v122 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	if v131 != 0 {
		v396 = int32(1)
		goto L1
	} else {
		goto L45
	}
L39:
	;
	v123 = F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m, v118, l0)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L34
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 96, 4)))
	if v125 == int32(0) {
		goto L5
	} else {
		goto L43
	}
L42:
	;
	v131 = v123
	goto L38
L43:
	;
	F__ZN15wait_for_commit18prior_commit_errorEP3THD(m, l0)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L34
	} else {
		goto L44
	}
L44:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 96, 4)))
	v131 = v130
	goto L38
L45:
	;
	goto L5
L46:
	;
	v145 = int32(388)
	goto L48
L47:
	;
	v145 = int32(28)
	goto L48
L48:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v145)), 0, 4)))
	if v144 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v150 = int32(380)
	goto L51
L50:
	;
	v150 = int32(20)
	goto L51
L51:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v150)), 0, 4)))
	goto L54
L52:
	;
	goto L63
L53:
	;
	goto L52
L54:
	;
	v155 = v140
	v156 = v152
	v157 = int32(192)
	goto L57
L56:
	;
	v173 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v173)
	v175 = v164
	goto L53
L57:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))) = uint8(v159)
	if v159 == int32(0) {
		v175 = v155
		goto L53
	} else {
		goto L59
	}
L58:
	;
	goto L56
L59:
	;
	v163 = int32(1)
	v164 = v155 + v163
	v168 = v157 - v163
	if v168 != 0 {
		v155 = v164
		v156 = v156 + v163
		v157 = v168
		goto L57
	} else {
		goto L60
	}
L60:
	;
	goto L58
L61:
	;
	v207 = int32(1)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+v207)), 0, 4))) = v209
	v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(5))), 0, 4))) = uint32(v213)
	v219 = F__ZN3THD20find_temporary_tableEPKcjNS_21Temporary_table_stateE(m, l0, v140, v203-v140+int32(9), v207)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L34
	} else {
		goto L70
	}
L62:
	;
	goto L61
L63:
	;
	v183 = v175 + int32(1)
	v184 = v147
	v185 = int32(192)
	goto L66
L65:
	;
	v201 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))) = uint8(v201)
	v203 = v192
	goto L62
L66:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))) = uint8(v187)
	if v187 == int32(0) {
		v203 = v183
		goto L62
	} else {
		goto L68
	}
L67:
	;
	goto L65
L68:
	;
	v191 = int32(1)
	v192 = v183 + v191
	v196 = v185 - v191
	if v196 != 0 {
		v183 = v192
		v184 = v184 + v191
		v185 = v196
		goto L66
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(12))), 0, 4))) = v219
	v222 = int32(0)
	if v219 == v222 {
		v250 = v222
		goto L71
	} else {
		goto L72
	}
L71:
	;
	m.G0 = v140 + int32(400)
	if v250 != 0 {
		v396 = int32(1)
		goto L1
	} else {
		goto L85
	}
L72:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if v225 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 32, 4))) = l0
	v250 = int32(0)
	goto L71
L74:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1448, 1))))
	if v228 != int32(1) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10676, 4)))
	if v231 == int32(0) {
		goto L73
	} else {
		goto L76
	}
L76:
	;
	v236 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v231, int32(88), 4)))))
	if v236 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	if v245 != 0 {
		v250 = int32(1)
		goto L71
	} else {
		goto L84
	}
L78:
	;
	v237 = F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m, v231, l0)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L34
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 96, 4)))
	if v239 == int32(0) {
		goto L73
	} else {
		goto L82
	}
L81:
	;
	v245 = v237
	goto L77
L82:
	;
	F__ZN15wait_for_commit18prior_commit_errorEP3THD(m, l0)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L34
	} else {
		goto L83
	}
L83:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 96, 4)))
	v245 = v244
	goto L77
L84:
	;
	goto L73
L85:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v254 != 0 {
		v347 = v254
		goto L89
	} else {
		goto L90
	}
L86:
	;
	v379 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 376, 8))) = v379
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v381 | int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4))) = v347
	v386 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 576, 1))) = uint8(v386)
	F__ZN5TABLE4initEP3THDP10TABLE_LIST(m, v347, l0, l1)
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L34
	} else {
		goto L125
	}
L87:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 616, 4)))
	if v365 != int32(1) {
		goto L2
	} else {
		goto L122
	}
L88:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 556, 4)))
	if v360 == int32(5) {
		v396 = int32(1)
		goto L1
	} else {
		goto L121
	}
L89:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1180, 4)))
	if v349 == int32(0) {
		goto L86
	} else {
		goto L119
	}
L90:
	;
	v258 = m.G0
	v260 = v258 - int32(400)
	m.G0 = v260
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v264 != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	if v315 == int32(0) {
		goto L87
	} else {
		goto L109
	}
L92:
	;
	v265 = int32(388)
	goto L94
L93:
	;
	v265 = int32(28)
	goto L94
L94:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v265)), 0, 4)))
	if v264 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v270 = int32(380)
	goto L97
L96:
	;
	v270 = int32(20)
	goto L97
L97:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v270)), 0, 4)))
	v273 = int32(192)
	v274 = F_strmake(m, v260, v272, v273)
	mBase = m.M
	v275 = int32(1)
	v278 = F_strmake(m, v274+v275, v267, v273)
	mBase = m.M
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+v275)), 0, 4))) = v281
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+int32(5))), 0, 4))) = uint32(v285)
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	if v287 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	m.G0 = v260 + int32(400)
	goto L91
L99:
	;
	v315 = int32(0)
	goto L98
L100:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	if v290 == int32(0) {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v295 = v278 - v260 + int32(9)
	v297 = v290
	goto L102
L102:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 848, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 340, 4)))
	if v295 == v302 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	goto L99
L104:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 336, 4)))
	v305 = F_memcmp(m, v304, v260, v295)
	mBase = m.M
	if v305 == int32(0) {
		v315 = v297
		goto L98
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	if v301 != 0 {
		v297 = v301
		goto L102
	} else {
		goto L108
	}
L107:
	;
	goto L106
L108:
	;
	goto L103
L109:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v326 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v327 = int32(388)
	goto L112
L111:
	;
	v327 = int32(28)
	goto L112
L112:
	;
	v329 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v327)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = v329
	v333 = F__ZN3THD20open_temporary_tableEP15TMP_TABLE_SHARERK15Lex_ident_table(m, l0, v315, v11+int32(16))
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L34
	} else {
		goto L113
	}
L113:
	;
	if v333 == int32(0) {
		goto L88
	} else {
		goto L114
	}
L114:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if v337 == int32(0) {
		v347 = v333
		goto L89
	} else {
		goto L115
	}
L115:
	;
	v340 = int32(1)
	v341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 1448, 1))))
	if v341 != v340 {
		v347 = v333
		goto L89
	} else {
		goto L116
	}
L116:
	;
	v344 = F__ZN3THD21wait_for_prior_commitEb(m, l0)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L34
	} else {
		goto L117
	}
L117:
	;
	if v344 != 0 {
		v396 = v340
		goto L1
	} else {
		goto L118
	}
L118:
	;
	v347 = v333
	goto L89
L119:
	;
	v353 = int32(0)
	F_my_error(m, int32(1747), v353, v353)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L34
	} else {
		goto L120
	}
L120:
	;
	v396 = int32(1)
	goto L1
L121:
	;
	goto L87
L122:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 656, 4)))
	if v369 != 0 {
		v396 = int32(0)
		goto L1
	} else {
		goto L123
	}
L123:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v371
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v370
	F_my_error(m, int32(1146), int32(0), v11)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L34
	} else {
		goto L124
	}
L124:
	;
	v396 = int32(1)
	goto L1
L125:
	;
	goto L2
}
func F__ZN3THD20raise_warning_printfEjz(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	v5 = m.G0
	v7 = v5 - int32(528)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(2588))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 524, 4))) = l1
	v16 = F_my_vsnprintf(m, v7, int32(512), v13, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return
	} else {
		F__ZN3THD15raise_conditionEjPKcN21Sql_state_errno_level18enum_warning_levelES1_(m, l0, int32(1647), int32(16782152), int32(1), v7)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			m.G0 = v7 + int32(528)
			return
		}
	}
}
func F__ZN3THD21wait_for_wakeup_readyEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	v5 = l0 + int32(16276)
	v6 = F___pthread_mutex_lock(m, v5)
	mBase = m.M
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16275, 1))))
	if v7 == int32(0) {
		for {
			v16 = F___pthread_cond_timedwait(m, l0+int32(16304), v5, int32(0))
			mBase = m.M
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16275, 1))))
			if v17 != int32(1) {
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v23 = F___pthread_mutex_unlock(m, v5)
	mBase = m.M
	return
}
func F__ZN3THD22rename_temporary_tableEP5TABLEPK25st_mysql_const_lex_stringS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int64
	_ = v76
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v10 = F_alloc_root(m, v6+int32(68), int32(394))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	goto L8
L4:
	;
	goto L5
L5:
	;
	return base.B2i32(v10 == int32(0))
L6:
	;
	goto L17
L7:
	;
	goto L6
L8:
	;
	v18 = v10
	v19 = v15
	v20 = int32(192)
	goto L11
L10:
	;
	v36 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))) = uint8(v36)
	v38 = v27
	goto L7
L11:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v22)
	if v22 == int32(0) {
		v38 = v18
		goto L7
	} else {
		goto L13
	}
L12:
	;
	goto L10
L13:
	;
	v26 = int32(1)
	v27 = v18 + v26
	v31 = v20 - v26
	if v31 != 0 {
		v18 = v27
		v19 = v19 + v26
		v20 = v31
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	v70 = int32(1)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v70)), 0, 4))) = v72
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(5))), 0, 4))) = uint32(v76)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 344, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 340, 4))) = v66 - v10 + int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 336, 4))) = v10
	v84 = F_strlen(m, v10)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 348, 4))) = v84
	v88 = v84 + v10 + v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 352, 4))) = v88
	v90 = F_strlen(m, v88)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 356, 4))) = v90
	goto L5
L16:
	;
	goto L15
L17:
	;
	v46 = v38 + int32(1)
	v47 = v14
	v48 = int32(192)
	goto L20
L19:
	;
	v64 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v64)
	v66 = v55
	goto L16
L20:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v50)
	if v50 == int32(0) {
		v66 = v46
		goto L16
	} else {
		goto L22
	}
L21:
	;
	goto L19
L22:
	;
	v54 = int32(1)
	v55 = v46 + v54
	v59 = v48 - v54
	if v59 != 0 {
		v46 = v55
		v47 = v47 + v54
		v48 = v59
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
}
func F__ZN3THD22reset_slow_query_stateEP19Sub_statement_state(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v6 int64
	_ = v6
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v15 int64
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int64
	_ = v32
	var v37 int32
	_ = v37
	v3, v3__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(10256), v3, v3__h)
	v6 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10096, 8))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10240, 8))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10080, 8))) = v6
	v12, v12__h = 0x100, 0x0
	base.Simd_p_v128_store(m, l0, int32(10220), v12, v12__h)
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3792, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10248, 8))) = v15
	if l1 == int32(0) {
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
		v22 = int32(0)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4396, 4)))
		v28 = base.B2i32(v19&int32(3) == v22) & base.B2i32(v25 != v22)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 278, 1))) = uint8(v28)
		if v28 == v22 {
		} else {
			v32 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10088, 8))) = v32
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10104, 8))) = v32
		}
	}
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1928, 1))))
	if v37&int32(41) != 0 {
		base.MemoryFill(m, l0+int32(5112), int32(0), int32(80))
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5184, 4))) = int32(0)
		return
	}
}
func F__ZN3THD25reset_sub_statement_stateEP19Sub_statement_statej(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v47 int32
	_ = v47
	var v49 int64
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v72 int64
	_ = v72
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int64
	_ = v101
	var v103 int64
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115, v115__h uint64
	_, _ = v115, v115__h
	var v124, v124__h uint64
	_, _ = v124, v124__h
	var v127 int64
	_ = v127
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v142 int64
	_ = v142
	var v146 int32
	_ = v146
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 272, 4))) = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10459, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 276, 1))) = uint8(v12)
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10056, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v14
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10072, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8))) = v16
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8))) = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v21
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9992, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v23
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10008, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = v25
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10544, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 279, 1))) = uint8(v27)
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10256, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 8))) = v29
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10264, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 8))) = v31
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10248, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 8))) = v33
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10096, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 8))) = v35
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8))) = v37
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 268, 4))) = v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4))) = v41
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10080, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 8))) = v43
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10088, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 8))) = v45
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 260, 4))) = v47
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10240, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 4))) = v51
	v56 = l0 + int32(5112)
	base.MemoryCopy(m, l1+int32(176), v56, int32(76))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 4)))
	if v60 != 0 {
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
		v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61<<(uint(int32(2))%32))), 27475920, 4)))
		if v64&int32(1) == int32(0) {
		} else {
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9620, 4)))
			if v69 == int32(2) {
			} else {
				v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v72 & int64(-262145)
			}
		}
	} else {
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9620, 4)))
		if v69 == int32(2) {
		} else {
			v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v72 & int64(-262145)
		}
	}
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 58, 1))))
	if v78&int32(4) == int32(0) {
	} else {
		v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84<<(uint(int32(2))%32))), 27475920, 4)))
		if v87&int32(1) == int32(0) {
		} else {
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9620, 4)))
			if v92 == int32(2) {
			} else {
				v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10552, 8))) = v95
				v97 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10546, 1))) = uint8(v97)
				v99 = int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10544, 2))) = uint16(v99)
			}
		}
	}
	v101 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10072, 8))) = v101
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7192, 8))) = v103 & int64(-131073)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4))) = v107 | l2
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v111 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v111
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10008, 8))) = v101
	v115, v115__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0+int32(10256), v111, v115, v115__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10096, 8))) = v101
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10240, 8))) = v101
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10080, 8))) = v101
	v124, v124__h = 0x100, 0x0
	base.Simd_p_v128_store(m, l0, int32(10220), v124, v124__h)
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3792, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10248, 8))) = v127
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4396, 4)))
	v138 = base.B2i32(v129&int32(3) == v111) & base.B2i32(v135 != v111)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 278, 1))) = uint8(v138)
	if v138 == int32(1) {
		v142 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10088, 8))) = v142
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10104, 8))) = v142
	} else {
	}
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1928, 1))))
	if v146&int32(41) != 0 {
		base.MemoryFill(m, v56, int32(0), int32(80))
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5184, 4))) = int32(0)
		return
	}
}
func F__ZN3THD26set_binlog_flags_for_alterEh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	v2 = l1
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v4 != int32(1) {
		v7 = F__ZN3THD21binlog_setup_trx_dataEv(m, l0)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1233, 1))) = uint8(v2)
			return
		}
	} else {
		return
	}
}
func F__ZN3THD27restore_sub_statement_stateEP19Sub_statement_state(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v49 int64
	_ = v49
	var v50 int64
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	var v66 int64
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v74 int64
	_ = v74
	var v76 int64
	_ = v76
	var v78 int32
	_ = v78
	var v81 int64
	_ = v81
	var v82 int64
	_ = v82
	var v85 int64
	_ = v85
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	var v96 int64
	_ = v96
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v103 int64
	_ = v103
	var v104 int64
	_ = v104
	var v107 int64
	_ = v107
	var v108 int64
	_ = v108
	var v111 int64
	_ = v111
	var v112 int64
	_ = v112
	var v115 int64
	_ = v115
	var v116 int64
	_ = v116
	var v119 int64
	_ = v119
	var v120 int64
	_ = v120
	var v123 int64
	_ = v123
	var v124 int64
	_ = v124
	var v127 int64
	_ = v127
	var v128 int64
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int64
	_ = v141
	var v142 int64
	_ = v142
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	if v6 != 0 {
		v10 = v6
		for {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			if v11 != 0 {
				v10 = v11
				continue
			} else {
				break
			}
			break
		}
		v12 = F__Z20ha_release_savepointP3THDP12st_savepoint(m, l0, v10)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
			v17 = v14
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v19
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v21
			v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v23
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 272, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4))) = v25
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 276, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10459, 1))) = uint8(v27)
			v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9992, 8))) = v29
			v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10008, 8))) = v31
			v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10056, 8))) = v33
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7192, 8))) = v35
			v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10256, 8)))
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10256, 8))) = v39 + v40
			v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10248, 8))) = v43
			v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10096, 8)))
			v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10096, 8))) = v45 + v46
			v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10080, 8)))
			v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10080, 8))) = v49 + v50
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10220, 4)))
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 268, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10220, 4))) = v53 | v54
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10224, 4)))
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10224, 4))) = v57 + v58
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10232, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 260, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10232, 4))) = v61 + v62
			v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10240, 8)))
			v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10240, 8))) = v65 + v66
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10228, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10228, 4))) = v69 + v70
			v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10264, 8)))
			v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 8)))
			if base.Ui64(v74) < base.Ui64(v73) {
				v76 = v73
			} else {
				v76 = v74
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10264, 8))) = v76
			v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 278, 1))))
			if v78 == int32(1) {
				v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10104, 8)))
				v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10104, 8))) = v81 + v82
				v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10088, 8)))
				v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10088, 8))) = v85 + v86
			} else {
			}
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5184, 4)))
			if v89 == int32(0) {
			} else {
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 4)))
				if v92 == int32(0) {
				} else {
					v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5112, 8)))
					v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5112, 8))) = v95 + v96
					v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5120, 8)))
					v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5120, 8))) = v99 + v100
					v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5128, 8)))
					v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5128, 8))) = v103 + v104
					v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5136, 8)))
					v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 200, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5136, 8))) = v107 + v108
					v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5144, 8)))
					v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 208, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5144, 8))) = v111 + v112
					v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5152, 8)))
					v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 216, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5152, 8))) = v115 + v116
					v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5160, 8)))
					v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5160, 8))) = v119 + v120
					v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5168, 8)))
					v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5168, 8))) = v123 + v124
					v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5176, 8)))
					v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5176, 8))) = v127 + v128
				}
			}
			v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
			if v131 == int32(0) {
				v134 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10450, 1))) = uint8(v134)
			} else {
			}
			v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10544, 1))))
			v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 279, 1))))
			if v136 != v137 {
				v139 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10544, 1))) = uint8(v139)
			} else {
			}
			v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10072, 8)))
			v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10072, 8))) = v141 + v142
			return
		}
	} else {
		v17 = v5
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v19
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v21
		v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v23
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 272, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4))) = v25
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 276, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10459, 1))) = uint8(v27)
		v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9992, 8))) = v29
		v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10008, 8))) = v31
		v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10056, 8))) = v33
		v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7192, 8))) = v35
		v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10256, 8)))
		v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10256, 8))) = v39 + v40
		v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10248, 8))) = v43
		v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10096, 8)))
		v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10096, 8))) = v45 + v46
		v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10080, 8)))
		v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10080, 8))) = v49 + v50
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10220, 4)))
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 268, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10220, 4))) = v53 | v54
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10224, 4)))
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10224, 4))) = v57 + v58
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10232, 4)))
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 260, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10232, 4))) = v61 + v62
		v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10240, 8)))
		v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10240, 8))) = v65 + v66
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10228, 4)))
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10228, 4))) = v69 + v70
		v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10264, 8)))
		v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 8)))
		if base.Ui64(v74) < base.Ui64(v73) {
			v76 = v73
		} else {
			v76 = v74
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10264, 8))) = v76
		v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 278, 1))))
		if v78 == int32(1) {
			v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10104, 8)))
			v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10104, 8))) = v81 + v82
			v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10088, 8)))
			v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10088, 8))) = v85 + v86
		} else {
		}
		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5184, 4)))
		if v89 == int32(0) {
		} else {
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 4)))
			if v92 == int32(0) {
			} else {
				v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5112, 8)))
				v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5112, 8))) = v95 + v96
				v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5120, 8)))
				v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5120, 8))) = v99 + v100
				v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5128, 8)))
				v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5128, 8))) = v103 + v104
				v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5136, 8)))
				v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 200, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5136, 8))) = v107 + v108
				v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5144, 8)))
				v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 208, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5144, 8))) = v111 + v112
				v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5152, 8)))
				v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 216, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5152, 8))) = v115 + v116
				v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5160, 8)))
				v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5160, 8))) = v119 + v120
				v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5168, 8)))
				v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5168, 8))) = v123 + v124
				v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5176, 8)))
				v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5176, 8))) = v127 + v128
			}
		}
		v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
		if v131 == int32(0) {
			v134 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10450, 1))) = uint8(v134)
		} else {
		}
		v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10544, 1))))
		v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 279, 1))))
		if v136 != v137 {
			v139 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10544, 1))) = uint8(v139)
		} else {
		}
		v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10072, 8)))
		v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10072, 8))) = v141 + v142
		return
	}
}
func F__ZN3THD28stop_collecting_unit_resultsEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16548, 4)))
	if v3 != 0 {
		F_delete_dynamic(m, v3)
		mBase = m.M
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16548, 4)))
			F_my_free(m, v6)
			mBase = m.M
			v8 = m.ExcPending
			if v8 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16548, 4))) = int32(0)
				return
			}
		}
	} else {
		return
	}
}
func F__ZN3THD29binlog_table_should_be_loggedEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v5 == int32(1) {
		v82 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v82
L2:
	;
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
	if v8&int32(4) == int32(0) {
		v82 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = int32(1)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
	if v14 != v13 {
		v82 = v13
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402848, 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v24 = v18 + int32(200)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 196, 4)))
	if v24 == v25 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v82 = v81
	goto L1
L6:
	;
	v81 = v75
	goto L5
L7:
	;
	v27 = int32(1)
	if v19 == int32(0) {
		v75 = v27
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	if v19 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	v31 = v18 + int32(216)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 212, 4)))
	if v31 == v32 {
		v75 = v27
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v38 = v18 + int32(212)
	goto L12
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v45 = base.B2i32(v41 == v31) | base.B2i32(v41 == int32(0))
	if v45 != 0 {
		v75 = v45
		goto L6
	} else {
		goto L14
	}
L13:
	;
	v75 = v45
	goto L6
L14:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	v49 = F_strcmp(m, v48, v19)
	mBase = m.M
	if v49 != 0 {
		v38 = v41 + int32(8)
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	v81 = int32(1)
	goto L5
L17:
	;
	goto L18
L18:
	;
	v57 = v18 + int32(196)
	goto L19
L19:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v62 = int32(0)
	v64 = base.B2i32(v60 != v24) & base.B2i32(v60 != v62)
	if v64 == v62 {
		v75 = v64
		goto L6
	} else {
		goto L21
	}
L20:
	;
	v75 = v64
	goto L6
L21:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
	v70 = F_strcmp(m, v69, v19)
	mBase = m.M
	if v70 != 0 {
		v57 = v60 + int32(8)
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
}
func F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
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
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	if v9 != 0 {
		v11 = F__Z15ha_commit_transP3THDb(m, l0, int32(0))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
			v16 = F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock(m, l0, v15)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if v16 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v16
					F_my_error(m, int32(1180), int32(0), v7)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						v23 = v16
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = int32(0)
						v27 = F__Z15ha_commit_transP3THDb(m, l0, int32(1))
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return int32(0)
						} else {
							v29 = F__Z19close_thread_tablesP3THD(m, l0)
							mBase = m.M
							v30 = m.ExcPending
							if v30 != 0 {
								return int32(0)
							} else {
								if v27 != 0 {
									v31 = v27
								} else {
									v31 = v23
								}
								v35 = v31
								m.G0 = v7 + int32(16)
								return v35
							}
						}
					}
				} else {
					v23 = v11
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = int32(0)
					v27 = F__Z15ha_commit_transP3THDb(m, l0, int32(1))
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						v29 = F__Z19close_thread_tablesP3THD(m, l0)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return int32(0)
						} else {
							if v27 != 0 {
								v31 = v27
							} else {
								v31 = v23
							}
							v35 = v31
							m.G0 = v7 + int32(16)
							return v35
						}
					}
				}
			}
		}
	} else {
		v35 = int32(0)
		m.G0 = v7 + int32(16)
		return v35
	}
}
func F__ZN3fmt3v1219basic_memory_bufferIcLm500ENS0_6detail9allocatorIcEEE4growERNS2_6bufferIcEEm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = int32(base.Ui32(v7)>>(uint(int32(1))%32)) + v7
	if base.Ui32(v10) < base.Ui32(l1) {
		v12 = l1
	} else {
		v12 = v10
	}
	v13 = F___wrap_malloc(m, v12)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		if v13 != 0 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v15 != 0 {
				base.MemoryCopy(m, v13, v6, v15)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v12
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13
			if l0+int32(16) != v6 {
				if v6 == int32(0) {
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v25 == int32(0) {
					} else {
						v29 = F_malloc_usable_size(m, v6)
						mBase = m.M
						v32 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v29))
					}
				}
				F_dlfree(m, v6)
				mBase = m.M
			} else {
			}
			return
		} else {
			v35 = F___cxa_allocate_exception(m, int32(4))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(8961908)
				F___cxa_throw(m, v35, int32(8962076), int32(53))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
func F__ZN3fmt3v126detail19handle_dynamic_specINS0_7contextEEEvNS0_11arg_id_kindERiRKNS1_7arg_refINT_9char_typeEEERS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v17 int32
	_ = v17
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int64
	_ = v36
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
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
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v175 int64
	_ = v175
	var v186 int64
	_ = v186
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int64
	_ = v231
	var v234 int64
	_ = v234
	var v249 int32
	_ = v249
	switch l0 {
	case 0:
		goto L2
	case 1:
		goto L7
	default:
		goto L6
	}
L1:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8652335))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L44
	} else {
		goto L77
	}
L2:
	;
	return
L3:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	switch v158 - int32(1) {
	case 0:
		goto L63
	case 1:
		goto L48
	case 2:
		goto L62
	case 3:
		goto L61
	case 4:
		goto L60
	case 5:
		goto L59
	case 6:
		goto L58
	case 7:
		goto L57
	case 8:
		goto L56
	case 9:
		goto L55
	case 10:
		goto L54
	case 11:
		goto L53
	case 12:
		goto L52
	case 13:
		goto L51
	case 14:
		goto L50
	default:
		goto L49
	}
L4:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8662419))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L44
	} else {
		goto L45
	}
L5:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4)))
	if v142 != 0 {
		v158 = v142
		v159 = v135
		goto L3
	} else {
		goto L43
	}
L6:
	;
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8)))
	if v36&int64(4611686018427387904) == int64(0) {
		goto L4
	} else {
		goto L14
	}
L7:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8)))
	if v12 < int64(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	if base.Ui32(base.I32_wrap_i64(v12)) <= base.Ui32(v11) {
		goto L4
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	if base.Ui32(int32(14)) < base.Ui32(v11) {
		goto L4
	} else {
		goto L12
	}
L11:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v135 = v17 + v11<<(uint(int32(5))%32)
	goto L5
L12:
	;
	v29 = base.I32_wrap_i64(int64(base.Ui64(v12)>>(uint(base.I64_extend_i32_u(v11<<(uint(int32(2))%32)))%64))) & int32(15)
	if v29 == int32(0) {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v158 = v29
	v159 = v32 + v11<<(uint(int32(4))%32)
	goto L3
L14:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v36 < int64(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v46 = int32(-32)
	goto L17
L16:
	;
	v46 = int32(-16)
	goto L17
L17:
	;
	v47 = v41 + v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	if v48 == int32(0) {
		goto L4
	} else {
		goto L18
	}
L18:
	;
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v54 = base.I32_wrap_i64(int64(base.Ui64(v51) >> (uint(int64(32)) % 64)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v57 = v56
	v64 = v48
	goto L19
L19:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v68 = F_strlen(m, v67)
	mBase = m.M
	if base.Ui32(v68) < base.Ui32(v54) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(4))), 0, 4)))
	if v108 < int32(0) {
		goto L4
	} else {
		goto L36
	}
L21:
	;
	goto L20
L22:
	;
	v70 = v68
	goto L24
L23:
	;
	v70 = v54
	goto L24
L24:
	;
	v71 = int32(0)
	if v70 == v71 {
		v95 = v71
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if base.B2i32(v95 == int32(0))&base.B2i32(v54 == v68) != 0 {
		goto L21
	} else {
		goto L34
	}
L26:
	;
	goto L25
L27:
	;
	v76 = v67
	v77 = base.I32_wrap_i64(v51)
	v78 = v70
	goto L28
L28:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if v82 == v83 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v95 = v82 - v83
	goto L26
L30:
	;
	v85 = int32(1)
	v90 = v78 - v85
	if v90 != 0 {
		v76 = v76 + v85
		v77 = v77 + v85
		v78 = v90
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	v95 = v71
	goto L26
L34:
	;
	v105 = v64 - int32(1)
	if v105 != 0 {
		v57 = v57 + int32(8)
		v64 = v105
		goto L19
	} else {
		goto L35
	}
L35:
	;
	goto L4
L36:
	;
	if v36 < int64(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	if base.Ui32(base.I32_wrap_i64(v36)) <= base.Ui32(v108) {
		goto L4
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(int32(14)) < base.Ui32(v108) {
		goto L4
	} else {
		goto L41
	}
L40:
	;
	v135 = v41 + v108<<(uint(int32(5))%32)
	goto L5
L41:
	;
	v126 = base.I32_wrap_i64(int64(base.Ui64(v36)>>(uint(base.I64_extend_i32_u(v108<<(uint(int32(2))%32)))%64))) & int32(15)
	if v126 == int32(0) {
		goto L4
	} else {
		goto L42
	}
L42:
	;
	v158 = v126
	v159 = v41 + v108<<(uint(int32(4))%32)
	goto L3
L43:
	;
	goto L4
L44:
	;
	return
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L46:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = uint32(v234)
	goto L2
L47:
	;
	if base.Ui64(int64(2147483648)) <= base.Ui64(v231) {
		goto L1
	} else {
		goto L76
	}
L48:
	;
	v231 = base.I64_extend_i32_u(v166)
	goto L47
L49:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8533573))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L44
	} else {
		goto L75
	}
L50:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8533573))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L44
	} else {
		goto L74
	}
L51:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8533573))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L44
	} else {
		goto L73
	}
L52:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8533573))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L44
	} else {
		goto L72
	}
L53:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8533573))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L44
	} else {
		goto L71
	}
L54:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8533573))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L44
	} else {
		goto L70
	}
L55:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8533573))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L44
	} else {
		goto L69
	}
L56:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8533573))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L44
	} else {
		goto L68
	}
L57:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8533573))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L44
	} else {
		goto L67
	}
L58:
	;
	F__ZN3fmt3v1212report_errorEPKc(m, int32(8533573))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L44
	} else {
		goto L66
	}
L59:
	;
	v231 = base.I64_extend_i32_u(v166) | base.I64_extend_i32_u(v167)<<(uint(int64(32))%64)
	goto L47
L60:
	;
	v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 8)))
	if v186 < int64(0) {
		goto L1
	} else {
		goto L65
	}
L61:
	;
	v231 = base.I64_extend_i32_u(v166) | base.I64_extend_i32_u(v167)<<(uint(int64(32))%64)
	goto L47
L62:
	;
	v175 = base.I64_extend_i32_u(v167) << (uint(int64(32)) % 64)
	v231 = v175 | base.I64_extend_i32_u(v166) | v175>>(uint(int64(63))%64)
	goto L47
L63:
	;
	if v166 < int32(0) {
		goto L1
	} else {
		goto L64
	}
L64:
	;
	v234 = base.I64_extend_i32_u(v166)
	goto L46
L65:
	;
	v231 = base.I64_extend_i32_u(v166) | base.I64_extend_i32_u(v167)<<(uint(int64(32))%64)
	goto L47
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L68:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L69:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L70:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L75:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L76:
	;
	v234 = v231
	goto L46
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN3fmt3v126detail5valueINS0_7contextEE13format_customI6StringEEvPvRNS0_13parse_contextIcEERS3_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int64
	_ = v62
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v72 int64
	_ = v72
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int64
	_ = v99
	var v106 int32
	_ = v106
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(80)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 29, 4))) = v4
	v20 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(32768)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 8))) = int64(4294967295)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v29 = int32(1)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v30 == v4 {
		v49 = v28
		v50 = v28
		v51 = v4
		v52 = v29
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v50
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v51 + (v49 - v50)
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v52 != 0 {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v57
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4))) = v58
			v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v62
			F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsE(m, v59, v12+int32(8), v12+int32(24))
			mBase = m.M
			v69 = m.ExcPending
			if v69 != 0 {
				return
			} else {
				m.G0 = v12 + int32(80)
				return
			}
		} else {
			v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 8))) = v70
			v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 8))) = v72
			F__ZN3fmt3v126detail19handle_dynamic_specINS0_7contextEEEvNS0_11arg_id_kindERiRKNS1_7arg_refINT_9char_typeEEERS7_(m, int32(base.Ui32(base.I32_wrap_i64(v72))>>(uint(int32(6))%32))&int32(3), v12-int32(-64), v12+int32(40), l2)
			mBase = m.M
			v84 = m.ExcPending
			if v84 != 0 {
				return
			} else {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4)))
				F__ZN3fmt3v126detail19handle_dynamic_specINS0_7contextEEEvNS0_11arg_id_kindERiRKNS1_7arg_refINT_9char_typeEEERS7_(m, int32(base.Ui32(v85)>>(uint(int32(8))%32))&int32(3), v12+int32(68), v12+int32(48), l2)
				mBase = m.M
				v95 = m.ExcPending
				if v95 != 0 {
					return
				} else {
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 4))) = v57
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4))) = v58
					v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v99
					F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsE(m, v96, v12+int32(16), v12+int32(56))
					mBase = m.M
					v106 = m.ExcPending
					if v106 != 0 {
						return
					} else {
						m.G0 = v12 + int32(80)
						return
					}
				}
			}
		}
	} else {
		v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
		if v33 == int32(125) {
			v49 = v28
			v50 = v28
			v51 = v30
			v52 = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v51 + (v49 - v50)
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v52 != 0 {
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v57
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4))) = v58
				v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v62
				F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsE(m, v59, v12+int32(8), v12+int32(24))
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					return
				} else {
					m.G0 = v12 + int32(80)
					return
				}
			} else {
				v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 8))) = v70
				v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 8))) = v72
				F__ZN3fmt3v126detail19handle_dynamic_specINS0_7contextEEEvNS0_11arg_id_kindERiRKNS1_7arg_refINT_9char_typeEEERS7_(m, int32(base.Ui32(base.I32_wrap_i64(v72))>>(uint(int32(6))%32))&int32(3), v12-int32(-64), v12+int32(40), l2)
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					return
				} else {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4)))
					F__ZN3fmt3v126detail19handle_dynamic_specINS0_7contextEEEvNS0_11arg_id_kindERiRKNS1_7arg_refINT_9char_typeEEERS7_(m, int32(base.Ui32(v85)>>(uint(int32(8))%32))&int32(3), v12+int32(68), v12+int32(48), l2)
					mBase = m.M
					v95 = m.ExcPending
					if v95 != 0 {
						return
					} else {
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 4))) = v57
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4))) = v58
						v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v99
						F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsE(m, v96, v12+int32(16), v12+int32(56))
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return
						} else {
							m.G0 = v12 + int32(80)
							return
						}
					}
				}
			}
		} else {
			v40 = F__ZN3fmt3v126detail18parse_format_specsIcEEPKT_S5_S5_RNS1_20dynamic_format_specsIS3_EERNS0_13parse_contextIS3_EENS1_4typeE(m, v28, v28+v30, v12+int32(24), l1, int32(13))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return
			} else {
				v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 2))))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v49 = v48
				v50 = v40
				v51 = v47
				v52 = base.B2i32(v42&int32(960) == int32(0))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v50
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v51 + (v49 - v50)
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v52 != 0 {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v57
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4))) = v58
					v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v62
					F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsE(m, v59, v12+int32(8), v12+int32(24))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return
					} else {
						m.G0 = v12 + int32(80)
						return
					}
				} else {
					v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 8))) = v70
					v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 8))) = v72
					F__ZN3fmt3v126detail19handle_dynamic_specINS0_7contextEEEvNS0_11arg_id_kindERiRKNS1_7arg_refINT_9char_typeEEERS7_(m, int32(base.Ui32(base.I32_wrap_i64(v72))>>(uint(int32(6))%32))&int32(3), v12-int32(-64), v12+int32(40), l2)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4)))
						F__ZN3fmt3v126detail19handle_dynamic_specINS0_7contextEEEvNS0_11arg_id_kindERiRKNS1_7arg_refINT_9char_typeEEERS7_(m, int32(base.Ui32(v85)>>(uint(int32(8))%32))&int32(3), v12+int32(68), v12+int32(48), l2)
						mBase = m.M
						v95 = m.ExcPending
						if v95 != 0 {
							return
						} else {
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 4))) = v57
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4))) = v58
							v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v99
							F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsE(m, v96, v12+int32(16), v12+int32(56))
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								return
							} else {
								m.G0 = v12 + int32(80)
								return
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3fmt3v126detail6bigint12assign_pow10Ei(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int64
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v107 int64
	_ = v107
	var v109 int64
	_ = v109
	var v112 int64
	_ = v112
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v125 int64
	_ = v125
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int64
	_ = v134
	var v137 int64
	_ = v137
	var v146 int64
	_ = v146
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v274 int32
	_ = v274
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	v3 = int32(0)
	if l1 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = int32(1)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v13
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v17 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(5)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v38 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v21].(func(*base.Module, int32, int32))(m, l0, int32(1))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v27 = v13
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v27
	return
L7:
	;
	return
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v27 = base.B2i32(v24 != int32(0))
	goto L6
L9:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v42].(func(*base.Module, int32, int32))(m, l0, int32(1))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	v48 = int32(1)
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v48
	v53 = int32(base.Ui32(int32(-2147483648))>>(uint(base.I32_clz(l1))%32)) >> (uint(int32(1)) % 32)
	if v53 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v48 = base.B2i32(v45 != int32(0))
	goto L11
L13:
	;
	v60 = v53
	goto L16
L14:
	;
	v188 = v3
	goto L15
L15:
	;
	v197 = base.I32_div_s(l1, int32(32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v188 + v197
	v202 = l1 - v197<<(uint(int32(5))%32)
	if v202 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L16:
	;
	F__ZN3fmt3v126detail6bigint6squareEv(m, l0)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L7
	} else {
		goto L18
	}
L17:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v188 = v185
	goto L15
L18:
	;
	if l1&v60 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v184 = v60 >> (uint(int32(1)) % 32)
	if v184 != 0 {
		v60 = v184
		goto L16
	} else {
		goto L36
	}
L20:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v69 == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	if v69 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	if v146 == int64(0) {
		goto L19
	} else {
		goto L31
	}
L23:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v133 = v130 + v123<<(uint(int32(2))%32)
	v134 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))))
	v137 = v134*int64(5) + v125
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = uint32(v137)
	v146 = int64(base.Ui64(v137) >> (uint(int64(32)) % 64))
	goto L22
L24:
	;
	v123 = int32(0)
	v125 = int64(0)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v85 = int32(4)
	v86 = int32(0)
	v88 = int64(0)
	goto L27
L27:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v96 = v93 + v85 - int32(4)
	v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))))
	v98 = int64(5)
	v100 = v97*v98 + v88
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = uint32(v100)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v103 = v102 + v85
	v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))))
	v107 = int64(32)
	v109 = v104*v98 + int64(base.Ui64(v100)>>(uint(v107)%64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = uint32(v109)
	v112 = int64(base.Ui64(v109) >> (uint(v107) % 64))
	v116 = v86 + int32(2)
	if v69&int32(-2) != v116 {
		v85 = v85 + int32(8)
		v86 = v116
		v88 = v112
		goto L27
	} else {
		goto L29
	}
L28:
	;
	if v69&int32(1) == int32(0) {
		v146 = v112
		goto L22
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	v123 = v116
	v125 = v112
	goto L23
L31:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v156 = v154 + int32(1)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v157) < base.Ui32(v156) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v159].(func(*base.Module, int32, int32))(m, l0, v156)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L7
	} else {
		goto L35
	}
L33:
	;
	v165 = v154
	v166 = v156
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v166
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+v165<<(uint(int32(2))%32))), 0, 4))) = base.I32_wrap_i64(v146)
	goto L19
L35:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v165 = v162
	v166 = v162 + int32(1)
	goto L34
L36:
	;
	goto L17
L37:
	;
	return
L38:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v205 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v209 = int32(32) - v202
	v210 = int32(0)
	if v205 != int32(1) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v274 == int32(0) {
		goto L37
	} else {
		goto L48
	}
L41:
	;
	v221 = int32(4)
	v222 = v210
	v226 = v210
	goto L44
L42:
	;
	v255 = v210
	v259 = v210
	goto L43
L43:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v265 = v262 + v259<<(uint(int32(2))%32)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4))) = v266<<(uint(v202)%32) + v255
	v274 = int32(base.Ui32(v266) >> (uint(v209) % 32))
	goto L40
L44:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v232 = v229 + v221 - int32(4)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v233<<(uint(v202)%32) + v222
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v238 = v237 + v221
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = v239<<(uint(v202)%32) | int32(base.Ui32(v233)>>(uint(v209)%32))
	v246 = int32(base.Ui32(v239) >> (uint(v209) % 32))
	v248 = v226 + int32(2)
	if v205&int32(-2) != v248 {
		v221 = v221 + int32(8)
		v222 = v246
		v226 = v248
		goto L44
	} else {
		goto L46
	}
L45:
	;
	if v205&int32(1) == int32(0) {
		v274 = v246
		goto L40
	} else {
		goto L47
	}
L46:
	;
	goto L45
L47:
	;
	v255 = v246
	v259 = v248
	goto L43
L48:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v285 = v283 + int32(1)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v286) < base.Ui32(v285) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v288].(func(*base.Module, int32, int32))(m, l0, v285)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L7
	} else {
		goto L52
	}
L50:
	;
	v294 = v283
	v295 = v285
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v295
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+v294<<(uint(int32(2))%32))), 0, 4))) = v274
	goto L37
L52:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v294 = v291
	v295 = v291 + int32(1)
	goto L51
}
func F__ZN3fmt3v126detail6bigint6squareEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int64
	_ = v7
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v99 int64
	_ = v99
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
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int64
	_ = v156
	var v158 int64
	_ = v158
	var v166 int32
	_ = v166
	var v168 int64
	_ = v168
	var v169 int64
	_ = v169
	var v171 int64
	_ = v171
	var v175 int64
	_ = v175
	var v178 int64
	_ = v178
	var v180 int64
	_ = v180
	var v183 int64
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v199 int32
	_ = v199
	var v200 int64
	_ = v200
	var v202 int64
	_ = v202
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int64
	_ = v214
	var v218 int64
	_ = v218
	var v220 int64
	_ = v220
	var v232 int64
	_ = v232
	var v235 int64
	_ = v235
	var v240 int32
	_ = v240
	var v245 int64
	_ = v245
	var v249 int64
	_ = v249
	var v252 int32
	_ = v252
	var v255 int64
	_ = v255
	var v257 int32
	_ = v257
	var v265 int64
	_ = v265
	var v267 int64
	_ = v267
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v287 int64
	_ = v287
	var v288 int32
	_ = v288
	var v289 int64
	_ = v289
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v306 int64
	_ = v306
	var v310 int64
	_ = v310
	var v312 int64
	_ = v312
	var v318 int32
	_ = v318
	var v319 int64
	_ = v319
	var v320 int64
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int64
	_ = v338
	var v340 int64
	_ = v340
	var v348 int32
	_ = v348
	var v350 int64
	_ = v350
	var v351 int64
	_ = v351
	var v353 int64
	_ = v353
	var v357 int64
	_ = v357
	var v360 int64
	_ = v360
	var v362 int64
	_ = v362
	var v365 int64
	_ = v365
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v378 int64
	_ = v378
	var v380 int64
	_ = v380
	var v388 int32
	_ = v388
	var v393 int64
	_ = v393
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v450 int32
	_ = v450
	var v468 int32
	_ = v468
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v498 int32
	_ = v498
	var v499 int64
	_ = v499
	var v502 int32
	_ = v502
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v516 int64
	_ = v516
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v542 int64
	_ = v542
	v2 = int32(0)
	v7 = int64(0)
	v17 = m.G0
	v19 = v17 - int32(160)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = int32(7458)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v2
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v29 = l0 + int32(16)
	if v27 == v29 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if base.Ui32(v26) < base.Ui32(v21) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v26
	v33 = v19 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v33
	if v21 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v29
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v27
	v47 = v2
	v48 = v27
	goto L1
L5:
	;
	v47 = v26
	v48 = v33
	goto L1
L6:
	;
	goto L7
L7:
	;
	v38 = v21 << (uint(int32(2)) % 32)
	if v38 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v47 = v26
	v48 = v33
	goto L1
L9:
	;
	goto L10
L10:
	;
	base.MemoryCopy(m, v33, v29, v38)
	v47 = v26
	v48 = v33
	goto L1
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	v50 = int32(1073741823)
	if base.Ui32(v21) <= base.Ui32(v50) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v104 = v26
	v105 = v47
	goto L14
L14:
	;
	if base.Ui32(v21) < base.Ui32(v104) {
		goto L46
	} else {
		goto L47
	}
L15:
	;
	v53 = v50
	goto L17
L16:
	;
	v53 = v21
	goto L17
L17:
	;
	v56 = int32(base.Ui32(v26)>>(uint(int32(1))%32)) + v26
	if base.Ui32(int32(1073741823)) < base.Ui32(v56) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v59 = v53
	goto L20
L19:
	;
	v59 = v56
	goto L20
L20:
	;
	if base.Ui32(v56) < base.Ui32(v21) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v61 = v21
	goto L23
L22:
	;
	v61 = v59
	goto L23
L23:
	;
	v64 = F___wrap_malloc(m, v61<<(uint(int32(2))%32))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	return
L25:
	;
	if v64 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	goto L29
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v64
	if v19+int32(28) != v48 {
		goto L39
	} else {
		goto L40
	}
L29:
	;
	goto L32
L31:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L24
	} else {
		goto L38
	}
L32:
	;
	v69 = F___cxa_allocate_exception(m, int32(4))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(8961908)
	goto L36
L34:
	;
	goto L31
L35:
	;
	goto L33
L36:
	;
	F___cxa_throw(m, v69, int32(8962076), int32(53))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L31
	} else {
		goto L37
	}
L37:
	;
	goto L11
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	if v48 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	v102 = v61
	goto L41
L41:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v104 = v102
	v105 = v103
	goto L14
L42:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	v102 = v101
	goto L41
L43:
	;
	F_dlfree(m, v48)
	mBase = m.M
	goto L42
L44:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v92 == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v96 = F_malloc_usable_size(m, v48)
	mBase = m.M
	v99 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v96))
	goto L43
L46:
	;
	v107 = v21
	goto L48
L47:
	;
	v107 = v104
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v107
	goto L50
L49:
	;
	if base.Ui32(v468) < base.Ui32(v520) {
		goto L113
	} else {
		goto L114
	}
L50:
	;
	v110 = v21 << (uint(int32(1)) % 32)
	if base.Ui32(v105) < base.Ui32(v110) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v520 = v519
	goto L49
L52:
	;
	v498 = int32(m.ExcTag)
	v499 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if v502 != v19+int32(28) {
		goto L106
	} else {
		goto L107
	}
L53:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v112].(func(*base.Module, int32, int32))(m, l0, v110)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L52
	} else {
		goto L56
	}
L54:
	;
	v116 = v105
	goto L55
L55:
	;
	if base.Ui32(v110) < base.Ui32(v116) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v116 = v115
	goto L55
L57:
	;
	v118 = v110
	goto L59
L58:
	;
	v118 = v116
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v118
	if v21 <= int32(0) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	if v21 < v110 {
		goto L78
	} else {
		goto L79
	}
L61:
	;
	v265 = v7
	v267 = v7
	goto L60
L62:
	;
	goto L63
L63:
	;
	v130 = v7
	v132 = v7
	v133 = v2
	v136 = int32(1)
	v138 = int32(-4)
	goto L64
L64:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if v133 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	v265 = v249
	v267 = v255
	goto L60
L66:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+v133<<(uint(int32(2))%32))), 0, 4))) = uint32(v235)
	v245 = int64(32)
	v249 = v232<<(uint(v245)%64) | int64(base.Ui64(v235)>>(uint(v245)%64))
	v252 = int32(1)
	v255 = int64(base.Ui64(v232) >> (uint(v245) % 64))
	v257 = v133 + v252
	if v257 != v21 {
		v130 = v249
		v132 = v255
		v133 = v257
		v136 = v136 + v252
		v138 = v138 + int32(4)
		goto L64
	} else {
		goto L77
	}
L67:
	;
	v211 = int32(2)
	v214 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v210<<(uint(v211)%32))), 0, 4))))
	v218 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v199<<(uint(v211)%32))), 0, 4))))
	v220 = v200 + v214*v218
	v232 = v202 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v220) < base.Ui64(v200)))
	v235 = v220
	goto L66
L68:
	;
	v199 = int32(0)
	v200 = v130
	v202 = v132
	v210 = v133
	goto L67
L69:
	;
	goto L70
L70:
	;
	v151 = v140 + v138
	v152 = v140
	v155 = int32(0)
	v156 = v130
	v158 = v132
	goto L71
L71:
	;
	v166 = int32(4)
	v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+v166)), 0, 4))))
	v169 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))))
	v171 = v168*v169 + v156
	v175 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4))))
	v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v166)), 0, 4))))
	v180 = v171 + v175*v178
	v183 = v158 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v171) < base.Ui64(v156))) + base.I64_extend_i32_u(base.B2i32(base.Ui64(v180) < base.Ui64(v171)))
	v184 = int32(8)
	v189 = v155 + int32(2)
	if v136&int32(-2) != v189 {
		v151 = v151 - v184
		v152 = v152 + v184
		v155 = v189
		v156 = v180
		v158 = v183
		goto L71
	} else {
		goto L73
	}
L72:
	;
	if v136&int32(1) == int32(0) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L72
L74:
	;
	v232 = v183
	v235 = v180
	goto L66
L75:
	;
	goto L76
L76:
	;
	v199 = v189
	v200 = v180
	v202 = v183
	v210 = v133 - v189
	goto L67
L77:
	;
	goto L65
L78:
	;
	v277 = v21 - int32(2)
	v279 = v21 - int32(1)
	v287 = v265
	v288 = v21
	v289 = v267
	v290 = int32(0)
	goto L81
L79:
	;
	goto L80
L80:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if int32(0) < v422 {
		goto L93
	} else {
		goto L94
	}
L81:
	;
	v297 = v288 - v279
	if v21 <= v297 {
		v378 = v287
		v380 = v289
		goto L83
	} else {
		goto L84
	}
L82:
	;
	goto L80
L83:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388+v288<<(uint(int32(2))%32))), 0, 4))) = uint32(v378)
	v393 = int64(32)
	v398 = int32(1)
	v403 = v288 + v398
	if v403 != v110 {
		v287 = v380<<(uint(v393)%64) | int64(base.Ui64(v378)>>(uint(v393)%64))
		v288 = v403
		v289 = int64(base.Ui64(v380) >> (uint(v393) % 64))
		v290 = v290 + v398
		goto L81
	} else {
		goto L92
	}
L84:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if (v279-v290)&int32(1) != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v303 = int32(2)
	v306 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+v279<<(uint(v303)%32))), 0, 4))))
	v310 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+v297<<(uint(v303)%32))), 0, 4))))
	v312 = v287 + v306*v310
	v318 = v297 + int32(1)
	v319 = v312
	v320 = v289 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v312) < base.Ui64(v287)))
	v321 = v277
	goto L87
L86:
	;
	v318 = v297
	v319 = v287
	v320 = v289
	v321 = v279
	goto L87
L87:
	;
	if v290 == v277 {
		v378 = v319
		v380 = v320
		goto L83
	} else {
		goto L88
	}
L88:
	;
	v324 = int32(2)
	v333 = v299 + v318<<(uint(v324)%32)
	v334 = v299 + v321<<(uint(v324)%32) - int32(4)
	v337 = v21 - v318
	v338 = v319
	v340 = v320
	goto L89
L89:
	;
	v348 = int32(4)
	v350 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+v348)), 0, 4))))
	v351 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4))))
	v353 = v350*v351 + v338
	v357 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))))
	v360 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333+v348)), 0, 4))))
	v362 = v353 + v357*v360
	v365 = v340 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v353) < base.Ui64(v338))) + base.I64_extend_i32_u(base.B2i32(base.Ui64(v362) < base.Ui64(v353)))
	v366 = int32(8)
	v371 = v337 - int32(2)
	if v371 != 0 {
		v333 = v333 + v366
		v334 = v334 - v366
		v337 = v371
		v338 = v362
		v340 = v365
		goto L89
	} else {
		goto L91
	}
L90:
	;
	v378 = v362
	v380 = v365
	goto L83
L91:
	;
	goto L90
L92:
	;
	goto L82
L93:
	;
	v425 = int32(1)
	goto L95
L94:
	;
	v425 = v422
	goto L95
L95:
	;
	if v422 < int32(2) {
		v468 = v425
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v468) <= base.Ui32(v477) {
		v520 = v477
		goto L49
	} else {
		goto L104
	}
L97:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v435 = v422
	v436 = v428 + v422<<(uint(int32(2))%32) - int32(4)
	goto L98
L98:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4)))
	if v450 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v468 = v435
	goto L96
L100:
	;
	if base.B2i32(v435 < int32(3)) == int32(0) {
		v435 = v435 - int32(1)
		v436 = v436 - int32(4)
		goto L98
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	goto L99
L103:
	;
	v468 = v425
	goto L96
L104:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v479].(func(*base.Module, int32, int32))(m, l0, v468)
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L52
	} else {
		goto L105
	}
L105:
	;
	goto L51
L106:
	;
	if v502 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L107:
	;
	goto L108
L108:
	;
	{
		m.ExcTag = uint32(v498)
		m.ExcVals[0] = uint64(v499)
		m.ExcPending = 1
	}
	goto L24
L109:
	;
	goto L108
L110:
	;
	F_dlfree(m, v502)
	mBase = m.M
	goto L109
L111:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v509 == int32(0) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v513 = F_malloc_usable_size(m, v502)
	mBase = m.M
	v516 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v513))
	goto L110
L113:
	;
	v522 = v468
	goto L115
L114:
	;
	v522 = v520
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v522
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v524 << (uint(int32(1)) % 32)
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if v528 != v19+int32(28) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	if v528 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L117:
	;
	goto L118
L118:
	;
	m.G0 = v19 + int32(160)
	return
L119:
	;
	goto L118
L120:
	;
	F_dlfree(m, v528)
	mBase = m.M
	goto L119
L121:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v535 == int32(0) {
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v539 = F_malloc_usable_size(m, v528)
	mBase = m.M
	v542 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v539))
	goto L120
}
func F__ZN3fmt3v126detail9dragonbox10to_decimalIfEENS2_10decimal_fpIT_EES5_(m *base.Module, l0 int32, l1 float32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v37 int64
	_ = v37
	var v46 int32
	_ = v46
	var v48 int64
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v147 int64
	_ = v147
	var v148 int64
	_ = v148
	var v149 int64
	_ = v149
	var v154 int64
	_ = v154
	var v161 int64
	_ = v161
	var v163 int64
	_ = v163
	var v166 int64
	_ = v166
	var v167 int64
	_ = v167
	var v169 int64
	_ = v169
	var v170 int64
	_ = v170
	var v174 int64
	_ = v174
	var v181 int64
	_ = v181
	var v192 int64
	_ = v192
	var v194 int64
	_ = v194
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v222 int32
	_ = v222
	var v225 int64
	_ = v225
	var v231 int32
	_ = v231
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v306 int64
	_ = v306
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = base.I32_reinterpret_f32(l1)
	v20 = v18 & int32(8388607)
	v24 = int32(base.Ui32(v18)>>(uint(int32(23))%32)) & int32(255)
	if v24 != 0 {
		v26 = v24 - int32(150)
		if v20 != 0 {
			v128 = v20 | int32(8388608)
			v129 = v26
			v130 = int32(1)
			v131 = v128 << (uint(v130) % 32)
			v138 = v129 * int32(315653) >> (uint(int32(20)) % 32)
			v139 = v130 - v138
			v144 = v139*int32(1741647)>>(uint(int32(19))%32) + v129
			v147 = int64(32)
			v148 = base.I64_extend_i32_u((v131|v130)<<(uint(v144)%32)) << (uint(v147) % 64)
			v149 = int64(0)
			v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139<<(uint(int32(3))%32)+int32(16602488))), 0, 8)))
			v161 = int64(base.Ui64(v154) >> (uint(v147) % 64))
			v163 = int64(base.Ui64(v148) >> (uint(v147) % 64))
			v166 = int64(4294967295)
			v167 = v154 & v166
			v169 = v148 & v166
			v170 = v167 * v169
			v174 = int64(base.Ui64(v170)>>(uint(v147)%64)) + v167*v163
			v181 = v169*v161 + v174&v166
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v148*v149 + v149*v154 + v161*v163 + int64(base.Ui64(v174)>>(uint(v147)%64)) + int64(base.Ui64(v181)>>(uint(v147)%64))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v170&v166 | v181<<(uint(v147)%64)
			v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
			v194 = int64(base.Ui64(v192) >> (uint(int64(32)) % 64))
			v199 = base.I32_wrap_i64(int64(base.Ui64(v194*int64(1374389535)) >> (uint(int64(37)) % 64)))
			v203 = v199*int32(-100) + base.I32_wrap_i64(v194)
			v208 = base.I32_wrap_i64(int64(base.Ui64(v154) >> (uint(base.I64_extend_i32_u(int32(63)-v144)) % 64)))
			if base.Ui32(v203) < base.Ui32(v208) {
				if v203 != 0 {
					v252 = int32(-1)
					v253 = v199
					for {
						v264 = v252 + int32(2)
						v268 = base.I32_rotl(v253*int32(-1030792151), int32(30))
						if base.Ui32(v268) < base.Ui32(int32(42949673)) {
							v252 = v264
							v253 = v268
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v253
					v275 = base.I32_rotl(v253*int32(-858993459), int32(31))
					if base.Ui32(int32(429496729)) < base.Ui32(v275) {
						v281 = v264 - int32(1)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v275
						v281 = v264
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v281 + (v138 + int32(1))
				} else {
					if v192&int64(4294967295) != int64(0) {
						v252 = int32(-1)
						v253 = v199
						for {
							v264 = v252 + int32(2)
							v268 = base.I32_rotl(v253*int32(-1030792151), int32(30))
							if base.Ui32(v268) < base.Ui32(int32(42949673)) {
								v252 = v264
								v253 = v268
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v253
						v275 = base.I32_rotl(v253*int32(-858993459), int32(31))
						if base.Ui32(int32(429496729)) < base.Ui32(v275) {
							v281 = v264 - int32(1)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v275
							v281 = v264
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v281 + (v138 + int32(1))
					} else {
						if v128&int32(1) == int32(0) {
							v252 = int32(-1)
							v253 = v199
							for {
								v264 = v252 + int32(2)
								v268 = base.I32_rotl(v253*int32(-1030792151), int32(30))
								if base.Ui32(v268) < base.Ui32(int32(42949673)) {
									v252 = v264
									v253 = v268
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v253
							v275 = base.I32_rotl(v253*int32(-858993459), int32(31))
							if base.Ui32(int32(429496729)) < base.Ui32(v275) {
								v281 = v264 - int32(1)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v275
								v281 = v264
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v281 + (v138 + int32(1))
						} else {
							v284 = v199 - int32(1)
							v285 = int32(100)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v138
							v292 = v285 - int32(base.Ui32(v208)>>(uint(int32(1))%32))
							v296 = v292*int32(6554) + int32(32770)
							v299 = v284*int32(10) + int32(base.Ui32(v296)>>(uint(int32(16))%32))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299
							if base.Ui32(int32(6553)) < base.Ui32(v296&int32(65534)) {
							} else {
								v306 = v154 * base.I64_extend_i32_u(v131)
								if (v292^base.I32_wrap_i64(int64(base.Ui64(v306)>>(uint(base.I64_extend_i32_u(int32(64)-v144))%64))))&int32(1) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299 - int32(1)
								} else {
									if base.I32_wrap_i64(int64(base.Ui64(v306)>>(uint(base.I64_extend_i32_u(int32(32)-v144))%64))) != 0 {
									} else {
										if v296&int32(65536) == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299 - int32(1)
										}
									}
								}
							}
						}
					}
				}
			} else {
				if base.Ui32(v208) < base.Ui32(v203) {
					v284 = v199
					v285 = v203
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v138
					v292 = v285 - int32(base.Ui32(v208)>>(uint(int32(1))%32))
					v296 = v292*int32(6554) + int32(32770)
					v299 = v284*int32(10) + int32(base.Ui32(v296)>>(uint(int32(16))%32))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299
					if base.Ui32(int32(6553)) < base.Ui32(v296&int32(65534)) {
					} else {
						v306 = v154 * base.I64_extend_i32_u(v131)
						if (v292^base.I32_wrap_i64(int64(base.Ui64(v306)>>(uint(base.I64_extend_i32_u(int32(64)-v144))%64))))&int32(1) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299 - int32(1)
						} else {
							if base.I32_wrap_i64(int64(base.Ui64(v306)>>(uint(base.I64_extend_i32_u(int32(32)-v144))%64))) != 0 {
							} else {
								if v296&int32(65536) == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299 - int32(1)
								}
							}
						}
					}
				} else {
					v222 = int32(1)
					v225 = v154 * base.I64_extend_i32_u(v131-v222)
					v231 = int32(0)
					if base.B2i32(base.I32_wrap_i64(int64(base.Ui64(v225)>>(uint(base.I64_extend_i32_u(int32(32)-v144))%64))) == v231)&(v128^int32(-1))|base.I32_wrap_i64(int64(base.Ui64(v225)>>(uint(base.I64_extend_i32_u(int32(64)-v144))%64)))&v222 == v231 {
						v284 = v199
						v285 = v203
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v138
						v292 = v285 - int32(base.Ui32(v208)>>(uint(int32(1))%32))
						v296 = v292*int32(6554) + int32(32770)
						v299 = v284*int32(10) + int32(base.Ui32(v296)>>(uint(int32(16))%32))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299
						if base.Ui32(int32(6553)) < base.Ui32(v296&int32(65534)) {
						} else {
							v306 = v154 * base.I64_extend_i32_u(v131)
							if (v292^base.I32_wrap_i64(int64(base.Ui64(v306)>>(uint(base.I64_extend_i32_u(int32(64)-v144))%64))))&int32(1) != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299 - int32(1)
							} else {
								if base.I32_wrap_i64(int64(base.Ui64(v306)>>(uint(base.I64_extend_i32_u(int32(32)-v144))%64))) != 0 {
								} else {
									if v296&int32(65536) == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299 - int32(1)
									}
								}
							}
						}
					} else {
						v252 = int32(-1)
						v253 = v199
						for {
							v264 = v252 + int32(2)
							v268 = base.I32_rotl(v253*int32(-1030792151), int32(30))
							if base.Ui32(v268) < base.Ui32(int32(42949673)) {
								v252 = v264
								v253 = v268
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v253
						v275 = base.I32_rotl(v253*int32(-858993459), int32(31))
						if base.Ui32(int32(429496729)) < base.Ui32(v275) {
							v281 = v264 - int32(1)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v275
							v281 = v264
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v281 + (v138 + int32(1))
					}
				}
			}
		} else {
			v33 = (v26*int32(631305) - int32(261663)) >> (uint(int32(21)) % 32)
			v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(16602488)-v33<<(uint(int32(3))%32))), 0, 8)))
			v46 = v33*int32(-1741647)>>(uint(int32(19))%32) + v26
			v48 = base.I64_extend_i32_u(int32(40) - v46)
			v51 = int32(10)
			v52 = base.I32_div_u_s(base.I32_wrap_i64(int64(base.Ui64(int64(base.Ui64(v37)>>(uint(int64(24))%64))+v37)>>(uint(v48)%64))), v51)
			v64 = base.I32_wrap_i64(int64(base.Ui64(v37-int64(base.Ui64(v37)>>(uint(int64(25))%64)))>>(uint(v48)%64))) + base.B2i32(v26&int32(-2) != int32(2))
			if base.Ui32(v64) <= base.Ui32(v52*v51) {
				v71 = int32(-1)
				v72 = v52
				for {
					v83 = v71 + int32(2)
					v87 = base.I32_rotl(v72*int32(-1030792151), int32(30))
					if base.Ui32(v87) < base.Ui32(int32(42949673)) {
						v71 = v83
						v72 = v87
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v72
				v94 = base.I32_rotl(v72*int32(-858993459), int32(31))
				if base.Ui32(int32(429496729)) < base.Ui32(v94) {
					v100 = v83 - int32(1)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v94
					v100 = v83
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v100 + (v33 + int32(1))
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v33
				v109 = int32(1)
				v112 = int32(base.Ui32(base.I32_wrap_i64(int64(base.Ui64(v37)>>(uint(base.I64_extend_i32_u(int32(39)-v46))%64)))+v109) >> (uint(v109) % 32))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v112
				if v26 == int32(-35) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v112 & int32(2147483646)
				} else {
					if base.Ui32(v64) <= base.Ui32(v112) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v112 + int32(1)
					}
				}
			}
		}
	} else {
		if v20 != 0 {
			v128 = v20
			v129 = int32(-149)
			v130 = int32(1)
			v131 = v128 << (uint(v130) % 32)
			v138 = v129 * int32(315653) >> (uint(int32(20)) % 32)
			v139 = v130 - v138
			v144 = v139*int32(1741647)>>(uint(int32(19))%32) + v129
			v147 = int64(32)
			v148 = base.I64_extend_i32_u((v131|v130)<<(uint(v144)%32)) << (uint(v147) % 64)
			v149 = int64(0)
			v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139<<(uint(int32(3))%32)+int32(16602488))), 0, 8)))
			v161 = int64(base.Ui64(v154) >> (uint(v147) % 64))
			v163 = int64(base.Ui64(v148) >> (uint(v147) % 64))
			v166 = int64(4294967295)
			v167 = v154 & v166
			v169 = v148 & v166
			v170 = v167 * v169
			v174 = int64(base.Ui64(v170)>>(uint(v147)%64)) + v167*v163
			v181 = v169*v161 + v174&v166
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v148*v149 + v149*v154 + v161*v163 + int64(base.Ui64(v174)>>(uint(v147)%64)) + int64(base.Ui64(v181)>>(uint(v147)%64))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v170&v166 | v181<<(uint(v147)%64)
			v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
			v194 = int64(base.Ui64(v192) >> (uint(int64(32)) % 64))
			v199 = base.I32_wrap_i64(int64(base.Ui64(v194*int64(1374389535)) >> (uint(int64(37)) % 64)))
			v203 = v199*int32(-100) + base.I32_wrap_i64(v194)
			v208 = base.I32_wrap_i64(int64(base.Ui64(v154) >> (uint(base.I64_extend_i32_u(int32(63)-v144)) % 64)))
			if base.Ui32(v203) < base.Ui32(v208) {
				if v203 != 0 {
					v252 = int32(-1)
					v253 = v199
					for {
						v264 = v252 + int32(2)
						v268 = base.I32_rotl(v253*int32(-1030792151), int32(30))
						if base.Ui32(v268) < base.Ui32(int32(42949673)) {
							v252 = v264
							v253 = v268
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v253
					v275 = base.I32_rotl(v253*int32(-858993459), int32(31))
					if base.Ui32(int32(429496729)) < base.Ui32(v275) {
						v281 = v264 - int32(1)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v275
						v281 = v264
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v281 + (v138 + int32(1))
				} else {
					if v192&int64(4294967295) != int64(0) {
						v252 = int32(-1)
						v253 = v199
						for {
							v264 = v252 + int32(2)
							v268 = base.I32_rotl(v253*int32(-1030792151), int32(30))
							if base.Ui32(v268) < base.Ui32(int32(42949673)) {
								v252 = v264
								v253 = v268
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v253
						v275 = base.I32_rotl(v253*int32(-858993459), int32(31))
						if base.Ui32(int32(429496729)) < base.Ui32(v275) {
							v281 = v264 - int32(1)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v275
							v281 = v264
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v281 + (v138 + int32(1))
					} else {
						if v128&int32(1) == int32(0) {
							v252 = int32(-1)
							v253 = v199
							for {
								v264 = v252 + int32(2)
								v268 = base.I32_rotl(v253*int32(-1030792151), int32(30))
								if base.Ui32(v268) < base.Ui32(int32(42949673)) {
									v252 = v264
									v253 = v268
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v253
							v275 = base.I32_rotl(v253*int32(-858993459), int32(31))
							if base.Ui32(int32(429496729)) < base.Ui32(v275) {
								v281 = v264 - int32(1)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v275
								v281 = v264
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v281 + (v138 + int32(1))
						} else {
							v284 = v199 - int32(1)
							v285 = int32(100)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v138
							v292 = v285 - int32(base.Ui32(v208)>>(uint(int32(1))%32))
							v296 = v292*int32(6554) + int32(32770)
							v299 = v284*int32(10) + int32(base.Ui32(v296)>>(uint(int32(16))%32))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299
							if base.Ui32(int32(6553)) < base.Ui32(v296&int32(65534)) {
							} else {
								v306 = v154 * base.I64_extend_i32_u(v131)
								if (v292^base.I32_wrap_i64(int64(base.Ui64(v306)>>(uint(base.I64_extend_i32_u(int32(64)-v144))%64))))&int32(1) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299 - int32(1)
								} else {
									if base.I32_wrap_i64(int64(base.Ui64(v306)>>(uint(base.I64_extend_i32_u(int32(32)-v144))%64))) != 0 {
									} else {
										if v296&int32(65536) == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299 - int32(1)
										}
									}
								}
							}
						}
					}
				}
			} else {
				if base.Ui32(v208) < base.Ui32(v203) {
					v284 = v199
					v285 = v203
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v138
					v292 = v285 - int32(base.Ui32(v208)>>(uint(int32(1))%32))
					v296 = v292*int32(6554) + int32(32770)
					v299 = v284*int32(10) + int32(base.Ui32(v296)>>(uint(int32(16))%32))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299
					if base.Ui32(int32(6553)) < base.Ui32(v296&int32(65534)) {
					} else {
						v306 = v154 * base.I64_extend_i32_u(v131)
						if (v292^base.I32_wrap_i64(int64(base.Ui64(v306)>>(uint(base.I64_extend_i32_u(int32(64)-v144))%64))))&int32(1) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299 - int32(1)
						} else {
							if base.I32_wrap_i64(int64(base.Ui64(v306)>>(uint(base.I64_extend_i32_u(int32(32)-v144))%64))) != 0 {
							} else {
								if v296&int32(65536) == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299 - int32(1)
								}
							}
						}
					}
				} else {
					v222 = int32(1)
					v225 = v154 * base.I64_extend_i32_u(v131-v222)
					v231 = int32(0)
					if base.B2i32(base.I32_wrap_i64(int64(base.Ui64(v225)>>(uint(base.I64_extend_i32_u(int32(32)-v144))%64))) == v231)&(v128^int32(-1))|base.I32_wrap_i64(int64(base.Ui64(v225)>>(uint(base.I64_extend_i32_u(int32(64)-v144))%64)))&v222 == v231 {
						v284 = v199
						v285 = v203
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v138
						v292 = v285 - int32(base.Ui32(v208)>>(uint(int32(1))%32))
						v296 = v292*int32(6554) + int32(32770)
						v299 = v284*int32(10) + int32(base.Ui32(v296)>>(uint(int32(16))%32))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299
						if base.Ui32(int32(6553)) < base.Ui32(v296&int32(65534)) {
						} else {
							v306 = v154 * base.I64_extend_i32_u(v131)
							if (v292^base.I32_wrap_i64(int64(base.Ui64(v306)>>(uint(base.I64_extend_i32_u(int32(64)-v144))%64))))&int32(1) != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299 - int32(1)
							} else {
								if base.I32_wrap_i64(int64(base.Ui64(v306)>>(uint(base.I64_extend_i32_u(int32(32)-v144))%64))) != 0 {
								} else {
									if v296&int32(65536) == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299 - int32(1)
									}
								}
							}
						}
					} else {
						v252 = int32(-1)
						v253 = v199
						for {
							v264 = v252 + int32(2)
							v268 = base.I32_rotl(v253*int32(-1030792151), int32(30))
							if base.Ui32(v268) < base.Ui32(int32(42949673)) {
								v252 = v264
								v253 = v268
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v253
						v275 = base.I32_rotl(v253*int32(-858993459), int32(31))
						if base.Ui32(int32(429496729)) < base.Ui32(v275) {
							v281 = v264 - int32(1)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v275
							v281 = v264
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v281 + (v138 + int32(1))
					}
				}
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
		}
	}
	m.G0 = v16 + int32(16)
	return
}
func F__ZN3fmt3v126detail9write_intINS0_14basic_appenderIcEEycEET_S5_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EE(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v60 int64
	_ = v60
	var v66 int32
	_ = v66
	var v68 int64
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v104 int64
	_ = v104
	var v108 int32
	_ = v108
	var v122 int32
	_ = v122
	var v127 int64
	_ = v127
	var v136 int32
	_ = v136
	var v141 int64
	_ = v141
	var v147 int32
	_ = v147
	var v149 int64
	_ = v149
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v196 int64
	_ = v196
	var v200 int32
	_ = v200
	var v214 int32
	_ = v214
	var v219 int64
	_ = v219
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v244 int32
	_ = v244
	var v249 int64
	_ = v249
	var v255 int32
	_ = v255
	var v257 int64
	_ = v257
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v288 int64
	_ = v288
	var v292 int32
	_ = v292
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v311 int64
	_ = v311
	var v321 int32
	_ = v321
	var v330 int32
	_ = v330
	var v333 int64
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v412 int32
	_ = v412
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v450 int32
	_ = v450
	var v451 int64
	_ = v451
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v466 int64
	_ = v466
	var v484 int32
	_ = v484
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v496 int64
	_ = v496
	v2 = l1
	v16 = m.G0
	v18 = v16 - int32(544)
	m.G0 = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 540, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = int32(7456)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8))) = int64(2147483648000)
	v26 = v18 + int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v30 = v28 & int32(7)
	switch v30 - int32(4) {
	case 0:
		if v28&int32(8192) != 0 {
			if v28&int32(4096) != 0 {
				v39 = int32(22576)
			} else {
				v39 = int32(30768)
			}
			if l2 != 0 {
				v42 = v39 << (uint(int32(8)) % 32)
			} else {
				v42 = v39
			}
			v45 = v42 | l2 + int32(33554432)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 540, 4))) = v45
			v47 = v45
		} else {
			v47 = l2
		}
		v55 = int32(-1)
		v60 = v2
		for {
			v66 = v55 + int32(1)
			v68 = int64(base.Ui64(v60) >> (uint(int64(4)) % 64))
			if v68 != int64(0) {
				v55 = v66
				v60 = v68
				continue
			} else {
				break
			}
			break
		}
		v72 = v55 + int32(2)
		if base.Ui32(int32(500)) <= base.Ui32(v66) {
			v75 = int32(750)
			if base.Ui32(v72) <= base.Ui32(v75) {
				v78 = v75
			} else {
				v78 = v72
			}
			v79 = F___wrap_malloc(m, v78)
			mBase = m.M
			v80 = m.ExcPending
			if v80 != 0 {
				v450 = int32(m.ExcTag)
				v451 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v18
				v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
				if v26 != v454 {
					if v454 == int32(0) {
					} else {
						v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v459 == int32(0) {
						} else {
							v463 = F_malloc_usable_size(m, v454)
							mBase = m.M
							v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
						}
					}
					F_dlfree(m, v454)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v450)
					m.ExcVals[0] = uint64(v451)
					m.ExcPending = 1
				}
				return
			} else {
				if v79 == int32(0) {
					v84 = F___cxa_allocate_exception(m, int32(4))
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						v450 = int32(m.ExcTag)
						v451 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v18
						v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
						if v26 != v454 {
							if v454 == int32(0) {
							} else {
								v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v459 == int32(0) {
								} else {
									v463 = F_malloc_usable_size(m, v454)
									mBase = m.M
									v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
								}
							}
							F_dlfree(m, v454)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v450)
							m.ExcVals[0] = uint64(v451)
							m.ExcPending = 1
						}
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(8961908)
						F___cxa_throw(m, v84, int32(8962076), int32(53))
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							v450 = int32(m.ExcTag)
							v451 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v18
							v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
							if v26 != v454 {
								if v454 == int32(0) {
								} else {
									v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v459 == int32(0) {
									} else {
										v463 = F_malloc_usable_size(m, v454)
										mBase = m.M
										v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
									}
								}
								F_dlfree(m, v454)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v450)
								m.ExcVals[0] = uint64(v451)
								m.ExcPending = 1
							}
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4))) = v78
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v79
					v94 = v79
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v72
					if v28&int32(4096) != 0 {
						v101 = int32(8770093)
					} else {
						v101 = int32(8609839)
					}
					v104 = v2
					v108 = v66 + v94
					for {
						v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+base.I32_wrap_i64(v104)&int32(15))), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))) = uint8(v122)
						v127 = int64(base.Ui64(v104) >> (uint(int64(4)) % 64))
						if v127 != int64(0) {
							v104 = v127
							v108 = v108 - int32(1)
							continue
						} else {
							break
						}
						break
					}
					v340 = v47
					v346 = v72
					v353 = int32(0)
					v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
					v355 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 23, 1))))
					if v355 < v353 {
						v358 = v354
					} else {
						v358 = v355
					}
					if v358 == int32(0) {
						v412 = v353
					} else {
						v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v362 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 11, 1))))
						v364 = base.B2i32(v362 < int32(0))
						if v362 < int32(0) {
							v365 = v361
						} else {
							v365 = l4
						}
						v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
						if v362 < int32(0) {
							v367 = v366
						} else {
							v367 = v362
						}
						v368 = v365 + v367
						v377 = v365
						v379 = v353
						v381 = int32(0)
						for {
							if v377 == v368 {
								v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368-int32(1))), 0, 1))))
								v398 = v377
								v399 = v388
								v401 = v381 + base.I32_extend8_s(v399)
								if v346 <= v401 {
									v412 = v379
									break
								} else {
									v377 = v398
									v379 = v379 + int32(1)
									v381 = v401
									continue
								}
								break
							} else {
								v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))))
								if base.Ui32((v389-int32(127))&int32(255)) < base.Ui32(int32(130)) {
									v412 = v379
									break
								} else {
									v398 = v377 + int32(1)
									v399 = v389
									v401 = v381 + base.I32_extend8_s(v399)
									if v346 <= v401 {
										v412 = v379
										break
									} else {
										v377 = v398
										v379 = v379 + int32(1)
										v381 = v401
										continue
									}
									break
								}
								break
							}
							break
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = l4
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v18 + int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v18 + int32(540)
					v430 = int32(base.Ui32(v340)>>(uint(int32(24))%32)) + v346 + v412
					F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEEZNS1_9write_intIS5_ycEET_S7_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EEEUlS5_E_EESD_SD_SB_mmOT2_(m, l0, l3, v430, v430, v18+int32(8))
					mBase = m.M
					v434 = m.ExcPending
					if v434 != 0 {
						v450 = int32(m.ExcTag)
						v451 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v18
						v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
						if v26 != v454 {
							if v454 == int32(0) {
							} else {
								v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v459 == int32(0) {
								} else {
									v463 = F_malloc_usable_size(m, v454)
									mBase = m.M
									v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
								}
							}
							F_dlfree(m, v454)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v450)
							m.ExcVals[0] = uint64(v451)
							m.ExcPending = 1
						}
						return
					} else {
						v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
						if v26 != v484 {
							if v484 == int32(0) {
							} else {
								v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v489 == int32(0) {
								} else {
									v493 = F_malloc_usable_size(m, v484)
									mBase = m.M
									v496 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v493))
								}
							}
							F_dlfree(m, v484)
							mBase = m.M
						} else {
						}
						m.G0 = v18 + int32(544)
						return
					}
				}
			}
		} else {
			v94 = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v72
			if v28&int32(4096) != 0 {
				v101 = int32(8770093)
			} else {
				v101 = int32(8609839)
			}
			v104 = v2
			v108 = v66 + v94
			for {
				v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+base.I32_wrap_i64(v104)&int32(15))), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))) = uint8(v122)
				v127 = int64(base.Ui64(v104) >> (uint(int64(4)) % 64))
				if v127 != int64(0) {
					v104 = v127
					v108 = v108 - int32(1)
					continue
				} else {
					break
				}
				break
			}
			v340 = v47
			v346 = v72
			v353 = int32(0)
			v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
			v355 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 23, 1))))
			if v355 < v353 {
				v358 = v354
			} else {
				v358 = v355
			}
			if v358 == int32(0) {
				v412 = v353
			} else {
				v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v362 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 11, 1))))
				v364 = base.B2i32(v362 < int32(0))
				if v362 < int32(0) {
					v365 = v361
				} else {
					v365 = l4
				}
				v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
				if v362 < int32(0) {
					v367 = v366
				} else {
					v367 = v362
				}
				v368 = v365 + v367
				v377 = v365
				v379 = v353
				v381 = int32(0)
				for {
					if v377 == v368 {
						v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368-int32(1))), 0, 1))))
						v398 = v377
						v399 = v388
						v401 = v381 + base.I32_extend8_s(v399)
						if v346 <= v401 {
							v412 = v379
							break
						} else {
							v377 = v398
							v379 = v379 + int32(1)
							v381 = v401
							continue
						}
						break
					} else {
						v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))))
						if base.Ui32((v389-int32(127))&int32(255)) < base.Ui32(int32(130)) {
							v412 = v379
							break
						} else {
							v398 = v377 + int32(1)
							v399 = v389
							v401 = v381 + base.I32_extend8_s(v399)
							if v346 <= v401 {
								v412 = v379
								break
							} else {
								v377 = v398
								v379 = v379 + int32(1)
								v381 = v401
								continue
							}
							break
						}
						break
					}
					break
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = l4
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v18 + int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v18 + int32(540)
			v430 = int32(base.Ui32(v340)>>(uint(int32(24))%32)) + v346 + v412
			F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEEZNS1_9write_intIS5_ycEET_S7_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EEEUlS5_E_EESD_SD_SB_mmOT2_(m, l0, l3, v430, v430, v18+int32(8))
			mBase = m.M
			v434 = m.ExcPending
			if v434 != 0 {
				v450 = int32(m.ExcTag)
				v451 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v18
				v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
				if v26 != v454 {
					if v454 == int32(0) {
					} else {
						v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v459 == int32(0) {
						} else {
							v463 = F_malloc_usable_size(m, v454)
							mBase = m.M
							v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
						}
					}
					F_dlfree(m, v454)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v450)
					m.ExcVals[0] = uint64(v451)
					m.ExcPending = 1
				}
				return
			} else {
				v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
				if v26 != v484 {
					if v484 == int32(0) {
					} else {
						v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v489 == int32(0) {
						} else {
							v493 = F_malloc_usable_size(m, v484)
							mBase = m.M
							v496 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v493))
						}
					}
					F_dlfree(m, v484)
					mBase = m.M
				} else {
				}
				m.G0 = v18 + int32(544)
				return
			}
		}
	case 1:
		v136 = int32(-1)
		v141 = v2
		for {
			v147 = v136 + int32(1)
			v149 = int64(base.Ui64(v141) >> (uint(int64(3)) % 64))
			if v149 != int64(0) {
				v136 = v147
				v141 = v149
				continue
			} else {
				break
			}
			break
		}
		v153 = v136 + int32(2)
		if v28&int32(8192) == int32(0) {
			v169 = l2
		} else {
			if v2 == int64(0) {
				v169 = l2
			} else {
				v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
				if v153 < v160 {
					v169 = l2
				} else {
					if l2 != 0 {
						v164 = int32(12288)
					} else {
						v164 = int32(48)
					}
					v167 = v164 | l2 + int32(16777216)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 540, 4))) = v167
					v169 = v167
				}
			}
		}
		if base.Ui32(int32(500)) <= base.Ui32(v147) {
			v172 = int32(750)
			if base.Ui32(v153) <= base.Ui32(v172) {
				v175 = v172
			} else {
				v175 = v153
			}
			v176 = F___wrap_malloc(m, v175)
			mBase = m.M
			v177 = m.ExcPending
			if v177 != 0 {
				v450 = int32(m.ExcTag)
				v451 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v18
				v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
				if v26 != v454 {
					if v454 == int32(0) {
					} else {
						v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v459 == int32(0) {
						} else {
							v463 = F_malloc_usable_size(m, v454)
							mBase = m.M
							v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
						}
					}
					F_dlfree(m, v454)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v450)
					m.ExcVals[0] = uint64(v451)
					m.ExcPending = 1
				}
				return
			} else {
				if v176 == int32(0) {
					v181 = F___cxa_allocate_exception(m, int32(4))
					mBase = m.M
					v182 = m.ExcPending
					if v182 != 0 {
						v450 = int32(m.ExcTag)
						v451 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v18
						v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
						if v26 != v454 {
							if v454 == int32(0) {
							} else {
								v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v459 == int32(0) {
								} else {
									v463 = F_malloc_usable_size(m, v454)
									mBase = m.M
									v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
								}
							}
							F_dlfree(m, v454)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v450)
							m.ExcVals[0] = uint64(v451)
							m.ExcPending = 1
						}
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4))) = int32(8961908)
						F___cxa_throw(m, v181, int32(8962076), int32(53))
						mBase = m.M
						v188 = m.ExcPending
						if v188 != 0 {
							v450 = int32(m.ExcTag)
							v451 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v18
							v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
							if v26 != v454 {
								if v454 == int32(0) {
								} else {
									v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v459 == int32(0) {
									} else {
										v463 = F_malloc_usable_size(m, v454)
										mBase = m.M
										v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
									}
								}
								F_dlfree(m, v454)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v450)
								m.ExcVals[0] = uint64(v451)
								m.ExcPending = 1
							}
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4))) = v175
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v176
					v191 = v176
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v153
					v196 = v2
					v200 = v147 + v191
					for {
						v214 = base.I32_wrap_i64(v196)&int32(7) | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))) = uint8(v214)
						v219 = int64(base.Ui64(v196) >> (uint(int64(3)) % 64))
						if v219 != int64(0) {
							v196 = v219
							v200 = v200 - int32(1)
							continue
						} else {
							break
						}
						break
					}
					v340 = v169
					v346 = v153
					v353 = int32(0)
					v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
					v355 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 23, 1))))
					if v355 < v353 {
						v358 = v354
					} else {
						v358 = v355
					}
					if v358 == int32(0) {
						v412 = v353
					} else {
						v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v362 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 11, 1))))
						v364 = base.B2i32(v362 < int32(0))
						if v362 < int32(0) {
							v365 = v361
						} else {
							v365 = l4
						}
						v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
						if v362 < int32(0) {
							v367 = v366
						} else {
							v367 = v362
						}
						v368 = v365 + v367
						v377 = v365
						v379 = v353
						v381 = int32(0)
						for {
							if v377 == v368 {
								v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368-int32(1))), 0, 1))))
								v398 = v377
								v399 = v388
								v401 = v381 + base.I32_extend8_s(v399)
								if v346 <= v401 {
									v412 = v379
									break
								} else {
									v377 = v398
									v379 = v379 + int32(1)
									v381 = v401
									continue
								}
								break
							} else {
								v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))))
								if base.Ui32((v389-int32(127))&int32(255)) < base.Ui32(int32(130)) {
									v412 = v379
									break
								} else {
									v398 = v377 + int32(1)
									v399 = v389
									v401 = v381 + base.I32_extend8_s(v399)
									if v346 <= v401 {
										v412 = v379
										break
									} else {
										v377 = v398
										v379 = v379 + int32(1)
										v381 = v401
										continue
									}
									break
								}
								break
							}
							break
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = l4
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v18 + int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v18 + int32(540)
					v430 = int32(base.Ui32(v340)>>(uint(int32(24))%32)) + v346 + v412
					F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEEZNS1_9write_intIS5_ycEET_S7_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EEEUlS5_E_EESD_SD_SB_mmOT2_(m, l0, l3, v430, v430, v18+int32(8))
					mBase = m.M
					v434 = m.ExcPending
					if v434 != 0 {
						v450 = int32(m.ExcTag)
						v451 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v18
						v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
						if v26 != v454 {
							if v454 == int32(0) {
							} else {
								v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v459 == int32(0) {
								} else {
									v463 = F_malloc_usable_size(m, v454)
									mBase = m.M
									v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
								}
							}
							F_dlfree(m, v454)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v450)
							m.ExcVals[0] = uint64(v451)
							m.ExcPending = 1
						}
						return
					} else {
						v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
						if v26 != v484 {
							if v484 == int32(0) {
							} else {
								v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v489 == int32(0) {
								} else {
									v493 = F_malloc_usable_size(m, v484)
									mBase = m.M
									v496 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v493))
								}
							}
							F_dlfree(m, v484)
							mBase = m.M
						} else {
						}
						m.G0 = v18 + int32(544)
						return
					}
				}
			}
		} else {
			v191 = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v153
			v196 = v2
			v200 = v147 + v191
			for {
				v214 = base.I32_wrap_i64(v196)&int32(7) | int32(48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))) = uint8(v214)
				v219 = int64(base.Ui64(v196) >> (uint(int64(3)) % 64))
				if v219 != int64(0) {
					v196 = v219
					v200 = v200 - int32(1)
					continue
				} else {
					break
				}
				break
			}
			v340 = v169
			v346 = v153
			v353 = int32(0)
			v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
			v355 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 23, 1))))
			if v355 < v353 {
				v358 = v354
			} else {
				v358 = v355
			}
			if v358 == int32(0) {
				v412 = v353
			} else {
				v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v362 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 11, 1))))
				v364 = base.B2i32(v362 < int32(0))
				if v362 < int32(0) {
					v365 = v361
				} else {
					v365 = l4
				}
				v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
				if v362 < int32(0) {
					v367 = v366
				} else {
					v367 = v362
				}
				v368 = v365 + v367
				v377 = v365
				v379 = v353
				v381 = int32(0)
				for {
					if v377 == v368 {
						v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368-int32(1))), 0, 1))))
						v398 = v377
						v399 = v388
						v401 = v381 + base.I32_extend8_s(v399)
						if v346 <= v401 {
							v412 = v379
							break
						} else {
							v377 = v398
							v379 = v379 + int32(1)
							v381 = v401
							continue
						}
						break
					} else {
						v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))))
						if base.Ui32((v389-int32(127))&int32(255)) < base.Ui32(int32(130)) {
							v412 = v379
							break
						} else {
							v398 = v377 + int32(1)
							v399 = v389
							v401 = v381 + base.I32_extend8_s(v399)
							if v346 <= v401 {
								v412 = v379
								break
							} else {
								v377 = v398
								v379 = v379 + int32(1)
								v381 = v401
								continue
							}
							break
						}
						break
					}
					break
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = l4
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v18 + int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v18 + int32(540)
			v430 = int32(base.Ui32(v340)>>(uint(int32(24))%32)) + v346 + v412
			F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEEZNS1_9write_intIS5_ycEET_S7_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EEEUlS5_E_EESD_SD_SB_mmOT2_(m, l0, l3, v430, v430, v18+int32(8))
			mBase = m.M
			v434 = m.ExcPending
			if v434 != 0 {
				v450 = int32(m.ExcTag)
				v451 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v18
				v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
				if v26 != v454 {
					if v454 == int32(0) {
					} else {
						v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v459 == int32(0) {
						} else {
							v463 = F_malloc_usable_size(m, v454)
							mBase = m.M
							v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
						}
					}
					F_dlfree(m, v454)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v450)
					m.ExcVals[0] = uint64(v451)
					m.ExcPending = 1
				}
				return
			} else {
				v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
				if v26 != v484 {
					if v484 == int32(0) {
					} else {
						v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v489 == int32(0) {
						} else {
							v493 = F_malloc_usable_size(m, v484)
							mBase = m.M
							v496 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v493))
						}
					}
					F_dlfree(m, v484)
					mBase = m.M
				} else {
				}
				m.G0 = v18 + int32(544)
				return
			}
		}
	case 2:
		if v28&int32(8192) != 0 {
			if v28&int32(4096) != 0 {
				v228 = int32(16944)
			} else {
				v228 = int32(25136)
			}
			if l2 != 0 {
				v231 = v228 << (uint(int32(8)) % 32)
			} else {
				v231 = v228
			}
			v234 = v231 | l2 + int32(33554432)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 540, 4))) = v234
			v236 = v234
		} else {
			v236 = l2
		}
		v244 = int32(-1)
		v249 = v2
		for {
			v255 = v244 + int32(1)
			v257 = int64(base.Ui64(v249) >> (uint(int64(1)) % 64))
			if v257 != int64(0) {
				v244 = v255
				v249 = v257
				continue
			} else {
				break
			}
			break
		}
		v261 = v244 + int32(2)
		if base.Ui32(int32(500)) <= base.Ui32(v255) {
			v264 = int32(750)
			if base.Ui32(v261) <= base.Ui32(v264) {
				v267 = v264
			} else {
				v267 = v261
			}
			v268 = F___wrap_malloc(m, v267)
			mBase = m.M
			v269 = m.ExcPending
			if v269 != 0 {
				v450 = int32(m.ExcTag)
				v451 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v18
				v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
				if v26 != v454 {
					if v454 == int32(0) {
					} else {
						v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v459 == int32(0) {
						} else {
							v463 = F_malloc_usable_size(m, v454)
							mBase = m.M
							v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
						}
					}
					F_dlfree(m, v454)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v450)
					m.ExcVals[0] = uint64(v451)
					m.ExcPending = 1
				}
				return
			} else {
				if v268 == int32(0) {
					v273 = F___cxa_allocate_exception(m, int32(4))
					mBase = m.M
					v274 = m.ExcPending
					if v274 != 0 {
						v450 = int32(m.ExcTag)
						v451 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v18
						v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
						if v26 != v454 {
							if v454 == int32(0) {
							} else {
								v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v459 == int32(0) {
								} else {
									v463 = F_malloc_usable_size(m, v454)
									mBase = m.M
									v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
								}
							}
							F_dlfree(m, v454)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v450)
							m.ExcVals[0] = uint64(v451)
							m.ExcPending = 1
						}
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = int32(8961908)
						F___cxa_throw(m, v273, int32(8962076), int32(53))
						mBase = m.M
						v280 = m.ExcPending
						if v280 != 0 {
							v450 = int32(m.ExcTag)
							v451 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v18
							v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
							if v26 != v454 {
								if v454 == int32(0) {
								} else {
									v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v459 == int32(0) {
									} else {
										v463 = F_malloc_usable_size(m, v454)
										mBase = m.M
										v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
									}
								}
								F_dlfree(m, v454)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v450)
								m.ExcVals[0] = uint64(v451)
								m.ExcPending = 1
							}
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4))) = v267
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v268
					v283 = v268
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v261
					v288 = v2
					v292 = v255 + v283
					for {
						v303 = int32(1)
						v306 = base.I32_wrap_i64(v288)&v303 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))) = uint8(v306)
						v311 = int64(base.Ui64(v288) >> (uint(int64(1)) % 64))
						if v311 != int64(0) {
							v288 = v311
							v292 = v292 - v303
							continue
						} else {
							break
						}
						break
					}
					v340 = v236
					v346 = v261
					v353 = int32(0)
					v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
					v355 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 23, 1))))
					if v355 < v353 {
						v358 = v354
					} else {
						v358 = v355
					}
					if v358 == int32(0) {
						v412 = v353
					} else {
						v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v362 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 11, 1))))
						v364 = base.B2i32(v362 < int32(0))
						if v362 < int32(0) {
							v365 = v361
						} else {
							v365 = l4
						}
						v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
						if v362 < int32(0) {
							v367 = v366
						} else {
							v367 = v362
						}
						v368 = v365 + v367
						v377 = v365
						v379 = v353
						v381 = int32(0)
						for {
							if v377 == v368 {
								v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368-int32(1))), 0, 1))))
								v398 = v377
								v399 = v388
								v401 = v381 + base.I32_extend8_s(v399)
								if v346 <= v401 {
									v412 = v379
									break
								} else {
									v377 = v398
									v379 = v379 + int32(1)
									v381 = v401
									continue
								}
								break
							} else {
								v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))))
								if base.Ui32((v389-int32(127))&int32(255)) < base.Ui32(int32(130)) {
									v412 = v379
									break
								} else {
									v398 = v377 + int32(1)
									v399 = v389
									v401 = v381 + base.I32_extend8_s(v399)
									if v346 <= v401 {
										v412 = v379
										break
									} else {
										v377 = v398
										v379 = v379 + int32(1)
										v381 = v401
										continue
									}
									break
								}
								break
							}
							break
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = l4
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v18 + int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v18 + int32(540)
					v430 = int32(base.Ui32(v340)>>(uint(int32(24))%32)) + v346 + v412
					F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEEZNS1_9write_intIS5_ycEET_S7_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EEEUlS5_E_EESD_SD_SB_mmOT2_(m, l0, l3, v430, v430, v18+int32(8))
					mBase = m.M
					v434 = m.ExcPending
					if v434 != 0 {
						v450 = int32(m.ExcTag)
						v451 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v18
						v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
						if v26 != v454 {
							if v454 == int32(0) {
							} else {
								v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v459 == int32(0) {
								} else {
									v463 = F_malloc_usable_size(m, v454)
									mBase = m.M
									v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
								}
							}
							F_dlfree(m, v454)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v450)
							m.ExcVals[0] = uint64(v451)
							m.ExcPending = 1
						}
						return
					} else {
						v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
						if v26 != v484 {
							if v484 == int32(0) {
							} else {
								v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v489 == int32(0) {
								} else {
									v493 = F_malloc_usable_size(m, v484)
									mBase = m.M
									v496 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v493))
								}
							}
							F_dlfree(m, v484)
							mBase = m.M
						} else {
						}
						m.G0 = v18 + int32(544)
						return
					}
				}
			}
		} else {
			v283 = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v261
			v288 = v2
			v292 = v255 + v283
			for {
				v303 = int32(1)
				v306 = base.I32_wrap_i64(v288)&v303 | int32(48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))) = uint8(v306)
				v311 = int64(base.Ui64(v288) >> (uint(int64(1)) % 64))
				if v311 != int64(0) {
					v288 = v311
					v292 = v292 - v303
					continue
				} else {
					break
				}
				break
			}
			v340 = v236
			v346 = v261
			v353 = int32(0)
			v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
			v355 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 23, 1))))
			if v355 < v353 {
				v358 = v354
			} else {
				v358 = v355
			}
			if v358 == int32(0) {
				v412 = v353
			} else {
				v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v362 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 11, 1))))
				v364 = base.B2i32(v362 < int32(0))
				if v362 < int32(0) {
					v365 = v361
				} else {
					v365 = l4
				}
				v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
				if v362 < int32(0) {
					v367 = v366
				} else {
					v367 = v362
				}
				v368 = v365 + v367
				v377 = v365
				v379 = v353
				v381 = int32(0)
				for {
					if v377 == v368 {
						v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368-int32(1))), 0, 1))))
						v398 = v377
						v399 = v388
						v401 = v381 + base.I32_extend8_s(v399)
						if v346 <= v401 {
							v412 = v379
							break
						} else {
							v377 = v398
							v379 = v379 + int32(1)
							v381 = v401
							continue
						}
						break
					} else {
						v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))))
						if base.Ui32((v389-int32(127))&int32(255)) < base.Ui32(int32(130)) {
							v412 = v379
							break
						} else {
							v398 = v377 + int32(1)
							v399 = v389
							v401 = v381 + base.I32_extend8_s(v399)
							if v346 <= v401 {
								v412 = v379
								break
							} else {
								v377 = v398
								v379 = v379 + int32(1)
								v381 = v401
								continue
							}
							break
						}
						break
					}
					break
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = l4
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v18 + int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v18 + int32(540)
			v430 = int32(base.Ui32(v340)>>(uint(int32(24))%32)) + v346 + v412
			F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEEZNS1_9write_intIS5_ycEET_S7_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EEEUlS5_E_EESD_SD_SB_mmOT2_(m, l0, l3, v430, v430, v18+int32(8))
			mBase = m.M
			v434 = m.ExcPending
			if v434 != 0 {
				v450 = int32(m.ExcTag)
				v451 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v18
				v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
				if v26 != v454 {
					if v454 == int32(0) {
					} else {
						v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v459 == int32(0) {
						} else {
							v463 = F_malloc_usable_size(m, v454)
							mBase = m.M
							v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
						}
					}
					F_dlfree(m, v454)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v450)
					m.ExcVals[0] = uint64(v451)
					m.ExcPending = 1
				}
				return
			} else {
				v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
				if v26 != v484 {
					if v484 == int32(0) {
					} else {
						v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v489 == int32(0) {
						} else {
							v493 = F_malloc_usable_size(m, v484)
							mBase = m.M
							v496 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v493))
						}
					}
					F_dlfree(m, v484)
					mBase = m.M
				} else {
				}
				m.G0 = v18 + int32(544)
				return
			}
		}
	case 3:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 9, 1))) = uint8(v2)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 1))) = uint8(base.B2i32(v30 == int32(1)))
		F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_(m, l0, l3, v18+int32(8))
		mBase = m.M
		v321 = m.ExcPending
		if v321 != 0 {
			v450 = int32(m.ExcTag)
			v451 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v18
			v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
			if v26 != v454 {
				if v454 == int32(0) {
				} else {
					v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v459 == int32(0) {
					} else {
						v463 = F_malloc_usable_size(m, v454)
						mBase = m.M
						v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
					}
				}
				F_dlfree(m, v454)
				mBase = m.M
			} else {
			}
			{
				m.ExcTag = uint32(v450)
				m.ExcVals[0] = uint64(v451)
				m.ExcPending = 1
			}
			return
		} else {
			v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
			if v26 != v484 {
				if v484 == int32(0) {
				} else {
					v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v489 == int32(0) {
					} else {
						v493 = F_malloc_usable_size(m, v484)
						mBase = m.M
						v496 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v493))
					}
				}
				F_dlfree(m, v484)
				mBase = m.M
			} else {
			}
			m.G0 = v18 + int32(544)
			return
		}
	default:
		v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(base.I64_clz(v2|int64(1)))^int32(63))), 16601920, 1))))
		v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330<<(uint(int32(3))%32))), 16601984, 8)))
		v335 = v330 - base.B2i32(base.Ui64(v2) < base.Ui64(v333))
		v336 = F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, v18+int32(20), v2, v335)
		mBase = m.M
		v337 = m.ExcPending
		if v337 != 0 {
			v450 = int32(m.ExcTag)
			v451 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v18
			v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
			if v26 != v454 {
				if v454 == int32(0) {
				} else {
					v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v459 == int32(0) {
					} else {
						v463 = F_malloc_usable_size(m, v454)
						mBase = m.M
						v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
					}
				}
				F_dlfree(m, v454)
				mBase = m.M
			} else {
			}
			{
				m.ExcTag = uint32(v450)
				m.ExcVals[0] = uint64(v451)
				m.ExcPending = 1
			}
			return
		} else {
			v340 = l2
			v346 = v335
			v353 = int32(0)
			v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
			v355 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 23, 1))))
			if v355 < v353 {
				v358 = v354
			} else {
				v358 = v355
			}
			if v358 == int32(0) {
				v412 = v353
			} else {
				v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v362 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 11, 1))))
				v364 = base.B2i32(v362 < int32(0))
				if v362 < int32(0) {
					v365 = v361
				} else {
					v365 = l4
				}
				v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
				if v362 < int32(0) {
					v367 = v366
				} else {
					v367 = v362
				}
				v368 = v365 + v367
				v377 = v365
				v379 = v353
				v381 = int32(0)
				for {
					if v377 == v368 {
						v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368-int32(1))), 0, 1))))
						v398 = v377
						v399 = v388
						v401 = v381 + base.I32_extend8_s(v399)
						if v346 <= v401 {
							v412 = v379
							break
						} else {
							v377 = v398
							v379 = v379 + int32(1)
							v381 = v401
							continue
						}
						break
					} else {
						v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))))
						if base.Ui32((v389-int32(127))&int32(255)) < base.Ui32(int32(130)) {
							v412 = v379
							break
						} else {
							v398 = v377 + int32(1)
							v399 = v389
							v401 = v381 + base.I32_extend8_s(v399)
							if v346 <= v401 {
								v412 = v379
								break
							} else {
								v377 = v398
								v379 = v379 + int32(1)
								v381 = v401
								continue
							}
							break
						}
						break
					}
					break
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = l4
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v18 + int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v18 + int32(540)
			v430 = int32(base.Ui32(v340)>>(uint(int32(24))%32)) + v346 + v412
			F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEEZNS1_9write_intIS5_ycEET_S7_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EEEUlS5_E_EESD_SD_SB_mmOT2_(m, l0, l3, v430, v430, v18+int32(8))
			mBase = m.M
			v434 = m.ExcPending
			if v434 != 0 {
				v450 = int32(m.ExcTag)
				v451 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v18
				v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
				if v26 != v454 {
					if v454 == int32(0) {
					} else {
						v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v459 == int32(0) {
						} else {
							v463 = F_malloc_usable_size(m, v454)
							mBase = m.M
							v466 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v463))
						}
					}
					F_dlfree(m, v454)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v450)
					m.ExcVals[0] = uint64(v451)
					m.ExcPending = 1
				}
				return
			} else {
				v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
				if v26 != v484 {
					if v484 == int32(0) {
					} else {
						v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v489 == int32(0) {
						} else {
							v493 = F_malloc_usable_size(m, v484)
							mBase = m.M
							v496 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v493))
						}
					}
					F_dlfree(m, v484)
					mBase = m.M
				} else {
				}
				m.G0 = v18 + int32(544)
				return
			}
		}
	}
}
