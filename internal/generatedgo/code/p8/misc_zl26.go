package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL26cmp_ror_scan_info_coveringPKvS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4)))
	if base.Ui32(v9) < base.Ui32(v7) {
		return int32(-1)
	} else {
		v13 = int32(1)
		if base.Ui32(v7) < base.Ui32(v9) {
			v28 = v13
			return v28
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 116, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 4)))
			if base.Ui32(v15) < base.Ui32(v16) {
				return int32(-1)
			} else {
				if base.Ui32(v16) < base.Ui32(v15) {
					v28 = v13
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4)))
					if base.Ui32(v22) < base.Ui32(v23) {
						v28 = int32(-1)
					} else {
						v28 = base.B2i32(base.Ui32(v23) < base.Ui32(v22))
					}
				}
				return v28
			}
		}
	}
}
func F__ZL26emb_insert_params_with_logP18Prepared_statementP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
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
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int64
	_ = v103
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v19 == v3 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v182
L2:
	;
	v174 = F__ZN6String6appendEPKcm(m, l1, v163+v18, v17-v163)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L17
	} else {
		goto L42
	}
L3:
	;
	v163 = v3
	goto L2
L4:
	;
	goto L5
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 540, 4)))
	v31 = v3
	v32 = v27
	v35 = v22
	goto L6
L6:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v42 = v32 + int32(57)
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 10, 1))) = uint8(base.B2i32(v43 != int32(0)))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(52))), 0, 1))))
	if base.Ui32(v49) <= base.Ui32(int32(255)) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v163 = v156
	goto L2
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 104, 4))) = v70
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 456, 4)))
	m.T0[v73].(func(*base.Module, int32, int32, int32))(m, v70, v26, v40)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L17
	} else {
		goto L19
	}
L9:
	;
	if v57 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49<<(uint(int32(2))%32))), 16992840, 4)))
	v57 = v56
	goto L12
L11:
	;
	v57 = int32(18770040)
	goto L12
L12:
	;
	goto L9
L13:
	;
	v70 = int32(18770040)
	goto L8
L14:
	;
	goto L15
L15:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 10, 1))))
	if v61 != int32(1) {
		v70 = v57
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 140, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, v57)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(0)
L18:
	;
	v70 = v66
	goto L8
L19:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 108, 4)))
	if v76 == int32(3) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v136 = int32(1)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 92, 4)))
	v140 = F__ZN6String6appendEPKcm(m, l1, v31+v18, v138-v31)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L17
	} else {
		goto L34
	}
L21:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(4))), 0, 4)))
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	if v82 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = int32(18521900)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
	if v90&int32(4096) != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v113
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 10, 1))) = uint8(base.B2i32(v115 != int32(0)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v119 != 0 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v93 = int32(223)
	goto L27
L26:
	;
	v93 = int32(255)
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v93
	v96 = v15 + int32(4)
	v97 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 2))) = uint16(v97)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = v97
	v101 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 74, 1))) = uint8(v101)
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 8))) = v103
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4))) = v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 120, 4))) = int32(18769668)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 108, 4))) = v101
	goto L28
L28:
	;
	goto L20
L29:
	;
	v122 = v119
	goto L31
L30:
	;
	v122 = v32 + int32(32)
	goto L31
L31:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 120, 4))) = v124
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 460, 4)))
	m.T0[v129].(func(*base.Module, int32, int32, int32, int32))(m, v124, v40, v15+int32(4), v123)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L17
	} else {
		goto L32
	}
L32:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 108, 4)))
	if v132 != 0 {
		goto L20
	} else {
		goto L33
	}
L33:
	;
	v182 = int32(1)
	goto L1
L34:
	;
	if v140 != 0 {
		v182 = v136
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 88, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32, int32, int32) int32)(m, v40+int32(88), v26, l1)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L17
	} else {
		goto L36
	}
L36:
	;
	if v146 != 0 {
		v182 = v136
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 96, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 92, 4)))
	v150 = F__ZN10Item_param17convert_str_valueEP3THD(m, v40, v26)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L17
	} else {
		goto L38
	}
L38:
	;
	if v150 != 0 {
		v182 = v136
		goto L1
	} else {
		goto L39
	}
L39:
	;
	F__ZN10Item_param11sync_clonesEv(m, v40)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L17
	} else {
		goto L40
	}
L40:
	;
	v156 = v148 + v149
	v158 = v35 + int32(4)
	if base.Ui32(v158) < base.Ui32(v22+v19<<(uint(int32(2))%32)) {
		v31 = v156
		v32 = v32 - int32(-64)
		v35 = v158
		goto L6
	} else {
		goto L41
	}
L41:
	;
	goto L7
L42:
	;
	v182 = v174
	goto L1
}
func F__ZL26innobase_fts_close_rankingP10st_ft_info(m *base.Module, l0 int32) {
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
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v35 int32
	_ = v35
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
		if v5 != 0 {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v6, v7)
			mBase = m.M
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			F___wrap_free(m, v9)
			mBase = m.M
			F___wrap_free(m, v5)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = int32(0)
		} else {
		}
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
		if v14 != 0 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v15, v16)
			mBase = m.M
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			F___wrap_free(m, v18)
			mBase = m.M
			F___wrap_free(m, v14)
			mBase = m.M
		} else {
		}
		if v4 == int32(0) {
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v24 == int32(0) {
			} else {
				v28 = F_malloc_usable_size(m, v4)
				mBase = m.M
				v31 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v28))
			}
		}
		F_dlfree(m, v4)
		mBase = m.M
	} else {
	}
	F_my_free(m, l0)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		return
	} else {
		return
	}
}
func F__ZL26innobase_rename_column_tryRK23ha_innobase_inplace_ctxP5trx_tPKcS5_S5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v151 int64
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int64
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v385 int32
	_ = v385
	var v398 int32
	_ = v398
	var v408 int32
	_ = v408
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v573 int32
	_ = v573
	var v595 int32
	_ = v595
	var v601 int32
	_ = v601
	var v614 int32
	_ = v614
	var v625 int32
	_ = v625
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v646 int32
	_ = v646
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v661 int32
	_ = v661
	var v666 int32
	_ = v666
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v685 int32
	_ = v685
	var v691 int32
	_ = v691
	var v698 int32
	_ = v698
	var v702 int32
	_ = v702
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v737 int32
	_ = v737
	var v745 int32
	_ = v745
	var v754 int32
	_ = v754
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v778 int32
	_ = v778
	var v782 int32
	_ = v782
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v845 int32
	_ = v845
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v920 int32
	_ = v920
	var v942 int32
	_ = v942
	var v948 int32
	_ = v948
	var v961 int32
	_ = v961
	var v972 int32
	_ = v972
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v993 int32
	_ = v993
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1009 int32
	_ = v1009
	var v1011 int32
	_ = v1011
	var v1017 int32
	_ = v1017
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1041 int32
	_ = v1041
	var v1052 int32
	_ = v1052
	var v1058 int32
	_ = v1058
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1079 int32
	_ = v1079
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1116 int32
	_ = v1116
	var v1118 int32
	_ = v1118
	var v1134 int32
	_ = v1134
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1160 int32
	_ = v1160
	var v1168 int32
	_ = v1168
	var v1192 int32
	_ = v1192
	var v1215 int32
	_ = v1215
	var v1216 int64
	_ = v1216
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1224 int32
	_ = v1224
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	goto L1
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v23 != v24 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v1215 = int32(m.ExcTag)
	v1216 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v1220 = v21 + int32(4)
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v1221 != 0 {
		goto L306
	} else {
		goto L307
	}
L4:
	;
	m.G0 = v21 + int32(16)
	return v1192
L5:
	;
	goto L301
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1428, 4))) = int32(8735440)
	v246 = v21 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v246
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 8))) = int64(0)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 180, 4)))
	v257 = v250
	v262 = v251
	goto L61
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1428, 4))) = int32(8738466)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4)))
	if v29 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v37 = v28
	v43 = v29
	v46 = int32(0)
	goto L9
L9:
	;
	v52 = v43 + int32(32)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v55 = v53 & int32(1023)
	if v55 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L6
L11:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 4)))
	v64 = v56 + int32(8)
	v66 = v55
	goto L16
L12:
	;
	v208 = v37
	v218 = int32(0)
	goto L13
L13:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 92, 4)))
	if v43 == v221 {
		goto L56
	} else {
		goto L57
	}
L14:
	;
	v94 = int32(0)
	v106 = int32(8)
	v108 = v94
	v110 = v94
	goto L20
L15:
	;
	v93 = v46
	goto L14
L16:
	;
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(2))), 0, 1))))
	v85 = (v77 | v80<<(uint(int32(16))%32)) & int32(4198399)
	if v85 != 0 {
		goto L15
	} else {
		goto L18
	}
L17:
	;
	v93 = int32(0)
	goto L14
L18:
	;
	v89 = v66 - int32(1)
	if v89 != 0 {
		v64 = v64 + int32(12)
		v66 = v89
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 4)))
	v120 = v119 + v106
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-int32(4))), 0, 4)))
	if v123 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v208 = v202
	v218 = base.B2i32(v85 != v94)
	goto L13
L22:
	;
	v197 = v108 + int32(1)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	if base.Ui32(v197) < base.Ui32(v198&int32(1023)) {
		v106 = v106 + int32(12)
		v108 = v197
		v110 = v110 + int32(65536)
		goto L20
	} else {
		goto L55
	}
L23:
	;
	goto L24
L24:
	;
	v127 = F_strlen(m, v123)
	mBase = m.M
	v128 = F_strlen(m, l3)
	mBase = m.M
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4)))
	v133 = m.T0[v132].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), v123, v127, l3, v128, int32(0))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v133 != 0 {
		goto L22
	} else {
		goto L28
	}
L26:
	;
	goto L3
L27:
	;
	goto L25
L28:
	;
	goto L29
L29:
	;
	v135 = F__Z16pars_info_createv(m)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v85 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L3
L32:
	;
	goto L30
L33:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(2))), 0, 1))))
	v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	v149 = v110 + (v139<<(uint(int32(9))%32)&int32(32768) | v144&int32(4095))
	goto L35
L34:
	;
	v149 = v108
	goto L35
L35:
	;
	goto L36
L36:
	;
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8)))
	F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v135, int32(8665671), v151)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v161 != 0 {
		v1160 = v161
		goto L5
	} else {
		goto L43
	}
L38:
	;
	goto L3
L39:
	;
	F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m, v135, int32(8589648), v149)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v135, int32(8422987), l4)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L38
	} else {
		goto L41
	}
L41:
	;
	v161 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v135, int32(8942193), l1)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L38
	} else {
		goto L42
	}
L42:
	;
	goto L37
L43:
	;
	if v93&int32(1) == int32(0) {
		goto L22
	} else {
		goto L44
	}
L44:
	;
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(2))), 0, 1))))
	if (v165|v168<<(uint(int32(16))%32))&int32(4198399) != 0 {
		goto L22
	} else {
		goto L45
	}
L45:
	;
	goto L46
L46:
	;
	v174 = F__Z16pars_info_createv(m)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if v187 != 0 {
		v1160 = v187
		goto L5
	} else {
		goto L54
	}
L48:
	;
	goto L3
L49:
	;
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8)))
	F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v174, int32(8665671), v177)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m, v174, int32(8589648), v108)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L48
	} else {
		goto L51
	}
L51:
	;
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v174, int32(8422987), l4)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L48
	} else {
		goto L52
	}
L52:
	;
	v187 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v174, int32(8942193), l1)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L48
	} else {
		goto L53
	}
L53:
	;
	goto L47
L54:
	;
	goto L22
L55:
	;
	goto L21
L56:
	;
	v223 = v218
	goto L58
L57:
	;
	v223 = v46
	goto L58
L58:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 60, 4)))
	if v224 != 0 {
		v37 = v208
		v43 = v224
		v46 = v223
		goto L9
	} else {
		goto L59
	}
L59:
	;
	goto L10
L60:
	;
	v1141 = v21 + int32(4)
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v1142 != 0 {
		goto L298
	} else {
		goto L299
	}
L61:
	;
	if v257+int32(184) != v262 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 192, 4)))
	v661 = v257
	v666 = v655
	goto L169
L63:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 16, 4)))
	v274 = int32(0)
	v285 = v274
	v287 = v274
	goto L66
L64:
	;
	goto L65
L65:
	;
	goto L62
L66:
	;
	v294 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 8, 2))))
	if base.Ui32(v285) < base.Ui32(v294&int32(1023)) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if v287&int32(1) == int32(0) {
		goto L90
	} else {
		goto L91
	}
L68:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 24, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+v285<<(uint(int32(2))%32))), 0, 4)))
	if v302 != 0 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L70
L70:
	;
	goto L67
L71:
	;
	v303 = F_strlen(m, v302)
	mBase = m.M
	v305 = v303
	goto L73
L72:
	;
	v305 = int32(0)
	goto L73
L73:
	;
	v307 = F_strlen(m, l3)
	mBase = m.M
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 4, 4)))
	v312 = m.T0[v311].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), v302, v305, l3, v307, int32(0))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L3
	} else {
		goto L75
	}
L74:
	;
	v285 = v285 + int32(1)
	v287 = v385
	goto L66
L75:
	;
	if v312 != 0 {
		v385 = v287
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v314 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v321 = v315
	v323 = v314
	goto L80
L78:
	;
	goto L79
L79:
	;
	v358 = F__Z16pars_info_createv(m)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L3
	} else {
		goto L84
	}
L80:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	if v334 == v273 {
		v385 = v287
		goto L74
	} else {
		goto L82
	}
L81:
	;
	goto L79
L82:
	;
	v339 = v323 - int32(1)
	if v339 != 0 {
		v321 = v321 + int32(4)
		v323 = v339
		goto L80
	} else {
		goto L83
	}
L83:
	;
	goto L81
L84:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 4, 4)))
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v358, int32(8668071), v361)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L3
	} else {
		goto L85
	}
L85:
	;
	F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m, v358, int32(8589648), v285)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L3
	} else {
		goto L86
	}
L86:
	;
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v358, int32(8422987), l4)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L3
	} else {
		goto L87
	}
L87:
	;
	v371 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v358, int32(8941939), l1)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L3
	} else {
		goto L88
	}
L88:
	;
	if v371 != 0 {
		v1134 = v371
		goto L60
	} else {
		goto L89
	}
L89:
	;
	v385 = int32(1)
	goto L74
L90:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 4, 4)))
	if v595 != 0 {
		goto L160
	} else {
		goto L161
	}
L91:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v398 == int32(0) {
		v431 = v246
		v435 = v246
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v445 = F__Znwm(m, int32(20))
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L3
	} else {
		goto L102
	}
L93:
	;
	v408 = v398
	goto L94
L94:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 16, 4)))
	if base.Ui32(v273) < base.Ui32(v419) {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	v431 = v408
	v435 = v408 + int32(4)
	goto L92
L96:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 4)))
	if v421 != 0 {
		v408 = v421
		goto L94
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	if base.Ui32(v273) <= base.Ui32(v419) {
		goto L90
	} else {
		goto L100
	}
L99:
	;
	v431 = v408
	v435 = v408
	goto L92
L100:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 4, 4)))
	if v423 != 0 {
		v408 = v423
		goto L94
	} else {
		goto L101
	}
L101:
	;
	goto L95
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 8, 4))) = v431
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 16, 4))) = v273
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4))) = v445
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 4)))
	if v453 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v453
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4)))
	v456 = v455
	goto L105
L104:
	;
	v456 = v445
	goto L105
L105:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v461 = base.B2i32(v457 == v456)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 12, 1))) = uint8(v461)
	if v457 == v456 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v573 + int32(1)
	goto L90
L107:
	;
	goto L106
L108:
	;
	v464 = v456
	goto L109
L109:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 8, 4)))
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 12, 1))))
	if v469 != 0 {
		goto L107
	} else {
		goto L111
	}
L110:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
	if v529 != v464 {
		goto L142
	} else {
		goto L143
	}
L111:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 8, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 4)))
	if v471 == v468 {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	goto L110
L113:
	;
	if v457 != v470 {
		v464 = v470
		goto L109
	} else {
		goto L140
	}
L114:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 4, 4)))
	if v473 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	goto L116
L116:
	;
	if v471 == int32(0) {
		goto L112
	} else {
		goto L138
	}
L117:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
	if v483 == v464 {
		goto L121
	} else {
		goto L122
	}
L118:
	;
	v476 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 12, 1))))
	if v476 != 0 {
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v477 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 12, 1))) = uint8(v477)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 12, 1))) = uint8(base.B2i32(v457 == v470))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 12, 1))) = uint8(v477)
	goto L113
L120:
	;
	v502 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 12, 1))) = uint8(v502)
	v504 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 12, 1))) = uint8(v504)
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 4))) = v507
	if v507 != 0 {
		goto L131
	} else {
		goto L132
	}
L121:
	;
	v500 = v468
	v501 = v470
	goto L120
L122:
	;
	goto L123
L123:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4))) = v486
	if v486 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 4))) = v468
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 8, 4)))
	v490 = v489
	goto L126
L125:
	;
	v490 = v470
	goto L126
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 8, 4))) = v490
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 4)))
	if v492 == v468 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 0, 4))) = v468
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 8, 4))) = v485
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 8, 4)))
	v500 = v485
	v501 = v498
	goto L120
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 4))) = v485
	goto L127
L129:
	;
	goto L130
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 4, 4))) = v485
	goto L127
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 8, 4))) = v501
	goto L133
L132:
	;
	goto L133
L133:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4))) = v510
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4)))
	if v512 == v501 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4))) = v501
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 8, 4))) = v506
	goto L106
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4))) = v506
	goto L134
L136:
	;
	goto L137
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 4, 4))) = v506
	goto L134
L138:
	;
	v520 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 12, 1))))
	if v520 != 0 {
		goto L112
	} else {
		goto L139
	}
L139:
	;
	v521 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 12, 1))) = uint8(v521)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 12, 1))) = uint8(base.B2i32(v457 == v470))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 12, 1))) = uint8(v521)
	goto L113
L140:
	;
	goto L107
L141:
	;
	v547 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 12, 1))) = uint8(v547)
	v549 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 12, 1))) = uint8(v549)
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 4, 4)))
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 4, 4))) = v552
	if v552 != 0 {
		goto L152
	} else {
		goto L153
	}
L142:
	;
	v545 = v468
	v546 = v470
	goto L141
L143:
	;
	goto L144
L144:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4))) = v531
	if v531 != 0 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 8, 4))) = v468
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 8, 4)))
	v535 = v534
	goto L147
L146:
	;
	v535 = v470
	goto L147
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 8, 4))) = v535
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 4)))
	if v537 == v468 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 4, 4))) = v468
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 8, 4))) = v529
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 8, 4)))
	v545 = v529
	v546 = v543
	goto L141
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 4))) = v529
	goto L148
L150:
	;
	goto L151
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 4, 4))) = v529
	goto L148
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 8, 4))) = v546
	goto L154
L153:
	;
	goto L154
L154:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 8, 4))) = v555
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4)))
	if v557 == v546 {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 4))) = v546
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 8, 4))) = v551
	goto L107
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4))) = v551
	goto L155
L157:
	;
	goto L158
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 4, 4))) = v551
	goto L155
L159:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v257 = v654
	v262 = v646
	goto L61
L160:
	;
	v601 = v595
	goto L163
L161:
	;
	goto L162
L162:
	;
	v625 = v262
	goto L166
L163:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 4)))
	if v614 != 0 {
		v601 = v614
		goto L163
	} else {
		goto L165
	}
L165:
	;
	v646 = v601
	goto L159
L166:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 8, 4)))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 0, 4)))
	if v625 != v634 {
		v625 = v633
		goto L166
	} else {
		goto L168
	}
L167:
	;
	v646 = v633
	goto L159
L168:
	;
	goto L167
L169:
	;
	if v661+int32(196) != v666 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v1002 == v661 {
		goto L273
	} else {
		goto L274
	}
L171:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 16, 4)))
	v678 = int32(0)
	v685 = v678
	v691 = v678
	goto L174
L172:
	;
	goto L173
L173:
	;
	goto L170
L174:
	;
	v698 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 8, 2))))
	if base.Ui32(v685) < base.Ui32(v698&int32(1023)) {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	if v691&int32(1) == int32(0) {
		goto L192
	} else {
		goto L193
	}
L176:
	;
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 40, 4)))
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702+v685<<(uint(int32(2))%32))), 0, 4)))
	if v706 != 0 {
		goto L179
	} else {
		goto L180
	}
L177:
	;
	goto L178
L178:
	;
	goto L175
L179:
	;
	v707 = F_strlen(m, v706)
	mBase = m.M
	v709 = v707
	goto L181
L180:
	;
	v709 = int32(0)
	goto L181
L181:
	;
	v711 = F_strlen(m, l3)
	mBase = m.M
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 4, 4)))
	v716 = m.T0[v715].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), v706, v709, l3, v711, int32(0))
	mBase = m.M
	v717 = m.ExcPending
	if v717 != 0 {
		goto L3
	} else {
		goto L182
	}
L182:
	;
	if v716 == int32(0) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v720 = F__Z16pars_info_createv(m)
	mBase = m.M
	v721 = m.ExcPending
	if v721 != 0 {
		goto L3
	} else {
		goto L186
	}
L184:
	;
	v737 = v691
	goto L185
L185:
	;
	v685 = v685 + int32(1)
	v691 = v737
	goto L174
L186:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 4, 4)))
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v720, int32(8668071), v723)
	mBase = m.M
	v725 = m.ExcPending
	if v725 != 0 {
		goto L3
	} else {
		goto L187
	}
L187:
	;
	F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m, v720, int32(8589648), v685)
	mBase = m.M
	v728 = m.ExcPending
	if v728 != 0 {
		goto L3
	} else {
		goto L188
	}
L188:
	;
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v720, int32(8422987), l4)
	mBase = m.M
	v731 = m.ExcPending
	if v731 != 0 {
		goto L3
	} else {
		goto L189
	}
L189:
	;
	v733 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v720, int32(8942066), l1)
	mBase = m.M
	v734 = m.ExcPending
	if v734 != 0 {
		goto L3
	} else {
		goto L190
	}
L190:
	;
	if v733 != 0 {
		v1134 = v733
		goto L60
	} else {
		goto L191
	}
L191:
	;
	v737 = int32(1)
	goto L185
L192:
	;
	v942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 4, 4)))
	if v942 != 0 {
		goto L262
	} else {
		goto L263
	}
L193:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v745 == int32(0) {
		v778 = v246
		v782 = v246
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v792 = F__Znwm(m, int32(20))
	mBase = m.M
	v793 = m.ExcPending
	if v793 != 0 {
		goto L3
	} else {
		goto L204
	}
L195:
	;
	v754 = v745
	goto L196
L196:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 16, 4)))
	if base.Ui32(v677) < base.Ui32(v766) {
		goto L198
	} else {
		goto L199
	}
L197:
	;
	v778 = v754
	v782 = v754 + int32(4)
	goto L194
L198:
	;
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 4)))
	if v768 != 0 {
		v754 = v768
		goto L196
	} else {
		goto L201
	}
L199:
	;
	goto L200
L200:
	;
	if base.Ui32(v677) <= base.Ui32(v766) {
		goto L192
	} else {
		goto L202
	}
L201:
	;
	v778 = v754
	v782 = v754
	goto L194
L202:
	;
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 4, 4)))
	if v770 != 0 {
		v754 = v770
		goto L196
	} else {
		goto L203
	}
L203:
	;
	goto L197
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 8, 4))) = v778
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 16, 4))) = v677
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 0, 4))) = v792
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v799)), 0, 4)))
	if v800 != 0 {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v800
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 0, 4)))
	v803 = v802
	goto L207
L206:
	;
	v803 = v792
	goto L207
L207:
	;
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v808 = base.B2i32(v804 == v803)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 12, 1))) = uint8(v808)
	if v804 == v803 {
		goto L209
	} else {
		goto L210
	}
L208:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v920 + int32(1)
	goto L192
L209:
	;
	goto L208
L210:
	;
	v811 = v803
	goto L211
L211:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 8, 4)))
	v816 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 12, 1))))
	if v816 != 0 {
		goto L209
	} else {
		goto L213
	}
L212:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 0, 4)))
	if v876 != v811 {
		goto L244
	} else {
		goto L245
	}
L213:
	;
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 8, 4)))
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 0, 4)))
	if v818 == v815 {
		goto L216
	} else {
		goto L217
	}
L214:
	;
	goto L212
L215:
	;
	if v804 != v817 {
		v811 = v817
		goto L211
	} else {
		goto L242
	}
L216:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 4, 4)))
	if v820 == int32(0) {
		goto L219
	} else {
		goto L220
	}
L217:
	;
	goto L218
L218:
	;
	if v818 == int32(0) {
		goto L214
	} else {
		goto L240
	}
L219:
	;
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 0, 4)))
	if v830 == v811 {
		goto L223
	} else {
		goto L224
	}
L220:
	;
	v823 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 12, 1))))
	if v823 != 0 {
		goto L219
	} else {
		goto L221
	}
L221:
	;
	v824 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 12, 1))) = uint8(v824)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 12, 1))) = uint8(base.B2i32(v804 == v817))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 12, 1))) = uint8(v824)
	goto L215
L222:
	;
	v849 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 12, 1))) = uint8(v849)
	v851 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 12, 1))) = uint8(v851)
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 0, 4)))
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 0, 4))) = v854
	if v854 != 0 {
		goto L233
	} else {
		goto L234
	}
L223:
	;
	v847 = v815
	v848 = v817
	goto L222
L224:
	;
	goto L225
L225:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 4, 4)))
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 4, 4))) = v833
	if v833 != 0 {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 8, 4))) = v815
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 8, 4)))
	v837 = v836
	goto L228
L227:
	;
	v837 = v817
	goto L228
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 8, 4))) = v837
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 0, 4)))
	if v839 == v815 {
		goto L230
	} else {
		goto L231
	}
L229:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 0, 4))) = v815
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 8, 4))) = v832
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 8, 4)))
	v847 = v832
	v848 = v845
	goto L222
L230:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 0, 4))) = v832
	goto L229
L231:
	;
	goto L232
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 4, 4))) = v832
	goto L229
L233:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 8, 4))) = v848
	goto L235
L234:
	;
	goto L235
L235:
	;
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 8, 4))) = v857
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4)))
	if v859 == v848 {
		goto L237
	} else {
		goto L238
	}
L236:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 4, 4))) = v848
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 8, 4))) = v853
	goto L208
L237:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4))) = v853
	goto L236
L238:
	;
	goto L239
L239:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 4, 4))) = v853
	goto L236
L240:
	;
	v867 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 12, 1))))
	if v867 != 0 {
		goto L214
	} else {
		goto L241
	}
L241:
	;
	v868 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 12, 1))) = uint8(v868)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 12, 1))) = uint8(base.B2i32(v804 == v817))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 12, 1))) = uint8(v868)
	goto L215
L242:
	;
	goto L209
L243:
	;
	v894 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 12, 1))) = uint8(v894)
	v896 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 12, 1))) = uint8(v896)
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 4, 4)))
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 4, 4))) = v899
	if v899 != 0 {
		goto L254
	} else {
		goto L255
	}
L244:
	;
	v892 = v815
	v893 = v817
	goto L243
L245:
	;
	goto L246
L246:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 0, 4))) = v878
	if v878 != 0 {
		goto L247
	} else {
		goto L248
	}
L247:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 8, 4))) = v815
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 8, 4)))
	v882 = v881
	goto L249
L248:
	;
	v882 = v817
	goto L249
L249:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 8, 4))) = v882
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882)), 0, 4)))
	if v884 == v815 {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 4, 4))) = v815
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 8, 4))) = v876
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 8, 4)))
	v892 = v876
	v893 = v890
	goto L243
L251:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882)), 0, 4))) = v876
	goto L250
L252:
	;
	goto L253
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882)), 4, 4))) = v876
	goto L250
L254:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 8, 4))) = v893
	goto L256
L255:
	;
	goto L256
L256:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 8, 4))) = v902
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 0, 4)))
	if v904 == v893 {
		goto L258
	} else {
		goto L259
	}
L257:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 0, 4))) = v893
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 8, 4))) = v898
	goto L209
L258:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 0, 4))) = v898
	goto L257
L259:
	;
	goto L260
L260:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 4, 4))) = v898
	goto L257
L261:
	;
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v661 = v1001
	v666 = v993
	goto L169
L262:
	;
	v948 = v942
	goto L265
L263:
	;
	goto L264
L264:
	;
	v972 = v666
	goto L268
L265:
	;
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v948)), 0, 4)))
	if v961 != 0 {
		v948 = v961
		goto L265
	} else {
		goto L267
	}
L267:
	;
	v993 = v948
	goto L261
L268:
	;
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 8, 4)))
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 0, 4)))
	if v972 != v981 {
		v972 = v980
		goto L268
	} else {
		goto L270
	}
L269:
	;
	v993 = v980
	goto L261
L270:
	;
	goto L269
L271:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1428, 4))) = int32(8953159)
	v1114 = v21 + int32(4)
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v1115 != 0 {
		goto L294
	} else {
		goto L295
	}
L272:
	;
	v1017 = v1011
	goto L279
L273:
	;
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v1004 == int32(0) {
		goto L271
	} else {
		goto L276
	}
L274:
	;
	goto L275
L275:
	;
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v1009 == v246 {
		goto L271
	} else {
		goto L278
	}
L276:
	;
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v1007 != v246 {
		v1011 = v1007
		goto L272
	} else {
		goto L277
	}
L277:
	;
	goto L271
L278:
	;
	v1011 = v1009
	goto L272
L279:
	;
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 16, 4)))
	F__Z30dict_foreign_remove_from_cacheP14dict_foreign_t(m, v1030)
	mBase = m.M
	v1032 = m.ExcPending
	if v1032 != 0 {
		goto L3
	} else {
		goto L281
	}
L280:
	;
	goto L271
L281:
	;
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 4, 4)))
	if v1033 != 0 {
		goto L283
	} else {
		goto L284
	}
L282:
	;
	if v1079 != v246 {
		v1017 = v1079
		goto L279
	} else {
		goto L292
	}
L283:
	;
	v1041 = v1033
	goto L286
L284:
	;
	goto L285
L285:
	;
	v1058 = v1017
	goto L289
L286:
	;
	v1052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 0, 4)))
	if v1052 != 0 {
		v1041 = v1052
		goto L286
	} else {
		goto L288
	}
L288:
	;
	v1079 = v1041
	goto L282
L289:
	;
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1058)), 8, 4)))
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 0, 4)))
	if v1058 != v1072 {
		v1058 = v1071
		goto L289
	} else {
		goto L291
	}
L290:
	;
	v1079 = v1071
	goto L282
L291:
	;
	goto L290
L292:
	;
	goto L280
L293:
	;
	v1192 = int32(0)
	goto L4
L294:
	;
	v1116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1115)), 0, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v1114, v1116)
	mBase = m.M
	v1118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1115)), 4, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v1114, v1118)
	mBase = m.M
	F___wrap_free(m, v1115)
	mBase = m.M
	goto L296
L295:
	;
	goto L296
L296:
	;
	goto L293
L297:
	;
	v1160 = v1134
	goto L5
L298:
	;
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1142)), 0, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v1141, v1143)
	mBase = m.M
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1142)), 4, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v1141, v1145)
	mBase = m.M
	F___wrap_free(m, v1142)
	mBase = m.M
	goto L300
L299:
	;
	goto L300
L300:
	;
	goto L297
L301:
	;
	F__Z15my_error_innodb7dberr_tPKcm(m, v1160, l2, int32(0))
	mBase = m.M
	v1168 = m.ExcPending
	if v1168 != 0 {
		goto L303
	} else {
		goto L304
	}
L302:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1428, 4))) = int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1496, 4))) = int32(0)
	v1192 = int32(1)
	goto L4
L303:
	;
	goto L3
L304:
	;
	goto L302
L305:
	;
	{
		m.ExcTag = uint32(v1215)
		m.ExcVals[0] = uint64(v1216)
		m.ExcPending = 1
	}
	goto L309
L306:
	;
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 0, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v1220, v1222)
	mBase = m.M
	v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 4, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v1220, v1224)
	mBase = m.M
	F___wrap_free(m, v1221)
	mBase = m.M
	goto L308
L307:
	;
	goto L308
L308:
	;
	goto L305
L309:
	;
	return int32(0)
}
func F__ZL26store_schema_period_recordP3THDP10TABLE_LISTP5TABLEPK25st_mysql_const_lex_stringS7_RKN11TABLE_SHARE13period_info_tE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v54 int32
	_ = v54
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
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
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
	var v77 int32
	_ = v77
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
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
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
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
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
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 252, 4)))
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v13<<(uint(int32(2))%32))), 0, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 89, 1))))
	if base.Ui32(v18) <= base.Ui32(int32(1)) {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 48, 4)))
		v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32) int32)(m, v22, int32(8609852), int32(3), v26)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 4)))
			v39 = m.T0[v38].(func(*base.Module, int32, int32, int32, int32) int32)(m, v34, v35, v36, v26)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 48, 4)))
				v47 = m.T0[v46].(func(*base.Module, int32, int32, int32, int32) int32)(m, v42, v43, v44, v26)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
				} else {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 48, 4)))
					v55 = m.T0[v54].(func(*base.Module, int32, int32, int32, int32) int32)(m, v50, v51, v52, v26)
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						return int32(0)
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 252, 4)))
						v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 2, 2))))
						v59 = int32(2)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v58<<(uint(v59)%32))), 0, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v65<<(uint(v59)%32))), 0, 4)))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 8, 4)))
						if v72 != 0 {
							v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
							v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 102, 1))))
							v77 = v73 & (v74 ^ int32(-1))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v77)
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 4)))
							v81 = v80
						} else {
							v81 = v71
						}
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 24, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 4)))
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 48, 4)))
						v86 = m.T0[v85].(func(*base.Module, int32, int32, int32, int32) int32)(m, v81, v82, v83, v26)
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							return int32(0)
						} else {
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 20, 4)))
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4)))
							if v92 != 0 {
								v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 102, 1))))
								v97 = v93 & (v94 ^ int32(-1))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v97)
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 20, 4)))
								v101 = v100
							} else {
								v101 = v91
							}
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 24, 4)))
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 28, 4)))
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 48, 4)))
							v106 = m.T0[v105].(func(*base.Module, int32, int32, int32, int32) int32)(m, v101, v102, v103, v26)
							mBase = m.M
							v107 = m.ExcPending
							if v107 != 0 {
								return int32(0)
							} else {
								v108 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l2)
								mBase = m.M
								v109 = m.ExcPending
								if v109 != 0 {
									return int32(0)
								} else {
									v117 = v108
									return v117
								}
							}
						}
					}
				}
			}
		}
	} else {
		v117 = int32(0)
		return v117
	}
}
func F__ZL26tdc_delete_share_from_hashP11TDC_element(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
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
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	v11 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 840, 4))) = v11
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
	if v15 != 0 {
		v17 = v15
		for {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
			v23 = F___pthread_mutex_lock(m, v22)
			mBase = m.M
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 4)))
			if v24 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 4))) = int32(1)
				v30 = v22 + int32(28)
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
				if v32 == int32(0) {
					v36 = F___private_cond_signal(m, v30, int32(1))
					mBase = m.M
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
					if v37 != 0 {
						v39 = v22 + int32(36)
						for {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
							v46 = base.AtomicRmwCmpxchg32(m, v39, int32(0), v42, v42+int32(1))
							if v42 != v46 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v39, int32(1))
						mBase = m.M
					} else {
					}
				}
			} else {
			}
			v56 = F___pthread_mutex_unlock(m, v22)
			mBase = m.M
			if v21 != 0 {
				v17 = v21
				continue
			} else {
				break
			}
			break
		}
		for {
			v67 = F___pthread_cond_timedwait(m, l0+int32(428), l0+int32(400), int32(0))
			mBase = m.M
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
			if v68 != 0 {
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v76 = F___pthread_mutex_unlock(m, l0+int32(400))
	mBase = m.M
	if v9 != 0 {
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16376, 4)))
		if v77 == int32(0) {
			v81 = F_lf_pinbox_get_pins(m, int32(27751968))
			mBase = m.M
			v82 = m.ExcPending
			if v82 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16376, 4))) = v81
				v84 = v81
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
				v87 = F_lf_hash_delete(m, int32(27751948), v84, l0, v86)
				mBase = m.M
				v88 = m.ExcPending
				if v88 != 0 {
					return
				} else {
					F__ZN11TABLE_SHARE7destroyEv(m, v10)
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
						return
					} else {
						return
					}
				}
			}
		} else {
			v84 = v77
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
			v87 = F_lf_hash_delete(m, int32(27751948), v84, l0, v86)
			mBase = m.M
			v88 = m.ExcPending
			if v88 != 0 {
				return
			} else {
				F__ZN11TABLE_SHARE7destroyEv(m, v10)
				mBase = m.M
				v90 = m.ExcPending
				if v90 != 0 {
					return
				} else {
					return
				}
			}
		}
	} else {
		v93 = F_lf_pinbox_get_pins(m, int32(27751968))
		mBase = m.M
		v94 = m.ExcPending
		if v94 != 0 {
			return
		} else {
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
			v96 = F_lf_hash_delete(m, int32(27751948), v93, l0, v95)
			mBase = m.M
			v97 = m.ExcPending
			if v97 != 0 {
				return
			} else {
				F_lf_pinbox_put_pins(m, v93)
				mBase = m.M
				v99 = m.ExcPending
				if v99 != 0 {
					return
				} else {
					F__ZN11TABLE_SHARE7destroyEv(m, v10)
					mBase = m.M
					v101 = m.ExcPending
					if v101 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	}
}
