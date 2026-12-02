package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_wc_mb_gbk(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	v2 = l1
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		if base.Ui32(v2) <= base.Ui32(int32(127)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v2)
			return int32(1)
		} else {
			if base.Ui32(v2-int32(164)) < base.Ui32(int32(942)) {
				v69 = int32(15473312)
				v70 = int32(-328)
				v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+(v69+v2<<(uint(int32(1))%32)))), 0, 2))))
				if v75 == int32(0) {
					return int32(0)
				} else {
					if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
						return int32(-102)
					} else {
						v85 = int32(8)
						v89 = v75<<(uint(v85)%32) | int32(base.Ui32(v75)>>(uint(v85)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v89)
						return int32(2)
					}
				}
			} else {
				if base.Ui32(v2-int32(8208)) < base.Ui32(int32(771)) {
					v69 = int32(15475200)
					v70 = int32(-16416)
					v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+(v69+v2<<(uint(int32(1))%32)))), 0, 2))))
					if v75 == int32(0) {
						return int32(0)
					} else {
						if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
							return int32(-102)
						} else {
							v85 = int32(8)
							v89 = v75<<(uint(v85)%32) | int32(base.Ui32(v75)>>(uint(v85)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v89)
							return int32(2)
						}
					}
				} else {
					if base.Ui32(v2-int32(9312)) < base.Ui32(int32(483)) {
						v69 = int32(15476752)
						v70 = int32(-18624)
						v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+(v69+v2<<(uint(int32(1))%32)))), 0, 2))))
						if v75 == int32(0) {
							return int32(0)
						} else {
							if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
								return int32(-102)
							} else {
								v85 = int32(8)
								v89 = v75<<(uint(v85)%32) | int32(base.Ui32(v75)>>(uint(v85)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v89)
								return int32(2)
							}
						}
					} else {
						if base.Ui32(v2-int32(12288)) < base.Ui32(int32(298)) {
							v69 = int32(15477728)
							v70 = int32(-24576)
							v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+(v69+v2<<(uint(int32(1))%32)))), 0, 2))))
							if v75 == int32(0) {
								return int32(0)
							} else {
								if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
									return int32(-102)
								} else {
									v85 = int32(8)
									v89 = v75<<(uint(v85)%32) | int32(base.Ui32(v75)>>(uint(v85)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v89)
									return int32(2)
								}
							}
						} else {
							if base.Ui32(v2-int32(12832)) < base.Ui32(int32(132)) {
								v69 = int32(15478336)
								v70 = int32(-25664)
								v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+(v69+v2<<(uint(int32(1))%32)))), 0, 2))))
								if v75 == int32(0) {
									return int32(0)
								} else {
									if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
										return int32(-102)
									} else {
										v85 = int32(8)
										v89 = v75<<(uint(v85)%32) | int32(base.Ui32(v75)>>(uint(v85)%32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v89)
										return int32(2)
									}
								}
							} else {
								if base.Ui32(v2-int32(13198)) < base.Ui32(int32(72)) {
									v69 = int32(15478608)
									v70 = int32(-26396)
									v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+(v69+v2<<(uint(int32(1))%32)))), 0, 2))))
									if v75 == int32(0) {
										return int32(0)
									} else {
										if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
											return int32(-102)
										} else {
											v85 = int32(8)
											v89 = v75<<(uint(v85)%32) | int32(base.Ui32(v75)>>(uint(v85)%32))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v89)
											return int32(2)
										}
									}
								} else {
									if base.Ui32(v2-int32(19968)) < base.Ui32(int32(20902)) {
										v69 = int32(15478752)
										v70 = int32(-39936)
										v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+(v69+v2<<(uint(int32(1))%32)))), 0, 2))))
										if v75 == int32(0) {
											return int32(0)
										} else {
											if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
												return int32(-102)
											} else {
												v85 = int32(8)
												v89 = v75<<(uint(v85)%32) | int32(base.Ui32(v75)>>(uint(v85)%32))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v89)
												return int32(2)
											}
										}
									} else {
										if base.Ui32(v2-int32(63788)) < base.Ui32(int32(254)) {
											v69 = int32(15520560)
											v70 = int32(-127576)
											v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+(v69+v2<<(uint(int32(1))%32)))), 0, 2))))
											if v75 == int32(0) {
												return int32(0)
											} else {
												if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
													return int32(-102)
												} else {
													v85 = int32(8)
													v89 = v75<<(uint(v85)%32) | int32(base.Ui32(v75)>>(uint(v85)%32))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v89)
													return int32(2)
												}
											}
										} else {
											if base.Ui32(int32(437)) < base.Ui32(v2-int32(65072)) {
												return int32(0)
											} else {
												v69 = int32(15521072)
												v70 = int32(-130144)
												v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+(v69+v2<<(uint(int32(1))%32)))), 0, 2))))
												if v75 == int32(0) {
													return int32(0)
												} else {
													if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
														return int32(-102)
													} else {
														v85 = int32(8)
														v89 = v75<<(uint(v85)%32) | int32(base.Ui32(v75)>>(uint(v85)%32))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v89)
														return int32(2)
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
		}
	}
}
func F_my_wc_mb_latin1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		if base.Ui32(int32(65535)) < base.Ui32(l1) {
			return int32(0)
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(6))%32))&int32(67108860))), 15915984, 4)))
			if v17 != 0 {
				v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+l1&int32(255))), 0, 1))))
				v22 = v21
			} else {
				v22 = int32(0)
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v22)
			v24 = int32(0)
			return base.B2i32(l1 == v24) | base.B2i32(v22&int32(255) != v24)
		}
	}
}
func F_my_wc_mb_utf8mb3_escape_single_quote_and_backslash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F_my_wc_mb_utf8mb3_escape(m, l0, l1, l2, l3, int32(39), int32(92))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
