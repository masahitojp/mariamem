package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_Atomic_Int_SubFetch(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	v4 = base.AtomicRmwSub32(m, l0, int32(0), l1)
	return v4 - l1
}
func F_wolfSSL_CONF_CTX_set_ssl_ctx(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_CRYPTO_malloc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_wolfSSL_Malloc(m, l0)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F_wolfSSL_CertManagerNew(m *base.Module) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = F_wolfSSL_CertManagerNew_ex(m, int32(0))
	v5 = m.ExcPending
	if v5 != 0 {
		return int32(0)
	} else {
		return v2
	}
}
func F_wolfSSL_Cleanup(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v89, v89__h uint64
	_, _ = v89, v89__h
	var v90 int32
	_ = v90
	var v102 int32
	_ = v102
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v137, v137__h uint64
	_, _ = v137, v137__h
	var v138 int32
	_ = v138
	var v150 int32
	_ = v150
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v185, v185__h uint64
	_, _ = v185, v185__h
	var v186 int32
	_ = v186
	var v198 int32
	_ = v198
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	v10 = F___pthread_mutex_lock(m, int32(18997968))
	mBase = m.M
	goto L4
L1:
	;
	v290 = F___pthread_mutex_unlock(m, int32(18997968))
	mBase = m.M
	goto L91
L2:
	;
	return v282
L3:
	;
	if v10 != 0 {
		v282 = int32(-106)
		goto L2
	} else {
		goto L7
	}
L4:
	;
	goto L6
L6:
	;
	goto L3
L7:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
	if v14 <= int32(0) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v17 = int32(18997884)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = v19 - int32(1)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
	v28 = F___pthread_mutex_unlock(m, int32(18997968))
	mBase = m.M
	goto L10
L9:
	;
	if v24 != 0 {
		v282 = int32(1)
		goto L2
	} else {
		goto L13
	}
L10:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997876, 0, 4)))
	if v31 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	F_wolfSSL_Free(m, v31)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v38 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997876, 0, 4))) = v38
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18997992, 0, 1))))
	if v41 == v38 {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	return int32(0)
L18:
	;
	goto L16
L19:
	;
	v61 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18997992, 0, 1))) = uint8(v61)
	v65 = v61
	goto L33
L20:
	;
	v58 = int32(1)
	v59 = int32(-241)
	goto L19
L21:
	;
	goto L22
L22:
	;
	v51 = F_pthread_mutex_destroy(m, int32(18972976))
	mBase = m.M
	goto L24
L23:
	;
	if v51 != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	goto L26
L26:
	;
	goto L23
L27:
	;
	v53 = int32(-106)
	goto L29
L28:
	;
	v53 = int32(1)
	goto L29
L29:
	;
	if v51 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v56 = int32(-106)
	goto L32
L31:
	;
	v56 = int32(-241)
	goto L32
L32:
	;
	v58 = v53
	v59 = v56
	goto L19
L33:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(18973064))), 0, 4)))
	if v71 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v220 = F___pthread_mutex_lock(m, int32(18998044))
	mBase = m.M
	if v220 != 0 {
		goto L49
	} else {
		goto L50
	}
L35:
	;
	m.T0[v71].(func(*base.Module, int32, int32))(m, int32(0), v65+int32(18973016))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L17
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v84 = base.AtomicFence(m)
	v89, v89__h = 0x0, 0x0
	v90 = int32(0)
	base.Simd_p_v128_store(m, v65+int32(18973149), v90, v89, v89__h)
	base.Simd_p_v128_store(m, v65+int32(18973133), v90, v89, v89__h)
	base.Simd_p_v128_store(m, v65+int32(18973117), v90, v89, v89__h)
	v102 = base.AtomicFence(m)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(18973116))), 0, 1))) = uint8(v90)
	base.Simd_p_v128_store(m, v65+int32(18973100), v90, v89, v89__h)
	base.Simd_p_v128_store(m, v65+int32(18973084), v90, v89, v89__h)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(18973280))), 0, 4)))
	if v119 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(18973064))), 0, 4))) = int32(0)
	goto L37
L39:
	;
	m.T0[v119].(func(*base.Module, int32, int32))(m, int32(0), v65+int32(18973232))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L17
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v132 = base.AtomicFence(m)
	v137, v137__h = 0x0, 0x0
	v138 = int32(0)
	base.Simd_p_v128_store(m, v65+int32(18973365), v138, v137, v137__h)
	base.Simd_p_v128_store(m, v65+int32(18973349), v138, v137, v137__h)
	base.Simd_p_v128_store(m, v65+int32(18973333), v138, v137, v137__h)
	v150 = base.AtomicFence(m)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(18973332))), 0, 1))) = uint8(v138)
	base.Simd_p_v128_store(m, v65+int32(18973316), v138, v137, v137__h)
	base.Simd_p_v128_store(m, v65+int32(18973300), v138, v137, v137__h)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(18973496))), 0, 4)))
	if v167 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(18973280))), 0, 4))) = int32(0)
	goto L41
L43:
	;
	m.T0[v167].(func(*base.Module, int32, int32))(m, int32(0), v65+int32(18973448))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L17
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v180 = base.AtomicFence(m)
	v185, v185__h = 0x0, 0x0
	v186 = int32(0)
	base.Simd_p_v128_store(m, v65+int32(18973581), v186, v185, v185__h)
	base.Simd_p_v128_store(m, v65+int32(18973565), v186, v185, v185__h)
	base.Simd_p_v128_store(m, v65+int32(18973549), v186, v185, v185__h)
	v198 = base.AtomicFence(m)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(18973548))), 0, 1))) = uint8(v186)
	base.Simd_p_v128_store(m, v65+int32(18973532), v186, v185, v185__h)
	base.Simd_p_v128_store(m, v65+int32(18973516), v186, v185, v185__h)
	v214 = v65 + int32(656)
	if v214 != int32(7216) {
		v65 = v214
		goto L33
	} else {
		goto L47
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(18973496))), 0, 4))) = int32(0)
	goto L45
L47:
	;
	goto L34
L48:
	;
	if v221 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	v221 = int32(-106)
	goto L51
L50:
	;
	v221 = int32(0)
	goto L51
L51:
	;
	goto L48
L52:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998068, 0, 4)))
	if v225 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	v243 = F___pthread_mutex_lock(m, int32(18998020))
	mBase = m.M
	if v243 != 0 {
		goto L64
	} else {
		goto L65
	}
L55:
	;
	v237 = F___pthread_mutex_unlock(m, int32(18998044))
	mBase = m.M
	goto L60
L56:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 8, 4)))
	if v228 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	m.T0[v228].(func(*base.Module))(m)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L17
	} else {
		goto L58
	}
L58:
	;
	goto L55
L59:
	;
	goto L54
L60:
	;
	goto L62
L62:
	;
	goto L59
L63:
	;
	if v244 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	v244 = int32(-106)
	goto L66
L65:
	;
	v244 = int32(0)
	goto L66
L66:
	;
	goto L63
L67:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
	if v248 != 0 {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	goto L69
L69:
	;
	v260 = F_wolfCrypt_Cleanup(m)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L17
	} else {
		goto L78
	}
L70:
	;
	v250 = F_wc_FreeRng(m, int32(18997860))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L17
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v258 = F___pthread_mutex_unlock(m, int32(18998020))
	mBase = m.M
	goto L75
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4))) = int32(0)
	goto L72
L74:
	;
	goto L69
L75:
	;
	goto L77
L77:
	;
	goto L74
L78:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997996, 0, 4)))
	if v263 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997996, 0, 4))) = int32(0)
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	if v267 != 0 {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	goto L81
L81:
	;
	if v260 != 0 {
		goto L87
	} else {
		goto L88
	}
L82:
	;
	F_wc_rng_free(m, v267)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L17
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	F_wolfSSL_Free(m, v263)
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L17
	} else {
		goto L86
	}
L85:
	;
	v270 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 28, 4))) = v270
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4))) = v270
	goto L84
L86:
	;
	goto L81
L87:
	;
	v277 = v59
	goto L89
L88:
	;
	v277 = v58
	goto L89
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997996, 0, 4))) = int32(0)
	v282 = v277
	goto L2
L90:
	;
	return int32(1)
L91:
	;
	goto L93
L93:
	;
	goto L90
}
func F_wolfSSL_CondSignal(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v7 = int32(0)
		v9 = l0 + int32(24)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		if v11 == v7 {
			v15 = F___private_cond_signal(m, v9, int32(1))
			mBase = m.M
			v34 = v15
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			if v16 != 0 {
				v18 = l0 + int32(32)
				for {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
					v25 = base.AtomicRmwCmpxchg32(m, v18, int32(0), v21, v21+int32(1))
					if v21 != v25 {
						continue
					} else {
						break
					}
					break
				}
				F___wasilibc_futex_wake_wasix(m, v18, int32(1))
				mBase = m.M
			} else {
			}
			v34 = int32(0)
		}
		if v34 != 0 {
			v35 = int32(-125)
		} else {
			v35 = v7
		}
		return v35
	}
}
func F_wolfSSL_DIST_POINT_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v31 int32
	_ = v31
	v5 = F_wolfSSL_Malloc(m, int32(4))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 == int32(0) {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(0)
			v16 = F_wolfSSL_Malloc(m, int32(8))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if v16 != 0 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = int64(0)
					v21 = F_wolfSSL_Malloc(m, int32(24))
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						if v21 != 0 {
							v30, v30__h = 0x0, 0x0
							v31 = int32(0)
							base.Simd_p_v128_store(m, v21, v31, v30, v30__h)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(4294967296)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v31
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v21
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v16
							return v5
						} else {
							F_wolfSSL_Free(m, v16)
							mBase = m.M
							v24 = m.ExcPending
							if v24 != 0 {
								return int32(0)
							} else {
								F_wolfSSL_Free(m, v5)
								mBase = m.M
								v27 = m.ExcPending
								if v27 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							}
						}
					}
				} else {
					F_wolfSSL_Free(m, v5)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				}
			}
		}
	}
}
func F_wolfSSL_JoinThread(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	if l0 == int32(-1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-173)
L2:
	;
	goto L3
L3:
	;
	v7 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	F___pthread_setcancelstate(m, int32(1), v14+int32(12))
	mBase = m.M
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v20 == v7 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v82 != 0 {
		goto L27
	} else {
		goto L28
	}
L5:
	;
	v23 = int32(0)
	F___pthread_setcancelstate(m, v23, v23)
	mBase = m.M
	goto L7
L6:
	;
	goto L7
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v26 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	m.G0 = v14 + int32(16)
	goto L4
L9:
	;
	v61 = base.AtomicFence(m)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890984, 0, 4)))
	if v63 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L10:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L11:
	;
	v28 = l0 + int32(28)
	v32 = v26
	goto L14
L12:
	;
	goto L13
L13:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	F___pthread_setcancelstate(m, v53, int32(0))
	mBase = m.M
	goto L9
L14:
	;
	if int32(3) <= v32 {
		goto L10
	} else {
		goto L16
	}
L15:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	F___pthread_setcancelstate(m, v46, int32(0))
	mBase = m.M
	if v38 == int32(28) {
		v82 = v38
		goto L8
	} else {
		goto L21
	}
L16:
	;
	v36 = int32(0)
	v38 = F___timedwait_cp(m, v28, v32, v36, v36)
	mBase = m.M
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v39 == v36 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	goto L15
L18:
	;
	if v38 == int32(73) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	if v38 != int32(28) {
		v32 = v39
		goto L14
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	if v38 == int32(73) {
		v82 = v38
		goto L8
	} else {
		goto L22
	}
L22:
	;
	goto L9
L23:
	;
	v76 = int32(0)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v77 == v76 {
		v82 = v76
		goto L8
	} else {
		goto L26
	}
L24:
	;
	v67 = int32(18892100)
	F___wait(m, int32(18890984), v67, v63)
	mBase = m.M
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892100, 0, 4)))
	if v70 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	F___wasilibc_futex_wake_wasix(m, int32(18890984), int32(1))
	mBase = m.M
	goto L23
L26:
	;
	F___wrap_free(m, v77)
	mBase = m.M
	v82 = v76
	goto L8
L27:
	;
	v89 = int32(-125)
	goto L29
L28:
	;
	v89 = v7
	goto L29
L29:
	;
	return v89
}
func F_wolfSSL_MD5_Init(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	if l0 == int32(0) {
		v15 = int32(-173)
	} else {
		v5, v5__h = 0xefcdab8967452301, 0x1032547698badcfe
		base.Simd_p_v128_store(m, l0, int32(76), v5, v5__h)
		v8 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v8
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
		v15 = v8
	}
	return base.B2i32(v15 == int32(0))
}
func F_wolfSSL_NAME_CONSTRAINTS_check_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v206 int32
	_ = v206
	v5 = int32(0)
	if l0 == v5 {
		v206 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v206
L2:
	;
	if l2 == int32(0) {
		v206 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l3 <= int32(0) {
		v206 = v5
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v18 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v119 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v21 <= int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v31 = v5
	v32 = int32(1)
	goto L8
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v43 = v31
	goto L10
L9:
	;
	if v32 != 0 {
		goto L5
	} else {
		goto L30
	}
L10:
	;
	if v43 == int32(0) {
		v75 = v36
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	if v75 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	if v36 == int32(0) {
		v75 = v36
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v56 = v43
	v57 = v36
	goto L15
L15:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4)))
	if v63 == int32(0) {
		v75 = v63
		goto L12
	} else {
		goto L17
	}
L16:
	;
	v75 = v63
	goto L12
L17:
	;
	v66 = int32(1)
	if base.Ui32(v66) < base.Ui32(v56) {
		v56 = v56 - v66
		v57 = v63
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v104 = v43 + int32(1)
	if v104 != v21 {
		v43 = v104
		goto L10
	} else {
		goto L29
	}
L20:
	;
	v84 = v75 + int32(4)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 20, 4)))
	if v85 != int32(5) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	if v88 == int32(0) {
		goto L19
	} else {
		goto L24
	}
L22:
	;
	v91 = v84
	goto L23
L23:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	if v92 == int32(0) {
		goto L19
	} else {
		goto L25
	}
L24:
	;
	v91 = v88
	goto L23
L25:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	if v95 != l1 {
		goto L19
	} else {
		goto L26
	}
L26:
	;
	v97 = F_MatchNameConstraint(m, l1, l2, l3, v92)
	mBase = m.M
	if v97 != 0 {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	v98 = int32(0)
	v100 = v43 + int32(1)
	if v100 != v21 {
		v31 = v100
		v32 = v98
		goto L8
	} else {
		goto L28
	}
L28:
	;
	v206 = v98
	goto L1
L29:
	;
	goto L11
L30:
	;
	return int32(0)
L31:
	;
	return int32(1)
L32:
	;
	goto L33
L33:
	;
	v124 = int32(1)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	if v125 <= int32(0) {
		v206 = v124
		goto L1
	} else {
		goto L34
	}
L34:
	;
	v135 = int32(0)
	goto L35
L35:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v135 == int32(0) {
		v168 = v140
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v206 = v124
	goto L1
L37:
	;
	if v168 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L38:
	;
	if v140 == int32(0) {
		v168 = v140
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v149 = v135
	v150 = v140
	goto L40
L40:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 16, 4)))
	if v156 == int32(0) {
		v168 = v156
		goto L37
	} else {
		goto L42
	}
L41:
	;
	v168 = v156
	goto L37
L42:
	;
	v159 = int32(1)
	if base.Ui32(v159) < base.Ui32(v149) {
		v149 = v149 - v159
		v150 = v156
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v197 = v135 + int32(1)
	if v197 != v125 {
		v135 = v197
		goto L35
	} else {
		goto L53
	}
L45:
	;
	v177 = v168 + int32(4)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 20, 4)))
	if v178 != int32(5) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	if v181 == int32(0) {
		goto L44
	} else {
		goto L49
	}
L47:
	;
	v184 = v177
	goto L48
L48:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	if v185 == int32(0) {
		goto L44
	} else {
		goto L50
	}
L49:
	;
	v184 = v181
	goto L48
L50:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	if v188 != l1 {
		goto L44
	} else {
		goto L51
	}
L51:
	;
	v190 = F_MatchNameConstraint(m, l1, l2, l3, v185)
	mBase = m.M
	if v190 == int32(0) {
		goto L44
	} else {
		goto L52
	}
L52:
	;
	return int32(0)
L53:
	;
	goto L36
}
func F_wolfSSL_RefWithMutexInc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	v5 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	if v5 != 0 {
		v12 = int32(-106)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v6 + int32(1)
		v10 = F___pthread_mutex_unlock(m, l0)
		mBase = m.M
		v12 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v12
	return
}
func F_wolfSSL_Rehandshake(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v7 & int32(-2097153)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
		if v13&int32(768) != 0 {
			v16 = int32(-32769)
		} else {
			v16 = int32(-33549)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v16 & v13
		v19 = F__Rehandshake(m, l0)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			return v19
		}
	}
}
func F_wolfSSL_ResourceFree(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137, v137__h uint64
	_, _ = v137, v137__h
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v348 int32
	_ = v348
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	v7, v7__h = 0x0, 0x0
	F_FreeCiphersSide(m, l0+int32(192))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	F_FreeCiphersSide(m, l0+int32(216))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
	if v17 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v55 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4))) = v55
	F_FreeArrays(m, l0, v55)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L1
	} else {
		goto L17
	}
L5:
	;
	v20 = base.AtomicFence(m)
	v22 = v17 & int32(3)
	if v22 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v46 = base.AtomicFence(m)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
	if v47 == int32(0) {
		goto L4
	} else {
		goto L15
	}
L7:
	;
	base.MemoryFill(m, v17, int32(0), int32(80))
	goto L6
L8:
	;
	goto L9
L9:
	;
	v29 = int32(4) - v22
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	base.MemoryFill(m, v17, int32(0), v29)
	goto L12
L11:
	;
	goto L12
L12:
	;
	v32 = v17 + v29
	v33 = int32(0)
	base.MemoryFill(m, v32, v33, int32(76))
	if v22 == v33 {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	if v22 == int32(0) {
		goto L6
	} else {
		goto L14
	}
L14:
	;
	base.MemoryFill(m, v32+int32(76), int32(0), v22)
	goto L6
L15:
	;
	F_wolfSSL_Free(m, v47)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	goto L4
L17:
	;
	F_FreeKeyExchange(m, l0)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v62 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v63 != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	goto L21
L21:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
	if v82&int32(16) != 0 {
		goto L29
	} else {
		goto L30
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(0)
	goto L21
L23:
	;
	m.T0[v63].(func(*base.Module, int32, int32))(m, l0, v62+int32(4))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L1
	} else {
		goto L26
	}
L24:
	;
	v74 = v62
	goto L25
L25:
	;
	F_wolfSSL_Free(m, v74)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L1
	} else {
		goto L28
	}
L26:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v69 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = v69
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v71 == v69 {
		goto L22
	} else {
		goto L27
	}
L27:
	;
	v74 = v71
	goto L25
L28:
	;
	goto L22
L29:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v86 = F_wc_FreeRng(m, v85)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L1
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v98 != 0 {
		goto L37
	} else {
		goto L38
	}
L32:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v88 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	F_wolfSSL_Free(m, v88)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L1
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(0)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v93 & int32(-4097)
	goto L31
L36:
	;
	goto L35
L37:
	;
	F_wolfSSL_sk_ASN1_OBJECT_free(m, v98)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L1
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v103 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
	goto L39
L41:
	;
	F_wolfSSL_sk_ASN1_OBJECT_free(m, v103)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L1
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v108 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
	goto L43
L45:
	;
	F_wolfSSL_Free(m, v108)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L1
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v113 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L47
L49:
	;
	F_wolfSSL_Free(m, v113)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L1
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	F_Free_HS_Hashes(m, v118, l0)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L1
	} else {
		goto L53
	}
L52:
	;
	goto L51
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = int32(0)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	if v123 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	F_wolfSSL_Free(m, v123)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L1
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
	if v126 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L56
L58:
	;
	F_wolfSSL_Free(m, v126)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L1
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v129 = base.AtomicFence(m)
	v132 = int32(0)
	base.MemoryFill(m, l0+int32(516), v132, int32(284))
	v135 = base.AtomicFence(m)
	v136 = base.AtomicFence(m)
	v137, v137__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(56), v137, v137__h)
	base.Simd_p_v128_store(m, l0, int32(40), v7, v7__h)
	base.Simd_p_v128_store(m, l0, int32(24), v7, v7__h)
	v144 = base.AtomicFence(m)
	v145 = base.AtomicFence(m)
	base.Simd_p_v128_store(m, l0, int32(104), v7, v7__h)
	base.Simd_p_v128_store(m, l0, int32(88), v7, v7__h)
	base.Simd_p_v128_store(m, l0, int32(72), v7, v7__h)
	v152 = base.AtomicFence(m)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4)))
	if v153 == v132 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L60
L62:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
	if v242 != 0 {
		goto L91
	} else {
		goto L92
	}
L63:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v157 = base.AtomicFence(m)
	if v153&int32(3) == int32(0) {
		v206 = v156
		v207 = v153
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4)))
	if v233 == int32(0) {
		goto L62
	} else {
		goto L89
	}
L65:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v206) {
		goto L80
	} else {
		goto L81
	}
L66:
	;
	if v156 == int32(0) {
		goto L64
	} else {
		goto L67
	}
L67:
	;
	v164 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))) = uint8(v164)
	v166 = int32(1)
	v167 = v156 - v166
	v169 = v153 + v166
	if v169&int32(3) == v164 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v206 = v167
	v207 = v169
	goto L65
L69:
	;
	goto L70
L70:
	;
	if v167 == int32(0) {
		goto L64
	} else {
		goto L71
	}
L71:
	;
	v176 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 1, 1))) = uint8(v176)
	v178 = int32(2)
	v179 = v156 - v178
	v181 = v153 + v178
	if v181&int32(3) == v176 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v206 = v179
	v207 = v181
	goto L65
L73:
	;
	goto L74
L74:
	;
	if v179 == int32(0) {
		goto L64
	} else {
		goto L75
	}
L75:
	;
	v188 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 2, 1))) = uint8(v188)
	v190 = int32(3)
	v191 = v156 - v190
	v193 = v153 + v190
	if v193&v190 == v188 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v206 = v191
	v207 = v193
	goto L65
L77:
	;
	goto L78
L78:
	;
	if v191 == int32(0) {
		goto L64
	} else {
		goto L79
	}
L79:
	;
	v200 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 3, 1))) = uint8(v200)
	v202 = int32(4)
	v206 = v156 - v202
	v207 = v153 + v202
	goto L65
L80:
	;
	v213 = v206 & int32(-4)
	if v213 != 0 {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	v219 = v206
	v220 = v207
	goto L82
L82:
	;
	if v219 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	base.MemoryFill(m, v207, int32(0), v213)
	goto L85
L84:
	;
	goto L85
L85:
	;
	v219 = v206 & int32(3)
	v220 = v207 + v213
	goto L82
L86:
	;
	v228 = base.AtomicFence(m)
	goto L64
L87:
	;
	if v219 == int32(0) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	base.MemoryFill(m, v220, int32(0), v219)
	goto L86
L89:
	;
	F_wolfSSL_Free(m, v233)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L1
	} else {
		goto L90
	}
L90:
	;
	goto L62
L91:
	;
	F_wolfSSL_Free(m, v242)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L1
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 347, 1))))
	if v245 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	goto L93
L95:
	;
	v257 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4480, 1))) = uint8(v257)
	v259 = F_wolfSSL_UnloadCertsKeys(m, l0)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L1
	} else {
		goto L103
	}
L96:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
	if v248 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	F_wolfSSL_Free(m, v248)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L1
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
	if v251 == int32(0) {
		goto L95
	} else {
		goto L101
	}
L100:
	;
	goto L99
L101:
	;
	F_wolfSSL_Free(m, v251)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L1
	} else {
		goto L102
	}
L102:
	;
	goto L95
L103:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 920, 4)))
	if v261 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v262 = F_wc_FreeRsaKey(m, v261)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L1
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v270 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 924, 1))) = uint8(v270)
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 1))))
	if v272 != 0 {
		goto L112
	} else {
		goto L113
	}
L107:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 920, 4)))
	if v264 != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	F_wolfSSL_Free(m, v264)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L1
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 920, 4))) = int32(0)
	goto L106
L111:
	;
	goto L110
L112:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v277 = base.AtomicFence(m)
	if v275&int32(3) == int32(0) {
		v326 = v276
		v327 = v275
		goto L116
	} else {
		goto L117
	}
L113:
	;
	goto L114
L114:
	;
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 1))))
	if v373 != 0 {
		goto L144
	} else {
		goto L145
	}
L115:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	if v356 != 0 {
		goto L140
	} else {
		goto L141
	}
L116:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v326) {
		goto L131
	} else {
		goto L132
	}
L117:
	;
	if v276 == int32(0) {
		goto L115
	} else {
		goto L118
	}
L118:
	;
	v284 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))) = uint8(v284)
	v286 = int32(1)
	v287 = v276 - v286
	v289 = v275 + v286
	if v289&int32(3) == v284 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v326 = v287
	v327 = v289
	goto L116
L120:
	;
	goto L121
L121:
	;
	if v287 == int32(0) {
		goto L115
	} else {
		goto L122
	}
L122:
	;
	v296 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 1, 1))) = uint8(v296)
	v298 = int32(2)
	v299 = v276 - v298
	v301 = v275 + v298
	if v301&int32(3) == v296 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v326 = v299
	v327 = v301
	goto L116
L124:
	;
	goto L125
L125:
	;
	if v299 == int32(0) {
		goto L115
	} else {
		goto L126
	}
L126:
	;
	v308 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 2, 1))) = uint8(v308)
	v310 = int32(3)
	v311 = v276 - v310
	v313 = v275 + v310
	if v313&v310 == v308 {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v326 = v311
	v327 = v313
	goto L116
L128:
	;
	goto L129
L129:
	;
	if v311 == int32(0) {
		goto L115
	} else {
		goto L130
	}
L130:
	;
	v320 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 3, 1))) = uint8(v320)
	v322 = int32(4)
	v326 = v276 - v322
	v327 = v275 + v322
	goto L116
L131:
	;
	v333 = v326 & int32(-4)
	if v333 != 0 {
		goto L134
	} else {
		goto L135
	}
L132:
	;
	v339 = v326
	v340 = v327
	goto L133
L133:
	;
	if v339 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L134:
	;
	base.MemoryFill(m, v327, int32(0), v333)
	goto L136
L135:
	;
	goto L136
L136:
	;
	v339 = v326 & int32(3)
	v340 = v327 + v333
	goto L133
L137:
	;
	v348 = base.AtomicFence(m)
	goto L115
L138:
	;
	if v339 == int32(0) {
		goto L137
	} else {
		goto L139
	}
L139:
	;
	base.MemoryFill(m, v340, int32(0), v339)
	goto L137
L140:
	;
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 265, 1))))
	F_wolfSSL_Free(m, v356-v357)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L1
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	v361 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 2))) = uint16(v361)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = l0 + int32(240)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8))) = int64(21474836480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v274 - v273
	goto L114
L143:
	;
	goto L142
L144:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	if v374 != 0 {
		goto L147
	} else {
		goto L148
	}
L145:
	;
	goto L146
L146:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4)))
	if v387 == v388 {
		v396 = v387
		goto L151
	} else {
		goto L152
	}
L147:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 293, 1))))
	F_wolfSSL_Free(m, v374-v375)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L1
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v379 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 2))) = uint16(v379)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = l0 + int32(268)
	goto L146
L150:
	;
	goto L149
L151:
	;
	if v396 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L152:
	;
	if v388 == int32(0) {
		v396 = v387
		goto L151
	} else {
		goto L153
	}
L153:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 8, 4)))
	if v392 != 0 {
		v396 = v387
		goto L151
	} else {
		goto L154
	}
L154:
	;
	v393 = F_wolfSSL_BIO_free(m, v388)
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L1
	} else {
		goto L155
	}
L155:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4)))
	v396 = v395
	goto L151
L156:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 8))) = int64(0)
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4)))
	if v404 != 0 {
		goto L160
	} else {
		goto L161
	}
L157:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 8, 4)))
	if v399 != 0 {
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v400 = F_wolfSSL_BIO_free(m, v396)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L1
	} else {
		goto L159
	}
L159:
	;
	goto L156
L160:
	;
	if v404 != 0 {
		goto L164
	} else {
		goto L165
	}
L161:
	;
	goto L162
L162:
	;
	v424 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1013, 1))) = uint8(v424)
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4)))
	if v426 != 0 {
		goto L171
	} else {
		goto L172
	}
L163:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4)))
	if v418 != 0 {
		goto L167
	} else {
		goto L168
	}
L164:
	;
	F_sp_clear(m, v404+int32(24))
	mBase = m.M
	F_sp_clear(m, v404+int32(2084))
	mBase = m.M
	F_sp_clear(m, v404+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v404+int32(6208))
	mBase = m.M
	goto L166
L165:
	;
	goto L166
L166:
	;
	goto L163
L167:
	;
	F_wolfSSL_Free(m, v418)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L1
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4))) = int32(0)
	goto L162
L170:
	;
	goto L169
L171:
	;
	if v426 != 0 {
		goto L175
	} else {
		goto L176
	}
L172:
	;
	goto L173
L173:
	;
	v446 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1026, 1))) = uint8(v446)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1008, 4)))
	if v448 != 0 {
		goto L182
	} else {
		goto L183
	}
L174:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4)))
	if v440 != 0 {
		goto L178
	} else {
		goto L179
	}
L175:
	;
	F_sp_clear(m, v426+int32(24))
	mBase = m.M
	F_sp_clear(m, v426+int32(2084))
	mBase = m.M
	F_sp_clear(m, v426+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v426+int32(6208))
	mBase = m.M
	goto L177
L176:
	;
	goto L177
L177:
	;
	goto L174
L178:
	;
	F_wolfSSL_Free(m, v440)
	mBase = m.M
	v442 = m.ExcPending
	if v442 != 0 {
		goto L1
	} else {
		goto L181
	}
L179:
	;
	goto L180
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4))) = int32(0)
	goto L173
L181:
	;
	goto L180
L182:
	;
	if v448 != 0 {
		goto L186
	} else {
		goto L187
	}
L183:
	;
	goto L184
L184:
	;
	v468 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1012, 1))) = uint8(v468)
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	if v470 != 0 {
		goto L193
	} else {
		goto L194
	}
L185:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1008, 4)))
	if v462 != 0 {
		goto L189
	} else {
		goto L190
	}
L186:
	;
	F_sp_clear(m, v448+int32(24))
	mBase = m.M
	F_sp_clear(m, v448+int32(2084))
	mBase = m.M
	F_sp_clear(m, v448+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v448+int32(6208))
	mBase = m.M
	goto L188
L187:
	;
	goto L188
L188:
	;
	goto L185
L189:
	;
	F_wolfSSL_Free(m, v462)
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L1
	} else {
		goto L192
	}
L190:
	;
	goto L191
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1008, 4))) = int32(0)
	goto L184
L192:
	;
	goto L191
L193:
	;
	if v470 != 0 {
		goto L197
	} else {
		goto L198
	}
L194:
	;
	goto L195
L195:
	;
	v509 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1036, 1))) = uint8(v509)
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	F_TLSX_FreeAll(m, v511, v512)
	mBase = m.M
	v514 = m.ExcPending
	if v514 != 0 {
		goto L1
	} else {
		goto L213
	}
L196:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	if v503 != 0 {
		goto L209
	} else {
		goto L210
	}
L197:
	;
	v473 = base.AtomicFence(m)
	v475 = v470 & int32(3)
	if v475 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L198:
	;
	goto L199
L199:
	;
	goto L196
L200:
	;
	v499 = base.AtomicFence(m)
	goto L199
L201:
	;
	base.MemoryFill(m, v470, int32(0), int32(104))
	goto L200
L202:
	;
	goto L203
L203:
	;
	v482 = int32(4) - v475
	if v482 != 0 {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	base.MemoryFill(m, v470, int32(0), v482)
	goto L206
L205:
	;
	goto L206
L206:
	;
	v485 = v470 + v482
	v486 = int32(0)
	base.MemoryFill(m, v485, v486, int32(100))
	if v475 == v486 {
		goto L200
	} else {
		goto L207
	}
L207:
	;
	if v475 == int32(0) {
		goto L200
	} else {
		goto L208
	}
L208:
	;
	base.MemoryFill(m, v485+int32(100), int32(0), v475)
	goto L200
L209:
	;
	F_wolfSSL_Free(m, v503)
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L1
	} else {
		goto L212
	}
L210:
	;
	goto L211
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = int32(0)
	goto L195
L212:
	;
	goto L211
L213:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	if v515 != 0 {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	F_wolfSSL_X509_STORE_free(m, v515)
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L1
	} else {
		goto L217
	}
L215:
	;
	goto L216
L216:
	;
	F_FreeX509(m, l0+int32(1056))
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L1
	} else {
		goto L218
	}
L217:
	;
	goto L216
L218:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	if v522 != 0 {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F_wolfSSL_FreeSession(m, v523, v522)
	mBase = m.M
	v525 = m.ExcPending
	if v525 != 0 {
		goto L1
	} else {
		goto L222
	}
L220:
	;
	goto L221
L221:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 904, 4)))
	if v526 != 0 {
		goto L223
	} else {
		goto L224
	}
L222:
	;
	goto L221
L223:
	;
	F_wolfSSL_Free(m, v526)
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L1
	} else {
		goto L226
	}
L224:
	;
	goto L225
L225:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4512, 4)))
	F_wolfSSL_sk_ASN1_OBJECT_free(m, v529)
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L1
	} else {
		goto L227
	}
L226:
	;
	goto L225
L227:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4516, 4)))
	F_wolfSSL_sk_X509_NAME_pop_free(m, v532, int32(0))
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L1
	} else {
		goto L228
	}
L228:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4520, 4)))
	F_wolfSSL_sk_X509_NAME_pop_free(m, v536, int32(0))
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L1
	} else {
		goto L229
	}
L229:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4524, 4)))
	F_wolfSSL_sk_X509_NAME_pop_free(m, v540, int32(0))
	mBase = m.M
	v543 = m.ExcPending
	if v543 != 0 {
		goto L1
	} else {
		goto L230
	}
L230:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4528, 4)))
	F_wolfSSL_sk_X509_NAME_pop_free(m, v544, int32(0))
	mBase = m.M
	v547 = m.ExcPending
	if v547 != 0 {
		goto L1
	} else {
		goto L231
	}
L231:
	;
	v548 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4528, 4))) = v548
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
	F_wolfSSL_sk_X509_NAME_pop_free(m, v550, v548)
	mBase = m.M
	v553 = m.ExcPending
	if v553 != 0 {
		goto L1
	} else {
		goto L232
	}
L232:
	;
	v554 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4))) = v554
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4536, 4)))
	F_wolfSSL_sk_X509_NAME_pop_free(m, v556, v554)
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L1
	} else {
		goto L233
	}
L233:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4536, 4))) = int32(0)
	return
}
func F_wolfSSL_SHA256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	var v92 int32
	_ = v92
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v128 int32
	_ = v128
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v144 int32
	_ = v144
	var v145, v145__h uint64
	_, _ = v145, v145__h
	var v148, v148__h uint64
	_, _ = v148, v148__h
	var v151, v151__h uint64
	_, _ = v151, v151__h
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	if v8 == v4 {
		v27 = int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 108, 4))) = v4
		v16 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4))) = v16
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 8))) = int64(0)
		v20, v20__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
		base.Simd_p_v128_store(m, v8, int32(16), v20, v20__h)
		v23, v23__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
		base.Simd_p_v128_store(m, v8, v16, v23, v23__h)
		v27 = v16
	}
	if v27 == int32(0) {
		v30 = F_wc_Sha256Update(m, v8, l0, l1)
		mBase = m.M
		if v30 == int32(0) {
			if l2 != 0 {
				v36 = l2
			} else {
				v36 = int32(18972832)
			}
			v38 = int32(-173)
			if v8 == int32(0) {
				v159 = v38
			} else {
				if v36 == int32(0) {
					v159 = v38
				} else {
					v43 = F_Sha256Final(m, v8)
					mBase = m.M
					if v43 != 0 {
						v159 = v43
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
						v45 = int32(16)
						v48 = int32(-16711936)
						v50 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(base.Ui32((v44^base.I32_rotr(v44, v45))&v48)>>(uint(v50)%32)) ^ base.I32_rotr(v44, v50)
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(base.Ui32((v56^base.I32_rotr(v56, v45))&v48)>>(uint(v50)%32)) ^ base.I32_rotr(v56, v50)
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = int32(base.Ui32((v68^base.I32_rotr(v68, v45))&v48)>>(uint(v50)%32)) ^ base.I32_rotr(v68, v50)
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = int32(base.Ui32((v80^base.I32_rotr(v80, v45))&v48)>>(uint(v50)%32)) ^ base.I32_rotr(v80, v50)
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(base.Ui32((v92^base.I32_rotr(v92, v45))&v48)>>(uint(v50)%32)) ^ base.I32_rotr(v92, v50)
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(base.Ui32((v104^base.I32_rotr(v104, v45))&v48)>>(uint(v50)%32)) ^ base.I32_rotr(v104, v50)
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(base.Ui32((v116^base.I32_rotr(v116, v45))&v48)>>(uint(v50)%32)) ^ base.I32_rotr(v116, v50)
						v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(base.Ui32((v128^base.I32_rotr(v128, v45))&v48)>>(uint(v50)%32)) ^ base.I32_rotr(v128, v50)
						v144 = int32(0)
						v148, v148__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
						v151, v151__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
						base.Simd_p_fx59(m, v8, v36, v148, v148__h, v151, v151__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4))) = v144
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 8))) = int64(0)
						v159 = v144
					}
				}
			}
			if v159 != 0 {
				v160 = int32(0)
			} else {
				v160 = v36
			}
			v161 = v160
		} else {
			v161 = v4
		}
		if v8 != 0 {
			v164 = base.AtomicFence(m)
			v166 = v8 & int32(3)
			if v166 == int32(0) {
				base.MemoryFill(m, v8, int32(0), int32(112))
			} else {
				v173 = int32(4) - v166
				if v173 != 0 {
					base.MemoryFill(m, v8, int32(0), v173)
				} else {
				}
				v176 = v8 + v173
				v177 = int32(0)
				base.MemoryFill(m, v176, v177, int32(108))
				if v166 == v177 {
				} else {
					if v166 == int32(0) {
					} else {
						base.MemoryFill(m, v176+int32(108), int32(0), v166)
					}
				}
			}
			v190 = base.AtomicFence(m)
		} else {
		}
		v194 = v161
	} else {
		v194 = v4
	}
	m.G0 = v8 + int32(112)
	return v194
}
func F_wolfSSL_SHA384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v25 int32
	_ = v25
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v55 int32
	_ = v55
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v59 int32
	_ = v59
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v78, v78__h uint64
	_, _ = v78, v78__h
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(224)
	m.G0 = v8
	if v8 == v4 {
		v34 = int32(-173)
	} else {
		v15, v15__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
		base.Simd_p_v128_store(m, v8, int32(48), v15, v15__h)
		v18, v18__h = 0x67332667ffc00b31, 0x8eb44a8768581511
		base.Simd_p_v128_store(m, v8, int32(32), v18, v18__h)
		v21, v21__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
		base.Simd_p_v128_store(m, v8, int32(16), v21, v21__h)
		v24, v24__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
		v25 = int32(0)
		base.Simd_p_v128_store(m, v8, v25, v24, v24__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = v25
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 4))) = v4
		v30, v30__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v8, int32(200), v30, v30__h)
		v34 = v25
	}
	if v34 == int32(0) {
		v37 = F_wc_Sha512Update(m, v8, l0, l1)
		mBase = m.M
		if v37 == int32(0) {
			if l2 != 0 {
				v43 = l2
			} else {
				v43 = int32(18972864)
			}
			v45 = int32(-173)
			if v8 == int32(0) {
				v81 = v45
			} else {
				if v43 == int32(0) {
					v81 = v45
				} else {
					v50 = F_Sha512Final(m, v8)
					mBase = m.M
					if v50 != 0 {
						v81 = v50
					} else {
						v51 = int32(32)
						v55 = int32(16)
						v59 = int32(0)
						v63, v63__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
						v66, v66__h = 0x67332667ffc00b31, 0x8eb44a8768581511
						v69, v69__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
						v72, v72__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
						base.Simd_p_fx290(m, v8, v43, v63, v63__h, v66, v66__h, v69, v69__h, v72, v72__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = v59
						v78, v78__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v8, int32(200), v78, v78__h)
						v81 = v59
					}
				}
			}
			if v81 != 0 {
				v82 = int32(0)
			} else {
				v82 = v43
			}
			v83 = v82
		} else {
			v83 = v4
		}
		if v8 != 0 {
			v86 = base.AtomicFence(m)
			v88 = v8 & int32(3)
			if v88 == int32(0) {
				base.MemoryFill(m, v8, int32(0), int32(224))
			} else {
				v95 = int32(4) - v88
				if v95 != 0 {
					base.MemoryFill(m, v8, int32(0), v95)
				} else {
				}
				v98 = v8 + v95
				v99 = int32(0)
				base.MemoryFill(m, v98, v99, int32(220))
				if v88 == v99 {
				} else {
					if v88 == int32(0) {
					} else {
						base.MemoryFill(m, v98+int32(220), int32(0), v88)
					}
				}
			}
			v112 = base.AtomicFence(m)
		} else {
		}
		v116 = v83
	} else {
		v116 = v4
	}
	m.G0 = v8 + int32(224)
	return v116
}
func F_wolfSSL_SecureResume(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
		if v6&int32(3) == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(-344)
			return int32(-1)
		} else {
			v15 = F__Rehandshake(m, l0)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				return v15
			}
		}
	}
}
func F_wolfSSL_SetCertCbCtx(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_SetIOReadCtx(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_UseClientSuites(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v6 | int32(524288)
		return int32(0)
	}
}
func F_wolfSSL_UseSupportedCurve(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v4 = int32(-173)
	if l0 == int32(0) {
		v31 = v4
		return v31
	} else {
		v11 = (l1 - int32(15)) & int32(65535)
		if base.Ui32(v11) <= base.Ui32(int32(245)) {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(15930416))), 0, 1))))
			v17 = v16
		} else {
			v17 = int32(0)
		}
		if v17 == int32(0) {
			v31 = v4
			return v31
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v20 | int32(131072)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
			v27 = F_TLSX_UseSupportedCurve(m, l0+int32(4496), l1, v26)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v31 = v27
				return v31
			}
		}
	}
}
func F_wolfSSL_accept_TLSv13(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h uint64
	_, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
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
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v169 int32
	_ = v169
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v215 int32
	_ = v215
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v242 int32
	_ = v242
	var v252 int32
	_ = v252
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v354, v354__h uint64
	_, _ = v354, v354__h
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404, v404__h uint64
	_, _ = v404, v404__h
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v532 int32
	_ = v532
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	var v569, v569__h uint64
	_, _ = v569, v569__h
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v588 int32
	_ = v588
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v613 int32
	_ = v613
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v674 int32
	_ = v674
	var v682 int32
	_ = v682
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v717 int32
	_ = v717
	var v730 int32
	_ = v730
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v796 int32
	_ = v796
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v836 int32
	_ = v836
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	var v898 int32
	_ = v898
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v926 int32
	_ = v926
	var v928 int32
	_ = v928
	var v931 int32
	_ = v931
	var v938 int32
	_ = v938
	var v960 int32
	_ = v960
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v969 int32
	_ = v969
	var v975 int32
	_ = v975
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	var v1001 int32
	_ = v1001
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1043 int32
	_ = v1043
	var v1046 int32
	_ = v1046
	var v1049 int32
	_ = v1049
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1070 int32
	_ = v1070
	var v1072 int32
	_ = v1072
	var v1082 int32
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1090 int32
	_ = v1090
	var v1092 int32
	_ = v1092
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1109 int32
	_ = v1109
	var v1112 int32
	_ = v1112
	var v1114 int32
	_ = v1114
	var v1120 int32
	_ = v1120
	var v1122 int32
	_ = v1122
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1139 int32
	_ = v1139
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1150 int32
	_ = v1150
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1162 int32
	_ = v1162
	var v1164 int32
	_ = v1164
	var v1170 int32
	_ = v1170
	var v1172 int32
	_ = v1172
	var v1174 int32
	_ = v1174
	var v1180 int32
	_ = v1180
	var v1190 int32
	_ = v1190
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1207 int32
	_ = v1207
	var v1213 int32
	_ = v1213
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1227 int32
	_ = v1227
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1235 int32
	_ = v1235
	var v1237 int32
	_ = v1237
	var v1238 int32
	_ = v1238
	var v1243 int32
	_ = v1243
	var v1245 int32
	_ = v1245
	var v1248 int32
	_ = v1248
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1255 int32
	_ = v1255
	var v1261 int32
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1265 int32
	_ = v1265
	var v1274 int32
	_ = v1274
	var v1277 int32
	_ = v1277
	var v1282 int32
	_ = v1282
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if l0 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v1282 + int32(16)
	return v1277
L2:
	;
	v1277 = int32(-1)
	v1282 = v11
	goto L1
L3:
	;
	goto L4
L4:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v16&int32(3) != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v19 = int32(-344)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v19
	F_WOLFSSL_ERROR_LINE(m, v19, int32(8815616), int32(14778), int32(8707437), int32(0))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v33 = F_ReinitSSL(m, l0, v31, int32(0))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L8
	} else {
		goto L10
	}
L8:
	;
	return int32(0)
L9:
	;
	v1277 = int32(-1)
	v1282 = v11
	goto L1
L10:
	;
	if v33 != 0 {
		v1277 = v33
		v1282 = v11
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 4)))
	if v36 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v62 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L13:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	if v37 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v49 != 0 {
		goto L20
	} else {
		goto L21
	}
L15:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v38 != 0 {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v39 = int32(-317)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v39
	F_WOLFSSL_ERROR_LINE(m, v39, int32(8815616), int32(14834), int32(8707437), int32(0))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L8
	} else {
		goto L19
	}
L18:
	;
	goto L17
L19:
	;
	v1277 = int32(-1)
	v1282 = v11
	goto L1
L20:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v50 != 0 {
		goto L12
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v51 = int32(-317)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v51
	F_WOLFSSL_ERROR_LINE(m, v51, int32(8815616), int32(14853), int32(8707437), int32(0))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L8
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	v1277 = int32(-1)
	v1282 = v11
	goto L1
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v66
	F_WOLFSSL_ERROR_LINE(m, v66, int32(8815616), int32(14917), int32(8707437), int32(0))
	mBase = m.M
	v1274 = m.ExcPending
	if v1274 != 0 {
		goto L8
	} else {
		goto L343
	}
L26:
	;
	v87 = F_RetrySendAlert(m, l0)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L8
	} else {
		goto L33
	}
L27:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))))
	v66 = F_SendBuffered(m, l0)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L8
	} else {
		goto L28
	}
L28:
	;
	if v66 != 0 {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4)))
	if v68 != 0 {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))))
	if v69|base.B2i32(int32(base.Ui32(int32(24556))>>(uint(v65)%32))&base.B2i32(base.Ui32(v65) < base.Ui32(int32(15))) == int32(0)) != 0 {
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))))
	v80 = v78 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v80)
	F_FreeAsyncCtx(m, l0, int32(0))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L8
	} else {
		goto L32
	}
L32:
	;
	goto L26
L33:
	;
	if v87 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v87
	F_WOLFSSL_ERROR_LINE(m, v87, int32(8815616), int32(14925), int32(8707437), int32(0))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L8
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v97 = int32(-1)
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))))
	switch v98 {
	case 0, 1:
		goto L52
	case 2:
		goto L51
	case 3:
		goto L50
	case 4:
		goto L49
	case 5:
		goto L48
	case 6:
		goto L47
	case 7:
		goto L46
	case 8:
		goto L45
	case 9:
		v1084 = l0
		v1090 = v11
		goto L44
	case 10:
		v1114 = l0
		v1120 = v11
		goto L43
	case 11:
		v1144 = l0
		v1150 = v11
		goto L42
	case 12:
		v1164 = l0
		v1170 = v11
		goto L41
	case 13:
		v1174 = l0
		v1180 = v11
		goto L40
	case 14:
		v1207 = l0
		v1213 = v11
		goto L39
	case 15:
		v1237 = l0
		v1238 = v97
		v1243 = v11
		goto L38
	default:
		v1277 = v97
		v1282 = v11
		goto L1
	}
L37:
	;
	v1277 = int32(-1)
	v1282 = v11
	goto L1
L38:
	;
	v1245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 160, 4)))
	if v1245 == int32(0) {
		goto L334
	} else {
		goto L335
	}
L39:
	;
	v1215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 808, 4)))
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 804, 4)))
	if v1216&int32(33792) != int32(1024) {
		v1229 = v1215
		goto L330
	} else {
		goto L331
	}
L40:
	;
	goto L324
L41:
	;
	v1172 = int32(13)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1164)), 831, 1))) = uint8(v1172)
	v1174 = v1164
	v1180 = v1170
	goto L40
L42:
	;
	v1152 = F_SendTls13Finished(m, v1144)
	mBase = m.M
	v1153 = m.ExcPending
	if v1153 != 0 {
		goto L8
	} else {
		goto L320
	}
L43:
	;
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 804, 4)))
	if v1122&int32(32768) != 0 {
		goto L314
	} else {
		goto L315
	}
L44:
	;
	v1092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 804, 4)))
	if v1092&int32(32768) != 0 {
		goto L308
	} else {
		goto L309
	}
L45:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v796&int32(32768) != 0 {
		goto L218
	} else {
		goto L219
	}
L46:
	;
	v262 = F_TLSX_KeyShare_DeriveSecret(m, l0)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L8
	} else {
		goto L82
	}
L47:
	;
	v252 = int32(7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v252)
	goto L46
L48:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 811, 1))))
	if v225&int32(32) != 0 {
		goto L76
	} else {
		goto L77
	}
L49:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if v179 != int32(2) {
		goto L67
	} else {
		goto L68
	}
L50:
	;
	v169 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v169)
	goto L49
L51:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if v145 != int32(2) {
		goto L50
	} else {
		goto L63
	}
L52:
	;
	goto L54
L53:
	;
	v122 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v122)
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v124)
	v127 = v11 + int32(14)
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	v129 = int32(3)
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 1, 1))))
	goto L60
L54:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))))
	if base.Ui32(int32(11)) < base.Ui32(v107) {
		goto L53
	} else {
		goto L56
	}
L55:
	;
	F_WOLFSSL_ERROR_LINE(m, v110, int32(8815616), int32(14950), int32(8707437), int32(0))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L8
	} else {
		goto L59
	}
L56:
	;
	v110 = F_ProcessReply(m, l0)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L8
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v110
	if int32(0) <= v110 {
		goto L54
	} else {
		goto L58
	}
L58:
	;
	goto L55
L59:
	;
	v1277 = int32(-1)
	v1282 = v11
	goto L1
L60:
	;
	if base.B2i32(v128 == v129)&base.B2i32(base.Ui32(v129) < base.Ui32(v131)) != 0 {
		goto L51
	} else {
		goto L61
	}
L61:
	;
	v135 = F_wolfSSL_accept(m, l0)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L8
	} else {
		goto L62
	}
L62:
	;
	v1277 = v135
	v1282 = v11
	goto L1
L63:
	;
	v149 = F_SendTls13ServerHello(m, l0, int32(6))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L8
	} else {
		goto L64
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v149
	if v149 == int32(0) {
		goto L50
	} else {
		goto L65
	}
L65:
	;
	F_WOLFSSL_ERROR_LINE(m, v149, int32(8815616), int32(14976), int32(8707437), int32(0))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L8
	} else {
		goto L66
	}
L66:
	;
	v1277 = int32(-1)
	v1282 = v11
	goto L1
L67:
	;
	v215 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v215)
	goto L48
L68:
	;
	v182 = int32(11)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))) = uint8(v182)
	goto L69
L69:
	;
	v192 = F_ProcessReply(m, l0)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L8
	} else {
		goto L72
	}
L70:
	;
	F_WOLFSSL_ERROR_LINE(m, v192, int32(8815616), int32(15008), int32(8707437), int32(0))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L8
	} else {
		goto L75
	}
L71:
	;
	goto L70
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v192
	if v192 < int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))))
	if base.Ui32(v197) <= base.Ui32(int32(11)) {
		goto L69
	} else {
		goto L74
	}
L74:
	;
	goto L67
L75:
	;
	v1277 = int32(-1)
	v1282 = v11
	goto L1
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(-327)
	v1277 = int32(-1)
	v1282 = v11
	goto L1
L77:
	;
	goto L78
L78:
	;
	v232 = F_SendTls13ServerHello(m, l0, int32(2))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L8
	} else {
		goto L79
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v232
	if v232 == int32(0) {
		goto L47
	} else {
		goto L80
	}
L80:
	;
	F_WOLFSSL_ERROR_LINE(m, v232, int32(8815616), int32(15037), int32(8707437), int32(0))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L8
	} else {
		goto L81
	}
L81:
	;
	v1277 = int32(-1)
	v1282 = v11
	goto L1
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v262
	if v262 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v1277 = int32(-1)
	v1282 = v11
	goto L1
L84:
	;
	goto L85
L85:
	;
	v266 = m.G0
	v268 = v266 - int32(80)
	m.G0 = v268
	v270 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v270)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))) = uint8(v270)
	v274 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 14, 2))) = uint16(v274)
	v276 = F_TLSX_SupportedCurve_CheckPriority(m, l0)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L8
	} else {
		goto L87
	}
L86:
	;
	m.G0 = v268 + int32(80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v771
	if v771 != 0 {
		goto L214
	} else {
		goto L215
	}
L87:
	;
	if v276 != 0 {
		v771 = v276
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v278 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v771 = int32(-173)
	goto L86
L90:
	;
	goto L91
L91:
	;
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	v290 = m.G0
	v292 = v290 - int32(288)
	m.G0 = v292
	switch v286 - int32(4) {
	case 0:
		goto L96
	case 1:
		goto L95
	default:
		v348 = int32(-232)
		goto L93
	}
L92:
	;
	if v348 != 0 {
		goto L109
	} else {
		goto L110
	}
L93:
	;
	m.G0 = v292 + int32(288)
	goto L92
L94:
	;
	if v327 != 0 {
		v348 = v327
		goto L93
	} else {
		goto L105
	}
L95:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	v314 = F_wc_InitSha384_ex(m, v292, v312, v313)
	mBase = m.M
	if v314 != 0 {
		v348 = v314
		goto L93
	} else {
		goto L101
	}
L96:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	v299 = F_wc_InitSha256_ex(m, v292, v297, v298)
	mBase = m.M
	if v299 != 0 {
		v348 = v299
		goto L93
	} else {
		goto L97
	}
L97:
	;
	v300 = int32(0)
	v302 = F_wc_Sha256Update(m, v292, v300, v300)
	mBase = m.M
	if v302 == v300 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v307 = F_wc_Sha256Final(m, v292, v292+int32(224))
	mBase = m.M
	v308 = v307
	goto L100
L99:
	;
	v308 = v302
	goto L100
L100:
	;
	F_wc_Sha224Free(m, v292)
	mBase = m.M
	v327 = v308
	v328 = int32(6)
	v329 = int32(32)
	goto L94
L101:
	;
	v315 = int32(0)
	v317 = F_wc_Sha512Update(m, v292, v315, v315)
	mBase = m.M
	if v317 == v315 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v322 = F_wc_Sha384Final(m, v292, v292+int32(224))
	mBase = m.M
	v323 = v322
	goto L104
L103:
	;
	v323 = v317
	goto L104
L104:
	;
	F_wc_Sha512Free(m, v292)
	mBase = m.M
	v327 = v323
	v328 = int32(7)
	v329 = int32(48)
	goto L94
L105:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if v330 != int32(4) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v348 = int32(-326)
	goto L93
L107:
	;
	goto L108
L108:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v346 = F_wc_Tls13_HKDF_Expand_Label_ex(m, v268+int32(16), v329, v278+int32(117), v329, int32(15930920), int32(6), int32(15930927), int32(7), v292+int32(224), v329, v328, v342, v345)
	mBase = m.M
	v348 = v346
	goto L93
L109:
	;
	v353 = base.AtomicFence(m)
	v354, v354__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v268, int32(64), v354, v354__h)
	base.Simd_p_v128_store(m, v268, int32(48), v354, v354__h)
	base.Simd_p_v128_store(m, v268, int32(32), v354, v354__h)
	base.Simd_p_v128_store(m, v268, int32(16), v354, v354__h)
	v366 = base.AtomicFence(m)
	v771 = v348
	goto L86
L110:
	;
	goto L111
L111:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 4, 4)))
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 4)))
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	if v376 == int32(5) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v379 = int32(7)
	goto L114
L113:
	;
	v379 = int32(0)
	goto L114
L114:
	;
	if v376 == int32(4) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v382 = int32(6)
	goto L117
L116:
	;
	v382 = v379
	goto L117
L117:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	switch v382 - int32(6) {
	case 0:
		v396 = int32(32)
		goto L120
	case 1:
		goto L121
	default:
		v402 = int32(-173)
		goto L119
	}
L118:
	;
	v403 = base.AtomicFence(m)
	v404, v404__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v268, int32(64), v404, v404__h)
	base.Simd_p_v128_store(m, v268, int32(48), v404, v404__h)
	base.Simd_p_v128_store(m, v268, int32(32), v404, v404__h)
	base.Simd_p_v128_store(m, v268, int32(16), v404, v404__h)
	v416 = base.AtomicFence(m)
	if v402 != 0 {
		v771 = v402
		goto L86
	} else {
		goto L128
	}
L119:
	;
	goto L118
L120:
	;
	if v372 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	v396 = int32(48)
	goto L120
L122:
	;
	v399 = v372
	goto L124
L123:
	;
	if v396 != 0 {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	v400 = F_wc_HKDF_Extract_ex(m, v382, v268+int32(16), v371, v368, v399, v368, v385, v388)
	mBase = m.M
	v402 = v400
	goto L119
L125:
	;
	base.MemoryFill(m, v368, int32(0), v396)
	goto L127
L126:
	;
	goto L127
L127:
	;
	v399 = v396
	goto L124
L128:
	;
	v420 = F_DeriveTls13Keys(m, l0, int32(2), int32(3), int32(1))
	mBase = m.M
	if v420 != 0 {
		v771 = v420
		goto L86
	} else {
		goto L129
	}
L129:
	;
	v422 = F_SetKeysSide(m, l0, int32(3))
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L8
	} else {
		goto L130
	}
L130:
	;
	if v422 != 0 {
		v771 = v422
		goto L86
	} else {
		goto L131
	}
L131:
	;
	v426 = v268 + int32(14)
	v427 = int32(0)
	v431 = m.G0
	v433 = v431 - int32(32)
	m.G0 = v433
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 30, 2))) = uint16(v427)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 24, 1))) = uint8(v427)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 16, 8))) = int64(0)
	switch int32(6) {
	case 0:
		goto L145
	default:
		goto L137
	case 4:
		goto L142
	case 6:
		goto L144
	case 9:
		goto L143
	}
L132:
	;
	if v546 != 0 {
		v771 = v546
		goto L86
	} else {
		goto L164
	}
L133:
	;
	m.G0 = v433 + int32(32)
	goto L132
L134:
	;
	v542 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 2))))
	v543 = v532 + int32(2) + v542
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 2))) = uint16(v543)
	v546 = int32(0)
	goto L133
L135:
	;
	goto L134
L136:
	;
	v511 = F_IsTLS(m, l0)
	mBase = m.M
	if v511 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L137:
	;
	goto L136
L138:
	;
	v476 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 14, 2))) = uint16(v476)
	v480 = F_IsAtLeastTLSv1_3(m, v433+int32(14))
	mBase = m.M
	if v480 != 0 {
		goto L150
	} else {
		goto L151
	}
L139:
	;
	if v445 == int32(19) {
		goto L138
	} else {
		goto L149
	}
L140:
	;
	if int32(1)<<(uint(v447)%32)&int32(69633) != 0 {
		goto L138
	} else {
		goto L148
	}
L141:
	;
	if l0 == int32(0) {
		v532 = v427
		goto L135
	} else {
		goto L147
	}
L142:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 16, 8))) = int64(-1)
	v462 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 24, 1))) = uint8(v462)
	v464 = int32(63479)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 21, 2))) = uint16(v464)
	goto L141
L143:
	;
	v456 = int32(223)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 16, 1))) = uint8(v456)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 17, 8))) = int64(-1)
	goto L141
L144:
	;
	v450 = int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 23, 1))) = uint8(v450)
	v452 = int32(2056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 21, 2))) = uint16(v452)
	v454 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 17, 1))) = uint8(v454)
	goto L141
L145:
	;
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(817))), 0, 1))))
	v447 = v445 - int32(192)
	if base.Ui32(v447) <= base.Ui32(int32(16)) {
		goto L140
	} else {
		goto L146
	}
L146:
	;
	goto L139
L147:
	;
	goto L136
L148:
	;
	goto L139
L149:
	;
	v474 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 17, 1))) = uint8(v474)
	goto L138
L150:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 16, 8))) = int64(-1)
	v483 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 24, 1))) = uint8(v483)
	v485 = int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 21, 1))) = uint8(v485)
	v489 = v485
	goto L152
L151:
	;
	v489 = int32(8)
	goto L152
L152:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 22, 1))) = uint8(v489)
	goto L137
L156:
	;
	v532 = v525
	goto L135
L157:
	;
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v514 != int32(254) {
		v525 = v427
		goto L156
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	v522 = F_TLSX_GetSize(m, v517, v433+int32(16), int32(8), v433+int32(30))
	mBase = m.M
	if v522 != 0 {
		v546 = v522
		goto L133
	} else {
		goto L161
	}
L160:
	;
	goto L159
L161:
	;
	v523 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 30, 2))))
	v525 = v523
	goto L156
L164:
	;
	v553 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 14, 2))))
	v555 = v553 + int32(111)
	v556 = F_CheckAvailableSize(m, l0, v555)
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L8
	} else {
		goto L165
	}
L165:
	;
	if v556 != 0 {
		v771 = v556
		goto L86
	} else {
		goto L166
	}
L166:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v562 = v558 + (v559 + v560)
	goto L167
L167:
	;
	v563 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 14, 2))))
	v564 = int32(22)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 1))) = uint8(v564)
	v568 = int32(0)
	v569, v569__h = base.Simd_p_v128_load8_lane(m, l0, int32(494), v568, 0x800000300, 0x0)
	v571 = v563 + int32(4)
	v572 = int32(8)
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(v569, v569__h, int32(2), int32(base.Ui32(v571)>>(uint(v572)%32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(3), v571)
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v563)>>(uint(v572)%32)))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v563)
	base.Simd_p_v128_store64_lane(m, v562, int32(1), v568, __sv1, __sv1__h)
	v588 = v562 + int32(9)
	v595 = m.G0
	v597 = v595 - int32(32)
	m.G0 = v597
	if l0 == v568 {
		goto L171
	} else {
		goto L172
	}
L168:
	;
	if v730 != 0 {
		v771 = v730
		goto L86
	} else {
		goto L202
	}
L169:
	;
	m.G0 = v597 + int32(32)
	goto L168
L170:
	;
	v730 = v674
	goto L169
L171:
	;
	v730 = v568
	goto L169
L172:
	;
	v602 = F_IsTLS(m, l0)
	mBase = m.M
	if v602 == int32(0) {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	v608 = base.B2i32(v605 == int32(254))
	goto L175
L174:
	;
	v608 = int32(1)
	goto L175
L175:
	;
	if v588 == int32(0) {
		goto L171
	} else {
		goto L176
	}
L176:
	;
	if v608 == int32(0) {
		goto L171
	} else {
		goto L177
	}
L177:
	;
	v613 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 24, 1))) = uint8(v613)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 16, 8))) = int64(0)
	switch int32(6) {
	case 0:
		goto L185
	default:
		goto L178
	case 4:
		goto L184
	case 6:
		goto L183
	case 9:
		goto L182
	}
L178:
	;
	v665 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 30, 2))) = uint16(v665)
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	v674 = F_TLSX_Write(m, v667, v562+int32(11), v597+int32(16), v572, v597+int32(30))
	mBase = m.M
	if v674 != 0 {
		goto L170
	} else {
		goto L192
	}
L179:
	;
	v650 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 14, 2))) = uint16(v650)
	v654 = F_IsAtLeastTLSv1_3(m, v597+int32(14))
	mBase = m.M
	if v654 != 0 {
		goto L189
	} else {
		goto L190
	}
L180:
	;
	if v621 == int32(19) {
		goto L179
	} else {
		goto L188
	}
L181:
	;
	if int32(1)<<(uint(v623)%32)&int32(69633) != 0 {
		goto L179
	} else {
		goto L187
	}
L182:
	;
	v638 = int32(223)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 16, 1))) = uint8(v638)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 17, 8))) = int64(-1)
	goto L178
L183:
	;
	v632 = int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 23, 1))) = uint8(v632)
	v634 = int32(2056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 21, 2))) = uint16(v634)
	v636 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 17, 1))) = uint8(v636)
	goto L178
L184:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 16, 8))) = int64(-1)
	v628 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 24, 1))) = uint8(v628)
	v630 = int32(63479)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 21, 2))) = uint16(v630)
	goto L178
L185:
	;
	v621 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(817))), 0, 1))))
	v623 = v621 - int32(192)
	if base.Ui32(v623) <= base.Ui32(int32(16)) {
		goto L181
	} else {
		goto L186
	}
L186:
	;
	goto L180
L187:
	;
	goto L180
L188:
	;
	v648 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 17, 1))) = uint8(v648)
	goto L179
L189:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 16, 8))) = int64(-1)
	v657 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 24, 1))) = uint8(v657)
	v659 = int32(63479)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 21, 2))) = uint16(v659)
	goto L178
L190:
	;
	goto L191
L191:
	;
	v661 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 22, 1))) = uint8(v661)
	goto L178
L192:
	;
	goto L196
L193:
	;
	if int32(0)&base.B2i32(base.Ui32(v682&int32(65535)) < base.Ui32(int32(3))) != 0 {
		goto L171
	} else {
		goto L200
	}
L196:
	;
	goto L197
L197:
	;
	v682 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 30, 2))))
	goto L193
L200:
	;
	v710 = v682 - int32(2)
	v711 = int32(8)
	v717 = v710<<(uint(v711)%32) | int32(base.Ui32(v710&int32(65280))>>(uint(v711)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 2))) = uint16(v717)
	goto L171
L202:
	;
	v734 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 14, 2))))
	v735 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 1))))
	v736 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
	if v736 != 0 {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v744 = F_AddPacketInfo(m, l0, int32(8475886), int32(22), v562, v555, int32(1), int32(0), v743)
	mBase = m.M
	v745 = m.ExcPending
	if v745 != 0 {
		goto L8
	} else {
		goto L206
	}
L204:
	;
	goto L205
L205:
	;
	v747 = int32(0)
	v755 = F_BuildTls13Message(m, l0, v562, v555, v562+int32(5), v734+int32(4), int32(22), int32(1), v747, l0)
	mBase = m.M
	v756 = m.ExcPending
	if v756 != 0 {
		goto L8
	} else {
		goto L208
	}
L206:
	;
	if v744 != 0 {
		v771 = v744
		goto L86
	} else {
		goto L207
	}
L207:
	;
	goto L205
L208:
	;
	if v755 < int32(0) {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v771 = v755
	goto L86
L210:
	;
	goto L211
L211:
	;
	v759 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v759)
	v761 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v761)
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v763 + v755
	v766 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
	if v766&v759 != 0 {
		v771 = v747
		goto L86
	} else {
		goto L212
	}
L212:
	;
	v769 = F_SendBuffered(m, l0)
	mBase = m.M
	v770 = m.ExcPending
	if v770 != 0 {
		goto L8
	} else {
		goto L213
	}
L213:
	;
	v771 = v769
	goto L86
L214:
	;
	F_WOLFSSL_ERROR_LINE(m, v771, int32(8815616), int32(15073), int32(8707437), int32(0))
	mBase = m.M
	v784 = m.ExcPending
	if v784 != 0 {
		goto L8
	} else {
		goto L217
	}
L215:
	;
	goto L216
L216:
	;
	v786 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v786)
	goto L45
L217:
	;
	v1277 = int32(-1)
	v1282 = v11
	goto L1
L218:
	;
	v1082 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))) = uint8(v1082)
	v1084 = l0
	v1090 = v11
	goto L44
L219:
	;
	if v796&int32(1024) != 0 {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	v801 = m.G0
	v803 = v801 - int32(16)
	m.G0 = v803
	v805 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v805)
	v807 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v807&int32(3) != 0 {
		goto L224
	} else {
		goto L225
	}
L221:
	;
	goto L222
L222:
	;
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v1072 | int32(2097152)
	goto L218
L223:
	;
	m.G0 = v803 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v1054
	if v1054 == int32(0) {
		goto L218
	} else {
		goto L306
	}
L224:
	;
	v1054 = int32(-344)
	goto L223
L225:
	;
	goto L226
L226:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v813 = F_TLSX_SignatureAlgorithms_New(m, l0, int32(0), v812)
	mBase = m.M
	v814 = m.ExcPending
	if v814 != 0 {
		goto L8
	} else {
		goto L227
	}
L227:
	;
	if v813 == int32(0) {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v1054 = int32(-303)
	goto L223
L229:
	;
	goto L230
L230:
	;
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v822 = F_TLSX_Push(m, l0+int32(4496), int32(13), v813, v821)
	mBase = m.M
	v823 = m.ExcPending
	if v823 != 0 {
		goto L8
	} else {
		goto L231
	}
L231:
	;
	if v822 != 0 {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	F_TLSX_SignatureAlgorithms_FreeAll(m, v813, v824)
	mBase = m.M
	v826 = m.ExcPending
	if v826 != 0 {
		goto L8
	} else {
		goto L235
	}
L233:
	;
	goto L234
L234:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 12, 4))) = int32(1)
	v829 = int32(13)
	v831 = v803 + int32(12)
	v832 = int32(0)
	v834 = m.G0
	v836 = v834 - int32(32)
	m.G0 = v836
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 30, 2))) = uint16(v832)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 24, 1))) = uint8(v832)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 16, 8))) = int64(0)
	if l0 == v832 {
		v975 = v832
		goto L237
	} else {
		goto L238
	}
L235:
	;
	v1054 = v822
	goto L223
L236:
	;
	if v975 != 0 {
		v1054 = v975
		goto L223
	} else {
		goto L290
	}
L237:
	;
	m.G0 = v836 + int32(32)
	goto L236
L238:
	;
	v846 = F_IsTLS(m, l0)
	mBase = m.M
	if v846 == int32(0) {
		goto L239
	} else {
		goto L240
	}
L239:
	;
	v849 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v849 != int32(254) {
		v975 = v832
		goto L237
	} else {
		goto L242
	}
L240:
	;
	goto L241
L241:
	;
	goto L246
L242:
	;
	goto L241
L243:
	;
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v921 != 0 {
		goto L271
	} else {
		goto L272
	}
L244:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 21, 1))) = uint8(v918)
	goto L243
L246:
	;
	goto L247
L247:
	;
	goto L263
L263:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 16, 8))) = int64(-1)
	v898 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 24, 1))) = uint8(v898)
	v900 = int32(223)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 17, 1))) = uint8(v900)
	v902 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v902&int32(3) == int32(0) {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v907 = int32(127)
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4528, 4)))
	if v908 != 0 {
		v918 = v907
		goto L244
	} else {
		goto L267
	}
L265:
	;
	goto L266
L266:
	;
	v912 = int32(127)
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
	if v913 != 0 {
		v918 = v912
		goto L244
	} else {
		goto L269
	}
L267:
	;
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 64, 4)))
	if v910 != 0 {
		v918 = v907
		goto L244
	} else {
		goto L268
	}
L268:
	;
	goto L266
L269:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 68, 4)))
	if v915 == int32(0) {
		goto L243
	} else {
		goto L270
	}
L270:
	;
	v918 = v912
	goto L244
L271:
	;
	v926 = F_TLSX_GetSize(m, v921, v836+int32(16), v829, v836+int32(30))
	mBase = m.M
	if v926 != 0 {
		v975 = v926
		goto L237
	} else {
		goto L274
	}
L272:
	;
	goto L273
L273:
	;
	v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v928 == int32(0) {
		goto L275
	} else {
		goto L276
	}
L274:
	;
	goto L273
L275:
	;
	goto L280
L276:
	;
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 344, 4)))
	if v931 == int32(0) {
		goto L275
	} else {
		goto L277
	}
L277:
	;
	v938 = F_TLSX_GetSize(m, v931, v836+int32(16), v829, v836+int32(30))
	mBase = m.M
	if v938 != 0 {
		v975 = v938
		goto L237
	} else {
		goto L278
	}
L278:
	;
	goto L275
L279:
	;
	v962 = int32(0)
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 0, 4)))
	if v960&int32(65535) != 0 {
		goto L287
	} else {
		goto L288
	}
L280:
	;
	v960 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 30, 2))))
	goto L279
L287:
	;
	v969 = v960 + int32(2)
	goto L289
L288:
	;
	v969 = v962
	goto L289
L289:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 0, 4))) = v963 + v969&int32(65535)
	v975 = v962
	goto L237
L290:
	;
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 12, 4)))
	v981 = v979 + int32(111)
	v982 = F_CheckAvailableSize(m, l0, v981)
	mBase = m.M
	v983 = m.ExcPending
	if v983 != 0 {
		goto L8
	} else {
		goto L291
	}
L291:
	;
	if v982 != 0 {
		v1054 = v982
		goto L223
	} else {
		goto L292
	}
L292:
	;
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	v986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v988 = v984 + (v985 + v986)
	goto L293
L293:
	;
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 12, 4)))
	v990 = int32(22)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 0, 1))) = uint8(v990)
	v992 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	v994 = v989 + int32(4)
	v995 = int32(8)
	v996 = int32(base.Ui32(v994) >> (uint(v995) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 3, 1))) = uint8(v996)
	v998 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 2, 1))) = uint8(v998)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 1, 1))) = uint8(v992)
	v1001 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 9, 1))) = uint8(v1001)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 8, 1))) = uint8(v989)
	v1005 = int32(base.Ui32(v989) >> (uint(v995) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 7, 1))) = uint8(v1005)
	v1008 = int32(base.Ui32(v989) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 6, 1))) = uint8(v1008)
	v1010 = int32(13)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 5, 1))) = uint8(v1010)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 4, 1))) = uint8(v994)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 12, 4))) = v1001
	v1020 = F_TLSX_WriteRequest(m, l0, v988+int32(10), v1010, v803+int32(12))
	mBase = m.M
	if v1020 != 0 {
		v1054 = v1020
		goto L223
	} else {
		goto L294
	}
L294:
	;
	v1021 = int32(5)
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 12, 4)))
	v1029 = F_BuildTls13Message(m, l0, v988, v981, v988+v1021, v1023+v1021, int32(22), int32(1), int32(0), l0)
	mBase = m.M
	v1030 = m.ExcPending
	if v1030 != 0 {
		goto L8
	} else {
		goto L295
	}
L295:
	;
	if v1029 < int32(0) {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	v1054 = v1029
	goto L223
L297:
	;
	goto L298
L298:
	;
	v1033 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 1))))
	v1034 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
	if v1034 != 0 {
		goto L299
	} else {
		goto L300
	}
L299:
	;
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v1040 = F_AddPacketInfo(m, l0, int32(8438498), int32(22), v988, v1029, int32(1), int32(0), v1039)
	mBase = m.M
	v1041 = m.ExcPending
	if v1041 != 0 {
		goto L8
	} else {
		goto L302
	}
L300:
	;
	goto L301
L301:
	;
	v1043 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v1043)
	v1046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v1046 + v1029
	v1049 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
	if v1049&int32(4) != 0 {
		v1054 = v1043
		goto L223
	} else {
		goto L304
	}
L302:
	;
	if v1040 != 0 {
		v1054 = v1040
		goto L223
	} else {
		goto L303
	}
L303:
	;
	goto L301
L304:
	;
	v1052 = F_SendBuffered(m, l0)
	mBase = m.M
	v1053 = m.ExcPending
	if v1053 != 0 {
		goto L8
	} else {
		goto L305
	}
L305:
	;
	v1054 = v1052
	goto L223
L306:
	;
	F_WOLFSSL_ERROR_LINE(m, v1054, int32(8815616), int32(15090), int32(8707437), int32(0))
	mBase = m.M
	v1070 = m.ExcPending
	if v1070 != 0 {
		goto L8
	} else {
		goto L307
	}
L307:
	;
	v1277 = int32(-1)
	v1282 = v11
	goto L1
L308:
	;
	v1112 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 831, 1))) = uint8(v1112)
	v1114 = v1084
	v1120 = v1090
	goto L43
L309:
	;
	if v1092&int32(12) == int32(0) {
		goto L308
	} else {
		goto L310
	}
L310:
	;
	v1099 = F_SendTls13Certificate(m, v1084)
	mBase = m.M
	v1100 = m.ExcPending
	if v1100 != 0 {
		goto L8
	} else {
		goto L311
	}
L311:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 448, 4))) = v1099
	if v1099 == int32(0) {
		goto L308
	} else {
		goto L312
	}
L312:
	;
	F_WOLFSSL_ERROR_LINE(m, v1099, int32(8815616), int32(15108), int32(8707437), int32(0))
	mBase = m.M
	v1109 = m.ExcPending
	if v1109 != 0 {
		goto L8
	} else {
		goto L313
	}
L313:
	;
	v1277 = int32(-1)
	v1282 = v1090
	goto L1
L314:
	;
	v1142 = int32(11)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 831, 1))) = uint8(v1142)
	v1144 = v1114
	v1150 = v1120
	goto L42
L315:
	;
	if v1122&int32(12) == int32(0) {
		goto L314
	} else {
		goto L316
	}
L316:
	;
	v1129 = F_SendTls13CertificateVerify(m, v1114)
	mBase = m.M
	v1130 = m.ExcPending
	if v1130 != 0 {
		goto L8
	} else {
		goto L317
	}
L317:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 448, 4))) = v1129
	if v1129 == int32(0) {
		goto L314
	} else {
		goto L318
	}
L318:
	;
	F_WOLFSSL_ERROR_LINE(m, v1129, int32(8815616), int32(15123), int32(8707437), int32(0))
	mBase = m.M
	v1139 = m.ExcPending
	if v1139 != 0 {
		goto L8
	} else {
		goto L319
	}
L319:
	;
	v1277 = int32(-1)
	v1282 = v1120
	goto L1
L320:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1144)), 448, 4))) = v1152
	if v1152 == int32(0) {
		v1164 = v1144
		v1170 = v1150
		goto L41
	} else {
		goto L321
	}
L321:
	;
	F_WOLFSSL_ERROR_LINE(m, v1152, int32(8815616), int32(15134), int32(8707437), int32(0))
	mBase = m.M
	v1162 = m.ExcPending
	if v1162 != 0 {
		goto L8
	} else {
		goto L322
	}
L322:
	;
	v1277 = int32(-1)
	v1282 = v1150
	goto L1
L323:
	;
	v1205 = int32(14)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 831, 1))) = uint8(v1205)
	v1207 = v1174
	v1213 = v1180
	goto L39
L324:
	;
	v1190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 826, 1))))
	if base.Ui32(int32(14)) < base.Ui32(v1190) {
		goto L323
	} else {
		goto L326
	}
L325:
	;
	F_WOLFSSL_ERROR_LINE(m, v1193, int32(8815616), int32(15169), int32(8707437), int32(0))
	mBase = m.M
	v1203 = m.ExcPending
	if v1203 != 0 {
		goto L8
	} else {
		goto L329
	}
L326:
	;
	v1193 = F_ProcessReply(m, v1174)
	mBase = m.M
	v1194 = m.ExcPending
	if v1194 != 0 {
		goto L8
	} else {
		goto L327
	}
L327:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 448, 4))) = v1193
	if int32(0) <= v1193 {
		goto L324
	} else {
		goto L328
	}
L328:
	;
	goto L325
L329:
	;
	v1277 = int32(-1)
	v1282 = v1180
	goto L1
L330:
	;
	v1230 = int32(-1)
	if v1229&int32(2097152) == int32(0) {
		v1277 = v1230
		v1282 = v1213
		goto L1
	} else {
		goto L333
	}
L331:
	;
	if v1215&int32(8)|v1216&int32(4096) != 0 {
		v1229 = v1215
		goto L330
	} else {
		goto L332
	}
L332:
	;
	v1227 = v1215 | int32(2097152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 808, 4))) = v1227
	v1229 = v1227
	goto L330
L333:
	;
	v1235 = int32(15)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 831, 1))) = uint8(v1235)
	v1237 = v1207
	v1238 = v1230
	v1243 = v1213
	goto L38
L334:
	;
	v1255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 810, 1))))
	if v1255&int32(4) == int32(0) {
		goto L338
	} else {
		goto L339
	}
L335:
	;
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 164, 4)))
	v1249 = m.T0[v1245].(func(*base.Module, int32, int32) int32)(m, v1237, v1248)
	mBase = m.M
	v1250 = m.ExcPending
	if v1250 != 0 {
		goto L8
	} else {
		goto L336
	}
L336:
	;
	if int32(0) <= v1249 {
		goto L334
	} else {
		goto L337
	}
L337:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 448, 4))) = v1249
	v1277 = v1238
	v1282 = v1243
	goto L1
L338:
	;
	F_FreeHandshakeResources(m, v1237)
	mBase = m.M
	v1261 = m.ExcPending
	if v1261 != 0 {
		goto L8
	} else {
		goto L341
	}
L339:
	;
	goto L340
L340:
	;
	v1262 = int32(1)
	F_FreeAsyncCtx(m, v1237, v1262)
	mBase = m.M
	v1265 = m.ExcPending
	if v1265 != 0 {
		goto L8
	} else {
		goto L342
	}
L341:
	;
	goto L340
L342:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 448, 4))) = int32(0)
	v1277 = v1262
	v1282 = v1243
	goto L1
L343:
	;
	v1277 = int32(-1)
	v1282 = v11
	goto L1
}
func F_wolfSSL_get0_chain_certs(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v3 = int32(0)
	if l0 == v3 {
		v11 = v3
	} else {
		if l1 == int32(0) {
			v11 = v3
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4524, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v8
			v11 = int32(1)
		}
	}
	return v11
}
func F_wolfSSL_get0_peer_CA_list(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4536, 4)))
		return v6
	}
}
func F_wolfSSL_get_ciphers_iana(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	v3 = int32(0)
	v8 = int32(-173)
	if l0 == v3 {
		v235 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v235
L2:
	;
	if l1 <= int32(0) {
		v235 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = l0
	v15 = l1
	v17 = int32(18523020)
	v18 = v3
	goto L4
L4:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v21&int32(1) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v235 = v228
	goto L1
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(8))), 0, 4)))
	v29 = F_strlen(m, v28)
	mBase = m.M
	v31 = v29 + int32(1)
	if v15 <= v31 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v221 = v14
	v222 = v15
	goto L8
L8:
	;
	v228 = int32(1)
	v230 = v18 + v228
	if v230 != int32(37) {
		v14 = v221
		v15 = v222
		v17 = v17 + int32(16)
		v18 = v230
		goto L4
	} else {
		goto L64
	}
L9:
	;
	return int32(-132)
L10:
	;
	goto L11
L11:
	;
	if (v14^v28)&int32(3) != 0 {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	v210 = v14 + v29
	if v18 < int32(36) {
		goto L61
	} else {
		goto L62
	}
L13:
	;
	if v201 != 0 {
		goto L58
	} else {
		goto L59
	}
L14:
	;
	v201 = int32(0)
	v203 = v194
	goto L13
L15:
	;
	v175 = v167
	v176 = v168
	v177 = v169
	goto L52
L16:
	;
	if v157 == int32(0) {
		v194 = v158
		goto L14
	} else {
		goto L51
	}
L17:
	;
	v157 = v15
	v158 = v14
	v159 = v28
	goto L16
L18:
	;
	goto L19
L19:
	;
	v43 = int32(0)
	v44 = base.B2i32(v15 != v43)
	if v28&int32(3) == v43 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v121 == int32(0) {
		v194 = v119
		goto L14
	} else {
		goto L42
	}
L21:
	;
	v118 = v15
	v119 = v14
	v120 = v28
	v121 = v44
	goto L20
L22:
	;
	goto L23
L23:
	;
	if v15 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v118 = v15
	v119 = v14
	v120 = v28
	v121 = v44
	goto L20
L25:
	;
	goto L26
L26:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))) = uint8(v51)
	if v51 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v201 = v15
	v203 = v14
	goto L13
L28:
	;
	goto L29
L29:
	;
	v55 = int32(1)
	v56 = v14 + v55
	v58 = v15 - v55
	v59 = int32(0)
	v62 = v28 + v55
	if v62&int32(3) == v59 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v118 = v58
	v119 = v56
	v120 = v62
	v121 = base.B2i32(v58 != v59)
	goto L20
L31:
	;
	if v58 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))) = uint8(v69)
	if v69 == int32(0) {
		v201 = v58
		v203 = v56
		goto L13
	} else {
		goto L33
	}
L33:
	;
	v73 = int32(2)
	v74 = v14 + v73
	v76 = v15 - v73
	v77 = int32(0)
	v80 = v28 + v73
	if v80&int32(3) == v77 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v118 = v76
	v119 = v74
	v120 = v80
	v121 = base.B2i32(v76 != v77)
	goto L20
L35:
	;
	if v76 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v87)
	if v87 == int32(0) {
		v201 = v76
		v203 = v74
		goto L13
	} else {
		goto L37
	}
L37:
	;
	v91 = int32(3)
	v92 = v14 + v91
	v94 = v15 - v91
	v95 = int32(0)
	v98 = v28 + v91
	if v98&v91 == v95 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v118 = v94
	v119 = v92
	v120 = v98
	v121 = base.B2i32(v94 != v95)
	goto L20
L39:
	;
	if v94 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v105)
	if v105 == int32(0) {
		v201 = v94
		v203 = v92
		goto L13
	} else {
		goto L41
	}
L41:
	;
	v109 = int32(4)
	v114 = v15 - v109
	v118 = v114
	v119 = v14 + v109
	v120 = v28 + v109
	v121 = base.B2i32(v114 != int32(0))
	goto L20
L42:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	if v125 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v201 = v118
	v203 = v119
	goto L13
L44:
	;
	goto L45
L45:
	;
	if base.Ui32(v118) < base.Ui32(int32(4)) {
		v157 = v118
		v158 = v119
		v159 = v120
		goto L16
	} else {
		goto L46
	}
L46:
	;
	v132 = v118
	v133 = v119
	v134 = v120
	goto L47
L47:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v142 = int32(-2139062144)
	if (int32(16843008)-v139|v139)&v142 != v142 {
		v167 = v132
		v168 = v133
		v169 = v134
		goto L15
	} else {
		goto L49
	}
L48:
	;
	v157 = v152
	v158 = v148
	v159 = v150
	goto L16
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = v139
	v147 = int32(4)
	v148 = v133 + v147
	v150 = v134 + v147
	v152 = v132 - v147
	if base.Ui32(int32(3)) < base.Ui32(v152) {
		v132 = v152
		v133 = v148
		v134 = v150
		goto L47
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	v167 = v157
	v168 = v158
	v169 = v159
	goto L15
L52:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v181)
	if v181 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v194 = v186
	goto L14
L54:
	;
	v201 = v175
	v203 = v176
	goto L13
L55:
	;
	goto L56
L56:
	;
	v185 = int32(1)
	v186 = v176 + v185
	v190 = v175 - v185
	if v190 != 0 {
		v175 = v190
		v176 = v186
		v177 = v177 + v185
		goto L52
	} else {
		goto L57
	}
L57:
	;
	goto L53
L58:
	;
	base.MemoryFill(m, v203, int32(0), v201)
	goto L60
L59:
	;
	goto L60
L60:
	;
	goto L12
L61:
	;
	v213 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v213)
	v217 = v210 + int32(1)
	goto L63
L62:
	;
	v217 = v210
	goto L63
L63:
	;
	v218 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))) = uint8(v218)
	v221 = v217
	v222 = v15 - v31
	goto L8
L64:
	;
	goto L5
}
func F_wolfSSL_get_current_cipher(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 2))) = uint16(v6)
		return l0 + int32(180)
	}
}
func F_wolfSSL_get_peer_certificate(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v2 = int32(0)
	if l0 == v2 {
		v20 = v2
		return v20
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1816, 4)))
		if v6 == int32(0) {
			v20 = v2
			return v20
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1208, 4)))
			if v9 == int32(0) {
				v20 = v2
				return v20
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
				v16 = F_wolfSSL_X509_d2i_ex(m, int32(0), v13, v14, v15)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					v20 = v16
					return v20
				}
			}
		}
	}
}
func F_wolfSSL_i2t_ASN1_OBJECT(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_wolfSSL_OBJ_obj2txt(m, l0, l1, l2, int32(0))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wolfSSL_key_update_response(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(-173)
	if l0 == int32(0) {
		v30 = v9
	} else {
		if l1 == int32(0) {
			v30 = v9
		} else {
			v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 14, 2))) = uint16(v14)
			v17 = v7 + int32(14)
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
			v19 = int32(3)
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
			if base.B2i32(v18 == v19)&base.B2i32(base.Ui32(v19) < base.Ui32(v21)) == int32(0) {
				v30 = v9
			} else {
				v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 798, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v27
				v30 = int32(0)
			}
		}
	}
	m.G0 = v7 + int32(16)
	return v30
}
func F_wolfSSL_lib_version(m *base.Module) int32 {
	return int32(8820011)
}
func F_wolfSSL_set_read_ahead(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = l1
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 916, 1))) = uint8(v2)
		return int32(1)
	}
}
func F_wolfSSL_set_verify_depth(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = l1
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 846, 1))) = uint8(v2)
	return
}
func F_wolfSSL_thread_id(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998000, 0, 4)))
	if v3 == int32(0) {
		return int32(0)
	} else {
		v8 = m.T0[v3].(func(*base.Module) int32)(m)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return v8
		}
	}
}
func F_wolfSSL_use_PrivateKey_ASN1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l1 == v5 {
		v31 = v5
		m.G0 = v8 + int32(16)
		return v31
	} else {
		if l2 == int32(0) {
			v31 = v5
			m.G0 = v8 + int32(16)
			return v31
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v16 = int32(1)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 804, 4)))
			v27 = F_ProcessBuffer(m, v14, l2, l3, int32(2), v16, l1, v8+int32(12), int32(0), int32(base.Ui32(v20^int32(-1))>>(uint(int32(11))%32))&v16, l1)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v31 = v27
				m.G0 = v8 + int32(16)
				return v31
			}
		}
	}
}
