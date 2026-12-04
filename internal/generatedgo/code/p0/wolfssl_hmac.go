package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_HMAC_CTX_get_md(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v2 = int32(0)
	if l0 == v2 {
		v16 = v2
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
		v7 = v5 - int32(3)
		if base.Ui32(int32(14)) < base.Ui32(v7) {
			v16 = v2
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7<<(uint(int32(2))%32)+int32(18536424))), 0, 4)))
			v16 = v14
		}
	}
	return v16
}
func F_wolfSSL_HMAC_CTX_new(m *base.Module) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_wolfSSL_Malloc(m, int32(816))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			base.MemoryFill(m, v3, int32(0), int32(816))
		} else {
		}
		return v3
	}
}
func F_wolfSSL_HMAC_Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	v4 = int32(0)
	v6 = base.B2i32(l0 != v4)
	if l0 == v4 {
		v49 = v6
	} else {
		if l1 == int32(0) {
			v49 = v6
		} else {
			if l2 <= int32(0) {
				v49 = v6
			} else {
				v14 = int32(-173)
				if l0 == int32(0) {
					v44 = v14
					v46 = v44
				} else {
					if l2 != 0 {
						v18 = l1
					} else {
						v18 = int32(1)
					}
					if v18 == int32(0) {
						v44 = v14
						v46 = v44
					} else {
						v21 = int32(0)
						if l2 == v21 {
							v44 = v21
							v46 = v44
						} else {
							v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))))
							if v24 == int32(0) {
								v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
								v30 = F_HmacKeyHashUpdate(m, v27, l0, l0+int32(224))
								mBase = m.M
								if v30 != 0 {
									v44 = v30
									v46 = v44
								} else {
									v31 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v31)
									v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
									switch v35 - int32(3) {
									case 0:
										v38 = F_wc_Md5Update(m, l0, l1, l2)
										mBase = m.M
										v46 = v38
									case 1:
										v39 = F_wc_ShaUpdate(m, l0, l1, l2)
										mBase = m.M
										v46 = v39
									case 2:
										v40 = F_wc_Sha256Update(m, l0, l1, l2)
										mBase = m.M
										v46 = v40
									case 3:
										v41 = F_wc_Sha256Update(m, l0, l1, l2)
										mBase = m.M
										v46 = v41
									case 4:
										v42 = F_wc_Sha512Update(m, l0, l1, l2)
										mBase = m.M
										v46 = v42
									case 5:
										v43 = F_wc_Sha512Update(m, l0, l1, l2)
										mBase = m.M
										v44 = v43
										v46 = v44
									default:
										v44 = int32(0)
										v46 = v44
									}
								}
							} else {
								v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
								switch v35 - int32(3) {
								case 0:
									v38 = F_wc_Md5Update(m, l0, l1, l2)
									mBase = m.M
									v46 = v38
								case 1:
									v39 = F_wc_ShaUpdate(m, l0, l1, l2)
									mBase = m.M
									v46 = v39
								case 2:
									v40 = F_wc_Sha256Update(m, l0, l1, l2)
									mBase = m.M
									v46 = v40
								case 3:
									v41 = F_wc_Sha256Update(m, l0, l1, l2)
									mBase = m.M
									v46 = v41
								case 4:
									v42 = F_wc_Sha512Update(m, l0, l1, l2)
									mBase = m.M
									v46 = v42
								case 5:
									v43 = F_wc_Sha512Update(m, l0, l1, l2)
									mBase = m.M
									v44 = v43
									v46 = v44
								default:
									v44 = int32(0)
									v46 = v44
								}
							}
						}
					}
				}
				v49 = base.B2i32(v46 == int32(0))
			}
		}
	}
	return v49
}
