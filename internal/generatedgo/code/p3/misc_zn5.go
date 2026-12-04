package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN5Field17do_field_datetimeEPK10Copy_field(m *base.Module, l0 int32) {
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
	var v15 int32
	_ = v15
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = m.G1
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1884, 1))))
	if v15&int32(4) != 0 {
		v18 = int32(64)
	} else {
		v18 = int32(32)
	}
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 428, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32, int32) int32)(m, v19, v7+int32(12), v18)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		if v24 != 0 {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 192, 4)))
			v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v26)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return
			} else {
				m.G0 = v7 + int32(48)
				return
			}
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 304, 4)))
			v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v33)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 4)))
				v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, v26, v7+int32(12), v36)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return
				} else {
					m.G0 = v7 + int32(48)
					return
				}
			}
		}
	}
}
func F__ZN5Field17get_possible_keysEv(m *base.Module, l0 int32) int64 {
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
	var v11 int64
	_ = v11
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 144, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 481, 1))))
	if v6&int32(8) != 0 {
		v9 = int32(56)
	} else {
		v9 = int32(48)
	}
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v9)), 0, 8)))
	return v11
}
func F__ZN5Field18init_for_tmp_tableEPS_P5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v4 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l2 + int32(168)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(4607182418800017408)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 240, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return
	} else {
		if v22 != int32(253) {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 240, 4)))
			v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, l1)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				if v28 != int32(15) {
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 668, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 668, 4))) = v33 | int32(1)
				}
				return
			}
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 668, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 668, 4))) = v33 | int32(1)
			return
		}
	}
}
func F__ZN5Field20make_empty_rec_resetEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 192, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		return
	}
}
func F__ZN5Field21load_data_set_no_dataEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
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
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 192, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if l2 == int32(0) {
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v12 != 0 {
				v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
				v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
				v17 = v13 & (v14 ^ int32(-1))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v17)
			} else {
			}
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 128, 4)))
			if l0 != v20 {
			} else {
				v22 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 524, 1))) = uint8(v22)
			}
		}
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 352, 4)))
		v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
		v32 = v26 + int32(base.Ui32(v27)>>(uint(int32(3))%32))&int32(8184)
		v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8))) = v33 | int64(1)<<(uint(base.I64_extend_i32_u(v27))%64)
		return int32(0)
	}
}
func F__ZN5Field22val_lex_string_strmakeEP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v21 int32
	_ = v21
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
	var v33 int64
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(800)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 8))) = int64(3289944948736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v7 + int32(34)
	v21 = v7 + int32(12)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, l1, v21, v21)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		v32 = int32(m.ExcTag)
		v33 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))))
		if v36 == int32(1) {
			v39 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))) = uint8(v39)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
			F_my_free(m, v41)
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v32)
					m.ExcVals[0] = uint64(v33)
					m.ExcPending = 1
				}
				return
			}
		} else {
			{
				m.ExcTag = uint32(v32)
				m.ExcVals[0] = uint64(v33)
				m.ExcPending = 1
			}
			return
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
		v30 = F_strmake_root(m, l2, v28, v29)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			v32 = int32(m.ExcTag)
			v33 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))))
			if v36 == int32(1) {
				v39 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))) = uint8(v39)
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
				F_my_free(m, v41)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v32)
						m.ExcVals[0] = uint64(v33)
						m.ExcPending = 1
					}
					return
				}
			} else {
				{
					m.ExcTag = uint32(v32)
					m.ExcVals[0] = uint64(v33)
					m.ExcPending = 1
				}
				return
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v30
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
			if v30 != 0 {
				v54 = v52
			} else {
				v54 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v54
			v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))))
			if v56 == int32(1) {
				v59 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 1))) = uint8(v59)
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
				F_my_free(m, v61)
				mBase = m.M
				v63 = m.ExcPending
				if v63 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v7 + int32(800)
					return
				}
			} else {
				m.G0 = v7 + int32(800)
				return
			}
		}
	}
}
func F__ZN5Field2eqEPS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v3 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v4 != v5 {
		v24 = v3
		return v24
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if v7 != v8 {
			v24 = v3
			return v24
		} else {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
			if v10 != v11 {
				v24 = v3
				return v24
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 240, 4)))
				v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l1)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 240, 4)))
					v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						v24 = base.B2i32(v15 == v21)
						return v24
					}
				}
			}
		}
	}
}
func F__ZN5Field34validate_value_in_record_with_warnEP3THDPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	v10 = m.G0
	v12 = v10 - int32(1328)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 496, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 == int32(0) {
			m.G0 = v12 + int32(1328)
			return v16
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2 + (v22 - v24)
			v28 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4))) = int32(18521900)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 2))) = uint16(v28)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 8))) = int64(3289944948736)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4))) = v12 + int32(562)
			v40 = v12 + int32(540)
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 132, 4)))
			v45 = m.T0[v44].(func(*base.Module, int32, int32, int32) int32)(m, l0, v40, v40)
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				v79 = int32(m.ExcTag)
				v80 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 1))))
				if v83 == int32(1) {
					v86 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 1))) = uint8(v86)
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4)))
					F_my_free(m, v88)
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v96 = m.ExcPending
						if v96 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v79)
							m.ExcVals[0] = uint64(v80)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v79)
						m.ExcVals[0] = uint64(v80)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v22
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 3912, 4)))
				v52 = v12 + int32(16)
				v54 = int32(512)
				base.MemoryFill(m, v52, int32(0), v54)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = int32(16060348)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 528, 4))) = v58
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4))) = v60
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4))) = v62
				v65 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v52, v54, v58, v60, v62)
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					v79 = int32(m.ExcTag)
					v80 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 1))))
					if v83 == int32(1) {
						v86 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 1))) = uint8(v86)
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4)))
						F_my_free(m, v88)
						mBase = m.M
						v90 = m.ExcPending
						if v90 != 0 {
							m.ExcPending = 0
							m.G0 = v12
							F__ZSt9terminatev(m)
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v79)
								m.ExcVals[0] = uint64(v80)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v79)
							m.ExcVals[0] = uint64(v80)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v67
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v52
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1978), v50, v12)
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						v79 = int32(m.ExcTag)
						v80 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 1))))
						if v83 == int32(1) {
							v86 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 1))) = uint8(v86)
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4)))
							F_my_free(m, v88)
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								m.ExcPending = 0
								m.G0 = v12
								F__ZSt9terminatev(m)
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v79)
									m.ExcVals[0] = uint64(v80)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v79)
								m.ExcVals[0] = uint64(v80)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 1))))
						if v98 != int32(1) {
							m.G0 = v12 + int32(1328)
							return v16
						} else {
							v101 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 1))) = uint8(v101)
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4)))
							F_my_free(m, v103)
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								m.ExcPending = 0
								m.G0 = v12
								F__ZSt9terminatev(m)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v12 + int32(1328)
								return v16
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN5Field8get_dateEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(624)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 568, 8))) = int64(171798691840)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 564, 4))) = v12 + int32(582)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v25 == int32(0) {
		v28 = m.G1
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(372))), 0, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v32 != 0 {
			v36 = v32
			v37 = v31
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 352, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 344, 4)))
			v42 = v36
			v44 = v37
			v45 = v40
			v46 = v39
			v47 = int32(0)
		} else {
			v42 = int32(0)
			v44 = v31
			v45 = v4
			v46 = v4
			v47 = int32(1)
		}
	} else {
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4)))
		v36 = v25
		v37 = v35
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 352, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 344, 4)))
		v42 = v36
		v44 = v37
		v45 = v40
		v46 = v39
		v47 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4))) = v44
	v53 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4))) = v53
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 524, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v53)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 4))) = v59
	if v47 == int32(0) {
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4)))
		v68 = v63
	} else {
		v64 = m.G1
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(372))), 0, 4)))
		v68 = v67
	}
	v70 = v12 + int32(560)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 132, 4)))
	v75 = m.T0[v74].(func(*base.Module, int32, int32, int32) int32)(m, l0, v70, v70)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		v90 = int32(m.ExcTag)
		v91 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v12
		F__ZN8Temporal9Warn_pushD2Ev(m, v12+int32(12))
		mBase = m.M
		v97 = m.ExcPending
		if v97 != 0 {
		} else {
			{
				m.ExcTag = uint32(v90)
				m.ExcVals[0] = uint64(v91)
				m.ExcPending = 1
			}
		}
		v99 = int32(m.ExcTag)
		v100 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v12
		v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 1))))
		if v103 == int32(1) {
			v106 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 1))) = uint8(v106)
			v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 564, 4)))
			F_my_free(m, v108)
			mBase = m.M
			v110 = m.ExcPending
			if v110 != 0 {
				m.ExcPending = 0
				m.G0 = v12
				F__ZSt9terminatev(m)
				mBase = m.M
				v118 = m.ExcPending
				if v118 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v99)
					m.ExcVals[0] = uint64(v100)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v99)
				m.ExcVals[0] = uint64(v100)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v75 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = int32(-2)
			v123 = int32(1)
			v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 524, 4)))
			if v124 != 0 {
				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 4)))
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4)))
				v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4)))
				v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4)))
				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4)))
				v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 32, 4)))
				if int32(0) <= v130 {
					if v130 == int32(2) {
						v137 = int32(8635969)
					} else {
						v137 = int32(8634795)
					}
					if v130 != 0 {
						v139 = v137
					} else {
						v139 = int32(8623537)
					}
					v150 = v139
				} else {
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4)))
					if v141&int32(24) != 0 {
						v150 = int32(8577824)
					} else {
						if v141&int32(4) != 0 {
							v148 = int32(8635969)
						} else {
							v148 = int32(8634795)
						}
						v150 = v148
					}
				}
				F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_(m, v128, int32(base.Ui32(v130)>>(uint(int32(31))%32)), v124, v150, v127, v126, v125, v12+int32(12))
				mBase = m.M
				v156 = m.ExcPending
				if v156 != 0 {
					m.ExcPending = 0
					m.G0 = v12
					F__ZSt9terminatev(m)
					mBase = m.M
					v162 = m.ExcPending
					if v162 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 1))))
					if v169 == int32(1) {
						v172 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 1))) = uint8(v172)
						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 564, 4)))
						F_my_free(m, v174)
						mBase = m.M
						v176 = m.ExcPending
						if v176 != 0 {
							m.ExcPending = 0
							m.G0 = v12
							F__ZSt9terminatev(m)
							mBase = m.M
							v182 = m.ExcPending
							if v182 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v12 + int32(624)
							return v123
						}
					} else {
						m.G0 = v12 + int32(624)
						return v123
					}
				}
			} else {
				v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 1))))
				if v169 == int32(1) {
					v172 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 1))) = uint8(v172)
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 564, 4)))
					F_my_free(m, v174)
					mBase = m.M
					v176 = m.ExcPending
					if v176 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v182 = m.ExcPending
						if v182 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v12 + int32(624)
						return v123
					}
				} else {
					m.G0 = v12 + int32(624)
					return v123
				}
			}
		} else {
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4)))
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
			F__ZN8Temporal13make_from_strEP3THDPNS_4WarnEPKcmPK15charset_info_st11date_mode_t(m, l1, v68, v12+int32(12), v84, v85, v86, l2)
			mBase = m.M
			v88 = m.ExcPending
			if v88 != 0 {
				v90 = int32(m.ExcTag)
				v91 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				F__ZN8Temporal9Warn_pushD2Ev(m, v12+int32(12))
				mBase = m.M
				v97 = m.ExcPending
				if v97 != 0 {
				} else {
					{
						m.ExcTag = uint32(v90)
						m.ExcVals[0] = uint64(v91)
						m.ExcPending = 1
					}
				}
				v99 = int32(m.ExcTag)
				v100 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 1))))
				if v103 == int32(1) {
					v106 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 1))) = uint8(v106)
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 564, 4)))
					F_my_free(m, v108)
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v118 = m.ExcPending
						if v118 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v99)
							m.ExcVals[0] = uint64(v100)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v99)
						m.ExcVals[0] = uint64(v100)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				v123 = base.B2i32(v120 == int32(-2))
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 524, 4)))
				if v124 != 0 {
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 4)))
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4)))
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4)))
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4)))
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4)))
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 32, 4)))
					if int32(0) <= v130 {
						if v130 == int32(2) {
							v137 = int32(8635969)
						} else {
							v137 = int32(8634795)
						}
						if v130 != 0 {
							v139 = v137
						} else {
							v139 = int32(8623537)
						}
						v150 = v139
					} else {
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4)))
						if v141&int32(24) != 0 {
							v150 = int32(8577824)
						} else {
							if v141&int32(4) != 0 {
								v148 = int32(8635969)
							} else {
								v148 = int32(8634795)
							}
							v150 = v148
						}
					}
					F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_(m, v128, int32(base.Ui32(v130)>>(uint(int32(31))%32)), v124, v150, v127, v126, v125, v12+int32(12))
					mBase = m.M
					v156 = m.ExcPending
					if v156 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v162 = m.ExcPending
						if v162 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 1))))
						if v169 == int32(1) {
							v172 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 1))) = uint8(v172)
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 564, 4)))
							F_my_free(m, v174)
							mBase = m.M
							v176 = m.ExcPending
							if v176 != 0 {
								m.ExcPending = 0
								m.G0 = v12
								F__ZSt9terminatev(m)
								mBase = m.M
								v182 = m.ExcPending
								if v182 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v12 + int32(624)
								return v123
							}
						} else {
							m.G0 = v12 + int32(624)
							return v123
						}
					}
				} else {
					v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 1))))
					if v169 == int32(1) {
						v172 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 1))) = uint8(v172)
						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 564, 4)))
						F_my_free(m, v174)
						mBase = m.M
						v176 = m.ExcPending
						if v176 != 0 {
							m.ExcPending = 0
							m.G0 = v12
							F__ZSt9terminatev(m)
							mBase = m.M
							v182 = m.ExcPending
							if v182 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v12 + int32(624)
							return v123
						}
					} else {
						m.G0 = v12 + int32(624)
						return v123
					}
				}
			}
		}
	}
}
func F__ZN5LRUHp6adjustEPK10buf_page_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if l1 == v3 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 192, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v5
	} else {
	}
	return
}
func F__ZN5TABLE12hlindex_lockEj(m *base.Module, l0 int32) int32 {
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
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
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
	var v34 int32
	_ = v34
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
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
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
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v10 == v11 {
		v74 = int32(0)
		m.G0 = v7 + int32(16)
		return v74
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v16 = v14 + int32(312)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 340, 4))) = v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 336, 4))) = v16
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
		if v19 != 0 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 4)))
			m.T0[v22].(func(*base.Module, int32, int32))(m, v19, int32(0))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 516, 4)))
				v35 = m.T0[v34].(func(*base.Module, int32, int32, int32, int32) int32)(m, v28, v29, v7+int32(12), v32)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
					v43 = F__ZN7handler16ha_external_lockEP3THDi(m, v38, v39, base.B2i32(int32(6) < v40))
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						if v43 == int32(0) {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v48
						} else {
						}
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 512, 4)))
						v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v51)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							if v54 == int32(0) {
								v74 = v43
								m.G0 = v7 + int32(16)
								return v74
							} else {
								if v43 != 0 {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4))) = int32(0)
									v74 = v43
									m.G0 = v7 + int32(16)
									return v74
								} else {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 552, 4)))
									if v59 != 0 {
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4))) = int32(0)
										v74 = v43
										m.G0 = v7 + int32(16)
										return v74
									} else {
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 96, 4)))
										if v62 == int32(0) {
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4))) = int32(0)
											v74 = v43
											m.G0 = v7 + int32(16)
											return v74
										} else {
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
											v66 = m.T0[v62].(func(*base.Module, int32) int32)(m, v65)
											mBase = m.M
											v67 = m.ExcPending
											if v67 != 0 {
												return int32(0)
											} else {
												v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4))) = int32(0)
												v74 = v43
												m.G0 = v7 + int32(16)
												return v74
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
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 516, 4)))
			v35 = m.T0[v34].(func(*base.Module, int32, int32, int32, int32) int32)(m, v28, v29, v7+int32(12), v32)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
				v43 = F__ZN7handler16ha_external_lockEP3THDi(m, v38, v39, base.B2i32(int32(6) < v40))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					if v43 == int32(0) {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v48
					} else {
					}
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 512, 4)))
					v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v51)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						if v54 == int32(0) {
							v74 = v43
							m.G0 = v7 + int32(16)
							return v74
						} else {
							if v43 != 0 {
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4))) = int32(0)
								v74 = v43
								m.G0 = v7 + int32(16)
								return v74
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 552, 4)))
								if v59 != 0 {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4))) = int32(0)
									v74 = v43
									m.G0 = v7 + int32(16)
									return v74
								} else {
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 96, 4)))
									if v62 == int32(0) {
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4))) = int32(0)
										v74 = v43
										m.G0 = v7 + int32(16)
										return v74
									} else {
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
										v66 = m.T0[v62].(func(*base.Module, int32) int32)(m, v65)
										mBase = m.M
										v67 = m.ExcPending
										if v67 != 0 {
											return int32(0)
										} else {
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4))) = int32(0)
											v74 = v43
											m.G0 = v7 + int32(16)
											return v74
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
func F__ZN5TABLE21update_default_fieldsEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int64
	_ = v49
	var v55 int32
	_ = v55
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
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int64
	_ = v102
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(16782440)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v15 = v8 + int32(12)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v26
	goto L1
L1:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v29 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v144 = v8 + int32(12)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 8, 4))) = v145
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v147
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 12, 4))) = v149
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 20, 4))) = v151
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 16, 4))) = v153
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 24, 4))) = v155
	goto L33
L3:
	;
	v140 = int32(0)
	goto L2
L4:
	;
	if l1 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v38 = v28 + int32(4)
	v39 = v29
	goto L8
L6:
	;
	goto L7
L7:
	;
	v91 = v28 + int32(4)
	v92 = v29
	goto L22
L8:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 352, 4)))
	v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 100, 2))))
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(base.Ui32(v43)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v49)>>(uint(base.I64_extend_i32_u(v43))%64)))&int32(1) != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L3
L10:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v86 != 0 {
		v38 = v38 + int32(4)
		v39 = v86
		goto L8
	} else {
		goto L21
	}
L11:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 132, 4)))
	if v55 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 24, 4)))
	if v58 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 96, 1))))
	if v61&int32(16) == int32(0) {
		goto L10
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 64, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32, int32, int32) int32)(m, v66, v39, int32(0))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L15
L17:
	;
	return int32(0)
L18:
	;
	if int32(0) <= v70 {
		goto L10
	} else {
		goto L19
	}
L19:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v76
	F_my_error(m, int32(4028), int32(0), v8)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v140 = int32(1)
	goto L2
L21:
	;
	goto L9
L22:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 352, 4)))
	v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 100, 2))))
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(base.Ui32(v96)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v102)>>(uint(base.I64_extend_i32_u(v96))%64)))&int32(1) != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L3
L24:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	if v128 != 0 {
		v91 = v91 + int32(4)
		v92 = v128
		goto L22
	} else {
		goto L32
	}
L25:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 132, 4)))
	if v108 == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 24, 4)))
	if v111 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 96, 1))))
	if v114&int32(16) == int32(0) {
		goto L24
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 12, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 64, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32, int32, int32) int32)(m, v119, v92, int32(0))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L17
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	goto L24
L32:
	;
	goto L23
L33:
	;
	m.G0 = v8 + int32(32)
	return v140
}
func F__ZN5TABLE24vers_update_fields_vcolsEv(m *base.Module, l0 int32) int32 {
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int64
	_ = v29
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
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
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int64
	_ = v63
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
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int64
	_ = v128
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v179 int32
	_ = v179
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 776, 4)))
	if v12 != int32(1) {
		v69 = v11
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v91 != 0 {
		goto L13
	} else {
		goto L14
	}
L2:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	m.T0[v84].(func(*base.Module, int32))(m, v79)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L8
	} else {
		goto L12
	}
L3:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 782, 2))))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v74<<(uint(int32(2))%32))), 0, 4)))
	v79 = v78
	goto L2
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 780, 2))))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v16<<(uint(int32(2))%32))), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 352, 4)))
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 100, 2))))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(base.Ui32(v23)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v29)>>(uint(base.I64_extend_i32_u(v23))%64)))&int32(1) == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 468, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v48 = v11
	v49 = v15
	goto L7
L7:
	;
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 782, 2))))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v50<<(uint(int32(2))%32))), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 352, 4)))
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 100, 2))))
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(base.Ui32(v57)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v63)>>(uint(base.I64_extend_i32_u(v57))%64)))&int32(1) != 0 {
		goto L1
	} else {
		goto L11
	}
L8:
	;
	return int32(0)
L9:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 776, 4)))
	if v44 != int32(1) {
		v69 = v43
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v48 = v43
	v49 = v47
	goto L7
L11:
	;
	v79 = v54
	goto L2
L12:
	;
	goto L1
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(16782440)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v97 = v9 + int32(12)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4))) = v98
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4))) = v100
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 12, 4))) = v102
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 20, 4))) = v104
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 16, 4))) = v106
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 24, 4))) = v108
	goto L16
L14:
	;
	v179 = int32(0)
	goto L15
L15:
	;
	m.G0 = v9 + int32(32)
	return v179
L16:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	if v111 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v115 = v111
	v116 = v110 + int32(4)
	goto L20
L18:
	;
	goto L19
L19:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v154 = v9 + int32(12)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 8, 4))) = v155
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4))) = v157
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 4))) = v159
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 20, 4))) = v161
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 16, 4))) = v163
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 24, 4))) = v165
	goto L27
L20:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 100, 2))))
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(base.Ui32(v122)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(base.I64_extend_i32_u(v122))%64)))&int32(1) != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L19
L22:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 124, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 12, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 64, 4)))
	v139 = m.T0[v138].(func(*base.Module, int32, int32, int32) int32)(m, v135, v115, int32(0))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L8
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	if v142 != 0 {
		v115 = v142
		v116 = v116 + int32(4)
		goto L20
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	goto L21
L27:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16248, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 556, 4)))
	v179 = base.B2i32(v169 == int32(5))
	goto L15
}
func F__ZN5TABLE25check_sequence_privilegesEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v10 == v3 {
		v55 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return v55
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v14 == int32(0) {
		v55 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v21 = v13 + int32(4)
	v22 = v14
	goto L4
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4)))
	if v24 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v55 = int32(0)
	goto L1
L6:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v51 != 0 {
		v21 = v21 + int32(4)
		v22 = v51
		goto L4
	} else {
		goto L12
	}
L7:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 1))))
	if v27&int32(64) == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v33 = int64(4294967948)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v33
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v33
	v40 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32) int32)(m, v32, v8, l1, int32(0))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v40 == int32(0) {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v55 = int32(1)
	goto L1
L12:
	;
	goto L5
}
func F__ZN5TABLE41prepare_triggers_for_insert_stmt_or_eventEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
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
	var v23 int32
	_ = v23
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
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v5 == int32(0) {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 28, 4)))
		if v8 != v9 {
			v11 = v8 - v9
			if v11 != 0 {
				base.MemoryFill(m, v9, int32(0), v11)
			} else {
			}
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			v15 = v14
		} else {
			v15 = v5
		}
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
		if v16 != 0 {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 340, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, v17, int32(39))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
				v25 = v23
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
				if v26 == int32(0) {
					return
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 340, 4)))
					v33 = m.T0[v32].(func(*base.Module, int32, int32) int32)(m, v29, int32(40))
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return
					} else {
						return
					}
				}
			}
		} else {
			v25 = v15
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
			if v26 == int32(0) {
				return
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 340, 4)))
				v33 = m.T0[v32].(func(*base.Module, int32, int32) int32)(m, v29, int32(40))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}
func F__ZN5log_t16resize_write_bufEPKhm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v16 int64
	_ = v16
	var v17 int64
	_ = v17
	var v22 int64
	_ = v22
	var v23 int64
	_ = v23
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v42 int64
	_ = v42
	var v44 int64
	_ = v44
	var v50 int64
	_ = v50
	var v53 int64
	_ = v53
	var v57 int64
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	v9 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746400, 0, 4)))
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746320, 0, 8)))
	v16 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746384), int32(0), 8)))))
	v17 = v13 - v16
	v22 = base.I64_extend_i32_u(v11-int32(1)) ^ int64(-1)
	v23 = v17 & v22
	if v17 < int64(0) {
		if v23+base.I64_extend_i32_u(l1) <= int64(0) {
			return
		} else {
			v30 = base.I32_wrap_i64(v23)
			v34 = l0 - v30
			v35 = l1 + v30
			v36 = int64(0)
			v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746368, 0, 8)))
			v40 = int64(12288)
			v42 = base.I64_rem_u_s(v36, v39-v40)
			v44 = v42 + v40
			if base.Ui64(v39) < base.Ui64(v44+base.I64_extend_i32_u(v35)) {
				v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746392, 0, 8)))
				v53 = (v13-v50)&v22 + v50
				atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746384), int32(0), 8))), uint64(v53))
				v57 = int64(12288)
			} else {
				v57 = v44
			}
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746360, 0, 4)))
			v62 = F__Z18os_file_write_funcRK9IORequestPKciPKvym(m, int32(16877224), int32(8819868), v61, v34, v57, v35)
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v62 == int32(0) {
					return
				} else {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8733536), int32(8704678), int32(991))
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							return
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
				}
			}
		}
	} else {
		v34 = l0
		v35 = l1
		v36 = v23
		v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746368, 0, 8)))
		v40 = int64(12288)
		v42 = base.I64_rem_u_s(v36, v39-v40)
		v44 = v42 + v40
		if base.Ui64(v39) < base.Ui64(v44+base.I64_extend_i32_u(v35)) {
			v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746392, 0, 8)))
			v53 = (v13-v50)&v22 + v50
			atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746384), int32(0), 8))), uint64(v53))
			v57 = int64(12288)
		} else {
			v57 = v44
		}
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746360, 0, 4)))
		v62 = F__Z18os_file_write_funcRK9IORequestPKciPKvym(m, int32(16877224), int32(8819868), v61, v34, v57, v35)
		mBase = m.M
		v63 = m.ExcPending
		if v63 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v76 = m.ExcPending
			if v76 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v62 == int32(0) {
				return
			} else {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8733536), int32(8704678), int32(991))
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v76 = m.ExcPending
					if v76 != 0 {
						return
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
			}
		}
	}
}
func F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v88 int32
	_ = v88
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
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int64
	_ = v117
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v152 int32
	_ = v152
	var v153 int64
	_ = v153
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v171, v171__h uint64
	_, _ = v171, v171__h
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v268 int32
	_ = v268
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	base.MemoryFill(m, l0, v3, int32(84))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v3)
	v20 = l0 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v20
	if l1 == v3 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = int32(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 8))) = int64(0)
		v28, v28__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(96), v28, v28__h)
		m.G0 = v12 + int32(16)
		return l0
	} else {
		if base.Ui32(int32(53687092)) <= base.Ui32(l1) {
			F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				v121 = int32(m.ExcTag)
				v122 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v126 = v12 + int32(8)
				v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 1))))
				if v129 != 0 {
				} else {
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
					if v131 == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v131
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
						v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
						F___wrap_free(m, v136)
						mBase = m.M
					}
				}
				{
					m.ExcTag = uint32(v121)
					m.ExcVals[0] = uint64(v122)
					m.ExcPending = 1
				}
				v152 = int32(m.ExcTag)
				v153 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v158 = F__ZNSt3__218condition_variableD2Ev(m, l0+int32(24))
				mBase = m.M
				v161 = m.ExcPending
				if v161 != 0 {
				} else {
					v162 = F__ZNSt3__25mutexD2Ev(m, l0)
					mBase = m.M
					v163 = m.ExcPending
					if v163 != 0 {
					} else {
						{
							m.ExcTag = uint32(v152)
							m.ExcVals[0] = uint64(v153)
							m.ExcPending = 1
						}
					}
				}
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v36 = l1 * int32(80)
			v37 = F__Znwm(m, v36)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				v121 = int32(m.ExcTag)
				v122 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v126 = v12 + int32(8)
				v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 1))))
				if v129 != 0 {
				} else {
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
					if v131 == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v131
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
						v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
						F___wrap_free(m, v136)
						mBase = m.M
					}
				}
				{
					m.ExcTag = uint32(v121)
					m.ExcVals[0] = uint64(v122)
					m.ExcPending = 1
				}
				v152 = int32(m.ExcTag)
				v153 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v158 = F__ZNSt3__218condition_variableD2Ev(m, l0+int32(24))
				mBase = m.M
				v161 = m.ExcPending
				if v161 != 0 {
				} else {
					v162 = F__ZNSt3__25mutexD2Ev(m, l0)
					mBase = m.M
					v163 = m.ExcPending
					if v163 != 0 {
					} else {
						{
							m.ExcTag = uint32(v152)
							m.ExcVals[0] = uint64(v153)
							m.ExcPending = 1
						}
					}
				}
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v37
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v37
				v41 = v37 + v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v41
				v45 = v37
				v46 = v36
				for {
					v53 = v45 + int32(44)
					v54 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4))) = v54
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4))) = v54
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v54
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(16858172)
					v65 = int32(80)
					v68 = v46 - v65
					if v68 != 0 {
						v45 = v45 + v65
						v46 = v68
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v41
				v70 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v70
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 8))) = int64(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v70)
				v77 = l0 + int32(84)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v77
				v80 = l1 << (uint(int32(2)) % 32)
				v81 = F__Znwm(m, v80)
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
					v83 = int32(m.ExcTag)
					v84 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v88 = v12 + int32(8)
					v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 1))))
					if v91 != 0 {
					} else {
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
						if v93 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = v93
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4)))
							F___wrap_free(m, v98)
							mBase = m.M
						}
					}
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					if v104 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v104
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						if v104 == int32(0) {
						} else {
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v110 == int32(0) {
							} else {
								v114 = F_malloc_usable_size(m, v104)
								mBase = m.M
								v117 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v114))
							}
						}
						F_dlfree(m, v104)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v83)
						m.ExcVals[0] = uint64(v84)
						m.ExcPending = 1
					}
					v152 = int32(m.ExcTag)
					v153 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v158 = F__ZNSt3__218condition_variableD2Ev(m, l0+int32(24))
					mBase = m.M
					v161 = m.ExcPending
					if v161 != 0 {
					} else {
						v162 = F__ZNSt3__25mutexD2Ev(m, l0)
						mBase = m.M
						v163 = m.ExcPending
						if v163 != 0 {
						} else {
							{
								m.ExcTag = uint32(v152)
								m.ExcVals[0] = uint64(v153)
								m.ExcPending = 1
							}
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v81
					v166 = v80 + v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v166
					if v80 != 0 {
						base.MemoryFill(m, v81, int32(0), v80)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v166
					v171, v171__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l0, int32(96), v171, v171__h)
					v175 = l1 & int32(3)
					if base.Ui32(int32(4)) <= base.Ui32(l1) {
						v178 = int32(2)
						v181 = int32(base.Ui32(l1)>>(uint(v178)%32)) & int32(16777215)
						v190 = int32(240)
						v191 = int32(0)
						for {
							v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
							v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v191)), 0, 4))) = v199 + v190 - int32(240)
							v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
							v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204+v191+int32(4))), 0, 4))) = v208 + v190 - int32(160)
							v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+v191+int32(8))), 0, 4))) = v217 + v190 - int32(80)
							v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
							v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+v191+int32(12))), 0, 4))) = v226 + v190
							v232 = v191 + int32(16)
							if v181<<(uint(int32(4))%32) != v232 {
								v190 = v190 + int32(320)
								v191 = v232
								continue
							} else {
								break
							}
							break
						}
						if v175 == int32(0) {
						} else {
							v244 = v181 << (uint(v178) % 32)
							v251 = v244 * int32(80)
							v252 = v244 << (uint(int32(2)) % 32)
							v256 = v175
							for {
								v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
								v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v252)), 0, 4))) = v260 + v251
								v268 = v256 - int32(1)
								if v268 != 0 {
									v251 = v251 + int32(80)
									v252 = v252 + int32(4)
									v256 = v268
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						v244 = v3
						v251 = v244 * int32(80)
						v252 = v244 << (uint(int32(2)) % 32)
						v256 = v175
						for {
							v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
							v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v252)), 0, 4))) = v260 + v251
							v268 = v256 - int32(1)
							if v268 != 0 {
								v251 = v251 + int32(80)
								v252 = v252 + int32(4)
								v256 = v268
								continue
							} else {
								break
							}
							break
						}
					}
					m.G0 = v12 + int32(16)
					return l0
				}
			}
		}
	}
}
