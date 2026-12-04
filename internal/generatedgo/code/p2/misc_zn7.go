package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7Item_sp7executeEP3THDPbPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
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
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	v6 = F__ZN7Item_sp12execute_implEP3THDPP4Itemj(m, l0, l1, l3, l4)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v10 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v10)
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v13 != 0 {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
				m.T0[v15].(func(*base.Module, int32, int32))(m, l1, v14)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
					if v18 == int32(0) {
						v40 = v10
						return v40
					} else {
						F__ZN3THD17send_kill_messageEv(m, l1)
						mBase = m.M
						v22 = m.ExcPending
						if v22 != 0 {
							return int32(0)
						} else {
							return int32(1)
						}
					}
				}
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
				if v18 == int32(0) {
					v40 = v10
					return v40
				} else {
					F__ZN3THD17send_kill_messageEv(m, l1)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						return int32(1)
					}
				}
			}
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
			if v26 != 0 {
				v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 102, 1))))
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
				v32 = v27 & v28
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 506, 1))))
				v32 = v31
			}
			v36 = base.B2i32(v32&int32(255) != int32(0))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v36)
			v40 = v36
			return v40
		}
	}
}
func F__ZN7Item_spD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16265748)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
		m.T0[v7].(func(*base.Module, int32))(m, v5)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			if l0 == int32(0) {
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v13 == int32(0) {
				} else {
					v17 = F_malloc_usable_size(m, l0)
					mBase = m.M
					v20 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v17))
				}
			}
			F_dlfree(m, l0)
			mBase = m.M
			return
		}
	} else {
		if l0 == int32(0) {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v13 == int32(0) {
			} else {
				v17 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v20 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v17))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
func F__ZN7handler11get_dup_keyEi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v5 = int32(-1)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	if v6 != v5 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4))) = v6
		return v6
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4))) = int32(-1)
		switch l1 - int32(121) {
		case 0, 20, 37, 41, 42:
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 320, 4)))
			v18 = m.T0[v17].(func(*base.Module, int32, int32) int32)(m, l0, int32(34))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
				v23 = v22
				return v23
			}
		default:
			v23 = v5
			return v23
		}
	}
}
func F__ZN7handler12delete_tableEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(512)
	m.G0 = v10
	v12 = int32(44)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v15 == v3 {
		v77 = v12
		v80 = v3
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v10 + int32(512)
	return v99
L2:
	;
	v87 = m.G1
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(368))), 0, 4)))
	goto L34
L3:
	;
	if v77 != int32(44) {
		goto L28
	} else {
		goto L29
	}
L4:
	;
	v20 = F_fn_format(m, v10, l1, int32(8953159), v15, int32(260))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	v25 = F_my_handler_delete_with_symlink(m, v20, int32(0))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if v25 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v27 = m.G1
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(368))), 0, 4)))
	goto L11
L9:
	;
	goto L10
L10:
	;
	v34 = int32(0)
	v35 = base.B2i32(v25 == v34)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v36 == v34 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v31 != int32(44) {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v77 = v12
	v80 = v35
	goto L3
L14:
	;
	goto L15
L15:
	;
	v43 = v12
	v44 = v36
	v46 = v35
	v47 = v14 + int32(8)
	goto L16
L16:
	;
	v50 = F_fn_format(m, v10, l1, int32(8953159), v44, int32(260))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L5
	} else {
		goto L19
	}
L17:
	;
	v77 = v70
	v80 = v71
	goto L3
L18:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v74 != 0 {
		v43 = v70
		v44 = v74
		v46 = v71
		v47 = v47 + int32(4)
		goto L16
	} else {
		goto L27
	}
L19:
	;
	v53 = F_my_handler_delete_with_symlink(m, v50, int32(0))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	if v53 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v70 = v43
	v71 = int32(1)
	goto L18
L22:
	;
	goto L23
L23:
	;
	v58 = m.G1
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(368))), 0, 4)))
	goto L24
L24:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v62 == int32(44) {
		v70 = v43
		v71 = v46
		goto L18
	} else {
		goto L25
	}
L25:
	;
	v65 = m.G1
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(368))), 0, 4)))
	goto L26
L26:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v70 = v69
	v71 = v46
	goto L18
L27:
	;
	goto L17
L28:
	;
	v85 = v77
	goto L30
L29:
	;
	v85 = int32(0)
	goto L30
L30:
	;
	if v80 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v86 = v85
	goto L33
L32:
	;
	v86 = v77
	goto L33
L33:
	;
	v99 = v86
	goto L1
L34:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v99 = v91
	goto L1
}
func F__ZN7handler13ha_index_lastEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v34 int64
	_ = v34
	var v37 int64
	_ = v37
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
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
	var v60 int64
	_ = v60
	var v64 int64
	_ = v64
	var v65 int64
	_ = v65
	var v67 int64
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int64
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
	if v7 == int32(0) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 216, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v73 = v12
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 32, 4)))
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 3504, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 3504, 4))) = v77 + int32(1)
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 32, 4)))
			v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 10112, 8)))
			v85 = v83 + int64(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 10112, 8))) = v85
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 48, 4)))
			v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4544, 8)))
			if base.Ui64(v88) < base.Ui64(v85) {
				F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v82)
				mBase = m.M
				v91 = m.ExcPending
				if v91 != 0 {
					return int32(0)
				} else {
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v73 != 0 {
						v121 = v92
						v122 = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
						return v73
					} else {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
						v97 = l0 + v94<<(uint(int32(3))%32)
						v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8))) = v98 + int64(1)
						v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
						if v104 != 0 {
							v105 = int32(456)
						} else {
							v105 = int32(448)
						}
						v106 = l0 + v105
						v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = v107 + int64(1)
						v111 = int32(0)
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 120, 4)))
						if v112 == v111 {
							v121 = v92
							v122 = v111
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
							return v73
						} else {
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 36, 4)))
							if l1 != v115 {
								v121 = v92
								v122 = v111
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
								return v73
							} else {
								v118 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v92, l0, int32(0))
								mBase = m.M
								v119 = m.ExcPending
								if v119 != 0 {
									return int32(0)
								} else {
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v121 = v120
									v122 = v111
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
									return v73
								}
							}
						}
					}
				}
			} else {
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v73 != 0 {
					v121 = v92
					v122 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
					return v73
				} else {
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
					v97 = l0 + v94<<(uint(int32(3))%32)
					v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8))) = v98 + int64(1)
					v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
					if v104 != 0 {
						v105 = int32(456)
					} else {
						v105 = int32(448)
					}
					v106 = l0 + v105
					v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = v107 + int64(1)
					v111 = int32(0)
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 120, 4)))
					if v112 == v111 {
						v121 = v92
						v122 = v111
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
						return v73
					} else {
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 36, 4)))
						if l1 != v115 {
							v121 = v92
							v122 = v111
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
							return v73
						} else {
							v118 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v92, l0, int32(0))
							mBase = m.M
							v119 = m.ExcPending
							if v119 != 0 {
								return int32(0)
							} else {
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v121 = v120
								v122 = v111
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
								return v73
							}
						}
					}
				}
			}
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
		v20 = m.G0
		v22 = v20 - int32(16)
		m.G0 = v22
		v25 = F_gettimeofday(m, v22)
		mBase = m.M
		if v25 == int32(0) {
			v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8)))
			v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
			v37 = v28 + v29*int64(1000000)
		} else {
			v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
			v37 = v34 + int64(1)
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v37
		m.G0 = v22 + int32(16)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = v37
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10640, 4)))
		if v44 != 0 {
			v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 8)))
			v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10648, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 8))) = v45 + (v37 - v46)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10640, 4))) = int32(0)
		} else {
		}
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 216, 4)))
		v54 = m.T0[v53].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		mBase = m.M
		v55 = m.ExcPending
		if v55 != 0 {
			return int32(0)
		} else {
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 32, 4)))
			v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v60 + int64(1)
			v64 = F_my_timer_microseconds(m)
			mBase = m.M
			v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 8)))
			v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 8))) = v64 - v65 + v67
			F__Z24process_gap_time_trackerP3THDy(m, v58, v64)
			mBase = m.M
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 24, 4)))
			if v71 != 0 {
				F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v58, v71, v64)
				mBase = m.M
			} else {
			}
			v73 = v54
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 32, 4)))
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 3504, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 3504, 4))) = v77 + int32(1)
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 32, 4)))
			v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 10112, 8)))
			v85 = v83 + int64(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 10112, 8))) = v85
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 48, 4)))
			v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4544, 8)))
			if base.Ui64(v88) < base.Ui64(v85) {
				F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v82)
				mBase = m.M
				v91 = m.ExcPending
				if v91 != 0 {
					return int32(0)
				} else {
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v73 != 0 {
						v121 = v92
						v122 = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
						return v73
					} else {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
						v97 = l0 + v94<<(uint(int32(3))%32)
						v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8))) = v98 + int64(1)
						v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
						if v104 != 0 {
							v105 = int32(456)
						} else {
							v105 = int32(448)
						}
						v106 = l0 + v105
						v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = v107 + int64(1)
						v111 = int32(0)
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 120, 4)))
						if v112 == v111 {
							v121 = v92
							v122 = v111
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
							return v73
						} else {
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 36, 4)))
							if l1 != v115 {
								v121 = v92
								v122 = v111
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
								return v73
							} else {
								v118 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v92, l0, int32(0))
								mBase = m.M
								v119 = m.ExcPending
								if v119 != 0 {
									return int32(0)
								} else {
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v121 = v120
									v122 = v111
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
									return v73
								}
							}
						}
					}
				}
			} else {
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v73 != 0 {
					v121 = v92
					v122 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
					return v73
				} else {
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
					v97 = l0 + v94<<(uint(int32(3))%32)
					v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 504, 8))) = v98 + int64(1)
					v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
					if v104 != 0 {
						v105 = int32(456)
					} else {
						v105 = int32(448)
					}
					v106 = l0 + v105
					v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = v107 + int64(1)
					v111 = int32(0)
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 120, 4)))
					if v112 == v111 {
						v121 = v92
						v122 = v111
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
						return v73
					} else {
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 36, 4)))
						if l1 != v115 {
							v121 = v92
							v122 = v111
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
							return v73
						} else {
							v118 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v92, l0, int32(0))
							mBase = m.M
							v119 = m.ExcPending
							if v119 != 0 {
								return int32(0)
							} else {
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v121 = v120
								v122 = v111
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 472, 4))) = v122
								return v73
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN7handler13set_lock_typeE13thr_lock_type(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 552, 4))) = l1
	return
}
func F__ZN7handler14read_first_rowEPhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	if base.Ui32(int32(63)) < base.Ui32(l2) {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 640, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, l0, int32(1))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v25 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v25
			if v21 != 0 {
				v29 = v25
			} else {
				v29 = int32(2)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v29
			if v21 != 0 {
				v68 = v21
				return v68
			} else {
				v31 = F__ZN7handler11ha_rnd_nextEPh(m, l0, l1)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					v33 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v33
					v59 = v31
					v60 = int32(644)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v60)), 0, 4)))
					v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						if v59 != 0 {
							v66 = v59
						} else {
							v66 = v64
						}
						v68 = v66
						return v68
					}
				}
			}
		}
	} else {
		v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
		if base.Ui64(v7) < base.Ui64(int64(10)) {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 640, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, l0, int32(1))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v25 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v25
				if v21 != 0 {
					v29 = v25
				} else {
					v29 = int32(2)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v29
				if v21 != 0 {
					v68 = v21
					return v68
				} else {
					v31 = F__ZN7handler11ha_rnd_nextEPh(m, l0, l1)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						v33 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v33
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v33
						v59 = v31
						v60 = int32(644)
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v60)), 0, 4)))
						v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, l0)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							if v59 != 0 {
								v66 = v59
							} else {
								v66 = v64
							}
							v68 = v66
							return v68
						}
					}
				}
			}
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4)))
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+l2*int32(120))), 8, 1))))
			if v15&int32(4) != 0 {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 632, 4)))
				v41 = m.T0[v40].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, int32(0))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					if v41 != 0 {
						v68 = v41
						return v68
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(0)
						v48 = F__ZN7handler14ha_index_firstEPh(m, l0, l1)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = int32(64)
							v52 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v52
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v52
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v52
							v59 = v48
							v60 = int32(636)
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v60)), 0, 4)))
							v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return int32(0)
							} else {
								if v59 != 0 {
									v66 = v59
								} else {
									v66 = v64
								}
								v68 = v66
								return v68
							}
						}
					}
				}
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 640, 4)))
				v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, l0, int32(1))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					v25 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v25
					if v21 != 0 {
						v29 = v25
					} else {
						v29 = int32(2)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v29
					if v21 != 0 {
						v68 = v21
						return v68
					} else {
						v31 = F__ZN7handler11ha_rnd_nextEPh(m, l0, l1)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							v33 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v33
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v33
							v59 = v31
							v60 = int32(644)
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v60)), 0, 4)))
							v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return int32(0)
							} else {
								if v59 != 0 {
									v66 = v59
								} else {
									v66 = v64
								}
								v68 = v66
								return v68
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN7handler16set_ha_share_refEPP13Handler_share(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v3 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4)))
	v9 = base.B2i32(l1 == v3) | base.B2i32(v6 != v3)
	if v9 == v3 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4))) = l1
	} else {
	}
	return v9
}
func F__ZN7handler16update_first_rowEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 640, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, l0, int32(1))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v12 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v12
	if v8 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v16 = v12
	goto L5
L4:
	;
	v16 = int32(2)
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v16
	if v8 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v73 = v8
	goto L8
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4)))
	v20 = F__ZN7handler11ha_rnd_nextEPh(m, l0, v19)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L10
	}
L8:
	;
	return v73
L9:
	;
	v62 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v62
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 644, 4)))
	v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L1
	} else {
		goto L25
	}
L10:
	;
	if v20 != 0 {
		v60 = v20
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 424, 4)))
	v26 = int32(0)
	if v25 == v26 {
		v50 = v26
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v50 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L13:
	;
	goto L12
L14:
	;
	v31 = l1
	v32 = v23
	v33 = v25
	goto L15
L15:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v37 == v38 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v50 = v37 - v38
	goto L13
L17:
	;
	v40 = int32(1)
	v45 = v33 - v40
	if v45 != 0 {
		v31 = v31 + v40
		v32 = v32 + v40
		v33 = v45
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	goto L16
L20:
	;
	v50 = v26
	goto L13
L21:
	;
	v60 = int32(0)
	goto L9
L22:
	;
	goto L23
L23:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 652, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32, int32, int32) int32)(m, l0, v23, l1)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v60 = v58
	goto L9
L25:
	;
	if v60 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v70 = v60
	goto L28
L27:
	;
	v70 = v68
	goto L28
L28:
	;
	v73 = v70
	goto L8
}
func F__ZN7handler18calculate_checksumEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v92 int32
	_ = v92
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v143 int32
	_ = v143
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
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243, v243__h uint64
	_, _ = v243, v243__h
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int64
	_ = v262
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v351 int32
	_ = v351
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v17 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 580, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 336, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	if v30 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	if v18 != 0 {
		v25 = v17
		v26 = v18
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v20 = m.G1
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
	goto L6
L5:
	;
	goto L4
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v25 = v24
	v26 = v23
	goto L1
L7:
	;
	v38 = int32(base.Ui32(v30+int32(63))>>(uint(int32(3))%32))&int32(536870904) - int32(8)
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
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 120, 4)))
	if v48 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	base.MemoryFill(m, v39, int32(255), v38)
	goto L12
L11:
	;
	goto L12
L12:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8))) = v43 ^ int64(-1)
	goto L9
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = int32(0)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 640, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32, int32) int32)(m, l0, int32(1))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L22
	} else {
		goto L23
	}
L14:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if v51 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v58 = v51
	v62 = v48 + int32(4)
	goto L16
L16:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 124, 4)))
	if v68 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L13
L18:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v92 != 0 {
		v58 = v92
		v62 = v62 + int32(4)
		goto L16
	} else {
		goto L21
	}
L19:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	if v71 == int32(1) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 336, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 100, 2))))
	v81 = v75 + int32(base.Ui32(v76)>>(uint(int32(3))%32))&int32(8184)
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8))) = v82 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(v76))
	goto L18
L21:
	;
	goto L17
L22:
	;
	return int32(0)
L23:
	;
	v114 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v114
	if v110 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v118 = v114
	goto L26
L25:
	;
	v118 = int32(2)
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v118
	if v110 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10404, 4)))
	if v122 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	v375 = v110
	goto L29
L29:
	;
	m.G0 = v15 + int32(32)
	return v375
L30:
	;
	v362 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v362
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v362
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 644, 4)))
	v368 = m.T0[v367].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L22
	} else {
		goto L100
	}
L31:
	;
	if v28 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v351 = int32(188)
	goto L30
L34:
	;
	v128 = int32(-1) << (uint(v28) % 32)
	goto L36
L35:
	;
	v128 = int32(0)
	goto L36
L36:
	;
	v130 = v15 + int32(12)
	goto L37
L37:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 36, 4)))
	v145 = F__ZN7handler11ha_rnd_nextEPh(m, l0, v144)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L22
	} else {
		goto L39
	}
L38:
	;
	goto L33
L39:
	;
	if v145 != 0 {
		v351 = v145
		goto L30
	} else {
		goto L40
	}
L40:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 576, 4)))
	if v149 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 588, 4)))
	if v185 == int32(0) {
		v324 = v184
		goto L48
	} else {
		goto L49
	}
L42:
	;
	v182 = v147
	v183 = v148
	v184 = int32(0)
	goto L41
L43:
	;
	goto L44
L44:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 36, 4)))
	v155 = int32(1)
	v156 = v153 + v149 - v155
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	v158 = v157 | v128
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))) = uint8(v158)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 668, 1))))
	if v162&v155 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 36, 4)))
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
	v170 = v168 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))) = uint8(v170)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v174 = v172
	v175 = v173
	goto L47
L46:
	;
	v174 = v160
	v175 = v161
	goto L47
L47:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 36, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 576, 4)))
	v179 = F_crc32_z(m, int32(0), v177, v178)
	mBase = m.M
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v182 = v180
	v183 = v181
	v184 = v179
	goto L41
L48:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = v331 + v324
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10404, 4)))
	if v334 == int32(0) {
		goto L37
	} else {
		goto L99
	}
L49:
	;
	v188 = int32(0)
	v193 = v182
	v194 = v188
	v195 = v188
	v197 = v184
	v198 = v188
	v199 = v188
	goto L50
L50:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 116, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204+v194)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 124, 4)))
	if v207 != 0 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	if v304 == int32(0) {
		v324 = v305
		goto L48
	} else {
		goto L98
	}
L52:
	;
	v311 = v198 + int32(1)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 588, 4)))
	if base.Ui32(v311) < base.Ui32(v314) {
		v193 = v312
		v194 = v194 + int32(4)
		v195 = v304
		v197 = v305
		v198 = v311
		v199 = v306
		goto L50
	} else {
		goto L97
	}
L53:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 4, 4)))
	if v208 != int32(1) {
		v304 = v195
		v305 = v197
		v306 = v199
		goto L52
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1888, 1))))
	if v211&int32(32) != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L55
L57:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 240, 4)))
	v231 = m.T0[v230].(func(*base.Module, int32) int32)(m, v206)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L22
	} else {
		goto L68
	}
L58:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 4)))
	if v214 == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 102, 1))))
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	if v217&v218 == int32(0) {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	if v195 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v304 = int32(0)
	v305 = v197
	v306 = v199
	goto L52
L62:
	;
	goto L63
L63:
	;
	v225 = F_crc32_z(m, v197, v195, v199)
	mBase = m.M
	v226 = int32(0)
	v304 = v226
	v305 = v225
	v306 = v226
	goto L52
L64:
	;
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))))
	if v289 == int32(1) {
		goto L89
	} else {
		goto L90
	}
L65:
	;
	if v195 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L66:
	;
	if v195 != 0 {
		goto L70
	} else {
		goto L71
	}
L67:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v231-int32(15)) {
		goto L65
	} else {
		goto L69
	}
L68:
	;
	switch v231 - int32(252) {
	case 0, 3:
		goto L66
	case 1, 2:
		goto L65
	default:
		goto L67
	}
L69:
	;
	goto L66
L70:
	;
	v239 = F_crc32_z(m, v197, v195, v199)
	mBase = m.M
	v241 = v239
	v242 = int32(0)
	goto L72
L71:
	;
	v241 = v197
	v242 = v199
	goto L72
L72:
	;
	v243, v243__h = 0x0, 0x0
	v244 = int32(0)
	base.Simd_p_v128_store(m, v130, v244, v243, v243__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 2))) = uint16(v244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(18521900)
	goto L73
L73:
	;
	v251 = v15 + int32(8)
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 132, 4)))
	v256 = m.T0[v255].(func(*base.Module, int32, int32, int32) int32)(m, v206, v251, v251)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v261 = int32(m.ExcTag)
	v262 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))))
	if v265 == int32(1) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v260 = F_crc32_z(m, v241, v258, v259)
	mBase = m.M
	goto L64
L77:
	;
	v268 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))) = uint8(v268)
	goto L80
L78:
	;
	goto L79
L79:
	;
	{
		m.ExcTag = uint32(v261)
		m.ExcVals[0] = uint64(v262)
		m.ExcPending = 1
	}
	goto L22
L80:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	F_my_free(m, v270)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	goto L79
L82:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L22
	} else {
		goto L84
	}
L83:
	;
	goto L81
L84:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L85:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4)))
	v283 = v282
	goto L87
L86:
	;
	v283 = v195
	goto L87
L87:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 152, 4)))
	v286 = m.T0[v285].(func(*base.Module, int32) int32)(m, v206)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L22
	} else {
		goto L88
	}
L88:
	;
	v304 = v283
	v305 = v197
	v306 = v286 + v199
	goto L52
L89:
	;
	v292 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))) = uint8(v292)
	goto L92
L90:
	;
	goto L91
L91:
	;
	v304 = int32(0)
	v305 = v260
	v306 = v242
	goto L52
L92:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	F_my_free(m, v294)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L91
L94:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L22
	} else {
		goto L96
	}
L95:
	;
	goto L93
L96:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L97:
	;
	goto L51
L98:
	;
	v318 = F_crc32_z(m, v305, v304, v306)
	mBase = m.M
	v324 = v318
	goto L48
L99:
	;
	goto L38
L100:
	;
	if v351 != int32(137) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v373 = v351
	goto L103
L102:
	;
	v373 = int32(0)
	goto L103
L103:
	;
	v375 = v373
	goto L29
}
func F__ZN7handler18ha_index_next_sameEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v47 int64
	_ = v47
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
	var v61 int64
	_ = v61
	var v65 int64
	_ = v65
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
	if v8 == int32(0) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 220, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			v74 = v13
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 32, 4)))
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 3516, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 3516, 4))) = v79 + int32(1)
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 32, 4)))
			v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 10112, 8)))
			v87 = v85 + int64(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 10112, 8))) = v87
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 48, 4)))
			v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4544, 8)))
			if base.Ui64(v90) < base.Ui64(v87) {
				F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v84)
				mBase = m.M
				v93 = m.ExcPending
				if v93 != 0 {
					return int32(0)
				} else {
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v74 != 0 {
						v123 = v94
						v124 = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
						return v74
					} else {
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
						v99 = l0 + v96<<(uint(int32(3))%32)
						v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 504, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 504, 8))) = v100 + int64(1)
						v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
						if v106 != 0 {
							v107 = int32(456)
						} else {
							v107 = int32(448)
						}
						v108 = l0 + v107
						v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8))) = v109 + int64(1)
						v113 = int32(0)
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 120, 4)))
						if v114 == v113 {
							v123 = v94
							v124 = v113
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
							return v74
						} else {
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 36, 4)))
							if l1 != v117 {
								v123 = v94
								v124 = v113
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
								return v74
							} else {
								v120 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v94, l0, int32(0))
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v123 = v122
									v124 = v113
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
									return v74
								}
							}
						}
					}
				}
			} else {
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v74 != 0 {
					v123 = v94
					v124 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
					return v74
				} else {
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
					v99 = l0 + v96<<(uint(int32(3))%32)
					v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 504, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 504, 8))) = v100 + int64(1)
					v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
					if v106 != 0 {
						v107 = int32(456)
					} else {
						v107 = int32(448)
					}
					v108 = l0 + v107
					v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8))) = v109 + int64(1)
					v113 = int32(0)
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 120, 4)))
					if v114 == v113 {
						v123 = v94
						v124 = v113
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
						return v74
					} else {
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 36, 4)))
						if l1 != v117 {
							v123 = v94
							v124 = v113
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
							return v74
						} else {
							v120 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v94, l0, int32(0))
							mBase = m.M
							v121 = m.ExcPending
							if v121 != 0 {
								return int32(0)
							} else {
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v123 = v122
								v124 = v113
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
								return v74
							}
						}
					}
				}
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
		v21 = m.G0
		v23 = v21 - int32(16)
		m.G0 = v23
		v26 = F_gettimeofday(m, v23)
		mBase = m.M
		if v26 == int32(0) {
			v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8)))
			v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8)))
			v38 = v29 + v30*int64(1000000)
		} else {
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
			v38 = v35 + int64(1)
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v38
		m.G0 = v23 + int32(16)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v38
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10640, 4)))
		if v45 != 0 {
			v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
			v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10648, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8))) = v46 + (v38 - v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10640, 4))) = int32(0)
		} else {
		}
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 220, 4)))
		v55 = m.T0[v54].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
		mBase = m.M
		v56 = m.ExcPending
		if v56 != 0 {
			return int32(0)
		} else {
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 32, 4)))
			v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v61 + int64(1)
			v65 = F_my_timer_microseconds(m)
			mBase = m.M
			v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 8)))
			v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 8))) = v65 - v66 + v68
			F__Z24process_gap_time_trackerP3THDy(m, v59, v65)
			mBase = m.M
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4)))
			if v72 != 0 {
				F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v59, v72, v65)
				mBase = m.M
			} else {
			}
			v74 = v55
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 32, 4)))
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 3516, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 3516, 4))) = v79 + int32(1)
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 32, 4)))
			v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 10112, 8)))
			v87 = v85 + int64(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 10112, 8))) = v87
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 48, 4)))
			v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4544, 8)))
			if base.Ui64(v90) < base.Ui64(v87) {
				F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v84)
				mBase = m.M
				v93 = m.ExcPending
				if v93 != 0 {
					return int32(0)
				} else {
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v74 != 0 {
						v123 = v94
						v124 = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
						return v74
					} else {
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
						v99 = l0 + v96<<(uint(int32(3))%32)
						v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 504, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 504, 8))) = v100 + int64(1)
						v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
						if v106 != 0 {
							v107 = int32(456)
						} else {
							v107 = int32(448)
						}
						v108 = l0 + v107
						v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8))) = v109 + int64(1)
						v113 = int32(0)
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 120, 4)))
						if v114 == v113 {
							v123 = v94
							v124 = v113
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
							return v74
						} else {
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 36, 4)))
							if l1 != v117 {
								v123 = v94
								v124 = v113
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
								return v74
							} else {
								v120 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v94, l0, int32(0))
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v123 = v122
									v124 = v113
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
									return v74
								}
							}
						}
					}
				}
			} else {
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v74 != 0 {
					v123 = v94
					v124 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
					return v74
				} else {
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
					v99 = l0 + v96<<(uint(int32(3))%32)
					v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 504, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 504, 8))) = v100 + int64(1)
					v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))))
					if v106 != 0 {
						v107 = int32(456)
					} else {
						v107 = int32(448)
					}
					v108 = l0 + v107
					v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8))) = v109 + int64(1)
					v113 = int32(0)
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 120, 4)))
					if v114 == v113 {
						v123 = v94
						v124 = v113
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
						return v74
					} else {
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 36, 4)))
						if l1 != v117 {
							v123 = v94
							v124 = v113
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
							return v74
						} else {
							v120 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v94, l0, int32(0))
							mBase = m.M
							v121 = m.ExcPending
							if v121 != 0 {
								return int32(0)
							} else {
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v123 = v122
								v124 = v113
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 472, 4))) = v124
								return v74
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN7handler18index_read_idx_mapEPhjPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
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
	v7 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 632, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, v7)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(0)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 196, 4)))
			v25 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l3, l4, l5)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = int32(64)
				v29 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v29
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v29
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v29
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 636, 4)))
				v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					v39 = v25
					v40 = v37
					if v39 != 0 {
						v41 = v39
					} else {
						v41 = v40
					}
					return v41
				}
			}
		} else {
			v39 = v12
			v40 = v7
			if v39 != 0 {
				v41 = v39
			} else {
				v41 = v40
			}
			return v41
		}
	}
}
func F__ZN7handler19get_foreign_dup_keyEPcjS0_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	return int32(0)
}
func F__ZN7handler19ha_check_and_repairEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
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
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))))
	if v3 == int32(0) {
		v6 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))) = uint8(v6)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v11 != 0 {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
			if v12 != 0 {
				v15 = v12
			} else {
				v14 = F__current_thd(m)
				mBase = m.M
				v15 = v14
			}
		} else {
			v14 = F__current_thd(m)
			mBase = m.M
			v15 = v14
		}
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		v20 = v15 + v17<<(uint(int32(5))%32)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7560, 4)))
		if v21 == int32(0) {
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v24 != 0 {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 552, 4)))
				if v25 != 0 {
					v31 = v16
				} else {
					v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7564, 1))))
					v28 = v26 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7564, 1))) = uint8(v28)
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
					v31 = v30
				}
			} else {
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7564, 1))))
				v28 = v26 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7564, 1))) = uint8(v28)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
				v31 = v30
			}
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10, 1))))
			if v32&int32(1) == int32(0) {
			} else {
				v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7564, 1))))
				v39 = v37 | int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 7564, 1))) = uint8(v39)
			}
		}
	} else {
	}
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 764, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		return int32(0)
	} else {
		return v45
	}
}
func F__ZN7handler19lock_shared_ha_dataEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 552, 4)))
	if v3 == int32(0) {
		v8 = F___pthread_mutex_lock(m, v2+int32(148))
		mBase = m.M
	} else {
	}
	return
}
func F__ZN7handler20reset_auto_incrementEy(m *base.Module, l0 int32, l1 int64) int32 {
	return int32(0)
}
func F__ZN7handler21ha_direct_update_rowsEPyS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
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
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))))
	if v4 == int32(0) {
		v7 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))) = uint8(v7)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v12 != 0 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
			if v13 != 0 {
				v16 = v13
			} else {
				v15 = F__current_thd(m)
				mBase = m.M
				v16 = v15
			}
		} else {
			v15 = F__current_thd(m)
			mBase = m.M
			v16 = v15
		}
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v21 = v16 + v18<<(uint(int32(5))%32)
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7560, 4)))
		if v22 == int32(0) {
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v25 != 0 {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 552, 4)))
				if v26 != 0 {
					v32 = v17
				} else {
					v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))))
					v29 = v27 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))) = uint8(v29)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
					v32 = v31
				}
			} else {
				v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))))
				v29 = v27 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))) = uint8(v29)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
				v32 = v31
			}
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 1))))
			if v33&int32(1) == int32(0) {
			} else {
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))))
				v40 = v38 | int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))) = uint8(v40)
			}
		}
	} else {
	}
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 672, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		return int32(0)
	} else {
		return v46
	}
}
func F__ZN7handler21update_auto_incrementEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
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
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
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
	var v56 int64
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int64
	_ = v68
	var v69 int64
	_ = v69
	var v70 int64
	_ = v70
	var v72 int64
	_ = v72
	var v76 int64
	_ = v76
	var v78 int64
	_ = v78
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v150 int64
	_ = v150
	var v153 int64
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int64
	_ = v158
	var v160 int64
	_ = v160
	var v162 int32
	_ = v162
	var v165 int64
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int64
	_ = v186
	var v188 int64
	_ = v188
	var v189 int64
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int64
	_ = v196
	var v201 int64
	_ = v201
	var v202 int32
	_ = v202
	var v205 int64
	_ = v205
	var v206 int64
	_ = v206
	var v207 int64
	_ = v207
	var v209 int64
	_ = v209
	var v211 int64
	_ = v211
	var v215 int64
	_ = v215
	var v218 int64
	_ = v218
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int64
	_ = v230
	var v232 int32
	_ = v232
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
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int64
	_ = v246
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int64
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int64
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int64
	_ = v273
	var v274 int32
	_ = v274
	var v275 int64
	_ = v275
	var v277 int32
	_ = v277
	var v282 int64
	_ = v282
	var v285 int64
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int64
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v310 int64
	_ = v310
	var v313 int64
	_ = v313
	var v314 int64
	_ = v314
	var v317 int32
	_ = v317
	var v321 int64
	_ = v321
	var v326 int64
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v337 int64
	_ = v337
	var v339 int32
	_ = v339
	var v340 int64
	_ = v340
	var v341 int64
	_ = v341
	var v348 int32
	_ = v348
	var v353 int64
	_ = v353
	var v354 int64
	_ = v354
	var v355 int64
	_ = v355
	var v357 int64
	_ = v357
	var v361 int64
	_ = v361
	var v363 int64
	_ = v363
	var v375 int32
	_ = v375
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 116, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32) int64)(m, v17)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L7
	} else {
		goto L8
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v375
L2:
	;
	v375 = int32(0)
	goto L1
L3:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 776, 4)))
	if v87 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L4:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 424, 8))) = int64(0)
	goto L2
L5:
	;
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8)))
	if base.Ui64(v20) <= base.Ui64(v56-int64(1)) {
		goto L4
	} else {
		goto L20
	}
L6:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 128, 4)))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 96, 1))))
	if v50&int32(32) == int32(0) {
		goto L4
	} else {
		goto L19
	}
L7:
	;
	return int32(0)
L8:
	;
	if v20 == int64(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 524, 1))))
	if v27 != int32(1) {
		goto L3
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16248, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 556, 4)))
	if v41 == int32(5) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1882, 1))))
	if v30&int32(8) == int32(0) {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16248, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 556, 4)))
	if v36 != int32(5) {
		v48 = v26
		goto L6
	} else {
		goto L14
	}
L14:
	;
	v375 = int32(167)
	goto L1
L15:
	;
	v375 = int32(167)
	goto L1
L16:
	;
	goto L17
L17:
	;
	if int64(0) < v20 {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v48 = v47
	goto L6
L19:
	;
	goto L5
L20:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2116, 4)))
	if v63 == int32(1) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v76 = v20 + int64(1)
	goto L23
L22:
	;
	v68 = base.I64_extend_i32_u(v63)
	v69 = v20 + v68
	v70 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2120, 4))))
	v72 = base.I64_rem_u_s(v69-v70, v68)
	v76 = v69 - v72
	goto L23
L23:
	;
	if base.Ui64(v76) <= base.Ui64(v20) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v78 = int64(-1)
	goto L26
L25:
	;
	v78 = v76
	goto L26
L26:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8))) = v78
	goto L4
L27:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
	if v134 != int32(3) {
		goto L35
	} else {
		goto L36
	}
L28:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 336, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 116, 4)))
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 782, 2))))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v93<<(uint(int32(2))%32))), 0, 4)))
	v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 100, 2))))
	v103 = v91 + int32(base.Ui32(v98)>>(uint(int32(3))%32))&int32(8184)
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8))) = v104 | int64(1)<<(uint(base.I64_extend_i32_u(v98))%64)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
	v113 = m.T0[v112].(func(*base.Module, int32, int32) int32)(m, v97, v110)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	if v113 != 0 {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v115 = int32(0)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4)))
	if v117 != int32(3) {
		v375 = v115
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 128, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
	if v122 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v375 = int32(138)
	goto L1
L33:
	;
	goto L34
L34:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 102, 1))))
	v128 = v126 | v127
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v128)
	v375 = v115
	goto L1
L35:
	;
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v150
	v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1112, 8)))
	if base.Ui64(v153) <= base.Ui64(v150) {
		goto L40
	} else {
		goto L41
	}
L36:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 128, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4)))
	if v139 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 102, 1))))
	v146 = v142 & (v143 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v146)
	goto L35
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10364, 4))) = v234
	v253 = int32(0)
	if v243 == v253 {
		v305 = v253
		v309 = int32(1)
		goto L73
	} else {
		goto L74
	}
L39:
	;
	v375 = int32(167)
	goto L1
L40:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10044, 4)))
	if v155 != 0 {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v230 = v150
	v232 = int32(0)
	goto L42
L42:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10364, 4))) = int32(0)
	goto L69
L43:
	;
	if v218 == int64(-1) {
		goto L39
	} else {
		goto L68
	}
L44:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10044, 4))) = v156
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v158
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v160
	v218 = v158
	goto L43
L45:
	;
	goto L46
L46:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 4)))
	if v162 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v188 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2120, 4))))
	v189 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2116, 4))))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 376, 4)))
	m.T0[v193].(func(*base.Module, int32, int64, int64, int64, int32, int32))(m, l0, v188, v189, v186, v13+int32(8), v13)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L7
	} else {
		goto L58
	}
L48:
	;
	v178 = int32(65535)
	v180 = int32(1) << (uint(v162) % 32)
	if base.Ui32(v178) <= base.Ui32(v180) {
		goto L55
	} else {
		goto L56
	}
L49:
	;
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	if v165 != int64(0) {
		v186 = v165
		goto L47
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if base.Ui32(int32(16)) < base.Ui32(v162) {
		v186 = int64(65535)
		goto L47
	} else {
		goto L54
	}
L52:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 2700, 4)))
	if v169 == int32(0) {
		goto L48
	} else {
		goto L53
	}
L53:
	;
	v186 = base.I64_extend_i32_u(v169)
	goto L47
L54:
	;
	goto L48
L55:
	;
	v183 = v178
	goto L57
L56:
	;
	v183 = v180
	goto L57
L57:
	;
	v186 = base.I64_extend_i32_u(v183)
	goto L47
L58:
	;
	v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
	if v196 == int64(-1) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v375 = int32(166)
	goto L1
L60:
	;
	goto L61
L61:
	;
	v201 = v196 - int64(1)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2116, 4)))
	if v202 != int32(1) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v205 = base.I64_extend_i32_u(v202)
	v206 = v201 + v205
	v207 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2120, 4))))
	v209 = base.I64_rem_u_s(v206-v207, v205)
	v211 = v206 - v209
	goto L64
L63:
	;
	v211 = v196
	goto L64
L64:
	;
	if base.Ui64(v211) <= base.Ui64(v201) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v215 = int64(-1)
	goto L67
L66:
	;
	v215 = v211
	goto L67
L67:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v215
	v218 = v215
	goto L43
L68:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 696, 4)))
	v230 = v218
	v232 = base.B2i32(v226 == int32(0))
	goto L42
L69:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 128, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 72, 4)))
	v243 = m.T0[v242].(func(*base.Module, int32, int64, int32) int32)(m, v239, v230, int32(1))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v245 = int32(m.ExcTag)
	v246 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10364, 4))) = v234
	{
		m.ExcTag = uint32(v245)
		m.ExcVals[0] = uint64(v246)
		m.ExcPending = 1
	}
	goto L7
L72:
	;
	goto L38
L73:
	;
	v310 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
	if v232 == int32(0) {
		v341 = v310
		goto L85
	} else {
		goto L86
	}
L74:
	;
	v256 = int32(167)
	v257 = int32(0)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10404, 4)))
	if v258 == int32(2) {
		v305 = v256
		v309 = v257
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 128, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 504, 4)))
	v266 = m.T0[v265].(func(*base.Module, int32) int64)(m, v263)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L7
	} else {
		goto L76
	}
L76:
	;
	if base.Ui64(v266) < base.Ui64(v261) {
		v305 = v256
		v309 = v257
		goto L73
	} else {
		goto L77
	}
L77:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 128, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 116, 4)))
	v273 = m.T0[v272].(func(*base.Module, int32) int64)(m, v270)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L7
	} else {
		goto L79
	}
L78:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v285
	v287 = int32(0)
	v288 = int32(1)
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 128, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 72, 4)))
	v294 = m.T0[v293].(func(*base.Module, int32, int64, int32) int32)(m, v290, v285, v288)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L7
	} else {
		goto L82
	}
L79:
	;
	v275 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2120, 4))))
	if base.Ui64(v273) < base.Ui64(v275) {
		v285 = v273
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2116, 4)))
	if v277 == int32(1) {
		v285 = v273
		goto L78
	} else {
		goto L81
	}
L81:
	;
	v282 = base.I64_rem_u_s(v273-v275, base.I64_extend_i32_u(v277))
	v285 = v273 - v282
	goto L78
L82:
	;
	if v294 == int32(0) {
		v305 = v287
		v309 = v288
		goto L73
	} else {
		goto L83
	}
L83:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 128, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 116, 4)))
	v302 = m.T0[v301].(func(*base.Module, int32) int64)(m, v299)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L7
	} else {
		goto L84
	}
L84:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v302
	v305 = v287
	v309 = v288
	goto L73
L85:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 424, 8))) = v341
	if v309 == int32(0) {
		v375 = v305
		goto L1
	} else {
		goto L93
	}
L86:
	;
	v313 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2116, 4))))
	v314 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1104, 8))) = v314
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1096, 8))) = v310
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 4))) = v317 + int32(1)
	v321 = int64(-1)
	if v314 == v321 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v326 = v321
	goto L89
L88:
	;
	v326 = v314*v313 + v310
	goto L89
L89:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1112, 8))) = v326
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v329 == int32(1) {
		v341 = v310
		goto L85
	} else {
		goto L90
	}
L90:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 9620, 4)))
	if v332 == int32(2) {
		v341 = v310
		goto L85
	} else {
		goto L91
	}
L91:
	;
	v337 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2116, 4))))
	F__ZN23Discrete_intervals_list6appendEyyy(m, v16+int32(10020), v310, v314, v337)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L7
	} else {
		goto L92
	}
L92:
	;
	v340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
	v341 = v340
	goto L85
L93:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2116, 4)))
	if v348 == int32(1) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v361 = v341 + int64(1)
	goto L96
L95:
	;
	v353 = base.I64_extend_i32_u(v348)
	v354 = v341 + v353
	v355 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2120, 4))))
	v357 = base.I64_rem_u_s(v354-v355, v353)
	v361 = v354 - v357
	goto L96
L96:
	;
	if base.Ui64(v361) <= base.Ui64(v341) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v363 = int64(-1)
	goto L99
L98:
	;
	v363 = v361
	goto L99
L99:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8))) = v363
	goto L2
}
func F__ZN7handler22restore_auto_incrementEy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v6 int64
	_ = v6
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 424, 8)))
	if l1 == int64(0) {
		v6 = v3
	} else {
		v6 = l1
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8))) = v6
	return
}
func F__ZN7handler26get_dynamic_partition_infoEP15PARTITION_STATSj(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v9 int64
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v15 int64
	_ = v15
	var v17 int64
	_ = v17
	var v19 int64
	_ = v19
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 320, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32) int32)(m, l0, int32(30))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v9
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v11
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v13
		v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v15
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v17
		v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v19
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v21
		v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v23
		v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = v25
		v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v27
		v29 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 8))) = v29
		v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 1))) = uint8(v31)
		return
	}
}
func F__ZN7handler7cmp_refEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	v5 = int32(0)
	if v4 == v5 {
		v29 = v5
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v29
L2:
	;
	goto L1
L3:
	;
	v10 = l1
	v11 = l2
	v12 = v4
	goto L4
L4:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	if v16 == v17 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v29 = v16 - v17
	goto L2
L6:
	;
	v19 = int32(1)
	v24 = v12 - v19
	if v24 != 0 {
		v10 = v10 + v19
		v11 = v11 + v19
		v12 = v24
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	v29 = v5
	goto L2
}
func F__ZN7handler7recordsEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	return v2
}
func F__ZN7handler9extra_optE17ha_extra_functionm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 340, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN7in_time3setEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 340, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32, int32) int64)(m, l2, v9)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v18 = v5 + l1<<(uint(int32(4))%32)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8))) = int64(1)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8))) = v12
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
		return v22
	}
}
func F__ZN7set_var5checkEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v17 int32
	_ = v17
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v13 = m.G0
	v15 = v13 - int32(224)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
	if v17 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(224)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 104, 4)))
	if v195&int32(1024) != 0 {
		goto L55
	} else {
		goto L56
	}
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561196, 0, 4)))
	if v20 != v22 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v61
	v72 = m.G0
	v74 = v72 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4))) = v15 + int32(48)
	goto L20
L4:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v27 == int32(0) {
		v50 = v26
		v51 = v27
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L6
L6:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v53
	F_my_error(m, int32(4200), int32(2048), v15)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L16
	} else {
		goto L17
	}
L7:
	;
	if v51-v50 != 0 {
		goto L3
	} else {
		goto L15
	}
L8:
	;
	goto L7
L9:
	;
	if v26 != v27 {
		v50 = v26
		v51 = v27
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v31 = int32(1)
	v35 = v20 + v31
	v36 = v22 + v31
	goto L11
L11:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v40 == int32(0) {
		v50 = v39
		v51 = v40
		goto L8
	} else {
		goto L13
	}
L12:
	;
	v50 = v39
	v51 = v40
	goto L8
L13:
	;
	v43 = int32(1)
	if v39 == v40 {
		v35 = v35 + v43
		v36 = v36 + v43
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	goto L6
L16:
	;
	return int32(0)
L17:
	;
	goto L1
L18:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
	if v112 != 0 {
		goto L33
	} else {
		goto L34
	}
L19:
	;
	v109 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))) = uint8(v109)
	goto L18
L20:
	;
	v78 = v15 + int32(210)
	v79 = v15 + int32(144)
	v81 = int32(8800461)
	goto L21
L21:
	;
	if v79 == v78 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v104 = v85
	goto L19
L23:
	;
	v104 = v78
	goto L19
L24:
	;
	goto L25
L25:
	;
	v85 = v79
	v87 = v81
	goto L27
L26:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4))) = v99 + int32(4)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	if v103 != 0 {
		v79 = v85
		v81 = v103
		goto L21
	} else {
		goto L31
	}
L27:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))) = uint8(v90)
	if v90 == int32(0) {
		goto L26
	} else {
		goto L29
	}
L28:
	;
	v104 = v78
	goto L19
L29:
	;
	v94 = int32(1)
	v97 = v85 + v94
	if v97 != v78 {
		v85 = v97
		v87 = v87 + v94
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	goto L22
L32:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+v169<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v15 - int32(-64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v15 + int32(144)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1287), v175, v15+int32(16))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L16
	} else {
		goto L53
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v111
	v117 = v15 - int32(-64)
	v123 = m.G0
	v125 = v123 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4))) = v15 + int32(32)
	goto L38
L34:
	;
	goto L35
L35:
	;
	v166 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 1))) = uint8(v166)
	v169 = int32(681)
	goto L32
L36:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 1))))
	if v164 != 0 {
		goto L50
	} else {
		goto L51
	}
L37:
	;
	v160 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))) = uint8(v160)
	goto L36
L38:
	;
	v129 = v117 + int32(66)
	v130 = v117
	v132 = int32(8800461)
	goto L39
L39:
	;
	if v130 == v129 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v155 = v136
	goto L37
L41:
	;
	v155 = v129
	goto L37
L42:
	;
	goto L43
L43:
	;
	v136 = v130
	v138 = v132
	goto L45
L44:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4))) = v150 + int32(4)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	if v154 != 0 {
		v130 = v136
		v132 = v154
		goto L39
	} else {
		goto L49
	}
L45:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v141)
	if v141 == int32(0) {
		goto L44
	} else {
		goto L47
	}
L46:
	;
	v155 = v129
	goto L37
L47:
	;
	v145 = int32(1)
	v148 = v136 + v145
	if v148 != v129 {
		v136 = v148
		v138 = v138 + v145
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	goto L40
L50:
	;
	v165 = int32(287)
	goto L52
L51:
	;
	v165 = int32(681)
	goto L52
L52:
	;
	v169 = v165
	goto L32
L53:
	;
	goto L1
L54:
	;
	m.G0 = v10 + int32(48)
	return v313
L55:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = int32(8414411)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v198
	F_my_error(m, int32(1238), int32(0), v10+int32(32))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L16
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	switch v195 & int32(1023) {
	case 0:
		goto L64
	case 1:
		goto L63
	case 2:
		goto L61
	default:
		goto L59
	}
L58:
	;
	v313 = int32(-1)
	goto L54
L59:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v301
	if v209 == int32(2) {
		goto L100
	} else {
		goto L101
	}
L60:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v225 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L61:
	;
	if v209 == int32(2) {
		goto L59
	} else {
		goto L69
	}
L62:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 28, 4)))
	v218 = m.T0[v217].(func(*base.Module, int32, int32) int32)(m, v194, l1)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L16
	} else {
		goto L67
	}
L63:
	;
	if v209 != int32(2) {
		goto L60
	} else {
		goto L66
	}
L64:
	;
	if v209 == int32(2) {
		goto L62
	} else {
		goto L65
	}
L65:
	;
	goto L59
L66:
	;
	goto L62
L67:
	;
	if v218 == int32(0) {
		goto L60
	} else {
		goto L68
	}
L68:
	;
	v313 = int32(1)
	goto L54
L69:
	;
	goto L60
L70:
	;
	v313 = int32(0)
	goto L54
L71:
	;
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7180, 4))) = int32(10)
	v232 = l0 + int32(8)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 68, 1))))
	if v234&int32(4) != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v244 = int32(-1)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 696, 4)))
	v248 = m.T0[v247].(func(*base.Module, int32, int32) int32)(m, v233, int32(1))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L16
	} else {
		goto L77
	}
L74:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 44, 4)))
	v239 = m.T0[v238].(func(*base.Module, int32, int32, int32) int32)(m, v233, l1, v232)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L16
	} else {
		goto L75
	}
L75:
	;
	if v239 == int32(0) {
		goto L73
	} else {
		goto L76
	}
L76:
	;
	v313 = int32(-1)
	goto L54
L77:
	;
	if v248 != 0 {
		v313 = v244
		goto L54
	} else {
		goto L78
	}
L78:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 92, 4)))
	v254 = m.T0[v253].(func(*base.Module, int32) int32)(m, v251)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L16
	} else {
		goto L79
	}
L79:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 52, 4)))
	v258 = m.T0[v257].(func(*base.Module, int32) int32)(m, v254)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L16
	} else {
		goto L80
	}
L80:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 48, 4)))
	switch v260&int32(63) - int32(2) {
	case 0, 10, 11, 13, 14:
		goto L85
	case 1, 2, 3, 4, 5, 6:
		goto L87
	case 7, 8:
		goto L86
	default:
		goto L81
	case 12:
		goto L84
	}
L81:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v293
	F_my_error(m, int32(1232), int32(0), v10+int32(16))
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L16
	} else {
		goto L99
	}
L82:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(int32(3)) < base.Ui32(v276) {
		goto L93
	} else {
		goto L94
	}
L83:
	;
	v275 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 8, 2))))
	if v275 != 0 {
		goto L81
	} else {
		goto L92
	}
L84:
	;
	if base.Ui32(int32(4)) < base.Ui32(v258) {
		goto L81
	} else {
		goto L90
	}
L85:
	;
	if v258&int32(-3) != 0 {
		goto L81
	} else {
		goto L89
	}
L86:
	;
	if v258 != 0 {
		goto L81
	} else {
		goto L88
	}
L87:
	;
	switch v258 - int32(2) {
	case 0:
		goto L82
	default:
		goto L81
	case 2:
		goto L83
	}
L88:
	;
	goto L82
L89:
	;
	goto L82
L90:
	;
	if int32(1)<<(uint(v258)%32)&int32(22) != 0 {
		goto L82
	} else {
		goto L91
	}
L91:
	;
	goto L81
L92:
	;
	goto L82
L93:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v289 = F__ZN7sys_var5checkEP3THDP7set_var(m, v288, l1, l0)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L16
	} else {
		goto L98
	}
L94:
	;
	if v276 == int32(2) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 32, 4)))
	v284 = m.T0[v283].(func(*base.Module, int32, int32) int32)(m, v281, l1)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L16
	} else {
		goto L96
	}
L96:
	;
	if v284 != 0 {
		v313 = v244
		goto L54
	} else {
		goto L97
	}
L97:
	;
	goto L93
L98:
	;
	v313 = int32(0) - v289
	goto L54
L99:
	;
	v313 = v244
	goto L54
L100:
	;
	v307 = int32(1228)
	goto L102
L101:
	;
	v307 = int32(1229)
	goto L102
L102:
	;
	F_my_error(m, v307, int32(0), v10)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L16
	} else {
		goto L103
	}
L103:
	;
	v313 = int32(-1)
	goto L54
}
func F__ZN7sys_var7val_strEP6StringP3THD13enum_var_typePK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v31 int64
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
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
	var v101 int32
	_ = v101
	v7 = m.G0
	v8 = int32(18561184)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	m.T0[v11].(func(*base.Module, int32))(m, v8)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if l3 != int32(2) {
			v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 2))))
			if v18&int32(1023) != 0 {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if l3 == int32(3) {
					v50 = int32(60)
				} else {
					v50 = int32(56)
				}
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v50)), 0, 4)))
				v53 = m.T0[v52].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, l4)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					v73 = int32(m.ExcTag)
					v74 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v77 = int32(18561184)
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
					m.T0[v80].(func(*base.Module, int32))(m, v77)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v73)
							m.ExcVals[0] = uint64(v74)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v68 = v53
					v69 = F__ZN7sys_var14val_str_nolockEP6StringP3THDPKh(m, l0, l1, l2, v68)
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						v73 = int32(m.ExcTag)
						v74 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v77 = int32(18561184)
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
						m.T0[v80].(func(*base.Module, int32))(m, v77)
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v73)
								m.ExcVals[0] = uint64(v74)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v90 = int32(18561184)
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
						m.T0[v93].(func(*base.Module, int32))(m, v90)
						mBase = m.M
						v95 = m.ExcPending
						if v95 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v101 = m.ExcPending
							if v101 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return v69
						}
					}
				}
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
				if v21 != 0 {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					m.T0[v23].(func(*base.Module, int32))(m, v21)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						v73 = int32(m.ExcTag)
						v74 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v77 = int32(18561184)
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
						m.T0[v80].(func(*base.Module, int32))(m, v77)
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v73)
								m.ExcVals[0] = uint64(v74)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
						v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, l4)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							v30 = int32(m.ExcTag)
							v31 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							if v21 != 0 {
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
								m.T0[v35].(func(*base.Module, int32))(m, v21)
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v43 = m.ExcPending
									if v43 != 0 {
										v73 = int32(m.ExcTag)
										v74 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v7
										v77 = int32(18561184)
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
										m.T0[v80].(func(*base.Module, int32))(m, v77)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v88 = m.ExcPending
											if v88 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v73)
												m.ExcVals[0] = uint64(v74)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v30)
										m.ExcVals[0] = uint64(v31)
										m.ExcPending = 1
									}
									v73 = int32(m.ExcTag)
									v74 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									v77 = int32(18561184)
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
									m.T0[v80].(func(*base.Module, int32))(m, v77)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v73)
											m.ExcVals[0] = uint64(v74)
											m.ExcPending = 1
										}
										return int32(0)
									}
								}
							} else {
								{
									m.ExcTag = uint32(v30)
									m.ExcVals[0] = uint64(v31)
									m.ExcPending = 1
								}
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v77 = int32(18561184)
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
								m.T0[v80].(func(*base.Module, int32))(m, v77)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
									return int32(0)
								}
							}
						} else {
							if v21 == int32(0) {
								v68 = v28
								v69 = F__ZN7sys_var14val_str_nolockEP6StringP3THDPKh(m, l0, l1, l2, v68)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									v73 = int32(m.ExcTag)
									v74 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									v77 = int32(18561184)
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
									m.T0[v80].(func(*base.Module, int32))(m, v77)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v73)
											m.ExcVals[0] = uint64(v74)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v90 = int32(18561184)
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
									m.T0[v93].(func(*base.Module, int32))(m, v90)
									mBase = m.M
									v95 = m.ExcPending
									if v95 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										return v69
									}
								}
							} else {
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
								m.T0[v58].(func(*base.Module, int32))(m, v21)
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v66 = m.ExcPending
									if v66 != 0 {
										v73 = int32(m.ExcTag)
										v74 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v7
										v77 = int32(18561184)
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
										m.T0[v80].(func(*base.Module, int32))(m, v77)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v88 = m.ExcPending
											if v88 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v73)
												m.ExcVals[0] = uint64(v74)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v68 = v28
									v69 = F__ZN7sys_var14val_str_nolockEP6StringP3THDPKh(m, l0, l1, l2, v68)
									mBase = m.M
									v70 = m.ExcPending
									if v70 != 0 {
										v73 = int32(m.ExcTag)
										v74 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v7
										v77 = int32(18561184)
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
										m.T0[v80].(func(*base.Module, int32))(m, v77)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v88 = m.ExcPending
											if v88 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v73)
												m.ExcVals[0] = uint64(v74)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										v90 = int32(18561184)
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
										m.T0[v93].(func(*base.Module, int32))(m, v90)
										mBase = m.M
										v95 = m.ExcPending
										if v95 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v101 = m.ExcPending
											if v101 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											return v69
										}
									}
								}
							}
						}
					}
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
					v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, l4)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						v30 = int32(m.ExcTag)
						v31 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						if v21 != 0 {
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
							m.T0[v35].(func(*base.Module, int32))(m, v21)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v43 = m.ExcPending
								if v43 != 0 {
									v73 = int32(m.ExcTag)
									v74 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									v77 = int32(18561184)
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
									m.T0[v80].(func(*base.Module, int32))(m, v77)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v73)
											m.ExcVals[0] = uint64(v74)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v30)
									m.ExcVals[0] = uint64(v31)
									m.ExcPending = 1
								}
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v77 = int32(18561184)
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
								m.T0[v80].(func(*base.Module, int32))(m, v77)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
									return int32(0)
								}
							}
						} else {
							{
								m.ExcTag = uint32(v30)
								m.ExcVals[0] = uint64(v31)
								m.ExcPending = 1
							}
							v73 = int32(m.ExcTag)
							v74 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v77 = int32(18561184)
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
							m.T0[v80].(func(*base.Module, int32))(m, v77)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
								return int32(0)
							}
						}
					} else {
						if v21 == int32(0) {
							v68 = v28
							v69 = F__ZN7sys_var14val_str_nolockEP6StringP3THDPKh(m, l0, l1, l2, v68)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v77 = int32(18561184)
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
								m.T0[v80].(func(*base.Module, int32))(m, v77)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v90 = int32(18561184)
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
								m.T0[v93].(func(*base.Module, int32))(m, v90)
								mBase = m.M
								v95 = m.ExcPending
								if v95 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v101 = m.ExcPending
									if v101 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									return v69
								}
							}
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
							m.T0[v58].(func(*base.Module, int32))(m, v21)
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									v73 = int32(m.ExcTag)
									v74 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									v77 = int32(18561184)
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
									m.T0[v80].(func(*base.Module, int32))(m, v77)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v73)
											m.ExcVals[0] = uint64(v74)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v68 = v28
								v69 = F__ZN7sys_var14val_str_nolockEP6StringP3THDPKh(m, l0, l1, l2, v68)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									v73 = int32(m.ExcTag)
									v74 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									v77 = int32(18561184)
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
									m.T0[v80].(func(*base.Module, int32))(m, v77)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v73)
											m.ExcVals[0] = uint64(v74)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v90 = int32(18561184)
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
									m.T0[v93].(func(*base.Module, int32))(m, v90)
									mBase = m.M
									v95 = m.ExcPending
									if v95 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										return v69
									}
								}
							}
						}
					}
				}
			}
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
			if v21 != 0 {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				m.T0[v23].(func(*base.Module, int32))(m, v21)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					v73 = int32(m.ExcTag)
					v74 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v77 = int32(18561184)
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
					m.T0[v80].(func(*base.Module, int32))(m, v77)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v73)
							m.ExcVals[0] = uint64(v74)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
					v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, l4)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						v30 = int32(m.ExcTag)
						v31 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						if v21 != 0 {
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
							m.T0[v35].(func(*base.Module, int32))(m, v21)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v43 = m.ExcPending
								if v43 != 0 {
									v73 = int32(m.ExcTag)
									v74 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									v77 = int32(18561184)
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
									m.T0[v80].(func(*base.Module, int32))(m, v77)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v73)
											m.ExcVals[0] = uint64(v74)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v30)
									m.ExcVals[0] = uint64(v31)
									m.ExcPending = 1
								}
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v77 = int32(18561184)
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
								m.T0[v80].(func(*base.Module, int32))(m, v77)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
									return int32(0)
								}
							}
						} else {
							{
								m.ExcTag = uint32(v30)
								m.ExcVals[0] = uint64(v31)
								m.ExcPending = 1
							}
							v73 = int32(m.ExcTag)
							v74 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v77 = int32(18561184)
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
							m.T0[v80].(func(*base.Module, int32))(m, v77)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
								return int32(0)
							}
						}
					} else {
						if v21 == int32(0) {
							v68 = v28
							v69 = F__ZN7sys_var14val_str_nolockEP6StringP3THDPKh(m, l0, l1, l2, v68)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v77 = int32(18561184)
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
								m.T0[v80].(func(*base.Module, int32))(m, v77)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v90 = int32(18561184)
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
								m.T0[v93].(func(*base.Module, int32))(m, v90)
								mBase = m.M
								v95 = m.ExcPending
								if v95 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v101 = m.ExcPending
									if v101 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									return v69
								}
							}
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
							m.T0[v58].(func(*base.Module, int32))(m, v21)
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									v73 = int32(m.ExcTag)
									v74 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									v77 = int32(18561184)
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
									m.T0[v80].(func(*base.Module, int32))(m, v77)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v73)
											m.ExcVals[0] = uint64(v74)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v68 = v28
								v69 = F__ZN7sys_var14val_str_nolockEP6StringP3THDPKh(m, l0, l1, l2, v68)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									v73 = int32(m.ExcTag)
									v74 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									v77 = int32(18561184)
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
									m.T0[v80].(func(*base.Module, int32))(m, v77)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v73)
											m.ExcVals[0] = uint64(v74)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v90 = int32(18561184)
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
									m.T0[v93].(func(*base.Module, int32))(m, v90)
									mBase = m.M
									v95 = m.ExcPending
									if v95 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										return v69
									}
								}
							}
						}
					}
				}
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
				v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, l4)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					v30 = int32(m.ExcTag)
					v31 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					if v21 != 0 {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
						m.T0[v35].(func(*base.Module, int32))(m, v21)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v77 = int32(18561184)
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
								m.T0[v80].(func(*base.Module, int32))(m, v77)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v30)
								m.ExcVals[0] = uint64(v31)
								m.ExcPending = 1
							}
							v73 = int32(m.ExcTag)
							v74 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v77 = int32(18561184)
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
							m.T0[v80].(func(*base.Module, int32))(m, v77)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
								return int32(0)
							}
						}
					} else {
						{
							m.ExcTag = uint32(v30)
							m.ExcVals[0] = uint64(v31)
							m.ExcPending = 1
						}
						v73 = int32(m.ExcTag)
						v74 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v77 = int32(18561184)
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
						m.T0[v80].(func(*base.Module, int32))(m, v77)
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v73)
								m.ExcVals[0] = uint64(v74)
								m.ExcPending = 1
							}
							return int32(0)
						}
					}
				} else {
					if v21 == int32(0) {
						v68 = v28
						v69 = F__ZN7sys_var14val_str_nolockEP6StringP3THDPKh(m, l0, l1, l2, v68)
						mBase = m.M
						v70 = m.ExcPending
						if v70 != 0 {
							v73 = int32(m.ExcTag)
							v74 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v77 = int32(18561184)
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
							m.T0[v80].(func(*base.Module, int32))(m, v77)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v90 = int32(18561184)
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
							m.T0[v93].(func(*base.Module, int32))(m, v90)
							mBase = m.M
							v95 = m.ExcPending
							if v95 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return v69
							}
						}
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
						m.T0[v58].(func(*base.Module, int32))(m, v21)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v77 = int32(18561184)
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
								m.T0[v80].(func(*base.Module, int32))(m, v77)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v68 = v28
							v69 = F__ZN7sys_var14val_str_nolockEP6StringP3THDPKh(m, l0, l1, l2, v68)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v77 = int32(18561184)
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
								m.T0[v80].(func(*base.Module, int32))(m, v77)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v90 = int32(18561184)
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
								m.T0[v93].(func(*base.Module, int32))(m, v90)
								mBase = m.M
								v95 = m.ExcPending
								if v95 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v101 = m.ExcPending
									if v101 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									return v69
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN7sys_var8val_realEPbP3THD13enum_var_typePK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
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
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int64
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int64
	_ = v88
	var v90 int64
	_ = v90
	var v92 float64
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 float64
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v171 float64
	_ = v171
	var v173 int32
	_ = v173
	var v181 float64
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = int32(18561184)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	m.T0[v15].(func(*base.Module, int32))(m, v12)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return float64(0)
L2:
	;
	goto L6
L3:
	;
	goto L69
L4:
	;
	v181 = float64(0)
	goto L3
L5:
	;
	v173 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v173)
	goto L4
L6:
	;
	if l3 != int32(2) {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v171 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
	v181 = v171
	goto L3
L8:
	;
	v154 = int32(m.ExcTag)
	v155 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	goto L64
L9:
	;
	v73 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v73)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	switch v75 - int32(2) {
	case 0:
		goto L53
	case 1:
		goto L52
	case 2:
		goto L51
	case 3:
		goto L45
	case 4:
		goto L46
	default:
		goto L47
	case 7:
		goto L49
	case 8:
		goto L56
	case 9:
		goto L55
	case 10:
		goto L54
	case 15:
		goto L48
	case 16:
		goto L50
	case 20:
		goto L43
	}
L10:
	;
	if v25 == int32(0) {
		v72 = v32
		goto L9
	} else {
		goto L36
	}
L11:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l3 == int32(3) {
		goto L32
	} else {
		goto L33
	}
L12:
	;
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 2))))
	if v22&int32(1023) != 0 {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v25 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L14
L16:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	m.T0[v27].(func(*base.Module, int32))(m, v25)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L8
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	goto L20
L19:
	;
	goto L18
L20:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, l4)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v34 = int32(m.ExcTag)
	v35 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	if v25 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L10
L24:
	;
	goto L27
L25:
	;
	goto L26
L26:
	;
	{
		m.ExcTag = uint32(v34)
		m.ExcVals[0] = uint64(v35)
		m.ExcPending = 1
	}
	goto L8
L27:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	m.T0[v39].(func(*base.Module, int32))(m, v25)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L26
L29:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L8
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	v54 = int32(60)
	goto L34
L33:
	;
	v54 = int32(56)
	goto L34
L34:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v54)), 0, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, l4)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L8
	} else {
		goto L35
	}
L35:
	;
	v72 = v57
	goto L9
L36:
	;
	goto L37
L37:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
	m.T0[v62].(func(*base.Module, int32))(m, v25)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v72 = v32
	goto L9
L39:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L8
	} else {
		goto L41
	}
L40:
	;
	goto L38
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
	v117 = m.T0[v116].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L8
	} else {
		goto L61
	}
L43:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v109 = base.B2i32(v107 == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v109)
	if v107 == int32(0) {
		goto L4
	} else {
		goto L60
	}
L44:
	;
	v105 = F_strlen(m, v104)
	mBase = m.M
	v113 = v105
	v114 = v104
	goto L42
L45:
	;
	if v72 == int32(0) {
		goto L5
	} else {
		goto L59
	}
L46:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	if v101 != 0 {
		v104 = v101
		goto L44
	} else {
		goto L58
	}
L47:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v95
	F_my_error(m, int32(1233), int32(0), v10)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L8
	} else {
		goto L57
	}
L48:
	;
	v93 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	v181 = base.F64_convert_i32_s(v93)
	goto L3
L49:
	;
	v92 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	v181 = v92
	goto L3
L50:
	;
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	v181 = base.F64_convert_i64_u(v90)
	goto L3
L51:
	;
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	v181 = base.F64_convert_i64_u(v88)
	goto L3
L52:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v181 = base.F64_convert_i32_u(v86)
	goto L3
L53:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v181 = base.F64_convert_i32_u(v84)
	goto L3
L54:
	;
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	v181 = base.F64_convert_i64_s(v82)
	goto L3
L55:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v181 = base.F64_convert_i32_s(v80)
	goto L3
L56:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v181 = base.F64_convert_i32_s(v78)
	goto L3
L57:
	;
	goto L4
L58:
	;
	goto L5
L59:
	;
	v104 = v72
	goto L44
L60:
	;
	v113 = v106
	v114 = v107
	goto L42
L61:
	;
	v120 = v10 + int32(8)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 104, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 72, 4)))
	v127 = m.T0[v126].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v117, v114, v113, v120, v120|int32(4))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L8
	} else {
		goto L62
	}
L62:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8))) = v127
	v130 = int32(8780385)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v130
	v132 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 46, 2))) = uint16(v132)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v137 = int32(0)
	v139 = base.B2i32(v114 == v134) | base.B2i32(v136 != v137)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 1))) = uint8(v139)
	v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 46, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 2))) = uint16(v141)
	F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v10+int32(8), v137, v10+int32(6), v130, v117, v114, v113)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L8
	} else {
		goto L63
	}
L63:
	;
	goto L7
L64:
	;
	v158 = int32(18561184)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 8, 4)))
	m.T0[v161].(func(*base.Module, int32))(m, v158)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	{
		m.ExcTag = uint32(v154)
		m.ExcVals[0] = uint64(v155)
		m.ExcPending = 1
	}
	goto L1
L66:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L1
	} else {
		goto L68
	}
L67:
	;
	goto L65
L68:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L69:
	;
	v182 = int32(18561184)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561184, 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 8, 4)))
	m.T0[v185].(func(*base.Module, int32))(m, v182)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	m.G0 = v10 + int32(48)
	return v181
L71:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L1
	} else {
		goto L73
	}
L72:
	;
	goto L70
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
