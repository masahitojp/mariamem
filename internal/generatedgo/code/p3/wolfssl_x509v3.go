package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_X509V3_EXT_get(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v37 int32
	_ = v37
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	v2 = int32(0)
	if l0 == v2 {
		v50 = v2
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v6 == int32(0) {
			v50 = v2
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 56, 4)))
			if v9 <= int32(0) {
				v50 = v2
			} else {
				if v9 <= int32(2145394089) {
					if v9 <= int32(2145131945) {
						if v9 == int32(67109166) {
							v37 = v2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v9
							v39, v39__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l0, int32(100), v39, v39__h)
							v42 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v42
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v42
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v37
							v50 = l0 + int32(96)
						} else {
							if v9 == int32(2145000874) {
								v37 = v2
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v9
								v39, v39__h = 0x0, 0x0
								base.Simd_p_v128_store(m, l0, int32(100), v39, v39__h)
								v42 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v37
								v50 = l0 + int32(96)
							} else {
								v50 = v2
							}
						}
					} else {
						if v9 == int32(2145131946) {
							v37 = v2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v9
							v39, v39__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l0, int32(100), v39, v39__h)
							v42 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v42
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v42
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v37
							v50 = l0 + int32(96)
						} else {
							if v9 == int32(2145328554) {
								v37 = v2
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v9
								v39, v39__h = 0x0, 0x0
								base.Simd_p_v128_store(m, l0, int32(100), v39, v39__h)
								v42 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v37
								v50 = l0 + int32(96)
							} else {
								v50 = v2
							}
						}
					}
				} else {
					if v9 <= int32(2146311593) {
						if v9 == int32(2145394090) {
							v37 = v2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v9
							v39, v39__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l0, int32(100), v39, v39__h)
							v42 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v42
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v42
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v37
							v50 = l0 + int32(96)
						} else {
							if v9 == int32(2146180522) {
								v37 = v2
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v9
								v39, v39__h = 0x0, 0x0
								base.Simd_p_v128_store(m, l0, int32(100), v39, v39__h)
								v42 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v37
								v50 = l0 + int32(96)
							} else {
								v50 = v2
							}
						}
					} else {
						if v9 == int32(2146311594) {
							v37 = v2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v9
							v39, v39__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l0, int32(100), v39, v39__h)
							v42 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v42
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v42
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v37
							v50 = l0 + int32(96)
						} else {
							if v9 == int32(2146442666) {
								v37 = v2
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v9
								v39, v39__h = 0x0, 0x0
								base.Simd_p_v128_store(m, l0, int32(100), v39, v39__h)
								v42 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v37
								v50 = l0 + int32(96)
							} else {
								if v9 != int32(2146508202) {
									v50 = v2
								} else {
									v37 = int32(729)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v9
									v39, v39__h = 0x0, 0x0
									base.Simd_p_v128_store(m, l0, int32(100), v39, v39__h)
									v42 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v42
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v42
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v37
									v50 = l0 + int32(96)
								}
							}
						}
					}
				}
			}
		}
	}
	return v50
}
func F_wolfSSL_X509V3_EXT_nconf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = int32(-2180)
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(18531584))), 0, 4)))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if v16 == int32(0) {
		v39 = v15
		v40 = v16
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	if v40-v39 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	goto L6
L8:
	;
	if v15 != v16 {
		v39 = v15
		v40 = v16
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v20 = int32(1)
	v24 = v12 + v20
	v25 = l2 + v20
	goto L10
L10:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v29 == int32(0) {
		v39 = v28
		v40 = v29
		goto L7
	} else {
		goto L12
	}
L11:
	;
	v39 = v28
	v40 = v29
	goto L7
L12:
	;
	v32 = int32(1)
	if v28 == v29 {
		v24 = v24 + v32
		v25 = v25 + v32
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(18531572))), 0, 4)))
	v47 = F_createExtFromStr(m, v46, l3)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v53 = v6 + int32(20)
	if v53 != 0 {
		v6 = v53
		goto L4
	} else {
		goto L19
	}
L17:
	;
	return int32(0)
L18:
	;
	return v47
L19:
	;
	goto L5
}
