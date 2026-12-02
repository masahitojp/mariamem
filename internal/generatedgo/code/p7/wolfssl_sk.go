package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_sk_X509_INFO_new_null(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7, v7__h uint64
	_, _ = v7, v7__h
	v3 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			v7, v7__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v3, int32(0), v7, v7__h)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 8))) = int64(47244640256)
		} else {
		}
		return v3
	}
}
func F_wolfSSL_sk_X509_NAME_find(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v115 int32
	_ = v115
	v3 = int32(0)
	if l0 == v3 {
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
	if l1 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return v115
L5:
	;
	v115 = int32(-1)
	goto L4
L6:
	;
	v14 = l0
	v17 = v3
	goto L9
L7:
	;
	goto L8
L8:
	;
	v96 = l0
	goto L44
L9:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v21 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L5
L11:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if v95 != 0 {
		v14 = v95
		v17 = v17 + int32(1)
		goto L9
	} else {
		goto L43
	}
L12:
	;
	if l1 == v21 {
		v115 = v17
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v25 != v26 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v28 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v33 != 0 {
		goto L21
	} else {
		goto L22
	}
L16:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	if v29 != 0 {
		v32 = v28
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v32 = v21 + int32(12)
	goto L15
L19:
	;
	goto L18
L20:
	;
	if v25 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v34 != 0 {
		v35 = v33
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v35 = l1 + int32(12)
	goto L20
L24:
	;
	goto L23
L25:
	;
	if v87 == int32(0) {
		v115 = v17
		goto L4
	} else {
		goto L42
	}
L26:
	;
	v87 = int32(0)
	goto L25
L27:
	;
	goto L28
L28:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v41 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v78 = F_tolower(m, v76)
	mBase = m.M
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	v80 = F_tolower(m, v79)
	mBase = m.M
	v87 = v78 - v80
	goto L25
L30:
	;
	v42 = int32(1)
	v46 = v32 + v42
	v47 = v35
	v48 = v25 - v42
	v49 = v41
	goto L33
L31:
	;
	v68 = v35
	goto L32
L32:
	;
	v74 = v68
	v76 = int32(0)
	goto L29
L33:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	if v51 == int32(0) {
		v74 = v47
		v76 = v49
		goto L29
	} else {
		goto L35
	}
L34:
	;
	v68 = v63
	goto L32
L35:
	;
	if v48 == int32(0) {
		v74 = v47
		v76 = v49
		goto L29
	} else {
		goto L36
	}
L36:
	;
	if v49 != v51 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v57 = F_tolower(m, v49)
	mBase = m.M
	v58 = F_tolower(m, v51)
	mBase = m.M
	if v57 != v58 {
		v74 = v47
		v76 = v49
		goto L29
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v60 = int32(1)
	v63 = v47 + v60
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	if v64 != 0 {
		v46 = v46 + v60
		v47 = v63
		v48 = v48 - v60
		v49 = v64
		goto L33
	} else {
		goto L41
	}
L40:
	;
	goto L39
L41:
	;
	goto L34
L42:
	;
	goto L11
L43:
	;
	goto L10
L44:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
	if v103 != 0 {
		v96 = v103
		goto L44
	} else {
		goto L46
	}
L45:
	;
	goto L5
L46:
	;
	goto L45
}
func F_wolfSSL_sk_X509_shift(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v27 int32
	_ = v27
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	v2 = int32(0)
	if l0 == v2 {
		v36 = v2
		return v36
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v6 == int32(0) {
			v36 = v2
			return v36
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v6 - int32(1)
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			if v12 == int32(5) {
				v21 = v2
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v15 == int32(0) {
					v21 = v2
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					v21 = v15
				}
			}
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v22 == int32(0) {
				v36 = v21
				return v36
			} else {
				v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v25
				v27 = int32(0)
				base.Simd_p_fx0(m, v22, l0)
				F_wolfSSL_Free(m, v22)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					v36 = v21
					return v36
				}
			}
		}
	}
}
