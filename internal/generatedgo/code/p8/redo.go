package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_exec_REDO_LOGREC_CHECKPOINT(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v3, int32(8936578), int32(0))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}
func F_exec_REDO_LOGREC_REDO_FREE_BLOCKS(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int64
	_ = v59
	var v60 int64
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v96 int64
	_ = v96
	var v100 int32
	_ = v100
	var v103 int64
	_ = v103
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v153 int32
	_ = v153
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	v2 = int32(0)
	v12 = F_get_MARIA_HA_from_REDO_record(m, l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v170
L2:
	;
	return int32(0)
L3:
	;
	if v12 == int32(0) {
		v170 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 336, 1))))
	if v19&int32(2) != 0 {
		v170 = v2
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4)))
	if base.Ui32(v26) < base.Ui32(v24) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v39 != 0 {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4))) = v24
	v30 = int32(27394352)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v34 = F_my_realloc(m, v32, v24, int32(80))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L2
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v39 = v38
	goto L6
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4))) = v34
	v39 = v34
	goto L6
L11:
	;
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394424, 0, 8)))
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 336, 4))) = v64 | int32(385)
	v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2, 2))))
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))))
	v71 = v63 + int32(1920)
	v72 = F___pthread_mutex_lock(m, v71)
	mBase = m.M
	if v68 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v43 = l0 + int32(16)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v45 = F_translog_read_record(m, v40, int32(0), v44, v39)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L2
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v51, int32(8661284), int32(0))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L2
	} else {
		goto L17
	}
L15:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v45 == v47 {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	return int32(1)
L18:
	;
	v170 = base.B2i32(v166 != int32(0))
	goto L1
L19:
	;
	v153 = F___pthread_mutex_unlock(m, v71)
	mBase = m.M
	v166 = int32(0)
	goto L18
L20:
	;
	v80 = v62 + int32(4)
	v84 = v68
	goto L21
L21:
	;
	v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 5, 2))))
	v92 = v90 & int32(16383)
	if v92 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v139 = F___pthread_mutex_unlock(m, v71)
	mBase = m.M
	F__ma_mark_file_crashed(m, v63)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L2
	} else {
		goto L37
	}
L23:
	;
	goto L22
L24:
	;
	v93 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))))
	v96 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(4))), 0, 1))))
	v100 = v92
	v103 = v93 | v96<<(uint(int64(32))%64)
	goto L27
L25:
	;
	goto L26
L26:
	;
	v138 = v84 - int32(1)
	if v138 != 0 {
		v80 = v80 + int32(7)
		v84 = v138
		goto L21
	} else {
		goto L36
	}
L27:
	;
	v112 = F__ma_redo_not_needed_for_page(m, v69, v60, v103, int32(0))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L2
	} else {
		goto L29
	}
L28:
	;
	goto L26
L29:
	;
	if v112 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v117 = F__ma_bitmap_reset_full_page_bits(m, v12, v63+int32(1824), v103, int32(1))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L2
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v123 = v100 - int32(1)
	if v123 != 0 {
		v100 = v123
		v103 = v103 + int64(1)
		goto L27
	} else {
		goto L35
	}
L33:
	;
	if v117 != 0 {
		goto L23
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	goto L28
L36:
	;
	goto L19
L37:
	;
	v166 = v117
	goto L18
}
func F_exec_REDO_LOGREC_UNDO_KEY_DELETE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v13 int64
	_ = v13
	var v15 int64
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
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
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394304, 0, 4)))
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))))
	v9 = v5 + v6<<(uint(int32(5))%32)
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8)))
	if v10 == int64(0) {
	} else {
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v13
		v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8)))
		if v15 != int64(0) {
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = v13
		}
	}
	v20 = F_get_MARIA_HA_from_UNDO_record(m, l0)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		if v20 != 0 {
			v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 516, 4)))
			if v28 != 0 {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 512, 4)))
				v34 = v28 << (uint(int32(4)) % 32)
				for {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1196, 4)))
					v39 = v34 + v29
					v40 = int32(16)
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39-v40)), 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39-int32(12))), 0, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
					v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 80, 8)))
					v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39-int32(4))), 0, 1))))
					F_pagecache_unlock_by_link(m, v38, v42, v45, int32(3), v48, v24, v51)
					mBase = m.M
					v54 = v34 - v40
					if v54 != 0 {
						v34 = v54
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 516, 4))) = int32(0)
		} else {
		}
		return int32(0)
	}
}
