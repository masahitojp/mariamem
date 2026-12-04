package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN5trx_t15rollback_finishEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int64
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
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
	var v82 int32
	_ = v82
	v2 = int32(0)
	v5 = m.G0
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1595, 1))) = uint8(v2)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4)))
	if v8 == v2 {
		F__ZN5trx_t6commitEv(m, l0)
		mBase = m.M
		v82 = m.ExcPending
		if v82 != 0 {
			return int32(0)
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 8))) = int64(0)
			return base.B2i32(v8 == int32(0))
		}
	} else {
		if v8 != int32(12) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8790119), int32(8704175), int32(74))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				m.ExcPending = 0
				m.G0 = v5
				F__ZSt9terminatev(m)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746559, 0, 1))))
			if v19 == int32(1) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8498345), int32(8704175), int32(76))
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					m.ExcPending = 0
					m.G0 = v5
					F__ZSt9terminatev(m)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1532, 4)))
				if v27 != 0 {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 4)))
					F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m, v28-int32(-64), v27)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						m.ExcPending = 0
						m.G0 = v5
						F__ZSt9terminatev(m)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1532, 4)))
						if v33 == int32(0) {
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v37 == int32(0) {
							} else {
								v41 = F_malloc_usable_size(m, v33)
								mBase = m.M
								v44 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v41))
							}
						}
						F_dlfree(m, v33)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1532, 4))) = int32(0)
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1540, 4)))
						if v48 == int32(0) {
							F__ZN5trx_t6commitEv(m, l0)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								return int32(0)
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 8))) = int64(0)
								return base.B2i32(v8 == int32(0))
							}
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1536, 4)))
							F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m, v51-int32(-64), v48)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								m.ExcPending = 0
								m.G0 = v5
								F__ZSt9terminatev(m)
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1540, 4)))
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
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1540, 4))) = int32(0)
								F__ZN5trx_t6commitEv(m, l0)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									return int32(0)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 8))) = int64(0)
									return base.B2i32(v8 == int32(0))
								}
							}
						}
					}
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1540, 4)))
					if v48 == int32(0) {
						F__ZN5trx_t6commitEv(m, l0)
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
							return int32(0)
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 8))) = int64(0)
							return base.B2i32(v8 == int32(0))
						}
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1536, 4)))
						F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m, v51-int32(-64), v48)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							m.ExcPending = 0
							m.G0 = v5
							F__ZSt9terminatev(m)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1540, 4)))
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
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1540, 4))) = int32(0)
							F__ZN5trx_t6commitEv(m, l0)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								return int32(0)
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 8))) = int64(0)
								return base.B2i32(v8 == int32(0))
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN5trx_t21drop_table_statisticsERK12table_name_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(416)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v11 = F_strstr(m, v9, int32(8707852))
	mBase = m.M
	if v11 != 0 {
		v98 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v7 + int32(416)
	return v98
L2:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8464872, 0, 1))))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	if v16 == int32(0) {
		v39 = v15
		v40 = v16
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v40-v39 == int32(0) {
		v98 = v3
		goto L1
	} else {
		goto L11
	}
L4:
	;
	goto L3
L5:
	;
	if v15 != v16 {
		v39 = v15
		v40 = v16
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v24 = v9 + int32(1)
	v25 = int32(8464873)
	goto L7
L7:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v29 == int32(0) {
		v39 = v28
		v40 = v29
		goto L4
	} else {
		goto L9
	}
L8:
	;
	v39 = v28
	v40 = v29
	goto L4
L9:
	;
	v32 = int32(1)
	if v28 == v29 {
		v24 = v24 + v32
		v25 = v25 + v32
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8464794, 0, 1))))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	if v48 == int32(0) {
		v71 = v47
		v72 = v48
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v72-v71 == int32(0) {
		v98 = v3
		goto L1
	} else {
		goto L20
	}
L13:
	;
	goto L12
L14:
	;
	if v47 != v48 {
		v71 = v47
		v72 = v48
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v56 = v9 + int32(1)
	v57 = int32(8464795)
	goto L16
L16:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	if v61 == int32(0) {
		v71 = v60
		v72 = v61
		goto L13
	} else {
		goto L18
	}
L17:
	;
	v71 = v60
	v72 = v61
	goto L13
L18:
	;
	v64 = int32(1)
	if v60 == v61 {
		v56 = v56 + v64
		v57 = v57 + v64
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	F__Z12dict_fs2utf8PKcPcmS1_m(m, v9, v7+int32(208), v7)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	return int32(0)
L22:
	;
	v84 = F__Z34dict_stats_delete_from_table_statsPKcS0_P5trx_t(m, v7+int32(208), v7, l0)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	if v84 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v89 = base.B2i32(v84 != int32(47))
	goto L26
L25:
	;
	v89 = int32(0)
	goto L26
L26:
	;
	if v89 != 0 {
		v98 = v84
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v92 = F__Z34dict_stats_delete_from_index_statsPKcS0_P5trx_t(m, v7+int32(208), v7, l0)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L21
	} else {
		goto L28
	}
L28:
	;
	if v92 != int32(47) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v97 = v92
	goto L31
L30:
	;
	v97 = int32(0)
	goto L31
L31:
	;
	v98 = v97
	goto L1
}
func F__ZN5trx_t6commitEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1438, 1))) = uint8(v2)
	F__ZN5trx_t14commit_persistEv(m, l0)
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		F__ZN5trx_t14commit_cleanupEv(m, l0)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN5trx_t8rollbackEPKy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4)))))
	switch v4 {
	case 0:
		v8 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = v8
		return v8
	case 1:
		v5 = int32(0)
		atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4))), uint32(v5))
		v8 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = v8
		return v8
	default:
		v12 = F__ZN5trx_t12rollback_lowEPKy(m, l0, l1)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			return v12
		}
	}
}
