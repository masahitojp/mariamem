package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN18Item_cache_wrapper20save_in_result_fieldEb(m *base.Module, l0 int32, l1 int32) {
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 184, 4)))
	m.T0[v5].(func(*base.Module, int32, int32))(m, l0, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		return
	}
}
func F__ZN18Item_cache_wrapper22is_expensive_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 480, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, v3, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN18Item_change_recordD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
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
	return
}
func F__ZN18Item_char_typecastD2Ev(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16670660)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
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
func F__ZN18Item_default_value10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZN18Item_default_value9tie_fieldEP3THD(m, l0, l1)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZN18Item_default_value10str_resultEP6String(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v9 int32
	_ = v9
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
	var v27 int32
	_ = v27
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
	var v37 int32
	_ = v37
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 132, 4)))
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 200, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v5)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
			if v14 != 0 {
				v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 102, 1))))
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
				v20 = v15 & v16
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 506, 1))))
				v20 = v19
			}
			v21 = int32(0)
			v23 = v20 & int32(255)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v23 != v21))
			if v23 != 0 {
				v37 = v21
				return v37
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v27
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 132, 4)))
				v34 = m.T0[v33].(func(*base.Module, int32, int32, int32) int32)(m, v29, l1, l0+int32(28))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v37 = v34
					return v37
				}
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
		if v14 != 0 {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 102, 1))))
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
			v20 = v15 & v16
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 506, 1))))
			v20 = v19
		}
		v21 = int32(0)
		v23 = v20 & int32(255)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v23 != v21))
		if v23 != 0 {
			v37 = v21
			return v37
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 132, 4)))
			v34 = m.T0[v33].(func(*base.Module, int32, int32, int32) int32)(m, v29, l1, l0+int32(28))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v37 = v34
				return v37
			}
		}
	}
}
func F__ZN18Item_default_value4sendEP8ProtocolP8st_value(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 132, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 200, 4)))
		v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, v4)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 4)))
			v15 = m.T0[v14].(func(*base.Module, int32, int32) int32)(m, l1, v12)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				return v15
			}
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32, int32) int32)(m, l1, v12)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return v15
		}
	}
}
func F__ZN18Item_func_boundary11Transporter10start_ringEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v6 = F__ZN21Gcalc_result_receiver11start_shapeEN14Gcalc_function10shape_typeE(m, v4, int32(1))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN18Item_func_boundaryD2Ev(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16447772)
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
func F__ZN18Item_func_coalesce18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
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
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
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
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	if v11&int32(1) == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 860, 4)))
	m.T0[v42].(func(*base.Module, int32, int32))(m, v6+int32(8), l0)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	goto L1
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v16 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v21 = v19
	v22 = v16
	goto L5
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 2))))
	if v25&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v33 = v11 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v33)
	goto L2
L7:
	;
	v31 = v22 - int32(1)
	if v31 != 0 {
		v21 = v21 + int32(4)
		v22 = v31
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	goto L6
L10:
	;
	goto L2
L11:
	;
	return int32(0)
L12:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v54 = F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultERK25st_mysql_const_lex_stringPP4Itemjb(m, l0+int32(128), v6+int32(8), v52, v53)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if v54 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v60 = F__ZN16Item_hybrid_func14fix_attributesEPP4Itemj(m, l0, v58, v59)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L11
	} else {
		goto L17
	}
L15:
	;
	v62 = int32(1)
	goto L16
L16:
	;
	m.G0 = v6 + int32(16)
	return v62
L17:
	;
	v62 = v60
	goto L16
}
func F__ZN18Item_func_coalesce39add_maybe_null_after_ora_join_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	if v5&int32(1) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v8 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v11 = v9
	v12 = v8
	goto L6
L4:
	;
	goto L5
L5:
	;
	v29 = v5 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v29)
	goto L1
L6:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 2))))
	if v15&int32(1) == int32(0) {
		goto L1
	} else {
		goto L8
	}
L7:
	;
	goto L5
L8:
	;
	v23 = v12 - int32(1)
	if v23 != 0 {
		v11 = v11 + int32(4)
		v12 = v23
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
}
func F__ZN18Item_func_coalesce7date_opEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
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
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v63 int32
	_ = v63
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v67 int32
	_ = v67
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v81 int32
	_ = v81
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v81)
	m.G0 = v12 + int32(48)
	return v81
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v39
	v63 = int32(16)
	v67 = int32(0)
	base.Simd_p_fx42(m, v32, l2)
	v81 = v67
	goto L1
L3:
	;
	v21 = int32(0)
	v24 = int32(0)
	goto L6
L4:
	;
	goto L5
L5:
	;
	v81 = int32(1)
	goto L1
L6:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v21)), 0, 4)))
	v32 = F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t(m, v12+int32(12), l1, v31, l3&int32(58720284))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	return int32(0)
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 64, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, v36)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
	if v41 != int32(-2) {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(-2)
	v49 = v24 + int32(1)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v49) < base.Ui32(v50) {
		v21 = v21 + int32(4)
		v24 = v49
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L7
}
func F__ZN18Item_func_database18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 88, 4)))
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v7 = v5 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v7)
	if base.Ui32(int32(67108863)) < base.Ui32(v4) {
		v14 = int32(-1)
	} else {
		v14 = v4 << (uint(int32(6)) % 32)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v14
	return int32(0)
}
func F__ZN18Item_func_distance8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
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
	var v48 int32
	_ = v48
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
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v60, v60__h uint64
	_, _ = v60, v60__h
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
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 float64
	_ = v106
	var v107 float64
	_ = v107
	var v110 float64
	_ = v110
	var v111 float64
	_ = v111
	var v112 float64
	_ = v112
	var v115 float64
	_ = v115
	var v116 float64
	_ = v116
	var v117 float64
	_ = v117
	var v120 float64
	_ = v120
	var v121 float64
	_ = v121
	var v122 float64
	_ = v122
	var v125 float64
	_ = v125
	var v127 float64
	_ = v127
	var v128 float64
	_ = v128
	var v129 float64
	_ = v129
	var v131 float64
	_ = v131
	var v132 float64
	_ = v132
	var v133 float64
	_ = v133
	var v135 float64
	_ = v135
	var v137 float64
	_ = v137
	var v145 float64
	_ = v145
	var v147 float64
	_ = v147
	var v154 float64
	_ = v154
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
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
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 float64
	_ = v184
	var v185 float64
	_ = v185
	var v186 float64
	_ = v186
	var v188 float64
	_ = v188
	var v189 float64
	_ = v189
	var v190 float64
	_ = v190
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v451 int32
	_ = v451
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v501 int32
	_ = v501
	var v506 int32
	_ = v506
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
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
	var v522 int32
	_ = v522
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var __phi534 int32
	_ = __phi534
	var v535 int32
	_ = v535
	var __phi535 int32
	_ = __phi535
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v575 int32
	_ = v575
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var __phi585 int32
	_ = __phi585
	var v586 int32
	_ = v586
	var __phi586 int32
	_ = __phi586
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v626 int32
	_ = v626
	var v633 int32
	_ = v633
	var v637 int32
	_ = v637
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v669 int32
	_ = v669
	var v683 int32
	_ = v683
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v698 int32
	_ = v698
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v707 int32
	_ = v707
	var v725 int32
	_ = v725
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v737 int32
	_ = v737
	var v747 float64
	_ = v747
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v790 int32
	_ = v790
	var v801 int32
	_ = v801
	var v808 int32
	_ = v808
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v862 int32
	_ = v862
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v899 int32
	_ = v899
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v987 int32
	_ = v987
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1013 int32
	_ = v1013
	var v1020 int32
	_ = v1020
	var v1023 float64
	_ = v1023
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1043 float64
	_ = v1043
	var v1044 float64
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1048 float64
	_ = v1048
	var v1049 float64
	_ = v1049
	var v1050 float64
	_ = v1050
	var v1051 float64
	_ = v1051
	var v1053 float64
	_ = v1053
	var v1054 float64
	_ = v1054
	var v1055 float64
	_ = v1055
	var v1056 float64
	_ = v1056
	var v1061 float64
	_ = v1061
	var v1062 float64
	_ = v1062
	var v1076 float64
	_ = v1076
	var v1080 float64
	_ = v1080
	var v1091 float64
	_ = v1091
	var v1094 float64
	_ = v1094
	var v1095 float64
	_ = v1095
	var v1096 float64
	_ = v1096
	var v1097 float64
	_ = v1097
	var v1098 float64
	_ = v1098
	var v1100 float64
	_ = v1100
	var v1101 float64
	_ = v1101
	var v1102 float64
	_ = v1102
	var v1103 float64
	_ = v1103
	var v1108 float64
	_ = v1108
	var v1109 float64
	_ = v1109
	var v1123 float64
	_ = v1123
	var v1127 float64
	_ = v1127
	var v1130 float64
	_ = v1130
	var v1131 float64
	_ = v1131
	var v1136 float64
	_ = v1136
	var v1138 float64
	_ = v1138
	var v1141 float64
	_ = v1141
	var v1146 float64
	_ = v1146
	var v1157 int32
	_ = v1157
	var v1180 int32
	_ = v1180
	var v1188 float64
	_ = v1188
	var v1205 int32
	_ = v1205
	var v1228 int32
	_ = v1228
	var v1259 float64
	_ = v1259
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1286 int32
	_ = v1286
	var v1293 int32
	_ = v1293
	var v1296 int32
	_ = v1296
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1314 int32
	_ = v1314
	var v1323 int32
	_ = v1323
	var v1329 float64
	_ = v1329
	v2 = int32(0)
	v23 = m.G0
	v24 = int32(128)
	v25 = v23 - v24
	m.G0 = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 112, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 124, 4))) = v2
	v32 = l0 + int32(176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 116, 4))) = v32
	v35 = l0 + int32(232)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 120, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 96, 4))) = int32(16841840)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 148, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32) int32)(m, v40, l0+v24)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return float64(0)
L2:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 148, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32, int32) int32)(m, v50, l0+int32(152))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v57, v57__h = 0xffefffffffffffff, 0xffefffffffffffff
	base.Simd_p_v128_store(m, v25, int32(56), v57, v57__h)
	v60, v60__h = 0x7fefffffffffffff, 0x7fefffffffffffff
	base.Simd_p_v128_store(m, v25, int32(40), v60, v60__h)
	base.Simd_p_v128_store(m, v25, int32(24), v57, v57__h)
	base.Simd_p_v128_store(m, v25, int32(8), v60, v60__h)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 74, 1))))
	if v71 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	m.G0 = v25 + int32(128)
	return v1329
L5:
	;
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 48, 4)))
	if v1279 != 0 {
		goto L327
	} else {
		goto L328
	}
L6:
	;
	v1259 = float64(0)
	goto L5
L7:
	;
	v1228 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v1228)
	v1329 = float64(0)
	goto L4
L8:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 74, 1))))
	if v73 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
	v78 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v25+int32(84), v76, v77)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	if v78 == int32(0) {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	v86 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v25+int32(72), v84, v85)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	if v86 == int32(0) {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 40, 4)))
	v96 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, v78, v25+int32(40), v25+int32(4))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	if v96 != 0 {
		goto L7
	} else {
		goto L15
	}
L15:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 40, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32, int32, int32) int32)(m, v86, v25+int32(8), v25+int32(4))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	if v104 != 0 {
		goto L7
	} else {
		goto L17
	}
L17:
	;
	v106 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 8)))
	v107 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 8)))
	if base.F64_lt(v106, v107) != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 8))) = v106
	v110 = v106
	goto L20
L19:
	;
	v110 = v107
	goto L20
L20:
	;
	v111 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 8)))
	v112 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 8)))
	if base.F64_gt(v111, v112) != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 8))) = v111
	v115 = v111
	goto L23
L22:
	;
	v115 = v112
	goto L23
L23:
	;
	v116 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 8)))
	v117 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 8)))
	if base.F64_lt(v116, v117) != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 8))) = v116
	v120 = v116
	goto L26
L25:
	;
	v120 = v117
	goto L26
L26:
	;
	v121 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 8)))
	v122 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 64, 8)))
	if base.F64_gt(v121, v122) != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 64, 8))) = v121
	v125 = v121
	goto L29
L28:
	;
	v125 = v122
	goto L29
L29:
	;
	v127 = float64(0.01)
	v128 = base.F64_abs(v110)
	v129 = base.F64_abs(v115)
	if base.F64_gt(v128, v129) != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 8, 4)))
	v162 = m.T0[v161].(func(*base.Module, int32) int32)(m, v78)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L1
	} else {
		goto L47
	}
L31:
	;
	v131 = v128
	goto L33
L32:
	;
	v131 = v129
	goto L33
L33:
	;
	v132 = base.F64_abs(v120)
	v133 = base.F64_abs(v125)
	if base.F64_gt(v132, v133) != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v135 = v132
	goto L36
L35:
	;
	v135 = v133
	goto L36
L36:
	;
	if base.F64_gt(v131, v135) != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v137 = v131
	goto L39
L38:
	;
	v137 = v135
	goto L39
L39:
	;
	if base.F64_gt(v137, float64(0.01)) != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v145 = v127
	goto L43
L41:
	;
	v154 = v127
	goto L42
L42:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 8))) = base.F64_div(base.F64_div(float64(1e+18), v154), float64(10))
	goto L30
L43:
	;
	v147 = base.F64_mul(v145, float64(10))
	if base.F64_lt(v147, v137) != 0 {
		v145 = v147
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v154 = v147
	goto L42
L45:
	;
	goto L44
L46:
	;
	v195 = F__ZN14Gcalc_function17reserve_op_bufferEj(m, v35, int32(1))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L1
	} else {
		goto L53
	}
L47:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 16, 4)))
	if v164 != int32(1) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 4)))
	v169 = m.T0[v168].(func(*base.Module, int32) int32)(m, v86)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L1
	} else {
		goto L49
	}
L49:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 16, 4)))
	if v171 != int32(1) {
		goto L46
	} else {
		goto L50
	}
L50:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4)))
	if base.Ui32(v174) < base.Ui32(v175+int32(16)) {
		goto L7
	} else {
		goto L51
	}
L51:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	if base.Ui32(v179) < base.Ui32(v180+int32(16)) {
		goto L7
	} else {
		goto L52
	}
L52:
	;
	v184 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 8)))
	v185 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 8)))
	v186 = base.F64_sub(v184, v185)
	v188 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 8, 8)))
	v189 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 8, 8)))
	v190 = base.F64_sub(v188, v189)
	v1329 = base.F64_sqrt(base.F64_add(base.F64_mul(v186, v186), base.F64_mul(v190, v190)))
	goto L4
L53:
	;
	if v195 != 0 {
		goto L7
	} else {
		goto L54
	}
L54:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+v200)), 0, 4))) = int32(536870914)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4))) = v204 + int32(4)
	goto L55
L55:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 116, 4)))
	v212 = m.T0[v211].(func(*base.Module, int32, int32) int32)(m, v78, v25+int32(96))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L1
	} else {
		goto L56
	}
L56:
	;
	if v212 != 0 {
		goto L7
	} else {
		goto L57
	}
L57:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 116, 4)))
	v219 = m.T0[v218].(func(*base.Module, int32, int32) int32)(m, v86, v25+int32(96))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L1
	} else {
		goto L58
	}
L58:
	;
	if v219 != 0 {
		goto L7
	} else {
		goto L59
	}
L59:
	;
	v221 = F__ZN14Gcalc_function12alloc_statesEv(m, v35)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L1
	} else {
		goto L60
	}
L60:
	;
	if v221 != 0 {
		goto L7
	} else {
		goto L61
	}
L61:
	;
	if v214 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v227 = int32(0)
	v239 = m.G0
	v241 = v239 - int32(768)
	m.G0 = v241
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = v227
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 44, 4))) = v227
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 48, 4)))
	if v249 < int32(2) {
		goto L69
	} else {
		goto L70
	}
L63:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	if v223 != v214 {
		goto L62
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v225 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v225)
	goto L6
L66:
	;
	goto L65
L67:
	;
	v725 = l0 + int32(296)
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 36, 4))) = v727
	if v727 != 0 {
		goto L240
	} else {
		goto L241
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 4))) = v669
	if v669 != 0 {
		goto L221
	} else {
		goto L222
	}
L69:
	;
	v669 = v248
	goto L68
L70:
	;
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 8, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 4, 4))) = v249
	v256 = v241
	v257 = v248
	v260 = v249
	goto L72
L72:
	;
	if int32(4) <= v260 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v271 = v256
	v275 = v260
	goto L77
L75:
	;
	v301 = v256
	v305 = v260
	goto L76
L76:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 48, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 48, 4)))
	if v315 != v316 {
		v332 = v316
		v333 = v315
		goto L84
	} else {
		goto L85
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(20))), 0, 4))) = int32(0)
	v290 = int32(base.Ui32(v275) >> (uint(int32(1)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(16))), 0, 4))) = v290
	v292 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v292)), 0, 4))) = v275 - v290
	v297 = v271 + int32(12)
	if v292 <= v290 {
		v271 = v297
		v275 = v290
		goto L77
	} else {
		goto L79
	}
L78:
	;
	v301 = v297
	v305 = v290
	goto L76
L79:
	;
	goto L78
L80:
	;
	if v305 == int32(2) {
		goto L100
	} else {
		goto L101
	}
L81:
	;
	v349 = v313
	v350 = v257
	goto L80
L82:
	;
	v349 = v257
	v350 = v313
	goto L80
L83:
	;
	if int32(0) <= v322 {
		goto L81
	} else {
		goto L98
	}
L84:
	;
	if base.Ui32(v332) < base.Ui32(v333) {
		goto L93
	} else {
		goto L94
	}
L85:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 52, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 52, 4)))
	if v318 != v319 {
		v332 = v319
		v333 = v318
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 40, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 40, 4)))
	if v321 == v322 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 44, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 44, 4)))
	if v324 == v325 {
		goto L81
	} else {
		goto L90
	}
L88:
	;
	v327 = v322
	v328 = v321
	goto L89
L89:
	;
	if base.Ui32(v328) <= base.Ui32(v327) {
		goto L83
	} else {
		goto L91
	}
L90:
	;
	v327 = v325
	v328 = v324
	goto L89
L91:
	;
	if v321 < int32(0) {
		goto L81
	} else {
		goto L92
	}
L92:
	;
	goto L82
L93:
	;
	if v315 < int32(0) {
		goto L81
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	if v316 < int32(0) {
		goto L82
	} else {
		goto L97
	}
L96:
	;
	goto L82
L97:
	;
	goto L81
L98:
	;
	goto L82
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4))) = int32(0)
	v445 = v301
	v451 = v439
	goto L140
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4))) = v349
	v434 = v349
	v439 = v350
	v441 = v314
	goto L99
L101:
	;
	goto L102
L102:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 48, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 48, 4)))
	if v357 != v358 {
		v374 = v357
		v375 = v358
		goto L107
	} else {
		goto L108
	}
L103:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 4))) = v425
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4))) = v424
	v434 = v424
	v439 = v429
	v441 = v431
	goto L99
L104:
	;
	v424 = v314
	v425 = v349
	v429 = v350
	goto L103
L105:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 48, 4)))
	if v387 != v358 {
		v403 = v387
		v404 = v358
		goto L125
	} else {
		goto L126
	}
L106:
	;
	if int32(0) <= v364 {
		goto L104
	} else {
		goto L121
	}
L107:
	;
	if base.Ui32(v375) < base.Ui32(v374) {
		goto L116
	} else {
		goto L117
	}
L108:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 52, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 52, 4)))
	if v360 != v361 {
		v374 = v360
		v375 = v361
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 40, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 40, 4)))
	if v363 == v364 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 44, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 44, 4)))
	if v366 == v367 {
		goto L104
	} else {
		goto L113
	}
L111:
	;
	v369 = v364
	v370 = v363
	goto L112
L112:
	;
	if base.Ui32(v370) <= base.Ui32(v369) {
		goto L106
	} else {
		goto L114
	}
L113:
	;
	v369 = v367
	v370 = v366
	goto L112
L114:
	;
	if v363 < int32(0) {
		goto L104
	} else {
		goto L115
	}
L115:
	;
	goto L105
L116:
	;
	if v357 < int32(0) {
		goto L104
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	if v358 < int32(0) {
		goto L105
	} else {
		goto L120
	}
L119:
	;
	goto L105
L120:
	;
	goto L104
L121:
	;
	goto L105
L122:
	;
	v424 = v349
	v425 = v314
	v429 = v350
	goto L103
L123:
	;
	v424 = v349
	v425 = v350
	v429 = v314
	goto L103
L124:
	;
	if int32(0) <= v393 {
		goto L122
	} else {
		goto L139
	}
L125:
	;
	if base.Ui32(v404) < base.Ui32(v403) {
		goto L134
	} else {
		goto L135
	}
L126:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 52, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 52, 4)))
	if v389 != v390 {
		v403 = v389
		v404 = v390
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 40, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 40, 4)))
	if v393 == v392 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 44, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 44, 4)))
	if v395 == v396 {
		goto L122
	} else {
		goto L131
	}
L129:
	;
	v398 = v392
	v399 = v393
	goto L130
L130:
	;
	if base.Ui32(v398) <= base.Ui32(v399) {
		goto L124
	} else {
		goto L132
	}
L131:
	;
	v398 = v395
	v399 = v396
	goto L130
L132:
	;
	if v392 < int32(0) {
		goto L122
	} else {
		goto L133
	}
L133:
	;
	goto L123
L134:
	;
	if v387 < int32(0) {
		goto L122
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	if v358 < int32(0) {
		goto L123
	} else {
		goto L138
	}
L137:
	;
	goto L123
L138:
	;
	goto L122
L139:
	;
	goto L123
L140:
	;
	v458 = v445 - int32(12)
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 8, 4)))
	if v459 != int32(1) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	if v459 != 0 {
		v669 = v451
		goto L68
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 48, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 48, 4)))
	if v470 != v471 {
		v490 = v470
		v491 = v471
		goto L148
	} else {
		goto L149
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4))) = v451
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 8, 4))) = int32(1)
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445-int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 4, 4))) = v467
	v256 = v445
	v257 = v441
	v260 = v467
	goto L72
L146:
	;
	v513 = base.B2i32(v511 <= int32(0))
	if v511 <= int32(0) {
		goto L163
	} else {
		goto L164
	}
L147:
	;
	if int32(0) <= v477 {
		goto L160
	} else {
		goto L161
	}
L148:
	;
	if base.Ui32(v491) < base.Ui32(v490) {
		v511 = v470>>(uint(int32(31))%32) | int32(1)
		goto L146
	} else {
		goto L156
	}
L149:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 52, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 52, 4)))
	if v473 != v474 {
		v490 = v473
		v491 = v474
		goto L148
	} else {
		goto L150
	}
L150:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 40, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 40, 4)))
	if v477 == v476 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 44, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 44, 4)))
	if v480 == v481 {
		v511 = int32(0)
		goto L146
	} else {
		goto L154
	}
L152:
	;
	v483 = v476
	v484 = v477
	goto L153
L153:
	;
	if base.Ui32(v483) <= base.Ui32(v484) {
		goto L147
	} else {
		goto L155
	}
L154:
	;
	v483 = v480
	v484 = v481
	goto L153
L155:
	;
	v511 = v476>>(uint(int32(31))%32) | int32(1)
	goto L146
L156:
	;
	if int32(0) <= v471 {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v501 = int32(-1)
	goto L159
L158:
	;
	v501 = int32(1)
	goto L159
L159:
	;
	v511 = v501
	goto L146
L160:
	;
	v506 = int32(-1)
	goto L162
L161:
	;
	v506 = int32(1)
	goto L162
L162:
	;
	v511 = v506
	goto L146
L163:
	;
	v514 = v451
	goto L165
L164:
	;
	v514 = v469
	goto L165
L165:
	;
	if v511 <= int32(0) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v515 = v469
	goto L168
L167:
	;
	v515 = v451
	goto L168
L168:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 4)))
	if v516 == int32(0) {
		v649 = v515
		v651 = v514
		goto L169
	} else {
		goto L170
	}
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 0, 4))) = v651
	v445 = v458
	v451 = v515
	goto L140
L170:
	;
	v520 = v515
	v521 = v516
	v522 = v514
	goto L171
L171:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 48, 4)))
	__phi534 = v520
	__phi535 = v521
	v534 = __phi534
	v535 = __phi535
	goto L173
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 0, 4))) = v535
	v445 = v458
	v451 = v515
	goto L140
L173:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 48, 4)))
	if v546 == v532 {
		goto L178
	} else {
		goto L179
	}
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 4))) = v522
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 4)))
	if v581 != 0 {
		goto L197
	} else {
		goto L198
	}
L175:
	;
	goto L174
L176:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 4)))
	if v575 != 0 {
		__phi534 = v535
		__phi535 = v575
		v534 = __phi534
		v535 = __phi535
		goto L173
	} else {
		goto L196
	}
L177:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 40, 4)))
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 40, 4)))
	if v558 == v559 {
		goto L187
	} else {
		goto L188
	}
L178:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 52, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 52, 4)))
	if v548 == v549 {
		goto L177
	} else {
		goto L181
	}
L179:
	;
	v551 = v532
	v552 = v546
	goto L180
L180:
	;
	if base.Ui32(v552) < base.Ui32(v551) {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	v551 = v548
	v552 = v549
	goto L180
L182:
	;
	if int32(0) <= v532 {
		goto L176
	} else {
		goto L185
	}
L183:
	;
	goto L184
L184:
	;
	if v546 < int32(0) {
		goto L176
	} else {
		goto L186
	}
L185:
	;
	goto L175
L186:
	;
	goto L175
L187:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 44, 4)))
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 44, 4)))
	if v561 == v562 {
		goto L175
	} else {
		goto L190
	}
L188:
	;
	v564 = v558
	v565 = v559
	goto L189
L189:
	;
	if base.Ui32(v565) < base.Ui32(v564) {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	v564 = v561
	v565 = v562
	goto L189
L191:
	;
	if int32(0) <= v558 {
		goto L176
	} else {
		goto L194
	}
L192:
	;
	goto L193
L193:
	;
	if int32(0) <= v559 {
		goto L175
	} else {
		goto L195
	}
L194:
	;
	goto L175
L195:
	;
	goto L176
L196:
	;
	v649 = v535
	v651 = v522
	goto L169
L197:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 48, 4)))
	__phi585 = v581
	__phi586 = v522
	v585 = __phi585
	v586 = __phi586
	goto L200
L198:
	;
	v637 = v522
	goto L199
L199:
	;
	goto L172
L200:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 48, 4)))
	if v596 != v582 {
		v612 = v582
		v613 = v596
		goto L206
	} else {
		goto L207
	}
L201:
	;
	v637 = v585
	goto L199
L202:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 0, 4)))
	if v633 != 0 {
		__phi585 = v633
		__phi586 = v585
		v585 = __phi585
		v586 = __phi586
		goto L200
	} else {
		goto L220
	}
L203:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 4))) = v535
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 4)))
	if v626 == int32(0) {
		v649 = v535
		v651 = v585
		goto L169
	} else {
		goto L219
	}
L204:
	;
	if v596 < int32(0) {
		goto L202
	} else {
		goto L218
	}
L205:
	;
	if int32(0) <= v602 {
		goto L203
	} else {
		goto L217
	}
L206:
	;
	if base.Ui32(v612) <= base.Ui32(v613) {
		goto L204
	} else {
		goto L215
	}
L207:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 52, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 52, 4)))
	if v598 != v599 {
		v612 = v598
		v613 = v599
		goto L206
	} else {
		goto L208
	}
L208:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 40, 4)))
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 40, 4)))
	if v601 == v602 {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 44, 4)))
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 44, 4)))
	if v604 == v605 {
		goto L203
	} else {
		goto L212
	}
L210:
	;
	v607 = v601
	v608 = v602
	goto L211
L211:
	;
	if base.Ui32(v607) <= base.Ui32(v608) {
		goto L205
	} else {
		goto L213
	}
L212:
	;
	v607 = v604
	v608 = v605
	goto L211
L213:
	;
	if int32(0) <= v601 {
		goto L202
	} else {
		goto L214
	}
L214:
	;
	goto L203
L215:
	;
	if int32(0) <= v582 {
		goto L202
	} else {
		goto L216
	}
L216:
	;
	goto L203
L217:
	;
	goto L202
L218:
	;
	goto L203
L219:
	;
	v520 = v535
	v521 = v626
	v522 = v585
	goto L171
L220:
	;
	goto L201
L221:
	;
	v683 = v669
	goto L224
L222:
	;
	goto L223
L223:
	;
	m.G0 = v241 + int32(768)
	goto L67
L224:
	;
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 12, 4)))
	if v689 != 0 {
		goto L226
	} else {
		goto L227
	}
L225:
	;
	goto L223
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 56, 4))) = int32(0)
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 12, 4)))
	if v683 == v692 {
		goto L229
	} else {
		goto L230
	}
L227:
	;
	goto L228
L228:
	;
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 16, 4)))
	if v698 != 0 {
		goto L232
	} else {
		goto L233
	}
L229:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 12, 4))) = v694
	goto L231
L230:
	;
	goto L231
L231:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 16, 4))) = int32(0)
	goto L228
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 56, 4))) = int32(0)
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 12, 4)))
	if v683 == v701 {
		goto L235
	} else {
		goto L236
	}
L233:
	;
	goto L234
L234:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4)))
	if v707 != 0 {
		v683 = v707
		goto L224
	} else {
		goto L238
	}
L235:
	;
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 12, 4))) = v703
	goto L237
L236:
	;
	goto L237
L237:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 16, 4))) = int32(0)
	goto L234
L238:
	;
	goto L225
L239:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	if v737 == int32(0) {
		goto L243
	} else {
		goto L244
	}
L240:
	;
	v729 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 48, 4))) = v729
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 32, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 28, 4))) = v729
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 44, 4))) = l0 + int32(336)
	goto L242
L241:
	;
	goto L242
L242:
	;
	goto L239
L243:
	;
	v1259 = float64(1.7976931348623157e+308)
	goto L5
L244:
	;
	goto L245
L245:
	;
	v747 = float64(1.7976931348623157e+308)
	goto L246
L246:
	;
	v764 = F__ZN19Gcalc_scan_iterator4stepEv(m, v725)
	mBase = m.M
	v765 = m.ExcPending
	if v765 != 0 {
		goto L1
	} else {
		goto L248
	}
L247:
	;
	v1259 = v1188
	goto L5
L248:
	;
	if v764 != 0 {
		goto L7
	} else {
		goto L249
	}
L249:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 0, 4)))
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v768 == v769 {
		goto L255
	} else {
		goto L256
	}
L250:
	;
	v1205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	if v1205 != 0 {
		v747 = v1188
		goto L246
	} else {
		goto L325
	}
L251:
	;
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	if v1180 == int32(0) {
		v1259 = v747
		goto L5
	} else {
		goto L324
	}
L252:
	;
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987)), 8, 4)))
	if base.Ui32(v214) <= base.Ui32(v1008) {
		goto L251
	} else {
		goto L303
	}
L253:
	;
	v783 = int32(0)
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4)))
	if v785 != 0 {
		goto L264
	} else {
		goto L265
	}
L254:
	;
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 20, 4)))
	v987 = v782
	goto L252
L255:
	;
	v771 = v766
	goto L257
L256:
	;
	v771 = v768
	goto L257
L257:
	;
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 40, 4)))
	if v772 == int32(0) {
		goto L258
	} else {
		goto L259
	}
L258:
	;
	v775 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 44, 1))))
	if v775&int32(17) != 0 {
		goto L254
	} else {
		goto L261
	}
L259:
	;
	goto L260
L260:
	;
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 40, 4)))
	if v778 != 0 {
		goto L253
	} else {
		goto L262
	}
L261:
	;
	goto L253
L262:
	;
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 44, 4)))
	if v779 != int32(32) {
		goto L253
	} else {
		goto L263
	}
L263:
	;
	goto L254
L264:
	;
	v790 = v783
	v801 = v783
	goto L267
L265:
	;
	goto L266
L266:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	if v768 == v840 {
		goto L271
	} else {
		goto L272
	}
L267:
	;
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808+v790)), 0, 4))) = int32(0)
	v815 = v801 + int32(1)
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4)))
	if base.Ui32(v815) < base.Ui32(v816) {
		v790 = v790 + int32(4)
		v801 = v815
		goto L267
	} else {
		goto L269
	}
L268:
	;
	goto L266
L269:
	;
	goto L268
L270:
	;
	v946 = int32(0)
	v947 = v771
	goto L295
L271:
	;
	v842 = int32(0)
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4)))
	if v844 != 0 {
		goto L275
	} else {
		goto L276
	}
L272:
	;
	goto L273
L273:
	;
	v862 = v840
	goto L281
L274:
	;
	goto L270
L275:
	;
	v846 = v842
	v847 = v842
	goto L278
L276:
	;
	goto L277
L277:
	;
	goto L274
L278:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848+v846)), 0, 4))) = int32(0)
	v855 = v847 + int32(1)
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4)))
	if base.Ui32(v855) < base.Ui32(v856) {
		v846 = v846 + int32(4)
		v847 = v855
		goto L278
	} else {
		goto L280
	}
L279:
	;
	goto L277
L280:
	;
	goto L279
L281:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 20, 4)))
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 8, 4)))
	v885 = int32(2)
	v886 = v884 << (uint(v885) % 32)
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886+v887)), 0, 4)))
	if v889 == v885 {
		goto L283
	} else {
		goto L284
	}
L282:
	;
	v901 = int32(0)
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4)))
	if v903 != 0 {
		goto L288
	} else {
		goto L289
	}
L283:
	;
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v893 = v892 + v886
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 0, 4))) = v894 ^ int32(1)
	goto L285
L284:
	;
	goto L285
L285:
	;
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 0, 4)))
	if v899 != v768 {
		v862 = v899
		goto L281
	} else {
		goto L286
	}
L286:
	;
	goto L282
L287:
	;
	if v771 == int32(0) {
		goto L251
	} else {
		goto L294
	}
L288:
	;
	v905 = v901
	v906 = v901
	goto L291
L289:
	;
	goto L290
L290:
	;
	goto L287
L291:
	;
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v907+v905)), 0, 4))) = int32(0)
	v914 = v906 + int32(1)
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4)))
	if base.Ui32(v914) < base.Ui32(v915) {
		v905 = v905 + int32(4)
		v906 = v914
		goto L291
	} else {
		goto L293
	}
L292:
	;
	goto L290
L293:
	;
	goto L292
L294:
	;
	goto L270
L295:
	;
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 44, 4)))
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 20, 4)))
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968+v970<<(uint(int32(2))%32))), 0, 4))) = int32(1)
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v977 = int32(0)
	v979 = F__ZN14Gcalc_function14count_internalEPKcjPS1_(m, v35, v976, v977, v977)
	mBase = m.M
	if v979 != 0 {
		goto L6
	} else {
		goto L297
	}
L296:
	;
	if v982 == int32(0) {
		goto L251
	} else {
		goto L302
	}
L297:
	;
	if v967 == int32(8) {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v982 = v946
	goto L300
L299:
	;
	v982 = v969
	goto L300
L300:
	;
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 40, 4)))
	if v983 != 0 {
		v946 = v982
		v947 = v983
		goto L295
	} else {
		goto L301
	}
L301:
	;
	goto L296
L302:
	;
	v987 = v982
	goto L252
L303:
	;
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	if v1010 == int32(0) {
		v1188 = v747
		goto L250
	} else {
		goto L304
	}
L304:
	;
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987)), 12, 4)))
	v1020 = v1010
	v1023 = v747
	goto L305
L305:
	;
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 4, 4)))
	if v1040 != 0 {
		v1146 = v1023
		goto L307
	} else {
		goto L308
	}
L306:
	;
	v1188 = v1146
	goto L250
L307:
	;
	v1157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 0, 4)))
	if v1157 != 0 {
		v1020 = v1157
		v1023 = v1146
		goto L305
	} else {
		goto L323
	}
L308:
	;
	v1041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 8, 4)))
	if base.Ui32(v1041) < base.Ui32(v214) {
		v1146 = v1023
		goto L307
	} else {
		goto L309
	}
L309:
	;
	v1043 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987+int32(32))), 0, 8)))
	v1044 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987+int32(24))), 0, 8)))
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 12, 4)))
	if v1045 == int32(0) {
		v1080 = v1023
		goto L310
	} else {
		goto L311
	}
L310:
	;
	if v1013 == int32(0) {
		goto L316
	} else {
		goto L317
	}
L311:
	;
	v1048 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 24, 8)))
	v1049 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 24, 8)))
	v1050 = base.F64_sub(v1048, v1049)
	v1051 = base.F64_sub(v1044, v1049)
	v1053 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 32, 8)))
	v1054 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 32, 8)))
	v1055 = base.F64_sub(v1053, v1054)
	v1056 = base.F64_sub(v1043, v1054)
	v1061 = base.F64_add(base.F64_mul(v1050, v1050), base.F64_mul(v1055, v1055))
	v1062 = base.F64_div(base.F64_add(base.F64_mul(v1050, v1051), base.F64_mul(v1055, v1056)), v1061)
	if base.F64_gt(v1062, float64(0)) == int32(0) {
		v1080 = v1023
		goto L310
	} else {
		goto L312
	}
L312:
	;
	if base.F64_lt(v1062, float64(1)) == int32(0) {
		v1080 = v1023
		goto L310
	} else {
		goto L313
	}
L313:
	;
	v1076 = base.F64_div(base.F64_abs(base.F64_sub(base.F64_mul(v1051, v1055), base.F64_mul(v1056, v1050))), base.F64_sqrt(v1061))
	if base.F64_gt(v1023, v1076) == int32(0) {
		v1080 = v1023
		goto L310
	} else {
		goto L314
	}
L314:
	;
	v1080 = v1076
	goto L310
L315:
	;
	v1136 = base.F64_sub(v1044, v1131)
	v1138 = base.F64_sub(v1043, v1130)
	v1141 = base.F64_sqrt(base.F64_add(base.F64_mul(v1136, v1136), base.F64_mul(v1138, v1138)))
	if base.F64_gt(v1127, v1141) == int32(0) {
		v1146 = v1127
		goto L307
	} else {
		goto L322
	}
L316:
	;
	v1091 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020+int32(32))), 0, 8)))
	v1094 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020+int32(24))), 0, 8)))
	v1127 = v1080
	v1130 = v1091
	v1131 = v1094
	goto L315
L317:
	;
	goto L318
L318:
	;
	v1095 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 24, 8)))
	v1096 = base.F64_sub(v1095, v1044)
	v1097 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 24, 8)))
	v1098 = base.F64_sub(v1097, v1044)
	v1100 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 32, 8)))
	v1101 = base.F64_sub(v1100, v1043)
	v1102 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 32, 8)))
	v1103 = base.F64_sub(v1102, v1043)
	v1108 = base.F64_add(base.F64_mul(v1096, v1096), base.F64_mul(v1101, v1101))
	v1109 = base.F64_div(base.F64_add(base.F64_mul(v1096, v1098), base.F64_mul(v1101, v1103)), v1108)
	if base.F64_gt(v1109, float64(0)) == int32(0) {
		v1127 = v1080
		v1130 = v1102
		v1131 = v1097
		goto L315
	} else {
		goto L319
	}
L319:
	;
	if base.F64_lt(v1109, float64(1)) == int32(0) {
		v1127 = v1080
		v1130 = v1102
		v1131 = v1097
		goto L315
	} else {
		goto L320
	}
L320:
	;
	v1123 = base.F64_div(base.F64_abs(base.F64_sub(base.F64_mul(v1098, v1101), base.F64_mul(v1103, v1096))), base.F64_sqrt(v1108))
	if base.F64_gt(v1080, v1123) == int32(0) {
		v1127 = v1080
		v1130 = v1102
		v1131 = v1097
		goto L315
	} else {
		goto L321
	}
L321:
	;
	v1127 = v1123
	v1130 = v1102
	v1131 = v1097
	goto L315
L322:
	;
	v1146 = v1141
	goto L307
L323:
	;
	goto L306
L324:
	;
	goto L246
L325:
	;
	goto L247
L326:
	;
	v1314 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4))) = v1314
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = v1314
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 4))) = v1314
	goto L340
L327:
	;
	v1280 = m.G0
	v1282 = v1280 - int32(16)
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 44, 4)))
	if v1283 != 0 {
		goto L330
	} else {
		goto L331
	}
L328:
	;
	goto L329
L329:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 44, 4))) = l0 + int32(216)
	goto L326
L330:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1283)), 0, 4))) = int32(0)
	goto L332
L331:
	;
	goto L332
L332:
	;
	v1286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 12, 4))) = v1286
	if v1286 == int32(0) {
		goto L334
	} else {
		goto L335
	}
L333:
	;
	v1301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1300)), 0, 4))) = v1301
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4))) = v1303
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 48, 4))) = int32(0)
	goto L329
L334:
	;
	v1300 = v1282 + int32(12)
	goto L333
L335:
	;
	goto L336
L336:
	;
	v1293 = v1286
	goto L337
L337:
	;
	v1296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 0, 4)))
	if v1296 != 0 {
		v1293 = v1296
		goto L337
	} else {
		goto L339
	}
L338:
	;
	v1300 = v1293
	goto L333
L339:
	;
	goto L338
L340:
	;
	F__ZN19Gcalc_scan_iterator5resetEv(m, l0+int32(296))
	mBase = m.M
	v1323 = m.ExcPending
	if v1323 != 0 {
		goto L1
	} else {
		goto L341
	}
L341:
	;
	v1329 = v1259
	goto L4
}
func F__ZN18Item_func_distanceD0Ev(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = F__ZN18Item_func_distanceD2Ev(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F__ZN18Item_func_get_lock7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 float64
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v53 int32
	_ = v53
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v234 int64
	_ = v234
	v12 = m.G0
	v14 = v12 - int32(464)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 148, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v17, l0+int32(128))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int64(0)
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) float64)(m, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v32 = m.G1
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(372))), 0, 4)))
	goto L4
L4:
	;
	v36 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v36)
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 10446, 1))))
	if v38 == v36 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	m.G0 = v14 + int32(464)
	return v234
L6:
	;
	v209 = m.G1
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+int32(372))), 0, 4)))
	goto L70
L7:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8760819, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 1))) = uint8(v203)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8760815, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v206
	goto L6
L8:
	;
	v234 = int64(1)
	goto L5
L9:
	;
	v41 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v41)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 74, 1))))
	if v45 != 0 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 10, 1))))
	if v46 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v55 = int64(0)
	if v22 == int32(0) {
		v234 = v55
		goto L5
	} else {
		goto L17
	}
L14:
	;
	v47 = base.I64_trunc_sat_f64_s(v30)
	if int64(0) <= v47 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v53 = F_longlong10_to_str(m, v47, v14+int32(32), int32(-10))
	mBase = m.M
	goto L16
L16:
	;
	goto L6
L17:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if v58 == int32(0) {
		v234 = v55
		goto L5
	} else {
		goto L18
	}
L18:
	;
	v62 = v22 + int32(4)
	if base.Ui32(int32(193)) <= base.Ui32(v58) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v65 != 0 {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	goto L21
L21:
	;
	v87 = v35 + int32(7268)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 7276, 4)))
	if v88 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L22:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v78
	F_my_error(m, int32(1059), int32(0), v14+int32(16))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L1
	} else {
		goto L30
	}
L23:
	;
	v75 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v58)), 0, 1))) = uint8(v75)
	goto L22
L24:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if base.Ui32(v58) < base.Ui32(v66) {
		v73 = v65
		goto L23
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v70 = F__ZN13Binary_string11realloc_rawEm(m, v62, v58+int32(1))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L1
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	if v70 != 0 {
		goto L22
	} else {
		goto L29
	}
L29:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v73 = v72
	goto L23
L30:
	;
	v234 = v55
	goto L5
L31:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412596, 0, 4)))
	v93 = int32(0)
	v101 = F_my_hash_init2(m, v92, v87, v93, int32(18519724), int32(16), v93, v93, int32(5806), v93, v93)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L1
	} else {
		goto L34
	}
L32:
	;
	v104 = v58
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(-1)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v109 != 0 {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	if v101 != 0 {
		v234 = v55
		goto L5
	} else {
		goto L35
	}
L35:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	v104 = v103
	goto L33
L36:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v14+int32(32), int32(8), v125, int32(8951523), int32(7), int32(2), int32(8705848), int32(4392))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L1
	} else {
		goto L44
	}
L37:
	;
	v119 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v117)), 0, 1))) = uint8(v119)
	goto L36
L38:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if base.Ui32(v104) < base.Ui32(v110) {
		v117 = v109
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v114 = F__ZN13Binary_string11realloc_rawEm(m, v62, v104+int32(1))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L1
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	if v114 != 0 {
		goto L36
	} else {
		goto L43
	}
L43:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v117 = v116
	goto L37
L44:
	;
	v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 2))))
	v136 = F_my_hash_search(m, v87, v14+int32(60), v135)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L1
	} else {
		goto L45
	}
L45:
	;
	if v136 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4))) = v138 + int32(1)
	v142 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v142)
	goto L8
L47:
	;
	goto L48
L48:
	;
	v144 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))) = uint8(v144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = int32(16434100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v144
	v151 = v14 + int32(20)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 10680, 4)))
	if v153 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v157 = v35 + int32(296)
	v160 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v157, v14+int32(32), v30)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L1
	} else {
		goto L53
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4))) = v153
	goto L52
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 10680, 4))) = v151
	goto L49
L53:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 10680, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 10680, 4))) = v163
	goto L54
L54:
	;
	if v160 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))))
	if v165 != int32(1) {
		v234 = v55
		goto L5
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412596, 0, 4)))
	v174 = F_my_malloc(m, int32(8), int32(65552))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L1
	} else {
		goto L59
	}
L58:
	;
	v168 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v168)
	v234 = v55
	goto L5
L59:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4)))
	if v174 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v157, v176)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L1
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = v176
	v184 = F_my_hash_insert(m, v87, v174)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L1
	} else {
		goto L64
	}
L63:
	;
	v234 = v55
	goto L5
L64:
	;
	if v184 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v157, v186)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L1
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v191 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v191)
	goto L8
L68:
	;
	F_my_free(m, v174)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L1
	} else {
		goto L69
	}
L69:
	;
	v234 = v55
	goto L5
L70:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 2516, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 1644, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(8581189)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(8434318)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v14 + int32(32)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v35, int32(1), int32(1411), v215, v14)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L1
	} else {
		goto L71
	}
L71:
	;
	v227 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v227)
	v234 = int64(0)
	goto L5
}
func F__ZN18Item_func_make_setD0Ev(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16570188)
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
func F__ZN18Item_func_simplifyD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16460272)
	F__ZN14Gcalc_dyn_listD2Ev(m, l0+int32(272))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 1))))
		if v12 == int32(1) {
			v15 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 1))) = uint8(v15)
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
			F_my_free(m, v17)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 1))))
				if v26 == int32(1) {
					v29 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 1))) = uint8(v29)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
					F_my_free(m, v31)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						F__ZN14Gcalc_dyn_listD2Ev(m, l0+int32(152))
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
							if v44 == int32(1) {
								v47 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v47)
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
								F_my_free(m, v49)
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									m.ExcPending = 0
									m.G0 = v3
									F__ZSt9terminatev(m)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
									v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
									if v60 == int32(1) {
										v63 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v63)
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										F_my_free(m, v65)
										mBase = m.M
										v67 = m.ExcPending
										if v67 != 0 {
											m.ExcPending = 0
											m.G0 = v3
											F__ZSt9terminatev(m)
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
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
								v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
								if v60 == int32(1) {
									v63 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v63)
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									F_my_free(m, v65)
									mBase = m.M
									v67 = m.ExcPending
									if v67 != 0 {
										m.ExcPending = 0
										m.G0 = v3
										F__ZSt9terminatev(m)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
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
					}
				} else {
					F__ZN14Gcalc_dyn_listD2Ev(m, l0+int32(152))
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						return int32(0)
					} else {
						v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
						if v44 == int32(1) {
							v47 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v47)
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
							F_my_free(m, v49)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
								v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
								if v60 == int32(1) {
									v63 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v63)
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									F_my_free(m, v65)
									mBase = m.M
									v67 = m.ExcPending
									if v67 != 0 {
										m.ExcPending = 0
										m.G0 = v3
										F__ZSt9terminatev(m)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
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
							v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
							if v60 == int32(1) {
								v63 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v63)
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								F_my_free(m, v65)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									m.ExcPending = 0
									m.G0 = v3
									F__ZSt9terminatev(m)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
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
				}
			}
		} else {
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 1))))
			if v26 == int32(1) {
				v29 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 1))) = uint8(v29)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
				F_my_free(m, v31)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					F__ZN14Gcalc_dyn_listD2Ev(m, l0+int32(152))
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						return int32(0)
					} else {
						v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
						if v44 == int32(1) {
							v47 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v47)
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
							F_my_free(m, v49)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
								v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
								if v60 == int32(1) {
									v63 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v63)
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									F_my_free(m, v65)
									mBase = m.M
									v67 = m.ExcPending
									if v67 != 0 {
										m.ExcPending = 0
										m.G0 = v3
										F__ZSt9terminatev(m)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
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
							v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
							if v60 == int32(1) {
								v63 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v63)
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								F_my_free(m, v65)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									m.ExcPending = 0
									m.G0 = v3
									F__ZSt9terminatev(m)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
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
				}
			} else {
				F__ZN14Gcalc_dyn_listD2Ev(m, l0+int32(152))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
					if v44 == int32(1) {
						v47 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v47)
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
						F_my_free(m, v49)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
							v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
							if v60 == int32(1) {
								v63 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v63)
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								F_my_free(m, v65)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									m.ExcPending = 0
									m.G0 = v3
									F__ZSt9terminatev(m)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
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
						v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
						if v60 == int32(1) {
							v63 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v63)
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							F_my_free(m, v65)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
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
			}
		}
	}
}
func F__ZN18Item_func_sys_guid18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4)))
	if base.Ui32(int32(134217727)) < base.Ui32(v9) {
		v14 = int32(-1)
	} else {
		v14 = v9 << (uint(int32(5)) % 32)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v14
	return int32(0)
}
func F__ZN18Item_func_sysconst22safe_charset_converterEP3THDPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4162, 1))))
	if v10&int32(11) == int32(0) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 884, 4)))
		m.T0[v18].(func(*base.Module, int32, int32))(m, v7+int32(8), l0)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v25 = F__ZN4Item23const_charset_converterEP3THDPK15charset_info_stbRK17Lex_ident_routine(m, l0, l1, l2, v7+int32(8))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v27 = v25
				m.G0 = v7 + int32(16)
				return v27
			}
		}
	} else {
		v27 = l0
		m.G0 = v7 + int32(16)
		return v27
	}
}
func F__ZN18Item_trigger_field10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 198, 2))))
	if v10 != int32(65535) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))))
		if v16 != 0 {
			v17 = int32(40)
		} else {
			v17 = int32(44)
		}
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v17)), 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v10<<(uint(int32(2))%32))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v23
		F__ZN10Item_field9set_fieldEP5Field(m, l0, v23)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4)))
			if v30 == int32(0) {
				v41 = int32(3)
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v30<<(uint(int32(2))%32)-int32(4))), 0, 4)))
				v41 = v40
			}
			if v41 != 0 {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4)))
				if v45 == int32(0) {
					v56 = int32(3)
				} else {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v45<<(uint(int32(2))%32)-int32(4))), 0, 4)))
					v56 = v55
				}
				if v56 == int32(2) {
					v59 = int32(1)
					v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))))
					if v60 == v59 {
						v64 = v59
					} else {
						v64 = int32(0)
					}
				} else {
					v64 = int32(0)
				}
			} else {
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))))
				if v42 != 0 {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4)))
					if v45 == int32(0) {
						v56 = int32(3)
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v45<<(uint(int32(2))%32)-int32(4))), 0, 4)))
						v56 = v55
					}
					if v56 == int32(2) {
						v59 = int32(1)
						v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))))
						if v60 == v59 {
							v64 = v59
						} else {
							v64 = int32(0)
						}
					} else {
						v64 = int32(0)
					}
				} else {
					v64 = int32(1)
				}
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v64)
			v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v68 = v66 | int32(4)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v68)
			m.G0 = v8 + int32(16)
			return base.B2i32(v10 == int32(65535))
		}
	} else {
		v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))))
		v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v71
		if v70 == int32(1) {
			v77 = int32(8721833)
		} else {
			v77 = int32(8786445)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v77
		F_my_error(m, int32(1054), int32(0), v8)
		mBase = m.M
		v82 = m.ExcPending
		if v82 != 0 {
			return int32(0)
		} else {
			m.G0 = v8 + int32(16)
			return base.B2i32(v10 == int32(65535))
		}
	}
}
