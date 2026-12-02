package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_HMAC_CTX_copy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int32
	_ = v57
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v61 int32
	_ = v61
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	v3 = int32(0)
	if l0 == v3 {
		v72 = v3
	} else {
		if l1 == int32(0) {
			v72 = v3
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v8
			v14 = int32(128)
			base.MemoryCopy(m, l0+int32(556), l1+int32(224), v14)
			base.MemoryCopy(m, l0+int32(684), l1+int32(352), v14)
			v22 = int32(0)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 544, 4)))
			v26 = F_wc_HmacInit(m, l0, v24, v22)
			mBase = m.M
			if v26 != 0 {
				v71 = v22
			} else {
				v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
				switch v27 - int32(3) {
				case 0:
					v30 = F_wc_Md5Copy(m, l1, l0)
					mBase = m.M
					v36 = v30
					if v36 != 0 {
						v71 = v22
					} else {
						v37 = int32(224)
						v41 = int32(128)
						base.MemoryCopy(m, l0+v37, l1+v37, v41)
						v43 = int32(352)
						base.MemoryCopy(m, l0+v43, l1+v43, v41)
						v49 = int32(528)
						v53 = int32(512)
						v57 = int32(496)
						v61 = int32(480)
						v50, v50__h, v54, v54__h, v58, v58__h, v62, v62__h = base.Simd_p_fx19(m, l1, v49, l0, v53, v57, v61)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v24
						v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v66)
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v68)
						v71 = int32(1)
					}
				case 1:
					v31 = F_wc_ShaCopy(m, l1, l0)
					mBase = m.M
					v36 = v31
					if v36 != 0 {
						v71 = v22
					} else {
						v37 = int32(224)
						v41 = int32(128)
						base.MemoryCopy(m, l0+v37, l1+v37, v41)
						v43 = int32(352)
						base.MemoryCopy(m, l0+v43, l1+v43, v41)
						v49 = int32(528)
						v53 = int32(512)
						v57 = int32(496)
						v61 = int32(480)
						v50, v50__h, v54, v54__h, v58, v58__h, v62, v62__h = base.Simd_p_fx19(m, l1, v49, l0, v53, v57, v61)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v24
						v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v66)
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v68)
						v71 = int32(1)
					}
				case 2:
					v32 = F_wc_Sha224Copy(m, l1, l0)
					mBase = m.M
					v36 = v32
					if v36 != 0 {
						v71 = v22
					} else {
						v37 = int32(224)
						v41 = int32(128)
						base.MemoryCopy(m, l0+v37, l1+v37, v41)
						v43 = int32(352)
						base.MemoryCopy(m, l0+v43, l1+v43, v41)
						v49 = int32(528)
						v53 = int32(512)
						v57 = int32(496)
						v61 = int32(480)
						v50, v50__h, v54, v54__h, v58, v58__h, v62, v62__h = base.Simd_p_fx19(m, l1, v49, l0, v53, v57, v61)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v24
						v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v66)
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v68)
						v71 = int32(1)
					}
				case 3:
					v33 = F_wc_Sha224Copy(m, l1, l0)
					mBase = m.M
					v36 = v33
					if v36 != 0 {
						v71 = v22
					} else {
						v37 = int32(224)
						v41 = int32(128)
						base.MemoryCopy(m, l0+v37, l1+v37, v41)
						v43 = int32(352)
						base.MemoryCopy(m, l0+v43, l1+v43, v41)
						v49 = int32(528)
						v53 = int32(512)
						v57 = int32(496)
						v61 = int32(480)
						v50, v50__h, v54, v54__h, v58, v58__h, v62, v62__h = base.Simd_p_fx19(m, l1, v49, l0, v53, v57, v61)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v24
						v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v66)
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v68)
						v71 = int32(1)
					}
				case 4:
					v34 = F_wc_Sha512Copy(m, l1, l0)
					mBase = m.M
					v36 = v34
					if v36 != 0 {
						v71 = v22
					} else {
						v37 = int32(224)
						v41 = int32(128)
						base.MemoryCopy(m, l0+v37, l1+v37, v41)
						v43 = int32(352)
						base.MemoryCopy(m, l0+v43, l1+v43, v41)
						v49 = int32(528)
						v53 = int32(512)
						v57 = int32(496)
						v61 = int32(480)
						v50, v50__h, v54, v54__h, v58, v58__h, v62, v62__h = base.Simd_p_fx19(m, l1, v49, l0, v53, v57, v61)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v24
						v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v66)
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v68)
						v71 = int32(1)
					}
				case 5:
					v35 = F_wc_Sha512Copy(m, l1, l0)
					mBase = m.M
					v36 = v35
					if v36 != 0 {
						v71 = v22
					} else {
						v37 = int32(224)
						v41 = int32(128)
						base.MemoryCopy(m, l0+v37, l1+v37, v41)
						v43 = int32(352)
						base.MemoryCopy(m, l0+v43, l1+v43, v41)
						v49 = int32(528)
						v53 = int32(512)
						v57 = int32(496)
						v61 = int32(480)
						v50, v50__h, v54, v54__h, v58, v58__h, v62, v62__h = base.Simd_p_fx19(m, l1, v49, l0, v53, v57, v61)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v24
						v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v66)
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 549, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v68)
						v71 = int32(1)
					}
				default:
					v71 = v22
				}
			}
			v72 = v71
		}
	}
	return v72
}
