package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___wasilibc_nocwd___wasilibc_rmdirat(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	v3 = F_strlen(m, l1)
	mBase = m.M
	v4 = m.Wasi_snapshot_preview1.Path_remove_directory(m, l0, l1, v3)
	mBase = m.M
	v6 = v4 & int32(65535)
	if v6 == int32(0) {
		return int32(0)
	} else {
		v11 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v6
		return int32(-1)
	}
}
func F___wasilibc_nocwd___wasilibc_unlinkat(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	v3 = F_strlen(m, l1)
	mBase = m.M
	v4 = m.Wasi_snapshot_preview1.Path_unlink_file(m, l0, l1, v3)
	mBase = m.M
	v6 = v4 & int32(65535)
	if v6 == int32(0) {
		return int32(0)
	} else {
		v11 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v6
		return int32(-1)
	}
}
func F_wcschr(m *base.Module, l0 int32) int32 {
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
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	if l0 != 0 {
		v6 = int32(8960332)
		for {
			v9 = v6 + int32(4)
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			if l0 != v10 {
				v13 = v10
			} else {
				v13 = int32(0)
			}
			if v13 != 0 {
				v6 = v9
				continue
			} else {
				break
			}
			break
		}
		if v10 != 0 {
			v15 = v9
		} else {
			v15 = int32(0)
		}
		return v15
	} else {
		v21 = int32(0)
		for {
			v25 = v21 + int32(4)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(8960336)+v21)), 0, 4)))
			if v26 != 0 {
				v21 = v25
				continue
			} else {
				break
			}
			break
		}
		return (v25-int32(4))>>(uint(int32(2))%32)<<(uint(int32(2))%32) + int32(8960336)
	}
}
func F_wqueue_release_one_locktype_from_queue(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v86 int32
	_ = v86
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 84, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 140, 4)))
	if v8 != int32(1) {
		v13 = v7
		v14 = int32(0)
		for {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 84, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 140, 4)))
			if v17 == int32(1) {
				if v14 != 0 {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 84, 4))) = v20
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4))) = v13
					v53 = v13
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 84, 4))) = v13
					v53 = v13
				}
			} else {
				v25 = v13 + int32(4)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
				if v27 == int32(0) {
					v31 = F___private_cond_signal(m, v25, int32(1))
					mBase = m.M
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
					if v32 != 0 {
						v34 = v13 + int32(12)
						for {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
							v41 = base.AtomicRmwCmpxchg32(m, v34, int32(0), v37, v37+int32(1))
							if v37 != v41 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v34, int32(1))
						mBase = m.M
					} else {
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 84, 4))) = int32(0)
				v53 = v14
			}
			if v13 != v6 {
				v13 = v16
				v14 = v53
				continue
			} else {
				break
			}
			break
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v53
		return
	} else {
		v57 = v7 + int32(4)
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
		if v59 == int32(0) {
			v63 = F___private_cond_signal(m, v57, int32(1))
			mBase = m.M
		} else {
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4)))
			if v64 != 0 {
				v66 = v7 + int32(12)
				for {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
					v73 = base.AtomicRmwCmpxchg32(m, v66, int32(0), v69, v69+int32(1))
					if v69 != v73 {
						continue
					} else {
						break
					}
					break
				}
				F___wasilibc_futex_wake_wasix(m, v66, int32(1))
				mBase = m.M
			} else {
			}
		}
		if v7 == v6 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
		} else {
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 84, 4))) = v86
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4))) = int32(0)
		return
	}
}
func F_write_full_pages(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int64
	_ = v61
	var v64 int64
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v88 int64
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v96 int64
	_ = v96
	var v98 int64
	_ = v98
	var v102 int32
	_ = v102
	var v103 int64
	_ = v103
	var v104 int64
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v159 int64
	_ = v159
	var v173 int64
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v190 int32
	_ = v190
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2128, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1464, 4)))
	v26 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1117, 1))) = uint8(v26)
	v28 = base.I64_extend_i32_u(v25)
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v33 = v28 * (v29 + base.I64_extend_i32_u(v30))
	if l4 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v190
L2:
	;
	v36 = v25 - v24 - int32(12)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	v47 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(48)) % 64)))
	v50 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v55 = l2
	v56 = l3
	v57 = l4
	v61 = v33
	v64 = v29
	v65 = v30
	v67 = v52
	goto L5
L3:
	;
	v159 = v33
	goto L4
L4:
	;
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 8)))
	if base.Ui64(v173) < base.Ui64(v159) {
		goto L34
	} else {
		goto L35
	}
L5:
	;
	if v65 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v159 = v103
	goto L4
L7:
	;
	v107 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 7, 1))) = uint8(v107)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 3, 4))) = base.I32_wrap_i64(l1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))) = uint8(v47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 2))) = uint16(v50)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2128, 4)))
	if v112 != 0 {
		goto L19
	} else {
		goto L20
	}
L8:
	;
	v102 = v55
	v103 = v61
	v104 = v64
	v105 = v65 - int32(1)
	v106 = v67
	goto L7
L9:
	;
	goto L10
L10:
	;
	v78 = v67 - int32(1)
	if v78 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	F__ma_set_fatal_error(m, l0, int32(127))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 24, 8)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4)))
	v91 = v89 - int32(1)
	v96 = (v88 + base.I64_extend_i32_u(v91) + int64(1)) * v28
	if base.Ui64(v96) < base.Ui64(v61) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	return int32(0)
L15:
	;
	return int32(1)
L16:
	;
	v98 = v61
	goto L18
L17:
	;
	v98 = v96
	goto L18
L18:
	;
	v102 = v55 + int32(24)
	v103 = v98
	v104 = v88
	v105 = v91
	v106 = v78
	goto L7
L19:
	;
	base.MemoryFill(m, v39+int32(8), int32(0), v112)
	goto L21
L20:
	;
	goto L21
L21:
	;
	if base.Ui32(v36) < base.Ui32(v57) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v116 = v36
	goto L24
L23:
	;
	v116 = v57
	goto L24
L24:
	;
	if v116 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2128, 4)))
	base.MemoryCopy(m, v39+v117+int32(8), v56, v116)
	goto L27
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(v36) <= base.Ui32(v57) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v133 = int32(1)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1196, 4)))
	v135 = int32(0)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1484, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 80, 8)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 72, 4)))
	v145 = F_pagecache_write_part(m, v134, l0+int32(768), v104, v135, v39, v136, v135, v133, v135, v135, v142, v135, v144)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L14
	} else {
		goto L31
	}
L29:
	;
	v123 = v36 - v116
	v125 = v123 + int32(4)
	if v125 == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	base.MemoryFill(m, v39+v25-int32(4)-v123, int32(0), v125)
	goto L28
L31:
	;
	if v145 != 0 {
		v190 = v133
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v150 = v57 - v116
	if v150 != 0 {
		v55 = v102
		v56 = v56 + v36
		v57 = v150
		v61 = v103
		v64 = v104 + int64(1)
		v65 = v105
		v67 = v106
		goto L5
	} else {
		goto L33
	}
L33:
	;
	goto L6
L34:
	;
	v176 = F__ma_set_share_data_file_length(m, l0, v159)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L14
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v190 = int32(0)
	goto L1
L37:
	;
	if v176 != 0 {
		v190 = int32(1)
		goto L1
	} else {
		goto L38
	}
L38:
	;
	goto L36
}
