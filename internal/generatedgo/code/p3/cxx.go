package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___cxx_global_array_dtor_10(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v2 = int32(27619264)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619268, 0, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v2, v5)
		mBase = m.M
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
		F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v2, v7)
		mBase = m.M
		F___wrap_free(m, v4)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_5(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int64
	_ = v16
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569536, 0, 4)))
	if v3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569540, 0, 4))) = v3
		if v3 == int32(0) {
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v9 == int32(0) {
			} else {
				v13 = F_malloc_usable_size(m, v3)
				mBase = m.M
				v16 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v13))
			}
		}
		F_dlfree(m, v3)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e15_2(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569816, 0, 4))) = int32(16858200)
	v6 = F__ZNSt3__218condition_variableD2Ev(m, int32(27569856))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v9 = F__ZNSt3__25mutexD2Ev(m, int32(27569832))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			return
		}
	}
}
func F___cxx_global_array_dtor_x2e17(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618804, 0, 4)))
	if v5 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618808, 0, 4)))
		if v5 != v7 {
			v11 = v7 - int32(24)
			for {
				v16 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(23))), 0, 1))))
				if v16 < int32(0) {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(20))), 0, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(12))), 0, 4)))
					if v24 == int32(0) {
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v28 == int32(0) {
						} else {
							v32 = F_malloc_usable_size(m, v24)
							mBase = m.M
							v35 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v32))
						}
					}
					F_dlfree(m, v24)
					mBase = m.M
				} else {
				}
				v39 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(11))), 0, 1))))
				if v39 < int32(0) {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
					if v45 == int32(0) {
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v49 == int32(0) {
						} else {
							v53 = F_malloc_usable_size(m, v45)
							mBase = m.M
							v56 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v53))
						}
					}
					F_dlfree(m, v45)
					mBase = m.M
				} else {
				}
				if v5 != v11-int32(4) {
					v11 = v11 - int32(28)
					continue
				} else {
					break
				}
				break
			}
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618804, 0, 4)))
			v65 = v64
		} else {
			v65 = v5
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618808, 0, 4))) = v5
		v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618812, 0, 4)))
		if v65 == int32(0) {
		} else {
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v75 == int32(0) {
			} else {
				v79 = F_malloc_usable_size(m, v65)
				mBase = m.M
				v82 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v79))
			}
		}
		F_dlfree(m, v65)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e31_3(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475212, 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475208, 0, 4)))
	if v6 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v4
	} else {
	}
	if v4 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475208, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v9
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e33_1(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475228, 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475224, 0, 4)))
	if v6 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v4
	} else {
	}
	if v4 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475224, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v9
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e37(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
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
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	v2 = int32(0)
	v4 = m.G0
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27470988, 0, 1))))
	if v6 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v10 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27470988, 0, 1))) = uint8(v10)
	goto L3
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470936, 0, 4)))
	if v13 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27470988, 0, 1))))
	if v62 == int32(0) {
		goto L1
	} else {
		goto L26
	}
L5:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L24
	} else {
		goto L25
	}
L6:
	;
	v14 = v2
	goto L9
L7:
	;
	goto L8
L8:
	;
	F_my_hash_reset(m, int32(27470924))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L5
	} else {
		goto L17
	}
L9:
	;
	v16 = int32(27470924)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470924, 12, 4)))
	if base.Ui32(v14) < base.Ui32(v18) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L8
L11:
	;
	F_my_hash_free(m, v25+int32(4))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L15
	}
L12:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470924, 20, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v14*int32(12))), 8, 4)))
	v25 = v24
	goto L14
L13:
	;
	v25 = int32(0)
	goto L14
L14:
	;
	goto L11
L15:
	;
	v31 = v14 + int32(1)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470936, 0, 4)))
	if base.Ui32(v31) < base.Ui32(v33) {
		v14 = v31
		goto L9
	} else {
		goto L16
	}
L16:
	;
	goto L10
L17:
	;
	F_my_hash_free(m, int32(27470924))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	F_delete_dynamic(m, int32(27471020))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470992, 0, 4)))
	goto L21
L20:
	;
	goto L4
L21:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	return
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27470988, 0, 1))) = uint8(v65)
	goto L27
L27:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470936, 0, 4)))
	if v70 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L1
L29:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L24
	} else {
		goto L43
	}
L30:
	;
	v71 = v65
	goto L33
L31:
	;
	goto L32
L32:
	;
	F_my_hash_reset(m, int32(27470924))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L29
	} else {
		goto L41
	}
L33:
	;
	v73 = int32(27470924)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470924, 12, 4)))
	if base.Ui32(v71) < base.Ui32(v75) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L32
L35:
	;
	F_my_hash_free(m, v82+int32(4))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L29
	} else {
		goto L39
	}
L36:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470924, 20, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v71*int32(12))), 8, 4)))
	v82 = v81
	goto L38
L37:
	;
	v82 = int32(0)
	goto L38
L38:
	;
	goto L35
L39:
	;
	v88 = v71 + int32(1)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470936, 0, 4)))
	if base.Ui32(v88) < base.Ui32(v90) {
		v71 = v88
		goto L33
	} else {
		goto L40
	}
L40:
	;
	goto L34
L41:
	;
	F_my_hash_free(m, int32(27470924))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L29
	} else {
		goto L42
	}
L42:
	;
	goto L28
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F___cxx_global_array_dtor_x2e49_1(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397656, 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397652, 0, 4)))
	if v6 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v4
	} else {
	}
	if v4 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397652, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v9
	} else {
	}
	return
}
