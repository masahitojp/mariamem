package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_CTX_SetCACb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	if l0 == int32(0) {
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		if v5 == int32(0) {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 4))) = l1
		}
	}
	return
}
func F_wolfSSL_CTX_SetCRL_ErrorCb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	v5 = int32(-173)
	if l0 == int32(0) {
		v15 = v5
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		if v8 == int32(0) {
			v15 = v5
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4))) = l1
			v15 = int32(1)
		}
	}
	return v15
}
func F_wolfSSL_CTX_SetDevId(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_CTX_SetMinVersion(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v4 = int32(-173)
	if l0 == int32(0) {
		v16 = v4
	} else {
		v8 = l1 - int32(1)
		if base.Ui32(int32(3)) < base.Ui32(v8) {
			v16 = v4
		} else {
			v11 = int32(1)
			v13 = v8 + v11
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v13)
			v16 = v11
		}
	}
	return v16
}
func F_wolfSSL_CTX_clear_options(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
		v10 = v7 & (l1 ^ int32(-1))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v10
		return v10
	}
}
func F_wolfSSL_CTX_get0_chain_certs(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v3 = int32(0)
	if l0 == v3 {
		v12 = v3
		return v12
	} else {
		if l1 == int32(0) {
			v12 = v3
			return v12
		} else {
			v8 = F_wolfSSL_CTX_get_extra_chain_certs(m, l0, l1)
			v11 = m.ExcPending
			if v11 != 0 {
				return int32(0)
			} else {
				v12 = v8
				return v12
			}
		}
	}
}
func F_wolfSSL_CTX_get_cert_store(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
		if v7 != 0 {
			v10 = v7
		} else {
			v10 = l0 + int32(276)
		}
		return v10
	}
}
func F_wolfSSL_CTX_get_default_passwd_cb_userdata(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
		return v6
	}
}
func F_wolfSSL_CTX_load_verify_buffer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v100 int32
	_ = v100
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 1))))
	v20 = base.B2i32(v15&int32(2) == int32(0))
	goto L3
L2:
	;
	v20 = int32(1)
	goto L3
L3:
	;
	if l5&int32(2) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v24 = int32(5)
	goto L6
L5:
	;
	v24 = v20
	goto L6
L6:
	;
	if l3 == int32(1) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	m.G0 = v12 + int32(16)
	return v100
L8:
	;
	v27 = int32(0)
	if l2 <= v27 {
		v100 = v27
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v87 = int32(0)
	v89 = F_ProcessBuffer(m, l0, l1, l2, l3, int32(6), v87, v87, l4, v24, v20)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L15
	} else {
		goto L34
	}
L11:
	;
	v30 = int32(0)
	v36 = v30
	v38 = v30
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v38
	v46 = int32(0)
	v50 = F_ProcessBuffer(m, l0, l1+v38, l2-v38, int32(1), int32(6), v46, v12+int32(12), v46, v24, v38)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if v81 != 0 {
		goto L31
	} else {
		goto L32
	}
L14:
	;
	goto L13
L15:
	;
	return int32(0)
L16:
	;
	if v50 == int32(-125) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v80 = v50
	v81 = int32(0)
	goto L14
L18:
	;
	goto L19
L19:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if int32(0) <= v50 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v74 < int32(0) {
		v80 = v74
		v81 = v75
		goto L14
	} else {
		goto L29
	}
L21:
	;
	v74 = v50
	v75 = int32(1)
	v76 = v57 + v38
	goto L20
L22:
	;
	goto L23
L23:
	;
	if v57 <= int32(0) {
		v80 = v50
		v81 = v36
		goto L14
	} else {
		goto L24
	}
L24:
	;
	F_WOLFSSL_ERROR_LINE(m, v50, int32(8534346), int32(2581), int32(8707255), int32(0))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L15
	} else {
		goto L25
	}
L25:
	;
	v71 = v57 + v38
	if l2 <= v71 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v73 = v50
	goto L28
L27:
	;
	v73 = int32(0)
	goto L28
L28:
	;
	v74 = v73
	v75 = v36
	v76 = v71
	goto L20
L29:
	;
	if v76 < l2 {
		v36 = v75
		v38 = v76
		goto L12
	} else {
		goto L30
	}
L30:
	;
	v80 = v74
	v81 = v75
	goto L14
L31:
	;
	v85 = int32(1)
	goto L33
L32:
	;
	v85 = v80
	goto L33
L33:
	;
	v100 = v85
	goto L7
L34:
	;
	v100 = v89
	goto L7
}
func F_wolfSSL_CTX_sess_set_cache_size(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(33)
}
func F_wolfSSL_CTX_sess_set_new_cb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_CTX_set1_sigalgs_list(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v3 = int32(0)
	if l0 == v3 {
		v14 = v3
		return v14
	} else {
		if l1 == int32(0) {
			v14 = v3
			return v14
		} else {
			v8 = F_AllocateCtxSuites(m, l0)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return int32(0)
			} else {
				if v8 != 0 {
					v14 = v3
				} else {
					v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
					v13 = F_SetSuitesHashSigAlgo(m, v12, l1)
					mBase = m.M
					v14 = v13
				}
				return v14
			}
		}
	}
}
func F_wolfSSL_CTX_set_verify_depth(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = l1
	if l0 == int32(0) {
	} else {
		if base.Ui32(int32(9)) < base.Ui32(v2) {
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v2)
		}
	}
	return
}
