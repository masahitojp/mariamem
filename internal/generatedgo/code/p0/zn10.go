package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10Tablespace8shutdownEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v5 != v6 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = v5
	goto L4
L2:
	;
	v22 = v6
	v23 = v5
	goto L3
L3:
	;
	if v22 != v23 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	m.T0[v13].(func(*base.Module, int32))(m, v10)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v22 = v18
	v23 = v20
	goto L3
L6:
	;
	return
L7:
	;
	v17 = v10 + int32(208)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v17 != v18 {
		v10 = v17
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	v29 = v22 - int32(208)
	goto L12
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v23
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v44 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v29)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L6
	} else {
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	if v29 != v23 {
		v29 = v29 - int32(208)
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
	return
L17:
	;
	F_dlfree(m, v44)
	mBase = m.M
	goto L16
L18:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v48 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v52 = F_malloc_usable_size(m, v44)
	mBase = m.M
	v55 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v52))
	goto L17
}
func F__ZN10__cxxabiv1L18readEncodedPointerEPPKhhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	v4 = int32(0)
	if l1 == int32(255) {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		switch l1 & int32(15) {
		case 0:
			v84 = v14 + int32(4)
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v89 = v85
			v91 = v84
			switch int32(base.Ui32(l1)>>(uint(int32(4))%32)) & int32(7) {
			case 0:
				v120 = v89
				if v120 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				} else {
					if base.I32_extend8_s(l1) < int32(0) {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
						v130 = v129
					} else {
						v130 = v120
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return v130
				}
			case 1:
				if v89 != 0 {
					v120 = v89 + v14
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			default:
				F_abort(m)
				mBase = m.M
				v118 = m.ExcPending
				if v118 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			case 3:
				if v89 != 0 {
					v120 = l2 + v89
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			}
		case 1:
			v20 = v4
			v23 = v4
			v24 = v14
			for {
				v26 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
				v30 = v26&int32(127)<<(uint(v23)%32) | v20
				v34 = v24 + int32(1)
				if v26 < int32(0) {
					v20 = v30
					v23 = v23 + int32(7)
					v24 = v34
					continue
				} else {
					break
				}
				break
			}
			v89 = v30
			v91 = v34
			switch int32(base.Ui32(l1)>>(uint(int32(4))%32)) & int32(7) {
			case 0:
				v120 = v89
				if v120 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				} else {
					if base.I32_extend8_s(l1) < int32(0) {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
						v130 = v129
					} else {
						v130 = v120
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return v130
				}
			case 1:
				if v89 != 0 {
					v120 = v89 + v14
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			default:
				F_abort(m)
				mBase = m.M
				v118 = m.ExcPending
				if v118 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			case 3:
				if v89 != 0 {
					v120 = l2 + v89
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			}
		case 2:
			v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))))
			v89 = v70
			v91 = v14 + int32(2)
			switch int32(base.Ui32(l1)>>(uint(int32(4))%32)) & int32(7) {
			case 0:
				v120 = v89
				if v120 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				} else {
					if base.I32_extend8_s(l1) < int32(0) {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
						v130 = v129
					} else {
						v130 = v120
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return v130
				}
			case 1:
				if v89 != 0 {
					v120 = v89 + v14
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			default:
				F_abort(m)
				mBase = m.M
				v118 = m.ExcPending
				if v118 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			case 3:
				if v89 != 0 {
					v120 = l2 + v89
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			}
		case 3:
			v84 = v14 + int32(4)
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v89 = v85
			v91 = v84
			switch int32(base.Ui32(l1)>>(uint(int32(4))%32)) & int32(7) {
			case 0:
				v120 = v89
				if v120 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				} else {
					if base.I32_extend8_s(l1) < int32(0) {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
						v130 = v129
					} else {
						v130 = v120
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return v130
				}
			case 1:
				if v89 != 0 {
					v120 = v89 + v14
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			default:
				F_abort(m)
				mBase = m.M
				v118 = m.ExcPending
				if v118 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			case 3:
				if v89 != 0 {
					v120 = l2 + v89
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			}
		case 4:
			v84 = v14 + int32(8)
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v89 = v85
			v91 = v84
			switch int32(base.Ui32(l1)>>(uint(int32(4))%32)) & int32(7) {
			case 0:
				v120 = v89
				if v120 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				} else {
					if base.I32_extend8_s(l1) < int32(0) {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
						v130 = v129
					} else {
						v130 = v120
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return v130
				}
			case 1:
				if v89 != 0 {
					v120 = v89 + v14
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			default:
				F_abort(m)
				mBase = m.M
				v118 = m.ExcPending
				if v118 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			case 3:
				if v89 != 0 {
					v120 = l2 + v89
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			}
		default:
			F_abort(m)
			mBase = m.M
			v118 = m.ExcPending
			if v118 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		case 9:
			v40 = v4
			v43 = v14
			v44 = v4
			for {
				v46 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
				v50 = v46&int32(127)<<(uint(v40)%32) | v44
				v52 = v40 + int32(7)
				v54 = v43 + int32(1)
				if v46 < int32(0) {
					v40 = v52
					v43 = v54
					v44 = v50
					continue
				} else {
					break
				}
				break
			}
			if base.Ui32(v52) < base.Ui32(int32(32)) {
				v62 = int32(-1) << (uint(v52) % 32)
			} else {
				v62 = int32(0)
			}
			if base.Ui32(int32(63)) < base.Ui32(v46) {
				v66 = v62
			} else {
				v66 = int32(0)
			}
			v89 = v50 | v66
			v91 = v54
			switch int32(base.Ui32(l1)>>(uint(int32(4))%32)) & int32(7) {
			case 0:
				v120 = v89
				if v120 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				} else {
					if base.I32_extend8_s(l1) < int32(0) {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
						v130 = v129
					} else {
						v130 = v120
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return v130
				}
			case 1:
				if v89 != 0 {
					v120 = v89 + v14
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			default:
				F_abort(m)
				mBase = m.M
				v118 = m.ExcPending
				if v118 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			case 3:
				if v89 != 0 {
					v120 = l2 + v89
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			}
		case 10:
			v77 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 2))))
			v89 = v77
			v91 = v14 + int32(2)
			switch int32(base.Ui32(l1)>>(uint(int32(4))%32)) & int32(7) {
			case 0:
				v120 = v89
				if v120 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				} else {
					if base.I32_extend8_s(l1) < int32(0) {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
						v130 = v129
					} else {
						v130 = v120
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return v130
				}
			case 1:
				if v89 != 0 {
					v120 = v89 + v14
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			default:
				F_abort(m)
				mBase = m.M
				v118 = m.ExcPending
				if v118 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			case 3:
				if v89 != 0 {
					v120 = l2 + v89
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			}
		case 11:
			v84 = v14 + int32(4)
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v89 = v85
			v91 = v84
			switch int32(base.Ui32(l1)>>(uint(int32(4))%32)) & int32(7) {
			case 0:
				v120 = v89
				if v120 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				} else {
					if base.I32_extend8_s(l1) < int32(0) {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
						v130 = v129
					} else {
						v130 = v120
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return v130
				}
			case 1:
				if v89 != 0 {
					v120 = v89 + v14
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			default:
				F_abort(m)
				mBase = m.M
				v118 = m.ExcPending
				if v118 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			case 3:
				if v89 != 0 {
					v120 = l2 + v89
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			}
		case 12:
			v84 = v14 + int32(8)
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v89 = v85
			v91 = v84
			switch int32(base.Ui32(l1)>>(uint(int32(4))%32)) & int32(7) {
			case 0:
				v120 = v89
				if v120 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				} else {
					if base.I32_extend8_s(l1) < int32(0) {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
						v130 = v129
					} else {
						v130 = v120
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return v130
				}
			case 1:
				if v89 != 0 {
					v120 = v89 + v14
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			default:
				F_abort(m)
				mBase = m.M
				v118 = m.ExcPending
				if v118 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			case 3:
				if v89 != 0 {
					v120 = l2 + v89
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return int32(0)
					} else {
						if base.I32_extend8_s(l1) < int32(0) {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
							v130 = v129
						} else {
							v130 = v120
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
						return v130
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v91
					return int32(0)
				}
			}
		}
	}
}
func F__ZN10__cxxabiv1L22exception_cleanup_funcE19_Unwind_Reason_CodeP17_Unwind_Exception(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	v4 = m.G0
	if l0 == int32(1) {
		v11 = base.AtomicRmwAdd32(m, l1-int32(4), int32(0), int32(-1))
		if v11 != int32(1) {
			return
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(44))), 0, 4)))
			if v16 == int32(0) {
				F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, l1-int32(48))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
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
				v21 = m.T0[v16].(func(*base.Module, int32) int32)(m, l1+int32(32))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, l1-int32(48))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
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
			}
		}
	} else {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(36))), 0, 4)))
		F__ZSt11__terminatePFvvE(m, v31)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
