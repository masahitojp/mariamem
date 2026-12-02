package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_translog_get_horizon(m *base.Module) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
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
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int64
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	v4 = int32(27392998)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	v9 = v5*int32(1048800) + int32(20051232)
	v10 = F___pthread_mutex_lock(m, v9)
	mBase = m.M
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
	if v12 != v5 {
		v15 = v9
		for {
			v17 = F___pthread_mutex_unlock(m, v15)
			mBase = m.M
			v18 = int32(27392998)
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
			v23 = v19*int32(1048800) + int32(20051232)
			v24 = F___pthread_mutex_lock(m, v23)
			mBase = m.M
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
			if v19 != v26 {
				v15 = v23
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
	v37 = F___pthread_mutex_unlock(m, v34+int32(1048704))
	mBase = m.M
	return v32
}
func F_translog_get_total_chunk_length(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	v6 = l0 + l1
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
	switch int32(base.Ui32(v7)>>(uint(int32(6))%32)) - int32(1) {
	case 0:
		v53 = v7 & int32(63) * int32(40)
		v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 18999348, 2))))
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 18999344, 4)))
		if v55 == int32(3) {
			v101 = v54 + int32(3)
		} else {
			v61 = v54 + int32(3)
			v64 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(18999344))), 20, 2))))
			if v64 <= int32(0) {
				v101 = v61
			} else {
				v70 = v6 + int32(3)
				v71 = v61
				v72 = v64
				for {
					v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
					v76 = int32(base.Ui32(v74) >> (uint(int32(6)) % 32))
					v78 = v76 + int32(2)
					if v74 == int32(0) {
						v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 1, 1))))
						if v83 == int32(1) {
							v86 = v76 + int32(9)
						} else {
							v86 = v78
						}
						v87 = v86
					} else {
						v87 = v78
					}
					v91 = v87 + v71 - int32(7)
					v93 = v72 - int32(1)
					if v93 != 0 {
						v70 = v87 + v70
						v71 = v91
						v72 = v93
						continue
					} else {
						break
					}
					break
				}
				v101 = v91
			}
		}
	case 1:
		v101 = int32(8192) - l1
	case 2:
		v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1, 2))))
		v101 = v96 + int32(3)
	default:
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 3, 1))))
		switch v14 - int32(251) {
		case 0:
			v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 2))))
			v34 = v6 + int32(6)
			v35 = v19
		case 1:
			v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 2))))
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(6))), 0, 1))))
			v34 = v6 + int32(7)
			v35 = v22 | v25<<(uint(int32(16))%32)
		case 2:
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			v34 = v6 + int32(8)
			v35 = v31
		case 3, 4:
			v34 = v6 + int32(3)
			v35 = int32(0)
		default:
			v34 = v6 + int32(4)
			v35 = v14
		}
		v38 = v34 - v6 + int32(2)
		v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
		if v39 != 0 {
			v101 = v38 + v39
		} else {
			v41 = int32(65535)
			v43 = v35 + v38&v41
			v47 = (int32(8192) - l1) & v41
			if base.Ui32(v43) < base.Ui32(v47) {
				v49 = v43
			} else {
				v49 = v47
			}
			v101 = v49
		}
	}
	return v101 & int32(65535)
}
func F_translog_soft_sync(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	v1 = l0
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393428, 0, 1))) = uint8(v1)
	return
}
func F_translog_start_buffer(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int64
	_ = v1
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v11 int64
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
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
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v136 int32
	_ = v136
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	v1 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 20051144, 0, 8))) = v1
	v7, v7__h = 0x0, 0x0
	base.Simd_p_v128_store(m, int32(20051104), int32(0), v7, v7__h)
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 20051128, 0, 8))) = v1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 20051120, 0, 8))) = v11
	v17 = int32(19002488)
	v20 = F___pthread_rwlock_tryrdlock(m, v17)
	mBase = m.M
	if v20 != int32(10) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002452, 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v91 = int32(19002488)
	goto L27
L2:
	;
	goto L1
L3:
	;
	v25 = int32(-100)
	goto L4
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 0, 4)))
	if v27 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v40 = F___pthread_rwlock_tryrdlock(m, v17)
	mBase = m.M
	if v40 != int32(10) {
		goto L2
	} else {
		goto L12
	}
L6:
	;
	goto L5
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 4, 4)))
	if v30 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v31 = base.AtomicFence(m)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 0, 4)))
	if v32 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 4, 4)))
	if v35 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v36 = base.AtomicFence(m)
	v38 = v25 + int32(2)
	if v38 != 0 {
		v25 = v38
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L6
L12:
	;
	goto L13
L13:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 0, 4)))
	v47 = int32(2147483647)
	if v46&v47 != v47 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L2
L15:
	;
	v82 = F___pthread_rwlock_tryrdlock(m, v17)
	mBase = m.M
	if v82 == int32(10) {
		goto L13
	} else {
		goto L25
	}
L16:
	;
	goto L17
L17:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 4, 4)))
	v58 = base.AtomicRmwCmpxchg32(m, v17, int32(4), v54, v54+int32(1))
	if v54 != v58 {
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v60 = int32(-1)
	v62 = base.AtomicRmwCmpxchg32(m, v17, int32(0), v46, v60)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 8, 4)))
	v65 = F___timedwait(m, v17, v60)
	mBase = m.M
	goto L20
L19:
	;
	goto L18
L20:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 4, 4)))
	v73 = base.AtomicRmwCmpxchg32(m, v17, int32(4), v69, v69-int32(1))
	if v69 != v73 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	if v65 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	if v65 != int32(27) {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	goto L15
L25:
	;
	goto L14
L26:
	;
	v125 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 20051224, 0, 1))) = uint8(v125)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 20051160, 0, 4))) = v90
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 20051152, 0, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))) = uint8(v125)
	v136 = int32(19002528)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392984, 0, 4))) = v136
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392999, 0, 1))) = uint8(v125)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27392992, 0, 2))) = uint16(v125)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393000, 0, 1))) = uint8(v125)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392994, 0, 4))) = v125
	v153 = int32(27392932)
	v154 = F___pthread_mutex_lock(m, v153)
	mBase = m.M
	v155 = int32(27392928)
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392928, 0, 1))))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 20051228, 0, 4)))
	v162 = v157 | int32(1)<<(uint(v160)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392928, 0, 1))) = uint8(v162)
	v165 = F___pthread_mutex_unlock(m, v153)
	mBase = m.M
	return
L27:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 4, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19002488, 0, 4)))
	v103 = int32(1)
	v107 = v102 & int32(2147483647)
	if v107 != v103 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v114 != 0 {
		goto L36
	} else {
		goto L37
	}
L29:
	;
	v110 = v102 - v103
	goto L31
L30:
	;
	v110 = int32(0)
	goto L31
L31:
	;
	if v107 != int32(2147483647) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v114 = v110
	goto L34
L33:
	;
	v114 = int32(0)
	goto L34
L34:
	;
	v116 = base.AtomicRmwCmpxchg32(m, v91, int32(0), v102, v114)
	if v116 != v102 {
		goto L27
	} else {
		goto L35
	}
L35:
	;
	goto L28
L36:
	;
	goto L26
L37:
	;
	v118 = int32(0)
	if base.B2i32(v101 == v118)&base.B2i32(v118 <= v102) != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	F___wasilibc_futex_wake_wasix(m, v91, v107)
	mBase = m.M
	goto L36
}
func F_translog_write_variable_record_chunk2_page(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int64
	_ = v137
	var v140 int32
	_ = v140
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
	var v152 int32
	_ = v152
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v18 = F_translog_page_next(m, l1, l2, v14+int32(12))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
		if v22 == int32(0) {
			v72 = v18
			if v72 != 0 {
				v152 = int32(1)
			} else {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
				v76 = int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v76)
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
				v79 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v78 + v79
				v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v82 + int64(1)
				v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))))
				v88 = v86 + v79
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))) = uint16(v88)
				v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 31, 1))))
				if v90 == int32(0) {
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1048624, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1048624, 4))) = v94 + int32(1)
				} else {
				}
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19001938, 0, 2))))
				v107 = v101
				v109 = v99
				for {
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v117 = v114 + v109<<(uint(int32(3))%32)
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
					if base.Ui32(v107) < base.Ui32(v119) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v107 + v118
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = v119 - v107
						v127 = v107
						v128 = v109
					} else {
						v127 = v119
						v128 = v109 + int32(1)
					}
					if v127 != 0 {
						if v127 != 0 {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
							base.MemoryCopy(m, v129, v118, v127)
						} else {
						}
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v131 + v127
						v135 = v107 - v127
					} else {
						v135 = v107
					}
					if v135 != 0 {
						v107 = v135
						v109 = v128
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v128
				v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v137 + base.I64_extend_i32_u(v101)
				v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))))
				v141 = v140 + v101
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))) = uint16(v141)
				v143 = int32(0)
				v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 31, 1))))
				if v144 != 0 {
					v152 = v143
				} else {
					v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
					v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1048624, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1048624, 4))) = v146 + v101
					v152 = v143
				}
			}
			m.G0 = v14 + int32(16)
			return v152
		} else {
			v26 = v22 + int32(1048704)
			v27 = F___pthread_mutex_lock(m, v26)
			mBase = m.M
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048688, 4)))
			v30 = v28 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1048688, 4))) = v30
			if v30 == int32(0) {
				v35 = v22 + int32(1048636)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				if v37 == int32(0) {
					v41 = F___private_cond_signal(m, v35, int32(-1))
					mBase = m.M
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
					if v42 != 0 {
						v44 = v22 + int32(1048644)
						for {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
							v51 = base.AtomicRmwCmpxchg32(m, v44, int32(0), v47, v47+int32(1))
							if v47 != v51 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v44, int32(2147483647))
						mBase = m.M
					} else {
					}
				}
			} else {
			}
			v61 = int32(1)
			v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 13, 1))))
			v64 = v62 + v61
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 13, 1))) = uint8(v64)
			if v18 == int32(0) {
				v68 = F_translog_buffer_flush(m, v22)
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					return int32(0)
				} else {
					v70 = v68
					v71 = F___pthread_mutex_unlock(m, v26)
					mBase = m.M
					v72 = v70
					if v72 != 0 {
						v152 = int32(1)
					} else {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
						v76 = int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v76)
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
						v79 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v78 + v79
						v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v82 + int64(1)
						v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))))
						v88 = v86 + v79
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))) = uint16(v88)
						v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 31, 1))))
						if v90 == int32(0) {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1048624, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1048624, 4))) = v94 + int32(1)
						} else {
						}
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19001938, 0, 2))))
						v107 = v101
						v109 = v99
						for {
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v117 = v114 + v109<<(uint(int32(3))%32)
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
							if base.Ui32(v107) < base.Ui32(v119) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v107 + v118
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = v119 - v107
								v127 = v107
								v128 = v109
							} else {
								v127 = v119
								v128 = v109 + int32(1)
							}
							if v127 != 0 {
								if v127 != 0 {
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
									base.MemoryCopy(m, v129, v118, v127)
								} else {
								}
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v131 + v127
								v135 = v107 - v127
							} else {
								v135 = v107
							}
							if v135 != 0 {
								v107 = v135
								v109 = v128
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v128
						v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v137 + base.I64_extend_i32_u(v101)
						v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))))
						v141 = v140 + v101
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))) = uint16(v141)
						v143 = int32(0)
						v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 31, 1))))
						if v144 != 0 {
							v152 = v143
						} else {
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1048624, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1048624, 4))) = v146 + v101
							v152 = v143
						}
					}
					m.G0 = v14 + int32(16)
					return v152
				}
			} else {
				v70 = v61
				v71 = F___pthread_mutex_unlock(m, v26)
				mBase = m.M
				v72 = v70
				if v72 != 0 {
					v152 = int32(1)
				} else {
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
					v76 = int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v76)
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
					v79 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v78 + v79
					v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v82 + int64(1)
					v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))))
					v88 = v86 + v79
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))) = uint16(v88)
					v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 31, 1))))
					if v90 == int32(0) {
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1048624, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1048624, 4))) = v94 + int32(1)
					} else {
					}
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 19001938, 0, 2))))
					v107 = v101
					v109 = v99
					for {
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v117 = v114 + v109<<(uint(int32(3))%32)
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
						if base.Ui32(v107) < base.Ui32(v119) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v107 + v118
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = v119 - v107
							v127 = v107
							v128 = v109
						} else {
							v127 = v119
							v128 = v109 + int32(1)
						}
						if v127 != 0 {
							if v127 != 0 {
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
								base.MemoryCopy(m, v129, v118, v127)
							} else {
							}
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v131 + v127
							v135 = v107 - v127
						} else {
							v135 = v107
						}
						if v135 != 0 {
							v107 = v135
							v109 = v128
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v128
					v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v137 + base.I64_extend_i32_u(v101)
					v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))))
					v141 = v140 + v101
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))) = uint16(v141)
					v143 = int32(0)
					v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 31, 1))))
					if v144 != 0 {
						v152 = v143
					} else {
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1048624, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1048624, 4))) = v146 + v101
						v152 = v143
					}
				}
				m.G0 = v14 + int32(16)
				return v152
			}
		}
	}
}
