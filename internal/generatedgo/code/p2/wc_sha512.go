package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_Sha512_224FinalRaw(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v15 int64
	_ = v15
	var v17 int64
	_ = v17
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v49 int64
	_ = v49
	var v86 int64
	_ = v86
	var v121 int64
	_ = v121
	var v123 int64
	_ = v123
	var v157 int64
	_ = v157
	var v160 int64
	_ = v160
	var v197 int64
	_ = v197
	var v234 int64
	_ = v234
	var v271 int64
	_ = v271
	var v310 int32
	_ = v310
	var v311, v311__h uint64
	_, _ = v311, v311__h
	var v316 int32
	_ = v316
	v7 = int32(-173)
	if l0 == int32(0) {
		v316 = v7
	} else {
		if l1 == int32(0) {
			v316 = v7
		} else {
			v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v13 = int64(56)
			v15 = int64(65280)
			v17 = int64(40)
			v20 = int64(16711680)
			v22 = int64(24)
			v24 = int64(4278190080)
			v26 = int64(8)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v12<<(uint(v13)%64) | v12&v15<<(uint(v17)%64) | (v12&v20<<(uint(v22)%64) | v12&v24<<(uint(v26)%64)) | (int64(base.Ui64(v12)>>(uint(v26)%64))&v24 | int64(base.Ui64(v12)>>(uint(v22)%64))&v20 | (int64(base.Ui64(v12)>>(uint(v17)%64))&v15 | int64(base.Ui64(v12)>>(uint(v13)%64))))
			v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v49<<(uint(v13)%64) | v49&v15<<(uint(v17)%64) | (v49&v20<<(uint(v22)%64) | v49&v24<<(uint(v26)%64)) | (int64(base.Ui64(v49)>>(uint(v26)%64))&v24 | int64(base.Ui64(v49)>>(uint(v22)%64))&v20 | (int64(base.Ui64(v49)>>(uint(v17)%64))&v15 | int64(base.Ui64(v49)>>(uint(v13)%64))))
			v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			v121 = v86<<(uint(v13)%64) | v86&v15<<(uint(v17)%64) | (v86&v20<<(uint(v22)%64) | v86&v24<<(uint(v26)%64)) | (int64(base.Ui64(v86)>>(uint(v26)%64))&v24 | int64(base.Ui64(v86)>>(uint(v22)%64))&v20 | (int64(base.Ui64(v86)>>(uint(v17)%64))&v15 | int64(base.Ui64(v86)>>(uint(v13)%64))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v121
			v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
			v157 = int64(base.Ui64(v123)>>(uint(v26)%64))&v24 | int64(base.Ui64(v123)>>(uint(v22)%64))&v20 | (int64(base.Ui64(v123)>>(uint(v17)%64))&v15 | int64(base.Ui64(v123)>>(uint(v13)%64)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v123<<(uint(v13)%64) | v123&v15<<(uint(v17)%64) | (v123&v20<<(uint(v22)%64) | v123&v24<<(uint(v26)%64)) | v157
			v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v160<<(uint(v13)%64) | v160&v15<<(uint(v17)%64) | (v160&v20<<(uint(v22)%64) | v160&v24<<(uint(v26)%64)) | (int64(base.Ui64(v160)>>(uint(v26)%64))&v24 | int64(base.Ui64(v160)>>(uint(v22)%64))&v20 | (int64(base.Ui64(v160)>>(uint(v17)%64))&v15 | int64(base.Ui64(v160)>>(uint(v13)%64))))
			v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v197<<(uint(v13)%64) | v197&v15<<(uint(v17)%64) | (v197&v20<<(uint(v22)%64) | v197&v24<<(uint(v26)%64)) | (int64(base.Ui64(v197)>>(uint(v26)%64))&v24 | int64(base.Ui64(v197)>>(uint(v22)%64))&v20 | (int64(base.Ui64(v197)>>(uint(v17)%64))&v15 | int64(base.Ui64(v197)>>(uint(v13)%64))))
			v234 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v234<<(uint(v13)%64) | v234&v15<<(uint(v17)%64) | (v234&v20<<(uint(v22)%64) | v234&v24<<(uint(v26)%64)) | (int64(base.Ui64(v234)>>(uint(v26)%64))&v24 | int64(base.Ui64(v234)>>(uint(v22)%64))&v20 | (int64(base.Ui64(v234)>>(uint(v17)%64))&v15 | int64(base.Ui64(v234)>>(uint(v13)%64))))
			v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v271<<(uint(v13)%64) | v271&v15<<(uint(v17)%64) | (v271&v20<<(uint(v22)%64) | v271&v24<<(uint(v26)%64)) | (int64(base.Ui64(v271)>>(uint(v26)%64))&v24 | int64(base.Ui64(v271)>>(uint(v22)%64))&v20 | (int64(base.Ui64(v271)>>(uint(v17)%64))&v15 | int64(base.Ui64(v271)>>(uint(v13)%64))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v121
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = uint32(v157)
			v310 = int32(0)
			base.Simd_p_fx0(m, l0, l1)
			v316 = v310
		}
	}
	return v316
}
func F_wc_Sha512_224GetHash(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v20 int32
	_ = v20
	var v22 int64
	_ = v22
	var v24 int32
	_ = v24
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v5 = m.G0
	v7 = v5 - int32(224)
	m.G0 = v7
	v9 = int32(-173)
	if l0 == int32(0) {
		v29 = v9
	} else {
		if l1 == int32(0) {
			v29 = v9
		} else {
			v14 = base.AtomicFence(m)
			base.MemoryCopy(m, v7, l0, int32(224))
			v17 = F_Sha512Final(m, v7)
			mBase = m.M
			if v17 == int32(0) {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v20
				v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v22
				v24 = int32(0)
				base.Simd_p_fx0(m, v7, l1)
			} else {
			}
			v28 = base.AtomicFence(m)
			v29 = v17
		}
	}
	m.G0 = v7 + int32(224)
	return v29
}
func F_wc_Sha512_224Hash(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int64
	_ = v52
	var v54 int32
	_ = v54
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(224)
	m.G0 = v8
	if v8 == v4 {
		v37 = int32(-173)
	} else {
		v17 = int32(0)
		base.MemoryFill(m, v8-int32(-64), v17, int32(160))
		v20, v20__h = 0x3f9d85a86a1d36c8, 0x1112e6ad91d692a1
		base.Simd_p_v128_store(m, v8, int32(48), v20, v20__h)
		v23, v23__h = 0xf6d2b697bd44da8, 0x77e36f7304c48942
		base.Simd_p_v128_store(m, v8, int32(32), v23, v23__h)
		v26, v26__h = 0x1dfab7ae32ff9c82, 0x679dd514582f9fcf
		base.Simd_p_v128_store(m, v8, int32(16), v26, v26__h)
		v29, v29__h = 0x8c3d37c819544da2, 0x73e1996689dcd4d6
		base.Simd_p_v128_store(m, v8, v17, v29, v29__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 4))) = v4
		v33, v33__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v8, int32(200), v33, v33__h)
		v37 = v17
	}
	if v37 == int32(0) {
		v40 = F_wc_Sha512Update(m, v8, l0, l1)
		mBase = m.M
		if v40 == int32(0) {
			v44 = int32(-173)
			if v8 == int32(0) {
				v76 = v44
			} else {
				if l2 == int32(0) {
					v76 = v44
				} else {
					v49 = F_Sha512Final(m, v8)
					mBase = m.M
					if v49 != 0 {
						v76 = v49
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v50
						v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v52
						v54 = int32(0)
						v58, v58__h = 0x3f9d85a86a1d36c8, 0x1112e6ad91d692a1
						v61, v61__h = 0xf6d2b697bd44da8, 0x77e36f7304c48942
						v64, v64__h = 0x8c3d37c819544da2, 0x73e1996689dcd4d6
						v67, v67__h = 0x1dfab7ae32ff9c82, 0x679dd514582f9fcf
						base.Simd_p_fx373(m, v8, l2, v58, v58__h, v61, v61__h, v64, v64__h, v67, v67__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = v54
						v73, v73__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v8, int32(200), v73, v73__h)
						v76 = v54
					}
				}
			}
			v77 = v76
		} else {
			v77 = v40
		}
		if v8 != 0 {
			v80 = base.AtomicFence(m)
			v82 = v8 & int32(3)
			if v82 == int32(0) {
				base.MemoryFill(m, v8, int32(0), int32(224))
			} else {
				v89 = int32(4) - v82
				if v89 != 0 {
					base.MemoryFill(m, v8, int32(0), v89)
				} else {
				}
				v92 = v8 + v89
				v93 = int32(0)
				base.MemoryFill(m, v92, v93, int32(220))
				if v82 == v93 {
				} else {
					base.MemoryFill(m, v92+int32(220), int32(0), v82)
				}
			}
			v104 = base.AtomicFence(m)
		} else {
		}
		v108 = v77
	} else {
		v108 = v37
	}
	m.G0 = v8 + int32(224)
	return v108
}
func F_wc_Sha512_224Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	v7 = m.G0
	v9 = v7 - int32(224)
	m.G0 = v9
	if v9 == int32(0) {
		v36 = int32(-173)
	} else {
		v16 = int32(0)
		base.MemoryFill(m, v9-int32(-64), v16, int32(160))
		v19, v19__h = 0x3f9d85a86a1d36c8, 0x1112e6ad91d692a1
		base.Simd_p_v128_store(m, v9, int32(48), v19, v19__h)
		v22, v22__h = 0xf6d2b697bd44da8, 0x77e36f7304c48942
		base.Simd_p_v128_store(m, v9, int32(32), v22, v22__h)
		v25, v25__h = 0x1dfab7ae32ff9c82, 0x679dd514582f9fcf
		base.Simd_p_v128_store(m, v9, int32(16), v25, v25__h)
		v28, v28__h = 0x8c3d37c819544da2, 0x73e1996689dcd4d6
		base.Simd_p_v128_store(m, v9, v16, v28, v28__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 216, 4))) = l3
		v32, v32__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v9, int32(200), v32, v32__h)
		v36 = v16
	}
	if v36 == int32(0) {
		v39 = F_wc_Sha512Update(m, v9, l0, l1)
		mBase = m.M
		if v39 == int32(0) {
			v43 = int32(-173)
			if v9 == int32(0) {
				v75 = v43
			} else {
				if l2 == int32(0) {
					v75 = v43
				} else {
					v48 = F_Sha512Final(m, v9)
					mBase = m.M
					if v48 != 0 {
						v75 = v48
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v49
						v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v51
						v53 = int32(0)
						v57, v57__h = 0x3f9d85a86a1d36c8, 0x1112e6ad91d692a1
						v60, v60__h = 0xf6d2b697bd44da8, 0x77e36f7304c48942
						v63, v63__h = 0x8c3d37c819544da2, 0x73e1996689dcd4d6
						v66, v66__h = 0x1dfab7ae32ff9c82, 0x679dd514582f9fcf
						base.Simd_p_fx373(m, v9, l2, v57, v57__h, v60, v60__h, v63, v63__h, v66, v66__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 192, 4))) = v53
						v72, v72__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v9, int32(200), v72, v72__h)
						v75 = v53
					}
				}
			}
			v76 = v75
		} else {
			v76 = v39
		}
		if v9 != 0 {
			v79 = base.AtomicFence(m)
			v81 = v9 & int32(3)
			if v81 == int32(0) {
				base.MemoryFill(m, v9, int32(0), int32(224))
			} else {
				v88 = int32(4) - v81
				if v88 != 0 {
					base.MemoryFill(m, v9, int32(0), v88)
				} else {
				}
				v91 = v9 + v88
				v92 = int32(0)
				base.MemoryFill(m, v91, v92, int32(220))
				if v81 == v92 {
				} else {
					base.MemoryFill(m, v91+int32(220), int32(0), v81)
				}
			}
			v103 = base.AtomicFence(m)
		} else {
		}
		v107 = v76
	} else {
		v107 = v36
	}
	m.G0 = v9 + int32(224)
	return v107
}
