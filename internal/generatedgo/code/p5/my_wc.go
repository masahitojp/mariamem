package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_wc_mb_gb2312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	v2 = l1
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		if base.Ui32(v2) <= base.Ui32(int32(127)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v2)
			return int32(1)
		} else {
			if base.Ui32(v2-int32(164)) < base.Ui32(int32(313)) {
				v75 = int32(15356368)
				v76 = int32(-328)
				v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+(v75+v2<<(uint(int32(1))%32)))), 0, 2))))
				if v81 == int32(0) {
					return int32(0)
				} else {
					if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
						return int32(-102)
					} else {
						v92 = v81 | int32(-32640)
						v93 = int32(8)
						v99 = v92<<(uint(v93)%32) | int32(base.Ui32(v92&int32(65280))>>(uint(v93)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v99)
						return int32(2)
					}
				}
			} else {
				if base.Ui32(v2-int32(711)) < base.Ui32(int32(395)) {
					v75 = int32(15357008)
					v76 = int32(-1422)
					v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+(v75+v2<<(uint(int32(1))%32)))), 0, 2))))
					if v81 == int32(0) {
						return int32(0)
					} else {
						if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
							return int32(-102)
						} else {
							v92 = v81 | int32(-32640)
							v93 = int32(8)
							v99 = v92<<(uint(v93)%32) | int32(base.Ui32(v92&int32(65280))>>(uint(v93)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v99)
							return int32(2)
						}
					}
				} else {
					if base.Ui32(v2-int32(8213)) < base.Ui32(int32(766)) {
						v75 = int32(15357808)
						v76 = int32(-16426)
						v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+(v75+v2<<(uint(int32(1))%32)))), 0, 2))))
						if v81 == int32(0) {
							return int32(0)
						} else {
							if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
								return int32(-102)
							} else {
								v92 = v81 | int32(-32640)
								v93 = int32(8)
								v99 = v92<<(uint(v93)%32) | int32(base.Ui32(v92&int32(65280))>>(uint(v93)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v99)
								return int32(2)
							}
						}
					} else {
						if base.Ui32(v2-int32(9312)) < base.Ui32(int32(483)) {
							v75 = int32(15359344)
							v76 = int32(-18624)
							v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+(v75+v2<<(uint(int32(1))%32)))), 0, 2))))
							if v81 == int32(0) {
								return int32(0)
							} else {
								if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
									return int32(-102)
								} else {
									v92 = v81 | int32(-32640)
									v93 = int32(8)
									v99 = v92<<(uint(v93)%32) | int32(base.Ui32(v92&int32(65280))>>(uint(v93)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v99)
									return int32(2)
								}
							}
						} else {
							if base.Ui32(v2-int32(12288)) < base.Ui32(int32(298)) {
								v75 = int32(15360320)
								v76 = int32(-24576)
								v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+(v75+v2<<(uint(int32(1))%32)))), 0, 2))))
								if v81 == int32(0) {
									return int32(0)
								} else {
									if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
										return int32(-102)
									} else {
										v92 = v81 | int32(-32640)
										v93 = int32(8)
										v99 = v92<<(uint(v93)%32) | int32(base.Ui32(v92&int32(65280))>>(uint(v93)%32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v99)
										return int32(2)
									}
								}
							} else {
								if base.Ui32(v2-int32(12832)) < base.Ui32(int32(10)) {
									v75 = int32(15360928)
									v76 = int32(-25664)
									v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+(v75+v2<<(uint(int32(1))%32)))), 0, 2))))
									if v81 == int32(0) {
										return int32(0)
									} else {
										if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
											return int32(-102)
										} else {
											v92 = v81 | int32(-32640)
											v93 = int32(8)
											v99 = v92<<(uint(v93)%32) | int32(base.Ui32(v92&int32(65280))>>(uint(v93)%32))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v99)
											return int32(2)
										}
									}
								} else {
									if base.Ui32(v2-int32(19968)) < base.Ui32(int32(19797)) {
										v75 = int32(15360960)
										v76 = int32(-39936)
										v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+(v75+v2<<(uint(int32(1))%32)))), 0, 2))))
										if v81 == int32(0) {
											return int32(0)
										} else {
											if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
												return int32(-102)
											} else {
												v92 = v81 | int32(-32640)
												v93 = int32(8)
												v99 = v92<<(uint(v93)%32) | int32(base.Ui32(v92&int32(65280))>>(uint(v93)%32))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v99)
												return int32(2)
											}
										}
									} else {
										if base.Ui32(v2-int32(40060)) < base.Ui32(int32(103)) {
											v75 = int32(15400560)
											v76 = int32(-80120)
											v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+(v75+v2<<(uint(int32(1))%32)))), 0, 2))))
											if v81 == int32(0) {
												return int32(0)
											} else {
												if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
													return int32(-102)
												} else {
													v92 = v81 | int32(-32640)
													v93 = int32(8)
													v99 = v92<<(uint(v93)%32) | int32(base.Ui32(v92&int32(65280))>>(uint(v93)%32))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v99)
													return int32(2)
												}
											}
										} else {
											if base.Ui32(v2-int32(40479)) < base.Ui32(int32(386)) {
												v75 = int32(15400768)
												v76 = int32(-80958)
												v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+(v75+v2<<(uint(int32(1))%32)))), 0, 2))))
												if v81 == int32(0) {
													return int32(0)
												} else {
													if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
														return int32(-102)
													} else {
														v92 = v81 | int32(-32640)
														v93 = int32(8)
														v99 = v92<<(uint(v93)%32) | int32(base.Ui32(v92&int32(65280))>>(uint(v93)%32))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v99)
														return int32(2)
													}
												}
											} else {
												if base.Ui32(int32(228)) < base.Ui32(v2-int32(65281)) {
													return int32(0)
												} else {
													v75 = int32(15401552)
													v76 = int32(-130562)
													v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+(v75+v2<<(uint(int32(1))%32)))), 0, 2))))
													if v81 == int32(0) {
														return int32(0)
													} else {
														if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
															return int32(-102)
														} else {
															v92 = v81 | int32(-32640)
															v93 = int32(8)
															v99 = v92<<(uint(v93)%32) | int32(base.Ui32(v92&int32(65280))>>(uint(v93)%32))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v99)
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
}
func F_my_wc_mb_tis620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	if base.Ui32(l2) < base.Ui32(l3) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(6))%32))&int32(1020))), 15844800, 4)))
		if v12 != 0 {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+l1&int32(255))), 0, 1))))
			v17 = v16
		} else {
			v17 = int32(0)
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v17)
		v19 = int32(0)
		v28 = base.B2i32(l1 == v19) | base.B2i32(v17&int32(255) != v19)
	} else {
		v28 = int32(-101)
	}
	return v28
}
func F_my_wc_mb_utf8mb3_escape_single_quote(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F_my_wc_mb_utf8mb3_escape(m, l0, l1, l2, l3, int32(39), int32(0))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
