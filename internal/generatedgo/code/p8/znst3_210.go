package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__210__function16__policy_invokerIF7dberr_tyN3st_4spanIKcEEEE11__call_implB8ne200100INS0_20__default_alloc_funcIZL24drop_all_orphaned_tablesvE3_x24_0S7_EEEES2_PKNS0_16__policy_storageEyOS6_(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v26 int32
	_ = v26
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
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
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
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = l1
	if v12&int32(3) == v4 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	v163 = base.B2i32(v161 == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v163)
	if v161 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L2:
	;
	v161 = int32(0)
	goto L1
L3:
	;
	v139 = v131
	v140 = v132
	goto L29
L4:
	;
	if v86 == int32(0) {
		goto L2
	} else {
		goto L20
	}
L5:
	;
	v84 = v12
	v85 = v11
	v86 = base.B2i32(v11 != v4)
	goto L4
L6:
	;
	if v11 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if v26 == int32(47) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v131 = v12
	v132 = v11
	goto L3
L9:
	;
	goto L10
L10:
	;
	v30 = int32(1)
	v31 = v11 - v30
	v32 = int32(0)
	v33 = base.B2i32(v31 != v32)
	v35 = v12 + v30
	if v35&int32(3) == v32 {
		v84 = v35
		v85 = v31
		v86 = v33
		goto L4
	} else {
		goto L11
	}
L11:
	;
	if v31 == int32(0) {
		v84 = v35
		v85 = v31
		v86 = v33
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v42 == int32(47) {
		v131 = v35
		v132 = v31
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v46 = int32(2)
	v47 = v11 - v46
	v48 = int32(0)
	v49 = base.B2i32(v47 != v48)
	v51 = v12 + v46
	if v51&int32(3) == v48 {
		v84 = v51
		v85 = v47
		v86 = v49
		goto L4
	} else {
		goto L14
	}
L14:
	;
	if v47 == int32(0) {
		v84 = v51
		v85 = v47
		v86 = v49
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	if v58 == int32(47) {
		v131 = v51
		v132 = v47
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v62 = int32(3)
	v63 = v11 - v62
	v64 = int32(0)
	v65 = base.B2i32(v63 != v64)
	v67 = v12 + v62
	if v67&v62 == v64 {
		v84 = v67
		v85 = v63
		v86 = v65
		goto L4
	} else {
		goto L17
	}
L17:
	;
	if v63 == int32(0) {
		v84 = v67
		v85 = v63
		v86 = v65
		goto L4
	} else {
		goto L18
	}
L18:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	if v74 == int32(47) {
		v131 = v67
		v132 = v63
		goto L3
	} else {
		goto L19
	}
L19:
	;
	v78 = int32(4)
	v81 = v11 - v78
	v84 = v12 + v78
	v85 = v81
	v86 = base.B2i32(v81 != int32(0))
	goto L4
L20:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v89 == int32(47) {
		v123 = v84
		v124 = v85
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if v124 == int32(0) {
		goto L2
	} else {
		goto L28
	}
L22:
	;
	if base.Ui32(v85) < base.Ui32(int32(4)) {
		v123 = v84
		v124 = v85
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v102 = v84
	v103 = v85
	goto L24
L24:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v107 = v106 ^ int32(791621423)
	v110 = int32(-2139062144)
	if (int32(16843008)-v107|v107)&v110 != v110 {
		v131 = v102
		v132 = v103
		goto L3
	} else {
		goto L26
	}
L25:
	;
	v123 = v115
	v124 = v117
	goto L21
L26:
	;
	v114 = int32(4)
	v115 = v102 + v114
	v117 = v103 - v114
	if base.Ui32(int32(3)) < base.Ui32(v117) {
		v102 = v115
		v103 = v117
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v131 = v123
	v132 = v124
	goto L3
L29:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	if int32(47) == v142 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L2
L31:
	;
	v161 = v139
	goto L1
L32:
	;
	goto L33
L33:
	;
	v144 = int32(1)
	v147 = v140 - v144
	if v147 != 0 {
		v139 = v139 + v144
		v140 = v147
		goto L29
	} else {
		goto L34
	}
L34:
	;
	goto L30
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v11
	F__Z21sql_print_informationPKcz(m, int32(8505163), v9)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v178 = v9 + int32(16)
	F__ZNSt3__212__hash_tableINS_17__hash_value_typeIybEENS_22__unordered_map_hasherIyS2_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS2_S7_S5_Lb1EEENS_9allocatorIS2_EEE25__emplace_unique_key_argsIyJRyRKbEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS2_PvEEEEbEERKT_DpOT0_(m, v9+int32(24), v176, v178, v178, v9+int32(15))
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L38
	} else {
		goto L40
	}
L38:
	;
	return int32(0)
L39:
	;
	goto L37
L40:
	;
	m.G0 = v9 + int32(32)
	return int32(0)
}
func F__ZNSt3__210__function16__policy_invokerIFRN9Info_file10PersistentEPS2_EE12__call_emptyB8ne200100EPKNS0_16__policy_storageES5_(m *base.Module, l0 int32, l1 int32) int32 {
	var v6 int32
	_ = v6
	F__ZNSt3__225__throw_bad_function_callB8ne200100Ev(m)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func F__ZNSt3__210__function16__policy_invokerIFvP16Master_info_fileEE11__call_implB8ne200100INS0_20__default_alloc_funcIZ10MYSQLparseP3THDE4_x24_11S4_EEEEvPKNS0_16__policy_storageES3_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5688, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5684, 4))) = v3
	return
}
func F__ZNSt3__210__stdinbufIcE9pbackfailEi(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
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
	var v72 int32
	_ = v72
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
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = int32(-1)
	if l1 == v10 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(32)
	return v96
L2:
	;
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))))
	if v13 != 0 {
		v96 = v10
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 53, 1))))
	if v19 != int32(1) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(base.B2i32(v14 != int32(-1)))
	v96 = v14
	goto L1
L6:
	;
	v90 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v90)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l1
	v96 = l1
	goto L1
L7:
	;
	if v18&int32(1) == int32(0) {
		goto L6
	} else {
		goto L13
	}
L8:
	;
	if v18&int32(1) == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v29 = F_ungetc(m, v27, v28)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v29 == int32(-1) {
		v96 = int32(-1)
		goto L1
	} else {
		goto L12
	}
L12:
	;
	goto L6
L13:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 19, 1))) = uint8(v39)
	v41 = int32(-1)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v47 = v8 + int32(20)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v42, v43, v8+int32(19), v47, v8+int32(12), v8+int32(24), v8+int32(32), v47)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L10
	} else {
		goto L16
	}
L14:
	;
	goto L17
L15:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v62)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v8 + int32(25)
	goto L14
L16:
	;
	switch v58 - int32(1) {
	case 0, 1:
		v96 = v41
		goto L1
	case 2:
		goto L15
	default:
		goto L14
	}
L17:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
	if base.Ui32(v72) <= base.Ui32(v8+int32(24)) {
		goto L6
	} else {
		goto L19
	}
L18:
	;
	v96 = v41
	goto L1
L19:
	;
	v77 = v72 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v77
	v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v81 = F_ungetc(m, v79, v80)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L10
	} else {
		goto L20
	}
L20:
	;
	if v81 != int32(-1) {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	goto L18
}
func F__ZNSt3__210__time_putC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int64
	_ = v54
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v10 < int32(0) {
		v13 = v9
	} else {
		v13 = l1
	}
	v14 = F___newlocale(m, v13)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v14
		if v14 == int32(0) {
			F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_(m, v7+int32(4), int32(8918113), l1)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				v29 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))))
				if v29 < int32(0) {
					v32 = v26
				} else {
					v32 = v7 + int32(4)
				}
				F__ZNSt3__221__throw_runtime_errorEPKc(m, v32)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					v35 = int32(m.ExcTag)
					v36 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v39 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))))
					if v39 < int32(0) {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
						if v43 == int32(0) {
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v47 == int32(0) {
							} else {
								v51 = F_malloc_usable_size(m, v43)
								mBase = m.M
								v54 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v51))
							}
						}
						F_dlfree(m, v43)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v35)
						m.ExcVals[0] = uint64(v36)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		} else {
			m.G0 = v7 + int32(16)
			return l0
		}
	}
}
