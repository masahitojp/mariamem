package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ma_bitmap_create_first(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int64
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2044, 4)))
	v12 = v6 - (v7+int32(15))&int32(-16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4)))
	if v7 != 0 {
		base.MemoryFill(m, v12, int32(0), v7)
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v7-int32(4))), 0, 4))) = int32(-2)
	v24 = F_my_pwrite(m, v14, v12, v7, int64(0), int32(20))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		if v24 != 0 {
			m.G0 = v6
			return int32(1)
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = base.I64_extend_i32_u(v7)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1828, 4)))
			if v33 == int32(0) {
				m.G0 = v6
				return int32(0)
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2044, 4)))
				if v39 != 0 {
					base.MemoryFill(m, v33, int32(0), v39)
				} else {
				}
				v42 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1860, 4))) = v42
				v44 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1832, 8))) = v44
				v46 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1848, 1))) = uint8(v46)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1852, 8))) = v44
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2036, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2032, 4))) = v50
				m.G0 = v6
				return v42
			}
		}
	}
}
func F__ma_bitmap_flush_all(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v43 int32
	_ = v43
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	v8 = l0 + int32(1920)
	v9 = F___pthread_mutex_lock(m, v8)
	mBase = m.M
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1848, 1))))
	if v10 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1535, 1))))
	if v15 != 0 {
		v28 = v10
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1849, 1))))
	if v11 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = F___pthread_mutex_unlock(m, v8)
	mBase = m.M
	return int32(0)
L4:
	;
	if v28&int32(255) != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	if v16&int32(1) == int32(0) {
		v28 = v10
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v21 = F___pthread_mutex_unlock(m, v8)
	mBase = m.M
	v22 = F__ma_mark_file_changed_now(m, l0)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	v26 = F___pthread_mutex_lock(m, v8)
	mBase = m.M
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1848, 1))))
	v28 = v27
	goto L4
L9:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1864, 4)))
	v36 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1864, 4))) = v35 + v36
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1876, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1876, 4))) = v39 + v36
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1872, 4)))
	if v43 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1849, 1))))
	if v31 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v32 = F___pthread_mutex_unlock(m, v8)
	mBase = m.M
	return int32(0)
L12:
	;
	goto L15
L13:
	;
	v60 = v28
	v62 = v39
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1876, 4))) = v62
	if v60&int32(255) != 0 {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v53 = F___pthread_cond_timedwait(m, l0+int32(1948), v8, int32(0))
	mBase = m.M
	goto L17
L16:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1876, 4)))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1848, 1))))
	v60 = v58
	v62 = v55 - int32(1)
	goto L14
L17:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1872, 4)))
	if v54 != 0 {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v69 = int32(256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1848, 2))) = uint16(v69)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1196, 4)))
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1832, 8)))
	v75 = int32(0)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1828, 4)))
	v77 = int32(1)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 72, 4)))
	v85 = F_pagecache_write_part(m, v71, l0+int32(1880), v74, v75, v76, v77, v75, v77, v75, v75, int64(0), v75, v84)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L7
	} else {
		goto L22
	}
L20:
	;
	v88 = int32(0)
	goto L21
L21:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1916, 4)))
	v96 = F_flush_pagecache_blocks_with_filter(m, v89, l0+int32(1880), int32(0), int32(1220), l0+int32(2048))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L7
	} else {
		goto L23
	}
L22:
	;
	v88 = v85
	goto L21
L23:
	;
	v98 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1849, 1))) = uint8(v98)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1864, 4)))
	v101 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1864, 4))) = v100 - v101
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1868, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1876, 4)))
	v106 = F___pthread_mutex_unlock(m, v8)
	mBase = m.M
	if v96&int32(3) != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v110 = v101
	goto L26
L25:
	;
	v110 = v88
	goto L26
L26:
	;
	if v104|v105 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v113 = l0 + int32(1948)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	if v115 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	goto L29
L29:
	;
	return v110
L30:
	;
	goto L29
L31:
	;
	v119 = F___private_cond_signal(m, v113, int32(-1))
	mBase = m.M
	goto L30
L32:
	;
	goto L33
L33:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 12, 4)))
	if v120 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v122 = l0 + int32(1956)
	goto L37
L35:
	;
	goto L36
L36:
	;
	goto L30
L37:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v129 = base.AtomicRmwCmpxchg32(m, v122, int32(0), v125, v125+int32(1))
	if v125 != v129 {
		goto L37
	} else {
		goto L39
	}
L38:
	;
	F___wasilibc_futex_wake_wasix(m, v122, int32(2147483647))
	mBase = m.M
	goto L36
L39:
	;
	goto L38
}
func F__ma_bitmap_reset_cache(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int64
	_ = v13
	var v16 int32
	_ = v16
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1828, 4)))
	if v4 != 0 {
		v5 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1848, 1))) = uint8(v5)
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2036, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2032, 4))) = v7
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1860, 4))) = v7
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1852, 4))) = v7
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1856, 4))) = v7
		v13 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2048, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1832, 8))) = int64(0) - v13
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
		if v16 != 0 {
			base.MemoryFill(m, v4, int32(255), v16)
		} else {
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8))) = int64(0)
	} else {
	}
	return
}
func F__ma_ck_write(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	if v4 == int32(0) {
		v29 = F__ma_ck_write_btree(m, l0, l1)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			return v29
		}
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 45, 1))))
		v11 = v4 + v8*int32(340)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		if v12 == int32(0) {
			v29 = F__ma_ck_write_btree(m, l0, l1)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				return v29
			}
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4))) = v15
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 284, 4)))
			v21 = F_tree_insert(m, v11, v17, v15+v18, v20)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				return base.B2i32(v21 == int32(0))
			}
		}
	}
}
func F__ma_delete_dynamic_record(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v5 = F_delete_dynamic_record_2(m, l0, v3, int32(0))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ma_dynmap_file(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	if base.Ui64(l1) <= base.Ui64(int64(4294967288)) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1436, 4)))
		if v13 == int32(67108864) {
			v16 = int32(1)
		} else {
			v16 = int32(3)
		}
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
		v19 = F___wrap_mmap(m, base.I32_wrap_i64(l1)+int32(7), v16, int32(16385), v18)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1188, 4))) = v19
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1188, 4)))
			if v26 == int32(-1) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1188, 4))) = int32(0)
				return int32(1)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1808, 8))) = l1
				v37 = int32(0)
				return v37
			}
		}
	} else {
		v37 = int32(1)
		return v37
	}
}
func F__ma_ft_add(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	v9 = m.G0
	v11 = v9 - int32(352)
	m.G0 = v11
	v14 = l0 + int32(552)
	v16 = F_maria_ftparser_call_initializer(m, l0, l1, int32(0))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			v21 = v11 + int32(12)
			v22 = int32(0)
			base.MemoryFill(m, v21, v22, int32(340))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v22
			v29 = F__ma_ft_parse(m, v21, l0, l1, l3, v16, v14)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				if v29 == int32(0) {
					v37 = F_maria_ft_linearize(m, v11+int32(12), v14)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						if v37 == int32(0) {
							v44 = int32(-1)
							F_free_root(m, v14, int32(2))
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								m.G0 = v11 + int32(352)
								return v44
							}
						} else {
							v41 = F__ma_ft_store(m, l0, l1, l2, v37, l4)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								v44 = v41
								F_free_root(m, v14, int32(2))
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return int32(0)
								} else {
									m.G0 = v11 + int32(352)
									return v44
								}
							}
						}
					}
				} else {
					v44 = int32(-1)
					F_free_root(m, v14, int32(2))
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						m.G0 = v11 + int32(352)
						return v44
					}
				}
			}
		} else {
			v44 = int32(-1)
			F_free_root(m, v14, int32(2))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				m.G0 = v11 + int32(352)
				return v44
			}
		}
	}
}
func F__ma_get_pack_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163, v163__h uint64
	_, _ = v163, v163__h
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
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
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v381 int32
	_ = v381
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 1))))
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = v18
	v25 = v15
	v26 = v16
	goto L4
L2:
	;
	v399 = v18
	v400 = v15
	v401 = v16
	v409 = v15
	goto L3
L3:
	;
	v410 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v410
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v400 - v409
	v414 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 16, 2))))
	if l1&int32(2) == v410 {
		v437 = v414
		goto L107
	} else {
		goto L108
	}
L4:
	;
	v35 = v24 + int32(14)
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 2))))
	if v36&int32(2) != 0 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v399 = v390
	v400 = v381
	v401 = v388
	v409 = v394
	goto L3
L6:
	;
	v390 = v24 + int32(24)
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(44))), 0, 1))))
	if v393 != 0 {
		v24 = v390
		v25 = v381
		v26 = v388
		goto L4
	} else {
		goto L106
	}
L7:
	;
	if v370 != 0 {
		goto L103
	} else {
		goto L104
	}
L8:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v40 = base.I32_extend8_s(v39)
	v42 = v24 + int32(16)
	v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))))
	if base.Ui32(int32(127)) <= base.Ui32(v43) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	goto L10
L10:
	;
	if v36&int32(16) == int32(0) {
		goto L93
	} else {
		goto L94
	}
L11:
	;
	if v40 < int32(0) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
	v58 = v46 | v39<<(uint(int32(8))%32)&int32(32512)
	v59 = v26 + int32(2)
	goto L11
L13:
	;
	goto L14
L14:
	;
	v58 = v40 & int32(127)
	v59 = v26 + int32(1)
	goto L11
L15:
	;
	if base.Ui32(v43) < base.Ui32(v58) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	if v36&int32(16) != 0 {
		goto L79
	} else {
		goto L80
	}
L18:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	F__ma_set_fatal_error_with_share(m, v63, int32(126))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	if v58 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	return int32(0)
L22:
	;
	return int32(0)
L23:
	;
	if v36&int32(16) != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v106 = v25 + int32(base.Ui32(v36)>>(uint(int32(4))%32))&int32(1)
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	if v107 != int32(255) {
		goto L36
	} else {
		goto L37
	}
L26:
	;
	v75 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v75)
	v79 = v25 + v75
	goto L28
L27:
	;
	v79 = v25
	goto L28
L28:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	if v80 != int32(255) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v90 = v80
	v91 = int32(1)
	goto L31
L30:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 2, 1))))
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1, 1))))
	v90 = v84 | v85<<(uint(int32(8))%32)
	v91 = int32(3)
	goto L31
L31:
	;
	v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))))
	if base.Ui32(v90) <= base.Ui32(v92) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v381 = v79 + v91 + v90
	v388 = v59
	goto L6
L33:
	;
	goto L34
L34:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	F__ma_set_fatal_error_with_share(m, v96, int32(126))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L21
	} else {
		goto L35
	}
L35:
	;
	return int32(0)
L36:
	;
	v117 = v107
	v118 = int32(1)
	goto L38
L37:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 2, 1))))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 1))))
	v117 = v111 | v112<<(uint(int32(8))%32)
	v118 = int32(3)
	goto L38
L38:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
	v120 = v58 + v117
	if base.Ui32(int32(255)) <= base.Ui32(v120) {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	v292 = v59 + v118
	if v117 != 0 {
		goto L76
	} else {
		goto L77
	}
L40:
	;
	v290 = v287 + v106 + v58
	goto L39
L41:
	;
	v278 = int32(8)
	v284 = v120<<(uint(v278)%32) | int32(base.Ui32(v120&int32(65280))>>(uint(v278)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 2))) = uint16(v284)
	v287 = int32(3)
	goto L40
L42:
	;
	v123 = int32(255)
	if v119&v123 == v123 {
		goto L41
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v265 = int32(255)
	if v119&v265 == v265 {
		goto L70
	} else {
		goto L71
	}
L45:
	;
	v127 = v58 + v106
	v129 = v127 + int32(3)
	v131 = v127 + int32(1)
	if v58 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))) = uint8(v120)
	v260 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v260)
	v263 = int32(base.Ui32(v120) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 1))) = uint8(v263)
	v290 = v129
	goto L39
L47:
	;
	goto L46
L48:
	;
	if base.Ui32(v58) < base.Ui32(int32(16)) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v184 = v178 & int32(3)
	if v184 != 0 {
		goto L60
	} else {
		goto L61
	}
L50:
	;
	v173 = v129
	v174 = v131
	v178 = v58
	goto L49
L51:
	;
	goto L52
L52:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v129-v131) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v173 = v129
	v174 = v131
	v178 = v58
	goto L49
L54:
	;
	goto L55
L55:
	;
	v144 = int32(16)
	v151 = v58 & int32(-16)
	v157 = v131 - v144
	v158 = v129 - v144
	v161 = v151
	goto L56
L56:
	;
	v162 = int32(0)
	base.Simd_p_fx0(m, v157, v158)
	v166 = int32(16)
	v171 = v161 - v166
	if v171 != 0 {
		v157 = v157 - v166
		v158 = v158 - v166
		v161 = v171
		goto L56
	} else {
		goto L58
	}
L57:
	;
	if v58 == v151 {
		goto L47
	} else {
		goto L59
	}
L58:
	;
	goto L57
L59:
	;
	v173 = v129 - v151
	v174 = v131 - v151
	v178 = v58 & int32(15)
	goto L49
L60:
	;
	v187 = v173
	v188 = v174
	v190 = v184
	goto L63
L61:
	;
	v203 = v173
	v204 = v174
	v208 = v178
	goto L62
L62:
	;
	if base.Ui32(v178-int32(1)) < base.Ui32(int32(3)) {
		goto L47
	} else {
		goto L66
	}
L63:
	;
	v195 = int32(1)
	v196 = v187 - v195
	v198 = v188 - v195
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))) = uint8(v199)
	v202 = v190 - v195
	if v202 != 0 {
		v187 = v196
		v188 = v198
		v190 = v202
		goto L63
	} else {
		goto L65
	}
L64:
	;
	v203 = v196
	v204 = v198
	v208 = v178 & int32(-4)
	goto L62
L65:
	;
	goto L64
L66:
	;
	v213 = int32(4)
	v220 = v203 - v213
	v221 = v204 - v213
	v222 = v208
	goto L67
L67:
	;
	v225 = int32(3)
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+v225)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+v225)), 0, 1))) = uint8(v229)
	v231 = int32(2)
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+v231)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+v231)), 0, 1))) = uint8(v235)
	v237 = int32(1)
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+v237)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+v237)), 0, 1))) = uint8(v241)
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))) = uint8(v243)
	v245 = int32(4)
	v250 = v222 - v245
	if v250 != 0 {
		v220 = v220 - v245
		v221 = v221 - v245
		v222 = v250
		goto L67
	} else {
		goto L69
	}
L68:
	;
	goto L47
L69:
	;
	goto L68
L70:
	;
	v270 = v106 + int32(1)
	if v58 != 0 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L72
L72:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v120)
	v287 = int32(1)
	goto L40
L73:
	;
	base.MemoryCopy(m, v270, v106+int32(3), v58)
	goto L75
L74:
	;
	goto L75
L75:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v120)
	v290 = v58 + v270
	goto L39
L76:
	;
	base.MemoryCopy(m, v290, v292, v117)
	goto L78
L77:
	;
	goto L78
L78:
	;
	v381 = v117 + v290
	v388 = v292 + v117
	goto L6
L79:
	;
	if v58 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	v311 = v58
	v312 = v25
	v313 = v43
	goto L81
L81:
	;
	if base.Ui32(v313) < base.Ui32(v311) {
		goto L85
	} else {
		goto L86
	}
L82:
	;
	v300 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v300)
	v381 = v25 + int32(1)
	v388 = v59
	goto L6
L83:
	;
	goto L84
L84:
	;
	v304 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v304)
	v308 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))))
	v311 = v58 - v304
	v312 = v25 + v304
	v313 = v308
	goto L81
L85:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	F__ma_set_fatal_error_with_share(m, v315, int32(126))
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L21
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	if base.Ui32(v311) <= base.Ui32(int32(254)) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	return int32(0)
L89:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 1))) = uint8(v311)
	v370 = v311
	v371 = v312 + int32(1)
	v372 = v59
	goto L7
L90:
	;
	goto L91
L91:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 2, 1))) = uint8(v311)
	v327 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 1))) = uint8(v327)
	v330 = int32(base.Ui32(v311) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 1, 1))) = uint8(v330)
	v370 = v311
	v371 = v312 + int32(3)
	v372 = v59
	goto L7
L92:
	;
	if v349&int32(41) != 0 {
		goto L97
	} else {
		goto L98
	}
L93:
	;
	v347 = v25
	v348 = v26
	v349 = v36
	goto L92
L94:
	;
	goto L95
L95:
	;
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v338)
	v340 = int32(1)
	v341 = v25 + v340
	v343 = v26 + v340
	if v338 == int32(0) {
		v381 = v341
		v388 = v343
		goto L6
	} else {
		goto L96
	}
L96:
	;
	v346 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 2))))
	v347 = v341
	v348 = v343
	v349 = v346
	goto L92
L97:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))))
	if v352 != int32(255) {
		goto L100
	} else {
		goto L101
	}
L98:
	;
	goto L99
L99:
	;
	v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(16))), 0, 2))))
	v370 = v369
	v371 = v347
	v372 = v348
	goto L7
L100:
	;
	v362 = v352
	v363 = int32(1)
	goto L102
L101:
	;
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 2, 1))))
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 1, 1))))
	v362 = v356 | v357<<(uint(int32(8))%32)
	v363 = int32(3)
	goto L102
L102:
	;
	v370 = v363 + v348 + (v362 - v348)
	v371 = v347
	v372 = v348
	goto L7
L103:
	;
	base.MemoryCopy(m, v371, v372, v370)
	goto L105
L104:
	;
	goto L105
L105:
	;
	v381 = v370 + v371
	v388 = v370 + v372
	goto L6
L106:
	;
	goto L5
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v437
	v440 = l2 + v437
	if v440 != 0 {
		goto L113
	} else {
		goto L114
	}
L108:
	;
	v419 = v414 + v401
	v420 = int32(1)
	v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419-v420)), 0, 1))))
	if v422&v420 == int32(0) {
		v437 = v414
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1048576)
	if base.Ui32(v427) < base.Ui32(int32(243)) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v435 = int32(1)
	goto L112
L111:
	;
	v435 = v427 - int32(248)
	goto L112
L112:
	;
	v437 = v435 + v414
	goto L107
L113:
	;
	base.MemoryCopy(m, v400, v401, v440)
	goto L115
L114:
	;
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v440 + v401
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	return v444 + v445
}
func F__ma_once_end_block_record(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	v4 = F__ma_bitmap_flush(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1920))), 0, 4)))
		v17 = l0 + int32(1948)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		if v20 == int32(0) {
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
			if v23 == int32(0) {
			} else {
				v27 = l0 + int32(1960)
				for {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
					v35 = base.AtomicRmwCmpxchg32(m, v27, int32(0), v31, v31|int32(-2147483648))
					if v31 != v35 {
						continue
					} else {
						break
					}
					break
				}
				v38 = l0 + int32(1956)
				for {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					v46 = base.AtomicRmwCmpxchg32(m, v38, int32(0), v42, v42+int32(1))
					if v42 != v46 {
						continue
					} else {
						break
					}
					break
				}
				v48 = int32(2147483647)
				F___wasilibc_futex_wake_wasix(m, v38, v48)
				mBase = m.M
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				if v50&v48 == int32(0) {
				} else {
					v56 = v50
					for {
						F___wait(m, v27, int32(0), v56)
						mBase = m.M
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
						if v60&int32(2147483647) != 0 {
							v56 = v60
							continue
						} else {
							break
						}
						break
					}
				}
			}
		}
		F_delete_dynamic(m, l0+int32(2052))
		mBase = m.M
		v70 = m.ExcPending
		if v70 != 0 {
			return int32(0)
		} else {
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1828, 4)))
			F_my_free(m, v71)
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				return int32(0)
			} else {
				v74 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1849, 1))) = uint8(v74)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1828, 4))) = v74
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4)))
				if v74 <= v78 {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1196, 4)))
					if v81 != 0 {
						v82 = int32(1)
						v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1546, 1))))
						if v87 != 0 {
							v88 = int32(2)
						} else {
							v88 = v82
						}
						v89 = int32(0)
						v91 = F_flush_pagecache_blocks_with_filter(m, v81, l0+int32(1880), v88, v89, v89)
						mBase = m.M
						v92 = m.ExcPending
						if v92 != 0 {
							return int32(0)
						} else {
							if v91 != 0 {
								v93 = v82
							} else {
								v93 = v4
							}
							v94 = v93
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
							if v95 == int32(0) {
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4)))
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1543, 1))))
								if v99 != 0 {
									v102 = F_my_sync(m, v98, int32(16))
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										return int32(0)
									} else {
										if v102 != 0 {
											v104 = int32(1)
										} else {
											v104 = v94
										}
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4)))
										v106 = v104
										v107 = v105
										v110 = F_my_close(m, v107, int32(16))
										mBase = m.M
										v111 = m.ExcPending
										if v111 != 0 {
											return int32(0)
										} else {
											if v110 != 0 {
												v112 = int32(1)
											} else {
												v112 = v106
											}
											v113 = v112
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4))) = int32(-1)
											v117 = v113
											v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
											if v119 != 0 {
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395592, 0, 4)))
												v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
												v126 = int32(0)
												atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v121+v122<<(uint(int32(2))%32), int32(0), 4))), uint32(v126))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 8))) = int64(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))) = uint16(v126)
											} else {
											}
											return v117
										}
									}
								} else {
									v106 = v94
									v107 = v98
									v110 = F_my_close(m, v107, int32(16))
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return int32(0)
									} else {
										if v110 != 0 {
											v112 = int32(1)
										} else {
											v112 = v106
										}
										v113 = v112
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4))) = int32(-1)
										v117 = v113
										v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
										if v119 != 0 {
											v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395592, 0, 4)))
											v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
											v126 = int32(0)
											atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v121+v122<<(uint(int32(2))%32), int32(0), 4))), uint32(v126))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 8))) = int64(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))) = uint16(v126)
										} else {
										}
										return v117
									}
								}
							} else {
								v113 = v94
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4))) = int32(-1)
								v117 = v113
								v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
								if v119 != 0 {
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395592, 0, 4)))
									v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
									v126 = int32(0)
									atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v121+v122<<(uint(int32(2))%32), int32(0), 4))), uint32(v126))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 8))) = int64(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))) = uint16(v126)
								} else {
								}
								return v117
							}
						}
					} else {
						v94 = v4
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
						if v95 == int32(0) {
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4)))
							v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1543, 1))))
							if v99 != 0 {
								v102 = F_my_sync(m, v98, int32(16))
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									if v102 != 0 {
										v104 = int32(1)
									} else {
										v104 = v94
									}
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4)))
									v106 = v104
									v107 = v105
									v110 = F_my_close(m, v107, int32(16))
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return int32(0)
									} else {
										if v110 != 0 {
											v112 = int32(1)
										} else {
											v112 = v106
										}
										v113 = v112
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4))) = int32(-1)
										v117 = v113
										v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
										if v119 != 0 {
											v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395592, 0, 4)))
											v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
											v126 = int32(0)
											atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v121+v122<<(uint(int32(2))%32), int32(0), 4))), uint32(v126))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 8))) = int64(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))) = uint16(v126)
										} else {
										}
										return v117
									}
								}
							} else {
								v106 = v94
								v107 = v98
								v110 = F_my_close(m, v107, int32(16))
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return int32(0)
								} else {
									if v110 != 0 {
										v112 = int32(1)
									} else {
										v112 = v106
									}
									v113 = v112
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4))) = int32(-1)
									v117 = v113
									v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
									if v119 != 0 {
										v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395592, 0, 4)))
										v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
										v126 = int32(0)
										atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v121+v122<<(uint(int32(2))%32), int32(0), 4))), uint32(v126))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 8))) = int64(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))) = uint16(v126)
									} else {
									}
									return v117
								}
							}
						} else {
							v113 = v94
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4))) = int32(-1)
							v117 = v113
							v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
							if v119 != 0 {
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395592, 0, 4)))
								v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
								v126 = int32(0)
								atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v121+v122<<(uint(int32(2))%32), int32(0), 4))), uint32(v126))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 8))) = int64(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))) = uint16(v126)
							} else {
							}
							return v117
						}
					}
				} else {
					v117 = v4
					v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
					if v119 != 0 {
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395592, 0, 4)))
						v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
						v126 = int32(0)
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v121+v122<<(uint(int32(2))%32), int32(0), 4))), uint32(v126))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 8))) = int64(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))) = uint16(v126)
					} else {
					}
					return v117
				}
			}
		}
	}
}
func F__ma_open_datafile(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1164, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4)))
	if v5&int32(16777216) != 0 {
		v13 = int32(528)
	} else {
		v13 = int32(16)
	}
	v15 = F_my_open(m, v4, v5|int32(1073741824), v8|v13)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1888, 4))) = v15
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v15
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1196, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1916, 4))) = v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v21
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
		return int32(base.Ui32(v24) >> (uint(int32(31)) % 32))
	}
}
func F__ma_pack_rec_unpack(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 912, 4)))
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v9 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v16 = l2
	v17 = l3
	v18 = l4
	goto L3
L3:
	;
	v20 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v17 + v18
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 860, 4)))
	if v28 != 0 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	base.MemoryCopy(m, l2, l3, v9)
	goto L6
L5:
	;
	goto L6
L6:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 912, 4)))
	v16 = l2 + v12
	v17 = l3 + v12
	v18 = l4 - v12
	goto L3
L7:
	;
	return v89
L8:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v76 & int32(-3)
	v80 = int32(127)
	F__ma_set_fatal_error(m, l0, v80)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L14
	} else {
		goto L19
	}
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1132, 4)))
	v35 = v16
	v36 = v29
	goto L12
L10:
	;
	goto L11
L11:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v62 == v63-int32(base.Ui32(v64)>>(uint(int32(3))%32)) {
		v89 = v20
		goto L7
	} else {
		goto L18
	}
L12:
	;
	v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(8))), 0, 2))))
	v43 = v35 + v42
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(20))), 0, 4)))
	m.T0[v46].(func(*base.Module, int32, int32, int32, int32))(m, v36, l1, v35, v43)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v54 != 0 {
		goto L8
	} else {
		goto L17
	}
L14:
	;
	return int32(0)
L15:
	;
	v52 = v36 + int32(40)
	if base.Ui32(v52) < base.Ui32(v29+v28*int32(40)) {
		v35 = v43
		v36 = v52
		goto L12
	} else {
		goto L16
	}
L16:
	;
	goto L13
L17:
	;
	goto L11
L18:
	;
	goto L8
L19:
	;
	v89 = v80
	goto L7
}
func F__ma_print_error(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1036, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1036, 4))) = v9 + int32(1)
	if v9 != 0 {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395707, 0, 1))))
		if v14 != 0 {
			m.G0 = v7 + int32(16)
			return
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1176, 4)))
			if v18 != 0 {
				v19 = int32(1172)
			} else {
				v19 = int32(1156)
			}
			v20 = v15 + v19
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
			if base.Ui32(int32(65)) <= base.Ui32(v22) {
				v34 = v21
				v35 = v21 - int32(1)
				for {
					v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
					if v37 != int32(47) {
					} else {
						v43 = v34
						v34 = v34 + int32(1)
						v35 = v43
						continue
					}
					if v37 != 0 {
						v43 = v35
						v34 = v34 + int32(1)
						v35 = v43
						continue
					} else {
						break
					}
					break
				}
				v42 = v35 - v21 + int32(1)
				if base.Ui32(int32(64)) < base.Ui32(v22-v42) {
					v50 = v21 + v22 + int32(-64)
				} else {
					v50 = v21 + v42
				}
				v52 = v50
			} else {
				v52 = v21
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v52
			v54 = int32(126)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v54
			F_my_printf_error(m, v54, int32(8905763), int32(0), v7)
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return
			} else {
				m.G0 = v7 + int32(16)
				return
			}
		}
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1176, 4)))
		if v18 != 0 {
			v19 = int32(1172)
		} else {
			v19 = int32(1156)
		}
		v20 = v15 + v19
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
		if base.Ui32(int32(65)) <= base.Ui32(v22) {
			v34 = v21
			v35 = v21 - int32(1)
			for {
				v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
				if v37 != int32(47) {
				} else {
					v43 = v34
					v34 = v34 + int32(1)
					v35 = v43
					continue
				}
				if v37 != 0 {
					v43 = v35
					v34 = v34 + int32(1)
					v35 = v43
					continue
				} else {
					break
				}
				break
			}
			v42 = v35 - v21 + int32(1)
			if base.Ui32(int32(64)) < base.Ui32(v22-v42) {
				v50 = v21 + v22 + int32(-64)
			} else {
				v50 = v21 + v42
			}
			v52 = v50
		} else {
			v52 = v21
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v52
		v54 = int32(126)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v54
		F_my_printf_error(m, v54, int32(8905763), int32(0), v7)
		mBase = m.M
		v60 = m.ExcPending
		if v60 != 0 {
			return
		} else {
			m.G0 = v7 + int32(16)
			return
		}
	}
}
func F__ma_read_block_record2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v21 int32
	_ = v21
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
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int64
	_ = v45
	var v48 int64
	_ = v48
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int64
	_ = v122
	var v125 int64
	_ = v125
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v271 int32
	_ = v271
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v610 int32
	_ = v610
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v672 int32
	_ = v672
	var v679 int32
	_ = v679
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v741 int32
	_ = v741
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v774 int32
	_ = v774
	v5 = int32(0)
	v21 = m.G0
	v23 = v21 + int32(-64)
	m.G0 = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4))) = l3
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 912, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 908, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1376, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = l3 - l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v5
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30&int32(15))), 19001472, 1))))
	v40 = int32(1)
	v41 = v39 - v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = v41
	if v30&v40 != 0 {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	m.G0 = v23 - int32(-64)
	return v774
L2:
	;
	v766 = int32(127)
	F__ma_set_fatal_error(m, l0, v766)
	mBase = m.M
	v769 = m.ExcPending
	if v769 != 0 {
		goto L10
	} else {
		goto L202
	}
L3:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1132, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 860, 4)))
	v357 = v353 + v354*int32(40)
	if base.Ui32(v298) < base.Ui32(v357) {
		goto L92
	} else {
		goto L93
	}
L4:
	;
	v347 = m.G1
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+int32(368))), 0, 4)))
	goto L91
L5:
	;
	v341 = m.G1
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341+int32(368))), 0, 4)))
	goto L90
L6:
	;
	v45 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 4))))
	v48 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(5))), 0, 2))))
	v51 = v45 | v48<<(uint(int64(32))%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v51
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v53 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L7:
	;
	v63 = v41
	goto L8
L8:
	;
	v66 = l2 + v63
	if v30&int32(8) != 0 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v56 = F_trnman_can_read_from(m, v53, v51)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v56 == int32(0) {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v63 = v62
	goto L8
L13:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	v71 = v28 + v69
	goto L15
L14:
	;
	v71 = v28
	goto L15
L15:
	;
	v73 = v29 | int32(16)
	if base.I32_extend8_s(v30) < int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v164 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 1))) = uint8(v164)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 872, 4)))
	if v166 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L17:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(1))), 0, 1))))
	if v78 != int32(255) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v147 = int32(1)
	v149 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v149
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = v149
	v159 = v66 + v147
	v163 = v149
	goto L16
L20:
	;
	v94 = v78
	v95 = v66 + int32(2)
	goto L22
L21:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(3))), 0, 1))))
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(2))), 0, 1))))
	v94 = v85 | v88<<(uint(int32(8))%32)
	v95 = v66 + int32(4)
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v94
	v98 = v94 * int32(7)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if base.Ui32(v99) < base.Ui32(v98) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v142 = m.G1
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(368))), 0, 4)))
	goto L32
L24:
	;
	v105 = F__ma_alloc_buffer(m, l0+int32(108), l0+int32(192), v98, v73)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L10
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 3, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 3, 4))) = v108
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4))) = v94
	v114 = v95 + int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4))) = v114
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v116
	v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 5, 2))))
	v120 = v118 & int32(32768)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 4))) = v120
	v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))))
	v125 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+int32(4))), 0, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 8))) = v122 | v125<<(uint(int64(32))%64)
	v131 = v118 & int32(49151)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v120 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	if v105 != 0 {
		goto L23
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4))) = v131 & int32(16383)
	v137 = int32(1)
	goto L31
L30:
	;
	v137 = v131
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = v137
	v159 = v114
	v163 = v94
	goto L16
L32:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v774 = v146
	goto L1
L33:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1288, 4)))
	if v189 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L34:
	;
	v187 = v159
	v188 = int32(0)
	goto L33
L35:
	;
	goto L36
L36:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	if v170 != int32(255) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v182 = v170
	v183 = v159 + int32(1)
	goto L39
L38:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 2, 1))))
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 1, 1))))
	v182 = v175 | v176<<(uint(int32(8))%32)
	v183 = v159 + int32(3)
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v182
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 872, 4)))
	if base.Ui32(v185) < base.Ui32(v182) {
		goto L2
	} else {
		goto L40
	}
L40:
	;
	v187 = v183
	v188 = v182
	goto L33
L41:
	;
	if v71 != 0 {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	v197 = v187
	goto L41
L43:
	;
	goto L44
L44:
	;
	v193 = v187 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4))) = v193
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v195
	v197 = v193
	goto L41
L45:
	;
	base.MemoryCopy(m, l1, v197, v71)
	goto L47
L46:
	;
	goto L47
L47:
	;
	if v71 == v27 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v207 = v197 + v27
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 904, 4)))
	if v208 != 0 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	v200 = v27 - v71
	if v200 == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	base.MemoryFill(m, l1+v71, int32(0), v200)
	goto L48
L51:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	base.MemoryCopy(m, v209, v207, v208)
	goto L53
L52:
	;
	goto L53
L53:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 904, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 916, 4)))
	v216 = v207 + v211 + v213<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4))) = v216
	if base.Ui32(v163) < base.Ui32(int32(2)) {
		v241 = v216
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1132, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 864, 4)))
	if v244 != 0 {
		goto L64
	} else {
		goto L65
	}
L55:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v221 = int32(7)
	v222 = v220 + v221
	v226 = v163*v221 - v221
	if base.Ui32(v226) <= base.Ui32(l3-v216) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	if v226 != 0 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L58
L58:
	;
	v237 = F_read_long_data2(m, l0, v222, v226, v21+int32(-56), v21+int32(-4), v21+int32(-8))
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L10
	} else {
		goto L62
	}
L59:
	;
	base.MemoryCopy(m, v222, v216, v226)
	goto L61
L60:
	;
	goto L61
L61:
	;
	v241 = v226 + v216
	goto L54
L62:
	;
	if v237 != 0 {
		goto L4
	} else {
		goto L63
	}
L63:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4)))
	v241 = v239
	goto L54
L64:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4)))
	v253 = v243
	v255 = v241
	v256 = v248
	goto L67
L65:
	;
	v298 = v243
	v300 = v241
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4))) = v300
	if v188 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L67:
	;
	v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+int32(8))), 0, 2))))
	if base.Ui32(v256) < base.Ui32(v255+v271) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	v298 = v292
	v300 = v290
	goto L66
L69:
	;
	v278 = F_read_next_extent(m, l0, v21+int32(-56), v21+int32(-8))
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L10
	} else {
		goto L72
	}
L70:
	;
	v283 = v255
	v284 = v256
	goto L71
L71:
	;
	if v271 != 0 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	if v278 == int32(0) {
		goto L2
	} else {
		goto L73
	}
L73:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4)))
	v283 = v278
	v284 = v282
	goto L71
L74:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+int32(4))), 0, 4)))
	base.MemoryCopy(m, l1+v287, v283, v271)
	goto L76
L75:
	;
	goto L76
L76:
	;
	v290 = v271 + v283
	v292 = v253 + int32(40)
	if base.Ui32(v292) < base.Ui32(v243+v244*int32(40)) {
		v253 = v292
		v255 = v290
		v256 = v284
		goto L67
	} else {
		goto L77
	}
L77:
	;
	goto L68
L78:
	;
	v352 = int32(0)
	goto L3
L79:
	;
	goto L80
L80:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4)))
	if base.Ui32(v188) <= base.Ui32(v319-v300) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	if v188 != 0 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	goto L83
L83:
	;
	v331 = F_read_long_data2(m, l0, v318, v188, v21+int32(-56), v21+int32(-4), v21+int32(-8))
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L10
	} else {
		goto L87
	}
L84:
	;
	base.MemoryCopy(m, v318, v300, v188)
	goto L86
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4))) = v300 + v188
	v352 = v318
	goto L3
L87:
	;
	if v331 == int32(0) {
		v352 = v318
		goto L3
	} else {
		goto L88
	}
L88:
	;
	v335 = m.G1
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+int32(368))), 0, 4)))
	goto L89
L89:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4)))
	v774 = v339
	goto L1
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4))) = int32(187)
	v774 = int32(187)
	goto L1
L91:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4)))
	v774 = v351
	goto L1
L92:
	;
	v362 = l0 + int32(620)
	v367 = v298
	v371 = v188
	v373 = v352
	v377 = v5
	goto L95
L93:
	;
	goto L94
L94:
	;
	if v163 != 0 {
		goto L185
	} else {
		goto L186
	}
L95:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 4, 4)))
	v384 = l1 + v383
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 4)))
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 18, 1))))
	v387 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 14, 2))))
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v387)), 0, 1))))
	if v386&v389 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	goto L94
L97:
	;
	v679 = v367 + int32(40)
	if base.Ui32(v679) < base.Ui32(v357) {
		v367 = v679
		v371 = v666
		v373 = v668
		v377 = v672
		goto L95
	} else {
		goto L183
	}
L98:
	;
	switch v385 {
	case 0, 2, 3:
		goto L111
	case 1:
		goto L110
	case 4:
		goto L108
	default:
		goto L2
	case 8:
		goto L109
	}
L99:
	;
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 19, 1))))
	if v393 == int32(0) {
		goto L98
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v404 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 12, 2))))
	if v404 == int32(0) {
		v666 = v371
		v668 = v373
		v672 = v377
		goto L97
	} else {
		goto L104
	}
L102:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v397 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 2))))
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396+v397)), 0, 1))))
	if v399&v393 == int32(0) {
		goto L98
	} else {
		goto L103
	}
L103:
	;
	goto L101
L104:
	;
	if v385 == int32(1) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v411 = int32(32)
	goto L107
L106:
	;
	v411 = int32(0)
	goto L107
L107:
	;
	base.MemoryFill(m, v384, v411, v404)
	v666 = v371
	v668 = v373
	v672 = v377
	goto L97
L108:
	;
	v506 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 2))))
	v508 = v506 - int32(8)
	switch v508 - int32(1) {
	case 0:
		goto L146
	case 1:
		goto L145
	case 2:
		goto L144
	case 3:
		goto L143
	default:
		v522 = int32(0)
		goto L142
	}
L109:
	;
	v465 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 2))))
	if base.Ui32(v465) <= base.Ui32(int32(256)) {
		goto L134
	} else {
		goto L135
	}
L110:
	;
	v433 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 2))))
	if base.Ui32(v433) <= base.Ui32(int32(255)) {
		goto L121
	} else {
		goto L122
	}
L111:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4)))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4)))
	v415 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 2))))
	if base.Ui32(v413) < base.Ui32(v414+v415) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v422 = F_read_next_extent(m, l0, v21+int32(-56), v21+int32(-8))
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L10
	} else {
		goto L115
	}
L113:
	;
	v427 = v414
	v428 = v415
	goto L114
L114:
	;
	if v428 != 0 {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	if v422 == int32(0) {
		goto L2
	} else {
		goto L116
	}
L116:
	;
	v426 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 2))))
	v427 = v422
	v428 = v426
	goto L114
L117:
	;
	base.MemoryCopy(m, v384, v427, v428)
	goto L119
L118:
	;
	goto L119
L119:
	;
	v430 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4))) = v427 + v430
	v666 = v371
	v668 = v373
	v672 = v377
	goto L97
L120:
	;
	if base.Ui32(v433) < base.Ui32(v442) {
		goto L2
	} else {
		goto L124
	}
L121:
	;
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 1))))
	v442 = v436
	v443 = v373 + int32(1)
	goto L120
L122:
	;
	goto L123
L123:
	;
	v439 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 2))))
	v442 = v439
	v443 = v373 + int32(2)
	goto L120
L124:
	;
	v451 = F_read_long_data(m, l0, v384, v442, v21+int32(-56), v21+int32(-4), v21+int32(-8))
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L10
	} else {
		goto L125
	}
L125:
	;
	if v451 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v453 = m.G1
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453+int32(368))), 0, 4)))
	goto L129
L127:
	;
	goto L128
L128:
	;
	v458 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 2))))
	v459 = v458 - v442
	if v459 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4)))
	v774 = v457
	goto L1
L130:
	;
	v666 = v371
	v668 = v443
	v672 = v377
	goto L97
L131:
	;
	goto L132
L132:
	;
	base.MemoryFill(m, v384+v442, int32(32), v459)
	v666 = v371
	v668 = v443
	v672 = v377
	goto L97
L133:
	;
	v488 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 2))))
	if base.Ui32(v487+v488) < base.Ui32(v484) {
		goto L2
	} else {
		goto L137
	}
L134:
	;
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v468)
	v470 = int32(1)
	v484 = v468
	v485 = v384 + v470
	v486 = v373 + v470
	v487 = int32(-1)
	goto L133
L135:
	;
	goto L136
L136:
	;
	v475 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 2))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v475)
	v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))) = uint8(v477)
	v479 = int32(2)
	v484 = v475
	v485 = v384 + v479
	v486 = v373 + v479
	v487 = int32(-2)
	goto L133
L137:
	;
	v497 = F_read_long_data(m, l0, v485, v484, v21+int32(-56), v21+int32(-4), v21+int32(-8))
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L10
	} else {
		goto L138
	}
L138:
	;
	if v497 == int32(0) {
		v666 = v371
		v668 = v486
		v672 = v377
		goto L97
	} else {
		goto L139
	}
L139:
	;
	v501 = m.G1
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501+int32(368))), 0, 4)))
	goto L140
L140:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	v774 = v505
	goto L1
L141:
	;
	if v377&int32(255) == int32(0) {
		goto L150
	} else {
		goto L151
	}
L142:
	;
	v524 = v522
	goto L141
L143:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	v522 = v521
	goto L142
L144:
	;
	v514 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 2))))
	v517 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+int32(2))), 0, 1))))
	v524 = v514 | v517<<(uint(int32(16))%32)
	goto L141
L145:
	;
	v513 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 2))))
	v524 = v513
	goto L141
L146:
	;
	v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 1))))
	v524 = v512
	goto L141
L147:
	;
	v666 = v610 + v524
	v668 = v373 + v508
	v672 = int32(1)
	goto L97
L148:
	;
	v646 = F_read_long_data2(m, l0, v610, v524, v21+int32(-56), v21+int32(-4), v21+int32(-8))
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L10
	} else {
		goto L180
	}
L149:
	;
	v635 = m.G1
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+int32(368))), 0, 4)))
	goto L179
L150:
	;
	v536 = v367
	v538 = int32(0)
	v539 = v373
	goto L153
L151:
	;
	v610 = v371
	goto L152
L152:
	;
	if v508 != 0 {
		goto L167
	} else {
		goto L168
	}
L153:
	;
	v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536+int32(18))), 0, 1))))
	v555 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536+int32(14))), 0, 2))))
	v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v555)), 0, 1))))
	if v552&v557 != 0 {
		v592 = v538
		v593 = v539
		goto L155
	} else {
		goto L156
	}
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v592
	v599 = F__ma_alloc_buffer(m, v362, l0+int32(764), v592, v73)
	mBase = m.M
	v600 = m.ExcPending
	if v600 != 0 {
		goto L10
	} else {
		goto L165
	}
L155:
	;
	v596 = v536 + int32(40)
	if base.Ui32(v596) < base.Ui32(v357) {
		v536 = v596
		v538 = v592
		v539 = v593
		goto L153
	} else {
		goto L164
	}
L156:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v562 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536+int32(16))), 0, 2))))
	v564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559+v562)), 0, 1))))
	v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536+int32(19))), 0, 1))))
	if v564&v567 != 0 {
		v592 = v538
		v593 = v539
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v569 = int32(8)
	v571 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536+v569)), 0, 2))))
	v573 = v571 - v569
	switch v573 - int32(1) {
	case 0:
		goto L163
	case 1:
		goto L162
	case 2:
		goto L161
	case 3:
		goto L160
	default:
		v587 = int32(0)
		goto L159
	}
L158:
	;
	v592 = v589 + v538
	v593 = v539 + v573
	goto L155
L159:
	;
	v589 = v587
	goto L158
L160:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 4)))
	v587 = v586
	goto L159
L161:
	;
	v579 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 2))))
	v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539+int32(2))), 0, 1))))
	v589 = v579 | v582<<(uint(int32(16))%32)
	goto L158
L162:
	;
	v578 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 2))))
	v589 = v578
	goto L158
L163:
	;
	v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 1))))
	v589 = v577
	goto L158
L164:
	;
	goto L154
L165:
	;
	if v599 != 0 {
		goto L149
	} else {
		goto L166
	}
L166:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	v610 = v601
	goto L152
L167:
	;
	base.MemoryCopy(m, v384, v373, v508)
	goto L169
L168:
	;
	goto L169
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+v508)), 0, 4))) = v610
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4)))
	v626 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 1))))
	if v626 != 0 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	if v524 != 0 {
		goto L176
	} else {
		goto L177
	}
L171:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4)))
	if base.Ui32(v524) <= base.Ui32(v627-v625) {
		goto L170
	} else {
		goto L174
	}
L172:
	;
	goto L173
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4))) = v625
	if v524 != 0 {
		goto L148
	} else {
		goto L175
	}
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4))) = v625
	goto L148
L175:
	;
	goto L170
L176:
	;
	base.MemoryCopy(m, v610, v625, v524)
	goto L178
L177:
	;
	goto L178
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4))) = v625 + v524
	goto L147
L179:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 0, 4)))
	v774 = v639
	goto L1
L180:
	;
	if v646 == int32(0) {
		goto L147
	} else {
		goto L181
	}
L181:
	;
	v650 = m.G1
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650+int32(368))), 0, 4)))
	goto L182
L182:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 4)))
	v774 = v654
	goto L1
L183:
	;
	goto L96
L184:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v741 | int32(2)
	v774 = int32(0)
	goto L1
L185:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 0, 8))) = int64(0)
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	if v704 != 0 {
		goto L2
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4)))
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4)))
	if v734 == v735 {
		goto L184
	} else {
		goto L200
	}
L188:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4)))
	if base.Ui32(v705) < base.Ui32(int32(2)) {
		goto L184
	} else {
		goto L189
	}
L189:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v709 = int32(7)
	v714 = v705*v709 - v709
	v715 = int32(0)
	if v714 == v715 {
		v731 = v715
		goto L191
	} else {
		goto L192
	}
L190:
	;
	if v731 == int32(0) {
		goto L184
	} else {
		goto L199
	}
L191:
	;
	goto L190
L192:
	;
	v718 = v708 + v709
	v719 = v714
	goto L193
L193:
	;
	v721 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 1))))
	if v721 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	v731 = int32(1)
	goto L191
L195:
	;
	v724 = int32(1)
	v727 = v719 - v724
	if v727 != 0 {
		v718 = v718 + v724
		v719 = v727
		goto L193
	} else {
		goto L198
	}
L196:
	;
	goto L197
L197:
	;
	goto L194
L198:
	;
	v731 = v715
	goto L191
L199:
	;
	goto L2
L200:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 852, 4)))
	if base.Ui32(v737) < base.Ui32(v734-l2) {
		goto L2
	} else {
		goto L201
	}
L201:
	;
	goto L184
L202:
	;
	v774 = v766
	goto L1
}
func F__ma_read_rnd_dynamic_record(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v82 int64
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v109 int64
	_ = v109
	var v110 int64
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int64
	_ = v120
	var v122 int64
	_ = v122
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int64
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int64
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v187 int64
	_ = v187
	var v188 int64
	_ = v188
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v217 int64
	_ = v217
	var v218 int64
	_ = v218
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int64
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int64
	_ = v237
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v264 int32
	_ = v264
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	v5 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(80)
	m.G0 = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 4))) = v5
	v26 = l0 + int32(616)
	v28 = l0 + int32(808)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v33 = l2
	v34 = l3
	v37 = int32(1)
	v39 = v5
	v41 = v5
	goto L5
L1:
	;
	m.G0 = v19 + int32(80)
	return v294
L2:
	;
	v286 = m.G1
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286+int32(368))), 0, 4)))
	goto L82
L3:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 1460, 4)))
	if v273 != 0 {
		goto L2
	} else {
		goto L80
	}
L4:
	;
	F__ma_set_fatal_error(m, l0, int32(127))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L15
	} else {
		goto L79
	}
L5:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 40, 8)))
	if base.Ui64(v48) <= base.Ui64(v33) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v238 | int32(130)
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 1460, 4)))
	if v243 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L7:
	;
	v50 = m.G1
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(368))), 0, 4)))
	goto L10
L8:
	;
	goto L9
L9:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	if v56&int32(2) != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(137)
	goto L3
L11:
	;
	v95 = F__ma_get_block_info(m, l0, v19+int32(8), v92, v33)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L15
	} else {
		goto L24
	}
L12:
	;
	v63 = int32(0)
	v72 = F__ma_read_cache(m, l0, v28, v19+int32(8), v33, int32(20), base.B2i32(v41 == v63)&base.B2i32(v34&int32(255) != v63)|int32(2))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	if v56&int32(16) == int32(0) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	return int32(0)
L16:
	;
	if v72 == int32(0) {
		v92 = int32(-1)
		goto L11
	} else {
		goto L17
	}
L17:
	;
	goto L4
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v92 = v91
	goto L11
L19:
	;
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	if base.Ui64(v33+int64(20)) <= base.Ui64(v82) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v87 = F_my_b_flush_io_cache(m, v28, int32(1))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	if v87 != 0 {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	if v231 != 0 {
		v33 = v237
		v34 = v229
		v37 = v231
		v39 = v233
		v41 = v234
		goto L5
	} else {
		goto L72
	}
L24:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v95) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v100 = v95 & int32(20)
	if v100 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	if v41 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L28:
	;
	if v100 == int32(0) {
		goto L3
	} else {
		goto L31
	}
L29:
	;
	if v34&int32(255) == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 4))) = int32(0)
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 8)))
	v110 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))))
	v229 = v34
	v231 = v37
	v233 = v39
	v234 = v41
	v237 = v109 + v110
	goto L23
L31:
	;
	v114 = m.G1
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(368))), 0, 4)))
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = int32(134)
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v120
	v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v120 + v122
	goto L3
L33:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v127
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 848, 4)))
	if base.Ui32(v129) < base.Ui32(v127) {
		goto L4
	} else {
		goto L36
	}
L34:
	;
	v143 = v37
	v144 = v39
	goto L35
L35:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
	if base.Ui32(v143) < base.Ui32(v145) {
		goto L4
	} else {
		goto L42
	}
L36:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v33
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 900, 4)))
	if v132 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 952, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1376, 4)))
	v138 = F__ma_alloc_buffer(m, v26, l0+int32(760), v133+v127, v135|int32(16))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L15
	} else {
		goto L40
	}
L38:
	;
	v141 = v127
	goto L39
L39:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v143 = v141
	v144 = v142
	goto L35
L40:
	;
	if v138 != 0 {
		goto L3
	} else {
		goto L41
	}
L41:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v141 = v140
	goto L39
L42:
	;
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 8)))
	v150 = base.I32_wrap_i64(v148 - v33)
	v151 = int32(20) - v150
	if base.Ui32(v151) < base.Ui32(v145) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v153 = v151
	goto L45
L44:
	;
	v153 = v145
	goto L45
L45:
	;
	if v153 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if v153 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v165 = v145
	v166 = v143
	v167 = v144
	v168 = v148
	goto L48
L48:
	;
	if v165 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	base.MemoryCopy(m, v144, v19+int32(8)+v150, v153)
	goto L51
L50:
	;
	goto L51
L51:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
	v159 = v158 - v153
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = v159
	v165 = v159
	v166 = v143 - v153
	v167 = v153 + v144
	v168 = v148 + base.I64_extend_i32_u(v153)
	goto L48
L52:
	;
	if v41 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L53:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	if v171&int32(2) != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v174 = int32(0)
	v181 = F__ma_read_cache(m, l0, v28, v167, v168, v165, base.B2i32(v41 == v174)&base.B2i32(v34&int32(255) != v174))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L15
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	if v171&int32(16) == int32(0) {
		v196 = v165
		goto L59
	} else {
		goto L60
	}
L57:
	;
	if v181 != 0 {
		goto L4
	} else {
		goto L58
	}
L58:
	;
	goto L52
L59:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v199 = F_my_read(m, v197, v167, v196, int32(4))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L15
	} else {
		goto L64
	}
L60:
	;
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 8)))
	if base.Ui64(v188+base.I64_extend_i32_u(v165)) <= base.Ui64(v187) {
		v196 = v165
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v193 = F_my_b_flush_io_cache(m, v28, int32(1))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L15
	} else {
		goto L62
	}
L62:
	;
	if v193 != 0 {
		goto L3
	} else {
		goto L63
	}
L63:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
	v196 = v195
	goto L59
L64:
	;
	if v199 == int32(0) {
		goto L52
	} else {
		goto L65
	}
L65:
	;
	v203 = m.G1
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(368))), 0, 4)))
	goto L66
L66:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	if v207 != int32(175) {
		goto L3
	} else {
		goto L67
	}
L67:
	;
	F__ma_set_fatal_error(m, l0, int32(127))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L15
	} else {
		goto L68
	}
L68:
	;
	goto L3
L69:
	;
	v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 8)))
	v218 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v217 + v218
	v222 = int32(0)
	goto L71
L70:
	;
	v222 = v34
	goto L71
L71:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8)))
	v229 = v222
	v231 = v166 - v225
	v233 = v167 + v225
	v234 = v41 + int32(1)
	v237 = v228
	goto L23
L72:
	;
	goto L6
L73:
	;
	v247 = F__ma_writeinfo(m, l0, int32(0))
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L15
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v252 = F__ma_rec_unpack(m, l0, l1, v250, v251)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L15
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	if v252 == int32(-1) {
		goto L2
	} else {
		goto L78
	}
L78:
	;
	v294 = int32(0)
	goto L1
L79:
	;
	goto L3
L80:
	;
	v275 = F__ma_writeinfo(m, l0, int32(0))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L15
	} else {
		goto L81
	}
L81:
	;
	goto L2
L82:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	v294 = v290
	goto L1
}
func F__ma_rec_check(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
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
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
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
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v154 int32
	_ = v154
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v216 int32
	_ = v216
	var v243 int32
	_ = v243
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v334 int32
	_ = v334
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 904, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 912, 4)))
	v21 = l2 + v18 + v20
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 860, 4)))
	if v23 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v334
L2:
	;
	v334 = int32(1)
	goto L1
L3:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1288, 4)))
	if l3 != v288-l2+base.B2i32(v298 != int32(0)) {
		goto L2
	} else {
		goto L72
	}
L4:
	;
	v288 = v21
	v290 = int32(1)
	v292 = v22
	goto L3
L5:
	;
	goto L6
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1132, 4)))
	v30 = v28
	v37 = v21
	v38 = v20 + l1
	v39 = int32(1)
	v41 = v22
	v44 = l2
	v45 = v23
	goto L7
L7:
	;
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 2))))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	switch v47 {
	case 0:
		goto L14
	default:
		goto L15
	case 3:
		goto L16
	case 4:
		goto L17
	}
L8:
	;
	v288 = v267
	v290 = v269
	v292 = v271
	goto L3
L9:
	;
	v280 = v45 - int32(1)
	if v280 != 0 {
		v30 = v30 + int32(40)
		v37 = v267
		v38 = v46 + v38
		v39 = v269
		v41 = v271
		v44 = v274
		v45 = v280
		goto L7
	} else {
		goto L71
	}
L10:
	;
	v253 = v39 << (uint(int32(1)) % 32)
	if base.Ui32(v253) < base.Ui32(int32(256)) {
		v267 = v243
		v269 = v253
		v271 = v41
		v274 = v44
		goto L9
	} else {
		goto L70
	}
L11:
	;
	v243 = v46 + v37
	goto L10
L12:
	;
	v186 = v180 - v176
	v191 = base.B2i32(base.Ui32(int32(255)) < base.Ui32(v46)) & base.B2i32(base.Ui32(int32(127)) < base.Ui32(v186))
	if base.Ui32(v46) <= base.Ui32(v186+v191+int32(1)) {
		goto L11
	} else {
		goto L61
	}
L13:
	;
	if v46 == int32(0) {
		v176 = v38
		v180 = v102
		goto L12
	} else {
		goto L56
	}
L14:
	;
	v267 = v46 + v37
	v269 = v39
	v271 = v41
	v274 = v44
	goto L9
L15:
	;
	if base.Ui32(v47) <= base.Ui32(int32(2)) {
		goto L38
	} else {
		goto L39
	}
L16:
	;
	v72 = int32(0)
	if v46 == v72 {
		v96 = v72
		goto L28
	} else {
		goto L29
	}
L17:
	;
	switch v46 - int32(9) {
	case 0:
		goto L22
	case 1:
		goto L21
	case 2:
		goto L20
	case 3:
		goto L19
	default:
		v61 = int32(0)
		goto L18
	}
L18:
	;
	if v61|v39&v41 == int32(0) {
		goto L2
	} else {
		goto L23
	}
L19:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v61 = v60
	goto L18
L20:
	;
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(2))), 0, 1))))
	v61 = v53 | v56<<(uint(int32(16))%32)
	goto L18
L21:
	;
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))))
	v61 = v52
	goto L18
L22:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	v61 = v51
	goto L18
L23:
	;
	if v61 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v70 = v37 + (v46 - int32(8)) + v61
	goto L26
L25:
	;
	v70 = v37
	goto L26
L26:
	;
	v243 = v70
	goto L10
L27:
	;
	if v96 != 0 {
		goto L11
	} else {
		goto L36
	}
L28:
	;
	goto L27
L29:
	;
	v77 = v38
	v78 = int32(27396032)
	v79 = v46
	goto L30
L30:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	if v83 == v84 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v96 = v83 - v84
	goto L28
L32:
	;
	v86 = int32(1)
	v91 = v79 - v86
	if v91 != 0 {
		v77 = v77 + v86
		v78 = v78 + v86
		v79 = v91
		goto L30
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	goto L31
L35:
	;
	v96 = v72
	goto L28
L36:
	;
	if v39&v41 != 0 {
		v243 = v37
		goto L10
	} else {
		goto L37
	}
L37:
	;
	goto L2
L38:
	;
	v102 = v46 + v38
	if v47 != int32(1) {
		goto L13
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	if v47 != int32(8) {
		goto L14
	} else {
		goto L49
	}
L41:
	;
	if v46 == int32(0) {
		v176 = v38
		v180 = v102
		goto L12
	} else {
		goto L42
	}
L42:
	;
	v117 = v102
	goto L43
L43:
	;
	v124 = v117 - int32(1)
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	if v125 != int32(32) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v176 = v38
	v180 = v124
	goto L12
L45:
	;
	v176 = v38
	v180 = v117
	goto L12
L46:
	;
	goto L47
L47:
	;
	if base.Ui32(v38) < base.Ui32(v124) {
		v117 = v124
		goto L43
	} else {
		goto L48
	}
L48:
	;
	goto L44
L49:
	;
	if base.Ui32(v46) <= base.Ui32(int32(256)) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	v267 = v37 + v133 + int32(1)
	v269 = v39
	v271 = v41
	v274 = v44
	goto L9
L51:
	;
	goto L52
L52:
	;
	v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))))
	if base.Ui32(int32(254)) < base.Ui32(v139) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v142 = int32(3)
	goto L55
L54:
	;
	v142 = int32(1)
	goto L55
L55:
	;
	v267 = v37 + v142 + v139
	v269 = v39
	v271 = v41
	v274 = v44
	goto L9
L56:
	;
	v154 = v38
	goto L57
L57:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	if v164 != int32(32) {
		v176 = v154
		v180 = v102
		goto L12
	} else {
		goto L59
	}
L58:
	;
	v176 = v168
	v180 = v102
	goto L12
L59:
	;
	v168 = v154 + int32(1)
	if base.Ui32(v168) < base.Ui32(v102) {
		v154 = v168
		goto L57
	} else {
		goto L60
	}
L60:
	;
	goto L58
L61:
	;
	if v39&v41 == int32(0) {
		goto L2
	} else {
		goto L62
	}
L62:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v191 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v243 = v216 + v37 + v186
	goto L10
L64:
	;
	if v186&int32(127)|int32(128) != v199 {
		goto L2
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	if v199 != v186&int32(255) {
		goto L2
	} else {
		goto L69
	}
L67:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1, 1))))
	if v205 != int32(base.Ui32(v186)>>(uint(int32(7))%32))&int32(255) {
		goto L2
	} else {
		goto L68
	}
L68:
	;
	v216 = int32(2)
	goto L63
L69:
	;
	v216 = int32(1)
	goto L63
L70:
	;
	v256 = int32(1)
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1, 1))))
	v267 = v243
	v269 = v256
	v271 = v257
	v274 = v44 + v256
	goto L9
L71:
	;
	goto L8
L72:
	;
	v305 = int32(0)
	if v292&(v305-v290) != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v309 = base.B2i32(v290 != int32(1))
	goto L75
L74:
	;
	v309 = v305
	goto L75
L75:
	;
	if v309 != 0 {
		goto L2
	} else {
		goto L76
	}
L76:
	;
	v310 = int32(0)
	if l4 == v310 {
		v334 = v310
		goto L1
	} else {
		goto L77
	}
L77:
	;
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
	if v313 == l5&int32(255) {
		v334 = v310
		goto L1
	} else {
		goto L78
	}
L78:
	;
	goto L2
}
func F__ma_scan_remember_block_record(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int64
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	if v6 == int32(0) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1464, 4)))
		v16 = F_my_malloc(m, v10<<(uint(int32(1))%32)+int32(72), int32(16))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v16
			if v16 == int32(0) {
				return int32(128)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v16 + int32(72)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
				v29 = v28
				v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 672, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = v31
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				base.MemoryCopy(m, v29, l0+int32(376), int32(72))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v33
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1464, 4)))
				v43 = v41 << (uint(int32(1)) % 32)
				if v43 != 0 {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
					base.MemoryCopy(m, v33, v44, v43)
				} else {
				}
				v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v46 - int64(1)
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4))) = v51 + int32(4)
				return int32(0)
			}
		}
	} else {
		v29 = v6
		v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 672, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = v31
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
		base.MemoryCopy(m, v29, l0+int32(376), int32(72))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v33
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1464, 4)))
		v43 = v41 << (uint(int32(1)) % 32)
		if v43 != 0 {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
			base.MemoryCopy(m, v33, v44, v43)
		} else {
		}
		v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v46 - int64(1)
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4))) = v51 + int32(4)
		return int32(0)
	}
}
func F__ma_skip_binary_pack_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l3
	v13 = F__ma_get_binary_pack_key(m, l0, l1, l2, v8+int32(12))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
		m.G0 = v8 + int32(16)
		if v13 != 0 {
			v22 = v17
		} else {
			v22 = int32(0)
		}
		return v22
	}
}
func F__ma_static_recpos_to_keypos(m *base.Module, l0 int32, l1 int64) int64 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v4 int64
	_ = v4
	v3 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 840, 4))))
	v4 = base.I64_div_u_s(l1, v3)
	return v4
}
func F__ma_write_blob_record(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 840, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 900, 4)))
	if v16 == v3 {
		v62 = v3
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
		v24 = v21
		v26 = v3
		v29 = v16 * int32(12)
		for {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v32 = l1 + v31
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(4))), 0, 4)))
			switch v36 - int32(1) {
			case 0:
				v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
				v49 = v39
			case 1:
				v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))))
				v49 = v40
			case 2:
				v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))))
				v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(2))), 0, 1))))
				v49 = v41 | v44<<(uint(int32(16))%32)
			case 3:
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
				v49 = v48
			default:
				v49 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(8))), 0, 4))) = v49
			v53 = int32(12)
			v55 = v49 + v26
			v57 = v29 - v53
			if v57 != 0 {
				v24 = v24 + v53
				v26 = v55
				v29 = v57
				continue
			} else {
				break
			}
			break
		}
		v62 = v55
	}
	v67 = v62 + v15
	v69 = v67 + int32(93)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v74 = v12 + int32(12) - v73
	if base.Ui32(v74) <= base.Ui32(v67+int32(32861)) {
		v93 = F_my_malloc(m, v69, int32(65552))
		mBase = m.M
		v96 = m.ExcPending
		if v96 != 0 {
			return int32(0)
		} else {
			if v93 != 0 {
				v104 = v93
				v105 = int32(0)
				v107 = v104 + int32(24)
				v108 = F__ma_rec_pack(m, l0, v107, l1)
				mBase = m.M
				if v108 != 0 {
					v109 = F_write_dynamic_record_2(m, l0, v107, v108)
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						return int32(0)
					} else {
						v112 = v109
						if v105 != 0 {
							v116 = v112
							m.G0 = v12 + int32(16)
							return v116
						} else {
							F_my_free(m, v104)
							mBase = m.M
							v114 = m.ExcPending
							if v114 != 0 {
								return int32(0)
							} else {
								v116 = v112
								m.G0 = v12 + int32(16)
								return v116
							}
						}
					}
				} else {
					v112 = int32(1)
					if v105 != 0 {
						v116 = v112
						m.G0 = v12 + int32(16)
						return v116
					} else {
						F_my_free(m, v104)
						mBase = m.M
						v114 = m.ExcPending
						if v114 != 0 {
							return int32(0)
						} else {
							v116 = v112
							m.G0 = v12 + int32(16)
							return v116
						}
					}
				}
			} else {
				v97 = m.G1
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = int32(128)
				v116 = int32(1)
				m.G0 = v12 + int32(16)
				return v116
			}
		}
	} else {
		if base.B2i32(base.Ui32(v74) <= base.Ui32(v67+int32(65629)))&base.B2i32(base.Ui32(int32(4097)) <= base.Ui32(v69)) != 0 {
			v93 = F_my_malloc(m, v69, int32(65552))
			mBase = m.M
			v96 = m.ExcPending
			if v96 != 0 {
				return int32(0)
			} else {
				if v93 != 0 {
					v104 = v93
					v105 = int32(0)
					v107 = v104 + int32(24)
					v108 = F__ma_rec_pack(m, l0, v107, l1)
					mBase = m.M
					if v108 != 0 {
						v109 = F_write_dynamic_record_2(m, l0, v107, v108)
						mBase = m.M
						v110 = m.ExcPending
						if v110 != 0 {
							return int32(0)
						} else {
							v112 = v109
							if v105 != 0 {
								v116 = v112
								m.G0 = v12 + int32(16)
								return v116
							} else {
								F_my_free(m, v104)
								mBase = m.M
								v114 = m.ExcPending
								if v114 != 0 {
									return int32(0)
								} else {
									v116 = v112
									m.G0 = v12 + int32(16)
									return v116
								}
							}
						}
					} else {
						v112 = int32(1)
						if v105 != 0 {
							v116 = v112
							m.G0 = v12 + int32(16)
							return v116
						} else {
							F_my_free(m, v104)
							mBase = m.M
							v114 = m.ExcPending
							if v114 != 0 {
								return int32(0)
							} else {
								v116 = v112
								m.G0 = v12 + int32(16)
								return v116
							}
						}
					}
				} else {
					v97 = m.G1
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = int32(128)
					v116 = int32(1)
					m.G0 = v12 + int32(16)
					return v116
				}
			}
		} else {
			v88 = v12 - (v67+int32(108))&int32(-16)
			m.G0 = v88
			v104 = v88
			v105 = int32(1)
			v107 = v104 + int32(24)
			v108 = F__ma_rec_pack(m, l0, v107, l1)
			mBase = m.M
			if v108 != 0 {
				v109 = F_write_dynamic_record_2(m, l0, v107, v108)
				mBase = m.M
				v110 = m.ExcPending
				if v110 != 0 {
					return int32(0)
				} else {
					v112 = v109
					if v105 != 0 {
						v116 = v112
						m.G0 = v12 + int32(16)
						return v116
					} else {
						F_my_free(m, v104)
						mBase = m.M
						v114 = m.ExcPending
						if v114 != 0 {
							return int32(0)
						} else {
							v116 = v112
							m.G0 = v12 + int32(16)
							return v116
						}
					}
				}
			} else {
				v112 = int32(1)
				if v105 != 0 {
					v116 = v112
					m.G0 = v12 + int32(16)
					return v116
				} else {
					F_my_free(m, v104)
					mBase = m.M
					v114 = m.ExcPending
					if v114 != 0 {
						return int32(0)
					} else {
						v116 = v112
						m.G0 = v12 + int32(16)
						return v116
					}
				}
			}
		}
	}
}
func F__ma_write_part_record(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h, __sv27, __sv27__h, __sv28, __sv28__h, __sv29, __sv29__h, __sv30, __sv30__h, __sv31, __sv31__h, __sv32, __sv32__h, __sv33, __sv33__h, __sv34, __sv34__h, __sv35, __sv35__h, __sv36, __sv36__h, __sv37, __sv37__h, __sv38, __sv38__h, __sv39, __sv39__h, __sv40, __sv40__h, __sv41, __sv41__h, __sv42, __sv42__h, __sv43, __sv43__h, __sv44, __sv44__h, __sv45, __sv45__h, __sv46, __sv46__h, __sv47, __sv47__h, __sv48, __sv48__h, __sv49, __sv49__h, __sv50, __sv50__h, __sv51, __sv51__h, __sv52, __sv52__h, __sv53, __sv53__h, __sv54, __sv54__h, __sv55, __sv55__h, __sv56, __sv56__h, __sv57, __sv57__h, __sv58, __sv58__h, __sv59, __sv59__h, __sv60, __sv60__h, __sv61, __sv61__h, __sv62, __sv62__h, __sv63, __sv63__h, __sv64, __sv64__h, __sv65, __sv65__h, __sv66, __sv66__h, __sv67, __sv67__h, __sv68, __sv68__h, __sv69, __sv69__h, __sv70, __sv70__h, __sv71, __sv71__h, __sv72, __sv72__h, __sv73, __sv73__h, __sv74, __sv74__h, __sv75, __sv75__h, __sv76, __sv76__h, __sv77, __sv77__h, __sv78, __sv78__h, __sv79, __sv79__h, __sv80, __sv80__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h, __sv27, __sv27__h, __sv28, __sv28__h, __sv29, __sv29__h, __sv30, __sv30__h, __sv31, __sv31__h, __sv32, __sv32__h, __sv33, __sv33__h, __sv34, __sv34__h, __sv35, __sv35__h, __sv36, __sv36__h, __sv37, __sv37__h, __sv38, __sv38__h, __sv39, __sv39__h, __sv40, __sv40__h, __sv41, __sv41__h, __sv42, __sv42__h, __sv43, __sv43__h, __sv44, __sv44__h, __sv45, __sv45__h, __sv46, __sv46__h, __sv47, __sv47__h, __sv48, __sv48__h, __sv49, __sv49__h, __sv50, __sv50__h, __sv51, __sv51__h, __sv52, __sv52__h, __sv53, __sv53__h, __sv54, __sv54__h, __sv55, __sv55__h, __sv56, __sv56__h, __sv57, __sv57__h, __sv58, __sv58__h, __sv59, __sv59__h, __sv60, __sv60__h, __sv61, __sv61__h, __sv62, __sv62__h, __sv63, __sv63__h, __sv64, __sv64__h, __sv65, __sv65__h, __sv66, __sv66__h, __sv67, __sv67__h, __sv68, __sv68__h, __sv69, __sv69__h, __sv70, __sv70__h, __sv71, __sv71__h, __sv72, __sv72__h, __sv73, __sv73__h, __sv74, __sv74__h, __sv75, __sv75__h, __sv76, __sv76__h, __sv77, __sv77__h, __sv78, __sv78__h, __sv79, __sv79__h, __sv80, __sv80__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v123 int32
	_ = v123
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v180 int32
	_ = v180
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v226 int32
	_ = v226
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v282 int32
	_ = v282
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v325 int32
	_ = v325
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v400 int64
	_ = v400
	var v402 int64
	_ = v402
	var v403 int32
	_ = v403
	var v404 int64
	_ = v404
	var v406 int32
	_ = v406
	var v407 int64
	_ = v407
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int64
	_ = v443
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v483 int32
	_ = v483
	var v484 int64
	_ = v484
	var v486 int32
	_ = v486
	var v487 int64
	_ = v487
	var v488 int64
	_ = v488
	var v491 int32
	_ = v491
	var v492 int64
	_ = v492
	var v496 int32
	_ = v496
	var v497 int64
	_ = v497
	var v501 int64
	_ = v501
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v513 int32
	_ = v513
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v542 int32
	_ = v542
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v571 int32
	_ = v571
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v581 int64
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v593 int32
	_ = v593
	v8 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(160)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v27 = (l2 - v22 - int32(17)) & int32(-4)
	if base.Ui32(v22+int32(48)) < base.Ui32(l2) {
		v32 = v27
	} else {
		v32 = v8
	}
	v33 = l2 - v32
	v36 = int32(65519)
	v40 = base.B2i32(base.Ui32(v36) < base.Ui32(v22)) | base.B2i32(base.Ui32(v36) < base.Ui32(v33))
	if v40 != 0 {
		v41 = int32(4)
	} else {
		v41 = int32(3)
	}
	if v33 == v41+v22 {
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
		if v40 != 0 {
			v47 = int32(2)
		} else {
			v47 = int32(1)
		}
		v48 = v44 + v47
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 1))) = uint8(v48)
		v51 = int32(base.Ui32(v22) >> (uint(int32(8)) % 32))
		if v40 != 0 {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v51)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 83, 1))) = uint8(v22)
			v55 = int32(base.Ui32(v22) >> (uint(int32(16)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v55)
			v365 = v33
			v368 = v8
			v369 = int32(4)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v51)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v22)
			v365 = v33
			v368 = v8
			v369 = int32(3)
		}
	} else {
		if base.Ui32(v33-v40) < base.Ui32(v22+int32(4)) {
			if l3 != int64(-1) {
				v76 = l3
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 200, 8)))
				if v68 != int64(-1) {
					v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1113, 1))))
					if v71 == int32(0) {
						v76 = v68
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 40, 8)))
						v76 = v75
					}
				} else {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 40, 8)))
					v76 = v75
				}
			}
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
			if v77 == int32(0) {
				if base.Ui32(int32(16777213)) <= base.Ui32(v22) {
					v82 = int32(13)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 1))) = uint8(v82)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 1))) = uint8(v22)
					v85 = int32(8)
					v86 = int32(base.Ui32(v22) >> (uint(v85) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 83, 1))) = uint8(v86)
					v88 = int32(16)
					v90 = int32(base.Ui32(v22) >> (uint(v88) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v90)
					v92 = int32(24)
					v93 = int32(base.Ui32(v22) >> (uint(v92) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v93)
					v96 = v33 - v88
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 87, 1))) = uint8(v96)
					v99 = int32(base.Ui32(v96) >> (uint(v85) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 86, 1))) = uint8(v99)
					v102 = int32(base.Ui32(v96) >> (uint(v88) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 85, 1))) = uint8(v102)
					v123 = base.I32_wrap_i64(v76)
					v139 = int32(0)
					__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v76) >> (uint(int64(56)) % 64))))
					__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(48))%64))))
					__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(40))%64))))
					__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(32))%64))))
					__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(4), int32(base.Ui32(v123)>>(uint(v92)%32)))
					__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v123)>>(uint(v88)%32)))
					__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v123)>>(uint(v85)%32)))
					__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v123)
					base.Simd_p_v128_store64_lane(m, v20, int32(88), v139, __sv1, __sv1__h)
					v365 = v33
					v368 = v8
					v369 = v88
				} else {
					if v40 != 0 {
						v143 = int32(6)
					} else {
						v143 = int32(5)
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 1))) = uint8(v143)
					v146 = int32(base.Ui32(v22) >> (uint(int32(8)) % 32))
					if v40 != 0 {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v146)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 83, 1))) = uint8(v22)
						v149 = int32(16)
						v150 = int32(base.Ui32(v22) >> (uint(v149) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v150)
						v152 = int32(15)
						v153 = v33 - v152
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 86, 1))) = uint8(v153)
						v155 = int32(8)
						v156 = int32(base.Ui32(v153) >> (uint(v155) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 85, 1))) = uint8(v156)
						v159 = int32(base.Ui32(v153) >> (uint(v149) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 1))) = uint8(v159)
						v180 = base.I32_wrap_i64(v76)
						v196 = int32(0)
						__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v76) >> (uint(int64(56)) % 64))))
						__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(48))%64))))
						__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(40))%64))))
						__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(32))%64))))
						__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, int32(4), int32(base.Ui32(v180)>>(uint(int32(24))%32)))
						__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(5), int32(base.Ui32(v180)>>(uint(v149)%32)))
						__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(6), int32(base.Ui32(v180)>>(uint(v155)%32)))
						__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(7), v180)
						base.Simd_p_v128_store64_lane(m, v20, int32(87), v196, __sv9, __sv9__h)
						v365 = v33
						v368 = v8
						v369 = v152
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v146)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v22)
						v201 = int32(13)
						v202 = v33 - v201
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 1))) = uint8(v202)
						v204 = int32(8)
						v205 = int32(base.Ui32(v202) >> (uint(v204) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 83, 1))) = uint8(v205)
						v226 = base.I32_wrap_i64(v76)
						v242 = int32(0)
						__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v76) >> (uint(int64(56)) % 64))))
						__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(48))%64))))
						__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(40))%64))))
						__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(32))%64))))
						__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v226)>>(uint(int32(24))%32)))
						__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v226)>>(uint(int32(16))%32)))
						__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v226)>>(uint(v204)%32)))
						__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v226)
						base.Simd_p_v128_store64_lane(m, v20, int32(85), v242, __sv17, __sv17__h)
						v365 = v33
						v368 = v8
						v369 = v201
					}
				}
			} else {
				v245 = int32(12)
				if v40 != 0 {
					v248 = v245
				} else {
					v248 = int32(11)
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 1))) = uint8(v248)
				if v40 != 0 {
					v251 = v33 - int32(12)
					v252 = int32(16)
					v253 = int32(base.Ui32(v251) >> (uint(v252) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v253)
					v255 = int32(8)
					v261 = v251<<(uint(v255)%32) | int32(base.Ui32(v251&int32(65280))>>(uint(v255)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 2))) = uint16(v261)
					v282 = base.I32_wrap_i64(v76)
					v298 = int32(0)
					__sv32, __sv32__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v76) >> (uint(int64(56)) % 64))))
					__sv31, __sv31__h = base.Simd_p_i8x16_replace_lane(__sv32, __sv32__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(48))%64))))
					__sv30, __sv30__h = base.Simd_p_i8x16_replace_lane(__sv31, __sv31__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(40))%64))))
					__sv29, __sv29__h = base.Simd_p_i8x16_replace_lane(__sv30, __sv30__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(32))%64))))
					__sv28, __sv28__h = base.Simd_p_i8x16_replace_lane(__sv29, __sv29__h, int32(4), int32(base.Ui32(v282)>>(uint(int32(24))%32)))
					__sv27, __sv27__h = base.Simd_p_i8x16_replace_lane(__sv28, __sv28__h, int32(5), int32(base.Ui32(v282)>>(uint(v252)%32)))
					__sv26, __sv26__h = base.Simd_p_i8x16_replace_lane(__sv27, __sv27__h, int32(6), int32(base.Ui32(v282)>>(uint(v255)%32)))
					__sv25, __sv25__h = base.Simd_p_i8x16_replace_lane(__sv26, __sv26__h, int32(7), v282)
					base.Simd_p_v128_store64_lane(m, v20, int32(84), v298, __sv25, __sv25__h)
					v365 = v33
					v368 = v8
					v369 = v245
				} else {
					v300 = int32(11)
					v301 = v33 - v300
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v301)
					v303 = int32(8)
					v304 = int32(base.Ui32(v301) >> (uint(v303) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v304)
					v325 = base.I32_wrap_i64(v76)
					v341 = int32(0)
					__sv40, __sv40__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v76) >> (uint(int64(56)) % 64))))
					__sv39, __sv39__h = base.Simd_p_i8x16_replace_lane(__sv40, __sv40__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(48))%64))))
					__sv38, __sv38__h = base.Simd_p_i8x16_replace_lane(__sv39, __sv39__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(40))%64))))
					__sv37, __sv37__h = base.Simd_p_i8x16_replace_lane(__sv38, __sv38__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(32))%64))))
					__sv36, __sv36__h = base.Simd_p_i8x16_replace_lane(__sv37, __sv37__h, int32(4), int32(base.Ui32(v325)>>(uint(int32(24))%32)))
					__sv35, __sv35__h = base.Simd_p_i8x16_replace_lane(__sv36, __sv36__h, int32(5), int32(base.Ui32(v325)>>(uint(int32(16))%32)))
					__sv34, __sv34__h = base.Simd_p_i8x16_replace_lane(__sv35, __sv35__h, int32(6), int32(base.Ui32(v325)>>(uint(v303)%32)))
					__sv33, __sv33__h = base.Simd_p_i8x16_replace_lane(__sv34, __sv34__h, int32(7), v325)
					base.Simd_p_v128_store64_lane(m, v20, int32(83), v341, __sv33, __sv33__h)
					v365 = v33
					v368 = v8
					v369 = v300
				}
			}
		} else {
			v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
			v345 = v41 + v344
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 1))) = uint8(v345)
			v348 = int32(base.Ui32(v22) >> (uint(int32(8)) % 32))
			v349 = int32(4)
			v352 = v22 + v40 + v349
			v353 = v33 - v352
			if v40 != 0 {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v348)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 1))) = uint8(v353)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 83, 1))) = uint8(v22)
				v358 = int32(base.Ui32(v22) >> (uint(int32(16)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v358)
				v364 = int32(5)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 83, 1))) = uint8(v353)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v348)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v22)
				v364 = v349
			}
			v365 = v352
			v368 = v353
			v369 = v364
		}
	}
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v369 != 0 {
		base.MemoryCopy(m, v372-v369, v20+int32(80), v369)
	} else {
	}
	v378 = v365 + v372 - v369
	if v32 != 0 {
		v381 = int32(20)
	} else {
		v381 = int32(0)
	}
	v382 = v368 + v381
	v383 = int32(0)
	v384 = base.B2i32(v382 == v383)
	if v384 == v383 {
		base.MemoryCopy(m, v20+int32(80), v378, v382)
	} else {
	}
	if v368 != 0 {
		base.MemoryFill(m, v378, int32(0), v368)
	} else {
	}
	if v32 == int32(0) {
		v501 = int64(-1)
		v506 = int32(0)
		v507 = v506 - v369
		v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
		if v508&int32(16) == v506 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
			v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1476, 4)))
			v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1320, 4)))
			v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
			mBase = m.M
			v561 = m.ExcPending
			if v561 != 0 {
				return int32(0)
			} else {
				if v560 != 0 {
					v593 = int32(1)
					m.G0 = v20 + int32(160)
					return v593
				} else {
					if v384 == int32(0) {
						base.MemoryCopy(m, v378, v20+int32(80), v382)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
					v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
					v577 = int32(0)
					if v32 == v577 {
						v593 = v577
						m.G0 = v20 + int32(160)
						return v593
					} else {
						v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
						v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
						mBase = m.M
						v583 = m.ExcPending
						if v583 != 0 {
							return int32(0)
						} else {
							if v582 == int32(0) {
								v593 = v577
							} else {
								v593 = int32(1)
							}
							m.G0 = v20 + int32(160)
							return v593
						}
					}
				}
			}
		} else {
			v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
			if v513&int32(256) == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
				v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1476, 4)))
				v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1320, 4)))
				v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
				mBase = m.M
				v561 = m.ExcPending
				if v561 != 0 {
					return int32(0)
				} else {
					if v560 != 0 {
						v593 = int32(1)
						m.G0 = v20 + int32(160)
						return v593
					} else {
						if v384 == int32(0) {
							base.MemoryCopy(m, v378, v20+int32(80), v382)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
						v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
						v577 = int32(0)
						if v32 == v577 {
							v593 = v577
							m.G0 = v20 + int32(160)
							return v593
						} else {
							v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
							v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
							mBase = m.M
							v583 = m.ExcPending
							if v583 != 0 {
								return int32(0)
							} else {
								if v582 == int32(0) {
									v593 = v577
								} else {
									v593 = int32(1)
								}
								m.G0 = v20 + int32(160)
								return v593
							}
						}
					}
				}
			} else {
				if v513&int32(2048) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v513 & int32(-2049)
					v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					v528 = F_my_block_write(m, l0+int32(808), v525+v507, v365+v382, l1)
					mBase = m.M
					v529 = m.ExcPending
					if v529 != 0 {
						return int32(0)
					} else {
						if v528 == int32(0) {
							if v384 == int32(0) {
								base.MemoryCopy(m, v378, v20+int32(80), v382)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
							v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
							v577 = int32(0)
							if v32 == v577 {
								v593 = v577
								m.G0 = v20 + int32(160)
								return v593
							} else {
								v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
								v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
								mBase = m.M
								v583 = m.ExcPending
								if v583 != 0 {
									return int32(0)
								} else {
									if v582 == int32(0) {
										v593 = v577
									} else {
										v593 = int32(1)
									}
									m.G0 = v20 + int32(160)
									return v593
								}
							}
						} else {
							v593 = int32(1)
							m.G0 = v20 + int32(160)
							return v593
						}
					}
				} else {
					v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					v533 = v532 + v507
					v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
					v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
					v536 = v365 + v382
					if base.Ui32(v535+v536) <= base.Ui32(v534) {
						if v536 == int32(0) {
						} else {
							if v536 != 0 {
								base.MemoryCopy(m, v535, v533, v536)
							} else {
							}
							v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v542 + v536
						}
						if v384 == int32(0) {
							base.MemoryCopy(m, v378, v20+int32(80), v382)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
						v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
						v577 = int32(0)
						if v32 == v577 {
							v593 = v577
							m.G0 = v20 + int32(160)
							return v593
						} else {
							v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
							v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
							mBase = m.M
							v583 = m.ExcPending
							if v583 != 0 {
								return int32(0)
							} else {
								if v582 == int32(0) {
									v593 = v577
								} else {
									v593 = int32(1)
								}
								m.G0 = v20 + int32(160)
								return v593
							}
						}
					} else {
						v547 = F__my_b_write(m, l0+int32(808), v533, v536)
						mBase = m.M
						v548 = m.ExcPending
						if v548 != 0 {
							return int32(0)
						} else {
							if v547 == int32(0) {
								if v384 == int32(0) {
									base.MemoryCopy(m, v378, v20+int32(80), v382)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
								v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
								v577 = int32(0)
								if v32 == v577 {
									v593 = v577
									m.G0 = v20 + int32(160)
									return v593
								} else {
									v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
									v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
									mBase = m.M
									v583 = m.ExcPending
									if v583 != 0 {
										return int32(0)
									} else {
										if v582 == int32(0) {
											v593 = v577
										} else {
											v593 = int32(1)
										}
										m.G0 = v20 + int32(160)
										return v593
									}
								}
							} else {
								v593 = int32(1)
								m.G0 = v20 + int32(160)
								return v593
							}
						}
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 4))) = int32(0)
		v400 = base.I64_extend_i32_u(v365) + (l1 + base.I64_extend_i32_u(v368))
		v402 = v400 + base.I64_extend_i32_u(v32)
		v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v404 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 40, 8)))
		if base.Ui64(v404) <= base.Ui64(v402) {
			v431 = v27
			v432 = v368 + v378
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 3, 1))) = uint8(v431)
			v434 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 1))) = uint8(v434)
			v436 = int32(8)
			v437 = int32(base.Ui32(v431) >> (uint(v436) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 2, 1))) = uint8(v437)
			v439 = int32(16)
			v440 = int32(base.Ui32(v431) >> (uint(v439) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 1, 1))) = uint8(v440)
			v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 200, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 12, 8))) = int64(-1)
			v465 = base.I32_wrap_i64(v443)
			v468 = int32(4)
			__sv48, __sv48__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v443) >> (uint(int64(56)) % 64))))
			__sv47, __sv47__h = base.Simd_p_i8x16_replace_lane(__sv48, __sv48__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(48))%64))))
			__sv46, __sv46__h = base.Simd_p_i8x16_replace_lane(__sv47, __sv47__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(40))%64))))
			__sv45, __sv45__h = base.Simd_p_i8x16_replace_lane(__sv46, __sv46__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(32))%64))))
			__sv44, __sv44__h = base.Simd_p_i8x16_replace_lane(__sv45, __sv45__h, v468, int32(base.Ui32(v465)>>(uint(int32(24))%32)))
			__sv43, __sv43__h = base.Simd_p_i8x16_replace_lane(__sv44, __sv44__h, int32(5), int32(base.Ui32(v465)>>(uint(v439)%32)))
			__sv42, __sv42__h = base.Simd_p_i8x16_replace_lane(__sv43, __sv43__h, int32(6), int32(base.Ui32(v465)>>(uint(v436)%32)))
			__sv41, __sv41__h = base.Simd_p_i8x16_replace_lane(__sv42, __sv42__h, int32(7), v465)
			base.Simd_p_v128_store64_lane(m, v432, v468, v434, __sv41, __sv41__h)
			v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 200, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 200, 8))) = v400
			v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8)))
			v488 = int64(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8))) = v487 + v488
			v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v492 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8))) = v492 + base.I64_extend_i32_u(v431)
			v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v497 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 192, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 192, 8))) = v497 + v488
			v501 = v484
			v506 = int32(0)
			v507 = v506 - v369
			v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
			if v508&int32(16) == v506 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
				v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1476, 4)))
				v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1320, 4)))
				v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
				mBase = m.M
				v561 = m.ExcPending
				if v561 != 0 {
					return int32(0)
				} else {
					if v560 != 0 {
						v593 = int32(1)
						m.G0 = v20 + int32(160)
						return v593
					} else {
						if v384 == int32(0) {
							base.MemoryCopy(m, v378, v20+int32(80), v382)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
						v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
						v577 = int32(0)
						if v32 == v577 {
							v593 = v577
							m.G0 = v20 + int32(160)
							return v593
						} else {
							v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
							v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
							mBase = m.M
							v583 = m.ExcPending
							if v583 != 0 {
								return int32(0)
							} else {
								if v582 == int32(0) {
									v593 = v577
								} else {
									v593 = int32(1)
								}
								m.G0 = v20 + int32(160)
								return v593
							}
						}
					}
				}
			} else {
				v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
				if v513&int32(256) == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
					v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1476, 4)))
					v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1320, 4)))
					v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
					mBase = m.M
					v561 = m.ExcPending
					if v561 != 0 {
						return int32(0)
					} else {
						if v560 != 0 {
							v593 = int32(1)
							m.G0 = v20 + int32(160)
							return v593
						} else {
							if v384 == int32(0) {
								base.MemoryCopy(m, v378, v20+int32(80), v382)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
							v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
							v577 = int32(0)
							if v32 == v577 {
								v593 = v577
								m.G0 = v20 + int32(160)
								return v593
							} else {
								v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
								v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
								mBase = m.M
								v583 = m.ExcPending
								if v583 != 0 {
									return int32(0)
								} else {
									if v582 == int32(0) {
										v593 = v577
									} else {
										v593 = int32(1)
									}
									m.G0 = v20 + int32(160)
									return v593
								}
							}
						}
					}
				} else {
					if v513&int32(2048) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v513 & int32(-2049)
						v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v528 = F_my_block_write(m, l0+int32(808), v525+v507, v365+v382, l1)
						mBase = m.M
						v529 = m.ExcPending
						if v529 != 0 {
							return int32(0)
						} else {
							if v528 == int32(0) {
								if v384 == int32(0) {
									base.MemoryCopy(m, v378, v20+int32(80), v382)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
								v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
								v577 = int32(0)
								if v32 == v577 {
									v593 = v577
									m.G0 = v20 + int32(160)
									return v593
								} else {
									v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
									v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
									mBase = m.M
									v583 = m.ExcPending
									if v583 != 0 {
										return int32(0)
									} else {
										if v582 == int32(0) {
											v593 = v577
										} else {
											v593 = int32(1)
										}
										m.G0 = v20 + int32(160)
										return v593
									}
								}
							} else {
								v593 = int32(1)
								m.G0 = v20 + int32(160)
								return v593
							}
						}
					} else {
						v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v533 = v532 + v507
						v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
						v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
						v536 = v365 + v382
						if base.Ui32(v535+v536) <= base.Ui32(v534) {
							if v536 == int32(0) {
							} else {
								if v536 != 0 {
									base.MemoryCopy(m, v535, v533, v536)
								} else {
								}
								v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v542 + v536
							}
							if v384 == int32(0) {
								base.MemoryCopy(m, v378, v20+int32(80), v382)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
							v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
							v577 = int32(0)
							if v32 == v577 {
								v593 = v577
								m.G0 = v20 + int32(160)
								return v593
							} else {
								v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
								v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
								mBase = m.M
								v583 = m.ExcPending
								if v583 != 0 {
									return int32(0)
								} else {
									if v582 == int32(0) {
										v593 = v577
									} else {
										v593 = int32(1)
									}
									m.G0 = v20 + int32(160)
									return v593
								}
							}
						} else {
							v547 = F__my_b_write(m, l0+int32(808), v533, v536)
							mBase = m.M
							v548 = m.ExcPending
							if v548 != 0 {
								return int32(0)
							} else {
								if v547 == int32(0) {
									if v384 == int32(0) {
										base.MemoryCopy(m, v378, v20+int32(80), v382)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
									v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
									v577 = int32(0)
									if v32 == v577 {
										v593 = v577
										m.G0 = v20 + int32(160)
										return v593
									} else {
										v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
										v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
										mBase = m.M
										v583 = m.ExcPending
										if v583 != 0 {
											return int32(0)
										} else {
											if v582 == int32(0) {
												v593 = v577
											} else {
												v593 = int32(1)
											}
											m.G0 = v20 + int32(160)
											return v593
										}
									}
								} else {
									v593 = int32(1)
									m.G0 = v20 + int32(160)
									return v593
								}
							}
						}
					}
				}
			}
		} else {
			v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v407 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 200, 8)))
			if v407 == int64(-1) {
				v431 = v27
				v432 = v368 + v378
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 3, 1))) = uint8(v431)
				v434 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 1))) = uint8(v434)
				v436 = int32(8)
				v437 = int32(base.Ui32(v431) >> (uint(v436) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 2, 1))) = uint8(v437)
				v439 = int32(16)
				v440 = int32(base.Ui32(v431) >> (uint(v439) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 1, 1))) = uint8(v440)
				v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 200, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 12, 8))) = int64(-1)
				v465 = base.I32_wrap_i64(v443)
				v468 = int32(4)
				__sv56, __sv56__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v443) >> (uint(int64(56)) % 64))))
				__sv55, __sv55__h = base.Simd_p_i8x16_replace_lane(__sv56, __sv56__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(48))%64))))
				__sv54, __sv54__h = base.Simd_p_i8x16_replace_lane(__sv55, __sv55__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(40))%64))))
				__sv53, __sv53__h = base.Simd_p_i8x16_replace_lane(__sv54, __sv54__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(32))%64))))
				__sv52, __sv52__h = base.Simd_p_i8x16_replace_lane(__sv53, __sv53__h, v468, int32(base.Ui32(v465)>>(uint(int32(24))%32)))
				__sv51, __sv51__h = base.Simd_p_i8x16_replace_lane(__sv52, __sv52__h, int32(5), int32(base.Ui32(v465)>>(uint(v439)%32)))
				__sv50, __sv50__h = base.Simd_p_i8x16_replace_lane(__sv51, __sv51__h, int32(6), int32(base.Ui32(v465)>>(uint(v436)%32)))
				__sv49, __sv49__h = base.Simd_p_i8x16_replace_lane(__sv50, __sv50__h, int32(7), v465)
				base.Simd_p_v128_store64_lane(m, v432, v468, v434, __sv49, __sv49__h)
				v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 200, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 200, 8))) = v400
				v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8)))
				v488 = int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8))) = v487 + v488
				v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v492 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8))) = v492 + base.I64_extend_i32_u(v431)
				v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v497 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 192, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 192, 8))) = v497 + v488
				v501 = v484
				v506 = int32(0)
				v507 = v506 - v369
				v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
				if v508&int32(16) == v506 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
					v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1476, 4)))
					v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1320, 4)))
					v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
					mBase = m.M
					v561 = m.ExcPending
					if v561 != 0 {
						return int32(0)
					} else {
						if v560 != 0 {
							v593 = int32(1)
							m.G0 = v20 + int32(160)
							return v593
						} else {
							if v384 == int32(0) {
								base.MemoryCopy(m, v378, v20+int32(80), v382)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
							v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
							v577 = int32(0)
							if v32 == v577 {
								v593 = v577
								m.G0 = v20 + int32(160)
								return v593
							} else {
								v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
								v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
								mBase = m.M
								v583 = m.ExcPending
								if v583 != 0 {
									return int32(0)
								} else {
									if v582 == int32(0) {
										v593 = v577
									} else {
										v593 = int32(1)
									}
									m.G0 = v20 + int32(160)
									return v593
								}
							}
						}
					}
				} else {
					v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
					if v513&int32(256) == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
						v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1476, 4)))
						v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1320, 4)))
						v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
						mBase = m.M
						v561 = m.ExcPending
						if v561 != 0 {
							return int32(0)
						} else {
							if v560 != 0 {
								v593 = int32(1)
								m.G0 = v20 + int32(160)
								return v593
							} else {
								if v384 == int32(0) {
									base.MemoryCopy(m, v378, v20+int32(80), v382)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
								v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
								v577 = int32(0)
								if v32 == v577 {
									v593 = v577
									m.G0 = v20 + int32(160)
									return v593
								} else {
									v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
									v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
									mBase = m.M
									v583 = m.ExcPending
									if v583 != 0 {
										return int32(0)
									} else {
										if v582 == int32(0) {
											v593 = v577
										} else {
											v593 = int32(1)
										}
										m.G0 = v20 + int32(160)
										return v593
									}
								}
							}
						}
					} else {
						if v513&int32(2048) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v513 & int32(-2049)
							v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v528 = F_my_block_write(m, l0+int32(808), v525+v507, v365+v382, l1)
							mBase = m.M
							v529 = m.ExcPending
							if v529 != 0 {
								return int32(0)
							} else {
								if v528 == int32(0) {
									if v384 == int32(0) {
										base.MemoryCopy(m, v378, v20+int32(80), v382)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
									v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
									v577 = int32(0)
									if v32 == v577 {
										v593 = v577
										m.G0 = v20 + int32(160)
										return v593
									} else {
										v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
										v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
										mBase = m.M
										v583 = m.ExcPending
										if v583 != 0 {
											return int32(0)
										} else {
											if v582 == int32(0) {
												v593 = v577
											} else {
												v593 = int32(1)
											}
											m.G0 = v20 + int32(160)
											return v593
										}
									}
								} else {
									v593 = int32(1)
									m.G0 = v20 + int32(160)
									return v593
								}
							}
						} else {
							v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v533 = v532 + v507
							v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
							v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
							v536 = v365 + v382
							if base.Ui32(v535+v536) <= base.Ui32(v534) {
								if v536 == int32(0) {
								} else {
									if v536 != 0 {
										base.MemoryCopy(m, v535, v533, v536)
									} else {
									}
									v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v542 + v536
								}
								if v384 == int32(0) {
									base.MemoryCopy(m, v378, v20+int32(80), v382)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
								v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
								v577 = int32(0)
								if v32 == v577 {
									v593 = v577
									m.G0 = v20 + int32(160)
									return v593
								} else {
									v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
									v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
									mBase = m.M
									v583 = m.ExcPending
									if v583 != 0 {
										return int32(0)
									} else {
										if v582 == int32(0) {
											v593 = v577
										} else {
											v593 = int32(1)
										}
										m.G0 = v20 + int32(160)
										return v593
									}
								}
							} else {
								v547 = F__my_b_write(m, l0+int32(808), v533, v536)
								mBase = m.M
								v548 = m.ExcPending
								if v548 != 0 {
									return int32(0)
								} else {
									if v547 == int32(0) {
										if v384 == int32(0) {
											base.MemoryCopy(m, v378, v20+int32(80), v382)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
										v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
										v577 = int32(0)
										if v32 == v577 {
											v593 = v577
											m.G0 = v20 + int32(160)
											return v593
										} else {
											v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
											v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
											mBase = m.M
											v583 = m.ExcPending
											if v583 != 0 {
												return int32(0)
											} else {
												if v582 == int32(0) {
													v593 = v577
												} else {
													v593 = int32(1)
												}
												m.G0 = v20 + int32(160)
												return v593
											}
										}
									} else {
										v593 = int32(1)
										m.G0 = v20 + int32(160)
										return v593
									}
								}
							}
						}
					}
				}
			} else {
				v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
				v413 = F__ma_get_block_info(m, l0, v20+int32(8), v412, v402)
				mBase = m.M
				v416 = m.ExcPending
				if v416 != 0 {
					return int32(0)
				} else {
					if v413&int32(4) == int32(0) {
						v431 = v27
						v432 = v368 + v378
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 3, 1))) = uint8(v431)
						v434 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 1))) = uint8(v434)
						v436 = int32(8)
						v437 = int32(base.Ui32(v431) >> (uint(v436) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 2, 1))) = uint8(v437)
						v439 = int32(16)
						v440 = int32(base.Ui32(v431) >> (uint(v439) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 1, 1))) = uint8(v440)
						v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 200, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 12, 8))) = int64(-1)
						v465 = base.I32_wrap_i64(v443)
						v468 = int32(4)
						__sv64, __sv64__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v443) >> (uint(int64(56)) % 64))))
						__sv63, __sv63__h = base.Simd_p_i8x16_replace_lane(__sv64, __sv64__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(48))%64))))
						__sv62, __sv62__h = base.Simd_p_i8x16_replace_lane(__sv63, __sv63__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(40))%64))))
						__sv61, __sv61__h = base.Simd_p_i8x16_replace_lane(__sv62, __sv62__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(32))%64))))
						__sv60, __sv60__h = base.Simd_p_i8x16_replace_lane(__sv61, __sv61__h, v468, int32(base.Ui32(v465)>>(uint(int32(24))%32)))
						__sv59, __sv59__h = base.Simd_p_i8x16_replace_lane(__sv60, __sv60__h, int32(5), int32(base.Ui32(v465)>>(uint(v439)%32)))
						__sv58, __sv58__h = base.Simd_p_i8x16_replace_lane(__sv59, __sv59__h, int32(6), int32(base.Ui32(v465)>>(uint(v436)%32)))
						__sv57, __sv57__h = base.Simd_p_i8x16_replace_lane(__sv58, __sv58__h, int32(7), v465)
						base.Simd_p_v128_store64_lane(m, v432, v468, v434, __sv57, __sv57__h)
						v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 200, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 200, 8))) = v400
						v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8)))
						v488 = int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8))) = v487 + v488
						v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v492 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8))) = v492 + base.I64_extend_i32_u(v431)
						v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v497 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 192, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 192, 8))) = v497 + v488
						v501 = v484
						v506 = int32(0)
						v507 = v506 - v369
						v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
						if v508&int32(16) == v506 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
							v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1476, 4)))
							v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1320, 4)))
							v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
							mBase = m.M
							v561 = m.ExcPending
							if v561 != 0 {
								return int32(0)
							} else {
								if v560 != 0 {
									v593 = int32(1)
									m.G0 = v20 + int32(160)
									return v593
								} else {
									if v384 == int32(0) {
										base.MemoryCopy(m, v378, v20+int32(80), v382)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
									v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
									v577 = int32(0)
									if v32 == v577 {
										v593 = v577
										m.G0 = v20 + int32(160)
										return v593
									} else {
										v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
										v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
										mBase = m.M
										v583 = m.ExcPending
										if v583 != 0 {
											return int32(0)
										} else {
											if v582 == int32(0) {
												v593 = v577
											} else {
												v593 = int32(1)
											}
											m.G0 = v20 + int32(160)
											return v593
										}
									}
								}
							}
						} else {
							v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
							if v513&int32(256) == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
								v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1476, 4)))
								v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1320, 4)))
								v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
								mBase = m.M
								v561 = m.ExcPending
								if v561 != 0 {
									return int32(0)
								} else {
									if v560 != 0 {
										v593 = int32(1)
										m.G0 = v20 + int32(160)
										return v593
									} else {
										if v384 == int32(0) {
											base.MemoryCopy(m, v378, v20+int32(80), v382)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
										v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
										v577 = int32(0)
										if v32 == v577 {
											v593 = v577
											m.G0 = v20 + int32(160)
											return v593
										} else {
											v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
											v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
											mBase = m.M
											v583 = m.ExcPending
											if v583 != 0 {
												return int32(0)
											} else {
												if v582 == int32(0) {
													v593 = v577
												} else {
													v593 = int32(1)
												}
												m.G0 = v20 + int32(160)
												return v593
											}
										}
									}
								}
							} else {
								if v513&int32(2048) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v513 & int32(-2049)
									v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
									v528 = F_my_block_write(m, l0+int32(808), v525+v507, v365+v382, l1)
									mBase = m.M
									v529 = m.ExcPending
									if v529 != 0 {
										return int32(0)
									} else {
										if v528 == int32(0) {
											if v384 == int32(0) {
												base.MemoryCopy(m, v378, v20+int32(80), v382)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
											v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
											v577 = int32(0)
											if v32 == v577 {
												v593 = v577
												m.G0 = v20 + int32(160)
												return v593
											} else {
												v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
												v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
												mBase = m.M
												v583 = m.ExcPending
												if v583 != 0 {
													return int32(0)
												} else {
													if v582 == int32(0) {
														v593 = v577
													} else {
														v593 = int32(1)
													}
													m.G0 = v20 + int32(160)
													return v593
												}
											}
										} else {
											v593 = int32(1)
											m.G0 = v20 + int32(160)
											return v593
										}
									}
								} else {
									v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
									v533 = v532 + v507
									v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
									v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
									v536 = v365 + v382
									if base.Ui32(v535+v536) <= base.Ui32(v534) {
										if v536 == int32(0) {
										} else {
											if v536 != 0 {
												base.MemoryCopy(m, v535, v533, v536)
											} else {
											}
											v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v542 + v536
										}
										if v384 == int32(0) {
											base.MemoryCopy(m, v378, v20+int32(80), v382)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
										v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
										v577 = int32(0)
										if v32 == v577 {
											v593 = v577
											m.G0 = v20 + int32(160)
											return v593
										} else {
											v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
											v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
											mBase = m.M
											v583 = m.ExcPending
											if v583 != 0 {
												return int32(0)
											} else {
												if v582 == int32(0) {
													v593 = v577
												} else {
													v593 = int32(1)
												}
												m.G0 = v20 + int32(160)
												return v593
											}
										}
									} else {
										v547 = F__my_b_write(m, l0+int32(808), v533, v536)
										mBase = m.M
										v548 = m.ExcPending
										if v548 != 0 {
											return int32(0)
										} else {
											if v547 == int32(0) {
												if v384 == int32(0) {
													base.MemoryCopy(m, v378, v20+int32(80), v382)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
												v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
												v577 = int32(0)
												if v32 == v577 {
													v593 = v577
													m.G0 = v20 + int32(160)
													return v593
												} else {
													v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
													v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
													mBase = m.M
													v583 = m.ExcPending
													if v583 != 0 {
														return int32(0)
													} else {
														if v582 == int32(0) {
															v593 = v577
														} else {
															v593 = int32(1)
														}
														m.G0 = v20 + int32(160)
														return v593
													}
												}
											} else {
												v593 = int32(1)
												m.G0 = v20 + int32(160)
												return v593
											}
										}
									}
								}
							}
						}
					} else {
						v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
						if base.Ui32(int32(16777211)) < base.Ui32(v421+v32) {
							v431 = v27
							v432 = v368 + v378
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 3, 1))) = uint8(v431)
							v434 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 1))) = uint8(v434)
							v436 = int32(8)
							v437 = int32(base.Ui32(v431) >> (uint(v436) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 2, 1))) = uint8(v437)
							v439 = int32(16)
							v440 = int32(base.Ui32(v431) >> (uint(v439) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 1, 1))) = uint8(v440)
							v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 200, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 12, 8))) = int64(-1)
							v465 = base.I32_wrap_i64(v443)
							v468 = int32(4)
							__sv72, __sv72__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v443) >> (uint(int64(56)) % 64))))
							__sv71, __sv71__h = base.Simd_p_i8x16_replace_lane(__sv72, __sv72__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(48))%64))))
							__sv70, __sv70__h = base.Simd_p_i8x16_replace_lane(__sv71, __sv71__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(40))%64))))
							__sv69, __sv69__h = base.Simd_p_i8x16_replace_lane(__sv70, __sv70__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(32))%64))))
							__sv68, __sv68__h = base.Simd_p_i8x16_replace_lane(__sv69, __sv69__h, v468, int32(base.Ui32(v465)>>(uint(int32(24))%32)))
							__sv67, __sv67__h = base.Simd_p_i8x16_replace_lane(__sv68, __sv68__h, int32(5), int32(base.Ui32(v465)>>(uint(v439)%32)))
							__sv66, __sv66__h = base.Simd_p_i8x16_replace_lane(__sv67, __sv67__h, int32(6), int32(base.Ui32(v465)>>(uint(v436)%32)))
							__sv65, __sv65__h = base.Simd_p_i8x16_replace_lane(__sv66, __sv66__h, int32(7), v465)
							base.Simd_p_v128_store64_lane(m, v432, v468, v434, __sv65, __sv65__h)
							v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 200, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 200, 8))) = v400
							v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8)))
							v488 = int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8))) = v487 + v488
							v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v492 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8))) = v492 + base.I64_extend_i32_u(v431)
							v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v497 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 192, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 192, 8))) = v497 + v488
							v501 = v484
							v506 = int32(0)
							v507 = v506 - v369
							v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
							if v508&int32(16) == v506 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
								v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1476, 4)))
								v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1320, 4)))
								v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
								mBase = m.M
								v561 = m.ExcPending
								if v561 != 0 {
									return int32(0)
								} else {
									if v560 != 0 {
										v593 = int32(1)
										m.G0 = v20 + int32(160)
										return v593
									} else {
										if v384 == int32(0) {
											base.MemoryCopy(m, v378, v20+int32(80), v382)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
										v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
										v577 = int32(0)
										if v32 == v577 {
											v593 = v577
											m.G0 = v20 + int32(160)
											return v593
										} else {
											v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
											v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
											mBase = m.M
											v583 = m.ExcPending
											if v583 != 0 {
												return int32(0)
											} else {
												if v582 == int32(0) {
													v593 = v577
												} else {
													v593 = int32(1)
												}
												m.G0 = v20 + int32(160)
												return v593
											}
										}
									}
								}
							} else {
								v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
								if v513&int32(256) == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
									v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
									v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1476, 4)))
									v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1320, 4)))
									v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
									mBase = m.M
									v561 = m.ExcPending
									if v561 != 0 {
										return int32(0)
									} else {
										if v560 != 0 {
											v593 = int32(1)
											m.G0 = v20 + int32(160)
											return v593
										} else {
											if v384 == int32(0) {
												base.MemoryCopy(m, v378, v20+int32(80), v382)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
											v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
											v577 = int32(0)
											if v32 == v577 {
												v593 = v577
												m.G0 = v20 + int32(160)
												return v593
											} else {
												v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
												v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
												mBase = m.M
												v583 = m.ExcPending
												if v583 != 0 {
													return int32(0)
												} else {
													if v582 == int32(0) {
														v593 = v577
													} else {
														v593 = int32(1)
													}
													m.G0 = v20 + int32(160)
													return v593
												}
											}
										}
									}
								} else {
									if v513&int32(2048) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v513 & int32(-2049)
										v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
										v528 = F_my_block_write(m, l0+int32(808), v525+v507, v365+v382, l1)
										mBase = m.M
										v529 = m.ExcPending
										if v529 != 0 {
											return int32(0)
										} else {
											if v528 == int32(0) {
												if v384 == int32(0) {
													base.MemoryCopy(m, v378, v20+int32(80), v382)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
												v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
												v577 = int32(0)
												if v32 == v577 {
													v593 = v577
													m.G0 = v20 + int32(160)
													return v593
												} else {
													v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
													v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
													mBase = m.M
													v583 = m.ExcPending
													if v583 != 0 {
														return int32(0)
													} else {
														if v582 == int32(0) {
															v593 = v577
														} else {
															v593 = int32(1)
														}
														m.G0 = v20 + int32(160)
														return v593
													}
												}
											} else {
												v593 = int32(1)
												m.G0 = v20 + int32(160)
												return v593
											}
										}
									} else {
										v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
										v533 = v532 + v507
										v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
										v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
										v536 = v365 + v382
										if base.Ui32(v535+v536) <= base.Ui32(v534) {
											if v536 == int32(0) {
											} else {
												if v536 != 0 {
													base.MemoryCopy(m, v535, v533, v536)
												} else {
												}
												v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v542 + v536
											}
											if v384 == int32(0) {
												base.MemoryCopy(m, v378, v20+int32(80), v382)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
											v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
											v577 = int32(0)
											if v32 == v577 {
												v593 = v577
												m.G0 = v20 + int32(160)
												return v593
											} else {
												v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
												v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
												mBase = m.M
												v583 = m.ExcPending
												if v583 != 0 {
													return int32(0)
												} else {
													if v582 == int32(0) {
														v593 = v577
													} else {
														v593 = int32(1)
													}
													m.G0 = v20 + int32(160)
													return v593
												}
											}
										} else {
											v547 = F__my_b_write(m, l0+int32(808), v533, v536)
											mBase = m.M
											v548 = m.ExcPending
											if v548 != 0 {
												return int32(0)
											} else {
												if v547 == int32(0) {
													if v384 == int32(0) {
														base.MemoryCopy(m, v378, v20+int32(80), v382)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
													v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
													v577 = int32(0)
													if v32 == v577 {
														v593 = v577
														m.G0 = v20 + int32(160)
														return v593
													} else {
														v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
														v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
														mBase = m.M
														v583 = m.ExcPending
														if v583 != 0 {
															return int32(0)
														} else {
															if v582 == int32(0) {
																v593 = v577
															} else {
																v593 = int32(1)
															}
															m.G0 = v20 + int32(160)
															return v593
														}
													}
												} else {
													v593 = int32(1)
													m.G0 = v20 + int32(160)
													return v593
												}
											}
										}
									}
								}
							}
						} else {
							v427 = F_unlink_deleted_block_2(m, l0, v20+int32(8))
							mBase = m.M
							v428 = m.ExcPending
							if v428 != 0 {
								return int32(0)
							} else {
								if v427 != 0 {
									v593 = int32(1)
									m.G0 = v20 + int32(160)
									return v593
								} else {
									v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
									v431 = v429 + v32
									v432 = v368 + v378
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 3, 1))) = uint8(v431)
									v434 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 1))) = uint8(v434)
									v436 = int32(8)
									v437 = int32(base.Ui32(v431) >> (uint(v436) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 2, 1))) = uint8(v437)
									v439 = int32(16)
									v440 = int32(base.Ui32(v431) >> (uint(v439) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 1, 1))) = uint8(v440)
									v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 200, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 12, 8))) = int64(-1)
									v465 = base.I32_wrap_i64(v443)
									v468 = int32(4)
									__sv80, __sv80__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v443) >> (uint(int64(56)) % 64))))
									__sv79, __sv79__h = base.Simd_p_i8x16_replace_lane(__sv80, __sv80__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(48))%64))))
									__sv78, __sv78__h = base.Simd_p_i8x16_replace_lane(__sv79, __sv79__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(40))%64))))
									__sv77, __sv77__h = base.Simd_p_i8x16_replace_lane(__sv78, __sv78__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(32))%64))))
									__sv76, __sv76__h = base.Simd_p_i8x16_replace_lane(__sv77, __sv77__h, v468, int32(base.Ui32(v465)>>(uint(int32(24))%32)))
									__sv75, __sv75__h = base.Simd_p_i8x16_replace_lane(__sv76, __sv76__h, int32(5), int32(base.Ui32(v465)>>(uint(v439)%32)))
									__sv74, __sv74__h = base.Simd_p_i8x16_replace_lane(__sv75, __sv75__h, int32(6), int32(base.Ui32(v465)>>(uint(v436)%32)))
									__sv73, __sv73__h = base.Simd_p_i8x16_replace_lane(__sv74, __sv74__h, int32(7), v465)
									base.Simd_p_v128_store64_lane(m, v432, v468, v434, __sv73, __sv73__h)
									v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 200, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 200, 8))) = v400
									v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8)))
									v488 = int64(1)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8))) = v487 + v488
									v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v492 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8))) = v492 + base.I64_extend_i32_u(v431)
									v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v497 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 192, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 192, 8))) = v497 + v488
									v501 = v484
									v506 = int32(0)
									v507 = v506 - v369
									v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
									if v508&int32(16) == v506 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
										v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
										v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1476, 4)))
										v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1320, 4)))
										v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
										mBase = m.M
										v561 = m.ExcPending
										if v561 != 0 {
											return int32(0)
										} else {
											if v560 != 0 {
												v593 = int32(1)
												m.G0 = v20 + int32(160)
												return v593
											} else {
												if v384 == int32(0) {
													base.MemoryCopy(m, v378, v20+int32(80), v382)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
												v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
												v577 = int32(0)
												if v32 == v577 {
													v593 = v577
													m.G0 = v20 + int32(160)
													return v593
												} else {
													v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
													v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
													mBase = m.M
													v583 = m.ExcPending
													if v583 != 0 {
														return int32(0)
													} else {
														if v582 == int32(0) {
															v593 = v577
														} else {
															v593 = int32(1)
														}
														m.G0 = v20 + int32(160)
														return v593
													}
												}
											}
										}
									} else {
										v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
										if v513&int32(256) == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = int32(1)
											v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
											v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1476, 4)))
											v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 1320, 4)))
											v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
											mBase = m.M
											v561 = m.ExcPending
											if v561 != 0 {
												return int32(0)
											} else {
												if v560 != 0 {
													v593 = int32(1)
													m.G0 = v20 + int32(160)
													return v593
												} else {
													if v384 == int32(0) {
														base.MemoryCopy(m, v378, v20+int32(80), v382)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
													v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
													v577 = int32(0)
													if v32 == v577 {
														v593 = v577
														m.G0 = v20 + int32(160)
														return v593
													} else {
														v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
														v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
														mBase = m.M
														v583 = m.ExcPending
														if v583 != 0 {
															return int32(0)
														} else {
															if v582 == int32(0) {
																v593 = v577
															} else {
																v593 = int32(1)
															}
															m.G0 = v20 + int32(160)
															return v593
														}
													}
												}
											}
										} else {
											if v513&int32(2048) != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v513 & int32(-2049)
												v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
												v528 = F_my_block_write(m, l0+int32(808), v525+v507, v365+v382, l1)
												mBase = m.M
												v529 = m.ExcPending
												if v529 != 0 {
													return int32(0)
												} else {
													if v528 == int32(0) {
														if v384 == int32(0) {
															base.MemoryCopy(m, v378, v20+int32(80), v382)
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
														v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
														v577 = int32(0)
														if v32 == v577 {
															v593 = v577
															m.G0 = v20 + int32(160)
															return v593
														} else {
															v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
															v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
															mBase = m.M
															v583 = m.ExcPending
															if v583 != 0 {
																return int32(0)
															} else {
																if v582 == int32(0) {
																	v593 = v577
																} else {
																	v593 = int32(1)
																}
																m.G0 = v20 + int32(160)
																return v593
															}
														}
													} else {
														v593 = int32(1)
														m.G0 = v20 + int32(160)
														return v593
													}
												}
											} else {
												v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
												v533 = v532 + v507
												v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4)))
												v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
												v536 = v365 + v382
												if base.Ui32(v535+v536) <= base.Ui32(v534) {
													if v536 == int32(0) {
													} else {
														if v536 != 0 {
															base.MemoryCopy(m, v535, v533, v536)
														} else {
														}
														v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 848, 4))) = v542 + v536
													}
													if v384 == int32(0) {
														base.MemoryCopy(m, v378, v20+int32(80), v382)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
													v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
													v577 = int32(0)
													if v32 == v577 {
														v593 = v577
														m.G0 = v20 + int32(160)
														return v593
													} else {
														v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
														v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
														mBase = m.M
														v583 = m.ExcPending
														if v583 != 0 {
															return int32(0)
														} else {
															if v582 == int32(0) {
																v593 = v577
															} else {
																v593 = int32(1)
															}
															m.G0 = v20 + int32(160)
															return v593
														}
													}
												} else {
													v547 = F__my_b_write(m, l0+int32(808), v533, v536)
													mBase = m.M
													v548 = m.ExcPending
													if v548 != 0 {
														return int32(0)
													} else {
														if v547 == int32(0) {
															if v384 == int32(0) {
																base.MemoryCopy(m, v378, v20+int32(80), v382)
															} else {
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
															v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
															v577 = int32(0)
															if v32 == v577 {
																v593 = v577
																m.G0 = v20 + int32(160)
																return v593
															} else {
																v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 200, 8)))
																v582 = F_update_backward_delete_link_2(m, l0, v501, v581)
																mBase = m.M
																v583 = m.ExcPending
																if v583 != 0 {
																	return int32(0)
																} else {
																	if v582 == int32(0) {
																		v593 = v577
																	} else {
																		v593 = int32(1)
																	}
																	m.G0 = v20 + int32(160)
																	return v593
																}
															}
														} else {
															v593 = int32(1)
															m.G0 = v20 + int32(160)
															return v593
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
	}
}
func F_ma_crypt_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2132, 4)))
	if v3 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(92))), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2132, 4)))
		F_my_free(m, v12)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2132, 4))) = int32(0)
			return
		}
	} else {
		return
	}
}
func F_ma_killed_in_mariadb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 32, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 10404, 4)))
	return base.B2i32(v4 != int32(0))
}
