package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN26Create_func_last_insert_id13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v50 int64
	_ = v50
	var v55 int64
	_ = v55
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int64
	_ = v105
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v128 int64
	_ = v128
	var v133 int64
	_ = v133
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l3 == int32(0) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v16 = F_alloc_root(m, v14, int32(128))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			m.ExcPending = 0
			m.G0 = v9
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
			if v16 != 0 {
				v26 = F__ZN4ItemC2EP3THD(m, v16, l1)
				mBase = m.M
				v27 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 80, 8))) = v27
				v29 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 70, 2))) = uint16(v29)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = int32(18519836)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16361128)
				v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 2))))
				v39 = v37 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 2))) = uint16(v39)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 120, 8))) = v27
				v43 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 112, 1))) = uint8(v43)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 104, 8))) = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4))) = v29
				v50 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16407880)
				v55 = v50 * int64(21)
				if base.I32_wrap_i64(int64(base.Ui64(v55)>>(uint(int64(32))%64))) != 0 {
					v60 = int32(-1)
				} else {
					v60 = base.I32_wrap_i64(v55)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v60
			} else {
			}
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4058, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4058, 4))) = v65 & int32(-2049)
			v149 = v16
			m.G0 = v9 + int32(16)
			return v149
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		switch v13 {
		case 0:
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v16 = F_alloc_root(m, v14, int32(128))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				m.ExcPending = 0
				m.G0 = v9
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
				if v16 != 0 {
					v26 = F__ZN4ItemC2EP3THD(m, v16, l1)
					mBase = m.M
					v27 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 80, 8))) = v27
					v29 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 70, 2))) = uint16(v29)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 8))) = int64(957777707015)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = int32(18519836)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16361128)
					v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 2))))
					v39 = v37 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 2))) = uint16(v39)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 120, 8))) = v27
					v43 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 112, 1))) = uint8(v43)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 104, 8))) = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4))) = v29
					v50 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16407880)
					v55 = v50 * int64(21)
					if base.I32_wrap_i64(int64(base.Ui64(v55)>>(uint(int64(32))%64))) != 0 {
						v60 = int32(-1)
					} else {
						v60 = base.I32_wrap_i64(v55)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v60
				} else {
				}
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4058, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4058, 4))) = v65 & int32(-2049)
				v149 = v16
				m.G0 = v9 + int32(16)
				return v149
			}
		case 1:
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if v69 == int32(18584248) {
				v80 = int32(0)
			} else {
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v73
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
				v80 = v78
			}
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v83 = F_alloc_root(m, v81, int32(128))
			mBase = m.M
			v84 = m.ExcPending
			if v84 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v90 = m.ExcPending
				if v90 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v83 != 0 {
					v98 = F__ZN4ItemC2EP3THD(m, v83, l1)
					mBase = m.M
					v99 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 96, 4))) = v99
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 80, 4))) = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 112, 1))) = uint8(v99)
					v105 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 104, 8))) = v105
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 88, 4))) = v80
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 120, 8))) = v105
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = int32(16360184)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 84, 4))) = v98 + int32(88)
					v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 68, 2))))
					v117 = v115 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 68, 2))) = uint16(v117)
					v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 70, 2))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 8))) = int64(957777707015)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 12, 4))) = int32(18519836)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = int32(16361128)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 70, 2))) = uint16(v119)
					v128 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = int32(16407880)
					v133 = v128 * int64(21)
					if base.I32_wrap_i64(int64(base.Ui64(v133)>>(uint(int64(32))%64))) != 0 {
						v138 = int32(-1)
					} else {
						v138 = base.I32_wrap_i64(v133)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4))) = v138
				} else {
				}
				v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4058, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4058, 4))) = v144 & int32(-2049)
				v149 = v83
				m.G0 = v9 + int32(16)
				return v149
			}
		default:
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v91
			v93 = int32(0)
			F_my_error(m, int32(1582), v93, v9)
			mBase = m.M
			v97 = m.ExcPending
			if v97 != 0 {
				return int32(0)
			} else {
				v149 = v93
				m.G0 = v9 + int32(16)
				return v149
			}
		}
	}
}
func F__ZN26Create_func_regexp_replace12create_3_argEP3THDP4ItemS3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(256))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = F__ZN24Item_func_regexp_replaceC2EP3THDP4ItemS3_S3_(m, v9, l1, l2, l3, l4)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				return v9
			}
		} else {
			return v9
		}
	}
}
