package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_RsaPSS_CheckPadding_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	v10 = m.G0
	v12 = v10 - int32(144)
	m.G0 = v12
	v14 = int32(-173)
	v15 = F_wc_HashGetDigestSize(m, l4)
	mBase = m.M
	if l0 == int32(0) {
		v63 = v14
	} else {
		if l2 == int32(0) {
			v63 = v14
		} else {
			if v15 < int32(0) {
				v63 = v14
			} else {
				if l1 != v15 {
					v63 = v14
				} else {
					if l5 == int32(-1) {
						if l6 == int32(1024) {
							v28 = int32(62)
						} else {
							v28 = l1
						}
						if l1 == int32(64) {
							v31 = v28
						} else {
							v31 = l1
						}
						v36 = v31
						v38 = int32(-250)
						if base.Ui32(l1^int32(-1)) < base.Ui32(v36) {
							v63 = v38
						} else {
							v42 = l1 + v36
							if l3 != v42 {
								v63 = v38
							} else {
								v46 = v42 + int32(8)
								if base.Ui32(int32(136)) < base.Ui32(v46) {
									v63 = int32(-132)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = int64(0)
									v52 = v12 | int32(8)
									if l1 != 0 {
										base.MemoryCopy(m, v52, l0, l1)
									} else {
									}
									if v36 != 0 {
										base.MemoryCopy(m, l1+v52, l2, v36)
									} else {
									}
									v56 = F_wc_Hash(m, l4, v12, v46, v12, l1)
									mBase = m.M
									if v56 != 0 {
										v63 = v56
									} else {
										v60 = F_memcmp(m, v12, l2+v36, l1)
										mBase = m.M
										if v60 != 0 {
											v61 = int32(-193)
										} else {
											v61 = int32(0)
										}
										v63 = v61
									}
								}
							}
						}
					} else {
						v32 = int32(-250)
						if l1 < l5 {
							v63 = v32
						} else {
							if l5 < int32(-1) {
								v63 = v32
							} else {
								v36 = l5
								v38 = int32(-250)
								if base.Ui32(l1^int32(-1)) < base.Ui32(v36) {
									v63 = v38
								} else {
									v42 = l1 + v36
									if l3 != v42 {
										v63 = v38
									} else {
										v46 = v42 + int32(8)
										if base.Ui32(int32(136)) < base.Ui32(v46) {
											v63 = int32(-132)
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = int64(0)
											v52 = v12 | int32(8)
											if l1 != 0 {
												base.MemoryCopy(m, v52, l0, l1)
											} else {
											}
											if v36 != 0 {
												base.MemoryCopy(m, l1+v52, l2, v36)
											} else {
											}
											v56 = F_wc_Hash(m, l4, v12, v46, v12, l1)
											mBase = m.M
											if v56 != 0 {
												v63 = v56
											} else {
												v60 = F_memcmp(m, v12, l2+v36, l1)
												mBase = m.M
												if v60 != 0 {
													v61 = int32(-193)
												} else {
													v61 = int32(0)
												}
												v63 = v61
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v12 + int32(144)
	return v63
}
