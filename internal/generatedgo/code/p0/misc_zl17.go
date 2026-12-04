package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL17client_stats_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(14932)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18766016)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(14933)
	return int32(0)
}
func F__ZL17cmp_ror_scan_infoPKvS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v9 int32
	_ = v9
	var v11 float64
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v17 float64
	_ = v17
	var v20 int32
	_ = v20
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 100, 4)))
	v11 = base.F64_mul(base.F64_convert_i64_u(v7), base.F64_convert_i32_s(v9))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 100, 4)))
	v17 = base.F64_mul(base.F64_convert_i64_u(v13), base.F64_convert_i32_s(v15))
	if base.F64_lt(v11, v17) != 0 {
		v20 = int32(-1)
	} else {
		v20 = base.F64_ne(v11, v17)
	}
	return v20
}
func F__ZL17do_copy_timestampPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))))
	if v2&v4 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 468, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			return
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		m.T0[v11].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZL17emb_fetch_lengthsPmPPcj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	if l2 == int32(0) {
	} else {
		v10 = int32(2)
		v11 = l2 << (uint(v10) % 32)
		v13 = v11 - int32(4)
		v19 = (int32(base.Ui32(v13)>>(uint(v10)%32)) + int32(1)) & int32(3)
		if v19 == int32(0) {
			v44 = l0
			v46 = l1
		} else {
			v24 = l0
			v26 = l1
			v28 = v19 << (uint(int32(2)) % 32)
			for {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				if v31 != 0 {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31-int32(4))), 0, 4)))
					v36 = v34
				} else {
					v36 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v36
				v38 = int32(4)
				v39 = v24 + v38
				v41 = v26 + v38
				v43 = v28 - v38
				if v43 != 0 {
					v24 = v39
					v26 = v41
					v28 = v43
					continue
				} else {
					break
				}
				break
			}
			v44 = v39
			v46 = v41
		}
		if base.Ui32(v13) < base.Ui32(int32(12)) {
		} else {
			v54 = v44
			v56 = v46
			for {
				v61 = int32(0)
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
				if v63 != 0 {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63-int32(4))), 0, 4)))
					v67 = v66
				} else {
					v67 = v61
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v67
				v69 = int32(4)
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v69)), 0, 4)))
				if v73 != 0 {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73-int32(4))), 0, 4)))
					v77 = v76
				} else {
					v77 = v61
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v69)), 0, 4))) = v77
				v80 = int32(8)
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v80)), 0, 4)))
				if v84 != 0 {
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84-int32(4))), 0, 4)))
					v88 = v87
				} else {
					v88 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v80)), 0, 4))) = v88
				v90 = int32(12)
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v90)), 0, 4)))
				if v94 != 0 {
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94-int32(4))), 0, 4)))
					v98 = v97
				} else {
					v98 = v61
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v90)), 0, 4))) = v98
				v100 = int32(16)
				v103 = v56 + v100
				if v103 != l1+v11 {
					v54 = v54 + v100
					v56 = v103
					continue
				} else {
					break
				}
				break
			}
		}
	}
	return
}
func F__ZL17field_conv_memcpyP5FieldS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v4 == v5 {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
			} else {
				base.MemoryCopy(m, v4, v5, v9)
			}
			return int32(0)
		}
	}
}
func F__ZL17free_embedded_thdP8st_mysql(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v153 int64
	_ = v153
	var v155 int32
	_ = v155
	var v156 int64
	_ = v156
	var v159 int64
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	v7 = m.G1
	v9 = v7 + int32(372)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
	v12 = int32(27402808)
	v15 = F___pthread_rwlock_trywrlock(m, v12)
	mBase = m.M
	if v15 != int32(10) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v82 != 0 {
		goto L26
	} else {
		goto L27
	}
L2:
	;
	goto L1
L3:
	;
	v20 = int32(-100)
	goto L4
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	if v22 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v35 = F___pthread_rwlock_trywrlock(m, v12)
	mBase = m.M
	if v35 != int32(10) {
		goto L2
	} else {
		goto L12
	}
L6:
	;
	goto L5
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	if v25 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v26 = base.AtomicFence(m)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	if v27 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	if v30 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v31 = base.AtomicFence(m)
	v33 = v20 + int32(2)
	if v33 != 0 {
		v20 = v33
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
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	if v41 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L2
L15:
	;
	v75 = F___pthread_rwlock_trywrlock(m, v12)
	mBase = m.M
	if v75 == int32(10) {
		goto L13
	} else {
		goto L25
	}
L16:
	;
	goto L17
L17:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v51 = base.AtomicRmwCmpxchg32(m, v12, int32(4), v47, v47+int32(1))
	if v47 != v51 {
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v54 = v41 | int32(-2147483648)
	v56 = base.AtomicRmwCmpxchg32(m, v12, int32(0), v41, v54)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 8, 4)))
	v58 = F___timedwait(m, v12, v54)
	mBase = m.M
	goto L20
L19:
	;
	goto L18
L20:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v66 = base.AtomicRmwCmpxchg32(m, v12, int32(4), v62, v62-int32(1))
	if v62 != v66 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	if v58 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	if v58 != int32(27) {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v81
	goto L28
L27:
	;
	goto L28
L28:
	;
	if v81 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4))) = v84
	goto L31
L30:
	;
	goto L31
L31:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 8))) = int64(0)
	v88 = int32(27402808)
	goto L33
L32:
	;
	v122 = v11 + int32(556)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
	if v123 != 0 {
		goto L45
	} else {
		goto L46
	}
L33:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	v100 = int32(1)
	v104 = v99 & int32(2147483647)
	if v104 != v100 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v111 != 0 {
		goto L42
	} else {
		goto L43
	}
L35:
	;
	v107 = v99 - v100
	goto L37
L36:
	;
	v107 = int32(0)
	goto L37
L37:
	;
	if v104 != int32(2147483647) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v111 = v107
	goto L40
L39:
	;
	v111 = int32(0)
	goto L40
L40:
	;
	v113 = base.AtomicRmwCmpxchg32(m, v88, int32(0), v99, v111)
	if v113 != v99 {
		goto L33
	} else {
		goto L41
	}
L41:
	;
	goto L34
L42:
	;
	goto L32
L43:
	;
	v115 = int32(0)
	if base.B2i32(v98 == v115)&base.B2i32(v115 <= v99) != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	F___wasilibc_futex_wake_wasix(m, v88, v104)
	mBase = m.M
	goto L42
L45:
	;
	v126 = v123
	goto L48
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 560, 4))) = v122
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 552, 4)))
	F_free_rows(m, v143)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L50
	} else {
		goto L53
	}
L48:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = v131
	F_free_rows(m, v126)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L47
L50:
	;
	return
L51:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	if v135 != 0 {
		v126 = v135
		goto L48
	} else {
		goto L52
	}
L52:
	;
	goto L49
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 552, 4))) = int32(0)
	F__Z15set_current_thdP3THD(m, v11)
	mBase = m.M
	v151 = F__my_thread_var(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7396, 4))) = v151
	v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 120, 8))) = v153
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7396, 4)))
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10320, 8)))
	if v156 == int64(0) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 4, 4)))
	m.T0[v182].(func(*base.Module, int32))(m, v11)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L50
	} else {
		goto L62
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10328, 4))) = int32(0)
	v166 = F___pthread_self_internal(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10308, 4))) = v166
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521872, 0, 4)))
	F_my_get_stack_bounds(m, v11+int32(5428), v163+int32(108), v173)
	mBase = m.M
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 576, 4)))
	if v175 != 0 {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10320, 8))) = v159
	v163 = v155
	goto L55
L57:
	;
	goto L58
L58:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 128, 8))) = v156
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7396, 4)))
	v163 = v162
	goto L55
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 660, 4))) = v11
	goto L61
L60:
	;
	goto L61
L61:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7396, 4)))
	F_thr_lock_info_init(m, v11+int32(5192), v179)
	mBase = m.M
	goto L54
L62:
	;
	v185 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4))) = v185
	if v11 != v10 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v189 = v10
	goto L65
L64:
	;
	v189 = v185
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v189
	return
}
func F__ZL17fts_zip_read_wordP9fts_zip_tP12fts_string_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v202 int64
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v233 int32
	_ = v233
	var v253 int32
	_ = v253
	var v262 int32
	_ = v262
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v3
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v18 != 0 {
		v253 = v3
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8676013), int32(8574850), int32(175))
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L33
	} else {
		goto L66
	}
L2:
	;
	m.G0 = v12 + int32(16)
	return v253
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v12 + int32(14)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = int32(2)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v27 != 0 {
		v166 = v27
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v253 = v19
	goto L2
L5:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+int32(8))), 0, 4)))
	if v176 != 0 {
		goto L48
	} else {
		goto L49
	}
L6:
	;
	v32 = v3
	goto L9
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8756742), int32(8702357), int32(650))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L33
	} else {
		goto L47
	}
L8:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8676013), int32(8574850), int32(175))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L33
	} else {
		goto L46
	}
L9:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	if v38 == int32(0) {
		goto L4
	} else {
		goto L11
	}
L10:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872262), int32(8702357), int32(619))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L33
	} else {
		goto L45
	}
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	if v41 != 0 {
		v109 = v37
		v111 = v32
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	v113 = F_inflate(m, v109, v111)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L33
	} else {
		goto L34
	}
L14:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v42 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(8))), 0, 4)))
	if base.Ui32(v46) <= base.Ui32(v42) {
		goto L12
	} else {
		goto L18
	}
L16:
	;
	v80 = v37
	v83 = int32(0)
	goto L17
L17:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(8))), 0, 4)))
	if base.Ui32(v87) <= base.Ui32(v83) {
		goto L27
	} else {
		goto L28
	}
L18:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	v51 = v42 - int32(1)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v49*v51)), 0, 4)))
	if v54 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	if base.Ui32(v68) <= base.Ui32(v51) {
		goto L8
	} else {
		goto L23
	}
L20:
	;
	F_dlfree(m, v54)
	mBase = m.M
	goto L19
L21:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v58 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v62 = F_malloc_usable_size(m, v54)
	mBase = m.M
	v65 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v62))
	goto L20
L23:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4)))
	if v70 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
	base.MemoryCopy(m, v71+v51*v70, v12+int32(8), v70)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v80 = v77
	v83 = v78
	goto L17
L27:
	;
	v109 = v80
	v111 = int32(4)
	goto L13
L28:
	;
	goto L29
L29:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v91*v83)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v94
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(v98) <= base.Ui32(v99) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v102 = v101
	goto L32
L31:
	;
	v102 = int32(336)
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4))) = v102
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v104 + int32(1)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v109 = v108
	v111 = v32
	goto L13
L33:
	;
	return int32(0)
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v113
	switch v113 + int32(5) {
	case 0, 6:
		goto L36
	default:
		goto L37
	case 5:
		goto L38
	}
L35:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v146 == int32(0) {
		v32 = v111
		goto L9
	} else {
		goto L44
	}
L36:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v143 = F_inflateEnd(m, v142)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L33
	} else {
		goto L43
	}
L37:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702357), int32(668))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L33
	} else {
		goto L42
	}
L38:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16, 4)))
	if v121 != 0 {
		goto L35
	} else {
		goto L39
	}
L39:
	;
	v122 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))))
	if v122 <= int32(0) {
		goto L35
	} else {
		goto L40
	}
L40:
	;
	if base.Ui32(int32(337)) <= base.Ui32(v122) {
		goto L7
	} else {
		goto L41
	}
L41:
	;
	v128 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v19)), 0, 1))) = uint8(v128)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 12, 4))) = v19
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 16, 4))) = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v122
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v128)
	goto L35
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L43:
	;
	goto L35
L44:
	;
	v166 = v146
	goto L5
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L46:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	v180 = int32(0)
	v182 = v173
	goto L51
L49:
	;
	v233 = v166
	goto L50
L50:
	;
	if base.Ui32(int32(1)) < base.Ui32(v233) {
		v253 = v3
		goto L2
	} else {
		goto L65
	}
L51:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 16, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v188*v180)), 0, 4)))
	if v191 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v233 = v223
	goto L50
L53:
	;
	if v191 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	v216 = v182
	goto L55
L55:
	;
	v218 = v180 + int32(1)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+int32(8))), 0, 4)))
	if base.Ui32(v218) < base.Ui32(v221) {
		v180 = v218
		v182 = v216
		goto L51
	} else {
		goto L64
	}
L56:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 4)))
	if base.Ui32(v205) <= base.Ui32(v180) {
		goto L1
	} else {
		goto L60
	}
L57:
	;
	F_dlfree(m, v191)
	mBase = m.M
	goto L56
L58:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v195 == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v199 = F_malloc_usable_size(m, v191)
	mBase = m.M
	v202 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v199))
	goto L57
L60:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 16, 4)))
	if v207 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4)))
	base.MemoryCopy(m, v208+v180*v207, v12+int32(8), v207)
	goto L63
L62:
	;
	goto L63
L63:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v216 = v214
	goto L55
L64:
	;
	goto L52
L65:
	;
	goto L4
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL17lock_rec_has_explmRK11hash_cell_t9page_id_tmPK5trx_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v20 int32
	_ = v20
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v78 int64
	_ = v78
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v92 int64
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v123 int64
	_ = v123
	var v125 int32
	_ = v125
	var v134 int32
	_ = v134
	var v137 int64
	_ = v137
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v166 int32
	_ = v166
	v6 = int32(0)
	if l1 == v6 {
		v166 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v166
L2:
	;
	v20 = l1
	goto L3
L3:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 8)))
	if v29 != l2 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v38 = int32(base.Ui32(l3) >> (uint(int32(3)) % 32))
	v42 = l0&int32(7) + int32(16874736)
	if l3 != int32(1) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	goto L4
L6:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	if v36 != 0 {
		v20 = v36
		goto L3
	} else {
		goto L10
	}
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4)))
	if base.Ui32(v31) <= base.Ui32(l3) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(base.Ui32(l3)>>(uint(int32(3))%32)))), 64, 1))))
	if int32(1)<<(uint(l3&int32(7))%32)&v34 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	goto L6
L10:
	;
	v166 = v6
	goto L1
L11:
	;
	v166 = v149
	goto L1
L12:
	;
	v52 = v20
	goto L15
L13:
	;
	goto L14
L14:
	;
	v102 = v20
	goto L31
L15:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	if v61 != l4 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 40, 8)))
	v80 = v52
	goto L25
L18:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 56, 4)))
	if v63&int32(2304) != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	if l0&int32(1536)&v63 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v70 = int32(0)
	goto L22
L21:
	;
	v70 = v63 & int32(1536)
	goto L22
L22:
	;
	if v70 != 0 {
		goto L17
	} else {
		goto L23
	}
L23:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v63&int32(7)*int32(5))), 0, 1))))
	if v76 != 0 {
		v149 = v52
		goto L11
	} else {
		goto L24
	}
L24:
	;
	goto L17
L25:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4)))
	if v89 == int32(0) {
		v166 = v6
		goto L1
	} else {
		goto L27
	}
L26:
	;
	v52 = v89
	goto L15
L27:
	;
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 40, 8)))
	if v92 != v78 {
		v80 = v89
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 48, 4)))
	if base.Ui32(v94) <= base.Ui32(l3) {
		v80 = v89
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v38)), 64, 1))))
	if int32(1)<<(uint(l3&int32(7))%32)&v97 == int32(0) {
		v80 = v89
		goto L25
	} else {
		goto L30
	}
L30:
	;
	goto L26
L31:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	if v111 != l4 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 40, 8)))
	v125 = v102
	goto L37
L34:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 56, 4)))
	if v113&int32(2304) != 0 {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v113&int32(7)*int32(5))), 0, 1))))
	if v121 != 0 {
		v149 = v102
		goto L11
	} else {
		goto L36
	}
L36:
	;
	goto L33
L37:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4)))
	if v134 == int32(0) {
		v166 = v6
		goto L1
	} else {
		goto L39
	}
L38:
	;
	v102 = v134
	goto L31
L39:
	;
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 40, 8)))
	if v137 != v123 {
		v125 = v134
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 48, 4)))
	if base.Ui32(v139) < base.Ui32(int32(2)) {
		v125 = v134
		goto L37
	} else {
		goto L41
	}
L41:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v38)), 64, 1))))
	if v143&int32(2) == int32(0) {
		v125 = v134
		goto L37
	} else {
		goto L42
	}
L42:
	;
	goto L38
}
func F__ZL17my_coll_agg_errorPP4ItemjPKci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	v11 = m.G0
	v13 = v11 - int32(80)
	m.G0 = v13
	switch l1 - int32(2) {
	case 0:
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+l3<<(uint(int32(2))%32))), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
		v26 = int32(16)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v26)), 0, 4)))
		v29 = int32(8749734)
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v26)), 0, 4)))
		if base.Ui32(v33) <= base.Ui32(int32(8)) {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33<<(uint(int32(2))%32))), 16322972, 4)))
			v39 = v38
		} else {
			v39 = v29
		}
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(24))), 0, 4)))
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
		if base.Ui32(v28) <= base.Ui32(int32(8)) {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28<<(uint(int32(2))%32))), 16322972, 4)))
			v47 = v46
		} else {
			v47 = v29
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(32))), 0, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v47
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v41
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v39
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v40
		F_my_error(m, int32(1267), int32(0), v13+int32(16))
		mBase = m.M
		v60 = m.ExcPending
		if v60 != 0 {
			return
		} else {
			m.G0 = v13 + int32(80)
			return
		}
	case 1:
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4)))
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+l3<<(uint(int32(3))%32))), 0, 4)))
		v67 = int32(16)
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+l3<<(uint(int32(2))%32))), 0, 4)))
		v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v67)), 0, 4)))
		v76 = int32(8749734)
		v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v67)), 0, 4)))
		if base.Ui32(v80) <= base.Ui32(int32(8)) {
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80<<(uint(int32(2))%32))), 16322972, 4)))
			v86 = v85
		} else {
			v86 = v76
		}
		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4)))
		v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
		v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v67)), 0, 4)))
		if base.Ui32(v75) <= base.Ui32(int32(8)) {
			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75<<(uint(int32(2))%32))), 16322972, 4)))
			v97 = v96
		} else {
			v97 = v76
		}
		v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(24))), 0, 4)))
		v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 24, 4)))
		v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4)))
		if base.Ui32(v91) <= base.Ui32(int32(8)) {
			v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91<<(uint(int32(2))%32))), 16322972, 4)))
			v107 = v106
		} else {
			v107 = int32(8749734)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(72))), 0, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(68))), 0, 4))) = v107
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13-int32(-64))), 0, 4))) = v100
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4))) = v97
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4))) = v99
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = v86
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v98
		F_my_error(m, int32(1270), int32(0), v13+int32(48))
		mBase = m.M
		v126 = m.ExcPending
		if v126 != 0 {
			return
		} else {
			m.G0 = v13 + int32(80)
			return
		}
	default:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l2
		F_my_error(m, int32(1271), int32(0), v13)
		mBase = m.M
		v131 = m.ExcPending
		if v131 != 0 {
			return
		} else {
			m.G0 = v13 + int32(80)
			return
		}
	}
}
func F__ZL17page_rec_get_nextPh(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	v2 = int32(0)
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(2))), 0, 2))))
	v11 = int32(8)
	v17 = (v10<<(uint(v11)%32) | int32(base.Ui32(v10)>>(uint(v11)%32))) & int32(65535)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v23 = (v2 - v21) & l0
	v24 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 42, 1))))
	if v24 < v2 {
		if v10 == int32(0) {
			v53 = v2
		} else {
			v34 = (v21 - int32(1)) & (l0 + v17)
			v35 = int32(112)
			if base.Ui32(v34) < base.Ui32(v35) {
				v53 = v2
			} else {
				v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(40))), 0, 2))))
				v42 = int32(8)
				if base.Ui32(v34) <= base.Ui32((v41<<(uint(v42)%32)|int32(base.Ui32(v41)>>(uint(v42)%32)))&int32(65535)) {
					v50 = v34 + v23
				} else {
					v50 = int32(0)
				}
				v53 = v50
			}
		}
	} else {
		v34 = v17
		v35 = int32(116)
		if base.Ui32(v34) < base.Ui32(v35) {
			v53 = v2
		} else {
			v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(40))), 0, 2))))
			v42 = int32(8)
			if base.Ui32(v34) <= base.Ui32((v41<<(uint(v42)%32)|int32(base.Ui32(v41)>>(uint(v42)%32)))&int32(65535)) {
				v50 = v34 + v23
			} else {
				v50 = int32(0)
			}
			v53 = v50
		}
	}
	return v53
}
func F__ZL17query_cache_flushP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v7 int32
	_ = v7
	F__ZN11Query_cache5flushEv(m)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}
func F__ZL17row_upd_store_rowP10upd_node_tP3THDP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191, v191__h uint64
	_, _ = v191, v191__h
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v344 int32
	_ = v344
	var v366 int32
	_ = v366
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v483 int32
	_ = v483
	var v484 int64
	_ = v484
	var v490 int32
	_ = v490
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v531 int32
	_ = v531
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v563 int32
	_ = v563
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v605 int32
	_ = v605
	var v629 int32
	_ = v629
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v648 int32
	_ = v648
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v675 int32
	_ = v675
	var v682 int32
	_ = v682
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v725, v725__h uint64
	_, _ = v725, v725__h
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v735, v735__h uint64
	_, _ = v735, v735__h
	var v741 int32
	_ = v741
	var v750 int32
	_ = v750
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v775, v775__h uint64
	_, _ = v775, v775__h
	var v801 int32
	_ = v801
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v841, v841__h uint64
	_, _ = v841, v841__h
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v851, v851__h uint64
	_, _ = v851, v851__h
	var v857 int32
	_ = v857
	var v866 int32
	_ = v866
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
	var v888 int32
	_ = v888
	var v890 int32
	_ = v890
	var v891, v891__h uint64
	_, _ = v891, v891__h
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v956 int32
	_ = v956
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	var v977 int32
	_ = v977
	var v1025 int32
	_ = v1025
	v4 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(640)
	m.G0 = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 612, 4))) = v4
	v28 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v28)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v30 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v149 = l0 + int32(124)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 92, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 32, 4)))
	v162 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v151, v153, v24, int32(base.Ui32(v154)>>(uint(int32(20))%32))&int32(1023), int32(-1), v24+int32(612))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L12
	} else {
		goto L18
	}
L2:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(40))), 0, 4)))
	v37 = v33 + v36
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if v38 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v102 == v33 {
		goto L1
	} else {
		goto L15
	}
L4:
	;
	v42 = v38
	goto L7
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v37
	v102 = int32(0)
	v105 = v37
	goto L3
L7:
	;
	if base.Ui32(v37) < base.Ui32(v42) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v33, v42)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(36))), 0, 4)))
	if base.Ui32(v42+v63) < base.Ui32(v37) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v68 = v37 - v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(36))), 0, 4))) = v68
	v102 = v42
	v105 = v68
	goto L3
L12:
	;
	return int32(0)
L13:
	;
	if v70 != 0 {
		v42 = v70
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L8
L15:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(40))), 0, 4)))
	if v105 != v123 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v33, v102)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L1
L18:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 36, 1))))
	if v167&int32(32) != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v173 = v149
	goto L21
L20:
	;
	v170 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = v170
	v173 = v170
	goto L21
L21:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v175 = F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m, int32(1), v153, v151, v162, int32(0), v173, v174)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L12
	} else {
		goto L22
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v175
	goto L23
L23:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 46, 2))))
	if v179&int32(16368) != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v1025 = m.ExcPending
	if v1025 != 0 {
		goto L12
	} else {
		goto L152
	}
L26:
	;
	m.G0 = v24 + int32(640)
	return v977
L27:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v182 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v629 == int32(1) {
		goto L108
	} else {
		goto L109
	}
L30:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v186 = v185
	goto L32
L31:
	;
	v186 = v4
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 636, 4))) = l2
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 92, 4)))
	v189 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 632, 4))) = v189
	v191, v191__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v24, int32(616), v191, v191__h)
	v195 = v24 + int32(632)
	v202 = v178
	v205 = v189
	goto L33
L33:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 56, 4)))
	v223 = v220 + v205<<(uint(int32(5))%32)
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 9, 1))))
	if v224&int32(4) == int32(0) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 632, 4)))
	if v547 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L35:
	;
	goto L34
L36:
	;
	v514 = int32(1)
	v516 = v205 + v514
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517+int32(44))), 0, 4)))
	if base.Ui32(v516) < base.Ui32(int32(base.Ui32(v520)>>(uint(int32(20))%32))&int32(1023)) {
		v202 = v517
		v205 = v516
		goto L33
	} else {
		goto L94
	}
L37:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	goto L38
L38:
	;
	if v186 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	if v460 != 0 {
		goto L36
	} else {
		goto L93
	}
L40:
	;
	v483 = int32(m.ExcTag)
	v484 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	F__ZN11ib_vcol_rowD2Ev(m, v24+int32(616))
	mBase = m.M
	v490 = m.ExcPending
	if v490 != 0 {
		goto L25
	} else {
		goto L89
	}
L41:
	;
	v231 = v205 * int32(20)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 12, 4)))
	v233 = v231 + v232
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(12))), 0, 4)))
	if v234 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 620, 4)))
	if v440 != 0 {
		goto L81
	} else {
		goto L82
	}
L44:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 16, 4)))
	v239 = v235
	v240 = v234
	goto L47
L45:
	;
	goto L46
L46:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 4)))
	if v366 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L47:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(21))), 0, 1))))
	if v259&int32(32) == int32(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L46
L49:
	;
	v344 = v240 - int32(1)
	if v344 != 0 {
		v239 = v239 + int32(32)
		v240 = v344
		goto L47
	} else {
		goto L64
	}
L50:
	;
	v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 2))))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 24, 4)))
	if v264 != int32(base.Ui32(v265)>>(uint(int32(10))%32))&int32(1023) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(28))), 0, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = v274
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 8, 4))) = v276
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 1))))
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 4, 1))))
	v284 = v278&int32(-2) | v281&int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 1))) = uint8(v284)
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 4, 1))))
	v291 = v284&int32(249) | v288&int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 1))) = uint8(v291)
	if v276 == int32(-1) {
		goto L36
	} else {
		goto L52
	}
L52:
	;
	if v274 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = v335
	goto L36
L54:
	;
	v335 = int32(0)
	goto L53
L55:
	;
	goto L56
L56:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 8, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(24))), 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(36))), 0, 4)))
	v309 = (v276 + int32(7)) & int32(-8)
	v310 = v305 + v309
	if base.Ui32(v302) < base.Ui32(v310) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v276 == int32(0) {
		v335 = v331
		goto L53
	} else {
		goto L63
	}
L58:
	;
	v313 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v298, v276)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L40
	} else {
		goto L61
	}
L59:
	;
	v321 = v299
	v322 = v305
	v323 = v310
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(36))), 0, 4))) = v323
	v331 = v321 + v322
	goto L57
L61:
	;
	if v313 == int32(0) {
		v331 = int32(0)
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+int32(36))), 0, 4)))
	v321 = v313
	v322 = v319
	v323 = v319 + v309
	goto L60
L63:
	;
	base.MemoryCopy(m, v331, v274, v276)
	v335 = v331
	goto L53
L64:
	;
	goto L48
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 8, 4))) = int32(-1)
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 1))))
	v375 = v373 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 1))) = uint8(v375)
	goto L36
L66:
	;
	goto L67
L67:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 12, 4)))
	v378 = v377 + v231
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = v379
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 8, 4))) = v381
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 1))))
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 4, 1))))
	v389 = v383&int32(-2) | v386&int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 1))) = uint8(v389)
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 4, 1))))
	v396 = v389&int32(249) | v393&int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 1))) = uint8(v396)
	if v381 == int32(-1) {
		goto L36
	} else {
		goto L68
	}
L68:
	;
	if v379 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = int32(0)
	goto L36
L70:
	;
	goto L71
L71:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 8, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405+int32(24))), 0, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405+int32(36))), 0, 4)))
	v415 = (v381 + int32(7)) & int32(-8)
	v416 = v411 + v415
	if base.Ui32(v408) < base.Ui32(v416) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	if v381 != 0 {
		goto L78
	} else {
		goto L79
	}
L73:
	;
	v419 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v404, v381)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L40
	} else {
		goto L76
	}
L74:
	;
	v427 = v405
	v428 = v411
	v429 = v416
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427+int32(36))), 0, 4))) = v429
	v437 = v427 + v428
	goto L72
L76:
	;
	if v419 == int32(0) {
		v437 = int32(0)
		goto L72
	} else {
		goto L77
	}
L77:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419+int32(36))), 0, 4)))
	v427 = v419
	v428 = v425
	v429 = v425 + v415
	goto L75
L78:
	;
	base.MemoryCopy(m, v437, v379, v381)
	goto L80
L79:
	;
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = v437
	goto L36
L81:
	;
	v452 = v440
	v453 = v229
	goto L83
L82:
	;
	v445 = F__Z30innobase_allocate_row_for_vcolP3THDPK12dict_index_tPP16mem_block_info_tPP5TABLEP12VCOL_STORAGE(m, l1, v188, v195, v24+int32(636), v24+int32(616))
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L40
	} else {
		goto L84
	}
L83:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 636, 4)))
	v456 = int32(0)
	v460 = F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb(m, v453, v223, v188, v195, v454, v456, v455, v452, v456, v456, v456)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L40
	} else {
		goto L88
	}
L84:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 620, 4)))
	if v445 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v449 = v447
	goto L87
L86:
	;
	v449 = int32(0)
	goto L87
L87:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v452 = v449
	v453 = v450
	goto L83
L88:
	;
	goto L39
L89:
	;
	goto L90
L90:
	;
	{
		m.ExcTag = uint32(v483)
		m.ExcVals[0] = uint64(v484)
		m.ExcPending = 1
	}
	goto L92
L92:
	;
	goto L25
L93:
	;
	v531 = int32(0)
	goto L35
L94:
	;
	v531 = v514
	goto L35
L95:
	;
	v605 = int32(0)
	if v531 == v605 {
		v977 = v605
		goto L26
	} else {
		goto L106
	}
L96:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 620, 4)))
	if v550 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE(m, v24+int32(616))
	mBase = m.M
	v554 = m.ExcPending
	if v554 != 0 {
		goto L25
	} else {
		goto L100
	}
L98:
	;
	v556 = v547
	goto L99
L99:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 8, 4)))
	if v557 == int32(0) {
		goto L95
	} else {
		goto L101
	}
L100:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 632, 4)))
	v556 = v555
	goto L99
L101:
	;
	v563 = v557
	goto L102
L102:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v556, v563)
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L25
	} else {
		goto L104
	}
L103:
	;
	goto L95
L104:
	;
	if v581 != 0 {
		v563 = v581
		goto L102
	} else {
		goto L105
	}
L105:
	;
	goto L103
L106:
	;
	goto L29
L107:
	;
	v943 = int32(1)
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 612, 4)))
	if v944 == int32(0) {
		v977 = v943
		goto L26
	} else {
		goto L143
	}
L108:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = int64(0)
	goto L107
L109:
	;
	goto L110
L110:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 8, 4)))
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+int32(24))), 0, 4)))
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v640 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 6, 2))))
	v641 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 2, 2))))
	v643 = int32(20)
	v644 = (v640 + v641) * v643
	v648 = (v644 + v643) & int32(8388600)
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+int32(36))), 0, 4)))
	v652 = v648 + v651
	if base.Ui32(v638) < base.Ui32(v652) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	goto L114
L112:
	;
	v662 = v652
	v663 = v635
	v664 = v651
	goto L113
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663+int32(36))), 0, 4))) = v662
	v668 = v663 + v664
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 6, 2))) = uint16(v640)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 2, 2))) = uint16(v641)
	v671 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 0, 1))) = uint8(v671)
	v675 = v668 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 8, 4))) = v675
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 4, 2))) = uint16(v641)
	if v640 != 0 {
		goto L118
	} else {
		goto L119
	}
L114:
	;
	v656 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v634, v644+int32(16))
	mBase = m.M
	v657 = m.ExcPending
	if v657 != 0 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656+int32(36))), 0, 4)))
	v662 = v660 + v648
	v663 = v656
	v664 = v660
	goto L113
L116:
	;
	goto L25
L117:
	;
	goto L115
L118:
	;
	v682 = v675 + v641*int32(20)
	goto L120
L119:
	;
	v682 = v671
	goto L120
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 12, 4))) = v682
	if v641 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	if v640 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L122:
	;
	if v641 != int32(1) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v696 = int32(20)
	v698 = v671
	goto L126
L124:
	;
	v750 = v671
	goto L125
L125:
	;
	v767 = v750 * int32(20)
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 8, 4)))
	v769 = v767 + v768
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 8, 4)))
	v771 = v770 + v767
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 16, 4))) = v772
	v774 = int32(0)
	base.Simd_p_fx0(m, v771, v769)
	goto L121
L126:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 8, 4)))
	v716 = int32(20)
	v717 = v714 + v696 - v716
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 8, 4)))
	v721 = v718 + v696 - v716
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 16, 4))) = v722
	v724 = int32(0)
	base.Simd_p_fx0(m, v721, v717)
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 8, 4)))
	v729 = v728 + v696
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 8, 4)))
	v731 = v730 + v696
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 16, 4))) = v732
	base.Simd_p_fx0(m, v731, v729)
	v741 = v698 + int32(2)
	if v641&int32(65534) != v741 {
		v696 = v696 + int32(40)
		v698 = v741
		goto L126
	} else {
		goto L128
	}
L127:
	;
	if v641&int32(1) == int32(0) {
		goto L121
	} else {
		goto L129
	}
L128:
	;
	goto L127
L129:
	;
	v750 = v741
	goto L125
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v668
	goto L139
L131:
	;
	v801 = int32(0)
	if v640 != int32(1) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v812 = int32(20)
	v814 = v801
	goto L135
L133:
	;
	v866 = v801
	goto L134
L134:
	;
	v883 = v866 * int32(20)
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 12, 4)))
	v885 = v883 + v884
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 12, 4)))
	v887 = v886 + v883
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 16, 4))) = v888
	v890 = int32(0)
	base.Simd_p_fx0(m, v887, v885)
	goto L130
L135:
	;
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 12, 4)))
	v832 = int32(20)
	v833 = v830 + v812 - v832
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 12, 4)))
	v837 = v834 + v812 - v832
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 16, 4))) = v838
	v840 = int32(0)
	base.Simd_p_fx0(m, v837, v833)
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 12, 4)))
	v845 = v844 + v812
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 12, 4)))
	v847 = v846 + v812
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v845)), 16, 4))) = v848
	base.Simd_p_fx0(m, v847, v845)
	v857 = v814 + int32(2)
	if v640&int32(65534) != v857 {
		v812 = v812 + int32(40)
		v814 = v857
		goto L135
	} else {
		goto L137
	}
L136:
	;
	if v640&int32(1) == int32(0) {
		goto L130
	} else {
		goto L138
	}
L137:
	;
	goto L136
L138:
	;
	v866 = v857
	goto L134
L139:
	;
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	F__Z15row_upd_replaceP8dtuple_tPP9row_ext_tPK12dict_index_tPK5upd_tP16mem_block_info_t(m, v668, l0+int32(132), v153, v918, v919)
	mBase = m.M
	v921 = m.ExcPending
	if v921 != 0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	goto L107
L141:
	;
	goto L25
L142:
	;
	goto L140
L143:
	;
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v944)), 8, 4)))
	if v947 == int32(0) {
		v977 = v943
		goto L26
	} else {
		goto L144
	}
L144:
	;
	v956 = v947
	goto L145
L145:
	;
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956)), 16, 4)))
	goto L147
L146:
	;
	v977 = v943
	goto L26
L147:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v944, v956)
	mBase = m.M
	v973 = m.ExcPending
	if v973 != 0 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	if v971 != 0 {
		v956 = v971
		goto L145
	} else {
		goto L151
	}
L149:
	;
	goto L25
L150:
	;
	goto L148
L151:
	;
	goto L146
L152:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL17table_stats_resetv(m *base.Module) int32 {
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	v2 = F___pthread_mutex_lock(m, int32(27406584))
	F_my_hash_free(m, int32(27501456))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		F__Z23init_global_table_statsv(m)
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			v11 = F___pthread_mutex_unlock(m, int32(27406584))
			return int32(0)
		}
	}
}
