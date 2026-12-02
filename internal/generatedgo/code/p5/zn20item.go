package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20Item_direct_view_ref13save_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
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
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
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
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v6 == int32(1) {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		if v19 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
			if v20 != 0 {
				v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 102, 1))))
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
				v26 = v21 & v22
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
				v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 506, 1))))
				v26 = v25
			}
			if v26&int32(255) != 0 {
				v29 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v29)
				v31 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l1, l2)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					return v31
				}
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v34 != 0 {
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
					v39 = v35 & (v36 ^ int32(-1))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v39)
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
					v42 = v41
				} else {
					v42 = v19
				}
				v43 = F__Z10field_convP5FieldS0_(m, l1, v42)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					v45 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v45)
					return v43
				}
			}
		} else {
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 64, 4)))
			v52 = m.T0[v51].(func(*base.Module, int32, int32, int32) int32)(m, v49, l1, l2)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return int32(0)
			} else {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
				v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v56)
				return v52
			}
		}
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 506, 1))))
		if v9 != int32(1) {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			if v19 != 0 {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
				if v20 != 0 {
					v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 102, 1))))
					v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
					v26 = v21 & v22
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
					v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 506, 1))))
					v26 = v25
				}
				if v26&int32(255) != 0 {
					v29 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v29)
					v31 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l1, l2)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						return v31
					}
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if v34 != 0 {
						v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
						v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
						v39 = v35 & (v36 ^ int32(-1))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v39)
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						v42 = v41
					} else {
						v42 = v19
					}
					v43 = F__Z10field_convP5FieldS0_(m, l1, v42)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						v45 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v45)
						return v43
					}
				}
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 64, 4)))
				v52 = m.T0[v51].(func(*base.Module, int32, int32, int32) int32)(m, v49, l1, l2)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					return int32(0)
				} else {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
					v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 74, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v56)
					return v52
				}
			}
		} else {
			v12 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v12)
			v14 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l1, l2)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				return v14
			}
		}
	}
}
func F__ZN20Item_direct_view_ref18get_tmp_table_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v44 int64
	_ = v44
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 284, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 388, 4)))
			v13 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, l0, l1)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				return v13
			}
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			if v16 == int32(0) {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 400, 4)))
				v23 = m.T0[v22].(func(*base.Module, int32, int32) int32)(m, v20, l1)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					v42 = v23
					v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 8))) = v44
					return v42
				}
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v27 = F_alloc_root(m, v25, int32(176))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
					v36 = F__ZN10Item_fieldC2EP3THDP5Field(m, v27, l1, v35)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 120, 8))) = v38
						v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 112, 8))) = v40
						v42 = v36
						v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 8))) = v44
						return v42
					}
				}
			}
		}
	}
}
func F__ZN20Item_direct_view_ref20save_in_result_fieldEb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v4 == int32(1) {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32, int32, int32) int32)(m, v21, v22, l1)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return
		} else {
			return
		}
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 506, 1))))
		if v7 != int32(1) {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 4)))
			v25 = m.T0[v24].(func(*base.Module, int32, int32, int32) int32)(m, v21, v22, l1)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return
			} else {
				return
			}
		} else {
			v10 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v10)
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
			if v13 == int32(0) {
				return
			} else {
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 102, 1))))
				v18 = v16 | v17
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v18)
				return
			}
		}
	}
}
func F__ZN20Item_direct_view_ref8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17, v17__h uint64
	_, _ = v17, v17__h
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
	v6, v6__h = 0x0, 0x0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v7 == int32(1) {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 332, 4)))
		v28 = m.T0[v27].(func(*base.Module, int32, int32, int32, int32) int32)(m, v25, l1, l2, l3)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
			return v28
		}
	} else {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 506, 1))))
		if v10 != int32(1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 332, 4)))
			v28 = m.T0[v27].(func(*base.Module, int32, int32, int32, int32) int32)(m, v25, l1, l2, l3)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
				return v28
			}
		} else {
			v13 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v13)
			v15 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v15
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l2, int32(16), v17, v17__h)
			base.Simd_p_v128_store(m, l2, v15, v6, v6__h)
			return v13
		}
	}
}
func F__ZN20Item_direct_view_ref8val_boolEv(m *base.Module, l0 int32) int32 {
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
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
	v5 = int32(1)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v6 != v5 {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 506, 1))))
		if v9 != 0 {
			v21 = v5
			v22 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v21)
			return v22
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 4)))
			v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v11)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 74, 1))))
				v21 = v20
				v22 = v14
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v21)
				return v22
			}
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 74, 1))))
			v21 = v20
			v22 = v14
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v21)
			return v22
		}
	}
}
func F__ZN20Item_func_as_geojson18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	v3 = m.G1
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(372))), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2500, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(957777707014)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16777216)
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v15 = v13 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v15)
	return int32(0)
}
func F__ZN20Item_func_convexhull7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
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
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 float64
	_ = v70
	var v71 float64
	_ = v71
	var v72 float64
	_ = v72
	var v73 float64
	_ = v73
	var v75 float64
	_ = v75
	var v76 float64
	_ = v76
	var v77 float64
	_ = v77
	var v79 float64
	_ = v79
	var v80 float64
	_ = v80
	var v81 float64
	_ = v81
	var v83 float64
	_ = v83
	var v85 float64
	_ = v85
	var v93 float64
	_ = v93
	var v95 float64
	_ = v95
	var v102 float64
	_ = v102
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
	var v119 int32
	_ = v119
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var __phi426 int32
	_ = __phi426
	var v427 int32
	_ = v427
	var __phi427 int32
	_ = __phi427
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v467 int32
	_ = v467
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var __phi477 int32
	_ = __phi477
	var v478 int32
	_ = v478
	var __phi478 int32
	_ = __phi478
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v518 int32
	_ = v518
	var v525 int32
	_ = v525
	var v529 int32
	_ = v529
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v561 int32
	_ = v561
	var v575 int32
	_ = v575
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v599 int32
	_ = v599
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v624 float64
	_ = v624
	var v625 float64
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v671 int32
	_ = v671
	var v679 int32
	_ = v679
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v713 int32
	_ = v713
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v777 int32
	_ = v777
	var v782 int32
	_ = v782
	var v791 int32
	_ = v791
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v829 int32
	_ = v829
	var v837 int32
	_ = v837
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v850 int32
	_ = v850
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v871 int32
	_ = v871
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v935 int32
	_ = v935
	var v938 int32
	_ = v938
	var v949 int32
	_ = v949
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v965 int32
	_ = v965
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v987 int32
	_ = v987
	var v990 int32
	_ = v990
	var v992 int32
	_ = v992
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1013 float64
	_ = v1013
	var v1014 float64
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018 float64
	_ = v1018
	var v1019 float64
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1037 int32
	_ = v1037
	var v1044 int32
	_ = v1044
	var v1045 float64
	_ = v1045
	var v1046 float64
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1052 int32
	_ = v1052
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1065 int32
	_ = v1065
	var v1066 float64
	_ = v1066
	var v1067 float64
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1091 int32
	_ = v1091
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1102 int32
	_ = v1102
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1128 int32
	_ = v1128
	var v1130 int32
	_ = v1130
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1148 int32
	_ = v1148
	var v1155 int32
	_ = v1155
	var v1158 int32
	_ = v1158
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1165 int32
	_ = v1165
	var v1176 int32
	_ = v1176
	var v1183 int32
	_ = v1183
	var v1184 int32
	_ = v1184
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1210 int32
	_ = v1210
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1215 int32
	_ = v1215
	var v1231 int32
	_ = v1231
	var v1232 int32
	_ = v1232
	var v1233 int32
	_ = v1233
	var v1238 int32
	_ = v1238
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1255 int32
	_ = v1255
	var v1271 int32
	_ = v1271
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	v3 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(96)
	m.G0 = v16
	v18, v18__h = 0xffefffffffffffff, 0xffefffffffffffff
	base.Simd_p_v128_store(m, v16, int32(64), v18, v18__h)
	v21, v21__h = 0x7fefffffffffffff, 0x7fefffffffffffff
	base.Simd_p_v128_store(m, v16, int32(48), v21, v21__h)
	v25 = l0 + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v3
	v32 = l0 + int32(184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = int32(16841840)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 148, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32, int32) int32)(m, v37, l0+int32(376))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 74, 1))))
	if v48 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v1278 + int32(96)
	return v1276
L4:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	v55 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v16+int32(84), v53, v54)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v1271 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v1271)
	v1276 = v3
	v1278 = v16
	goto L3
L7:
	;
	v58 = base.B2i32(v55 == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v58)
	if v55 == int32(0) {
		v1276 = v3
		v1278 = v16
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 40, 4)))
	v68 = m.T0[v67].(func(*base.Module, int32, int32, int32) int32)(m, v55, v16+int32(48), v16+int32(44))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v70 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 8)))
	v71 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8)))
	v72 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 8)))
	v73 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 8)))
	v75 = float64(0.01)
	v76 = base.F64_abs(v70)
	v77 = base.F64_abs(v71)
	if base.F64_gt(v76, v77) != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 116, 4)))
	v112 = m.T0[v111].(func(*base.Module, int32, int32) int32)(m, v55, v16+int32(12))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L1
	} else {
		goto L26
	}
L11:
	;
	v79 = v76
	goto L13
L12:
	;
	v79 = v77
	goto L13
L13:
	;
	v80 = base.F64_abs(v72)
	v81 = base.F64_abs(v73)
	if base.F64_gt(v80, v81) != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v83 = v80
	goto L16
L15:
	;
	v83 = v81
	goto L16
L16:
	;
	if base.F64_gt(v79, v83) != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v85 = v79
	goto L19
L18:
	;
	v85 = v83
	goto L19
L19:
	;
	if base.F64_gt(v85, float64(0.01)) != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v93 = v75
	goto L23
L21:
	;
	v102 = v75
	goto L22
L22:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 8))) = base.F64_div(base.F64_div(float64(1e+18), v102), float64(10))
	goto L10
L23:
	;
	v95 = base.F64_mul(v93, float64(10))
	if base.F64_lt(v95, v85) != 0 {
		v93 = v95
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v102 = v95
	goto L22
L25:
	;
	goto L24
L26:
	;
	v114 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v112 != v114))
	if v112 == v114 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v119 = int32(0)
	v131 = m.G0
	v133 = v131 - int32(768)
	m.G0 = v133
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4))) = v119
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4)))
	if v141 < int32(2) {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	v1128 = v3
	v1130 = v16
	goto L29
L29:
	;
	v1141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4)))
	if v1141 != 0 {
		goto L303
	} else {
		goto L304
	}
L30:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v616 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 4))) = v561
	if v561 != 0 {
		goto L184
	} else {
		goto L185
	}
L32:
	;
	v561 = v140
	goto L31
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 8, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4))) = v141
	v148 = v133
	v149 = v140
	v152 = v141
	goto L35
L35:
	;
	if int32(4) <= v152 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v163 = v148
	v167 = v152
	goto L40
L38:
	;
	v193 = v148
	v197 = v152
	goto L39
L39:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 48, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 48, 4)))
	if v207 != v208 {
		v224 = v208
		v225 = v207
		goto L47
	} else {
		goto L48
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(20))), 0, 4))) = int32(0)
	v182 = int32(base.Ui32(v167) >> (uint(int32(1)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(16))), 0, 4))) = v182
	v184 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+v184)), 0, 4))) = v167 - v182
	v189 = v163 + int32(12)
	if v184 <= v182 {
		v163 = v189
		v167 = v182
		goto L40
	} else {
		goto L42
	}
L41:
	;
	v193 = v189
	v197 = v182
	goto L39
L42:
	;
	goto L41
L43:
	;
	if v197 == int32(2) {
		goto L63
	} else {
		goto L64
	}
L44:
	;
	v241 = v205
	v242 = v149
	goto L43
L45:
	;
	v241 = v149
	v242 = v205
	goto L43
L46:
	;
	if int32(0) <= v214 {
		goto L44
	} else {
		goto L61
	}
L47:
	;
	if base.Ui32(v224) < base.Ui32(v225) {
		goto L56
	} else {
		goto L57
	}
L48:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 52, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 52, 4)))
	if v210 != v211 {
		v224 = v211
		v225 = v210
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 40, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 40, 4)))
	if v213 == v214 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 44, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 44, 4)))
	if v216 == v217 {
		goto L44
	} else {
		goto L53
	}
L51:
	;
	v219 = v214
	v220 = v213
	goto L52
L52:
	;
	if base.Ui32(v220) <= base.Ui32(v219) {
		goto L46
	} else {
		goto L54
	}
L53:
	;
	v219 = v217
	v220 = v216
	goto L52
L54:
	;
	if v213 < int32(0) {
		goto L44
	} else {
		goto L55
	}
L55:
	;
	goto L45
L56:
	;
	if v207 < int32(0) {
		goto L44
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	if v208 < int32(0) {
		goto L45
	} else {
		goto L60
	}
L59:
	;
	goto L45
L60:
	;
	goto L44
L61:
	;
	goto L45
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4))) = int32(0)
	v337 = v193
	v343 = v331
	goto L103
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v241
	v326 = v241
	v331 = v242
	v333 = v206
	goto L62
L64:
	;
	goto L65
L65:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 48, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 48, 4)))
	if v249 != v250 {
		v266 = v249
		v267 = v250
		goto L70
	} else {
		goto L71
	}
L66:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))) = v317
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4))) = v316
	v326 = v316
	v331 = v321
	v333 = v323
	goto L62
L67:
	;
	v316 = v206
	v317 = v241
	v321 = v242
	goto L66
L68:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 48, 4)))
	if v279 != v250 {
		v295 = v279
		v296 = v250
		goto L88
	} else {
		goto L89
	}
L69:
	;
	if int32(0) <= v256 {
		goto L67
	} else {
		goto L84
	}
L70:
	;
	if base.Ui32(v267) < base.Ui32(v266) {
		goto L79
	} else {
		goto L80
	}
L71:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 52, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 52, 4)))
	if v252 != v253 {
		v266 = v252
		v267 = v253
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 40, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 40, 4)))
	if v255 == v256 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 44, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 44, 4)))
	if v258 == v259 {
		goto L67
	} else {
		goto L76
	}
L74:
	;
	v261 = v256
	v262 = v255
	goto L75
L75:
	;
	if base.Ui32(v262) <= base.Ui32(v261) {
		goto L69
	} else {
		goto L77
	}
L76:
	;
	v261 = v259
	v262 = v258
	goto L75
L77:
	;
	if v255 < int32(0) {
		goto L67
	} else {
		goto L78
	}
L78:
	;
	goto L68
L79:
	;
	if v249 < int32(0) {
		goto L67
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	if v250 < int32(0) {
		goto L68
	} else {
		goto L83
	}
L82:
	;
	goto L68
L83:
	;
	goto L67
L84:
	;
	goto L68
L85:
	;
	v316 = v241
	v317 = v206
	v321 = v242
	goto L66
L86:
	;
	v316 = v241
	v317 = v242
	v321 = v206
	goto L66
L87:
	;
	if int32(0) <= v285 {
		goto L85
	} else {
		goto L102
	}
L88:
	;
	if base.Ui32(v296) < base.Ui32(v295) {
		goto L97
	} else {
		goto L98
	}
L89:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 52, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 52, 4)))
	if v281 != v282 {
		v295 = v281
		v296 = v282
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 40, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 40, 4)))
	if v285 == v284 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 44, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 44, 4)))
	if v287 == v288 {
		goto L85
	} else {
		goto L94
	}
L92:
	;
	v290 = v284
	v291 = v285
	goto L93
L93:
	;
	if base.Ui32(v290) <= base.Ui32(v291) {
		goto L87
	} else {
		goto L95
	}
L94:
	;
	v290 = v287
	v291 = v288
	goto L93
L95:
	;
	if v284 < int32(0) {
		goto L85
	} else {
		goto L96
	}
L96:
	;
	goto L86
L97:
	;
	if v279 < int32(0) {
		goto L85
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	if v250 < int32(0) {
		goto L86
	} else {
		goto L101
	}
L100:
	;
	goto L86
L101:
	;
	goto L85
L102:
	;
	goto L86
L103:
	;
	v350 = v337 - int32(12)
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 8, 4)))
	if v351 != int32(1) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	if v351 != 0 {
		v561 = v343
		goto L31
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 48, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 48, 4)))
	if v362 != v363 {
		v382 = v362
		v383 = v363
		goto L111
	} else {
		goto L112
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4))) = v343
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 8, 4))) = int32(1)
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337-int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 4))) = v359
	v148 = v337
	v149 = v333
	v152 = v359
	goto L35
L109:
	;
	v405 = base.B2i32(v403 <= int32(0))
	if v403 <= int32(0) {
		goto L126
	} else {
		goto L127
	}
L110:
	;
	if int32(0) <= v369 {
		goto L123
	} else {
		goto L124
	}
L111:
	;
	if base.Ui32(v383) < base.Ui32(v382) {
		v403 = v362>>(uint(int32(31))%32) | int32(1)
		goto L109
	} else {
		goto L119
	}
L112:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 52, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 52, 4)))
	if v365 != v366 {
		v382 = v365
		v383 = v366
		goto L111
	} else {
		goto L113
	}
L113:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 40, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 40, 4)))
	if v369 == v368 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 44, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 44, 4)))
	if v372 == v373 {
		v403 = int32(0)
		goto L109
	} else {
		goto L117
	}
L115:
	;
	v375 = v368
	v376 = v369
	goto L116
L116:
	;
	if base.Ui32(v375) <= base.Ui32(v376) {
		goto L110
	} else {
		goto L118
	}
L117:
	;
	v375 = v372
	v376 = v373
	goto L116
L118:
	;
	v403 = v368>>(uint(int32(31))%32) | int32(1)
	goto L109
L119:
	;
	if int32(0) <= v363 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v393 = int32(-1)
	goto L122
L121:
	;
	v393 = int32(1)
	goto L122
L122:
	;
	v403 = v393
	goto L109
L123:
	;
	v398 = int32(-1)
	goto L125
L124:
	;
	v398 = int32(1)
	goto L125
L125:
	;
	v403 = v398
	goto L109
L126:
	;
	v406 = v343
	goto L128
L127:
	;
	v406 = v361
	goto L128
L128:
	;
	if v403 <= int32(0) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v407 = v361
	goto L131
L130:
	;
	v407 = v343
	goto L131
L131:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4)))
	if v408 == int32(0) {
		v541 = v407
		v543 = v406
		goto L132
	} else {
		goto L133
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 4))) = v543
	v337 = v350
	v343 = v407
	goto L103
L133:
	;
	v412 = v407
	v413 = v408
	v414 = v406
	goto L134
L134:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 48, 4)))
	__phi426 = v412
	__phi427 = v413
	v426 = __phi426
	v427 = __phi427
	goto L136
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 4))) = v427
	v337 = v350
	v343 = v407
	goto L103
L136:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 48, 4)))
	if v438 == v424 {
		goto L141
	} else {
		goto L142
	}
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4))) = v414
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4)))
	if v473 != 0 {
		goto L160
	} else {
		goto L161
	}
L138:
	;
	goto L137
L139:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 4)))
	if v467 != 0 {
		__phi426 = v427
		__phi427 = v467
		v426 = __phi426
		v427 = __phi427
		goto L136
	} else {
		goto L159
	}
L140:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 40, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 40, 4)))
	if v450 == v451 {
		goto L150
	} else {
		goto L151
	}
L141:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 52, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 52, 4)))
	if v440 == v441 {
		goto L140
	} else {
		goto L144
	}
L142:
	;
	v443 = v424
	v444 = v438
	goto L143
L143:
	;
	if base.Ui32(v444) < base.Ui32(v443) {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	v443 = v440
	v444 = v441
	goto L143
L145:
	;
	if int32(0) <= v424 {
		goto L139
	} else {
		goto L148
	}
L146:
	;
	goto L147
L147:
	;
	if v438 < int32(0) {
		goto L139
	} else {
		goto L149
	}
L148:
	;
	goto L138
L149:
	;
	goto L138
L150:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 44, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 44, 4)))
	if v453 == v454 {
		goto L138
	} else {
		goto L153
	}
L151:
	;
	v456 = v450
	v457 = v451
	goto L152
L152:
	;
	if base.Ui32(v457) < base.Ui32(v456) {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	v456 = v453
	v457 = v454
	goto L152
L154:
	;
	if int32(0) <= v450 {
		goto L139
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	if int32(0) <= v451 {
		goto L138
	} else {
		goto L158
	}
L157:
	;
	goto L138
L158:
	;
	goto L139
L159:
	;
	v541 = v427
	v543 = v414
	goto L132
L160:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 48, 4)))
	__phi477 = v473
	__phi478 = v414
	v477 = __phi477
	v478 = __phi478
	goto L163
L161:
	;
	v529 = v414
	goto L162
L162:
	;
	goto L135
L163:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 48, 4)))
	if v488 != v474 {
		v504 = v474
		v505 = v488
		goto L169
	} else {
		goto L170
	}
L164:
	;
	v529 = v477
	goto L162
L165:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4)))
	if v525 != 0 {
		__phi477 = v525
		__phi478 = v477
		v477 = __phi477
		v478 = __phi478
		goto L163
	} else {
		goto L183
	}
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4))) = v427
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 4)))
	if v518 == int32(0) {
		v541 = v427
		v543 = v477
		goto L132
	} else {
		goto L182
	}
L167:
	;
	if v488 < int32(0) {
		goto L165
	} else {
		goto L181
	}
L168:
	;
	if int32(0) <= v494 {
		goto L166
	} else {
		goto L180
	}
L169:
	;
	if base.Ui32(v504) <= base.Ui32(v505) {
		goto L167
	} else {
		goto L178
	}
L170:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 52, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 52, 4)))
	if v490 != v491 {
		v504 = v490
		v505 = v491
		goto L169
	} else {
		goto L171
	}
L171:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 40, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 40, 4)))
	if v493 == v494 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 44, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 44, 4)))
	if v496 == v497 {
		goto L166
	} else {
		goto L175
	}
L173:
	;
	v499 = v493
	v500 = v494
	goto L174
L174:
	;
	if base.Ui32(v499) <= base.Ui32(v500) {
		goto L168
	} else {
		goto L176
	}
L175:
	;
	v499 = v496
	v500 = v497
	goto L174
L176:
	;
	if int32(0) <= v493 {
		goto L165
	} else {
		goto L177
	}
L177:
	;
	goto L166
L178:
	;
	if int32(0) <= v474 {
		goto L165
	} else {
		goto L179
	}
L179:
	;
	goto L166
L180:
	;
	goto L165
L181:
	;
	goto L166
L182:
	;
	v412 = v427
	v413 = v518
	v414 = v477
	goto L134
L183:
	;
	goto L164
L184:
	;
	v575 = v561
	goto L187
L185:
	;
	goto L186
L186:
	;
	m.G0 = v133 + int32(768)
	goto L30
L187:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 12, 4)))
	if v581 != 0 {
		goto L189
	} else {
		goto L190
	}
L188:
	;
	goto L186
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 56, 4))) = int32(0)
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 12, 4)))
	if v575 == v584 {
		goto L192
	} else {
		goto L193
	}
L190:
	;
	goto L191
L191:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 16, 4)))
	if v590 != 0 {
		goto L195
	} else {
		goto L196
	}
L192:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 12, 4))) = v586
	goto L194
L193:
	;
	goto L194
L194:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 16, 4))) = int32(0)
	goto L191
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 56, 4))) = int32(0)
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 12, 4)))
	if v575 == v593 {
		goto L198
	} else {
		goto L199
	}
L196:
	;
	goto L197
L197:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 4)))
	if v599 != 0 {
		v575 = v599
		goto L187
	} else {
		goto L201
	}
L198:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 12, 4))) = v595
	goto L200
L199:
	;
	goto L200
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 16, 4))) = int32(0)
	goto L197
L201:
	;
	goto L188
L202:
	;
	v1128 = l1
	v1130 = v16
	goto L29
L203:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519724)
	v1091 = int32(4)
	v1095 = F__ZN13Binary_string7reserveEmm(m, l1+v1091, v1091, int32(512))
	mBase = m.M
	v1096 = m.ExcPending
	if v1096 != 0 {
		goto L1
	} else {
		goto L299
	}
L204:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 4)))
	if v619 == int32(0) {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v624 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 24, 8)))
	v625 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 32, 8)))
	v626 = F__ZN21Gcalc_result_receiver12single_pointEdd(m, l0+int32(280), v624, v625)
	mBase = m.M
	v627 = m.ExcPending
	if v627 != 0 {
		goto L1
	} else {
		goto L208
	}
L206:
	;
	goto L207
L207:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	if v630 != 0 {
		goto L211
	} else {
		goto L212
	}
L208:
	;
	if v626 == int32(0) {
		goto L203
	} else {
		goto L209
	}
L209:
	;
	goto L202
L210:
	;
	if v638 != 0 {
		goto L216
	} else {
		goto L217
	}
L211:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v631
	v638 = v631
	v639 = v630
	goto L210
L212:
	;
	goto L213
L213:
	;
	v635 = F__ZN14Gcalc_dyn_list13alloc_new_blkEv(m, l0+int32(248))
	mBase = m.M
	v636 = m.ExcPending
	if v636 != 0 {
		goto L1
	} else {
		goto L214
	}
L214:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	v638 = v637
	v639 = v635
	goto L210
L215:
	;
	v647 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 8, 4))) = v647
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 8, 4))) = v647
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 4, 4))) = v616
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 4, 4))) = v616
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 4)))
	if v653 == v647 {
		goto L221
	} else {
		goto L222
	}
L216:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v640
	v646 = v638
	goto L215
L217:
	;
	goto L218
L218:
	;
	v644 = F__ZN14Gcalc_dyn_list13alloc_new_blkEv(m, l0+int32(248))
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L1
	} else {
		goto L219
	}
L219:
	;
	v646 = v644
	goto L215
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 12, 4))) = int32(0)
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 12, 4)))
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 12, 4)))
	if v1004 != 0 {
		goto L273
	} else {
		goto L274
	}
L221:
	;
	v990 = v646
	v992 = v639
	goto L220
L222:
	;
	goto L223
L223:
	;
	v657 = l0 + int32(248)
	v660 = v646
	v662 = v639
	v665 = v653
	goto L224
L224:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 8, 4)))
	if v671 == int32(0) {
		v782 = v662
		goto L229
	} else {
		goto L230
	}
L225:
	;
	v990 = v973
	v992 = v817
	goto L220
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 12, 4))) = v817
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 4, 4))) = v665
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 8, 4))) = v816
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 8, 4)))
	if v829 == int32(0) {
		v938 = v660
		goto L252
	} else {
		goto L253
	}
L227:
	;
	v809 = F__ZN14Gcalc_dyn_list13alloc_new_blkEv(m, v657)
	mBase = m.M
	v810 = m.ExcPending
	if v810 != 0 {
		goto L1
	} else {
		goto L247
	}
L228:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v807
	v816 = v797
	v817 = v798
	goto L226
L229:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	if v791 == int32(0) {
		goto L227
	} else {
		goto L246
	}
L230:
	;
	v679 = v662
	v684 = v671
	v685 = v662 + int32(8)
	goto L231
L231:
	;
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 4, 4)))
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 4, 4)))
	v692 = m.G0
	v694 = v692 + int32(-64)
	m.G0 = v694
	v697 = v692 + int32(-40)
	v698 = int32(2)
	v699 = int32(40)
	v700 = v690 + v699
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v697, v698, v700, v689+v699)
	mBase = m.M
	v705 = v692 + int32(-48)
	v707 = int32(48)
	v708 = v690 + v707
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v705, v698, v708, v689+v707)
	mBase = m.M
	v713 = v692 + int32(-56)
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v713, v698, v665+v699, v700)
	mBase = m.M
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v694, v698, v665+v707, v708)
	mBase = m.M
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v692+int32(-16), v697, v694)
	mBase = m.M
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v692+int32(-32), v705, v713)
	mBase = m.M
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 48, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 32, 4)))
	if v738 != v739 {
		v751 = v738
		v752 = v739
		goto L235
	} else {
		goto L236
	}
L232:
	;
	v797 = v773
	v798 = v679
	goto L228
L233:
	;
	if v765 < int32(0) {
		v782 = v679
		goto L229
	} else {
		goto L244
	}
L234:
	;
	m.G0 = v694 - int32(-64)
	goto L233
L235:
	;
	if base.Ui32(v752) < base.Ui32(v751) {
		v765 = v738>>(uint(int32(31))%32) | int32(1)
		goto L234
	} else {
		goto L240
	}
L236:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 52, 4)))
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 36, 4)))
	if v741 != v742 {
		v751 = v741
		v752 = v742
		goto L235
	} else {
		goto L237
	}
L237:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 56, 4)))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 40, 4)))
	if v744 != v745 {
		v751 = v744
		v752 = v745
		goto L235
	} else {
		goto L238
	}
L238:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 60, 4)))
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 44, 4)))
	if v748 == v749 {
		v765 = int32(0)
		goto L234
	} else {
		goto L239
	}
L239:
	;
	v751 = v748
	v752 = v749
	goto L235
L240:
	;
	if int32(0) <= v739 {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	v762 = int32(-1)
	goto L243
L242:
	;
	v762 = int32(1)
	goto L243
L243:
	;
	v765 = v762
	goto L234
L244:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 4))) = v771
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v679
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 8, 4)))
	if v777 != 0 {
		v679 = v773
		v684 = v777
		v685 = v773 + int32(8)
		goto L231
	} else {
		goto L245
	}
L245:
	;
	goto L232
L246:
	;
	v797 = v782
	v798 = v791
	goto L228
L247:
	;
	if v809 == int32(0) {
		goto L202
	} else {
		goto L248
	}
L248:
	;
	v816 = v782
	v817 = v809
	goto L226
L249:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974)), 12, 4))) = v973
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 4, 4))) = v665
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 8, 4))) = v974
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 4)))
	if v987 != 0 {
		v660 = v973
		v662 = v817
		v665 = v987
		goto L224
	} else {
		goto L272
	}
L250:
	;
	v967 = F__ZN14Gcalc_dyn_list13alloc_new_blkEv(m, v657)
	mBase = m.M
	v968 = m.ExcPending
	if v968 != 0 {
		goto L1
	} else {
		goto L270
	}
L251:
	;
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v965
	v973 = v954
	v974 = v955
	goto L249
L252:
	;
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	if v949 == int32(0) {
		goto L250
	} else {
		goto L269
	}
L253:
	;
	v837 = v660
	v842 = v829
	v843 = v660 + int32(8)
	goto L254
L254:
	;
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842)), 4, 4)))
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 4, 4)))
	v850 = m.G0
	v852 = v850 + int32(-64)
	m.G0 = v852
	v855 = v850 + int32(-40)
	v856 = int32(2)
	v857 = int32(40)
	v858 = v848 + v857
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v855, v856, v858, v847+v857)
	mBase = m.M
	v863 = v850 + int32(-48)
	v865 = int32(48)
	v866 = v848 + v865
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v863, v856, v866, v847+v865)
	mBase = m.M
	v871 = v850 + int32(-56)
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v871, v856, v665+v857, v858)
	mBase = m.M
	F__Z15gcalc_sub_coordPjiPKjS1_(m, v852, v856, v665+v865, v866)
	mBase = m.M
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v850+int32(-16), v855, v852)
	mBase = m.M
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v850+int32(-32), v863, v871)
	mBase = m.M
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 48, 4)))
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 32, 4)))
	if v896 != v897 {
		v909 = v896
		v910 = v897
		goto L258
	} else {
		goto L259
	}
L255:
	;
	v954 = v837
	v955 = v931
	goto L251
L256:
	;
	if int32(0) < v923 {
		v938 = v837
		goto L252
	} else {
		goto L267
	}
L257:
	;
	m.G0 = v852 - int32(-64)
	goto L256
L258:
	;
	if base.Ui32(v910) < base.Ui32(v909) {
		v923 = v896>>(uint(int32(31))%32) | int32(1)
		goto L257
	} else {
		goto L263
	}
L259:
	;
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 52, 4)))
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 36, 4)))
	if v899 != v900 {
		v909 = v899
		v910 = v900
		goto L258
	} else {
		goto L260
	}
L260:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 56, 4)))
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 40, 4)))
	if v902 != v903 {
		v909 = v902
		v910 = v903
		goto L258
	} else {
		goto L261
	}
L261:
	;
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 60, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v852)), 44, 4)))
	if v906 == v907 {
		v923 = int32(0)
		goto L257
	} else {
		goto L262
	}
L262:
	;
	v909 = v906
	v910 = v907
	goto L258
L263:
	;
	if int32(0) <= v897 {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v920 = int32(-1)
	goto L266
L265:
	;
	v920 = int32(1)
	goto L266
L266:
	;
	v923 = v920
	goto L257
L267:
	;
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 0, 4))) = v929
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v837
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v931)), 8, 4)))
	if v935 != 0 {
		v837 = v931
		v842 = v935
		v843 = v931 + int32(8)
		goto L254
	} else {
		goto L268
	}
L268:
	;
	goto L255
L269:
	;
	v954 = v949
	v955 = v938
	goto L251
L270:
	;
	if v967 == int32(0) {
		goto L202
	} else {
		goto L271
	}
L271:
	;
	v973 = v967
	v974 = v938
	goto L249
L272:
	;
	goto L225
L273:
	;
	v1027 = l0 + int32(280)
	v1029 = F__ZN21Gcalc_result_receiver11start_shapeEN14Gcalc_function10shape_typeE(m, v1027, int32(2))
	mBase = m.M
	v1030 = m.ExcPending
	if v1030 != 0 {
		goto L1
	} else {
		goto L284
	}
L274:
	;
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 8, 4)))
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 8, 4)))
	if v1006 != 0 {
		goto L273
	} else {
		goto L275
	}
L275:
	;
	v1008 = l0 + int32(280)
	v1010 = F__ZN21Gcalc_result_receiver11start_shapeEN14Gcalc_function10shape_typeE(m, v1008, int32(1))
	mBase = m.M
	v1011 = m.ExcPending
	if v1011 != 0 {
		goto L1
	} else {
		goto L276
	}
L276:
	;
	if v1010 != 0 {
		goto L202
	} else {
		goto L277
	}
L277:
	;
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 4, 4)))
	v1013 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 24, 8)))
	v1014 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 32, 8)))
	v1015 = F__ZN21Gcalc_result_receiver9add_pointEdd(m, v1008, v1013, v1014)
	mBase = m.M
	v1016 = m.ExcPending
	if v1016 != 0 {
		goto L1
	} else {
		goto L278
	}
L278:
	;
	if v1015 != 0 {
		goto L202
	} else {
		goto L279
	}
L279:
	;
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 4, 4)))
	v1018 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 24, 8)))
	v1019 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 32, 8)))
	v1020 = F__ZN21Gcalc_result_receiver9add_pointEdd(m, v1008, v1018, v1019)
	mBase = m.M
	v1021 = m.ExcPending
	if v1021 != 0 {
		goto L1
	} else {
		goto L280
	}
L280:
	;
	if v1020 != 0 {
		goto L202
	} else {
		goto L281
	}
L281:
	;
	v1022 = F__ZN21Gcalc_result_receiver14complete_shapeEv(m, v1008)
	mBase = m.M
	v1023 = m.ExcPending
	if v1023 != 0 {
		goto L1
	} else {
		goto L282
	}
L282:
	;
	if v1022 == int32(0) {
		goto L203
	} else {
		goto L283
	}
L283:
	;
	goto L202
L284:
	;
	if v1029 != 0 {
		goto L202
	} else {
		goto L285
	}
L285:
	;
	v1037 = v639
	goto L286
L286:
	;
	v1044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037)), 4, 4)))
	v1045 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1044)), 24, 8)))
	v1046 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1044)), 32, 8)))
	v1047 = F__ZN21Gcalc_result_receiver9add_pointEdd(m, v1027, v1045, v1046)
	mBase = m.M
	v1048 = m.ExcPending
	if v1048 != 0 {
		goto L1
	} else {
		goto L288
	}
L287:
	;
	v1052 = v990
	goto L291
L288:
	;
	if v1047 != 0 {
		goto L202
	} else {
		goto L289
	}
L289:
	;
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037)), 12, 4)))
	if v1049 != 0 {
		v1037 = v1049
		goto L286
	} else {
		goto L290
	}
L290:
	;
	goto L287
L291:
	;
	v1063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 8, 4)))
	v1064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 8, 4)))
	if v1064 != 0 {
		goto L293
	} else {
		goto L294
	}
L292:
	;
	v1072 = F__ZN21Gcalc_result_receiver14complete_shapeEv(m, v1027)
	mBase = m.M
	v1073 = m.ExcPending
	if v1073 != 0 {
		goto L1
	} else {
		goto L298
	}
L293:
	;
	v1065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 4, 4)))
	v1066 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065)), 24, 8)))
	v1067 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065)), 32, 8)))
	v1068 = F__ZN21Gcalc_result_receiver9add_pointEdd(m, v1027, v1066, v1067)
	mBase = m.M
	v1069 = m.ExcPending
	if v1069 != 0 {
		goto L1
	} else {
		goto L296
	}
L294:
	;
	goto L295
L295:
	;
	goto L292
L296:
	;
	if v1068 == int32(0) {
		v1052 = v1063
		goto L291
	} else {
		goto L297
	}
L297:
	;
	goto L202
L298:
	;
	goto L203
L299:
	;
	if v1095 != 0 {
		goto L202
	} else {
		goto L300
	}
L300:
	;
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097+v1098)), 0, 4))) = int32(0)
	v1102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v1102 + int32(4)
	v1110 = F__ZN8Geometry20create_from_opresultEP15Geometry_bufferP6StringR21Gcalc_result_receiver(m, v16+int32(84), l1, l0+int32(280))
	mBase = m.M
	v1111 = m.ExcPending
	if v1111 != 0 {
		goto L1
	} else {
		goto L301
	}
L301:
	;
	goto L202
L302:
	;
	v1176 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4))) = v1176
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = v1176
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 60, 4))) = v1176
	goto L316
L303:
	;
	v1142 = m.G0
	v1144 = v1142 - int32(16)
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4)))
	if v1145 != 0 {
		goto L306
	} else {
		goto L307
	}
L304:
	;
	goto L305
L305:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4))) = v25 + int32(40)
	goto L302
L306:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1145)), 0, 4))) = int32(0)
	goto L308
L307:
	;
	goto L308
L308:
	;
	v1148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1144)), 12, 4))) = v1148
	if v1148 == int32(0) {
		goto L310
	} else {
		goto L311
	}
L309:
	;
	v1163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 0, 4))) = v1163
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1144)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4))) = v1165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4))) = int32(0)
	goto L305
L310:
	;
	v1162 = v1144 + int32(12)
	goto L309
L311:
	;
	goto L312
L312:
	;
	v1155 = v1148
	goto L313
L313:
	;
	v1158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 0, 4)))
	if v1158 != 0 {
		v1155 = v1158
		goto L313
	} else {
		goto L315
	}
L314:
	;
	v1162 = v1155
	goto L309
L315:
	;
	goto L314
L316:
	;
	v1183 = l0 + int32(280)
	v1184 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 32, 1))) = uint8(v1184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 8, 4))) = v1184
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 36, 8))) = int64(0)
	goto L317
L317:
	;
	v1191 = l0 + int32(248)
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 0, 4))) = int32(0)
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 12, 4)))
	if v1195 != 0 {
		goto L318
	} else {
		goto L319
	}
L318:
	;
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 0, 4)))
	if v1196 != 0 {
		goto L321
	} else {
		goto L322
	}
L319:
	;
	goto L320
L320:
	;
	v1276 = v1128
	v1278 = v1130
	goto L3
L321:
	;
	v1197 = v1196
	goto L324
L322:
	;
	v1215 = v1195
	goto L323
L323:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 16, 4))) = v1215
	v1231 = v1215 + int32(8)
	v1232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 4, 4)))
	v1233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 8, 4)))
	v1238 = v1231
	goto L328
L324:
	;
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 0, 4)))
	F_my_free(m, v1197)
	mBase = m.M
	v1212 = m.ExcPending
	if v1212 != 0 {
		goto L1
	} else {
		goto L326
	}
L325:
	;
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 12, 4)))
	v1215 = v1213
	goto L323
L326:
	;
	if v1210 != 0 {
		v1197 = v1210
		goto L324
	} else {
		goto L327
	}
L327:
	;
	goto L325
L328:
	;
	v1251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 4, 4)))
	v1252 = v1238 + v1251
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1238)), 0, 4))) = v1252
	if base.Ui32(v1252) < base.Ui32(v1231+v1232*(v1233-int32(1))) {
		v1238 = v1252
		goto L328
	} else {
		goto L330
	}
L329:
	;
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 0, 4))) = v1255
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 20, 4))) = v1231
	goto L320
L330:
	;
	goto L329
}
func F__ZN20Item_func_export_set7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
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
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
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
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v159 int64
	_ = v159
	var v169 int32
	_ = v169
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
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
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
	var v272 int32
	_ = v272
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v317 int32
	_ = v317
	var v318 int64
	_ = v318
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v380 int32
	_ = v380
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v434 int32
	_ = v434
	v3 = int32(0)
	v15, v15__h = 0x0, 0x0
	v17 = m.G0
	v19 = v17 - int32(96)
	m.G0 = v19
	v21 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4))) = v21
	base.Simd_p_v128_store(m, v19, int32(68), v15, v15__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v21
	base.Simd_p_v128_store(m, v19, int32(44), v15, v15__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v21
	base.Simd_p_v128_store(m, v19, int32(20), v15, v15__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 2))) = uint16(v3)
	goto L3
L1:
	;
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 1))))
	if v393 == int32(1) {
		goto L104
	} else {
		goto L105
	}
L2:
	;
	v380 = int32(0)
	goto L1
L3:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 132, 4)))
	v44 = m.T0[v43].(func(*base.Module, int32) int64)(m, v41)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v366 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v366)
	goto L2
L5:
	;
	v317 = int32(m.ExcTag)
	v318 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 1))))
	if v321 == int32(1) {
		goto L79
	} else {
		goto L80
	}
L6:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 148, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32) int32)(m, v47, v19-int32(-64))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 148, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32, int32) int32)(m, v55, v19+int32(40))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v62 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v62
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v65
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 74, 1))))
	if v69 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v78 = int32(64)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	switch v79 - int32(3) {
	case 0:
		goto L17
	case 1:
		v98 = v67
		v99 = v78
		goto L18
	case 2:
		goto L19
	default:
		v123 = v78
		v124 = v3
		goto L16
	}
L10:
	;
	v76 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v76)
	v380 = v62
	goto L1
L11:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 74, 1))))
	if v71 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 74, 1))))
	if v73 != int32(1) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	goto L10
L14:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 2516, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 1204, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 860, 4)))
	m.T0[v291].(func(*base.Module, int32, int32))(m, v19+int32(88), l0)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L5
	} else {
		goto L77
	}
L15:
	;
	v283 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v283)
	goto L2
L16:
	;
	v126 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v126)
	v128 = m.G1
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(372))), 0, 4)))
	goto L28
L17:
	;
	v117 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v19+int32(16), int32(8863027), int32(1), int32(18519724), v65, v19+int32(88))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L5
	} else {
		goto L27
	}
L18:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 12, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 148, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32, int32) int32)(m, v101, v19+int32(16))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L5
	} else {
		goto L25
	}
L19:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 132, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32) int64)(m, v82)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 74, 1))))
	if v89 == int32(1) {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v92 = int32(64)
	v93 = base.I32_wrap_i64(v85)
	if base.Ui32(v92) <= base.Ui32(v93) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v96 = v92
	goto L24
L23:
	;
	v96 = v93
	goto L24
L24:
	;
	v98 = v87
	v99 = v96
	goto L18
L25:
	;
	if v106 != 0 {
		v123 = v99
		v124 = v106
		goto L16
	} else {
		goto L26
	}
L26:
	;
	v108 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v108)
	goto L2
L27:
	;
	v123 = v78
	v124 = v19 + int32(16)
	goto L16
L28:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	if base.Ui32(v133) < base.Ui32(v132) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v135 = v132
	goto L31
L30:
	;
	v135 = v133
	goto L31
L31:
	;
	v139 = v123 - base.B2i32(v123 != int32(0))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 2136, 4)))
	if base.Ui32(v143) < base.Ui32(v135*v123+v139*v140) {
		goto L14
	} else {
		goto L32
	}
L32:
	;
	v146 = l1 + int32(4)
	v149 = int32(0)
	v159 = int64(1)
	goto L33
L33:
	;
	if base.Ui32(v123) <= base.Ui32(v149) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v380 = l1
	goto L1
L36:
	;
	goto L37
L37:
	;
	if v159&v44 != int64(0) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	if v149 == v139 {
		goto L63
	} else {
		goto L64
	}
L39:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v235 + v231
	goto L38
L40:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
	if v169 == int32(0) {
		goto L38
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	if v200 == int32(0) {
		goto L38
	} else {
		goto L53
	}
L43:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v174 = v173 + v169
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v175) <= base.Ui32(v174) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v177) <= base.Ui32(int32(4095)) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L46
L46:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v192 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+v174)), 0, 1))) = uint8(v192)
	if v169 == v192 {
		v231 = v169
		goto L39
	} else {
		goto L52
	}
L47:
	;
	v183 = v177<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v183
	v185 = v183
	goto L49
L48:
	;
	v185 = v177
	goto L49
L49:
	;
	v187 = F__ZN13Binary_string11realloc_rawEm(m, v146, v174+v185)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L5
	} else {
		goto L50
	}
L50:
	;
	if v187 != 0 {
		goto L38
	} else {
		goto L51
	}
L51:
	;
	goto L46
L52:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	base.MemoryCopy(m, v196+v197, v172, v169)
	v231 = v169
	goto L39
L53:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v205 = v204 + v200
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v206) <= base.Ui32(v205) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v208) <= base.Ui32(int32(4095)) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L56
L56:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v223 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+v205)), 0, 1))) = uint8(v223)
	if v200 == v223 {
		v231 = v200
		goto L39
	} else {
		goto L62
	}
L57:
	;
	v214 = v208<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v214
	v216 = v214
	goto L59
L58:
	;
	v216 = v208
	goto L59
L59:
	;
	v218 = F__ZN13Binary_string11realloc_rawEm(m, v146, v205+v216)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L5
	} else {
		goto L60
	}
L60:
	;
	if v218 != 0 {
		goto L38
	} else {
		goto L61
	}
L61:
	;
	goto L56
L62:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	base.MemoryCopy(m, v227+v228, v203, v200)
	v231 = v200
	goto L39
L63:
	;
	v149 = v149 + int32(1)
	v159 = v159 << (uint(int64(1)) % 64)
	goto L33
L64:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	if v243 == int32(0) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v248 = v247 + v243
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v249) <= base.Ui32(v248) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v251) <= base.Ui32(int32(4095)) {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v266 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v248)), 0, 1))) = uint8(v266)
	if v243 != 0 {
		goto L74
	} else {
		goto L75
	}
L69:
	;
	v257 = v251<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v257
	v259 = v257
	goto L71
L70:
	;
	v259 = v251
	goto L71
L71:
	;
	v261 = F__ZN13Binary_string11realloc_rawEm(m, v146, v248+v259)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L5
	} else {
		goto L72
	}
L72:
	;
	if v261 != 0 {
		goto L63
	} else {
		goto L73
	}
L73:
	;
	goto L68
L74:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	base.MemoryCopy(m, v268+v269, v246, v243)
	goto L76
L75:
	;
	goto L76
L76:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v272 + v243
	goto L63
L77:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v294
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v131, int32(1), int32(1301), v287, v19)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L5
	} else {
		goto L78
	}
L78:
	;
	goto L4
L79:
	;
	v324 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 1))) = uint8(v324)
	goto L82
L80:
	;
	goto L81
L81:
	;
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 1))))
	if v337 == int32(1) {
		goto L88
	} else {
		goto L89
	}
L82:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	F_my_free(m, v326)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L81
L84:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	goto L83
L86:
	;
	return int32(0)
L87:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L88:
	;
	v340 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 1))) = uint8(v340)
	goto L91
L89:
	;
	goto L90
L90:
	;
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 1))))
	if v351 == int32(1) {
		goto L96
	} else {
		goto L97
	}
L91:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	F_my_free(m, v342)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	goto L90
L93:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L86
	} else {
		goto L95
	}
L94:
	;
	goto L92
L95:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L96:
	;
	v354 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 1))) = uint8(v354)
	goto L99
L97:
	;
	goto L98
L98:
	;
	{
		m.ExcTag = uint32(v317)
		m.ExcVals[0] = uint64(v318)
		m.ExcPending = 1
	}
	goto L86
L99:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 4)))
	F_my_free(m, v356)
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	goto L98
L101:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L86
	} else {
		goto L103
	}
L102:
	;
	goto L100
L103:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L104:
	;
	v396 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 1))) = uint8(v396)
	goto L107
L105:
	;
	goto L106
L106:
	;
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 1))))
	if v407 == int32(1) {
		goto L112
	} else {
		goto L113
	}
L107:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	F_my_free(m, v398)
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	goto L106
L109:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L86
	} else {
		goto L111
	}
L110:
	;
	goto L108
L111:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L112:
	;
	v410 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 1))) = uint8(v410)
	goto L115
L113:
	;
	goto L114
L114:
	;
	v421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 1))))
	if v421 == int32(1) {
		goto L120
	} else {
		goto L121
	}
L115:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	F_my_free(m, v412)
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	goto L114
L117:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L86
	} else {
		goto L119
	}
L118:
	;
	goto L116
L119:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L120:
	;
	v424 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 1))) = uint8(v424)
	goto L123
L121:
	;
	goto L122
L122:
	;
	m.G0 = v19 + int32(96)
	return v380
L123:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 4)))
	F_my_free(m, v426)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	goto L122
L125:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L86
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
}
func F__ZN20Item_func_get_format18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v15 int64
	_ = v15
	var v19 int64
	_ = v19
	var v24 int32
	_ = v24
	v4 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v4)
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v8 = v6 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v8)
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2500, 4)))
	v15 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v14
	v19 = v15 * int64(17)
	if base.I32_wrap_i64(int64(base.Ui64(v19)>>(uint(int64(32))%64))) != 0 {
		v24 = int32(-1)
	} else {
		v24 = base.I32_wrap_i64(v19)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v24
	return int32(0)
}
func F__ZN20Item_func_json_depthD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16731216)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN20Item_func_json_query7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v4 = m.G1
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(372))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	v18 = F__ZN19Json_path_extractor7extractEP11st_mem_rootP6StringP4ItemS5_PK15charset_info_stP25st_mem_root_dynamic_arrayPKcb(m, l0+int32(128), l1, v11, v12, v13, l0+int32(212), v16, int32(1))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v18)
		if v18 != 0 {
			v24 = int32(0)
		} else {
			v24 = l1
		}
		return v24
	}
}
func F__ZN20Item_func_last_value7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	v2 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v6 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = v2
	v12 = v2
	goto L4
L2:
	;
	goto L3
L3:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 132, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32) int64)(m, v52)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L6
	} else {
		goto L14
	}
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v10)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 132, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int64)(m, v16)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return int64(0)
L7:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 1))))
	if v23&int32(128) != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v10)), 0, 4)))
	v29 = m.G1
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(372))), 0, 4)))
	goto L11
L9:
	;
	goto L10
L10:
	;
	v41 = int32(1)
	v42 = v12 + v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v42) < base.Ui32(v43-v41) {
		v10 = v10 + int32(4)
		v12 = v42
		goto L4
	} else {
		goto L13
	}
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 180, 4)))
	m.T0[v35].(func(*base.Module, int32, int32, int32))(m, v28, v32, int32(2))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	goto L5
L14:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v58)
	return v55
}
func F__ZN20Item_func_to_seconds16val_int_endpointEbPb(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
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
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v170 int64
	_ = v170
	var v172 int64
	_ = v172
	var v176 int64
	_ = v176
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v15 = m.G1
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v22 = F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t(m, v10+int32(8), v18, v20, int32(1))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int64(0)
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4)))
		v28 = base.B2i32(v26 != int32(1))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
		if v28 == int32(0) {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
			if v33|v34 != 0 {
				v39 = int32(1)
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
				v39 = base.B2i32(v36 != int32(0))
			}
			v42 = v10 + int32(44)
			v43 = int32(0)
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4)))
			if v46 == int32(2) {
				v108 = v43
			} else {
				if v39 != 0 {
					v53 = int32(2)
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
					if v54 == int32(0) {
						v100 = v53
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v100
						v108 = int32(1)
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
						if v57 == int32(0) {
							v100 = v53
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v100
							v108 = int32(1)
						} else {
							v61 = int32(2)
							v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 1))))
							if v62 != 0 {
								v100 = v61
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v100
								v108 = int32(1)
							} else {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
								if v67 == int32(0) {
									v108 = v43
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
									v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(18548351))), 0, 1))))
									if base.Ui32(v70) <= base.Ui32(v73) {
										v108 = v43
									} else {
										if v67 != int32(2) {
											v100 = v61
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v100
											v108 = int32(1)
										} else {
											v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
											if v77&int32(3) != 0 {
												v100 = v61
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v100
												v108 = int32(1)
											} else {
												v81 = base.I32_rem_u_s(v77, int32(100))
												if v81 == int32(0) {
													v85 = base.I32_rem_u_s(v77, int32(400))
													if v70 != int32(29) {
														v100 = v61
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v100
														v108 = int32(1)
													} else {
														if v77 == int32(0) {
															v100 = v61
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v100
															v108 = int32(1)
														} else {
															if v85 != 0 {
																v100 = v61
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v100
																v108 = int32(1)
															} else {
																v108 = v43
															}
														}
													}
												} else {
													if v70 != int32(29) {
														v100 = v61
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v100
														v108 = int32(1)
													} else {
														v108 = v43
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
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
					v100 = v96 | int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v100
					v108 = int32(1)
				}
			}
			v110 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v108 != v110))
			v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
			v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
			v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 1))))
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
			v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
			if v117|v118 == v110 {
				v159 = int32(0)
			} else {
				v126 = int32(31)
				v131 = v117*int32(365) + v118*v126 + v119 - v126
				if base.Ui32(v118) <= base.Ui32(int32(2)) {
					v143 = v117 - int32(1)
					v144 = v131
				} else {
					v141 = base.I32_div_s(v118<<(uint(int32(2))%32)+int32(23), int32(-10))
					v143 = v117
					v144 = v131 + v141
				}
				v146 = base.I32_div_s(v143, int32(4))
				v149 = base.I32_div_s(v143, int32(100))
				v150 = int32(3)
				v155 = base.I32_div_s(v149*v150+v150, int32(-4))
				v159 = v146 + v144 + v155
			}
			v170 = base.I64_extend_i32_u(v115 + (v114*int32(60) + v113*int32(3600)))
			if v116 != 0 {
				v172 = int64(0) - v170
			} else {
				v172 = v170
			}
			v176 = base.I64_extend_i32_u(v159)*int64(86400) + v172
		} else {
			v176 = int64(-9223372036854775807 - 1)
		}
		m.G0 = v10 + int32(48)
		return v176
	}
}
func F__ZN20Item_func_to_seconds18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int64
	_ = v14
	var v19 int32
	_ = v19
	v4 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v4)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v7 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 88, 4))))
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v10 = v8 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v10)
	v14 = v7 * int64(12)
	if base.I32_wrap_i64(int64(base.Ui64(v14)>>(uint(int64(32))%64))) != 0 {
		v19 = int32(-1)
	} else {
		v19 = base.I32_wrap_i64(v14)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v19
	return int32(0)
}
func F__ZN20Item_func_uncompress18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16777216)
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v7 = v5 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v7)
	return int32(0)
}
func F__ZN20Item_func_uncompressD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16590596)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN20Item_func_xml_update7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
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
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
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
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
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
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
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
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v3)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v11 == v3 {
		v72 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
		return int32(0)
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
		if v14 == int32(1) {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
			if v17 != 0 {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 148, 4)))
				v46 = m.T0[v45].(func(*base.Module, int32, int32) int32)(m, v41, l0+int32(424))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					if v46 == int32(0) {
						v72 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
						return int32(0)
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 92, 4)))
						v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v50)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							if v53 != int32(18555772) {
								v72 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
								return int32(0)
							} else {
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
								v58 = m.G1
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(372))), 0, 4)))
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 152, 4)))
								v66 = m.T0[v65].(func(*base.Module, int32, int32, int32) int32)(m, v57, v61, l0+int32(212))
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									if v66 == int32(0) {
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
										if v76 != int32(12) {
											v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
											return v79
										} else {
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
											v86 = v81 + v83*int32(24)
											v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
											if v87 == int32(0) {
												return v46
											} else {
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
												v93 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v93
												v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v95
												v97 = int32(1)
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
												v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4)))
												if v92 != 0 {
													v103 = v93
												} else {
													v103 = int32(-1)
												}
												v106 = F__ZN6String6appendEPKcm(m, l1, v99, v100+(v103-v99))
												mBase = m.M
												v107 = m.ExcPending
												if v107 != 0 {
													return int32(0)
												} else {
													if v106 != 0 {
														v124 = v97
														if v124 != 0 {
															v126 = int32(0)
														} else {
															v126 = l1
														}
														return v126
													} else {
														v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
														v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
														v110 = F__ZN6String6appendEPKcm(m, l1, v108, v109)
														mBase = m.M
														v111 = m.ExcPending
														if v111 != 0 {
															return int32(0)
														} else {
															if v110 != 0 {
																v124 = v97
																if v124 != 0 {
																	v126 = int32(0)
																} else {
																	v126 = l1
																}
																return v126
															} else {
																v114 = v91 + base.B2i32(v92 == int32(0))
																v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
																v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
																v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
																v120 = F__ZN6String6appendEPKcm(m, l1, v114, v116+v117-v114)
																mBase = m.M
																v121 = m.ExcPending
																if v121 != 0 {
																	return int32(0)
																} else {
																	v124 = v120
																	if v124 != 0 {
																		v126 = int32(0)
																	} else {
																		v126 = l1
																	}
																	return v126
																}
															}
														}
													}
												}
											}
										}
									} else {
										v72 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
										return int32(0)
									}
								}
							}
						}
					}
				}
			} else {
				v72 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
				return int32(0)
			}
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 148, 4)))
			v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, v19, l0+int32(164))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v24 == int32(0) {
					v30 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v30)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v30
					v72 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v24
					v37 = F__ZN17Item_xml_str_func3XML5parseEv(m, l0+int32(156))
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						if v37 != 0 {
							v72 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
							return int32(0)
						} else {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 148, 4)))
							v46 = m.T0[v45].(func(*base.Module, int32, int32) int32)(m, v41, l0+int32(424))
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								if v46 == int32(0) {
									v72 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
									return int32(0)
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 92, 4)))
									v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v50)
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										return int32(0)
									} else {
										if v53 != int32(18555772) {
											v72 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
											return int32(0)
										} else {
											v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
											v58 = m.G1
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(372))), 0, 4)))
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 152, 4)))
											v66 = m.T0[v65].(func(*base.Module, int32, int32, int32) int32)(m, v57, v61, l0+int32(212))
											mBase = m.M
											v67 = m.ExcPending
											if v67 != 0 {
												return int32(0)
											} else {
												if v66 == int32(0) {
													v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
													if v76 != int32(12) {
														v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
														return v79
													} else {
														v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
														v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
														v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
														v86 = v81 + v83*int32(24)
														v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
														if v87 == int32(0) {
															return v46
														} else {
															v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
															v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
															v93 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v93
															v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v95
															v97 = int32(1)
															v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
															v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
															v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4)))
															if v92 != 0 {
																v103 = v93
															} else {
																v103 = int32(-1)
															}
															v106 = F__ZN6String6appendEPKcm(m, l1, v99, v100+(v103-v99))
															mBase = m.M
															v107 = m.ExcPending
															if v107 != 0 {
																return int32(0)
															} else {
																if v106 != 0 {
																	v124 = v97
																	if v124 != 0 {
																		v126 = int32(0)
																	} else {
																		v126 = l1
																	}
																	return v126
																} else {
																	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
																	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
																	v110 = F__ZN6String6appendEPKcm(m, l1, v108, v109)
																	mBase = m.M
																	v111 = m.ExcPending
																	if v111 != 0 {
																		return int32(0)
																	} else {
																		if v110 != 0 {
																			v124 = v97
																			if v124 != 0 {
																				v126 = int32(0)
																			} else {
																				v126 = l1
																			}
																			return v126
																		} else {
																			v114 = v91 + base.B2i32(v92 == int32(0))
																			v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
																			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
																			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
																			v120 = F__ZN6String6appendEPKcm(m, l1, v114, v116+v117-v114)
																			mBase = m.M
																			v121 = m.ExcPending
																			if v121 != 0 {
																				return int32(0)
																			} else {
																				v124 = v120
																				if v124 != 0 {
																					v126 = int32(0)
																				} else {
																					v126 = l1
																				}
																				return v126
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													v72 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
													return int32(0)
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
func F__ZN20Item_func_xml_updateD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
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
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16691400)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 428, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 1))))
			if v20 == int32(1) {
				v23 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 1))) = uint8(v23)
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
				F_my_free(m, v25)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v34 = F__ZN17Item_xml_str_funcD2Ev(m, l0)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				v34 = F__ZN17Item_xml_str_funcD2Ev(m, l0)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					return
				}
			}
		}
	} else {
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 1))))
		if v20 == int32(1) {
			v23 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 1))) = uint8(v23)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
			F_my_free(m, v25)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v34 = F__ZN17Item_xml_str_funcD2Ev(m, l0)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			v34 = F__ZN17Item_xml_str_funcD2Ev(m, l0)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				return
			}
		}
	}
}
