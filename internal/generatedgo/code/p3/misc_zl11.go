package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL11cmp_decimalPvPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v4 = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = l2 + v4
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))))
	if v12 == v13 {
		v16 = F_do_sub(m, l1, l2, int32(0))
		mBase = m.M
		v23 = v16
	} else {
		if base.I32_extend8_s(v13) < base.I32_extend8_s(v12) {
			v22 = int32(-1)
		} else {
			v22 = int32(1)
		}
		v23 = v22
	}
	return v23
}
func F__ZL11log_unknownv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if v11 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v9
		F__Z17sql_print_warningPKcz(m, int32(8426677), v6+int32(16))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v34 = int32(0)
			m.G0 = v6 + int32(32)
			return v34
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v9
		F__Z15sql_print_errorPKcz(m, int32(8426725), v6)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v31 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18737180, 0, 1))) = uint8(v31)
			v34 = int32(2)
			m.G0 = v6 + int32(32)
			return v34
		}
	}
}
func F__ZL11myisam_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18997696, 0, 8)))
	if v4&int64(-33) != int64(0) {
		v9 = int32(27395780)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395780, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395780, 0, 4))) = v11 | int32(16)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18997696, 0, 8))) = int64(32)
	}
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997704, 0, 4)))
	if base.Ui32(int32(65536)) <= base.Ui32(v19) {
		if int32(0) <= v19 {
			v28 = int32(2)
		} else {
			v28 = int32(3)
		}
		if base.Ui32(v19) < base.Ui32(int32(1073741824)) {
			v31 = int32(base.Ui32(v19) >> (uint(int32(29)) % 32))
		} else {
			v31 = v28
		}
		if base.Ui32(int32(268435456)) <= base.Ui32(v19) {
			v45 = v31 | int32(4)
		} else {
			if base.Ui32(v19) < base.Ui32(int32(134217728)) {
				v40 = int32(2)
			} else {
				v40 = int32(3)
			}
			if base.Ui32(int32(67108864)) <= base.Ui32(v19) {
				v45 = v40
			} else {
				v45 = int32(base.Ui32(v19) >> (uint(int32(25)) % 32))
			}
		}
		if base.Ui32(int32(16777216)) <= base.Ui32(v19) {
			v73 = v45 + int32(8)
		} else {
			if base.Ui32(v19) < base.Ui32(int32(8388608)) {
				v56 = int32(2)
			} else {
				v56 = int32(3)
			}
			if base.Ui32(v19) < base.Ui32(int32(4194304)) {
				v59 = int32(base.Ui32(v19) >> (uint(int32(21)) % 32))
			} else {
				v59 = v56
			}
			if base.Ui32(int32(1048576)) <= base.Ui32(v19) {
				v73 = v59 | int32(4)
			} else {
				if base.Ui32(v19) < base.Ui32(int32(524288)) {
					v68 = int32(2)
				} else {
					v68 = int32(3)
				}
				if base.Ui32(int32(262144)) <= base.Ui32(v19) {
					v73 = v68
				} else {
					v73 = int32(base.Ui32(v19) >> (uint(int32(17)) % 32))
				}
			}
		}
		v127 = v73 + int32(16)
	} else {
		if base.Ui32(v19) < base.Ui32(int32(32768)) {
			v82 = int32(2)
		} else {
			v82 = int32(3)
		}
		if base.Ui32(v19) < base.Ui32(int32(16384)) {
			v85 = int32(base.Ui32(v19) >> (uint(int32(13)) % 32))
		} else {
			v85 = v82
		}
		if base.Ui32(int32(4096)) <= base.Ui32(v19) {
			v99 = v85 | int32(4)
		} else {
			if base.Ui32(v19) < base.Ui32(int32(2048)) {
				v94 = int32(2)
			} else {
				v94 = int32(3)
			}
			if base.Ui32(int32(1024)) <= base.Ui32(v19) {
				v99 = v94
			} else {
				v99 = int32(base.Ui32(v19) >> (uint(int32(9)) % 32))
			}
		}
		if base.Ui32(int32(256)) <= base.Ui32(v19) {
			v127 = v99 + int32(8)
		} else {
			if base.Ui32(v19) < base.Ui32(int32(128)) {
				v110 = int32(2)
			} else {
				v110 = int32(3)
			}
			if base.Ui32(v19) < base.Ui32(int32(64)) {
				v113 = int32(base.Ui32(v19) >> (uint(int32(5)) % 32))
			} else {
				v113 = v110
			}
			if base.Ui32(int32(16)) <= base.Ui32(v19) {
				v127 = v113 | int32(4)
			} else {
				if base.Ui32(v19) < base.Ui32(int32(8)) {
					v122 = int32(2)
				} else {
					v122 = int32(3)
				}
				if base.Ui32(int32(4)) <= base.Ui32(v19) {
					v127 = v122
				} else {
					v127 = int32(base.Ui32(v19) >> (uint(int32(1)) % 32))
				}
			}
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = int32(931)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = int32(932)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = int32(933)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(934)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = int32(18542680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(132)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542168, 0, 4))) = int32(935)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542132, 0, 4))) = int32(1) << (uint(v127) % 32)
	return int32(0)
}
func F__ZL11push_stringP3THDP4ListI4ItemEP6String(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(84))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403932, 0, 4)))
			v21 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v9, l0, v17, v18, v20)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = int32(16352904)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16352024)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v30 = F_alloc_root(m, v28, int32(8))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v30 == int32(0) {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(0)
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v9
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(18584248)
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v30
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v49
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v51 + int32(1)
						return
					}
				}
			}
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v30 = F_alloc_root(m, v28, int32(8))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v30 == int32(0) {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(0)
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v9
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(18584248)
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v30
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v49
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v51 + int32(1)
					return
				}
			}
		}
	}
}
