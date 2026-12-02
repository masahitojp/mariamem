package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_DES_ede3_cbc_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v84 int64
	_ = v84
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v111 int64
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v154 int64
	_ = v154
	var v156 int64
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int64
	_ = v165
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	v10 = m.G0
	v12 = v10 - int32(464)
	m.G0 = v12
	if int32(0) < l2 {
		v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v16
		v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = v18
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8))) = v20
		v23 = v12 + int32(48)
		v24 = int32(0)
		base.MemoryFill(m, v23, v24, int32(404))
		if v23 == v24 {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 400, 4))) = v24
		}
		v38 = l2 & int32(2147483640)
		v40 = l2 & int32(7)
		if l7 == int32(1) {
			v44 = v12 + int32(48)
			v47 = int32(0)
			v49 = int32(-173)
			if v44 == v47 {
				v89 = v49
			} else {
				if v12+int32(16) == int32(0) {
					v89 = v49
				} else {
					v56 = int32(0)
					base.MemoryFill(m, v44, v56, int32(128))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 392, 4))) = v56
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 384, 4))) = v56
					F_DesSetKey(m, v12+int32(16), v47, v44)
					mBase = m.M
					F_DesSetKey(m, v12+int32(24), int32(1), v12+int32(176))
					mBase = m.M
					F_DesSetKey(m, v12+int32(32), v47, v12+int32(304))
					mBase = m.M
					if l6 != 0 {
						v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
						v86 = v84
					} else {
						v86 = int64(0)
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 384, 8))) = v86
					v89 = int32(0)
				}
			}
			if v89 != 0 {
			} else {
				v92 = F_wc_Des3_CbcEncrypt(m, v12+int32(48), l1, l0, v38)
				mBase = m.M
				if v40 != 0 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = int64(0)
					if v40 != 0 {
						base.MemoryCopy(m, v12+int32(8), l0+v38, v40)
					} else {
					}
					v101 = l1 + v38
					v102 = int32(8)
					v105 = F_wc_Des3_CbcEncrypt(m, v12+int32(48), v101, v12+v102, v102)
					mBase = m.M
					v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v106
				} else {
					v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v38-int32(8))), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v111
				}
			}
		} else {
			v114 = v12 + int32(48)
			v117 = int32(1)
			v119 = int32(-173)
			if v114 == int32(0) {
				v159 = v119
			} else {
				if v12+int32(16) == int32(0) {
					v159 = v119
				} else {
					v126 = int32(0)
					base.MemoryFill(m, v114, v126, int32(128))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 392, 4))) = v126
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 384, 4))) = v126
					F_DesSetKey(m, v12+int32(32), v117, v114)
					mBase = m.M
					F_DesSetKey(m, v12+int32(24), int32(0), v12+int32(176))
					mBase = m.M
					F_DesSetKey(m, v12+int32(16), v117, v12+int32(304))
					mBase = m.M
					if l6 != 0 {
						v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
						v156 = v154
					} else {
						v156 = int64(0)
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 384, 8))) = v156
					v159 = int32(0)
				}
			}
			if v159 != 0 {
			} else {
				v160 = l0 + v38
				if v40 != 0 {
					v163 = int32(0)
				} else {
					v163 = int32(-8)
				}
				v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v163)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v165
				v169 = F_wc_Des3_CbcDecrypt(m, v12+int32(48), l1, l0, v38)
				mBase = m.M
				if v40 == int32(0) {
				} else {
					v174 = int32(8)
					v177 = F_wc_Des3_CbcDecrypt(m, v12+int32(48), v12+v174, v160, v174)
					mBase = m.M
					if v40 == int32(0) {
					} else {
						base.MemoryCopy(m, l1+v38, v12+int32(8), v40)
					}
				}
			}
		}
	} else {
	}
	m.G0 = v12 + int32(464)
	return
}
