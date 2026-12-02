package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_Sha512_256FinalRaw(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v15 int64
	_ = v15
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v47 int64
	_ = v47
	var v84 int64
	_ = v84
	var v121 int64
	_ = v121
	var v160 int32
	_ = v160
	v5 = int32(-173)
	if l0 == int32(0) {
		v160 = v5
	} else {
		if l1 == int32(0) {
			v160 = v5
		} else {
			v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v11 = int64(56)
			v13 = int64(65280)
			v15 = int64(40)
			v18 = int64(16711680)
			v20 = int64(24)
			v22 = int64(4278190080)
			v24 = int64(8)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v10<<(uint(v11)%64) | v10&v13<<(uint(v15)%64) | (v10&v18<<(uint(v20)%64) | v10&v22<<(uint(v24)%64)) | (int64(base.Ui64(v10)>>(uint(v24)%64))&v22 | int64(base.Ui64(v10)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v10)>>(uint(v15)%64))&v13 | int64(base.Ui64(v10)>>(uint(v11)%64))))
			v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v47<<(uint(v11)%64) | v47&v13<<(uint(v15)%64) | (v47&v18<<(uint(v20)%64) | v47&v22<<(uint(v24)%64)) | (int64(base.Ui64(v47)>>(uint(v24)%64))&v22 | int64(base.Ui64(v47)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v47)>>(uint(v15)%64))&v13 | int64(base.Ui64(v47)>>(uint(v11)%64))))
			v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v84<<(uint(v11)%64) | v84&v13<<(uint(v15)%64) | (v84&v18<<(uint(v20)%64) | v84&v22<<(uint(v24)%64)) | (int64(base.Ui64(v84)>>(uint(v24)%64))&v22 | int64(base.Ui64(v84)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v84)>>(uint(v15)%64))&v13 | int64(base.Ui64(v84)>>(uint(v11)%64))))
			v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v121<<(uint(v11)%64) | v121&v13<<(uint(v15)%64) | (v121&v18<<(uint(v20)%64) | v121&v22<<(uint(v24)%64)) | (int64(base.Ui64(v121)>>(uint(v24)%64))&v22 | int64(base.Ui64(v121)>>(uint(v20)%64))&v18 | (int64(base.Ui64(v121)>>(uint(v15)%64))&v13 | int64(base.Ui64(v121)>>(uint(v11)%64))))
			v160 = int32(0)
		}
	}
	return v160
}
