package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z29btr_pcur_copy_stored_positionP10btr_pcur_tS0_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v6 == int32(0) {
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
		if v10 == int32(0) {
		} else {
			v14 = F_malloc_usable_size(m, v6)
			mBase = m.M
			v17 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v14))
		}
	}
	F_dlfree(m, v6)
	mBase = m.M
	base.MemoryCopy(m, l0, l1, int32(104))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	if v21 != 0 {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
		v23 = F___wrap_malloc(m, v22)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v23
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
			if v27 != 0 {
				base.MemoryCopy(m, v23, v26, v27)
			} else {
			}
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v23 + (v29 - v26)
			v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 2))) = uint16(v36)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 54, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 54, 2))) = uint16(v38)
			return
		}
	} else {
		v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 2))) = uint16(v36)
		v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 54, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 54, 2))) = uint16(v38)
		return
	}
}
func F__Z29cleanup_empty_jtbm_semi_joinsP4JOINP4ListI10TABLE_LISTE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = v6
	v10 = v5
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4)))
	if v11 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if v35 != 0 {
		v8 = v35
		v10 = v34
		goto L4
	} else {
		goto L16
	}
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 600, 4)))
	if v25 == int32(0) {
		goto L6
	} else {
		goto L13
	}
L8:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 296, 1))))
	if v14 != int32(1) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4)))
	if v17 == int32(0) {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	F__Z14free_tmp_tableP3THDP5TABLE(m, v20, v17)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4))) = int32(0)
	goto L6
L13:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 84, 4)))
	if v28 == int32(0) {
		goto L6
	} else {
		goto L14
	}
L14:
	;
	F__Z29cleanup_empty_jtbm_semi_joinsP4JOINP4ListI10TABLE_LISTE(m, l0, v25)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	goto L6
L16:
	;
	goto L5
}
func F__Z29get_quote_char_for_identifierP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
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
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	if l2 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v173
L2:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 1))))
	if v163&int32(4) != 0 {
		goto L37
	} else {
		goto L38
	}
L3:
	;
	if base.Ui32(l2-int32(30)) < base.Ui32(int32(-29)) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	if v111 != 0 {
		goto L2
	} else {
		goto L25
	}
L5:
	;
	v111 = v102
	goto L4
L6:
	;
	v102 = int32(0)
	goto L5
L7:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2<<(uint(int32(2))%32)+int32(16801212))), 0, 4)))
	v23 = v21 & int32(255)
	if v23 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v60 = v55 >> (uint(int32(16)) % 32)
	if v60 == int32(696) {
		goto L6
	} else {
		goto L17
	}
L9:
	;
	v55 = v21
	v57 = l1
	goto L8
L10:
	;
	goto L11
L11:
	;
	v28 = v21
	v29 = v23
	v30 = l1
	goto L12
L12:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16800960, 1))))
	if base.Ui32(v33) < base.Ui32(v29) {
		goto L6
	} else {
		goto L14
	}
L13:
	;
	v55 = v50
	v57 = v41
	goto L8
L14:
	;
	if base.Ui32(int32(base.Ui32(v28)>>(uint(int32(8))%32))&int32(255)) < base.Ui32(v33) {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	v41 = v30 + int32(1)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(base.Ui32(v28)>>(uint(int32(16))%32))-v29+v33)<<(uint(int32(2))%32)+int32(16801216))), 0, 4)))
	v52 = v50 & int32(255)
	if v52 != 0 {
		v28 = v50
		v29 = v52
		v30 = v41
		goto L12
	} else {
		goto L16
	}
L16:
	;
	goto L13
L17:
	;
	v63 = v57 - l1
	v64 = l2 - v63
	if v64 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v111 = int32(1)
	goto L4
L19:
	;
	goto L20
L20:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60<<(uint(int32(4))%32)+int32(18572224))), 0, 4)))
	v76 = v72 + v63
	v78 = v57
	v79 = v64
	goto L21
L21:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16800960, 1))))
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16800960, 1))))
	if v81 != v83 {
		goto L6
	} else {
		goto L23
	}
L22:
	;
	v102 = v85
	goto L5
L23:
	;
	v85 = int32(1)
	v91 = v79 - v85
	if v91 != 0 {
		v76 = v76 + v85
		v78 = v78 + v85
		v79 = v91
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v112 = l1 + l2
	v115 = l1
	v117 = int32(1)
	goto L26
L26:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 104, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 88, 4)))
	v125 = m.T0[v124].(func(*base.Module, int32, int32, int32) int32)(m, v122, v115, v112)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v145 != 0 {
		goto L2
	} else {
		goto L35
	}
L28:
	;
	return int32(0)
L29:
	;
	if v125 == int32(1) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 76, 4)))
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v120)), 0, 1))))
	if v135 == int32(0) {
		goto L2
	} else {
		goto L33
	}
L31:
	;
	v145 = v117
	goto L32
L32:
	;
	v147 = v115 + int32(1)
	if base.Ui32(v147) < base.Ui32(v112) {
		v115 = v147
		v117 = v145
		goto L26
	} else {
		goto L34
	}
L33:
	;
	v145 = base.B2i32(base.Ui32((v120-int32(48))&int32(255)) < base.Ui32(int32(10))) & v117
	goto L32
L34:
	;
	goto L27
L35:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1905, 1))))
	if v150&int32(8) == int32(0) {
		v173 = int32(-1)
		goto L1
	} else {
		goto L36
	}
L36:
	;
	goto L2
L37:
	;
	v166 = int32(34)
	goto L39
L38:
	;
	v166 = int32(96)
	goto L39
L39:
	;
	v173 = v166
	goto L1
}
func F__Z29open_and_lock_internal_tablesP5TABLEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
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
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v12 != 0 {
		v18 = v12
		for {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 240, 4))) = int32(0)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
			if v21 != 0 {
				v18 = v21
				continue
			} else {
				break
			}
			break
		}
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v27 = v22
	} else {
		v27 = int32(0)
	}
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 8))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(16768944)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
	v44 = F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy(m, v11, v34+int32(3528), v9+int32(16), v9+int32(28), int32(0), v9+int32(12))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		return int32(0)
	} else {
		if v44 != 0 {
			F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, v11+int32(296), v9+int32(20))
			mBase = m.M
			v77 = m.ExcPending
			if v77 != 0 {
				return int32(0)
			} else {
				v82 = int32(1)
				m.G0 = v9 + int32(32)
				return v82
			}
		} else {
			v48 = int32(0)
			if l1 == v48 {
				v82 = v48
				m.G0 = v9 + int32(32)
				return v82
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 224, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 224, 4))) = int32(0)
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
				v57 = F__Z11lock_tablesP3THDP10TABLE_LISTjj(m, v11, v54, v55, int32(16384))
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					if v57 != 0 {
						F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, v11+int32(296), v9+int32(20))
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							return int32(0)
						} else {
							v82 = int32(1)
							m.G0 = v9 + int32(32)
							return v82
						}
					} else {
						if v51 == int32(0) {
							v82 = v48
							m.G0 = v9 + int32(32)
							return v82
						} else {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 224, 4)))
							v63 = F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD(m, v51, v61, int32(0))
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								return int32(0)
							} else {
								if v63 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 224, 4))) = v63
									v82 = v48
									m.G0 = v9 + int32(32)
									return v82
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 224, 4))) = v51
									v67 = F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb(m, v11, v51, int32(1))
									mBase = m.M
									v68 = m.ExcPending
									if v68 != 0 {
										return int32(0)
									} else {
										F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, v11+int32(296), v9+int32(20))
										mBase = m.M
										v77 = m.ExcPending
										if v77 != 0 {
											return int32(0)
										} else {
											v82 = int32(1)
											m.G0 = v9 + int32(32)
											return v82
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
func F__Z29trans_has_updated_trans_tablePK3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v4<<(uint(int32(5))%32))), 7552, 4)))
	if v8 == int32(0) {
		v27 = int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 496, 4)))
		if v12 != 0 {
			v27 = int32(1)
		} else {
			v14 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 528, 4))))
			v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 272, 8)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 312, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 304, 4)))
			if v14 == v15+base.I64_extend_i32_s(v16-v17) {
				v27 = int32(0)
			} else {
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 500, 1))))
				v27 = base.B2i32(v22&int32(10) != int32(0))
			}
		}
	}
	return v27
}
