package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__210__function16__policy_invokerIFvP15wait_for_commitEE11__call_implB8ne200100INS0_20__default_alloc_funcIZL24copy_data_between_tablesP3THDP5TABLESB_bjP8st_orderPySE_P10Alter_infoP15Alter_table_ctxbyE3_x24_0S4_EEEEvPKNS0_16__policy_storageES3_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 10676, 4))) = l1
	return
}
func F__ZNSt3__210__function16__policy_invokerIFvP16Master_info_fileEE11__call_implB8ne200100INS0_20__default_alloc_funcIZ10MYSQLparseP3THDE3_x24_2S4_EEEEvPKNS0_16__policy_storageES3_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1996, 4))) = v3
	return
}
func F__ZNSt3__210__function16__policy_invokerIFvP16Master_info_fileEE11__call_implB8ne200100INS0_20__default_alloc_funcIZ10MYSQLparseP3THDE3_x24_3S4_EEEEvPKNS0_16__policy_storageES3_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v4 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2005, 1))) = uint8(v4)
	goto L6
L2:
	;
	goto L3
L3:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2000, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, l1+int32(2000))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L13
	} else {
		goto L14
	}
L4:
	;
	return
L5:
	;
	goto L4
L6:
	;
	v10 = l1 + int32(2004)
	v11 = v3
	v12 = int32(511)
	goto L9
L8:
	;
	v28 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v28)
	goto L5
L9:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))) = uint8(v14)
	if v14 == int32(0) {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	v18 = int32(1)
	v19 = v10 + v18
	v23 = v12 - v18
	if v23 != 0 {
		v10 = v19
		v11 = v11 + v18
		v12 = v23
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	return
L14:
	;
	return
}
func F__ZNSt3__210__function8__policy13__large_cloneB8ne200100INS0_20__default_alloc_funcIZ10MYSQLparseP3THDE3_x24_1FvP16Master_info_fileEEEEEPvPKv(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9, v9__h uint64
	_, _ = v9, v9__h
	v4 = F__Znwm(m, int32(16))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		v8 = int32(0)
		base.Simd_p_fx0(m, l0, v4)
		return v4
	}
}
func F__ZNSt3__210__stdinbufIcE9__getcharEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v134 int32
	_ = v134
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))))
	if v15 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(32)
	return v157
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if l1 == int32(0) {
		v157 = v18
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 53, 1))))
	if v25 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v21 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(-1)
	v157 = v18
	goto L1
L6:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v30 = F_fgetc(m, v29)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v48 = int32(1)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v49 <= v48 {
		goto L19
	} else {
		goto L20
	}
L9:
	;
	return int32(0)
L10:
	;
	if v30 == int32(-1) {
		v157 = int32(-1)
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v37 = v30 & int32(255)
	if l1 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v42 = F_ungetc(m, v37, v41)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L9
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v37
	v157 = v37
	goto L1
L15:
	;
	if v42 == int32(-1) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v46 = int32(-1)
	goto L18
L17:
	;
	v46 = v37
	goto L18
L18:
	;
	v157 = v46
	goto L1
L19:
	;
	v52 = v48
	goto L21
L20:
	;
	v52 = v49
	goto L21
L21:
	;
	v56 = int32(0)
	goto L22
L22:
	;
	v64 = int32(-1)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v66 = F_fgetc(m, v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L9
	} else {
		goto L24
	}
L23:
	;
	v84 = v52
	goto L28
L24:
	;
	if v66 == int32(-1) {
		v157 = v64
		goto L1
	} else {
		goto L25
	}
L25:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(24)+v56)), 0, 1))) = uint8(v66)
	v75 = v56 + int32(1)
	if v52 != v75 {
		v56 = v75
		goto L22
	} else {
		goto L26
	}
L26:
	;
	goto L23
L27:
	;
	if l1 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L28:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v93 = v13 + int32(24)
	v96 = v93 + v84
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 16, 4)))
	v105 = m.T0[v104].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v91, v89, v93, v96, v13+int32(16), v13+int32(23), v13+int32(24), v13+int32(12))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L9
	} else {
		goto L31
	}
L29:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 23, 1))) = uint8(v123)
	goto L27
L30:
	;
	goto L29
L31:
	;
	if v105 != int32(1) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	switch v105 - int32(2) {
	case 0:
		v157 = v64
		goto L1
	case 1:
		goto L30
	default:
		goto L27
	}
L33:
	;
	goto L34
L34:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8))) = v90
	if v84 == int32(8) {
		v157 = v64
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v116 = F_fgetc(m, v115)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L9
	} else {
		goto L36
	}
L36:
	;
	if v116 == int32(-1) {
		v157 = v64
		goto L1
	} else {
		goto L37
	}
L37:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v116)
	v84 = v84 + int32(1)
	goto L28
L38:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 23, 1))))
	v157 = v152
	goto L1
L39:
	;
	v134 = v84
	goto L42
L40:
	;
	goto L41
L41:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 23, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v150
	v157 = v150
	goto L1
L42:
	;
	if v134 <= int32(0) {
		goto L38
	} else {
		goto L44
	}
L43:
	;
	v157 = v64
	goto L1
L44:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+(v13+int32(23)))), 0, 1))))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v146 = F_ungetc(m, v144, v145)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L9
	} else {
		goto L45
	}
L45:
	;
	if v146 != int32(-1) {
		v134 = v134 - int32(1)
		goto L42
	} else {
		goto L46
	}
L46:
	;
	goto L43
}
func F__ZNSt3__210__time_getC2EPKc(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v20 int32
	_ = v20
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
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = F___newlocale(m, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9
		if v9 == int32(0) {
			v20 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v7+int32(8), l1)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				v56 = l0
				v57 = int32(m.ExcTag)
				v58 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 11, 1))))
				if v61 < int32(0) {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
					if v65 == int32(0) {
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v69 == int32(0) {
						} else {
							v73 = F_malloc_usable_size(m, v65)
							mBase = m.M
							v76 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v73))
						}
					}
					F_dlfree(m, v65)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v57)
					m.ExcVals[0] = uint64(v58)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m, v7+int32(20), int32(8919790), v20)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					v56 = v20
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 11, 1))))
					if v61 < int32(0) {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
						if v65 == int32(0) {
						} else {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v69 == int32(0) {
							} else {
								v73 = F_malloc_usable_size(m, v65)
								mBase = m.M
								v76 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v73))
							}
						}
						F_dlfree(m, v65)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v57)
						m.ExcVals[0] = uint64(v58)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
					v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))))
					if v28 < int32(0) {
						v31 = v25
					} else {
						v31 = v7 + int32(20)
					}
					F__ZNSt3__221__throw_runtime_errorEPKc(m, v31)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						v34 = int32(m.ExcTag)
						v35 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v38 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))))
						if v38 < int32(0) {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
							if v42 == int32(0) {
							} else {
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v46 == int32(0) {
								} else {
									v50 = F_malloc_usable_size(m, v42)
									mBase = m.M
									v53 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v50))
								}
							}
							F_dlfree(m, v42)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v34)
							m.ExcVals[0] = uint64(v35)
							m.ExcPending = 1
						}
						v56 = v20
						v57 = int32(m.ExcTag)
						v58 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 11, 1))))
						if v61 < int32(0) {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
							if v65 == int32(0) {
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v69 == int32(0) {
								} else {
									v73 = F_malloc_usable_size(m, v65)
									mBase = m.M
									v76 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v73))
								}
							}
							F_dlfree(m, v65)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			}
		} else {
			m.G0 = v7 + int32(32)
			return l0
		}
	}
}
