package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN5Field12store_binaryEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 48, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, int32(18521900))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v29 int64
	_ = v29
	var v34 int32
	_ = v34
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
	var v46 int64
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(800)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 8))) = int64(3289944948736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v9 + int32(34)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v22 != 0 {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4)))
		v28 = v23
	} else {
		v24 = m.G1
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(372))), 0, 4)))
		v28 = v27
	}
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1880, 8))) = v29 & int64(-2147483649)
	v34 = v9 + int32(12)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 132, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32, int32, int32) int32)(m, l0, v34, v34)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		v53 = int32(m.ExcTag)
		v54 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1880, 8))) = v29
		{
			m.ExcTag = uint32(v53)
			m.ExcVals[0] = uint64(v54)
			m.ExcPending = 1
		}
		v59 = int32(m.ExcTag)
		v60 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
		if v63 == int32(1) {
			v66 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v66)
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
			F_my_free(m, v68)
			mBase = m.M
			v70 = m.ExcPending
			if v70 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v78 = m.ExcPending
				if v78 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v59)
					m.ExcVals[0] = uint64(v60)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v59)
				m.ExcVals[0] = uint64(v60)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v41
		if v41 == int32(0) {
			v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v46
			v86 = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1880, 8))) = v29
			v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
			if v88 == int32(1) {
				v91 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v91)
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
				F_my_free(m, v93)
				mBase = m.M
				v95 = m.ExcPending
				if v95 != 0 {
					m.ExcPending = 0
					m.G0 = v9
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
					m.G0 = v9 + int32(800)
					return v86
				}
			} else {
				m.G0 = v9 + int32(800)
				return v86
			}
		} else {
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
			v50 = F_strmake_root(m, l1, v49, v41)
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				v53 = int32(m.ExcTag)
				v54 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1880, 8))) = v29
				{
					m.ExcTag = uint32(v53)
					m.ExcVals[0] = uint64(v54)
					m.ExcPending = 1
				}
				v59 = int32(m.ExcTag)
				v60 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
				if v63 == int32(1) {
					v66 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v66)
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
					F_my_free(m, v68)
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v59)
							m.ExcVals[0] = uint64(v60)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v59)
						m.ExcVals[0] = uint64(v60)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v50
				if v50 != 0 {
					v86 = int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(0)
					v86 = int32(1)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1880, 8))) = v29
				v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
				if v88 == int32(1) {
					v91 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v91)
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
					F_my_free(m, v93)
					mBase = m.M
					v95 = m.ExcPending
					if v95 != 0 {
						m.ExcPending = 0
						m.G0 = v9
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
						m.G0 = v9 + int32(800)
						return v86
					}
				} else {
					m.G0 = v9 + int32(800)
					return v86
				}
			}
		}
	}
}
func F__ZN5Field15make_send_fieldEP10Send_field(m *base.Module, l0 int32, l1 int32) {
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
	var v16 int64
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v34 int64
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int64
	_ = v49
	var v53 int64
	_ = v53
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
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
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v6 == int32(0) {
		v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 8))) = v34
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 8))) = v34
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 344, 4)))
		if v10 == int32(0) {
			v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 8))) = v34
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 8))) = v34
		} else {
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
			if v13 == int32(0) {
				v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 8))) = v34
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 8))) = v34
			} else {
				v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 344, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 8))) = v16
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 144, 4)))
				if v19 == int32(0) {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
					v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 352, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 8))) = v29
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 224, 4)))
					if v22 == int32(0) {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
						v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 352, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 8))) = v29
					} else {
						v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 8))) = v25
					}
				}
			}
		}
	}
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v40 == int32(0) {
		v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 8))) = v53
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 8))) = v53
	} else {
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 168, 4)))
		if v43 == int32(0) {
			v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 8))) = v53
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 8))) = v53
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v43
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 172, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v47
			v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 8))) = v49
		}
	}
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 8))) = v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v60
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 236, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v64
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 484, 4)))
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
		v70 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 2))) = uint16(v70)
		if v68 != 0 {
			v74 = v69 & int32(-2)
		} else {
			v74 = v69
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v74
		return
	}
}
func F__ZN5Field16do_field_decimalEPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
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
	v4 = m.G0
	v6 = v4 + int32(-64)
	m.G0 = v6
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v11 = F__ZN10my_decimalC2EP5Field(m, v4+int32(-56), v10)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32, int32) int32)(m, v13, v11)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			m.G0 = v6 - int32(-64)
			return
		}
	}
}
func F__ZN5Field18load_data_set_nullEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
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
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 192, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v16 != 0 {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
			v19 = v17 | v18
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v19)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v21 != 0 {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 352, 4)))
				v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
				v57 = v51 + int32(base.Ui32(v52)>>(uint(int32(3))%32))&int32(8184)
				v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v58 | int64(1)<<(uint(base.I64_extend_i32_u(v52))%64)
				m.G0 = v8 + int32(16)
				return int32(0)
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 484, 4)))
				if v23 != 0 {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 352, 4)))
					v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
					v57 = v51 + int32(base.Ui32(v52)>>(uint(int32(3))%32))&int32(8184)
					v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v58 | int64(1)<<(uint(base.I64_extend_i32_u(v52))%64)
					m.G0 = v8 + int32(16)
					return int32(0)
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 128, 4)))
					if l0 == v24 {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 352, 4)))
						v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
						v57 = v51 + int32(base.Ui32(v52)>>(uint(int32(3))%32))&int32(8184)
						v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v58 | int64(1)<<(uint(base.I64_extend_i32_u(v52))%64)
						m.G0 = v8 + int32(16)
						return int32(0)
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10364, 4)))
						if v27 < int32(2) {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 352, 4)))
							v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
							v57 = v51 + int32(base.Ui32(v52)>>(uint(int32(3))%32))&int32(8184)
							v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v58 | int64(1)<<(uint(base.I64_extend_i32_u(v52))%64)
							m.G0 = v8 + int32(16)
							return int32(0)
						} else {
							v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10072, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10072, 8))) = v30 + int64(1)
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2516, 4)))
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 1052, 4)))
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16248, 4)))
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 688, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 64, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v40
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v37
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v26, int32(1), int32(1263), v36, v8)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return int32(0)
							} else {
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 352, 4)))
								v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
								v57 = v51 + int32(base.Ui32(v52)>>(uint(int32(3))%32))&int32(8184)
								v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v58 | int64(1)<<(uint(base.I64_extend_i32_u(v52))%64)
								m.G0 = v8 + int32(16)
								return int32(0)
							}
						}
					}
				}
			}
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 484, 4)))
			if v23 != 0 {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 352, 4)))
				v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
				v57 = v51 + int32(base.Ui32(v52)>>(uint(int32(3))%32))&int32(8184)
				v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v58 | int64(1)<<(uint(base.I64_extend_i32_u(v52))%64)
				m.G0 = v8 + int32(16)
				return int32(0)
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 128, 4)))
				if l0 == v24 {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 352, 4)))
					v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
					v57 = v51 + int32(base.Ui32(v52)>>(uint(int32(3))%32))&int32(8184)
					v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v58 | int64(1)<<(uint(base.I64_extend_i32_u(v52))%64)
					m.G0 = v8 + int32(16)
					return int32(0)
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10364, 4)))
					if v27 < int32(2) {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 352, 4)))
						v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
						v57 = v51 + int32(base.Ui32(v52)>>(uint(int32(3))%32))&int32(8184)
						v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v58 | int64(1)<<(uint(base.I64_extend_i32_u(v52))%64)
						m.G0 = v8 + int32(16)
						return int32(0)
					} else {
						v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10072, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10072, 8))) = v30 + int64(1)
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2516, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 1052, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16248, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 688, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 64, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v40
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v37
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v26, int32(1), int32(1263), v36, v8)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 352, 4)))
							v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
							v57 = v51 + int32(base.Ui32(v52)>>(uint(int32(3))%32))&int32(8184)
							v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8))) = v58 | int64(1)<<(uint(base.I64_extend_i32_u(v52))%64)
							m.G0 = v8 + int32(16)
							return int32(0)
						}
					}
				}
			}
		}
	}
}
func F__ZN5Field19val_datetime_packedEP3THD(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v47 int64
	_ = v47
	var v48 int64
	_ = v48
	var v58 int64
	_ = v58
	var v66 int64
	_ = v66
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v70 int64
	_ = v70
	v4 = int64(0)
	v5 = m.G0
	v7 = v5 - int32(80)
	m.G0 = v7
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v13&int32(4) != 0 {
		v16 = int32(64)
	} else {
		v16 = int32(32)
	}
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 428, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32, int32, int32) int32)(m, l0, v7+int32(44), v16|int32(33554433))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int64(0)
	} else {
		if v21 != 0 {
			v70 = v4
			m.G0 = v7 + int32(80)
			return v70
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
			if v25 != int32(2) {
				v39 = v7 + int32(44)
				v42 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4))))
				v43 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))))
				v44 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))))
				v45 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))))
				v46 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4))))
				v47 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))))
				v48 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))))
				v58 = int64(60)
				v66 = v42 + (v43+(v44+(v45+(v46+(v47+v48*int64(13))<<(uint(int64(5))%64))*int64(24))*v58)*v58)*int64(1000000)
				v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 1))))
				if v68 != 0 {
					v69 = int64(0) - v66
				} else {
					v69 = v66
				}
				v70 = v69
				m.G0 = v7 + int32(80)
				return v70
			} else {
				v35 = F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t(m, l1, v7+int32(44), v7+int32(8), int32(0))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int64(0)
				} else {
					if v35 != 0 {
						v70 = v4
					} else {
						v39 = v7 + int32(8)
						v42 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4))))
						v43 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))))
						v44 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))))
						v45 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))))
						v46 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4))))
						v47 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))))
						v48 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))))
						v58 = int64(60)
						v66 = v42 + (v43+(v44+(v45+(v46+(v47+v48*int64(13))<<(uint(int64(5))%64))*int64(24))*v58)*v58)*int64(1000000)
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 1))))
						if v68 != 0 {
							v69 = int64(0) - v66
						} else {
							v69 = v66
						}
						v70 = v69
					}
					m.G0 = v7 + int32(80)
					return v70
				}
			}
		}
	}
}
func F__ZN5Field35store_from_statistical_minmax_fieldEPS_P6StringP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 132, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v11, v12, int32(18521900))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			return v16
		}
	}
}
func F__ZN5Field8val_uintEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v12 int64
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 116, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int64(0)
	} else {
		v9 = int64(0)
		if v9 < v5 {
			v12 = v5
		} else {
			v12 = v9
		}
		return v12
	}
}
func F__ZN5Inet412ascii_to_fbtEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v60 int32
	_ = v60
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
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v92 int32
	_ = v92
	v4 = int32(0)
	if base.Ui32(l2-int32(16)) < base.Ui32(int32(-9)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	goto L3
L3:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v15 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return v92
L5:
	;
	if v76&int32(255) == int32(46) {
		goto L22
	} else {
		goto L23
	}
L6:
	;
	v74 = v4
	v75 = v4
	v76 = v4
	goto L5
L7:
	;
	goto L8
L8:
	;
	v23 = int32(0)
	v24 = l1 + int32(1)
	v25 = v15
	v26 = v4
	v27 = v4
	goto L9
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v31)), 1, 1))))
	if v33&int32(4) != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v74 = v63
	v75 = v64
	v76 = v25
	goto L5
L11:
	;
	if base.Ui32(l1+l2) <= base.Ui32(v24) {
		v74 = v63
		v75 = v64
		v76 = v25
		goto L5
	} else {
		goto L20
	}
L12:
	;
	v36 = int32(1)
	if int32(2) < v23 {
		v92 = v36
		goto L4
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v49 = int32(1)
	if v25 != int32(46) {
		v92 = v49
		goto L4
	} else {
		goto L17
	}
L15:
	;
	v44 = base.I32_extend8_s(v25) + v26*int32(10) - int32(48)
	if int32(255) < v44 {
		v92 = v36
		goto L4
	} else {
		goto L16
	}
L16:
	;
	v63 = v44
	v64 = v27
	v65 = v23 + int32(1)
	goto L11
L17:
	;
	if v23 == int32(0) {
		v92 = v49
		goto L4
	} else {
		goto L18
	}
L18:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v27)), 0, 1))) = uint8(v26)
	if int32(2) < v27 {
		v92 = v49
		goto L4
	} else {
		goto L19
	}
L19:
	;
	v60 = int32(0)
	v63 = v60
	v64 = v27 + int32(1)
	v65 = v60
	goto L11
L20:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v67 != 0 {
		v23 = v65
		v24 = v24 + int32(1)
		v25 = v67
		v26 = v63
		v27 = v64
		goto L9
	} else {
		goto L21
	}
L21:
	;
	goto L10
L22:
	;
	return int32(1)
L23:
	;
	goto L24
L24:
	;
	if v75 != int32(3) {
		v92 = int32(1)
		goto L4
	} else {
		goto L25
	}
L25:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v74)
	v92 = int32(0)
	goto L4
}
func F__ZN5Inet612ascii_to_fbtEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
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
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v180 int32
	_ = v180
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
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
	var v243 int32
	_ = v243
	var v251 int32
	_ = v251
	var v261 int32
	_ = v261
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v432 int32
	_ = v432
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v504 int32
	_ = v504
	var v509 int32
	_ = v509
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v537 int32
	_ = v537
	var v543 int32
	_ = v543
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v595 int32
	_ = v595
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v618 int32
	_ = v618
	var v619, v619__h uint64
	_, _ = v619, v619__h
	var v622, v622__h uint64
	_, _ = v622, v622__h
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v638 int32
	_ = v638
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v711 int32
	_ = v711
	var v740 int32
	_ = v740
	v4 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	if base.Ui32(l2-int32(40)) < base.Ui32(int32(-38)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v23 + int32(16)
	return v740
L2:
	;
	v740 = int32(1)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v30, v30__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(0), v30, v30__h)
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v33 == int32(58) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v37 != int32(58) {
		v740 = int32(1)
		goto L1
	} else {
		goto L8
	}
L6:
	;
	v43 = l1
	goto L7
L7:
	;
	v44 = l1 + l2
	if base.Ui32(v44) <= base.Ui32(v43) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v43 = l1 + int32(1)
	goto L7
L9:
	;
	v740 = base.B2i32(v711 < int32(16))
	goto L1
L10:
	;
	v711 = int32(0)
	goto L9
L11:
	;
	goto L12
L12:
	;
	v54 = v43 + int32(1)
	v55 = v4
	v56 = v4
	v57 = v4
	v58 = v4
	v59 = v44 - v43
	v63 = v43
	v66 = l0
	goto L14
L13:
	;
	if v564 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L14:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54-int32(1))), 0, 1))))
	if v74 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v537 = int32(1)
	if int32(0) < v529 {
		goto L119
	} else {
		goto L120
	}
L16:
	;
	goto L15
L17:
	;
	v529 = v55
	v530 = v56
	v531 = v57
	v532 = v58
	goto L16
L18:
	;
	goto L19
L19:
	;
	switch v74 - int32(46) {
	case 0:
		goto L22
	default:
		goto L21
	case 12:
		goto L23
	}
L20:
	;
	v523 = int32(1)
	v527 = v59 - v523
	if v527 != 0 {
		v54 = v54 + v523
		v55 = v517
		v56 = v518
		v57 = v519
		v58 = v520
		v59 = v527
		v63 = v522
		v66 = l0 + v519
		goto L14
	} else {
		goto L118
	}
L21:
	;
	v352 = int32(16904432)
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522056, 0, 4)))
	v356 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354+v74)), 0, 1))))
	v357 = int32(17)
	goto L85
L22:
	;
	v104 = int32(1)
	if int32(12) < v57 {
		v740 = v104
		goto L1
	} else {
		goto L31
	}
L23:
	;
	if v55 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v81 = int32(0)
	if v58 == v81 {
		v517 = v81
		v518 = v56
		v519 = v57
		v520 = v66
		v522 = v54
		goto L20
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v85 = int32(1)
	if base.Ui32(v44) <= base.Ui32(v54) {
		v740 = v85
		goto L1
	} else {
		goto L28
	}
L27:
	;
	v740 = int32(1)
	goto L1
L28:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	if v87 == int32(0) {
		v740 = v85
		goto L1
	} else {
		goto L29
	}
L29:
	;
	if base.Ui32(int32(14)) < base.Ui32(v57) {
		v740 = v85
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v92 = int32(8)
	v98 = v56<<(uint(v92)%32) | int32(base.Ui32(v56&int32(65280))>>(uint(v92)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 2))) = uint16(v98)
	v102 = int32(0)
	v517 = v102
	v518 = v102
	v519 = v57 + int32(2)
	v520 = v58
	v522 = v54
	goto L20
L31:
	;
	v108 = v23 + int32(8)
	v109 = v44 - v63
	v110 = int32(0)
	v112 = m.G0
	v113 = int32(32)
	v114 = v112 - v113
	m.G0 = v114
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18522025, 0, 1))))
	if v117&v113 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	m.G0 = v114 + int32(32)
	if v335 != 0 {
		v740 = v104
		goto L1
	} else {
		goto L77
	}
L33:
	;
	v335 = int32(0)
	goto L32
L34:
	;
	v120 = int32(1)
	v123 = int32(18522012)
	v124 = int32(16)
	v128 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v114+int32(4), v123, v114+v124, v124, v123, v63, v109, v109)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v216 = int32(1)
	if base.Ui32(v109-int32(16)) < base.Ui32(int32(-9)) {
		v335 = v216
		goto L32
	} else {
		goto L58
	}
L37:
	;
	return int32(0)
L38:
	;
	if base.Ui32(v128-int32(16)) < base.Ui32(int32(-9)) {
		v335 = v120
		goto L32
	} else {
		goto L39
	}
L39:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 1))))
	if v136 == int32(0) {
		v335 = v120
		goto L32
	} else {
		goto L40
	}
L40:
	;
	v140 = v114 + int32(16)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v151 = v136
	v152 = int32(0)
	v153 = v140 | int32(1)
	v156 = v110
	v157 = v110
	v162 = v147
	goto L41
L41:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v151)), 1, 1))))
	if v170&int32(4) != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	if v151&int32(255) == int32(46) {
		v335 = v120
		goto L32
	} else {
		goto L56
	}
L43:
	;
	if base.Ui32(v153) < base.Ui32(v140+v128) {
		goto L52
	} else {
		goto L53
	}
L44:
	;
	if int32(2) < v152 {
		v335 = v120
		goto L32
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	if v151 != int32(46) {
		v335 = v120
		goto L32
	} else {
		goto L49
	}
L47:
	;
	v180 = base.I32_extend8_s(v151) + v156*int32(10) - int32(48)
	if int32(255) < v180 {
		v335 = v120
		goto L32
	} else {
		goto L48
	}
L48:
	;
	v199 = v180
	v200 = v157
	v201 = v162
	v202 = v152 + int32(1)
	goto L43
L49:
	;
	if v152 == int32(0) {
		v335 = v120
		goto L32
	} else {
		goto L50
	}
L50:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v108)), 0, 1))) = uint8(v156)
	if int32(2) < v157 {
		v335 = v120
		goto L32
	} else {
		goto L51
	}
L51:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v197 = int32(0)
	v199 = v197
	v200 = v157 + int32(1)
	v201 = v196
	v202 = v197
	goto L43
L52:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	if v204 != 0 {
		v151 = v204
		v152 = v202
		v153 = v153 + int32(1)
		v156 = v199
		v157 = v200
		v162 = v201
		goto L41
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	goto L42
L55:
	;
	goto L54
L56:
	;
	if v200 != int32(3) {
		v335 = v120
		goto L32
	} else {
		goto L57
	}
L57:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 3, 1))) = uint8(v199)
	goto L33
L58:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if v221 == int32(0) {
		v335 = v216
		goto L32
	} else {
		goto L59
	}
L59:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v232 = v221
	v233 = int32(0)
	v234 = v63 + int32(1)
	v237 = v110
	v238 = v110
	v243 = v228
	goto L60
L60:
	;
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+v232)), 1, 1))))
	if v251&int32(4) != 0 {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	if v232&int32(255) == int32(46) {
		v335 = v216
		goto L32
	} else {
		goto L75
	}
L62:
	;
	if base.Ui32(v234) < base.Ui32(v63+v109) {
		goto L71
	} else {
		goto L72
	}
L63:
	;
	if int32(2) < v233 {
		v335 = v216
		goto L32
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	if v232 != int32(46) {
		v335 = v216
		goto L32
	} else {
		goto L68
	}
L66:
	;
	v261 = base.I32_extend8_s(v232) + v237*int32(10) - int32(48)
	if int32(255) < v261 {
		v335 = v216
		goto L32
	} else {
		goto L67
	}
L67:
	;
	v280 = v261
	v281 = v238
	v282 = v243
	v283 = v233 + int32(1)
	goto L62
L68:
	;
	if v233 == int32(0) {
		v335 = v216
		goto L32
	} else {
		goto L69
	}
L69:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238+v108)), 0, 1))) = uint8(v237)
	if int32(2) < v238 {
		v335 = v216
		goto L32
	} else {
		goto L70
	}
L70:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v278 = int32(0)
	v280 = v278
	v281 = v238 + int32(1)
	v282 = v277
	v283 = v278
	goto L62
L71:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
	if v285 != 0 {
		v232 = v285
		v233 = v283
		v234 = v234 + int32(1)
		v237 = v280
		v238 = v281
		v243 = v282
		goto L60
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	goto L61
L74:
	;
	goto L73
L75:
	;
	if v281 != int32(3) {
		v335 = v216
		goto L32
	} else {
		goto L76
	}
L76:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 3, 1))) = uint8(v280)
	goto L33
L77:
	;
	if l1 == v63 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v342 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 10, 2))) = uint16(v342)
	v346 = v57 + int32(12)
	goto L80
L79:
	;
	v346 = v57
	goto L80
L80:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v346)), 0, 4))) = v348
	v559 = v346 + int32(4)
	v563 = v104
	v564 = v58
	goto L13
L81:
	;
	v509 = base.B2i32(v504 != int32(0)) & base.B2i32(v55 < int32(4))
	if v509 != 0 {
		goto L115
	} else {
		goto L116
	}
L82:
	;
	v504 = int32(0)
	goto L81
L83:
	;
	v482 = v474
	v483 = v475
	goto L109
L84:
	;
	goto L100
L85:
	;
	goto L84
L100:
	;
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16904432, 0, 1))))
	if v432 == v356&int32(255) {
		v466 = v352
		v467 = v357
		goto L101
	} else {
		goto L102
	}
L101:
	;
	if v467 == int32(0) {
		goto L82
	} else {
		goto L108
	}
L102:
	;
	goto L103
L103:
	;
	v445 = v352
	v446 = v357
	goto L104
L104:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4)))
	v450 = v449 ^ v356&int32(255)*int32(16843009)
	v453 = int32(-2139062144)
	if (int32(16843008)-v450|v450)&v453 != v453 {
		v474 = v445
		v475 = v446
		goto L83
	} else {
		goto L106
	}
L105:
	;
	v466 = v458
	v467 = v460
	goto L101
L106:
	;
	v457 = int32(4)
	v458 = v445 + v457
	v460 = v446 - v457
	if base.Ui32(int32(3)) < base.Ui32(v460) {
		v445 = v458
		v446 = v460
		goto L104
	} else {
		goto L107
	}
L107:
	;
	goto L105
L108:
	;
	v474 = v466
	v475 = v467
	goto L83
L109:
	;
	v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 1))))
	if v356&int32(255) == v485 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	goto L82
L111:
	;
	v504 = v482
	goto L81
L112:
	;
	goto L113
L113:
	;
	v487 = int32(1)
	v490 = v483 - v487
	if v490 != 0 {
		v482 = v482 + v487
		v483 = v490
		goto L109
	} else {
		goto L114
	}
L114:
	;
	goto L110
L115:
	;
	v517 = v55 + v509
	v518 = v504 - int32(16904432) | v56<<(uint(int32(4))%32)
	v519 = v57
	v520 = v58
	v522 = v63
	goto L20
L116:
	;
	goto L117
L117:
	;
	v740 = int32(1)
	goto L1
L118:
	;
	v529 = v517
	v530 = v518
	v531 = v519
	v532 = v520
	goto L16
L119:
	;
	if int32(14) < v531 {
		v740 = v537
		goto L1
	} else {
		goto L122
	}
L120:
	;
	v553 = v531
	goto L121
L121:
	;
	v559 = v553
	v563 = v537
	v564 = v532
	goto L13
L122:
	;
	v543 = int32(8)
	v549 = v530<<(uint(v543)%32) | int32(base.Ui32(v530&int32(65280))>>(uint(v543)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v531)), 0, 2))) = uint16(v549)
	v553 = v531 + int32(2)
	goto L121
L123:
	;
	v711 = v559
	goto L9
L124:
	;
	goto L125
L125:
	;
	v576 = int32(16)
	if v559 == v576 {
		v740 = v563
		goto L1
	} else {
		goto L126
	}
L126:
	;
	v579 = int32(1)
	v580 = l0 + v559
	v581 = v580 - v564
	if v581 <= int32(0) {
		v711 = v576
		goto L9
	} else {
		goto L127
	}
L127:
	;
	if base.Ui32(v581) < base.Ui32(int32(16)) {
		v638 = v579
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v711 = int32(16)
	goto L9
L129:
	;
	v659 = l0 - v638 + int32(16)
	v660 = v580 - v638 - v564
	goto L136
L130:
	;
	if base.B2i32(base.Ui32(v564) < base.Ui32(l0+int32(16)))&base.B2i32(base.Ui32(v564-v559+int32(16)) < base.Ui32(v580)) != 0 {
		v638 = v579
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v595 = v581 & int32(2147483632)
	v600 = v580 - int32(16)
	v601 = l0
	v603 = v595
	goto L132
L132:
	;
	v618 = int32(0)
	v622, v622__h = 0x0, 0x0
	base.Simd_p_fx337(m, v600, v601, v622, v622__h)
	v625 = int32(16)
	v630 = v603 - v625
	if v630 != 0 {
		v600 = v600 - v625
		v601 = v601 - v625
		v603 = v630
		goto L132
	} else {
		goto L134
	}
L133:
	;
	if v581 == v595 {
		goto L128
	} else {
		goto L135
	}
L134:
	;
	goto L133
L135:
	;
	v638 = v595 | int32(1)
	goto L129
L136:
	;
	v677 = v660 + v564
	v678 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 1))) = uint8(v678)
	v680 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 0, 1))) = uint8(v680)
	v682 = int32(1)
	v685 = v660 - v682
	if v685 != int32(-1) {
		v659 = v659 - v682
		v660 = v685
		goto L136
	} else {
		goto L138
	}
L137:
	;
	goto L128
L138:
	;
	goto L137
}
func F__ZN5TABLE18period_make_insertEP4ItemP5Field(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v54 int64
	_ = v54
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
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
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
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
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175, v175__h uint64
	_, _ = v175, v175__h
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int64
	_ = v180
	var v183, v183__h uint64
	_, _ = v183, v183__h
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 416, 8)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 424, 4)))
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	base.MemoryCopy(m, v20, v21, v19)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v23 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 64, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, int32(1))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L17
	} else {
		goto L18
	}
L5:
	;
	v78 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 596, 4)))
	v34 = v13 - (v27*int32(24)+int32(15))&int32(-16)
	m.G0 = v34
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v36 == int32(0) {
		v78 = v34
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v44 = v36
	v45 = v34
	v46 = v23 + int32(4)
	goto L9
L9:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 96, 1))))
	if v51&int32(16) != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v78 = v34
	goto L4
L11:
	;
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 168, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 8))) = v54
	v58 = int32(0)
	base.Simd_p_fx324(m, v44, v45)
	v60 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 156, 8))) = v60
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 164, 8))) = v60
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 172, 2))) = uint16(v58)
	v68 = v45 + int32(24)
	goto L13
L12:
	;
	v68 = v45
	goto L13
L13:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v69 != 0 {
		v44 = v69
		v45 = v68
		v46 = v46 + int32(4)
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
L15:
	;
	m.G0 = v13 + int32(16)
	return v220
L16:
	;
	if v78 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L17:
	;
	return int32(0)
L18:
	;
	if v85 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v89 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v89)
	v143 = v85
	goto L16
L20:
	;
	goto L21
L21:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v91 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v102 = F__ZN5TABLE23update_generated_fieldsEv(m, l0)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L17
	} else {
		goto L25
	}
L23:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 688, 4)))
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v96*int32(120))), 33, 1))))
	if v100 != 0 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v91
	goto L22
L25:
	;
	v104 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v104)
	if v102 != 0 {
		v143 = v102
		goto L16
	} else {
		goto L26
	}
L26:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v106 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v107 = int32(1)
	v108 = int32(0)
	v114 = F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m, v106, v15, v108, v108, v107, v13+int32(15), v108)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L17
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v129 = F__ZN7handler12ha_write_rowEPKh(m, v127, v128)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L17
	} else {
		goto L38
	}
L30:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))))
	if v116 == int32(1) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 424, 4)))
	if v120 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	if v114 != 0 {
		v143 = v107
		goto L16
	} else {
		goto L37
	}
L34:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	base.MemoryCopy(m, v121, v122, v120)
	goto L36
L35:
	;
	goto L36
L36:
	;
	v220 = int32(0)
	goto L15
L37:
	;
	goto L29
L38:
	;
	if v129 != 0 {
		v143 = v129
		goto L16
	} else {
		goto L39
	}
L39:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v131 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v143 = int32(0)
	goto L16
L41:
	;
	goto L42
L42:
	;
	v135 = int32(0)
	v136 = int32(1)
	v140 = F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m, v131, v15, v135, v136, v136, v135, v135)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L17
	} else {
		goto L43
	}
L43:
	;
	v143 = v140
	goto L16
L44:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 424, 4)))
	if v204 != 0 {
		goto L57
	} else {
		goto L58
	}
L45:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	if v147 == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v155 = v147
	v157 = v146 + int32(4)
	v158 = v78
	goto L47
L47:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 96, 1))))
	if v162&int32(16) != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L44
L49:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 172, 1))))
	if v165 == int32(1) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	v189 = v158
	goto L51
L51:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	if v190 != 0 {
		v155 = v190
		v157 = v157 + int32(4)
		v158 = v189
		goto L47
	} else {
		goto L56
	}
L52:
	;
	v168 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 172, 1))) = uint8(v168)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 156, 4)))
	F_my_free(m, v170)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L17
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v175, v175__h = 0x0, 0x0
	v176 = int32(0)
	base.Simd_p_v128_store(m, v155+int32(156), v176, v175, v175__h)
	v179 = v155 + int32(152)
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 16, 8))) = v180
	base.Simd_p_fx0(m, v158, v179)
	v189 = v158 + int32(24)
	goto L51
L55:
	;
	goto L54
L56:
	;
	goto L48
L57:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	base.MemoryCopy(m, v205, v206, v204)
	goto L59
L58:
	;
	goto L59
L59:
	;
	if v143 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v220 = int32(0)
	goto L15
L61:
	;
	goto L62
L62:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 380, 4)))
	m.T0[v213].(func(*base.Module, int32, int64))(m, v211, v17)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L17
	} else {
		goto L63
	}
L63:
	;
	v220 = v143
	goto L15
}
func F__ZN5TABLE19restore_blob_valuesEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if l2 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v13 = v6
	v14 = l1
	v16 = v5 + int32(4)
	goto L6
L4:
	;
	goto L5
L5:
	;
	v56 = v6
	v57 = l1
	v58 = v5 + int32(4)
	goto L17
L6:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 1))))
	if v17&int32(16) == int32(0) {
		v50 = v14
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L1
L8:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v53 != 0 {
		v13 = v53
		v14 = v50
		v16 = v16 + int32(4)
		goto L6
	} else {
		goto L16
	}
L9:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v23 == int32(1) {
		v50 = v14
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 1))))
	if v26 == int32(1) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v29 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 1))) = uint8(v29)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 4)))
	F_my_free(m, v31)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v36, v36__h = 0x0, 0x0
	v37 = int32(0)
	base.Simd_p_v128_store(m, v13+int32(156), v37, v36, v36__h)
	v40 = v13 + int32(152)
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 8))) = v41
	base.Simd_p_fx0(m, v14, v40)
	v50 = v14 + int32(24)
	goto L8
L14:
	;
	return
L15:
	;
	goto L13
L16:
	;
	goto L7
L17:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 96, 1))))
	if v60&int32(16) != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L1
L19:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 172, 1))))
	if v63 == int32(1) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v87 = v57
	goto L21
L21:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v88 != 0 {
		v56 = v88
		v57 = v87
		v58 = v58 + int32(4)
		goto L17
	} else {
		goto L26
	}
L22:
	;
	v66 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 172, 1))) = uint8(v66)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 156, 4)))
	F_my_free(m, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L14
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v73, v73__h = 0x0, 0x0
	v74 = int32(0)
	base.Simd_p_v128_store(m, v56+int32(156), v74, v73, v73__h)
	v77 = v56 + int32(152)
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16, 8))) = v78
	base.Simd_p_fx0(m, v57, v77)
	v87 = v57 + int32(24)
	goto L21
L25:
	;
	goto L24
L26:
	;
	goto L18
}
func F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int64
	_ = v75
	var v82 int32
	_ = v82
	var v87 int64
	_ = v87
	var v88 int64
	_ = v88
	var v92 int64
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v106 int32
	_ = v106
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int64
	_ = v132
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156, v156__h uint64
	_, _ = v156, v156__h
	var v157 int32
	_ = v157
	var v158, v158__h uint64
	_, _ = v158, v158__h
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v175 int64
	_ = v175
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(16782440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = int32(16839516)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v4
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v25 = v14 + int32(12)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v32
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v34
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v36
	goto L1
L1:
	;
	if base.Ui32(int32(3)) < base.Ui32(l2) {
		v50 = v4
		goto L2
	} else {
		goto L3
	}
L2:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if v52 != 0 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	if l2 == int32(1) {
		v50 = v4
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v44 = v14 + int32(4)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 10680, 4)))
	if v46 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v50 = int32(1)
	goto L2
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v46
	goto L8
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 10680, 4))) = v44
	goto L5
L9:
	;
	v58 = v52
	v59 = v51 + int32(4)
	goto L12
L10:
	;
	goto L11
L11:
	;
	if v50 != 0 {
		goto L38
	} else {
		goto L39
	}
L12:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 124, 4)))
	switch l2 {
	case 0:
		goto L20
	case 1, 2:
		goto L16
	case 3, 4:
		goto L18
	case 5:
		goto L19
	default:
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	if v196 != 0 {
		v58 = v196
		v59 = v59 + int32(4)
		goto L12
	} else {
		goto L37
	}
L15:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 64, 4)))
	v188 = m.T0[v187].(func(*base.Module, int32, int32, int32) int32)(m, v184, v58, int32(0))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L32
	} else {
		goto L36
	}
L16:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v169 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 100, 2))))
	v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(base.Ui32(v169)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v175)>>(uint(base.I64_extend_i32_u(v169))%64)))&int32(1) == int32(0) {
		goto L14
	} else {
		goto L35
	}
L17:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 64, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32, int32, int32) int32)(m, v142, v58, int32(0))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L32
	} else {
		goto L33
	}
L18:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	if v116 == int32(1) {
		goto L14
	} else {
		goto L29
	}
L19:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 96, 1))))
	if v99&int32(16) == int32(0) {
		goto L15
	} else {
		goto L28
	}
L20:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 100, 2))))
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(base.Ui32(v69)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if int64(base.Ui64(v75)>>(uint(base.I64_extend_i32_u(v69))%64))&int64(1) == int64(0) {
		goto L14
	} else {
		goto L21
	}
L21:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 392, 4)))
	if base.Ui32(v82) <= base.Ui32(int32(63)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v87 = int64(1) << (uint(base.I64_extend_i32_u(v82)) % 64)
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 72, 8)))
	if v87&v88 != int64(0) {
		goto L14
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	if v96 != int32(1) {
		goto L17
	} else {
		goto L27
	}
L25:
	;
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 56, 8)))
	if v92&v87 != int64(0) {
		goto L17
	} else {
		goto L26
	}
L26:
	;
	goto L14
L27:
	;
	goto L14
L28:
	;
	v104 = int32(176)
	v106 = int32(152)
	base.Simd_p_fx323(m, v58)
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 172, 1))))
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 196, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 172, 1))) = uint8(v113)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 196, 1))) = uint8(v112)
	goto L17
L29:
	;
	v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 97, 2))))
	if v119&int32(4160) == int32(0) {
		goto L14
	} else {
		goto L30
	}
L30:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 100, 2))))
	v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(base.Ui32(v126)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if int64(base.Ui64(v132)>>(uint(base.I64_extend_i32_u(v126))%64))&int64(1) == int64(0) {
		goto L14
	} else {
		goto L31
	}
L31:
	;
	goto L17
L32:
	;
	return int32(0)
L33:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 96, 1))))
	if v150&int32(16) == int32(0) {
		goto L14
	} else {
		goto L34
	}
L34:
	;
	v155 = int32(176)
	v157 = int32(152)
	base.Simd_p_fx323(m, v58)
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 172, 1))))
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 196, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 172, 1))) = uint8(v164)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 196, 1))) = uint8(v163)
	goto L14
L35:
	;
	goto L15
L36:
	;
	goto L14
L37:
	;
	goto L13
L38:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 10680, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 10680, 4))) = v210
	goto L41
L39:
	;
	goto L40
L40:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v215 = v14 + int32(12)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4))) = v216
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 4))) = v218
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 4))) = v220
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 20, 4))) = v222
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 16, 4))) = v224
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 24, 4))) = v226
	goto L42
L41:
	;
	goto L40
L42:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 16248, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 556, 4)))
	m.G0 = v14 + int32(32)
	return base.B2i32(v230 == int32(5))
}
func F__ZN5TABLE22insert_portion_of_timeEP3THDRK19vers_select_conds_tPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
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
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v65 int32
	_ = v65
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 336, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32) int64)(m, v10, l1)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 336, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32, int32) int64)(m, v17, l1)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 336, 4)))
			v25 = m.T0[v24].(func(*base.Module, int32, int32) int64)(m, v22, l1)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 336, 4)))
				v30 = m.T0[v29].(func(*base.Module, int32, int32) int64)(m, v27, l1)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v13 < v20 {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 806, 2))))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v36<<(uint(int32(2))%32))), 0, 4)))
						v41 = F__ZN5TABLE18period_make_insertEP4ItemP5Field(m, l0, v33, v40)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							if v41 != 0 {
								v65 = v41
								return v65
							} else {
								v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v43 + int64(1)
								if v25 <= v30 {
									v65 = int32(0)
									return v65
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 804, 2))))
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v53<<(uint(int32(2))%32))), 0, 4)))
									v58 = F__ZN5TABLE18period_make_insertEP4ItemP5Field(m, l0, v50, v57)
									mBase = m.M
									v59 = m.ExcPending
									if v59 != 0 {
										return int32(0)
									} else {
										if v58 != 0 {
											v65 = v58
										} else {
											v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v60 + int64(1)
											v65 = int32(0)
										}
										return v65
									}
								}
							}
						}
					} else {
						if v25 <= v30 {
							v65 = int32(0)
							return v65
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 804, 2))))
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v53<<(uint(int32(2))%32))), 0, 4)))
							v58 = F__ZN5TABLE18period_make_insertEP4ItemP5Field(m, l0, v50, v57)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return int32(0)
							} else {
								if v58 != 0 {
									v65 = v58
								} else {
									v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v60 + int64(1)
									v65 = int32(0)
								}
								return v65
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN5TABLE23best_range_rowid_filterEjddddPd(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v19 int32
	_ = v19
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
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
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v83 int64
	_ = v83
	var v103 int64
	_ = v103
	var v106 int32
	_ = v106
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 float64
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v135 float64
	_ = v135
	var v136 float64
	_ = v136
	var v137 float64
	_ = v137
	var v140 float64
	_ = v140
	var v141 float64
	_ = v141
	var v148 int32
	_ = v148
	var v151 float64
	_ = v151
	var v152 int64
	_ = v152
	var v154 float64
	_ = v154
	var v156 float64
	_ = v156
	var v158 float64
	_ = v158
	var v159 int32
	_ = v159
	var v160 float64
	_ = v160
	var v166 float64
	_ = v166
	var v167 float64
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 float64
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 float64
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 float64
	_ = v190
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v211 int32
	_ = v211
	v8 = int32(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
	if v19 == v8 {
		v211 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v211
L2:
	;
	v24 = int64(1) << (uint(base.I64_extend_i32_u(l1)) % 64)
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	if v24&v25 != int64(0) {
		v211 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v31 = l1 * int32(120)
	v32 = v29 + v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4)))
	if v33 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v106 = int32(0)
	v118 = v106
	v119 = v106
	v120 = v8
	v121 = float64(1.7976931348623157e+308)
	v122 = v106
	goto L16
L5:
	;
	v45 = int32(0)
	v47 = v29
	v48 = v8
	goto L9
L6:
	;
	goto L5
L7:
	;
	goto L8
L8:
	;
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 8)))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 48, 8)))
	v103 = v35 | v36
	goto L4
L9:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v31)), 72, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v45)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 240, 4)))
	v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
	if v76 == int32(0) {
		v211 = v8
		goto L1
	} else {
		goto L15
	}
L11:
	;
	return int32(0)
L12:
	;
	if v62 == int32(252) {
		v211 = v8
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v71 = v48 + int32(1)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v31)), 20, 4)))
	if base.Ui32(v71) < base.Ui32(v74) {
		v45 = v45 + int32(28)
		v47 = v72
		v48 = v71
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
L15:
	;
	v81 = v72 + l1*int32(120)
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 40, 8)))
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 48, 8)))
	v103 = v82 | v83
	goto L4
L16:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 708, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v118)), 0, 4)))
	v130 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4))))
	if base.I32_wrap_i64(int64(base.Ui64(v103|v24)>>(uint(v130)%64)))&int32(1) != 0 {
		v188 = v119
		v189 = v120
		v190 = v121
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v211 = v189
	goto L1
L18:
	;
	v197 = v122 + int32(1)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
	if base.Ui32(v197) < base.Ui32(v198) {
		v118 = v118 + int32(4)
		v119 = v188
		v120 = v189
		v121 = v190
		v122 = v197
		goto L16
	} else {
		goto L43
	}
L19:
	;
	v135 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 96, 8)))
	v136 = base.F64_mul(l2, v135)
	v137 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
	if base.F64_lt(v136, v137) != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v136
	v140 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 96, 8)))
	v141 = v140
	goto L22
L21:
	;
	v141 = v135
	goto L22
L22:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 104, 4)))
	if v148 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v151 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 48, 8)))
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 8)))
	v154 = F_log2(m, base.F64_convert_i64_u(v152))
	mBase = m.M
	v156 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 40, 8)))
	v158 = base.F64_add(base.F64_mul(v151, v154), v156)
	goto L25
L24:
	;
	v158 = float64(0)
	goto L25
L25:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v160 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 2040, 8)))
	v166 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 24, 8)))
	v167 = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(v136, v160), base.F64_add(base.F64_mul(l2, v158), base.F64_add(base.F64_mul(l3, v141), base.F64_mul(l4, base.F64_sub(float64(1), v141))))), l5), v166)
	if v119&int32(1) != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 108, 1))))
	v172 = v170 & base.F64_lt(v167, v121)
	if v172 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v176 = base.F64_lt(v167, v121)
	if v176 != 0 {
		goto L35
	} else {
		goto L36
	}
L29:
	;
	v173 = v129
	goto L31
L30:
	;
	v173 = v120
	goto L31
L31:
	;
	if v172 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v174 = v167
	goto L34
L33:
	;
	v174 = v121
	goto L34
L34:
	;
	v188 = int32(1)
	v189 = v173
	v190 = v174
	goto L18
L35:
	;
	v177 = v129
	goto L37
L36:
	;
	v177 = v120
	goto L37
L37:
	;
	if v176 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v178 = v167
	goto L40
L39:
	;
	v178 = v121
	goto L40
L40:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 108, 1))))
	v180 = v176 & v179
	if v176 != 0 {
		v188 = v180
		v189 = v177
		v190 = v178
		goto L18
	} else {
		goto L41
	}
L41:
	;
	if v179&int32(1) == int32(0) {
		v188 = v180
		v189 = v177
		v190 = v178
		goto L18
	} else {
		goto L42
	}
L42:
	;
	v188 = int32(1)
	v189 = v129
	v190 = v167
	goto L18
L43:
	;
	goto L17
}
func F__ZN5TABLE29mark_default_fields_for_writeEb(m *base.Module, l0 int32) {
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
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v38 int32
	_ = v38
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v11 != 0 {
		v15 = v11
		v17 = v10 + int32(4)
		for {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 97, 1))))
			if v19&int32(32) != 0 {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 100, 2))))
				v29 = v23 + int32(base.Ui32(v24)>>(uint(int32(3))%32))&int32(8184)
				v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8))) = v30 | int64(1)<<(uint(base.I64_extend_i32_u(v24))%64)
			} else {
			}
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			if v38 != 0 {
				v15 = v38
				v17 = v17 + int32(4)
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	m.G0 = v8 + int32(16)
	return
}
func F__ZN5TABLE33mark_columns_per_binlog_row_imageEv(m *base.Module, l0 int32) {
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
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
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
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173, v173__h uint64
	_, _ = v173, v173__h
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v209 int64
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v230 int64
	_ = v230
	var v231 int64
	_ = v231
	var v232 int64
	_ = v232
	var v238 int32
	_ = v238
	var v239 int64
	_ = v239
	var v240 int64
	_ = v240
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v277 int64
	_ = v277
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	v6 = int32(1)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1208, 1))))
	if v8 != v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 120, 4)))
	m.T0[v324].(func(*base.Module, int32, int32))(m, v318, int32(0))
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L68
	} else {
		goto L75
	}
L2:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = v315
	v318 = v7
	goto L1
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 727, 1))))
	if v13 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 684, 4)))
	if base.Ui32(int32(64)) <= base.Ui32(v29) {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 432, 4)))
	if v16 == int32(0) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	v24 = v6
	goto L7
L7:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 9, 1))))
	if v25&int32(2) != 0 {
		goto L2
	} else {
		goto L10
	}
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(36))), 0, 4)))
	if v21 == int32(0) {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v24 = v21
	goto L7
L10:
	;
	goto L4
L11:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v318 = v311
	goto L1
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = v302
	goto L11
L13:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
	if v33 == int32(0) {
		v302 = v32
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2324, 4)))
	switch v53 {
	case 0:
		goto L21
	case 1:
		goto L22
	case 2:
		goto L24
	case 3:
		goto L23
	default:
		goto L11
	}
L16:
	;
	v43 = int32(base.Ui32(v33+int32(63))>>(uint(int32(3))%32))&int32(536870904) - int32(8)
	if v43 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	base.MemoryFill(m, v44, int32(255), v43)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = v48 ^ int64(-1)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v302 = v52
	goto L12
L20:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v302 = v301
	goto L12
L21:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb(m, l0, v29, v288, int32(1))
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L68
	} else {
		goto L73
	}
L22:
	;
	v102 = l0 + int32(264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = v102
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 16, 4)))
	v119 = int32(63)
	v121 = int32(6)
	v122 = int32(base.Ui32(v118+v119) >> (uint(v121) % 32))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 4)))
	v127 = int32(base.Ui32(v123+v119) >> (uint(v121) % 32))
	v129 = v127 - int32(1)
	if base.Ui32(v122) < base.Ui32(v129) {
		goto L38
	} else {
		goto L39
	}
L23:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 4)))
	if v76 != 0 {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4)))
	if v55 == int32(0) {
		v302 = v54
		goto L12
	} else {
		goto L25
	}
L25:
	;
	v65 = int32(base.Ui32(v55+int32(63))>>(uint(int32(3))%32))&int32(536870904) - int32(8)
	if v65 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	base.MemoryFill(m, v66, int32(255), v65)
	goto L28
L27:
	;
	goto L28
L28:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 8))) = v70 ^ int64(-1)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v302 = v74
	goto L12
L29:
	;
	v84 = int32(base.Ui32(v76+int32(63))>>(uint(int32(3))%32))&int32(536870904) - int32(8)
	if v84 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v95 = v12
	goto L31
L31:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 776, 4)))
	if v96 == int32(0) {
		goto L20
	} else {
		goto L35
	}
L32:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	base.MemoryFill(m, v85, int32(255), v84)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 8))) = v89 ^ int64(-1)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v95 = v93
	goto L31
L35:
	;
	v302 = v95 + int32(312)
	goto L12
L36:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	if v246 == int32(0) {
		goto L11
	} else {
		goto L61
	}
L37:
	;
	if base.Ui32(v127) <= base.Ui32(v122) {
		goto L58
	} else {
		goto L59
	}
L38:
	;
	v131 = v122
	goto L40
L39:
	;
	v131 = v129
	goto L40
L40:
	;
	if v131 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v218 = v116
	v221 = v117
	goto L37
L42:
	;
	goto L43
L43:
	;
	v138 = v116 + v131<<(uint(int32(3))%32)
	v140 = v116 + int32(8)
	if base.Ui32(v140) < base.Ui32(v138) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v198 = v185
	v201 = v188
	goto L55
L45:
	;
	v185 = v116
	v188 = v117
	goto L44
L46:
	;
	v142 = v138
	goto L48
L47:
	;
	v142 = v140
	goto L48
L48:
	;
	v143 = v116 ^ int32(-1) + v142
	if base.Ui32(v143) < base.Ui32(int32(40)) {
		goto L45
	} else {
		goto L49
	}
L49:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v117-v116) {
		goto L45
	} else {
		goto L50
	}
L50:
	;
	v149 = int32(3)
	v152 = int32(base.Ui32(v143)>>(uint(v149)%32)) + int32(1)
	v154 = v152 & int32(1073741822)
	v156 = v154 << (uint(v149) % 32)
	v157 = v117 + v156
	v158 = v156 + v116
	v162 = v116
	v163 = v117
	v168 = v154
	goto L51
L51:
	;
	v172 = int32(0)
	base.Simd_p_fx0(m, v163, v162)
	v176 = int32(16)
	v181 = v168 - int32(2)
	if v181 != 0 {
		v162 = v162 + v176
		v163 = v163 + v176
		v168 = v181
		goto L51
	} else {
		goto L53
	}
L52:
	;
	if v154 == v152 {
		v218 = v158
		v221 = v157
		goto L37
	} else {
		goto L54
	}
L53:
	;
	goto L52
L54:
	;
	v185 = v158
	v188 = v157
	goto L44
L55:
	;
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 8))) = v209
	v211 = int32(8)
	v212 = v201 + v211
	v214 = v198 + v211
	if base.Ui32(v214) < base.Ui32(v138) {
		v198 = v214
		v201 = v212
		goto L55
	} else {
		goto L57
	}
L56:
	;
	v218 = v214
	v221 = v212
	goto L37
L57:
	;
	goto L56
L58:
	;
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 8, 8)))
	v231 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 8)))
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 8))) = v230&(v231^v232) ^ v231
	goto L60
L59:
	;
	goto L60
L60:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 8)))
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 8))) = v239 & (v240 ^ int64(-1))
	goto L36
L61:
	;
	v252 = v246
	v253 = v245 + int32(4)
	goto L62
L62:
	;
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 96, 1))))
	if v256&int32(2) == int32(0) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L11
L64:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	if v285 != 0 {
		v252 = v285
		v253 = v253 + int32(4)
		goto L62
	} else {
		goto L72
	}
L65:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 240, 4)))
	v263 = m.T0[v262].(func(*base.Module, int32) int32)(m, v252)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	F__ZN5Field26register_field_in_read_mapEv(m, v252)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L68
	} else {
		goto L71
	}
L68:
	;
	return
L69:
	;
	if v263 == int32(252) {
		goto L64
	} else {
		goto L70
	}
L70:
	;
	goto L67
L71:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 100, 2))))
	v276 = v270 + int32(base.Ui32(v271)>>(uint(int32(3))%32))&int32(8184)
	v277 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 8))) = v277 | int64(1)<<(uint(base.I64_extend_i32_u(v271))%64)
	goto L64
L72:
	;
	goto L63
L73:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 776, 4)))
	if v293 == int32(0) {
		goto L20
	} else {
		goto L74
	}
L74:
	;
	v302 = v292 + int32(312)
	goto L12
L75:
	;
	return
}
func F__ZN5TABLE41prepare_triggers_for_update_stmt_or_eventEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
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
	v2 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v6 == v2 {
		v31 = v2
		return v31
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
		if v9 != v10 {
			v12 = v9 - v10
			if v12 != 0 {
				base.MemoryFill(m, v10, int32(0), v12)
			} else {
			}
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			v17 = v15
		} else {
			v17 = v6
		}
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
		if v18 == int32(0) {
			v31 = v2
			return v31
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 340, 4)))
			v25 = m.T0[v24].(func(*base.Module, int32, int32) int32)(m, v21, int32(40))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v31 = int32(1)
				return v31
			}
		}
	}
}
func F__ZN5ilinkD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v5 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v4
	} else {
	}
	if v4 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v7
	} else {
	}
	v9 = m.G0
	F_my_free(m, l0)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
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
