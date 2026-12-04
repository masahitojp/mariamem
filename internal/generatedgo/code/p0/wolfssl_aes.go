package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_AES_cbc_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41, v41__h uint64
	_, _ = v41, v41__h
	if l2 == int32(0) {
	} else {
		if l4 == int32(0) {
		} else {
			if l1 == int32(0) {
			} else {
				if l0 == int32(0) {
				} else {
					if l3 == int32(0) {
					} else {
						if l3 == int32(0) {
							v34 = int32(-173)
						} else {
							v22 = l3 + int32(248)
							if l4 != 0 {
								v23 = int32(0)
								base.Simd_p_fx0(m, l4, v22)
							} else {
								v27, v27__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v22, int32(0), v27, v27__h)
							}
							v30 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 328, 4))) = v30
							v34 = v30
						}
						if v34 != 0 {
						} else {
							if l5 == int32(0) {
								v37 = F_wc_AesCbcEncrypt(m, l3, l1, l0, l2)
								mBase = m.M
								v39 = v37
							} else {
								v38 = F_wc_AesCbcDecrypt(m, l3, l1, l0, l2)
								mBase = m.M
								v39 = v38
							}
							if v39 != 0 {
							} else {
								base.Simd_p_fx32(m, l3, l4)
							}
						}
					}
				}
			}
		}
	}
	return
}
func F_wolfSSL_AES_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	if l0 == int32(0) {
	} else {
		if l1 == int32(0) {
		} else {
			if l2 == int32(0) {
			} else {
				if l2 == int32(0) {
				} else {
					if l1 == int32(0) {
					} else {
						if l0 == int32(0) {
						} else {
							v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 4)))
							if base.Ui32(int32(15)) < base.Ui32(v20) {
							} else {
								v24 = int32(base.Ui32(v20) >> (uint(int32(1)) % 32))
								if v24 == int32(0) {
								} else {
									F_AesEncrypt_C(m, l2, l0, l1, v24, int32(18998072))
									mBase = m.M
								}
							}
						}
					}
				}
			}
		}
	}
	return
}
func F_wolfSSL_AES_set_encrypt_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	v5 = int32(-1)
	if l0 == int32(0) {
		v39 = v5
	} else {
		if l2 == int32(0) {
			v39 = v5
		} else {
			v10 = int32(0)
			base.MemoryFill(m, l2, v10, int32(340))
			if l2 == v10 {
				v23 = int32(-173)
			} else {
				v18 = int32(0)
				base.MemoryFill(m, l2, v18, int32(332))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 332, 4))) = v10
				v23 = v18
			}
			if v23 != 0 {
				v39 = v5
			} else {
				v25 = int32(0)
				v27 = base.I32_div_s(l1, int32(8))
				v31 = int32(-173)
				if l2 == v25 {
					v37 = v31
				} else {
					if base.Ui32(int32(240)) < base.Ui32(v27) {
						v37 = v31
					} else {
						v36 = F_wc_AesSetKeyLocal(m, l2, l0, v27, v25, v25)
						mBase = m.M
						v37 = v36
					}
				}
				if v37 != 0 {
					v38 = int32(-1)
				} else {
					v38 = v25
				}
				v39 = v38
			}
		}
	}
	return v39
}
