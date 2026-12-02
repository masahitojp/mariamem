package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_DES_ncbc_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int64
	_ = v30
	var v33 int64
	_ = v33
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int64
	_ = v64
	var v66 int64
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v125 int64
	_ = v125
	v10 = m.G0
	v12 = v10 - int32(160)
	m.G0 = v12
	v19 = (l2+int32(7))&int32(-8) - int32(8)
	if l5 == int32(1) {
		v23 = v12 + int32(16)
		v24 = int32(0)
		if v23 == v24 {
			if v23 == int32(0) {
			} else {
				v33 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v33
			}
		} else {
			if l4 == int32(0) {
				if v23 == int32(0) {
				} else {
					v33 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v33
				}
			} else {
				v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
				v33 = v30
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v33
			}
		}
		F_DesSetKey(m, l3, v24, v12+int32(32))
		mBase = m.M
		v43 = base.I32_rem_s(l2, int32(8))
		v44 = l2 - v43
		v45 = F_wc_Des_CbcEncrypt(m, v12+int32(16), l1, l0, v44)
		mBase = m.M
		if v43 == int32(0) {
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = int64(0)
			if v43 != 0 {
				base.MemoryCopy(m, v12+int32(8), l0+v44, v43)
			} else {
			}
			v57 = int32(8)
			v60 = F_wc_Des_CbcEncrypt(m, v12+int32(16), l1+v44, v12+v57, v57)
			mBase = m.M
		}
		v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v19)), 0, 8)))
		v125 = v64
	} else {
		v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v19)), 0, 8)))
		v68 = m.G0
		v70 = v68 - int32(160)
		m.G0 = v70
		v76 = F_wc_Des_SetKey(m, v70+int32(16), l3, l4, base.B2i32(l5 == int32(0)))
		mBase = m.M
		if v76 != 0 {
		} else {
			v78 = base.I32_rem_s(l2, int32(8))
			v79 = l2 - v78
			if l5 == int32(1) {
				v84 = F_wc_Des_CbcEncrypt(m, v70+int32(16), l1, l0, v79)
				mBase = m.M
				if v78 == int32(0) {
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 8))) = int64(0)
					if v78 != 0 {
						base.MemoryCopy(m, v70+int32(8), l0+v79, v78)
					} else {
					}
					v96 = int32(8)
					v99 = F_wc_Des_CbcEncrypt(m, v70+int32(16), l1+v79, v70+v96, v96)
					mBase = m.M
				}
			} else {
				v102 = F_wc_Des_CbcDecrypt(m, v70+int32(16), l1, l0, v79)
				mBase = m.M
				if v78 == int32(0) {
				} else {
					v107 = int32(8)
					v111 = F_wc_Des_CbcDecrypt(m, v70+int32(16), v70+v107, l0+v79, v107)
					mBase = m.M
					if v78 == int32(0) {
					} else {
						base.MemoryCopy(m, l1+v79, v70+int32(8), v78)
					}
				}
			}
		}
		m.G0 = v70 + int32(160)
		v125 = v66
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v125
	m.G0 = v12 + int32(160)
	return
}
