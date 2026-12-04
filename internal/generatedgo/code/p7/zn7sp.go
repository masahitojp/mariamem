package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	if base.Ui32(v10) <= base.Ui32(l1) {
		m.G0 = v8 + int32(16)
		return
	} else {
		v13 = l0 + int32(2348)
		v15 = v8 + int32(12)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
		if base.Ui32(v17) <= base.Ui32(l1) {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
			if v19 == int32(0) {
			} else {
				base.MemoryFill(m, v15, int32(0), v19)
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
			if v24 == int32(0) {
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
				base.MemoryCopy(m, v15, v27+l1*v24, v24)
			}
		}
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
		if v35 == int32(0) {
			m.G0 = v8 + int32(16)
			return
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
			if v38 != 0 {
				m.G0 = v8 + int32(16)
				return
			} else {
				v39 = m.G1
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(372))), 0, 4)))
				v44 = F_thd_alloc(m, v42, int32(8))
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v44 == int32(0) {
					} else {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v35
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v54
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						if l2 == v57 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v44
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v44
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v61 + int32(1)
					}
					m.G0 = v8 + int32(16)
					return
				}
			}
		}
	}
}
func F__ZN7sp_head14add_instr_jumpEP3THDP11sp_pcontextj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int64
	_ = v26
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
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
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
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
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v13 = F_alloc_root(m, v11, int32(56))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v13 != 0 {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = v24
			v26 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 8))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v24
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 2))) = uint16(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 8))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = int32(17032808)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(17032740)
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v46
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l0 + int32(36)
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 10560, 4)))
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 88, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v56
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v13
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4)))
			v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return int32(0)
			} else {
				if v62 != int32(5) {
					v107 = F_insert_dynamic(m, l0+int32(2348), v9+int32(12))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						v115 = base.B2i32(v107 != int32(0))
						m.G0 = v9 + int32(16)
						return v115
					}
				} else {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 4)))
					if v66 == int32(0) {
						v107 = F_insert_dynamic(m, l0+int32(2348), v9+int32(12))
						mBase = m.M
						v108 = m.ExcPending
						if v108 != 0 {
							return int32(0)
						} else {
							v115 = base.B2i32(v107 != int32(0))
							m.G0 = v9 + int32(16)
							return v115
						}
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 52, 4)))
						v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v13)
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return int32(0)
						} else {
							if v71 == int32(0) {
							} else {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v75
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2508, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v77
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2512, 4)))
								if v75 != 0 {
									v82 = v79
								} else {
									v82 = v71 + int32(4)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 8, 4))) = v82
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2512, 4))) = l0 + int32(2508)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 8))) = int64(0)
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2488, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2488, 4))) = v90 + int32(1)
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = v71
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4))) = v89 + int32(188)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 188, 4))) = int32(0)
							}
							v107 = F_insert_dynamic(m, l0+int32(2348), v9+int32(12))
							mBase = m.M
							v108 = m.ExcPending
							if v108 != 0 {
								return int32(0)
							} else {
								v115 = base.B2i32(v107 != int32(0))
								m.G0 = v9 + int32(16)
								return v115
							}
						}
					}
				}
			}
		} else {
			v115 = int32(1)
			m.G0 = v9 + int32(16)
			return v115
		}
	}
}
func F__ZN7sp_head16add_to_free_listEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = l2
	goto L4
L2:
	;
	goto L3
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	if v11 != 0 {
		v9 = v11
		goto L4
	} else {
		goto L6
	}
L5:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l2
	goto L3
L6:
	;
	goto L5
L7:
	;
	return
L8:
	;
	return
L9:
	;
	if v23 != int32(5) {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2512, 4))) = l0 + int32(2508)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v32 == int32(0) {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v38 = v32
	goto L12
L12:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 112, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, v38)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L8
	} else {
		goto L14
	}
L13:
	;
	goto L7
L14:
	;
	if v42 == int32(21) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 4))) = v46 + int32(1)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2512, 4))) = v38 + int32(184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 184, 4))) = int32(0)
	goto L17
L16:
	;
	goto L17
L17:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4)))
	if v57 != 0 {
		v38 = v57
		goto L12
	} else {
		goto L18
	}
L18:
	;
	goto L13
}
func F__ZN7sp_head18set_local_variableEP3THDP11sp_pcontextPK19Sp_rcontext_handlerP11sp_variableP4ItemP3LEXbRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v91 int64
	_ = v91
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v117 int32
	_ = v117
	var v124 int64
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	v8 = l7
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	if l5 != 0 {
		v54 = l5
		v56 = int64(4294967748)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v56
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 408, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = v56
		v62 = int32(1)
		v63 = int32(0)
		v65 = m.T0[v59].(func(*base.Module, int32, int32, int32, int32) int32)(m, v54, v15, v63, v63)
		mBase = m.M
		v66 = m.ExcPending
		if v66 != 0 {
			return int32(0)
		} else {
			if v65 != 0 {
				v196 = v62
				m.G0 = v15 + int32(16)
				return v196
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v69 = F_alloc_root(m, v67, int32(120))
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					m.ExcPending = 0
					m.G0 = v15
					F__ZSt9terminatev(m)
					mBase = m.M
					v76 = m.ExcPending
					if v76 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v69 == int32(0) {
						v196 = v62
						m.G0 = v15 + int32(16)
						return v196
					} else {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
						v81 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 32, 4))) = v81
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 24, 4))) = v80
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 4))) = v81
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 2))) = uint16(v81)
						v89 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4))) = v89
						v91 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 8))) = v91
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 52, 1))) = uint8(v89)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 44, 8))) = v91
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 40, 1))) = uint8(v8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4))) = l6
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(17031480)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4057, 1))) = uint8(v89)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 56, 4))) = int32(18521900)
						v105, v105__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v69, int32(60), v105, v105__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 76, 2))) = uint16(v81)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 92, 4))) = v81
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 88, 4))) = v69 + int32(84)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 80, 8))) = v91
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4396, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 104, 4))) = v79
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 100, 4))) = l3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 96, 4))) = v117
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 108, 4))) = v54
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(17031684)
						v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 112, 8))) = v124
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = v127
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4))) = v81
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4))) = l0 + int32(36)
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 10560, 4)))
						v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 88, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 32, 4))) = v137
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v69
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
						v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 24, 4)))
						v143 = m.T0[v142].(func(*base.Module, int32) int32)(m, v140)
						mBase = m.M
						v144 = m.ExcPending
						if v144 != 0 {
							return int32(0)
						} else {
							if v143 != int32(5) {
								v188 = F_insert_dynamic(m, l0+int32(2348), v15+int32(8))
								mBase = m.M
								v189 = m.ExcPending
								if v189 != 0 {
									return int32(0)
								} else {
									v196 = base.B2i32(v188 != int32(0))
									m.G0 = v15 + int32(16)
									return v196
								}
							} else {
								v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 4)))
								if v147 == int32(0) {
									v188 = F_insert_dynamic(m, l0+int32(2348), v15+int32(8))
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return int32(0)
									} else {
										v196 = base.B2i32(v188 != int32(0))
										m.G0 = v15 + int32(16)
										return v196
									}
								} else {
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 52, 4)))
									v152 = m.T0[v151].(func(*base.Module, int32) int32)(m, v69)
									mBase = m.M
									v153 = m.ExcPending
									if v153 != 0 {
										return int32(0)
									} else {
										if v152 == int32(0) {
										} else {
											v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = v156
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2508, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4))) = v158
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2512, 4)))
											if v156 != 0 {
												v163 = v160
											} else {
												v163 = v152 + int32(4)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 8, 4))) = v163
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2512, 4))) = l0 + int32(2508)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 8))) = int64(0)
											v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2488, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2488, 4))) = v171 + int32(1)
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = v152
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4))) = v170 + int32(188)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 188, 4))) = int32(0)
										}
										v188 = F_insert_dynamic(m, l0+int32(2348), v15+int32(8))
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return int32(0)
										} else {
											v196 = base.B2i32(v188 != int32(0))
											m.G0 = v15 + int32(16)
											return v196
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
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
		if v17 != 0 {
			v54 = v17
			v56 = int64(4294967748)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v56
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 408, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = v56
			v62 = int32(1)
			v63 = int32(0)
			v65 = m.T0[v59].(func(*base.Module, int32, int32, int32, int32) int32)(m, v54, v15, v63, v63)
			mBase = m.M
			v66 = m.ExcPending
			if v66 != 0 {
				return int32(0)
			} else {
				if v65 != 0 {
					v196 = v62
					m.G0 = v15 + int32(16)
					return v196
				} else {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v69 = F_alloc_root(m, v67, int32(120))
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						m.ExcPending = 0
						m.G0 = v15
						F__ZSt9terminatev(m)
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v69 == int32(0) {
							v196 = v62
							m.G0 = v15 + int32(16)
							return v196
						} else {
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
							v81 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 32, 4))) = v81
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 4))) = l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 24, 4))) = v80
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 4))) = v81
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 2))) = uint16(v81)
							v89 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4))) = v89
							v91 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 8))) = v91
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 52, 1))) = uint8(v89)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 44, 8))) = v91
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 40, 1))) = uint8(v8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4))) = l6
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(17031480)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4057, 1))) = uint8(v89)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 56, 4))) = int32(18521900)
							v105, v105__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v69, int32(60), v105, v105__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 76, 2))) = uint16(v81)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 92, 4))) = v81
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 88, 4))) = v69 + int32(84)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 80, 8))) = v91
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4396, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 104, 4))) = v79
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 100, 4))) = l3
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 96, 4))) = v117
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 108, 4))) = v54
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(17031684)
							v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 112, 8))) = v124
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = v127
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4))) = v81
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4))) = l0 + int32(36)
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 10560, 4)))
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 88, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 32, 4))) = v137
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v69
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
							v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 24, 4)))
							v143 = m.T0[v142].(func(*base.Module, int32) int32)(m, v140)
							mBase = m.M
							v144 = m.ExcPending
							if v144 != 0 {
								return int32(0)
							} else {
								if v143 != int32(5) {
									v188 = F_insert_dynamic(m, l0+int32(2348), v15+int32(8))
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return int32(0)
									} else {
										v196 = base.B2i32(v188 != int32(0))
										m.G0 = v15 + int32(16)
										return v196
									}
								} else {
									v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 4)))
									if v147 == int32(0) {
										v188 = F_insert_dynamic(m, l0+int32(2348), v15+int32(8))
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return int32(0)
										} else {
											v196 = base.B2i32(v188 != int32(0))
											m.G0 = v15 + int32(16)
											return v196
										}
									} else {
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
										v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 52, 4)))
										v152 = m.T0[v151].(func(*base.Module, int32) int32)(m, v69)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return int32(0)
										} else {
											if v152 == int32(0) {
											} else {
												v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = v156
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2508, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4))) = v158
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2512, 4)))
												if v156 != 0 {
													v163 = v160
												} else {
													v163 = v152 + int32(4)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 8, 4))) = v163
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2512, 4))) = l0 + int32(2508)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 8))) = int64(0)
												v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
												v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2488, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2488, 4))) = v171 + int32(1)
												v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = v152
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4))) = v170 + int32(188)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 188, 4))) = int32(0)
											}
											v188 = F_insert_dynamic(m, l0+int32(2348), v15+int32(8))
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return int32(0)
											} else {
												v196 = base.B2i32(v188 != int32(0))
												m.G0 = v15 + int32(16)
												return v196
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
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v20 = F_alloc_root(m, v18, int32(84))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				m.ExcPending = 0
				m.G0 = v15
				F__ZSt9terminatev(m)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v20 == int32(0) {
					v196 = int32(1)
					m.G0 = v15 + int32(16)
					return v196
				} else {
					v33 = F__ZN4ItemC2EP3THD(m, v20, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4))) = int32(16281048)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(16280172)
					v38 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 74, 1))) = uint8(v38)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 4))) = int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 52, 4))) = int32(8761110)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 8))) = int64(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = int32(18521900)
					v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 2))))
					v52 = v50 | v38
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 2))) = uint16(v52)
					v54 = v33
					v56 = int64(4294967748)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v56
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 408, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = v56
					v62 = int32(1)
					v63 = int32(0)
					v65 = m.T0[v59].(func(*base.Module, int32, int32, int32, int32) int32)(m, v54, v15, v63, v63)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						if v65 != 0 {
							v196 = v62
							m.G0 = v15 + int32(16)
							return v196
						} else {
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v69 = F_alloc_root(m, v67, int32(120))
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								m.ExcPending = 0
								m.G0 = v15
								F__ZSt9terminatev(m)
								mBase = m.M
								v76 = m.ExcPending
								if v76 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v69 == int32(0) {
									v196 = v62
									m.G0 = v15 + int32(16)
									return v196
								} else {
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
									v81 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 32, 4))) = v81
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 4))) = l2
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 24, 4))) = v80
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 4))) = v81
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 2))) = uint16(v81)
									v89 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4))) = v89
									v91 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 8))) = v91
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 52, 1))) = uint8(v89)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 44, 8))) = v91
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 40, 1))) = uint8(v8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4))) = l6
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(17031480)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4057, 1))) = uint8(v89)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 56, 4))) = int32(18521900)
									v105, v105__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v69, int32(60), v105, v105__h)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 76, 2))) = uint16(v81)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 92, 4))) = v81
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 88, 4))) = v69 + int32(84)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 80, 8))) = v91
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4396, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 104, 4))) = v79
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 100, 4))) = l3
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 96, 4))) = v117
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 108, 4))) = v54
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(17031684)
									v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 112, 8))) = v124
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = v127
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4))) = v81
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4))) = l0 + int32(36)
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4)))
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 10560, 4)))
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 88, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 32, 4))) = v137
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v69
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 24, 4)))
									v143 = m.T0[v142].(func(*base.Module, int32) int32)(m, v140)
									mBase = m.M
									v144 = m.ExcPending
									if v144 != 0 {
										return int32(0)
									} else {
										if v143 != int32(5) {
											v188 = F_insert_dynamic(m, l0+int32(2348), v15+int32(8))
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return int32(0)
											} else {
												v196 = base.B2i32(v188 != int32(0))
												m.G0 = v15 + int32(16)
												return v196
											}
										} else {
											v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 4)))
											if v147 == int32(0) {
												v188 = F_insert_dynamic(m, l0+int32(2348), v15+int32(8))
												mBase = m.M
												v189 = m.ExcPending
												if v189 != 0 {
													return int32(0)
												} else {
													v196 = base.B2i32(v188 != int32(0))
													m.G0 = v15 + int32(16)
													return v196
												}
											} else {
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
												v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 52, 4)))
												v152 = m.T0[v151].(func(*base.Module, int32) int32)(m, v69)
												mBase = m.M
												v153 = m.ExcPending
												if v153 != 0 {
													return int32(0)
												} else {
													if v152 == int32(0) {
													} else {
														v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = v156
														v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2508, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4))) = v158
														v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2512, 4)))
														if v156 != 0 {
															v163 = v160
														} else {
															v163 = v152 + int32(4)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 8, 4))) = v163
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2512, 4))) = l0 + int32(2508)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 8))) = int64(0)
														v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
														v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2488, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2488, 4))) = v171 + int32(1)
														v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = v152
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4))) = v170 + int32(188)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 188, 4))) = int32(0)
													}
													v188 = F_insert_dynamic(m, l0+int32(2348), v15+int32(8))
													mBase = m.M
													v189 = m.ExcPending
													if v189 != 0 {
														return int32(0)
													} else {
														v196 = base.B2i32(v188 != int32(0))
														m.G0 = v15 + int32(16)
														return v196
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
func F__ZN7sp_head25spvar_fill_type_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_S6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v27 int64
	_ = v27
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v40 int32
	_ = v40
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v12 = F_alloc_root(m, v10, int32(28))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v9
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
			v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v22
			v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7192, 8)))
			if v27&int64(16) == int64(0) {
				v32 = l3
			} else {
				v32 = int32(16786520)
			}
			v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v33
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = v35
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4))) = v12
			v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 8))) = v38
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v40 | int32(8192)
		} else {
		}
		return base.B2i32(v12 == int32(0))
	}
}
func F__ZN7sp_head26is_not_allowed_in_functionEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	v5 = m.G0
	v7 = v5 + int32(-64)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v9&int32(16) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 4))) = int32(8758818)
		F_my_error(m, int32(1336), int32(0), v5+int32(-16))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 2))))
			m.G0 = v7 - int32(-64)
			return base.B2i32(v65&int32(3288) != int32(0))
		}
	} else {
		if v9&int32(8) != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = l1
			F_my_error(m, int32(1415), int32(0), v5+int32(-32))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 2))))
				m.G0 = v7 - int32(-64)
				return base.B2i32(v65&int32(3288) != int32(0))
			}
		} else {
			if v9&int32(64) != 0 {
				v34 = int32(0)
				F_my_error(m, int32(1445), v34, v34)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 2))))
					m.G0 = v7 - int32(-64)
					return base.B2i32(v65&int32(3288) != int32(0))
				}
			} else {
				if v9&int32(128) != 0 {
					v41 = int32(0)
					F_my_error(m, int32(1422), v41, v41)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 2))))
						m.G0 = v7 - int32(-64)
						return base.B2i32(v65&int32(3288) != int32(0))
					}
				} else {
					if v9&int32(1024) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(8729576)
						F_my_error(m, int32(1336), int32(0), v5+int32(-48))
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 2))))
							m.G0 = v7 - int32(-64)
							return base.B2i32(v65&int32(3288) != int32(0))
						}
					} else {
						if v9&int32(2048) == int32(0) {
							v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 2))))
							m.G0 = v7 - int32(-64)
							return base.B2i32(v65&int32(3288) != int32(0))
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8765555)
							F_my_error(m, int32(1336), int32(0), v7)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								return int32(0)
							} else {
								v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 2))))
								m.G0 = v7 - int32(-64)
								return base.B2i32(v65&int32(3288) != int32(0))
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN7sp_head29add_used_tables_to_table_listEP3THDPPP10TABLE_LISTS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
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
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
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
	var v107 int32
	_ = v107
	var v111 int64
	_ = v111
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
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
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	v5 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(32)
	m.G0 = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = int32(16782440)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v29 == int32(5) {
		v57 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2428, 4)))
	if v58 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	if v34 == int32(3) {
		v57 = int32(0)
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if v38 == v39 {
		v57 = int32(0)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v42 = v24 + int32(12)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v45
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v51
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v53
	goto L5
L5:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v57 = v55
	goto L1
L6:
	;
	m.G0 = v24 + int32(32)
	return
L7:
	;
	v60 = l0 + int32(2416)
	v71 = v5
	goto L10
L8:
	;
	goto L9
L9:
	;
	if v57 != 0 {
		goto L35
	} else {
		goto L36
	}
L10:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
	if base.Ui32(v71) < base.Ui32(v83) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	goto L9
L12:
	;
	v250 = v71 + int32(1)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2428, 4)))
	if base.Ui32(v250) < base.Ui32(v251) {
		v71 = v250
		goto L10
	} else {
		goto L34
	}
L13:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 1))))
	if v91 != 0 {
		goto L12
	} else {
		goto L17
	}
L14:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v71*int32(12))), 8, 4)))
	v90 = v89
	goto L16
L15:
	;
	v90 = int32(0)
	goto L16
L16:
	;
	goto L13
L17:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4)))
	v96 = F_alloc_root(m, v92, v93*int32(1304))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return
L19:
	;
	if v96 == int32(0) {
		goto L6
	} else {
		goto L20
	}
L20:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	v103 = F_memdup_root(m, v100, v101, v102)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	if v103 == int32(0) {
		goto L6
	} else {
		goto L22
	}
L22:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4)))
	if v107 == int32(0) {
		goto L12
	} else {
		goto L23
	}
L23:
	;
	v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))))
	v120 = v96
	v127 = int32(0)
	goto L24
L24:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
	v139 = int32(1)
	v140 = v103 + v137 + v139
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4)))
	v144 = v140 + v141 + v139
	v145 = F_strlen(m, v144)
	mBase = m.M
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 33, 1))))
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 32, 1))))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 20, 4)))
	base.MemoryFill(m, v120, int32(0), int32(1304))
	v154 = int32(6)
	v155 = base.B2i32(v154 < v148)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(578))), 0, 1))) = uint8(v155)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(556))), 0, 4))) = v148
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(48))), 0, 4))) = v145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(44))), 0, 4))) = v144
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(28))), 0, 8))) = base.I64_extend_i32_u(v140) | base.I64_extend_i32_u(v141)<<(uint(int64(32))%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(20))), 0, 8))) = base.I64_extend_i32_u(v103) | v111<<(uint(int64(32))%64)
	if v148 == v154 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L12
L26:
	;
	v185 = int32(7)
	goto L28
L27:
	;
	v185 = int32(3)
	goto L28
L28:
	;
	if v154 < v148 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v186 = int32(4)
	goto L31
L30:
	;
	v186 = v185
	goto L31
L31:
	;
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v120+int32(756), int32(2), v103, v140, v186, int32(1), int32(8595252), int32(2687))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L18
	} else {
		goto L32
	}
L32:
	;
	v194 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(652))), 0, 4))) = v194
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(613))), 0, 1))) = uint8(v194)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(616))), 0, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(732))), 0, 1))) = uint8(v147)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(268))), 0, 4))) = l3
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4))) = v120
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(8))), 0, 4))) = v214
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v120 + int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(1288))), 0, 1))) = uint8(v146)
	v225 = v127 + v194
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4)))
	if base.Ui32(v225) < base.Ui32(v226) {
		v120 = v120 + int32(1304)
		v127 = v225
		goto L24
	} else {
		goto L33
	}
L33:
	;
	goto L25
L34:
	;
	goto L11
L35:
	;
	v275 = v24 + int32(12)
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4))) = v276
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4))) = v278
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v280
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v282
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v284
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v286
	goto L38
L36:
	;
	goto L37
L37:
	;
	goto L6
L38:
	;
	goto L37
}
