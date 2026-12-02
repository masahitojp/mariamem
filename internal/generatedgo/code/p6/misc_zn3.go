package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN30Json_schema_pattern_properties21validate_as_alternateEPK16st_json_engine_tPKhS4_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st(m, v7+int32(28), l2, l3-l2, v11)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v21 = l0 + int32(36)
	goto L7
L3:
	;
	return int32(0)
L4:
	;
	return v57
L5:
	;
	v57 = int32(1)
	goto L4
L6:
	;
	v48 = int32(0)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l4, v48, v48)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L1
	} else {
		goto L20
	}
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	if v25 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L8:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 128, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, v43)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L1
	} else {
		goto L18
	}
L9:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 9, 1))))
	if v28 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 124, 4)))
	v33 = F__ZN21Regexp_processor_pcre7compileEP4Itemb(m, v25, v31, int32(0))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L1
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v35 = int32(1)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v38 = F__ZN21Regexp_processor_pcre4execEP4Itemij(m, v25, v36, int32(0))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L1
	} else {
		goto L15
	}
L13:
	;
	if v33 != 0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	if v38 != 0 {
		v57 = v35
		goto L4
	} else {
		goto L16
	}
L16:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4)))
	if v40 < int32(0) {
		v21 = v24
		goto L7
	} else {
		goto L17
	}
L17:
	;
	goto L8
L18:
	;
	if v46 != 0 {
		v57 = v35
		goto L4
	} else {
		goto L19
	}
L19:
	;
	goto L3
L20:
	;
	if v52 == int32(0) {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	goto L5
}
func F__ZN31Create_func_uncompressed_length12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int64
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v55 int64
	_ = v55
	var v60 int64
	_ = v60
	var v65 int32
	_ = v65
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(152))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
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
			v18 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			v19 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v19
			v21 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v21
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 1))) = uint8(v19)
			v25 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v18 + int32(88)
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v37 = v35 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v37)
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(18519836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16361128)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v39)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 4))) = int32(18519724)
			v49, v49__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v18, int32(132), v49, v49__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 148, 2))) = uint16(v21)
			v55 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16588736)
			v60 = v55 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v60)>>(uint(int64(32))%64))) != 0 {
				v65 = int32(-1)
			} else {
				v65 = base.I32_wrap_i64(v60)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v65
		} else {
		}
		return v8
	}
}
func F__ZN31Item_func_regexp_replace_oracle18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v3 = F__ZN24Item_func_regexp_replace18fix_length_and_decEP3THD(m, l0, l1)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
		v9 = v7 | int32(1)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v9)
		return v3
	}
}
func F__ZN31Item_partition_func_safe_string25check_vcol_func_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v3 | int32(32)
	if base.Ui32(v3) <= base.Ui32(int32(31)) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(8602505)
	} else {
	}
	return int32(0)
}
func F__ZN31Multiupdate_prelocking_strategy5resetEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v3)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))) = uint8(base.B2i32(v6 != v3))
	return
}
func F__ZN31Turn_errors_to_warnings_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v10 == int32(2) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
	} else {
	}
	return int32(0)
}
func F__ZN31subselect_uniquesubquery_engine10scan_tableEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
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
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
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
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 404, 4)))
	if v8 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v47 != 0 {
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v41 = F__Z12report_errorP5TABLEi(m, v6, v40)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L6
	} else {
		goto L14
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 388, 4))) = int32(64)
	v11 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 404, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 352, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 332, 4))) = v11
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 636, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v7)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v24 = v7
	goto L5
L5:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 640, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32, int32) int32)(m, v24, int32(1))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L6
	} else {
		goto L9
	}
L6:
	;
	return int32(0)
L7:
	;
	if v19 != 0 {
		v40 = v19
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v24 = v23
	goto L5
L9:
	;
	v31 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 352, 4))) = v31
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v35 = v31
	goto L12
L11:
	;
	v35 = int32(2)
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 404, 4))) = v35
	if v29 == int32(0) {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v40 = v29
	goto L2
L14:
	;
	return int32(1)
L15:
	;
	v52 = v47
	goto L17
L16:
	;
	v48 = m.G1
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
	goto L18
L17:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2252, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 344, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32) int32)(m, v45, int32(3), v53)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L6
	} else {
		goto L19
	}
L18:
	;
	v52 = v51
	goto L17
L19:
	;
	v58 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 506, 1))) = uint8(v58)
	goto L22
L20:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v88 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 352, 4))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 404, 4))) = v88
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 644, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L6
	} else {
		goto L35
	}
L21:
	;
	v86 = int32(0)
	goto L20
L22:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4)))
	v66 = F__ZN7handler11ha_rnd_nextEPh(m, v64, v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L6
	} else {
		goto L24
	}
L23:
	;
	v81 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v81)
	v86 = v81
	goto L20
L24:
	;
	if v66 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	if v66 == int32(137) {
		goto L21
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v74 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v70 = F__Z12report_errorP5TABLEi(m, v6, v66)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L6
	} else {
		goto L29
	}
L29:
	;
	v86 = base.B2i32(v70 != int32(0))
	goto L20
L30:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 172, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v74)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L6
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L23
L33:
	;
	if v77 == int32(0) {
		goto L22
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	return v86
}
func F__ZN31subselect_uniquesubquery_engine5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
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
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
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
	var v61 int32
	_ = v61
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
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v12 != 0 {
		v15 = v12 + int32(148)
	} else {
		v15 = v11
	}
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v19 = F__ZN6String6appendEPKcm(m, l1, int32(8895798), int32(23))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 592, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 296, 4)))
		m.T0[v25].(func(*base.Module, int32, int32, int32))(m, v23, l1, l2)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return
		} else {
			v30 = F__ZN6String6appendEPKcm(m, l1, int32(8920236), int32(4))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
				if v33 == int32(1) {
					v38 = F__ZN6String6appendEPKcm(m, l1, int32(8800748), int32(17))
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 572, 4)))
						v49 = F__ZN6String6appendEPKcm(m, l1, int32(8920085), int32(4))
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return
						} else {
							v53 = v44 + v46*int32(120)
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 56, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 60, 4)))
							v56 = F__ZN6String6appendEPKcm(m, l1, v54, v55)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								if v58 != 0 {
									v61 = F__ZN6String6appendEPKcm(m, l1, int32(8921621), int32(7))
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return
									} else {
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 296, 4)))
										m.T0[v65].(func(*base.Module, int32, int32, int32))(m, v63, l1, l2)
										mBase = m.M
										v67 = m.ExcPending
										if v67 != 0 {
											return
										} else {
											v69 = int32(41)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v69)
											v74 = F__ZN6String6appendEPKcm(m, l1, v9+int32(15), int32(1))
											mBase = m.M
											v75 = m.ExcPending
											if v75 != 0 {
												return
											} else {
												m.G0 = v9 + int32(16)
												return
											}
										}
									}
								} else {
									v69 = int32(41)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v69)
									v74 = F__ZN6String6appendEPKcm(m, l1, v9+int32(15), int32(1))
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return
									} else {
										m.G0 = v9 + int32(16)
										return
									}
								}
							}
						}
					}
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 352, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 356, 4)))
					v42 = F__ZN6String6appendEPKcm(m, l1, v40, v41)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						return
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 572, 4)))
						v49 = F__ZN6String6appendEPKcm(m, l1, int32(8920085), int32(4))
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return
						} else {
							v53 = v44 + v46*int32(120)
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 56, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 60, 4)))
							v56 = F__ZN6String6appendEPKcm(m, l1, v54, v55)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								if v58 != 0 {
									v61 = F__ZN6String6appendEPKcm(m, l1, int32(8921621), int32(7))
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return
									} else {
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 296, 4)))
										m.T0[v65].(func(*base.Module, int32, int32, int32))(m, v63, l1, l2)
										mBase = m.M
										v67 = m.ExcPending
										if v67 != 0 {
											return
										} else {
											v69 = int32(41)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v69)
											v74 = F__ZN6String6appendEPKcm(m, l1, v9+int32(15), int32(1))
											mBase = m.M
											v75 = m.ExcPending
											if v75 != 0 {
												return
											} else {
												m.G0 = v9 + int32(16)
												return
											}
										}
									}
								} else {
									v69 = int32(41)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v69)
									v74 = F__ZN6String6appendEPKcm(m, l1, v9+int32(15), int32(1))
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return
									} else {
										m.G0 = v9 + int32(16)
										return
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
func F__ZN31subselect_uniquesubquery_engine7no_rowsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
	return v2
}
func F__ZN33Item_func_json_object_filter_keys7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70, v70__h uint64
	_, _ = v70, v70__h
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v78, v78__h uint64
	_, _ = v78, v78__h
	var v82, v82__h uint64
	_, _ = v82, v82__h
	var v85 int32
	_ = v85
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int64
	_ = v135
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v459 int32
	_ = v459
	var v460 int64
	_ = v460
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v502 int32
	_ = v502
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v527 int64
	_ = v527
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	var v557 int32
	_ = v557
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v580 int32
	_ = v580
	var v597 int32
	_ = v597
	var v598 int64
	_ = v598
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v633 int32
	_ = v633
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v680 int32
	_ = v680
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	v3 = int32(0)
	v17 = m.G0
	v18 = int32(128)
	v19 = v17 - v18
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v24 = l0 + v18
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 164, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32) int32)(m, v22, v24)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v31 = int32(1)
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v32 != 0 {
		v684 = v3
		v686 = v31
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v686)
	m.G0 = v19 + int32(128)
	return v684
L4:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 74, 1))))
	if v35 != 0 {
		v684 = v3
		v686 = v31
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v37 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v36
	v41 = l0 + int32(280)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4))) = v42
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 104, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v43 + v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4))) = v50
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 100, 4))) = int32(15988984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 96, 4))) = v37
	goto L6
L6:
	;
	v64 = F_json_read_value(m, v41)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L1
	} else {
		goto L8
	}
L7:
	;
	v664 = int32(1)
	v665 = int32(0)
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	if v666 == v665 {
		v684 = v665
		v686 = v664
		goto L3
	} else {
		goto L152
	}
L8:
	;
	if v64 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v66 != int32(1) {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	base.Simd_p_fx823(m, l0, v19)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100, 4))) = int32(18519724)
	v88, v88__h = 0x0, 0x0
	v89 = int32(104)
	base.Simd_p_v128_store(m, v19, v89, v88, v88__h)
	v91 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 2))) = uint16(v91)
	v96 = F__ZN13Binary_string10real_allocEm(m, v19+v89, v91)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v98 = int32(123)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 1))) = uint8(v98)
	goto L13
L12:
	;
	v616 = int32(0)
	if v557 != 0 {
		v684 = v616
		v686 = v566
		goto L3
	} else {
		goto L147
	}
L13:
	;
	v105 = F__ZN6String6appendEPKcm(m, v19+int32(100), v19+int32(76), int32(1))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	v597 = int32(m.ExcTag)
	v598 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	v601 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 1))))
	if v601 == int32(1) {
		goto L139
	} else {
		goto L140
	}
L16:
	;
	v110 = v19 + int32(84)
	v119 = v3
	goto L18
L17:
	;
	v566 = int32(1)
	v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 1))))
	if v567 != v566 {
		goto L12
	} else {
		goto L133
	}
L18:
	;
	v127 = F_json_scan_next(m, v41)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L15
	} else {
		goto L24
	}
L19:
	;
	v557 = int32(1)
	goto L17
L20:
	;
	v535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 1))))
	if v535 == int32(1) {
		goto L124
	} else {
		goto L125
	}
L21:
	;
	if v215 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L22:
	;
	v516 = int32(1)
	goto L21
L23:
	;
	v478 = int32(0)
	if v119&int32(1) == v478 {
		v557 = v478
		goto L17
	} else {
		goto L113
	}
L24:
	;
	if v127 != 0 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	if v129 < v85 {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
	if v131 != int32(1) {
		goto L18
	} else {
		goto L27
	}
L27:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v135 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 8))) = v135
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 6, 8))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4))) = int32(8951523)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 4))) = v141
	v143 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 127, 1))) = uint8(v143)
	goto L28
L28:
	;
	v150 = F__ZN6String6appendEPKcm(m, v19+int32(76), v19+int32(127), int32(1))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v459 = int32(m.ExcTag)
	v460 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 1))))
	if v463 == int32(1) {
		goto L105
	} else {
		goto L106
	}
L31:
	;
	goto L32
L32:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v169 = F_json_read_keyname_chr(m, v41)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L30
	} else {
		goto L34
	}
L33:
	;
	v173 = int32(0)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	if v174 != 0 {
		v530 = v173
		v531 = v119
		goto L20
	} else {
		goto L36
	}
L34:
	;
	if v169 == int32(0) {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v175 = F_json_read_value(m, v41)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L30
	} else {
		goto L37
	}
L37:
	;
	if v175 != 0 {
		v530 = v173
		v531 = v119
		goto L20
	} else {
		goto L38
	}
L38:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v178 <= int32(2) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v182 = F_json_skip_to_level(m, v41, v181)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L30
	} else {
		goto L42
	}
L40:
	;
	v184 = l0 + int32(336)
	goto L41
L41:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	v189 = v168 - v134
	v190 = F__ZN6String6appendEPKcm(m, v19+int32(76), v134, v189)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L30
	} else {
		goto L44
	}
L42:
	;
	if v182 != 0 {
		v530 = v173
		v531 = v119
		goto L20
	} else {
		goto L43
	}
L43:
	;
	v184 = v41
	goto L41
L44:
	;
	v192 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 127, 1))) = uint8(v192)
	v199 = F__ZN6String6appendEPKcm(m, v19+int32(76), v19+int32(127), int32(1))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L30
	} else {
		goto L45
	}
L45:
	;
	v201 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 127, 1))) = uint8(v201)
	v208 = F__ZN6String6appendEPKcm(m, v19+int32(76), v19+int32(127), int32(1))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L30
	} else {
		goto L46
	}
L46:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4)))
	v215 = F___wrap_malloc(m, v212+int32(3))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L30
	} else {
		goto L47
	}
L47:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4)))
	if (v215^v217)&int32(3) != 0 {
		goto L53
	} else {
		goto L54
	}
L48:
	;
	v393 = F_strlen(m, v215)
	mBase = m.M
	v394 = F_my_hash_search(m, v19+int32(8), v215, v393)
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L30
	} else {
		goto L97
	}
L49:
	;
	if v384 != 0 {
		goto L94
	} else {
		goto L95
	}
L50:
	;
	v384 = int32(0)
	v386 = v377
	goto L49
L51:
	;
	v358 = v350
	v359 = v351
	v360 = v352
	goto L88
L52:
	;
	if v340 == int32(0) {
		v377 = v341
		goto L50
	} else {
		goto L87
	}
L53:
	;
	v340 = v212
	v341 = v215
	v342 = v217
	goto L52
L54:
	;
	goto L55
L55:
	;
	v226 = int32(0)
	v227 = base.B2i32(v212 != v226)
	if v217&int32(3) == v226 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v304 == int32(0) {
		v377 = v302
		goto L50
	} else {
		goto L78
	}
L57:
	;
	v301 = v212
	v302 = v215
	v303 = v217
	v304 = v227
	goto L56
L58:
	;
	goto L59
L59:
	;
	if v212 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v301 = v212
	v302 = v215
	v303 = v217
	v304 = v227
	goto L56
L61:
	;
	goto L62
L62:
	;
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))) = uint8(v234)
	if v234 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v384 = v212
	v386 = v215
	goto L49
L64:
	;
	goto L65
L65:
	;
	v238 = int32(1)
	v239 = v215 + v238
	v241 = v212 - v238
	v242 = int32(0)
	v245 = v217 + v238
	if v245&int32(3) == v242 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v301 = v241
	v302 = v239
	v303 = v245
	v304 = base.B2i32(v241 != v242)
	goto L56
L67:
	;
	if v241 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))) = uint8(v252)
	if v252 == int32(0) {
		v384 = v241
		v386 = v239
		goto L49
	} else {
		goto L69
	}
L69:
	;
	v256 = int32(2)
	v257 = v215 + v256
	v259 = v212 - v256
	v260 = int32(0)
	v263 = v217 + v256
	if v263&int32(3) == v260 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v301 = v259
	v302 = v257
	v303 = v263
	v304 = base.B2i32(v259 != v260)
	goto L56
L71:
	;
	if v259 == int32(0) {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 1))) = uint8(v270)
	if v270 == int32(0) {
		v384 = v259
		v386 = v257
		goto L49
	} else {
		goto L73
	}
L73:
	;
	v274 = int32(3)
	v275 = v215 + v274
	v277 = v212 - v274
	v278 = int32(0)
	v281 = v217 + v274
	if v281&v274 == v278 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v301 = v277
	v302 = v275
	v303 = v281
	v304 = base.B2i32(v277 != v278)
	goto L56
L75:
	;
	if v277 == int32(0) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))) = uint8(v288)
	if v288 == int32(0) {
		v384 = v277
		v386 = v275
		goto L49
	} else {
		goto L77
	}
L77:
	;
	v292 = int32(4)
	v297 = v212 - v292
	v301 = v297
	v302 = v215 + v292
	v303 = v217 + v292
	v304 = base.B2i32(v297 != int32(0))
	goto L56
L78:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))))
	if v308 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v384 = v301
	v386 = v302
	goto L49
L80:
	;
	goto L81
L81:
	;
	if base.Ui32(v301) < base.Ui32(int32(4)) {
		v340 = v301
		v341 = v302
		v342 = v303
		goto L52
	} else {
		goto L82
	}
L82:
	;
	v315 = v301
	v316 = v302
	v317 = v303
	goto L83
L83:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4)))
	v325 = int32(-2139062144)
	if (int32(16843008)-v322|v322)&v325 != v325 {
		v350 = v315
		v351 = v316
		v352 = v317
		goto L51
	} else {
		goto L85
	}
L84:
	;
	v340 = v335
	v341 = v331
	v342 = v333
	goto L52
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4))) = v322
	v330 = int32(4)
	v331 = v316 + v330
	v333 = v317 + v330
	v335 = v315 - v330
	if base.Ui32(int32(3)) < base.Ui32(v335) {
		v315 = v335
		v316 = v331
		v317 = v333
		goto L83
	} else {
		goto L86
	}
L86:
	;
	goto L84
L87:
	;
	v350 = v340
	v351 = v341
	v352 = v342
	goto L51
L88:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))) = uint8(v364)
	if v364 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v377 = v369
	goto L50
L90:
	;
	v384 = v358
	v386 = v359
	goto L49
L91:
	;
	goto L92
L92:
	;
	v368 = int32(1)
	v369 = v359 + v368
	v373 = v358 - v368
	if v373 != 0 {
		v358 = v373
		v359 = v369
		v360 = v360 + v368
		goto L88
	} else {
		goto L93
	}
L93:
	;
	goto L89
L94:
	;
	base.MemoryFill(m, v386, int32(0), v384)
	goto L96
L95:
	;
	goto L96
L96:
	;
	goto L48
L97:
	;
	if v394 == int32(0) {
		v516 = v119
		goto L21
	} else {
		goto L98
	}
L98:
	;
	v398 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 127, 1))) = uint8(v398)
	v405 = F__ZN6String6appendEPKcm(m, v19+int32(100), v19+int32(127), int32(1))
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L30
	} else {
		goto L99
	}
L99:
	;
	v409 = F__ZN6String6appendEPKcm(m, v19+int32(100), v134, v189)
	mBase = m.M
	v410 = m.ExcPending
	if v410 != 0 {
		goto L30
	} else {
		goto L100
	}
L100:
	;
	v411 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 127, 1))) = uint8(v411)
	v418 = F__ZN6String6appendEPKcm(m, v19+int32(100), v19+int32(127), int32(1))
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L30
	} else {
		goto L101
	}
L101:
	;
	v420 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 127, 1))) = uint8(v420)
	v427 = F__ZN6String6appendEPKcm(m, v19+int32(100), v19+int32(127), int32(1))
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L30
	} else {
		goto L102
	}
L102:
	;
	v432 = F__ZN6String6appendEPKcm(m, v19+int32(100), v177, v186-v177)
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L30
	} else {
		goto L103
	}
L103:
	;
	v434 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 127, 1))) = uint8(v434)
	v441 = F__ZN6String6appendEPKcm(m, v19+int32(100), v19+int32(127), int32(1))
	mBase = m.M
	v442 = m.ExcPending
	if v442 != 0 {
		goto L30
	} else {
		goto L104
	}
L104:
	;
	goto L22
L105:
	;
	v466 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 1))) = uint8(v466)
	goto L108
L106:
	;
	goto L107
L107:
	;
	{
		m.ExcTag = uint32(v459)
		m.ExcVals[0] = uint64(v460)
		m.ExcPending = 1
	}
	goto L15
L108:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4)))
	F_my_free(m, v468)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	goto L107
L110:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L15
	} else {
		goto L112
	}
L111:
	;
	goto L109
L112:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L113:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 108, 4)))
	if v483 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v485 = v483 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 108, 4))) = v485
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 104, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 92, 4)))
	v494 = m.T0[v493].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v487, v488, v485+v488, v485, v19+int32(76))
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L15
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	v502 = int32(125)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 1))) = uint8(v502)
	v509 = F__ZN6String6appendEPKcm(m, v19+int32(100), v19+int32(76), int32(1))
	mBase = m.M
	v510 = m.ExcPending
	if v510 != 0 {
		goto L15
	} else {
		goto L118
	}
L117:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 108, 4))) = v496 - v488
	goto L116
L118:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 108, 4)))
	v513 = F__ZN6String6appendEPKcm(m, l1, v511, v512)
	mBase = m.M
	v514 = m.ExcPending
	if v514 != 0 {
		goto L15
	} else {
		goto L119
	}
L119:
	;
	v557 = v478
	goto L17
L120:
	;
	v530 = int32(1)
	v531 = v516
	goto L20
L121:
	;
	F_dlfree(m, v215)
	mBase = m.M
	goto L120
L122:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v520 == int32(0) {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v524 = F_malloc_usable_size(m, v215)
	mBase = m.M
	v527 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v524))
	goto L121
L124:
	;
	v538 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 1))) = uint8(v538)
	goto L127
L125:
	;
	goto L126
L126:
	;
	if v530 != 0 {
		v119 = v531
		goto L18
	} else {
		goto L132
	}
L127:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4)))
	F_my_free(m, v540)
	mBase = m.M
	v542 = m.ExcPending
	if v542 != 0 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	goto L126
L129:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L15
	} else {
		goto L131
	}
L130:
	;
	goto L128
L131:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L132:
	;
	goto L19
L133:
	;
	v570 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 1))) = uint8(v570)
	goto L134
L134:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 4)))
	F_my_free(m, v572)
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	goto L14
L136:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v580 = m.ExcPending
	if v580 != 0 {
		goto L15
	} else {
		goto L138
	}
L137:
	;
	goto L135
L138:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L139:
	;
	v604 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 1))) = uint8(v604)
	goto L142
L140:
	;
	goto L141
L141:
	;
	{
		m.ExcTag = uint32(v597)
		m.ExcVals[0] = uint64(v598)
		m.ExcPending = 1
	}
	goto L1
L142:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 4)))
	F_my_free(m, v606)
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	goto L141
L144:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v614 = m.ExcPending
	if v614 != 0 {
		goto L1
	} else {
		goto L146
	}
L145:
	;
	goto L143
L146:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L147:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v617 == int32(0) {
		v684 = v616
		v686 = v566
		goto L3
	} else {
		goto L148
	}
L148:
	;
	v621 = l0 + int32(384)
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v625 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 16, 4))) = v625
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 20, 4))) = v622
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 104, 4)))
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 4, 4))) = v623 + v617
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 4))) = v623
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 24, 4))) = v629
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 100, 4))) = int32(15988984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 32, 4))) = v625
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 96, 4))) = v625
	goto L149
L149:
	;
	v645 = F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi(m, v621, v24, int32(2), int32(4))
	mBase = m.M
	v646 = m.ExcPending
	if v646 != 0 {
		goto L1
	} else {
		goto L150
	}
L150:
	;
	if v645 != 0 {
		goto L7
	} else {
		goto L151
	}
L151:
	;
	v684 = v24
	v686 = int32(0)
	goto L3
L152:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 860, 4)))
	m.T0[v673].(func(*base.Module, int32, int32))(m, v19+int32(8), l0)
	mBase = m.M
	v675 = m.ExcPending
	if v675 != 0 {
		goto L1
	} else {
		goto L153
	}
L153:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v669, v41, v676, int32(0), int32(1))
	mBase = m.M
	v680 = m.ExcPending
	if v680 != 0 {
		goto L1
	} else {
		goto L154
	}
L154:
	;
	v684 = v665
	v686 = v664
	goto L3
}
func F__ZN34Create_func_vec_distance_euclidean12create_2_argEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int64
	_ = v26
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(136))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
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
			v19 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4))) = v18
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 112, 1))) = uint8(v24)
			v26 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 8))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 8))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4))) = v19 + int32(88)
			v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 2))))
			v39 = v37 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 2))) = uint16(v39)
			v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = int32(18519836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 132, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16837732)
			v50 = v42 | v41
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 70, 2))) = uint16(v50)
		} else {
		}
		return v8
	}
}
func F__ZN34Table_scope_and_contents_source_st17fix_create_fieldsEP3THDP10Alter_infoRK10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v126 int64
	_ = v126
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v135 int32
	_ = v135
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v179 int64
	_ = v179
	var v181 int64
	_ = v181
	var v184 int64
	_ = v184
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int64
	_ = v196
	var v198 int64
	_ = v198
	var v201 int64
	_ = v201
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 8)))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))))
	if v15&int32(3) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	if v152 != 0 {
		goto L49
	} else {
		goto L50
	}
L2:
	;
	v28 = v14 & int64(2147483648)
	if v15&int32(1) != 0 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	if v14&int64(32212254720) != int64(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	if v22 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v23 != 0 {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	if v24 != 0 {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v25 != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v152 = int32(0)
	goto L1
L9:
	;
	if v28 != int64(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	if v15&int32(2) == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	if v28 != int64(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v37 & int32(-33)
	v152 = int32(0)
	goto L1
L13:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
	if v68 != 0 {
		goto L25
	} else {
		goto L26
	}
L14:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	if v44 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(8767869)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v56
	F_my_error(m, int32(4125), int32(0), v12)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L23
	} else {
		goto L24
	}
L16:
	;
	if v15&int32(1) != 0 {
		goto L13
	} else {
		goto L22
	}
L17:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v45 != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	if v46 != 0 {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v47 == int32(0) {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	if v15&int32(1) == int32(0) {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	goto L13
L22:
	;
	goto L15
L23:
	;
	return int32(0)
L24:
	;
	v152 = int32(1)
	goto L1
L25:
	;
	v72 = v67
	v73 = v68
	goto L28
L26:
	;
	goto L27
L27:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 84, 4)))
	if v105 != int32(20) {
		goto L37
	} else {
		goto L38
	}
L28:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 68, 4)))
	if v78&int32(402653184) != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L27
L30:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	if v94 != 0 {
		v72 = v93
		v73 = v94
		goto L28
	} else {
		goto L36
	}
L31:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 108, 4)))
	if base.B2i32(v28 != int64(0))|v81 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v88 = base.B2i32(v81 != int32(2))
	goto L34
L33:
	;
	v88 = int32(0)
	goto L34
L34:
	;
	if v88 != 0 {
		goto L30
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 68, 4))) = v78 | int32(536870912)
	goto L30
L36:
	;
	goto L29
L37:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 8, 4)))
	v114 = int32(base.Ui32(v108)>>(uint(int32(11))%32)) & int32(1)
	goto L39
L38:
	;
	v114 = int32(1)
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = v114
	v116 = int32(0)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	if v117 != 0 {
		v152 = v116
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v118 != 0 {
		v152 = v116
		goto L1
	} else {
		goto L41
	}
L41:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	if v119 != 0 {
		v152 = v116
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v120 != 0 {
		v152 = v116
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 8))) = v121 | int64(1)
	v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16071168, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = v126
	v128 = int32(16071160)
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16071160, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v129
	v135 = int32(0)
	base.Simd_p_fx804(m, l0)
	v141 = F__ZN15Vers_parse_info16create_sys_fieldEP3THDRK16Lex_ident_columnP10Alter_infoi(m, l1, v128, l2, int32(134217728))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L23
	} else {
		goto L44
	}
L44:
	;
	if v141 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v152 = int32(1)
	goto L1
L46:
	;
	goto L47
L47:
	;
	v146 = F__ZN15Vers_parse_info16create_sys_fieldEP3THDRK16Lex_ident_columnP10Alter_infoi(m, l1, int32(16071168), l2, int32(268435456))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L23
	} else {
		goto L48
	}
L48:
	;
	v152 = v146
	goto L1
L49:
	;
	return v152
L50:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	if v160 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4)))
	if v164 == int32(0) {
		goto L49
	} else {
		goto L52
	}
L52:
	;
	v171 = v164
	v172 = v163
	goto L53
L53:
	;
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 8)))
	v181 = int64(32)
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 40, 8)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
	v193 = m.T0[v192].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v179), base.I32_wrap_i64(int64(base.Ui64(v179)>>(uint(v181)%64))), base.I32_wrap_i64(v184), base.I32_wrap_i64(int64(base.Ui64(v184)>>(uint(v181)%64))), int32(0))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L23
	} else {
		goto L56
	}
L54:
	;
	goto L49
L55:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
	if v220 != 0 {
		v171 = v220
		v172 = v219
		goto L53
	} else {
		goto L62
	}
L56:
	;
	if v193 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 8)))
	v198 = int64(32)
	v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 40, 8)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4)))
	v210 = m.T0[v209].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v196), base.I32_wrap_i64(int64(base.Ui64(v196)>>(uint(v198)%64))), base.I32_wrap_i64(v201), base.I32_wrap_i64(int64(base.Ui64(v201)>>(uint(v198)%64))), int32(0))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L23
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 112, 4))) = l0 + int32(276)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 68, 4))) = v214 | int32(1)
	goto L55
L60:
	;
	if v210 != 0 {
		goto L55
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	goto L54
}
func F__ZN35sp_instr_set_composite_field_by_key9exec_coreEP3THDPj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	v7 = m.G0
	v9 = v7 - int32(96)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32) int32)(m, v11, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v20<<(uint(int32(2))%32))), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 92, 4)))
		v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v24)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 152, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v27)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v33 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v33
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v9 + int32(30)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(18519724)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))) = uint16(v33)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(274877906944)
				v45 = l0 + int32(100)
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 764, 4)))
				m.T0[v51].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v9, v31, l1, v45, l0+int32(120), v9+int32(8))
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					v72 = int32(m.ExcTag)
					v73 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
					if v76 == int32(1) {
						v79 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v79)
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						F_my_free(m, v81)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v89 = m.ExcPending
							if v89 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v72)
								m.ExcVals[0] = uint64(v73)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v72)
							m.ExcVals[0] = uint64(v73)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
					if v55 == int32(0) {
						v95 = int32(1)
						v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
						if v96 == int32(1) {
							v99 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v99)
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							F_my_free(m, v101)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v109 = m.ExcPending
								if v109 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v9 + int32(96)
								return v95
							}
						} else {
							m.G0 = v9 + int32(96)
							return v95
						}
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
						v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, v58, v59)
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							v72 = int32(m.ExcTag)
							v73 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
							if v76 == int32(1) {
								v79 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v79)
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								F_my_free(m, v81)
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v89 = m.ExcPending
									if v89 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v72)
										m.ExcVals[0] = uint64(v73)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v72)
									m.ExcVals[0] = uint64(v73)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
							v69 = F__ZN11sp_rcontext35set_variable_composite_field_by_keyEP3THDjRK25st_mysql_const_lex_stringS4_PP4Item(m, v62, l1, v64, v9, l0+int32(124), l0+int32(108))
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								v72 = int32(m.ExcTag)
								v73 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
								if v76 == int32(1) {
									v79 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v79)
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									F_my_free(m, v81)
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v89 = m.ExcPending
										if v89 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v72)
											m.ExcVals[0] = uint64(v73)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v72)
										m.ExcVals[0] = uint64(v73)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v91 + int32(1)
								v95 = v69
								v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
								if v96 == int32(1) {
									v99 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v99)
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									F_my_free(m, v101)
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v109 = m.ExcPending
										if v109 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v9 + int32(96)
										return v95
									}
								} else {
									m.G0 = v9 + int32(96)
									return v95
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN38Item_splocal_assoc_array_element_field5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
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
	var v64 int32
	_ = v64
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v10)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
		v17 = F__ZN6String6appendEPKcm(m, l1, v15, v16)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
			v21 = F__ZN6String6appendEPKcm(m, l1, v19, v20)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				v23 = int32(64)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 1))) = uint8(v23)
				v28 = F__ZN6String6appendEPKcm(m, l1, v8+int32(12), int32(1))
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return
				} else {
					v32 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))))
					v33 = F__ZN13Binary_string16append_ulonglongEy(m, l1+int32(4), v32)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return
					} else {
						v35 = int32(91)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 13, 1))) = uint8(v35)
						v40 = F__ZN6String6appendEPKcm(m, l1, v8+int32(13), int32(1))
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 296, 4)))
							m.T0[v44].(func(*base.Module, int32, int32, int32))(m, v42, l1, l2)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return
							} else {
								v47 = int32(93)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 1))) = uint8(v47)
								v52 = F__ZN6String6appendEPKcm(m, l1, v8+int32(14), int32(1))
								mBase = m.M
								v53 = m.ExcPending
								if v53 != 0 {
									return
								} else {
									v54 = int32(46)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v54)
									v59 = F__ZN6String6appendEPKcm(m, l1, v8+int32(15), int32(1))
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return
									} else {
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
										v63 = F__ZN6String6appendEPKcm(m, l1, v61, v62)
										mBase = m.M
										v64 = m.ExcPending
										if v64 != 0 {
											return
										} else {
											m.G0 = v8 + int32(16)
											return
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
func F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int64
	_ = v40
	var v45 int32
	_ = v45
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 28, 4)))
		if v5 != 0 {
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 20, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v40
			v45 = int32(0)
			return v45
		} else {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 100, 4)))
			if v7 == int32(0) {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 4)))
				v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4058, 1))))
				if v12&int32(32) != 0 {
					v45 = int32(1)
					return v45
				} else {
					v16 = m.G1
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(372))), 0, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2516, 4)))
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 4)))
					F_my_message(m, int32(1046), v22, int32(0))
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						return int32(1)
					}
				}
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 4)))
				v32 = F_strmake_root(m, v30, v7, v31)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v32
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v35
					return base.B2i32(v32 == int32(0))
				}
			}
		}
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 100, 4)))
		if v7 == int32(0) {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 4)))
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4058, 1))))
			if v12&int32(32) != 0 {
				v45 = int32(1)
				return v45
			} else {
				v16 = m.G1
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(372))), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2516, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 4)))
				F_my_message(m, int32(1046), v22, int32(0))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					return int32(1)
				}
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 4)))
			v32 = F_strmake_root(m, v30, v7, v31)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v32
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v35
				return base.B2i32(v32 == int32(0))
			}
		}
	}
}
func F__ZN3LEX15add_placeholderEP3THDPK25st_mysql_const_lex_stringPKcS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v106, v106__h uint64
	_, _ = v106, v106__h
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v122 int64
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v165, v165__h uint64
	_, _ = v165, v165__h
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v191 int64
	_ = v191
	var v193 int32
	_ = v193
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	v6 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 1))))
	if v16&int32(2) == v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v316
L2:
	;
	F__ZN3THD11parse_errorEjPKc(m, l1, int32(1149), l3)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4128, 1))))
	if v26 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	v316 = v6
	goto L1
L7:
	;
	v30 = int32(0)
	F_my_error(m, int32(1351), v30, v30)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
	if v34 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v316 = v6
	goto L1
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 496, 4))) = v35 | int32(128)
	goto L13
L12:
	;
	goto L13
L13:
	;
	v40 = v13 + int32(8)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2340, 4)))
	if v43 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16544, 1))))
	if v63 == int32(1) {
		goto L28
	} else {
		goto L29
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v60
	goto L14
L16:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 4)))
	v59 = l4 - l3
	v60 = l3 - v46
	goto L15
L17:
	;
	goto L18
L18:
	;
	if v41 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 224, 4)))
	if v48 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v59 = l4 - l3
	v60 = l3 - v56
	goto L15
L22:
	;
	v51 = int32(0)
	v59 = v51
	v60 = v51
	goto L15
L23:
	;
	goto L24
L24:
	;
	v59 = l4 - l3
	v60 = l3 - v48
	goto L15
L25:
	;
	v305 = int32(0)
	F_my_error(m, int32(1041), v305, v305)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L5
	} else {
		goto L69
	}
L26:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4)))
	if v224 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L27:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4804, 4))) = v213
	if v212 == int32(0) {
		goto L25
	} else {
		goto L48
	}
L28:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4804, 4)))
	if v66 != int32(18584248) {
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	goto L33
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8663436)
	v71 = int32(0)
	F_my_error(m, int32(1815), v71, v13)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L5
	} else {
		goto L32
	}
L32:
	;
	v316 = v71
	goto L1
L33:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v78 = F_alloc_root(m, v76, int32(312))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v78 == int32(0) {
		goto L25
	} else {
		goto L38
	}
L35:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L5
	} else {
		goto L37
	}
L36:
	;
	goto L34
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L38:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	v90 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 4))) = v90
	v92 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 10, 1))) = uint8(v92)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 2))) = uint16(v92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v92
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 28, 4))) = v90
	v106, v106__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v78, int32(32), v106, v106__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 48, 2))) = uint16(v92)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 68, 8))) = int64(-72057594037927932)
	v113 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 76, 1))) = uint8(v113)
	if v99&int32(4096) != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v119 = int32(223)
	goto L41
L40:
	;
	v119 = int32(255)
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 20, 4))) = v119
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 60, 8))) = v122
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 52, 8))) = v122
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 24, 4))) = v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v78
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 2320, 4)))
	if v129 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v141 = int32(18767492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 104, 4))) = v141
	v143 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 100, 1))) = uint8(v143)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 96, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 92, 4))) = v88
	v147 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 224, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 176, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 120, 4))) = v141
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 112, 2))) = uint16(v143)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 108, 4))) = v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 88, 4))) = int32(16268476)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 84, 4))) = int32(16268440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 80, 4))) = int32(16268396)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = int32(16267484)
	v165, v165__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v78, int32(228), v165, v165__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 244, 2))) = uint16(v143)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 248, 4))) = v147
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 268, 2))) = uint16(v143)
	base.Simd_p_v128_store(m, v78, int32(252), v165, v165__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 184, 4))) = v78 + int32(188)
	v180 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 280, 1))) = uint8(v180)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 272, 8))) = int64(0)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 284, 4))) = v184
	base.Simd_p_v128_store(m, v78, int32(288), v165, v165__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 304, 4))) = v143
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 52, 8))) = v191
	v193 = int32(68)
	v194, v194__h = base.Simd_p_v128_load32_zero(m, v78, v193)
	__sv1, __sv1__h = base.Simd_p_v128_or(v194, v194__h, 0x400001, 0x0)
	base.Simd_p_v128_store32_lane(m, v78, v193, v143, __sv1, __sv1__h)
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 4))) = v147
	if v201&int32(4096) != 0 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 560, 4)))
	v133 = int32(1)
	if base.Ui32(v133) < base.Ui32(v132-v133) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 512, 4))) = v137 + int32(1)
	goto L42
L45:
	;
	v208 = int32(223)
	goto L47
L46:
	;
	v208 = int32(255)
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 20, 4))) = v208
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = int32(8)
	v220 = v78
	goto L26
L48:
	;
	v220 = v212
	goto L26
L49:
	;
	if v230 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L50:
	;
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16544, 1))))
	if v227 != 0 {
		v316 = v220
		goto L1
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v238 = m.G0
	v240 = v238 - int32(16)
	m.G0 = v240
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 2340, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 92, 4)))
	v249 = v242 + int32(2760)
	goto L60
L53:
	;
	goto L54
L54:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v230 = F_alloc_root(m, v228, int32(8))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L5
	} else {
		goto L58
	}
L57:
	;
	goto L49
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L59:
	;
	m.G0 = v240 + int32(16)
	if v272 == int32(0) {
		v316 = v220
		goto L1
	} else {
		goto L65
	}
L60:
	;
	v258 = int32(0)
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4)))
	if v260 == v258 {
		v272 = v258
		goto L59
	} else {
		goto L62
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 12, 4))) = v220
	v270 = F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m, v260+int32(284), v240+int32(12))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L5
	} else {
		goto L64
	}
L62:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 92, 4)))
	if v245+v246 != v263 {
		v249 = v259
		goto L60
	} else {
		goto L63
	}
L63:
	;
	goto L61
L64:
	;
	v272 = v270
	goto L59
L65:
	;
	goto L25
L66:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4))) = int32(0)
	goto L25
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4))) = v220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = int32(18584248)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = v230
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2764, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2764, 4))) = v289
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2768, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2768, 4))) = v291 + int32(1)
	v316 = v220
	goto L1
L69:
	;
	v316 = v305
	goto L1
}
func F__ZN3LEX16sp_continue_loopEP3THDP8sp_label(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 256, 4)))
	if v9 == int32(0) {
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
		v61 = F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb(m, l0, l1, v59, int32(0))
		mBase = m.M
		v62 = m.ExcPending
		if v62 != 0 {
			return int32(0)
		} else {
			if v61 != 0 {
				return int32(1)
			} else {
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				v68 = F__ZN7sp_head14add_instr_jumpEP3THDP11sp_pcontextj(m, v65, l1, v66, v67)
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					return int32(0)
				} else {
					v71 = v68
					return v71
				}
			}
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 272, 4)))
		if v12 != l2 {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
			v61 = F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb(m, l0, l1, v59, int32(0))
			mBase = m.M
			v62 = m.ExcPending
			if v62 != 0 {
				return int32(0)
			} else {
				if v61 != 0 {
					return int32(1)
				} else {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v68 = F__ZN7sp_head14add_instr_jumpEP3THDP11sp_pcontextj(m, v65, l1, v66, v67)
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v71 = v68
						return v71
					}
				}
			}
		} else {
			v15 = v8 + int32(256)
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 260, 4)))
			if v16 == int32(0) {
				v19 = F__ZN3LEX26sp_for_loop_cursor_iterateEP3THDRK15Lex_for_loop_st(m, l0, l1, v15)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					if v19 == int32(0) {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
						v61 = F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb(m, l0, l1, v59, int32(0))
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							if v61 != 0 {
								return int32(1)
							} else {
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
								v68 = F__ZN7sp_head14add_instr_jumpEP3THDP11sp_pcontextj(m, v65, l1, v66, v67)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									v71 = v68
									return v71
								}
							}
						}
					} else {
						return int32(1)
					}
				}
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
				F__ZN7sp_head9reset_lexEP3THD(m, v27, l1)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					v30 = int32(1)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
					v32 = F__ZN3LEX21sp_for_loop_incrementEP3THDRK15Lex_for_loop_st(m, v31, l1, v15)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						if v32 != 0 {
							v71 = v30
							return v71
						} else {
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4396, 4)))
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2336, 4)))
							if v36 == int32(18584248) {
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
								v61 = F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb(m, l0, l1, v59, int32(0))
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return int32(0)
								} else {
									if v61 != 0 {
										return int32(1)
									} else {
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
										v68 = F__ZN7sp_head14add_instr_jumpEP3THDP11sp_pcontextj(m, v65, l1, v66, v67)
										mBase = m.M
										v69 = m.ExcPending
										if v69 != 0 {
											return int32(0)
										} else {
											v71 = v68
											return v71
										}
									}
								}
							} else {
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2336, 4))) = v39
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2344, 4)))
								v43 = v41 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2344, 4))) = v43
								if v43 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2340, 4))) = v35 + int32(2336)
								} else {
								}
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
								if v50 == int32(0) {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
									v61 = F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb(m, l0, l1, v59, int32(0))
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return int32(0)
									} else {
										if v61 != 0 {
											return int32(1)
										} else {
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
											v68 = F__ZN7sp_head14add_instr_jumpEP3THDP11sp_pcontextj(m, v65, l1, v66, v67)
											mBase = m.M
											v69 = m.ExcPending
											if v69 != 0 {
												return int32(0)
											} else {
												v71 = v68
												return v71
											}
										}
									}
								} else {
									v53 = F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m, l1, v50)
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										return int32(0)
									} else {
										if v53 != 0 {
											v71 = v30
											return v71
										} else {
											v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
											v61 = F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb(m, l0, l1, v59, int32(0))
											mBase = m.M
											v62 = m.ExcPending
											if v62 != 0 {
												return int32(0)
											} else {
												if v61 != 0 {
													return int32(1)
												} else {
													v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
													v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
													v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
													v68 = F__ZN7sp_head14add_instr_jumpEP3THDP11sp_pcontextj(m, v65, l1, v66, v67)
													mBase = m.M
													v69 = m.ExcPending
													if v69 != 0 {
														return int32(0)
													} else {
														v71 = v68
														return v71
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
func F__ZN3LEX16table_or_sp_usedEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	return base.B2i32(v2|v3 != int32(0))
}
func F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v14 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v10+int32(24), l3)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8))) = int64(0)
		} else {
		}
		v22 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v10+int32(16), l4)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v22 != 0 {
				v66 = v6
				m.G0 = v10 + int32(32)
				return v66
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
				if v24 == int32(0) {
					v66 = v6
					m.G0 = v10 + int32(32)
					return v66
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
					if v27 == int32(0) {
						v66 = v6
						m.G0 = v10 + int32(32)
						return v66
					} else {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 9, 1))))
						v32 = int32(0)
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 9, 1))))
						if v30-base.B2i32(v31 != v32) == v35-base.B2i32(v36 != v32) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
							v49 = F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_sys_stS4_S4_(m, l0, l1, v10+int32(8), v10+int32(24), v10+int32(16))
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
								return int32(0)
							} else {
								v66 = v49
								m.G0 = v10 + int32(32)
								return v66
							}
						} else {
							v53 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v10+int32(8), l2)
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return int32(0)
							} else {
								if v53 != 0 {
									v66 = v6
									m.G0 = v10 + int32(32)
									return v66
								} else {
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
									if v55 == int32(0) {
										v66 = v6
										m.G0 = v10 + int32(32)
										return v66
									} else {
										v64 = F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_sys_stS4_S4_(m, l0, l1, v10+int32(8), v10+int32(24), v10+int32(16))
										mBase = m.M
										v65 = m.ExcPending
										if v65 != 0 {
											return int32(0)
										} else {
											v66 = v64
											m.G0 = v10 + int32(32)
											return v66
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
func F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v47 int64
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v12+int32(8), l1+int32(12), l2, base.B2i32(v19 != int32(0)))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		v26 = int32(1)
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
		if v27 == int32(0) {
			v54 = v26
			m.G0 = v12 + int32(16)
			return v54
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
			v31 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, l3)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				if v31 != 0 {
					v54 = v26
					m.G0 = v12 + int32(16)
					return v54
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v35 = F_alloc_root(m, v33, int32(20))
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v35 == int32(0) {
							v54 = v26
							m.G0 = v12 + int32(16)
							return v54
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v30
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v27
							v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
							v48 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v48)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 8))) = v47
							v51 = F__ZN3LEX20call_statement_startEP3THDP7sp_name(m, l0, l1, v35)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v54 = v51
								m.G0 = v12 + int32(16)
								return v54
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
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
	var v54 int64
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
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
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v107 int64
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v149 int32
	_ = v149
	v6 = int32(0)
	v14 = m.G0
	v16 = v14 + int32(-64)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2672, 4))) = l0 + int32(2668)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2668, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2676, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(88)
	v34 = l1 + int32(12)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v14+int32(-16), v34, l2, base.B2i32(v36 != v6))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		return int32(0)
	} else {
		v43 = int32(1)
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
		if v44 == int32(0) {
			v149 = v43
			m.G0 = v16 - int32(-64)
			return v149
		} else {
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
			v48 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, l3)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return int32(0)
			} else {
				if v48 != 0 {
					v149 = v43
					m.G0 = v16 - int32(-64)
					return v149
				} else {
					v50 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, l4)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						if v50 != 0 {
							v149 = v43
							m.G0 = v16 - int32(-64)
							return v149
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = v47
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = v44
							v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 8))) = v54
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v59 = v18 + v20 + int32(2)
							v60 = F_alloc_root(m, v56, v59)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return int32(0)
							} else {
								if v60 == int32(0) {
									v149 = v43
									m.G0 = v16 - int32(-64)
									return v149
								} else {
									if v20 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v19
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v18
										v69 = F_my_snprintf(m, v60, v59, int32(8505369), v16)
										mBase = m.M
										v70 = m.ExcPending
										if v70 != 0 {
											return int32(0)
										} else {
											v84 = v69
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = v84
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v60
											v89 = F__Z18check_ident_lengthPK25st_mysql_const_lex_string(m, v14+int32(-24))
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												return int32(0)
											} else {
												if v89 != 0 {
													v149 = v43
													m.G0 = v16 - int32(-64)
													return v149
												} else {
													v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
													v93 = F_alloc_root(m, v91, int32(20))
													mBase = m.M
													v94 = m.ExcPending
													if v94 != 0 {
														m.ExcPending = 0
														m.G0 = v16
														F__ZSt9terminatev(m)
														mBase = m.M
														v100 = m.ExcPending
														if v100 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v93 == int32(0) {
															v149 = v43
															m.G0 = v16 - int32(-64)
															return v149
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4))) = v47
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v44
															v105 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 1))) = uint8(v105)
															v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 8))) = v107
															v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
															if v110 != 0 {
																v114 = v110 + int32(4)
															} else {
																v114 = int32(0)
															}
															F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name(m, int32(18559252), v114, v34, v93)
															mBase = m.M
															v116 = m.ExcPending
															if v116 != 0 {
																return int32(0)
															} else {
																v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
																if v118 != 0 {
																	v122 = v118 + int32(4)
																} else {
																	v122 = int32(0)
																}
																F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name(m, int32(18559240), v122, v34, v14+int32(-16))
																mBase = m.M
																v126 = m.ExcPending
																if v126 != 0 {
																	return int32(0)
																} else {
																	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																	v129 = F_alloc_root(m, v127, int32(20))
																	mBase = m.M
																	v130 = m.ExcPending
																	if v130 != 0 {
																		m.ExcPending = 0
																		m.G0 = v16
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v136 = m.ExcPending
																		if v136 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		if v129 != 0 {
																			v137 = int32(0)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v137
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 1))) = uint8(v137)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4))) = int32(18559248)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4))) = v93
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = int32(16825472)
																		} else {
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4072, 4))) = v129
																		v149 = base.B2i32(v129 == int32(0))
																		m.G0 = v16 - int32(-64)
																		return v149
																	}
																}
															}
														}
													}
												}
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(-32))), 0, 4))) = v19
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v18
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(46)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v21
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v20
										v82 = F_my_snprintf(m, v60, v59, int32(8505050), v14+int32(-48))
										mBase = m.M
										v83 = m.ExcPending
										if v83 != 0 {
											return int32(0)
										} else {
											v84 = v82
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = v84
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v60
											v89 = F__Z18check_ident_lengthPK25st_mysql_const_lex_string(m, v14+int32(-24))
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												return int32(0)
											} else {
												if v89 != 0 {
													v149 = v43
													m.G0 = v16 - int32(-64)
													return v149
												} else {
													v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
													v93 = F_alloc_root(m, v91, int32(20))
													mBase = m.M
													v94 = m.ExcPending
													if v94 != 0 {
														m.ExcPending = 0
														m.G0 = v16
														F__ZSt9terminatev(m)
														mBase = m.M
														v100 = m.ExcPending
														if v100 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v93 == int32(0) {
															v149 = v43
															m.G0 = v16 - int32(-64)
															return v149
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4))) = v47
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v44
															v105 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 1))) = uint8(v105)
															v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 8))) = v107
															v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
															if v110 != 0 {
																v114 = v110 + int32(4)
															} else {
																v114 = int32(0)
															}
															F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name(m, int32(18559252), v114, v34, v93)
															mBase = m.M
															v116 = m.ExcPending
															if v116 != 0 {
																return int32(0)
															} else {
																v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
																if v118 != 0 {
																	v122 = v118 + int32(4)
																} else {
																	v122 = int32(0)
																}
																F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name(m, int32(18559240), v122, v34, v14+int32(-16))
																mBase = m.M
																v126 = m.ExcPending
																if v126 != 0 {
																	return int32(0)
																} else {
																	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																	v129 = F_alloc_root(m, v127, int32(20))
																	mBase = m.M
																	v130 = m.ExcPending
																	if v130 != 0 {
																		m.ExcPending = 0
																		m.G0 = v16
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v136 = m.ExcPending
																		if v136 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		if v129 != 0 {
																			v137 = int32(0)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v137
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 1))) = uint8(v137)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4))) = int32(18559248)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4))) = v93
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = int32(16825472)
																		} else {
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4072, 4))) = v129
																		v149 = base.B2i32(v129 == int32(0))
																		m.G0 = v16 - int32(-64)
																		return v149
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
	}
}
func F__ZN3LEX20expr_has_placeholderEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = l0 + int32(2760)
	goto L1
L1:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v18 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	m.G0 = v8 + int32(16)
	return base.B2i32(v18 != int32(0))
L3:
	;
	v19 = int64(4294967764)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v19
	v26 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v8, v18, int32(1))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	goto L2
L6:
	;
	return int32(0)
L7:
	;
	if v26 == int32(0) {
		v12 = v17
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L5
}
func F__ZN3LEX20sp_for_loop_finalizeEP3THDRK15Lex_for_loop_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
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
	var v48 int32
	_ = v48
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v7 == int32(0) {
		v10 = F__ZN3LEX26sp_for_loop_cursor_iterateEP3THDRK15Lex_for_loop_st(m, l0, l1, l2)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v10 == int32(0) {
				v59 = F__ZN3LEX22sp_while_loop_finalizeEP3THD(m, l0, l1)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					return int32(0)
				} else {
					return v59
				}
			} else {
				return int32(1)
			}
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
		F__ZN7sp_head9reset_lexEP3THD(m, v18, l1)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v23 = F__ZN3LEX21sp_for_loop_incrementEP3THDRK15Lex_for_loop_st(m, v22, l1, l2)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				if v23 != 0 {
					v48 = int32(1)
					if v48 == int32(0) {
						v59 = F__ZN3LEX22sp_while_loop_finalizeEP3THD(m, l0, l1)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							return v59
						}
					} else {
						return int32(1)
					}
				} else {
					v25 = int32(0)
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4396, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2336, 4)))
					if v28 == int32(18584248) {
						v48 = v25
						if v48 == int32(0) {
							v59 = F__ZN3LEX22sp_while_loop_finalizeEP3THD(m, l0, l1)
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return int32(0)
							} else {
								return v59
							}
						} else {
							return int32(1)
						}
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2336, 4))) = v31
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2344, 4)))
						v35 = v33 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2344, 4))) = v35
						if v35 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2340, 4))) = v27 + int32(2336)
						} else {
						}
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
						if v42 == int32(0) {
							v48 = v25
							if v48 == int32(0) {
								v59 = F__ZN3LEX22sp_while_loop_finalizeEP3THD(m, l0, l1)
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									return int32(0)
								} else {
									return v59
								}
							} else {
								return int32(1)
							}
						} else {
							v45 = F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m, l1, v42)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return int32(0)
							} else {
								v48 = v45
								if v48 == int32(0) {
									v59 = F__ZN3LEX22sp_while_loop_finalizeEP3THD(m, l0, l1)
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return int32(0)
									} else {
										return v59
									}
								} else {
									return int32(1)
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX21make_item_func_substrEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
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
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v14 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l0, v10+int32(40), l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = int64(0)
		} else {
		}
		v20 = int32(0)
		v23 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l0, v10+int32(32), l2)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v23 != 0 {
				v91 = v20
				m.G0 = v10 + int32(48)
				return v91
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
				if v25 == int32(0) {
					v91 = v20
					m.G0 = v10 + int32(48)
					return v91
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
					if v28 == int32(0) {
						v91 = v20
						m.G0 = v10 + int32(48)
						return v91
					} else {
						if l3 == int32(0) {
							v65 = int32(0)
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
							F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v10+int32(16), l0+int32(12), v10+int32(40), base.B2i32(v73 == int32(1)))
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
								if v78 == int32(0) {
									v91 = v65
									m.G0 = v10 + int32(48)
									return v91
								} else {
									v83 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, v10+int32(32))
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										return int32(0)
									} else {
										if v83 != 0 {
											v91 = v65
											m.G0 = v10 + int32(48)
											return v91
										} else {
											v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v85
											v89 = F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE(m, l0, v10+int32(16), v10, l3)
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												return int32(0)
											} else {
												v91 = v89
												m.G0 = v10 + int32(48)
												return v91
											}
										}
									}
								}
							}
						} else {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
							if v33&int32(-2) != int32(2) {
								v65 = int32(0)
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
								F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v10+int32(16), l0+int32(12), v10+int32(40), base.B2i32(v73 == int32(1)))
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									return int32(0)
								} else {
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
									if v78 == int32(0) {
										v91 = v65
										m.G0 = v10 + int32(48)
										return v91
									} else {
										v83 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, v10+int32(32))
										mBase = m.M
										v84 = m.ExcPending
										if v84 != 0 {
											return int32(0)
										} else {
											if v83 != 0 {
												v91 = v65
												m.G0 = v10 + int32(48)
												return v91
											} else {
												v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v85
												v89 = F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE(m, l0, v10+int32(16), v10, l3)
												mBase = m.M
												v90 = m.ExcPending
												if v90 != 0 {
													return int32(0)
												} else {
													v91 = v89
													m.G0 = v10 + int32(48)
													return v91
												}
											}
										}
									}
								}
							} else {
								v40 = F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string(m, v10+int32(40))
								mBase = m.M
								v41 = m.ExcPending
								if v41 != 0 {
									return int32(0)
								} else {
									if v40 == int32(0) {
										v65 = int32(0)
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
										F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v10+int32(16), l0+int32(12), v10+int32(40), base.B2i32(v73 == int32(1)))
										mBase = m.M
										v77 = m.ExcPending
										if v77 != 0 {
											return int32(0)
										} else {
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
											if v78 == int32(0) {
												v91 = v65
												m.G0 = v10 + int32(48)
												return v91
											} else {
												v83 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, v10+int32(32))
												mBase = m.M
												v84 = m.ExcPending
												if v84 != 0 {
													return int32(0)
												} else {
													if v83 != 0 {
														v91 = v65
														m.G0 = v10 + int32(48)
														return v91
													} else {
														v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v85
														v89 = F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE(m, l0, v10+int32(16), v10, l3)
														mBase = m.M
														v90 = m.ExcPending
														if v90 != 0 {
															return int32(0)
														} else {
															v91 = v89
															m.G0 = v10 + int32(48)
															return v91
														}
													}
												}
											}
										}
									} else {
										F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE(m, v10+int32(16), l0, l3)
										mBase = m.M
										v47 = m.ExcPending
										if v47 != 0 {
											return int32(0)
										} else {
											v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
											v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
											v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
											if v51 == int32(3) {
												v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
												v56 = v54
											} else {
												v56 = int32(0)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v56
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v49
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v50
											v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
											v62 = m.T0[v61].(func(*base.Module, int32, int32, int32) int32)(m, v40, l0, v10)
											mBase = m.M
											v63 = m.ExcPending
											if v63 != 0 {
												return int32(0)
											} else {
												v91 = v62
												m.G0 = v10 + int32(48)
												return v91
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
func F__ZN3LEX21make_item_func_substrEP3THDRK16Lex_ident_cli_stS4_RK21Lex_substring_spec_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v41 int64
	_ = v41
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	v6 = m.G0
	v8 = v6 - int32(576)
	m.G0 = v8
	v12 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l0, v8+int32(56), l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 8))) = int64(0)
		} else {
		}
		v18 = int32(0)
		v21 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l0, v8+int32(48), l2)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v65 = v18
				m.G0 = v8 + int32(576)
				return v65
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4)))
				if v23 == int32(0) {
					v65 = v18
					m.G0 = v8 + int32(576)
					return v65
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4)))
					if v26 == int32(0) {
						v65 = v18
						m.G0 = v8 + int32(576)
						return v65
					} else {
						v31 = F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string(m, v8+int32(56))
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							if v31 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = int32(46)
								v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 8)))
								v38 = int64(32)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = base.I64_rotl(v37, v38)
								v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 8))) = base.I64_rotl(v41, v38)
								v51 = F_my_snprintf(m, v8-int32(-64), int32(512), int32(8505050), v8+int32(16))
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v8 - int32(-64)
									v56 = int32(0)
									F_my_error(m, int32(1128), v56, v8)
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return int32(0)
									} else {
										v65 = v56
										m.G0 = v8 + int32(576)
										return v65
									}
								}
							} else {
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
								v63 = m.T0[v62].(func(*base.Module, int32, int32, int32) int32)(m, v31, l0, l3)
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return int32(0)
								} else {
									v65 = v63
									m.G0 = v8 + int32(576)
									return v65
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX21sp_for_loop_conditionEP3THDRK15Lex_for_loop_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int64
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int64
	_ = v89
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v162, v162__h uint64
	_, _ = v162, v162__h
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v178 int64
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int64
	_ = v205
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int64
	_ = v253
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v276 int32
	_ = v276
	var v278 int64
	_ = v278
	var v310 int64
	_ = v310
	var v312 int64
	_ = v312
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v327, v327__h uint64
	_, _ = v327, v327__h
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int64
	_ = v359
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v382 int32
	_ = v382
	var v384 int64
	_ = v384
	var v416 int64
	_ = v416
	var v418 int64
	_ = v418
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v433, v433__h uint64
	_, _ = v433, v433__h
	var v446 int32
	_ = v446
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	v9, v9__h = 0x0, 0x0
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v19 = F_alloc_root(m, v17, int32(128))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		m.ExcPending = 0
		m.G0 = v12
		F__ZSt9terminatev(m)
		mBase = m.M
		v129 = m.ExcPending
		if v129 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v19 == int32(0) {
			v135 = v12 + int32(12)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = int32(0)
			v459 = int32(1)
			m.G0 = v12 + int32(16)
			return v459
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
			v26 = int32(0)
			v30 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v30
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10, 1))) = uint8(v26)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 2))) = uint16(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v26
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16258368)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = int32(6)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4))) = v30
			v46, v46__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v19, int32(32), v46, v46__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 2))) = uint16(v26)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 8))) = int64(-72057594037927932)
			v53 = int32(61)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 1))) = uint8(v53)
			if v39&int32(4096) != 0 {
				v59 = int32(223)
			} else {
				v59 = int32(255)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v59
			v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 8))) = v62
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 8))) = v62
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v19
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 2320, 4)))
			if v69 == int32(0) {
			} else {
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 560, 4)))
				v73 = int32(1)
				if base.Ui32(v73) < base.Ui32(v72-v73) {
				} else {
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 512, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 512, 4))) = v77 + int32(1)
				}
			}
			v81 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4))) = v81
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16260096)
			v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 2))))
			v87 = v85 & int32(-5)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 2))) = uint16(v87)
			v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 112, 4))) = v25
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 108, 1))) = uint8(v81)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100, 4))) = v26
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 8))) = v89
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16992796, 0, 4)))
			if v25 == v99 {
				v101 = int32(17)
			} else {
				v101 = int32(4)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 124, 4))) = v101
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 116, 4))) = int32(18559328)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 4))) = int32(16261872)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 4))) = int32(16261836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16260960)
			v112 = v87 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 2))) = uint16(v112)
			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v117 = F_alloc_root(m, v115, int32(128))
			mBase = m.M
			v118 = m.ExcPending
			if v118 != 0 {
				m.ExcPending = 0
				m.G0 = v12
				F__ZSt9terminatev(m)
				mBase = m.M
				v129 = m.ExcPending
				if v129 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v117 != 0 {
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4)))
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 24, 4)))
					v142 = int32(0)
					v146 = int32(18519724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 4))) = v146
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 10, 1))) = uint8(v142)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 2))) = uint16(v142)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = v142
					v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = int32(16258368)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 4))) = int32(6)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 28, 4))) = v146
					v162, v162__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v117, int32(32), v162, v162__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 48, 2))) = uint16(v142)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 68, 8))) = int64(-72057594037927932)
					v169 = int32(61)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 76, 1))) = uint8(v169)
					if v155&int32(4096) != 0 {
						v175 = int32(223)
					} else {
						v175 = int32(255)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4))) = v175
					v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 60, 8))) = v178
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 52, 8))) = v178
					v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 24, 4))) = v181
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v117
					v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
					v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 2320, 4)))
					if v185 == int32(0) {
					} else {
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 560, 4)))
						v189 = int32(1)
						if base.Ui32(v189) < base.Ui32(v188-v189) {
						} else {
							v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 512, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 512, 4))) = v193 + int32(1)
						}
					}
					v197 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 80, 4))) = v197
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = int32(16260096)
					v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 68, 2))))
					v203 = v201 & int32(-5)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 68, 2))) = uint16(v203)
					v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 112, 4))) = v141
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 108, 1))) = uint8(v197)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 104, 4))) = v142
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 100, 4))) = v142
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 84, 8))) = v205
					v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16992796, 0, 4)))
					if v141 == v215 {
						v217 = int32(17)
					} else {
						v217 = int32(4)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 124, 4))) = v217
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 120, 4))) = v140
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4))) = int32(18559328)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 96, 4))) = int32(16261872)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 92, 4))) = int32(16261836)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = int32(16260960)
					v228 = v203 | int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 68, 2))) = uint16(v228)
					v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v231 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))))
					if v231 <= int32(0) {
						v235 = F_alloc_root(m, v230, int32(440))
						mBase = m.M
						v236 = m.ExcPending
						if v236 != 0 {
							m.ExcPending = 0
							m.G0 = v12
							F__ZSt9terminatev(m)
							mBase = m.M
							v242 = m.ExcPending
							if v242 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v235 == int32(0) {
								v459 = int32(1)
								m.G0 = v12 + int32(16)
								return v459
							} else {
								v246 = F__ZN4ItemC2EP3THD(m, v235, l1)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 96, 4))) = int32(2)
								v249 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 80, 4))) = v249
								v251 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 112, 1))) = uint8(v251)
								v253 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 104, 8))) = v253
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 92, 4))) = v117
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 88, 4))) = v19
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 120, 8))) = v253
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4))) = int32(16360184)
								v262 = v246 + int32(88)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 84, 4))) = v262
								v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 68, 2))))
								v266 = v264 & int32(65531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 68, 2))) = uint16(v266)
								v268 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 70, 2))))
								v269 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 70, 2))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 12, 4))) = int32(18519836)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4))) = int32(16361128)
								v276 = v268 | v269
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 70, 2))) = uint16(v276)
								v278 = int64(80)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 200, 8))) = v278
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 192, 4))) = v246 + int32(210)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 184, 8))) = v253
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 168, 4))) = v249
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 164, 1))) = uint8(v251)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 148, 4))) = int32(18519724)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 144, 4))) = int32(18767492)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 140, 4))) = v246 + int32(92)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 136, 4))) = v262
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 208, 2))) = uint16(v249)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 300, 8))) = v278
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 309, 1))) = uint8(v249)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 292, 4))) = v246 + int32(310)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 196, 4))) = v249
								v310 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
								v312 = v310 * int64(21)
								if base.I32_wrap_i64(int64(base.Ui64(v312)>>(uint(int64(32))%64))) != 0 {
									v317 = int32(-1)
								} else {
									v317 = base.I32_wrap_i64(v312)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 4, 4))) = v317
								v319 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 308, 1))) = uint8(v319)
								v321 = int32(18519724)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 392, 4))) = v321
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 296, 4))) = v319
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 412, 2))) = uint16(v319)
								v327, v327__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v246, int32(396), v327, v327__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 416, 4))) = v321
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 436, 2))) = uint16(v319)
								base.Simd_p_v128_store(m, v246, int32(420), v9, v9__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 128, 4))) = int32(16230264)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4))) = int32(16229352)
								v446 = v246
								v452 = F__ZN3LEX24sp_while_loop_expressionEP3THDP4ItemRK25st_mysql_const_lex_string(m, l0, l1, v446, int32(16784352))
								mBase = m.M
								v453 = m.ExcPending
								if v453 != 0 {
									return int32(0)
								} else {
									v459 = v452
									m.G0 = v12 + int32(16)
									return v459
								}
							}
						}
					} else {
						v341 = F_alloc_root(m, v230, int32(440))
						mBase = m.M
						v342 = m.ExcPending
						if v342 != 0 {
							m.ExcPending = 0
							m.G0 = v12
							F__ZSt9terminatev(m)
							mBase = m.M
							v348 = m.ExcPending
							if v348 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v341 == int32(0) {
								v459 = int32(1)
								m.G0 = v12 + int32(16)
								return v459
							} else {
								v352 = F__ZN4ItemC2EP3THD(m, v341, l1)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 96, 4))) = int32(2)
								v355 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 80, 4))) = v355
								v357 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 112, 1))) = uint8(v357)
								v359 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 104, 8))) = v359
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 92, 4))) = v117
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 88, 4))) = v19
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 120, 8))) = v359
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = int32(16360184)
								v368 = v352 + int32(88)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 84, 4))) = v368
								v370 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 68, 2))))
								v372 = v370 & int32(65531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 68, 2))) = uint16(v372)
								v374 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 70, 2))))
								v375 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 70, 2))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 12, 4))) = int32(18519836)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = int32(16361128)
								v382 = v374 | v375
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 70, 2))) = uint16(v382)
								v384 = int64(80)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 200, 8))) = v384
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 192, 4))) = v352 + int32(210)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 184, 8))) = v359
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 168, 4))) = v355
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 164, 1))) = uint8(v357)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 148, 4))) = int32(18519724)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 144, 4))) = int32(18767492)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 140, 4))) = v352 + int32(92)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 136, 4))) = v368
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 208, 2))) = uint16(v355)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 300, 8))) = v384
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 309, 1))) = uint8(v355)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 292, 4))) = v352 + int32(310)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 196, 4))) = v355
								v416 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
								v418 = v416 * int64(21)
								if base.I32_wrap_i64(int64(base.Ui64(v418)>>(uint(int64(32))%64))) != 0 {
									v423 = int32(-1)
								} else {
									v423 = base.I32_wrap_i64(v418)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 4, 4))) = v423
								v425 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 308, 1))) = uint8(v425)
								v427 = int32(18519724)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 392, 4))) = v427
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 296, 4))) = v425
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 412, 2))) = uint16(v425)
								v433, v433__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v352, int32(396), v433, v433__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 416, 4))) = v427
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 436, 2))) = uint16(v425)
								base.Simd_p_v128_store(m, v352, int32(420), v9, v9__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 128, 4))) = int32(16232184)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = int32(16231272)
								v446 = v352
								v452 = F__ZN3LEX24sp_while_loop_expressionEP3THDP4ItemRK25st_mysql_const_lex_string(m, l0, l1, v446, int32(16784352))
								mBase = m.M
								v453 = m.ExcPending
								if v453 != 0 {
									return int32(0)
								} else {
									v459 = v452
									m.G0 = v12 + int32(16)
									return v459
								}
							}
						}
					}
				} else {
					v135 = v12 + int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = int32(0)
					v459 = int32(1)
					m.G0 = v12 + int32(16)
					return v459
				}
			}
		}
	}
}
func F__ZN3LEX22add_resignal_statementEP3THDPK18sp_condition_value(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v44, v44__h uint64
	_, _ = v44, v44__h
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(130)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v12 = F_alloc_root(m, v10, int32(68))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v6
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
			v22 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v22
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16816352)
			v29 = int32(16)
			v30 = v12 + v29
			v32 = v7 + int32(124)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 4))) = v33
			v35 = int32(32)
			base.Simd_p_fx38(m, v32, v30)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16844964)
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4072, 4))) = v12
		return base.B2i32(v12 == int32(0))
	}
}
func F__ZN3LEX22make_item_func_sysdateEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	v3 = l2
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v7 | int32(64)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27401337, 0, 1))))
	if v13 == int32(0) {
		v17 = F_alloc_root(m, v11, int32(128))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v17 == int32(0) {
				return int32(0)
			} else {
				v64 = F__ZN4ItemC2EP3THD(m, v17, l1)
				mBase = m.M
				v65 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 120, 8))) = v65
				v67 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 112, 1))) = uint8(v67)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 104, 8))) = v65
				v71 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 96, 4))) = v71
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 8))) = v65
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 70, 2))) = uint16(v71)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 2))) = uint16(v3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(16662312)
				v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 68, 2))))
				v82 = v80 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 68, 2))) = uint16(v82)
				v84 = v64
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4))) = v86 & int32(-2049)
				return v84
			}
		}
	} else {
		v28 = F_alloc_root(m, v11, int32(128))
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v28 == int32(0) {
				return int32(0)
			} else {
				v40 = F__ZN4ItemC2EP3THD(m, v28, l1)
				mBase = m.M
				v41 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 120, 8))) = v41
				v43 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 112, 1))) = uint8(v43)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 104, 8))) = v41
				v47 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 96, 4))) = v47
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 8))) = v41
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 70, 2))) = uint16(v47)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 2))) = uint16(v3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(16659492)
				v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 2))))
				v58 = v56 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 2))) = uint16(v58)
				v84 = v40
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4))) = v86 & int32(-2049)
				return v84
			}
		}
	}
}
func F__ZN3LEX24create_item_func_nextvalEP3THDP11Table_ident(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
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
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v78 int64
	_ = v78
	var v83 int64
	_ = v83
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4076, 4)))
	if v11 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v11
		v13 = int32(0)
		F_my_error(m, int32(1970), v13, v9)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v92 = v13
			m.G0 = v9 + int32(16)
			return v92
		}
	} else {
		v20 = int32(0)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
		v28 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v21, l1, l2, v20, int32(16), int32(7), int32(4), v20, v20)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			if v28 == int32(0) {
				v92 = v20
				m.G0 = v9 + int32(16)
				return v92
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4))) = v33 | int32(64)
				v37 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 578, 1))) = uint8(v37)
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v41 = F_alloc_root(m, v39, int32(136))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v41 == int32(0) {
						v92 = v20
					} else {
						v51 = F__ZN4ItemC2EP3THD(m, v41, l1)
						mBase = m.M
						v52 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 8))) = v52
						v54 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 70, 2))) = uint16(v54)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))) = int32(18519836)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = int32(16361128)
						v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 68, 2))))
						v64 = v62 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 68, 2))) = uint16(v64)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 120, 8))) = v52
						v68 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 112, 1))) = uint8(v68)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 104, 8))) = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 96, 4))) = v54
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 132, 4))) = v54
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 128, 4))) = v28
						v78 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = int32(16428396)
						v83 = v78 * int64(21)
						if base.I32_wrap_i64(int64(base.Ui64(v83)>>(uint(int64(32))%64))) != 0 {
							v88 = int32(-1)
						} else {
							v88 = base.I32_wrap_i64(v83)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = v88
						v92 = v51
					}
					m.G0 = v9 + int32(16)
					return v92
				}
			}
		}
	}
}
func F__ZN3LEX24stmt_create_udf_functionERK14DDL_options_st22enum_sp_aggregate_typeRK16Lex_ident_sys_st11Item_resultRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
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
	var v47 int32
	_ = v47
	var v50 int64
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(87)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v16
	v18 = int32(1)
	v20 = F__ZN3LEX16main_select_pushEb(m, l0, int32(0))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		if v20 != 0 {
			v100 = v18
			m.G0 = v12 + int32(32)
			return v100
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v25 = int32(18)
			if v24&v25 == v25 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(8732010)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(8784662)
				F_my_error(m, int32(1221), int32(0), v12)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v100 = v18
					m.G0 = v12 + int32(32)
					return v100
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v38 = F__Z18is_native_functionP3THDPK25st_mysql_const_lex_string(m, v37, l3)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					if v38 != 0 {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v40
						F_my_error(m, int32(1585), int32(0), v12+int32(16))
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							v100 = v18
							m.G0 = v12 + int32(32)
							return v100
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(42)
						v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3124, 4))) = l4
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3116, 8))) = v50
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
						v54 = int32(2)
						if l2 == v54 {
							v58 = v54
						} else {
							v58 = int32(1)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3128, 4))) = v58
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3132, 4))) = v53
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
						if v61 == int32(0) {
							v68 = int32(0)
						} else {
							v66 = v61 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v66
							v68 = v66
						}
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
						if v69 == int32(18584248) {
						} else {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
							v76 = v74 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v76
							if v76 != 0 {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = l0 + int32(2792)
							}
						}
						if v68 == int32(0) {
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v84 & int32(-16777217)
							v96 = l0 + int32(1608)
						} else {
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v68<<(uint(int32(2))%32)+int32(2800))), 0, 4)))
							v96 = v95
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v96
						v100 = int32(0)
						m.G0 = v12 + int32(32)
						return v100
					}
				}
			}
		}
	}
}
func F__ZN3LEX26stmt_alter_procedure_startEP7sp_name(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v32 int32
	_ = v32
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	if v9 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8775327)
		F_my_error(m, int32(1357), int32(0), v7)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v32 = int32(1)
			m.G0 = v7 + int32(16)
			return v32
		}
	} else {
		v21 = F__ZN3LEX16main_select_pushEb(m, l0, int32(0))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v32 = int32(1)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
				v25, v25__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(4448), v25, v25__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4400, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(90)
				v32 = int32(0)
			}
			m.G0 = v7 + int32(16)
			return v32
		}
	}
}
func F__ZN3LEX27make_item_colon_ident_identEP3THDPK16Lex_ident_cli_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	v10 = m.G0
	v12 = v10 - int32(560)
	m.G0 = v12
	v16 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v12+int32(24), l2)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = int64(0)
		} else {
		}
		v22 = int32(0)
		v25 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v12+int32(16), l3)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v25 != 0 {
				v89 = v22
				m.G0 = v12 + int32(560)
				return v89
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
				if v27 == int32(0) {
					v89 = v22
					m.G0 = v12 + int32(560)
					return v89
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
					if v30 == int32(0) {
						v89 = v22
						m.G0 = v12 + int32(560)
						return v89
					} else {
						v35 = F__ZNK3LEX31is_trigger_new_or_old_referenceEPK25st_mysql_const_lex_string(m, l0, v12+int32(24))
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							if v35 == int32(0) {
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 596, 4)))
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
								if v45 < int32(0) {
									v48 = int32(16)
								} else {
									v48 = int32(28)
								}
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v48)), 0, 4)))
								if v50 != 0 {
									v52 = v50
								} else {
									v52 = int32(8951523)
								}
								v53 = F_strlen(m, v52)
								mBase = m.M
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
								v56 = v12 + int32(36)
								v58 = int32(512)
								base.MemoryFill(m, v56, int32(0), v58)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = v54
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4))) = v53
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 4))) = v52
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = int32(16058220)
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 256, 4)))
								v67 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v56, v58, v52, v53, v54)
								mBase = m.M
								v68 = m.ExcPending
								if v68 != 0 {
									return int32(0)
								} else {
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v69
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v56
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v41
									F_my_printf_error(m, int32(1064), v65, int32(0), v12)
									mBase = m.M
									v76 = m.ExcPending
									if v76 != 0 {
										return int32(0)
									} else {
										v89 = v22
										m.G0 = v12 + int32(560)
										return v89
									}
								}
							} else {
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
								v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
								v85 = F__ZN3LEX34create_and_link_Item_trigger_fieldEP3THDPK25st_mysql_const_lex_stringb(m, l0, l1, v12+int32(16), base.B2i32(v80&int32(223) == int32(78)))
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return int32(0)
								} else {
									v89 = v85
									m.G0 = v12 + int32(560)
									return v89
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX29set_field_type_udt_or_typedefEP17Lex_field_type_stRK25st_mysql_const_lex_stringRK21Lex_length_and_dec_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	if v12 == v5 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
		v54 = F__ZN3LEX18set_field_type_udtEP17Lex_field_type_stRK25st_mysql_const_lex_stringRK21Lex_length_and_dec_stRK45Lex_exact_charset_extended_collation_attrs_st(m, l0, l1, l2, l3, v10+int32(8))
		mBase = m.M
		v55 = m.ExcPending
		if v55 != 0 {
			return int32(0)
		} else {
			v58 = v54
			m.G0 = v10 + int32(16)
			return v58
		}
	} else {
		v16 = F__ZNK11sp_pcontext13find_type_defERK25st_mysql_const_lex_stringb(m, v12, l2, int32(0))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16 == int32(0) {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4)))
				if v23 == int32(0) {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
					v54 = F__ZN3LEX18set_field_type_udtEP17Lex_field_type_stRK25st_mysql_const_lex_stringRK21Lex_length_and_dec_stRK45Lex_exact_charset_extended_collation_attrs_st(m, l0, l1, l2, l3, v10+int32(8))
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						v58 = v54
						m.G0 = v10 + int32(16)
						return v58
					}
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2328, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 224, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
					v30 = F__ZNK11sp_pcontext13find_type_defERK25st_mysql_const_lex_stringb(m, v28, l2, int32(1))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						if v30 == int32(0) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
							v54 = F__ZN3LEX18set_field_type_udtEP17Lex_field_type_stRK25st_mysql_const_lex_stringRK21Lex_length_and_dec_stRK45Lex_exact_charset_extended_collation_attrs_st(m, l0, l1, l2, l3, v10+int32(8))
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								v58 = v54
								m.G0 = v10 + int32(16)
								return v58
							}
						} else {
							v34 = v30
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
							v36 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v36
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v35
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v36)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v36
							v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
							v45 = v43 & int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))) = uint8(v45)
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3104, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = v34
							v58 = v5
							m.G0 = v10 + int32(16)
							return v58
						}
					}
				}
			} else {
				v34 = v16
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				v36 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v35
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v36)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v36
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
				v45 = v43 & int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))) = uint8(v45)
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3104, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = v34
				v58 = v5
				m.G0 = v10 + int32(16)
				return v58
			}
		}
	}
}
func F__ZN3LEX30maybe_start_compound_statementEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	if v5 == v3 {
		v8 = int32(0)
		v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4440, 4)))
		v15 = F__ZN7sp_head6createEP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_pathP11st_mem_root(m, v8, int32(18559228), v8, v11, l1+int32(2648), v14)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v15 == int32(0) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
				v23, v23__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(4448), v23, v23__h)
				return int32(1)
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2320, 4))) = v28
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v15 + int32(36)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v33
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(0)
				v37 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 464, 1))) = uint8(v37)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2324, 4))) = l1
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2328, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4))) = v40
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4448, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v15
				v45, v45__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(4456), v45, v45__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 236, 4))) = int32(1)
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
				if v54 < int32(0) {
					v57 = int32(52)
				} else {
					v57 = int32(56)
				}
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v57)), 0, 4)))
				F__ZN7sp_head14set_body_startEP3THDPKc(m, v50, l1, v59)
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					return int32(0)
				} else {
					return v3
				}
			}
		}
	} else {
		return v3
	}
}
func F__ZN3LEX30wrap_select_chain_into_derivedEP13st_select_lex(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v158 int32
	_ = v158
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256, v256__h uint64
	_, _ = v256, v256__h
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v289 int64
	_ = v289
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int64
	_ = v316
	var v318 int64
	_ = v318
	var v320 int64
	_ = v320
	var v323 int64
	_ = v323
	var v325 int64
	_ = v325
	var v327 int64
	_ = v327
	var v333 int64
	_ = v333
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v458, v458__h uint64
	_, _ = v458, v458__h
	var v459 int32
	_ = v459
	var v468 int32
	_ = v468
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v491 int64
	_ = v491
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v518 int64
	_ = v518
	var v520 int64
	_ = v520
	var v522 int64
	_ = v522
	var v525 int64
	_ = v525
	var v527 int64
	_ = v527
	var v529 int64
	_ = v529
	var v535 int64
	_ = v535
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v625 int32
	_ = v625
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v653 int32
	_ = v653
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var v710 int32
	_ = v710
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v733 int32
	_ = v733
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v763 int32
	_ = v763
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v786 int32
	_ = v786
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v802 int32
	_ = v802
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	v17 = F__ZN3LEX12alloc_selectEb(m, l0)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(32)
	return v802
L2:
	;
	return int32(0)
L3:
	;
	if v17 == int32(0) {
		v802 = v3
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 496, 4))) = v23 & int32(-65)
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 41, 1))))
	v29 = v27 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 41, 1))) = uint8(v29)
	v32 = v17 + int32(44)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4)))
	v35 = F__ZN3LEX10alloc_unitEv(m, v34)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L2
	} else {
		goto L6
	}
L5:
	;
	if v175 == int32(0) {
		v802 = v3
		goto L1
	} else {
		goto L35
	}
L6:
	;
	if v35 == int32(0) {
		v175 = int32(0)
		goto L5
	} else {
		goto L7
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v35 + int32(12)
	v48 = l1
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = v35
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 1))))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 40, 1))))
	v58 = v56 | v57
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 1))) = uint8(v58)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if v60 != 0 {
		v48 = v60
		goto L8
	} else {
		goto L10
	}
L9:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v61
	if v61 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L9
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = v35
	goto L13
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v17 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = v17
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 1))))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 1))))
	v71 = v69 | v70
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 1))) = uint8(v71)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	if v73 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v79 = v73
	goto L17
L15:
	;
	goto L16
L16:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v100 != 0 {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 44, 4))) = v32
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	if v87 != 0 {
		v79 = v87
		goto L17
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	goto L18
L20:
	;
	v175 = v158
	goto L5
L21:
	;
	v101 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 1440, 4))) = v101
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	if v105 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	v158 = v35
	goto L20
L24:
	;
	v111 = v105
	goto L27
L25:
	;
	goto L26
L26:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 2420, 4)))
	v137 = F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD(m, v35, v136)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L2
	} else {
		goto L33
	}
L27:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 41, 1))))
	if v118&int32(1) != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L26
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 1440, 4))) = v111
	goto L31
L30:
	;
	goto L31
L31:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	if v122 != 0 {
		v111 = v122
		goto L27
	} else {
		goto L32
	}
L32:
	;
	goto L28
L33:
	;
	if v137 != 0 {
		v158 = v101
		goto L20
	} else {
		goto L34
	}
L34:
	;
	goto L23
L35:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	if base.Ui32(int32(64)) <= base.Ui32(v178) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v182 = int32(0)
	F_my_error(m, int32(1473), v182, v182)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L2
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	goto L40
L39:
	;
	v802 = v3
	goto L1
L40:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 20, 4)))
	v189 = F_alloc_root(m, v187, int32(8))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v189 == int32(0) {
		v802 = v3
		goto L1
	} else {
		goto L45
	}
L42:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L2
	} else {
		goto L44
	}
L43:
	;
	goto L41
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L45:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 4, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4))) = v199
	v203 = l0 + int32(2792)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4)))
	if v203 == v204 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v189
	goto L48
L47:
	;
	goto L48
L48:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	v208 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v207 + v208
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v17
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v213 + v208
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v207<<(uint(int32(2))%32))), 2804, 4))) = v17
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
	if v221 != 0 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	if v763 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(5)
	goto L134
L51:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 360, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 4, 4)))
	if v223 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	goto L97
L54:
	;
	v226 = v223
	v229 = v222
	goto L57
L55:
	;
	goto L56
L56:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 592, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 592, 4))) = v437
	goto L50
L57:
	;
	goto L59
L58:
	;
	goto L56
L59:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 20, 4)))
	v239 = F_alloc_root(m, v237, int32(176))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	if v239 == int32(0) {
		goto L49
	} else {
		goto L64
	}
L61:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L2
	} else {
		goto L63
	}
L62:
	;
	goto L60
L63:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L64:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v250 = int32(16784344)
	v253 = v226 + int32(52)
	v255 = int32(0)
	v256, v256__h = 0x0, 0x0
	v257 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 12, 4))) = v257
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 10, 1))) = uint8(v255)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 8, 2))) = uint16(v255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 4))) = v255
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 28, 4))) = v257
	base.Simd_p_v128_store(m, v239, int32(32), v256, v256__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 48, 2))) = uint16(v255)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 68, 8))) = int64(-72057594037927932)
	v280 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 76, 1))) = uint8(v280)
	if v266&int32(4096) != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 20, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 48, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 2320, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 560, 4)))
	if v366 == int32(12) {
		goto L77
	} else {
		goto L78
	}
L66:
	;
	v286 = int32(223)
	goto L68
L67:
	;
	v286 = int32(255)
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 20, 4))) = v286
	v289 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 60, 8))) = v289
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 52, 8))) = v289
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 24, 4))) = v292
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 16, 4))) = v239
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 48, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 2320, 4)))
	if v296 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v308 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 80, 4))) = v308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(16259232)
	v312 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 68, 2))))
	v314 = v312 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 68, 2))) = uint16(v314)
	v316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 84, 8))) = v316
	v318 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 92, 8))) = v318
	v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 108, 4))) = v32
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 100, 8))) = v320
	v323 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 112, 8))) = v323
	v325 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 120, 8))) = v325
	v327 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 144, 4))) = int32(131071)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 136, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 128, 8))) = v327
	v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 172, 4))) = v308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 148, 4))) = int32(16264684)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(16263796)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 52, 8))) = v333
	base.Simd_p_v128_store(m, v239, int32(152), v256, v256__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 168, 1))) = uint8(v308)
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 48, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 16, 4))) = int32(2)
	if v346 == v308 {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 560, 4)))
	v300 = int32(1)
	if base.Ui32(v300) < base.Ui32(v299-v300) {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 512, 4))) = v304 + int32(1)
	goto L69
L72:
	;
	v358 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 70, 2))))
	v360 = v358 | int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 70, 2))) = uint16(v360)
	goto L65
L73:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 560, 4)))
	if v351 == int32(1) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 528, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 528, 4))) = v354 + int32(1)
	goto L72
L75:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 4, 4)))
	if v424 != 0 {
		v226 = v424
		v229 = v423
		goto L57
	} else {
		goto L96
	}
L76:
	;
	if v370 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L77:
	;
	goto L80
L78:
	;
	goto L79
L79:
	;
	goto L85
L80:
	;
	v370 = F_alloc_root(m, v363, int32(8))
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L2
	} else {
		goto L84
	}
L83:
	;
	goto L76
L84:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L85:
	;
	v379 = F_alloc_root(m, v363, int32(8))
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	if v379 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L2
	} else {
		goto L89
	}
L88:
	;
	goto L86
L89:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L90:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4))) = int32(0)
	goto L49
L91:
	;
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 4, 4))) = v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 4))) = int32(18584248)
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4))) = v379
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 364, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 364, 4))) = v398
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 368, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 368, 4))) = v400 + int32(1)
	goto L75
L93:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 1972, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4))) = int32(0)
	goto L49
L94:
	;
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 4, 4))) = v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4))) = int32(18584248)
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 1972, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4))) = v370
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 1972, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 1972, 4))) = v415
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 1976, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 1976, 4))) = v417 + int32(1)
	goto L75
L96:
	;
	goto L58
L97:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 20, 4)))
	v442 = F_alloc_root(m, v440, int32(176))
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	if v442 == int32(0) {
		goto L49
	} else {
		goto L102
	}
L99:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L2
	} else {
		goto L101
	}
L100:
	;
	goto L98
L101:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L102:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v453 = int32(16784344)
	v455 = int32(16784360)
	v457 = int32(0)
	v458, v458__h = 0x0, 0x0
	v459 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 12, 4))) = v459
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 10, 1))) = uint8(v457)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 8, 2))) = uint16(v457)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 4, 4))) = v457
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 28, 4))) = v459
	base.Simd_p_v128_store(m, v442, int32(32), v458, v458__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 48, 2))) = uint16(v457)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 68, 8))) = int64(-72057594037927932)
	v482 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 76, 1))) = uint8(v482)
	if v468&int32(4096) != 0 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 20, 4)))
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 48, 4)))
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 2320, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 560, 4)))
	if v568 == int32(12) {
		goto L115
	} else {
		goto L116
	}
L104:
	;
	v488 = int32(223)
	goto L106
L105:
	;
	v488 = int32(255)
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 20, 4))) = v488
	v491 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 60, 8))) = v491
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 52, 8))) = v491
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 24, 4))) = v494
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 16, 4))) = v442
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 48, 4)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 2320, 4)))
	if v498 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v510 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 80, 4))) = v510
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4))) = int32(16259232)
	v514 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 68, 2))))
	v516 = v514 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 68, 2))) = uint16(v516)
	v518 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 84, 8))) = v518
	v520 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 92, 8))) = v520
	v522 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784360, 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 108, 4))) = v32
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 100, 8))) = v522
	v525 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 112, 8))) = v525
	v527 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 120, 8))) = v527
	v529 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784360, 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 144, 4))) = int32(131071)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 136, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 128, 8))) = v529
	v535 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784360, 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 172, 4))) = v510
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 148, 4))) = int32(16264684)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4))) = int32(16263796)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 52, 8))) = v535
	base.Simd_p_v128_store(m, v442, int32(152), v458, v458__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 168, 1))) = uint8(v510)
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 48, 4)))
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 16, 4))) = int32(2)
	if v548 == v510 {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 560, 4)))
	v502 = int32(1)
	if base.Ui32(v502) < base.Ui32(v501-v502) {
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 512, 4))) = v506 + int32(1)
	goto L107
L110:
	;
	v560 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 70, 2))))
	v562 = v560 | int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 70, 2))) = uint16(v562)
	goto L103
L111:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 560, 4)))
	if v553 == int32(1) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 528, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 528, 4))) = v556 + int32(1)
	goto L110
L113:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 592, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 592, 4))) = v625 + int32(1)
	goto L50
L114:
	;
	if v572 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L115:
	;
	goto L118
L116:
	;
	goto L117
L117:
	;
	goto L123
L118:
	;
	v572 = F_alloc_root(m, v565, int32(8))
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L2
	} else {
		goto L122
	}
L121:
	;
	goto L114
L122:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L123:
	;
	v581 = F_alloc_root(m, v565, int32(8))
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	if v581 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L125:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v588 = m.ExcPending
	if v588 != 0 {
		goto L2
	} else {
		goto L127
	}
L126:
	;
	goto L124
L127:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L128:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 4))) = int32(0)
	goto L49
L129:
	;
	goto L130
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 4, 4))) = v442
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 4))) = int32(18584248)
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 4))) = v581
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 364, 4)))
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 364, 4))) = v600
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 368, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 368, 4))) = v602 + int32(1)
	goto L113
L131:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1972, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 4))) = int32(0)
	goto L49
L132:
	;
	goto L133
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 4, 4))) = v442
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4))) = int32(18584248)
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1972, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 0, 4))) = v572
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1972, 4)))
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1972, 4))) = v617
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1976, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1976, 4))) = v619 + int32(1)
	goto L113
L134:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 20, 4)))
	v646 = F_alloc_root(m, v644, int32(20))
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	if v646 == int32(0) {
		goto L49
	} else {
		goto L139
	}
L136:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v653 = m.ExcPending
	if v653 != 0 {
		goto L2
	} else {
		goto L138
	}
L137:
	;
	goto L135
L138:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 12, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 8, 4))) = int32(18559816)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 4))) = int32(27471368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 16, 4))) = v175
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v666
	v672 = F_my_snprintf(m, v15+int32(19), int32(13), int32(8428874), v15)
	mBase = m.M
	v673 = m.ExcPending
	if v673 != 0 {
		goto L2
	} else {
		goto L140
	}
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v672
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 20, 4)))
	v678 = F_strmake_root(m, v675, v15+int32(19), v672)
	mBase = m.M
	v679 = m.ExcPending
	if v679 != 0 {
		goto L2
	} else {
		goto L141
	}
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v678
	if v678 == int32(0) {
		goto L49
	} else {
		goto L142
	}
L142:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v686 = int32(0)
	v687 = int32(3)
	v691 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v17, v683, v646, v15+int32(8), v686, v687, v687, v686, v686)
	mBase = m.M
	v692 = m.ExcPending
	if v692 != 0 {
		goto L2
	} else {
		goto L143
	}
L143:
	;
	if v691 == int32(0) {
		goto L49
	} else {
		goto L144
	}
L144:
	;
	v695 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 76, 1))) = uint8(v695)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4))) = v691
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4))) = v691
	F__ZN13st_select_lex16add_joined_tableEP10TABLE_LIST(m, v17, v691)
	mBase = m.M
	v700 = m.ExcPending
	if v700 != 0 {
		goto L2
	} else {
		goto L145
	}
L145:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	if v704 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	v747 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4161, 1))))
	v749 = v747 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4161, 1))) = uint8(v749)
	v802 = v17
	goto L1
L147:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
	if v718 == int32(18584248) {
		goto L151
	} else {
		goto L152
	}
L148:
	;
	v716 = int32(0)
	goto L147
L149:
	;
	goto L150
L150:
	;
	v710 = v704 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v710
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v710<<(uint(int32(2))%32))), 2804, 4)))
	v716 = v710
	goto L147
L151:
	;
	if v716 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v721
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
	v725 = v723 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v725
	if v725 != 0 {
		goto L151
	} else {
		goto L153
	}
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = l0 + int32(2792)
	goto L151
L154:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v733 & int32(-16777217)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = l0 + int32(1608)
	goto L146
L155:
	;
	goto L156
L156:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v716<<(uint(int32(2))%32)+int32(2800))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v745
	goto L146
L157:
	;
	v772 = l0 + int32(2800)
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	if v773 == int32(18584248) {
		goto L161
	} else {
		goto L162
	}
L158:
	;
	v770 = int32(0)
	goto L157
L159:
	;
	goto L160
L160:
	;
	v768 = v763 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v768
	v770 = v768
	goto L157
L161:
	;
	if v770 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L162:
	;
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v776
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 0, 4)))
	v780 = v778 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 0, 4))) = v780
	if v780 != 0 {
		goto L161
	} else {
		goto L163
	}
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v203
	goto L161
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v796
	v802 = int32(0)
	goto L1
L165:
	;
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v786 & int32(-16777217)
	v796 = l0 + int32(1608)
	goto L164
L166:
	;
	goto L167
L167:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772+v770<<(uint(int32(2))%32))), 0, 4)))
	v796 = v795
	goto L164
}
func F__ZN3LEX36add_primary_to_query_expression_bodyEP18st_select_lex_unitP13st_select_lex15sub_select_typeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v84 int32
	_ = v84
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v293 int32
	_ = v293
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1880, 8)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v14 == int32(0) {
		v27 = l2
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
		if v29 == int32(0) {
			v32 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v28, v27, l3, l4)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				return v32
			}
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4)))
			if v13&int64(34359738880) != int64(0) {
				if l3 == v37 {
					v215 = v36
					v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 100, 4)))
					v227 = v215
					v238 = v226
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
					v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
					v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
					v245 = v243 | v244
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
					if l4 == int32(0) {
						v258 = int32(2048)
					} else {
						v251 = int32(0)
						v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
						if v252 == v251 {
							v258 = v251
						} else {
							v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
							if v255 == v27 {
								v258 = v251
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
								v258 = v251
							}
						}
					}
					v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
					v263 = v260&int32(254) | l4
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
					v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
					v273 = l1
					v293 = v273
					return v293
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					v44 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v44
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 41, 1))))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4)))
					v49 = F__ZN3LEX30wrap_select_chain_into_derivedEP13st_select_lex(m, l0, v43)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						if v49 == int32(0) {
							v273 = v44
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 100, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4))) = v48
							v60 = v47 & int32(1)
							if v60 != 0 {
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
								if v61 == int32(0) {
								} else {
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1440, 4)))
									if v64 == v49 {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1440, 4))) = v49
									}
								}
								v68 = int32(0)
							} else {
								v68 = int32(2048)
							}
							v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 41, 1))))
							v72 = v69&int32(254) | v60
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 41, 1))) = uint8(v72)
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 496, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 496, 4))) = v74&int32(-2049) | v68
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 100, 4))) = v49
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v49
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = l1 + int32(12)
							v84 = v49
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4))) = l1
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
								v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 1))))
								v96 = v94 | v95
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v96)
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
								if v98 != 0 {
									v84 = v98
									continue
								} else {
									break
								}
								break
							}
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4)))
							if v99 == int32(0) {
								v215 = v49
							} else {
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4)))
								if l1 == v102 {
									v215 = v49
								} else {
									v104 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4))) = v104
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
									if v107 == v104 {
										v215 = v49
									} else {
										v112 = v107
										for {
											v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 41, 1))))
											if v121&int32(1) != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4))) = v112
											} else {
											}
											v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
											if v125 != 0 {
												v112 = v125
												continue
											} else {
												break
											}
											break
										}
										v215 = v49
									}
								}
							}
							v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 100, 4)))
							v227 = v215
							v238 = v226
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
							v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
							v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
							v245 = v243 | v244
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
							if l4 == int32(0) {
								v258 = int32(2048)
							} else {
								v251 = int32(0)
								v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
								if v252 == v251 {
									v258 = v251
								} else {
									v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
									if v255 == v27 {
										v258 = v251
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
										v258 = v251
									}
								}
							}
							v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
							v263 = v260&int32(254) | l4
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
							v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
							v273 = l1
						}
						v293 = v273
						return v293
					}
				}
			} else {
				v126 = int32(2)
				v130 = base.B2i32(l3 == v126) - base.B2i32(v37 == v126)
				if v130 == int32(0) {
					v215 = v36
					v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 100, 4)))
					v227 = v215
					v238 = v226
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
					v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
					v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
					v245 = v243 | v244
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
					if l4 == int32(0) {
						v258 = int32(2048)
					} else {
						v251 = int32(0)
						v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
						if v252 == v251 {
							v258 = v251
						} else {
							v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
							if v255 == v27 {
								v258 = v251
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
								v258 = v251
							}
						}
					}
					v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
					v263 = v260&int32(254) | l4
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
					v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
					v273 = l1
					v293 = v273
					return v293
				} else {
					if int32(0) < v130 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 100, 4))) = v35
						v227 = v36
						v238 = v36
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
						v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
						v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
						v245 = v243 | v244
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
						if l4 == int32(0) {
							v258 = int32(2048)
						} else {
							v251 = int32(0)
							v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
							if v252 == v251 {
								v258 = v251
							} else {
								v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
								if v255 == v27 {
									v258 = v251
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
									v258 = v251
								}
							}
						}
						v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
						v263 = v260&int32(254) | l4
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
						v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
						v273 = l1
						v293 = v273
						return v293
					} else {
						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 100, 4)))
						v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 100, 4)))
						if v137 == v136 {
							v215 = v36
							v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 100, 4)))
							v227 = v215
							v238 = v226
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
							v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
							v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
							v245 = v243 | v244
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
							if l4 == int32(0) {
								v258 = int32(2048)
							} else {
								v251 = int32(0)
								v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
								if v252 == v251 {
									v258 = v251
								} else {
									v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
									if v255 == v27 {
										v258 = v251
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
										v258 = v251
									}
								}
							}
							v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
							v263 = v260&int32(254) | l4
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
							v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
							v273 = l1
							v293 = v273
							return v293
						} else {
							v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 41, 1))))
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 4)))
							if v137 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = int32(0)
							} else {
							}
							v144 = F__ZN3LEX30wrap_select_chain_into_derivedEP13st_select_lex(m, l0, v136)
							mBase = m.M
							v145 = m.ExcPending
							if v145 != 0 {
								return int32(0)
							} else {
								if v144 == int32(0) {
									v293 = int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 100, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 24, 4))) = v140
									v153 = v139 & int32(1)
									if v153 != 0 {
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
										if v154 == int32(0) {
										} else {
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 1440, 4)))
											if v157 == v144 {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 1440, 4))) = v144
											}
										}
										v161 = int32(0)
									} else {
										v161 = int32(2048)
									}
									v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 41, 1))))
									v165 = v162&int32(254) | v153
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 41, 1))) = uint8(v165)
									v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 496, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 496, 4))) = v167&int32(-2049) | v161
									if v137 == int32(0) {
										v183 = v144
										v185 = int32(100)
									} else {
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 100, 4)))
										if v136 == v175 {
											v177 = v144
										} else {
											v177 = v175
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 100, 4))) = v177
										v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4))) = v179
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = v144
										v183 = v137
										v185 = int32(4)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+v144)), 0, 4))) = v183
									v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4)))
									if v188 == int32(0) {
										v215 = v144
									} else {
										v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 4)))
										if l1 == v191 {
											v215 = v144
										} else {
											v193 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4))) = v193
											v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
											v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
											if v196 == v193 {
												v215 = v144
											} else {
												v201 = v196
												for {
													v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 41, 1))))
													if v210&int32(1) != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4))) = v201
													} else {
													}
													v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
													if v214 != 0 {
														v201 = v214
														continue
													} else {
														break
													}
													break
												}
												v215 = v144
											}
										}
									}
									v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 100, 4)))
									v227 = v215
									v238 = v226
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
									v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
									v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
									v245 = v243 | v244
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
									if l4 == int32(0) {
										v258 = int32(2048)
									} else {
										v251 = int32(0)
										v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
										if v252 == v251 {
											v258 = v251
										} else {
											v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
											if v255 == v27 {
												v258 = v251
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
												v258 = v251
											}
										}
									}
									v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
									v263 = v260&int32(254) | l4
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
									v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
									v273 = l1
									v293 = v273
								}
								return v293
							}
						}
					}
				}
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		if v18 == int32(0) {
			v27 = l2
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			if v29 == int32(0) {
				v32 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v28, v27, l3, l4)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					return v32
				}
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4)))
				if v13&int64(34359738880) != int64(0) {
					if l3 == v37 {
						v215 = v36
						v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 100, 4)))
						v227 = v215
						v238 = v226
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
						v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
						v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
						v245 = v243 | v244
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
						if l4 == int32(0) {
							v258 = int32(2048)
						} else {
							v251 = int32(0)
							v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
							if v252 == v251 {
								v258 = v251
							} else {
								v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
								if v255 == v27 {
									v258 = v251
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
									v258 = v251
								}
							}
						}
						v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
						v263 = v260&int32(254) | l4
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
						v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
						v273 = l1
						v293 = v273
						return v293
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v44 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v44
						v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 41, 1))))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4)))
						v49 = F__ZN3LEX30wrap_select_chain_into_derivedEP13st_select_lex(m, l0, v43)
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							if v49 == int32(0) {
								v273 = v44
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 100, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4))) = v48
								v60 = v47 & int32(1)
								if v60 != 0 {
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
									if v61 == int32(0) {
									} else {
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1440, 4)))
										if v64 == v49 {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1440, 4))) = v49
										}
									}
									v68 = int32(0)
								} else {
									v68 = int32(2048)
								}
								v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 41, 1))))
								v72 = v69&int32(254) | v60
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 41, 1))) = uint8(v72)
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 496, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 496, 4))) = v74&int32(-2049) | v68
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 100, 4))) = v49
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v49
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = l1 + int32(12)
								v84 = v49
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4))) = l1
									v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
									v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 1))))
									v96 = v94 | v95
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v96)
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
									if v98 != 0 {
										v84 = v98
										continue
									} else {
										break
									}
									break
								}
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4)))
								if v99 == int32(0) {
									v215 = v49
								} else {
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4)))
									if l1 == v102 {
										v215 = v49
									} else {
										v104 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4))) = v104
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
										if v107 == v104 {
											v215 = v49
										} else {
											v112 = v107
											for {
												v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 41, 1))))
												if v121&int32(1) != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4))) = v112
												} else {
												}
												v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
												if v125 != 0 {
													v112 = v125
													continue
												} else {
													break
												}
												break
											}
											v215 = v49
										}
									}
								}
								v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 100, 4)))
								v227 = v215
								v238 = v226
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
								v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
								v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
								v245 = v243 | v244
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
								if l4 == int32(0) {
									v258 = int32(2048)
								} else {
									v251 = int32(0)
									v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
									if v252 == v251 {
										v258 = v251
									} else {
										v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
										if v255 == v27 {
											v258 = v251
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
											v258 = v251
										}
									}
								}
								v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
								v263 = v260&int32(254) | l4
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
								v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
								v273 = l1
							}
							v293 = v273
							return v293
						}
					}
				} else {
					v126 = int32(2)
					v130 = base.B2i32(l3 == v126) - base.B2i32(v37 == v126)
					if v130 == int32(0) {
						v215 = v36
						v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 100, 4)))
						v227 = v215
						v238 = v226
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
						v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
						v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
						v245 = v243 | v244
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
						if l4 == int32(0) {
							v258 = int32(2048)
						} else {
							v251 = int32(0)
							v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
							if v252 == v251 {
								v258 = v251
							} else {
								v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
								if v255 == v27 {
									v258 = v251
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
									v258 = v251
								}
							}
						}
						v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
						v263 = v260&int32(254) | l4
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
						v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
						v273 = l1
						v293 = v273
						return v293
					} else {
						if int32(0) < v130 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 100, 4))) = v35
							v227 = v36
							v238 = v36
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
							v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
							v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
							v245 = v243 | v244
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
							if l4 == int32(0) {
								v258 = int32(2048)
							} else {
								v251 = int32(0)
								v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
								if v252 == v251 {
									v258 = v251
								} else {
									v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
									if v255 == v27 {
										v258 = v251
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
										v258 = v251
									}
								}
							}
							v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
							v263 = v260&int32(254) | l4
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
							v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
							v273 = l1
							v293 = v273
							return v293
						} else {
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 100, 4)))
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 100, 4)))
							if v137 == v136 {
								v215 = v36
								v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 100, 4)))
								v227 = v215
								v238 = v226
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
								v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
								v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
								v245 = v243 | v244
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
								if l4 == int32(0) {
									v258 = int32(2048)
								} else {
									v251 = int32(0)
									v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
									if v252 == v251 {
										v258 = v251
									} else {
										v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
										if v255 == v27 {
											v258 = v251
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
											v258 = v251
										}
									}
								}
								v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
								v263 = v260&int32(254) | l4
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
								v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
								v273 = l1
								v293 = v273
								return v293
							} else {
								v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 41, 1))))
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 4)))
								if v137 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = int32(0)
								} else {
								}
								v144 = F__ZN3LEX30wrap_select_chain_into_derivedEP13st_select_lex(m, l0, v136)
								mBase = m.M
								v145 = m.ExcPending
								if v145 != 0 {
									return int32(0)
								} else {
									if v144 == int32(0) {
										v293 = int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 100, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 24, 4))) = v140
										v153 = v139 & int32(1)
										if v153 != 0 {
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
											if v154 == int32(0) {
											} else {
												v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 1440, 4)))
												if v157 == v144 {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 1440, 4))) = v144
												}
											}
											v161 = int32(0)
										} else {
											v161 = int32(2048)
										}
										v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 41, 1))))
										v165 = v162&int32(254) | v153
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 41, 1))) = uint8(v165)
										v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 496, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 496, 4))) = v167&int32(-2049) | v161
										if v137 == int32(0) {
											v183 = v144
											v185 = int32(100)
										} else {
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 100, 4)))
											if v136 == v175 {
												v177 = v144
											} else {
												v177 = v175
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 100, 4))) = v177
											v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4))) = v179
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = v144
											v183 = v137
											v185 = int32(4)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+v144)), 0, 4))) = v183
										v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4)))
										if v188 == int32(0) {
											v215 = v144
										} else {
											v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 4)))
											if l1 == v191 {
												v215 = v144
											} else {
												v193 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4))) = v193
												v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
												v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
												if v196 == v193 {
													v215 = v144
												} else {
													v201 = v196
													for {
														v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 41, 1))))
														if v210&int32(1) != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4))) = v201
														} else {
														}
														v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
														if v214 != 0 {
															v201 = v214
															continue
														} else {
															break
														}
														break
													}
													v215 = v144
												}
											}
										}
										v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 100, 4)))
										v227 = v215
										v238 = v226
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
										v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
										v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
										v245 = v243 | v244
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
										if l4 == int32(0) {
											v258 = int32(2048)
										} else {
											v251 = int32(0)
											v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
											if v252 == v251 {
												v258 = v251
											} else {
												v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
												if v255 == v27 {
													v258 = v251
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
													v258 = v251
												}
											}
										}
										v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
										v263 = v260&int32(254) | l4
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
										v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
										v273 = l1
										v293 = v273
									}
									return v293
								}
							}
						}
					}
				}
			}
		} else {
			v21 = F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit(m, l0, v14)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				if v21 != 0 {
					v27 = v21
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
					if v29 == int32(0) {
						v32 = F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m, l0, v28, v27, l3, l4)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return int32(0)
						} else {
							return v32
						}
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4)))
						if v13&int64(34359738880) != int64(0) {
							if l3 == v37 {
								v215 = v36
								v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 100, 4)))
								v227 = v215
								v238 = v226
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
								v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
								v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
								v245 = v243 | v244
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
								if l4 == int32(0) {
									v258 = int32(2048)
								} else {
									v251 = int32(0)
									v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
									if v252 == v251 {
										v258 = v251
									} else {
										v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
										if v255 == v27 {
											v258 = v251
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
											v258 = v251
										}
									}
								}
								v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
								v263 = v260&int32(254) | l4
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
								v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
								v273 = l1
								v293 = v273
								return v293
							} else {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
								v44 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v44
								v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 41, 1))))
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4)))
								v49 = F__ZN3LEX30wrap_select_chain_into_derivedEP13st_select_lex(m, l0, v43)
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									return int32(0)
								} else {
									if v49 == int32(0) {
										v273 = v44
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 100, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4))) = v48
										v60 = v47 & int32(1)
										if v60 != 0 {
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
											if v61 == int32(0) {
											} else {
												v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1440, 4)))
												if v64 == v49 {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1440, 4))) = v49
												}
											}
											v68 = int32(0)
										} else {
											v68 = int32(2048)
										}
										v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 41, 1))))
										v72 = v69&int32(254) | v60
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 41, 1))) = uint8(v72)
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 496, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 496, 4))) = v74&int32(-2049) | v68
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 100, 4))) = v49
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v49
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = l1 + int32(12)
										v84 = v49
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4))) = l1
											v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
											v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 1))))
											v96 = v94 | v95
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v96)
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
											if v98 != 0 {
												v84 = v98
												continue
											} else {
												break
											}
											break
										}
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4)))
										if v99 == int32(0) {
											v215 = v49
										} else {
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4)))
											if l1 == v102 {
												v215 = v49
											} else {
												v104 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4))) = v104
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
												v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
												if v107 == v104 {
													v215 = v49
												} else {
													v112 = v107
													for {
														v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 41, 1))))
														if v121&int32(1) != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4))) = v112
														} else {
														}
														v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
														if v125 != 0 {
															v112 = v125
															continue
														} else {
															break
														}
														break
													}
													v215 = v49
												}
											}
										}
										v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 100, 4)))
										v227 = v215
										v238 = v226
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
										v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
										v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
										v245 = v243 | v244
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
										if l4 == int32(0) {
											v258 = int32(2048)
										} else {
											v251 = int32(0)
											v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
											if v252 == v251 {
												v258 = v251
											} else {
												v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
												if v255 == v27 {
													v258 = v251
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
													v258 = v251
												}
											}
										}
										v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
										v263 = v260&int32(254) | l4
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
										v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
										v273 = l1
									}
									v293 = v273
									return v293
								}
							}
						} else {
							v126 = int32(2)
							v130 = base.B2i32(l3 == v126) - base.B2i32(v37 == v126)
							if v130 == int32(0) {
								v215 = v36
								v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 100, 4)))
								v227 = v215
								v238 = v226
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
								v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
								v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
								v245 = v243 | v244
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
								if l4 == int32(0) {
									v258 = int32(2048)
								} else {
									v251 = int32(0)
									v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
									if v252 == v251 {
										v258 = v251
									} else {
										v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
										if v255 == v27 {
											v258 = v251
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
											v258 = v251
										}
									}
								}
								v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
								v263 = v260&int32(254) | l4
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
								v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
								v273 = l1
								v293 = v273
								return v293
							} else {
								if int32(0) < v130 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 100, 4))) = v35
									v227 = v36
									v238 = v36
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
									v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
									v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
									v245 = v243 | v244
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
									if l4 == int32(0) {
										v258 = int32(2048)
									} else {
										v251 = int32(0)
										v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
										if v252 == v251 {
											v258 = v251
										} else {
											v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
											if v255 == v27 {
												v258 = v251
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
												v258 = v251
											}
										}
									}
									v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
									v263 = v260&int32(254) | l4
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
									v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
									v273 = l1
									v293 = v273
									return v293
								} else {
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 100, 4)))
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 100, 4)))
									if v137 == v136 {
										v215 = v36
										v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 100, 4)))
										v227 = v215
										v238 = v226
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
										v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
										v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
										v245 = v243 | v244
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
										if l4 == int32(0) {
											v258 = int32(2048)
										} else {
											v251 = int32(0)
											v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
											if v252 == v251 {
												v258 = v251
											} else {
												v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
												if v255 == v27 {
													v258 = v251
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
													v258 = v251
												}
											}
										}
										v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
										v263 = v260&int32(254) | l4
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
										v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
										v273 = l1
										v293 = v273
										return v293
									} else {
										v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 41, 1))))
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 4)))
										if v137 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = int32(0)
										} else {
										}
										v144 = F__ZN3LEX30wrap_select_chain_into_derivedEP13st_select_lex(m, l0, v136)
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											return int32(0)
										} else {
											if v144 == int32(0) {
												v293 = int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 100, 4))) = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 24, 4))) = v140
												v153 = v139 & int32(1)
												if v153 != 0 {
													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
													if v154 == int32(0) {
													} else {
														v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 1440, 4)))
														if v157 == v144 {
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 1440, 4))) = v144
														}
													}
													v161 = int32(0)
												} else {
													v161 = int32(2048)
												}
												v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 41, 1))))
												v165 = v162&int32(254) | v153
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 41, 1))) = uint8(v165)
												v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 496, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 496, 4))) = v167&int32(-2049) | v161
												if v137 == int32(0) {
													v183 = v144
													v185 = int32(100)
												} else {
													v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 100, 4)))
													if v136 == v175 {
														v177 = v144
													} else {
														v177 = v175
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 100, 4))) = v177
													v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4))) = v179
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = v144
													v183 = v137
													v185 = int32(4)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+v144)), 0, 4))) = v183
												v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4)))
												if v188 == int32(0) {
													v215 = v144
												} else {
													v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 4)))
													if l1 == v191 {
														v215 = v144
													} else {
														v193 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4))) = v193
														v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
														v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
														if v196 == v193 {
															v215 = v144
														} else {
															v201 = v196
															for {
																v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 41, 1))))
																if v210&int32(1) != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4))) = v201
																} else {
																}
																v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
																if v214 != 0 {
																	v201 = v214
																	continue
																} else {
																	break
																}
																break
															}
															v215 = v144
														}
													}
												}
												v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 100, 4)))
												v227 = v215
												v238 = v226
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = v238
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v27
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = l1
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v227
												v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
												v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))))
												v245 = v243 | v244
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v245)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = l3
												if l4 == int32(0) {
													v258 = int32(2048)
												} else {
													v251 = int32(0)
													v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
													if v252 == v251 {
														v258 = v251
													} else {
														v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4)))
														if v255 == v27 {
															v258 = v251
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1440, 4))) = v27
															v258 = v251
														}
													}
												}
												v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))))
												v263 = v260&int32(254) | l4
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 41, 1))) = uint8(v263)
												v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 496, 4))) = v265&int32(-2049) | v258
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4))) = v227
												v273 = l1
												v293 = v273
											}
											return v293
										}
									}
								}
							}
						}
					}
				} else {
					return int32(0)
				}
			}
		}
	}
}
func F__ZN3LEX38add_alter_list_item_convert_to_charsetEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_stRK25Lex_extended_collation_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v53 int32
	_ = v53
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3304, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3304, 4))) = v12 | int32(768)
	v17 = l0 + int32(3548)
	if l3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l3
		v21 = F__ZN48Lex_extended_charset_extended_collation_attrs_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset(m, v17, l1, l2, v10+int32(12))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v21 == int32(0) {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3304, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3304, 4))) = v39 | int32(768)
				v46 = F__ZN45Lex_exact_charset_extended_collation_attrs_st15merge_collationEP8Sql_usedRK24Charset_collation_map_stRK25Lex_extended_collation_st(m, l0+int32(3552), l1, l2, l4)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					if v46 != 0 {
						v53 = int32(1)
					} else {
						v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4272, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4272, 8))) = v48 | int64(2048)
						v53 = int32(0)
					}
					m.G0 = v10 + int32(16)
					return v53
				}
			} else {
				v53 = int32(1)
				m.G0 = v10 + int32(16)
				return v53
			}
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
		if v28 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = int32(1)
		} else {
		}
		v33 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))) = uint8(v33)
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3304, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3304, 4))) = v39 | int32(768)
		v46 = F__ZN45Lex_exact_charset_extended_collation_attrs_st15merge_collationEP8Sql_usedRK24Charset_collation_map_stRK25Lex_extended_collation_st(m, l0+int32(3552), l1, l2, l4)
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return int32(0)
		} else {
			if v46 != 0 {
				v53 = int32(1)
			} else {
				v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4272, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4272, 8))) = v48 | int64(2048)
				v53 = int32(0)
			}
			m.G0 = v10 + int32(16)
			return v53
		}
	}
}
func F__ZN3THD12get_variableERK16sp_rcontext_addr(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, v4, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v13<<(uint(int32(2))%32))), 0, 4)))
		return v17
	}
}
func F__ZN3THD18notify_shared_lockEP17MDL_context_ownerbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v179 int32
	_ = v179
	var v180 int64
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v251 int32
	_ = v251
	var v252 int64
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v380 int32
	_ = v380
	v5 = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l2 != 0 {
		goto L31
	} else {
		goto L32
	}
L2:
	;
	return int32(0)
L3:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10348, 1))))
	if v21&int32(1) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v29 = int32(12)
	goto L6
L5:
	;
	if l3 == int32(0) {
		v91 = v5
		goto L1
	} else {
		goto L7
	}
L6:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10404, 4)))
	if v30 != 0 {
		v91 = v5
		goto L1
	} else {
		goto L9
	}
L7:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10446, 1))))
	if v27 != 0 {
		v91 = v5
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v29 = int32(4)
	goto L6
L9:
	;
	v32 = v17 + int32(5244)
	v33 = F___pthread_mutex_lock(m, v32)
	mBase = m.M
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10404, 4)))
	if base.Ui32(v29) <= base.Ui32(v34) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 7396, 4)))
	if v42 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10404, 4)))
	if base.Ui32(v29) < base.Ui32(v36) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10404, 4))) = v29
	goto L10
L13:
	;
	v88 = F___pthread_mutex_unlock(m, v32)
	mBase = m.M
	v91 = int32(1)
	goto L1
L14:
	;
	v45 = F___pthread_mutex_lock(m, v42+int32(56))
	mBase = m.M
	goto L19
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 7396, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 96, 4)))
	if v53 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	goto L20
L20:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 7396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 136, 4))) = int32(1)
	goto L17
L22:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 7396, 4)))
	v84 = F___pthread_mutex_unlock(m, v81+int32(56))
	mBase = m.M
	goto L16
L23:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 92, 4)))
	if v56 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v62 = int32(40)
	goto L25
L25:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 7396, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 92, 4)))
	v65 = F___pthread_mutex_trylock(m, v64)
	mBase = m.M
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 7396, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 96, 4)))
	v68 = F_pthread_cond_broadcast(m, v67)
	mBase = m.M
	if v65 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L22
L27:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 7396, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 92, 4)))
	v73 = F___pthread_mutex_unlock(m, v72)
	mBase = m.M
	goto L22
L28:
	;
	goto L29
L29:
	;
	F_my_sleep(m, int32(50000))
	mBase = m.M
	v77 = v62 - int32(1)
	if v77 != 0 {
		v62 = v77
		goto L25
	} else {
		goto L30
	}
L30:
	;
	goto L26
L31:
	;
	v93 = v17 + int32(5216)
	v94 = F___pthread_mutex_lock(m, v93)
	mBase = m.M
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10404, 4)))
	if v95 == int32(13) {
		v365 = v91
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v380 = v91
	goto L33
L33:
	;
	return v380 & int32(1)
L34:
	;
	v371 = F___pthread_mutex_unlock(m, v93)
	mBase = m.M
	v380 = v365
	goto L33
L35:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 208, 4)))
	if v98 == int32(0) {
		v365 = v91
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v102 = v98
	v109 = v91
	goto L37
L37:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 476, 4)))
	if v115 == int32(0) {
		v350 = v109
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v365 = v350
	goto L34
L39:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	if v356 != 0 {
		v102 = v356
		v109 = v350
		goto L37
	} else {
		goto L96
	}
L40:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 527, 1))))
	if v118&int32(1) != 0 {
		v350 = v109
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v121 = int32(0)
	v123 = m.G0
	v125 = v123 - int32(16)
	m.G0 = v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4))) = v102
	v132 = F__Z13get_lock_dataP3THDPP5TABLEjj(m, l0, v125+int32(12), int32(1), int32(2))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L2
	} else {
		goto L43
	}
L42:
	;
	m.G0 = v125 + int32(16)
	v350 = v109 | v326&int32(1)
	goto L39
L43:
	;
	if v132 == int32(0) {
		v326 = v121
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 12, 4)))
	if v136 == int32(0) {
		v326 = v121
		goto L42
	} else {
		goto L45
	}
L45:
	;
	v143 = int32(0)
	v144 = v121
	v151 = v121
	goto L46
L46:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 32, 4)))
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 10312, 8)))
	v156 = int32(0)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v143)), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
	v162 = v160 + int32(12)
	v163 = F___pthread_mutex_lock(m, v162)
	mBase = m.M
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 40, 4)))
	if v164 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v326 = v315
	goto L42
L48:
	;
	v169 = v164
	v170 = v156
	goto L51
L49:
	;
	v227 = v156
	goto L50
L50:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 56, 4)))
	if v236 != 0 {
		goto L71
	} else {
		goto L72
	}
L51:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 8)))
	if v155 == v180 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v227 = v219
	goto L50
L53:
	;
	v182 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 32, 4))) = v182
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 16, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	if v186 == v182 {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	v219 = v170
	goto L55
L55:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 4)))
	if v221 != 0 {
		v169 = v221
		v170 = v219
		goto L51
	} else {
		goto L70
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 16, 4))) = int32(0)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4))) = v213
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4)))
	if v213 != 0 {
		goto L67
	} else {
		goto L68
	}
L57:
	;
	v190 = F___private_cond_signal(m, v184, int32(1))
	mBase = m.M
	goto L56
L58:
	;
	goto L59
L59:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
	if v191 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v193 = v184 + int32(8)
	goto L63
L61:
	;
	goto L62
L62:
	;
	goto L56
L63:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	v200 = base.AtomicRmwCmpxchg32(m, v193, int32(0), v196, v196+int32(1))
	if v196 != v200 {
		goto L63
	} else {
		goto L65
	}
L64:
	;
	F___wasilibc_futex_wake_wasix(m, v193, int32(1))
	mBase = m.M
	goto L62
L65:
	;
	goto L64
L66:
	;
	v219 = int32(1)
	goto L55
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4))) = v215
	goto L66
L68:
	;
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 44, 4))) = v215
	goto L66
L70:
	;
	goto L52
L71:
	;
	v241 = v236
	v242 = v227
	goto L74
L72:
	;
	v299 = v227
	goto L73
L73:
	;
	F_wake_up_waiters(m, v160)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L2
	} else {
		goto L94
	}
L74:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	v252 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 8, 8)))
	if v155 == v252 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v299 = v291
	goto L73
L76:
	;
	v254 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 32, 4))) = v254
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 16, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	if v258 == v254 {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	v291 = v242
	goto L78
L78:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 4, 4)))
	if v293 != 0 {
		v241 = v293
		v242 = v291
		goto L74
	} else {
		goto L93
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 16, 4))) = int32(0)
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 8, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4))) = v285
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 8, 4)))
	if v285 != 0 {
		goto L90
	} else {
		goto L91
	}
L80:
	;
	v262 = F___private_cond_signal(m, v256, int32(1))
	mBase = m.M
	goto L79
L81:
	;
	goto L82
L82:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 12, 4)))
	if v263 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v265 = v256 + int32(8)
	goto L86
L84:
	;
	goto L85
L85:
	;
	goto L79
L86:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	v272 = base.AtomicRmwCmpxchg32(m, v265, int32(0), v268, v268+int32(1))
	if v268 != v272 {
		goto L86
	} else {
		goto L88
	}
L87:
	;
	F___wasilibc_futex_wake_wasix(m, v265, int32(1))
	mBase = m.M
	goto L85
L88:
	;
	goto L87
L89:
	;
	v291 = int32(1)
	goto L78
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 4))) = v287
	goto L89
L91:
	;
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 60, 4))) = v287
	goto L89
L93:
	;
	goto L75
L94:
	;
	v310 = F___pthread_mutex_unlock(m, v162)
	mBase = m.M
	v315 = v144 | base.B2i32(v299&int32(255) != int32(0))
	v319 = v151 + int32(1)
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 12, 4)))
	if base.Ui32(v319) < base.Ui32(v320) {
		v143 = v143 + int32(4)
		v144 = v315
		v151 = v319
		goto L46
	} else {
		goto L95
	}
L95:
	;
	goto L47
L96:
	;
	goto L38
}
func F__ZN3THD20sp_prepare_func_itemEPP4Itemj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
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
	var v46 int32
	_ = v46
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 1))))
	if v6&int32(4) == v3 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32, int32, int32) int32)(m, v5, l0, l1)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 != 0 {
				v46 = v3
				return v46
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v18 = v17
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 680, 4)))
				v21 = m.T0[v20].(func(*base.Module, int32, int32, int32) int32)(m, v18, l0, l1)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 1))))
					if v24&int32(4) == int32(0) {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 4)))
						v31 = m.T0[v30].(func(*base.Module, int32, int32, int32) int32)(m, v23, l0, v21)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							if v31 != 0 {
								v46 = v3
								return v46
							} else {
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
								if v33 == int32(0) {
									v46 = v3
									return v46
								} else {
									v36 = v33
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 696, 4)))
									v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, v36, int32(1))
									mBase = m.M
									v42 = m.ExcPending
									if v42 != 0 {
										return int32(0)
									} else {
										if v41 != 0 {
											v43 = int32(0)
										} else {
											v43 = v36
										}
										v46 = v43
										return v46
									}
								}
							}
						}
					} else {
						v36 = v23
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 696, 4)))
						v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, v36, int32(1))
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							if v41 != 0 {
								v43 = int32(0)
							} else {
								v43 = v36
							}
							v46 = v43
							return v46
						}
					}
				}
			}
		}
	} else {
		v18 = v5
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 680, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32, int32, int32) int32)(m, v18, l0, l1)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 1))))
			if v24&int32(4) == int32(0) {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 4)))
				v31 = m.T0[v30].(func(*base.Module, int32, int32, int32) int32)(m, v23, l0, v21)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					if v31 != 0 {
						v46 = v3
						return v46
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
						if v33 == int32(0) {
							v46 = v3
							return v46
						} else {
							v36 = v33
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 696, 4)))
							v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, v36, int32(1))
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								if v41 != 0 {
									v43 = int32(0)
								} else {
									v43 = v36
								}
								v46 = v43
								return v46
							}
						}
					}
				}
			} else {
				v36 = v23
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 696, 4)))
				v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, v36, int32(1))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					if v41 != 0 {
						v43 = int32(0)
					} else {
						v43 = v36
					}
					v46 = v43
					return v46
				}
			}
		}
	}
}
func F__ZN3THD21give_protection_errorEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10352, 4)))
	if v4 == int32(5) {
		v7 = int32(1223)
	} else {
		v7 = int32(4145)
	}
	v8 = int32(0)
	F_my_error(m, v7, v8, v8)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		return
	}
}
func F__ZN3THD27make_text_string_connectionEP25st_mysql_const_lex_stringPK27Lex_string_with_metadata_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10457, 1))))
	if v13 == int32(0) {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v20 = F__ZNK3THD14convert_stringEP19st_mysql_lex_stringPK15charset_info_stPKcmS4_(m, l0, v9+int32(8), v12, v18, v19, v11)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v24
			v35 = v20
			m.G0 = v9 + int32(16)
			return v35
		}
	} else {
		if v11 == int32(18519724) {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v30 = F__ZNK3THD30reinterpret_string_from_binaryEP25st_mysql_const_lex_stringPK15charset_info_stPKcm(m, l0, l1, v12, v28, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				v35 = v30
				m.G0 = v9 + int32(16)
				return v35
			}
		} else {
			v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v32
			v35 = int32(0)
			m.G0 = v9 + int32(16)
			return v35
		}
	}
}
func F__ZN3THD31binlog_current_query_unfilteredEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v4 != int32(1) {
		v7 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9616, 4))) = v7
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		v12 = int32(0)
		v15 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, v7, v10, v11, v12, v12, v12)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v21 = base.B2i32(int32(0) < v15)
			return v21
		}
	} else {
		v21 = int32(0)
		return v21
	}
}
func F__ZN3THD38close_unused_temporary_table_instancesEPK10TABLE_LIST(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v65 int32
	_ = v65
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	v8 = m.G0
	v10 = v8 - int32(400)
	m.G0 = v10
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return
L2:
	;
	if v65 == int32(0) {
		goto L1
	} else {
		goto L20
	}
L3:
	;
	v15 = int32(388)
	goto L5
L4:
	;
	v15 = int32(28)
	goto L5
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v15)), 0, 4)))
	if v14 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v20 = int32(380)
	goto L8
L7:
	;
	v20 = int32(20)
	goto L8
L8:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v20)), 0, 4)))
	v23 = int32(192)
	v24 = F_strmake(m, v10, v22, v23)
	mBase = m.M
	v25 = int32(1)
	v28 = F_strmake(m, v24+v25, v17, v23)
	mBase = m.M
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v25)), 0, 4))) = v31
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(5))), 0, 4))) = uint32(v35)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	if v37 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	m.G0 = v10 + int32(400)
	goto L2
L10:
	;
	v65 = int32(0)
	goto L9
L11:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v40 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v45 = v28 - v10 + int32(9)
	v47 = v40
	goto L13
L13:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 848, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 340, 4)))
	if v45 == v52 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L10
L15:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 336, 4)))
	v55 = F_memcmp(m, v54, v10, v45)
	mBase = m.M
	if v55 == int32(0) {
		v65 = v47
		goto L9
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if v51 != 0 {
		v47 = v51
		goto L13
	} else {
		goto L19
	}
L18:
	;
	goto L17
L19:
	;
	goto L14
L20:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 856, 4)))
	if v74 == int32(0) {
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v78 = v74
	goto L22
L22:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 376, 8)))
	if v82 != int64(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L1
L24:
	;
	if v81 != 0 {
		v78 = v81
		goto L22
	} else {
		goto L34
	}
L25:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 20, 4)))
	if v81 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 20, 4))) = v85
	goto L28
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v81
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v89 = F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE(m, l0, v88, v78)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	return
L30:
	;
	F__Z8closefrmP5TABLE(m, v78)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	F_my_free(m, v78)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if v95 == int32(0) {
		goto L24
	} else {
		goto L33
	}
L33:
	;
	v101 = base.AtomicRmwSub32(m, int32(0), int32(27395816), int32(1))
	goto L24
L34:
	;
	goto L23
}
func F__ZN3THD9set_queryEPcm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v8 = l0 + int32(5216)
	v9 = F___pthread_mutex_lock(m, v8)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = l1
	v13 = F___pthread_mutex_unlock(m, v8)
	mBase = m.M
	return
}
func F__ZN3fmt3v1219basic_memory_bufferIcLm500E12my_allocatorIcEE4growERNS0_6detail6bufferIcEEm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = int32(base.Ui32(v8)>>(uint(int32(1))%32)) + v8
	if base.Ui32(v11) < base.Ui32(l1) {
		v13 = l1
	} else {
		v13 = v11
	}
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	if base.Ui32(v14) < base.Ui32(v13) {
		v40 = F___cxa_allocate_exception(m, int32(4))
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(8959772)
			F___cxa_throw(m, v40, int32(8959940), int32(53))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v18 = F_my_malloc(m, v13, int32(65536))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			if v18 == int32(0) {
				v40 = F___cxa_allocate_exception(m, int32(4))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(8959772)
					F___cxa_throw(m, v40, int32(8959940), int32(53))
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v22 != 0 {
					base.MemoryCopy(m, v18, v16, v22)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v13
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v18
				if v16 == l0+int32(16) {
					return
				} else {
					F_my_free(m, v16)
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				}
			}
		}
	}
}
func F__ZN3fmt3v126detail12is_printableEj(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v51 int32
	_ = v51
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v140 int32
	_ = v140
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v200 int32
	_ = v200
	var v215 int32
	_ = v215
	v2 = int32(0)
	if base.Ui32(l0) <= base.Ui32(int32(65535)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v215 & int32(1)
L2:
	;
	v11 = int32(base.Ui32(l0) >> (uint(int32(8)) % 32))
	v15 = v2
	v18 = v2
	goto L5
L3:
	;
	goto L4
L4:
	;
	if base.Ui32(l0) <= base.Ui32(int32(131071)) {
		goto L26
	} else {
		goto L27
	}
L5:
	;
	v22 = v18 << (uint(int32(1)) % 32)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16597472, 1))))
	if base.Ui32(v23) <= base.Ui32(v11) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v63 = l0
	v64 = int32(1)
	v65 = int32(0)
	goto L19
L7:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16597473, 1))))
	v26 = v15 + v25
	if v11 != v23 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	goto L6
L10:
	;
	v51 = v18 + int32(1)
	if v51 != int32(41) {
		v15 = v26
		v18 = v51
		goto L5
	} else {
		goto L18
	}
L11:
	;
	v29 = v15
	goto L12
L12:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(16597568))), 0, 1))))
	if l0&int32(255) != v37 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v215 = int32(0)
	goto L1
L14:
	;
	v40 = v29 + int32(1)
	if base.Ui32(v40) < base.Ui32(v26) {
		v29 = v40
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	goto L10
L18:
	;
	goto L9
L19:
	;
	v70 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16598128, 1))))
	v72 = v70 & int32(255)
	if int32(0) <= v70 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v215 = v89
	goto L1
L21:
	;
	v83 = v72
	v84 = v65
	goto L23
L22:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16598129, 1))))
	v83 = v75 | v72<<(uint(int32(8))%32)&int32(32512)
	v84 = v65 + int32(1)
	goto L23
L23:
	;
	v85 = v63 - v83
	if v85 < int32(0) {
		v215 = v64
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v88 = int32(1)
	v89 = v64 ^ v88
	v91 = v84 + v88
	if base.Ui32(v91) < base.Ui32(int32(309)) {
		v63 = v85
		v64 = v89
		v65 = v91
		goto L19
	} else {
		goto L25
	}
L25:
	;
	goto L20
L26:
	;
	v97 = l0 & int32(65535)
	v99 = int32(base.Ui32(v97) >> (uint(int32(8)) % 32))
	v103 = int32(0)
	v104 = v2
	goto L29
L27:
	;
	goto L28
L28:
	;
	v200 = int32(1114112)
	__sv1, __sv1__h = base.Simd_p_fx123(m, l0, 0xfffd48cbfffd5922, 0xfffd141ffffd315e, 0xb00000022, 0xc1f0000000e)
	v215 = (base.Simd_p_v128_any_true(__sv1, __sv1__h) ^ int32(-1)) & base.B2i32(base.Ui32(l0-int32(196608)) < base.Ui32(int32(-1506))) & (base.B2i32(base.Ui32(l0-int32(917760)) < base.Ui32(int32(-716213))) & base.B2i32(base.Ui32(l0-v200) < base.Ui32(int32(-196112)))) & base.B2i32(l0&int32(-2) != int32(178206)) & base.B2i32(base.Ui32(l0) < base.Ui32(v200))
	goto L1
L29:
	;
	v111 = v103 << (uint(int32(1)) % 32)
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16597872, 1))))
	if base.Ui32(v112) <= base.Ui32(v99) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v153 = int32(1)
	v154 = int32(0)
	v157 = v97
	goto L43
L31:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16597873, 1))))
	v115 = v104 + v114
	if v99 != v112 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	v140 = v103 + int32(1)
	if v140 != int32(38) {
		v103 = v140
		v104 = v115
		goto L29
	} else {
		goto L42
	}
L35:
	;
	v118 = v104
	goto L36
L36:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(16597952))), 0, 1))))
	if l0&int32(255) != v126 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v215 = int32(0)
	goto L1
L38:
	;
	v129 = v118 + int32(1)
	if base.Ui32(v129) < base.Ui32(v115) {
		v118 = v129
		goto L36
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	goto L37
L41:
	;
	goto L34
L42:
	;
	goto L33
L43:
	;
	v159 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16598448, 1))))
	v161 = v159 & int32(255)
	if int32(0) <= v159 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v215 = v178
	goto L1
L45:
	;
	v172 = v161
	v173 = v154
	goto L47
L46:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16598449, 1))))
	v172 = v164 | v161<<(uint(int32(8))%32)&int32(32512)
	v173 = v154 + int32(1)
	goto L47
L47:
	;
	v174 = v157 - v172
	if v174 < int32(0) {
		v215 = v153
		goto L1
	} else {
		goto L48
	}
L48:
	;
	v177 = int32(1)
	v178 = v153 ^ v177
	v180 = v173 + v177
	if base.Ui32(v180) < base.Ui32(int32(419)) {
		v153 = v178
		v154 = v180
		v157 = v174
		goto L43
	} else {
		goto L49
	}
L49:
	;
	goto L44
}
func F__ZN3fmt3v126detail14digit_groupingIcEC2ENS0_10locale_refEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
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
	var v61 int32
	_ = v61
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
	var v67 int64
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int64
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int64
	_ = v116
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v151 int64
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v168 int64
	_ = v168
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
	v13, v13__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, v4, v13, v13__h)
	if l2 != 0 {
		v16 = m.G0
		v18 = v16 - int32(16)
		m.G0 = v18
		if l1 != 0 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(4))), 0, 4))) = v22
			if v22 != int32(27462352) {
				v28 = base.AtomicRmwAdd32(m, v22, int32(4), int32(1))
			} else {
			}
			v36 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v18+int32(4), int32(27462592))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				v38 = int32(m.ExcTag)
				v39 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v18
				v44 = F__ZNSt3__26localeD1Ev(m, v18+int32(4))
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
				} else {
					{
						m.ExcTag = uint32(v38)
						m.ExcVals[0] = uint64(v39)
						m.ExcPending = 1
					}
				}
				v132 = int32(m.ExcTag)
				v133 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
				if v136 < int32(0) {
					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v140 == int32(0) {
					} else {
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v144 == int32(0) {
						} else {
							v148 = F_malloc_usable_size(m, v140)
							mBase = m.M
							v151 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v148))
						}
					}
					F_dlfree(m, v140)
					mBase = m.M
				} else {
				}
				v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if v153 < int32(0) {
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v157 == int32(0) {
					} else {
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v161 == int32(0) {
						} else {
							v165 = F_malloc_usable_size(m, v157)
							mBase = m.M
							v168 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v165))
						}
					}
					F_dlfree(m, v157)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v132)
					m.ExcVals[0] = uint64(v133)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				v49 = F__ZNSt3__26localeD1Ev(m, v18+int32(4))
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					v132 = int32(m.ExcTag)
					v133 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
					if v136 < int32(0) {
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v140 == int32(0) {
						} else {
							v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v144 == int32(0) {
							} else {
								v148 = F_malloc_usable_size(m, v140)
								mBase = m.M
								v151 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v148))
							}
						}
						F_dlfree(m, v140)
						mBase = m.M
					} else {
					}
					v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
					if v153 < int32(0) {
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v157 == int32(0) {
						} else {
							v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v161 == int32(0) {
							} else {
								v165 = F_malloc_usable_size(m, v157)
								mBase = m.M
								v168 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v165))
							}
						}
						F_dlfree(m, v157)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v132)
						m.ExcVals[0] = uint64(v133)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 4)))
					m.T0[v54].(func(*base.Module, int32, int32))(m, v18+int32(4), v36)
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						v132 = int32(m.ExcTag)
						v133 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
						if v136 < int32(0) {
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v140 == int32(0) {
							} else {
								v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v144 == int32(0) {
								} else {
									v148 = F_malloc_usable_size(m, v140)
									mBase = m.M
									v151 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v148))
								}
							}
							F_dlfree(m, v140)
							mBase = m.M
						} else {
						}
						v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
						if v153 < int32(0) {
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v157 == int32(0) {
							} else {
								v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v161 == int32(0) {
								} else {
									v165 = F_malloc_usable_size(m, v157)
									mBase = m.M
									v168 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v165))
								}
							}
							F_dlfree(m, v157)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v132)
							m.ExcVals[0] = uint64(v133)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
						v58 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 15, 1))))
						if v58 < int32(0) {
							v61 = v57
						} else {
							v61 = v58
						}
						if v61 != 0 {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 4)))
							v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, v36)
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								v66 = int32(m.ExcTag)
								v67 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v18
								v70 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 15, 1))))
								if v70 < int32(0) {
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
									if v74 == int32(0) {
									} else {
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v78 == int32(0) {
										} else {
											v82 = F_malloc_usable_size(m, v74)
											mBase = m.M
											v85 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v82))
										}
									}
									F_dlfree(m, v74)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v66)
									m.ExcVals[0] = uint64(v67)
									m.ExcPending = 1
								}
								v132 = int32(m.ExcTag)
								v133 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
								if v136 < int32(0) {
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									if v140 == int32(0) {
									} else {
										v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v144 == int32(0) {
										} else {
											v148 = F_malloc_usable_size(m, v140)
											mBase = m.M
											v151 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v148))
										}
									}
									F_dlfree(m, v140)
									mBase = m.M
								} else {
								}
								v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
								if v153 < int32(0) {
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									if v157 == int32(0) {
									} else {
										v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v161 == int32(0) {
										} else {
											v165 = F_malloc_usable_size(m, v157)
											mBase = m.M
											v168 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v165))
										}
									}
									F_dlfree(m, v157)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v132)
									m.ExcVals[0] = uint64(v133)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								v88 = v64
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v89
								v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v91
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v88)
								m.G0 = v18 + int32(16)
								v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))))
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
								v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
								if v101 < int32(0) {
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									if v105 == int32(0) {
									} else {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v109 == int32(0) {
										} else {
											v113 = F_malloc_usable_size(m, v105)
											mBase = m.M
											v116 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v113))
										}
									}
									F_dlfree(m, v105)
									mBase = m.M
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v98
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v99
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v100
								if v97 == int32(0) {
									m.G0 = v9 + int32(16)
									return l0
								} else {
									v126 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6assignEmc(m, l0+int32(12), int32(1), v97)
									mBase = m.M
									v127 = m.ExcPending
									if v127 != 0 {
										v132 = int32(m.ExcTag)
										v133 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
										if v136 < int32(0) {
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											if v140 == int32(0) {
											} else {
												v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v144 == int32(0) {
												} else {
													v148 = F_malloc_usable_size(m, v140)
													mBase = m.M
													v151 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v148))
												}
											}
											F_dlfree(m, v140)
											mBase = m.M
										} else {
										}
										v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
										if v153 < int32(0) {
											v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											if v157 == int32(0) {
											} else {
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v161 == int32(0) {
												} else {
													v165 = F_malloc_usable_size(m, v157)
													mBase = m.M
													v168 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v165))
												}
											}
											F_dlfree(m, v157)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v132)
											m.ExcVals[0] = uint64(v133)
											m.ExcPending = 1
										}
										return int32(0)
									} else {
										m.G0 = v9 + int32(16)
										return l0
									}
								}
							}
						} else {
							v88 = v4
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v89
							v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v91
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v88)
							m.G0 = v18 + int32(16)
							v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))))
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
							v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
							if v101 < int32(0) {
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v105 == int32(0) {
								} else {
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v109 == int32(0) {
									} else {
										v113 = F_malloc_usable_size(m, v105)
										mBase = m.M
										v116 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v113))
									}
								}
								F_dlfree(m, v105)
								mBase = m.M
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v98
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v99
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v100
							if v97 == int32(0) {
								m.G0 = v9 + int32(16)
								return l0
							} else {
								v126 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6assignEmc(m, l0+int32(12), int32(1), v97)
								mBase = m.M
								v127 = m.ExcPending
								if v127 != 0 {
									v132 = int32(m.ExcTag)
									v133 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
									if v136 < int32(0) {
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										if v140 == int32(0) {
										} else {
											v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v144 == int32(0) {
											} else {
												v148 = F_malloc_usable_size(m, v140)
												mBase = m.M
												v151 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v148))
											}
										}
										F_dlfree(m, v140)
										mBase = m.M
									} else {
									}
									v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
									if v153 < int32(0) {
										v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										if v157 == int32(0) {
										} else {
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v161 == int32(0) {
											} else {
												v165 = F_malloc_usable_size(m, v157)
												mBase = m.M
												v168 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v165))
											}
										}
										F_dlfree(m, v157)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v132)
										m.ExcVals[0] = uint64(v133)
										m.ExcPending = 1
									}
									return int32(0)
								} else {
									m.G0 = v9 + int32(16)
									return l0
								}
							}
						}
					}
				}
			}
		} else {
			v31 = F__ZNSt3__26localeC2Ev(m, v18+int32(4))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				v132 = int32(m.ExcTag)
				v133 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
				if v136 < int32(0) {
					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v140 == int32(0) {
					} else {
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v144 == int32(0) {
						} else {
							v148 = F_malloc_usable_size(m, v140)
							mBase = m.M
							v151 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v148))
						}
					}
					F_dlfree(m, v140)
					mBase = m.M
				} else {
				}
				v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if v153 < int32(0) {
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v157 == int32(0) {
					} else {
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v161 == int32(0) {
						} else {
							v165 = F_malloc_usable_size(m, v157)
							mBase = m.M
							v168 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v165))
						}
					}
					F_dlfree(m, v157)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v132)
					m.ExcVals[0] = uint64(v133)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				v36 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v18+int32(4), int32(27462592))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					v38 = int32(m.ExcTag)
					v39 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v18
					v44 = F__ZNSt3__26localeD1Ev(m, v18+int32(4))
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
					} else {
						{
							m.ExcTag = uint32(v38)
							m.ExcVals[0] = uint64(v39)
							m.ExcPending = 1
						}
					}
					v132 = int32(m.ExcTag)
					v133 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
					if v136 < int32(0) {
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v140 == int32(0) {
						} else {
							v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v144 == int32(0) {
							} else {
								v148 = F_malloc_usable_size(m, v140)
								mBase = m.M
								v151 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v148))
							}
						}
						F_dlfree(m, v140)
						mBase = m.M
					} else {
					}
					v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
					if v153 < int32(0) {
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v157 == int32(0) {
						} else {
							v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v161 == int32(0) {
							} else {
								v165 = F_malloc_usable_size(m, v157)
								mBase = m.M
								v168 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v165))
							}
						}
						F_dlfree(m, v157)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v132)
						m.ExcVals[0] = uint64(v133)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					v49 = F__ZNSt3__26localeD1Ev(m, v18+int32(4))
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						v132 = int32(m.ExcTag)
						v133 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
						if v136 < int32(0) {
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v140 == int32(0) {
							} else {
								v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v144 == int32(0) {
								} else {
									v148 = F_malloc_usable_size(m, v140)
									mBase = m.M
									v151 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v148))
								}
							}
							F_dlfree(m, v140)
							mBase = m.M
						} else {
						}
						v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
						if v153 < int32(0) {
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v157 == int32(0) {
							} else {
								v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v161 == int32(0) {
								} else {
									v165 = F_malloc_usable_size(m, v157)
									mBase = m.M
									v168 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v165))
								}
							}
							F_dlfree(m, v157)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v132)
							m.ExcVals[0] = uint64(v133)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 4)))
						m.T0[v54].(func(*base.Module, int32, int32))(m, v18+int32(4), v36)
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
							v132 = int32(m.ExcTag)
							v133 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
							if v136 < int32(0) {
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if v140 == int32(0) {
								} else {
									v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v144 == int32(0) {
									} else {
										v148 = F_malloc_usable_size(m, v140)
										mBase = m.M
										v151 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v148))
									}
								}
								F_dlfree(m, v140)
								mBase = m.M
							} else {
							}
							v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
							if v153 < int32(0) {
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v157 == int32(0) {
								} else {
									v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v161 == int32(0) {
									} else {
										v165 = F_malloc_usable_size(m, v157)
										mBase = m.M
										v168 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v165))
									}
								}
								F_dlfree(m, v157)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v132)
								m.ExcVals[0] = uint64(v133)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
							v58 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 15, 1))))
							if v58 < int32(0) {
								v61 = v57
							} else {
								v61 = v58
							}
							if v61 != 0 {
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 4)))
								v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, v36)
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									v66 = int32(m.ExcTag)
									v67 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v18
									v70 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 15, 1))))
									if v70 < int32(0) {
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
										if v74 == int32(0) {
										} else {
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v78 == int32(0) {
											} else {
												v82 = F_malloc_usable_size(m, v74)
												mBase = m.M
												v85 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v82))
											}
										}
										F_dlfree(m, v74)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v66)
										m.ExcVals[0] = uint64(v67)
										m.ExcPending = 1
									}
									v132 = int32(m.ExcTag)
									v133 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
									if v136 < int32(0) {
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										if v140 == int32(0) {
										} else {
											v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v144 == int32(0) {
											} else {
												v148 = F_malloc_usable_size(m, v140)
												mBase = m.M
												v151 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v148))
											}
										}
										F_dlfree(m, v140)
										mBase = m.M
									} else {
									}
									v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
									if v153 < int32(0) {
										v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										if v157 == int32(0) {
										} else {
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v161 == int32(0) {
											} else {
												v165 = F_malloc_usable_size(m, v157)
												mBase = m.M
												v168 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v165))
											}
										}
										F_dlfree(m, v157)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v132)
										m.ExcVals[0] = uint64(v133)
										m.ExcPending = 1
									}
									return int32(0)
								} else {
									v88 = v64
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v89
									v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v91
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v88)
									m.G0 = v18 + int32(16)
									v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))))
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
									v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
									if v101 < int32(0) {
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										if v105 == int32(0) {
										} else {
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v109 == int32(0) {
											} else {
												v113 = F_malloc_usable_size(m, v105)
												mBase = m.M
												v116 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v113))
											}
										}
										F_dlfree(m, v105)
										mBase = m.M
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v98
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v99
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v100
									if v97 == int32(0) {
										m.G0 = v9 + int32(16)
										return l0
									} else {
										v126 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6assignEmc(m, l0+int32(12), int32(1), v97)
										mBase = m.M
										v127 = m.ExcPending
										if v127 != 0 {
											v132 = int32(m.ExcTag)
											v133 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
											if v136 < int32(0) {
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
												if v140 == int32(0) {
												} else {
													v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v144 == int32(0) {
													} else {
														v148 = F_malloc_usable_size(m, v140)
														mBase = m.M
														v151 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v148))
													}
												}
												F_dlfree(m, v140)
												mBase = m.M
											} else {
											}
											v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
											if v153 < int32(0) {
												v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												if v157 == int32(0) {
												} else {
													v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v161 == int32(0) {
													} else {
														v165 = F_malloc_usable_size(m, v157)
														mBase = m.M
														v168 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v165))
													}
												}
												F_dlfree(m, v157)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v132)
												m.ExcVals[0] = uint64(v133)
												m.ExcPending = 1
											}
											return int32(0)
										} else {
											m.G0 = v9 + int32(16)
											return l0
										}
									}
								}
							} else {
								v88 = v4
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v89
								v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v91
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v88)
								m.G0 = v18 + int32(16)
								v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))))
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
								v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
								if v101 < int32(0) {
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									if v105 == int32(0) {
									} else {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v109 == int32(0) {
										} else {
											v113 = F_malloc_usable_size(m, v105)
											mBase = m.M
											v116 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v113))
										}
									}
									F_dlfree(m, v105)
									mBase = m.M
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v98
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v99
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v100
								if v97 == int32(0) {
									m.G0 = v9 + int32(16)
									return l0
								} else {
									v126 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6assignEmc(m, l0+int32(12), int32(1), v97)
									mBase = m.M
									v127 = m.ExcPending
									if v127 != 0 {
										v132 = int32(m.ExcTag)
										v133 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
										if v136 < int32(0) {
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											if v140 == int32(0) {
											} else {
												v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v144 == int32(0) {
												} else {
													v148 = F_malloc_usable_size(m, v140)
													mBase = m.M
													v151 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v148))
												}
											}
											F_dlfree(m, v140)
											mBase = m.M
										} else {
										}
										v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
										if v153 < int32(0) {
											v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											if v157 == int32(0) {
											} else {
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v161 == int32(0) {
												} else {
													v165 = F_malloc_usable_size(m, v157)
													mBase = m.M
													v168 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v165))
												}
											}
											F_dlfree(m, v157)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v132)
											m.ExcVals[0] = uint64(v133)
											m.ExcPending = 1
										}
										return int32(0)
									} else {
										m.G0 = v9 + int32(16)
										return l0
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		m.G0 = v9 + int32(16)
		return l0
	}
}
func F__ZN3fmt3v126detail15write_codepointILm2EcNS0_14basic_appenderIcEEEET1_S5_cj(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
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
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v13 = v11 + int32(1)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v14) < base.Ui32(v13) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v16].(func(*base.Module, int32, int32))(m, l0, v13)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v24 = v11
	v25 = v13
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v29 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v24)), 0, 1))) = uint8(v29)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v33 = v31 + int32(1)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v34) < base.Ui32(v33) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return int32(0)
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v24 = v21
	v25 = v21 + int32(1)
	goto L3
L6:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v36].(func(*base.Module, int32, int32))(m, l0, v33)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	v42 = v31
	v43 = v33
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v47 = int32(120)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v42)), 0, 1))) = uint8(v47)
	v49 = int32(12336)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 2))) = uint16(v49)
	v56 = l1
	v57 = v9 + int32(14) | int32(1)
	goto L10
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v42 = v39
	v43 = v39 + int32(1)
	goto L8
L10:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56&int32(15))), 8609820, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v63)
	v68 = int32(base.Ui32(v56) >> (uint(int32(4)) % 32))
	if v68 != 0 {
		v56 = v68
		v57 = v57 - int32(1)
		goto L10
	} else {
		goto L12
	}
L11:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v73 = v69
	v74 = int32(0)
	goto L13
L12:
	;
	goto L11
L13:
	;
	v78 = int32(2) - v74
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v79-v73) < base.Ui32(v78) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	m.G0 = v9 + int32(16)
	return l0
L15:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v83].(func(*base.Module, int32, int32))(m, l0, v78+v73)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L4
	} else {
		goto L18
	}
L16:
	;
	v91 = v78
	v92 = v73
	goto L17
L17:
	;
	if v91 != 0 {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v88 = v86 - v87
	if base.Ui32(v78) < base.Ui32(v88) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v90 = v78
	goto L21
L20:
	;
	v90 = v88
	goto L21
L21:
	;
	v91 = v90
	v92 = v87
	goto L17
L22:
	;
	if v91 != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v101 = v92
	goto L24
L24:
	;
	v102 = v91 + v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v102
	v104 = v91 + v74
	if v104 != int32(2) {
		v73 = v102
		v74 = v104
		goto L13
	} else {
		goto L28
	}
L25:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	base.MemoryCopy(m, v94+v92, v9+int32(14)+v74, v91)
	goto L27
L26:
	;
	goto L27
L27:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v101 = v100
	goto L24
L28:
	;
	goto L14
}
func F__ZN3fmt3v126detail9write_intINS0_14basic_appenderIcEEocEET_S5_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EE(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v54 int64
	_ = v54
	var v61 int64
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v82 int64
	_ = v82
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v105 int64
	_ = v105
	var v112 int64
	_ = v112
	var v113 int64
	_ = v113
	var v114 int64
	_ = v114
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
	var v125 int64
	_ = v125
	var v129 int64
	_ = v129
	var v130 int64
	_ = v130
	var v147 int64
	_ = v147
	var v148 int64
	_ = v148
	var v152 int64
	_ = v152
	var v157 int64
	_ = v157
	var v158 int64
	_ = v158
	var v162 int64
	_ = v162
	var v164 int64
	_ = v164
	var v182 int64
	_ = v182
	var v183 int64
	_ = v183
	var v187 int64
	_ = v187
	var v189 int64
	_ = v189
	var v192 int64
	_ = v192
	var v199 int64
	_ = v199
	var v200 int64
	_ = v200
	var v201 int64
	_ = v201
	var v202 int64
	_ = v202
	var v203 int64
	_ = v203
	var v206 int64
	_ = v206
	var v207 int64
	_ = v207
	var v210 int64
	_ = v210
	var v212 int64
	_ = v212
	var v216 int64
	_ = v216
	var v217 int64
	_ = v217
	var v234 int64
	_ = v234
	var v235 int64
	_ = v235
	var v239 int64
	_ = v239
	var v244 int64
	_ = v244
	var v245 int64
	_ = v245
	var v249 int64
	_ = v249
	var v251 int64
	_ = v251
	var v269 int64
	_ = v269
	var v270 int64
	_ = v270
	var v274 int64
	_ = v274
	var v278 int64
	_ = v278
	var v279 int64
	_ = v279
	var v284 int64
	_ = v284
	var v300 int64
	_ = v300
	var v304 int64
	_ = v304
	var v307 int32
	_ = v307
	var v310 int64
	_ = v310
	var v311 int64
	_ = v311
	var v320 int32
	_ = v320
	var v321 int64
	_ = v321
	var v322 int64
	_ = v322
	var v323 int32
	_ = v323
	var v335 int32
	_ = v335
	var v346 int32
	_ = v346
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v370 int32
	_ = v370
	var v374 int64
	_ = v374
	var v376 int64
	_ = v376
	var v382 int32
	_ = v382
	var v385 int64
	_ = v385
	var v387 int64
	_ = v387
	var v389 int64
	_ = v389
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v423 int32
	_ = v423
	var v426 int64
	_ = v426
	var v427 int64
	_ = v427
	var v431 int32
	_ = v431
	var v446 int32
	_ = v446
	var v452 int64
	_ = v452
	var v454 int64
	_ = v454
	var v456 int64
	_ = v456
	var v467 int32
	_ = v467
	var v471 int64
	_ = v471
	var v473 int64
	_ = v473
	var v479 int32
	_ = v479
	var v482 int64
	_ = v482
	var v484 int64
	_ = v484
	var v486 int64
	_ = v486
	var v491 int32
	_ = v491
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v535 int64
	_ = v535
	var v536 int64
	_ = v536
	var v540 int32
	_ = v540
	var v555 int32
	_ = v555
	var v561 int64
	_ = v561
	var v563 int64
	_ = v563
	var v565 int64
	_ = v565
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v592 int32
	_ = v592
	var v596 int64
	_ = v596
	var v598 int64
	_ = v598
	var v604 int32
	_ = v604
	var v607 int64
	_ = v607
	var v609 int64
	_ = v609
	var v611 int64
	_ = v611
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v643 int64
	_ = v643
	var v644 int64
	_ = v644
	var v648 int32
	_ = v648
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v669 int64
	_ = v669
	var v671 int64
	_ = v671
	var v673 int64
	_ = v673
	var v684 int32
	_ = v684
	var v688 int32
	_ = v688
	var v694 int32
	_ = v694
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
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
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v764 int32
	_ = v764
	var v780 int32
	_ = v780
	var v783 int32
	_ = v783
	var v787 int32
	_ = v787
	var v805 int32
	_ = v805
	var v806 int64
	_ = v806
	var v809 int32
	_ = v809
	var v814 int32
	_ = v814
	var v818 int32
	_ = v818
	var v821 int64
	_ = v821
	var v841 int32
	_ = v841
	var v846 int32
	_ = v846
	var v850 int32
	_ = v850
	var v853 int64
	_ = v853
	v2 = l1
	v18 = m.G0
	v20 = v18 - int32(560)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 556, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4))) = int32(7456)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 8))) = int64(2147483648000)
	v28 = v20 + int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v28
	goto L2
L1:
	;
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
	if v28 != v841 {
		goto L205
	} else {
		goto L206
	}
L2:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v32 = v30 & int32(7)
	switch v32 - int32(4) {
	case 0:
		goto L9
	case 1:
		goto L8
	case 2:
		goto L7
	case 3:
		goto L6
	default:
		goto L10
	}
L3:
	;
	goto L1
L4:
	;
	v805 = int32(m.ExcTag)
	v806 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
	if v28 != v809 {
		goto L197
	} else {
		goto L198
	}
L5:
	;
	v702 = int32(0)
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
	v704 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 23, 1))))
	if v704 < v702 {
		goto L178
	} else {
		goto L179
	}
L6:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 25, 1))) = uint8(v2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 1))) = uint8(base.B2i32(v32 == int32(1)))
	F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_(m, l0, l4, v20+int32(24))
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L4
	} else {
		goto L176
	}
L7:
	;
	if v30&int32(8192) != 0 {
		goto L145
	} else {
		goto L146
	}
L8:
	;
	v467 = int32(-1)
	v471 = l2
	v473 = v2
	goto L116
L9:
	;
	if v30&int32(8192) != 0 {
		goto L82
	} else {
		goto L83
	}
L10:
	;
	if base.B2i32(l2 == int64(0))&base.B2i32(base.Ui64(v2) < base.Ui64(int64(10))) != 0 {
		v335 = int32(1)
		goto L11
	} else {
		goto L12
	}
L11:
	;
	F__ZN3fmt3v126detail14format_decimalIcoNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, v20+int32(36), v2, l2, v335)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L4
	} else {
		goto L81
	}
L12:
	;
	v51 = int32(4)
	v52 = v2
	v54 = l2
	goto L13
L13:
	;
	v61 = int64(0)
	v62 = base.B2i32(v54 != v61)
	v64 = base.B2i32(v54 == v61)
	if v54 == v61 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v335 = v320 - int32(3)
	goto L11
L15:
	;
	v65 = base.B2i32(base.Ui64(int64(99)) < base.Ui64(v52))
	goto L17
L16:
	;
	v65 = v62
	goto L17
L17:
	;
	if v65 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v335 = v51 - int32(2)
	goto L11
L19:
	;
	goto L20
L20:
	;
	if v54 == v61 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v72 = base.B2i32(base.Ui64(int64(999)) < base.Ui64(v52))
	goto L23
L22:
	;
	v72 = v62
	goto L23
L23:
	;
	if v72 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v335 = v51 - int32(1)
	goto L11
L25:
	;
	goto L26
L26:
	;
	if v54 == v61 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v80 = base.B2i32(base.Ui64(v52) < base.Ui64(int64(10000)))
	goto L29
L28:
	;
	v80 = int32(0)
	goto L29
L29:
	;
	if v80 != 0 {
		v335 = v51
		goto L11
	} else {
		goto L30
	}
L30:
	;
	goto L31
L31:
	;
	v81 = int64(10000)
	v82 = int64(0)
	v91 = m.G0
	v92 = int32(16)
	v93 = v91 - v92
	m.G0 = v93
	v95 = m.G0
	v97 = v95 - v92
	m.G0 = v97
	if v54 == v82 {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	v320 = v51 + int32(4)
	v321 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8)))
	v322 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8)))
	if v54 == v61 {
		goto L77
	} else {
		goto L78
	}
L34:
	;
	goto L32
L35:
	;
	v103 = base.B2i32(base.Ui64(v81) <= base.Ui64(v52))
	goto L37
L36:
	;
	v103 = int32(1)
	goto L37
L37:
	;
	if v103 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	if base.Ui64(v54) < base.Ui64(v81) {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	v300 = v82
	v304 = v82
	goto L40
L40:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 8))) = v304
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 8))) = v300
	v307 = int32(16)
	m.G0 = v97 + v307
	v310 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 8)))
	v311 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v311
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = v310
	m.G0 = v93 + v307
	goto L34
L41:
	;
	v300 = v284
	v304 = v278 + v279<<(uint(int64(32))%64)
	goto L40
L42:
	;
	v105 = base.I64_clz(v81)
	v112 = v54<<(uint(v105)%64) | int64(base.Ui64(int64(base.Ui64(v52)>>(uint(int64(1))%64)))>>(uint(v105^int64(-1))%64))
	v113 = v81 << (uint(v105) % 64)
	v114 = int64(32)
	v115 = int64(base.Ui64(v113) >> (uint(v114) % 64))
	v116 = base.I64_div_u_s(v112, v115)
	v119 = v52 << (uint(v105) % 64)
	v120 = int64(4294967295)
	v123 = int64(base.Ui64(v119) >> (uint(v114) % 64))
	v125 = v113 & v120
	v129 = v112 - v116*v115
	v130 = v116
	goto L45
L43:
	;
	goto L44
L44:
	;
	v189 = base.I64_div_u_s(v54, v81)
	v192 = base.I64_clz(v81)
	v199 = (v54-v189*v81)<<(uint(v192)%64) | int64(base.Ui64(int64(base.Ui64(v52)>>(uint(int64(1))%64)))>>(uint(v192^int64(-1))%64))
	v200 = v81 << (uint(v192) % 64)
	v201 = int64(32)
	v202 = int64(base.Ui64(v200) >> (uint(v201) % 64))
	v203 = base.I64_div_u_s(v199, v202)
	v206 = v52 << (uint(v192) % 64)
	v207 = int64(4294967295)
	v210 = int64(base.Ui64(v206) >> (uint(v201) % 64))
	v212 = v200 & v207
	v216 = v199 - v203*v202
	v217 = v203
	goto L61
L45:
	;
	if base.Ui64(v130) <= base.Ui64(int64(4294967295)) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v157 = v123 | v112<<(uint(int64(32))%64) - v152*v113
	v158 = base.I64_div_u_s(v157, v115)
	v162 = v157 - v158*v115
	v164 = v158
	goto L53
L47:
	;
	goto L46
L48:
	;
	if base.Ui64(v130*v125) <= base.Ui64(v129<<(uint(int64(32))%64)|v123) {
		v152 = v130
		goto L47
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v147 = v130 - int64(1)
	v148 = v115 + v129
	if base.Ui64(v148) < base.Ui64(int64(4294967296)) {
		v129 = v148
		v130 = v147
		goto L45
	} else {
		goto L52
	}
L51:
	;
	goto L50
L52:
	;
	v152 = v147
	goto L47
L53:
	;
	if base.Ui64(v164) <= base.Ui64(int64(4294967295)) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v278 = v187
	v279 = v152
	v284 = int64(0)
	goto L41
L55:
	;
	goto L54
L56:
	;
	if base.Ui64(v164*v125) <= base.Ui64(v162<<(uint(int64(32))%64)|v119&v120) {
		v187 = v164
		goto L55
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v182 = v164 - int64(1)
	v183 = v162 + v115
	if base.Ui64(v183) < base.Ui64(int64(4294967296)) {
		v162 = v183
		v164 = v182
		goto L53
	} else {
		goto L60
	}
L59:
	;
	goto L58
L60:
	;
	v187 = v182
	goto L55
L61:
	;
	if base.Ui64(v217) <= base.Ui64(int64(4294967295)) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	v244 = v199<<(uint(int64(32))%64) | v210 - v239*v200
	v245 = base.I64_div_u_s(v244, v202)
	v249 = v244 - v245*v202
	v251 = v245
	goto L69
L63:
	;
	goto L62
L64:
	;
	if base.Ui64(v217*v212) <= base.Ui64(v216<<(uint(int64(32))%64)|v210) {
		v239 = v217
		goto L63
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v234 = v217 - int64(1)
	v235 = v202 + v216
	if base.Ui64(v235) < base.Ui64(int64(4294967296)) {
		v216 = v235
		v217 = v234
		goto L61
	} else {
		goto L68
	}
L67:
	;
	goto L66
L68:
	;
	v239 = v234
	goto L63
L69:
	;
	if base.Ui64(v251) <= base.Ui64(int64(4294967295)) {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	v278 = v274
	v279 = v239
	v284 = v189
	goto L41
L71:
	;
	goto L70
L72:
	;
	if base.Ui64(v251*v212) <= base.Ui64(v249<<(uint(int64(32))%64)|v206&v207) {
		v274 = v251
		goto L71
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v269 = v251 - int64(1)
	v270 = v249 + v202
	if base.Ui64(v270) < base.Ui64(int64(4294967296)) {
		v249 = v270
		v251 = v269
		goto L69
	} else {
		goto L76
	}
L75:
	;
	goto L74
L76:
	;
	v274 = v269
	goto L71
L77:
	;
	v323 = base.B2i32(base.Ui64(int64(99999)) < base.Ui64(v52))
	goto L79
L78:
	;
	v323 = v62
	goto L79
L79:
	;
	if v323 != 0 {
		v51 = v320
		v52 = v322
		v54 = v321
		goto L13
	} else {
		goto L80
	}
L80:
	;
	goto L14
L81:
	;
	v688 = l3
	v694 = v335
	goto L5
L82:
	;
	if v30&int32(4096) != 0 {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	v361 = l3
	goto L84
L84:
	;
	v370 = int32(-1)
	v374 = l2
	v376 = v2
	goto L91
L85:
	;
	v353 = int32(22576)
	goto L87
L86:
	;
	v353 = int32(30768)
	goto L87
L87:
	;
	if l3 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v356 = v353 << (uint(int32(8)) % 32)
	goto L90
L89:
	;
	v356 = v353
	goto L90
L90:
	;
	v359 = v356 | l3 + int32(33554432)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 556, 4))) = v359
	v361 = v359
	goto L84
L91:
	;
	v382 = v370 + int32(1)
	v385 = int64(4)
	v387 = v374<<(uint(int64(60))%64) | int64(base.Ui64(v376)>>(uint(v385)%64))
	v389 = int64(base.Ui64(v374) >> (uint(v385) % 64))
	if v387|v389 != int64(0) {
		v370 = v382
		v374 = v389
		v376 = v387
		goto L91
	} else {
		goto L93
	}
L92:
	;
	v394 = v370 + int32(2)
	if base.Ui32(int32(500)) <= base.Ui32(v382) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L92
L94:
	;
	v397 = int32(750)
	if base.Ui32(v394) <= base.Ui32(v397) {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	v416 = v28
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v394
	if v30&int32(4096) != 0 {
		goto L110
	} else {
		goto L111
	}
L97:
	;
	v400 = v397
	goto L99
L98:
	;
	v400 = v394
	goto L99
L99:
	;
	v401 = F___wrap_malloc(m, v400)
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L4
	} else {
		goto L100
	}
L100:
	;
	if v401 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	goto L104
L102:
	;
	goto L103
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v400
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v401
	v416 = v401
	goto L96
L104:
	;
	v406 = F___cxa_allocate_exception(m, int32(4))
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4))) = int32(8959772)
	goto L108
L106:
	;
	goto L4
L107:
	;
	goto L105
L108:
	;
	F___cxa_throw(m, v406, int32(8959940), int32(53))
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L4
	} else {
		goto L109
	}
L109:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L110:
	;
	v423 = int32(8769798)
	goto L112
L111:
	;
	v423 = int32(8609820)
	goto L112
L112:
	;
	v426 = v2
	v427 = l2
	v431 = v382 + v416
	goto L113
L113:
	;
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423+base.I32_wrap_i64(v426)&int32(15))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))) = uint8(v446)
	v452 = int64(4)
	v454 = v427<<(uint(int64(60))%64) | int64(base.Ui64(v426)>>(uint(v452)%64))
	v456 = int64(base.Ui64(v427) >> (uint(v452) % 64))
	if v454|v456 != int64(0) {
		v426 = v454
		v427 = v456
		v431 = v431 - int32(1)
		goto L113
	} else {
		goto L115
	}
L114:
	;
	v688 = v361
	v694 = v394
	goto L5
L115:
	;
	goto L114
L116:
	;
	v479 = v467 + int32(1)
	v482 = int64(3)
	v484 = v471<<(uint(int64(61))%64) | int64(base.Ui64(v473)>>(uint(v482)%64))
	v486 = int64(base.Ui64(v471) >> (uint(v482) % 64))
	if v484|v486 != int64(0) {
		v467 = v479
		v471 = v486
		v473 = v484
		goto L116
	} else {
		goto L118
	}
L117:
	;
	v491 = v467 + int32(2)
	if v30&int32(8192) == int32(0) {
		v508 = l3
		goto L119
	} else {
		goto L120
	}
L118:
	;
	goto L117
L119:
	;
	if base.Ui32(int32(500)) <= base.Ui32(v479) {
		goto L126
	} else {
		goto L127
	}
L120:
	;
	if v2|l2 == int64(0) {
		v508 = l3
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	if v491 < v499 {
		v508 = l3
		goto L119
	} else {
		goto L122
	}
L122:
	;
	if l3 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v503 = int32(12288)
	goto L125
L124:
	;
	v503 = int32(48)
	goto L125
L125:
	;
	v506 = v503 | l3 + int32(16777216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 556, 4))) = v506
	v508 = v506
	goto L119
L126:
	;
	v511 = int32(750)
	if base.Ui32(v491) <= base.Ui32(v511) {
		goto L129
	} else {
		goto L130
	}
L127:
	;
	v530 = v28
	goto L128
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v491
	v535 = v2
	v536 = l2
	v540 = v479 + v530
	goto L142
L129:
	;
	v514 = v511
	goto L131
L130:
	;
	v514 = v491
	goto L131
L131:
	;
	v515 = F___wrap_malloc(m, v514)
	mBase = m.M
	v516 = m.ExcPending
	if v516 != 0 {
		goto L4
	} else {
		goto L132
	}
L132:
	;
	if v515 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	goto L136
L134:
	;
	goto L135
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v514
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v515
	v530 = v515
	goto L128
L136:
	;
	v520 = F___cxa_allocate_exception(m, int32(4))
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4))) = int32(8959772)
	goto L140
L138:
	;
	goto L4
L139:
	;
	goto L137
L140:
	;
	F___cxa_throw(m, v520, int32(8959940), int32(53))
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L4
	} else {
		goto L141
	}
L141:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L142:
	;
	v555 = base.I32_wrap_i64(v535)&int32(7) | int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 1))) = uint8(v555)
	v561 = int64(3)
	v563 = v536<<(uint(int64(61))%64) | int64(base.Ui64(v535)>>(uint(v561)%64))
	v565 = int64(base.Ui64(v536) >> (uint(v561) % 64))
	if v563|v565 != int64(0) {
		v535 = v563
		v536 = v565
		v540 = v540 - int32(1)
		goto L142
	} else {
		goto L144
	}
L143:
	;
	v688 = v508
	v694 = v491
	goto L5
L144:
	;
	goto L143
L145:
	;
	if v30&int32(4096) != 0 {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	v583 = l3
	goto L147
L147:
	;
	v592 = int32(-1)
	v596 = l2
	v598 = v2
	goto L154
L148:
	;
	v575 = int32(16944)
	goto L150
L149:
	;
	v575 = int32(25136)
	goto L150
L150:
	;
	if l3 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v578 = v575 << (uint(int32(8)) % 32)
	goto L153
L152:
	;
	v578 = v575
	goto L153
L153:
	;
	v581 = v578 | l3 + int32(33554432)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 556, 4))) = v581
	v583 = v581
	goto L147
L154:
	;
	v604 = v592 + int32(1)
	v607 = int64(1)
	v609 = v596<<(uint(int64(63))%64) | int64(base.Ui64(v598)>>(uint(v607)%64))
	v611 = int64(base.Ui64(v596) >> (uint(v607) % 64))
	if v609|v611 != int64(0) {
		v592 = v604
		v596 = v611
		v598 = v609
		goto L154
	} else {
		goto L156
	}
L155:
	;
	v616 = v592 + int32(2)
	if base.Ui32(int32(500)) <= base.Ui32(v604) {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	goto L155
L157:
	;
	v619 = int32(750)
	if base.Ui32(v616) <= base.Ui32(v619) {
		goto L160
	} else {
		goto L161
	}
L158:
	;
	v638 = v28
	goto L159
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v616
	v643 = v2
	v644 = l2
	v648 = v604 + v638
	goto L173
L160:
	;
	v622 = v619
	goto L162
L161:
	;
	v622 = v616
	goto L162
L162:
	;
	v623 = F___wrap_malloc(m, v622)
	mBase = m.M
	v624 = m.ExcPending
	if v624 != 0 {
		goto L4
	} else {
		goto L163
	}
L163:
	;
	if v623 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	goto L167
L165:
	;
	goto L166
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v622
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v623
	v638 = v623
	goto L159
L167:
	;
	v628 = F___cxa_allocate_exception(m, int32(4))
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 4))) = int32(8959772)
	goto L171
L169:
	;
	goto L4
L170:
	;
	goto L168
L171:
	;
	F___cxa_throw(m, v628, int32(8959940), int32(53))
	mBase = m.M
	v635 = m.ExcPending
	if v635 != 0 {
		goto L4
	} else {
		goto L172
	}
L172:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L173:
	;
	v660 = int32(1)
	v663 = base.I32_wrap_i64(v643)&v660 | int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 0, 1))) = uint8(v663)
	v669 = int64(1)
	v671 = v644<<(uint(int64(63))%64) | int64(base.Ui64(v643)>>(uint(v669)%64))
	v673 = int64(base.Ui64(v644) >> (uint(v669) % 64))
	if v671|v673 != int64(0) {
		v643 = v671
		v644 = v673
		v648 = v648 - v660
		goto L173
	} else {
		goto L175
	}
L174:
	;
	v688 = v583
	v694 = v616
	goto L5
L175:
	;
	goto L174
L176:
	;
	goto L1
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = v20 + int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v20 + int32(556)
	v780 = int32(24)
	v783 = int32(base.Ui32(v688)>>(uint(v780)%32)) + v694 + v764
	F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEEZNS1_9write_intIS5_ycEET_S7_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EEEUlS5_E_EESD_SD_SB_mmOT2_(m, l0, l4, v783, v783, v20+v780)
	mBase = m.M
	v787 = m.ExcPending
	if v787 != 0 {
		goto L4
	} else {
		goto L196
	}
L178:
	;
	v707 = v703
	goto L180
L179:
	;
	v707 = v704
	goto L180
L180:
	;
	if v707 == int32(0) {
		v764 = v702
		goto L177
	} else {
		goto L181
	}
L181:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v711 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 11, 1))))
	v713 = base.B2i32(v711 < int32(0))
	if v711 < int32(0) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v714 = v710
	goto L184
L183:
	;
	v714 = l5
	goto L184
L184:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	if v711 < int32(0) {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v716 = v715
	goto L187
L186:
	;
	v716 = v711
	goto L187
L187:
	;
	v717 = v714 + v716
	v727 = v714
	v729 = v702
	v732 = int32(0)
	goto L188
L188:
	;
	if v727 == v717 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	v752 = v732 + base.I32_extend8_s(v750)
	if v694 <= v752 {
		v764 = v729
		goto L177
	} else {
		goto L195
	}
L191:
	;
	v739 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717-int32(1))), 0, 1))))
	v749 = v727
	v750 = v739
	goto L190
L192:
	;
	goto L193
L193:
	;
	v740 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 0, 1))))
	if base.Ui32((v740-int32(127))&int32(255)) < base.Ui32(int32(130)) {
		v764 = v729
		goto L177
	} else {
		goto L194
	}
L194:
	;
	v749 = v727 + int32(1)
	v750 = v740
	goto L190
L195:
	;
	v727 = v749
	v729 = v729 + int32(1)
	v732 = v752
	goto L188
L196:
	;
	goto L3
L197:
	;
	if v809 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L198:
	;
	goto L199
L199:
	;
	{
		m.ExcTag = uint32(v805)
		m.ExcVals[0] = uint64(v806)
		m.ExcPending = 1
	}
	goto L204
L200:
	;
	goto L199
L201:
	;
	F_dlfree(m, v809)
	mBase = m.M
	goto L200
L202:
	;
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v814 == int32(0) {
		goto L201
	} else {
		goto L203
	}
L203:
	;
	v818 = F_malloc_usable_size(m, v809)
	mBase = m.M
	v821 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v818))
	goto L201
L204:
	;
	return
L205:
	;
	if v841 == int32(0) {
		goto L209
	} else {
		goto L210
	}
L206:
	;
	goto L207
L207:
	;
	m.G0 = v20 + int32(560)
	return
L208:
	;
	goto L207
L209:
	;
	F_dlfree(m, v841)
	mBase = m.M
	goto L208
L210:
	;
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v846 == int32(0) {
		goto L209
	} else {
		goto L211
	}
L211:
	;
	v850 = F_malloc_usable_size(m, v841)
	mBase = m.M
	v853 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v850))
	goto L209
}
