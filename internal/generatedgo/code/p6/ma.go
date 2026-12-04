package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ma_bitmap_get_page_bits(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	v8 = l1 + int32(96)
	v9 = F___pthread_mutex_lock(m, v8)
	mBase = m.M
	v10 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4))))
	v11 = base.I64_rem_u_s(l2, v10)
	v12 = l2 - v11
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	if v12 != v13 {
		v16 = F__ma_change_bitmap_page(m, l0, l1, v12)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16 != 0 {
				v41 = int32(-1)
			} else {
				v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
				v21 = v20
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v28 = int32(3)
				v29 = base.I32_wrap_i64(l2+(v21^int64(-1))) * v28
				v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(base.Ui32(v29)>>(uint(v28)%32)))), 0, 2))))
				v34 = int32(7)
				v41 = int32(base.Ui32(v33)>>(uint(v29&v34)%32)) & v34
			}
			v42 = F___pthread_mutex_unlock(m, v8)
			mBase = m.M
			return v41
		}
	} else {
		v21 = v12
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v28 = int32(3)
		v29 = base.I32_wrap_i64(l2+(v21^int64(-1))) * v28
		v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(base.Ui32(v29)>>(uint(v28)%32)))), 0, 2))))
		v34 = int32(7)
		v41 = int32(base.Ui32(v33)>>(uint(v29&v34)%32)) & v34
		v42 = F___pthread_mutex_unlock(m, v8)
		mBase = m.M
		return v41
	}
}
func F__ma_bitmap_set_pagecache_callbacks(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
	v5 = int32(1188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(1189)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1190)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(1212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(1213)
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1529, 1))))
	if v22 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(1214)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1215)
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1216)
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1356, 4)))
		if v31&int32(2048) != 0 {
			v34 = int32(1217)
		} else {
			v34 = int32(1218)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v34
		v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1543, 1))))
		if v36 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(1219)
		} else {
		}
		return
	}
}
func F__ma_check_if_zero(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	v3 = int32(0)
	if l1 == v3 {
		v19 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v19
L2:
	;
	v6 = l0
	v7 = l1
	goto L3
L3:
	;
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
	if v9 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v19 = int32(1)
	goto L1
L5:
	;
	v12 = int32(1)
	v15 = v7 - v12
	if v15 != 0 {
		v6 = v6 + v12
		v7 = v15
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v19 = v3
	goto L1
}
func F__ma_check_status(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int64
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 200, 8)))
	if v4 == int64(-1) {
		return int32(0)
	} else {
		v9 = int32(1)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545256, 0, 4)))
		if v11 != int32(2) {
			v20 = v9
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1456, 4)))
			if v14 == int32(0) {
				v20 = v9
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1452, 4)))
				v20 = base.B2i32(v17 != int32(1))
			}
		}
		return v20
	}
}
func F__ma_delete_static_record(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v10 int64
	_ = v10
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v10 + int64(1)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 840, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = v15 + v17
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 7, 1))) = uint8(v3)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 200, 8)))
	F__ma_dpointer(m, v22, v7+int32(8), v25)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 200, 8))) = v31
		v33 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v33
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1372, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1320, 4)))
		v43 = m.T0[v42].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v7+int32(7), v38+v33, v31, int32(4))
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			m.G0 = v7 + int32(16)
			return base.B2i32(v43 != int32(0))
		}
	}
}
func F__ma_find_writepos(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	v7 = m.G0
	v9 = v7 - int32(80)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 200, 8)))
	if v12 == int64(-1) {
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 40, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v55
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 8)))
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 792, 8)))
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 852, 4)))
		v64 = l1 + base.B2i32(base.Ui32(int32(65516)) < base.Ui32(l1))
		if base.Ui32(v64+int32(3)) < base.Ui32(v61) {
			v72 = v61
		} else {
			v72 = (v64 + int32(6)) & int32(-4)
		}
		if base.Ui64(v60-base.I64_extend_i32_u(v72)) < base.Ui64(v58) {
			v76 = m.G1
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = int32(135)
			v122 = int32(-1)
			m.G0 = v9 + int32(80)
			return v122
		} else {
			v83 = int32(16777212)
			if base.Ui32(v83) <= base.Ui32(v72) {
				v86 = v83
			} else {
				v86 = v72
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v86
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 40, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 40, 8))) = v89 + base.I64_extend_i32_u(v86)
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 192, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 192, 8))) = v94 + int64(1)
			v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v98 | int32(256)
			v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 1488, 1))))
			if v103 == int32(0) {
				v122 = int32(0)
				m.G0 = v9 + int32(80)
				return v122
			} else {
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 8)))
				v115 = F__ma_update_tmp_file_size(m, v102+int32(1496), (v110+int64(8191))&int64(-8192))
				mBase = m.M
				v116 = m.ExcPending
				if v116 != 0 {
					return int32(0)
				} else {
					if v115 != 0 {
						v122 = int32(-1)
					} else {
						v122 = int32(0)
					}
					m.G0 = v9 + int32(80)
					return v122
				}
			}
		}
	} else {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1113, 1))))
		if v15 != 0 {
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 40, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v55
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 8)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 792, 8)))
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 852, 4)))
			v64 = l1 + base.B2i32(base.Ui32(int32(65516)) < base.Ui32(l1))
			if base.Ui32(v64+int32(3)) < base.Ui32(v61) {
				v72 = v61
			} else {
				v72 = (v64 + int32(6)) & int32(-4)
			}
			if base.Ui64(v60-base.I64_extend_i32_u(v72)) < base.Ui64(v58) {
				v76 = m.G1
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = int32(135)
				v122 = int32(-1)
				m.G0 = v9 + int32(80)
				return v122
			} else {
				v83 = int32(16777212)
				if base.Ui32(v83) <= base.Ui32(v72) {
					v86 = v83
				} else {
					v86 = v72
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v86
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 40, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 40, 8))) = v89 + base.I64_extend_i32_u(v86)
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 192, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 192, 8))) = v94 + int64(1)
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v98 | int32(256)
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 1488, 1))))
				if v103 == int32(0) {
					v122 = int32(0)
					m.G0 = v9 + int32(80)
					return v122
				} else {
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 8)))
					v115 = F__ma_update_tmp_file_size(m, v102+int32(1496), (v110+int64(8191))&int64(-8192))
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
						return int32(0)
					} else {
						if v115 != 0 {
							v122 = int32(-1)
						} else {
							v122 = int32(0)
						}
						m.G0 = v9 + int32(80)
						return v122
					}
				}
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v12
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = int32(0)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 200, 8)))
			v26 = F__ma_get_block_info(m, l0, v9+int32(8), v23, v25)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				if v26&int32(4) == int32(0) {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					F__ma_set_fatal_error_with_share(m, v34, int32(127))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v122 = int32(-1)
						m.G0 = v9 + int32(80)
						return v122
					}
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 200, 8))) = v40
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 8))) = v43 - int64(1)
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 8)))
					v49 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 8))) = v48 - v49
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
					v122 = int32(0)
					m.G0 = v9 + int32(80)
					return v122
				}
			}
		}
	}
}
func F__ma_flush_pending_blocks(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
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
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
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
	var v127 int64
	_ = v127
	var v128 int64
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v157 int64
	_ = v157
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v194 int64
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v262 int64
	_ = v262
	var v263 int64
	_ = v263
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v291 int64
	_ = v291
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int64
	_ = v347
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	v13 = m.G0
	v15 = v13 - int32(80)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 100852, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4))) = v15 - int32(-64)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2348, 4)))
	if v26 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v15 + int32(80)
	return v359
L2:
	;
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1110, 1))))
	if v338 == int32(1) {
		goto L63
	} else {
		goto L64
	}
L3:
	;
	v320 = int32(1)
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1110, 1))))
	if v321 == int32(0) {
		v359 = v320
		goto L1
	} else {
		goto L61
	}
L4:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 260, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+v299<<(uint(int32(3))%32))), 0, 8))) = v291
	v304 = int32(0)
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1110, 1))))
	if v305 == v304 {
		v359 = v304
		goto L1
	} else {
		goto L60
	}
L5:
	;
	v291 = int64(-1)
	goto L4
L6:
	;
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2348, 4))) = int32(0)
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 46, 2))))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1380, 4)))
	v36 = v33 + v35
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36-int32(2))), 0, 1))))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36-int32(1))), 0, 1))))
	v45 = v39<<(uint(int32(8))%32) | v44
	v46 = v32 - v45
	if v46 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	base.MemoryFill(m, v33+v45, int32(0), v46)
	goto L10
L9:
	;
	goto L10
L10:
	;
	v53 = F__ma_new(m, v19, int32(3), v15+int32(60))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v53 == int64(-1) {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v60 = v19 + int32(512)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4)))
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 1))))
	if v62 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4700, 4)))
	if v146 == int32(0) {
		v291 = v53
		goto L4
	} else {
		goto L32
	}
L15:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	if v64 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L17
L17:
	;
	v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 46, 2))))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 1396, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v120
	v127 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 1464, 4))))
	v128 = base.I64_div_u_s(v53, v127)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = v128
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 1408, 4)))
	v133 = m.T0[v132].(func(*base.Module, int32) int32)(m, v15+int32(8))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L11
	} else {
		goto L28
	}
L18:
	;
	v77 = int32(8)
	v78 = v15 + v77
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 8))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = v19
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 1380, 4)))
	v87 = v79 + v86
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87-int32(2))), 0, 1))))
	v93 = int32(1)
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87-v93)), 0, 1))))
	v96 = v90<<(uint(v77)%32) | v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 28, 4))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 24, 4))) = v96
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 1380, 4)))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v99-int32(3))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 36, 4))) = v103
	if v103&v93 != 0 {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	goto L18
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v64 - int32(1)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
	goto L18
L22:
	;
	v115 = F__ma_write_keypage(m, v15+int32(8), int32(6), int32(3))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L11
	} else {
		goto L26
	}
L23:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 888, 4)))
	v109 = v108
	goto L25
L24:
	;
	v109 = int32(0)
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 32, 4))) = v109
	goto L22
L26:
	;
	if v115 == int32(0) {
		goto L14
	} else {
		goto L27
	}
L27:
	;
	goto L3
L28:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v136 = F_my_pwrite(m, v121, v135, v119, v53, v21)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L11
	} else {
		goto L29
	}
L29:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 1412, 4)))
	m.T0[v140].(func(*base.Module, int32, int32))(m, v136, v15+int32(8))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L11
	} else {
		goto L30
	}
L30:
	;
	if v136 != 0 {
		goto L3
	} else {
		goto L31
	}
L31:
	;
	goto L14
L32:
	;
	v153 = v25 + int32(4700)
	v157 = v53
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = int32(0)
	v166 = v153 - int32(2348)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 1380, 4)))
	v170 = v167 + v169
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170-int32(1))), 0, 1))))
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170-int32(2))), 0, 1))))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(2344))), 0, 4)))
	F__ma_kpointer(m, v19, v179, v157)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L11
	} else {
		goto L35
	}
L34:
	;
	v291 = v194
	goto L4
L35:
	;
	v182 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 46, 2))))
	v185 = v173 | v176<<(uint(int32(8))%32)
	v186 = v182 - v185
	if v186 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	base.MemoryFill(m, v187+v185, int32(0), v186)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v194 = F__ma_new(m, v19, int32(3), v15+int32(60))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L11
	} else {
		goto L39
	}
L39:
	;
	if v194 == int64(-1) {
		goto L3
	} else {
		goto L40
	}
L40:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4)))
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 12, 1))))
	if v199 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v283 = v153 + int32(2352)
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	if v284 != 0 {
		v153 = v283
		v157 = v194
		goto L33
	} else {
		goto L59
	}
L42:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	if v201 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	goto L44
L44:
	;
	v254 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 46, 2))))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 1396, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v257
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v255
	v262 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 1464, 4))))
	v263 = base.I64_div_u_s(v194, v262)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = v263
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 1408, 4)))
	v268 = m.T0[v267].(func(*base.Module, int32) int32)(m, v15+int32(8))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L11
	} else {
		goto L55
	}
L45:
	;
	v214 = int32(8)
	v215 = v15 + v214
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 16, 8))) = v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4))) = v216
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 4, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4))) = v19
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 1380, 4)))
	v224 = v216 + v223
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224-int32(2))), 0, 1))))
	v230 = int32(1)
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224-v230)), 0, 1))))
	v233 = v227<<(uint(v214)%32) | v232
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 28, 4))) = v233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 24, 4))) = v233
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 1380, 4)))
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v236-int32(3))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 36, 4))) = v240
	if v240&v230 != 0 {
		goto L50
	} else {
		goto L51
	}
L46:
	;
	goto L45
L47:
	;
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v201 - int32(1)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
	goto L45
L49:
	;
	v252 = F__ma_write_keypage(m, v15+int32(8), int32(6), int32(3))
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L11
	} else {
		goto L53
	}
L50:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 888, 4)))
	v246 = v245
	goto L52
L51:
	;
	v246 = int32(0)
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 32, 4))) = v246
	goto L49
L53:
	;
	if v252 != 0 {
		goto L3
	} else {
		goto L54
	}
L54:
	;
	goto L41
L55:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v271 = F_my_pwrite(m, v256, v270, v254, v194, v21)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L11
	} else {
		goto L56
	}
L56:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 1412, 4)))
	m.T0[v275].(func(*base.Module, int32, int32))(m, v271, v15+int32(8))
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L11
	} else {
		goto L57
	}
L57:
	;
	if v271 != 0 {
		goto L3
	} else {
		goto L58
	}
L58:
	;
	goto L41
L59:
	;
	goto L34
L60:
	;
	v326 = v304
	goto L2
L61:
	;
	v326 = v320
	goto L2
L62:
	;
	v359 = v326
	goto L1
L63:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v343 = v341 + int32(1700)
	v344 = F___pthread_mutex_lock(m, v343)
	mBase = m.M
	v345 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 1545, 1))) = uint8(v345)
	v347 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 1336, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 264, 8))) = v347
	v349 = F___pthread_mutex_unlock(m, v343)
	mBase = m.M
	v352 = F_pthread_cond_signal(m, v341+int32(1728))
	mBase = m.M
	goto L65
L64:
	;
	goto L65
L65:
	;
	v355 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1110, 1))) = uint8(v355)
	goto L62
}
func F__ma_ft_store(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 float64
	_ = v81
	var v83 int32
	_ = v83
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v130 int32
	_ = v130
	v6 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(304)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v16 == v6 {
		v130 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(304)
	return v130
L2:
	;
	v22 = v14 + int32(32) | int32(6)
	if l4 != int64(-1) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v130 = int32(1)
	goto L1
L4:
	;
	v67 = l3 + int32(16)
	v70 = v16
	goto L18
L5:
	;
	goto L4
L6:
	;
	goto L7
L7:
	;
	v32 = l3 + int32(16)
	v35 = v16
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(0)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32-int32(12))), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 2))) = uint16(v44)
	if v44 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v130 = v6
	goto L1
L10:
	;
	base.MemoryCopy(m, v22, v35, v44)
	goto L12
L11:
	;
	goto L12
L12:
	;
	v53 = F__ma_make_key(m, l0, v14+int32(12), l1, l2, v14+int32(32), int64(-1), int64(0))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	v59 = F__ma_ck_write(m, l0, v14+int32(12))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v59 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v61 != 0 {
		v32 = v32 + int32(16)
		v35 = v61
		goto L8
	} else {
		goto L17
	}
L17:
	;
	goto L9
L18:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67-int32(12))), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 2))) = uint16(v77)
	v79 = int32(8)
	v81 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67-v79)), 0, 8)))
	v83 = base.I32_reinterpret_f32(base.F32_demote_f64(v81))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(base.Ui32((v83^base.I32_rotr(v83, int32(16)))&int32(-16711936))>>(uint(v79)%32)) ^ base.I32_rotr(v83, v79)
	if v77 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v130 = v6
	goto L1
L20:
	;
	base.MemoryCopy(m, v22, v70, v77)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v101 = F__ma_make_key(m, l0, v14+int32(12), l1, l2, v14+int32(32), l4, int64(0))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L13
	} else {
		goto L23
	}
L23:
	;
	v105 = F__ma_ck_write(m, l0, v14+int32(12))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L13
	} else {
		goto L24
	}
L24:
	;
	if v105 != 0 {
		goto L3
	} else {
		goto L25
	}
L25:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v107 != 0 {
		v67 = v67 + int32(16)
		v70 = v107
		goto L18
	} else {
		goto L26
	}
L26:
	;
	goto L19
}
func F__ma_log_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	v16 = m.G0
	v18 = v16 - int32(128)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 87, 1))) = uint8(v22)
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v25 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1464, 4))))
	v26 = base.I64_div_u_s(v24, v25)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 82, 4))) = uint32(v26)
	v29 = int64(base.Ui64(v26) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 86, 1))) = uint8(v29)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1380, 4)))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v32-int32(3))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 1))) = uint8(v36)
	v38 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 89, 1))) = uint8(v38)
	v40 = l1 - v31
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 90, 2))) = uint16(v40)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if l2 == int32(0) {
		v73 = v40
		v75 = int32(3)
		v76 = v18 + int32(80) | int32(12)
		v79 = v18 + int32(24)
		v81 = v18 + int32(80)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v76 - v81
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v81
		if l3 == int32(0) {
			v120 = v42
			v121 = v75
			v122 = v76
			v123 = l2
			v125 = int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v76
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1468, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = int32(3)
			v98 = base.B2i32(base.Ui32(v73+l3) < base.Ui32(v91))
			if base.Ui32(v73+l3) < base.Ui32(v91) {
				v99 = int32(0) - l3
			} else {
				v99 = v42 - v73
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1, 2))) = uint16(v99)
			if base.Ui32(v73+l3) < base.Ui32(v91) {
				v103 = int32(2)
			} else {
				v103 = int32(7)
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v103)
			if base.Ui32(v73+l3) < base.Ui32(v91) {
				v106 = v42 - l3
			} else {
				v106 = v73
			}
			v107 = int32(3)
			v120 = v106
			v121 = v75 + int32(1)
			v122 = v76 + v107
			v123 = l2
			v125 = v107
		}
	} else {
		v52 = int32(3)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 1))) = uint8(v52)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v40 + v31
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1468, 4)))
		v57 = v56 - v40
		v59 = base.B2i32(base.Ui32(v40+l2) < base.Ui32(v56))
		if base.Ui32(v40+l2) < base.Ui32(v56) {
			v60 = l2
		} else {
			v60 = v57
		}
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 93, 2))) = uint16(v60)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4))) = v60
		v66 = v18 + int32(80) | int32(15)
		if v59 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = int32(15)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v18 + int32(80)
			v120 = v56
			v121 = int32(4)
			v122 = v66
			v123 = v57
			v125 = int32(0)
		} else {
			v73 = v40 + v60
			v75 = int32(4)
			v76 = v66
			v79 = v18 + int32(32)
			v81 = v18 + int32(80)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v76 - v81
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v81
			if l3 == int32(0) {
				v120 = v42
				v121 = v75
				v122 = v76
				v123 = l2
				v125 = int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v76
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1468, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = int32(3)
				v98 = base.B2i32(base.Ui32(v73+l3) < base.Ui32(v91))
				if base.Ui32(v73+l3) < base.Ui32(v91) {
					v99 = int32(0) - l3
				} else {
					v99 = v42 - v73
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1, 2))) = uint16(v99)
				if base.Ui32(v73+l3) < base.Ui32(v91) {
					v103 = int32(2)
				} else {
					v103 = int32(7)
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v103)
				if base.Ui32(v73+l3) < base.Ui32(v91) {
					v106 = v42 - l3
				} else {
					v106 = v73
				}
				v107 = int32(3)
				v120 = v106
				v121 = v75 + int32(1)
				v122 = v76 + v107
				v123 = l2
				v125 = v107
			}
		}
	}
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v126 == v120 {
		v150 = v120
		v153 = v121
		v154 = v125
	} else {
		v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1468, 4)))
		if v128 == v120 {
			v150 = v120
			v153 = v121
			v154 = v125
		} else {
			v130 = int32(6)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v130)
			if base.Ui32(v126) < base.Ui32(v128) {
				v133 = v126
			} else {
				v133 = v128
			}
			v134 = v133 - v120
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 1, 2))) = uint16(v134)
			v136 = int32(3)
			v138 = v18 + v121<<(uint(v136)%32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4))) = v134
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4))) = v120 + v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4))) = v136
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = v122
			v150 = v133
			v153 = v121 + int32(2)
			v154 = v134 + v125 + v136
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v150
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v166 = F_translog_write_record(m, v18+int32(120), int32(12), v159, v20, v160+(v123+v154), v153, v18, v18+int32(80), int32(0))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		return int32(0)
	} else {
		m.G0 = v18 + int32(128)
		return base.B2i32(v166 != int32(0))
	}
}
func F__ma_read_rnd_no_record(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	return int32(131)
}
func F__ma_read_rnd_static_record(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int64
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int64
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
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
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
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
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int32(1)
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if v16&int32(2) == v5 {
		v49 = v5
		v50 = v14
	} else {
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 8)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4)))
		if v26 == int32(2) {
			v29 = int32(40)
		} else {
			v29 = int32(16)
		}
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(808)+v29)), 0, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 836, 4)))
		if l2 != v21+base.I64_extend_i32_s(v31-v32) {
			v46 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v46
			v49 = v5
			v50 = v46
		} else {
			if base.B2i32(l3 == int32(0))&base.B2i32(l2 != int64(0)) != 0 {
				v46 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v46
				v49 = v5
				v50 = v46
			} else {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4)))
				v49 = v42 - v43
				v50 = int32(0)
			}
		}
	}
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	if v52 != int32(2) {
		v66 = v14
	} else {
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 40, 8)))
		if base.Ui64(v56) <= base.Ui64(l2) {
			v66 = int32(0)
		} else {
			if v50 == int32(0) {
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 836, 4)))
				if base.Ui32(v61) <= base.Ui32(v49) {
					v66 = v14
				} else {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1460, 4)))
					v66 = base.B2i32(v63 != int32(0))
				}
			} else {
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1460, 4)))
				v66 = base.B2i32(v63 != int32(0))
			}
		}
	}
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 40, 8)))
	if base.Ui64(v68) <= base.Ui64(l2) {
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 1460, 4)))
		if v71 == int32(0) {
			v75 = F__ma_writeinfo(m, l0, int32(0))
			mBase = m.M
			v78 = m.ExcPending
			if v78 != 0 {
				return int32(0)
			} else {
				v80 = m.G1
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(137)
				v162 = int32(137)
				m.G0 = v12 + int32(16)
				return v162
			}
		} else {
			v80 = m.G1
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(137)
			v162 = int32(137)
			m.G0 = v12 + int32(16)
			return v162
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = l2
		v87 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 840, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = l2 + v87
		if v50 != 0 {
			v90 = F__ma_read_static_record(m, l0, l1, l2)
			mBase = m.M
			v91 = m.ExcPending
			if v91 != 0 {
				return int32(0)
			} else {
				v162 = v90
				m.G0 = v12 + int32(16)
				return v162
			}
		} else {
			v93 = l0 + int32(808)
			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 4)))
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4)))
			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 836, 4)))
			if base.Ui32(v95+v96) <= base.Ui32(v94) {
				if v96 != 0 {
					base.MemoryCopy(m, l1, v95, v96)
				} else {
				}
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4))) = v100 + v96
				v106 = int32(0)
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 840, 4)))
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 836, 4)))
				if v108 == v109 {
					v122 = v106
					if v66 == int32(0) {
						v127 = F__ma_writeinfo(m, l0, int32(0))
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							return int32(0)
						} else {
							if v122 == int32(0) {
								v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
								if v131 == int32(0) {
									v135 = m.G1
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
									v162 = int32(134)
								} else {
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
									v162 = int32(0)
								}
								m.G0 = v12 + int32(16)
								return v162
							} else {
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
								if v146 == int32(-1) {
									v149 = m.G1
									v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
									if v153 != 0 {
										v157 = m.G1
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
										v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
										v162 = v161
										m.G0 = v12 + int32(16)
										return v162
									} else {
										F__ma_set_fatal_error(m, l0, int32(127))
										mBase = m.M
										v156 = m.ExcPending
										if v156 != 0 {
											return int32(0)
										} else {
											v157 = m.G1
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
											v162 = v161
											m.G0 = v12 + int32(16)
											return v162
										}
									}
								} else {
									F__ma_set_fatal_error(m, l0, int32(127))
									mBase = m.M
									v156 = m.ExcPending
									if v156 != 0 {
										return int32(0)
									} else {
										v157 = m.G1
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
										v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
										v162 = v161
										m.G0 = v12 + int32(16)
										return v162
									}
								}
							}
						}
					} else {
						if v122 == int32(0) {
							v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
							if v131 == int32(0) {
								v135 = m.G1
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
								v162 = int32(134)
							} else {
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
								v162 = int32(0)
							}
							m.G0 = v12 + int32(16)
							return v162
						} else {
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
							if v146 == int32(-1) {
								v149 = m.G1
								v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
								v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
								if v153 != 0 {
									v157 = m.G1
									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
									v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
									v162 = v161
									m.G0 = v12 + int32(16)
									return v162
								} else {
									F__ma_set_fatal_error(m, l0, int32(127))
									mBase = m.M
									v156 = m.ExcPending
									if v156 != 0 {
										return int32(0)
									} else {
										v157 = m.G1
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
										v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
										v162 = v161
										m.G0 = v12 + int32(16)
										return v162
									}
								}
							} else {
								F__ma_set_fatal_error(m, l0, int32(127))
								mBase = m.M
								v156 = m.ExcPending
								if v156 != 0 {
									return int32(0)
								} else {
									v157 = m.G1
									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
									v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
									v162 = v161
									m.G0 = v12 + int32(16)
									return v162
								}
							}
						}
					}
				} else {
					if v106 != 0 {
						v122 = v106
						if v66 == int32(0) {
							v127 = F__ma_writeinfo(m, l0, int32(0))
							mBase = m.M
							v128 = m.ExcPending
							if v128 != 0 {
								return int32(0)
							} else {
								if v122 == int32(0) {
									v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
									if v131 == int32(0) {
										v135 = m.G1
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
										v162 = int32(134)
									} else {
										v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
										v162 = int32(0)
									}
									m.G0 = v12 + int32(16)
									return v162
								} else {
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
									if v146 == int32(-1) {
										v149 = m.G1
										v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
										if v153 != 0 {
											v157 = m.G1
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
											v162 = v161
											m.G0 = v12 + int32(16)
											return v162
										} else {
											F__ma_set_fatal_error(m, l0, int32(127))
											mBase = m.M
											v156 = m.ExcPending
											if v156 != 0 {
												return int32(0)
											} else {
												v157 = m.G1
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
												v162 = v161
												m.G0 = v12 + int32(16)
												return v162
											}
										}
									} else {
										F__ma_set_fatal_error(m, l0, int32(127))
										mBase = m.M
										v156 = m.ExcPending
										if v156 != 0 {
											return int32(0)
										} else {
											v157 = m.G1
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
											v162 = v161
											m.G0 = v12 + int32(16)
											return v162
										}
									}
								}
							}
						} else {
							if v122 == int32(0) {
								v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
								if v131 == int32(0) {
									v135 = m.G1
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
									v162 = int32(134)
								} else {
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
									v162 = int32(0)
								}
								m.G0 = v12 + int32(16)
								return v162
							} else {
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
								if v146 == int32(-1) {
									v149 = m.G1
									v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
									if v153 != 0 {
										v157 = m.G1
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
										v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
										v162 = v161
										m.G0 = v12 + int32(16)
										return v162
									} else {
										F__ma_set_fatal_error(m, l0, int32(127))
										mBase = m.M
										v156 = m.ExcPending
										if v156 != 0 {
											return int32(0)
										} else {
											v157 = m.G1
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
											v162 = v161
											m.G0 = v12 + int32(16)
											return v162
										}
									}
								} else {
									F__ma_set_fatal_error(m, l0, int32(127))
									mBase = m.M
									v156 = m.ExcPending
									if v156 != 0 {
										return int32(0)
									} else {
										v157 = m.G1
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
										v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
										v162 = v161
										m.G0 = v12 + int32(16)
										return v162
									}
								}
							}
						}
					} else {
						v111 = v108 - v109
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4)))
						v113 = v111 + v112
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 4)))
						if base.Ui32(v113) <= base.Ui32(v114) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4))) = v113
							v122 = int32(0)
							if v66 == int32(0) {
								v127 = F__ma_writeinfo(m, l0, int32(0))
								mBase = m.M
								v128 = m.ExcPending
								if v128 != 0 {
									return int32(0)
								} else {
									if v122 == int32(0) {
										v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
										if v131 == int32(0) {
											v135 = m.G1
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
											v162 = int32(134)
										} else {
											v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
											v162 = int32(0)
										}
										m.G0 = v12 + int32(16)
										return v162
									} else {
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
										if v146 == int32(-1) {
											v149 = m.G1
											v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
											if v153 != 0 {
												v157 = m.G1
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
												v162 = v161
												m.G0 = v12 + int32(16)
												return v162
											} else {
												F__ma_set_fatal_error(m, l0, int32(127))
												mBase = m.M
												v156 = m.ExcPending
												if v156 != 0 {
													return int32(0)
												} else {
													v157 = m.G1
													v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
													v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
													v162 = v161
													m.G0 = v12 + int32(16)
													return v162
												}
											}
										} else {
											F__ma_set_fatal_error(m, l0, int32(127))
											mBase = m.M
											v156 = m.ExcPending
											if v156 != 0 {
												return int32(0)
											} else {
												v157 = m.G1
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
												v162 = v161
												m.G0 = v12 + int32(16)
												return v162
											}
										}
									}
								}
							} else {
								if v122 == int32(0) {
									v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
									if v131 == int32(0) {
										v135 = m.G1
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
										v162 = int32(134)
									} else {
										v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
										v162 = int32(0)
									}
									m.G0 = v12 + int32(16)
									return v162
								} else {
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
									if v146 == int32(-1) {
										v149 = m.G1
										v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
										if v153 != 0 {
											v157 = m.G1
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
											v162 = v161
											m.G0 = v12 + int32(16)
											return v162
										} else {
											F__ma_set_fatal_error(m, l0, int32(127))
											mBase = m.M
											v156 = m.ExcPending
											if v156 != 0 {
												return int32(0)
											} else {
												v157 = m.G1
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
												v162 = v161
												m.G0 = v12 + int32(16)
												return v162
											}
										}
									} else {
										F__ma_set_fatal_error(m, l0, int32(127))
										mBase = m.M
										v156 = m.ExcPending
										if v156 != 0 {
											return int32(0)
										} else {
											v157 = m.G1
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
											v162 = v161
											m.G0 = v12 + int32(16)
											return v162
										}
									}
								}
							}
						} else {
							v120 = F__my_b_read(m, v93, v12+int32(8), v111)
							mBase = m.M
							v121 = m.ExcPending
							if v121 != 0 {
								return int32(0)
							} else {
								v122 = v120
								if v66 == int32(0) {
									v127 = F__ma_writeinfo(m, l0, int32(0))
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return int32(0)
									} else {
										if v122 == int32(0) {
											v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
											if v131 == int32(0) {
												v135 = m.G1
												v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
												v162 = int32(134)
											} else {
												v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
												v162 = int32(0)
											}
											m.G0 = v12 + int32(16)
											return v162
										} else {
											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
											if v146 == int32(-1) {
												v149 = m.G1
												v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
												if v153 != 0 {
													v157 = m.G1
													v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
													v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
													v162 = v161
													m.G0 = v12 + int32(16)
													return v162
												} else {
													F__ma_set_fatal_error(m, l0, int32(127))
													mBase = m.M
													v156 = m.ExcPending
													if v156 != 0 {
														return int32(0)
													} else {
														v157 = m.G1
														v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
														v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
														v162 = v161
														m.G0 = v12 + int32(16)
														return v162
													}
												}
											} else {
												F__ma_set_fatal_error(m, l0, int32(127))
												mBase = m.M
												v156 = m.ExcPending
												if v156 != 0 {
													return int32(0)
												} else {
													v157 = m.G1
													v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
													v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
													v162 = v161
													m.G0 = v12 + int32(16)
													return v162
												}
											}
										}
									}
								} else {
									if v122 == int32(0) {
										v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
										if v131 == int32(0) {
											v135 = m.G1
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
											v162 = int32(134)
										} else {
											v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
											v162 = int32(0)
										}
										m.G0 = v12 + int32(16)
										return v162
									} else {
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
										if v146 == int32(-1) {
											v149 = m.G1
											v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
											if v153 != 0 {
												v157 = m.G1
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
												v162 = v161
												m.G0 = v12 + int32(16)
												return v162
											} else {
												F__ma_set_fatal_error(m, l0, int32(127))
												mBase = m.M
												v156 = m.ExcPending
												if v156 != 0 {
													return int32(0)
												} else {
													v157 = m.G1
													v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
													v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
													v162 = v161
													m.G0 = v12 + int32(16)
													return v162
												}
											}
										} else {
											F__ma_set_fatal_error(m, l0, int32(127))
											mBase = m.M
											v156 = m.ExcPending
											if v156 != 0 {
												return int32(0)
											} else {
												v157 = m.G1
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
												v162 = v161
												m.G0 = v12 + int32(16)
												return v162
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v104 = F__my_b_read(m, v93, l1, v96)
				mBase = m.M
				v105 = m.ExcPending
				if v105 != 0 {
					return int32(0)
				} else {
					v106 = v104
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 840, 4)))
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 836, 4)))
					if v108 == v109 {
						v122 = v106
						if v66 == int32(0) {
							v127 = F__ma_writeinfo(m, l0, int32(0))
							mBase = m.M
							v128 = m.ExcPending
							if v128 != 0 {
								return int32(0)
							} else {
								if v122 == int32(0) {
									v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
									if v131 == int32(0) {
										v135 = m.G1
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
										v162 = int32(134)
									} else {
										v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
										v162 = int32(0)
									}
									m.G0 = v12 + int32(16)
									return v162
								} else {
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
									if v146 == int32(-1) {
										v149 = m.G1
										v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
										if v153 != 0 {
											v157 = m.G1
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
											v162 = v161
											m.G0 = v12 + int32(16)
											return v162
										} else {
											F__ma_set_fatal_error(m, l0, int32(127))
											mBase = m.M
											v156 = m.ExcPending
											if v156 != 0 {
												return int32(0)
											} else {
												v157 = m.G1
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
												v162 = v161
												m.G0 = v12 + int32(16)
												return v162
											}
										}
									} else {
										F__ma_set_fatal_error(m, l0, int32(127))
										mBase = m.M
										v156 = m.ExcPending
										if v156 != 0 {
											return int32(0)
										} else {
											v157 = m.G1
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
											v162 = v161
											m.G0 = v12 + int32(16)
											return v162
										}
									}
								}
							}
						} else {
							if v122 == int32(0) {
								v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
								if v131 == int32(0) {
									v135 = m.G1
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
									v162 = int32(134)
								} else {
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
									v162 = int32(0)
								}
								m.G0 = v12 + int32(16)
								return v162
							} else {
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
								if v146 == int32(-1) {
									v149 = m.G1
									v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
									if v153 != 0 {
										v157 = m.G1
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
										v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
										v162 = v161
										m.G0 = v12 + int32(16)
										return v162
									} else {
										F__ma_set_fatal_error(m, l0, int32(127))
										mBase = m.M
										v156 = m.ExcPending
										if v156 != 0 {
											return int32(0)
										} else {
											v157 = m.G1
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
											v162 = v161
											m.G0 = v12 + int32(16)
											return v162
										}
									}
								} else {
									F__ma_set_fatal_error(m, l0, int32(127))
									mBase = m.M
									v156 = m.ExcPending
									if v156 != 0 {
										return int32(0)
									} else {
										v157 = m.G1
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
										v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
										v162 = v161
										m.G0 = v12 + int32(16)
										return v162
									}
								}
							}
						}
					} else {
						if v106 != 0 {
							v122 = v106
							if v66 == int32(0) {
								v127 = F__ma_writeinfo(m, l0, int32(0))
								mBase = m.M
								v128 = m.ExcPending
								if v128 != 0 {
									return int32(0)
								} else {
									if v122 == int32(0) {
										v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
										if v131 == int32(0) {
											v135 = m.G1
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
											v162 = int32(134)
										} else {
											v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
											v162 = int32(0)
										}
										m.G0 = v12 + int32(16)
										return v162
									} else {
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
										if v146 == int32(-1) {
											v149 = m.G1
											v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
											if v153 != 0 {
												v157 = m.G1
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
												v162 = v161
												m.G0 = v12 + int32(16)
												return v162
											} else {
												F__ma_set_fatal_error(m, l0, int32(127))
												mBase = m.M
												v156 = m.ExcPending
												if v156 != 0 {
													return int32(0)
												} else {
													v157 = m.G1
													v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
													v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
													v162 = v161
													m.G0 = v12 + int32(16)
													return v162
												}
											}
										} else {
											F__ma_set_fatal_error(m, l0, int32(127))
											mBase = m.M
											v156 = m.ExcPending
											if v156 != 0 {
												return int32(0)
											} else {
												v157 = m.G1
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
												v162 = v161
												m.G0 = v12 + int32(16)
												return v162
											}
										}
									}
								}
							} else {
								if v122 == int32(0) {
									v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
									if v131 == int32(0) {
										v135 = m.G1
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
										v162 = int32(134)
									} else {
										v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
										v162 = int32(0)
									}
									m.G0 = v12 + int32(16)
									return v162
								} else {
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
									if v146 == int32(-1) {
										v149 = m.G1
										v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
										if v153 != 0 {
											v157 = m.G1
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
											v162 = v161
											m.G0 = v12 + int32(16)
											return v162
										} else {
											F__ma_set_fatal_error(m, l0, int32(127))
											mBase = m.M
											v156 = m.ExcPending
											if v156 != 0 {
												return int32(0)
											} else {
												v157 = m.G1
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
												v162 = v161
												m.G0 = v12 + int32(16)
												return v162
											}
										}
									} else {
										F__ma_set_fatal_error(m, l0, int32(127))
										mBase = m.M
										v156 = m.ExcPending
										if v156 != 0 {
											return int32(0)
										} else {
											v157 = m.G1
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
											v162 = v161
											m.G0 = v12 + int32(16)
											return v162
										}
									}
								}
							}
						} else {
							v111 = v108 - v109
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4)))
							v113 = v111 + v112
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 4)))
							if base.Ui32(v113) <= base.Ui32(v114) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4))) = v113
								v122 = int32(0)
								if v66 == int32(0) {
									v127 = F__ma_writeinfo(m, l0, int32(0))
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return int32(0)
									} else {
										if v122 == int32(0) {
											v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
											if v131 == int32(0) {
												v135 = m.G1
												v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
												v162 = int32(134)
											} else {
												v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
												v162 = int32(0)
											}
											m.G0 = v12 + int32(16)
											return v162
										} else {
											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
											if v146 == int32(-1) {
												v149 = m.G1
												v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
												if v153 != 0 {
													v157 = m.G1
													v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
													v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
													v162 = v161
													m.G0 = v12 + int32(16)
													return v162
												} else {
													F__ma_set_fatal_error(m, l0, int32(127))
													mBase = m.M
													v156 = m.ExcPending
													if v156 != 0 {
														return int32(0)
													} else {
														v157 = m.G1
														v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
														v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
														v162 = v161
														m.G0 = v12 + int32(16)
														return v162
													}
												}
											} else {
												F__ma_set_fatal_error(m, l0, int32(127))
												mBase = m.M
												v156 = m.ExcPending
												if v156 != 0 {
													return int32(0)
												} else {
													v157 = m.G1
													v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
													v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
													v162 = v161
													m.G0 = v12 + int32(16)
													return v162
												}
											}
										}
									}
								} else {
									if v122 == int32(0) {
										v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
										if v131 == int32(0) {
											v135 = m.G1
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
											v162 = int32(134)
										} else {
											v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
											v162 = int32(0)
										}
										m.G0 = v12 + int32(16)
										return v162
									} else {
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
										if v146 == int32(-1) {
											v149 = m.G1
											v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
											if v153 != 0 {
												v157 = m.G1
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
												v162 = v161
												m.G0 = v12 + int32(16)
												return v162
											} else {
												F__ma_set_fatal_error(m, l0, int32(127))
												mBase = m.M
												v156 = m.ExcPending
												if v156 != 0 {
													return int32(0)
												} else {
													v157 = m.G1
													v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
													v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
													v162 = v161
													m.G0 = v12 + int32(16)
													return v162
												}
											}
										} else {
											F__ma_set_fatal_error(m, l0, int32(127))
											mBase = m.M
											v156 = m.ExcPending
											if v156 != 0 {
												return int32(0)
											} else {
												v157 = m.G1
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
												v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
												v162 = v161
												m.G0 = v12 + int32(16)
												return v162
											}
										}
									}
								}
							} else {
								v120 = F__my_b_read(m, v93, v12+int32(8), v111)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									v122 = v120
									if v66 == int32(0) {
										v127 = F__ma_writeinfo(m, l0, int32(0))
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											if v122 == int32(0) {
												v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
												if v131 == int32(0) {
													v135 = m.G1
													v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
													v162 = int32(134)
												} else {
													v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
													v162 = int32(0)
												}
												m.G0 = v12 + int32(16)
												return v162
											} else {
												v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
												if v146 == int32(-1) {
													v149 = m.G1
													v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
													if v153 != 0 {
														v157 = m.G1
														v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
														v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
														v162 = v161
														m.G0 = v12 + int32(16)
														return v162
													} else {
														F__ma_set_fatal_error(m, l0, int32(127))
														mBase = m.M
														v156 = m.ExcPending
														if v156 != 0 {
															return int32(0)
														} else {
															v157 = m.G1
															v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
															v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
															v162 = v161
															m.G0 = v12 + int32(16)
															return v162
														}
													}
												} else {
													F__ma_set_fatal_error(m, l0, int32(127))
													mBase = m.M
													v156 = m.ExcPending
													if v156 != 0 {
														return int32(0)
													} else {
														v157 = m.G1
														v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
														v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
														v162 = v161
														m.G0 = v12 + int32(16)
														return v162
													}
												}
											}
										}
									} else {
										if v122 == int32(0) {
											v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
											if v131 == int32(0) {
												v135 = m.G1
												v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(368))), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(134)
												v162 = int32(134)
											} else {
												v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v141 | int32(130)
												v162 = int32(0)
											}
											m.G0 = v12 + int32(16)
											return v162
										} else {
											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
											if v146 == int32(-1) {
												v149 = m.G1
												v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(368))), 0, 4)))
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
												if v153 != 0 {
													v157 = m.G1
													v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
													v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
													v162 = v161
													m.G0 = v12 + int32(16)
													return v162
												} else {
													F__ma_set_fatal_error(m, l0, int32(127))
													mBase = m.M
													v156 = m.ExcPending
													if v156 != 0 {
														return int32(0)
													} else {
														v157 = m.G1
														v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
														v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
														v162 = v161
														m.G0 = v12 + int32(16)
														return v162
													}
												}
											} else {
												F__ma_set_fatal_error(m, l0, int32(127))
												mBase = m.M
												v156 = m.ExcPending
												if v156 != 0 {
													return int32(0)
												} else {
													v157 = m.G1
													v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(368))), 0, 4)))
													v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
													v162 = v161
													m.G0 = v12 + int32(16)
													return v162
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
func F__ma_scan_block_record(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v16 int64
	_ = v16
	var v24 int64
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v58 int64
	_ = v58
	var v59 int32
	_ = v59
	var v67 int64
	_ = v67
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int64
	_ = v85
	var v88 int64
	_ = v88
	var v92 int64
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v162 int32
	_ = v162
	var v172 int64
	_ = v172
	var v174 int32
	_ = v174
	var v175 int64
	_ = v175
	var v178 int64
	_ = v178
	var v196 int64
	_ = v196
	var v197 int64
	_ = v197
	var v198 int64
	_ = v198
	var v200 int64
	_ = v200
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v239 int64
	_ = v239
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v255 int64
	_ = v255
	var v257 int64
	_ = v257
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v304 int32
	_ = v304
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = l2
	goto L2
L1:
	;
	F__ma_set_fatal_error(m, l0, int32(127))
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L25
	} else {
		goto L58
	}
L2:
	;
	v24 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 424, 4))))
	if base.Ui64(v24) <= base.Ui64(v16) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	return v284
L4:
	;
	goto L3
L5:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
	v31 = v26
	goto L8
L6:
	;
	goto L7
L7:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	v237 = v233
	v239 = v16
	goto L47
L8:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	if base.Ui32(v37) <= base.Ui32(v31) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
	v197 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2048, 4))))
	v198 = v196 + v197
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v198
	v200 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8)))
	if base.Ui64(v200) <= base.Ui64(v198) {
		goto L38
	} else {
		goto L39
	}
L11:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1464, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 428, 4)))
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8)))
	v44 = v41
	v45 = v40
	v46 = v31
	v48 = v37
	goto L12
L12:
	;
	if v44 != int64(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v58 = v44
	v59 = v45 + int32(1)
	goto L17
L15:
	;
	v153 = v48
	goto L16
L16:
	;
	v162 = v46 + int32(6)
	goto L34
L17:
	;
	v67 = v58 >> (uint(int64(3)) % 64)
	if base.Ui32(int32(3)) < base.Ui32(base.I32_wrap_i64(v58)&int32(7)-int32(1)) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	v153 = v146
	goto L16
L19:
	;
	if v67 != int64(0) {
		v58 = v67
		v59 = v59 + int32(1)
		goto L17
	} else {
		goto L33
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 428, 4))) = v59
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4))) = v46
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v81 = base.I32_div_s(v46-v78, int32(6))
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
	v88 = base.I64_extend_i32_s(v81<<(uint(int32(4))%32)) + (v85 + base.I64_extend_i32_u(v59))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8))) = v88 << (uint(int64(8)) % 64)
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8)))
	if base.Ui64(v92) <= base.Ui64(v88) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v95 = m.G1
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(368))), 0, 4)))
	goto L24
L22:
	;
	goto L23
L23:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1196, 4)))
	v102 = int32(0)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1484, 4)))
	v107 = F_pagecache_read(m, v101, l0+int32(768), v88, v102, v103, v104, v102, v102)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = int32(137)
	v284 = int32(137)
	goto L4
L25:
	;
	return int32(0)
L26:
	;
	if v107 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v113 = m.G1
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(368))), 0, 4)))
	goto L30
L28:
	;
	goto L29
L29:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 7, 1))))
	if v120&int32(7) != int32(1) {
		goto L19
	} else {
		goto L31
	}
L30:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	return v117
L31:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 424, 4))) = v125
	if v125 == int32(0) {
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v131 = v119 + v39 - int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v131 - v125<<(uint(int32(2))%32) + int32(4)
	v16 = int64(0)
	goto L2
L33:
	;
	goto L18
L34:
	;
	if base.Ui32(v153) <= base.Ui32(v162) {
		goto L10
	} else {
		goto L36
	}
L35:
	;
	v44 = v178
	v45 = int32(0)
	v46 = v174 - int32(6)
	v48 = v153
	goto L12
L36:
	;
	v172 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))))
	v174 = v162 + int32(6)
	v175 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(4))), 0, 2))))
	v178 = v172 | v175<<(uint(int64(32))%64)
	if base.Ui64(int64(281474976710654)) <= base.Ui64(v178-int64(1)) {
		v162 = v174
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v202 = m.G1
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+int32(368))), 0, 4)))
	goto L41
L39:
	;
	goto L40
L40:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1196, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v214 = int32(0)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v219 = F_pagecache_read(m, v210, v211+int32(1880), v198, v214, v215, int32(1), v214, v214)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L25
	} else {
		goto L42
	}
L41:
	;
	v206 = int32(137)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v206
	return v206
L42:
	;
	if v219 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8))) = int64(0)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v225 = v223 - int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4))) = v225
	v31 = v225
	goto L8
L44:
	;
	v227 = m.G1
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+int32(368))), 0, 4)))
	goto L46
L46:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
	return v231
L47:
	;
	v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 2))))
	if v244 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v255 = v239 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v255
	v257 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v257 + v239
	v262 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+int32(2))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v237 - int32(4)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v267 = v266 + v244
	v268 = v262 + v267
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	if base.Ui32(v269) < base.Ui32(v268) {
		goto L1
	} else {
		goto L53
	}
L49:
	;
	v248 = v237 - int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v248
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	if base.Ui32(v252) <= base.Ui32(v248) {
		v237 = v248
		v239 = v239 + int64(1)
		goto L47
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	goto L48
L52:
	;
	goto L1
L53:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2128, 4)))
	if base.Ui32(v244) < base.Ui32(v271+int32(12)) {
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 852, 4)))
	if base.Ui32(v262) < base.Ui32(v275) {
		goto L1
	} else {
		goto L55
	}
L55:
	;
	v277 = F__ma_read_block_record2(m, l0, l1, v267, v268)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L25
	} else {
		goto L56
	}
L56:
	;
	if v277 == int32(187) {
		v16 = v255
		goto L2
	} else {
		goto L57
	}
L57:
	;
	v284 = v277
	goto L4
L58:
	;
	return int32(127)
}
func F__ma_set_index_pagecache_callbacks(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
	v5 = int32(1188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(1189)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1190)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(1212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(1213)
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1529, 1))))
	if v22 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(1214)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1215)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1285)
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1356, 4)))
		if v31&int32(2048) != 0 {
			v34 = int32(1286)
		} else {
			v34 = int32(1261)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v34
		v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1543, 1))))
		if v36 == int32(0) {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(1262)
		}
	}
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 956, 1))))
	if v41&int32(1) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(1240)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(1244)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1245)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(1243)
	} else {
	}
	return
}
func F__ma_setup_functions(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v111 int32
	_ = v111
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	v4 = int32(1287)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1272, 4))) = int32(1288)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1264, 4))) = int32(1289)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1260, 4))) = int32(1290)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1256, 4))) = int32(1291)
	v16 = int32(1292)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4))) = v16
	v18 = int32(1293)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1236, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1232, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 4))) = int32(1294)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 4))) = int32(1295)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1480, 4)))
	switch v28 {
	case 0:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = int32(1311)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1280, 4))) = int32(1312)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = int32(1313)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = int32(1314)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1276, 4))) = int32(1315)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4))) = int32(1316)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))) = int32(1317)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4))) = int32(1318)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1268, 4))) = int32(1319)
		v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
		if v93 != 0 {
			v100 = int32(1301)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v100
			v164 = v100
		} else {
			v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1357, 1))))
			if v94&int32(4) != 0 {
				v100 = int32(1301)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v100
				v164 = v100
			} else {
				v97 = int32(1300)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v97
				v164 = v97
			}
		}
	case 1:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4))) = int32(1302)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = int32(1303)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1280, 4))) = int32(1304)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = int32(1305)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = int32(1306)
		v61 = int32(1301)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v61
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v61
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4)))
		if v66 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1268, 4))) = int32(1307)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1276, 4))) = int32(1308)
			v164 = v61
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1276, 4))) = int32(1309)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1268, 4))) = int32(1310)
			v164 = v61
		}
	case 2:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = int32(1296)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = int32(1297)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 4))) = int32(1298)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 4))) = int32(1299)
		v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
		if v38 == int32(0) {
			v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1357, 1))))
			if v42&int32(4) == int32(0) {
				v48 = int32(1300)
			} else {
				v48 = int32(1301)
			}
		} else {
			v48 = int32(1301)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v48
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v48
		v164 = v48
	case 3:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1272, 4))) = int32(1326)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1264, 4))) = int32(1327)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1236, 4))) = int32(1328)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1232, 4))) = int32(1329)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 4))) = int32(1330)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 4))) = int32(1331)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4))) = int32(1332)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4))) = int32(1333)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1260, 4))) = int32(1334)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1256, 4))) = int32(1335)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = int32(1336)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = int32(1337)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1280, 4))) = int32(1338)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = int32(1339)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1276, 4))) = int32(1340)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4))) = int32(1341)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1268, 4))) = int32(1342)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4))) = int32(1343)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))) = int32(1344)
		v159 = int32(1301)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v159
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = int32(0)
		v164 = v159
	case 4:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1280, 4))) = int32(1320)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = int32(1321)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = int32(1322)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1276, 4))) = int32(1323)
		v111 = int32(1324)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4))) = v111
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1268, 4))) = int32(1325)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))) = v111
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4))) = int32(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 8))) = int64(0)
		v164 = int32(0)
	default:
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
		v164 = v29
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1320, 4))) = int32(1210)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4))) = int32(1211)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4))) = v164
	if v28 == int32(2) {
	} else {
		v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1356, 4)))
		if v172&int32(32) != 0 {
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 8))) = int64(0)
		}
	}
	return
}
func F__ma_split_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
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
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var __phi102 int32
	_ = __phi102
	var v103 int32
	_ = v103
	var __phi103 int32
	_ = __phi103
	var v107 int32
	_ = v107
	var __phi107 int32
	_ = __phi107
	var v119 int32
	_ = v119
	var v121 int64
	_ = v121
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v198 int32
	_ = v198
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v282 int32
	_ = v282
	var v289 int64
	_ = v289
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int64
	_ = v382
	var v383 int64
	_ = v383
	var v386 int64
	_ = v386
	var v389 int32
	_ = v389
	var v393 int64
	_ = v393
	var v396 int64
	_ = v396
	var v398 int64
	_ = v398
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v410 int64
	_ = v410
	var v417 int32
	_ = v417
	var v424 int32
	_ = v424
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	v25 = m.G0
	v27 = v25 - int32(2688)
	m.G0 = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v27 + int32(76)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v34 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 2))) = uint16(v34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 4))) = l7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v33
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v40
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v44 = v42 & int32(2)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1380, 4)))
	if l8 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if v240 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L2:
	;
	F__ma_set_fatal_error(m, v48, int32(126))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L12
	} else {
		goto L44
	}
L3:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1380, 4)))
	v51 = v47 + v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2664, 4))) = v51
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 42, 1))))
	if v54&int32(46) != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 1380, 4)))
	v146 = v145 + v45
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v148 = v146 + v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 4))) = v148
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v151 = v150 - v146
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 42, 1))))
	if v152&int32(46) != 0 {
		goto L26
	} else {
		goto L27
	}
L6:
	;
	v74 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 1))) = uint8(v74)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2624, 4))) = v27 + int32(96)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2628, 4))) = v33
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 88, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32, int32, int32, int32) int32)(m, v27+int32(2624), v42, v74, v27+int32(2664))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	if v44 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 50, 2))))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4))) = v57 - v58
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 4))) = int32(0)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 4))) = v64
	v67 = base.I32_div_u_s(v53-v50, v57)
	v71 = v51 + v57*(v67-int32(2))
	if v57 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	base.MemoryCopy(m, l7, v71, v57)
	goto L11
L10:
	;
	goto L11
L11:
	;
	v238 = v71 + v57
	v240 = v71
	goto L1
L12:
	;
	return int32(0)
L13:
	;
	if v86 == int32(0) {
		goto L2
	} else {
		goto L14
	}
L14:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2664, 4)))
	__phi102 = v86
	__phi103 = v51
	__phi107 = v94
	v102 = __phi102
	v103 = __phi103
	v107 = __phi107
	goto L15
L15:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2632, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4))) = v119
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2636, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 8))) = v121
	if v102 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v238 = v107
	v240 = v103
	goto L1
L17:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 4)))
	base.MemoryCopy(m, v123, v27+int32(96), v102)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 88, 4)))
	v133 = m.T0[v132].(func(*base.Module, int32, int32, int32, int32) int32)(m, v27+int32(2624), v42, int32(0), v27+int32(2664))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	if v133 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	F__ma_set_fatal_error(m, v48, int32(126))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L12
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2664, 4)))
	if base.Ui32(v141) < base.Ui32(v53+v47-v50) {
		__phi102 = v133
		__phi103 = v107
		__phi107 = v141
		v102 = __phi102
		v103 = __phi103
		v107 = __phi107
		goto L15
	} else {
		goto L25
	}
L24:
	;
	v238 = v107
	v240 = int32(0)
	goto L1
L25:
	;
	goto L16
L26:
	;
	v172 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 1))) = uint8(v172)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 88, 4)))
	v179 = m.T0[v178].(func(*base.Module, int32, int32, int32, int32) int32)(m, v27+int32(52), v42, v45, v27+int32(96))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L12
	} else {
		goto L32
	}
L27:
	;
	if v44 != 0 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 50, 2))))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 1372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4))) = v155 - v156
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 4))) = int32(0)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 1372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 4))) = v162
	v164 = v155 + v45
	v167 = base.I32_div_u_s(v151, v164<<(uint(int32(1))%32))
	v169 = v148 + v167*v164
	if v164 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	base.MemoryCopy(m, l7, v169, v164)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v238 = v164 + v169
	v240 = v169
	goto L1
L32:
	;
	if v179 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v238 = v143
	v240 = int32(0)
	goto L1
L34:
	;
	goto L35
L35:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 4)))
	v188 = v148 + int32(base.Ui32(v151)>>(uint(int32(1))%32)) - v146
	if base.Ui32(v188) <= base.Ui32(v184) {
		v238 = v184
		v240 = v148
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v198 = v184
	goto L37
L37:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 88, 4)))
	v219 = m.T0[v218].(func(*base.Module, int32, int32, int32, int32) int32)(m, v27+int32(52), v42, v45, v27+int32(96))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L12
	} else {
		goto L39
	}
L38:
	;
	v238 = v224
	v240 = v198
	goto L1
L39:
	;
	if v219 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v238 = v198
	v240 = int32(0)
	goto L1
L41:
	;
	goto L42
L42:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 4)))
	if base.Ui32(v224) < base.Ui32(v188) {
		v198 = v224
		goto L37
	} else {
		goto L43
	}
L43:
	;
	goto L38
L44:
	;
	v238 = v51
	v240 = int32(0)
	goto L1
L45:
	;
	m.G0 = v27 + int32(2688)
	return v464
L46:
	;
	v464 = int32(-1)
	goto L45
L47:
	;
	goto L48
L48:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v259 = v240 - v258
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v259
	v261 = int32(-1)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+v264-int32(1))), 0, 1))) = uint8(v259)
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1380, 4)))
	v275 = int32(base.Ui32(v259) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+v270-int32(2))), 0, 1))) = uint8(v275)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4))) = v238
	if v45 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v289 = F__ma_new(m, l0, int32(6), v27+int32(72))
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L12
	} else {
		goto L52
	}
L50:
	;
	if v45 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1380, 4)))
	base.MemoryCopy(m, v40+v282, v238-v45, v45)
	goto L49
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 8))) = v289
	if v289 == int64(-1) {
		v464 = v261
		goto L45
	} else {
		goto L53
	}
L53:
	;
	v295 = v27 + int32(52)
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 12, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 8, 4)))
	v299 = v297 + v298
	if v299 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	F__ma_kpointer(m, l0, v311+v263+v262, v289)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L12
	} else {
		goto L58
	}
L55:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	base.MemoryCopy(m, v300, v301, v299)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v303
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v305
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v307
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v309
	goto L54
L58:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 88, 4)))
	v321 = m.T0[v320].(func(*base.Module, int32, int32, int32, int32) int32)(m, v27+int32(52), v42, v45, v27+int32(92))
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L12
	} else {
		goto L59
	}
L59:
	;
	if v321 == int32(0) {
		v464 = v261
		goto L45
	} else {
		goto L60
	}
L60:
	;
	v325 = v45 + v46
	v326 = v40 + v325
	v329 = int32(0)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 96, 4)))
	v335 = m.T0[v334].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v27+int32(52), v45, v329, v329, v329, v27+int32(96))
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L12
	} else {
		goto L61
	}
L61:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4)))
	v340 = v337 + v257 - v339
	if v340 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	base.MemoryCopy(m, v335+v326, v339, v340)
	goto L64
L63:
	;
	goto L64
L64:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 100, 4)))
	m.T0[v345].(func(*base.Module, int32, int32, int32))(m, v33, v326, v27+int32(96))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L12
	} else {
		goto L65
	}
L65:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1380, 4)))
	if v348 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	base.MemoryFill(m, v40, int32(0), v348)
	goto L68
L67:
	;
	goto L68
L68:
	;
	v352 = v335 + v325 + v340
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = v352
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4))) = v42
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v355-int32(3))), 0, 1))) = uint8(v42)
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v360-int32(1))), 0, 1))) = uint8(v352)
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1380, 4)))
	v370 = int32(base.Ui32(v352) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v365-int32(2))), 0, 1))) = uint8(v370)
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1380, 4)))
	v374 = v372 - int32(4)
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376+v374)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v374)), 0, 1))) = uint8(v378)
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1543, 1))))
	if v380 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v382 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 1464, 4))))
	v383 = base.I64_div_u_s(v289, v382)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2666, 4))) = uint32(v383)
	v386 = int64(base.Ui64(v383) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2670, 1))) = uint8(v386)
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
	if v389 == int32(2) {
		v398 = int64(0)
		goto L72
	} else {
		goto L73
	}
L70:
	;
	v440 = int32(2)
	goto L71
L71:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1464, 4)))
	v442 = v441 - v352
	if v442 != 0 {
		goto L79
	} else {
		goto L80
	}
L72:
	;
	v399 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2677, 1))) = uint8(v399)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2644, 4))) = int32(14)
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 45, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2676, 1))) = uint8(v403)
	v405 = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2648, 4))) = v40 + v405
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2671, 4))) = uint32(v398)
	v410 = int64(base.Ui64(v398) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2675, 1))) = uint8(v410)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 4))) = v352
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2652, 4))) = v352 - v405
	v417 = v27 + int32(2664)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2640, 4))) = v417
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v433 = F_translog_write_record(m, v27+int32(2680), int32(13), v424, l0, v352+v405, int32(4), v27+int32(2624), v417, v399)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L12
	} else {
		goto L75
	}
L73:
	;
	v393 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 1336, 8)))
	if v393 == int64(-1) {
		v398 = int64(1099511627775)
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v396 = base.I64_div_u_s(v393, v382)
	v398 = v396
	goto L72
L75:
	;
	if v433 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v435 = int32(-1)
	goto L78
L77:
	;
	v435 = int32(2)
	goto L78
L78:
	;
	v440 = v435
	goto L71
L79:
	;
	base.MemoryFill(m, v352+v40, int32(0), v442)
	goto L81
L80:
	;
	goto L81
L81:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 8, 4)))
	v450 = F__ma_write_keypage(m, v27, v448, int32(3))
	mBase = m.M
	v451 = m.ExcPending
	if v451 != 0 {
		goto L12
	} else {
		goto L82
	}
L82:
	;
	if v450 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v452 = int32(-1)
	goto L85
L84:
	;
	v452 = v440
	goto L85
L85:
	;
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1543, 1))))
	if v453 == int32(0) {
		v464 = v452
		goto L45
	} else {
		goto L86
	}
L86:
	;
	v457 = int32(0)
	v461 = F__ma_log_split(m, l2, l3, v259, l4, l5, l6, v457, v457, v457, v457)
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L12
	} else {
		goto L87
	}
L87:
	;
	if v461 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v463 = int32(-1)
	goto L90
L89:
	;
	v463 = v452
	goto L90
L90:
	;
	v464 = v463
	goto L45
}
func F__ma_start_trans(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int64
	_ = v9
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v20, v20__h uint64
	_, _ = v20, v20__h
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1539, 1))))
	if v4 == int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v7
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 72, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 8))) = v9
		base.Simd_p_fx270(m, v3, v7)
	} else {
	}
	return int32(0)
}
func F__ma_store_static_key(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		base.MemoryCopy(m, l1, v5, v4)
	} else {
	}
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4))) = v7
	return
}
func F__ma_thr_find_all_keys(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v68 int64
	_ = v68
	var v70 int64
	_ = v70
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
	var v76 int64
	_ = v76
	var v77 int64
	_ = v77
	var v80 int64
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int64
	_ = v91
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v115 int64
	_ = v115
	var v116 int64
	_ = v116
	var v117 int64
	_ = v117
	var v119 int64
	_ = v119
	var v122 int64
	_ = v122
	var v126 int32
	_ = v126
	var v145 int64
	_ = v145
	var v148 int64
	_ = v148
	var v155 int64
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v164 int64
	_ = v164
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int64
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int64
	_ = v208
	var v212 int64
	_ = v212
	var v215 int64
	_ = v215
	var v218 int64
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v265 int64
	_ = v265
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int64
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int64
	_ = v333
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v359 int64
	_ = v359
	var v374 int32
	_ = v374
	var v397 int32
	_ = v397
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	v20 = m.G0
	v22 = v20 - int32(80)
	m.G0 = v22
	v24 = F_my_thread_init(m)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F_free_root(m, l0+int32(572), int32(0))
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L2
	} else {
		goto L104
	}
L2:
	;
	return int32(0)
L3:
	;
	if v24 != 0 {
		v426 = int32(0)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 101588, 4)))
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 101592, 4)))
	m.T0[v29].(func(*base.Module, int32))(m, v30)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L2
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 160, 4)))
	if v35 != 0 {
		v426 = int32(0)
		goto L1
	} else {
		goto L9
	}
L8:
	;
	goto L7
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 42, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8))) = int64(0)
	v40 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v40
	v44, v44__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(496), v44, v44__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = v40
	v52 = v37 & int32(8)
	if v52 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v53 = int32(1395)
	goto L12
L11:
	;
	v53 = int32(1396)
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1260, 4))) = v53
	if v52 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v57 = int32(1397)
	goto L15
L14:
	;
	v57 = int32(1398)
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1256, 4))) = v57
	if v52 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v61 = int32(1399)
	goto L18
L17:
	;
	v61 = int32(1400)
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4))) = v61
	base.MemoryFill(m, l0+int32(624), int32(0), int32(264))
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 144, 8)))
	v70 = v68 + int64(1)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1204, 4)))
	v74 = base.I64_extend_i32_u(v71 + int32(4))
	v76 = int64(16352)
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8)))
	if v77 <= v76 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v80 = v76
	goto L21
L20:
	;
	v80 = v77
	goto L21
L21:
	;
	v82 = l0 + int32(488)
	v84 = l0 + int32(328)
	v86 = l0 + int32(168)
	v89 = int32(1)
	v91 = v80
	goto L26
L22:
	;
	F_my_free(m, v397)
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L2
	} else {
		goto L100
	}
L23:
	;
	v397 = int32(0)
	goto L22
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22-int32(-64))), 0, 4))) = v71
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 8))) = v68
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v77
	F__ma_check_print_error(m, v109, int32(8431439), v22+int32(48))
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L2
	} else {
		goto L99
	}
L25:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 88, 4)))
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 2811, 1))))
	if v239&int32(16) != 0 {
		goto L66
	} else {
		goto L67
	}
L26:
	;
	if base.Ui64(v70*v74) <= base.Ui64(v91) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(16))), 0, 4))) = v71
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8))) = v68
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v77
	F__ma_check_print_error(m, v222, int32(8431439), v22)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L2
	} else {
		goto L64
	}
L28:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 44, 1))))
	if v183 == int32(4) {
		goto L44
	} else {
		goto L45
	}
L29:
	;
	v161 = v89
	v164 = v70
	goto L28
L30:
	;
	goto L31
L31:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 88, 4)))
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 2808, 8)))
	if v110&int64(274877907008) == int64(274877906944) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v115 = int64(1000)
	v116 = base.I64_div_u_s(v91, v74)
	v117 = base.I64_div_u_s(v68, v116)
	v119 = v117 + int64(1)
	if base.Ui64(v115) <= base.Ui64(v119) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L34
L34:
	;
	v126 = v89
	goto L38
L35:
	;
	v122 = v115
	goto L37
L36:
	;
	v122 = v119
	goto L37
L37:
	;
	v161 = base.I32_wrap_i64(v122)
	v164 = v116
	goto L28
L38:
	;
	v145 = base.I64_extend_i32_u(v126 * int32(40))
	if base.Ui64(v91) < base.Ui64(v145) {
		goto L24
	} else {
		goto L40
	}
L39:
	;
	v161 = v126
	v164 = v148
	goto L28
L40:
	;
	v148 = base.I64_div_u_s(v91-v145, v74)
	if base.Ui64(v148) < base.Ui64(int64(2)) {
		goto L24
	} else {
		goto L41
	}
L41:
	;
	if base.Ui64(v148) < base.Ui64(base.I64_extend_i32_u(v126)) {
		goto L24
	} else {
		goto L42
	}
L42:
	;
	v155 = base.I64_div_u_s(v68, v148-int64(1))
	v158 = base.I32_wrap_i64(v155) + int32(1)
	if v158 != v126 {
		v126 = v158
		goto L38
	} else {
		goto L43
	}
L43:
	;
	goto L39
L44:
	;
	v186 = int64(254)
	goto L46
L45:
	;
	v186 = int64(0)
	goto L46
L46:
	;
	v190 = F_my_malloc(m, base.I32_wrap_i64(v164*v74+v186), int32(0))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L2
	} else {
		goto L47
	}
L47:
	;
	if v190 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v192 = int32(0)
	v195 = int32(2000)
	if base.Ui32(v195) <= base.Ui32(v161) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	v208 = int64(16352)
	v212 = int64(base.Ui64(v91)>>(uint(int64(2))%64)) * int64(3)
	if v91 != v208 {
		goto L57
	} else {
		goto L58
	}
L51:
	;
	v198 = v195
	goto L53
L52:
	;
	v198 = v161
	goto L53
L53:
	;
	v202 = F_init_dynamic_array2(m, v192, v82, int32(40), v192, v161, int32(base.Ui32(v198)>>(uint(int32(1))%32)), int32(0))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L2
	} else {
		goto L54
	}
L54:
	;
	if v202 == int32(0) {
		goto L25
	} else {
		goto L55
	}
L55:
	;
	F_my_free(m, v190)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L2
	} else {
		goto L56
	}
L56:
	;
	goto L50
L57:
	;
	v215 = v208
	goto L59
L58:
	;
	v215 = v212
	goto L59
L59:
	;
	if base.Ui64(v91) < base.Ui64(int64(21804)) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v218 = v215
	goto L62
L61:
	;
	v218 = v212
	goto L62
L62:
	;
	if base.Ui64(int64(16351)) < base.Ui64(v218) {
		v89 = v161
		v91 = v218
		goto L26
	} else {
		goto L63
	}
L63:
	;
	goto L27
L64:
	;
	v231 = m.G1
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(368))), 0, 4)))
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = int32(48)
	goto L23
L66:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4))) = v242 + int32(1)
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8965744, 0, 4)))
	F_my_fprintf(m, v248, int32(8933547), v22+int32(32))
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L2
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v190
	v259 = v190 + base.I32_wrap_i64(v164)<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4))) = v259
	v265 = int64(0)
	goto L70
L69:
	;
	goto L68
L70:
	;
	v281 = base.I32_wrap_i64(v265)
	v284 = v190 + v281<<(uint(int32(2))%32)
	goto L73
L71:
	;
	if int32(0) < v343 {
		v397 = v190
		goto L22
	} else {
		goto L92
	}
L72:
	;
	goto L71
L73:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 160, 4)))
	if v305 != 0 {
		v343 = v305
		goto L72
	} else {
		goto L75
	}
L74:
	;
	v319 = v265 + int64(1)
	if v164 == v319 {
		goto L83
	} else {
		goto L84
	}
L75:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v308 = m.T0[v307].(func(*base.Module, int32, int32) int32)(m, l0, v306)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L2
	} else {
		goto L76
	}
L76:
	;
	if v308 != 0 {
		v343 = v308
		goto L72
	} else {
		goto L77
	}
L77:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1204, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1208, 4)))
	if base.Ui32(v310) < base.Ui32(v311) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	v314 = F_write_key_2(m, l0, v313, v84)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L2
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	goto L74
L81:
	;
	if v314 == int32(0) {
		goto L73
	} else {
		goto L82
	}
L82:
	;
	v397 = v190
	goto L22
L83:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4)))
	v322 = F_alloc_dynamic(m, v82)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L2
	} else {
		goto L86
	}
L84:
	;
	v332 = v310
	v333 = v319
	goto L85
L85:
	;
	v337 = v190 + base.I32_wrap_i64(v333)<<(uint(int32(2))%32)
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337-int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4))) = v340 + v332
	v265 = v333
	goto L70
L86:
	;
	v324 = m.T0[v321].(func(*base.Module, int32, int32, int64, int32, int32) int32)(m, l0, v190, v265, v322, v86)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L2
	} else {
		goto L87
	}
L87:
	;
	if v324 != 0 {
		v397 = v190
		goto L22
	} else {
		goto L88
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4))) = v259
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1204, 4)))
	if v327 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	base.MemoryCopy(m, v259, v328, v327)
	goto L91
L90:
	;
	goto L91
L91:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1204, 4)))
	v332 = v331
	v333 = int64(1)
	goto L85
L92:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	if v346 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4)))
	v348 = F_alloc_dynamic(m, v82)
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L2
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4))) = v281
	v426 = int32(1)
	goto L1
L96:
	;
	v350 = m.T0[v347].(func(*base.Module, int32, int32, int64, int32, int32) int32)(m, l0, v190, v265, v348, v86)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L2
	} else {
		goto L97
	}
L97:
	;
	if v350 != 0 {
		v397 = v190
		goto L22
	} else {
		goto L98
	}
L98:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	v353 = int32(1)
	v359 = base.I64_extend_i32_u(v352-v353)*(v164-int64(1)) + v265
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4))) = uint32(v359)
	v426 = v353
	goto L1
L99:
	;
	goto L23
L100:
	;
	v416 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v416
	F_delete_dynamic(m, v82)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L2
	} else {
		goto L101
	}
L101:
	;
	F_close_cached_file(m, v86)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L2
	} else {
		goto L102
	}
L102:
	;
	F_close_cached_file(m, v84)
	mBase = m.M
	v424 = m.ExcPending
	if v424 != 0 {
		goto L2
	} else {
		goto L103
	}
L103:
	;
	v426 = v416
	goto L1
L104:
	;
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1229, 1))))
	if v449 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v462 != 0 {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 80, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 884, 4)))
	if v454 == int32(0) {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	F_remove_io_thread(m, v453+int32(808))
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L2
	} else {
		goto L108
	}
L108:
	;
	goto L105
L109:
	;
	F_remove_io_thread(m, l0+int32(8))
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L2
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v468 = F___pthread_mutex_lock(m, v467)
	mBase = m.M
	if v426 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	goto L111
L113:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 160, 4))) = int32(1)
	goto L115
L114:
	;
	goto L115
L115:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 164, 4)))
	v477 = v475 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 164, 4))) = v477
	if v477 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v483 = v481 + int32(28)
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4)))
	if v485 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L117:
	;
	goto L118
L118:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v510 = F___pthread_mutex_unlock(m, v509)
	mBase = m.M
	v511 = int32(0)
	v513 = m.G1
	v515 = v513 + int32(368)
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 4))) = v511
	if v516 == v511 {
		goto L130
	} else {
		goto L131
	}
L119:
	;
	goto L118
L120:
	;
	v489 = F___private_cond_signal(m, v483, int32(1))
	mBase = m.M
	goto L119
L121:
	;
	goto L122
L122:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 12, 4)))
	if v490 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v492 = v481 + int32(36)
	goto L126
L124:
	;
	goto L125
L125:
	;
	goto L119
L126:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 4)))
	v499 = base.AtomicRmwCmpxchg32(m, v492, int32(0), v495, v495+int32(1))
	if v495 != v499 {
		goto L126
	} else {
		goto L128
	}
L127:
	;
	F___wasilibc_futex_wake_wasix(m, v492, int32(1))
	mBase = m.M
	goto L125
L128:
	;
	goto L127
L129:
	;
	m.G0 = v22 + int32(80)
	return int32(0)
L130:
	;
	goto L129
L131:
	;
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 144, 1))))
	if v521 == int32(0) {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v526 = F_pthread_mutex_destroy(m, v516+int32(56))
	mBase = m.M
	v529 = F_pthread_cond_destroy(m, v516+int32(4))
	mBase = m.M
	v531 = F___pthread_mutex_lock(m, int32(18968800))
	mBase = m.M
	v532 = int32(18968600)
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968600, 0, 4)))
	v536 = v534 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968600, 0, 4))) = v536
	if v536 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v541 = F_pthread_cond_signal(m, int32(18968856))
	mBase = m.M
	goto L135
L134:
	;
	goto L135
L135:
	;
	v543 = F___pthread_mutex_unlock(m, int32(18968800))
	mBase = m.M
	F___wrap_free(m, v516)
	mBase = m.M
	goto L130
}
func F__ma_transaction_keypos_to_recpos(m *base.Module, l0 int32, l1 int64) int64 {
	return int64(base.Ui64(l1) >> (uint(int64(1)) % 64))
}
func F__ma_trid_from_key(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v22 int32
	_ = v22
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v49 int64
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v68 int32
	_ = v68
	var v74 int64
	_ = v74
	var v77 int64
	_ = v77
	var v78 int64
	_ = v78
	var v80 int64
	_ = v80
	var v81 int64
	_ = v81
	var v89 int64
	_ = v89
	var v93 int64
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int64
	_ = v100
	var v105 int64
	_ = v105
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))))
	if v3&int32(24) == int32(0) {
		return int64(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1372, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v16 = v12 + (v13 + v14)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
		if base.Ui32(v22) <= base.Ui32(int32(242)) {
			v100 = base.I64_extend_i32_u(v22)
		} else {
			v26 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
			v28 = v22 - int32(250)
			if v28 == int32(0) {
				v100 = v26
			} else {
				v32 = v16 + int32(2)
				v34 = v28 & int32(3)
				if v34 != 0 {
					v36 = v32
					v37 = v26
					v38 = v28
					v40 = v34
					for {
						v42 = int32(1)
						v43 = v38 - v42
						v45 = v36 + v42
						v46 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
						v49 = v46 | v37<<(uint(int64(8))%64)
						v51 = v40 - v42
						if v51 != 0 {
							v36 = v45
							v37 = v49
							v38 = v43
							v40 = v51
							continue
						} else {
							break
						}
						break
					}
					v53 = v45
					v54 = v49
					v55 = v43
				} else {
					v53 = v32
					v54 = v26
					v55 = v28
				}
				if base.Ui32((v22+int32(5))&int32(255)) < base.Ui32(int32(3)) {
					v100 = v54
				} else {
					v66 = v53
					v67 = v54
					v68 = v55
					for {
						v74 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(3))), 0, 1))))
						v77 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(1))), 0, 1))))
						v78 = int64(16)
						v80 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
						v81 = int64(8)
						v89 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(2))), 0, 1))))
						v93 = v74 | ((v77|(v67<<(uint(v78)%64)|v80<<(uint(v81)%64)))<<(uint(v78)%64) | v89<<(uint(v81)%64))
						v94 = int32(4)
						v97 = v68 - v94
						if v97 != 0 {
							v66 = v66 + v94
							v67 = v93
							v68 = v97
							continue
						} else {
							break
						}
						break
					}
					v100 = v93
				}
			}
		}
		v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 224, 8)))
		return v105 + int64(base.Ui64(v100)>>(uint(int64(1))%64))
	}
}
func F__ma_update_dynamic_record(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v8 = F__ma_rec_pack(m, l0, v5+int32(24), l3)
	mBase = m.M
	if v8 == int32(0) {
		return int32(1)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
		v16 = F_update_dynamic_record_2(m, l0, l1, v13+int32(24), v8)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			return v16
		}
	}
}
func F__ma_write_dynamic_record(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v6 = F__ma_rec_pack(m, l0, v3+int32(24), l1)
	mBase = m.M
	if v6 == int32(0) {
		return int32(1)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
		v14 = F_write_dynamic_record_2(m, l0, v11+int32(24), v6)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			return v14
		}
	}
}
func F__ma_write_init_default(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 200, 8)))
	if v5 != int64(-1) {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1113, 1))))
		if v8 == int32(0) {
			v13 = v5
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 8)))
			v13 = v12
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 8)))
		v13 = v12
	}
	return v13
}
func F__ma_write_keypage(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1464, 4))))
	switch l1 - int32(2) {
	case 0:
		v24 = int32(0)
		v25 = v13
	default:
		v24 = int32(2)
		v25 = v13
	case 4:
		v24 = int32(3)
		v25 = int32(0)
	}
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1196, 4)))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v30 = base.I64_div_u_s(v29, v18)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1484, 4)))
	v32 = int32(0)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 4)))
	v36 = F_pagecache_write_part(m, v26, v17+int32(1388), v30, l2, v15, v31, l1, v24, v32, v25, int64(0), v32, v35)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		return int32(0)
	} else {
		if l1 == int32(4) {
			v42 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))) = uint8(v42)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(6)
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v49 = F_insert_dynamic(m, v46+int32(512), v13)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				m.G0 = v13 + int32(16)
				return v36
			}
		} else {
			m.G0 = v13 + int32(16)
			return v36
		}
	}
}
func F_ma_crypt_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v61 int64
	_ = v61
	var v65 int64
	_ = v65
	var v69 int64
	_ = v69
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97, v97__h uint64
	_, _ = v97, v97__h
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	v4 = l3
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if base.B2i32(v12 == int32(1))&base.B2i32(v15 == int32(20)) == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v15
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v12
		if l2 != 0 {
			v27 = int32(2112)
		} else {
			v27 = int32(4160)
		}
		F_my_printf_error(m, int32(138), int32(8697842), v27, v10)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			v133 = int32(0)
			m.G0 = v10 + int32(32)
			return v133
		}
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2132, 4)))
		if v33 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4))) = int32(4)
			v133 = l1 + int32(22)
			m.G0 = v10 + int32(32)
			return v133
		} else {
			v36 = F_my_malloc(m, int32(128), int32(32))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 116, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 84, 4))) = int32(1)
				v48 = m.G0
				v50 = v48 - int32(32)
				v52 = v50 + int32(16)
				v53 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8))) = v53
				v56 = v50 + int32(24)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v53
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 8))) = v53
				v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(92))), 0, 8))) = v61
				v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(100))), 0, 8))) = v65
				v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(108))), 0, 8))) = v69
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 4))) = int32(1239)
				v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1356))), 0, 1))))
				if v78&int32(16) != 0 {
					v81 = int32(2)
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752080, 0, 4)))
					v85 = m.T0[v84].(func(*base.Module, int32) int32)(m, v81)
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
						return int32(0)
					} else {
						if v85 != int32(-1) {
							v91 = v81
						} else {
							v91 = int32(1)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = v91
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 124, 1))) = uint8(v4)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 120, 4))) = v93
						v98 = int32(0)
						v97, v97__h = base.Simd_p_fx798(m, l1, v36, v98)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2132, 4))) = v36
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4)))
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752080, 0, 4)))
						v105 = m.T0[v104].(func(*base.Module, int32) int32)(m, v102)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							if v105 != int32(-1) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4))) = int32(4)
								v133 = l1 + int32(22)
								m.G0 = v10 + int32(32)
								return v133
							} else {
								v109 = m.G1
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(368))), 0, 4)))
								v113 = int32(199)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v113
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1164, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v115
								if l2 != 0 {
									v121 = int32(2112)
								} else {
									v121 = int32(4160)
								}
								F_my_printf_error(m, v113, int32(8508296), v121, v10+int32(16))
								mBase = m.M
								v125 = m.ExcPending
								if v125 != 0 {
									return int32(0)
								} else {
									v133 = v98
									m.G0 = v10 + int32(32)
									return v133
								}
							}
						}
					}
				} else {
					v91 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4))) = v91
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 124, 1))) = uint8(v4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 120, 4))) = v93
					v98 = int32(0)
					v97, v97__h = base.Simd_p_fx798(m, l1, v36, v98)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2132, 4))) = v36
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 80, 4)))
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752080, 0, 4)))
					v105 = m.T0[v104].(func(*base.Module, int32) int32)(m, v102)
					mBase = m.M
					v106 = m.ExcPending
					if v106 != 0 {
						return int32(0)
					} else {
						if v105 != int32(-1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4))) = int32(4)
							v133 = l1 + int32(22)
							m.G0 = v10 + int32(32)
							return v133
						} else {
							v109 = m.G1
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(368))), 0, 4)))
							v113 = int32(199)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v113
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1164, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v115
							if l2 != 0 {
								v121 = int32(2112)
							} else {
								v121 = int32(4160)
							}
							F_my_printf_error(m, v113, int32(8508296), v121, v10+int32(16))
							mBase = m.M
							v125 = m.ExcPending
							if v125 != 0 {
								return int32(0)
							} else {
								v133 = v98
								m.G0 = v10 + int32(32)
								return v133
							}
						}
					}
				}
			}
		}
	}
}
