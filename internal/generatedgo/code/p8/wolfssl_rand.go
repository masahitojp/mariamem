package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_RAND_file_name(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	if l1 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	base.MemoryFill(m, l0, int32(0), l1)
	goto L6
L5:
	;
	goto L6
L6:
	;
	v12 = F_getenv(m, int32(8779746))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v26 = int32(0)
	v28 = F_getenv(m, int32(8776951))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L8
	} else {
		goto L16
	}
L8:
	;
	return int32(0)
L9:
	;
	if v12 == int32(0) {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v18 = F_strlen(m, v12)
	mBase = m.M
	if base.Ui32(l1) <= base.Ui32(v18) {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	if v18 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return l0
L13:
	;
	goto L14
L14:
	;
	base.MemoryCopy(m, l0, v12, v18)
	return l0
L15:
	;
	return v98
L16:
	;
	if v28 == int32(0) {
		v98 = v26
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v32 = F_strlen(m, v28)
	mBase = m.M
	if base.Ui32(l1) <= base.Ui32(v32+int32(5)) {
		v98 = v26
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v36 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v36)
	v40 = F_strlen(m, l0)
	mBase = m.M
	v41 = v40 + l0
	if l1 == v36 {
		v62 = v41
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v68 = F_strlen(m, v28)
	mBase = m.M
	v69 = l1 - v68
	v72 = F_strlen(m, l0)
	mBase = m.M
	v73 = v72 + l0
	if v69 == int32(0) {
		v94 = v73
		goto L27
	} else {
		goto L28
	}
L20:
	;
	v64 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v64)
	goto L19
L21:
	;
	v45 = v28
	v46 = l1
	v47 = v41
	goto L22
L22:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	if v49 == int32(0) {
		v62 = v47
		goto L20
	} else {
		goto L24
	}
L23:
	;
	v62 = v54
	goto L20
L24:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v49)
	v53 = int32(1)
	v54 = v47 + v53
	v58 = v46 - v53
	if v58 != 0 {
		v45 = v45 + v53
		v46 = v58
		v47 = v54
		goto L22
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	v98 = l0
	goto L15
L27:
	;
	v96 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))) = uint8(v96)
	goto L26
L28:
	;
	v77 = int32(8663070)
	v78 = v69
	v79 = v73
	goto L29
L29:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if v81 == int32(0) {
		v94 = v79
		goto L27
	} else {
		goto L31
	}
L30:
	;
	v94 = v86
	goto L27
L31:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))) = uint8(v81)
	v85 = int32(1)
	v86 = v79 + v85
	v90 = v78 - v85
	if v90 != 0 {
		v77 = v77 + v85
		v78 = v90
		v79 = v86
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
}
func F_wolfSSL_RAND_poll(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v63 int32
	_ = v63
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v67 int32
	_ = v67
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	v1 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
	if v9 == v1 {
		v96 = v1
		m.G0 = v6 + int32(16)
		return v96
	} else {
		v14 = F_wc_GenerateSeed(m, int32(18995684), v6, int32(16))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v14 != 0 {
				v96 = v1
			} else {
				v21 = F___pthread_mutex_lock(m, int32(18995844))
				mBase = m.M
				if v21 != 0 {
					v96 = v1
				} else {
					v28, v28__h = 0x0, 0x0
					v29 = m.G0
					v31 = v29 + int32(-64)
					m.G0 = v31
					if v6 == int32(0) {
						v84 = int32(-173)
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995684, 12, 4)))
						if v38 == int32(0) {
							v84 = int32(1)
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 47, 8))) = int64(0)
							v44, v44__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v31, int32(32), v44, v44__h)
							base.Simd_p_v128_store(m, v31, int32(16), v28, v28__h)
							base.Simd_p_v128_store(m, v31, int32(0), v28, v28__h)
							v51 = int32(1)
							v54 = v38 + int32(8)
							v56 = F_Hash_df(m, v38, v31, v51, v54, int32(55), v6, int32(16))
							mBase = m.M
							if v56 != 0 {
								v84 = v51
							} else {
								v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 47, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 47, 8))) = v57
								v59 = int32(32)
								v63 = int32(16)
								v67 = int32(0)
								base.Simd_p_fx38(m, v31, v54)
								v71 = base.AtomicFence(m)
								v78 = F_Hash_df(m, v38, v38+int32(63), v67, v54, int32(55), v67, v67)
								mBase = m.M
								if v78 != 0 {
									v84 = v51
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8))) = int64(1)
									v84 = int32(0)
								}
							}
						}
					}
					m.G0 = v31 - int32(-64)
					v92 = F___pthread_mutex_unlock(m, int32(18995844))
					mBase = m.M
					v96 = base.B2i32(v84 == int32(0))
				}
			}
			m.G0 = v6 + int32(16)
			return v96
		}
	}
}
func F_wolfSSL_RAND_set_rand_method(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v6 = F___pthread_mutex_lock(m, int32(18995868))
	mBase = m.M
	if v6 != 0 {
		v16 = int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995892, 0, 4))) = l0
		v13 = F___pthread_mutex_unlock(m, int32(18995868))
		mBase = m.M
		v16 = int32(1)
	}
	return v16
}
func F_wolfSSL_RAND_status(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v1 = int32(0)
	v6 = F___pthread_mutex_lock(m, int32(18995868))
	mBase = m.M
	if v6 != 0 {
		v7 = int32(-106)
	} else {
		v7 = v1
	}
	if v7 == int32(0) {
		v10 = int32(1)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995892, 0, 4)))
		if v12 == int32(0) {
			v22 = v10
			v27 = F___pthread_mutex_unlock(m, int32(18995868))
			mBase = m.M
			v29 = v22
			return v29
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
			if v15 == int32(0) {
				v22 = v10
				v27 = F___pthread_mutex_unlock(m, int32(18995868))
				mBase = m.M
				v29 = v22
				return v29
			} else {
				v18 = m.T0[v15].(func(*base.Module) int32)(m)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					v22 = v18
					v27 = F___pthread_mutex_unlock(m, int32(18995868))
					mBase = m.M
					v29 = v22
					return v29
				}
			}
		}
	} else {
		v29 = v1
		return v29
	}
}
