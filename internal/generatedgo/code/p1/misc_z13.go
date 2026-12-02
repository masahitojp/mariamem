package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z13ha_end_backupv(m *base.Module) {
	var v1 int32
	_ = v1
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v1 = int32(0)
	v6 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, v1, int32(3295), int32(1), int32(10), v1)
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		return
	}
}
func F__Z13innodb_col_noPK5Field(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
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
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	v2 = int32(0)
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
	if v10 == v2 {
		return int32(0)
	} else {
		v15 = int32(1)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4)))
		if v10 != v15 {
			v24 = v17
			v25 = v2
			v27 = v2
			for {
				v33 = int32(1)
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 124, 4)))
				if v36 != 0 {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
					v40 = base.B2i32(v37 == int32(1))
				} else {
					v40 = v33
				}
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(4))), 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 124, 4)))
				if v45 != 0 {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
					v49 = base.B2i32(v46 == int32(1))
				} else {
					v49 = v33
				}
				v52 = v49 + (v25 + v40)
				v54 = v27 + int32(2)
				if v10&int32(65534) != v54 {
					v24 = v24 + int32(8)
					v25 = v52
					v27 = v54
					continue
				} else {
					break
				}
				break
			}
			if v10&int32(1) == int32(0) {
				v78 = v52
			} else {
				v59 = v52
				v61 = v54
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v61<<(uint(int32(2))%32))), 0, 4)))
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 124, 4)))
				if v71 != 0 {
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
					v75 = base.B2i32(v72 == int32(1))
				} else {
					v75 = v15
				}
				v78 = v75 + v59
			}
		} else {
			v59 = v2
			v61 = v2
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v61<<(uint(int32(2))%32))), 0, 4)))
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 124, 4)))
			if v71 != 0 {
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
				v75 = base.B2i32(v72 == int32(1))
			} else {
				v75 = v15
			}
			v78 = v75 + v59
		}
		return v78
	}
}
func F__Z13search_topicsP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPS8_SB_SB_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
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
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	v9 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(96)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v9
	goto L2
L1:
	;
	goto L23
L2:
	;
	v19 = int32(0)
	v23 = F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m, v13, l0, l1, l3, v19, int32(1), v19, v19)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v87 = v34
	goto L1
L4:
	;
	v63 = int32(m.ExcTag)
	v64 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	goto L17
L5:
	;
	if v23 != 0 {
		v87 = v9
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v34 = v9
	goto L7
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v13)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L4
	} else {
		goto L9
	}
L8:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v13)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L4
	} else {
		goto L16
	}
L9:
	;
	if v36 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 172, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v40)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L4
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	goto L8
L13:
	;
	if v43 == int32(0) {
		goto L7
	} else {
		goto L14
	}
L14:
	;
	F__Z22memorize_variant_topicP3THDP5TABLEiP13st_find_fieldP4ListI6StringEPS6_S9_S9_(m, l0, v34, l2, l4, l5, l6, l7)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v34 = v34 + int32(1)
	goto L7
L16:
	;
	goto L3
L17:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v13)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	{
		m.ExcTag = uint32(v63)
		m.ExcVals[0] = uint64(v64)
		m.ExcPending = 1
	}
	goto L21
L19:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L18
L21:
	;
	return int32(0)
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L23:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v13)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	m.G0 = v13 + int32(96)
	return v87
L25:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L21
	} else {
		goto L27
	}
L26:
	;
	goto L24
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v22 int32
	_ = v22
	v5 = m.G0
	v6 = int32(576)
	v7 = v5 - v6
	m.G0 = v7
	v11 = F_strlen(m, l2)
	mBase = m.M
	if l1 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1464, 4)))
		v14 = v12
	} else {
		v14 = int32(0)
	}
	v15 = F__Z21innobase_convert_namePcmPKcmP3THD(m, v7, v6, l2, v11, v14)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return
	} else {
		v17 = v15 - v7
		v18 = F_fwrite(m, v7, int32(1), v17, l0)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			if v18 != v17 {
				F_perror(m)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return
				} else {
					m.G0 = v7 + int32(576)
					return
				}
			} else {
				m.G0 = v7 + int32(576)
				return
			}
		}
	}
}
func F__Z13xdes_set_freeILb0EEvRK11buf_block_tPhmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v77 int32
	_ = v77
	var v81 int64
	_ = v81
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v109 int32
	_ = v109
	var v112 int64
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	v6 = int32(1)
	v7 = l2 << (uint(v6) % 32)
	v10 = l1 + int32(base.Ui32(v7)>>(uint(int32(3))%32))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
	v16 = v11 & base.I32_rotl(int32(-2), v7&int32(6))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v17&v6 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v22 = int32(255)
	if v11&v22 == v16&v22 {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v28 = v10 + int32(24)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))) = uint8(v16)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v35) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L4
L6:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v109&int32(1) != 0 {
		goto L1
	} else {
		goto L24
	}
L7:
	;
	v38 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v38))
	goto L6
L8:
	;
	goto L9
L9:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v43 = v41 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v43)
	if v41&int32(3) == int32(1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	goto L6
L11:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v49 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v57 = v54
	v58 = v49 << (uint(int32(3)) % 32)
	goto L13
L13:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if v61 != l0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L10
L15:
	;
	v93 = int32(8)
	v96 = v58 - v93
	if v96 != 0 {
		v57 = v57 + v93
		v58 = v96
		goto L13
	} else {
		goto L23
	}
L16:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(4))), 0, 4)))
	if v65&int32(6) == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	if v65&int32(16) != 0 {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(4))), 0, 4))) = v65 | int32(16)
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v77&int32(8) != 0 {
		goto L10
	} else {
		goto L19
	}
L19:
	;
	v81 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if base.Ui64(v81) < base.Ui64(int64(2)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v89 = int32(8)
	goto L22
L21:
	;
	v89 = int32(0)
	goto L22
L22:
	;
	v90 = v82&int32(247) | v89
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v90)
	goto L6
L23:
	;
	goto L14
L24:
	;
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v113 = int32(1)
	v115 = v28 - v30
	v118 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l3, v112, l0, v113, v113, v115&int32(65535))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return
L26:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v120)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 516, 4))) = v118 - v122 - int32(7)
	v128 = v115 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v128)
	goto L1
}
