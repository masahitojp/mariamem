package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ERR_get_error_line(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	v3 = int32(0)
	v8 = F_wc_LockMutex(m, int32(18995920))
	mBase = m.M
	if v8 == v3 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995912, 0, 4)))
		if v12 != 0 {
			if l0 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v12 + int32(92)
			} else {
			}
			if l1 != 0 {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 176, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v19
			} else {
			}
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995912, 0, 4))) = v22
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 4)))
			v26 = v24
		} else {
			v26 = int32(-192)
		}
		v28 = F_wc_UnLockMutex(m, int32(18995920))
		mBase = m.M
		v29 = v26
	} else {
		v29 = int32(-106)
	}
	if int32(0) <= v29 {
		return v29
	} else {
		if v29 != int32(-192) {
			F_wc_ClearErrorNodes(m)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v41 = int32(0) - v29
				return v41
			}
		} else {
			v41 = v3
			return v41
		}
	}
}
func F_wolfSSL_ERR_get_error_line_data(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	if l3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1)
	} else {
	}
	v10 = F_wc_LockMutex(m, int32(18995920))
	mBase = m.M
	if v10 == int32(0) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995912, 0, 4)))
		if v14 != 0 {
			if l0 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v14 + int32(92)
			} else {
			}
			if l2 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v14 + int32(12)
			} else {
			}
			if l1 != 0 {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 176, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v21
			} else {
			}
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995912, 0, 4))) = v24
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 4)))
			v28 = v26
		} else {
			v28 = int32(-192)
		}
		v30 = F_wc_UnLockMutex(m, int32(18995920))
		mBase = m.M
		v31 = v28
	} else {
		v31 = int32(-106)
	}
	if int32(0) <= v31 {
		return v31
	} else {
		if v31 != int32(-192) {
			F_wc_ClearErrorNodes(m)
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				v44 = int32(0) - v31
				return v44
			}
		} else {
			v44 = int32(0)
			return v44
		}
	}
}
func F_wolfSSL_ERR_put_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	if base.Ui32(int32(15)) < base.Ui32(l1) {
		v16 = int32(15919920)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1<<(uint(int32(2))%32)+int32(18533940))), 0, 4)))
		v16 = v15
	}
	F_WOLFSSL_ERROR_LINE(m, l2, v16, l4, l3, int32(0))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return
	} else {
		return
	}
}
func F_wolfSSL_ERR_reason_error_string(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v65 int32
	_ = v65
	if int32(0) < l0 {
		v6 = l0 - int32(3)
		if base.Ui32(int32(62)) <= base.Ui32(v6) {
			v25 = int32(0) - l0
			if base.B2i32(base.Ui32(int32(999)) < base.Ui32(v25+int32(1999)))&base.B2i32(base.Ui32(int32(204)) <= base.Ui32(v25+int32(300))) == int32(0) {
				v38 = int32(1008)
				v39 = v25 + v38
				if base.Ui32(v38) < base.Ui32(v39) {
					v48 = int32(8534982)
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39<<(uint(int32(2))%32)+int32(18535696))), 0, 4)))
					v48 = v47
				}
				return v48
			} else {
				if v25 == int32(0) {
					return int32(8579752)
				} else {
					if base.Ui32(v25) <= base.Ui32(int32(-518)) {
						return int32(8534982)
					} else {
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25<<(uint(int32(2))%32)+int32(18524224))), 0, 4)))
						return v65
					}
				}
			}
		} else {
			if base.I32_wrap_i64(int64(base.Ui64(int64(2882303761626074817))>>(uint(base.I64_extend_i32_u(v6))%64)))&int32(1) == int32(0) {
				v25 = int32(0) - l0
				if base.B2i32(base.Ui32(int32(999)) < base.Ui32(v25+int32(1999)))&base.B2i32(base.Ui32(int32(204)) <= base.Ui32(v25+int32(300))) == int32(0) {
					v38 = int32(1008)
					v39 = v25 + v38
					if base.Ui32(v38) < base.Ui32(v39) {
						v48 = int32(8534982)
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39<<(uint(int32(2))%32)+int32(18535696))), 0, 4)))
						v48 = v47
					}
					return v48
				} else {
					if v25 == int32(0) {
						return int32(8579752)
					} else {
						if base.Ui32(v25) <= base.Ui32(int32(-518)) {
							return int32(8534982)
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25<<(uint(int32(2))%32)+int32(18524224))), 0, 4)))
							return v65
						}
					}
				}
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6<<(uint(int32(2))%32)+int32(18521908))), 0, 4)))
				return v21
			}
		}
	} else {
		v25 = l0
		if base.B2i32(base.Ui32(int32(999)) < base.Ui32(v25+int32(1999)))&base.B2i32(base.Ui32(int32(204)) <= base.Ui32(v25+int32(300))) == int32(0) {
			v38 = int32(1008)
			v39 = v25 + v38
			if base.Ui32(v38) < base.Ui32(v39) {
				v48 = int32(8534982)
			} else {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39<<(uint(int32(2))%32)+int32(18535696))), 0, 4)))
				v48 = v47
			}
			return v48
		} else {
			if v25 == int32(0) {
				return int32(8579752)
			} else {
				if base.Ui32(v25) <= base.Ui32(int32(-518)) {
					return int32(8534982)
				} else {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25<<(uint(int32(2))%32)+int32(18524224))), 0, 4)))
					return v65
				}
			}
		}
	}
}
