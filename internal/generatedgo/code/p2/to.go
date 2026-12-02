package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ToTraditionalEnc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = F_wc_DecryptPKCS8Key(m, l0, l1, l2, l3)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 <= int32(0) {
			v155 = v11
		} else {
			v17 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v17
			if l0 == v17 {
				v155 = int32(-173)
			} else {
				v23 = v9 + int32(12)
				v24 = int32(0)
				v27 = m.G0
				v29 = v27 - int32(288)
				m.G0 = v29
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 31, 1))) = uint8(v24)
				v33 = int32(-173)
				if l0 == v24 {
					v140 = v33
				} else {
					if v23 == int32(0) {
						v140 = v33
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = v38
						v41 = v29 + int32(32)
						v42 = int32(0)
						base.MemoryFill(m, v41, v42, int32(252))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4))) = int32(3)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 132, 4))) = int32(2)
						v49 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 84, 1))) = uint8(v49)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 68, 4))) = v29 + int32(31)
						v61 = F_GetASN_Items(m, int32(15938368), v41, int32(9), v49, l0, v29+int32(24), v11)
						mBase = m.M
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 31, 1))))
						if base.Ui32(v49) < base.Ui32(v64) {
							v67 = int32(-140)
						} else {
							v67 = v42
						}
						if v61 != 0 {
							v68 = v61
						} else {
							v68 = v67
						}
						if v68 != 0 {
							v140 = v68
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 136, 4)))
							if v61 != 0 {
								v71 = int32(9)
							} else {
								v71 = v70
							}
							if v71 <= int32(2058777634) {
								switch v71 - int32(2025223203) {
								case 0:
									v85 = int32(-140)
									v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 197, 1))))
									if v86 == int32(0) {
										v140 = v85
									} else {
										v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 169, 1))))
										if v89 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v71
											v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v134 - l0
											v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 240, 4)))
											v140 = v137
										} else {
											v140 = v85
										}
									}
								case 1, 2, 3, 4:
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v71
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 236, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v134 - l0
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 240, 4)))
									v140 = v137
								case 5:
									v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 225, 1))))
									if v93 == int32(0) {
										v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 197, 1))))
										if v98 != 0 {
											v99 = int32(-140)
										} else {
											v99 = int32(0)
										}
										if v99 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v71
											v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v134 - l0
											v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 240, 4)))
											v140 = v137
										} else {
											v140 = v99
										}
									} else {
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 200, 4)))
										v103 = l0 + v102
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 208, 4)))
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 204, 4)))
										v114 = F_DecodeRsaPssParams(m, v103, v104+(v105-v103), v29+int32(20), v29+int32(16), v29+int32(12))
										mBase = m.M
										if v114 != 0 {
											v140 = int32(-140)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v71
											v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v134 - l0
											v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 240, 4)))
											v140 = v137
										}
									}
								default:
									if v71 != int32(826901527) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v71
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 236, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v134 - l0
										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 240, 4)))
										v140 = v137
									} else {
										v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 197, 1))))
										if v119 != 0 {
											v120 = int32(-140)
										} else {
											v120 = int32(0)
										}
										if v120 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v71
											v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v134 - l0
											v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 240, 4)))
											v140 = v137
										} else {
											v140 = v120
										}
									}
								}
							} else {
								if v71 == int32(2058777635) {
									v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 197, 1))))
									v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 169, 1))))
									if v125|v126 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v71
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 236, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v134 - l0
										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 240, 4)))
										v140 = v137
									} else {
										v140 = int32(-140)
									}
								} else {
									if v71 != int32(2140104148) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v71
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 236, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v134 - l0
										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 240, 4)))
										v140 = v137
									} else {
										v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 197, 1))))
										v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 169, 1))))
										if v80|v81 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v71
											v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v134 - l0
											v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 240, 4)))
											v140 = v137
										} else {
											v140 = int32(-140)
										}
									}
								}
							}
						}
					}
				}
				m.G0 = v29 + int32(288)
				if v140 < int32(0) {
					v155 = v140
				} else {
					v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					if base.Ui32(v11) < base.Ui32(v146+v140) {
						v155 = int32(-132)
					} else {
						if v140 == int32(0) {
							v155 = v140
						} else {
							base.MemoryCopy(m, l0, l0+v146, v140)
							v155 = v140
						}
					}
				}
			}
		}
		m.G0 = v9 + int32(16)
		return v155
	}
}
