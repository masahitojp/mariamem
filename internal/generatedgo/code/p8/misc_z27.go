package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v24 int32
	_ = v24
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
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	if base.Ui32(l4) < base.Ui32(int32(-2)) {
		if l1 != l2 {
			v13 = base.I32_rem_u_s(l3, l2)
			if v13 != 0 {
				v14 = l3 & int32(3)
			} else {
				v14 = int32(0)
			}
			if v14 != 0 {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8889329), int32(8704908), int32(60))
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v15 = int32(16)
				v20 = F_get_charset(m, int32(base.Ui32(l0)>>(uint(v15)%32))&int32(32767), v15)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 88, 4)))
					if base.Ui32(int32(2)) <= base.Ui32(v24) {
						v28 = base.I32_div_u_s(l3, v24)
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 104, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
						v31 = m.T0[v30].(func(*base.Module, int32, int32, int32, int32) int32)(m, v20, l5, l4+l5, v28)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							if base.Ui32(v31) < base.Ui32(l4) {
								v34 = v31
							} else {
								v34 = l4
							}
							v38 = v34
							return v38
						}
					} else {
						if base.Ui32(l4) < base.Ui32(l3) {
							v36 = l4
						} else {
							v36 = l3
						}
						v38 = v36
						return v38
					}
				}
			}
		} else {
			if base.Ui32(l3) < base.Ui32(l4) {
				v41 = l3
			} else {
				v41 = l4
			}
			return v41
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8875250), int32(8704908), int32(56))
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__Z27fil_space_create_crypt_data16fil_encryption_tj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v31 int32
	_ = v31
	var v36 int64
	_ = v36
	var v40 int64
	_ = v40
	var v44 int64
	_ = v44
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	v6 = F___wrap_calloc(m, int32(1), int32(176))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 80, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = l0
			v13 = F_my_random_bytes(m, v6, int32(16))
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 124, 4))) = int32(0)
				v23 = m.G0
				v25 = v23 - int32(32)
				v27 = v25 + int32(16)
				v28 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = v28
				v31 = v25 + int32(24)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8))) = v28
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 8))) = v28
				v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(100))), 0, 8))) = v36
				v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(108))), 0, 8))) = v40
				v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(116))), 0, 8))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 88, 4))) = int32(12465)
				if l0 != int32(2) {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586848, 0, 4)))
					if v54|l0 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 84, 4))) = int32(1)
						v61 = int32(-1)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 128, 4)))
						if v62 != v61 {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 80, 4)))
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749904, 0, 4)))
							v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v65)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return int32(0)
							} else {
								v72 = base.AtomicLoad32_8u(m, int32(27586864), int32(0))
								if v72 != 0 {
								} else {
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586860, 0, 4)))
									if base.Ui32(v68) <= base.Ui32(v74) {
									} else {
										v77 = int32(1)
										base.AtomicStore32_8(m, int32(27586864), int32(0), v77)
									}
								}
								v83 = base.AtomicRmwAdd32(m, int32(27709440), int32(0), int32(1))
								v84 = v68
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 92, 4))) = v84
								v86 = v84
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 128, 4))) = v86
								return v6
							}
						} else {
							v84 = v61
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 92, 4))) = v84
							v86 = v84
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 128, 4))) = v86
							return v6
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 84, 4))) = int32(0)
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 92, 4)))
						v86 = v58
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 128, 4))) = v86
						return v6
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 84, 4))) = int32(0)
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 92, 4)))
					v86 = v58
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 128, 4))) = v86
					return v6
				}
			}
		} else {
			return v6
		}
	}
}
func F__Z27log_write_and_flush_preparev(m *base.Module) {
	var v2 int32
	_ = v2
	var v5 int64
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	v2 = m.G0
	goto L1
L1:
	;
	goto L4
L3:
	;
	m.ExcPending = 0
	m.G0 = v2
	F__ZSt9terminatev(m)
	v27 = m.ExcPending
	if v27 != 0 {
		goto L14
	} else {
		goto L15
	}
L4:
	;
	v5 = F__Z11log_get_lsnv(m)
	v6 = m.ExcPending
	if v6 != 0 {
		goto L3
	} else {
		goto L6
	}
L5:
	;
	goto L9
L6:
	;
	v10 = F__ZN17group_commit_lock7acquireEyPK19completion_callback(m, int32(27743872), v5+int64(1), int32(0))
	v11 = m.ExcPending
	if v11 != 0 {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	if v10 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	v14 = F__Z11log_get_lsnv(m)
	v15 = m.ExcPending
	if v15 != 0 {
		goto L3
	} else {
		goto L11
	}
L10:
	;
	return
L11:
	;
	v19 = F__ZN17group_commit_lock7acquireEyPK19completion_callback(m, int32(27743936), v14+int64(1), int32(0))
	v20 = m.ExcPending
	if v20 != 0 {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	if v19 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	goto L10
L14:
	;
	return
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v81 int32
	_ = v81
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm(m, l0, l1, l2, int32(8), int32(6), int32(0))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L19
	} else {
		goto L21
	}
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 4)))
	if v14 == int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v22 = v18
	v23 = v14
	goto L5
L5:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v29 == int32(0) {
		v52 = v28
		v53 = v29
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v58 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v58)), 0, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(4))), 0, 4))) = l2
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(20))), 0, 4)))
	F__Z18sym_tab_rebind_litP10sym_node_tPKvm(m, v67, l2, v58)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L19
	} else {
		goto L20
	}
L7:
	;
	if v53-v52 != 0 {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	goto L7
L9:
	;
	if v28 != v29 {
		v52 = v28
		v53 = v29
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v33 = int32(1)
	v37 = v25 + v33
	v38 = l1 + v33
	goto L11
L11:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v42 == int32(0) {
		v52 = v41
		v53 = v42
		goto L8
	} else {
		goto L13
	}
L12:
	;
	v52 = v41
	v53 = v42
	goto L8
L13:
	;
	v45 = int32(1)
	if v41 == v42 {
		v37 = v37 + v45
		v38 = v38 + v45
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	v57 = v23 - int32(1)
	if v57 != 0 {
		v22 = v22 + v17
		v23 = v57
		goto L5
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	goto L6
L18:
	;
	goto L1
L19:
	;
	return
L20:
	;
	return
L21:
	;
	return
}
